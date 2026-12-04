package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7sp_head11restore_lexEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	v3 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2336, 4)))
	if v6 == int32(18586424) {
		v28 = v3
		return v28
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2336, 4))) = v9
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2344, 4)))
		v13 = v11 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2344, 4))) = v13
		if v13 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4))) = l0 + int32(2336)
		} else {
		}
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
		if v20 == int32(0) {
			v28 = v3
			return v28
		} else {
			v23 = F__ZN3THD33restore_from_local_lex_to_old_lexEP3LEX(m, l1, v20)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v28 = v23
				return v28
			}
		}
	}
}
func F__ZN7sp_head4initEP3LEX(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4444, 4))) = v3
	return
}
func F__ZN7sp_head7destroyEPS_(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	v3 = m.G0
	v5 = v3 - int32(48)
	m.G0 = v5
	if l0 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2324, 4))) = int32(0)
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 40, 4))) = v9
		base.Simd_p_fx141(m, l0, v5)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
		m.T0[v20].(func(*base.Module, int32))(m, l0)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return
		} else {
			F_free_root(m, v5+int32(8), int32(0))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return
			} else {
				m.G0 = v5 + int32(48)
				return
			}
		}
	} else {
		m.G0 = v5 + int32(48)
		return
	}
}
func F__ZN7sp_head7executeEP3THDb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v76 int32
	_ = v76
	var v83, v83__h uint64
	_, _ = v83, v83__h
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v117 int64
	_ = v117
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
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
	var v211 int64
	_ = v211
	var v212 int64
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int64
	_ = v226
	var v227 int32
	_ = v227
	var v229 int64
	_ = v229
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v288 int32
	_ = v288
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v333 int32
	_ = v333
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v355 int64
	_ = v355
	var v358 int64
	_ = v358
	var v359 int64
	_ = v359
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v374 int64
	_ = v374
	var v375 int64
	_ = v375
	var v382 int64
	_ = v382
	var v383 int64
	_ = v383
	var v384 int64
	_ = v384
	var v385 int64
	_ = v385
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v396 int64
	_ = v396
	var v401 int32
	_ = v401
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
	var v417 int32
	_ = v417
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v455 int32
	_ = v455
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v503 int64
	_ = v503
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v518 int32
	_ = v518
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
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
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v632 int32
	_ = v632
	var v643 int32
	_ = v643
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v692 int32
	_ = v692
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v737 int32
	_ = v737
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v775 int32
	_ = v775
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v788 int32
	_ = v788
	var v793 int32
	_ = v793
	var v796 int32
	_ = v796
	var v801 int32
	_ = v801
	var v804 int32
	_ = v804
	var v808 int32
	_ = v808
	var v814 int32
	_ = v814
	var v817 int32
	_ = v817
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v827 int32
	_ = v827
	var v830 int32
	_ = v830
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v851 int32
	_ = v851
	var v862 int32
	_ = v862
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v881 int32
	_ = v881
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v892 int64
	_ = v892
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v899 int32
	_ = v899
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v921 int32
	_ = v921
	var v923 int32
	_ = v923
	var v959 int32
	_ = v959
	var v961 int32
	_ = v961
	var v986 int32
	_ = v986
	var v989 int32
	_ = v989
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1043 int32
	_ = v1043
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1085 int32
	_ = v1085
	var v1088 int32
	_ = v1088
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1099 int32
	_ = v1099
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1151 int32
	_ = v1151
	var v1154 int32
	_ = v1154
	var v1155 int32
	_ = v1155
	var v1156 int32
	_ = v1156
	var v1158 int32
	_ = v1158
	var v1160 int32
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1164 int64
	_ = v1164
	var v1168 int32
	_ = v1168
	var v1170 int32
	_ = v1170
	var v1177 int32
	_ = v1177
	var v1178 int32
	_ = v1178
	var v1182 int32
	_ = v1182
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1197 int32
	_ = v1197
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1216 int32
	_ = v1216
	var v1217, v1217__h uint64
	_, _ = v1217, v1217__h
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1225 int32
	_ = v1225
	var v1228 int32
	_ = v1228
	var v1229 int32
	_ = v1229
	var v1231 int32
	_ = v1231
	var v1232 int32
	_ = v1232
	var v1238 int32
	_ = v1238
	var v1246 int32
	_ = v1246
	var v1247 int32
	_ = v1247
	var v1248 int32
	_ = v1248
	var v1249 int32
	_ = v1249
	var v1267 int32
	_ = v1267
	var v1294 int32
	_ = v1294
	var v1301 int32
	_ = v1301
	var v1313 int32
	_ = v1313
	var v1345 int32
	_ = v1345
	var v1347 int32
	_ = v1347
	var v1349 int32
	_ = v1349
	var v1350 int32
	_ = v1350
	var v1351 int32
	_ = v1351
	var v1358 int32
	_ = v1358
	var v1360 int32
	_ = v1360
	var v1363 int32
	_ = v1363
	var v1392 int32
	_ = v1392
	var v1394 int32
	_ = v1394
	var v1396 int32
	_ = v1396
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1401 int32
	_ = v1401
	var v1403 int32
	_ = v1403
	var v1405 int32
	_ = v1405
	var v1407 int32
	_ = v1407
	var v1409 int32
	_ = v1409
	var v1411 int32
	_ = v1411
	var v1412 int32
	_ = v1412
	var v1415 int32
	_ = v1415
	var v1418 int32
	_ = v1418
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1424 int32
	_ = v1424
	var v1425 int32
	_ = v1425
	var v1427 int32
	_ = v1427
	var v1429 int64
	_ = v1429
	var v1433 int32
	_ = v1433
	var v1434, v1434__h uint64
	_, _ = v1434, v1434__h
	var v1435 int32
	_ = v1435
	var v1436, v1436__h uint64
	_, _ = v1436, v1436__h
	var v1439 int32
	_ = v1439
	var v1440 int32
	_ = v1440
	var v1442 int32
	_ = v1442
	var v1465 int32
	_ = v1465
	var v1466 int32
	_ = v1466
	var v1467 int32
	_ = v1467
	var v1469 int32
	_ = v1469
	var v1471 int32
	_ = v1471
	var v1473 int32
	_ = v1473
	var v1474 int32
	_ = v1474
	var v1481 int32
	_ = v1481
	var v1482 int64
	_ = v1482
	var v1483 int64
	_ = v1483
	var v1485 int64
	_ = v1485
	var v1488 int32
	_ = v1488
	var v1489 int32
	_ = v1489
	var v1490 int32
	_ = v1490
	var v1492 int32
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1499 int32
	_ = v1499
	var v1500 int32
	_ = v1500
	var v1504 int32
	_ = v1504
	var v1506 int32
	_ = v1506
	var v1509 int32
	_ = v1509
	var v1510 int32
	_ = v1510
	var v1514 int32
	_ = v1514
	var v1515 int32
	_ = v1515
	var v1518 int32
	_ = v1518
	var v1521 int32
	_ = v1521
	var v1522 int32
	_ = v1522
	var v1526 int32
	_ = v1526
	var v1530 int32
	_ = v1530
	var v1534 int32
	_ = v1534
	var v1535 int32
	_ = v1535
	var v1549 int32
	_ = v1549
	var v1550 int32
	_ = v1550
	var v1551 int32
	_ = v1551
	var v1552 int32
	_ = v1552
	var v1553 int32
	_ = v1553
	var v1555 int32
	_ = v1555
	var v1561 int32
	_ = v1561
	var v1571 int32
	_ = v1571
	var v1600 int32
	_ = v1600
	var v1603 int32
	_ = v1603
	var v1604 int32
	_ = v1604
	var v1607 int32
	_ = v1607
	var v1610 int64
	_ = v1610
	var v1615 int32
	_ = v1615
	var v1616 int32
	_ = v1616
	var v1655 int32
	_ = v1655
	var v1656 int64
	_ = v1656
	var v1660 int32
	_ = v1660
	var v1700 int32
	_ = v1700
	var v1701 int64
	_ = v1701
	var v1704 int32
	_ = v1704
	var v1707 int32
	_ = v1707
	var v1709 int32
	_ = v1709
	var v1711 int32
	_ = v1711
	var v1719 int32
	_ = v1719
	var v1720 int32
	_ = v1720
	var v1721 int32
	_ = v1721
	var v1723 int32
	_ = v1723
	var v1730 int32
	_ = v1730
	var v1731 int32
	_ = v1731
	var v1735 int32
	_ = v1735
	var v1736 int32
	_ = v1736
	var v1740 int32
	_ = v1740
	var v1746 int32
	_ = v1746
	var v1781 int32
	_ = v1781
	var v1782 int32
	_ = v1782
	var v1785 int32
	_ = v1785
	var v1787 int32
	_ = v1787
	var v1789 int32
	_ = v1789
	var v1795 int32
	_ = v1795
	var v1796 int32
	_ = v1796
	var v1797 int32
	_ = v1797
	var v1799 int32
	_ = v1799
	v4 = int32(0)
	v39 = m.G0
	v41 = v39 - int32(480)
	m.G0 = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 268, 4))) = int32(202)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 264, 4))) = v41 + int32(272)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 263, 1))) = uint8(v4)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 256, 4))) = v4
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	if v53 == int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 256, 4))) = v56
	goto L3
