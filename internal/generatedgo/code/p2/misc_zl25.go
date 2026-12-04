package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL25btr_cur_ins_lock_and_undomP9btr_cur_tP8dtuple_tP9que_thr_tP5mtr_tPb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 float64
	_ = v49
	var v51 float64
	_ = v51
	var v53 float64
	_ = v53
	var v55 float64
	_ = v55
	var v61 int32
	_ = v61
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
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int64
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v111 int64
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v128 int32
	_ = v128
	var v144 int64
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v161 int32
	_ = v161
	var v169 int64
	_ = v169
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int64
	_ = v191
	var v193 int64
	_ = v193
	var v201 int32
	_ = v201
	var v217 int32
	_ = v217
	var v220 int64
	_ = v220
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v264 int32
	_ = v264
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v380 int32
	_ = v380
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420, v420__h uint64
	_, _ = v420, v420__h
	var v423 int32
	_ = v423
	var v424, v424__h uint64
	_, _ = v424, v424__h
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int64
	_ = v466
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v476 int32
	_ = v476
	var v478 int64
	_ = v478
	var v480 int64
	_ = v480
	var v483 int64
	_ = v483
	var v494 int32
	_ = v494
	var v502 int32
	_ = v502
	var v503 int64
	_ = v503
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v521 int32
	_ = v521
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v553 int32
	_ = v553
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v595 int64
	_ = v595
	var v596 int64
	_ = v596
	var v598 int64
	_ = v598
	var v600 int64
	_ = v600
	var v603 int64
	_ = v603
	var v605 int64
	_ = v605
	var v607 int64
	_ = v607
	var v609 int64
	_ = v609
	var v631 int64
	_ = v631
	var v634 int32
	_ = v634
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v673 int32
	_ = v673
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v704 int32
	_ = v704
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v737 int32
	_ = v737
	var v741 int64
	_ = v741
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v768 int32
	_ = v768
	var v784 int64
	_ = v784
	var v786 int32
	_ = v786
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v815 int32
	_ = v815
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v844 int32
	_ = v844
	var v857 int64
	_ = v857
	var v859 int32
	_ = v859
	var v862 int32
	_ = v862
	var v867 int32
	_ = v867
	var v882 int32
	_ = v882
	var v895 int64
	_ = v895
	var v897 int32
	_ = v897
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v906 int32
	_ = v906
	var v913 int32
	_ = v913
	var v943 int32
	_ = v943
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v951 int32
	_ = v951
	var v957 int32
	_ = v957
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v965 int32
	_ = v965
	var v970 int32
	_ = v970
	var v974 int32
	_ = v974
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1003 int32
	_ = v1003
	var v1004 int64
	_ = v1004
	var v1007 int32
	_ = v1007
	var v1020 int32
	_ = v1020
	var v1024 int64
	_ = v1024
	var v1026 int32
	_ = v1026
	var v1029 int32
	_ = v1029
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1051 int32
	_ = v1051
	var v1056 int32
	_ = v1056
	var v1063 int32
	_ = v1063
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1077 int32
	_ = v1077
	var v1078 int32
	_ = v1078
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1088 int32
	_ = v1088
	var v1100 int32
	_ = v1100
	var v1107 int32
	_ = v1107
	var v1119 int32
	_ = v1119
	var v1124 int32
	_ = v1124
	var v1130 int32
	_ = v1130
	var v1132 int32
	_ = v1132
	var v1137 int32
	_ = v1137
	var v1141 int32
	_ = v1141
	var v1145 int32
	_ = v1145
	var v1151 int32
	_ = v1151
	var v1154 int32
	_ = v1154
	var v1163 int32
	_ = v1163
	var v1164 int32
	_ = v1164
	var v1167 int32
	_ = v1167
	var v1170 int32
	_ = v1170
	var v1173 int32
	_ = v1173
	var v1179 int32
	_ = v1179
	var v1191 int32
	_ = v1191
	var v1197 int32
	_ = v1197
	var v1204 int32
	_ = v1204
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1211 int32
	_ = v1211
	var v1213 int32
	_ = v1213
	var v1216 int32
	_ = v1216
	var v1218 int32
	_ = v1218
	var v1221 int32
	_ = v1221
	var v1224 int32
	_ = v1224
	var v1227 int32
	_ = v1227
	var v1228 int32
	_ = v1228
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1237 int32
	_ = v1237
	var v1238 int32
	_ = v1238
	var v1239 int32
	_ = v1239
	var v1240 int64
	_ = v1240
	var v1244 int32
	_ = v1244
	var v1247 int32
	_ = v1247
	var v1251 int32
	_ = v1251
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1255 int32
	_ = v1255
	var v1259 int32
	_ = v1259
	var v1260 int32
	_ = v1260
	var v1262 int32
	_ = v1262
	var v1265 int32
	_ = v1265
	var v1269 int32
	_ = v1269
	var v1280 int32
	_ = v1280
	var v1284 int32
	_ = v1284
	var v1294 int32
	_ = v1294
	var v1295 int32
	_ = v1295
	var v1296 int32
	_ = v1296
	var v1300 int32
	_ = v1300
	var v1303 int32
	_ = v1303
	var v1307 int32
	_ = v1307
	var v1309 int32
	_ = v1309
	var v1311 int32
	_ = v1311
	var v1322 int32
	_ = v1322
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1330 int32
	_ = v1330
	var v1332 int64
	_ = v1332
	var v1334 int64
	_ = v1334
	var v1337 int64
	_ = v1337
	var v1342 int32
	_ = v1342
	var v1345 int32
	_ = v1345
	var v1349 int32
	_ = v1349
	var v1357 int32
	_ = v1357
	var v1366 int32
	_ = v1366
	var v1374 int32
	_ = v1374
	var v1378 int32
	_ = v1378
	var v1379 int32
	_ = v1379
	var v1380 int32
	_ = v1380
	var v1382 int32
	_ = v1382
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1389 int32
	_ = v1389
	var v1392 int32
	_ = v1392
	var v1396 int32
	_ = v1396
	var v1407 int32
	_ = v1407
	var v1411 int32
	_ = v1411
	var v1421 int32
	_ = v1421
	var v1422 int32
	_ = v1422
	var v1423 int32
	_ = v1423
	var v1427 int32
	_ = v1427
	var v1430 int32
	_ = v1430
	var v1434 int32
	_ = v1434
	var v1436 int32
	_ = v1436
	var v1438 int32
	_ = v1438
	var v1447 int32
	_ = v1447
	var v1452 int32
	_ = v1452
	var v1453 int32
	_ = v1453
	var v1459 int32
	_ = v1459
	var v1460 int32
	_ = v1460
	var v1461 int32
	_ = v1461
	var v1462 int64
	_ = v1462
	var v1463 int64
	_ = v1463
	var v1465 int64
	_ = v1465
	var v1467 int64
	_ = v1467
	var v1470 int64
	_ = v1470
	var v1472 int64
	_ = v1472
	var v1474 int64
	_ = v1474
	var v1476 int64
	_ = v1476
	var v1498 int64
	_ = v1498
	var v1501 int32
	_ = v1501
	var v1509 int32
	_ = v1509
	var v1551 int32
	_ = v1551
	var v1552 int32
	_ = v1552
	var v1557 int32
	_ = v1557
	var v1558 int32
	_ = v1558
	var v1559 int32
	_ = v1559
	var v1564 int32
	_ = v1564
	var v1570 int32
	_ = v1570
	var v1571 int32
	_ = v1571
	var v1572 int64
	_ = v1572
	var v1575 int32
	_ = v1575
	var v1576 int32
	_ = v1576
	var v1584 int32
	_ = v1584
	var v1585 int32
	_ = v1585
	var v1587 int32
	_ = v1587
	var v1590 int32
	_ = v1590
	var v1591 int64
	_ = v1591
	var v1594 int32
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1601 int32
	_ = v1601
	var v1603 int32
	_ = v1603
	var v1618 int32
	_ = v1618
	var v1621 int32
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1630 int32
	_ = v1630
	var v1631 int64
	_ = v1631
	var v1632 int32
	_ = v1632
	var v1638 int32
	_ = v1638
	var v1645 int64
	_ = v1645
	var v1649 int32
	_ = v1649
	var v1656 int32
	_ = v1656
	var v1662 int32
	_ = v1662
	v7 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(48)
	m.G0 = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if l0&int32(2) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v26 + int32(48)
	return v1662
