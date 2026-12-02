package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_DoClientHello(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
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
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v383 int32
	_ = v383
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v500 int32
	_ = v500
	var v508 int32
	_ = v508
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v545 int32
	_ = v545
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v609 int32
	_ = v609
	var v615 int32
	_ = v615
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v670 int32
	_ = v670
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v702 int32
	_ = v702
	var v709 int32
	_ = v709
	var v714 int32
	_ = v714
	var v722 int32
	_ = v722
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v734 int32
	_ = v734
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
	var v748 int32
	_ = v748
	var v753 int32
	_ = v753
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v767 int32
	_ = v767
	var v770 int32
	_ = v770
	var v774 int32
	_ = v774
	var v779 int32
	_ = v779
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v788 int32
	_ = v788
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v797 int32
	_ = v797
	var v802 int32
	_ = v802
	var v807 int32
	_ = v807
	var v810 int32
	_ = v810
	var v813 int32
	_ = v813
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v826 int32
	_ = v826
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v846 int32
	_ = v846
	var v848 int32
	_ = v848
	var v852 int32
	_ = v852
	var v854 int32
	_ = v854
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v864 int32
	_ = v864
	var v868 int32
	_ = v868
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v879 int32
	_ = v879
	var v882 int32
	_ = v882
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v891 int32
	_ = v891
	var v898 int32
	_ = v898
	var v902 int32
	_ = v902
	var v906 int32
	_ = v906
	var v910 int32
	_ = v910
	var v914 int32
	_ = v914
	var v917 int32
	_ = v917
	var v921 int32
	_ = v921
	var v925 int32
	_ = v925
	var v934 int32
	_ = v934
	var v938 int32
	_ = v938
	var v942 int32
	_ = v942
	var v946 int32
	_ = v946
	var v950 int32
	_ = v950
	var v954 int32
	_ = v954
	var v958 int32
	_ = v958
	var v962 int32
	_ = v962
	var v966 int32
	_ = v966
	var v969 int32
	_ = v969
	var v973 int32
	_ = v973
	var v977 int32
	_ = v977
	var v986 int32
	_ = v986
	var v990 int32
	_ = v990
	var v994 int32
	_ = v994
	var v998 int32
	_ = v998
	var v1002 int32
	_ = v1002
	var v1006 int32
	_ = v1006
	var v1011 int32
	_ = v1011
	var v1015 int32
	_ = v1015
	var v1018 int32
	_ = v1018
	var v1026 int32
	_ = v1026
	var v1030 int32
	_ = v1030
	var v1039 int32
	_ = v1039
	var v1043 int32
	_ = v1043
	var v1047 int32
	_ = v1047
	var v1051 int32
	_ = v1051
	var v1059 int32
	_ = v1059
	var v1070 int32
	_ = v1070
	var v1074 int32
	_ = v1074
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1096 int32
	_ = v1096
	var v1122 int32
	_ = v1122
	var v1125 int32
	_ = v1125
	var v1126, v1126__h uint64
	_, _ = v1126, v1126__h
	var v1132, v1132__h uint64
	_, _ = v1132, v1132__h
	var v1137 int32
	_ = v1137
	var v1142 int32
	_ = v1142
	var v1145 int32
	_ = v1145
	var v1148 int32
	_ = v1148
	var v1151 int32
	_ = v1151
	var v1154 int32
	_ = v1154
	var v1161 int32
	_ = v1161
	var v1166 int32
	_ = v1166
	var v1170 int32
	_ = v1170
	var v1179 int32
	_ = v1179
	var v1181 int32
	_ = v1181
	var v1183 int32
	_ = v1183
	var v1184 int32
	_ = v1184
	var v1192 int32
	_ = v1192
	var v1193 int32
	_ = v1193
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1200 int32
	_ = v1200
	var v1202 int32
	_ = v1202
	var v1203 int32
	_ = v1203
	var v1217 int32
	_ = v1217
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1229 int32
	_ = v1229
	var v1232 int32
	_ = v1232
	var v1235 int32
	_ = v1235
	var v1244 int32
	_ = v1244
	var v1248 int32
	_ = v1248
	var v1251 int32
	_ = v1251
	var v1255 int32
	_ = v1255
	var v1258 int32
	_ = v1258
	var v1264 int32
	_ = v1264
	var v1274 int32
	_ = v1274
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1281 int32
	_ = v1281
	var v1285 int32
	_ = v1285
	var v1287 int32
	_ = v1287
	var v1289 int32
	_ = v1289
	var v1291 int32
	_ = v1291
	var v1297 int32
	_ = v1297
	var v1300 int32
	_ = v1300
	var v1302 int32
	_ = v1302
	var v1305 int32
	_ = v1305
	var v1306 int32
	_ = v1306
	var v1308 int32
	_ = v1308
	var v1309 int32
	_ = v1309
	var v1311 int32
	_ = v1311
	var v1314 int32
	_ = v1314
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1331 int32
	_ = v1331
	var v1332 int32
	_ = v1332
	var v1340, v1340__h uint64
	_, _ = v1340, v1340__h
	var v1341, v1341__h uint64
	_, _ = v1341, v1341__h
	var v1344, v1344__h uint64
	_, _ = v1344, v1344__h
	var v1349, v1349__h uint64
	_, _ = v1349, v1349__h
	var v1354, v1354__h uint64
	_, _ = v1354, v1354__h
	var v1355 int32
	_ = v1355
	var v1358 int32
	_ = v1358
	var v1359 int32
	_ = v1359
	var v1363 int32
	_ = v1363
	var v1368 int32
	_ = v1368
	var v1373 int32
	_ = v1373
	var v1374 int32
	_ = v1374
	var v1378 int32
	_ = v1378
	var v1379 int32
	_ = v1379
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1387 int32
	_ = v1387
	var v1388 int32
	_ = v1388
	var v1401 int32
	_ = v1401
	var v1402 int32
	_ = v1402
	var v1403 int32
	_ = v1403
	var v1404 int32
	_ = v1404
	var v1415 int32
	_ = v1415
	var v1416 int32
	_ = v1416
	var v1420 int32
	_ = v1420
	var v1421 int32
	_ = v1421
	var v1422 int32
	_ = v1422
	var v1424 int32
	_ = v1424
	var v1433 int32
	_ = v1433
	var v1434 int32
	_ = v1434
	var v1435 int32
	_ = v1435
	var v1445 int32
	_ = v1445
	var v1446 int32
	_ = v1446
	var v1455 int32
	_ = v1455
	var v1460 int32
	_ = v1460
	var v1462 int32
	_ = v1462
	var v1465 int32
	_ = v1465
	var v1467 int32
	_ = v1467
	var v1468 int32
	_ = v1468
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1482 int32
	_ = v1482
	var v1484 int32
	_ = v1484
	var v1490 int32
	_ = v1490
	var v1491 int32
	_ = v1491
	var v1492 int32
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1495 int32
	_ = v1495
	var v1497 int32
	_ = v1497
	var v1499 int32
	_ = v1499
	var v1505 int32
	_ = v1505
	var v1512 int32
	_ = v1512
	var v1517 int32
	_ = v1517
	var v1519 int32
	_ = v1519
	var v1527 int32
	_ = v1527
	var v1528 int32
	_ = v1528
	var v1529 int32
	_ = v1529
	var v1530 int32
	_ = v1530
	var v1535 int32
	_ = v1535
	var v1536 int32
	_ = v1536
	var v1537 int32
	_ = v1537
	var v1538 int32
	_ = v1538
	var v1540 int32
	_ = v1540
	var v1541 int32
	_ = v1541
	var v1542 int32
	_ = v1542
	var v1545 int32
	_ = v1545
	var v1546 int32
	_ = v1546
	var v1552 int32
	_ = v1552
	v5 = int32(0)
	v14, v14__h = 0x0, 0x0
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v22 & int32(-32769)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 116, 1))) = uint8(v5)
	if base.Ui32(l3) < base.Ui32(int32(35)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v19 + int32(16)
	return v1552
L2:
	;
	v1552 = int32(-328)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v32 = l1 + v21
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 497, 1))) = uint8(v34)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 1))) = uint8(v33)
	v37 = int32(3)
	if base.Ui32(v37) <= base.Ui32(v34) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v40 = v37
	goto L7
L6:
	;
	v40 = v34
	goto L7
L7:
	;
	if v33 == int32(3) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v43 = v40
	goto L10
L9:
	;
	v43 = v34
	goto L10
L10:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v47 = v45 & int32(4194304)
	if v47 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	if v570&int32(4210688) != int32(16384) {
		goto L153
	} else {
		goto L154
	}
L12:
	;
	v56 = int32(-326)
	if v45&int32(16384) == int32(0) {
		v1552 = v56
		goto L1
	} else {
		goto L18
	}
L13:
	;
	if base.Ui32(v43) < base.Ui32(v44&int32(255)) {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	if base.Ui32(v43) <= base.Ui32(v44&int32(255)) {
		v570 = v45
		goto L11
	} else {
		goto L17
	}
L16:
	;
	v570 = v45
	goto L11
L17:
	;
	goto L12
L18:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))))
	if v47 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v64 = base.B2i32(base.Ui32(v61) < base.Ui32(v43))
	goto L21
L20:
	;
	v64 = base.B2i32(base.Ui32(v43) < base.Ui32(v61))
	goto L21
L21:
	;
	if v64 != 0 {
		v1552 = v56
		goto L1
	} else {
		goto L22
	}
L22:
	;
	if v47 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v78 != 0 {
		goto L30
	} else {
		goto L31
	}
L24:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v43)
	goto L23
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v72 & v45
	goto L24
L26:
	;
	v72 = int32(-5242881)
	goto L25
L27:
	;
	switch v43 {
	case 0:
		v72 = int32(-5767169)
		goto L25
	case 1:
		goto L26
	case 2, 3:
		goto L24
	default:
		goto L23
	}
L28:
	;
	goto L29
L29:
	;
	switch v43 - int32(253) {
	case 0, 2:
		v72 = int32(-2097153)
		goto L25
	default:
		goto L23
	}
L30:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 14, 2))) = uint16(v105)
	v108 = v19 + int32(14)
	v109 = int32(1)
	v113 = int32(base.Ui32(v103)>>(uint(int32(30))%32)) & v109
	v115 = int32(base.Ui32(v103) >> (uint(int32(31)) % 32))
	v119 = int32(base.Ui32(v103)>>(uint(int32(29))%32)) & v109
	if v102 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L31:
	;
	v80 = F_wolfSSL_Malloc(m, int32(350))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	return int32(0)
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v80
	if v80 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v1552 = int32(-303)
	goto L1
L35:
	;
	goto L36
L36:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v88 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	base.MemoryFill(m, v80, int32(0), int32(350))
	goto L30
L38:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 116, 4)))
	if v91 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	base.MemoryCopy(m, v80, v91, int32(350))
	goto L30
L40:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v570 = v567
	goto L11
