package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ha_key_cmp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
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
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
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
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v330 int32
	_ = v330
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v368 int32
	_ = v368
	var v388 int32
	_ = v388
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v532 int32
	_ = v532
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v595 int32
	_ = v595
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v675 int32
	_ = v675
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v735 int32
	_ = v735
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v767 int32
	_ = v767
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v813 int32
	_ = v813
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v846 int32
	_ = v846
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v864 int32
	_ = v864
	var v866 int32
	_ = v866
	var v871 float32
	_ = v871
	var v872 int32
	_ = v872
	var v883 float32
	_ = v883
	var v886 int32
	_ = v886
	var v891 int32
	_ = v891
	var v894 int32
	_ = v894
	var v902 int64
	_ = v902
	var v903 int64
	_ = v903
	var v905 int64
	_ = v905
	var v907 int64
	_ = v907
	var v910 int64
	_ = v910
	var v912 int64
	_ = v912
	var v914 int64
	_ = v914
	var v916 int64
	_ = v916
	var v938 float64
	_ = v938
	var v939 int64
	_ = v939
	var v975 float64
	_ = v975
	var v978 int32
	_ = v978
	var v983 int32
	_ = v983
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v1001 int32
	_ = v1001
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1007 int32
	_ = v1007
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1023 int32
	_ = v1023
	var v1027 int32
	_ = v1027
	var v1040 int32
	_ = v1040
	var v1043 int32
	_ = v1043
	var v1046 int32
	_ = v1046
	var v1054 int32
	_ = v1054
	var v1058 int32
	_ = v1058
	var v1081 int32
	_ = v1081
	var v1090 int32
	_ = v1090
	var v1097 int32
	_ = v1097
	var v1100 int32
	_ = v1100
	var v1103 int32
	_ = v1103
	var v1112 int32
	_ = v1112
	var v1118 int32
	_ = v1118
	var v1128 int32
	_ = v1128
	var v1130 int32
	_ = v1130
	var v1135 int32
	_ = v1135
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1141 int32
	_ = v1141
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1167 int32
	_ = v1167
	var v1177 int32
	_ = v1177
	var v1180 int32
	_ = v1180
	var v1181 int32
	_ = v1181
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1184 int32
	_ = v1184
	var v1190 int32
	_ = v1190
	var v1199 int32
	_ = v1199
	var v1212 int32
	_ = v1212
	var v1215 int32
	_ = v1215
	var v1218 int32
	_ = v1218
	var v1221 int32
	_ = v1221
	var v1230 int32
	_ = v1230
	var v1255 int32
	_ = v1255
	var v1261 int32
	_ = v1261
	var v1270 int32
	_ = v1270
	var v1273 int32
	_ = v1273
	var v1276 int32
	_ = v1276
	var v1286 int32
	_ = v1286
	var v1292 int32
	_ = v1292
	var v1306 int32
	_ = v1306
	var v1308 int32
	_ = v1308
	var v1315 int32
	_ = v1315
	var v1330 int32
	_ = v1330
	var v1331 int32
	_ = v1331
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1349 int32
	_ = v1349
	var v1350 int32
	_ = v1350
	var v1358 int32
	_ = v1358
	var v1364 int32
	_ = v1364
	var v1365 int32
	_ = v1365
	var v1367 int64
	_ = v1367
	var v1368 int64
	_ = v1368
	var v1370 int64
	_ = v1370
	var v1372 int64
	_ = v1372
	var v1374 int64
	_ = v1374
	var v1377 int64
	_ = v1377
	var v1379 int64
	_ = v1379
	var v1381 int64
	_ = v1381
	var v1383 int64
	_ = v1383
	var v1441 int32
	_ = v1441
	var v1446 int32
	_ = v1446
	var v1449 int32
	_ = v1449
	var v1451 int64
	_ = v1451
	var v1452 int64
	_ = v1452
	var v1454 int64
	_ = v1454
	var v1456 int64
	_ = v1456
	var v1458 int64
	_ = v1458
	var v1461 int64
	_ = v1461
	var v1463 int64
	_ = v1463
	var v1465 int64
	_ = v1465
	var v1467 int64
	_ = v1467
	var v1525 int32
	_ = v1525
	var v1535 int32
	_ = v1535
	var v1538 int32
	_ = v1538
	var v1590 int32
	_ = v1590
	var v1592 int32
	_ = v1592
	var v1593 int32
	_ = v1593
	var v1595 int32
	_ = v1595
	var v1613 int32
	_ = v1613
	var v1616 int32
	_ = v1616
	var v1620 int32
	_ = v1620
	var v1621 int32
	_ = v1621
	var v1623 int32
	_ = v1623
	var v1624 int32
	_ = v1624
	var v1626 int32
	_ = v1626
	var v1652 int32
	_ = v1652
	var v1653 int32
	_ = v1653
	var v1654 int32
	_ = v1654
	var v1661 int32
	_ = v1661
	var v1663 int32
	_ = v1663
	var v1666 int32
	_ = v1666
	var v1667 int32
	_ = v1667
	var v1669 int32
	_ = v1669
	var v1670 int32
	_ = v1670
	var v1671 int32
	_ = v1671
	var v1677 int32
	_ = v1677
	var v1679 int32
	_ = v1679
	var v1682 int32
	_ = v1682
	var v1699 int32
	_ = v1699
	var v1700 int32
	_ = v1700
	var v1702 int32
	_ = v1702
	var v1703 int32
	_ = v1703
	var v1705 int32
	_ = v1705
	var v1707 int32
	_ = v1707
	var v1712 int32
	_ = v1712
	var v1717 int32
	_ = v1717
	var v1734 int32
	_ = v1734
	var v1736 int32
	_ = v1736
	var v1738 int32
	_ = v1738
	var v1739 int32
	_ = v1739
	var v1748 int32
	_ = v1748
	var v1755 int32
	_ = v1755
	var v1780 int32
	_ = v1780
	var v1791 int32
	_ = v1791
	v7 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(16)
	m.G0 = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v7
	if l3 <= v7 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v26 + int32(16)
	return v1791
L2:
	;
	if v1624&int32(1) != 0 {
		goto L342
	} else {
		goto L343
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(1)
	v1620 = l0
	v1621 = l1
	v1623 = l3
	v1624 = l4
	v1626 = l2
	goto L2
L4:
	;
	goto L5
L5:
	;
	v34 = l0
	v35 = l1
	v37 = l3
	v38 = l4
	v40 = l2
	goto L6
L6:
	;
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4))) = v40 - l2
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v60 + int32(1)
	v65 = v57 & int32(256)
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 21, 1))))
	if v66 == int32(0) {
		v98 = v35
		v99 = v37
		v100 = v40
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v1616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v1616 + int32(1)
	v1620 = v1613
	v1621 = v1590
	v1623 = v1592
	v1624 = v1593
	v1626 = v1595
	goto L2
L8:
	;
	v1613 = v34 + int32(24)
	if int32(0) < v1592 {
		v34 = v1613
		v35 = v1590
		v37 = v1592
		v38 = v1593
		v40 = v1595
		goto L6
	} else {
		goto L341
	}
L9:
	;
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 2))))
	v104 = v99 - v103
	if base.Ui32(v99) < base.Ui32(v103) {
		goto L22
	} else {
		goto L23
	}
L10:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if v69 == v70 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v79 = int32(1)
	v80 = v37 - v79
	v82 = v35 + v79
	v84 = v40 + v79
	if v69 != 0 {
		v98 = v82
		v99 = v80
		v100 = v84
		goto L9
	} else {
		goto L17
	}
L12:
	;
	if v65 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v73 = v69 - v70
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v75&int32(128) != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v78 = int32(0) - v73
	goto L16
