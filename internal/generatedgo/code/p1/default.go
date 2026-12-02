package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_default_local_infile_end(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	if l0 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if int32(0) <= v3 {
			v7 = F_my_close(m, v3, int32(16))
			mBase = m.M
			v8 = m.ExcPending
			if v8 != 0 {
				return
			} else {
				F_my_free(m, l0)
				mBase = m.M
				v10 = m.ExcPending
				if v10 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			F_my_free(m, l0)
			mBase = m.M
			v10 = m.ExcPending
			if v10 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		return
	}
}
func F_search_default_file_with_ext(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v216 int32
	_ = v216
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v249 int32
	_ = v249
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v305 int32
	_ = v305
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v419 int32
	_ = v419
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v443 int32
	_ = v443
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v498 int32
	_ = v498
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v641 int32
	_ = v641
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v665 int32
	_ = v665
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v687 int32
	_ = v687
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v722 int32
	_ = v722
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v771 int32
	_ = v771
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v797 int32
	_ = v797
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v825 int32
	_ = v825
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v841 int32
	_ = v841
	var v843 int32
	_ = v843
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v879 int32
	_ = v879
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v895 int32
	_ = v895
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v934 int32
	_ = v934
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v955 int32
	_ = v955
	var v959 int32
	_ = v959
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1007 int32
	_ = v1007
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1020 int32
	_ = v1020
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1034 int32
	_ = v1034
	var v1040 int32
	_ = v1040
	var v1043 int32
	_ = v1043
	var v1044 int32
	_ = v1044
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1054 int32
	_ = v1054
	var v1056 int32
	_ = v1056
	var v1060 int32
	_ = v1060
	var v1091 int32
	_ = v1091
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1105 int32
	_ = v1105
	var v1106 int32
	_ = v1106
	var v1107 int32
	_ = v1107
	var v1111 int32
	_ = v1111
	var v1115 int32
	_ = v1115
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1141 int32
	_ = v1141
	var v1155 int32
	_ = v1155
	var v1163 int32
	_ = v1163
	var v1173 int32
	_ = v1173
	var v1177 int32
	_ = v1177
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1185 int32
	_ = v1185
	var v1189 int32
	_ = v1189
	var v1190 int32
	_ = v1190
	var v1198 int32
	_ = v1198
	var v1224 int32
	_ = v1224
	var v1225 int32
	_ = v1225
	var v1227 int32
	_ = v1227
	var v1239 int32
	_ = v1239
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1275 int32
	_ = v1275
	var v1278 int32
	_ = v1278
	var v1280 int32
	_ = v1280
	var v1282 int32
	_ = v1282
	var v1283 int32
	_ = v1283
	var v1284 int32
	_ = v1284
	var v1286 int32
	_ = v1286
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1295 int32
	_ = v1295
	var v1296 int32
	_ = v1296
	var v1300 int32
	_ = v1300
	var v1302 int32
	_ = v1302
	var v1307 int32
	_ = v1307
	var v1313 int32
	_ = v1313
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1345 int32
	_ = v1345
	var v1348 int32
	_ = v1348
	var v1350 int32
	_ = v1350
	var v1353 int32
	_ = v1353
	var v1357 int32
	_ = v1357
	var v1390 int32
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1393 int32
	_ = v1393
	var v1397 int32
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1402 int32
	_ = v1402
	var v1405 int32
	_ = v1405
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1409 int32
	_ = v1409
	var v1412 int32
	_ = v1412
	var v1413 int32
	_ = v1413
	var v1415 int32
	_ = v1415
	var v1418 int32
	_ = v1418
	var v1423 int32
	_ = v1423
	var v1425 int32
	_ = v1425
	var v1453 int32
	_ = v1453
	var v1457 int32
	_ = v1457
	var v1458 int32
	_ = v1458
	var v1460 int32
	_ = v1460
	var v1461 int32
	_ = v1461
	var v1466 int32
	_ = v1466
	var v1468 int32
	_ = v1468
	var v1470 int32
	_ = v1470
	var v1472 int32
	_ = v1472
	var v1474 int32
	_ = v1474
	var v1476 int32
	_ = v1476
	var v1478 int32
	_ = v1478
	var v1480 int32
	_ = v1480
	var v1482 int32
	_ = v1482
	var v1484 int32
	_ = v1484
	var v1491 int32
	_ = v1491
	var v1494 int32
	_ = v1494
	var v1496 int32
	_ = v1496
	var v1499 int32
	_ = v1499
	var v1529 int32
	_ = v1529
	var v1562 int32
	_ = v1562
	var v1565 int32
	_ = v1565
	var v1566 int32
	_ = v1566
	var v1570 int32
	_ = v1570
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1581 int32
	_ = v1581
	var v1582 int32
	_ = v1582
	var v1590 int32
	_ = v1590
	var v1591 int32
	_ = v1591
	var v1626 int32
	_ = v1626
	var v1627 int32
	_ = v1627
	var v1628 int32
	_ = v1628
	var v1660 int32
	_ = v1660
	var v1661 int32
	_ = v1661
	var v1664 int32
	_ = v1664
	var v1666 int32
	_ = v1666
	var v1698 int32
	_ = v1698
	var v1701 int32
	_ = v1701
	var v1703 int32
	_ = v1703
	var v1706 int32
	_ = v1706
	v6 = int32(0)
	v32 = m.G0
	v34 = v32 - int32(13488)
	m.G0 = v34
	if l1 == v6 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v34 + int32(13488)
	return v1706
L2:
	;
	v115 = v34 + int32(12960)
	v118 = int32(8951523)
	v121 = F_fn_format(m, v115, v115, v118, v118, int32(4))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L30
	} else {
		goto L31
	}
L3:
	;
	v112 = F___stpcpy(m, v34+int32(12960), l3)
	mBase = m.M
	goto L29
L4:
	;
	v38 = F_strlen(m, l3)
	mBase = m.M
	if base.Ui32(v38) <= base.Ui32(int32(508)) {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v42 = F_strlen(m, l1)
	mBase = m.M
	v43 = F_strlen(m, l3)
	mBase = m.M
	if base.Ui32(int32(508)) < base.Ui32(v42+v43) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v1706 = int32(0)
	goto L1
L8:
	;
	v1706 = int32(0)
	goto L1
L9:
	;
	goto L10
L10:
	;
	v49 = v34 + int32(12960)
	v53 = F_strmake(m, v49, l1, l1+int32(510)-l1)
	mBase = m.M
	if v53 == v49 {
		v67 = v53
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v68 == int32(126) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	goto L11
L13:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53-int32(1))), 0, 1))))
	if v57 == int32(0) {
		v67 = v53
		goto L12
	} else {
		goto L14
	}