L2:
	;
	v1551 = int32(0)
	v1552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 1))))
	if v1552&int32(64) == v1551 {
		v1662 = v1551
		goto L1
	} else {
		goto L395
	}
L3:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 25, 1))))
	if v32&int32(16) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v36 = v26 + int32(8)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
	if base.Ui32(v38) <= base.Ui32(int32(31)) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v643 = m.G0
	v645 = v643 - int32(16)
	m.G0 = v645
	v649 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31-int32(2))), 0, 2))))
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 168, 4)))
	v651 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 42, 1))))
	if v651 < int32(0) {
		goto L162
	} else {
		goto L163
	}
L7:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8879203), int32(8706390), int32(1929))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v49 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8))) = v49
	v51 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 8))) = v51
	v53 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 8))) = v53
	v55 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 24, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 24, 8))) = v55
	v61 = int32(0)
	F__Z23lock_init_prdt_from_mbrP9lock_prdtP7rtr_mbrmP16mem_block_info_t(m, v26+int32(40), v26+int32(8), v61, v61)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L10
	} else {
		goto L12
	}
L10:
	;
	return int32(0)
L11:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L12:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v66 = int32(40)
	v67 = v26 + v66
	v68 = m.G0
	v70 = v68 - int32(16)
	m.G0 = v70
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v66)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v66)), 0, 4)))
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 8)))
	v82 = F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t(m, v70+int32(12), int32(27587696), v81)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L10
	} else {
		goto L14
	}
L13:
	;
	goto L132
L14:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	if v85 == int32(0) {
		v521 = v7
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v92 = v85
	goto L16
L16:
	;
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 40, 8)))
	if v111 != v81 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v521 = v7
	goto L13
L18:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 16, 4)))
	if v514 != 0 {
		v92 = v514
		goto L16
	} else {
		goto L131
	}
L19:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 48, 4)))
	if v113 == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 64, 1))))
	if v116&int32(1) == int32(0) {
		goto L18
	} else {
		goto L21
	}
L21:
	;
	v128 = v85
	goto L22
L22:
	;
	v144 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 40, 8)))
	if v144 != v81 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v521 = v7
	goto L13
L24:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 16, 4)))
	if v513 != 0 {
		v128 = v513
		goto L22
	} else {
		goto L130
	}
L25:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 48, 4)))
	if v146 == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 64, 1))))
	if v149&int32(1) == int32(0) {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L28
L28:
	;
	v161 = v128
	v169 = v81
	goto L31
L29:
	;
	goto L127
L30:
	;
	v502 = int32(m.ExcTag)
	v503 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v70
	F__ZN9LockGuardD2Ev(m, v82)
	mBase = m.M
	v507 = m.ExcPending
	if v507 != 0 {
		goto L10
	} else {
		goto L126
	}
L31:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	if v177 == v77 {
		v193 = v169
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	goto L46
L33:
	;
	goto L32
L34:
	;
	v201 = v161
	goto L40
L35:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 56, 4)))
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179&int32(7))), 16858847, 1))))
	if v182 != 0 {
		v193 = v169
		goto L34
	} else {
		goto L36
	}
L36:
	;
	if v179&int32(10240) != int32(8192) {
		v193 = v169
		goto L34
	} else {
		goto L37
	}
L37:
	;
	v189 = F__ZL20lock_prdt_consistentP9lock_prdtS0_m(m, v161+int32(68), v67)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L30
	} else {
		goto L38
	}
L38:
	;
	if v189 != 0 {
		goto L33
	} else {
		goto L39
	}
L39:
	;
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 40, 8)))
	v193 = v191
	goto L34
L40:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 16, 4)))
	if v217 == int32(0) {
		v521 = v7
		goto L13
	} else {
		goto L42
	}
L41:
	;
	v161 = v217
	v169 = v193
	goto L31
L42:
	;
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 40, 8)))
	if v220 != v193 {
		v201 = v217
		goto L40
	} else {
		goto L43
	}
L43:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 48, 4)))
	if v222 == int32(0) {
		v201 = v217
		goto L40
	} else {
		goto L44
	}
L44:
	;
	v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 64, 1))))
	if v225&int32(1) == int32(0) {
		v201 = v217
		goto L40
	} else {
		goto L45
	}
L45:
	;
	goto L41
L46:
	;
	v232 = v77 + int32(88)
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 1))))
	if v239&int32(15) == int32(0) {
		goto L50
	} else {
		goto L51
	}
L47:
	;
	if v380 != 0 {
		goto L96
	} else {
		goto L97
	}
L49:
	;
	goto L47
L50:
	;
	v245 = int32(10)
	v247 = base.AtomicRmwCmpxchg32(m, v232, int32(4), int32(0), v245)
	v380 = v247 & v245
	goto L49
L51:
	;
	goto L52
L52:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 4, 4)))
	v253 = v251 & int32(1073741823)
	v254 = m.G1
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254+int32(4))), 0, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 20, 4)))
	if v253 != v258 {
		goto L57
	} else {
		goto L58
	}
L53:
	;
	v380 = v373
	goto L49
L54:
	;
	v373 = v367
	goto L53
L55:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 16, 4))) = v343
	v346 = v257 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 12, 4))) = v346
	v349 = v77 + int32(104)
	if v343 != v346 {
		goto L92
	} else {
		goto L93
	}
L56:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4)))
	if v330 == int32(0) {
		v340 = v327
		goto L55
	} else {
		goto L88
	}
L57:
	;
	v283 = int32(56)
	if v253 == int32(1073741822) {
		v367 = v283
		goto L54
	} else {
		goto L64
	}
L58:
	;
	if v250&int32(8) == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	if v250&int32(3) != int32(1) {
		goto L57
	} else {
		goto L62
	}
L60:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4)))
	if int32(0) <= v264 {
		goto L59
	} else {
		goto L61
	}
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4))) = int32(0)
	v327 = v251 & int32(1073741824)
	goto L56
L62:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v276) {
		v367 = int32(6)
		goto L54
	} else {
		goto L63
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4))) = v276 + int32(1)
	v373 = int32(0)
	goto L53
L64:
	;
	if v253 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	if v250&int32(128) != 0 {
		goto L71
	} else {
		goto L72
	}
L66:
	;
	if v251 == int32(0) {
		goto L65
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v373 = int32(10)
	goto L53
L69:
	;
	if v250&int32(4) != 0 {
		goto L65
	} else {
		goto L70
	}
L70:
	;
	goto L68
L71:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 76, 4)))
	if v295 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	v308 = v258
	goto L73
L73:
	;
	v313 = base.AtomicRmwCmpxchg32(m, v232, int32(4), v251, v308|v251&int32(1073741824))
	if v251 != v313 {
		goto L80
	} else {
		goto L81
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 76, 4))) = int32(-12)
	goto L76
L75:
	;
	goto L76
L76:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 80, 4))) = v77 + int32(104)
	if v300 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v306 = v258 | int32(-2147483648)
	goto L79
L78:
	;
	v306 = v258
	goto L79
L79:
	;
	v308 = v306
	goto L73
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 80, 4))) = int32(0)
	v317 = int32(12)
	if v250&v317 == v317 {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	goto L82
L82:
	;
	if v250&int32(8) == int32(0) {
		v340 = v251
		goto L55
	} else {
		goto L87
	}
L83:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 8, 4)))
	if v321 != 0 {
		v367 = v283
		goto L54
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v373 = int32(10)
	goto L53
L86:
	;
	goto L85
L87:
	;
	v327 = v251
	goto L56
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 80, 4))) = int32(0)
	if v250&int32(4) != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v339 = int32(56)
	goto L91