L41:
	;
	goto L40
L42:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 348, 1))))
	if v138&int32(1) != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	v142 = int32(3)
	v143 = base.B2i32(v141 == v142)
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 1, 1))))
	v147 = v143 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v144))
	if base.B2i32(base.Ui32(v142) < base.Ui32(v144))&v143 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v174 = int32(0)
	v183 = base.B2i32(v119 != v174) & v147
	if v183 == v174 {
		v202 = v173
		v205 = v174
		goto L51
	} else {
		goto L52
	}
L45:
	;
	v151 = int32(531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 2))) = uint16(v151)
	goto L48
L46:
	;
	goto L47
L47:
	;
	v171 = int32(1)
	v173 = int32(0)
	goto L44
L48:
	;
	v158 = int32(275)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 6, 2))) = uint16(v158)
	goto L50
L50:
	;
	v163 = int32(787)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(8))), 0, 2))) = uint16(v163)
	v171 = int32(1)
	v173 = int32(6)
	goto L44
L51:
	;
	v206 = int32(0)
	v208 = int32(1) & (base.B2i32(v104&v109 == v174) | base.B2i32(int32(base.Ui32(v103)>>(uint(int32(8))%32))&int32(3) != v174))
	v212 = (v208 | base.B2i32(v115 != v206)) & v147
	if v212 == v206 {
		v228 = v202
		v230 = v174
		goto L56
	} else {
		goto L57
	}
L52:
	;
	v187 = v102 + int32(4)
	v189 = int32(11456)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187+v173)), 0, 2))) = uint16(v189)
	v192 = v173 + int32(2)
	if v171 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v202 = v192
	v205 = int32(0)
	goto L51
L54:
	;
	goto L55
L55:
	;
	v197 = int32(11200)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192+v187)), 0, 2))) = uint16(v197)
	v202 = v173 + int32(4)
	v205 = int32(1)
	goto L51
L56:
	;
	v231 = v147 & v208
	v232 = int32(0)
	v237 = v208 & (base.B2i32(v113 != v232) & v147)
	if v237 == v232 {
		v256 = v228
		v259 = v232
		goto L61
	} else {
		goto L62
	}
L57:
	;
	v216 = int32(12480)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v202)), 4, 2))) = uint16(v216)
	v219 = v202 + int32(2)
	if v171 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v228 = v219
	v230 = v174
	goto L56
L59:
	;
	goto L60
L60:
	;
	v223 = int32(12224)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v219)), 4, 2))) = uint16(v223)
	v228 = v202 + int32(4)
	v230 = int32(1)
	goto L56
L61:
	;
	v262 = int32(1) & v231
	if v262 == int32(0) {
		v280 = v256
		v282 = v232
		goto L66
	} else {
		goto L67
	}
L62:
	;
	v241 = v102 + int32(4)
	v243 = int32(40704)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+v228)), 0, 2))) = uint16(v243)
	v246 = v228 + int32(2)
	if v171 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v256 = v246
	v259 = int32(0)
	goto L61
L64:
	;
	goto L65
L65:
	;
	v251 = int32(40448)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+v241)), 0, 2))) = uint16(v251)
	v256 = v228 + int32(4)
	v259 = int32(1)
	goto L61
L66:
	;
	if v183 != 0 {
		goto L71
	} else {
		goto L72
	}
L67:
	;
	v266 = v102 + int32(4)
	v268 = int32(40192)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+v256)), 0, 2))) = uint16(v268)
	v271 = v256 + int32(2)
	if v171 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v280 = v271
	v282 = v232
	goto L66
L69:
	;
	goto L70
L70:
	;
	v275 = int32(39936)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271+v266)), 0, 2))) = uint16(v275)
	v280 = v256 + int32(4)
	v282 = int32(1)
	goto L66
L71:
	;
	v285 = int32(43468)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v280)), 4, 2))) = uint16(v285)
	v289 = v280 + int32(2)
	goto L73
L72:
	;
	v289 = v280
	goto L73
L73:
	;
	if v212 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v291 = int32(43212)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v289)), 4, 2))) = uint16(v291)
	v295 = v289 + int32(2)
	goto L76
L75:
	;
	v295 = v289
	goto L76
L76:
	;
	if v231 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v297 = int32(43724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v295)), 4, 2))) = uint16(v297)
	v301 = v295 + int32(2)
	goto L79
L78:
	;
	v301 = v295
	goto L79
L79:
	;
	if v230 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v303 = int32(10176)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v301)), 4, 2))) = uint16(v303)
	v307 = v301 + int32(2)
	goto L82
L81:
	;
	v307 = v301
	goto L82
L82:
	;
	if v205 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v309 = int32(9152)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v307)), 4, 2))) = uint16(v309)
	v313 = v307 + int32(2)
	goto L85
L84:
	;
	v313 = v307
	goto L85
L85:
	;
	if v212 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v317 = int32(10432)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v313)), 4, 2))) = uint16(v317)
	v321 = v313 + int32(2)
	goto L88
L87:
	;
	v321 = v313
	goto L88
L88:
	;
	v322 = base.B2i32(v144 != int32(0)) & v143
	if v183 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v324 = int32(9408)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v321)), 4, 2))) = uint16(v324)
	v328 = v321 + int32(2)
	goto L91
L90:
	;
	v328 = v321
	goto L91
L91:
	;
	v331 = base.B2i32(v119 != int32(0)) & v322
	v334 = v331 & int32(1)
	if v334 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v336 = int32(2752)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v328)), 4, 2))) = uint16(v336)
	v340 = v328 + int32(2)
	goto L94
L93:
	;
	v340 = v328
	goto L94
L94:
	;
	goto L96
L95:
	;
	if v334 != 0 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	if v171&v331 == int32(0) {
		v351 = v340
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v347 = int32(2496)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v340)), 4, 2))) = uint16(v347)
	v351 = v340 + int32(2)
	goto L95
L98:
	;
	v355 = int32(2240)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v351&int32(65535))), 4, 2))) = uint16(v355)
	v359 = v351 + int32(2)
	goto L100
L99:
	;
	v359 = v351
	goto L100
L100:
	;
	v363 = (v208 | base.B2i32(v115 != int32(0))) & v322
	v366 = v363 & int32(1)
	if v366 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v370 = int32(5312)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v359&int32(65535))), 4, 2))) = uint16(v370)
	v374 = v359 + int32(2)
	goto L103
L102:
	;
	v374 = v359
	goto L103
L103:
	;
	goto L105
L104:
	;
	if v366 != 0 {
		goto L107
	} else {
		goto L108
	}
L105:
	;
	if v363&v171 == int32(0) {
		v387 = v374
		goto L104
	} else {
		goto L106
	}
L106:
	;
	v383 = int32(5056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v374&int32(65535))), 4, 2))) = uint16(v383)
	v387 = v374 + int32(2)
	goto L104
L107:
	;
	v391 = int32(4800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v387&int32(65535))), 4, 2))) = uint16(v391)
	v395 = v387 + int32(2)
	goto L109
L108:
	;
	v395 = v387
	goto L109
L109:
	;
	if v237 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v399 = int32(27392)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v395&int32(65535))), 4, 2))) = uint16(v399)
	v403 = v395 + int32(2)
	goto L112
L111:
	;
	v403 = v395
	goto L112
L112:
	;
	if v259 != 0 {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v407 = int32(26368)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v403&int32(65535))), 4, 2))) = uint16(v407)
	v411 = v403 + int32(2)
	goto L115
L114:
	;
	v411 = v403
	goto L115
L115:
	;
	v415 = v208 & (base.B2i32(v113 != int32(0)) & v322)
	v418 = v415 & int32(1)
	if v418 != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v422 = int32(14592)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v411&int32(65535))), 4, 2))) = uint16(v422)
	v426 = v411 + int32(2)
	goto L118
L117:
	;
	v426 = v411
	goto L118
L118:
	;
	goto L120
L119:
	;
	if v418 != 0 {
		goto L122
	} else {
		goto L123
	}
L120:
	;
	if v415&v171 == int32(0) {
		v439 = v426
		goto L119
	} else {
		goto L121
	}
L121:
	;
	v435 = int32(13056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v426&int32(65535))), 4, 2))) = uint16(v435)
	v439 = v426 + int32(2)
	goto L119
L122:
	;
	v443 = int32(5632)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v439&int32(65535))), 4, 2))) = uint16(v443)
	v447 = v439 + int32(2)
	goto L124
L123:
	;
	v447 = v439
	goto L124
L124:
	;
	if v262 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v451 = int32(15616)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v447&int32(65535))), 4, 2))) = uint16(v451)
	v455 = v447 + int32(2)
	goto L127
L126:
	;
	v455 = v447
	goto L127
L127:
	;
	if v282 != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v460 = int32(15360)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v455&int32(65535))), 4, 2))) = uint16(v460)
	v464 = v455 + int32(2)
	goto L130
L129:
	;
	v464 = v455
	goto L130
L130:
	;
	v467 = int32(1) & (v208 & v322)
	goto L132
L131:
	;
	goto L135
L132:
	;
	if v467 == int32(0) {
		v479 = v464
		goto L131
	} else {
		goto L133
	}
L133:
	;
	v475 = int32(13568)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v464&int32(65535))), 4, 2))) = uint16(v475)
	v479 = v464 + int32(2)
	goto L131
L134:
	;
	if v183 != 0 {
		goto L137
	} else {
		goto L138
	}
L135:
	;
	if v467&v171 == int32(0) {
		v492 = v479
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v488 = int32(12032)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v479&int32(65535))), 4, 2))) = uint16(v488)
	v492 = v479 + int32(2)
	goto L134
L137:
	;
	v496 = int32(5324)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v492&int32(65535))), 4, 2))) = uint16(v496)
	v500 = v492 + int32(2)
	goto L139
L138:
	;
	v500 = v492
	goto L139
L139:
	;
	if v212 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v500&int32(65535))), 4, 4))) = int32(365695948)
	v508 = v500 + int32(4)
	goto L142
L141:
	;
	v508 = v500
	goto L142
L142:
	;
	goto L144
L143:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 2))) = uint16(v523)
	v525 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 2, 2))))
	if v525 != 0 {
		goto L41
	} else {
		goto L146
	}
L144:
	;
	if int32(1)&v208 == int32(0) {
		v523 = v508
		goto L143
	} else {
		goto L145
	}
L145:
	;
	v519 = int32(2560)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v508&int32(65535))), 4, 2))) = uint16(v519)
	v523 = v508 + int32(2)
	goto L143
L146:
	;
	v526 = int32(1800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 312, 2))) = uint16(v526)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 304, 8))) = int64(216739047832617734)
	if v147 != 0 {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 322, 4))) = int32(151520264)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 314, 8))) = int64(722833272295917064)
	v538 = int32(22)
	goto L149
L148:
	;
	v538 = int32(10)
	goto L149