L2:
	;
	goto L3
L3:
	;
	v58 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 216, 2))) = uint16(v58)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 212, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 204, 4))) = v58
	v64 = int32(16782440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 200, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 208, 4))) = v41 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 180, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 176, 4))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 168, 4))) = int32(16010256)
	v76 = v41 + int32(168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 164, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 172, 4))) = v41 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 140, 4))) = int32(18521900)
	v83, v83__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v41, int32(144), v83, v83__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 160, 2))) = uint16(v58)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 204, 4)))
	goto L6
L4:
	;
	F__ZN12Warning_infoD2Ev(m, v94)
	mBase = m.M
	v1781 = m.ExcPending
	if v1781 != 0 {
		goto L384
	} else {
		goto L395
	}
L5:
	;
	v1731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v1731 & int32(-33)
	v1735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v1735 != 0 {
		goto L392
	} else {
		goto L393
	}
L6:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 688, 4)))
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 72, 8)))
	v94 = F__ZN12Warning_infoC2Eybb(m, v41+int32(24), v93)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v1730 = v1603 | base.B2i32(v1615 != int32(0))
	goto L5
L8:
	;
	v1700 = int32(m.ExcTag)
	v1701 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v1704 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 160, 1))))
	if v1704 == int32(1) {
		goto L377
	} else {
		goto L378
	}
L9:
	;
	goto L10
L10:
	;
	v97 = F__Z19check_stack_overrunP3THDlPh(m, l1, int32(112000))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L7
L12:
	;
	v1655 = int32(m.ExcTag)
	v1656 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	F__ZN12Warning_infoD2Ev(m, v94)
	mBase = m.M
	v1660 = m.ExcPending
	if v1660 != 0 {
		goto L8
	} else {
		goto L376
	}
L13:
	;
	if v97 != 0 {
		v1746 = int32(1)
		goto L4
	} else {
		goto L14
	}
L14:
	;
	v100 = m.G0
	v102 = v100 - int32(16)
	m.G0 = v102
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1872, 1))))
	if v104&int32(1) == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	m.G0 = v102 + int32(16)
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414872, 0, 4)))
	v152 = int32(0)
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v148, v41+int32(220), int32(8192), v152, v152)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L12
	} else {
		goto L24
	}
L16:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10348, 4)))
	if v109 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10300, 4)))
	if v110 == int32(0) {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 36, 4)))
	if v113 != 0 {
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v115 = l1 + int32(5440)
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 1696, 8)))
	v117 = int64(1099511626751)
	if v116&v117 == v117 {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7160, 4)))
	v123 = v121 + int32(12)
	v124 = F_strlen(m, v123)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 12, 4))) = v124
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4))) = v123
	v128 = v121 + int32(1041)
	v129 = F_strlen(m, v128)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = v128
	v134 = F__ZNK16Security_context12is_priv_userERK25st_mysql_const_lex_stringS2_(m, v115, v102+int32(8), v102)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L12
	} else {
		goto L21
	}
L21:
	;
	if v134 != 0 {
		goto L15
	} else {
		goto L22
	}
L22:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10300, 4)))
	if v136 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L23:
	;
	v139 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 32, 1))) = uint8(v139)
	goto L15
L24:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v156 | int32(32)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v160 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 2552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 2552, 4))) = v161 + int32(1)
	goto L27
L26:
	;
	goto L27
L27:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 500, 4))) = v166
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v168 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v1600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	v1603 = v1571 | base.B2i32(v1600 != int32(0))
	v1604 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 263, 1))))
	if v1604 != int32(1) {
		v1730 = v1603
		goto L5
	} else {
		goto L373
	}
L29:
	;
	v183 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10464, 1))) = uint8(v183)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v187 = v91 + int32(688)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	F__ZN12Warning_info19append_warning_infoEP3THDPKS_(m, v94, l1, v188)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L12
	} else {
		goto L33
	}
L30:
	;
	v178 = F__Z19mysql_opt_change_dbP3THDRK25st_mysql_const_lex_stringP19st_mysql_lex_stringbPb(m, l1, l0+int32(20), v41+int32(264), int32(0), v41+int32(263))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L12
	} else {
		goto L31
	}
L31:
	;
	if v178 == int32(0) {
		goto L29
	} else {
		goto L32
	}
L32:
	;
	v1571 = int32(1)
	goto L28
L33:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 88, 4))) = v191
	v194 = v94 + int32(88)
	if v191 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 688, 4))) = v94
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 680, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 680, 4))) = v198 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 92, 4))) = v187
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4)))
	if v203 != 0 {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 92, 4))) = v194
	goto L34
L36:
	;
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 684, 4))) = v194
	goto L34
L38:
	;
	v204 = F__ZN19Object_creation_ctx12set_n_backupEP3THD(m, v203, l1)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L12
	} else {
		goto L41
	}
L39:
	;
	v206 = v4
	goto L40
L40:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 216, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 216, 8))) = int64(0)
	v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8)))
	v212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v212
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))))
	v215 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(v215)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 204, 4))) = v215
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 4))) = l1 + int32(188)
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	v226 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10192, 8)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 164, 4))) = v219
	v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4))) = l1 + int32(184)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 172, 8))) = v229
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 140, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1728, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 140, 4))) = v235
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1728, 4))) = v234
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 144, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1732, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 144, 4))) = v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1732, 4))) = v238
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 148, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1736, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 148, 4))) = v243
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1736, 4))) = v242
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 152, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1740, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 152, 4))) = v247
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1740, 4))) = v246
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 160, 1))))
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1748, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 160, 1))) = uint8(v251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1748, 1))) = uint8(v250)
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
	v256 = v41 + int32(200)
	v258 = v41 + int32(180)
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 8, 4))) = v259
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 4, 4))) = v261
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4))) = v263
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v265
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v267
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v269
	goto L42
L41:
	;
	v206 = v204
	goto L40
L42:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = v41 + int32(180)
	v278 = l0 + int32(2348)
	v288 = v4
	v314 = v4
	goto L43
L43:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 256, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	if base.Ui32(v317) < base.Ui32(v318) {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	v1392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4)))
	if v1392 != 0 {
		goto L328
	} else {
		goto L329
	}
L45:
	;
	goto L44
L46:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 688, 4)))
	v350 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 60, 4))) = v350
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v352 == v350 {
		goto L58
	} else {
		goto L59
	}
L47:
	;
	v321 = v41 + int32(16)
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 4, 4)))
	if base.Ui32(v323) <= base.Ui32(v317) {
		goto L52
	} else {
		goto L53
	}
L48:
	;
	goto L49
L49:
	;
	v343 = int32(1)
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 6, 1))) = uint8(v343)
	v1358 = int32(0)
	v1360 = v343
	v1363 = v288
	goto L45
L50:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4)))
	if v341 != 0 {
		goto L46
	} else {
		goto L57
	}
L51:
	;
	goto L50
L52:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 16, 4)))
	if v325 == int32(0) {
		goto L51
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 16, 4)))
	if v330 == int32(0) {
		goto L51
	} else {
		goto L56
	}
L55:
	;
	base.MemoryFill(m, v321, int32(0), v325)
	goto L50
L56:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	base.MemoryCopy(m, v321, v333+v317*v330, v330)
	goto L51
L57:
	;
	goto L49
L58:
	;
	v355 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7424, 8)))
	if v355 != int64(0) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4))) = v341
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v428 <= int32(1) {
		goto L78
	} else {
		goto L79
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7420, 4))) = v417
	goto L60
L62:
	;
	v358 = int64(1000000)
	v359 = base.I64_div_u_s(v355, v358)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7416, 4))) = uint32(v359)
	v417 = base.I32_wrap_i64(v355 - v359*v358)
	goto L61
L63:
	;
	goto L64