L90:
	;
	v339 = int32(10)
	goto L91
L91:
	;
	v373 = v339
	goto L53
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343-int32(4))), 0, 4))) = v349
	goto L94
L93:
	;
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 72, 4))) = v349
	v355 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 80, 4))) = v355
	if v340 == v355 {
		v367 = v355
		goto L54
	} else {
		goto L95
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 20, 4))) = int32(0)
	v367 = int32(62)
	goto L54
L96:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v232)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L30
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 1280, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8))) = int64(0)
	if v386 == int32(0) {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	goto L98
L100:
	;
	v430 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 2))) = uint16(v430)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v427
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v430
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = v161
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 168, 4)))
	v439 = int32(40)
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v439)), 0, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441+v439)), 0, 4)))
	v446 = base.AtomicLoad32_8u(m, v444, int32(192))
	if v446 == int32(1) {
		goto L112
	} else {
		goto L113
	}
L101:
	;
	v427 = v230
	goto L100
L102:
	;
	goto L103
L103:
	;
	if v230 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v427 = int32(0)
	goto L100
L105:
	;
	goto L106
L106:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 8, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394+int32(24))), 0, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394+int32(36))), 0, 4)))
	v402 = v400 + int32(32)
	if base.Ui32(v397) < base.Ui32(v402) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v405 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v386, int32(32))
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L30
	} else {
		goto L110
	}
L108:
	;
	v412 = v394
	v413 = v402
	v414 = v400
	goto L109
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412+int32(36))), 0, 4))) = v413
	v418 = v412 + v414
	v419 = int32(16)
	v423 = int32(0)
	base.Simd_p_fx42(m, v230, v418)
	v427 = v418
	goto L100
L110:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405+int32(36))), 0, 4)))
	v412 = v405
	v413 = v409 + int32(32)
	v414 = v409
	goto L109
L111:
	;
	goto L29
L112:
	;
	v449 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 1496, 4))) = v449
	v494 = v449
	goto L111
L113:
	;
	goto L114
L114:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 1464, 4)))
	if v452 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v464 = F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb(m, v70+int32(4), int32(10499), v81, v438, int32(0), v28, v444, int32(1))
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L30
	} else {
		goto L119
	}
L116:
	;
	v455 = F__Z21thd_lock_wait_timeoutP3THD(m, v452)
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L30
	} else {
		goto L117
	}
L117:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 4)))
	if v457 != 0 {
		goto L115
	} else {
		goto L118
	}
L118:
	;
	v458 = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 1496, 4))) = v458
	v494 = v458
	goto L111
L119:
	;
	if v67 != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v466 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 68, 8))) = v466
	goto L122
L121:
	;
	goto L122
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 196, 4))) = l3
	v470 = int32(0)
	v471 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
	if v471&int32(64) == v470 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v494 = int32(15)
	goto L111
L124:
	;
	v476 = int32(27551240)
	v478 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551240, 0, 8)))
	v480 = v478 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551240, 0, 8))) = v480
	v483 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551248, 0, 8)))
	if v478 < v483 {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551248, 0, 8))) = v480
	goto L123
L126:
	;
	{
		m.ExcTag = uint32(v502)
		m.ExcVals[0] = uint64(v503)
		m.ExcPending = 1
	}
	goto L10
L127:
	;
	v509 = F___pthread_mutex_unlock(m, v232)
	mBase = m.M
	v521 = v494
	goto L13
L130:
	;
	goto L23
L131:
	;
	goto L17
L132:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v541 = int32(27587616)
	v542 = F___pthread_mutex_lock(m, v541)
	mBase = m.M
	v545 = base.AtomicRmwSub32(m, v538&int32(-64), int32(0), int32(-2147483648))
	v547 = F_pthread_cond_signal(m, int32(27587640))
	mBase = m.M
	v549 = F___pthread_mutex_unlock(m, v541)
	mBase = m.M
	goto L135
L133:
	;
	goto L136
L135:
	;
	goto L133
L136:
	;
	v553 = int32(27587584)
	goto L140
L137:
	;
	if v521 != 0 {
		goto L152
	} else {
		goto L153
	}
L139:
	;
	goto L137
L140:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	v565 = int32(1)
	v569 = v564 & int32(2147483647)
	if v569 != v565 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	if v576 != 0 {
		goto L149
	} else {
		goto L150
	}
L142:
	;
	v572 = v564 - v565
	goto L144
L143:
	;
	v572 = int32(0)
	goto L144
L144:
	;
	if v569 != int32(2147483647) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v576 = v572
	goto L147
L146:
	;
	v576 = int32(0)
	goto L147
L147:
	;
	v578 = base.AtomicRmwCmpxchg32(m, v553, int32(0), v564, v576)
	if v578 != v564 {
		goto L140
	} else {
		goto L148
	}
L148:
	;
	goto L141
L149:
	;
	goto L139
L150:
	;
	v580 = int32(0)
	if base.B2i32(v563 == v580)&base.B2i32(v580 <= v564) != 0 {
		goto L149
	} else {
		goto L151
	}
L151:
	;
	F___wasilibc_futex_wake_wasix(m, v553, v569)
	mBase = m.M
	goto L149
L152:
	;
	m.G0 = v70 + int32(16)
	if v521 != 0 {
		v1662 = v521
		goto L1
	} else {
		goto L159
	}
L153:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 172, 4)))
	if v592 != 0 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v593 = v65 + int32(172)
	goto L156
L155:
	;
	v593 = int32(0)
	goto L156
L156:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 168, 4)))
	v595 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 56, 8)))
	v596 = int64(56)
	v598 = int64(65280)
	v600 = int64(40)
	v603 = int64(16711680)
	v605 = int64(24)
	v607 = int64(4278190080)
	v609 = int64(8)
	v631 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 72, 8)))
	if base.Ui64(v631) <= base.Ui64(v595<<(uint(v596)%64)|v595&v598<<(uint(v600)%64)|(v595&v603<<(uint(v605)%64)|v595&v607<<(uint(v609)%64))|(int64(base.Ui64(v595)>>(uint(v609)%64))&v607|int64(base.Ui64(v595)>>(uint(v605)%64))&v603|(int64(base.Ui64(v595)>>(uint(v600)%64))&v598|int64(base.Ui64(v595)>>(uint(v596)%64))))) {
		goto L152
	} else {
		goto L157
	}
L157:
	;
	F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t(m, v65, v593, v631, l4)
	mBase = m.M
	v634 = m.ExcPending
	if v634 != 0 {
		goto L10
	} else {
		goto L158
	}
L158:
	;
	goto L152
L159:
	;
	v640 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v640)
	goto L2
L160:
	;
	m.G0 = v645 + int32(16)
	if v1509 != 0 {
		v1662 = v1509
		goto L1
	} else {
		goto L394
	}
L161:
	;
	v730 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	v731 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 2))))
	v732 = int32(40)
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v732)), 0, 4)))
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734+v732)), 0, 4)))
	v741 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 0, 8)))
	v742 = F__ZN9LockGuardC2ERN10lock_sys_t10hash_tableE9page_id_t(m, v645+int32(12), int32(27587688), v741)
	mBase = m.M
	v743 = m.ExcPending
	if v743 != 0 {
		goto L10
	} else {
		goto L174
	}
L162:
	;
	v654 = int32(37)
	if v649&int32(65535) == int32(0) {
		v1509 = v654
		goto L160
	} else {
		goto L165
	}
L163:
	;
	goto L164
L164:
	;
	v695 = int32(37)
	v696 = int32(8)
	v704 = (v649<<(uint(v696)%32) | int32(base.Ui32(v649&int32(65280))>>(uint(v696)%32))) & int32(65535)
	if base.Ui32(v704) < base.Ui32(int32(116)) {
		v1509 = v695
		goto L160
	} else {
		goto L169
	}
L165:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v663 = int32(8)
	v673 = (v660 - int32(1)) & (v31 + (v649<<(uint(v663)%32)|int32(base.Ui32(v649&int32(65280))>>(uint(v663)%32)))&int32(65535))
	if base.Ui32(v673) < base.Ui32(int32(112)) {
		v1509 = v654
		goto L160
	} else {
		goto L166
	}