L15:
	;
	v78 = v73
	goto L16
L16:
	;
	v1791 = v78
	goto L1
L17:
	;
	if v38&int32(163905) == int32(131137) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v1590 = v82
	v1592 = v80
	v1593 = v38&int32(-32838) | int32(4)
	v1595 = v84
	goto L8
L19:
	;
	goto L20
L20:
	;
	if v38&int32(65536) == int32(0) {
		v1590 = v82
		v1592 = v80
		v1593 = v38
		v1595 = v84
		goto L8
	} else {
		goto L21
	}
L21:
	;
	v1791 = int32(-1)
	goto L1
L22:
	;
	v106 = v99
	goto L24
L23:
	;
	v106 = v103
	goto L24
L24:
	;
	v107 = v98 + v106
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 1))))
	switch v108 {
	case 0:
		goto L26
	case 1:
		goto L49
	case 2, 19:
		goto L48
	case 3:
		goto L44
	case 4:
		goto L40
	case 5:
		goto L35
	case 6:
		goto L33
	case 7:
		goto L32
	case 8:
		goto L43
	case 9:
		goto L39
	case 10:
		goto L31
	case 11:
		goto L30
	case 12:
		goto L38
	case 13:
		goto L37
	case 14:
		goto L45
	case 15, 17:
		goto L47
	case 16, 18:
		goto L46
	default:
		v1590 = v98
		v1592 = v104
		v1593 = v38
		v1595 = v100
		goto L8
	}
L25:
	;
	v1590 = v98 + v103
	v1592 = v104
	v1593 = v38
	v1595 = v100 + v103
	goto L8
L26:
	;
	v1620 = v34
	v1621 = v98
	v1623 = v99
	v1624 = v38
	v1626 = v100
	goto L2
L27:
	;
	v1590 = v231 + v233
	v1592 = v251
	v1593 = v38
	v1595 = v247 + v249
	goto L8
L28:
	;
	v1535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v1535&int32(128) != 0 {
		goto L338
	} else {
		goto L339
	}
L29:
	;
	v1590 = v107
	v1592 = v104
	v1593 = v38
	v1595 = v100 + int32(8)
	goto L8
L30:
	;
	if v65 != 0 {
		goto L29
	} else {
		goto L333
	}
L31:
	;
	if v65 != 0 {
		goto L29
	} else {
		goto L325
	}
L32:
	;
	v987 = int32(0)
	v988 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 2))))
	if v988&int32(128) == v987 {
		goto L254
	} else {
		goto L255
	}
L33:
	;
	if v65 != 0 {
		goto L29
	} else {
		goto L245
	}
L34:
	;
	v1590 = v107
	v1592 = v104
	v1593 = v38
	v1595 = v100 + int32(4)
	goto L8
L35:
	;
	if v65 != 0 {
		goto L34
	} else {
		goto L237
	}
L36:
	;
	v1590 = v107
	v1592 = v104
	v1593 = v38
	v1595 = v100 + int32(3)
	goto L8
L37:
	;
	if v65 != 0 {
		goto L36
	} else {
		goto L232
	}
L38:
	;
	v778 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1, 1))))
	v780 = v778 << (uint(int32(8)) % 32)
	v781 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	v785 = v781 & int32(255) << (uint(int32(16)) % 32)
	v786 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 2, 1))))
	if v781 < int32(0) {
		goto L221
	} else {
		goto L222
	}
L39:
	;
	if v65 != 0 {
		goto L34
	} else {
		goto L216
	}
L40:
	;
	if v65 != 0 {
		goto L34
	} else {
		goto L211
	}
L41:
	;
	v708 = base.B2i32(base.Ui32(v699) < base.Ui32(v694)) - base.B2i32(base.Ui32(v694) < base.Ui32(v699))
	v710 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v710&int32(128) != 0 {
		goto L208
	} else {
		goto L209
	}
L42:
	;
	v1590 = v107
	v1592 = v104
	v1593 = v38
	v1595 = v100 + int32(2)
	goto L8
L43:
	;
	if v65 != 0 {
		goto L42
	} else {
		goto L206
	}
L44:
	;
	if v65 != 0 {
		goto L42
	} else {
		goto L201
	}
L45:
	;
	if v65 == int32(0) {
		goto L194
	} else {
		goto L195
	}
L46:
	;
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	if v492 != int32(255) {
		goto L167
	} else {
		goto L168
	}
L47:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	if v429 != int32(255) {
		goto L146
	} else {
		goto L147
	}
L48:
	;
	v218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 2))))
	if v218&int32(1) != 0 {
		goto L89
	} else {
		goto L90
	}
L49:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v109&int32(1) != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	if v112 != int32(255) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	if v65 == int32(0) {
		goto L76
	} else {
		goto L77
	}
L53:
	;
	v122 = v112
	v123 = int32(1)
	goto L55
L54:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 2, 1))))
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1, 1))))
	v122 = v116 | v117<<(uint(int32(8))%32)
	v123 = int32(3)
	goto L55
L55:
	;
	v124 = v123 + v98
	v125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	if v125 != int32(255) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v140 = v139 + v100
	v142 = v99 - v137 + v138
	if v65 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L57:
	;
	v137 = v125
	v138 = int32(-1)
	v139 = int32(1)
	goto L56
L58:
	;
	goto L59
L59:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2, 1))))
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 1, 1))))
	v137 = v130 | v131<<(uint(int32(8))%32)
	v138 = int32(-3)
	v139 = int32(3)
	goto L56
L60:
	;
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v178&int32(128) != 0 {
		goto L72
	} else {
		goto L73
	}
L61:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 88, 4)))
	v147 = int32(0)
	v151 = base.B2i32(v142 == v147) & int32(base.Ui32(v38)>>(uint(int32(7))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 13, 1))) = uint8(v151)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 108, 4)))
	if v151 == v147 {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	goto L63
L63:
	;
	v1590 = v124 + v122
	v1592 = v142
	v1593 = v38
	v1595 = v140 + v137
	goto L8
L64:
	;
	if v168 != 0 {
		goto L60
	} else {
		goto L71
	}
L65:
	;
	v156 = base.I32_div_u_s(v103, v146)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 12, 4)))
	v159 = m.T0[v158].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v145, v124, v122, v140, v137, v156, int32(1))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
	v166 = m.T0[v165].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v145, v124, v122, v140, v137, v26+int32(13))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L68
	} else {
		goto L70
	}
L68:
	;
	return int32(0)
L69:
	;
	v168 = v159
	goto L64
L70:
	;
	v168 = v166
	goto L64
L71:
	;
	goto L63
L72:
	;
	v181 = int32(0) - v168
	goto L74
L73:
	;
	v181 = v168
	goto L74
L74:
	;
	v1791 = v181
	goto L1
L75:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v214&int32(128) != 0 {
		goto L86
	} else {
		goto L87
	}
L76:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 88, 4)))
	v186 = int32(0)
	v190 = base.B2i32(v104 == v186) & int32(base.Ui32(v38)>>(uint(int32(7))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 14, 1))) = uint8(v190)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 108, 4)))
	if v190 == v186 {
		goto L80
	} else {
		goto L81
	}
L77:
	;
	goto L78
L78:
	;
	v1590 = v107
	v1592 = v104
	v1593 = v38
	v1595 = v100 + v106
	goto L8
L79:
	;
	if v205 != 0 {
		goto L75
	} else {
		goto L85
	}
L80:
	;
	v195 = base.I32_div_u_s(v103, v185)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 12, 4)))
	v198 = m.T0[v197].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v184, v98, v106, v100, v106, v195, int32(1))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L68
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4)))
	v203 = m.T0[v202].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v184, v98, v106, v100, v106, v26+int32(14))
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L68
	} else {
		goto L84
	}