L64:
	;
	v368 = m.G0
	v369 = int32(16)
	v370 = v368 - v369
	m.G0 = v370
	v373 = F___clock_gettime(m, int32(0), v370)
	mBase = m.M
	v374 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 8)))
	v375 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 8, 4))))
	m.G0 = v370 + v369
	v382 = base.I64_div_u_s(v375, int64(1000))
	v383 = v374*int64(1000000) + v382
	goto L65
L65:
	;
	v384 = int64(1000000)
	v385 = base.I64_div_u_s(v383, v384)
	v389 = base.I32_wrap_i64(v383 - v385*v384)
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10664, 4)))
	v391 = base.I32_wrap_i64(v385)
	if v390 < v391 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7416, 4))) = v414
	v417 = v413
	goto L61
L67:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10668, 4)))
	if base.Ui32(v401) <= base.Ui32(int32(999998)) {
		goto L75
	} else {
		goto L76
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10668, 4))) = v389
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10664, 4))) = v391
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10656, 8))) = v383
	v413 = v389
	v414 = v391
	goto L66
L69:
	;
	if v390 == v391 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10668, 4)))
	if base.Ui32(v394) < base.Ui32(v389) {
		goto L68
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v396 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10656, 8)))
	if base.Ui64(v396) <= base.Ui64(v383) {
		goto L67
	} else {
		goto L74
	}
L73:
	;
	goto L72
L74:
	;
	goto L68
L75:
	;
	v405 = v401 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10668, 4))) = v405
	v413 = v405
	v414 = v390
	goto L66
L76:
	;
	goto L77
L77:
	;
	v407 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10668, 4))) = v407
	v411 = v390 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10664, 4))) = v411
	v413 = v407
	v414 = v411
	goto L66
L78:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10396, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10396, 4))) = v432
	v434 = v431
	goto L80
L79:
	;
	v434 = v314
	goto L80
L80:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10132, 4))) = int32(0)
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 16, 4)))
	v442 = m.T0[v441].(func(*base.Module, int32, int32, int32) int32)(m, v341, l1, v41+int32(256))
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L12
	} else {
		goto L81
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10132, 4))) = v435
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 4, 4)))
	if v445 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	F__Z13cleanup_itemsP4Item(m, v445)
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L12
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	if v448 <= int32(1) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	goto L84
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10396, 4))) = v434
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10372, 4))) = int32(0)
	goto L88
L87:
	;
	goto L88
L88:
	;
	F__ZN3THD19cleanup_after_queryEv(m, l1)
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L12
	} else {
		goto L89
	}
L89:
	;
	F_free_root(m, v41+int32(220), int32(0))
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L12
	} else {
		goto L90
	}
L90:
	;
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10448, 1))))
	if v461 != 0 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v1345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	if v1345 != 0 {
		goto L321
	} else {
		goto L322
	}
L92:
	;
	v1301 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 1))) = uint8(v1301)
	if v442 == v1301 {
		v1313 = v1301
		goto L91
	} else {
		goto L320
	}
L93:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10408, 4)))
	if v463 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if v480 != 0 {
		goto L92
	} else {
		goto L108
	}
L95:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 4)))
	v480 = v464
	goto L94
L96:
	;
	goto L97
L97:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	switch v466 - int32(4) {
	case 0, 1:
		goto L104
	default:
		goto L99
	case 4, 5:
		goto L103
	case 6:
		goto L101
	case 8, 9, 10, 11:
		v478 = int32(1927)
		goto L98
	case 12, 13:
		goto L102
	case 14, 15:
		goto L100
	}
L98:
	;
	v480 = v478
	goto L94
L99:
	;
	v478 = int32(0)
	goto L98
L100:
	;
	v480 = int32(1159)
	goto L94
L101:
	;
	v480 = int32(4052)
	goto L94
L102:
	;
	v480 = int32(1053)
	goto L94
L103:
	;
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10446, 1))))
	if v472 != 0 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v480 = int32(1317)
	goto L94
L105:
	;
	v473 = int32(4192)
	goto L107
L106:
	;
	v473 = int32(1969)
	goto L107
L107:
	;
	v480 = v473
	goto L94
L108:
	;
	v483 = int32(0)
	v486 = m.G0
	v488 = v486 - int32(32)
	m.G0 = v488
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10450, 1))))
	if v490 != int32(1) {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	m.G0 = v488 + int32(32)
	v1294 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 1))) = uint8(v1294)
	if base.B2i32(v442 == v1294)|v1267 != 0 {
		v1313 = v1294
		goto L91
	} else {
		goto L319
	}
L110:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 556, 4)))
	if v497 == int32(5) {
		goto L116
	} else {
		goto L117
	}
L111:
	;
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 37, 1))))
	if v493 == int32(0) {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v1267 = v483
	goto L109
L113:
	;
	v986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 44, 4)))
	if v986 == int32(0) {
		v1267 = v483
		goto L109
	} else {
		goto L255
	}
L114:
	;
	if v921 != 0 {
		v959 = v921
		v961 = v923
		goto L113
	} else {
		goto L254
	}
L115:
	;
	if v672 == int32(0) {
		v921 = v662
		v923 = v672
		goto L114
	} else {
		goto L252
	}
L116:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 28, 4)))
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 16, 4))) = v501
	v503 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 8, 8))) = v503
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 20, 4))) = int32(2)
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 24, 4))) = v507
	v510 = v488 + int32(8)
	v518 = v500
	goto L121
L117:
	;
	goto L118
L118:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 688, 4)))
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 60, 4)))
	if v681 == int32(0) {
		v1267 = v483
		goto L109
	} else {
		goto L183
	}
L119:
	;
	if v662 != 0 {
		goto L174
	} else {
		goto L175
	}
L120:
	;
	goto L119
L121:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 176, 4)))
	if v527 != 0 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v662 = int32(0)
	goto L120
L123:
	;
	v528 = int32(0)
	v533 = v527
	v534 = v528
	v536 = v528
	v537 = v528
	goto L126
L124:
	;
	goto L125
L125:
	;
	v643 = v518
	goto L168
L126:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 172, 4)))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540+v537<<(uint(int32(2))%32))), 0, 4)))
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 4, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 4, 4)))
	if v546 != 0 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	if v627 != 0 {
		v662 = v627
		goto L120
	} else {
		goto L166
	}
L128:
	;
	v550 = v534
	v551 = v546
	v552 = v536
	v554 = v545
	goto L131
L129:
	;
	v624 = v533
	v625 = v534
	v627 = v536
	goto L130
L130:
	;
	v632 = v537 + int32(1)
	if base.Ui32(v632) < base.Ui32(v624) {
		v533 = v624
		v534 = v625
		v536 = v627
		v537 = v632
		goto L126
	} else {
		goto L165
	}
L131:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 16, 4)))
	v560 = base.B2i32(v556 == int32(0)) | base.B2i32(v556 == v551)
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 16, 4)))
	switch v561 {
	case 0:
		goto L139
	case 1:
		goto L138
	case 2:
		goto L137
	case 3:
		goto L136
	case 4:
		goto L135
	default:
		v617 = v550
		v618 = v552
		goto L133
	}
L132:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 176, 4)))
	v624 = v621
	v625 = v617
	v627 = v618
	goto L130
L133:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 0, 4)))
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 4, 4)))
	if v620 != 0 {
		v550 = v617
		v551 = v620
		v552 = v618
		v554 = v619
		goto L131
	} else {
		goto L164
	}
L134:
	;
	v617 = v551
	v618 = v544
	goto L133
L135:
	;
	v602 = F__current_thd(m)
	mBase = m.M
	v603 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 1881, 1))))
	if v603&int32(2) == int32(0) {
		goto L154
	} else {
		goto L155
	}
L136:
	;
	if v560 == int32(0) {
		v617 = v550
		v618 = v552
		goto L133
	} else {
		goto L151
	}
L137:
	;
	if v560 == int32(0) {
		v617 = v550
		v618 = v552
		goto L133
	} else {
		goto L148
	}
L138:
	;
	if v560 == int32(0) {
		v617 = v550
		v618 = v552
		goto L133
	} else {
		goto L144
	}
L139:
	;
	if v560 == int32(0) {
		v617 = v550
		v618 = v552
		goto L133
	} else {
		goto L140
	}
L140:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 8, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 8, 4)))
	if v564 != v565 {
		v617 = v550
		v618 = v552
		goto L133
	} else {
		goto L141
	}
L141:
	;
	if v550 == int32(0) {
		goto L134
	} else {
		goto L142
	}
L142:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 16, 4)))
	if int32(0) < v569 {
		goto L134
	} else {
		goto L143
	}