L166:
	;
	v678 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650+int32(40))), 0, 2))))
	v679 = int32(8)
	if base.Ui32((v678<<(uint(v679)%32)|int32(base.Ui32(v678)>>(uint(v679)%32)))&int32(65535)) < base.Ui32(v673) {
		v1509 = v654
		goto L160
	} else {
		goto L167
	}
L167:
	;
	v687 = v673 + v650
	v690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v687-int32(5))), 0, 1))))
	if v690&int32(16) != 0 {
		v1509 = v654
		goto L160
	} else {
		goto L168
	}
L168:
	;
	v729 = v687 - int32(4)
	goto L161
L169:
	;
	v709 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650+int32(40))), 0, 2))))
	v710 = int32(8)
	if base.Ui32((v709<<(uint(v710)%32)|int32(base.Ui32(v709)>>(uint(v710)%32)))&int32(65535)) < base.Ui32(v704) {
		v1509 = v695
		goto L160
	} else {
		goto L170
	}
L170:
	;
	v718 = v704 + v650
	v721 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718-int32(6))), 0, 1))))
	if v721&int32(16) != 0 {
		v1509 = v695
		goto L160
	} else {
		goto L171
	}
L171:
	;
	v729 = v718 - int32(5)
	goto L161
L172:
	;
	goto L358
L173:
	;
	v818 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v818)
	v820 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 25, 1))))
	if v820&int32(16) == int32(0) {
		goto L187
	} else {
		goto L188
	}
L174:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 0, 4)))
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 4)))
	if v745 != 0 {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v746 = int32(8)
	v753 = int32(3)
	v754 = int32(base.Ui32((v731<<(uint(v746)%32)|int32(base.Ui32(v731)>>(uint(v746)%32)))&int32(65528)) >> (uint(v753) % 32))
	v768 = v745
	goto L178
L176:
	;
	goto L177
L177:
	;
	v815 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v815)
	v1357 = v815
	v1366 = v744
	goto L172
L178:
	;
	v784 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 40, 8)))
	if v784 != v741 {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	goto L177
L180:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 16, 4)))
	if v791 != 0 {
		v768 = v791
		goto L178
	} else {
		goto L184
	}
L181:
	;
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768)), 48, 4)))
	if base.Ui32(v786) <= base.Ui32(v754) {
		goto L180
	} else {
		goto L182
	}
L182:
	;
	v789 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v768+int32(base.Ui32(v754)>>(uint(v753)%32)))), 64, 1))))
	if int32(1)<<(uint(v754&int32(7))%32)&v789 != 0 {
		goto L173
	} else {
		goto L183
	}
L183:
	;
	goto L180
L184:
	;
	goto L179
L185:
	;
	goto L355
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 196, 4))) = l3
	v1322 = int32(15)
	v1324 = int32(0)
	v1325 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569456), int32(0), 4)))))
	if v1325&int32(64) == v1324 {
		v1342 = v1322
		goto L185
	} else {
		goto L353
	}
L187:
	;
	v826 = v645 + int32(4)
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 4)))
	v829 = int32(0)
	if v754 == int32(1) {
		goto L193
	} else {
		goto L194
	}
L188:
	;
	goto L189
L189:
	;
	goto L324
L190:
	;
	v1051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 4, 4)))
	if v1051 == int32(0) {
		goto L255
	} else {
		goto L256
	}
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 4, 4))) = v1040
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 0, 4))) = v1041
	goto L190
L192:
	;
	goto L216
L193:
	;
	if v828 == int32(0) {
		goto L196
	} else {
		goto L197
	}
L194:
	;
	goto L195
L195:
	;
	if v828 == int32(0) {
		goto L206
	} else {
		goto L207
	}
L196:
	;
	v1040 = v829
	v1041 = v829
	goto L191
L197:
	;
	goto L198
L198:
	;
	v844 = v828
	goto L199
L199:
	;
	v857 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 40, 8)))
	if v857 != v741 {
		goto L201
	} else {
		goto L202
	}
L200:
	;
	v1040 = v829
	v1041 = v829
	goto L191
L201:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 16, 4)))
	if v867 != 0 {
		v844 = v867
		goto L199
	} else {
		goto L205
	}
L202:
	;
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 48, 4)))
	if base.Ui32(v859) < base.Ui32(int32(2)) {
		goto L201
	} else {
		goto L203
	}
L203:
	;
	v862 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 64, 1))))
	if v862&int32(2) == int32(0) {
		goto L201
	} else {
		goto L204
	}
L204:
	;
	v906 = v844
	v913 = v829
	goto L192
L205:
	;
	goto L200
L206:
	;
	v1040 = v829
	v1041 = v829
	goto L191
L207:
	;
	goto L208
L208:
	;
	v882 = v828
	goto L209
L209:
	;
	v895 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v882)), 40, 8)))
	if v895 != v741 {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	v1040 = int32(0)
	v1041 = v829
	goto L191
L211:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v882)), 16, 4)))
	if v902 != 0 {
		v882 = v902
		goto L209
	} else {
		goto L215
	}
L212:
	;
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v882)), 48, 4)))
	if base.Ui32(v897) <= base.Ui32(v754) {
		goto L211
	} else {
		goto L213
	}
L213:
	;
	v900 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v882+int32(base.Ui32(v754)>>(uint(int32(3))%32)))), 64, 1))))
	if int32(1)<<(uint(v754&int32(7))%32)&v900 != 0 {
		v906 = v882
		v913 = int32(0)
		goto L192
	} else {
		goto L214
	}
L214:
	;
	goto L211
L215:
	;
	goto L210
L216:
	;
	v943 = int32(0)
	v946 = v943
	v947 = v906
	v951 = v943
	v957 = v829
	goto L219
L219:
	;
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 0, 4)))
	v961 = base.B2i32(v960 == v737)
	if v913&v961 == int32(0) {
		goto L224
	} else {
		goto L225
	}
L220:
	;
	v1040 = int32(0)
	v1041 = v947
	goto L191
L221:
	;
	goto L220
L222:
	;
	v1004 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 40, 8)))
	v1007 = v947
	goto L247
L223:
	;
	v1000 = v996
	v1001 = v997
	v1003 = int32(1)
	goto L222
L224:
	;
	if v960 == v737 {
		goto L227
	} else {
		goto L228
	}
L225:
	;
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 56, 4)))
	if v965&int32(774) != int32(2) {
		goto L224
	} else {
		goto L226
	}
L226:
	;
	v996 = v947
	v997 = v951
	goto L223
L227:
	;
	v1000 = v947
	v1001 = v951
	v1003 = v957
	goto L222
L228:
	;
	goto L229
L229:
	;
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947)), 56, 4)))
	v974 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(16874719)+v970&int32(7))), 0, 1))))
	if v974 != 0 {
		goto L230
	} else {
		goto L231
	}
L230:
	;
	v1000 = v947
	v1001 = v951
	v1003 = v957
	goto L222
L231:
	;
	goto L232
L232:
	;
	goto L233
L233:
	;
	if v970&int32(2048) != 0 {
		goto L236
	} else {
		goto L237
	}
L236:
	;
	v1000 = v947
	v1001 = v951
	v1003 = v957
	goto L222
L237:
	;
	goto L238
L238:
	;
	if int32(base.Ui32(v970&int32(1024))>>(uint(int32(10))%32))&int32(1) != 0 {
		goto L239
	} else {
		goto L240
	}
L239:
	;
	v1000 = v947
	v1001 = v951
	v1003 = v957
	goto L222
L240:
	;
	goto L241
L241:
	;
	if v913&v957 == int32(0) {
		goto L221
	} else {
		goto L242
	}
L242:
	;
	if v970&int32(25344) != int32(256) {
		goto L221
	} else {
		goto L243
	}