L83:
	;
	v205 = v198
	goto L79
L84:
	;
	v205 = v203
	goto L79
L85:
	;
	goto L78
L86:
	;
	v217 = int32(0) - v205
	goto L88
L87:
	;
	v217 = v205
	goto L88
L88:
	;
	v1791 = v217
	goto L1
L89:
	;
	v221 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	if v221 != int32(255) {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	goto L91
L91:
	;
	if v65 != 0 {
		goto L25
	} else {
		goto L135
	}
L92:
	;
	v231 = v221
	v232 = int32(1)
	goto L94
L93:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 2, 1))))
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1, 1))))
	v231 = v225 | v226<<(uint(int32(8))%32)
	v232 = int32(3)
	goto L94
L94:
	;
	v233 = v232 + v98
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	if v234 != int32(255) {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	v249 = v248 + v100
	v251 = v99 - v247 + v246
	if v65 != 0 {
		goto L27
	} else {
		goto L99
	}
L96:
	;
	v246 = int32(-1)
	v247 = v234
	v248 = int32(1)
	goto L95
L97:
	;
	goto L98
L98:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2, 1))))
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 1, 1))))
	v246 = int32(-3)
	v247 = v239 | v240<<(uint(int32(8))%32)
	v248 = int32(3)
	goto L95
L99:
	;
	v252 = base.B2i32(base.Ui32(v231) < base.Ui32(v247))
	if base.Ui32(v231) < base.Ui32(v247) {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	if v218&int32(128) != 0 {
		goto L132
	} else {
		goto L133
	}
L101:
	;
	v253 = v231
	goto L103
L102:
	;
	v253 = v247
	goto L103
L103:
	;
	if v253 != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v256 = v233
	v261 = v249
	goto L107
L105:
	;
	v287 = v233
	v292 = v249
	goto L106
L106:
	;
	if base.B2i32(v251 == int32(0))&int32(base.Ui32(v38)>>(uint(int32(7))%32))&base.B2i32(base.Ui32(v247) < base.Ui32(v231)) != 0 {
		goto L27
	} else {
		goto L111
	}
L107:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 1))))
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))))
	v280 = v278 - v279
	if v280 != 0 {
		v368 = v280
		goto L100
	} else {
		goto L109
	}
L108:
	;
	v287 = v284
	v292 = v282
	goto L106
L109:
	;
	v281 = int32(1)
	v282 = v261 + v281
	v284 = v256 + v281
	if base.Ui32(v284) < base.Ui32(v233+v253) {
		v256 = v284
		v261 = v282
		goto L107
	} else {
		goto L110
	}
L110:
	;
	goto L108
L111:
	;
	if v247 == v231 {
		goto L27
	} else {
		goto L112
	}
L112:
	;
	if base.Ui32(v247) < base.Ui32(v231) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v318 = v231
	goto L115
L114:
	;
	v318 = v247
	goto L115
L115:
	;
	v319 = v318 - v253
	if v319 <= int32(0) {
		goto L27
	} else {
		goto L116
	}
L116:
	;
	if base.Ui32(v231) < base.Ui32(v247) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v322 = v292
	goto L119
L118:
	;
	v322 = v287
	goto L119
L119:
	;
	v330 = v322
	goto L120
L120:
	;
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 1))))
	if v347 == int32(32) {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	if base.Ui32(v231) < base.Ui32(v247) {
		goto L126
	} else {
		goto L127
	}
L122:
	;
	v351 = v330 + int32(1)
	if base.Ui32(v351) < base.Ui32(v322+v319) {
		v330 = v351
		goto L120
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	goto L121
L125:
	;
	goto L27
L126:
	;
	v356 = int32(-1)
	goto L128
L127:
	;
	v356 = int32(1)
	goto L128
L128:
	;
	if base.Ui32(v347) < base.Ui32(int32(32)) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v360 = int32(0) - v356
	goto L131
L130:
	;
	v360 = v356
	goto L131
L131:
	;
	v368 = v360
	goto L100
L132:
	;
	v388 = int32(0) - v368
	goto L134
L133:
	;
	v388 = v368
	goto L134
L134:
	;
	v1791 = v388
	goto L1
L135:
	;
	if v103 == int32(0) {
		goto L25
	} else {
		goto L136
	}
L136:
	;
	v403 = v98
	v405 = v100
	goto L137
L137:
	;
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 0, 1))))
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 1))))
	if v415 == v416 {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	v424 = v415 - v416
	if v218&int32(128) != 0 {
		goto L143
	} else {
		goto L144
	}
L139:
	;
	v418 = int32(1)
	v421 = v403 + v418
	if base.Ui32(v421) < base.Ui32(v98+v103) {
		v403 = v421
		v405 = v405 + v418
		goto L137
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	goto L138
L142:
	;
	goto L25
L143:
	;
	v428 = int32(0) - v424
	goto L145
L144:
	;
	v428 = v424
	goto L145
L145:
	;
	v1791 = v428
	goto L1
L146:
	;
	v439 = v429
	v440 = int32(1)
	goto L148
L147:
	;
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 2, 1))))
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1, 1))))
	v439 = v433 | v434<<(uint(int32(8))%32)
	v440 = int32(3)
	goto L148
L148:
	;
	v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	if v441 != int32(255) {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	v456 = v98 + v440
	v457 = v100 + v454
	v459 = v455 + (v99 - v453)
	if v65 == int32(0) {
		goto L154
	} else {
		goto L155
	}
L150:
	;
	v453 = v441
	v454 = int32(1)
	v455 = int32(-1)
	goto L149
L151:
	;
	goto L152
L152:
	;
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2, 1))))
	v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 1, 1))))
	v453 = v446 | v447<<(uint(int32(8))%32)
	v454 = int32(3)
	v455 = int32(-3)
	goto L149
L153:
	;
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v488&int32(128) != 0 {
		goto L164
	} else {
		goto L165
	}
L154:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v463 = int32(0)
	v467 = base.B2i32(v459 == v463) & int32(base.Ui32(v38)>>(uint(int32(7))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 15, 1))) = uint8(v467)
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 108, 4)))
	if v467 == v463 {
		goto L158
	} else {
		goto L159
	}
L155:
	;
	goto L156
L156:
	;
	v1590 = v456 + v439
	v1592 = v459
	v1593 = v38
	v1595 = v457 + v453
	goto L8
L157:
	;
	if v480 != 0 {
		goto L153
	} else {
		goto L163
	}
L158:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 8, 4)))
	v473 = m.T0[v472].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v462, v456, v439, v457, v453)
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L68
	} else {
		goto L161
	}
L159:
	;
	goto L160
L160:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 4, 4)))
	v478 = m.T0[v477].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v462, v456, v439, v457, v453, v26+int32(15))
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L68
	} else {
		goto L162
	}
L161:
	;
	v480 = v473
	goto L157
L162:
	;
	v480 = v478
	goto L157
L163:
	;
	goto L156
L164:
	;
	v491 = int32(0) - v480
	goto L166
L165:
	;
	v491 = v480
	goto L166
L166:
	;
	v1791 = v491
	goto L1
L167:
	;
	v502 = v492
	v503 = int32(1)
	goto L169
L168:
	;
	v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 2, 1))))
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1, 1))))
	v502 = v496 | v497<<(uint(int32(8))%32)
	v503 = int32(3)
	goto L169