L149:
	;
	v539 = v538 + (v102 + int32(304))
	v540 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 8, 2))) = uint16(v540)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 8))) = int64(72903135676662022)
	v545 = v538 + int32(10)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 2, 2))) = uint16(v545)
	goto L41
L150:
	;
	if v1433 != 0 {
		goto L385
	} else {
		goto L386
	}
L151:
	;
	v1401 = v1385
	v1402 = v1386
	v1403 = v1387
	v1404 = v1388
	goto L376
L152:
	;
	v1378 = F_SendAlert(m, l0, int32(2), int32(70))
	mBase = m.M
	v1379 = m.ExcPending
	if v1379 != 0 {
		goto L32
	} else {
		goto L375
	}
L153:
	;
	v1122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1125 = int32(0)
	base.Simd_p_fx378(m, v32, v1122)
	v1137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(34))), 0, 1))))
	if base.Ui32(int32(32)) < base.Ui32(v1137) {
		goto L293
	} else {
		goto L294
	}
L154:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
	if v576 == int32(0) {
		goto L153
	} else {
		goto L155
	}
L155:
	;
	v579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if v576&int32(134217728) == int32(0) {
		goto L160
	} else {
		goto L161
	}
L156:
	;
	v624 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))))
	if base.Ui32(v621) < base.Ui32(v624) {
		goto L170
	} else {
		goto L171
	}
L157:
	;
	if v576&int32(4096) != 0 {
		goto L152
	} else {
		goto L169
	}
L158:
	;
	if v576&int32(8192) == int32(0) {
		goto L166
	} else {
		goto L167
	}
L159:
	;
	if v576&int32(67108864) == int32(0) {
		goto L163
	} else {
		goto L164
	}
L160:
	;
	v589 = int32(0)
	switch v579 {
	case 0:
		v615 = v579
		goto L157
	case 1:
		v602 = v570
		v603 = v589
		goto L158
	case 2:
		v590 = v589
		goto L159
	default:
		v621 = v579
		v623 = v589
		goto L156
	}
L161:
	;
	if v579 != int32(3) {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	v586 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v586)
	v590 = int32(1)
	goto L159
L163:
	;
	v621 = int32(2)
	v623 = v590
	goto L156
L164:
	;
	goto L165
L165:
	;
	v596 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v596)
	v600 = v570 & int32(-5242881)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v600
	v602 = v600
	v603 = v596
	goto L158
L166:
	;
	v621 = int32(1)
	v623 = v603
	goto L156
L167:
	;
	goto L168
L168:
	;
	v609 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v609)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v602 & int32(-5767169)
	v615 = int32(1)
	goto L157
L169:
	;
	v621 = int32(0)
	v623 = v615
	goto L156
L170:
	;
	v1552 = int32(-326)
	goto L1
L171:
	;
	goto L172
L172:
	;
	if v623 == int32(0) {
		goto L153
	} else {
		goto L173
	}
L173:
	;
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v629 != 0 {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	v656 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(494))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 2))) = uint16(v656)
	v659 = v19 + int32(12)
	v660 = int32(1)
	v664 = int32(base.Ui32(v652)>>(uint(int32(30))%32)) & v660
	v666 = int32(base.Ui32(v652) >> (uint(int32(31)) % 32))
	v670 = int32(base.Ui32(v652)>>(uint(int32(29))%32)) & v660
	if v651 == int32(0) {
		goto L184
	} else {
		goto L185
	}
L175:
	;
	v631 = F_wolfSSL_Malloc(m, int32(350))
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L32
	} else {
		goto L176
	}
L176:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v631
	if v631 == int32(0) {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v1552 = int32(-303)
	goto L1
L178:
	;
	goto L179
L179:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v637 == int32(0) {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	base.MemoryFill(m, v631, int32(0), int32(350))
	goto L174
L181:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 116, 4)))
	if v640 == int32(0) {
		goto L180
	} else {
		goto L182
	}
L182:
	;
	base.MemoryCopy(m, v631, v640, int32(350))
	goto L174
L183:
	;
	goto L153
L184:
	;
	goto L183
L185:
	;
	v689 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 348, 1))))
	if v689&int32(1) != 0 {
		goto L184
	} else {
		goto L186
	}
L186:
	;
	v692 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 1))))
	v693 = int32(3)
	v694 = base.B2i32(v692 == v693)
	v695 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 1, 1))))
	v698 = v694 & base.B2i32(base.Ui32(int32(2)) < base.Ui32(v695))
	if base.B2i32(base.Ui32(v693) < base.Ui32(v695))&v694 != 0 {
		goto L188
	} else {
		goto L189
	}
L187:
	;
	v725 = int32(0)
	v734 = base.B2i32(v670 != v725) & v698
	if v734 == v725 {
		v753 = v724
		v756 = v725
		goto L194
	} else {
		goto L195
	}
L188:
	;
	v702 = int32(531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 4, 2))) = uint16(v702)
	goto L191
L189:
	;
	goto L190
L190:
	;
	v722 = int32(1)
	v724 = int32(0)
	goto L187
L191:
	;
	v709 = int32(275)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 6, 2))) = uint16(v709)
	goto L193
L193:
	;
	v714 = int32(787)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+int32(8))), 0, 2))) = uint16(v714)
	v722 = int32(1)
	v724 = int32(6)
	goto L187
L194:
	;
	v757 = int32(0)
	v759 = int32(1) & (base.B2i32(v653&v660 == v725) | base.B2i32(int32(base.Ui32(v652)>>(uint(int32(8))%32))&int32(3) != v725))
	v763 = (v759 | base.B2i32(v666 != v757)) & v698
	if v763 == v757 {
		v779 = v753
		v781 = v725
		goto L199
	} else {
		goto L200
	}
L195:
	;
	v738 = v651 + int32(4)
	v740 = int32(11456)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738+v724)), 0, 2))) = uint16(v740)
	v743 = v724 + int32(2)
	if v722 == int32(0) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v753 = v743
	v756 = int32(0)
	goto L194
L197:
	;
	goto L198
L198:
	;
	v748 = int32(11200)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v743+v738)), 0, 2))) = uint16(v748)
	v753 = v724 + int32(4)
	v756 = int32(1)
	goto L194
L199:
	;
	v782 = v698 & v759
	v783 = int32(0)
	v788 = v759 & (base.B2i32(v664 != v783) & v698)
	if v788 == v783 {
		v807 = v779
		v810 = v783
		goto L204
	} else {
		goto L205
	}
L200:
	;
	v767 = int32(12480)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v753)), 4, 2))) = uint16(v767)
	v770 = v753 + int32(2)
	if v722 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v779 = v770
	v781 = v725
	goto L199
L202:
	;
	goto L203
L203:
	;
	v774 = int32(12224)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v770)), 4, 2))) = uint16(v774)
	v779 = v753 + int32(4)
	v781 = int32(1)
	goto L199
L204:
	;
	v813 = int32(1) & v782
	if v813 == int32(0) {
		v831 = v807
		v833 = v783
		goto L209
	} else {
		goto L210
	}
L205:
	;
	v792 = v651 + int32(4)
	v794 = int32(40704)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792+v779)), 0, 2))) = uint16(v794)
	v797 = v779 + int32(2)
	if v722 == int32(0) {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v807 = v797
	v810 = int32(0)
	goto L204
L207:
	;
	goto L208
L208:
	;
	v802 = int32(40448)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797+v792)), 0, 2))) = uint16(v802)
	v807 = v779 + int32(4)
	v810 = int32(1)
	goto L204
L209:
	;
	if v734 != 0 {
		goto L214
	} else {
		goto L215
	}
L210:
	;
	v817 = v651 + int32(4)
	v819 = int32(40192)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817+v807)), 0, 2))) = uint16(v819)
	v822 = v807 + int32(2)
	if v722 == int32(0) {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v831 = v822
	v833 = v783
	goto L209
L212:
	;
	goto L213
L213:
	;
	v826 = int32(39936)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822+v817)), 0, 2))) = uint16(v826)
	v831 = v807 + int32(4)
	v833 = int32(1)
	goto L209
L214:
	;
	v836 = int32(43468)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v831)), 4, 2))) = uint16(v836)
	v840 = v831 + int32(2)
	goto L216
L215:
	;
	v840 = v831
	goto L216
L216:
	;
	if v763 != 0 {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v842 = int32(43212)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v840)), 4, 2))) = uint16(v842)
	v846 = v840 + int32(2)
	goto L219
L218:
	;
	v846 = v840
	goto L219
L219:
	;
	if v782 != 0 {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	v848 = int32(43724)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v846)), 4, 2))) = uint16(v848)
	v852 = v846 + int32(2)
	goto L222
L221:
	;
	v852 = v846
	goto L222
L222:
	;
	if v781 != 0 {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v854 = int32(10176)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v852)), 4, 2))) = uint16(v854)
	v858 = v852 + int32(2)
	goto L225
L224:
	;
	v858 = v852
	goto L225
L225:
	;
	if v756 != 0 {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v860 = int32(9152)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v858)), 4, 2))) = uint16(v860)
	v864 = v858 + int32(2)
	goto L228
L227:
	;
	v864 = v858
	goto L228
L228:
	;
	if v763 != 0 {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v868 = int32(10432)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v864)), 4, 2))) = uint16(v868)
	v872 = v864 + int32(2)
	goto L231
L230:
	;
	v872 = v864
	goto L231
L231:
	;
	v873 = base.B2i32(v695 != int32(0)) & v694
	if v734 != 0 {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v875 = int32(9408)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v872)), 4, 2))) = uint16(v875)
	v879 = v872 + int32(2)
	goto L234
L233:
	;
	v879 = v872
	goto L234
L234:
	;
	v882 = base.B2i32(v670 != int32(0)) & v873
	v885 = v882 & int32(1)
	if v885 != 0 {
		goto L235
	} else {
		goto L236
	}
L235:
	;
	v887 = int32(2752)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v879)), 4, 2))) = uint16(v887)
	v891 = v879 + int32(2)
	goto L237
L236:
	;
	v891 = v879
	goto L237
L237:
	;
	goto L239
L238:
	;
	if v885 != 0 {
		goto L241
	} else {
		goto L242
	}
L239:
	;
	if v722&v882 == int32(0) {
		v902 = v891
		goto L238
	} else {
		goto L240
	}
L240:
	;
	v898 = int32(2496)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v891)), 4, 2))) = uint16(v898)
	v902 = v891 + int32(2)
	goto L238
L241:
	;
	v906 = int32(2240)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v902&int32(65535))), 4, 2))) = uint16(v906)
	v910 = v902 + int32(2)
	goto L243
L242:
	;
	v910 = v902
	goto L243
L243:
	;
	v914 = (v759 | base.B2i32(v666 != int32(0))) & v873
	v917 = v914 & int32(1)
	if v917 != 0 {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	v921 = int32(5312)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v910&int32(65535))), 4, 2))) = uint16(v921)
	v925 = v910 + int32(2)
	goto L246
