package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL19do_copy_next_numberPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 1))))
	if v2&v4 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
		v8 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 524, 1))) = uint8(v8)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 192, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v10)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return
		} else {
			return
		}
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		m.T0[v15].(func(*base.Module, int32))(m, l0)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZL19fix_max_binlog_sizeP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	v5 = F___pthread_mutex_unlock(m, int32(27406416))
	mBase = m.M
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27398024, 0, 4)))
	v9 = F___pthread_mutex_lock(m, int32(27466700))
	mBase = m.M
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v11 != int32(1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469400, 0, 4))) = v7
	} else {
	}
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v17 != 0 {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 172, 4)))
		m.T0[v18].(func(*base.Module, int32))(m, v7)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v24 = int32(524288)
			v26 = int32(base.Ui32(v7) >> (uint(int32(1)) % 32))
			if base.Ui32(v24) <= base.Ui32(v26) {
				v29 = v24
			} else {
				v29 = v26
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471136, 0, 4))) = v29
			v33 = F___pthread_mutex_unlock(m, int32(27466700))
			mBase = m.M
			v35 = F___pthread_mutex_lock(m, int32(27406416))
			mBase = m.M
			return int32(0)
		}
	} else {
		v33 = F___pthread_mutex_unlock(m, int32(27466700))
		mBase = m.M
		v35 = F___pthread_mutex_lock(m, int32(27406416))
		mBase = m.M
		return int32(0)
	}
}
func F__ZL19fix_net_retry_countP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	if l2 != int32(2) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2176, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 640, 4))) = v6
	} else {
	}
	return int32(0)
}
func F__ZL19innobase_xa_prepareP3THDb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int64
	_ = v187
	var v188 int64
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v259 int32
	_ = v259
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v319 int32
	_ = v319
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
	var v439 int32
	_ = v439
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v459 int32
	_ = v459
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v491 int32
	_ = v491
	var v503 int32
	_ = v503
	var v510 int32
	_ = v510
	var v522 int32
	_ = v522
	var v527 int32
	_ = v527
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v582 int32
	_ = v582
	var v594 int32
	_ = v594
	var v600 int32
	_ = v600
	var v607 int32
	_ = v607
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v618 int32
	_ = v618
	var v624 int32
	_ = v624
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v648 int32
	_ = v648
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v654 int64
	_ = v654
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v669 int32
	_ = v669
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v682 int32
	_ = v682
	var v685 int32
	_ = v685
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v700 int32
	_ = v700
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v763 int32
	_ = v763
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v784 int32
	_ = v784
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v792 int32
	_ = v792
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v802 int32
	_ = v802
	var v806 int32
	_ = v806
	var v817 int32
	_ = v817
	var v820 int32
	_ = v820
	var v822 int32
	_ = v822
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v836 int64
	_ = v836
	var v837 int32
	_ = v837
	var v852 int64
	_ = v852
	var v854 int32
	_ = v854
	var v857 int32
	_ = v857
	var v862 int32
	_ = v862
	var v867 int32
	_ = v867
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v898 int32
	_ = v898
	var v902 int32
	_ = v902
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v928 int32
	_ = v928
	var v931 int32
	_ = v931
	var v935 int32
	_ = v935
	var v946 int32
	_ = v946
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v957 int32
	_ = v957
	var v973 int32
	_ = v973
	var v974 int64
	_ = v974
	var v978 int32
	_ = v978
	var v981 int32
	_ = v981
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v997 int32
	_ = v997
	var v1000 int32
	_ = v1000
	var v1004 int32
	_ = v1004
	var v1006 int32
	_ = v1006
	var v1008 int32
	_ = v1008
	var v1017 int32
	_ = v1017
	var v1032 int32
	_ = v1032
	var v1047 int32
	_ = v1047
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1059 int32
	_ = v1059
	var v1063 int32
	_ = v1063
	var v1066 int32
	_ = v1066
	var v1070 int32
	_ = v1070
	var v1072 int32
	_ = v1072
	var v1074 int32
	_ = v1074
	var v1083 int32
	_ = v1083
	var v1088 int32
	_ = v1088
	var v1092 int32
	_ = v1092
	var v1093 int32
	_ = v1093
	var v1107 int32
	_ = v1107
	var v1110 int32
	_ = v1110
	var v1116 int32
	_ = v1116
	var v1120 int32
	_ = v1120
	var v1127 int32
	_ = v1127
	var v1134 int32
	_ = v1134
	var v1140 int32
	_ = v1140
	var v1142 int32
	_ = v1142
	var v1145 int32
	_ = v1145
	var v1146 int32
	_ = v1146
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1159 int32
	_ = v1159
	var v1171 int32
	_ = v1171
	var v1178 int32
	_ = v1178
	var v1190 int32
	_ = v1190
	var v1195 int32
	_ = v1195
	var v1201 int32
	_ = v1201
	var v1203 int32
	_ = v1203
	var v1208 int32
	_ = v1208
	var v1212 int32
	_ = v1212
	var v1216 int32
	_ = v1216
	var v1222 int32
	_ = v1222
	var v1225 int32
	_ = v1225
	var v1234 int32
	_ = v1234
	var v1235 int32
	_ = v1235
	var v1238 int32
	_ = v1238
	var v1241 int32
	_ = v1241
	var v1244 int32
	_ = v1244
	var v1250 int32
	_ = v1250
	var v1262 int32
	_ = v1262
	var v1268 int32
	_ = v1268
	var v1275 int32
	_ = v1275
	var v1280 int32
	_ = v1280
	var v1281 int32
	_ = v1281
	var v1286 int32
	_ = v1286
	var v1297 int32
	_ = v1297
	var v1298 int32
	_ = v1298
	var v1309 int32
	_ = v1309
	var v1312 int64
	_ = v1312
	var v1321 int32
	_ = v1321
	var v1322 int32
	_ = v1322
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1328 int32
	_ = v1328
	var v1334 int32
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1338 int32
	_ = v1338
	var v1339 int32
	_ = v1339
	var v1343 int32
	_ = v1343
	var v1344 int32
	_ = v1344
	var v1351 int32
	_ = v1351
	var v1352 int32
	_ = v1352
	var v1355 int64
	_ = v1355
	var v1358 int32
	_ = v1358
	var v1371 int64
	_ = v1371
	var v1373 int32
	_ = v1373
	var v1376 int32
	_ = v1376
	var v1381 int32
	_ = v1381
	var v1383 int32
	_ = v1383
	var v1399 int32
	_ = v1399
	var v1404 int32
	_ = v1404
	var v1405 int32
	_ = v1405
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1411 int32
	_ = v1411
	var v1424 int32
	_ = v1424
	var v1427 int32
	_ = v1427
	var v1448 int32
	_ = v1448
	var v1464 int32
	_ = v1464
	var v1465 int64
	_ = v1465
	var v1469 int32
	_ = v1469
	var v1471 int32
	_ = v1471
	var v1481 int32
	_ = v1481
	var v1482 int32
	_ = v1482
	var v1483 int32
	_ = v1483
	var v1487 int32
	_ = v1487
	var v1490 int32
	_ = v1490
	var v1494 int32
	_ = v1494
	var v1496 int32
	_ = v1496
	var v1498 int32
	_ = v1498
	var v1507 int32
	_ = v1507
	var v1512 int32
	_ = v1512
	var v1553 int32
	_ = v1553
	var v1559 int32
	_ = v1559
	var v1560 int32
	_ = v1560
	var v1563 int32
	_ = v1563
	var v1568 int32
	_ = v1568
	var v1573 int32
	_ = v1573
	var v1574 int32
	_ = v1574
	var v1575 int32
	_ = v1575
	var v1577 int32
	_ = v1577
	v17 = F__ZL16check_trx_existsP3THD(m, l0)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if l1 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
	v28 = base.B2i32(v23&int32(24) == int32(0))
	goto L5
L4:
	;
	v28 = int32(1)
	goto L5
L5:
	;
	v30 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v17, int32(112), 4)))))
	if v30 != int32(2) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	return v1577
L7:
	;
	F__Z25lock_unlock_table_autoincP5trx_t(m, v17)
	mBase = m.M
	v1573 = m.ExcPending
	if v1573 != 0 {
		goto L1
	} else {
		goto L454
	}