L169:
	;
	v504 = v503 + v98
	v505 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	if v505 != int32(255) {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	v520 = v519 + v100
	v522 = v517 + (v99 - v518)
	if v65 != 0 {
		goto L175
	} else {
		goto L176
	}
L171:
	;
	v517 = int32(-1)
	v518 = v505
	v519 = int32(1)
	goto L170
L172:
	;
	goto L173
L173:
	;
	v510 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2, 1))))
	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 1, 1))))
	v517 = int32(-3)
	v518 = v510 | v511<<(uint(int32(8))%32)
	v519 = int32(3)
	goto L170
L174:
	;
	v638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v638&int32(128) != 0 {
		goto L190
	} else {
		goto L191
	}
L175:
	;
	v1590 = v502 + v504
	v1592 = v522
	v1593 = v38
	v1595 = v518 + v520
	goto L8
L176:
	;
	if base.Ui32(v502) < base.Ui32(v518) {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	if v595 != 0 {
		goto L174
	} else {
		goto L189
	}
L178:
	;
	v524 = v502
	goto L180
L179:
	;
	v524 = v518
	goto L180
L180:
	;
	if v524 != 0 {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v527 = v520
	v532 = v504
	goto L184
L182:
	;
	goto L183
L183:
	;
	if base.B2i32(v522 == int32(0))&int32(base.Ui32(v38)>>(uint(int32(7))%32))&base.B2i32(base.Ui32(v518) < base.Ui32(v502)) != 0 {
		goto L175
	} else {
		goto L188
	}
L184:
	;
	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 1))))
	v550 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 1))))
	v551 = v549 - v550
	if v551 != 0 {
		v595 = v551
		goto L177
	} else {
		goto L186
	}
L185:
	;
	goto L183
L186:
	;
	v552 = int32(1)
	v555 = v532 + v552
	if base.Ui32(v555) < base.Ui32(v524+v504) {
		v527 = v527 + v552
		v532 = v555
		goto L184
	} else {
		goto L187
	}
L187:
	;
	goto L185
L188:
	;
	v595 = v502 - v518
	goto L177
L189:
	;
	goto L175
L190:
	;
	v641 = int32(0) - v595
	goto L192
L191:
	;
	v641 = v595
	goto L192
L192:
	;
	v1791 = v641
	goto L1
L193:
	;
	v652 = base.I32_extend8_s(v644)
	v653 = base.I32_extend8_s(v645)
	v656 = base.B2i32(v653 < v652) - base.B2i32(v652 < v653)
	v658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v658&int32(128) != 0 {
		goto L198
	} else {
		goto L199
	}
L194:
	;
	v644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	v645 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	if v644 != v645 {
		goto L193
	} else {
		goto L197
	}
L195:
	;
	goto L196
L196:
	;
	v1590 = v107
	v1592 = v104
	v1593 = v38
	v1595 = v100 + int32(1)
	goto L8
L197:
	;
	goto L196
L198:
	;
	v661 = int32(0) - v656
	goto L200
L199:
	;
	v661 = v656
	goto L200
L200:
	;
	v1791 = v661
	goto L1
L201:
	;
	v662 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 2))))
	v663 = int32(8)
	v667 = v662<<(uint(v663)%32) | int32(base.Ui32(v662)>>(uint(v663)%32))
	v668 = int32(65535)
	v670 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 2))))
	v675 = v670<<(uint(v663)%32) | int32(base.Ui32(v670)>>(uint(v663)%32))
	if v667&v668 == v675&v668 {
		goto L42
	} else {
		goto L202
	}
L202:
	;
	v680 = base.I32_extend16_s(v667)
	v681 = base.I32_extend16_s(v675)
	v684 = base.B2i32(v681 < v680) - base.B2i32(v680 < v681)
	v686 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v686&int32(128) != 0 {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v689 = int32(0) - v684
	goto L205
L204:
	;
	v689 = v684
	goto L205
L205:
	;
	v1791 = v689
	goto L1
L206:
	;
	v690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1, 1))))
	v691 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	v692 = int32(8)
	v694 = v690 | v691<<(uint(v692)%32)
	v695 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 1, 1))))
	v696 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	v699 = v695 | v696<<(uint(v692)%32)
	if v694 != v699 {
		goto L41
	} else {
		goto L207
	}
L207:
	;
	goto L42
L208:
	;
	v713 = int32(0) - v708
	goto L210
L209:
	;
	v713 = v708
	goto L210
L210:
	;
	v1791 = v713
	goto L1
L211:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v715 = int32(16)
	v718 = int32(-16711936)
	v720 = int32(8)
	v724 = int32(base.Ui32((v714^base.I32_rotr(v714, v715))&v718)>>(uint(v720)%32)) ^ base.I32_rotr(v714, v720)
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v735 = int32(base.Ui32((v725^base.I32_rotr(v725, v715))&v718)>>(uint(v720)%32)) ^ base.I32_rotr(v725, v720)
	if v724 == v735 {
		goto L34
	} else {
		goto L212
	}
L212:
	;
	v740 = base.B2i32(v735 < v724) - base.B2i32(v724 < v735)
	v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v742&int32(128) != 0 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v745 = int32(0) - v740
	goto L215
L214:
	;
	v745 = v740
	goto L215
L215:
	;
	v1791 = v745
	goto L1
L216:
	;
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v747 = int32(16)
	v750 = int32(-16711936)
	v752 = int32(8)
	v756 = int32(base.Ui32((v746^base.I32_rotr(v746, v747))&v750)>>(uint(v752)%32)) ^ base.I32_rotr(v746, v752)
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v767 = int32(base.Ui32((v757^base.I32_rotr(v757, v747))&v750)>>(uint(v752)%32)) ^ base.I32_rotr(v757, v752)
	if v756 == v767 {
		goto L34
	} else {
		goto L217
	}
L217:
	;
	v772 = base.B2i32(base.Ui32(v767) < base.Ui32(v756)) - base.B2i32(base.Ui32(v756) < base.Ui32(v767))
	v774 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v774&int32(128) != 0 {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v777 = int32(0) - v772
	goto L220
L219:
	;
	v777 = v772
	goto L220
L220:
	;
	v1791 = v777
	goto L1
L221:
	;
	v795 = v786 | v780 | v785 | int32(-16777216)
	goto L223
L222:
	;
	v795 = v786 | v785 | v780
	goto L223
L223:
	;
	v796 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 1, 1))))
	v798 = v796 << (uint(int32(8)) % 32)
	v799 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	v803 = v799 & int32(255) << (uint(int32(16)) % 32)
	v804 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2, 1))))
	if v799 < int32(0) {
		goto L224
	} else {
		goto L225
	}
L224:
	;
	v813 = v798 | v804 | v803 | int32(-16777216)
	goto L226
L225:
	;
	v813 = v804 | v803 | v798
	goto L226
L226:
	;
	if v65 != 0 {
		goto L36
	} else {
		goto L227
	}
L227:
	;
	if v813 == v795 {
		goto L36
	} else {
		goto L228
	}
L228:
	;
	v818 = base.B2i32(v813 < v795) - base.B2i32(v795 < v813)
	v820 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v820&int32(128) != 0 {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v823 = int32(0) - v818
	goto L231
L230:
	;
	v823 = v818
	goto L231
L231:
	;
	v1791 = v823
	goto L1
L232:
	;
	v824 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 2, 1))))
	v825 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1, 1))))
	v826 = int32(8)
	v829 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	v830 = int32(16)
	v832 = v824 | v825<<(uint(v826)%32) | v829<<(uint(v830)%32)
	v833 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 2, 1))))
	v834 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 1, 1))))
	v838 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 1))))
	v841 = v833 | v834<<(uint(v826)%32) | v838<<(uint(v830)%32)
	if v832 == v841 {
		goto L36
	} else {
		goto L233
	}