L245:
	;
	v925 = v910
	goto L246
L246:
	;
	goto L248
L247:
	;
	if v917 != 0 {
		goto L250
	} else {
		goto L251
	}
L248:
	;
	if v914&v722 == int32(0) {
		v938 = v925
		goto L247
	} else {
		goto L249
	}
L249:
	;
	v934 = int32(5056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v925&int32(65535))), 4, 2))) = uint16(v934)
	v938 = v925 + int32(2)
	goto L247
L250:
	;
	v942 = int32(4800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v938&int32(65535))), 4, 2))) = uint16(v942)
	v946 = v938 + int32(2)
	goto L252
L251:
	;
	v946 = v938
	goto L252
L252:
	;
	if v788 != 0 {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v950 = int32(27392)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v946&int32(65535))), 4, 2))) = uint16(v950)
	v954 = v946 + int32(2)
	goto L255
L254:
	;
	v954 = v946
	goto L255
L255:
	;
	if v810 != 0 {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	v958 = int32(26368)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v954&int32(65535))), 4, 2))) = uint16(v958)
	v962 = v954 + int32(2)
	goto L258
L257:
	;
	v962 = v954
	goto L258
L258:
	;
	v966 = v759 & (base.B2i32(v664 != int32(0)) & v873)
	v969 = v966 & int32(1)
	if v969 != 0 {
		goto L259
	} else {
		goto L260
	}
L259:
	;
	v973 = int32(14592)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v962&int32(65535))), 4, 2))) = uint16(v973)
	v977 = v962 + int32(2)
	goto L261
L260:
	;
	v977 = v962
	goto L261
L261:
	;
	goto L263
L262:
	;
	if v969 != 0 {
		goto L265
	} else {
		goto L266
	}
L263:
	;
	if v966&v722 == int32(0) {
		v990 = v977
		goto L262
	} else {
		goto L264
	}
L264:
	;
	v986 = int32(13056)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v977&int32(65535))), 4, 2))) = uint16(v986)
	v990 = v977 + int32(2)
	goto L262
L265:
	;
	v994 = int32(5632)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v990&int32(65535))), 4, 2))) = uint16(v994)
	v998 = v990 + int32(2)
	goto L267
L266:
	;
	v998 = v990
	goto L267
L267:
	;
	if v813 != 0 {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	v1002 = int32(15616)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v998&int32(65535))), 4, 2))) = uint16(v1002)
	v1006 = v998 + int32(2)
	goto L270
L269:
	;
	v1006 = v998
	goto L270
L270:
	;
	if v833 != 0 {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1011 = int32(15360)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v1006&int32(65535))), 4, 2))) = uint16(v1011)
	v1015 = v1006 + int32(2)
	goto L273
L272:
	;
	v1015 = v1006
	goto L273
L273:
	;
	v1018 = int32(1) & (v759 & v873)
	goto L275
L274:
	;
	goto L278
L275:
	;
	if v1018 == int32(0) {
		v1030 = v1015
		goto L274
	} else {
		goto L276
	}
L276:
	;
	v1026 = int32(13568)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v1015&int32(65535))), 4, 2))) = uint16(v1026)
	v1030 = v1015 + int32(2)
	goto L274
L277:
	;
	if v734 != 0 {
		goto L280
	} else {
		goto L281
	}
L278:
	;
	if v1018&v722 == int32(0) {
		v1043 = v1030
		goto L277
	} else {
		goto L279
	}
L279:
	;
	v1039 = int32(12032)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v1030&int32(65535))), 4, 2))) = uint16(v1039)
	v1043 = v1030 + int32(2)
	goto L277
L280:
	;
	v1047 = int32(5324)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v1043&int32(65535))), 4, 2))) = uint16(v1047)
	v1051 = v1043 + int32(2)
	goto L282
L281:
	;
	v1051 = v1043
	goto L282
L282:
	;
	if v763 != 0 {
		goto L283
	} else {
		goto L284
	}
L283:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v1051&int32(65535))), 4, 4))) = int32(365695948)
	v1059 = v1051 + int32(4)
	goto L285
L284:
	;
	v1059 = v1051
	goto L285
L285:
	;
	goto L287
L286:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 2))) = uint16(v1074)
	v1076 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 2, 2))))
	if v1076 != 0 {
		goto L184
	} else {
		goto L289
	}
L287:
	;
	if int32(1)&v759 == int32(0) {
		v1074 = v1059
		goto L286
	} else {
		goto L288
	}
L288:
	;
	v1070 = int32(2560)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v1059&int32(65535))), 4, 2))) = uint16(v1070)
	v1074 = v1059 + int32(2)
	goto L286
L289:
	;
	v1077 = int32(1800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 312, 2))) = uint16(v1077)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 304, 8))) = int64(216739047832617734)
	if v698 != 0 {
		goto L290
	} else {
		goto L291
	}
L290:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 322, 4))) = int32(151520264)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 314, 8))) = int64(722833272295917064)
	v1089 = int32(22)
	goto L292
L291:
	;
	v1089 = int32(10)
	goto L292
L292:
	;
	v1090 = v1089 + (v651 + int32(304))
	v1091 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 8, 2))) = uint16(v1091)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1090)), 0, 8))) = int64(72903135676662022)
	v1096 = v1089 + int32(10)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 2, 2))) = uint16(v1096)
	goto L184
L293:
	;
	v1552 = int32(-328)
	goto L1
L294:
	;
	goto L295
L295:
	;
	v1142 = v21 + int32(35)
	if v1137 == int32(0) {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	if base.Ui32(l3) < base.Ui32(v1137+int32(37)) {
		goto L310
	} else {
		goto L311
	}
L297:
	;
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if v1145 == int32(0) {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	if base.Ui32(l3) < base.Ui32(v1137+int32(35)) {
		goto L303
	} else {
		goto L304
	}
L299:
	;
	v1148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1145)), 0, 1))))
	if v1148 == int32(0) {
		goto L298
	} else {
		goto L300
	}
L300:
	;
	v1151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v1151 == int32(0) {
		goto L298
	} else {
		goto L301
	}
L301:
	;
	v1154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
	if v1154 != int32(16) {
		goto L296
	} else {
		goto L302
	}
L302:
	;
	goto L298
L303:
	;
	v1552 = int32(-328)
	goto L1
L304:
	;
	goto L305
L305:
	;
	if v1137 != 0 {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	v1161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	base.MemoryCopy(m, v1161+int32(84), l1+v1142, v1137)
	goto L308
L307:
	;
	goto L308
L308:
	;
	v1166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1166)), 116, 1))) = uint8(v1137)
	if v1137 != int32(32) {
		goto L296
	} else {
		goto L309
	}
L309:
	;
	v1170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v1170 | int32(32768)
	goto L296
L310:
	;
	v1552 = int32(-328)
	goto L1
L311:
	;
	goto L312
L312:
	;
	v1179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v1179 != 0 {
		goto L313
	} else {
		goto L314
	}
L313:
	;
	F_wolfSSL_Free(m, v1179)
	mBase = m.M
	v1181 = m.ExcPending
	if v1181 != 0 {
		goto L32
	} else {
		goto L316
	}
L314:
	;
	goto L315
L315:
	;
	v1183 = F_wolfSSL_Malloc(m, int32(350))
	mBase = m.M
	v1184 = m.ExcPending
	if v1184 != 0 {
		goto L32
	} else {
		goto L317
	}
L316:
	;
	goto L315
L317:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v1183
	if v1183 == int32(0) {
		goto L318
	} else {
		goto L319
	}
L318:
	;
	v1552 = int32(-125)
	goto L1
L319:
	;
	goto L320
L320:
	;
	base.MemoryFill(m, v1183, int32(0), int32(350))
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1193 = v1137 + v1142
	v1195 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v1193)), 0, 2))))
	v1196 = int32(8)
	v1200 = v1195<<(uint(v1196)%32) | int32(base.Ui32(v1195)>>(uint(v1196)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1192)), 0, 2))) = uint16(v1200)
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1202)), 0, 2))))
	if v1203&int32(1) != 0 {
		goto L321
	} else {
		goto L322
	}
L321:
	;
	v1552 = int32(-328)
	goto L1
L322:
	;
	goto L323
L323:
	;
	if base.Ui32(int32(300)) < base.Ui32(v1203) {
		goto L324
	} else {
		goto L325
	}
L324:
	;
	v1552 = int32(-328)
	goto L1
L325:
	;
	goto L326
L326:
	;
	if base.Ui32(l3) < base.Ui32(v1193-v21+v1203+int32(3)) {
		goto L327
	} else {
		goto L328
	}
L327:
	;
	v1552 = int32(-328)
	goto L1
L328:
	;
	goto L329
L329:
	;
	v1217 = v1193 + int32(2)
	if v1203 != 0 {
		goto L330
	} else {
		goto L331
	}
L330:
	;
	base.MemoryCopy(m, v1202+int32(4), l1+v1217, v1203)
	goto L332
L331:
	;
	goto L332
L332:
	;
	v1222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1223 = int32(0)
	v1229 = int32(-371)
	if v1222 == v1223 {
		v1264 = v1229
		goto L335
	} else {
		goto L336
	}
L333:
	;
	v1305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1306 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1305)), 2, 2))) = uint16(v1306)
	v1308 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1305)), 0, 2))))
	v1309 = v1217 + v1308
	v1311 = v1309 + int32(1)
	v1314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v1309)), 0, 1))))
	if base.Ui32(l3) < base.Ui32(v1311-v21+v1314) {
		goto L361
	} else {
		goto L362
	}
L334:
	;
	if v1274 < int32(0) {
		goto L333
	} else {
		goto L345
	}
L335:
	;
	v1274 = v1264
	goto L334
L336:
	;
	v1232 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1222)), 0, 2))))
	if v1232 == int32(0) {
		v1264 = v1229
		goto L335
	} else {
		goto L337
	}
L337:
	;
	v1235 = int32(-501)
	if v1232 == int32(1) {
		v1264 = v1235
		goto L335
	} else {
		goto L338
	}
L338:
	;
	v1244 = int32(0)
	goto L339
L339:
	;
	v1248 = v1222 + v1244
	v1251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1248+int32(4))), 0, 1))))
	if v1251 != v1223 {
		goto L341
	} else {
		goto L342
	}
L340:
	;
	v1264 = v1235
	goto L335
L341:
	;
	v1258 = v1244 + int32(2)
	if v1258 < v1232-int32(1) {
		v1244 = v1258
		goto L339
	} else {
		goto L344
	}
L342:
	;
	v1255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1248+int32(5))), 0, 1))))
	if v1255 != int32(255) {
		goto L341
	} else {
		goto L343
	}
L343:
	;
	v1274 = v1244
	goto L334
L344:
	;
	goto L340
L345:
	;
	v1278 = l0 + int32(4496)
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v1280 = F_TLSX_AddEmptyRenegotiationInfo(m, v1278, v1279)
	mBase = m.M
	v1281 = m.ExcPending
	if v1281 != 0 {
		goto L32
	} else {
		goto L346
	}