L143:
	;
	v617 = v550
	v618 = v552
	goto L133
L144:
	;
	v574 = F_strcmp(m, v551, v510)
	mBase = m.M
	if v574 != 0 {
		v617 = v550
		v618 = v552
		goto L133
	} else {
		goto L145
	}
L145:
	;
	if v550 == int32(0) {
		goto L134
	} else {
		goto L146
	}
L146:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 16, 4)))
	if int32(1) < v577 {
		goto L134
	} else {
		goto L147
	}
L147:
	;
	v617 = v550
	v618 = v552
	goto L133
L148:
	;
	if v550 != 0 {
		v617 = v550
		v618 = v552
		goto L133
	} else {
		goto L149
	}
L149:
	;
	v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))))
	v585 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 1, 1))))
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 12, 4)))
	if base.B2i32(v582 == int32(48))&base.B2i32(v585 == int32(49))|base.B2i32(v589 == int32(1)) != 0 {
		goto L134
	} else {
		goto L150
	}
L150:
	;
	v617 = v550
	v618 = v552
	goto L133
L151:
	;
	if v550 != 0 {
		v617 = v550
		v618 = v552
		goto L133
	} else {
		goto L152
	}
L152:
	;
	v595 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))))
	v598 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 1, 1))))
	if base.B2i32(v595 == int32(48))&base.B2i32(v598 == int32(50)) != 0 {
		goto L134
	} else {
		goto L153
	}
L153:
	;
	v617 = v550
	v618 = v552
	goto L133
L154:
	;
	v608 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))))
	if v608 == int32(48) {
		goto L157
	} else {
		goto L158
	}
L155:
	;
	goto L156
L156:
	;
	if v550 != 0 {
		v617 = v550
		v618 = v552
		goto L133
	} else {
		goto L163
	}
L157:
	;
	v611 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 1, 1))))
	if v611 < int32(51) {
		v617 = v550
		v618 = v552
		goto L133
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	if v550 != 0 {
		v617 = v550
		v618 = v552
		goto L133
	} else {
		goto L161
	}
L160:
	;
	goto L159
L161:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 12, 4)))
	if v614 == int32(2) {
		goto L134
	} else {
		goto L162
	}
L162:
	;
	v617 = v550
	v618 = v552
	goto L133
L163:
	;
	goto L134
L164:
	;
	goto L132
L165:
	;
	goto L127
L166:
	;
	goto L125
L167:
	;
	goto L122
L168:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 252, 4)))
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 36, 4)))
	if v652 != int32(1) {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	if v653 != 0 {
		v518 = v653
		goto L121
	} else {
		goto L173
	}
L170:
	;
	goto L169
L171:
	;
	if v653 != 0 {
		v643 = v653
		goto L168
	} else {
		goto L172
	}
L172:
	;
	goto L167
L173:
	;
	goto L167
L174:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 688, 4)))
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 80, 4)))
	if v667 != 0 {
		v959 = v662
		v961 = v667
		goto L113
	} else {
		goto L177
	}
L175:
	;
	goto L176
L176:
	;
	goto L178
L177:
	;
	goto L176
L178:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 8, 4)))
	v672 = F_alloc_root(m, v670, int32(300))
	mBase = m.M
	v673 = m.ExcPending
	if v673 != 0 {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	m.ExcPending = 0
	m.G0 = v488
	F__ZSt9terminatev(m)
	mBase = m.M
	v679 = m.ExcPending
	if v679 != 0 {
		goto L12
	} else {
		goto L182
	}
L181:
	;
	goto L115
L182:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L183:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 44, 4)))
	if v684 == int32(0) {
		v1267 = v483
		goto L109
	} else {
		goto L184
	}
L184:
	;
	v692 = v684
	v698 = v483
	v700 = v483
	goto L185
L185:
	;
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 288, 4)))
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 12, 4)))
	if base.Ui32(v726) <= base.Ui32(int32(1)) {
		goto L187
	} else {
		goto L188
	}
L186:
	;
	v921 = v887
	v923 = v888
	goto L114
L187:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 28, 4)))
	v737 = v729
	goto L192
L188:
	;
	v887 = v698
	v888 = v700
	goto L189
L189:
	;
	if v725 != 0 {
		v692 = v725
		v698 = v887
		v700 = v888
		goto L185
	} else {
		goto L251
	}
L190:
	;
	if v881 != 0 {
		goto L245
	} else {
		goto L246
	}
L191:
	;
	goto L190
L192:
	;
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 176, 4)))
	if v746 != 0 {
		goto L194
	} else {
		goto L195
	}
L193:
	;
	v881 = int32(0)
	goto L191
L194:
	;
	v747 = int32(0)
	v752 = v746
	v753 = v747
	v755 = v747
	v756 = v747
	goto L197
L195:
	;
	goto L196
L196:
	;
	v862 = v737
	goto L239
L197:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 172, 4)))
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759+v756<<(uint(int32(2))%32))), 0, 4)))
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 4, 4)))
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 4, 4)))
	if v765 != 0 {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	if v846 != 0 {
		v881 = v846
		goto L191
	} else {
		goto L237
	}
L199:
	;
	v769 = v753
	v770 = v765
	v771 = v755
	v773 = v764
	goto L202
L200:
	;
	v843 = v752
	v844 = v753
	v846 = v755
	goto L201
L201:
	;
	v851 = v756 + int32(1)
	if base.Ui32(v851) < base.Ui32(v843) {
		v752 = v843
		v753 = v844
		v755 = v846
		v756 = v851
		goto L197
	} else {
		goto L236
	}
L202:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 16, 4)))
	v779 = base.B2i32(v775 == int32(0)) | base.B2i32(v775 == v770)
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 16, 4)))
	switch v780 {
	case 0:
		goto L210
	case 1:
		goto L209
	case 2:
		goto L208
	case 3:
		goto L207
	case 4:
		goto L206
	default:
		v836 = v769
		v837 = v771
		goto L204
	}
L203:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 176, 4)))
	v843 = v840
	v844 = v836
	v846 = v837
	goto L201
L204:
	;
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 0, 4)))
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 4, 4)))
	if v839 != 0 {
		v769 = v836
		v770 = v839
		v771 = v837
		v773 = v838
		goto L202
	} else {
		goto L235
	}
L205:
	;
	v836 = v770
	v837 = v763
	goto L204
L206:
	;
	v821 = F__current_thd(m)
	mBase = m.M
	v822 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 1881, 1))))
	if v822&int32(2) == int32(0) {
		goto L225
	} else {
		goto L226
	}
L207:
	;
	if v779 == int32(0) {
		v836 = v769
		v837 = v771
		goto L204
	} else {
		goto L222
	}
L208:
	;
	if v779 == int32(0) {
		v836 = v769
		v837 = v771
		goto L204
	} else {
		goto L219
	}
L209:
	;
	if v779 == int32(0) {
		v836 = v769
		v837 = v771
		goto L204
	} else {
		goto L215
	}
L210:
	;
	if v779 == int32(0) {
		v836 = v769
		v837 = v771
		goto L204
	} else {
		goto L211
	}
L211:
	;
	v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 8, 4)))
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 8, 4)))
	if v783 != v784 {
		v836 = v769
		v837 = v771
		goto L204
	} else {
		goto L212
	}
L212:
	;
	if v769 == int32(0) {
		goto L205
	} else {
		goto L213
	}
L213:
	;
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 16, 4)))
	if int32(0) < v788 {
		goto L205
	} else {
		goto L214
	}
L214:
	;
	v836 = v769
	v837 = v771
	goto L204
L215:
	;
	v793 = F_strcmp(m, v770, v692)
	mBase = m.M
	if v793 != 0 {
		v836 = v769
		v837 = v771
		goto L204
	} else {
		goto L216
	}
L216:
	;
	if v769 == int32(0) {
		goto L205
	} else {
		goto L217
	}
L217:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 16, 4)))
	if int32(1) < v796 {
		goto L205
	} else {
		goto L218
	}
L218:
	;
	v836 = v769
	v837 = v771
	goto L204
L219:
	;
	if v769 != 0 {
		v836 = v769
		v837 = v771
		goto L204
	} else {
		goto L220
	}
L220:
	;
	v801 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 1))))
	v804 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1, 1))))
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 12, 4)))
	if base.B2i32(v801 == int32(48))&base.B2i32(v804 == int32(49))|base.B2i32(v808 == int32(1)) != 0 {
		goto L205
	} else {
		goto L221
	}
L221:
	;
	v836 = v769
	v837 = v771
	goto L204