L233:
	;
	v846 = base.B2i32(base.Ui32(v841) < base.Ui32(v832)) - base.B2i32(base.Ui32(v832) < base.Ui32(v841))
	v848 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v848&int32(128) != 0 {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	v851 = int32(0) - v846
	goto L236
L235:
	;
	v851 = v846
	goto L236
L236:
	;
	v1791 = v851
	goto L1
L237:
	;
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v861 = int32(16)
	v864 = int32(-16711936)
	v866 = int32(8)
	v871 = base.F32_reinterpret_i32(int32(base.Ui32((v860^base.I32_rotr(v860, v861))&v864)>>(uint(v866)%32)) ^ base.I32_rotr(v860, v866))
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v883 = base.F32_reinterpret_i32(int32(base.Ui32((v872^base.I32_rotr(v872, v861))&v864)>>(uint(v866)%32)) ^ base.I32_rotr(v872, v866))
	if base.F32_lt(v871, v883) != 0 {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	v886 = int32(-1)
	goto L240
L239:
	;
	v886 = base.F32_ne(v871, v883)
	goto L240
L240:
	;
	if v886 == int32(0) {
		goto L34
	} else {
		goto L241
	}
L241:
	;
	v891 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v891&int32(128) != 0 {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v894 = int32(0) - v886
	goto L244
L243:
	;
	v894 = v886
	goto L244
L244:
	;
	v1791 = v894
	goto L1
L245:
	;
	v902 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 8)))
	v903 = int64(56)
	v905 = int64(65280)
	v907 = int64(40)
	v910 = int64(16711680)
	v912 = int64(24)
	v914 = int64(4278190080)
	v916 = int64(8)
	v938 = base.F64_reinterpret_i64(v902<<(uint(v903)%64) | v902&v905<<(uint(v907)%64) | (v902&v910<<(uint(v912)%64) | v902&v914<<(uint(v916)%64)) | (int64(base.Ui64(v902)>>(uint(v916)%64))&v914 | int64(base.Ui64(v902)>>(uint(v912)%64))&v910 | (int64(base.Ui64(v902)>>(uint(v907)%64))&v905 | int64(base.Ui64(v902)>>(uint(v903)%64)))))
	v939 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 8)))
	v975 = base.F64_reinterpret_i64(v939<<(uint(v903)%64) | v939&v905<<(uint(v907)%64) | (v939&v910<<(uint(v912)%64) | v939&v914<<(uint(v916)%64)) | (int64(base.Ui64(v939)>>(uint(v916)%64))&v914 | int64(base.Ui64(v939)>>(uint(v912)%64))&v910 | (int64(base.Ui64(v939)>>(uint(v907)%64))&v905 | int64(base.Ui64(v939)>>(uint(v903)%64)))))
	if base.F64_lt(v938, v975) != 0 {
		goto L246
	} else {
		goto L247
	}
L246:
	;
	v978 = int32(-1)
	goto L248
L247:
	;
	v978 = base.F64_ne(v938, v975)
	goto L248
L248:
	;
	if v978 == int32(0) {
		goto L29
	} else {
		goto L249
	}
L249:
	;
	v983 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v983&int32(128) != 0 {
		goto L250
	} else {
		goto L251
	}
L250:
	;
	v986 = int32(0) - v978
	goto L252
L251:
	;
	v986 = v978
	goto L252
L252:
	;
	v1791 = v986
	goto L1
L253:
	;
	if v988&int32(1) != 0 {
		goto L258
	} else {
		goto L259
	}
L254:
	;
	v995 = v98
	v996 = v107
	v997 = v100
	v998 = v987
	goto L253
L255:
	;
	goto L256
L256:
	;
	v995 = v100
	v996 = v100 + v106
	v997 = v98
	v998 = int32(1)
	goto L253
L257:
	;
	if v65 == int32(0) {
		goto L280
	} else {
		goto L281
	}
L258:
	;
	v1001 = int32(1)
	v1004 = v995 + v1001
	v1005 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995)), 0, 1))))
	v1007 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 0, 1))))
	v1128 = v1004
	v1130 = v99 + (v1007 ^ int32(-1))
	v1135 = v997 + v1001
	v1136 = v1004 + v1005
	v1137 = v1005
	v1141 = v1007
	goto L257
L259:
	;
	goto L260
L260:
	;
	v1011 = int32(0)
	v1012 = v996 - v995
	if v1012 == v1011 {
		goto L262
	} else {
		goto L263
	}
L261:
	;
	if v103 == int32(0) {
		goto L270
	} else {
		goto L271
	}
L262:
	;
	v1054 = v995
	v1058 = int32(0)
	goto L261
L263:
	;
	goto L264
L264:
	;
	v1023 = v995
	v1027 = v1012
	goto L265
L265:
	;
	v1040 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1023)), 0, 1))))
	if v1040 != int32(32) {
		v1054 = v1023
		v1058 = v1027
		goto L261
	} else {
		goto L267
	}
L266:
	;
	v1054 = v995 + v1012
	v1058 = int32(0)
	goto L261
L267:
	;
	v1043 = int32(1)
	v1046 = v1027 - v1043
	if v1046 != 0 {
		v1023 = v1023 + v1043
		v1027 = v1046
		goto L265
	} else {
		goto L268
	}
L268:
	;
	goto L266
L269:
	;
	v1128 = v1054
	v1130 = v104
	v1135 = v1112
	v1136 = v996
	v1137 = v1058
	v1141 = v1118
	goto L257
L270:
	;
	v1112 = v997
	v1118 = v1011
	goto L269
L271:
	;
	goto L272
L272:
	;
	v1081 = v103
	v1090 = v997
	goto L273
L273:
	;
	v1097 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 0, 1))))
	if v1097 != int32(32) {
		goto L275
	} else {
		goto L276
	}
L274:
	;
	v1112 = v103 + v997
	v1118 = v1011
	goto L269
L275:
	;
	v1112 = v1090
	v1118 = v1081
	goto L269
L276:
	;
	goto L277
L277:
	;
	v1100 = int32(1)
	v1103 = v1081 - v1100
	if v1103 != 0 {
		v1081 = v1103
		v1090 = v1090 + v1100
		goto L273
	} else {
		goto L278
	}
L278:
	;
	goto L274
L279:
	;
	if v1358 != 0 {
		goto L319
	} else {
		goto L320
	}
L280:
	;
	v1152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 0, 1))))
	v1153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1128)), 0, 1))))
	if v1153 == int32(45) {
		goto L285
	} else {
		goto L286
	}
L281:
	;
	goto L282
L282:
	;
	v1349 = v1135 + (v1136 - v1128)
	v1350 = v1136
	v1358 = v998
	goto L279
L283:
	;
	if v1182 == int32(0) {
		goto L291
	} else {
		goto L292
	}
L284:
	;
	v1167 = int32(1)
	v1177 = v1135 + v1167
	v1180 = v1128 + v1167
	v1181 = v1135 + v1141
	v1182 = v1141 - v1167
	v1183 = v1137 - v1167
	v1184 = v998 ^ v1167
	goto L283
L285:
	;
	if v1152&int32(255) == int32(45) {
		goto L284
	} else {
		goto L288
	}
L286:
	;
	goto L287
L287:
	;
	if v1152&int32(255) != int32(45) {
		v1177 = v1128
		v1180 = v1135
		v1181 = v1136
		v1182 = v1137
		v1183 = v1141
		v1184 = v998
		goto L283
	} else {
		goto L289
	}
L288:
	;
	v1791 = int32(-1)
	goto L1
L289:
	;
	v1791 = int32(1)
	goto L1
L290:
	;
	if v1183 == int32(0) {
		goto L299
	} else {
		goto L300
	}
L291:
	;
	v1221 = v1177
	v1230 = int32(0)
	goto L290