L14:
	;
	if v57 == int32(47) {
		v67 = v53
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v62 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 2))) = uint16(v62)
	v67 = v53 + int32(1)
	goto L12
L16:
	;
	v71 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v71)
	v75 = v67 + int32(1)
	goto L18
L17:
	;
	v75 = v67
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 132, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 128, 4))) = l2
	v83 = m.G0
	v85 = v83 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4))) = v34 + int32(128)
	if l3 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L2
L20:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
	v88 = v75
	v89 = l3
	v90 = v87
	goto L23
L21:
	;
	v103 = v75
	goto L22
L22:
	;
	v108 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v108)
	goto L19
L23:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v93)
	if v93 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v103 = v88
	goto L22
L25:
	;
	v95 = int32(1)
	v88 = v88 + v95
	v89 = v89 + v95
	goto L23
L26:
	;
	goto L27
L27:
	;
	v100 = v90 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4))) = v100
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	if v102 != 0 {
		v89 = v102
		v90 = v100
		goto L23
	} else {
		goto L28
	}
L28:
	;
	goto L24
L29:
	;
	goto L2
L30:
	;
	return int32(0)
L31:
	;
	v130 = F_my_stat(m, v34+int32(12960), v34+int32(656), int32(0))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	if v130 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v1706 = int32(1)
	goto L1
L34:
	;
	goto L35
L35:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 680, 4)))
	if v135&int32(57346) != int32(32770) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v160 = int32(1)
	v163 = F_my_malloc(m, int32(8), int32(16))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L30
	} else {
		goto L42
	}
L37:
	;
	v143 = F_access(m, v34+int32(12960), int32(2))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L30
	} else {
		goto L39
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4))) = v34 + int32(12960)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v158 = F_fprintf(m, v156, int32(8937203), v34)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L30
	} else {
		goto L41
	}
L39:
	;
	if v143 == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v147 = m.G1
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	switch v148 - int32(63) {
	case 0, 6:
		goto L36
	default:
		goto L38
	}
L41:
	;
	v1706 = int32(0)
	goto L1
L42:
	;
	if v163 == int32(0) {
		v1706 = v160
		goto L1
	} else {
		goto L43
	}
L43:
	;
	v167 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4))) = v167
	v173 = F_my_fopen(m, v34+int32(12960), int32(67108864), v167)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L30
	} else {
		goto L44
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4))) = v173
	if v173 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	F_my_free(m, v163)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L30
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18996240, 0, 1))))
	if v184 != 0 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	v1706 = v160
	goto L1
L49:
	;
	v1698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	F_my_fclose(m, v1698, int32(0))
	mBase = m.M
	v1701 = m.ExcPending
	if v1701 != 0 {
		goto L30
	} else {
		goto L317
	}
L50:
	;
	v1660 = int32(0)
	v1661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	F_my_fclose(m, v1661, v1660)
	mBase = m.M
	v1664 = m.ExcPending
	if v1664 != 0 {
		goto L30
	} else {
		goto L315
	}
L51:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v187 = F_insert_dynamic(m, v185, int32(18539776))
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L30
	} else {
		goto L54
	}
L52:
	;
	v204 = v173
	goto L53
L53:
	;
	v205 = F_fgets(m, v34+int32(8864), int32(4095), v204)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L30
	} else {
		goto L60
	}
L54:
	;
	if v187 != 0 {
		goto L49
	} else {
		goto L55
	}
L55:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v192 = F_strdup_root(m, v189, v34+int32(12960))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L30
	} else {
		goto L56
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 656, 4))) = v192
	if v192 == int32(0) {
		goto L49
	} else {
		goto L57
	}