L222:
	;
	if v769 != 0 {
		v836 = v769
		v837 = v771
		goto L204
	} else {
		goto L223
	}
L223:
	;
	v814 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 1))))
	v817 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1, 1))))
	if base.B2i32(v814 == int32(48))&base.B2i32(v817 == int32(50)) != 0 {
		goto L205
	} else {
		goto L224
	}
L224:
	;
	v836 = v769
	v837 = v771
	goto L204
L225:
	;
	v827 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 1))))
	if v827 == int32(48) {
		goto L228
	} else {
		goto L229
	}
L226:
	;
	goto L227
L227:
	;
	if v769 != 0 {
		v836 = v769
		v837 = v771
		goto L204
	} else {
		goto L234
	}
L228:
	;
	v830 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 1, 1))))
	if v830 < int32(51) {
		v836 = v769
		v837 = v771
		goto L204
	} else {
		goto L231
	}
L229:
	;
	goto L230
L230:
	;
	if v769 != 0 {
		v836 = v769
		v837 = v771
		goto L204
	} else {
		goto L232
	}
L231:
	;
	goto L230
L232:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 12, 4)))
	if v833 == int32(2) {
		goto L205
	} else {
		goto L233
	}
L233:
	;
	v836 = v769
	v837 = v771
	goto L204
L234:
	;
	goto L205
L235:
	;
	goto L203
L236:
	;
	goto L198
L237:
	;
	goto L196
L238:
	;
	goto L193
L239:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 252, 4)))
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 36, 4)))
	if v871 != int32(1) {
		goto L241
	} else {
		goto L242
	}
L240:
	;
	if v872 != 0 {
		v737 = v872
		goto L192
	} else {
		goto L244
	}
L241:
	;
	goto L240
L242:
	;
	if v872 != 0 {
		v862 = v872
		goto L239
	} else {
		goto L243
	}
L243:
	;
	goto L238
L244:
	;
	goto L238
L245:
	;
	v885 = v692
	goto L247
L246:
	;
	v885 = v700
	goto L247
L247:
	;
	if v881 != 0 {
		goto L248
	} else {
		goto L249
	}
L248:
	;
	v886 = v881
	goto L250
L249:
	;
	v886 = v698
	goto L250
L250:
	;
	v887 = v886
	v888 = v885
	goto L189
L251:
	;
	goto L186
L252:
	;
	v892 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 8, 8))) = v892
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 8, 4)))
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 20, 4))) = int32(2)
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 24, 4))) = v899
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 16, 4))) = v896
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 688, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 64, 4)))
	v908 = F__ZN13Sql_conditionC2EP11st_mem_rootRK22Sql_condition_identityPKcm(m, v672, v895, v488+int32(8), v496+int32(18), v907)
	mBase = m.M
	v909 = m.ExcPending
	if v909 != 0 {
		goto L12
	} else {
		goto L253
	}
L253:
	;
	v921 = v662
	v923 = v672
	goto L114
L254:
	;
	v1267 = v483
	goto L109
L255:
	;
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 40, 4)))
	v995 = v989
	v996 = v986
	goto L256
L256:
	;
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995)), 0, 4)))
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 56, 4)))
	if v959 != v1029 {
		goto L258
	} else {
		goto L259
	}
L257:
	;
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 688, 4)))
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1035)), 44, 4)))
	if v1036 != 0 {
		goto L262
	} else {
		goto L263
	}
L258:
	;
	v1034 = v996 - int32(1)
	if v1034 != 0 {
		v995 = v995 + int32(4)
		v996 = v1034
		goto L256
	} else {
		goto L261
	}
L259:
	;
	goto L260
L260:
	;
	goto L257
L261:
	;
	v1267 = v483
	goto L109
L262:
	;
	v1037 = m.G0
	v1043 = v1036
	goto L265
L263:
	;
	goto L264
L264:
	;
	v1142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 56, 4)))
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1142)), 0, 4)))
	if v1143 == int32(1) {
		goto L277
	} else {
		goto L278
	}
L265:
	;
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 288, 4)))
	goto L267
L266:
	;
	goto L264
L267:
	;
	v1078 = F_alloc_root(m, v1035, int32(8))
	mBase = m.M
	v1079 = m.ExcPending
	if v1079 != 0 {
		goto L269
	} else {
		goto L270
	}
L268:
	;
	if v1078 == int32(0) {
		goto L273
	} else {
		goto L274
	}
L269:
	;
	m.ExcPending = 0
	m.G0 = v1037
	F__ZSt9terminatev(m)
	mBase = m.M
	v1085 = m.ExcPending
	if v1085 != 0 {
		goto L12
	} else {
		goto L271
	}
L270:
	;
	goto L268
L271:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L272:
	;
	if v1076 != 0 {
		v1043 = v1076
		goto L265
	} else {
		goto L276
	}
L273:
	;
	v1088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1035)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 0, 4))) = int32(0)
	goto L272
L274:
	;
	goto L275
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 4, 4))) = v1043
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 0, 4))) = int32(18586424)
	v1094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1035)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 0, 4))) = v1078
	v1096 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1035)), 100, 4)))
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1096)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1035)), 100, 4))) = v1097
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1035)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1035)), 104, 4))) = v1099 + int32(1)
	goto L272
L276:
	;
	goto L266
L277:
	;
	v1146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
	v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 20, 4)))
	v1148 = m.T0[v1147].(func(*base.Module, int32) int32)(m, v341)
	mBase = m.M
	v1149 = m.ExcPending
	if v1149 != 0 {
		goto L12
	} else {
		goto L280
	}
L278:
	;
	v1150 = int32(0)
	goto L279
L279:
	;
	v1151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 1))))
	if v1151 == int32(1) {
		goto L281
	} else {
		goto L282
	}
L280:
	;
	v1150 = v1148
	goto L279
L281:
	;
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1212, 4)))
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 0, 4)))
	v1156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1155)), 52, 4)))
	m.T0[v1156].(func(*base.Module, int32, int32))(m, v1154, l1)
	mBase = m.M
	v1158 = m.ExcPending
	if v1158 != 0 {
		goto L12
	} else {
		goto L284
	}
L282:
	;
	goto L283
L283:
	;
	v1160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v1161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 556, 4)))
	if v1161 == int32(5) {
		goto L285
	} else {
		goto L286
	}
L284:
	;
	goto L283
L285:
	;
	v1164 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 544, 8))) = v1164
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 8, 8))) = v1164
	v1168 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 17, 2))) = uint16(v1168)
	v1170 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 564, 1))))
	if v1170 == v1168 {
		goto L289
	} else {
		goto L290
	}
L286:
	;
	goto L287
L287:
	;
	v1187 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10464, 1))) = uint8(v1187)
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	if v1189 == int32(2) {
		goto L295
	} else {
		goto L296
	}
L288:
	;
	goto L287
L289:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 536, 8))) = int64(0)
	goto L291
L290:
	;
	goto L291
L291:
	;
	v1177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 688, 4)))
	v1178 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1177)), 80, 4))) = v1178
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 16, 1))) = uint8(v1178)
	v1182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 560, 4)))
	v1184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 564, 1))))
	if v1184 != 0 {
		goto L292
	} else {
		goto L293
	}
L292:
	;
	v1185 = v1182
	goto L294
L293:
	;
	v1185 = v1178
	goto L294
L294:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 556, 4))) = v1185
	goto L288
L295:
	;
	F__ZN3THD12reset_killedEv(m, l1)
	mBase = m.M
	v1193 = m.ExcPending
	if v1193 != 0 {
		goto L12
	} else {
		goto L298
	}
L296:
	;
	goto L297
L297:
	;
	v1194 = m.G1
	v1197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1194+int32(368))), 0, 4)))
	goto L299
L298:
	;
	goto L297
L299:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 0, 4))) = int32(0)
	F__ZN3THD12reset_killedEv(m, l1)
	mBase = m.M
	v1201 = m.ExcPending
	if v1201 != 0 {
		goto L12
	} else {
		goto L300
	}
L300:
	;
	goto L301
L301:
	;
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 8, 4)))
	v1205 = F_alloc_root(m, v1203, int32(28))
	mBase = m.M
	v1206 = m.ExcPending
	if v1206 != 0 {
		goto L303
	} else {
		goto L304
	}
L302:
	;
	if v1205 != 0 {
		goto L306
	} else {
		goto L307
	}
L303:
	;
	m.ExcPending = 0
	m.G0 = v488
	F__ZSt9terminatev(m)
	mBase = m.M
	v1212 = m.ExcPending
	if v1212 != 0 {
		goto L12
	} else {
		goto L305
	}