L243:
	;
	if v951 != 0 {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	v995 = v951
	goto L246
L245:
	;
	v995 = v946
	goto L246
L246:
	;
	v996 = v946
	v997 = v995
	goto L223
L247:
	;
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1007)), 16, 4)))
	if v1020 == int32(0) {
		goto L249
	} else {
		goto L250
	}
L248:
	;
	v946 = v1000
	v947 = v1020
	v951 = v1001
	v957 = v1003
	goto L219
L249:
	;
	v1040 = v1001
	v1041 = int32(0)
	goto L191
L250:
	;
	goto L251
L251:
	;
	v1024 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 40, 8)))
	if v1024 != v1004 {
		v1007 = v1020
		goto L247
	} else {
		goto L252
	}
L252:
	;
	v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020)), 48, 4)))
	if base.Ui32(v1026) <= base.Ui32(v754) {
		v1007 = v1020
		goto L247
	} else {
		goto L253
	}
L253:
	;
	v1029 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020+int32(base.Ui32(v754)>>(uint(int32(3))%32)))), 64, 1))))
	if int32(1)<<(uint(v754&int32(7))%32)&v1029 == int32(0) {
		v1007 = v1020
		goto L247
	} else {
		goto L254
	}
L254:
	;
	goto L248
L255:
	;
	v1357 = int32(0)
	v1366 = v744
	goto L172
L256:
	;
	goto L257
L257:
	;
	goto L258
L258:
	;
	v1056 = v737 + int32(88)
	v1063 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 0, 1))))
	if v1063&int32(15) == int32(0) {
		goto L262
	} else {
		goto L263
	}
L259:
	;
	if v1204 != 0 {
		goto L308
	} else {
		goto L309
	}
L261:
	;
	goto L259
L262:
	;
	v1069 = int32(10)
	v1071 = base.AtomicRmwCmpxchg32(m, v1056, int32(4), int32(0), v1069)
	v1204 = v1071 & v1069
	goto L261
L263:
	;
	goto L264
L264:
	;
	v1074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 0, 4)))
	v1075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 4, 4)))
	v1077 = v1075 & int32(1073741823)
	v1078 = m.G1
	v1081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078+int32(4))), 0, 4)))
	v1082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 20, 4)))
	if v1077 != v1082 {
		goto L269
	} else {
		goto L270
	}
L265:
	;
	v1204 = v1197
	goto L261
L266:
	;
	v1197 = v1191
	goto L265
L267:
	;
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 16, 4))) = v1167
	v1170 = v1081 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 12, 4))) = v1170
	v1173 = v737 + int32(104)
	if v1167 != v1170 {
		goto L304
	} else {
		goto L305
	}
L268:
	;
	v1154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 8, 4)))
	if v1154 == int32(0) {
		v1164 = v1151
		goto L267
	} else {
		goto L300
	}
L269:
	;
	v1107 = int32(56)
	if v1077 == int32(1073741822) {
		v1191 = v1107
		goto L266
	} else {
		goto L276
	}
L270:
	;
	if v1074&int32(8) == int32(0) {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	if v1074&int32(3) != int32(1) {
		goto L269
	} else {
		goto L274
	}
L272:
	;
	v1088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 20, 4)))
	if int32(0) <= v1088 {
		goto L271
	} else {
		goto L273
	}
L273:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 20, 4))) = int32(0)
	v1151 = v1075 & int32(1073741824)
	goto L268
L274:
	;
	v1100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v1100) {
		v1191 = int32(6)
		goto L266
	} else {
		goto L275
	}
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 20, 4))) = v1100 + int32(1)
	v1197 = int32(0)
	goto L265
L276:
	;
	if v1077 == int32(0) {
		goto L278
	} else {
		goto L279
	}
L277:
	;
	if v1074&int32(128) != 0 {
		goto L283
	} else {
		goto L284
	}
L278:
	;
	if v1075 == int32(0) {
		goto L277
	} else {
		goto L281
	}
L279:
	;
	goto L280
L280:
	;
	v1197 = int32(10)
	goto L265
L281:
	;
	if v1074&int32(4) != 0 {
		goto L277
	} else {
		goto L282
	}
L282:
	;
	goto L280
L283:
	;
	v1119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 76, 4)))
	if v1119 == int32(0) {
		goto L286
	} else {
		goto L287
	}
L284:
	;
	v1132 = v1082
	goto L285
L285:
	;
	v1137 = base.AtomicRmwCmpxchg32(m, v1056, int32(4), v1075, v1132|v1075&int32(1073741824))
	if v1075 != v1137 {
		goto L292
	} else {
		goto L293
	}
L286:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 76, 4))) = int32(-12)
	goto L288
L287:
	;
	goto L288
L288:
	;
	v1124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 80, 4))) = v737 + int32(104)
	if v1124 != 0 {
		goto L289
	} else {
		goto L290
	}
L289:
	;
	v1130 = v1082 | int32(-2147483648)
	goto L291
L290:
	;
	v1130 = v1082
	goto L291
L291:
	;
	v1132 = v1130
	goto L285
L292:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 80, 4))) = int32(0)
	v1141 = int32(12)
	if v1074&v1141 == v1141 {
		goto L295
	} else {
		goto L296
	}
L293:
	;
	goto L294
L294:
	;
	if v1074&int32(8) == int32(0) {
		v1164 = v1075
		goto L267
	} else {
		goto L299
	}
L295:
	;
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 8, 4)))
	if v1145 != 0 {
		v1191 = v1107
		goto L266
	} else {
		goto L298
	}
L296:
	;
	goto L297
L297:
	;
	v1197 = int32(10)
	goto L265
L298:
	;
	goto L297
L299:
	;
	v1151 = v1075
	goto L268
L300:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 80, 4))) = int32(0)
	if v1074&int32(4) != 0 {
		goto L301
	} else {
		goto L302
	}
L301:
	;
	v1163 = int32(56)
	goto L303
L302:
	;
	v1163 = int32(10)
	goto L303
L303:
	;
	v1197 = v1163
	goto L265
L304:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167-int32(4))), 0, 4))) = v1173
	goto L306
L305:
	;
	goto L306
L306:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 72, 4))) = v1173
	v1179 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 80, 4))) = v1179
	if v1164 == v1179 {
		v1191 = v1179
		goto L266
	} else {
		goto L307
	}
L307:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1056)), 20, 4))) = int32(0)
	v1191 = int32(62)
	goto L266
L308:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v1056)
	mBase = m.M
	v1209 = m.ExcPending
	if v1209 != 0 {
		goto L10
	} else {
		goto L311
	}
L309:
	;
	goto L310
L310:
	;
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 168, 4)))
	v1211 = int32(40)
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v1211)), 0, 4)))
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1213+v1211)), 0, 4)))
	v1218 = base.AtomicLoad32_8u(m, v1216, int32(192))
	if v1218 == int32(1) {
		goto L312
	} else {
		goto L313
	}
L311:
	;
	goto L310
L312:
	;
	v1221 = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 1496, 4))) = v1221
	v1342 = v1221
	goto L185
L313:
	;
	goto L314
L314:
	;
	goto L315
L315:
	;
	v1224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 1464, 4)))
	if v1224 == int32(0) {
		goto L318
	} else {
		goto L319
	}
L317:
	;
	v1239 = int32(m.ExcTag)
	v1240 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v645
	F__ZN9LockGuardD2Ev(m, v742)
	mBase = m.M
	v1244 = m.ExcPending
	if v1244 != 0 {
		goto L10
	} else {
		goto L323
	}
L318:
	;
	v1237 = F__Z15lock_rec_createRK21conflicting_lock_infoj9page_id_tPKhmP12dict_index_tP5trx_tb(m, v645+int32(4), int32(2819), v741, v1210, v754, v28, v1216, int32(1))
	mBase = m.M
	v1238 = m.ExcPending
	if v1238 != 0 {
		goto L317
	} else {
		goto L322
	}
L319:
	;
	v1227 = F__Z21thd_lock_wait_timeoutP3THD(m, v1224)
	mBase = m.M
	v1228 = m.ExcPending
	if v1228 != 0 {
		goto L317
	} else {
		goto L320
	}