L57:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v200 = F_insert_dynamic(m, v197, v34+int32(656))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L30
	} else {
		goto L58
	}
L58:
	;
	if v200 != 0 {
		goto L49
	} else {
		goto L59
	}
L59:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v204 = v202
	goto L53
L60:
	;
	if v205 == int32(0) {
		goto L50
	} else {
		goto L61
	}
L61:
	;
	v210 = l4 + int32(1)
	v216 = v34 + int32(8864)
	v234 = v34 + int32(656) | int32(2)
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v249 = v6
	v267 = v6
	goto L62
L62:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v271 = v269 + int32(1)
	v276 = int32(-8864) - v34
	v277 = v34 + int32(8864)
	v280 = v34 + int32(8862)
	v281 = v216 | int32(8)
	v283 = v216 | int32(6)
	v290 = v216 | int32(9)
	v291 = v216 | int32(7)
	goto L64
L63:
	;
	goto L50
L64:
	;
	v305 = int32(1)
	v318 = v277 + v305
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))))
	v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v319)), 0, 1))))
	if v321&int32(8) != 0 {
		v276 = v276 - v305
		v277 = v318
		v280 = v280 + v305
		v281 = v281 + v305
		v283 = v283 + v305
		v290 = v290 + v305
		v291 = v291 + v305
		goto L64
	} else {
		goto L66
	}
L65:
	;
	v325 = v249 + int32(1)
	switch v319 - int32(33) {
	case 0, 30:
		goto L73
	case 1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29:
		goto L74
	case 2, 26:
		goto L67
	default:
		goto L75
	}
L66:
	;
	goto L65
L67:
	;
	v1626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v1627 = F_fgets(m, v34+int32(8864), int32(4095), v1626)
	mBase = m.M
	v1628 = m.ExcPending
	if v1628 != 0 {
		goto L30
	} else {
		goto L313
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 116, 4))) = v325
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 112, 4))) = v34 + int32(12960)
	v1590 = F_fprintf(m, v236, int32(8937749), v34+int32(112))
	mBase = m.M
	v1591 = m.ExcPending
	if v1591 != 0 {
		goto L30
	} else {
		goto L312
	}
L69:
	;
	v1107 = int32(0)
	v1111 = v1107
	v1115 = v1107
	v1116 = v277
	v1117 = v319
	goto L221
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 36, 4))) = v325
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 4))) = v34 + int32(12960)
	v1105 = F_fprintf(m, v236, int32(8937998), v34+int32(32))
	mBase = m.M
	v1106 = m.ExcPending
	if v1106 != 0 {
		goto L30
	} else {
		goto L220
	}
L71:
	;
	v1095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	v1096 = F_fgets(m, v34+int32(8864), int32(4095), v1095)
	mBase = m.M
	v1097 = m.ExcPending
	if v1097 != 0 {
		goto L30
	} else {
		goto L218
	}
L72:
	;
	v952 = int32(93)
	v953 = F___strchrnul(m, v318, v952)
	mBase = m.M
	v955 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v953)), 0, 1))))
	if v955 == v952 {
		goto L195
	} else {
		goto L196
	}
L73:
	;
	if base.Ui32(int32(9)) < base.Ui32(l4) {
		goto L78
	} else {
		goto L79
	}
L74:
	;
	switch v267 {
	case 0:
		goto L70
	default:
		goto L69
	case 2:
		v1091 = v267
		goto L71
	}
L75:
	;
	if v319 == int32(0) {
		goto L67
	} else {
		goto L76
	}
L76:
	;
	if v319 == int32(91) {
		goto L72
	} else {
		goto L77
	}
L77:
	;
	goto L74
L78:
	;
	v334 = F_strlen(m, v277)
	mBase = m.M
	v339 = v334 + v280
	goto L81
L79:
	;
	goto L80
L80:
	;
	v402 = v291
	v406 = v281
	v407 = v283
	v408 = v290
	goto L85
L81:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 1))))
	v369 = v339 - int32(1)
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+v271)), 0, 1))))
	if v371&int32(8) != 0 {
		v339 = v369
		goto L81
	} else {
		goto L83
	}
L82:
	;
	v376 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+int32(2))), 0, 1))) = uint8(v376)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 56, 4))) = v325
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 48, 4))) = v277
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 52, 4))) = v34 + int32(12960)
	v386 = F_fprintf(m, v236, int32(8937647), v34+int32(48))
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L30
	} else {
		goto L84
	}
L83:
	;
	goto L82
L84:
	;
	goto L67
L85:
	;
	v419 = int32(1)
	v428 = v402 + v419
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402-int32(6))), 0, 1))))
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v429)), 0, 1))))
	if v431&int32(8) != 0 {
		v402 = v428
		v406 = v406 + v419
		v407 = v407 + v419
		v408 = v408 + v419
		goto L85
	} else {
		goto L87
	}
L86:
	;
	v435 = v428 - int32(7)
	v436 = int32(15993820)
	goto L91
L87:
	;
	goto L86
L88:
	;
	v790 = int32(15993831)
	goto L168
L89:
	;
	if v477-v479 != 0 {
		goto L88
	} else {
		goto L104
	}