L8:
	;
	v1559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v1560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1559)), 40, 4)))
	if v1560 != 0 {
		goto L450
	} else {
		goto L451
	}
L9:
	;
	if v30 != 0 {
		v1577 = int32(168)
		goto L6
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 40, 4)))
	if v42 != 0 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	if v28 == int32(0) {
		goto L8
	} else {
		goto L13
	}
L13:
	;
	F__Z31trx_start_if_not_started_xa_lowP5trx_tb(m, v17, int32(0))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	base.MemoryCopy(m, v17+int32(1612), v50, int32(140))
	if v28 == int32(0) {
		goto L7
	} else {
		goto L20
	}
L16:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(40))), 0, 4)))
	goto L19
L17:
	;
	goto L18
L18:
	;
	v50 = v41 + int32(44)
	goto L15
L19:
	;
	v50 = v45 + int32(12)
	goto L15
L20:
	;
	v55 = m.G0
	v57 = v55 - int32(720)
	m.G0 = v57
	v60 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v17, int32(112), 4)))))
	if base.Ui32(int32(2)) <= base.Ui32(v60) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1428, 4))) = int32(8603194)
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1424, 1))))
	if v75 != int32(1) {
		goto L30
	} else {
		goto L31
	}
L22:
	;
	if v60 == int32(2) {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	F__ZL13trx_start_lowP5trx_tb(m, v17, int32(0))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L1
	} else {
		goto L27
	}
L25:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8701507), int32(2428))
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L1
	} else {
		goto L26
	}
L26:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L27:
	;
	goto L21
L28:
	;
	F__ZN5mtr_tD2Ev(m, v57)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L1
	} else {
		goto L49
	}
L29:
	;
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 696, 8)))
	v188 = v187
	goto L28
L30:
	;
	v78 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 688, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 160, 4))) = v78
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 20, 4))) = v57 + int32(32)
	v92 = v57 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 176, 4))) = v92
	v95 = v57 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 168, 4))) = v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 164, 4))) = v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 172, 4))) = v92
	goto L33
L31:
	;
	goto L32
L32:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8680532), int32(8701507), int32(2192))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L1
	} else {
		goto L48
	}
L33:
	;
	goto L34
L34:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1540, 4)))
	if v99 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v175 = int32(m.ExcTag)
	v176 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v57
	F__ZN5mtr_tD2Ev(m, v57)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L1
	} else {
		goto L47
	}
L37:
	;
	v100 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 688, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 160, 4))) = v100
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 2))) = uint16(v100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = v100
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 712, 4))) = v100
	v117 = v57 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 176, 4))) = v117
	v120 = v57 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 168, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 164, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 172, 4))) = v117
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 6, 1))))
	v126 = v124 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 6, 1))) = uint8(v126)
	goto L40
L38:
	;
	goto L39
L39:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1532, 4)))
	if v138 == int32(0) {
		v188 = int64(0)
		goto L28
	} else {
		goto L43
	}
L40:
	;
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 6, 1))))
	v130 = v128 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 6, 1))) = uint8(v130)
	F__Z29trx_undo_set_state_at_prepareP10trx_undo_tbP5mtr_t(m, v99, int32(0), v57)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L36
	} else {
		goto L41
	}
L41:
	;
	F__ZN5mtr_t6commitEv(m, v57)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L36
	} else {
		goto L42
	}
L42:
	;
	goto L39
L43:
	;
	v141 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 688, 4))) = v141
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 160, 4))) = v141
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 2))) = uint16(v141)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4))) = v141
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16, 4))) = v141
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 712, 4))) = v141
	v158 = v57 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 176, 4))) = v158
	v161 = v57 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 168, 4))) = v161
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 164, 4))) = v161
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 172, 4))) = v158
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 6, 1))))
	v167 = v165 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 6, 1))) = uint8(v167)
	goto L44
L44:
	;
	F__Z29trx_undo_set_state_at_prepareP10trx_undo_tbP5mtr_t(m, v138, int32(0), v57)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L36
	} else {
		goto L45
	}
L45:
	;
	F__ZN5mtr_t6commitEv(m, v57)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L36
	} else {
		goto L46
	}
L46:
	;
	goto L29
L47:
	;
	{
		m.ExcTag = uint32(v175)
		m.ExcVals[0] = uint64(v176)
		m.ExcPending = 1
	}
	goto L1
L48:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L49:
	;
	v192 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v17, int32(112), 4)))))
	if v192 == int32(2) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	if v344 != 0 {
		goto L105
	} else {
		goto L106
	}
L51:
	;
	goto L54
L52:
	;
	goto L53
L53:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8771896), int32(8701507), int32(2196))
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L1
	} else {
		goto L104
	}
L54:
	;
	v196 = v17 + int32(88)
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 1))))
	if v203&int32(15) == int32(0) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L50
L58:
	;
	v209 = int32(10)
	v211 = base.AtomicRmwCmpxchg32(m, v196, int32(4), int32(0), v209)
	v344 = v211 & v209
	goto L57
L59:
	;
	goto L60
L60:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4)))
	v217 = v215 & int32(1073741823)
	v218 = m.G1
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218+int32(4))), 0, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 20, 4)))
	if v217 != v222 {
		goto L65
	} else {
		goto L66
	}
L61:
	;
	v344 = v337
	goto L57
L62:
	;
	v337 = v331
	goto L61
L63:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 16, 4))) = v307
	v310 = v221 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 12, 4))) = v310
	v313 = v17 + int32(104)
	if v307 != v310 {
		goto L100
	} else {
		goto L101
	}
L64:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 8, 4)))
	if v294 == int32(0) {
		v304 = v291
		goto L63
	} else {
		goto L96
	}
L65:
	;
	v247 = int32(56)
	if v217 == int32(1073741822) {
		v331 = v247
		goto L62
	} else {
		goto L72
	}
L66:
	;
	if v214&int32(8) == int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	if v214&int32(3) != int32(1) {
		goto L65
	} else {
		goto L70
	}
L68:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 20, 4)))
	if int32(0) <= v228 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 20, 4))) = int32(0)
	v291 = v215 & int32(1073741824)
	goto L64
L70:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v240) {
		v331 = int32(6)
		goto L62
	} else {
		goto L71
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 20, 4))) = v240 + int32(1)
	v337 = int32(0)
	goto L61
L72:
	;
	if v217 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	if v214&int32(128) != 0 {
		goto L79
	} else {
		goto L80
	}
L74:
	;
	if v215 == int32(0) {
		goto L73
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v337 = int32(10)
	goto L61
L77:
	;
	if v214&int32(4) != 0 {
		goto L73
	} else {
		goto L78
	}
L78:
	;
	goto L76
L79:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 76, 4)))
	if v259 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L80:
	;
	v272 = v222
	goto L81
L81:
	;
	v277 = base.AtomicRmwCmpxchg32(m, v196, int32(4), v215, v272|v215&int32(1073741824))
	if v215 != v277 {
		goto L88
	} else {
		goto L89
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 76, 4))) = int32(-12)
	goto L84
L83:
	;
	goto L84
L84:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 80, 4))) = v17 + int32(104)
	if v264 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v270 = v222 | int32(-2147483648)
	goto L87
L86:
	;
	v270 = v222
	goto L87
L87:
	;
	v272 = v270
	goto L81
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 80, 4))) = int32(0)
	v281 = int32(12)
	if v214&v281 == v281 {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	goto L90
L90:
	;
	if v214&int32(8) == int32(0) {
		v304 = v215
		goto L63
	} else {
		goto L95
	}
L91:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 8, 4)))
	if v285 != 0 {
		v331 = v247
		goto L62
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v337 = int32(10)
	goto L61
L94:
	;
	goto L93
L95:
	;
	v291 = v215
	goto L64
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 80, 4))) = int32(0)
	if v214&int32(4) != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v303 = int32(56)
	goto L99
L98:
	;
	v303 = int32(10)
	goto L99
L99:
	;
	v337 = v303
	goto L61
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307-int32(4))), 0, 4))) = v313
	goto L102