L320:
	;
	v1229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1227)), 0, 4)))
	if v1229 != 0 {
		goto L318
	} else {
		goto L321
	}
L321:
	;
	v1230 = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 1496, 4))) = v1230
	v1342 = v1230
	goto L185
L322:
	;
	goto L186
L323:
	;
	{
		m.ExcTag = uint32(v1239)
		m.ExcVals[0] = uint64(v1240)
		m.ExcPending = 1
	}
	goto L10
L324:
	;
	v1247 = F___pthread_mutex_lock(m, int32(27587616))
	mBase = m.M
	v1251 = int32(0)
	v1252 = base.AtomicRmwSub32(m, v744&int32(-64), v1251, int32(-2147483648))
	v1253 = int32(27587640)
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 0, 4)))
	if v1255 == v1251 {
		goto L328
	} else {
		goto L329
	}
L325:
	;
	goto L337
L327:
	;
	v1280 = F___pthread_mutex_unlock(m, int32(27587616))
	mBase = m.M
	goto L325
L328:
	;
	v1259 = F___private_cond_signal(m, v1253, int32(1))
	mBase = m.M
	goto L327
L329:
	;
	goto L330
L330:
	;
	v1260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 12, 4)))
	if v1260 != 0 {
		goto L331
	} else {
		goto L332
	}
L331:
	;
	v1262 = int32(27587648)
	goto L334
L332:
	;
	goto L333
L333:
	;
	goto L327
L334:
	;
	v1265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587648, 0, 4)))
	v1269 = base.AtomicRmwCmpxchg32(m, v1262, int32(0), v1265, v1265+int32(1))
	if v1265 != v1269 {
		goto L334
	} else {
		goto L336
	}
L335:
	;
	F___wasilibc_futex_wake_wasix(m, v1262, int32(1))
	mBase = m.M
	goto L333
L336:
	;
	goto L335
L337:
	;
	v1284 = int32(27587584)
	goto L341
L338:
	;
	v1509 = int32(0)
	goto L160
L340:
	;
	goto L338
L341:
	;
	v1294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
	v1295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	v1296 = int32(1)
	v1300 = v1295 & int32(2147483647)
	if v1300 != v1296 {
		goto L343
	} else {
		goto L344
	}
L342:
	;
	if v1307 != 0 {
		goto L350
	} else {
		goto L351
	}
L343:
	;
	v1303 = v1295 - v1296
	goto L345
L344:
	;
	v1303 = int32(0)
	goto L345
L345:
	;
	if v1300 != int32(2147483647) {
		goto L346
	} else {
		goto L347
	}
L346:
	;
	v1307 = v1303
	goto L348
L347:
	;
	v1307 = int32(0)
	goto L348
L348:
	;
	v1309 = base.AtomicRmwCmpxchg32(m, v1284, int32(0), v1295, v1307)
	if v1309 != v1295 {
		goto L341
	} else {
		goto L349
	}
L349:
	;
	goto L342
L350:
	;
	goto L340
L351:
	;
	v1311 = int32(0)
	if base.B2i32(v1294 == v1311)&base.B2i32(v1311 <= v1295) != 0 {
		goto L350
	} else {
		goto L352
	}
L352:
	;
	F___wasilibc_futex_wake_wasix(m, v1284, v1300)
	mBase = m.M
	goto L350
L353:
	;
	v1330 = int32(27551240)
	v1332 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551240, 0, 8)))
	v1334 = v1332 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551240, 0, 8))) = v1334
	v1337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551248, 0, 8)))
	if v1332 < v1337 {
		v1342 = v1322
		goto L185
	} else {
		goto L354
	}
L354:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27551248, 0, 8))) = v1334
	v1342 = v1322
	goto L185
L355:
	;
	v1345 = F___pthread_mutex_unlock(m, v1056)
	mBase = m.M
	goto L356
L356:
	;
	v1349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 0, 4)))
	v1357 = v1342
	v1366 = v1349
	goto L172
L358:
	;
	v1374 = F___pthread_mutex_lock(m, int32(27587616))
	mBase = m.M
	v1378 = int32(0)
	v1379 = base.AtomicRmwSub32(m, v1366&int32(-64), v1378, int32(-2147483648))
	v1380 = int32(27587640)
	v1382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 0, 4)))
	if v1382 == v1378 {
		goto L362
	} else {
		goto L363
	}
L359:
	;
	goto L371
L361:
	;
	v1407 = F___pthread_mutex_unlock(m, int32(27587616))
	mBase = m.M
	goto L359
L362:
	;
	v1386 = F___private_cond_signal(m, v1380, int32(1))
	mBase = m.M
	goto L361
L363:
	;
	goto L364
L364:
	;
	v1387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587640, 12, 4)))
	if v1387 != 0 {
		goto L365
	} else {
		goto L366
	}
L365:
	;
	v1389 = int32(27587648)
	goto L368
L366:
	;
	goto L367
L367:
	;
	goto L361
L368:
	;
	v1392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587648, 0, 4)))
	v1396 = base.AtomicRmwCmpxchg32(m, v1389, int32(0), v1392, v1392+int32(1))
	if v1392 != v1396 {
		goto L368
	} else {
		goto L370
	}
L369:
	;
	F___wasilibc_futex_wake_wasix(m, v1389, int32(1))
	mBase = m.M
	goto L367
L370:
	;
	goto L369
L371:
	;
	v1411 = int32(27587584)
	goto L375
L372:
	;
	v1447 = int32(0)
	if base.B2i32(v1357 == v1447)&v730 == v1447 {
		v1509 = v1357
		goto L160
	} else {
		goto L387
	}
L374:
	;
	goto L372
L375:
	;
	v1421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
	v1422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
	v1423 = int32(1)
	v1427 = v1422 & int32(2147483647)
	if v1427 != v1423 {
		goto L377
	} else {
		goto L378
	}
L376:
	;
	if v1434 != 0 {
		goto L384
	} else {
		goto L385
	}
L377:
	;
	v1430 = v1422 - v1423
	goto L379
L378:
	;
	v1430 = int32(0)
	goto L379
L379:
	;
	if v1427 != int32(2147483647) {
		goto L380
	} else {
		goto L381
	}
L380:
	;
	v1434 = v1430
	goto L382
L381:
	;
	v1434 = int32(0)
	goto L382
L382:
	;
	v1436 = base.AtomicRmwCmpxchg32(m, v1411, int32(0), v1422, v1434)
	if v1436 != v1422 {
		goto L375
	} else {
		goto L383
	}
L383:
	;
	goto L376
L384:
	;
	goto L374
L385:
	;
	v1438 = int32(0)
	if base.B2i32(v1421 == v1438)&base.B2i32(v1438 <= v1422) != 0 {
		goto L384
	} else {
		goto L386
	}
L386:
	;
	F___wasilibc_futex_wake_wasix(m, v1411, v1427)
	mBase = m.M
	goto L384
L387:
	;
	v1452 = int32(0)
	v1453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 1))))
	if v1453&int32(64) != 0 {
		v1509 = v1452
		goto L160
	} else {
		goto L388
	}
L388:
	;
	v1459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 172, 4)))
	if v1459 != 0 {
		goto L389
	} else {
		goto L390
	}
L389:
	;
	v1460 = v642 + int32(172)
	goto L391
L390:
	;
	v1460 = int32(0)
	goto L391
L391:
	;
	v1461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 168, 4)))
	v1462 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1461)), 56, 8)))
	v1463 = int64(56)
	v1465 = int64(65280)
	v1467 = int64(40)
	v1470 = int64(16711680)
	v1472 = int64(24)
	v1474 = int64(4278190080)
	v1476 = int64(8)
	v1498 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 72, 8)))
	if base.Ui64(v1498) <= base.Ui64(v1462<<(uint(v1463)%64)|v1462&v1465<<(uint(v1467)%64)|(v1462&v1470<<(uint(v1472)%64)|v1462&v1474<<(uint(v1476)%64))|(int64(base.Ui64(v1462)>>(uint(v1476)%64))&v1474|int64(base.Ui64(v1462)>>(uint(v1472)%64))&v1470|(int64(base.Ui64(v1462)>>(uint(v1467)%64))&v1465|int64(base.Ui64(v1462)>>(uint(v1463)%64))))) {
		v1509 = v1452
		goto L160
	} else {
		goto L392
	}