L292:
	;
	goto L293
L293:
	;
	v1190 = v1177
	v1199 = v1182
	goto L294
L294:
	;
	v1212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1190)), 0, 1))))
	switch v1212 - int32(43) {
	case 0, 5:
		goto L296
	default:
		v1221 = v1190
		v1230 = v1199
		goto L290
	}
L295:
	;
	v1221 = v1177 + v1182
	v1230 = int32(0)
	goto L290
L296:
	;
	v1215 = int32(1)
	v1218 = v1199 - v1215
	if v1218 != 0 {
		v1190 = v1190 + v1215
		v1199 = v1218
		goto L294
	} else {
		goto L297
	}
L297:
	;
	goto L295
L298:
	;
	if v1230 == v1292 {
		goto L307
	} else {
		goto L308
	}
L299:
	;
	v1286 = v1180
	v1292 = int32(0)
	goto L298
L300:
	;
	goto L301
L301:
	;
	v1255 = v1180
	v1261 = v1183
	goto L302
L302:
	;
	v1270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 0, 1))))
	switch v1270 - int32(43) {
	case 0, 5:
		goto L304
	default:
		v1286 = v1255
		v1292 = v1261
		goto L298
	}
L303:
	;
	v1286 = v1180 + v1183
	v1292 = int32(0)
	goto L298
L304:
	;
	v1273 = int32(1)
	v1276 = v1261 - v1273
	if v1276 != 0 {
		v1255 = v1255 + v1273
		v1261 = v1276
		goto L302
	} else {
		goto L305
	}
L305:
	;
	goto L303
L306:
	;
	v1308 = v1221
	v1315 = v1286
	goto L315
L307:
	;
	if base.Ui32(v1221) < base.Ui32(v1181) {
		goto L306
	} else {
		goto L310
	}
L308:
	;
	goto L309
L309:
	;
	if v1230 < v1292 {
		goto L311
	} else {
		goto L312
	}
L310:
	;
	v1349 = v1286
	v1350 = v1221
	v1358 = v1184
	goto L279
L311:
	;
	v1306 = int32(-1)
	goto L313
L312:
	;
	v1306 = int32(1)
	goto L313
L313:
	;
	v1791 = v1306
	goto L1
L314:
	;
	v1791 = v1330 - v1331
	goto L1
L315:
	;
	v1330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1308)), 0, 1))))
	v1331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1315)), 0, 1))))
	if v1330 != v1331 {
		goto L314
	} else {
		goto L317
	}
L316:
	;
	v1349 = v1334
	v1350 = v1336
	v1358 = v1184
	goto L279
L317:
	;
	v1333 = int32(1)
	v1334 = v1315 + v1333
	v1336 = v1308 + v1333
	if base.Ui32(v1336) < base.Ui32(v1181) {
		v1308 = v1336
		v1315 = v1334
		goto L315
	} else {
		goto L318
	}
L318:
	;
	goto L316
L319:
	;
	v1364 = v1349
	goto L321
L320:
	;
	v1364 = v1350
	goto L321
L321:
	;
	if v1358 != 0 {
		goto L322
	} else {
		goto L323
	}
L322:
	;
	v1365 = v1350
	goto L324
L323:
	;
	v1365 = v1349
	goto L324
L324:
	;
	v1590 = v1364
	v1592 = v1130
	v1593 = v38
	v1595 = v1365
	goto L8
L325:
	;
	v1367 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 8)))
	v1368 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 8)))
	v1370 = int64(56)
	v1372 = int64(65280)
	v1374 = int64(40)
	v1377 = int64(16711680)
	v1379 = int64(24)
	v1381 = int64(4278190080)
	v1383 = int64(8)
	if v1367<<(uint(v1370)%64)|v1367&v1372<<(uint(v1374)%64)|(v1367&v1377<<(uint(v1379)%64)|v1367&v1381<<(uint(v1383)%64))|(int64(base.Ui64(v1367)>>(uint(v1383)%64))&v1381|int64(base.Ui64(v1367)>>(uint(v1379)%64))&v1377|(int64(base.Ui64(v1367)>>(uint(v1374)%64))&v1372|int64(base.Ui64(v1367)>>(uint(v1370)%64)))) < v1368<<(uint(v1370)%64)|v1368&v1372<<(uint(v1374)%64)|(v1368&v1377<<(uint(v1379)%64)|v1368&v1381<<(uint(v1383)%64))|(int64(base.Ui64(v1368)>>(uint(v1383)%64))&v1381|int64(base.Ui64(v1368)>>(uint(v1379)%64))&v1377|(int64(base.Ui64(v1368)>>(uint(v1374)%64))&v1372|int64(base.Ui64(v1368)>>(uint(v1370)%64)))) {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	v1441 = int32(-1)
	goto L328
L327:
	;
	v1441 = base.B2i32(v1367 != v1368)
	goto L328
L328:
	;
	if v1441 == int32(0) {
		goto L29
	} else {
		goto L329
	}
L329:
	;
	v1446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 14, 1))))
	if v1446&int32(128) != 0 {
		goto L330
	} else {
		goto L331
	}
L330:
	;
	v1449 = int32(0) - v1441
	goto L332
L331:
	;
	v1449 = v1441
	goto L332
L332:
	;
	v1791 = v1449
	goto L1
L333:
	;
	v1451 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 8)))
	v1452 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 8)))
	v1454 = int64(56)
	v1456 = int64(65280)
	v1458 = int64(40)
	v1461 = int64(16711680)
	v1463 = int64(24)
	v1465 = int64(4278190080)
	v1467 = int64(8)
	if base.Ui64(v1451<<(uint(v1454)%64)|v1451&v1456<<(uint(v1458)%64)|(v1451&v1461<<(uint(v1463)%64)|v1451&v1465<<(uint(v1467)%64))|(int64(base.Ui64(v1451)>>(uint(v1467)%64))&v1465|int64(base.Ui64(v1451)>>(uint(v1463)%64))&v1461|(int64(base.Ui64(v1451)>>(uint(v1458)%64))&v1456|int64(base.Ui64(v1451)>>(uint(v1454)%64))))) < base.Ui64(v1452<<(uint(v1454)%64)|v1452&v1456<<(uint(v1458)%64)|(v1452&v1461<<(uint(v1463)%64)|v1452&v1465<<(uint(v1467)%64))|(int64(base.Ui64(v1452)>>(uint(v1467)%64))&v1465|int64(base.Ui64(v1452)>>(uint(v1463)%64))&v1461|(int64(base.Ui64(v1452)>>(uint(v1458)%64))&v1456|int64(base.Ui64(v1452)>>(uint(v1454)%64))))) {
		goto L334
	} else {
		goto L335
	}
L334:
	;
	v1525 = int32(-1)
	goto L336
L335:
	;
	v1525 = base.B2i32(v1451 != v1452)
	goto L336
L336:
	;
	if v1525 != 0 {
		goto L28
	} else {
		goto L337
	}
L337:
	;
	goto L29
L338:
	;
	v1538 = int32(0) - v1525
	goto L340
L339:
	;
	v1538 = v1525
	goto L340
L340:
	;
	v1791 = v1538
	goto L1
L341:
	;
	goto L7
L342:
	;
	v1791 = int32(0)
	goto L1
L343:
	;
	goto L344
L344:
	;
	if v1624&int32(258) != 0 {
		goto L345
	} else {
		goto L346
	}
L345:
	;
	if v1624&int32(264) != 0 {
		goto L348
	} else {
		goto L349
	}
L346:
	;
	goto L347
L347:
	;
	v1653 = int32(1572864)
	v1654 = v1624 & v1653
	if v1654 != v1653 {
		goto L353
	} else {
		goto L354
	}