L91:
	;
	goto L92
L92:
	;
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 1))))
	if v443 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 1))))
	goto L89
L94:
	;
	v475 = v436
	v477 = int32(0)
	goto L93
L95:
	;
	goto L96
L96:
	;
	v451 = v435 + int32(1)
	v452 = v436
	v453 = int32(9)
	v454 = v443
	goto L98
L97:
	;
	v475 = v471
	v477 = v473
	goto L93
L98:
	;
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))))
	if v454 != v456 {
		v471 = v452
		v473 = v454
		goto L97
	} else {
		goto L100
	}
L99:
	;
	v471 = v465
	v473 = int32(0)
	goto L97
L100:
	;
	if v456 == int32(0) {
		v471 = v452
		v473 = v454
		goto L97
	} else {
		goto L101
	}
L101:
	;
	if v453 == int32(0) {
		v471 = v452
		v473 = v454
		goto L97
	} else {
		goto L102
	}
L102:
	;
	v462 = int32(1)
	v465 = v452 + v462
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 1))))
	if v466 != 0 {
		v451 = v451 + v462
		v452 = v465
		v453 = v453 - v462
		v454 = v466
		goto L98
	} else {
		goto L103
	}
L103:
	;
	goto L99
L104:
	;
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402+int32(4))), 0, 1))))
	v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v489)), 0, 1))))
	if v491&int32(8) == int32(0) {
		goto L88
	} else {
		goto L105
	}
L105:
	;
	v498 = v408
	goto L106
L106:
	;
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498+int32(2))), 0, 1))))
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v531)), 0, 1))))
	if v533&int32(8) != 0 {
		v498 = v498 + int32(1)
		goto L106
	} else {
		goto L108
	}
L107:
	;
	v537 = v498 + int32(2)
	v538 = F_strlen(m, v537)
	mBase = m.M
	v541 = v538 + v498
	goto L109
L108:
	;
	goto L107
L109:
	;
	v571 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 1))))
	v573 = v541 - int32(1)
	v575 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571+v271)), 0, 1))))
	if v575&int32(8) != 0 {
		v541 = v573
		goto L109
	} else {
		goto L111
	}
L110:
	;
	v579 = v573 + int32(2)
	v580 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 0, 1))) = uint8(v580)
	if base.Ui32(v579) <= base.Ui32(v537) {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	goto L110
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 104, 4))) = v325
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 96, 4))) = int32(15993820)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 100, 4))) = v34 + int32(12960)
	v592 = F_fprintf(m, v236, int32(8937872), v34+int32(96))
	mBase = m.M
	v593 = m.ExcPending
	if v593 != 0 {
		goto L30
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	if v319 == int32(63) {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	goto L49
L116:
	;
	v598 = int32(8192)
	goto L118
L117:
	;
	v598 = int32(8208)
	goto L118
L118:
	;
	v599 = F_my_dir(m, v537, v598)
	mBase = m.M
	v600 = m.ExcPending
	if v600 != 0 {
		goto L30
	} else {
		goto L119
	}
L119:
	;
	if v599 != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 4, 4)))
	if v601 != 0 {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	goto L122
L122:
	;
	if v319 != int32(63) {
		goto L49
	} else {
		goto L162
	}
L123:
	;
	v602 = int32(0)
	v605 = v602
	v606 = v602
	goto L126
L124:
	;
	goto L125
L125:
	;
	F_my_dirend(m, v599)
	mBase = m.M
	v771 = m.ExcPending
	if v771 != 0 {
		goto L30
	} else {
		goto L161
	}
L126:
	;
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 0, 4)))
	v636 = v635 + v605
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 0, 4)))
	v641 = F_strlen(m, v637)
	mBase = m.M
	v648 = v641 + int32(1)
	goto L130
L127:
	;
	goto L125
L128:
	;
	if v660 != 0 {
		goto L134
	} else {
		goto L135
	}
L129:
	;
	goto L128
L130:
	;
	v650 = int32(0)
	if v648 == v650 {
		v660 = v650
		goto L129
	} else {
		goto L132
	}
L131:
	;
	v660 = v655
	goto L129
L132:
	;
	v654 = v648 - int32(1)
	v655 = v654 + v637
	v656 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))))
	if v656 != int32(47) {
		v648 = v654
		goto L130
	} else {
		goto L133
	}
L133:
	;
	goto L131
L134:
	;
	v661 = v660
	goto L136
L135:
	;
	v661 = v637
	goto L136
L136:
	;
	v665 = F_strlen(m, v661)
	mBase = m.M
	v672 = v665 + int32(1)
	goto L139
L137:
	;
	if v684 != 0 {
		goto L143
	} else {
		goto L144
	}
L138:
	;
	goto L137
L139:
	;
	v674 = int32(0)
	if v672 == v674 {
		v684 = v674
		goto L138
	} else {
		goto L141
	}
L140:
	;
	v684 = v679
	goto L138
L141:
	;
	v678 = v672 - int32(1)
	v679 = v678 + v661
	v680 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 1))))
	if v680 != int32(46) {
		v672 = v678
		goto L139
	} else {
		goto L142
	}
L142:
	;
	goto L140