L346:
	;
	if v1280 != int32(1) {
		goto L347
	} else {
		goto L348
	}
L347:
	;
	v1552 = int32(-388)
	goto L1
L348:
	;
	goto L349
L349:
	;
	v1285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1278)), 0, 4)))
	if v1285 != 0 {
		goto L351
	} else {
		goto L352
	}
L350:
	;
	if v1297 == int32(0) {
		goto L333
	} else {
		goto L360
	}
L351:
	;
	v1287 = v1285
	goto L354
L352:
	;
	goto L353
L353:
	;
	v1297 = int32(0)
	goto L350
L354:
	;
	v1289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1287)), 0, 4)))
	if int32(65281) == v1289 {
		goto L356
	} else {
		goto L357
	}
L355:
	;
	goto L353
L356:
	;
	v1297 = v1287
	goto L350
L357:
	;
	goto L358
L358:
	;
	v1291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1287)), 16, 4)))
	if v1291 != 0 {
		v1287 = v1291
		goto L354
	} else {
		goto L359
	}
L359:
	;
	goto L355
L360:
	;
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1297)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4))) = v1300
	v1302 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1300)), 0, 1))) = uint8(v1302)
	goto L333
L361:
	;
	v1552 = int32(-328)
	goto L1
L362:
	;
	goto L363
L363:
	;
	if v1314 != 0 {
		goto L364
	} else {
		goto L365
	}
L364:
	;
	if base.Ui32(v1314) < base.Ui32(int32(4)) {
		goto L367
	} else {
		goto L368
	}
L365:
	;
	goto L366
L366:
	;
	v1373 = F_SendAlert(m, l0, int32(2), int32(50))
	mBase = m.M
	v1374 = m.ExcPending
	if v1374 != 0 {
		goto L32
	} else {
		goto L374
	}
L367:
	;
	v1385 = int32(0)
	v1386 = int32(0)
	v1387 = v1311
	v1388 = v1314
	goto L151
L368:
	;
	goto L369
L369:
	;
	v1324 = v1314 & int32(252)
	v1325 = v1311 + v1324
	v1331 = l1 + v1311
	v1332 = v1324
	v1340, v1340__h = v14, v14__h
	v1341, v1341__h = v14, v14__h
	goto L370
L370:
	;
	v1349, v1349__h, v1354, v1354__h = base.Simd_p_fx784(m, v1331, v1340, v1340__h, 0xdddddddddddddddd, 0xdddddddddddddddd, v1341, v1341__h, 0x0, 0x0)
	v1355 = int32(4)
	v1358 = v1332 - v1355
	if v1358 != 0 {
		v1331 = v1331 + v1355
		v1332 = v1358
		v1340, v1340__h = v1349, v1349__h
		v1341, v1341__h = v1354, v1354__h
		goto L370
	} else {
		goto L372
	}
L371:
	;
	v1359 = int32(31)
	__sv1, __sv1__h = base.Simd_p_fx44(m, v1354, v1354__h)
	v1363 = base.Simd_p_v128_any_true(__sv1, __sv1__h)
	__sv2, __sv2__h = base.Simd_p_fx44(m, v1349, v1349__h)
	v1368 = base.Simd_p_v128_any_true(__sv2, __sv2__h)
	if v1314 != v1324 {
		v1385 = v1363
		v1386 = v1368
		v1387 = v1325
		v1388 = v1314 - v1324
		goto L151
	} else {
		goto L373
	}
L372:
	;
	goto L371
L373:
	;
	v1433 = v1363
	v1434 = v1368
	v1435 = v1325
	v1445 = v1309 + v1324
	goto L150
L374:
	;
	v1552 = int32(-502)
	goto L1
L375:
	;
	v1552 = int32(-326)
	goto L1
L376:
	;
	v1415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v1403)), 0, 1))))
	if v1415 != 0 {
		goto L378
	} else {
		goto L379
	}
L377:
	;
	v1433 = v1416
	v1434 = v1420
	v1435 = v1422
	v1445 = v1422 - int32(1)
	goto L150
L378:
	;
	v1416 = v1401
	goto L380
L379:
	;
	v1416 = int32(1)
	goto L380
L380:
	;
	if v1415 == int32(221) {
		goto L381
	} else {
		goto L382
	}
L381:
	;
	v1420 = int32(1)
	goto L383
L382:
	;
	v1420 = v1402
	goto L383
L383:
	;
	v1421 = int32(1)
	v1422 = v1403 + v1421
	v1424 = v1404 - v1421
	if v1424&int32(255) != 0 {
		v1401 = v1416
		v1402 = v1420
		v1403 = v1422
		v1404 = v1424
		goto L376
	} else {
		goto L384
	}
L384:
	;
	goto L377
L385:
	;
	v1446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v1446&int32(134217728) == int32(0) {
		goto L388
	} else {
		goto L389
	}
L386:
	;
	goto L387
L387:
	;
	v1545 = F_SendAlert(m, l0, int32(2), int32(47))
	mBase = m.M
	v1546 = m.ExcPending
	if v1546 != 0 {
		goto L32
	} else {
		goto L437
	}
L388:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1435
	v1455 = v1435 - v21
	if base.Ui32(v1455) < base.Ui32(l3) {
		goto L391
	} else {
		goto L392
	}
L389:
	;
	if v1434 != 0 {
		goto L388
	} else {
		goto L390
	}
L390:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v1446 & int32(-134217729)
	goto L388
L391:
	;
	if l0 == int32(0) {
		goto L396
	} else {
		goto L397
	}
L392:
	;
	goto L393
L393:
	;
	v1517 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))) = uint8(v1517)
	v1519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v1519 | int32(262144)
	if v1519&int32(32768) == int32(0) {
		goto L426
	} else {
		goto L427
	}
L394:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1512
	goto L393
L395:
	;
	if v1465 != 0 {
		goto L402
	} else {
		goto L403
	}
L396:
	;
	v1465 = int32(0)
	goto L395
L397:
	;
	goto L398
L398:
	;
	v1460 = F_IsTLS(m, l0)
	mBase = m.M
	if v1460 != 0 {
		goto L399
	} else {
		goto L400
	}
L399:
	;
	v1465 = int32(1)
	goto L395
L400:
	;
	goto L401
L401:
	;
	v1462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	v1465 = base.B2i32(v1462 == int32(254))
	goto L395
L402:
	;
	v1467 = F_TLSX_PopulateExtensions(m, l0, int32(1))
	mBase = m.M
	v1468 = m.ExcPending
	if v1468 != 0 {
		goto L32
	} else {
		goto L405
	}
L403:
	;
	goto L404
L404:
	;
	v1512 = l3 + v21
	goto L394
L405:
	;
	if v1467 != 0 {
		v1552 = v1467
		goto L1
	} else {
		goto L406
	}
L406:
	;
	if base.Ui32(l3) < base.Ui32(v1455+int32(2)) {
		goto L407
	} else {
		goto L408
	}
L407:
	;
	v1552 = int32(-328)
	goto L1
L408:
	;
	goto L409
L409:
	;
	v1475 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v1435)), 0, 2))))
	v1476 = int32(8)
	v1482 = (v1475<<(uint(v1476)%32) | int32(base.Ui32(v1475)>>(uint(v1476)%32))) & int32(65535)
	v1484 = v1445 + int32(3)
	if base.Ui32(l3) < base.Ui32(v1482+(v1484-v21)) {
		v1552 = int32(-328)
		goto L1
	} else {
		goto L410
	}
L410:
	;
	v1490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1491 = F_TLSX_Parse(m, l0, l1+v1484, v1482, int32(1), v1490)
	mBase = m.M
	v1492 = m.ExcPending
	if v1492 != 0 {
		goto L32
	} else {
		goto L411
	}
L411:
	;
	if v1491 != 0 {
		v1552 = v1491
		goto L1
	} else {
		goto L412
	}
L412:
	;
	v1493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v1493 != 0 {
		goto L414
	} else {
		goto L415
	}
L413:
	;
	if v1505 != 0 {
		goto L423
	} else {
		goto L424
	}
L414:
	;
	v1495 = v1493
	goto L417
L415:
	;
	goto L416
L416:
	;
	v1505 = int32(0)
	goto L413
L417:
	;
	v1497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1495)), 0, 4)))
	if int32(43) == v1497 {
		goto L419
	} else {
		goto L420
	}
L418:
	;
	goto L416
L419:
	;
	v1505 = v1495
	goto L413
L420:
	;
	goto L421
L421:
	;
	v1499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1495)), 16, 4)))
	if v1499 != 0 {
		v1495 = v1499
		goto L417
	} else {
		goto L422
	}
L422:
	;
	goto L418
L423:
	;
	v1552 = int32(-326)
	goto L1
L424:
	;
	goto L425
L425:
	;
	v1512 = v1484 + v1482
	goto L394
L426:
	;
	v1535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1535)), 80, 4)))
	if v1536 != 0 {
		goto L431
	} else {
		goto L432
	}
L427:
	;
	v1527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1528 = F_HandleTlsResumption(m, l0, v1527)
	mBase = m.M
	v1529 = m.ExcPending
	if v1529 != 0 {
		goto L32
	} else {
		goto L428
	}
L428:
	;
	if v1528 != 0 {
		v1552 = v1528
		goto L1
	} else {
		goto L429
	}
L429:
	;
	v1530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))))
	if v1530 != int32(13) {
		goto L426
	} else {
		goto L430
	}
L430:
	;
	v1552 = int32(0)
	goto L1
L431:
	;
	v1537 = F_CertSetupCbWrapper(m, l0)
	mBase = m.M
	v1538 = m.ExcPending
	if v1538 != 0 {
		goto L32
	} else {
		goto L434
	}
L432:
	;
	goto L433
L433:
	;
	v1540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v1541 = F_MatchSuite(m, l0, v1540)
	mBase = m.M
	v1542 = m.ExcPending
	if v1542 != 0 {
		goto L32
	} else {
		goto L436
	}
L434:
	;
	if v1537 != 0 {
		v1552 = v1537
		goto L1
	} else {
		goto L435
	}
L435:
	;
	goto L433
L436:
	;
	v1552 = v1541
	goto L1