L392:
	;
	F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t(m, v642, v1460, v1498, l4)
	mBase = m.M
	v1501 = m.ExcPending
	if v1501 != 0 {
		goto L10
	} else {
		goto L393
	}
L393:
	;
	v1509 = v1452
	goto L160
L394:
	;
	goto L2
L395:
	;
	v1557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v1558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1557)), 168, 4)))
	v1559 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1558)), 64, 2))))
	if v1559 != 0 {
		v1662 = v1551
		goto L1
	} else {
		goto L396
	}
L396:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 8))) = int64(36028797018963968)
	if l0&int32(1) != 0 {
		goto L397
	} else {
		goto L398
	}
L397:
	;
	v1618 = int32(0)
	if l0&int32(4) != 0 {
		v1662 = v1618
		goto L1
	} else {
		goto L402
	}
L398:
	;
	v1564 = int32(0)
	v1570 = F__Z29trx_undo_report_row_operationP9que_thr_tP12dict_index_tPK8dtuple_tPK5upd_tmPKhPKtPy(m, l3, v28, l2, v1564, v1564, v1564, v1564, v26+int32(8))
	mBase = m.M
	v1571 = m.ExcPending
	if v1571 != 0 {
		goto L10
	} else {
		goto L399
	}
L399:
	;
	if v1570 != 0 {
		v1662 = v1570
		goto L1
	} else {
		goto L400
	}
L400:
	;
	v1572 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 8)))
	if v1572 == int64(36028797018963968) {
		goto L397
	} else {
		goto L401
	}
L401:
	;
	v1575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v1576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4)))
	v1584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1575+int32(base.Ui32(v1576)>>(uint(int32(10))%32))&int32(1023)*int32(20))), 0, 4)))
	v1585 = int32(40)
	v1587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v1585)), 0, 4)))
	v1590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1587+v1585)), 0, 4)))
	v1591 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1590)), 72, 8)))
	v1594 = base.I32_wrap_i64(int64(base.Ui64(v1591) >> (uint(int64(32)) % 64)))
	v1595 = int32(8)
	v1601 = v1594<<(uint(v1595)%32) | int32(base.Ui32(v1594&int32(65280))>>(uint(v1595)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1584)), 0, 2))) = uint16(v1601)
	v1603 = base.I32_wrap_i64(v1591)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1584)), 2, 4))) = int32(base.Ui32((v1603^base.I32_rotr(v1603, int32(16)))&int32(-16711936))>>(uint(v1595)%32)) ^ base.I32_rotr(v1603, v1595)
	goto L397
L402:
	;
	v1621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v1622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4)))
	v1630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1621+int32(base.Ui32(v1622)>>(uint(int32(10))%32))&int32(1023)*int32(20))), 20, 4)))
	v1631 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 8)))
	v1632 = base.I32_wrap_i64(v1631)
	v1638 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1630)), 3, 4))) = int32(base.Ui32((v1632^base.I32_rotr(v1632, int32(16)))&int32(-16711936))>>(uint(v1638)%32)) ^ base.I32_rotr(v1632, v1638)
	v1645 = int64(base.Ui64(v1631) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1630)), 2, 1))) = uint8(v1645)
	v1649 = base.I32_wrap_i64(int64(base.Ui64(v1631) >> (uint(int64(40)) % 64)))
	v1656 = v1649<<(uint(v1638)%32) | int32(base.Ui32(v1649&int32(65280))>>(uint(v1638)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1630)), 0, 2))) = uint16(v1656)
	v1662 = v1618
	goto L1
}
func F__ZL25row_ins_foreign_trx_printP5trx_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	v9 = int32(0)
	v13 = base.AtomicRmwCmpxchg32(m, int32(27587584), v9, v9, int32(2147483647))
	if v13 != 0 {
		F__ZN9srw_lock_ILb1EE7wr_waitEv(m, int32(27587584))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1280, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(28))), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1328, 4)))
			v27 = int32(27587584)
			for {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
				v39 = int32(1)
				v43 = v38 & int32(2147483647)
				if v43 != v39 {
					v46 = v38 - v39
				} else {
					v46 = int32(0)
				}
				if v43 != int32(2147483647) {
					v50 = v46
				} else {
					v50 = int32(0)
				}
				v52 = base.AtomicRmwCmpxchg32(m, v27, int32(0), v38, v50)
				if v52 != v38 {
					continue
				} else {
					break
				}
				break
			}
			if v50 != 0 {
			} else {
				v54 = int32(0)
				if base.B2i32(v37 == v54)&base.B2i32(v54 <= v38) != 0 {
				} else {
					F___wasilibc_futex_wake_wasix(m, v27, v43)
					mBase = m.M
				}
			}
			v64 = F___pthread_mutex_lock(m, int32(27619004))
			mBase = m.M
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
			F_rewind(m, v66)
			mBase = m.M
			v68 = m.ExcPending
			if v68 != 0 {
				return
			} else {
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
				F__Z18ut_print_timestampP8_IO_FILE(m, v70)
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					return
				} else {
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
					v78 = F_fwrite(m, int32(8947073), int32(14), int32(1), v77)
					mBase = m.M
					v79 = m.ExcPending
					if v79 != 0 {
						return
					} else {
						v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
						F__Z13trx_print_lowP8_IO_FILEPK5trx_tmmm(m, v81, l0, v26, v25, v24)
						mBase = m.M
						v83 = m.ExcPending
						if v83 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		}
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1280, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(28))), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1284, 4)))
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1328, 4)))
		v27 = int32(27587584)
		for {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 4, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587584, 0, 4)))
			v39 = int32(1)
			v43 = v38 & int32(2147483647)
			if v43 != v39 {
				v46 = v38 - v39
			} else {
				v46 = int32(0)
			}
			if v43 != int32(2147483647) {
				v50 = v46
			} else {
				v50 = int32(0)
			}
			v52 = base.AtomicRmwCmpxchg32(m, v27, int32(0), v38, v50)
			if v52 != v38 {
				continue
			} else {
				break
			}
			break
		}
		if v50 != 0 {
		} else {
			v54 = int32(0)
			if base.B2i32(v37 == v54)&base.B2i32(v54 <= v38) != 0 {
			} else {
				F___wasilibc_futex_wake_wasix(m, v27, v43)
				mBase = m.M
			}
		}
		v64 = F___pthread_mutex_lock(m, int32(27619004))
		mBase = m.M
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
		F_rewind(m, v66)
		mBase = m.M
		v68 = m.ExcPending
		if v68 != 0 {
			return
		} else {
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
			F__Z18ut_print_timestampP8_IO_FILE(m, v70)
			mBase = m.M
			v72 = m.ExcPending
			if v72 != 0 {
				return
			} else {
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
				v78 = F_fwrite(m, int32(8947073), int32(14), int32(1), v77)
				mBase = m.M
				v79 = m.ExcPending
				if v79 != 0 {
					return
				} else {
					v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619000, 0, 4)))
					F__Z13trx_print_lowP8_IO_FILEPK5trx_tmmm(m, v81, l0, v26, v25, v24)
					mBase = m.M
					v83 = m.ExcPending
					if v83 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	}
}
func F__ZL25row_merge_drop_index_dictP5trx_ty(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	v6 = m.G0
	v8 = v6 - int32(144)
	m.G0 = v8
	v10 = F__Z16pars_info_createv(m)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		F__Z25pars_info_add_ull_literalP11pars_info_tPKcy(m, v10, int32(8665671), l1)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4))) = int32(8412541)
			v18 = F__Z12que_eval_sqlP11pars_info_tPKcP5trx_t(m, v10, int32(16860736), l0)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				if v18 != 0 {
					v20 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = v20
					base.MemoryFill(m, v8, v20, int32(140))
					v25 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v8)
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 140, 4))) = int32(8919452)
						v31 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v25, v8+int32(140))
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							v35 = int32(m.ExcTag)
							v36 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							F__ZN2ib5errorD2Ev(m, v25)
							mBase = m.M
							v40 = m.ExcPending
							if v40 != 0 {
							} else {
								{
									m.ExcTag = uint32(v35)
									m.ExcVals[0] = uint64(v36)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v33 = F__ZN2ib6loggerlsE7dberr_t(m, v31, v18)
							mBase = m.M
							v34 = m.ExcPending
							if v34 != 0 {
								v35 = int32(m.ExcTag)
								v36 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F__ZN2ib5errorD2Ev(m, v25)
								mBase = m.M
								v40 = m.ExcPending
								if v40 != 0 {
								} else {
									{
										m.ExcTag = uint32(v35)
										m.ExcVals[0] = uint64(v36)
										m.ExcPending = 1
									}
								}
								return
							} else {
								F__ZN2ib5errorD2Ev(m, v25)
								mBase = m.M
								v43 = m.ExcPending
								if v43 != 0 {
									return
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4))) = int32(8953159)
									m.G0 = v8 + int32(144)
									return
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4))) = int32(8953159)
					m.G0 = v8 + int32(144)
					return
				}
			}
		}
	}
}
func F__ZL25row_sel_store_mysql_fieldPhP14row_prebuilt_tPKhPK12dict_index_tPKtmPK17mysql_row_templ_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v270 int32
	_ = v270
	var v283 int32
	_ = v283
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+l5<<(uint(int32(1))%32)+int32(6))), 0, 2))))
	if v20&int32(49152) == int32(16384) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759360), int32(8704266), int32(3041))
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L11
	} else {
		goto L83
	}