L348:
	;
	v1652 = int32(-1)
	goto L350
L349:
	;
	v1652 = int32(1)
	goto L350
L350:
	;
	v1791 = v1652
	goto L1
L351:
	;
	if v1669-int32(1) <= int32(0) {
		v1712 = v1621
		v1717 = v1626
		goto L360
	} else {
		goto L361
	}
L352:
	;
	v1669 = v1666
	v1670 = v1667
	v1671 = int32(254)
	goto L351
L353:
	;
	if v1654 == int32(0) {
		goto L356
	} else {
		goto L357
	}
L354:
	;
	goto L355
L355:
	;
	v1666 = v1623
	v1667 = v1624 & int32(-131332)
	goto L352
L356:
	;
	v1661 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1620)), 16, 2))))
	v1669 = v1661
	v1670 = v1624 & int32(-1704196)
	v1671 = int32(255)
	goto L351
L357:
	;
	goto L358
L358:
	;
	v1663 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1620)), 16, 2))))
	v1666 = v1663
	v1667 = v1624
	goto L352
L359:
	;
	if v1670&int32(4) != 0 {
		v1791 = v1755
		goto L1
	} else {
		goto L373
	}
L360:
	;
	v1734 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1712)), 0, 1))))
	v1736 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1717)), 0, 1))))
	v1738 = v1734&v1671 - v1736&v1671
	if v1738 != 0 {
		v1755 = v1738
		goto L359
	} else {
		goto L368
	}
L361:
	;
	v1677 = v1621
	v1679 = v1669
	v1682 = v1626
	goto L362
L362:
	;
	v1699 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1677)), 0, 1))))
	v1700 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1682)), 0, 1))))
	if v1699 == v1700 {
		goto L364
	} else {
		goto L365
	}
L363:
	;
	v1755 = v1699 - v1700
	goto L359
L364:
	;
	v1702 = int32(1)
	v1703 = v1682 + v1702
	v1705 = v1677 + v1702
	v1707 = v1679 - v1702
	if int32(2) <= v1707 {
		v1677 = v1705
		v1679 = v1707
		v1682 = v1703
		goto L362
	} else {
		goto L367
	}
L365:
	;
	goto L366
L366:
	;
	goto L363
L367:
	;
	v1712 = v1705
	v1717 = v1703
	goto L360
L368:
	;
	v1739 = int32(0)
	if v1670&int32(131072) == v1739 {
		v1755 = v1739
		goto L359
	} else {
		goto L369
	}
L369:
	;
	if v1670&int32(524288) != 0 {
		goto L370
	} else {
		goto L371
	}
L370:
	;
	v1748 = int32(-1)
	goto L372
L371:
	;
	v1748 = int32(1)
	goto L372
L372:
	;
	v1791 = v1748
	goto L1
L373:
	;
	if v1670&int32(8) != 0 {
		goto L374
	} else {
		goto L375
	}
L374:
	;
	if v1755 <= int32(0) {
		goto L377
	} else {
		goto L378
	}
L375:
	;
	goto L376
L376:
	;
	v1791 = v1755>>(uint(int32(31))%32) | int32(1)
	goto L1
L377:
	;
	v1780 = int32(-1)
	goto L379
L378:
	;
	v1780 = int32(1)
	goto L379