L437:
	;
	v1552 = int32(-502)
	goto L1
}
func F_client_mpvio_write_packet(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v195 int64
	_ = v195
	var v197 int64
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v332, v332__h uint64
	_, _ = v332, v332__h
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v551 int32
	_ = v551
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v606 int32
	_ = v606
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v633 int32
	_ = v633
	var v638 int32
	_ = v638
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v660 int32
	_ = v660
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v675 int32
	_ = v675
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v684 int32
	_ = v684
	var v689 int32
	_ = v689
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v705 int64
	_ = v705
	var v715 int32
	_ = v715
	var v716 int64
	_ = v716
	var v719 int32
	_ = v719
	var v731 int32
	_ = v731
	var v741 int32
	_ = v741
	var v744 int64
	_ = v744
	var v752 int32
	_ = v752
	var v756 int32
	_ = v756
	var v765 int32
	_ = v765
	var v770 int32
	_ = v770
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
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
	var v801 int32
	_ = v801
	var v806 int32
	_ = v806
	var v808 int32
	_ = v808
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v834 int32
	_ = v834
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v843 int32
	_ = v843
	var v848 int32
	_ = v848
	var v850 int32
	_ = v850
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v862 int32
	_ = v862
	var v867 int32
	_ = v867
	var v868 int64
	_ = v868
	var v870 int64
	_ = v870
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v875 int32
	_ = v875
	var v878 int32
	_ = v878
	var v884 int32
	_ = v884
	var v887 int32
	_ = v887
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v908 int32
	_ = v908
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v927 int32
	_ = v927
	var v929 int32
	_ = v929
	var v933 int32
	_ = v933
	var v951 int32
	_ = v951
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v962 int32
	_ = v962
	var v965 int32
	_ = v965
	var v966 int32
	_ = v966
	var v970 int32
	_ = v970
	var v972 int32
	_ = v972
	var v974 int32
	_ = v974
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	v3 = l2
	v4 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v20 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v989 + int32(1)
	m.G0 = v18 + int32(16)
	return v988
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v955)), 948, 4)))
	if v956 != 0 {
		goto L320
	} else {
		goto L321
	}
L5:
	;
	v24 = m.G0
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 738, 1))))
	if v26&int32(16) == int32(0) {
		v35 = v4
		goto L9
	} else {
		goto L10
	}
L6:
	;
	goto L7
L7:
	;
	v255 = m.G0
	v257 = v255 - int32(640)
	m.G0 = v257
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 736, 4)))
	if v261&int32(1048576) == int32(0) {
		v270 = v4
		goto L83
	} else {
		goto L84
	}
L8:
	;
	v988 = v254
	goto L1
L9:
	;
	v42 = v24 - (v3+v35+int32(795))&int32(-16)
	m.G0 = v42
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 628, 4)))
	goto L14
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 892, 4)))
	if v31 == int32(0) {
		v35 = v4
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 84, 4)))
	v35 = v34
	goto L9
L12:
	;
	if v3 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L13:
	;
	goto L12
L14:
	;
	v47 = v42
	v48 = v44
	v49 = int32(384)
	goto L17
L16:
	;
	v65 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))) = uint8(v65)
	v67 = v56
	goto L13
L17:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v51)
	if v51 == int32(0) {
		v67 = v47
		goto L13
	} else {
		goto L19
	}
L18:
	;
	goto L16
L19:
	;
	v55 = int32(1)
	v56 = v47 + v55
	v60 = v49 - v55
	if v60 != 0 {
		v47 = v56
		v48 = v48 + v55
		v49 = v60
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L18
L21:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v106 != 0 {
		goto L36
	} else {
		goto L37
	}
L22:
	;
	v73 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 1, 1))) = uint8(v73)
	v105 = v67 + int32(2)
	goto L21
L23:
	;
	goto L24
L24:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 733, 1))))
	if v77&int32(128) != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	if int32(256) <= v3 {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	v101 = v67 + int32(1)
	goto L27
L27:
	;
	if v3 != 0 {
		goto L33
	} else {
		goto L34
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 88, 4))) = int32(2027)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548492, 0, 4)))
	v90 = F___stpcpy(m, v25+int32(95), v89)
	mBase = m.M
	goto L31
L29:
	;
	goto L30
L30:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 1, 1))) = uint8(v3)
	v101 = v67 + int32(2)
	goto L27
L31:
	;
	v93 = F___stpcpy(m, v25+int32(607), v85)
	mBase = m.M
	goto L32
L32:
	;
	m.G0 = v24
	v254 = int32(1)
	goto L8
L33:
	;
	base.MemoryCopy(m, v101, l1, v3)
	goto L35
L34:
	;
	goto L35
L35:
	;
	v105 = v3 + v101
	goto L21
L36:
	;
	v108 = v106
	goto L38
L37:
	;
	v108 = int32(8951523)
	goto L38
L38:
	;
	goto L41
L39:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 736, 4)))
	if v135&int32(512) != 0 {
		goto L48
	} else {
		goto L49
	}
L40:
	;
	goto L39
L41:
	;
	v111 = v105
	v112 = v108
	v113 = int32(192)
	goto L44
L43:
	;
	v129 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))) = uint8(v129)
	v131 = v120
	goto L40
L44:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))) = uint8(v115)
	if v115 == int32(0) {
		v131 = v111
		goto L40
	} else {
		goto L46
	}
L45:
	;
	goto L43
L46:
	;
	v119 = int32(1)
	v120 = v111 + v119
	v124 = v113 - v119
	if v124 != 0 {
		v111 = v120
		v112 = v112 + v119
		v113 = v124
		goto L44
	} else {
		goto L47
	}
L47:
	;
	goto L45
L48:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 656, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 1, 2))) = uint16(v139)
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 736, 4)))
	v146 = v141
	v147 = v131 + int32(3)
	goto L50
L49:
	;
	v146 = v135
	v147 = v131 + int32(1)
	goto L50
L50:
	;
	v149 = int32(0)
	if v146&int32(524288) != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 4)))
	goto L56
L52:
	;
	v183 = v147
	goto L53
L53:
	;
	v184 = int32(0)
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 738, 1))))
	if v189&int32(16) == v184 {
		v235 = v183
		goto L64
	} else {
		goto L65
	}
L54:
	;
	v183 = v177 + int32(1)
	goto L53
L55:
	;
	goto L54
L56:
	;
	v157 = v147
	v158 = v154
	v159 = int32(192)
	goto L59
L58:
	;
	v175 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))) = uint8(v175)
	v177 = v166
	goto L55
L59:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))) = uint8(v161)
	if v161 == int32(0) {
		v177 = v157
		goto L55
	} else {
		goto L61
	}
L60:
	;
	goto L58
L61:
	;
	v165 = int32(1)
	v166 = v157 + v165
	v170 = v159 - v165
	if v170 != 0 {
		v157 = v166
		v158 = v158 + v165
		v159 = v170
		goto L59
	} else {
		goto L62
	}
L62:
	;
	goto L60
L63:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 944, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 4, 4)))
	v246 = m.T0[v245].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v25, int32(17), v149, v149, v42, v235-v42, int32(1), int32(0))
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L81
	} else {
		goto L82
	}
L64:
	;
	goto L63
L65:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 892, 4)))
	if v194 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v195 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 84, 4))))
	v197 = v195
	goto L68
L67:
	;
	v197 = int64(0)
	goto L68
L68:
	;
	v198 = F_net_store_length(m, v183, v197)
	mBase = m.M
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 892, 4)))
	if v199 == int32(0) {
		v235 = v198
		goto L64
	} else {
		goto L69
	}
L69:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 28, 4)))
	if v202 == int32(0) {
		v235 = v198
		goto L64
	} else {
		goto L70
	}
L70:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 32, 4)))
	if v205 == int32(0) {
		v235 = v198
		goto L64
	} else {
		goto L71
	}
L71:
	;
	v211 = v198
	v214 = v184
	goto L72
L72:
	;
	v217 = F_my_hash_element(m, v199+int32(20), v214)
	mBase = m.M
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 4)))
	v221 = F_net_store_length(m, v211, base.I64_extend_i32_u(v219))
	mBase = m.M
	if v219 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v235 = v229
	goto L64
L74:
	;
	base.MemoryCopy(m, v221, v218, v219)
	goto L76
L75:
	;
	goto L76
L76:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 12, 4)))
	v227 = F_net_store_length(m, v221+v219, base.I64_extend_i32_u(v225))
	mBase = m.M
	if v225 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	base.MemoryCopy(m, v227, v223, v225)
	goto L79
L78:
	;
	goto L79
L79:
	;
	v229 = v225 + v227
	v231 = v214 + int32(1)
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 32, 4)))
	if base.Ui32(v231) < base.Ui32(v232) {
		v211 = v229
		v214 = v231
		goto L72
	} else {
		goto L80
	}
L80:
	;
	goto L73
L81:
	;
	return int32(0)
L82:
	;
	m.G0 = v24
	v254 = v246
	goto L8
L83:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 128, 4)))
	v273 = v3 + v270
	v278 = v257 - (v273+int32(834))&int32(-16)
	m.G0 = v278
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 780, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 732, 4)))
	v282 = v280 | v281
	v284 = v282 | int32(4104709)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 732, 4))) = v284
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 824, 4)))
	if v286 != 0 {
		goto L89
	} else {
		goto L90
	}
L84:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 892, 4)))
	if v266 == int32(0) {
		v270 = v4
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 84, 4)))
	v270 = v269
	goto L83
L86:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v306 != 0 {
		goto L96
	} else {
		goto L97
	}
L87:
	;
	v300 = v282 | int32(4106757)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 732, 4))) = v300
	v302 = v300
	v303 = v298
	goto L86
L88:
	;
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 852, 1))))
	if v296 != 0 {
		v298 = v296
		goto L87
	} else {
		goto L95
	}
L89:
	;
	v293 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 852, 1))) = uint8(v293)
	v298 = v293
	goto L87
L90:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 828, 4)))
	if v287 != 0 {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 832, 4)))
	if v288 != 0 {
		goto L89
	} else {
		goto L92
	}
L92:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 836, 4)))
	if v289 != 0 {
		goto L89
	} else {
		goto L93
	}
L93:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 840, 4)))
	if v290 == int32(0) {
		goto L88
	} else {
		goto L94
	}
L94:
	;
	goto L89
L95:
	;
	v302 = v284
	v303 = int32(0)
	goto L86
L96:
	;
	v307 = v302 | int32(8)
	goto L98
L97:
	;
	v307 = v302
	goto L98
L98:
	;
	if v272 == int32(3) {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v310 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 852, 1))) = uint8(v310)
	v313 = v261 & int32(-2049)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 736, 4))) = v313
	v316 = v313
	v317 = v310
	goto L101
L100:
	;
	v316 = v261
	v317 = v303
	goto L101
L101:
	;
	v320 = (v316 | int32(-2593)) & v307
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 732, 4))) = v320
	if v316&int32(512) != 0 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	if v316&int32(2048) != 0 {
		goto L108
	} else {
		goto L109
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4))) = v320
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 4, 4))) = v325
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 656, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8, 1))) = uint8(v328)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 24, 8))) = int64(0)
	v332, v332__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v278, int32(9), v332, v332__h)
	v344 = int32(32)
	goto L102
L104:
	;
	goto L105
L105:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 2))) = uint16(v320)
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 44, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 2, 2))) = uint16(v337)
	v340 = int32(base.Ui32(v337) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 4, 1))) = uint8(v340)
	v344 = int32(5)
	goto L102