L143:
	;
	v687 = v684
	goto L145
L144:
	;
	v685 = F_strlen(m, v661)
	mBase = m.M
	goto L146
L145:
	;
	v691 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8609186, 0, 1))))
	v692 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687)), 0, 1))))
	if v692 == int32(0) {
		v715 = v691
		v716 = v692
		goto L148
	} else {
		goto L149
	}
L146:
	;
	v687 = v685 + v661
	goto L145
L147:
	;
	if v716-v715 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L148:
	;
	goto L147
L149:
	;
	if v691 != v692 {
		v715 = v691
		v716 = v692
		goto L148
	} else {
		goto L150
	}
L150:
	;
	v700 = v687 + int32(1)
	v701 = int32(8609187)
	goto L151
L151:
	;
	v704 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701)), 0, 1))))
	v705 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 1))))
	if v705 == int32(0) {
		v715 = v704
		v716 = v705
		goto L148
	} else {
		goto L153
	}
L152:
	;
	v715 = v704
	v716 = v705
	goto L148
L153:
	;
	v708 = int32(1)
	if v704 == v705 {
		v700 = v700 + v708
		v701 = v701 + v708
		goto L151
	} else {
		goto L154
	}
L154:
	;
	goto L152
L155:
	;
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 0, 4)))
	v725 = F_fn_format(m, v34+int32(144), v722, v537, int32(8951523), int32(68))
	mBase = m.M
	v726 = m.ExcPending
	if v726 != 0 {
		goto L30
	} else {
		goto L158
	}
L156:
	;
	goto L157
L157:
	;
	v736 = v606 + int32(1)
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 4, 4)))
	if base.Ui32(v736) < base.Ui32(v737) {
		v605 = v605 + int32(8)
		v606 = v736
		goto L126
	} else {
		goto L160
	}
L158:
	;
	v727 = int32(8951523)
	v731 = F_search_default_file_with_ext(m, l0, v727, v727, v34+int32(144), v210)
	mBase = m.M
	v732 = m.ExcPending
	if v732 != 0 {
		goto L30
	} else {
		goto L159
	}
L159:
	;
	goto L157
L160:
	;
	goto L127
L161:
	;
	goto L67
L162:
	;
	v774 = m.G1
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774+int32(368))), 0, 4)))
	goto L163
L163:
	;
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4)))
	if v778 == int32(2) {
		goto L67
	} else {
		goto L164
	}
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 80, 4))) = v498 + int32(2)
	F_my_error(m, int32(12), int32(4), v34+int32(80))
	mBase = m.M
	v789 = m.ExcPending
	if v789 != 0 {
		goto L30
	} else {
		goto L165
	}
L165:
	;
	goto L49
L166:
	;
	if v831-v833 != 0 {
		goto L67
	} else {
		goto L181
	}
L168:
	;
	goto L169
L169:
	;
	v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 1))))
	if v797 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	v833 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829)), 0, 1))))
	goto L166
L171:
	;
	v829 = v790
	v831 = int32(0)
	goto L170
L172:
	;
	goto L173
L173:
	;
	v805 = v435 + int32(1)
	v806 = v790
	v807 = int32(6)
	v808 = v797
	goto L175
L174:
	;
	v829 = v825
	v831 = v827
	goto L170
L175:
	;
	v810 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 1))))
	if v808 != v810 {
		v825 = v806
		v827 = v808
		goto L174
	} else {
		goto L177
	}
L176:
	;
	v825 = v819
	v827 = int32(0)
	goto L174
L177:
	;
	if v810 == int32(0) {
		v825 = v806
		v827 = v808
		goto L174
	} else {
		goto L178
	}
L178:
	;
	if v807 == int32(0) {
		v825 = v806
		v827 = v808
		goto L174
	} else {
		goto L179
	}
L179:
	;
	v816 = int32(1)
	v819 = v806 + v816
	v820 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 0, 1))))
	if v820 != 0 {
		v805 = v805 + v816
		v806 = v819
		v807 = v807 - v816
		v808 = v820
		goto L175
	} else {
		goto L180
	}
L180:
	;
	goto L176
L181:
	;
	v841 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 1))))
	v843 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v841)), 0, 1))))
	if v843&int32(8) == int32(0) {
		goto L67
	} else {
		goto L182
	}
L182:
	;
	v851 = v407
	v854 = v406
	goto L183
L183:
	;
	v879 = int32(1)
	v885 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851+int32(2))), 0, 1))))
	v887 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v885)), 0, 1))))
	if v887&int32(8) != 0 {
		v851 = v851 + v879
		v854 = v854 + v879
		goto L183
	} else {
		goto L185
	}
L184:
	;
	v891 = v851 + int32(2)
	v892 = F_strlen(m, v891)
	mBase = m.M
	v895 = v892 + v854
	goto L186
L185:
	;
	goto L184
L186:
	;
	v928 = v895 - int32(1)
	v929 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895-int32(2))), 0, 1))))
	v931 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v929)), 0, 1))))
	if v931&int32(8) != 0 {
		v895 = v928
		goto L186
	} else {
		goto L188
	}