L101:
	;
	goto L102
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 72, 4))) = v313
	v319 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 80, 4))) = v319
	if v304 == v319 {
		v331 = v319
		goto L62
	} else {
		goto L103
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 20, 4))) = int32(0)
	v331 = int32(62)
	goto L62
L104:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L105:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v196)
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L1
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v355 = int32(3)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v17, int32(112), 4))), uint32(v355))
	goto L109
L108:
	;
	goto L107
L109:
	;
	v358 = F___pthread_mutex_unlock(m, v196)
	mBase = m.M
	goto L110
L110:
	;
	if v188 == int64(0) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1428, 4))) = int32(8953159)
	m.G0 = v57 + int32(720)
	v1553 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1435, 1))) = uint8(v1553)
	return int32(0)
L113:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621272, 0, 4)))
	if v365 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	F__Z15log_write_up_toybPK19completion_callback(m, v188, v365&int32(1), int32(0))
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L1
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1284, 4)))
	if v371 == int32(0) {
		goto L112
	} else {
		goto L118
	}
L117:
	;
	goto L116
L118:
	;
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1432, 1))))
	v375 = int32(3)
	if v374&v375 == v375 {
		goto L112
	} else {
		goto L119
	}
L119:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1464, 4)))
	if v379 == int32(0) {
		goto L112
	} else {
		goto L120
	}
L120:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 48, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 4, 4)))
	if v383 != int32(105) {
		goto L112
	} else {
		goto L121
	}
L121:
	;
	v386 = m.G0
	v388 = v386 - int32(720)
	m.G0 = v388
	v392 = base.AtomicRmwAdd32(m, v17, int32(64), int32(-2147483648))
	v394 = v17 + int32(88)
	v408 = int32(5)
	goto L123
L122:
	;
	m.G0 = v388 + int32(720)
	goto L112
L123:
	;
	v411 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 688, 4))) = v411
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 160, 4))) = v411
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 12, 4))) = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 20, 4))) = v388 + int32(32)
	v425 = v388 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 176, 4))) = v425
	v428 = v388 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 168, 4))) = v428
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 164, 4))) = v428
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 172, 4))) = v425
	goto L125
L124:
	;
	v1093 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 688, 4))) = v1093
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 160, 4))) = v1093
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 12, 4))) = v17
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 20, 4))) = v388 + int32(32)
	v1107 = v388 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 176, 4))) = v1107
	v1110 = v388 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 168, 4))) = v1110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 164, 4))) = v1110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 172, 4))) = v1107
	goto L323
L125:
	;
	goto L126
L126:
	;
	v432 = int32(27587584)
	goto L132
L127:
	;
	if v453 != 0 {
		goto L136
	} else {
		goto L137
	}
L129:
	;
	goto L127
L130:
	;
	v453 = v451
	goto L129
L131:
	;
	v451 = int32(10)
	goto L130
L132:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	switch v439&int32(2147483647) - int32(2147483646) {
	case 0:
		v451 = int32(6)
		goto L130
	case 1:
		goto L131
	default:
		goto L134
	}
L133:
	;
	v453 = int32(0)
	goto L129
L134:
	;
	v447 = base.AtomicRmwCmpxchg32(m, v432, int32(0), v439, v439+int32(1))
	if v447 != v439 {
		goto L132
	} else {
		goto L135
	}
L135:
	;
	goto L133
L136:
	;
	F__ZN9srw_lock_ILb1EE7rd_waitEv(m, int32(27587584))
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L1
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
	goto L138
L140:
	;
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 1))))
	if v466&int32(15) == int32(0) {
		goto L144
	} else {
		goto L145
	}
L141:
	;
	if v607 != 0 {
		goto L190
	} else {
		goto L191
	}
L143:
	;
	goto L141
L144:
	;
	v472 = int32(10)
	v474 = base.AtomicRmwCmpxchg32(m, v394, int32(4), int32(0), v472)
	v607 = v474 & v472
	goto L143
L145:
	;
	goto L146
L146:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 4, 4)))
	v480 = v478 & int32(1073741823)
	v481 = m.G1
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481+int32(4))), 0, 4)))
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 20, 4)))
	if v480 != v485 {
		goto L151
	} else {
		goto L152
	}
L147:
	;
	v607 = v600
	goto L143
L148:
	;
	v600 = v594
	goto L147
L149:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 16, 4))) = v570
	v573 = v484 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 12, 4))) = v573
	v576 = v17 + int32(104)
	if v570 != v573 {
		goto L186
	} else {
		goto L187
	}
L150:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4)))
	if v557 == int32(0) {
		v567 = v554
		goto L149
	} else {
		goto L182
	}
L151:
	;
	v510 = int32(56)
	if v480 == int32(1073741822) {
		v594 = v510
		goto L148
	} else {
		goto L158
	}
L152:
	;
	if v477&int32(8) == int32(0) {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	if v477&int32(3) != int32(1) {
		goto L151
	} else {
		goto L156
	}
L154:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 20, 4)))
	if int32(0) <= v491 {
		goto L153
	} else {
		goto L155
	}
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 20, 4))) = int32(0)
	v554 = v478 & int32(1073741824)
	goto L150
L156:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v503) {
		v594 = int32(6)
		goto L148
	} else {
		goto L157
	}
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 20, 4))) = v503 + int32(1)
	v600 = int32(0)
	goto L147
L158:
	;
	if v480 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	if v477&int32(128) != 0 {
		goto L165
	} else {
		goto L166
	}
L160:
	;
	if v478 == int32(0) {
		goto L159
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	v600 = int32(10)
	goto L147
L163:
	;
	if v477&int32(4) != 0 {
		goto L159
	} else {
		goto L164
	}
L164:
	;
	goto L162
L165:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 76, 4)))
	if v522 == int32(0) {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	v535 = v485
	goto L167
L167:
	;
	v540 = base.AtomicRmwCmpxchg32(m, v394, int32(4), v478, v535|v478&int32(1073741824))
	if v478 != v540 {
		goto L174
	} else {
		goto L175
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 76, 4))) = int32(-12)
	goto L170
L169:
	;
	goto L170
L170:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 80, 4))) = v17 + int32(104)
	if v527 != 0 {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v533 = v485 | int32(-2147483648)
	goto L173
L172:
	;
	v533 = v485
	goto L173
L173:
	;
	v535 = v533
	goto L167
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 80, 4))) = int32(0)
	v544 = int32(12)
	if v477&v544 == v544 {
		goto L177
	} else {
		goto L178
	}
L175:
	;
	goto L176
L176:
	;
	if v477&int32(8) == int32(0) {
		v567 = v478
		goto L149
	} else {
		goto L181
	}
L177:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4)))
	if v548 != 0 {
		v594 = v510
		goto L148
	} else {
		goto L180
	}
L178:
	;
	goto L179
L179:
	;
	v600 = int32(10)
	goto L147
L180:
	;
	goto L179
L181:
	;
	v554 = v478
	goto L150
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 80, 4))) = int32(0)
	if v477&int32(4) != 0 {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v566 = int32(56)
	goto L185
L184:
	;
	v566 = int32(10)
	goto L185
L185:
	;
	v600 = v566
	goto L147
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570-int32(4))), 0, 4))) = v576
	goto L188
L187:
	;
	goto L188
L188:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 72, 4))) = v576
	v582 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 80, 4))) = v582
	if v567 == v582 {
		v594 = v582
		goto L148
	} else {
		goto L189
	}
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 20, 4))) = int32(0)
	v594 = int32(62)
	goto L148
L190:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v394)
	mBase = m.M
	v612 = m.ExcPending
	if v612 != 0 {
		goto L1
	} else {
		goto L193
	}
L191:
	;
	goto L192
L192:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1292, 4)))
	if v613 == int32(0) {
		goto L195
	} else {
		goto L196
	}
L193:
	;
	goto L192
L194:
	;
	goto L301
L195:
	;
	v1032 = int32(1)
	goto L194
L196:
	;
	goto L197
L197:
	;
	v618 = int32(1)
	v624 = v613
	goto L198
L198:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 4, 4)))
	goto L201
L199:
	;
	v1032 = v1017
	goto L194
L200:
	;
	if v633 != 0 {
		v618 = v1017
		v624 = v633
		goto L198
	} else {
		goto L300
	}