L106:
	;
	m.G0 = v257 + int32(640)
	v988 = v951
	goto L1
L107:
	;
	v951 = int32(1)
	goto L106
L108:
	;
	if v320&int32(2048) == int32(0) {
		goto L116
	} else {
		goto L117
	}
L109:
	;
	if v317 == int32(0) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 892, 4)))
	if v349 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v350 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 88, 1))))
	if v350 != 0 {
		goto L108
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4))) = int32(8451607)
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548488, 0, 4)))
	F_set_mysql_extended_error(m, v259, int32(2026), v355, v357, v257)
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L81
	} else {
		goto L115
	}
L114:
	;
	goto L113
L115:
	;
	goto L107
L116:
	;
	v666 = v278 + v344
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 628, 4)))
	v668 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 0, 1))))
	if v668 != 0 {
		goto L222
	} else {
		goto L223
	}
L117:
	;
	v365 = F_my_net_write(m, v259, v278, v344)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L81
	} else {
		goto L119
	}
L118:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 824, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 828, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 832, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 836, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 840, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 892, 4)))
	if v394 == int32(0) {
		goto L127
	} else {
		goto L128
	}
L119:
	;
	if v365 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v369 = F_net_flush(m, v259)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L81
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 96, 4))) = int32(8527402)
	v375 = m.G1
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 100, 4))) = v376
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548604, 0, 4)))
	F_set_mysql_extended_error(m, v259, int32(2013), v380, v382, v257+int32(96))
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L81
	} else {
		goto L125
	}
L123:
	;
	if v369 == int32(0) {
		goto L118
	} else {
		goto L124
	}
L124:
	;
	goto L122
L125:
	;
	goto L107
L126:
	;
	v403 = F_new_VioSSLConnectorFd(m, v387, v388, v389, v390, v391, v257+int32(636), v402, v401)
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L81
	} else {
		goto L130
	}
L127:
	;
	v397 = int32(0)
	v401 = v397
	v402 = v397
	goto L126
L128:
	;
	goto L129
L129:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 12, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4)))
	v401 = v399
	v402 = v400
	goto L126
L130:
	;
	if v403 == int32(0) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548488, 0, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 636, 4)))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411<<(uint(int32(2))%32))), 16018352, 4)))
	goto L134
L132:
	;
	goto L133
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 620, 4))) = v403
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 760, 4)))
	v426 = F_sslconnect(m, v403, v422, v423, v257+int32(628))
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L81
	} else {
		goto L136
	}
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 32, 4))) = v414
	F_set_mysql_extended_error(m, v259, int32(2026), v410, v408, v257+int32(32))
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L81
	} else {
		goto L135
	}
L135:
	;
	goto L107
L136:
	;
	if v426 != 0 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 628, 4)))
	v430 = v257 + int32(112)
	v433 = m.G0
	v435 = v433 - int32(80)
	m.G0 = v435
	goto L142
L138:
	;
	goto L139
L139:
	;
	v469 = int32(1)
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 624, 4)))
	if v470 == int32(0) {
		v539 = v469
		goto L153
	} else {
		goto L154
	}
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 80, 4))) = v257 + int32(112)
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548488, 0, 4)))
	v460 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 623, 1))) = uint8(v460)
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	F_set_mysql_extended_error(m, v259, int32(2026), v464, v459, v257+int32(80))
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L81
	} else {
		goto L152
	}
L141:
	;
	m.G0 = v435 + int32(80)
	goto L140
L142:
	;
	if v430 != 0 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v440 = v430
	goto L147
L146:
	;
	v440 = int32(18995712)
	goto L147
L147:
	;
	F_SetErrorString(m, v428, v440)
	mBase = m.M
	goto L141
L152:
	;
	goto L107
L153:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 892, 4)))
	if v540 != 0 {
		goto L174
	} else {
		goto L175
	}
L154:
	;
	if v272 != int32(1) {
		v539 = v469
		goto L153
	} else {
		goto L155
	}
L155:
	;
	v478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8818319, 0, 1))))
	v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 1))))
	if v479 == int32(0) {
		v502 = v478
		v503 = v479
		goto L157
	} else {
		goto L158
	}
L156:
	;
	if v503-v502 == int32(0) {
		v539 = v469
		goto L153
	} else {
		goto L164
	}
L157:
	;
	goto L156
L158:
	;
	if v478 != v479 {
		v502 = v478
		v503 = v479
		goto L157
	} else {
		goto L159
	}
L159:
	;
	v487 = v470 + int32(1)
	v488 = int32(8818320)
	goto L160
L160:
	;
	v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 1))))
	v492 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 1))))
	if v492 == int32(0) {
		v502 = v491
		v503 = v492
		goto L157
	} else {
		goto L162
	}
L161:
	;
	v502 = v491
	v503 = v492
	goto L157
L162:
	;
	v495 = int32(1)
	if v491 == v492 {
		v487 = v487 + v495
		v488 = v488 + v495
		goto L160
	} else {
		goto L163
	}
L163:
	;
	goto L161
L164:
	;
	v510 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8817754, 0, 1))))
	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 1))))
	if v511 == int32(0) {
		v534 = v510
		v535 = v511
		goto L166
	} else {
		goto L167
	}
L165:
	;
	v539 = base.B2i32(v535-v534 == int32(0))
	goto L153
L166:
	;
	goto L165
L167:
	;
	if v510 != v511 {
		v534 = v510
		v535 = v511
		goto L166
	} else {
		goto L168
	}
L168:
	;
	v519 = v470 + int32(1)
	v520 = int32(8817755)
	goto L169
L169:
	;
	v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 1))))
	v524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 1))))
	if v524 == int32(0) {
		v534 = v523
		v535 = v524
		goto L166
	} else {
		goto L171
	}
L170:
	;
	v534 = v523
	v535 = v524
	goto L166
L171:
	;
	v527 = int32(1)
	if v523 == v524 {
		v519 = v519 + v527
		v520 = v520 + v527
		goto L169
	} else {
		goto L172
	}
L172:
	;
	goto L170
L173:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 936, 4)))
	if v638 == int32(0) {
		goto L116
	} else {
		goto L212
	}
L174:
	;
	v541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 88, 1))))
	if v541 != 0 {
		goto L173
	} else {
		goto L177
	}
L175:
	;
	goto L176
L176:
	;
	v543 = v257 + int32(632)
	v544 = int32(0)
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 236, 4)))
	if v546 == v544 {
		goto L180
	} else {
		goto L181
	}
L177:
	;
	goto L176
L178:
	;
	if v620 == int32(0) {
		goto L173
	} else {
		goto L210
	}
L179:
	;
	F_wolfSSL_X509_free(m, v613)
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L81
	} else {
		goto L209
	}
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4))) = int32(8662927)
	v613 = v544
	goto L179
L181:
	;
	goto L182
L182:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 624, 4)))
	if v551 == int32(0) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4))) = int32(8688586)
	v613 = v544
	goto L179
L184:
	;
	goto L185
L185:
	;
	v556 = F_wolfSSL_get_peer_certificate(m, v546)
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L81
	} else {
		goto L186
	}
L186:
	;
	if v556 == int32(0) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4))) = int32(8623621)
	v613 = int32(0)
	goto L179
L188:
	;
	goto L189
L189:
	;
	if v546 == int32(0) {
		goto L194
	} else {
		goto L195
	}
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4))) = int32(8623654)
	v613 = v556
	goto L179
L191:
	;
	v590 = int32(0)
	if v539 != 0 {
		v606 = v590
		goto L203
	} else {
		goto L204
	}
L192:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 832, 4)))
	if v568 == int32(0) {
		goto L198
	} else {
		goto L199
	}
L193:
	;
	switch v567 {
	case 0:
		goto L191
	default:
		goto L190
	case 18, 19, 21:
		goto L192
	}
L194:
	;
	v567 = int32(0)
	goto L193
L195:
	;
	goto L196
L196:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 912, 4)))
	v567 = v566
	goto L193
L197:
	;
	v584 = int32(8682155)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4))) = v584
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 936, 4))) = v584
	F_wolfSSL_X509_free(m, v556)
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L81
	} else {
		goto L202
	}
L198:
	;
	v575 = int32(0)
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 836, 4)))
	if v576 == v575 {
		v583 = v575
		goto L197
	} else {
		goto L201
	}
L199:
	;
	v571 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 1))))
	if v571 == int32(0) {
		goto L198
	} else {
		goto L200
	}
L200:
	;
	v583 = int32(1)
	goto L197
L201:
	;
	v579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 1))))
	v583 = base.B2i32(v579 != int32(0))
	goto L197
L202:
	;
	v620 = v583
	goto L178
L203:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4))) = int32(8628297)
	F_wolfSSL_X509_free(m, v556)
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L81
	} else {
		goto L208
	}
L204:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 624, 4)))
	v592 = F_strlen(m, v591)
	mBase = m.M
	v593 = int32(0)
	v595 = F_wolfSSL_X509_check_host(m, v556, v591, v592, v593, v593)
	mBase = m.M
	v596 = m.ExcPending
	if v596 != 0 {
		goto L81
	} else {
		goto L205
	}
L205:
	;
	if v595 == int32(1) {
		v606 = v590
		goto L203
	} else {
		goto L206
	}
L206:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 624, 4)))
	v601 = F_wolfSSL_X509_check_ip_asc(m, v556, v599, int32(0))
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L81
	} else {
		goto L207
	}
L207:
	;
	v606 = base.B2i32(v601 != int32(1))
	goto L203
L208:
	;
	v620 = v606
	goto L178
L209:
	;
	v620 = int32(1)
	goto L178
L210:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 632, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 64, 4))) = v623
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548488, 0, 4)))
	F_set_mysql_extended_error(m, v259, int32(2026), v627, v629, v257-int32(-64))
	mBase = m.M
	v633 = m.ExcPending
	if v633 != 0 {
		goto L81
	} else {
		goto L211
	}
L211:
	;
	goto L107
L212:
	;
	if v539 != 0 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 936, 4))) = int32(0)
	goto L116
L214:
	;
	goto L215
L215:
	;
	v643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 632, 4)))
	if v643 == int32(0) {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 48, 4))) = v638
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548488, 0, 4)))
	F_set_mysql_extended_error(m, v259, int32(2026), v654, v656, v257+int32(48))
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L81
	} else {
		goto L220
	}
L217:
	;
	v646 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 1))))
	if v646 == int32(0) {
		goto L216
	} else {
		goto L218
	}
L218:
	;
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 56, 4)))
	if v650 != 0 {
		goto L116
	} else {
		goto L219
	}
L219:
	;
	goto L216
L220:
	;
	goto L107
L221:
	;
	v701 = F_strlen(m, v666)
	mBase = m.M
	v702 = v701 + v666
	goto L235
L222:
	;
	goto L227
L223:
	;
	goto L224
L224:
	;
	v696 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8443933, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 4, 1))) = uint8(v696)
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8443929, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 0, 4))) = v699
	goto L234