L187:
	;
	v934 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 0, 1))) = uint8(v934)
	if base.Ui32(v928) <= base.Ui32(v891) {
		goto L189
	} else {
		goto L190
	}
L188:
	;
	goto L187
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 72, 4))) = v325
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 4))) = int32(15993831)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 68, 4))) = v34 + int32(12960)
	v946 = F_fprintf(m, v236, int32(8937872), v34-int32(-64))
	mBase = m.M
	v947 = m.ExcPending
	if v947 != 0 {
		goto L30
	} else {
		goto L192
	}
L190:
	;
	goto L191
L191:
	;
	v948 = int32(8951523)
	v950 = F_search_default_file_with_ext(m, l0, v948, v948, v891, v210)
	mBase = m.M
	v951 = m.ExcPending
	if v951 != 0 {
		goto L30
	} else {
		goto L193
	}
L192:
	;
	goto L49
L193:
	;
	goto L67
L194:
	;
	if v959 == int32(0) {
		goto L68
	} else {
		goto L198
	}
L195:
	;
	v959 = v953
	goto L197
L196:
	;
	v959 = int32(0)
	goto L197
L197:
	;
	goto L194
L198:
	;
	v966 = v959 + int32(1)
	v967 = v959 + v276
	goto L199
L199:
	;
	v996 = int32(1)
	v997 = v967 - v996
	v1001 = v966 - v996
	v1002 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966-int32(2))), 0, 1))))
	v1004 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v1002)), 0, 1))))
	if v1004&int32(8) != 0 {
		v966 = v1001
		v967 = v997
		goto L199
	} else {
		goto L201
	}
L200:
	;
	v1007 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001)), 0, 1))) = uint8(v1007)
	v1010 = v34 + int32(4768)
	v1011 = int32(4095)
	if base.Ui32(v1011) <= base.Ui32(v997) {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	goto L200
L202:
	;
	v1014 = v1011
	goto L204
L203:
	;
	v1014 = v997
	goto L204
L204:
	;
	if v1014 != 0 {
		goto L207
	} else {
		goto L208
	}
L205:
	;
	v1040 = int32(1)
	v1043 = v34 + int32(4768)
	v1044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1047 = m.G0
	v1048 = int32(16)
	v1049 = v1047 - v1048
	m.G0 = v1049
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 12, 4))) = v1043
	v1054 = F_strlen(m, v1043)
	mBase = m.M
	v1056 = F_find_type_eol(m, v1049+int32(12), v1044, v1040, v1054+v1043)
	mBase = m.M
	m.G0 = v1049 + v1048
	goto L214
L206:
	;
	goto L205
L207:
	;
	v1016 = v1010
	v1017 = v318
	v1018 = v1014
	goto L210
L208:
	;
	v1030 = v1010
	goto L209
L209:
	;
	v1034 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 1))) = uint8(v1034)
	goto L206
L210:
	;
	v1020 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1017)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1016)), 0, 1))) = uint8(v1020)
	if v1020 == int32(0) {
		goto L206
	} else {
		goto L212
	}
L211:
	;
	v1030 = v1025
	goto L209
L212:
	;
	v1024 = int32(1)
	v1025 = v1016 + v1024
	v1029 = v1018 - v1024
	if v1029 != 0 {
		v1016 = v1025
		v1017 = v1017 + v1024
		v1018 = v1029
		goto L210
	} else {
		goto L213
	}
L213:
	;
	goto L211
L214:
	;
	if v1056 != 0 {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	v1060 = v1040
	goto L217
L216:
	;
	v1060 = int32(2)
	goto L217
L217:
	;
	v1091 = v1060
	goto L71
L218:
	;
	if v1096 != 0 {
		v249 = v325
		v267 = v1091
		goto L62
	} else {
		goto L219
	}
L219:
	;
	goto L50
L220:
	;
	goto L49
L221:
	;
	v1141 = v1117 & int32(255)
	if v1141 != int32(39) {
		goto L229
	} else {
		goto L230
	}
L223:
	;
	v1581 = v1116 + int32(1)
	v1582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1581)), 0, 1))))
	v1111 = v1578
	v1115 = v1577
	v1116 = v1581
	v1117 = v1582
	goto L221
L224:
	;
	v1182 = int32(61)
	v1183 = F___strchrnul(m, v277, v1182)
	mBase = m.M
	v1185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 0, 1))))
	if v1185 == v1182 {
		goto L242
	} else {
		goto L243
	}
L225:
	;
	v1173 = int32(0)
	if v1141 != int32(35) {
		v1577 = v1173
		v1578 = v1173
		goto L223
	} else {
		goto L239
	}
L226:
	;
	v1577 = base.B2i32(v1115&int32(255) == int32(0)) & base.B2i32(v1141 == int32(92))
	v1578 = v1163
	goto L223
L227:
	;
	if v1111&int32(255) == int32(0) {
		goto L225
	} else {
		goto L238
	}
L228:
	;
	v1155 = v1111 & int32(255)
	if v1155 == int32(0) {
		v1163 = v1117
		goto L226
	} else {
		goto L236
	}
L229:
	;
	if v1141 == int32(0) {
		goto L224
	} else {
		goto L232
	}
L230:
	;
	goto L231