L304:
	;
	goto L302
L305:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L306:
	;
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v1214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1205)), 16, 4))) = v1214
	v1216 = int32(0)
	base.Simd_p_fx0(m, v961, v1205)
	v1220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213)), 8, 4)))
	v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 268, 4)))
	v1222 = F_strdup_root(m, v1220, v1221)
	mBase = m.M
	v1223 = m.ExcPending
	if v1223 != 0 {
		goto L12
	} else {
		goto L309
	}
L307:
	;
	goto L308
L308:
	;
	goto L310
L309:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1205)), 20, 4))) = v1222
	v1225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 260, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1205)), 24, 4))) = v1225
	goto L308
L310:
	;
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v1229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1228)), 8, 4)))
	v1231 = F_alloc_root(m, v1229, int32(8))
	mBase = m.M
	v1232 = m.ExcPending
	if v1232 != 0 {
		goto L312
	} else {
		goto L313
	}
L311:
	;
	if v1231 != 0 {
		goto L315
	} else {
		goto L316
	}
L312:
	;
	m.ExcPending = 0
	m.G0 = v488
	F__ZSt9terminatev(m)
	mBase = m.M
	v1238 = m.ExcPending
	if v1238 != 0 {
		goto L12
	} else {
		goto L314
	}
L313:
	;
	goto L311
L314:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L315:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 4, 4))) = v1150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1231)), 0, 4))) = v1205
	goto L317
L316:
	;
	goto L317
L317:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 8, 4))) = v1231
	v1246 = F_insert_dynamic(m, v50+int32(68), v488+int32(8))
	mBase = m.M
	v1247 = m.ExcPending
	if v1247 != 0 {
		goto L12
	} else {
		goto L318
	}
L318:
	;
	v1248 = int32(1)
	v1249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(256))), 0, 4))) = v1249 + v1248
	v1267 = v1248
	goto L109
L319:
	;
	v1358 = v341
	v1360 = v1294
	v1363 = int32(1)
	goto L45
L320:
	;
	v1358 = v341
	v1360 = v1301
	v1363 = int32(1)
	goto L45
L321:
	;
	v1358 = v341
	v1360 = v1313
	v1363 = int32(0)
	goto L45
L322:
	;
	goto L323
L323:
	;
	v1347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10448, 1))))
	if v1347 != 0 {
		goto L324
	} else {
		goto L325
	}
L324:
	;
	v1358 = v341
	v1360 = v1313
	v1363 = int32(0)
	goto L45
L325:
	;
	goto L326
L326:
	;
	v1349 = int32(0)
	v1350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v1351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1350)), 5, 1))))
	if v1351 != int32(1) {
		v288 = v1349
		v314 = v434
		goto L43
	} else {
		goto L327
	}
L327:
	;
	v1358 = v341
	v1360 = v1313
	v1363 = v1349
	goto L45
L328:
	;
	F__ZN19Object_creation_ctx11restore_envEP3THDPS_(m, l1, v206)
	mBase = m.M
	v1394 = m.ExcPending
	if v1394 != 0 {
		goto L12
	} else {
		goto L331
	}
L329:
	;
	goto L330
L330:
	;
	v1396 = v41 + int32(200)
	v1398 = v41 + int32(180)
	v1399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1396)), 8, 4))) = v1399
	v1401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1396)), 4, 4))) = v1401
	v1403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1396)), 12, 4))) = v1403
	v1405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v1405
	v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v1407
	v1409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v1409
	goto L332
L331:
	;
	goto L330
L332:
	;
	v1411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v1412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	if v1412 == int32(2) {
		goto L335
	} else {
		goto L336
	}
L333:
	;
	v1427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 4))) = v1427
	v1429 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 172, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 8))) = v1429
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v227
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10192, 8))) = v226
	v1433 = int32(1728)
	v1435 = int32(140)
	v1434, v1434__h = base.Simd_p_fx142(m, l1, v41)
	v1439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1748, 1))))
	v1440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 160, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1748, 1))) = uint8(v1440)
	v1442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4))) = v1442&int32(-193) | v254&int32(192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 164, 4))) = v76
	base.Simd_p_v128_store(m, v41, v1435, v1434, v1434__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 160, 1))) = uint8(v1439)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 172, 4))) = v41 + int32(164)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10460, 1))) = uint8(v214)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1880, 8))) = v211
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4))) = v207
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 216, 4))) = v208
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4))) = v223
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4))) = v224
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v225
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4))) = v185
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 204, 4))) = v88
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(4)
	v1465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v1466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1465)), 88, 4)))
	if v1466 != 0 {
		goto L342
	} else {
		goto L343
	}
L334:
	;
	v1424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v1425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 256, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1424)), 8, 4))) = v1425
	goto L333
L335:
	;
	v1415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 6, 1))))
	if v1415 != int32(1) {
		goto L334
	} else {
		goto L338
	}
L336:
	;
	goto L337
L337:
	;
	v1418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 104, 4)))
	F__ZN11sp_rcontext11pop_cursorsEP3THDm(m, v1411, l1, v1418)
	mBase = m.M
	v1420 = m.ExcPending
	if v1420 != 0 {
		goto L12
	} else {
		goto L339
	}
L338:
	;
	goto L337
L339:
	;
	v1421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	if v1421 != int32(2) {
		goto L333
	} else {
		goto L340
	}
L340:
	;
	goto L334
L341:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1471)), 0, 4))) = v1466
	v1473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 680, 4)))
	v1474 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 680, 4))) = v1473 - v1474
	if l2|v1363 != v1474 {
		goto L345
	} else {
		goto L346
	}
L342:
	;
	v1467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1465)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466)), 92, 4))) = v1467
	v1471 = v1467
	goto L341
L343:
	;
	goto L344
L344:
	;
	v1469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1465)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 684, 4))) = v1469
	v1471 = v1469
	goto L341
L345:
	;
	v1571 = int32(0)
	goto L28
L346:
	;
	goto L347
L347:
	;
	v1481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v1482 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1481)), 72, 8)))
	v1483 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 72, 8)))
	if v1482 == v1483 {
		v1571 = v1363
		goto L28
	} else {
		goto L348
	}
L348:
	;
	v1485 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10192, 8)))
	if v1482 != v1485 {
		goto L349
	} else {
		goto L350
	}
L349:
	;
	F__ZN12Warning_info5clearEy(m, v1481, v1485)
	mBase = m.M
	v1488 = m.ExcPending
	if v1488 != 0 {
		goto L12
	} else {
		goto L352
	}
L350:
	;
	v1490 = v1481
	goto L351
L351:
	;
	F__ZN12Warning_info19append_warning_infoEP3THDPKS_(m, v1490, l1, v94)
	mBase = m.M
	v1492 = m.ExcPending
	if v1492 != 0 {
		goto L12
	} else {
		goto L353
	}
L352:
	;
	v1489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v1490 = v1489
	goto L351
L353:
	;
	v1493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v1499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1493)), 96, 4)))
	v1500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1499)), 4, 4)))
	if v1500 != 0 {
		goto L355
	} else {
		goto L356
	}
L354:
	;
	if v1360 != 0 {
		v1571 = v1363
		goto L28
	} else {
		goto L368
	}
L355:
	;
	v1504 = v1500
	v1506 = v1499
	goto L358
L356:
	;
	goto L357
L357:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1493)), 100, 4))) = v1493 + int32(96)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1493)), 96, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1493)), 104, 4))) = int32(0)
	goto L354
L358:
	;
	v1509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1504)), 292, 4)))
	v1510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1504)), 288, 4)))
	if v1510 != 0 {
		goto L361
	} else {
		goto L362
	}
L359:
	;
	goto L357
L360:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1509)), 0, 4))) = v1510
	v1514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1493)), 36, 4)))
	v1515 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1493)), 36, 4))) = v1514 - v1515
	v1518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1504)), 12, 4)))
	v1521 = v1493 + int32(48) + v1518<<(uint(int32(2))%32)
	v1522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1521)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1521)), 0, 4))) = v1522 - v1515
	v1526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1493)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1493)), 60, 4))) = v1526 - v1515
	v1530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1493)), 80, 4)))
	if v1530 == v1504 {
		goto L364
	} else {
		goto L365
	}
L361:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1510)), 292, 4))) = v1509
	goto L360
L362:
	;
	goto L363
L363:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1493)), 40, 4))) = v1509
	goto L360
L364:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1493)), 80, 4))) = int32(0)
	goto L366
L365:
	;
	goto L366