L379:
	;
	v1791 = v1780
	goto L1
}
func F_handler_index_cond_check(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v14 int64
	_ = v14
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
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
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v59 int64
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 4)))
	v6 = F_thd_kill_level(m, v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 == int32(0) {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
			if v23 == int32(0) {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3580, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3580, 4))) = v51 + int32(1)
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4)))
				v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10112, 8)))
				v59 = v57 + int64(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10112, 8))) = v59
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 48, 4)))
				v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4544, 8)))
				if base.Ui64(v62) < base.Ui64(v59) {
					F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v56)
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
						if v66 != 0 {
							v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8))) = v67 + int64(1)
						} else {
						}
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 172, 4)))
						v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return int32(0)
						} else {
							if v74 == int32(0) {
								return int32(0)
							} else {
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 32, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4))) = v82 + int32(1)
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
								if v86 != 0 {
									v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8))) = v87 + int64(1)
								} else {
								}
								return int32(1)
							}
						}
					}
				} else {
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
					if v66 != 0 {
						v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8))) = v67 + int64(1)
					} else {
					}
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 172, 4)))
					v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						return int32(0)
					} else {
						if v74 == int32(0) {
							return int32(0)
						} else {
							v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 32, 4)))
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4))) = v82 + int32(1)
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
							if v86 != 0 {
								v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8))) = v87 + int64(1)
							} else {
							}
							return int32(1)
						}
					}
				}
			} else {
				if v23 != 0 {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
					v29 = F__Z7key_cmpP16st_key_part_infoPKhj(m, v26, v27, v28)
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return int32(0)
					} else {
						if v29 == int32(0) {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
							v34 = v33
						} else {
							v34 = v29
						}
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
						if v37 == int32(1) {
							v40 = int32(0) - v34
						} else {
							v40 = v34
						}
						v43 = v40
						if v43 <= int32(0) {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3580, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3580, 4))) = v51 + int32(1)
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4)))
							v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10112, 8)))
							v59 = v57 + int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10112, 8))) = v59
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 48, 4)))
							v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4544, 8)))
							if base.Ui64(v62) < base.Ui64(v59) {
								F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v56)
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									return int32(0)
								} else {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
									if v66 != 0 {
										v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8))) = v67 + int64(1)
									} else {
									}
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 172, 4)))
									v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return int32(0)
									} else {
										if v74 == int32(0) {
											return int32(0)
										} else {
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 32, 4)))
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4))) = v82 + int32(1)
											v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
											if v86 != 0 {
												v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8))) = v87 + int64(1)
											} else {
											}
											return int32(1)
										}
									}
								}
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
								if v66 != 0 {
									v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8))) = v67 + int64(1)
								} else {
								}
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 172, 4)))
								v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									if v74 == int32(0) {
										return int32(0)
									} else {
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 32, 4)))
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4))) = v82 + int32(1)
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
										if v86 != 0 {
											v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8))) = v87 + int64(1)
										} else {
										}
										return int32(1)
									}
								}
							}
						} else {
							return int32(2)
						}
					}
				} else {
					v43 = int32(0)
					if v43 <= int32(0) {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3580, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3580, 4))) = v51 + int32(1)
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4)))
						v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10112, 8)))
						v59 = v57 + int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10112, 8))) = v59
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 48, 4)))
						v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4544, 8)))
						if base.Ui64(v62) < base.Ui64(v59) {
							F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v56)
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return int32(0)
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
								if v66 != 0 {
									v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8))) = v67 + int64(1)
								} else {
								}
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 172, 4)))
								v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									if v74 == int32(0) {
										return int32(0)
									} else {
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 32, 4)))
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4))) = v82 + int32(1)
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
										if v86 != 0 {
											v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8))) = v87 + int64(1)
										} else {
										}
										return int32(1)
									}
								}
							}
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
							if v66 != 0 {
								v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8))) = v67 + int64(1)
							} else {
							}
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 172, 4)))
							v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return int32(0)
							} else {
								if v74 == int32(0) {
									return int32(0)
								} else {
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 32, 4)))
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4))) = v82 + int32(1)
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
									if v86 != 0 {
										v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8))) = v87 + int64(1)
									} else {
									}
									return int32(1)
								}
							}
						}
					} else {
						return int32(2)
					}
				}
			}
		} else {
			v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
			if v14&int64(281474976710657) == int64(0) {
				v19 = int32(50)
			} else {
				v19 = int32(100)
			}
			if v6 <= v19 {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
				if v23 == int32(0) {
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3580, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3580, 4))) = v51 + int32(1)
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4)))
					v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10112, 8)))
					v59 = v57 + int64(1)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10112, 8))) = v59
					v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 48, 4)))
					v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4544, 8)))
					if base.Ui64(v62) < base.Ui64(v59) {
						F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v56)
						mBase = m.M
						v65 = m.ExcPending
						if v65 != 0 {
							return int32(0)
						} else {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
							if v66 != 0 {
								v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8))) = v67 + int64(1)
							} else {
							}
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 172, 4)))
							v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
								return int32(0)
							} else {
								if v74 == int32(0) {
									return int32(0)
								} else {
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 32, 4)))
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4))) = v82 + int32(1)
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
									if v86 != 0 {
										v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8))) = v87 + int64(1)
									} else {
									}
									return int32(1)
								}
							}
						}
					} else {
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
						if v66 != 0 {
							v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8))) = v67 + int64(1)
						} else {
						}
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 172, 4)))
						v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
						mBase = m.M
						v75 = m.ExcPending
						if v75 != 0 {
							return int32(0)
						} else {
							if v74 == int32(0) {
								return int32(0)
							} else {
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 32, 4)))
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4))) = v82 + int32(1)
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
								if v86 != 0 {
									v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8))) = v87 + int64(1)
								} else {
								}
								return int32(1)
							}
						}
					}
				} else {
					if v23 != 0 {
						v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
						v29 = F__Z7key_cmpP16st_key_part_infoPKhj(m, v26, v27, v28)
						mBase = m.M
						v30 = m.ExcPending
						if v30 != 0 {
							return int32(0)
						} else {
							if v29 == int32(0) {
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
								v34 = v33
							} else {
								v34 = v29
							}
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
							if v37 == int32(1) {
								v40 = int32(0) - v34
							} else {
								v40 = v34
							}
							v43 = v40
							if v43 <= int32(0) {
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3580, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3580, 4))) = v51 + int32(1)
								v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4)))
								v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10112, 8)))
								v59 = v57 + int64(1)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10112, 8))) = v59
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 48, 4)))
								v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4544, 8)))
								if base.Ui64(v62) < base.Ui64(v59) {
									F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v56)
									mBase = m.M
									v65 = m.ExcPending
									if v65 != 0 {
										return int32(0)
									} else {
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
										if v66 != 0 {
											v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8))) = v67 + int64(1)
										} else {
										}
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
										v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 172, 4)))
										v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
										mBase = m.M
										v75 = m.ExcPending
										if v75 != 0 {
											return int32(0)
										} else {
											if v74 == int32(0) {
												return int32(0)
											} else {
												v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 32, 4)))
												v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4))) = v82 + int32(1)
												v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
												if v86 != 0 {
													v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8))) = v87 + int64(1)
												} else {
												}
												return int32(1)
											}
										}
									}
								} else {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
									if v66 != 0 {
										v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8))) = v67 + int64(1)
									} else {
									}
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 172, 4)))
									v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return int32(0)
									} else {
										if v74 == int32(0) {
											return int32(0)
										} else {
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 32, 4)))
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4))) = v82 + int32(1)
											v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
											if v86 != 0 {
												v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8))) = v87 + int64(1)
											} else {
											}
											return int32(1)
										}
									}
								}
							} else {
								return int32(2)
							}
						}
					} else {
						v43 = int32(0)
						if v43 <= int32(0) {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 32, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3580, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3580, 4))) = v51 + int32(1)
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4)))
							v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10112, 8)))
							v59 = v57 + int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10112, 8))) = v59
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 48, 4)))
							v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4544, 8)))
							if base.Ui64(v62) < base.Ui64(v59) {
								F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v56)
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									return int32(0)
								} else {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
									if v66 != 0 {
										v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8))) = v67 + int64(1)
									} else {
									}
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 172, 4)))
									v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
									mBase = m.M
									v75 = m.ExcPending
									if v75 != 0 {
										return int32(0)
									} else {
										if v74 == int32(0) {
											return int32(0)
										} else {
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 32, 4)))
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4))) = v82 + int32(1)
											v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
											if v86 != 0 {
												v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8))) = v87 + int64(1)
											} else {
											}
											return int32(1)
										}
									}
								}
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
								if v66 != 0 {
									v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 8))) = v67 + int64(1)
								} else {
								}
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
								v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 172, 4)))
								v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v71)
								mBase = m.M
								v75 = m.ExcPending
								if v75 != 0 {
									return int32(0)
								} else {
									if v74 == int32(0) {
										return int32(0)
									} else {
										v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 32, 4)))
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 3584, 4))) = v82 + int32(1)
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
										if v86 != 0 {
											v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 64, 8))) = v87 + int64(1)
										} else {
										}
										return int32(1)
									}
								}
							}
						} else {
							return int32(2)
						}
					}
				}
			} else {
				return int32(3)
			}
		}
	}
}
func F_header_compar_num(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	v3 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	return base.B2i32(base.Ui32(v4) < base.Ui32(v3)) - base.B2i32(base.Ui32(v3) < base.Ui32(v4))
}
func F_heap_rkey(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 164, 4)))
	if base.Ui32(v16) <= base.Ui32(l2) {
		v19 = m.G1
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(368))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(124)
		v126 = int32(124)
		m.G0 = v13 + int32(16)
		return v126
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(-1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = l2
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 144, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = v29
		v31 = int32(1)
		v34 = v25 + l2*int32(464)
		v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 1))))
		if v35 == v31 {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+l2*int32(464))), 16, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v42
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v45 = F_hp_rb_pack_key(m, v34, v44, l3, l4)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v45
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(5)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = v45
				switch l5 - int32(3) {
				case 0:
					v56 = v31
				case 1:
					v56 = int32(2)
				default:
					v56 = l5
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v56
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
				v67 = F_tree_search_key(m, v34+int32(112), v60, l0+int32(52), l0+int32(312), l5, v13+int32(4))
				mBase = m.M
				v68 = m.ExcPending
				if v68 != 0 {
					return int32(0)
				} else {
					if v67 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(64)
						v74 = m.G1
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+int32(368))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = int32(120)
						v126 = int32(120)
						m.G0 = v13 + int32(16)
						return v126
					} else {
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 460, 4)))
						v81 = m.T0[v80].(func(*base.Module, int32, int32) int32)(m, v34, v67)
						mBase = m.M
						v82 = m.ExcPending
						if v82 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v81
							v85 = v81 + int32(4)
							if v85 != 0 {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
								base.MemoryCopy(m, v86, v67, v85)
							} else {
							}
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v88)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v90
							v118 = v90
							v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 4)))
							if v121 != 0 {
								base.MemoryCopy(m, l1, v118, v121)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(2)
							v126 = int32(0)
							m.G0 = v13 + int32(16)
							return v126
						}
					}
				}
			}
		} else {
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
			v97 = F_hp_search(m, l0, v92+l2*int32(464), l3, int32(0))
			mBase = m.M
			v98 = m.ExcPending
			if v98 != 0 {
				return int32(0)
			} else {
				if v97 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(64)
					v103 = m.G1
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103+int32(368))), 0, 4)))
					v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
					v126 = v107
				} else {
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
					if v108&int32(65) == int32(1) {
						v118 = v97
					} else {
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
						if v113 == int32(0) {
							v118 = v97
						} else {
							v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
							base.MemoryCopy(m, v116, l3, v113)
							v118 = v97
						}
					}
					v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 152, 4)))
					if v121 != 0 {
						base.MemoryCopy(m, l1, v118, v121)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(2)
					v126 = int32(0)
				}
				m.G0 = v13 + int32(16)
				return v126
			}
		}
	}
}