L201:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 56, 4)))
	if v634&int32(8) == int32(0) {
		goto L204
	} else {
		goto L205
	}
L202:
	;
	goto L284
L203:
	;
	v973 = int32(m.ExcTag)
	v974 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v388
	F__ZN5mtr_tD2Ev(m, v388)
	mBase = m.M
	v978 = m.ExcPending
	if v978 != 0 {
		goto L1
	} else {
		goto L283
	}
L204:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 48, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v640) {
		goto L207
	} else {
		goto L208
	}
L205:
	;
	goto L206
L206:
	;
	switch v634 & int32(7) {
	case 0, 2:
		goto L279
	default:
		v1017 = v618
		goto L200
	}
L207:
	;
	v643 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 64, 1))))
	v648 = base.B2i32(v643&int32(2) == int32(0))
	goto L209
L208:
	;
	v648 = int32(1)
	goto L209
L209:
	;
	if v634&int32(24576) != 0 {
		v1017 = v618
		goto L200
	} else {
		goto L210
	}
L210:
	;
	v651 = int32(0)
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587692, 0, 4)))
	v654 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 40, 8)))
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587688, 0, 4)))
	v664 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v654)>>(uint(int64(32))%64)))*int32(1048577)+base.I32_wrap_i64(v654), v663)
	v665 = int32(2)
	v669 = base.I32_div_u_s(v664, int32(15))
	v674 = v653 + v664<<(uint(v665)%32) + v669<<(uint(v665)%32) + int32(4)
	v676 = v674 & int32(-64)
	v678 = int32(1)
	v682 = base.AtomicRmwCmpxchg32(m, v676, v651, v651, int32(-2147483648))
	if v682 == v651 {
		v775 = v678
		goto L212
	} else {
		goto L213
	}
L211:
	;
	if v775 == int32(0) {
		v1017 = v651
		goto L200
	} else {
		goto L228
	}
L212:
	;
	goto L211
L213:
	;
	v685 = int32(0)
	v688 = base.AtomicRmwCmpxchg32(m, v676, v685, v685, int32(-2147483648))
	if v688 == v685 {
		v775 = v678
		goto L212
	} else {
		goto L214
	}
L214:
	;
	v691 = int32(0)
	v694 = base.AtomicRmwCmpxchg32(m, v676, v691, v691, int32(-2147483648))
	if v694 == v691 {
		v775 = v678
		goto L212
	} else {
		goto L215
	}
L215:
	;
	v697 = int32(0)
	v700 = base.AtomicRmwCmpxchg32(m, v676, v697, v697, int32(-2147483648))
	if v700 == v697 {
		v775 = v678
		goto L212
	} else {
		goto L216
	}
L216:
	;
	v703 = int32(0)
	v706 = base.AtomicRmwCmpxchg32(m, v676, v703, v703, int32(-2147483648))
	if v706 == v703 {
		v775 = v678
		goto L212
	} else {
		goto L217
	}
L217:
	;
	v709 = int32(0)
	v712 = base.AtomicRmwCmpxchg32(m, v676, v709, v709, int32(-2147483648))
	if v712 == v709 {
		v775 = v678
		goto L212
	} else {
		goto L218
	}
L218:
	;
	v715 = int32(0)
	v718 = base.AtomicRmwCmpxchg32(m, v676, v715, v715, int32(-2147483648))
	if v718 == v715 {
		v775 = v678
		goto L212
	} else {
		goto L219
	}
L219:
	;
	v721 = int32(0)
	v724 = base.AtomicRmwCmpxchg32(m, v676, v721, v721, int32(-2147483648))
	if v724 == v721 {
		v775 = v678
		goto L212
	} else {
		goto L220
	}
L220:
	;
	v727 = int32(0)
	v730 = base.AtomicRmwCmpxchg32(m, v676, v727, v727, int32(-2147483648))
	if v730 == v727 {
		v775 = v678
		goto L212
	} else {
		goto L221
	}
L221:
	;
	v733 = int32(0)
	v736 = base.AtomicRmwCmpxchg32(m, v676, v733, v733, int32(-2147483648))
	if v736 == v733 {
		v775 = v678
		goto L212
	} else {
		goto L222
	}
L222:
	;
	v739 = int32(0)
	v742 = base.AtomicRmwCmpxchg32(m, v676, v739, v739, int32(-2147483648))
	if v742 == v739 {
		v775 = v678
		goto L212
	} else {
		goto L223
	}
L223:
	;
	v745 = int32(0)
	v748 = base.AtomicRmwCmpxchg32(m, v676, v745, v745, int32(-2147483648))
	if v748 == v745 {
		v775 = v678
		goto L212
	} else {
		goto L224
	}
L224:
	;
	v751 = int32(0)
	v754 = base.AtomicRmwCmpxchg32(m, v676, v751, v751, int32(-2147483648))
	if v754 == v751 {
		v775 = v678
		goto L212
	} else {
		goto L225
	}
L225:
	;
	v757 = int32(0)
	v760 = base.AtomicRmwCmpxchg32(m, v676, v757, v757, int32(-2147483648))
	if v760 == v757 {
		v775 = v678
		goto L212
	} else {
		goto L226
	}
L226:
	;
	v763 = int32(0)
	v766 = base.AtomicRmwCmpxchg32(m, v676, v763, v763, int32(-2147483648))
	if v766 == v763 {
		v775 = v678
		goto L212
	} else {
		goto L227
	}
L227:
	;
	v769 = int32(0)
	v772 = base.AtomicRmwCmpxchg32(m, v676, v769, v769, int32(-2147483648))
	v775 = base.B2i32(v772 == v769)
	goto L212
L228:
	;
	if v634&int32(519) != int32(3) {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb(m, v624, int32(0))
	mBase = m.M
	v784 = m.ExcPending
	if v784 != 0 {
		goto L203
	} else {
		goto L232
	}
L230:
	;
	goto L231
L231:
	;
	if v648 == int32(0) {
		goto L243
	} else {
		goto L244
	}
L232:
	;
	v786 = F___pthread_mutex_lock(m, int32(27587616))
	mBase = m.M
	v788 = int32(0)
	v789 = base.AtomicRmwSub32(m, v676, v788, int32(-2147483648))
	v790 = int32(27587640)
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 0, 4)))
	if v792 == v788 {
		goto L234
	} else {
		goto L235
	}
L233:
	;
	v817 = F___pthread_mutex_unlock(m, int32(27587616))
	mBase = m.M
	v1017 = v618
	goto L200
L234:
	;
	v796 = F___private_cond_signal(m, v790, int32(1))
	mBase = m.M
	goto L233
L235:
	;
	goto L236
L236:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 12, 4)))
	if v797 != 0 {
		goto L237
	} else {
		goto L238
	}
L237:
	;
	v799 = int32(27587648)
	goto L240
L238:
	;
	goto L239
L239:
	;
	goto L233
L240:
	;
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587648, 0, 4)))
	v806 = base.AtomicRmwCmpxchg32(m, v799, int32(0), v802, v802+int32(1))
	if v802 != v806 {
		goto L240
	} else {
		goto L242
	}
L241:
	;
	F___wasilibc_futex_wake_wasix(m, v799, int32(1))
	mBase = m.M
	goto L239
L242:
	;
	goto L241
L243:
	;
	v820 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 64, 1))))
	v822 = v820 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 64, 1))) = uint8(v822)
	if v820&int32(2) != 0 {
		goto L246
	} else {
		goto L247
	}
L244:
	;
	goto L245
L245:
	;
	v915 = F___pthread_mutex_lock(m, int32(27587616))
	mBase = m.M
	v917 = int32(0)
	v918 = base.AtomicRmwSub32(m, v676, v917, int32(-2147483648))
	v919 = int32(27587640)
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 0, 4)))
	if v921 == v917 {
		goto L270
	} else {
		goto L271
	}
L246:
	;
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 0, 4)))
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 1328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 1328, 4))) = v827 - int32(1)
	goto L248
L247:
	;
	goto L248
L248:
	;
	v832 = int32(0)
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 0, 4)))
	if v833 == v832 {
		v867 = v832
		goto L249
	} else {
		goto L250
	}