L366:
	;
	v1534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1506)), 0, 4)))
	v1535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1534)), 4, 4)))
	if v1535 != 0 {
		v1504 = v1535
		v1506 = v1534
		goto L358
	} else {
		goto L367
	}
L367:
	;
	goto L359
L368:
	;
	v1549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v1550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1549)), 12, 4)))
	v1551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1550)), 376, 4)))
	v1552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 32, 4)))
	v1553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
	if v1553 != 0 {
		goto L369
	} else {
		goto L370
	}
L369:
	;
	v1555 = v1553
	goto L371
L370:
	;
	v1555 = int32(8580897)
	goto L371
L371:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v1555
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v1552
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(0), int32(4094), v1551, v41)
	mBase = m.M
	v1561 = m.ExcPending
	if v1561 != 0 {
		goto L12
	} else {
		goto L372
	}
L372:
	;
	v1571 = v1363
	goto L28
L373:
	;
	v1607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	if v1607 == int32(12) {
		v1730 = v1603
		goto L5
	} else {
		goto L374
	}
L374:
	;
	v1610 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 264, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 8))) = v1610
	v1615 = F__Z15mysql_change_dbP3THDRK25st_mysql_const_lex_stringb(m, l1, v41+int32(16), int32(1))
	mBase = m.M
	v1616 = m.ExcPending
	if v1616 != 0 {
		goto L12
	} else {
		goto L375
	}
L375:
	;
	goto L11
L376:
	;
	{
		m.ExcTag = uint32(v1655)
		m.ExcVals[0] = uint64(v1656)
		m.ExcPending = 1
	}
	goto L8
L377:
	;
	v1707 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 160, 1))) = uint8(v1707)
	goto L380
L378:
	;
	goto L379
L379:
	;
	v1720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 176, 4)))
	v1721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 172, 4)))
	if v1721 != 0 {
		goto L386
	} else {
		goto L387
	}
L380:
	;
	v1709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 144, 4)))
	F_my_free(m, v1709)
	mBase = m.M
	v1711 = m.ExcPending
	if v1711 != 0 {
		goto L382
	} else {
		goto L383
	}
L381:
	;
	goto L379
L382:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v1719 = m.ExcPending
	if v1719 != 0 {
		goto L384
	} else {
		goto L385
	}
L383:
	;
	goto L381
L384:
	;
	return int32(0)
L385:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L386:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1721)), 0, 4))) = v1720
	goto L388
L387:
	;
	goto L388
L388:
	;
	if v1720 != 0 {
		goto L389
	} else {
		goto L390
	}
L389:
	;
	v1723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 172, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 4, 4))) = v1723
	goto L391
L390:
	;
	goto L391
L391:
	;
	{
		m.ExcTag = uint32(v1700)
		m.ExcVals[0] = uint64(v1701)
		m.ExcPending = 1
	}
	goto L384
L392:
	;
	v1736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1735)), 2552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1735)), 2552, 4))) = v1736 - int32(1)
	goto L394
L393:
	;
	goto L394
L394:
	;
	v1740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1740)), 500, 4))) = l0
	v1746 = v1730
	goto L4
L395:
	;
	v1782 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 160, 1))))
	if v1782 == int32(1) {
		goto L396
	} else {
		goto L397
	}
L396:
	;
	v1785 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 160, 1))) = uint8(v1785)
	goto L399
L397:
	;
	goto L398
L398:
	;
	v1796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 176, 4)))
	v1797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 172, 4)))
	if v1797 != 0 {
		goto L404
	} else {
		goto L405
	}
L399:
	;
	v1787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 144, 4)))
	F_my_free(m, v1787)
	mBase = m.M
	v1789 = m.ExcPending
	if v1789 != 0 {
		goto L401
	} else {
		goto L402
	}
L400:
	;
	goto L398
L401:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v1795 = m.ExcPending
	if v1795 != 0 {
		goto L384
	} else {
		goto L403
	}
L402:
	;
	goto L400
L403:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L404:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1797)), 0, 4))) = v1796
	goto L406
L405:
	;
	goto L406
L406:
	;
	if v1796 != 0 {
		goto L407
	} else {
		goto L408
	}
L407:
	;
	v1799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 172, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1796)), 4, 4))) = v1799
	goto L409
L408:
	;
	goto L409
L409:
	;
	m.G0 = v41 + int32(480)
	return v1746
}
func F__ZN7sp_headC2EP11st_mem_rootP10sp_packagePK10Sp_handler22enum_sp_aggregate_typeyRK8Sql_path(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v20 int32
	_ = v20
	var v25 int64
	_ = v25
	var v32 int32
	_ = v32
	var v34, v34__h uint64
	_, _ = v34, v34__h
	var v36, v36__h uint64
	_, _ = v36, v36__h
	var v72 int64
	_ = v72
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v108 int64
	_ = v108
	var v114, v114__h uint64
	_, _ = v114, v114__h
	var v118 int64
	_ = v118
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140, v140__h uint64
	_, _ = v140, v140__h
	var v148, v148__h uint64
	_, _ = v148, v148__h
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173, v173__h uint64
	_, _ = v173, v173__h
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int64
	_ = v251
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int64
	_ = v266
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v282 int64
	_ = v282
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v299 int64
	_ = v299
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v316 int32
	_ = v316
	var v317 int64
	_ = v317
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v335 int32
	_ = v335
	var v336 int64
	_ = v336
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v356, v356__h uint64
	_, _ = v356, v356__h
	var v364 int32
	_ = v364
	var v377 int32
	_ = v377
	var v384 int32
	_ = v384
	var v394 int64
	_ = v394
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v418 int32
	_ = v418
	var v428 int32
	_ = v428
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v470 int32
	_ = v470
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v506 int32
	_ = v506
	var v507 int64
	_ = v507
	var v511 int32
	_ = v511
	var v517 int32
	_ = v517
	var v529 int32
	_ = v529
	var v530 int64
	_ = v530
	var v534 int32
	_ = v534
	var v542 int32
	_ = v542
	v8 = int32(0)
	v12, v12__h = 0x0, 0x0
	v20 = m.G0
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 2))) = uint16(v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(1)
	v25 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 8))) = v25
	base.Simd_p_v128_store(m, l0, int32(20), v12, v12__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16769920)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v34, v34__h = base.Simd_p_v128_load_rng(m, l1, int32(16), int32(0), int32(32))
	v36, v36__h = base.Simd_p_v128_load_nc(m, l1, v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = int32(18769668)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = l2
	base.Simd_p_v128_store(m, l0, int32(96), v12, v12__h)
	base.Simd_p_v128_store(m, l0, int32(36), v36, v36__h)
	base.Simd_p_v128_store(m, l0, int32(52), v34, v34__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v32
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 8))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v8
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 122, 1))) = uint8(v8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 2))) = uint16(v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8))) = v25
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v8)
	v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8))) = v72
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 1))) = uint8(v8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 8))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4))) = v8
	base.Simd_p_v128_store(m, l0, int32(184), v12, v12__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = l0 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = int32(18586424)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))) = uint8(v8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 8))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = v8
	base.Simd_p_v128_store(m, l0, int32(232), v12, v12__h)
	base.Simd_p_v128_store(m, l0, int32(216), v12, v12__h)
	v101 = l0 + int32(252)
	base.MemoryFill(m, v101, v8, int32(132))
	goto L1
L1:
	;
	v105 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))) = uint8(v105)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8))) = l5
	v108 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 8))) = v108
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 457, 8))) = v108
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 8))) = v108
	v114, v114__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(480), v114, v114__h)
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 428, 8))) = v118
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 420, 8))) = v118
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 412, 8))) = v118
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 8))) = v118
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 8))) = v118
	goto L2
L2:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414876, 0, 4)))
	v127 = l0 + int32(508)
	v128 = int32(0)
	v136 = F_my_hash_init2(m, v125, v127, v128, int32(18521900), v128, v128, v128, int32(10134), v128, v128)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	return l0
L4:
	;
	v529 = int32(m.ExcTag)
	v530 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	goto L81
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4))) = int32(0)
	v140, v140__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(2296), v140, v140__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2320, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4))) = l0 + int32(584)
	v148, v148__h = 0x0, 0x11b9b3800000000
	base.Simd_p_v128_store(m, l0, int32(572), v148, v148__h)
	goto L6
L6:
	;
	v152 = l0 + int32(36)
	v154 = F_alloc_root(m, v152, int32(276))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L11
L8:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L4
	} else {
		goto L10
	}
L9:
	;
	goto L7
L10:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L11:
	;
	if v154 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L3