L231:
	;
	if v1115&int32(255) != 0 {
		goto L227
	} else {
		goto L235
	}
L232:
	;
	if v1141 != int32(34) {
		goto L227
	} else {
		goto L233
	}
L233:
	;
	if v1115&int32(255) == int32(0) {
		goto L228
	} else {
		goto L234
	}
L234:
	;
	goto L227
L235:
	;
	goto L228
L236:
	;
	if v1141 != v1155 {
		v1163 = v1111
		goto L226
	} else {
		goto L237
	}
L237:
	;
	goto L225
L238:
	;
	v1163 = v1111
	goto L226
L239:
	;
	v1177 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 0, 1))) = uint8(v1177)
	goto L224
L240:
	;
	if v277 == v1239 {
		goto L253
	} else {
		goto L254
	}
L241:
	;
	if v1189 != 0 {
		goto L245
	} else {
		goto L246
	}
L242:
	;
	v1189 = v1183
	goto L244
L243:
	;
	v1189 = int32(0)
	goto L244
L244:
	;
	goto L241
L245:
	;
	v1190 = v1189
	goto L247
L246:
	;
	v1190 = v1116
	goto L247
L247:
	;
	if base.Ui32(v1190) <= base.Ui32(v277) {
		v1239 = v1190
		goto L240
	} else {
		goto L248
	}
L248:
	;
	v1198 = v1190
	goto L249
L249:
	;
	v1224 = v1198 - int32(1)
	v1225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1224)), 0, 1))))
	v1227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v1225)), 0, 1))))
	if v1227&int32(8) == int32(0) {
		v1239 = v1198
		goto L240
	} else {
		goto L251
	}
L250:
	;
	v1239 = v1224
	goto L240
L251:
	;
	if base.Ui32(v277) < base.Ui32(v1224) {
		v1198 = v1224
		goto L249
	} else {
		goto L252
	}
L252:
	;
	goto L250
L253:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4))) = v325
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4))) = v34 + int32(12960)
	v1272 = F_fprintf(m, v236, int32(8937810), v34+int32(16))
	mBase = m.M
	v1273 = m.ExcPending
	if v1273 != 0 {
		goto L30
	} else {
		goto L256
	}
L254:
	;
	goto L255
L255:
	;
	v1275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8862707, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 658, 1))) = uint8(v1275)
	v1278 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8862705, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 656, 2))) = uint16(v1278)
	v1280 = v1239 - v277
	if v1280 != 0 {
		goto L259
	} else {
		goto L260
	}
L256:
	;
	goto L49
L257:
	;
	if v1189 != 0 {
		goto L266
	} else {
		goto L267
	}
L258:
	;
	goto L257
L259:
	;
	v1282 = v234
	v1283 = v277
	v1284 = v1280
	goto L262
L260:
	;
	v1296 = v234
	goto L261
L261:
	;
	v1300 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1296)), 0, 1))) = uint8(v1300)
	v1302 = v1296
	goto L258
L262:
	;
	v1286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1283)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1282)), 0, 1))) = uint8(v1286)
	if v1286 == int32(0) {
		v1302 = v1282
		goto L258
	} else {
		goto L264
	}
L263:
	;
	v1296 = v1291
	goto L261
L264:
	;
	v1290 = int32(1)
	v1291 = v1282 + v1290
	v1295 = v1284 - v1290
	if v1295 != 0 {
		v1282 = v1291
		v1283 = v1283 + v1290
		v1284 = v1295
		goto L262
	} else {
		goto L265
	}
L265:
	;
	goto L263
L266:
	;
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v1313 = v1189
	goto L269
L267:
	;
	goto L268
L268:
	;
	v1562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1565 = F_strdup_root(m, v1562, v34+int32(656))
	mBase = m.M
	v1566 = m.ExcPending
	if v1566 != 0 {
		goto L30
	} else {
		goto L308
	}
L269:
	;
	v1342 = v1313 + int32(1)
	v1343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 0, 1))))
	v1345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1307+int32(1)+v1343)), 0, 1))))
	if v1345&int32(8) != 0 {
		v1313 = v1342
		goto L269
	} else {
		goto L271
	}
L270:
	;
	v1348 = F_strlen(m, v1342)
	mBase = m.M
	goto L272
L271:
	;
	goto L270
L272:
	;
	v1350 = int32(1)
	v1353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v1357 = v1348 + v1342 + v1350
	goto L273
L273:
	;
	v1390 = v1357 - int32(1)
	v1391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1357-int32(2))), 0, 1))))
	v1393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1353+v1350+v1391)), 0, 1))))
	if v1393&int32(8) != 0 {
		v1357 = v1390
		goto L273
	} else {
		goto L275
	}
L274:
	;
	if base.Ui32(v1390) < base.Ui32(v1342) {
		goto L276
	} else {
		goto L277
	}
L275:
	;
	goto L274
L276:
	;
	v1397 = v1342
	goto L278
L277:
	;
	v1397 = v1390
	goto L278
L278:
	;
	v1398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1342)), 0, 1))))
	switch v1398 - int32(34) {
	case 0, 5:
		goto L280
	default:
		v1412 = v1342
		v1413 = v1397
		goto L279
	}