L249:
	;
	F__ZL30lock_rec_rebuild_waiting_queueR11hash_cell_tP9ib_lock_tm(m, v674, v867, int32(1))
	mBase = m.M
	v880 = m.ExcPending
	if v880 != 0 {
		goto L203
	} else {
		goto L258
	}
L250:
	;
	v836 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 40, 8)))
	v837 = v833
	goto L251
L251:
	;
	v852 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 40, 8)))
	if v852 != v836 {
		goto L253
	} else {
		goto L254
	}
L252:
	;
	v867 = v832
	goto L249
L253:
	;
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 16, 4)))
	if v862 != 0 {
		v837 = v862
		goto L251
	} else {
		goto L257
	}
L254:
	;
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 48, 4)))
	if base.Ui32(v854) < base.Ui32(int32(2)) {
		goto L253
	} else {
		goto L255
	}
L255:
	;
	v857 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 64, 1))))
	if v857&int32(2) == int32(0) {
		goto L253
	} else {
		goto L256
	}
L256:
	;
	v867 = v837
	goto L249
L257:
	;
	goto L252
L258:
	;
	v882 = F___pthread_mutex_lock(m, int32(27587616))
	mBase = m.M
	v884 = int32(0)
	v885 = base.AtomicRmwSub32(m, v676, v884, int32(-2147483648))
	v886 = int32(27587640)
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 0, 4)))
	if v888 == v884 {
		goto L260
	} else {
		goto L261
	}
L259:
	;
	v913 = F___pthread_mutex_unlock(m, int32(27587616))
	mBase = m.M
	v1017 = v618
	goto L200
L260:
	;
	v892 = F___private_cond_signal(m, v886, int32(1))
	mBase = m.M
	goto L259
L261:
	;
	goto L262
L262:
	;
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 12, 4)))
	if v893 != 0 {
		goto L263
	} else {
		goto L264
	}
L263:
	;
	v895 = int32(27587648)
	goto L266
L264:
	;
	goto L265
L265:
	;
	goto L259
L266:
	;
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587648, 0, 4)))
	v902 = base.AtomicRmwCmpxchg32(m, v895, int32(0), v898, v898+int32(1))
	if v898 != v902 {
		goto L266
	} else {
		goto L268
	}
L267:
	;
	F___wasilibc_futex_wake_wasix(m, v895, int32(1))
	mBase = m.M
	goto L265
L268:
	;
	goto L267
L269:
	;
	v946 = F___pthread_mutex_unlock(m, int32(27587616))
	mBase = m.M
	v1017 = v618
	goto L200
L270:
	;
	v925 = F___private_cond_signal(m, v919, int32(1))
	mBase = m.M
	goto L269
L271:
	;
	goto L272
L272:
	;
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 12, 4)))
	if v926 != 0 {
		goto L273
	} else {
		goto L274
	}
L273:
	;
	v928 = int32(27587648)
	goto L276
L274:
	;
	goto L275
L275:
	;
	goto L269
L276:
	;
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587648, 0, 4)))
	v935 = base.AtomicRmwCmpxchg32(m, v928, int32(0), v931, v931+int32(1))
	if v931 != v935 {
		goto L276
	} else {
		goto L278
	}
L277:
	;
	F___wasilibc_futex_wake_wasix(m, v928, int32(1))
	mBase = m.M
	goto L275
L278:
	;
	goto L277
L279:
	;
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 40, 4)))
	v951 = F__ZN12dict_table_t23lock_mutex_trylock_spinEv(m, v950)
	mBase = m.M
	v952 = m.ExcPending
	if v952 != 0 {
		goto L203
	} else {
		goto L280
	}
L280:
	;
	if v951 == int32(0) {
		v1017 = int32(0)
		goto L200
	} else {
		goto L281
	}
L281:
	;
	F__ZL18lock_table_dequeueP9ib_lock_tb(m, v624, int32(0))
	mBase = m.M
	v957 = m.ExcPending
	if v957 != 0 {
		goto L203
	} else {
		goto L282
	}
L282:
	;
	goto L202
L283:
	;
	{
		m.ExcTag = uint32(v973)
		m.ExcVals[0] = uint64(v974)
		m.ExcPending = 1
	}
	goto L1
L284:
	;
	v981 = v950 + int32(280)
	goto L288
L285:
	;
	v1017 = v618
	goto L200
L287:
	;
	goto L285
L288:
	;
	v991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v981)), 4, 4)))
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v981)), 0, 4)))
	v993 = int32(1)
	v997 = v992 & int32(2147483647)
	if v997 != v993 {
		goto L290
	} else {
		goto L291
	}
L289:
	;
	if v1004 != 0 {
		goto L297
	} else {
		goto L298
	}
L290:
	;
	v1000 = v992 - v993
	goto L292
L291:
	;
	v1000 = int32(0)
	goto L292
L292:
	;
	if v997 != int32(2147483647) {
		goto L293
	} else {
		goto L294
	}
L293:
	;
	v1004 = v1000
	goto L295
L294:
	;
	v1004 = int32(0)
	goto L295
L295:
	;
	v1006 = base.AtomicRmwCmpxchg32(m, v981, int32(0), v992, v1004)
	if v1006 != v992 {
		goto L288
	} else {
		goto L296
	}
L296:
	;
	goto L289
L297:
	;
	goto L287
L298:
	;
	v1008 = int32(0)
	if base.B2i32(v991 == v1008)&base.B2i32(v1008 <= v992) != 0 {
		goto L297
	} else {
		goto L299
	}
L299:
	;
	F___wasilibc_futex_wake_wasix(m, v981, v997)
	mBase = m.M
	goto L297
L300:
	;
	goto L199
L301:
	;
	v1047 = int32(27587584)
	goto L305
L302:
	;
	goto L317
L304:
	;
	goto L302
L305:
	;
	v1057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	v1059 = int32(1)
	v1063 = v1058 & int32(2147483647)
	if v1063 != v1059 {
		goto L307
	} else {
		goto L308
	}
L306:
	;
	if v1070 != 0 {
		goto L314
	} else {
		goto L315
	}
L307:
	;
	v1066 = v1058 - v1059
	goto L309
L308:
	;
	v1066 = int32(0)
	goto L309
L309:
	;
	if v1063 != int32(2147483647) {
		goto L310
	} else {
		goto L311
	}
L310:
	;
	v1070 = v1066
	goto L312
L311:
	;
	v1070 = int32(0)
	goto L312
L312:
	;
	v1072 = base.AtomicRmwCmpxchg32(m, v1047, int32(0), v1058, v1070)
	if v1072 != v1058 {
		goto L305
	} else {
		goto L313
	}
L313:
	;
	goto L306
L314:
	;
	goto L304
L315:
	;
	v1074 = int32(0)
	if base.B2i32(v1057 == v1074)&base.B2i32(v1074 <= v1058) != 0 {
		goto L314
	} else {
		goto L316
	}
L316:
	;
	F___wasilibc_futex_wake_wasix(m, v1047, v1063)
	mBase = m.M
	goto L314
L317:
	;
	v1083 = F___pthread_mutex_unlock(m, v394)
	mBase = m.M
	goto L318
L318:
	;
	F__ZN5mtr_tD2Ev(m, v388)
	mBase = m.M
	v1088 = m.ExcPending
	if v1088 != 0 {
		goto L1
	} else {
		goto L320
	}
L320:
	;
	if v1032&int32(1) != 0 {
		goto L122
	} else {
		goto L321
	}
L321:
	;
	v1092 = v408 - int32(1)
	if v1092 != 0 {
		v408 = v1092
		goto L123
	} else {
		goto L322
	}
L322:
	;
	goto L124
L323:
	;
	goto L324
L324:
	;
	v1116 = int32(0)
	v1120 = base.AtomicRmwCmpxchg32(m, int32(27587584), v1116, v1116, int32(2147483647))
	goto L328
L325:
	;
	if v1120 != 0 {
		goto L331
	} else {
		goto L332
	}
L327:
	;
	goto L325
L328:
	;
	goto L330
L330:
	;
	goto L327
L331:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, int32(27587584))
	mBase = m.M
	v1127 = m.ExcPending
	if v1127 != 0 {
		goto L1
	} else {
		goto L334
	}