L13:
	;
	v506 = int32(m.ExcTag)
	v507 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v20
	goto L76
L14:
	;
	v162 = m.G0
	v163 = int32(0)
	v166 = int32(16)
	v169 = F_init_dynamic_array2(m, v163, v154, int32(4), v163, v166, v166, v163)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v377 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2344, 4))) = v377
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2332, 4))) = v377
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2328, 4))) = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 4))) = v377
	v384 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2336, 4))) = v384
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2396, 4))) = v377
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2376, 4))) = v384
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2388, 4))) = v384
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2508, 4))) = v377
	v394 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2500, 8))) = v394
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2488, 8))) = v394
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2408, 8))) = v394
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2400, 4))) = v384
	v403 = l0 + int32(2336)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4))) = v403
	v406 = l0 + int32(2376)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2380, 4))) = v406
	v409 = l0 + int32(2388)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2392, 4))) = v409
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2512, 4))) = l0 + int32(2508)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2496, 4))) = l0 + int32(2492)
	v418 = l0 + int32(2400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2404, 4))) = v418
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v152
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v377
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4))) = l0
	v428 = l0 + int32(600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 8, 4))) = v377
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 1684, 4))) = v377
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 1688, 4))) = int32(8435145)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 8))) = v394
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 1297, 1))) = uint8(v377)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 1041, 1))) = uint8(v377)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 396, 1))) = uint8(v377)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 1712, 1))) = uint8(v377)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 1696, 8))) = v394
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 12, 1))) = uint8(v377)
	goto L72
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 52, 4))) = int32(0)
	v173, v173__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v154, int32(28), v173, v173__h)
	goto L18
L18:
	;
	v176 = int32(0)
	v178 = v154 + int32(60)
	v181 = int32(16)
	v184 = F_init_dynamic_array2(m, v176, v178, int32(4), v176, v181, v181, v176)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v348 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 208, 4))) = v348
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 56, 4))) = v348
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 44, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 272, 4))) = v348
	v356, v356__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v154, int32(252), v356, v356__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 268, 2))) = uint16(v348)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 220, 4))) = v348
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 204, 4))) = v235
	v364 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 200, 4))) = v364
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 216, 4))) = v238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 212, 4))) = v364
	goto L16
L20:
	;
	v335 = int32(m.ExcTag)
	v336 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v162
	goto L67
L21:
	;
	goto L22
L22:
	;
	v186 = int32(0)
	v188 = v154 + int32(88)
	v191 = int32(16)
	v194 = F_init_dynamic_array2(m, v186, v188, int32(4), v186, v191, v191, v186)
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L19
L24:
	;
	v316 = int32(m.ExcTag)
	v317 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v162
	goto L62
L25:
	;
	goto L26
L26:
	;
	v196 = int32(0)
	v198 = v154 + int32(116)
	v201 = int32(16)
	v204 = F_init_dynamic_array2(m, v196, v198, int32(4), v196, v201, v201, v196)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L23
L28:
	;
	v298 = int32(m.ExcTag)
	v299 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v162
	goto L57
L29:
	;
	goto L30
L30:
	;
	v206 = int32(0)
	v208 = v154 + int32(144)
	v209 = int32(16)
	v214 = F_init_dynamic_array2(m, v206, v208, v209, v206, v209, v209, v206)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L27
L32:
	;
	v281 = int32(m.ExcTag)
	v282 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v162
	goto L52
L33:
	;
	goto L34
L34:
	;
	v216 = int32(0)
	v218 = v154 + int32(172)
	v221 = int32(16)
	v224 = F_init_dynamic_array2(m, v216, v218, int32(4), v216, v221, v221, v216)
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L31
L36:
	;
	v265 = int32(m.ExcTag)
	v266 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v162
	goto L47
L37:
	;
	v226 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 220, 4))) = v226
	v228 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 200, 4))) = v228
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 208, 4))) = v226
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 212, 4))) = v228
	v235 = v154 + int32(200)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 204, 4))) = v235
	v238 = v154 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 216, 4))) = v238
	goto L38
L38:
	;
	v240 = int32(0)
	v245 = int32(16)
	v248 = F_init_dynamic_array2(m, v240, v154+int32(224), int32(4), v240, v245, v245, v240)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L35
L40:
	;
	v250 = int32(m.ExcTag)
	v251 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v162
	goto L42
L41:
	;
	goto L39
L42:
	;
	F_delete_dynamic(m, v218)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	{
		m.ExcTag = uint32(v250)
		m.ExcVals[0] = uint64(v251)
		m.ExcPending = 1
	}
	goto L36
L44:
	;
	m.ExcPending = 0
	m.G0 = v162
	F__ZSt9terminatev(m)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L36
	} else {
		goto L46
	}
L45:
	;
	goto L43
L46:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L47:
	;
	F_delete_dynamic(m, v208)
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	{
		m.ExcTag = uint32(v265)
		m.ExcVals[0] = uint64(v266)
		m.ExcPending = 1
	}
	goto L32
L49:
	;
	m.ExcPending = 0
	m.G0 = v162
	F__ZSt9terminatev(m)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L32
	} else {
		goto L51
	}
L50:
	;
	goto L48
L51:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L52:
	;
	F_delete_dynamic(m, v198)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	{
		m.ExcTag = uint32(v281)
		m.ExcVals[0] = uint64(v282)
		m.ExcPending = 1
	}
	goto L28
L54:
	;
	m.ExcPending = 0
	m.G0 = v162
	F__ZSt9terminatev(m)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L28
	} else {
		goto L56
	}
L55:
	;
	goto L53
L56:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L57:
	;
	F_delete_dynamic(m, v188)
	mBase = m.M
	v303 = m.ExcPending
	if v303 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	{
		m.ExcTag = uint32(v298)
		m.ExcVals[0] = uint64(v299)
		m.ExcPending = 1
	}
	goto L24
L59:
	;
	m.ExcPending = 0
	m.G0 = v162
	F__ZSt9terminatev(m)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L24
	} else {
		goto L61
	}
L60:
	;
	goto L58
L61:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L62:
	;
	F_delete_dynamic(m, v178)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	{
		m.ExcTag = uint32(v316)
		m.ExcVals[0] = uint64(v317)
		m.ExcPending = 1
	}
	goto L20
L64:
	;
	m.ExcPending = 0
	m.G0 = v162
	F__ZSt9terminatev(m)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L20
	} else {
		goto L66
	}
L65:
	;
	goto L63
L66:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L67:
	;
	F_delete_dynamic(m, v154)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	{
		m.ExcTag = uint32(v335)
		m.ExcVals[0] = uint64(v336)
		m.ExcPending = 1
	}
	goto L13
L69:
	;
	m.ExcPending = 0
	m.G0 = v162
	F__ZSt9terminatev(m)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L13
	} else {
		goto L71
	}
L70:
	;
	goto L68
L71:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L72:
	;
	v449 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2396, 4))) = v449
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2380, 4))) = v406
	v452 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2376, 4))) = v452
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 4))) = v449
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2408, 4))) = v449
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2392, 4))) = v409
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2388, 4))) = v452
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2404, 4))) = v418
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2400, 4))) = v452
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2344, 4))) = v449
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4))) = v403
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2336, 4))) = v452
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414876, 0, 4)))
	v478 = F_init_dynamic_array2(m, v470, l0+int32(2348), int32(4), v449, int32(16), int32(8), v449)
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L13
	} else {
		goto L73
	}
L73:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414876, 0, 4)))
	v484 = int32(0)
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	v493 = F_my_hash_init2(m, v481, l0+int32(2416), v484, v486, v484, v484, v484, int32(10227), v484, v484)
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L13
	} else {
		goto L74
	}
L74:
	;
	F__ZN8Sql_pathaSERKS_(m, v101, l6)
	mBase = m.M
	v496 = m.ExcPending
	if v496 != 0 {
		goto L13
	} else {
		goto L75
	}
L75:
	;
	goto L12
L76:
	;
	F_my_hash_free(m, v127)
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	{
		m.ExcTag = uint32(v506)
		m.ExcVals[0] = uint64(v507)
		m.ExcPending = 1
	}
	goto L4
L78:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L4
	} else {
		goto L80
	}
L79:
	;
	goto L77
L80:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L81:
	;
	F__ZN8Sql_path4freeEv(m, v101)
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	{
		m.ExcTag = uint32(v529)
		m.ExcVals[0] = uint64(v530)
		m.ExcPending = 1
	}
	goto L85
L83:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v542 = m.ExcPending
	if v542 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	goto L82
L85:
	;
	return int32(0)
L86:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