L2:
	;
	m.G0 = v13 + int32(16)
	return v270
L3:
	;
	v254 = int32(1)
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 36, 4)))
	if v255 == int32(0) {
		v270 = v254
		goto L2
	} else {
		goto L82
	}
L4:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 40, 4)))
	switch v25 - int32(5) {
	case 0, 9:
		goto L9
	default:
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	if base.Ui32(v20) <= base.Ui32(int32(49151)) {
		goto L42
	} else {
		goto L43
	}
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 28, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 192, 4)))
	if v44&int32(16) != 0 {
		goto L14
	} else {
		goto L15
	}
L8:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v38 = F__ZL20mem_heap_create_funcmm(m, v37)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L11
	} else {
		goto L13
	}
L9:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	if v28 != 0 {
		v40 = v28
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v31 = F__ZL20mem_heap_create_funcmm(m, v30)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v31
	v40 = v31
	goto L7
L13:
	;
	v40 = v38
	goto L7
L14:
	;
	v56 = int32(0)
	goto L16
L15:
	;
	v51 = int32(base.Ui32(v44)>>(uint(int32(1))%32)) & int32(7)
	if v51 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v59 = F__Z36btr_rec_copy_externally_stored_fieldPKhPKtmmPmP16mem_block_info_t(m, l2, l4, v56, l5, v13+int32(12), v40)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L11
	} else {
		goto L20
	}
L17:
	;
	v54 = int32(512) << (uint(v51) % 32)
	goto L19
L18:
	;
	v54 = int32(0)
	goto L19
L19:
	;
	v56 = v54
	goto L16
L20:
	;
	if v59 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	if v40 == v63 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L23
L23:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v103 == int32(-1) {
		goto L1
	} else {
		goto L33
	}
L24:
	;
	v91 = int32(0)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 1432, 1))))
	if v93&int32(3) == v91 {
		v270 = v91
		goto L2
	} else {
		goto L31
	}
L25:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	if v65 == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v74 = v65
	goto L27
L27:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v40, v74)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L11
	} else {
		goto L29
	}
L28:
	;
	goto L24
L29:
	;
	if v78 != 0 {
		v74 = v78
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8789211), int32(8704266), int32(3037))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L11
	} else {
		goto L32
	}
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 24, 4)))
	F__Z40row_sel_field_store_in_mysql_format_funcPhPK17mysql_row_templ_tPKhm(m, l0+v106, l6, v59, v103)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L11
	} else {
		goto L34
	}
L34:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	if v40 == v110 {
		goto L3
	} else {
		goto L35
	}
L35:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	if v112 == int32(0) {
		goto L3
	} else {
		goto L36
	}
L36:
	;
	v120 = v112
	goto L37
L37:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v40, v120)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L11
	} else {
		goto L39
	}
L38:
	;
	goto L3
L39:
	;
	if v125 != 0 {
		v120 = v125
		goto L37
	} else {
		goto L40
	}
L40:
	;
	goto L38
L41:
	;
	if v155 == int32(-1) {
		goto L51
	} else {
		goto L52
	}
L42:
	;
	if l5 != 0 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	goto L44
L44:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147+l5*int32(12))), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 12, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 16, 4)))
	v155 = v153
	v156 = v152
	goto L41
L45:
	;
	v136 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+l5<<(uint(int32(1))%32))), 4, 2))))
	v140 = v136 & int32(16383)
	goto L47
L46:
	;
	v140 = int32(0)
	goto L47
L47:
	;
	if base.I32_extend16_s(v20) < int32(-16384) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v145 = int32(-1)
	goto L50
L49:
	;
	v145 = v20&int32(16383) - v140
	goto L50
L50:
	;
	v155 = v145
	v156 = l2 + v140
	goto L41
L51:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 32, 4)))
	v160 = l0 + v159
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))))
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 36, 1))))
	v163 = v161 | v162
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v163)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 28, 4)))
	if v165 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 40, 4)))
	switch v173 - int32(5) {
	case 0, 9:
		goto L58
	default:
		v238 = v156
		goto L57
	}
L54:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 24, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	base.MemoryCopy(m, l0+v166, v168+v166, v165)
	goto L56
L55:
	;
	goto L56
L56:
	;
	v270 = int32(1)
	goto L2
L57:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 24, 4)))
	F__Z40row_sel_field_store_in_mysql_format_funcPhPK17mysql_row_templ_tPKhm(m, l0+v240, l6, v238, v155)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L11
	} else {
		goto L81
	}
L58:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	if v176 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v181 != 0 {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	v196 = v176
	goto L61
L61:
	;
	if v156 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L62:
	;
	v183 = v181
	goto L64
L63:
	;
	v183 = int32(64)
	goto L64
L64:
	;
	v185 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, int32(0), v183, int32(0))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L11
	} else {
		goto L65
	}
L65:
	;
	if v185 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4))) = v185
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 4, 4))) = v185
	goto L68
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4))) = v185
	v196 = v185
	goto L61
L69:
	;
	v238 = int32(0)
	goto L57
L70:
	;
	goto L71
L71:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 8, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(24))), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(36))), 0, 4)))
	v210 = (v155 + int32(7)) & int32(-8)
	v211 = v206 + v210
	if base.Ui32(v203) < base.Ui32(v211) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	if v155 != 0 {
		goto L78
	} else {
		goto L79
	}
L73:
	;
	v214 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v196, v155)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L11
	} else {
		goto L76
	}
L74:
	;
	v222 = v200
	v223 = v206
	v224 = v211
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+int32(36))), 0, 4))) = v224
	v232 = v222 + v223
	goto L72
L76:
	;
	if v214 == int32(0) {
		v232 = int32(0)
		goto L72
	} else {
		goto L77
	}
L77:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(36))), 0, 4)))
	v222 = v214
	v223 = v220
	v224 = v220 + v210
	goto L75
L78:
	;
	base.MemoryCopy(m, v232, v156, v155)
	goto L80
L79:
	;
	goto L80
L80:
	;
	v238 = v232
	goto L57
L81:
	;
	goto L3
L82:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 32, 4)))
	v259 = l0 + v258
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))))
	v263 = v260 & (v255 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))) = uint8(v263)
	v270 = v254
	goto L2
L83:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