L332:
	;
	goto L333
L333:
	;
	goto L335
L334:
	;
	goto L333
L335:
	;
	v1134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 1))))
	if v1134&int32(15) == int32(0) {
		goto L339
	} else {
		goto L340
	}
L336:
	;
	if v1275 != 0 {
		goto L385
	} else {
		goto L386
	}
L338:
	;
	goto L336
L339:
	;
	v1140 = int32(10)
	v1142 = base.AtomicRmwCmpxchg32(m, v394, int32(4), int32(0), v1140)
	v1275 = v1142 & v1140
	goto L338
L340:
	;
	goto L341
L341:
	;
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4)))
	v1146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 4, 4)))
	v1148 = v1146 & int32(1073741823)
	v1149 = m.G1
	v1152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149+int32(4))), 0, 4)))
	v1153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 20, 4)))
	if v1148 != v1153 {
		goto L346
	} else {
		goto L347
	}
L342:
	;
	v1275 = v1268
	goto L338
L343:
	;
	v1268 = v1262
	goto L342
L344:
	;
	v1238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 16, 4))) = v1238
	v1241 = v1152 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 12, 4))) = v1241
	v1244 = v17 + int32(104)
	if v1238 != v1241 {
		goto L381
	} else {
		goto L382
	}
L345:
	;
	v1225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4)))
	if v1225 == int32(0) {
		v1235 = v1222
		goto L344
	} else {
		goto L377
	}
L346:
	;
	v1178 = int32(56)
	if v1148 == int32(1073741822) {
		v1262 = v1178
		goto L343
	} else {
		goto L353
	}
L347:
	;
	if v1145&int32(8) == int32(0) {
		goto L348
	} else {
		goto L349
	}
L348:
	;
	if v1145&int32(3) != int32(1) {
		goto L346
	} else {
		goto L351
	}
L349:
	;
	v1159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 20, 4)))
	if int32(0) <= v1159 {
		goto L348
	} else {
		goto L350
	}
L350:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 20, 4))) = int32(0)
	v1222 = v1146 & int32(1073741824)
	goto L345
L351:
	;
	v1171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v1171) {
		v1262 = int32(6)
		goto L343
	} else {
		goto L352
	}
L352:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 20, 4))) = v1171 + int32(1)
	v1268 = int32(0)
	goto L342
L353:
	;
	if v1148 == int32(0) {
		goto L355
	} else {
		goto L356
	}
L354:
	;
	if v1145&int32(128) != 0 {
		goto L360
	} else {
		goto L361
	}
L355:
	;
	if v1146 == int32(0) {
		goto L354
	} else {
		goto L358
	}
L356:
	;
	goto L357
L357:
	;
	v1268 = int32(10)
	goto L342
L358:
	;
	if v1145&int32(4) != 0 {
		goto L354
	} else {
		goto L359
	}
L359:
	;
	goto L357
L360:
	;
	v1190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 76, 4)))
	if v1190 == int32(0) {
		goto L363
	} else {
		goto L364
	}
L361:
	;
	v1203 = v1153
	goto L362
L362:
	;
	v1208 = base.AtomicRmwCmpxchg32(m, v394, int32(4), v1146, v1203|v1146&int32(1073741824))
	if v1146 != v1208 {
		goto L369
	} else {
		goto L370
	}
L363:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 76, 4))) = int32(-12)
	goto L365
L364:
	;
	goto L365
L365:
	;
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 80, 4))) = v17 + int32(104)
	if v1195 != 0 {
		goto L366
	} else {
		goto L367
	}
L366:
	;
	v1201 = v1153 | int32(-2147483648)
	goto L368
L367:
	;
	v1201 = v1153
	goto L368
L368:
	;
	v1203 = v1201
	goto L362
L369:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 80, 4))) = int32(0)
	v1212 = int32(12)
	if v1145&v1212 == v1212 {
		goto L372
	} else {
		goto L373
	}
L370:
	;
	goto L371
L371:
	;
	if v1145&int32(8) == int32(0) {
		v1235 = v1146
		goto L344
	} else {
		goto L376
	}
L372:
	;
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4)))
	if v1216 != 0 {
		v1262 = v1178
		goto L343
	} else {
		goto L375
	}
L373:
	;
	goto L374
L374:
	;
	v1268 = int32(10)
	goto L342
L375:
	;
	goto L374
L376:
	;
	v1222 = v1146
	goto L345
L377:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 80, 4))) = int32(0)
	if v1145&int32(4) != 0 {
		goto L378
	} else {
		goto L379
	}
L378:
	;
	v1234 = int32(56)
	goto L380
L379:
	;
	v1234 = int32(10)
	goto L380
L380:
	;
	v1268 = v1234
	goto L342
L381:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1238-int32(4))), 0, 4))) = v1244
	goto L383
L382:
	;
	goto L383
L383:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 72, 4))) = v1244
	v1250 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1152)), 80, 4))) = v1250
	if v1235 == v1250 {
		v1262 = v1250
		goto L343
	} else {
		goto L384
	}
L384:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 20, 4))) = int32(0)
	v1262 = int32(62)
	goto L343
L385:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v394)
	mBase = m.M
	v1280 = m.ExcPending
	if v1280 != 0 {
		goto L1
	} else {
		goto L388
	}
L386:
	;
	goto L387
L387:
	;
	v1281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1292, 4)))
	v1286 = v1281
	goto L389
L388:
	;
	goto L387
L389:
	;
	if v1286 != 0 {
		goto L392
	} else {
		goto L393
	}
L391:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 0, 4))) = int32(0)
	v1286 = v1297
	goto L389
L392:
	;
	v1297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1286)), 4, 4)))
	goto L395
L393:
	;
	goto L394
L394:
	;
	goto L429
L395:
	;
	v1298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1286)), 56, 4)))
	if v1298&int32(8) == int32(0) {
		goto L398
	} else {
		goto L399
	}
L397:
	;
	v1464 = int32(m.ExcTag)
	v1465 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v388
	F__ZN5mtr_tD2Ev(m, v388)
	mBase = m.M
	v1469 = m.ExcPending
	if v1469 != 0 {
		goto L1
	} else {
		goto L428
	}
L398:
	;
	if v1298&int32(519) != int32(3) {
		goto L401
	} else {
		goto L402
	}
L399:
	;
	goto L400
L400:
	;
	switch v1298 & int32(7) {
	case 0, 2:
		goto L418
	default:
		v1286 = v1297
		goto L389
	}
L401:
	;
	F__ZL26lock_rec_dequeue_from_pageP9ib_lock_tb(m, v1286, int32(0))
	mBase = m.M
	v1309 = m.ExcPending
	if v1309 != 0 {
		goto L397
	} else {
		goto L404
	}
L402:
	;
	goto L403
L403:
	;
	if v1298&int32(24576) != 0 {
		v1286 = v1297
		goto L389
	} else {
		goto L405
	}
L404:
	;
	v1286 = v1297
	goto L389
L405:
	;
	v1312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1286)), 40, 8)))
	v1321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587688, 0, 4)))
	v1322 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v1312)>>(uint(int64(32))%64)))*int32(1048577)+base.I32_wrap_i64(v1312), v1321)
	v1324 = base.I32_div_u_s(v1322, int32(15))
	v1325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1286)), 48, 4)))
	if base.Ui32(v1325) < base.Ui32(int32(2)) {
		v1286 = v1297
		goto L389
	} else {
		goto L406
	}
L406:
	;
	v1328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1286)), 64, 1))))
	if v1328&int32(2) == int32(0) {
		v1286 = v1297
		goto L389
	} else {
		goto L407
	}
L407:
	;
	v1334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587692, 0, 4)))
	v1336 = v1328 & int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1286)), 64, 1))) = uint8(v1336)
	v1338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1286)), 0, 4)))
	v1339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1338)), 1328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1338)), 1328, 4))) = v1339 - int32(1)
	v1343 = int32(0)
	v1344 = int32(2)
	v1351 = v1334 + v1322<<(uint(v1344)%32) + v1324<<(uint(v1344)%32) + int32(4)
	v1352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1351)), 0, 4)))
	if v1352 == v1343 {
		v1383 = v1343
		goto L408
	} else {
		goto L409
	}