L279:
	;
	v1415 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1302)), 0, 1))) = uint8(v1415)
	v1418 = v1302 + int32(1)
	if v1412 != v1413 {
		goto L288
	} else {
		goto L289
	}
L280:
	;
	v1402 = v1313 + int32(2)
	if base.Ui32(v1397) <= base.Ui32(v1402) {
		v1412 = v1342
		v1413 = v1397
		goto L279
	} else {
		goto L281
	}
L281:
	;
	v1405 = v1397 - int32(1)
	v1406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1405)), 0, 1))))
	v1407 = base.B2i32(v1398 == v1406)
	if v1398 == v1406 {
		goto L282
	} else {
		goto L283
	}
L282:
	;
	v1408 = v1405
	goto L284
L283:
	;
	v1408 = v1397
	goto L284
L284:
	;
	if v1398 == v1406 {
		goto L285
	} else {
		goto L286
	}
L285:
	;
	v1409 = v1402
	goto L287
L286:
	;
	v1409 = v1342
	goto L287
L287:
	;
	v1412 = v1409
	v1413 = v1408
	goto L279
L288:
	;
	v1423 = v1418
	v1425 = v1412
	goto L291
L289:
	;
	v1499 = v1418
	goto L290
L290:
	;
	v1529 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1499)), 0, 1))) = uint8(v1529)
	goto L268
L291:
	;
	v1453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1425)), 0, 1))))
	if v1453 != int32(92) {
		goto L294
	} else {
		goto L295
	}
L292:
	;
	v1499 = v1494
	goto L290
L293:
	;
	v1496 = v1491 + int32(1)
	if v1496 != v1413 {
		v1423 = v1494
		v1425 = v1496
		goto L291
	} else {
		goto L307
	}
L294:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 1))) = uint8(v1453)
	v1491 = v1425
	v1494 = v1423 + int32(1)
	goto L293
L295:
	;
	if v1425 == v1413-int32(1) {
		goto L294
	} else {
		goto L296
	}
L296:
	;
	v1457 = int32(1)
	v1458 = v1423 + v1457
	v1460 = v1425 + v1457
	v1461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1425)), 1, 1))))
	switch v1461 - int32(92) {
	case 0:
		goto L298
	case 1, 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21:
		goto L297
	case 6:
		goto L302
	case 18:
		goto L305
	case 22:
		goto L303
	case 23:
		goto L301
	case 24:
		goto L304
	default:
		goto L306
	}
L297:
	;
	v1482 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 1))) = uint8(v1482)
	v1484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1460)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 1, 1))) = uint8(v1484)
	v1491 = v1460
	v1494 = v1423 + int32(2)
	goto L293
L298:
	;
	v1480 = int32(92)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 1))) = uint8(v1480)
	v1491 = v1460
	v1494 = v1458
	goto L293
L299:
	;
	v1478 = int32(39)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 1))) = uint8(v1478)
	v1491 = v1460
	v1494 = v1458
	goto L293
L300:
	;
	v1476 = int32(34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 1))) = uint8(v1476)
	v1491 = v1460
	v1494 = v1458
	goto L293
L301:
	;
	v1474 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 1))) = uint8(v1474)
	v1491 = v1460
	v1494 = v1458
	goto L293
L302:
	;
	v1472 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 1))) = uint8(v1472)
	v1491 = v1460
	v1494 = v1458
	goto L293
L303:
	;
	v1470 = int32(13)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 1))) = uint8(v1470)
	v1491 = v1460
	v1494 = v1458
	goto L293
L304:
	;
	v1468 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 1))) = uint8(v1468)
	v1491 = v1460
	v1494 = v1458
	goto L293
L305:
	;
	v1466 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1423)), 0, 1))) = uint8(v1466)
	v1491 = v1460
	v1494 = v1458
	goto L293
L306:
	;
	switch v1461 - int32(34) {
	case 0:
		goto L300
	default:
		goto L297
	case 5:
		goto L299
	}
L307:
	;
	goto L292
L308:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 13484, 4))) = v1565
	if v1565 == int32(0) {
		goto L49
	} else {
		goto L309
	}
L309:
	;
	v1570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1573 = F_insert_dynamic(m, v1570, v34+int32(13484))
	mBase = m.M
	v1574 = m.ExcPending
	if v1574 != 0 {
		goto L30
	} else {
		goto L310
	}
L310:
	;
	if v1573 == int32(0) {
		goto L67
	} else {
		goto L311
	}
L311:
	;
	goto L49
L312:
	;
	goto L49
L313:
	;
	if v1627 != 0 {
		v249 = v325
		goto L62
	} else {
		goto L314
	}
L314:
	;
	goto L63
L315:
	;
	F_my_free(m, v163)
	mBase = m.M
	v1666 = m.ExcPending
	if v1666 != 0 {
		goto L30
	} else {
		goto L316
	}
L316:
	;
	v1706 = v1660
	goto L1
L317:
	;
	F_my_free(m, v163)
	mBase = m.M
	v1703 = m.ExcPending
	if v1703 != 0 {
		goto L30
	} else {
		goto L318
	}
L318:
	;
	v1706 = int32(-1)
	goto L1
}