L225:
	;
	goto L221
L226:
	;
	goto L225
L227:
	;
	v671 = v666
	v672 = v667
	v673 = int32(384)
	goto L230
L229:
	;
	v689 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 1))) = uint8(v689)
	goto L226
L230:
	;
	v675 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 0, 1))) = uint8(v675)
	if v675 == int32(0) {
		goto L226
	} else {
		goto L232
	}
L231:
	;
	goto L229
L232:
	;
	v679 = int32(1)
	v680 = v671 + v679
	v684 = v673 - v679
	if v684 != 0 {
		v671 = v680
		v672 = v672 + v679
		v673 = v684
		goto L230
	} else {
		goto L233
	}
L233:
	;
	goto L231
L234:
	;
	goto L221
L235:
	;
	if v3 != 0 {
		goto L237
	} else {
		goto L238
	}
L236:
	;
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 736, 4)))
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v779 == int32(0) {
		v822 = v777
		v823 = v778
		goto L271
	} else {
		goto L272
	}
L237:
	;
	v704 = v702 + int32(1)
	v705 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 736, 4))))
	if v705&int64(32768) != int64(0) {
		goto L240
	} else {
		goto L241
	}
L238:
	;
	goto L239
L239:
	;
	v770 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 1, 1))) = uint8(v770)
	v777 = v702 + int32(2)
	goto L236
L240:
	;
	if v705&int64(2097152) != int64(0) {
		goto L243
	} else {
		goto L244
	}
L241:
	;
	goto L242
L242:
	;
	if v3 != 0 {
		goto L268
	} else {
		goto L269
	}
L243:
	;
	v715 = v273 + int32(819)
	v716 = base.I64_extend_i32_u(v3)
	if base.Ui64(v716) <= base.Ui64(int64(250)) {
		goto L247
	} else {
		goto L248
	}
L244:
	;
	goto L245
L245:
	;
	if int32(255) < v3 {
		goto L107
	} else {
		goto L264
	}
L246:
	;
	if v756 == int32(0) {
		goto L107
	} else {
		goto L260
	}
L247:
	;
	v719 = int32(0)
	if v715 == v719 {
		v756 = v719
		goto L246
	} else {
		goto L250
	}
L248:
	;
	goto L249
L249:
	;
	if base.Ui64(v716) <= base.Ui64(int64(65535)) {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 0, 1))) = uint8(v716)
	v756 = v702 + int32(2)
	goto L246
L251:
	;
	if base.Ui32(v715) < base.Ui32(int32(3)) {
		v756 = int32(0)
		goto L246
	} else {
		goto L254
	}
L252:
	;
	goto L253
L253:
	;
	if base.Ui64(v716) <= base.Ui64(int64(16777215)) {
		goto L255
	} else {
		goto L256
	}
L254:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 1, 2))) = uint16(v716)
	v731 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 0, 1))) = uint8(v731)
	v756 = v702 + int32(4)
	goto L246
L255:
	;
	if base.Ui32(v715) < base.Ui32(int32(4)) {
		v756 = int32(0)
		goto L246
	} else {
		goto L258
	}
L256:
	;
	goto L257
L257:
	;
	if base.Ui32(v715) < base.Ui32(int32(9)) {
		v756 = int32(0)
		goto L246
	} else {
		goto L259
	}
L258:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 1, 2))) = uint16(v716)
	v741 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 0, 1))) = uint8(v741)
	v744 = int64(base.Ui64(v716) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 3, 1))) = uint8(v744)
	v756 = v702 + int32(5)
	goto L246
L259:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 1, 8))) = v716
	v752 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 0, 1))) = uint8(v752)
	v756 = v702 + int32(10)
	goto L246
L260:
	;
	if v3 != 0 {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	base.MemoryCopy(m, v756, l1, v3)
	goto L263
L262:
	;
	goto L263
L263:
	;
	v777 = v3 + v756
	goto L236
L264:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 1, 1))) = uint8(v3)
	v765 = v702 + int32(2)
	if v3 != 0 {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	base.MemoryCopy(m, v765, l1, v3)
	goto L267
L266:
	;
	goto L267
L267:
	;
	v777 = v3 + v765
	goto L236
L268:
	;
	base.MemoryCopy(m, v704, l1, v3)
	goto L270
L269:
	;
	goto L270
L270:
	;
	v777 = v3 + v704
	goto L236
L271:
	;
	if v823&int32(524288) != 0 {
		goto L285
	} else {
		goto L286
	}
L272:
	;
	if v778&int32(8) == int32(0) {
		v822 = v777
		v823 = v778
		goto L271
	} else {
		goto L273
	}
L273:
	;
	goto L276
L274:
	;
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457480, 0, 4)))
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v816 = F_my_strdup(m, v814, int32(16))
	mBase = m.M
	v817 = m.ExcPending
	if v817 != 0 {
		goto L81
	} else {
		goto L283
	}
L275:
	;
	goto L274
L276:
	;
	v788 = v777
	v789 = v779
	v790 = int32(192)
	goto L279
L278:
	;
	v806 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 0, 1))) = uint8(v806)
	v808 = v797
	goto L275
L279:
	;
	v792 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 0, 1))) = uint8(v792)
	if v792 == int32(0) {
		v808 = v788
		goto L275
	} else {
		goto L281
	}
L280:
	;
	goto L278
L281:
	;
	v796 = int32(1)
	v797 = v788 + v796
	v801 = v790 - v796
	if v801 != 0 {
		v788 = v797
		v789 = v789 + v796
		v790 = v801
		goto L279
	} else {
		goto L282
	}
L282:
	;
	goto L280
L283:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 652, 4))) = v816
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 736, 4)))
	v822 = v808 + int32(1)
	v823 = v821
	goto L271
L284:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 16, 4))) = int32(8556237)
	v922 = m.G1
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v922)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 20, 4))) = v923
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548604, 0, 4)))
	F_set_mysql_extended_error(m, v259, int32(2013), v927, v929, v257+int32(16))
	mBase = m.M
	v933 = m.ExcPending
	if v933 != 0 {
		goto L81
	} else {
		goto L319
	}
L285:
	;
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 8, 4)))
	goto L290
L286:
	;
	v856 = v822
	goto L287
L287:
	;
	v857 = int32(0)
	v862 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 738, 1))))
	if v862&int32(16) == v857 {
		v908 = v856
		goto L298
	} else {
		goto L299
	}
L288:
	;
	v856 = v850 + int32(1)
	goto L287
L289:
	;
	goto L288
L290:
	;
	v830 = v822
	v831 = v827
	v832 = int32(192)
	goto L293
L292:
	;
	v848 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v839)), 0, 1))) = uint8(v848)
	v850 = v839
	goto L289
L293:
	;
	v834 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 0, 1))) = uint8(v834)
	if v834 == int32(0) {
		v850 = v830
		goto L289
	} else {
		goto L295
	}
L294:
	;
	goto L292
L295:
	;
	v838 = int32(1)
	v839 = v830 + v838
	v843 = v832 - v838
	if v843 != 0 {
		v830 = v839
		v831 = v831 + v838
		v832 = v843
		goto L293
	} else {
		goto L296
	}
L296:
	;
	goto L294
L297:
	;
	v915 = F_my_net_write(m, v259, v278, v908-v278)
	mBase = m.M
	v916 = m.ExcPending
	if v916 != 0 {
		goto L81
	} else {
		goto L315
	}
L298:
	;
	goto L297
L299:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 892, 4)))
	if v867 != 0 {
		goto L300
	} else {
		goto L301
	}
L300:
	;
	v868 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 84, 4))))
	v870 = v868
	goto L302
L301:
	;
	v870 = int64(0)
	goto L302
L302:
	;
	v871 = F_net_store_length(m, v856, v870)
	mBase = m.M
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 892, 4)))
	if v872 == int32(0) {
		v908 = v871
		goto L298
	} else {
		goto L303
	}
L303:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 28, 4)))
	if v875 == int32(0) {
		v908 = v871
		goto L298
	} else {
		goto L304
	}
L304:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 32, 4)))
	if v878 == int32(0) {
		v908 = v871
		goto L298
	} else {
		goto L305
	}
L305:
	;
	v884 = v871
	v887 = v857
	goto L306
L306:
	;
	v890 = F_my_hash_element(m, v872+int32(20), v887)
	mBase = m.M
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 0, 4)))
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 4, 4)))
	v894 = F_net_store_length(m, v884, base.I64_extend_i32_u(v892))
	mBase = m.M
	if v892 != 0 {
		goto L308
	} else {
		goto L309
	}
L307:
	;
	v908 = v902
	goto L298
L308:
	;
	base.MemoryCopy(m, v894, v891, v892)
	goto L310
L309:
	;
	goto L310
L310:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 8, 4)))
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 12, 4)))
	v900 = F_net_store_length(m, v894+v892, base.I64_extend_i32_u(v898))
	mBase = m.M
	if v898 != 0 {
		goto L311
	} else {
		goto L312
	}
L311:
	;
	base.MemoryCopy(m, v900, v896, v898)
	goto L313
L312:
	;
	goto L313
L313:
	;
	v902 = v898 + v900
	v904 = v887 + int32(1)
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 32, 4)))
	if base.Ui32(v904) < base.Ui32(v905) {
		v884 = v902
		v887 = v904
		goto L306
	} else {
		goto L314
	}
L314:
	;
	goto L307
L315:
	;
	if v915 != 0 {
		goto L284
	} else {
		goto L316
	}
L316:
	;
	v917 = F_net_flush(m, v259)
	mBase = m.M
	v918 = m.ExcPending
	if v918 != 0 {
		goto L81
	} else {
		goto L317
	}
L317:
	;
	if v917 != 0 {
		goto L284
	} else {
		goto L318
	}
L318:
	;
	v951 = int32(0)
	goto L106
L319:
	;
	goto L107
L320:
	;
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(8556237)
	v965 = m.G1
	v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v966
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548644, 0, 4)))
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18548604, 0, 4)))
	F_set_mysql_extended_error(m, v962, int32(2013), v970, v972, v18)
	mBase = m.M
	v974 = m.ExcPending
	if v974 != 0 {
		goto L81
	} else {
		goto L326
	}
L321:
	;
	v957 = F_my_net_write(m, v955, l1, v3)
	mBase = m.M
	v958 = m.ExcPending
	if v958 != 0 {
		goto L81
	} else {
		goto L322
	}
L322:
	;
	if v957 != 0 {
		goto L320
	} else {
		goto L323
	}
L323:
	;
	v959 = F_net_flush(m, v955)
	mBase = m.M
	v960 = m.ExcPending
	if v960 != 0 {
		goto L81
	} else {
		goto L324
	}
L324:
	;
	if v959 != 0 {
		goto L320
	} else {
		goto L325
	}
L325:
	;
	v988 = int32(0)
	goto L1
L326:
	;
	v988 = int32(1)
	goto L1
}