L408:
	;
	F__ZL30lock_rec_rebuild_waiting_queueR11hash_cell_tP9ib_lock_tm(m, v1351, v1383, int32(1))
	mBase = m.M
	v1399 = m.ExcPending
	if v1399 != 0 {
		goto L397
	} else {
		goto L417
	}
L409:
	;
	v1355 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1286)), 40, 8)))
	v1358 = v1352
	goto L410
L410:
	;
	v1371 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 40, 8)))
	if v1371 != v1355 {
		goto L412
	} else {
		goto L413
	}
L411:
	;
	v1383 = v1343
	goto L408
L412:
	;
	v1381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 16, 4)))
	if v1381 != 0 {
		v1358 = v1381
		goto L410
	} else {
		goto L416
	}
L413:
	;
	v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 48, 4)))
	if base.Ui32(v1373) < base.Ui32(int32(2)) {
		goto L412
	} else {
		goto L414
	}
L414:
	;
	v1376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1358)), 64, 1))))
	if v1376&int32(2) == int32(0) {
		goto L412
	} else {
		goto L415
	}
L415:
	;
	v1383 = v1358
	goto L408
L416:
	;
	goto L411
L417:
	;
	v1286 = v1297
	goto L389
L418:
	;
	F__ZL18lock_table_dequeueP9ib_lock_tb(m, v1286, int32(0))
	mBase = m.M
	v1404 = m.ExcPending
	if v1404 != 0 {
		goto L397
	} else {
		goto L419
	}
L419:
	;
	v1405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1286)), 0, 4)))
	v1406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1405)), 1300, 4)))
	v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1405)), 1304, 4)))
	if v1406 != v1407 {
		goto L420
	} else {
		goto L421
	}
L420:
	;
	v1411 = v1406
	goto L423
L421:
	;
	goto L422
L422:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8704429), int32(5114))
	mBase = m.M
	v1448 = m.ExcPending
	if v1448 != 0 {
		goto L397
	} else {
		goto L427
	}
L423:
	;
	v1424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1411)), 0, 4)))
	if v1424 == v1286 {
		goto L391
	} else {
		goto L425
	}
L424:
	;
	goto L422
L425:
	;
	v1427 = v1411 + int32(4)
	if v1427 != v1407 {
		v1411 = v1427
		goto L423
	} else {
		goto L426
	}
L426:
	;
	goto L424
L427:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L428:
	;
	{
		m.ExcTag = uint32(v1464)
		m.ExcVals[0] = uint64(v1465)
		m.ExcPending = 1
	}
	goto L1
L429:
	;
	v1471 = int32(27587584)
	goto L433
L430:
	;
	goto L445
L432:
	;
	goto L430
L433:
	;
	v1481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
	v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	v1483 = int32(1)
	v1487 = v1482 & int32(2147483647)
	if v1487 != v1483 {
		goto L435
	} else {
		goto L436
	}
L434:
	;
	if v1494 != 0 {
		goto L442
	} else {
		goto L443
	}
L435:
	;
	v1490 = v1482 - v1483
	goto L437
L436:
	;
	v1490 = int32(0)
	goto L437
L437:
	;
	if v1487 != int32(2147483647) {
		goto L438
	} else {
		goto L439
	}
L438:
	;
	v1494 = v1490
	goto L440
L439:
	;
	v1494 = int32(0)
	goto L440
L440:
	;
	v1496 = base.AtomicRmwCmpxchg32(m, v1471, int32(0), v1482, v1494)
	if v1496 != v1482 {
		goto L433
	} else {
		goto L441
	}
L441:
	;
	goto L434
L442:
	;
	goto L432
L443:
	;
	v1498 = int32(0)
	if base.B2i32(v1481 == v1498)&base.B2i32(v1498 <= v1482) != 0 {
		goto L442
	} else {
		goto L444
	}
L444:
	;
	F___wasilibc_futex_wake_wasix(m, v1471, v1487)
	mBase = m.M
	goto L442
L445:
	;
	v1507 = F___pthread_mutex_unlock(m, v394)
	mBase = m.M
	goto L446
L446:
	;
	F__ZN5mtr_tD2Ev(m, v388)
	mBase = m.M
	v1512 = m.ExcPending
	if v1512 != 0 {
		goto L1
	} else {
		goto L448
	}
L448:
	;
	goto L122
L449:
	;
	base.MemoryCopy(m, v17+int32(1612), v1568, int32(140))
	goto L7
L450:
	;
	v1563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1559+int32(40))), 0, 4)))
	goto L453
L451:
	;
	goto L452
L452:
	;
	v1568 = v1559 + int32(44)
	goto L449
L453:
	;
	v1568 = v1563 + int32(12)
	goto L449
L454:
	;
	v1574 = F__ZL16end_of_statementP5trx_t(m, v17)
	mBase = m.M
	v1575 = m.ExcPending
	if v1575 != 0 {
		goto L1
	} else {
		goto L455
	}
L455:
	;
	v1577 = v1574
	goto L6
}
func F__ZL19mysql_ha_find_matchP3THDP10TABLE_LIST(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int64
	_ = v59
	var v61 int64
	_ = v61
	var v64 int64
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int64
	_ = v86
	var v88 int64
	_ = v88
	var v91 int64
	_ = v91
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	v3 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7216, 4)))
	if v11 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v17 = l0 + int32(7204)
	if l1 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v142
L5:
	;
	v22 = v3
	v25 = v3
	goto L8
L6:
	;
	goto L7
L7:
	;
	v117 = v3
	goto L38
L8:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if base.Ui32(v25) < base.Ui32(v29) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v142 = v108
	goto L4
L10:
	;
	v39 = l1
	goto L14
L11:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v25*int32(12))), 8, 4)))
	v36 = v35
	goto L13
L12:
	;
	v36 = int32(0)
	goto L13
L13:
	;
	goto L10
L14:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 180, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 244, 4)))
	if v49 != 0 {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	v112 = v25 + int32(1)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7216, 4)))
	if base.Ui32(v112) < base.Ui32(v113) {
		v22 = v108
		v25 = v112
		goto L8
	} else {
		goto L37
	}
L16:
	;
	goto L15
L17:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	if v105 != 0 {
		v39 = v105
		goto L14
	} else {
		goto L36
	}
L18:
	;
	v50 = int32(0)
	goto L20
L19:
	;
	v50 = v48
	goto L20
L20:
	;
	if v50 != 0 {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 20, 4)))
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	if v52 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	if v49 != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	v78 = v49
	goto L24
L24:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406116, 0, 4)))
	if v78 != 0 {
		goto L31
	} else {
		goto L32
	}
L25:
	;
	v57 = int32(380)
	goto L27
L26:
	;
	v57 = int32(20)
	goto L27
L27:
	;
	v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v57)), 0, 8)))
	v61 = int64(32)
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 28, 8)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 108, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v54, base.I32_wrap_i64(v59), base.I32_wrap_i64(int64(base.Ui64(v59)>>(uint(v61)%64))), base.I32_wrap_i64(v64), base.I32_wrap_i64(int64(base.Ui64(v64)>>(uint(v61)%64))), int32(0))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(0)
L29:
	;
	if v72 != 0 {
		goto L17
	} else {
		goto L30
	}
L30:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 244, 4)))
	v78 = v76
	goto L24
L31:
	;
	v84 = int32(388)
	goto L33
L32:
	;
	v84 = int32(28)
	goto L33
L33:
	;
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v84)), 0, 8)))
	v88 = int64(32)
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 36, 8)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 108, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	v99 = m.T0[v98].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v81, base.I32_wrap_i64(v86), base.I32_wrap_i64(int64(base.Ui64(v86)>>(uint(v88)%64))), base.I32_wrap_i64(v91), base.I32_wrap_i64(int64(base.Ui64(v91)>>(uint(v88)%64))), int32(0))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L28
	} else {
		goto L34
	}
L34:
	;
	if v99 != 0 {
		goto L17
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 524, 4))) = v22
	v108 = v36
	goto L16
L36:
	;
	v108 = v22
	goto L16
L37:
	;
	goto L9
L38:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if base.Ui32(v117) < base.Ui32(v126) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v142 = v3
	goto L4
L40:
	;
	v135 = v117 + int32(1)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7216, 4)))
	if base.Ui32(v135) < base.Ui32(v136) {
		v117 = v135
		goto L38
	} else {
		goto L44
	}
L41:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128+v117*int32(12))), 8, 4)))
	goto L43
L42:
	;
	goto L43
L43:
	;
	goto L40
L44:
	;
	goto L39
}
func F__ZL19old_mode_deprecatedP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int64
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	v5 = m.G0
	v7 = v5 - int32(160)
	m.G0 = v7
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	if base.I32_wrap_i64(v9&int64(1)) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2724, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 148, 4))) = int32(0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18633616, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 144, 4))) = v19
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1287), v15, v7+int32(144))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	if v9&int64(2) != int64(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return int32(0)
L5:
	;
	goto L3
L6:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 2724, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 132, 4))) = int32(0)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18633620, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 128, 4))) = v40
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1287), v36, v7+int32(128))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	if v9&int64(4) != int64(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L8
L10:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2724, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 116, 4))) = int32(0)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18633624, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 112, 4))) = v59
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1287), v55, v7+int32(112))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L4
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	if v9&int64(16) != int64(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L12
L14:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 2724, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 100, 4))) = int32(0)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18633632, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 96, 4))) = v78
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1287), v74, v7+int32(96))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	if v9&int64(32) != int64(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L16
L18:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 2724, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4))) = int32(0)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18633636, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 80, 4))) = v97
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1287), v93, v7+int32(80))
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L4
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	if v9&int64(64) != int64(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L20
L22:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 4)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 2724, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 4))) = int32(0)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18633640, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 64, 4))) = v116
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1287), v112, v7-int32(-64))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L4
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	if v9&int64(128) != int64(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L24
L26:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 2724, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 52, 4))) = int32(0)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18633644, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 48, 4))) = v135
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1287), v131, v7+int32(48))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L4
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	if v9&int64(256) != int64(0) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L28
L30:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 2724, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4))) = int32(0)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18633648, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4))) = v154
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1287), v150, v7+int32(32))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L4
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	if v9&int64(512) != int64(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L32
L34:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 2724, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4))) = int32(0)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18633652, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = v173
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1287), v169, v7+int32(16))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L4
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	if v9&int64(1024) != int64(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	goto L36
L38:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2516, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 2724, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(0)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18633656, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v192
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l1, int32(1), int32(1287), v188, v7)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L4
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	m.G0 = v7 + int32(160)
	return int32(0)
L41:
	;
	goto L40
}
func F__ZL19user_variables_fillP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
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
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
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
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v165 int64
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(18521900)
	v19, v19__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v13, int32(12), v19, v19__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 2))) = uint16(v4)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1676, 4)))
	if v24 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(32)
	return v213
L2:
	;
	v213 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v29 = l0 + int32(1664)
	v36 = v4
	goto L7
L5:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))))
	if v197 != int32(1) {
		v213 = v196
		goto L1
	} else {
		goto L53
	}
L6:
	;
	v196 = int32(1)
	goto L5
L7:
	;
	goto L9
L8:
	;
	v196 = int32(0)
	goto L5
L9:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
	if base.Ui32(v36) < base.Ui32(v41) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	if v158 != 0 {
		goto L6
	} else {
		goto L51
	}
L11:
	;
	v164 = int32(m.ExcTag)
	v165 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))))
	if v168 == int32(1) {
		goto L42
	} else {
		goto L43
	}
L12:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 48, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32) int32)(m, v49, v50, v51, v53)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L11
	} else {
		goto L16
	}
L13:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v36*int32(12))), 8, 4)))
	v48 = v47
	goto L15
L14:
	;
	v48 = int32(0)
	goto L15
L15:
	;
	goto L12
L16:
	;
	v63 = F__ZNK14user_var_entry7val_strEPbP6Stringj(m, v48, v13+int32(7), v13+int32(8), int32(39))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L11
	} else {
		goto L18
	}
L17:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 4)))
	v100 = m.T0[v99].(func(*base.Module, int32) int32)(m, v97)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L11
	} else {
		goto L26
	}
L18:
	;
	if v63 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 48, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32, int32, int32, int32) int32)(m, v65, v66, v67, v68)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L11
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v83 = int32(1)
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 7, 1))))
	if v84 != v83 {
		v196 = v83
		goto L5
	} else {
		goto L24
	}
L22:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 4)))
	if v74 == int32(0) {
		goto L17
	} else {
		goto L23
	}
L23:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))))
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 102, 1))))
	v81 = v77 & (v78 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v81)
	goto L17
L24:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 8, 4)))
	if v88 == int32(0) {
		goto L17
	} else {
		goto L25
	}
L25:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 102, 1))))
	v93 = v91 | v92
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v93)
	goto L17
L26:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 52, 4)))
	if v100&int32(32) != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 48, 4)))
	v127 = m.T0[v126].(func(*base.Module, int32, int32, int32, int32) int32)(m, v120, v121, v122, v124)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L11
	} else {
		goto L33
	}
L28:
	;
	v107 = m.T0[v104].(func(*base.Module, int32) int32)(m, v102)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L11
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v113 = m.T0[v104].(func(*base.Module, int32) int32)(m, v102)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L11
	} else {
		goto L32
	}
L31:
	;
	v119 = v107<<(uint(int32(3))%32) + int32(16883184)
	goto L27
L32:
	;
	v119 = v113<<(uint(int32(3))%32) + int32(16883232)
	goto L27
L33:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	if v130 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v158 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v15)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L11
	} else {
		goto L41
	}
L35:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 16, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 20, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 48, 4)))
	v137 = m.T0[v136].(func(*base.Module, int32, int32, int32, int32) int32)(m, v129, v131, v132, v134)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L11
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4)))
	if v149 == int32(0) {
		goto L34
	} else {
		goto L40
	}
L38:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 8, 4)))
	if v140 == int32(0) {
		goto L34
	} else {
		goto L39
	}
L39:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 102, 1))))
	v147 = v143 & (v144 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))) = uint8(v147)
	goto L34
L40:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 102, 1))))
	v154 = v152 | v153
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))) = uint8(v154)
	goto L34
L41:
	;
	goto L10
L42:
	;
	v171 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v171)
	goto L45
L43:
	;
	goto L44
L44:
	;
	{
		m.ExcTag = uint32(v164)
		m.ExcVals[0] = uint64(v165)
		m.ExcPending = 1
	}
	goto L49
L45:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F_my_free(m, v173)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L44
L47:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L46
L49:
	;
	return int32(0)
L50:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L51:
	;
	v186 = v36 + int32(1)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1676, 4)))
	if base.Ui32(v186) < base.Ui32(v187) {
		v36 = v186
		goto L7
	} else {
		goto L52
	}
L52:
	;
	goto L8
L53:
	;
	v200 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 1))) = uint8(v200)
	goto L54
L54:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	F_my_free(m, v202)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v213 = v196
	goto L1
L56:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L49
	} else {
		goto L58
	}
L57:
	;
	goto L55
L58:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL19write_log_completedP16st_ddl_log_stateb(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v68 int32
	_ = v68
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v9
	v12 = F___pthread_mutex_lock(m, int32(27500920))
	mBase = m.M
	F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry(m, v7+int32(12))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v17 != 0 {
			v19 = v17
			for {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
				v26 = int32(27500952)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v19
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4)))
				if v31 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v25
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v25
				}
				if v25 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v31
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = int32(1)
				if v22 != 0 {
					v19 = v22
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v42 != 0 {
			v44 = v42
			for {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
				v51 = int32(27500952)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v52
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500952, 0, 4))) = v44
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
				if v56 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4))) = v50
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27500956, 0, 4))) = v50
				}
				if v50 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4))) = v56
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = int32(1)
				if v47 != 0 {
					v44 = v47
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		v68 = F___pthread_mutex_unlock(m, int32(27500920))
		mBase = m.M
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
		m.G0 = v7 + int32(16)
		return
	}
}
func F__ZL19xacommit_handlertonP3THDP23transaction_participantPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	if v4 != 0 {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
		v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v5)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = int32(0)
			return int32(0)
		}
	} else {
		return int32(0)
	}
}
