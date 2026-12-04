package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_GetCA(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	var v59 int32
	_ = v59
	var v62 int64
	_ = v62
	var v65 int64
	_ = v65
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	v3 = int32(0)
	if l0 == v3 {
		v87 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v87
L2:
	;
	if l1 == int32(0) {
		v87 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v20 = l0 + int32(92)
	v23 = F___pthread_mutex_lock(m, v20)
	mBase = m.M
	goto L5
L4:
	;
	if v23 != 0 {
		v87 = v3
		goto L1
	} else {
		goto L8
	}
L5:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	v35 = base.I32_rem_u_s(v17<<(uint(int32(16))%32)|v18<<(uint(int32(24))%32)|v16<<(uint(int32(8))%32)|v15, int32(11))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v35<<(uint(int32(2))%32))), 0, 4)))
	if v39 == int32(0) {
		v73 = v3
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v83 = F___pthread_mutex_unlock(m, v20)
	mBase = m.M
	goto L18
L10:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(16))), 0, 4)))
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v47 = v39
	goto L11
L11:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(92))), 0, 4)))
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 76, 8)))
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 84, 8)))
	if base.I64_extend_i32_u(v44^v59)|(v45^v62)|(v46^v65) == int64(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v73 = v3
	goto L9
L13:
	;
	v73 = v47
	goto L9
L14:
	;
	goto L15
L15:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 120, 4)))
	if v70 != 0 {
		v47 = v70
		goto L11
	} else {
		goto L16
	}
L16:
	;
	goto L12
L17:
	;
	v87 = v73
	goto L1
L18:
	;
	goto L20
L20:
	;
	goto L17
}
func F_GetObjectId(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	v6 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v6
	v15, v15__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v9, v6, v15, v15__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l3
	v22 = F_GetASN_Items(m, int32(15940482), v9, int32(1), v6, l0, l1, l4)
	mBase = m.M
	if v22 == v6 {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v25
	} else {
	}
	m.G0 = v9 + int32(32)
	return v22
}
func F_get_branchlength(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v169 int32
	_ = v169
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v245 int32
	_ = v245
	var v258 int32
	_ = v258
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v515 int32
	_ = v515
	var v531 int32
	_ = v531
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v563 int32
	_ = v563
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v670 int32
	_ = v670
	var v681 int32
	_ = v681
	var v695 int32
	_ = v695
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v751 int32
	_ = v751
	var v759 int32
	_ = v759
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v803 int32
	_ = v803
	var v829 int32
	_ = v829
	var v854 int32
	_ = v854
	var v860 int32
	_ = v860
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v898 int32
	_ = v898
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v927 int32
	_ = v927
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v1005 int32
	_ = v1005
	var v1016 int32
	_ = v1016
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1026 int32
	_ = v1026
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1048 int32
	_ = v1048
	var v1050 int32
	_ = v1050
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1069 int32
	_ = v1069
	var v1077 int32
	_ = v1077
	var v1079 int32
	_ = v1079
	var v1090 int32
	_ = v1090
	var v1091 int32
	_ = v1091
	var v1094 int32
	_ = v1094
	var v1098 int32
	_ = v1098
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1176 int32
	_ = v1176
	var v1187 int32
	_ = v1187
	var v1191 int32
	_ = v1191
	var v1193 int32
	_ = v1193
	var v1196 int32
	_ = v1196
	var v1199 int32
	_ = v1199
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1212 int32
	_ = v1212
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1225 int32
	_ = v1225
	var v1238 int32
	_ = v1238
	var v1240 int32
	_ = v1240
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1244 int32
	_ = v1244
	var v1254 int32
	_ = v1254
	var v1280 int32
	_ = v1280
	var v1287 int32
	_ = v1287
	var v1293 int32
	_ = v1293
	var v1295 int32
	_ = v1295
	var v1298 int32
	_ = v1298
	var v1299 int32
	_ = v1299
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1311 int32
	_ = v1311
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1322 int32
	_ = v1322
	var v1333 int32
	_ = v1333
	var v1341 int32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1343 int32
	_ = v1343
	var v1351 int32
	_ = v1351
	var v1365 int32
	_ = v1365
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1373 int32
	_ = v1373
	var v1375 int32
	_ = v1375
	var v1380 int32
	_ = v1380
	var v1407 int32
	_ = v1407
	var v1410 int32
	_ = v1410
	var v1420 int32
	_ = v1420
	var v1422 int32
	_ = v1422
	var v1428 int32
	_ = v1428
	var v1430 int32
	_ = v1430
	var v1441 int32
	_ = v1441
	var v1449 int32
	_ = v1449
	var v1451 int32
	_ = v1451
	var v1462 int32
	_ = v1462
	var v1463 int32
	_ = v1463
	var v1466 int32
	_ = v1466
	var v1470 int32
	_ = v1470
	var v1474 int32
	_ = v1474
	var v1475 int32
	_ = v1475
	var v1548 int32
	_ = v1548
	var v1559 int32
	_ = v1559
	var v1585 int32
	_ = v1585
	var v1647 int32
	_ = v1647
	v7 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(32)
	m.G0 = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v28 + int32(1)
	if v28 <= int32(2000) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v24 + int32(32)
	return v1647
L2:
	;
	v1647 = int32(-1)
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(125)
	goto L2
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v1585
	v1647 = v50
	goto L1
L5:
	;
	v42 = v26
	v49 = v7
	v50 = v7
	v51 = v7
	v52 = v7
	goto L9
L6:
	;
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(135)
	goto L2
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(190)
	goto L2
L9:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	if int32(0) <= v57 {
		goto L16
	} else {
		goto L17
	}
L10:
	;
	v1410 = int32(0)
	goto L418
L11:
	;
	goto L10
L12:
	;
	v1407 = v1365 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v1407
	v42 = v1407
	v49 = v1369
	v50 = v1380
	v51 = v1370
	v52 = v1370 + v1375
	goto L9
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(187)
	goto L2
L14:
	;
	v1380 = v1369 + v1373
	if v1380 < int32(65536) {
		goto L12
	} else {
		goto L415
	}
L15:
	;
	if v50^int32(2147483647) < v1342 {
		goto L13
	} else {
		goto L414
	}
L16:
	;
	v60 = int32(1)
	v1341 = v42
	v1342 = v60
	v1343 = v60
	v1351 = v52
	goto L15
L17:
	;
	goto L18
L18:
	;
	v63 = int32(1)
	v64 = int32(0)
	switch int32(base.Ui32(v57+int32(2147418112)) >> (uint(int32(16)) % 32)) {
	case 0, 28:
		v1585 = v42
		goto L4
	case 1, 14, 29, 37:
		goto L26
	case 2:
		goto L33
	case 3:
		goto L35
	case 4:
		goto L20
	case 5:
		goto L40
	case 6:
		goto L39
	case 7:
		goto L27
	case 8, 25, 47, 49, 51, 53:
		v1365 = v42
		v1369 = v64
		v1370 = v64
		v1373 = v50
		v1375 = v52
		goto L14
	case 9, 13:
		goto L41
	default:
		goto L3
	case 11, 26:
		v1341 = v42
		v1342 = v63
		v1343 = v63
		v1351 = v52
		goto L15
	case 15:
		goto L29
	case 16, 17, 18, 19:
		v1193 = int32(12)
		goto L25
	case 20:
		goto L28
	case 22, 38, 39, 42:
		goto L37
	case 27:
		goto L38
	case 30:
		goto L42
	case 35:
		goto L32
	case 36:
		goto L34
	case 40, 41, 43:
		goto L36
	case 44, 48, 50, 52, 54:
		goto L43
	case 45, 46:
		goto L11
	case 61, 62, 63:
		v1299 = v42
		v1301 = v63
		v1302 = v64
		goto L21
	case 64, 65, 66:
		goto L22
	}
L19:
	;
	v1341 = v1333
	v1342 = int32(1)
	v1343 = v63
	v1351 = v52
	goto L15
L20:
	;
	v1333 = v42 + int32(4)
	goto L19
L21:
	;
	if v49 == int32(0) {
		goto L401
	} else {
		goto L402
	}
L22:
	;
	v1293 = v42 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v1293
	v1295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	if v1295 == int32(65536) {
		goto L3
	} else {
		goto L400
	}
L23:
	;
	v1212 = F_get_branchlength(m, v24+int32(24), v24+int32(28), l2, l3, l4, l5)
	mBase = m.M
	if int32(0) <= v1212 {
		goto L385
	} else {
		goto L386
	}
L24:
	;
	v1205 = v1199
	v1206 = int32(0)
	goto L23
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v42 + v1193
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 160, 4)))
	v1199 = v1196
	goto L24
L26:
	;
	v1193 = int32(4)
	goto L25
L27:
	;
	v1019 = v42 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v1019
	v1021 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 160, 4)))
	v1023 = v57 & int32(65535)
	v1026 = v1021 + v1023<<(uint(int32(3))%32)
	if v1023 == int32(0) {
		v1199 = v1026
		goto L24
	} else {
		goto L324
	}
L28:
	;
	v1193 = int32(16)
	goto L25
L29:
	;
	goto L270
L30:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 144, 4)))
	if base.Ui32(v461) < base.Ui32(v460) {
		goto L166
	} else {
		goto L167
	}
L31:
	;
	v454 = v42 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v454
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v457 = v454
	v458 = v456
	v460 = v452
	goto L30
L32:
	;
	v452 = v57 & int32(65535)
	goto L31
L33:
	;
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 137, 1))))
	if v436&int32(2) != 0 {
		goto L3
	} else {
		goto L163
	}
L34:
	;
	v363 = v42 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v363
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4)))
	v367 = v365 + v366
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v371 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 120, 2))))
	if v371 != 0 {
		goto L145
	} else {
		goto L146
	}
L35:
	;
	v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 137, 1))))
	if v359&int32(2) != 0 {
		goto L3
	} else {
		goto L143
	}
L36:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v286 = v42 + int32(4)
	v293 = v42
	v294 = v286
	v295 = int32(2147483647)
	v297 = v64
	v299 = int32(0)
	goto L117
L37:
	;
	v264 = F_check_lookbehinds(m, v42+int32(4), v24+int32(24), l4, l5, l3)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v264
	if v264 != 0 {
		goto L2
	} else {
		goto L111
	}
L38:
	;
	v235 = v57 & int32(65535)
	switch v235 - int32(17) {
	case 0:
		v1341 = v42
		v1342 = int32(2)
		v1343 = v63
		v1351 = v52
		goto L15
	default:
		goto L101
	case 5:
		goto L2
	}
L39:
	;
	v1365 = v42 + int32(16)
	v1369 = v64
	v1370 = v64
	v1373 = v50
	v1375 = v52
	goto L14
L40:
	;
	v1365 = v42 + int32(12)
	v1369 = v64
	v1370 = v64
	v1373 = v50
	v1375 = v52
	goto L14
L41:
	;
	goto L47
L42:
	;
	v1365 = v42 + int32(8)
	v1369 = v64
	v1370 = v64
	v1373 = v50
	v1375 = v52
	goto L14
L43:
	;
	v72 = v42 + int32(4)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v1365 = v72 + v73<<(uint(int32(2))%32)
	v1369 = v64
	v1370 = v64
	v1373 = v50
	v1375 = v52
	goto L14
L44:
	;
	if v228 != 0 {
		v1341 = v228
		v1342 = v63
		v1343 = v63
		v1351 = v52
		goto L15
	} else {
		goto L100
	}
L45:
	;
	v228 = v217
	goto L44
L47:
	;
	goto L48
L48:
	;
	v149 = v42
	v150 = int32(0)
	v151 = int32(0)
	goto L74
L74:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v159 = int32(base.Ui32(v157) >> (uint(int32(16)) % 32))
	switch v159 - int32(32768) {
	case 0:
		v217 = int32(0)
		goto L45
	case 1:
		v195 = v149
		v196 = v150
		v197 = v151
		goto L77
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 23, 30, 38, 39, 40, 41, 42, 43, 44:
		goto L84
	case 3:
		goto L80
	default:
		goto L79
	case 10, 14:
		goto L83
	case 13:
		goto L78
	case 28:
		goto L81
	case 29:
		goto L85
	case 45, 49, 51, 53, 55:
		goto L82
	}
L76:
	;
	v149 = v208 + int32(4)
	v150 = v209
	v151 = v210
	goto L74
L77:
	;
	v200 = v159 & int32(32767)
	if base.Ui32(int32(72)) < base.Ui32(v200) {
		goto L97
	} else {
		goto L98
	}
L78:
	;
	v192 = v150 - int32(1)
	if v192 == int32(0) {
		v217 = v149
		goto L45
	} else {
		goto L96
	}
L79:
	;
	if int32(0) <= v157 {
		v208 = v149
		v209 = v150
		v210 = v151
		goto L76
	} else {
		goto L95
	}
L80:
	;
	if base.Ui32(int32(9)) < base.Ui32(v157&int32(65534)) {
		goto L92
	} else {
		goto L93
	}
L81:
	;
	if base.Ui32(v157+int32(2145648625)) < base.Ui32(int32(2)) {
		goto L89
	} else {
		goto L90
	}
L82:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
	v195 = v149 + v169<<(uint(int32(2))%32)
	v196 = v150
	v197 = v151
	goto L77
L83:
	;
	v195 = v149
	v196 = v150 + int32(1)
	v197 = v151
	goto L77
L84:
	;
	v195 = v149
	v196 = v150
	v197 = v151 + int32(1)
	goto L77
L85:
	;
	if v151 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v228 = v149
	goto L44
L87:
	;
	goto L88
L88:
	;
	v195 = v149
	v196 = v150
	v197 = v151 - int32(1)
	goto L77
L89:
	;
	v179 = int32(4)
	goto L91
L90:
	;
	v179 = int32(0)
	goto L91
L91:
	;
	v195 = v149 + v179
	v196 = v150
	v197 = v151
	goto L77
L92:
	;
	v187 = int32(4)
	goto L94
L93:
	;
	v187 = int32(0)
	goto L94
L94:
	;
	v195 = v149 + v187
	v196 = v150
	v197 = v151
	goto L77
L95:
	;
	v195 = v149
	v196 = v150
	v197 = v151
	goto L77
L96:
	;
	v195 = v149
	v196 = v192
	v197 = v151
	goto L77
L97:
	;
	v228 = int32(0)
	goto L44
L98:
	;
	goto L99
L99:
	;
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 16206480, 1))))
	v208 = v195 + v204<<(uint(int32(2))%32)
	v209 = v196
	v210 = v197
	goto L76
L100:
	;
	goto L8
L101:
	;
	if base.Ui32(int32(16)) < base.Ui32(v235-int32(6)) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v1365 = v42
	v1369 = int32(0)
	v1370 = v64
	v1373 = v50
	v1375 = v52
	goto L14
L103:
	;
	goto L104
L104:
	;
	if v235 != int32(14) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	if base.Ui32(v235-int32(15)) < base.Ui32(int32(2)) {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 136, 4)))
	if v245&int32(524288) == int32(0) {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(136)
	goto L2
L108:
	;
	v258 = int32(4)
	goto L110
L109:
	;
	v258 = int32(0)
	goto L110
L110:
	;
	v1333 = v42 + v258
	goto L19
L111:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 4, 4)))
	v271 = base.I32_rotl(v267+int32(2143813632), int32(16))
	if base.Ui32(int32(9)) <= base.Ui32(v271) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v1365 = v266 + int32(12)
	v1369 = v64
	v1370 = v64
	v1373 = v50
	v1375 = v52
	goto L14
L113:
	;
	if base.Ui32(v271-int32(9)) < base.Ui32(int32(3)) {
		goto L112
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v1365 = v266 + int32(4)
	v1369 = v64
	v1370 = v64
	v1373 = v50
	v1375 = v52
	goto L14
L116:
	;
	v1365 = v266
	v1369 = v64
	v1370 = v64
	v1373 = v50
	v1375 = v52
	goto L14
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v294 + int32(4)
	v315 = F_get_branchlength(m, v24+int32(24), v24+int32(28), l2, l3, l4, l5)
	mBase = m.M
	if v315 < int32(0) {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	if v337 != 0 {
		goto L139
	} else {
		goto L140
	}
L119:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v318 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L120:
	;
	goto L121
L121:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 208, 4)))
	if v331 < v315 {
		goto L126
	} else {
		goto L127
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(125)
	goto L124
L123:
	;
	goto L124
L124:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 84, 4)))
	if v323 != int32(-1) {
		goto L2
	} else {
		goto L125
	}
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 84, 4))) = v282
	goto L2
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 208, 4))) = v315
	goto L128
L127:
	;
	goto L128
L128:
	;
	if v299 < v315 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v334 = v315
	goto L131
L130:
	;
	v334 = v299
	goto L131
L131:
	;
	if v328 < v295 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v335 = v328
	goto L134
L133:
	;
	v335 = v295
	goto L134
L134:
	;
	if v315 == v328 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v337 = v297
	goto L137
L136:
	;
	v337 = int32(1)
	goto L137
L137:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4))) = v338 | v315
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	v342 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 2, 2))))
	if v342<<(uint(int32(16))%32) == int32(-2147418112) {
		v293 = v341
		v294 = v341
		v295 = v335
		v297 = v337
		v299 = v334
		goto L117
	} else {
		goto L138
	}
L138:
	;
	goto L118
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4))) = v335
	v348 = int32(0)
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 204, 4)))
	if base.Ui32(v334) <= base.Ui32(v350) {
		v1365 = v341
		v1369 = v348
		v1370 = v348
		v1373 = v50
		v1375 = v52
		goto L14
	} else {
		goto L142
	}
L140:
	;
	goto L141
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4))) = int32(65535)
	v357 = int32(0)
	v1365 = v341
	v1369 = v357
	v1370 = v357
	v1373 = v50
	v1375 = v52
	goto L14
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 84, 4))) = v282
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(200)
	goto L2
L143:
	;
	goto L34
L144:
	;
	if v417 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L145:
	;
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))))
	v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+v368-int32(1))), 0, 1))))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 128, 4)))
	v388 = v382
	goto L148
L146:
	;
	goto L147
L147:
	;
	v417 = int32(0)
	goto L144
L148:
	;
	v393 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388+int32(8))), 0, 2))))
	if v368 != v393 {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	goto L147
L150:
	;
	v404 = v388 + int32(12)
	if base.Ui32(v404) < base.Ui32(v382+v371*int32(12)) {
		v388 = v404
		goto L148
	} else {
		goto L154
	}
L151:
	;
	v397 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388+int32(10))), 0, 2))))
	if v372&int32(127)|v378<<(uint(int32(7))%32) != v397&int32(32767) {
		goto L150
	} else {
		goto L152
	}
L152:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4)))
	v402 = F__pcre2_strncmp_8(m, v367, v401, v368)
	mBase = m.M
	if v402 != 0 {
		goto L150
	} else {
		goto L153
	}
L153:
	;
	v417 = v388
	goto L144
L154:
	;
	goto L149
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 84, 4))) = v365
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(115)
	goto L2
L156:
	;
	goto L157
L157:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 4, 4)))
	if v57&int32(-65536) == int32(-2145058816) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v457 = v363
	v458 = v365
	v460 = v423
	goto L30
L159:
	;
	goto L160
L160:
	;
	v428 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 10, 2))))
	if v428 < int32(0) {
		goto L3
	} else {
		goto L161
	}
L161:
	;
	v431 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 142, 1))))
	if v431&int32(32) == int32(0) {
		v457 = v363
		v458 = v365
		v460 = v423
		goto L30
	} else {
		goto L162
	}
L162:
	;
	goto L3
L163:
	;
	v439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 142, 1))))
	if v439&int32(32) != 0 {
		goto L3
	} else {
		goto L164
	}
L164:
	;
	v443 = v57 & int32(65535)
	if base.Ui32(int32(9)) < base.Ui32(v443) {
		v452 = v443
		goto L31
	} else {
		goto L165
	}
L165:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+int32(44)+v443<<(uint(int32(2))%32))), 0, 4)))
	v457 = v42
	v458 = v449
	v460 = v443
	goto L30
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(115)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 84, 4))) = v458
	goto L2
L167:
	;
	goto L168
L168:
	;
	if v460 == int32(0) {
		goto L3
	} else {
		goto L169
	}
L169:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 152, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4)))
	if v469 == int32(-2147483648) {
		v515 = v468
		goto L170
	} else {
		goto L171
	}
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v515
	v531 = v515 + int32(4)
	goto L182
L171:
	;
	v481 = v468
	v485 = v469
	goto L172
L172:
	;
	if v485&int32(-65536) == int32(-2147155968) {
		goto L175
	} else {
		goto L176
	}
L173:
	;
	v515 = v504
	goto L170
L174:
	;
	v504 = v502 + int32(4)
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 4, 4)))
	if v505 != int32(-2147483648) {
		v481 = v504
		v485 = v505
		goto L172
	} else {
		goto L179
	}
L175:
	;
	v502 = v481 + int32(4)
	goto L174
L176:
	;
	goto L177
L177:
	;
	if v460|int32(-2146959360) == v485 {
		v515 = v481
		goto L170
	} else {
		goto L178
	}
L178:
	;
	v502 = v481
	goto L174
L179:
	;
	goto L173
L180:
	;
	if v681 == int32(0) {
		goto L8
	} else {
		goto L236
	}
L181:
	;
	v681 = v670
	goto L180
L182:
	;
	v542 = v531
	v544 = int32(0)
	goto L185
L185:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 4)))
	v552 = int32(base.Ui32(v550) >> (uint(int32(16)) % 32))
	switch v552 - int32(32768) {
	case 0:
		v670 = int32(0)
		goto L181
	case 1:
		goto L190
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 23, 30, 38, 39, 40, 41, 42, 43, 44:
		goto L191
	case 3:
		goto L194
	default:
		goto L195
	case 10, 13, 14:
		v584 = v542
		v585 = v544
		goto L188
	case 28:
		goto L193
	case 29:
		goto L189
	case 45, 49, 51, 53, 55:
		goto L192
	}
L187:
	;
	v542 = v596 + int32(4)
	v544 = v597
	goto L185
L188:
	;
	v588 = v552 & int32(32767)
	if base.Ui32(int32(72)) < base.Ui32(v588) {
		goto L207
	} else {
		goto L208
	}
L189:
	;
	if v544 == int32(0) {
		goto L204
	} else {
		goto L205
	}
L190:
	;
	if int32(2)|v544 != 0 {
		v584 = v542
		v585 = v544
		goto L188
	} else {
		goto L203
	}
L191:
	;
	v584 = v542
	v585 = v544 + int32(1)
	goto L188
L192:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 4, 4)))
	v584 = v542 + v573<<(uint(int32(2))%32)
	v585 = v544
	goto L188
L193:
	;
	if base.Ui32(v550+int32(2145648625)) < base.Ui32(int32(2)) {
		goto L200
	} else {
		goto L201
	}
L194:
	;
	if base.Ui32(int32(9)) < base.Ui32(v550&int32(65534)) {
		goto L197
	} else {
		goto L198
	}
L195:
	;
	if v550 < int32(0) {
		v584 = v542
		v585 = v544
		goto L188
	} else {
		goto L196
	}
L196:
	;
	v596 = v542
	v597 = v544
	goto L187
L197:
	;
	v563 = int32(4)
	goto L199
L198:
	;
	v563 = int32(0)
	goto L199
L199:
	;
	v584 = v542 + v563
	v585 = v544
	goto L188
L200:
	;
	v571 = int32(4)
	goto L202
L201:
	;
	v571 = int32(0)
	goto L202
L202:
	;
	v584 = v542 + v571
	v585 = v544
	goto L188
L203:
	;
	v670 = v542
	goto L181
L204:
	;
	v681 = v542
	goto L180
L205:
	;
	goto L206
L206:
	;
	v584 = v542
	v585 = v544 - int32(1)
	goto L188
L207:
	;
	v681 = int32(0)
	goto L180
L208:
	;
	goto L209
L209:
	;
	v592 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 16206480, 1))))
	v596 = v584 + v592<<(uint(int32(2))%32)
	v597 = v585
	goto L187
L236:
	;
	if base.B2i32(base.Ui32(v457) < base.Ui32(v681))&base.B2i32(base.Ui32(v515) < base.Ui32(v457)) != 0 {
		goto L3
	} else {
		goto L237
	}
L237:
	;
	if l4 != 0 {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	v695 = l4
	goto L241
L239:
	;
	goto L240
L240:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4))) = v515
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v531
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 160, 4)))
	v738 = v735 + v460<<(uint(int32(3))%32)
	if v460 <= int32(0) {
		goto L247
	} else {
		goto L248
	}
L241:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 4, 4)))
	if v708 == v515 {
		goto L3
	} else {
		goto L243
	}
L242:
	;
	goto L240
L243:
	;
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 0, 4)))
	if v710 != 0 {
		v695 = v710
		goto L241
	} else {
		goto L244
	}
L244:
	;
	goto L242
L245:
	;
	if v460 <= int32(0) {
		v1341 = v457
		v1342 = v789
		v1343 = v787
		v1351 = v52
		goto L15
	} else {
		goto L267
	}
L246:
	;
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v854 == int32(0) {
		goto L3
	} else {
		goto L266
	}
L247:
	;
	v759 = F_get_branchlength(m, v24+int32(12), v24+int32(28), l2, l3, v24+int32(16), l5)
	mBase = m.M
	if int32(0) <= v759 {
		goto L252
	} else {
		goto L253
	}
L248:
	;
	v741 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 142, 1))))
	if v741&int32(32) != 0 {
		goto L247
	} else {
		goto L249
	}
L249:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 4)))
	if v744&int32(1073741824) != 0 {
		goto L246
	} else {
		goto L250
	}
L250:
	;
	if int32(0) <= v744 {
		goto L247
	} else {
		goto L251
	}
L251:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 4, 4)))
	v1341 = v457
	v1342 = v744 & int32(65535)
	v1343 = v751
	v1351 = v52
	goto L15
L252:
	;
	v771 = int32(-1)
	v772 = int32(2147483647)
	v775 = v759
	goto L255
L253:
	;
	goto L254
L254:
	;
	if v460 <= int32(0) {
		goto L246
	} else {
		goto L265
	}
L255:
	;
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4)))
	if v785 < v772 {
		goto L257
	} else {
		goto L258
	}
L256:
	;
	goto L254
L257:
	;
	v787 = v785
	goto L259
L258:
	;
	v787 = v772
	goto L259
L259:
	;
	if v771 < v775 {
		goto L260
	} else {
		goto L261
	}
L260:
	;
	v789 = v775
	goto L262
L261:
	;
	v789 = v771
	goto L262
L262:
	;
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 0, 4)))
	if v791 == int32(-2145583104) {
		goto L245
	} else {
		goto L263
	}
L263:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = v790 + int32(4)
	v803 = F_get_branchlength(m, v24+int32(12), v24+int32(28), l2, l3, v24+int32(16), l5)
	mBase = m.M
	if int32(0) <= v803 {
		v771 = v789
		v772 = v787
		v775 = v803
		goto L255
	} else {
		goto L264
	}
L264:
	;
	goto L256
L265:
	;
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 4))) = v829 | int32(1073741824)
	goto L246
L266:
	;
	goto L2
L267:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 4, 4))) = v787
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 4))) = v789 | v860 | int32(-2147483648)
	v1341 = v457
	v1342 = v789
	v1343 = v787
	v1351 = v52
	goto L15
L268:
	;
	v1365 = v1016
	v1369 = v64
	v1370 = v64
	v1373 = v50
	v1375 = v52
	goto L14
L269:
	;
	v1016 = v1005
	goto L268
L270:
	;
	v877 = v42 + int32(4)
	v879 = int32(0)
	goto L273
L273:
	;
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 0, 4)))
	v887 = int32(base.Ui32(v885) >> (uint(int32(16)) % 32))
	switch v887 - int32(32768) {
	case 0:
		v1005 = int32(0)
		goto L269
	case 1:
		goto L278
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 23, 30, 38, 39, 40, 41, 42, 43, 44:
		goto L279
	case 3:
		goto L282
	default:
		goto L283
	case 10, 13, 14:
		v919 = v877
		v920 = v879
		goto L276
	case 28:
		goto L281
	case 29:
		goto L277
	case 45, 49, 51, 53, 55:
		goto L280
	}
L275:
	;
	v877 = v931 + int32(4)
	v879 = v932
	goto L273
L276:
	;
	v923 = v887 & int32(32767)
	if base.Ui32(int32(72)) < base.Ui32(v923) {
		goto L295
	} else {
		goto L296
	}
L277:
	;
	if v879 == int32(0) {
		goto L292
	} else {
		goto L293
	}
L278:
	;
	if int32(2)|v879 != 0 {
		v919 = v877
		v920 = v879
		goto L276
	} else {
		goto L291
	}
L279:
	;
	v919 = v877
	v920 = v879 + int32(1)
	goto L276
L280:
	;
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 4, 4)))
	v919 = v877 + v908<<(uint(int32(2))%32)
	v920 = v879
	goto L276
L281:
	;
	if base.Ui32(v885+int32(2145648625)) < base.Ui32(int32(2)) {
		goto L288
	} else {
		goto L289
	}
L282:
	;
	if base.Ui32(int32(9)) < base.Ui32(v885&int32(65534)) {
		goto L285
	} else {
		goto L286
	}
L283:
	;
	if v885 < int32(0) {
		v919 = v877
		v920 = v879
		goto L276
	} else {
		goto L284
	}
L284:
	;
	v931 = v877
	v932 = v879
	goto L275
L285:
	;
	v898 = int32(4)
	goto L287
L286:
	;
	v898 = int32(0)
	goto L287
L287:
	;
	v919 = v877 + v898
	v920 = v879
	goto L276
L288:
	;
	v906 = int32(4)
	goto L290
L289:
	;
	v906 = int32(0)
	goto L290
L290:
	;
	v919 = v877 + v906
	v920 = v879
	goto L276
L291:
	;
	v1005 = v877
	goto L269
L292:
	;
	v1016 = v877
	goto L268
L293:
	;
	goto L294
L294:
	;
	v919 = v877
	v920 = v879 - int32(1)
	goto L276
L295:
	;
	v1016 = int32(0)
	goto L268
L296:
	;
	goto L297
L297:
	;
	v927 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v923)), 16206480, 1))))
	v931 = v919 + v927<<(uint(int32(2))%32)
	v932 = v920
	goto L275
L324:
	;
	v1029 = int32(1)
	v1030 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 142, 1))))
	if v1030&int32(32) != 0 {
		v1205 = v1026
		v1206 = v1029
		goto L23
	} else {
		goto L325
	}
L325:
	;
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1026)), 0, 4)))
	if v1033&int32(1073741824) != 0 {
		goto L2
	} else {
		goto L326
	}
L326:
	;
	if int32(0) <= v1033 {
		v1205 = v1026
		v1206 = v1029
		goto L23
	} else {
		goto L327
	}
L327:
	;
	goto L330
L328:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v1187
	v1191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1026)), 4, 4)))
	v1341 = v1187
	v1342 = v1033 & int32(65535)
	v1343 = v1191
	v1351 = v52
	goto L15
L329:
	;
	v1187 = v1176
	goto L328
L330:
	;
	v1048 = v1019
	v1050 = int32(0)
	goto L333
L333:
	;
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1048)), 0, 4)))
	v1058 = int32(base.Ui32(v1056) >> (uint(int32(16)) % 32))
	switch v1058 - int32(32768) {
	case 0:
		v1176 = int32(0)
		goto L329
	case 1:
		goto L338
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 23, 30, 38, 39, 40, 41, 42, 43, 44:
		goto L339
	case 3:
		goto L342
	default:
		goto L343
	case 10, 13, 14:
		v1090 = v1048
		v1091 = v1050
		goto L336
	case 28:
		goto L341
	case 29:
		goto L337
	case 45, 49, 51, 53, 55:
		goto L340
	}
L335:
	;
	v1048 = v1102 + int32(4)
	v1050 = v1103
	goto L333
L336:
	;
	v1094 = v1058 & int32(32767)
	if base.Ui32(int32(72)) < base.Ui32(v1094) {
		goto L355
	} else {
		goto L356
	}
L337:
	;
	if v1050 == int32(0) {
		goto L352
	} else {
		goto L353
	}
L338:
	;
	if int32(2)|v1050 != 0 {
		v1090 = v1048
		v1091 = v1050
		goto L336
	} else {
		goto L351
	}
L339:
	;
	v1090 = v1048
	v1091 = v1050 + int32(1)
	goto L336
L340:
	;
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1048)), 4, 4)))
	v1090 = v1048 + v1079<<(uint(int32(2))%32)
	v1091 = v1050
	goto L336
L341:
	;
	if base.Ui32(v1056+int32(2145648625)) < base.Ui32(int32(2)) {
		goto L348
	} else {
		goto L349
	}
L342:
	;
	if base.Ui32(int32(9)) < base.Ui32(v1056&int32(65534)) {
		goto L345
	} else {
		goto L346
	}
L343:
	;
	if v1056 < int32(0) {
		v1090 = v1048
		v1091 = v1050
		goto L336
	} else {
		goto L344
	}
L344:
	;
	v1102 = v1048
	v1103 = v1050
	goto L335
L345:
	;
	v1069 = int32(4)
	goto L347
L346:
	;
	v1069 = int32(0)
	goto L347
L347:
	;
	v1090 = v1048 + v1069
	v1091 = v1050
	goto L336
L348:
	;
	v1077 = int32(4)
	goto L350
L349:
	;
	v1077 = int32(0)
	goto L350
L350:
	;
	v1090 = v1048 + v1077
	v1091 = v1050
	goto L336
L351:
	;
	v1176 = v1048
	goto L329
L352:
	;
	v1187 = v1048
	goto L328
L353:
	;
	goto L354
L354:
	;
	v1090 = v1048
	v1091 = v1050 - int32(1)
	goto L336
L355:
	;
	v1187 = int32(0)
	goto L328
L356:
	;
	goto L357
L357:
	;
	v1098 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 16206480, 1))))
	v1102 = v1090 + v1098<<(uint(int32(2))%32)
	v1103 = v1091
	goto L335
L384:
	;
	if v1206 == int32(0) {
		v1341 = v1243
		v1342 = v1242
		v1343 = v1240
		v1351 = v52
		goto L15
	} else {
		goto L399
	}
L385:
	;
	v1223 = v1212
	v1224 = int32(-1)
	v1225 = int32(2147483647)
	goto L388
L386:
	;
	goto L387
L387:
	;
	if v1206 == int32(0) {
		goto L2
	} else {
		goto L398
	}
L388:
	;
	v1238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4)))
	if v1238 < v1225 {
		goto L390
	} else {
		goto L391
	}
L389:
	;
	goto L387
L390:
	;
	v1240 = v1238
	goto L392
L391:
	;
	v1240 = v1225
	goto L392
L392:
	;
	if v1224 < v1223 {
		goto L393
	} else {
		goto L394
	}
L393:
	;
	v1242 = v1223
	goto L395
L394:
	;
	v1242 = v1224
	goto L395
L395:
	;
	v1243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4)))
	v1244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1243)), 0, 4)))
	if v1244 == int32(-2145583104) {
		goto L384
	} else {
		goto L396
	}
L396:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v1243 + int32(4)
	v1254 = F_get_branchlength(m, v24+int32(24), v24+int32(28), l2, l3, l4, l5)
	mBase = m.M
	if int32(0) <= v1254 {
		v1223 = v1254
		v1224 = v1242
		v1225 = v1240
		goto L388
	} else {
		goto L397
	}
L397:
	;
	goto L389
L398:
	;
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1205)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1205)), 0, 4))) = v1280 | int32(1073741824)
	goto L2
L399:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1205)), 4, 4))) = v1240
	v1287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1205)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1205)), 0, 4))) = v1242 | v1287 | int32(-2147483648)
	v1341 = v1243
	v1342 = v1242
	v1343 = v1240
	v1351 = v52
	goto L15
L400:
	;
	v1298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	v1299 = v1293
	v1301 = v1295
	v1302 = v1298
	goto L21
L401:
	;
	if v1302 != 0 {
		goto L405
	} else {
		goto L406
	}
L402:
	;
	if v1301 == int32(0) {
		goto L401
	} else {
		goto L403
	}
L403:
	;
	v1311 = base.I32_div_u_s(v50^int32(2147483647), v49)
	if base.Ui32(v1301-int32(1)) <= base.Ui32(v1311) {
		goto L401
	} else {
		goto L404
	}
L404:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(187)
	goto L2
L405:
	;
	v1316 = int32(0)
	goto L407
L406:
	;
	v1316 = v51
	goto L407
L407:
	;
	v1317 = v52 - v1316
	if v1302 != 0 {
		goto L408
	} else {
		goto L409
	}
L408:
	;
	v1322 = (v1302 - int32(1)) * v51
	goto L410
L409:
	;
	v1322 = int32(0)
	goto L410
L410:
	;
	if v1301 == int32(0) {
		goto L411
	} else {
		goto L412
	}
L411:
	;
	v1365 = v1299
	v1369 = v64
	v1370 = v1322
	v1373 = v50 - v49
	v1375 = v1317
	goto L14
L412:
	;
	goto L413
L413:
	;
	v1341 = v1299
	v1342 = (v1301 - int32(1)) * v49
	v1343 = v1322
	v1351 = v1317
	goto L15
L414:
	;
	v1365 = v1341
	v1369 = v1342
	v1370 = v1343
	v1373 = v50
	v1375 = v1351
	goto L14
L415:
	;
	goto L13
L416:
	;
	if v1559 != 0 {
		v1585 = v1559
		goto L4
	} else {
		goto L472
	}
L417:
	;
	v1559 = v1548
	goto L416
L418:
	;
	v1420 = v42
	v1422 = v1410
	goto L421
L421:
	;
	v1428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 0, 4)))
	v1430 = int32(base.Ui32(v1428) >> (uint(int32(16)) % 32))
	switch v1430 - int32(32768) {
	case 0:
		v1548 = int32(0)
		goto L417
	case 1:
		goto L426
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 23, 30, 38, 39, 40, 41, 42, 43, 44:
		goto L427
	case 3:
		goto L430
	default:
		goto L431
	case 10, 13, 14:
		v1462 = v1420
		v1463 = v1422
		goto L424
	case 28:
		goto L429
	case 29:
		goto L425
	case 45, 49, 51, 53, 55:
		goto L428
	}
L423:
	;
	v1420 = v1474 + int32(4)
	v1422 = v1475
	goto L421
L424:
	;
	v1466 = v1430 & int32(32767)
	if base.Ui32(int32(72)) < base.Ui32(v1466) {
		goto L443
	} else {
		goto L444
	}
L425:
	;
	if v1422 == int32(0) {
		goto L440
	} else {
		goto L441
	}
L426:
	;
	if v1410|v1422 != 0 {
		v1462 = v1420
		v1463 = v1422
		goto L424
	} else {
		goto L439
	}
L427:
	;
	v1462 = v1420
	v1463 = v1422 + int32(1)
	goto L424
L428:
	;
	v1451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 4, 4)))
	v1462 = v1420 + v1451<<(uint(int32(2))%32)
	v1463 = v1422
	goto L424
L429:
	;
	if base.Ui32(v1428+int32(2145648625)) < base.Ui32(int32(2)) {
		goto L436
	} else {
		goto L437
	}
L430:
	;
	if base.Ui32(int32(9)) < base.Ui32(v1428&int32(65534)) {
		goto L433
	} else {
		goto L434
	}
L431:
	;
	if v1428 < int32(0) {
		v1462 = v1420
		v1463 = v1422
		goto L424
	} else {
		goto L432
	}
L432:
	;
	v1474 = v1420
	v1475 = v1422
	goto L423
L433:
	;
	v1441 = int32(4)
	goto L435
L434:
	;
	v1441 = int32(0)
	goto L435
L435:
	;
	v1462 = v1420 + v1441
	v1463 = v1422
	goto L424
L436:
	;
	v1449 = int32(4)
	goto L438
L437:
	;
	v1449 = int32(0)
	goto L438
L438:
	;
	v1462 = v1420 + v1449
	v1463 = v1422
	goto L424
L439:
	;
	v1548 = v1420
	goto L417
L440:
	;
	v1559 = v1420
	goto L416
L441:
	;
	goto L442
L442:
	;
	v1462 = v1420
	v1463 = v1422 - int32(1)
	goto L424
L443:
	;
	v1559 = int32(0)
	goto L416
L444:
	;
	goto L445
L445:
	;
	v1470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466)), 16206480, 1))))
	v1474 = v1462 + v1470<<(uint(int32(2))%32)
	v1475 = v1463
	goto L423
L472:
	;
	goto L8
}
func F_get_charset_by_name(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	v3 = int32(0)
	v4 = m.G0
	v6 = v4 - int32(160)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 148, 4))) = int32(663)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 144, 4))) = int32(664)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 140, 4))) = int32(665)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 136, 4))) = int32(666)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 156, 4))) = int32(667)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 1))) = uint8(v3)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521856, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 152, 4))) = v21
	v25 = F_my_collation_get_by_name(m, v6+int32(8), l0, l1)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		return int32(0)
	} else {
		m.G0 = v6 + int32(160)
		return v25
	}
}
func F_get_internal_charset(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v419 int64
	_ = v419
	var v426 int32
	_ = v426
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(688)
	m.G0 = v12
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1<<(uint(int32(2))%32))), 18919296, 4)))
	if v16 == v4 {
		v437 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v12 + int32(688)
	return v437
L2:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 13, 1))))
	if v19&int32(1) != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v23 = l1 << (uint(int32(3)) % 32)
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 18935808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 18935808, 8))) = v24 + int64(1)
	v437 = v16
	goto L1
L4:
	;
	goto L5
L5:
	;
	v29 = F___pthread_mutex_lock(m, int32(18968772))
	mBase = m.M
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	if v30&int32(9) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v36 = v12 + int32(176)
	v39 = m.G0
	v41 = v39 - int32(48)
	m.G0 = v41
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919280, 0, 4)))
	if v44 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v143 = v30
	goto L8
L8:
	;
	if v143&int32(512) != 0 {
		goto L31
	} else {
		goto L32
	}
L9:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(8574976)
	v91 = m.G0
	v93 = v91 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4))) = v12
	if v84 != 0 {
		goto L20
	} else {
		goto L21
	}
L10:
	;
	v80 = F_convert_dirname(m, v36, v36)
	mBase = m.M
	m.G0 = v41 + int32(48)
	goto L9
L11:
	;
	v46 = F_strmake(m, v36, v44, int32(511))
	mBase = m.M
	goto L10
L12:
	;
	goto L13
L13:
	;
	v48 = F_test_if_hard_path(m, int32(8630498))
	mBase = m.M
	if v48 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(16))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4))) = int32(8826264)
	v72 = int32(8827215)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = v72
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = int32(8630498)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v72
	v79 = F_strxmov(m, v36, int32(8573876), v41)
	mBase = m.M
	goto L10
L15:
	;
	v53 = F_is_prefix(m, int32(8630498), int32(8573876))
	mBase = m.M
	if v53 == int32(0) {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 40, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 36, 4))) = int32(8826264)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4))) = int32(8827215)
	v65 = F_strxmov(m, v36, int32(8630498), v41+int32(32))
	mBase = m.M
	goto L10
L18:
	;
	goto L17
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 156, 4))) = int32(663)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 152, 4))) = int32(664)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4))) = int32(665)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = int32(666)
	v126 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 1))) = uint8(v126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 164, 4))) = int32(667)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521856, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 160, 4))) = v131
	F_my_read_charset_file(m, v12+int32(16), v12+int32(176), l2)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L29
	} else {
		goto L30
	}
L20:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4)))
	v96 = v80
	v97 = v84
	v98 = v95
	goto L23
L21:
	;
	v111 = v80
	goto L22
L22:
	;
	v116 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 1))) = uint8(v116)
	goto L19
L23:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v101)
	if v101 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v111 = v96
	goto L22
L25:
	;
	v103 = int32(1)
	v96 = v96 + v103
	v97 = v97 + v103
	goto L23
L26:
	;
	goto L27
L27:
	;
	v108 = v98 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 12, 4))) = v108
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	if v110 != 0 {
		v97 = v110
		v98 = v108
		goto L23
	} else {
		goto L28
	}
L28:
	;
	goto L24
L29:
	;
	return int32(0)
L30:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v143 = v141
	goto L8
L31:
	;
	if v143&int32(256) == int32(0) {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	v426 = int32(0)
	goto L33
L33:
	;
	v433 = F___pthread_mutex_unlock(m, int32(18968772))
	mBase = m.M
	v437 = v426
	goto L1
L34:
	;
	v418 = l1 << (uint(int32(3)) % 32)
	v419 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 18935808, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 18935808, 8))) = v419 + int64(1)
	v426 = v416
	goto L33
L35:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	if v151 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	goto L37
L37:
	;
	v416 = v16
	goto L34
L38:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	if v267 != 0 {
		goto L75
	} else {
		goto L76
	}
L39:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v166 = int32(-4)
	goto L44
L40:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	if v154 == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4)))
	if v157 == int32(0) {
		goto L39
	} else {
		goto L42
	}
L42:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
	if v160 != 0 {
		goto L38
	} else {
		goto L43
	}
L43:
	;
	goto L39
L44:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(18919300))), 0, 4)))
	if v174 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+int32(18919300))), 0, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	if v223 == int32(0) {
		goto L38
	} else {
		goto L59
	}
L46:
	;
	goto L45
L47:
	;
	v217 = v166 + int32(4)
	if base.Ui32(v217) < base.Ui32(int32(16380)) {
		v166 = v217
		goto L44
	} else {
		goto L58
	}
L48:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 16, 4)))
	if v177 == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 12, 1))))
	if v180&int32(32) == int32(0) {
		goto L47
	} else {
		goto L50
	}
L50:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v191 = v177
	v192 = v161
	goto L53
L51:
	;
	if v212 == int32(0) {
		goto L46
	} else {
		goto L57
	}
L52:
	;
	v212 = v199 - v202
	goto L51
L53:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+v197)), 0, 1))))
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 1))))
	v202 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+v200)), 0, 1))))
	if v199 != v202 {
		goto L52
	} else {
		goto L55
	}
L54:
	;
	v212 = int32(0)
	goto L51
L55:
	;
	v204 = int32(1)
	if v197 != 0 {
		v191 = v191 + v204
		v192 = v192 + v204
		goto L53
	} else {
		goto L56
	}
L56:
	;
	goto L54
L57:
	;
	goto L47
L58:
	;
	goto L38
L59:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v223 == v226 {
		goto L38
	} else {
		goto L60
	}
L60:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223<<(uint(int32(2))%32))), 18919296, 4)))
	if v230 == int32(0) {
		goto L38
	} else {
		goto L61
	}
L61:
	;
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 13, 1))))
	if v233&int32(2) == int32(0) {
		goto L38
	} else {
		goto L62
	}
L62:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	if v238 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = v241
	goto L65
L64:
	;
	goto L65
L65:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4)))
	if v243 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = v246
	goto L68
L67:
	;
	goto L68
L68:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	if v248 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v251
	goto L71
L70:
	;
	goto L71
L71:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
	if v253 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4))) = v256
	goto L74
L73:
	;
	goto L74
L74:
	;
	goto L38
L75:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 104, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4)))
	if v377 == int32(0) {
		goto L111
	} else {
		goto L112
	}
L76:
	;
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 1))))
	if v268&int32(16) != 0 {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	if v271 == int32(0) {
		goto L75
	} else {
		goto L78
	}
L78:
	;
	v274 = int32(8917944)
	goto L81
L79:
	;
	if v315-v317 != 0 {
		goto L75
	} else {
		goto L94
	}
L81:
	;
	goto L82
L82:
	;
	v281 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))))
	if v281 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))))
	goto L79
L84:
	;
	v313 = v274
	v315 = int32(0)
	goto L83
L85:
	;
	goto L86
L86:
	;
	v289 = v271 + int32(1)
	v290 = v274
	v291 = int32(7)
	v292 = v281
	goto L88
L87:
	;
	v313 = v309
	v315 = v311
	goto L83
L88:
	;
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 1))))
	if v292 != v294 {
		v309 = v290
		v311 = v292
		goto L87
	} else {
		goto L90
	}
L89:
	;
	v309 = v303
	v311 = int32(0)
	goto L87
L90:
	;
	if v294 == int32(0) {
		v309 = v290
		v311 = v292
		goto L87
	} else {
		goto L91
	}
L91:
	;
	if v291 == int32(0) {
		v309 = v290
		v311 = v292
		goto L87
	} else {
		goto L92
	}
L92:
	;
	v300 = int32(1)
	v303 = v290 + v300
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
	if v304 != 0 {
		v289 = v289 + v300
		v290 = v303
		v291 = v291 - v300
		v292 = v304
		goto L88
	} else {
		goto L93
	}
L93:
	;
	goto L89
L94:
	;
	v326 = v271 + int32(8)
	v327 = int32(93)
	v328 = F___strchrnul(m, v326, v327)
	mBase = m.M
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))))
	if v330 == v327 {
		goto L96
	} else {
		goto L97
	}
L95:
	;
	if v334 == int32(0) {
		goto L75
	} else {
		goto L99
	}
L96:
	;
	v334 = v328
	goto L98
L97:
	;
	v334 = int32(0)
	goto L98
L98:
	;
	goto L95
L99:
	;
	if base.Ui32(v271+int32(72)) <= base.Ui32(v334) {
		goto L75
	} else {
		goto L100
	}
L100:
	;
	v340 = v334 - v326
	if v340 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	base.MemoryCopy(m, v12+int32(16), v326, v340)
	goto L103
L102:
	;
	goto L103
L103:
	;
	v345 = v12 + int32(16)
	v347 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345+v340)), 0, 1))) = uint8(v347)
	v351 = F_get_collation_number(m, v345, l2)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L29
	} else {
		goto L104
	}
L104:
	;
	if v351 == int32(0) {
		goto L75
	} else {
		goto L105
	}
L105:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v351 == v355 {
		goto L75
	} else {
		goto L106
	}
L106:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351<<(uint(int32(2))%32))), 18919296, 4)))
	if v359 == int32(0) {
		goto L75
	} else {
		goto L107
	}
L107:
	;
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 13, 1))))
	if v362&int32(2) == int32(0) {
		goto L75
	} else {
		goto L108
	}
L108:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	if v367 != 0 {
		goto L75
	} else {
		goto L109
	}
L109:
	;
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 1))))
	if v368&int32(16) != 0 {
		goto L75
	} else {
		goto L110
	}
L110:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))) = v371
	goto L75
L111:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 4)))
	if v386 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L112:
	;
	v380 = m.T0[v377].(func(*base.Module, int32, int32) int32)(m, v16, l0)
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L29
	} else {
		goto L113
	}
L113:
	;
	if v380 == int32(0) {
		goto L111
	} else {
		goto L114
	}
L114:
	;
	v416 = int32(0)
	goto L34
L115:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v394 | int32(256)
	goto L37
L116:
	;
	v389 = m.T0[v386].(func(*base.Module, int32, int32) int32)(m, v16, l0)
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L29
	} else {
		goto L117
	}
L117:
	;
	if v389 == int32(0) {
		goto L115
	} else {
		goto L118
	}
L118:
	;
	v416 = int32(0)
	goto L34
}
func F_get_rowpos_in_head_or_tail_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v133 int32
	_ = v133
	v5 = l4
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1464, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))))
	if v18 == int32(0) {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2128, 4)))
		v23 = v21 + int32(12)
		if v23 != 0 {
			base.MemoryFill(m, l2, int32(0), v23)
		} else {
		}
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2128, 4)))
		v29 = v27 + int32(12)
		v30 = v17 - v29
		if v30 != 0 {
			base.MemoryFill(m, v29+l2, int32(0), v30)
		} else {
		}
		v34 = int32(65280)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))) = uint16(v34)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 1))) = uint8(v5)
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2128, 4)))
		v82 = l2
		v84 = v17 - v37 - int32(16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4))) = v84
		v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 1))))
		if base.Ui32(v86) <= base.Ui32(l5) {
			v92 = F_extend_directory(m, l0, v82, v17, v86, l5, l6+int32(20), base.B2i32(v5 == int32(1)))
			mBase = m.M
			if v92 != 0 {
				F__ma_set_fatal_error(m, l0, int32(127))
				mBase = m.M
				v123 = m.ExcPending
				if v123 != 0 {
					return int32(0)
				} else {
					v133 = int32(1)
					m.G0 = v14 + int32(32)
					return v133
				}
			} else {
				v97 = int32(8)
				v98 = v82 + v17 - l5<<(uint(int32(2))%32) - v97
				v107 = F_extend_area_on_page(m, l0, v82, v98, l5, l3, l6+int32(20), v14+v97, v14+int32(12), base.B2i32(v5 == int32(1)))
				mBase = m.M
				v108 = m.ExcPending
				if v108 != 0 {
					return int32(0)
				} else {
					if v107 != 0 {
						F__ma_set_fatal_error(m, l0, int32(127))
						mBase = m.M
						v123 = m.ExcPending
						if v123 != 0 {
							return int32(0)
						} else {
							v133 = int32(1)
							m.G0 = v14 + int32(32)
							return v133
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4))) = l5
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v82
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4))) = v98
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 12, 4))) = l3
						v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v82 + v113
						v133 = int32(0)
						m.G0 = v14 + int32(32)
						return v133
					}
				}
			}
		} else {
			v97 = int32(8)
			v98 = v82 + v17 - l5<<(uint(int32(2))%32) - v97
			v107 = F_extend_area_on_page(m, l0, v82, v98, l5, l3, l6+int32(20), v14+v97, v14+int32(12), base.B2i32(v5 == int32(1)))
			mBase = m.M
			v108 = m.ExcPending
			if v108 != 0 {
				return int32(0)
			} else {
				if v107 != 0 {
					F__ma_set_fatal_error(m, l0, int32(127))
					mBase = m.M
					v123 = m.ExcPending
					if v123 != 0 {
						return int32(0)
					} else {
						v133 = int32(1)
						m.G0 = v14 + int32(32)
						return v133
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4))) = l5
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v82
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4))) = v98
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 12, 4))) = l3
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v82 + v113
					v133 = int32(0)
					m.G0 = v14 + int32(32)
					return v133
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = int32(6)
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1196, 4)))
		v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		v47 = int32(0)
		v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1484, 4)))
		v53 = F_pagecache_read(m, v43, l0+int32(768), v46, v47, v47, v49, int32(4), v14+int32(16))
		mBase = m.M
		v56 = m.ExcPending
		if v56 != 0 {
			return int32(0)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))) = uint8(base.B2i32(v53 != int32(0)))
			v64 = F_insert_dynamic(m, l0+int32(512), v14+int32(16))
			mBase = m.M
			v65 = m.ExcPending
			if v65 != 0 {
				return int32(0)
			} else {
				v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 1))))
				if v66 == int32(0) {
					v69 = m.G1
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(368))), 0, 4)))
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
					F__ma_set_fatal_error(m, l0, v73)
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
						return int32(0)
					} else {
						v133 = int32(1)
						m.G0 = v14 + int32(32)
						return v133
					}
				} else {
					v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 7, 1))))
					if v5 != v76&int32(7) {
						F__ma_set_fatal_error(m, l0, int32(127))
						mBase = m.M
						v123 = m.ExcPending
						if v123 != 0 {
							return int32(0)
						} else {
							v133 = int32(1)
							m.G0 = v14 + int32(32)
							return v133
						}
					} else {
						v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 10, 2))))
						v82 = v53
						v84 = v80
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 20, 4))) = v84
						v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 8, 1))))
						if base.Ui32(v86) <= base.Ui32(l5) {
							v92 = F_extend_directory(m, l0, v82, v17, v86, l5, l6+int32(20), base.B2i32(v5 == int32(1)))
							mBase = m.M
							if v92 != 0 {
								F__ma_set_fatal_error(m, l0, int32(127))
								mBase = m.M
								v123 = m.ExcPending
								if v123 != 0 {
									return int32(0)
								} else {
									v133 = int32(1)
									m.G0 = v14 + int32(32)
									return v133
								}
							} else {
								v97 = int32(8)
								v98 = v82 + v17 - l5<<(uint(int32(2))%32) - v97
								v107 = F_extend_area_on_page(m, l0, v82, v98, l5, l3, l6+int32(20), v14+v97, v14+int32(12), base.B2i32(v5 == int32(1)))
								mBase = m.M
								v108 = m.ExcPending
								if v108 != 0 {
									return int32(0)
								} else {
									if v107 != 0 {
										F__ma_set_fatal_error(m, l0, int32(127))
										mBase = m.M
										v123 = m.ExcPending
										if v123 != 0 {
											return int32(0)
										} else {
											v133 = int32(1)
											m.G0 = v14 + int32(32)
											return v133
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4))) = l5
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v82
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4))) = v98
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 12, 4))) = l3
										v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v82 + v113
										v133 = int32(0)
										m.G0 = v14 + int32(32)
										return v133
									}
								}
							}
						} else {
							v97 = int32(8)
							v98 = v82 + v17 - l5<<(uint(int32(2))%32) - v97
							v107 = F_extend_area_on_page(m, l0, v82, v98, l5, l3, l6+int32(20), v14+v97, v14+int32(12), base.B2i32(v5 == int32(1)))
							mBase = m.M
							v108 = m.ExcPending
							if v108 != 0 {
								return int32(0)
							} else {
								if v107 != 0 {
									F__ma_set_fatal_error(m, l0, int32(127))
									mBase = m.M
									v123 = m.ExcPending
									if v123 != 0 {
										return int32(0)
									} else {
										v133 = int32(1)
										m.G0 = v14 + int32(32)
										return v133
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 16, 4))) = l5
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v82
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4))) = v98
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 12, 4))) = l3
									v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v82 + v113
									v133 = int32(0)
									m.G0 = v14 + int32(32)
									return v133
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_getaddrinfo(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v233 int64
	_ = v233
	var v235 int32
	_ = v235
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int64
	_ = v254
	var v270 int64
	_ = v270
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int64
	_ = v293
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v341 int32
	_ = v341
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v410 int32
	_ = v410
	var v419 int32
	_ = v419
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v500 int32
	_ = v500
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v559 int32
	_ = v559
	var v576 int32
	_ = v576
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v614 int32
	_ = v614
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v645 int32
	_ = v645
	var v652 int32
	_ = v652
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v702 int32
	_ = v702
	var v733 int32
	_ = v733
	var v748 int32
	_ = v748
	var v752 int32
	_ = v752
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v822 int32
	_ = v822
	var v825 int32
	_ = v825
	var v826 int32
	_ = v826
	var v848 int32
	_ = v848
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v859 int32
	_ = v859
	var v860 int64
	_ = v860
	var v879 int32
	_ = v879
	var v889 int32
	_ = v889
	var v897 int32
	_ = v897
	var v921 int32
	_ = v921
	var v925 int32
	_ = v925
	var v928 int64
	_ = v928
	var v935 int32
	_ = v935
	var v990 int32
	_ = v990
	var v1011 int32
	_ = v1011
	var v1012 int32
	_ = v1012
	var v1020 int32
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1025 int32
	_ = v1025
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1043 int32
	_ = v1043
	var v1047 int32
	_ = v1047
	var v1051 int32
	_ = v1051
	var v1054 int32
	_ = v1054
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1079 int32
	_ = v1079
	var v1083 int32
	_ = v1083
	var v1084 int64
	_ = v1084
	var v1086 int32
	_ = v1086
	var v1090 int32
	_ = v1090
	var v1092 int32
	_ = v1092
	var v1096 int64
	_ = v1096
	var v1098 int32
	_ = v1098
	var v1102 int64
	_ = v1102
	var v1107 int32
	_ = v1107
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1114 int32
	_ = v1114
	var v1115 int64
	_ = v1115
	var v1121 int32
	_ = v1121
	var v1127 int64
	_ = v1127
	var v1133 int64
	_ = v1133
	var v1137 int32
	_ = v1137
	var v1142 int32
	_ = v1142
	var v1149 int32
	_ = v1149
	var v1151 int32
	_ = v1151
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1179 int32
	_ = v1179
	var v1180 int64
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1186 int32
	_ = v1186
	var v1188 int32
	_ = v1188
	var v1192 int64
	_ = v1192
	var v1194 int32
	_ = v1194
	var v1198 int64
	_ = v1198
	var v1204 int32
	_ = v1204
	var v1209 int32
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1214 int32
	_ = v1214
	var v1216 int32
	_ = v1216
	var v1218 int32
	_ = v1218
	var v1220 int32
	_ = v1220
	var v1222 int32
	_ = v1222
	var v1227 int32
	_ = v1227
	var v1228 int32
	_ = v1228
	var v1242 int32
	_ = v1242
	var v1245 int32
	_ = v1245
	var v1267 int32
	_ = v1267
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1282 int32
	_ = v1282
	var v1284 int32
	_ = v1284
	var v1291 int32
	_ = v1291
	var v1295 int32
	_ = v1295
	var v1299 int32
	_ = v1299
	var v1316 int32
	_ = v1316
	var v1321 int32
	_ = v1321
	var v1322 int64
	_ = v1322
	var v1324 int32
	_ = v1324
	var v1328 int32
	_ = v1328
	var v1330 int32
	_ = v1330
	var v1334 int64
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1340 int64
	_ = v1340
	var v1344 int32
	_ = v1344
	var v1347 int32
	_ = v1347
	var v1348 int32
	_ = v1348
	var v1353 int32
	_ = v1353
	var v1354 int64
	_ = v1354
	var v1360 int32
	_ = v1360
	var v1366 int64
	_ = v1366
	var v1372 int64
	_ = v1372
	var v1376 int32
	_ = v1376
	var v1381 int32
	_ = v1381
	var v1388 int32
	_ = v1388
	var v1389 int32
	_ = v1389
	var v1414 int32
	_ = v1414
	var v1415 int32
	_ = v1415
	var v1420 int32
	_ = v1420
	var v1421 int64
	_ = v1421
	var v1423 int32
	_ = v1423
	var v1427 int32
	_ = v1427
	var v1429 int32
	_ = v1429
	var v1433 int64
	_ = v1433
	var v1435 int32
	_ = v1435
	var v1439 int64
	_ = v1439
	var v1448 int32
	_ = v1448
	var v1471 int32
	_ = v1471
	var v1473 int32
	_ = v1473
	var v1479 int32
	_ = v1479
	var v1482 int32
	_ = v1482
	var v1504 int32
	_ = v1504
	var v1512 int32
	_ = v1512
	var v1517 int32
	_ = v1517
	var v1518 int32
	_ = v1518
	var v1521 int64
	_ = v1521
	var v1525 int32
	_ = v1525
	var v1526 int32
	_ = v1526
	var v1532 int32
	_ = v1532
	var v1539 int32
	_ = v1539
	var v1540 int32
	_ = v1540
	var v1543 int64
	_ = v1543
	var v1549 int32
	_ = v1549
	var v1555 int32
	_ = v1555
	var v1581 int32
	_ = v1581
	var v1582 int32
	_ = v1582
	var v1587 int32
	_ = v1587
	var v1590 int64
	_ = v1590
	var v1595 int32
	_ = v1595
	var v1602 int32
	_ = v1602
	var v1627 int32
	_ = v1627
	var v1630 int32
	_ = v1630
	var v1652 int32
	_ = v1652
	var v1658 int32
	_ = v1658
	var v1661 int32
	_ = v1661
	var v1663 int32
	_ = v1663
	var v1667 int32
	_ = v1667
	var v1670 int32
	_ = v1670
	var v1671 int32
	_ = v1671
	var v1682 int32
	_ = v1682
	var v1683 int32
	_ = v1683
	var v1687 int32
	_ = v1687
	var v1689 int64
	_ = v1689
	var v1691 int64
	_ = v1691
	var v1693 int32
	_ = v1693
	var v1721 int32
	_ = v1721
	var v1722 int32
	_ = v1722
	var v1725 int64
	_ = v1725
	var v1736 int32
	_ = v1736
	var v1743 int32
	_ = v1743
	var v1759 int64
	_ = v1759
	var v1765 int64
	_ = v1765
	var v1772 int32
	_ = v1772
	var v1775 int32
	_ = v1775
	var v1778 int64
	_ = v1778
	var v1784 int32
	_ = v1784
	var v1787 int32
	_ = v1787
	var v1793 int32
	_ = v1793
	var v1794 int32
	_ = v1794
	var v1796 int32
	_ = v1796
	var v1800 int32
	_ = v1800
	var v1827 int32
	_ = v1827
	var v1828 int32
	_ = v1828
	var v1833 int32
	_ = v1833
	var v1834 int32
	_ = v1834
	var v1835 int32
	_ = v1835
	var v1839 int32
	_ = v1839
	var v1840 int32
	_ = v1840
	var v1842 int32
	_ = v1842
	var v1847 int32
	_ = v1847
	var v1852 int32
	_ = v1852
	var v1858 int32
	_ = v1858
	var v1861 int32
	_ = v1861
	var v1863 int32
	_ = v1863
	var v1868 int32
	_ = v1868
	var v1871 int32
	_ = v1871
	var v1874 int32
	_ = v1874
	var v1878 int32
	_ = v1878
	var v1881 int32
	_ = v1881
	var v1882 int32
	_ = v1882
	var v1883 int32
	_ = v1883
	var v1884 int32
	_ = v1884
	var v1885 int32
	_ = v1885
	var v1886 int32
	_ = v1886
	var v1897 int32
	_ = v1897
	var v1898 int32
	_ = v1898
	var v1901 int32
	_ = v1901
	var v1904 int32
	_ = v1904
	var v1910 int32
	_ = v1910
	var v1911 int32
	_ = v1911
	var v1915 int32
	_ = v1915
	var v1918 int32
	_ = v1918
	var v1920 int32
	_ = v1920
	var v1923 int32
	_ = v1923
	var v1926 int32
	_ = v1926
	var v1930 int32
	_ = v1930
	var v1933 int32
	_ = v1933
	var v1934 int32
	_ = v1934
	var v1935 int32
	_ = v1935
	var v1936 int32
	_ = v1936
	var v1937 int32
	_ = v1937
	var v1938 int32
	_ = v1938
	var v1949 int32
	_ = v1949
	var v1952 int32
	_ = v1952
	var v1979 int32
	_ = v1979
	var v1980 int32
	_ = v1980
	var v1985 int32
	_ = v1985
	var v1986 int32
	_ = v1986
	var v1987 int32
	_ = v1987
	var v1991 int32
	_ = v1991
	var v1992 int32
	_ = v1992
	var v1994 int32
	_ = v1994
	var v1999 int32
	_ = v1999
	var v2004 int32
	_ = v2004
	var v2010 int32
	_ = v2010
	var v2013 int32
	_ = v2013
	var v2015 int32
	_ = v2015
	var v2023 int32
	_ = v2023
	var v2028 int32
	_ = v2028
	var v2030 int32
	_ = v2030
	var v2033 int32
	_ = v2033
	var v2059 int32
	_ = v2059
	var v2061 int32
	_ = v2061
	var v2063 int32
	_ = v2063
	var v2064 int32
	_ = v2064
	var v2071 int32
	_ = v2071
	var v2077 int32
	_ = v2077
	var v2079 int32
	_ = v2079
	var v2083 int32
	_ = v2083
	var v2090 int32
	_ = v2090
	var v2099 int32
	_ = v2099
	var v2112 int32
	_ = v2112
	var v2117 int32
	_ = v2117
	var v2126 int32
	_ = v2126
	var v2153 int32
	_ = v2153
	var v2184 int32
	_ = v2184
	var v2185 int32
	_ = v2185
	var v2190 int32
	_ = v2190
	var v2193 int32
	_ = v2193
	var v2204 int32
	_ = v2204
	var v2206 int32
	_ = v2206
	var v2207 int32
	_ = v2207
	var v2215 int32
	_ = v2215
	var v2217 int32
	_ = v2217
	var v2222 int32
	_ = v2222
	var v2223 int32
	_ = v2223
	var v2232 int32
	_ = v2232
	var v2233 int32
	_ = v2233
	var v2235 int32
	_ = v2235
	var v2236 int32
	_ = v2236
	var v2240 int32
	_ = v2240
	var v2241 int32
	_ = v2241
	var v2249 int32
	_ = v2249
	var v2253 int32
	_ = v2253
	var v2254 int32
	_ = v2254
	var v2257 int32
	_ = v2257
	var v2263 int32
	_ = v2263
	var v2283 int32
	_ = v2283
	var v2293 int32
	_ = v2293
	var v2294 int32
	_ = v2294
	var v2297 int32
	_ = v2297
	var v2302 int32
	_ = v2302
	var v2307 int32
	_ = v2307
	var v2309 int32
	_ = v2309
	var v2315 int32
	_ = v2315
	var v2320 int32
	_ = v2320
	var v2337 int32
	_ = v2337
	var v2338 int32
	_ = v2338
	var v2346 int32
	_ = v2346
	var v2355 int32
	_ = v2355
	var v2362 int32
	_ = v2362
	var v2368 int32
	_ = v2368
	var v2371 int32
	_ = v2371
	var v2375 int32
	_ = v2375
	var v2376 int32
	_ = v2376
	var v2382 int32
	_ = v2382
	var v2386 int32
	_ = v2386
	var v2388 int32
	_ = v2388
	var v2392 int32
	_ = v2392
	var v2393 int32
	_ = v2393
	var v2399 int32
	_ = v2399
	var v2403 int32
	_ = v2403
	var v2407 int64
	_ = v2407
	var v2413 int64
	_ = v2413
	var v2417 int32
	_ = v2417
	var v2418 int32
	_ = v2418
	var v2420 int32
	_ = v2420
	var v2423 int32
	_ = v2423
	var v2448 int32
	_ = v2448
	var v2493 int32
	_ = v2493
	var v2495 int32
	_ = v2495
	v5 = int32(0)
	v27 = m.G0
	v29 = v27 - int32(1616)
	m.G0 = v29
	if l0|l1 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v2495 + int32(1616)
	return v2493
L2:
	;
	v2493 = int32(-2)
	v2495 = v29
	goto L1
L3:
	;
	goto L4
L4:
	;
	if l2 == int32(0) {
		v171 = v5
		v173 = v5
		v175 = v5
		v176 = v5
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v180 = F___lookup_serv(m, v29+int32(1608), l1, v175, v176, v173)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L57
	} else {
		goto L58
	}
L6:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v37&int32(-1088) != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v2493 = int32(-1)
	v2495 = v29
	goto L1
L8:
	;
	goto L9
L9:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v41) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v2493 = int32(-6)
	v2495 = v29
	goto L1
L11:
	;
	goto L12
L12:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v37&int32(32) == int32(0) {
		v171 = v41
		v173 = v37
		v175 = v46
		v176 = v45
		goto L5
	} else {
		goto L13
	}
L13:
	;
	v51 = m.G1
	v53 = int32(2)
	if v41 == v53 {
		v116 = int32(1)
		v117 = v53
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v122 = F_socket(m, int32(2), int32(8194), int32(17))
	mBase = m.M
	if v122 < int32(0) {
		goto L38
	} else {
		goto L39
	}
L15:
	;
	v59 = F_socket(m, int32(1), int32(8194), int32(17))
	mBase = m.M
	if int32(0) <= v59 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v111 = int32(0)
	if v41 != int32(1) {
		v116 = v111
		v117 = v111
		goto L14
	} else {
		goto L37
	}
L17:
	;
	v62 = int32(1)
	v64 = v29 + int32(256)
	goto L21
L18:
	;
	goto L19
L19:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	switch v103 - int32(4) {
	case 0, 1, 19, 34, 36:
		goto L35
	default:
		v2493 = int32(-11)
		v2495 = v29
		goto L1
	}
L20:
	;
	v81 = F_connect(m, v59, int32(16020432), int32(16))
	mBase = m.M
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 256, 4)))
	if base.Ui32(v82) <= base.Ui32(int32(2)) {
		goto L28
	} else {
		goto L29
	}
L21:
	;
	v68 = m.G1
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(4))), 0, 4)))
	if v64 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L20
L24:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 36, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = v72
	goto L26
L25:
	;
	goto L26
L26:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 36, 1))) = uint8(v62)
	goto L23
L27:
	;
	v98 = F___wrap_close(m, v59)
	mBase = m.M
	if v81 == int32(0) {
		goto L16
	} else {
		goto L34
	}
L28:
	;
	v87 = m.G1
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(4))), 0, 4)))
	goto L32
L29:
	;
	goto L30
L30:
	;
	goto L27
L32:
	;
	goto L33
L33:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 36, 1))) = uint8(v82)
	goto L30
L34:
	;
	goto L19
L35:
	;
	v106 = int32(1)
	if v41 != v106 {
		v116 = v106
		v117 = int32(2)
		goto L14
	} else {
		goto L36
	}
L36:
	;
	v2493 = int32(-2)
	v2495 = v29
	goto L1
L37:
	;
	v171 = int32(1)
	v173 = v37
	v175 = v46
	v176 = v45
	goto L5
L38:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	switch v164 - int32(4) {
	case 0, 1, 19, 34, 36:
		goto L55
	default:
		v2493 = int32(-11)
		v2495 = v29
		goto L1
	}
L39:
	;
	v125 = int32(1)
	v127 = v29 + int32(256)
	goto L41
L40:
	;
	v144 = F_connect(m, v122, int32(16020448), int32(32))
	mBase = m.M
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 256, 4)))
	if base.Ui32(v145) <= base.Ui32(int32(2)) {
		goto L48
	} else {
		goto L49
	}
L41:
	;
	v131 = m.G1
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(4))), 0, 4)))
	if v127 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	goto L40
L44:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 36, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4))) = v135
	goto L46
L45:
	;
	goto L46
L46:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 36, 1))) = uint8(v125)
	goto L43
L47:
	;
	v161 = F___wrap_close(m, v122)
	mBase = m.M
	if v144 != 0 {
		goto L38
	} else {
		goto L54
	}
L48:
	;
	v150 = m.G1
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(4))), 0, 4)))
	goto L52
L49:
	;
	goto L50
L50:
	;
	goto L47
L52:
	;
	goto L53
L53:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 36, 1))) = uint8(v145)
	goto L50
L54:
	;
	v171 = v117
	v173 = v37
	v175 = v46
	v176 = v45
	goto L5
L55:
	;
	if v116 != 0 {
		v2493 = int32(-2)
		v2495 = v29
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v171 = int32(1)
	v173 = v37
	v175 = v46
	v176 = v45
	goto L5
L57:
	;
	return int32(0)
L58:
	;
	if v180 < int32(0) {
		v2493 = v180
		v2495 = v29
		goto L1
	} else {
		goto L59
	}
L59:
	;
	v187 = v29 + int32(256)
	v188 = int32(0)
	v191 = m.G0
	v193 = v191 - int32(1744)
	m.G0 = v193
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))) = uint8(v188)
	if l0 == v188 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	m.G0 = v2207 + int32(1744)
	if v2206 < int32(0) {
		goto L399
	} else {
		goto L400
	}
L61:
	;
	v218 = base.B2i32(v171 == int32(2))
	if v171 == int32(2) {
		goto L71
	} else {
		goto L72
	}
L62:
	;
	v199 = int32(255)
	v202 = F_memchr(m, l0, int32(0), v199)
	mBase = m.M
	if v202 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	if base.Ui32(int32(253)) < base.Ui32(v204-int32(1)) {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	v204 = v202 - l0
	goto L66
L65:
	;
	v204 = v199
	goto L66
L66:
	;
	goto L63
L67:
	;
	v2204 = l3
	v2206 = int32(-2)
	v2207 = v193
	v2215 = v180
	v2217 = v29
	v2222 = v5
	v2223 = v5
	goto L60
L68:
	;
	goto L69
L69:
	;
	v211 = v204 + int32(1)
	if v211 == int32(0) {
		goto L61
	} else {
		goto L70
	}
L70:
	;
	base.MemoryCopy(m, v29, l0, v211)
	goto L61
L71:
	;
	v219 = int32(0)
	goto L73
L72:
	;
	v219 = v171
	goto L73
L73:
	;
	v221 = v173 & int32(8)
	if v221 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v222 = v219
	goto L76
L75:
	;
	v222 = v171
	goto L76
L76:
	;
	if v221 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v225 = v173 - int32(8)
	goto L79
L78:
	;
	v225 = v173
	goto L79
L79:
	;
	if v171 == int32(2) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v226 = v173
	goto L82
L81:
	;
	v226 = v225
	goto L82
L82:
	;
	if l0 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	if v1218&int32(8) == int32(0) {
		v1602 = v1211
		goto L236
	} else {
		goto L237
	}
L84:
	;
	v1043 = int32(1)
	if v1022 == v1043 {
		goto L220
	} else {
		goto L221
	}
L85:
	;
	v1011 = int32(1)
	v1012 = base.B2i32(v222 == v1011)
	if base.Ui32(v1011) < base.Ui32(v222-v1011) {
		v1209 = l3
		v1211 = v990
		v1212 = v193
		v1214 = v1012
		v1216 = v187
		v1218 = v226
		v1220 = v180
		v1222 = v29
		v1227 = v5
		v1228 = v5
		goto L83
	} else {
		goto L218
	}
L86:
	;
	if v226&int32(1) != 0 {
		goto L89
	} else {
		goto L90
	}
L87:
	;
	goto L88
L88:
	;
	v311 = F___lookup_ipliteral(m, v187, l0, v222)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L57
	} else {
		goto L102
	}
L89:
	;
	if v222 != int32(2) {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	goto L91
L91:
	;
	if v222 != int32(2) {
		goto L96
	} else {
		goto L97
	}
L92:
	;
	v233 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 8))) = v233
	v235 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v235
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(268))), 0, 8))) = v233
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(276))), 0, 8))) = v233
	if v222 == v235 {
		v1020 = l3
		v1022 = v235
		v1023 = v193
		v1025 = v235
		v1027 = v187
		v1029 = v226
		v1031 = v180
		v1033 = v29
		v1038 = v5
		v1039 = v5
		goto L84
	} else {
		goto L95
	}
L93:
	;
	v250 = v188
	goto L94
L94:
	;
	v253 = v187 + v250*int32(28)
	v254 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 4, 8))) = v254
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4))) = int32(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+int32(12))), 0, 8))) = v254
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253+int32(20))), 0, 8))) = v254
	v990 = v250 + int32(1)
	goto L85
L95:
	;
	v250 = v235
	goto L94
L96:
	;
	v270 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 12, 8))) = v270
	v272 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 11, 1))) = uint8(v272)
	v275 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 9, 2))) = uint16(v275)
	v277 = int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 8, 1))) = uint8(v277)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 8))) = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(276))), 0, 8))) = v270
	if v222 == v272 {
		v1020 = l3
		v1022 = v272
		v1023 = v193
		v1025 = v272
		v1027 = v187
		v1029 = v226
		v1031 = v180
		v1033 = v29
		v1038 = v5
		v1039 = v5
		goto L84
	} else {
		goto L99
	}
L97:
	;
	v289 = v188
	goto L98
L98:
	;
	v292 = v187 + v289*int32(28)
	v293 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 4, 8))) = v293
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4))) = int32(2)
	v297 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 24, 4))) = v297
	v299 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 23, 1))) = uint8(v299)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292+int32(12))), 0, 8))) = v293
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292+int32(19))), 0, 4))) = v297
	v990 = v289 + v299
	goto L85
L99:
	;
	v289 = v272
	goto L98
L100:
	;
	v2204 = l3
	v2206 = int32(-2)
	v2207 = v193
	v2215 = v180
	v2217 = v29
	v2222 = v5
	v2223 = v5
	goto L60
L101:
	;
	if int32(0) < v935 {
		v990 = v935
		goto L85
	} else {
		goto L216
	}
L102:
	;
	if v311 != 0 {
		v935 = v311
		goto L101
	} else {
		goto L103
	}
L103:
	;
	if v226&int32(4) != 0 {
		goto L100
	} else {
		goto L104
	}
L104:
	;
	v315 = F_strlen(m, l0)
	mBase = m.M
	v320 = F___fopen_rb_ca(m, v193+int32(48), v193+int32(192))
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L57
	} else {
		goto L107
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 192, 4))) = int32(0)
	v801 = F___wrap_calloc(m, int32(49), int32(18))
	mBase = m.M
	v802 = m.ExcPending
	if v802 != 0 {
		goto L57
	} else {
		goto L192
	}
L106:
	;
	v341 = int32(0)
	v356 = v188
	v360 = v188
	goto L117
L107:
	;
	if v320 != 0 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v325 = F_fgets(m, v193+int32(1232), int32(512), v320)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L57
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	v329 = m.G1
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 4)))
	switch v330 - int32(44) {
	case 0, 10:
		goto L105
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto L114
	default:
		goto L115
	}
L111:
	;
	if v325 != 0 {
		goto L106
	} else {
		goto L112
	}
L112:
	;
	F___fclose_ca(m, v320)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L57
	} else {
		goto L113
	}
L113:
	;
	goto L105
L114:
	;
	v2204 = l3
	v2206 = int32(-11)
	v2207 = v193
	v2215 = v180
	v2217 = v29
	v2222 = v5
	v2223 = v5
	goto L60
L115:
	;
	if v330 == int32(2) {
		goto L105
	} else {
		goto L116
	}
L116:
	;
	goto L114
L117:
	;
	v369 = int32(35)
	v370 = F___strchrnul(m, v193+int32(1232), v369)
	mBase = m.M
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 1))))
	if v372 == v369 {
		goto L120
	} else {
		goto L121
	}
L118:
	;
	F___fclose_ca(m, v320)
	mBase = m.M
	v769 = m.ExcPending
	if v769 != 0 {
		goto L57
	} else {
		goto L187
	}
L119:
	;
	if v376 != 0 {
		goto L123
	} else {
		goto L124
	}
L120:
	;
	v376 = v370
	goto L122
L121:
	;
	v376 = int32(0)
	goto L122
L122:
	;
	goto L119
L123:
	;
	v377 = int32(10)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 2))) = uint16(v377)
	goto L125
L124:
	;
	goto L125
L125:
	;
	v379 = F_strstr(m, v193+int32(1232)|int32(1), l0)
	mBase = m.M
	if v379 == int32(0) {
		v733 = v341
		v748 = v356
		v752 = v360
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v765 = F_fgets(m, v193+int32(1232), int32(512), v320)
	mBase = m.M
	v766 = m.ExcPending
	if v766 != 0 {
		goto L57
	} else {
		goto L182
	}
L127:
	;
	v383 = v379
	goto L129
L128:
	;
	v500 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 1))) = uint8(v500)
	v508 = F___lookup_ipliteral(m, v187+v356*int32(28), v193+int32(1232), v222)
	mBase = m.M
	v509 = m.ExcPending
	if v509 != 0 {
		goto L57
	} else {
		goto L144
	}
L129:
	;
	v410 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383-int32(1))), 0, 1))))
	if base.B2i32(v410 != int32(32))&base.B2i32(base.Ui32(v410-int32(14)) < base.Ui32(int32(-5))) != 0 {
		goto L132
	} else {
		goto L133
	}
L130:
	;
	v437 = v427
	v440 = v193 + int32(1232)
	goto L137
L131:
	;
	goto L130
L132:
	;
	v433 = F_strstr(m, v383+int32(1), l0)
	mBase = m.M
	if v433 != 0 {
		v383 = v433
		goto L129
	} else {
		goto L136
	}
L133:
	;
	v419 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383+v315)), 0, 1))))
	if base.B2i32(v419 != int32(32))&base.B2i32(base.Ui32(v419-int32(14)) < base.Ui32(int32(-5))) != 0 {
		goto L132
	} else {
		goto L134
	}
L134:
	;
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 1232, 1))))
	if v427 != 0 {
		goto L131
	} else {
		goto L135
	}
L135:
	;
	v478 = v193 + int32(1232)
	goto L128
L136:
	;
	v733 = v341
	v748 = v356
	v752 = v360
	goto L126
L137:
	;
	if v437&int32(255) == int32(32) {
		v478 = v440
		goto L128
	} else {
		goto L139
	}
L138:
	;
	v478 = v472
	goto L128
L139:
	;
	if base.Ui32(int32(-6)) < base.Ui32(base.I32_extend8_s(v437)-int32(14)) {
		v478 = v440
		goto L128
	} else {
		goto L140
	}
L140:
	;
	v472 = v440 + int32(1)
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 1))))
	if v473 != 0 {
		v437 = v473
		v440 = v472
		goto L137
	} else {
		goto L141
	}
L141:
	;
	goto L138
L142:
	;
	if v360 != 0 {
		goto L145
	} else {
		goto L146
	}
L143:
	;
	v512 = v341
	v513 = v356 + int32(1)
	goto L142
L144:
	;
	switch v508 {
	case 0:
		v733 = v341
		v748 = v356
		v752 = v360
		goto L126
	case 1:
		goto L143
	default:
		v512 = int32(-2)
		v513 = v356
		goto L142
	}
L145:
	;
	v733 = v512
	v748 = v513
	v752 = int32(1)
	goto L126
L146:
	;
	v516 = v478 + int32(1)
	v520 = v478
	goto L148
L147:
	;
	v622 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 0, 1))) = uint8(v622)
	v625 = int32(255)
	v628 = F_memchr(m, v516, v622, v625)
	mBase = m.M
	if v628 != 0 {
		goto L161
	} else {
		goto L162
	}
L148:
	;
	v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 1))))
	if v542 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	v559 = v542
	v576 = v548 - int32(1)
	goto L155
L150:
	;
	v614 = v516
	goto L147
L151:
	;
	goto L152
L152:
	;
	v545 = int32(1)
	v546 = v520 + v545
	v548 = v516 + v545
	if v542 == int32(32) {
		v516 = v548
		v520 = v546
		goto L148
	} else {
		goto L153
	}
L153:
	;
	if base.Ui32(int32(-6)) < base.Ui32(base.I32_extend8_s(v542)-int32(14)) {
		v516 = v548
		v520 = v546
		goto L148
	} else {
		goto L154
	}
L154:
	;
	goto L149
L155:
	;
	if v559&int32(255) == int32(32) {
		v614 = v576
		goto L147
	} else {
		goto L157
	}
L156:
	;
	v614 = v594
	goto L147
L157:
	;
	if base.Ui32(int32(-6)) < base.Ui32(base.I32_extend8_s(v559)-int32(14)) {
		v614 = v576
		goto L147
	} else {
		goto L158
	}
L158:
	;
	v594 = v576 + int32(1)
	v595 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 1))))
	if v595 != 0 {
		v559 = v595
		v576 = v594
		goto L155
	} else {
		goto L159
	}
L159:
	;
	goto L156
L160:
	;
	if base.Ui32(v630-int32(255)) < base.Ui32(int32(-254)) {
		goto L164
	} else {
		goto L165
	}
L161:
	;
	v630 = v628 - v516
	goto L163
L162:
	;
	v630 = v625
	goto L163
L163:
	;
	goto L160
L164:
	;
	v733 = v512
	v748 = v513
	v752 = v622
	goto L126
L165:
	;
	goto L166
L166:
	;
	v635 = m.G0
	v636 = int32(16)
	v637 = v635 - v636
	m.G0 = v637
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 12, 4))) = v516
	v640 = int32(0)
	v645 = F_mbsrtowcs(m, v640, v637+int32(12), v640, v640)
	mBase = m.M
	m.G0 = v637 + v636
	if v645 == int32(-1) {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v733 = v512
	v748 = v513
	v752 = v622
	goto L126
L168:
	;
	goto L169
L169:
	;
	v652 = v516
	goto L170
L170:
	;
	v677 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 1))))
	v680 = base.I32_extend8_s(v677)
	if v680 < int32(0) {
		goto L173
	} else {
		goto L174
	}
L171:
	;
	if v680 != 0 {
		goto L178
	} else {
		goto L179
	}
L172:
	;
	goto L171
L173:
	;
	v652 = v652 + int32(1)
	goto L170
L174:
	;
	if base.Ui32((v677-int32(45))&int32(255)) < base.Ui32(int32(2)) {
		goto L173
	} else {
		goto L175
	}
L175:
	;
	goto L176
L176:
	;
	if base.B2i32(base.Ui32(v680-int32(48)) < base.Ui32(int32(10)))|base.B2i32(base.Ui32(v680|int32(32)-int32(97)) < base.Ui32(int32(26))) == int32(0) {
		goto L172
	} else {
		goto L177
	}
L177:
	;
	goto L173
L178:
	;
	v733 = v512
	v748 = v513
	v752 = v622
	goto L126
L179:
	;
	goto L180
L180:
	;
	v702 = v614 - v520
	if v702 == int32(0) {
		goto L145
	} else {
		goto L181
	}
L181:
	;
	base.MemoryCopy(m, v29, v516, v702)
	goto L145
L182:
	;
	if v765 != 0 {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v767 = base.B2i32(v748 <= int32(47))
	goto L185
L184:
	;
	v767 = int32(0)
	goto L185
L185:
	;
	if v767 != 0 {
		v341 = v733
		v356 = v748
		v360 = v752
		goto L117
	} else {
		goto L186
	}
L186:
	;
	goto L118
L187:
	;
	if v748 != 0 {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v770 = v748
	goto L190
L189:
	;
	v770 = v733
	goto L190
L190:
	;
	if v770 != 0 {
		v935 = v770
		goto L101
	} else {
		goto L191
	}
L191:
	;
	goto L105
L192:
	;
	if v801 == int32(0) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v935 = int32(-10)
	goto L101
L194:
	;
	goto L195
L195:
	;
	v808 = F_strlen(m, l0)
	mBase = m.M
	v809 = int32(0)
	v811 = m.Wasix_32v1.Resolve(m, l0, v808, v809, v801, int32(48), v193+int32(192))
	mBase = m.M
	v813 = v811 & int32(65535)
	if v813 == v809 {
		goto L197
	} else {
		goto L198
	}
L196:
	;
	if v801 == int32(0) {
		goto L213
	} else {
		goto L214
	}
L197:
	;
	v816 = int32(0)
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 192, 4)))
	if v817 <= v816 {
		v897 = v816
		goto L196
	} else {
		goto L200
	}
L198:
	;
	goto L199
L199:
	;
	v889 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 0, 4))) = v813
	v897 = int32(-2)
	goto L196
L200:
	;
	v822 = v801
	v825 = int32(1)
	v826 = v816
	goto L201
L201:
	;
	v848 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822)), 0, 1))))
	switch v848 - int32(1) {
	case 0:
		v853 = v848
		v854 = int32(4)
		goto L204
	case 1:
		goto L205
	default:
		v879 = v826
		goto L203
	}
L202:
	;
	v897 = v879
	goto L196
L203:
	;
	if v817 <= v825 {
		v897 = v879
		goto L196
	} else {
		goto L210
	}
L204:
	;
	if v853&v222 != v222 {
		v879 = v826
		goto L203
	} else {
		goto L206
	}
L205:
	;
	v853 = int32(2)
	v854 = int32(16)
	goto L204
L206:
	;
	v859 = v187 + v826*int32(28)
	v860 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 4, 8))) = v860
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859)), 0, 4))) = v853
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859+int32(12))), 0, 8))) = v860
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v859+int32(20))), 0, 8))) = v860
	if v854 != 0 {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	base.MemoryCopy(m, v859+int32(8), v822+int32(2), v854)
	goto L209
L208:
	;
	goto L209
L209:
	;
	v879 = v826 + int32(1)
	goto L203
L210:
	;
	if v879 < int32(48) {
		v822 = v822 + int32(18)
		v825 = v825 + int32(1)
		v826 = v879
		goto L201
	} else {
		goto L211
	}
L211:
	;
	goto L202
L212:
	;
	v935 = v897
	goto L101
L213:
	;
	F_dlfree(m, v801)
	mBase = m.M
	goto L212
L214:
	;
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v921 == int32(0) {
		goto L213
	} else {
		goto L215
	}
L215:
	;
	v925 = F_malloc_usable_size(m, v801)
	mBase = m.M
	v928 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v925))
	goto L213
L216:
	;
	if v935 != 0 {
		v2204 = l3
		v2206 = v935
		v2207 = v193
		v2215 = v180
		v2217 = v29
		v2222 = v5
		v2223 = v5
		goto L60
	} else {
		goto L217
	}
L217:
	;
	goto L100
L218:
	;
	v1020 = l3
	v1022 = v990
	v1023 = v193
	v1025 = v1012
	v1027 = v187
	v1029 = v226
	v1031 = v180
	v1033 = v29
	v1038 = v5
	v1039 = v5
	goto L84
L219:
	;
	if v1022&v1043 == int32(0) {
		v1204 = v1149
		goto L232
	} else {
		goto L233
	}
L220:
	;
	v1047 = int32(0)
	v1149 = v1047
	v1151 = v1047
	goto L219
L221:
	;
	goto L222
L222:
	;
	v1051 = int32(0)
	v1054 = v1027
	v1058 = v1051
	v1060 = v1051
	goto L223
L223:
	;
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 0, 4)))
	if v222 == v1079 {
		goto L225
	} else {
		goto L226
	}
L224:
	;
	v1149 = v1137
	v1151 = v1142
	goto L219
L225:
	;
	v1083 = v1027 + v1058*int32(28)
	v1084 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 0, 8))) = v1084
	v1086 = int32(24)
	v1090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054+v1086)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083+v1086)), 0, 4))) = v1090
	v1092 = int32(16)
	v1096 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054+v1092)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083+v1092)), 0, 8))) = v1096
	v1098 = int32(8)
	v1102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054+v1098)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083+v1098)), 0, 8))) = v1102
	v1107 = v1058 + int32(1)
	goto L227
L226:
	;
	v1107 = v1058
	goto L227
L227:
	;
	v1109 = v1054 + int32(28)
	v1110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1109)), 0, 4)))
	if v222 == v1110 {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v1114 = v1027 + v1107*int32(28)
	v1115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1109)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114)), 0, 8))) = v1115
	v1121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054+int32(52))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114+int32(24))), 0, 4))) = v1121
	v1127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054+int32(44))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114+int32(16))), 0, 8))) = v1127
	v1133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054+int32(36))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1114+int32(8))), 0, 8))) = v1133
	v1137 = v1107 + int32(1)
	goto L230
L229:
	;
	v1137 = v1107
	goto L230
L230:
	;
	v1142 = v1060 + int32(2)
	if v1022&int32(-2) != v1142 {
		v1054 = v1054 + int32(56)
		v1058 = v1137
		v1060 = v1142
		goto L223
	} else {
		goto L231
	}
L231:
	;
	goto L224
L232:
	;
	if v1204 != 0 {
		v1209 = v1020
		v1211 = v1204
		v1212 = v1023
		v1214 = v1025
		v1216 = v1027
		v1218 = v1029
		v1220 = v1031
		v1222 = v1033
		v1227 = v1038
		v1228 = v1039
		goto L83
	} else {
		goto L235
	}
L233:
	;
	v1174 = v1027 + v1151*int32(28)
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 0, 4)))
	if v1175 != v222 {
		v1204 = v1149
		goto L232
	} else {
		goto L234
	}
L234:
	;
	v1179 = v1027 + v1149*int32(28)
	v1180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1179)), 0, 8))) = v1180
	v1182 = int32(24)
	v1186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174+v1182)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1179+v1182)), 0, 4))) = v1186
	v1188 = int32(16)
	v1192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174+v1188)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1179+v1188)), 0, 8))) = v1192
	v1194 = int32(8)
	v1198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174+v1194)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1179+v1194)), 0, 8))) = v1198
	v1204 = v1149 + int32(1)
	goto L232
L235:
	;
	v2204 = v1020
	v2206 = int32(-2)
	v2207 = v1023
	v2215 = v1031
	v2217 = v1033
	v2222 = v1038
	v2223 = v1039
	goto L60
L236:
	;
	if v1214|base.B2i32(v1602 < int32(2)) != 0 {
		v2204 = v1209
		v2206 = v1602
		v2207 = v1212
		v2215 = v1220
		v2217 = v1222
		v2222 = v1227
		v2223 = v1228
		goto L60
	} else {
		goto L279
	}
L237:
	;
	if v1218&int32(16) != 0 {
		v1448 = v1211
		goto L238
	} else {
		goto L239
	}
L238:
	;
	if v1448 <= int32(0) {
		v2204 = v1209
		v2206 = v1448
		v2207 = v1212
		v2215 = v1220
		v2217 = v1222
		v2222 = v1227
		v2223 = v1228
		goto L60
	} else {
		goto L264
	}
L239:
	;
	if v1211 <= int32(0) {
		v1448 = v1211
		goto L238
	} else {
		goto L240
	}
L240:
	;
	v1242 = v1216
	v1245 = int32(0)
	goto L242
L241:
	;
	if v1272&v1273 == int32(0) {
		v1448 = v1389
		goto L238
	} else {
		goto L262
	}
L242:
	;
	v1267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242)), 0, 4)))
	if v1267 == int32(2) {
		goto L245
	} else {
		goto L246
	}
L243:
	;
	v1284 = int32(0)
	v1291 = v1242
	v1295 = v1284
	v1299 = v1284
	goto L253
L244:
	;
	goto L243
L245:
	;
	if v1211 <= v1245 {
		goto L248
	} else {
		goto L249
	}
L246:
	;
	goto L247
L247:
	;
	v1282 = v1245 + int32(1)
	if v1211 != v1282 {
		v1242 = v1242 + int32(28)
		v1245 = v1282
		goto L242
	} else {
		goto L252
	}
L248:
	;
	v2204 = v1209
	v2206 = int32(0)
	v2207 = v1212
	v2215 = v1220
	v2217 = v1222
	v2222 = v1227
	v2223 = v1228
	goto L60
L249:
	;
	goto L250
L250:
	;
	v1272 = v1211 - v1245
	v1273 = int32(1)
	if v1211-v1273 != v1245 {
		goto L244
	} else {
		goto L251
	}
L251:
	;
	v1388 = v1245
	v1389 = int32(0)
	goto L241
L252:
	;
	v1448 = v1211
	goto L238
L253:
	;
	v1316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291)), 0, 4)))
	if v1316 == int32(2) {
		goto L255
	} else {
		goto L256
	}
L254:
	;
	v1388 = v1245 - v1381
	v1389 = v1376
	goto L241
L255:
	;
	v1321 = v1216 + v1295*int32(28)
	v1322 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321)), 0, 8))) = v1322
	v1324 = int32(24)
	v1328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291+v1324)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321+v1324)), 0, 4))) = v1328
	v1330 = int32(16)
	v1334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291+v1330)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321+v1330)), 0, 8))) = v1334
	v1336 = int32(8)
	v1340 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291+v1336)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1321+v1336)), 0, 8))) = v1340
	v1344 = v1295 + int32(1)
	goto L257
L256:
	;
	v1344 = v1295
	goto L257
L257:
	;
	v1347 = v1291 + int32(28)
	v1348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1347)), 0, 4)))
	if v1348 == int32(2) {
		goto L258
	} else {
		goto L259
	}
L258:
	;
	v1353 = v1216 + v1344*int32(28)
	v1354 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1347)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1353)), 0, 8))) = v1354
	v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291+int32(52))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1353+int32(24))), 0, 4))) = v1360
	v1366 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291+int32(44))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1353+int32(16))), 0, 8))) = v1366
	v1372 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1291+int32(36))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1353+int32(8))), 0, 8))) = v1372
	v1376 = v1344 + int32(1)
	goto L260
L259:
	;
	v1376 = v1344
	goto L260
L260:
	;
	v1381 = v1299 - int32(2)
	if v1284-v1272&int32(-2) != v1381 {
		v1291 = v1291 + int32(56)
		v1295 = v1376
		v1299 = v1381
		goto L253
	} else {
		goto L261
	}
L261:
	;
	goto L254
L262:
	;
	v1414 = v1216 + v1388*int32(28)
	v1415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1414)), 0, 4)))
	if v1415 != int32(2) {
		v1448 = v1389
		goto L238
	} else {
		goto L263
	}
L263:
	;
	v1420 = v1216 + v1389*int32(28)
	v1421 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1414)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420)), 0, 8))) = v1421
	v1423 = int32(24)
	v1427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1414+v1423)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420+v1423)), 0, 4))) = v1427
	v1429 = int32(16)
	v1433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1414+v1429)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420+v1429)), 0, 8))) = v1433
	v1435 = int32(8)
	v1439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1414+v1435)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1420+v1435)), 0, 8))) = v1439
	v1448 = v1389 + int32(1)
	goto L238
L264:
	;
	v1471 = int32(1)
	v1473 = int32(0)
	if v1448 != v1471 {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	v1479 = v1216
	v1482 = v1473
	goto L268
L266:
	;
	v1555 = v1473
	goto L267
L267:
	;
	if v1448&v1471 == int32(0) {
		v1602 = v1448
		goto L236
	} else {
		goto L277
	}
L268:
	;
	v1504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 0, 4)))
	if v1504 == int32(1) {
		goto L270
	} else {
		goto L271
	}
L269:
	;
	v1555 = v1549
	goto L267
L270:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479)), 0, 4))) = int32(2)
	v1512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16020280, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479+int32(16))), 0, 4))) = v1512
	v1517 = v1479 + int32(8)
	v1518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479+int32(20))), 0, 4))) = v1518
	v1521 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16020272, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1517)), 0, 8))) = v1521
	goto L272
L271:
	;
	goto L272
L272:
	;
	v1525 = v1479 + int32(28)
	v1526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1525)), 0, 4)))
	if v1526 == int32(1) {
		goto L273
	} else {
		goto L274
	}
L273:
	;
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16020280, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479+int32(44))), 0, 4))) = v1532
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1525)), 0, 4))) = int32(2)
	v1539 = v1479 + int32(36)
	v1540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1539)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1479+int32(48))), 0, 4))) = v1540
	v1543 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16020272, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1539)), 0, 8))) = v1543
	goto L275
L274:
	;
	goto L275
L275:
	;
	v1549 = v1482 + int32(2)
	if v1448&int32(2147483646) != v1549 {
		v1479 = v1479 + int32(56)
		v1482 = v1549
		goto L268
	} else {
		goto L276
	}
L276:
	;
	goto L269
L277:
	;
	v1581 = v1216 + v1555*int32(28)
	v1582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1581)), 0, 4)))
	if v1582 != int32(1) {
		v1602 = v1448
		goto L236
	} else {
		goto L278
	}
L278:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1581)), 0, 4))) = int32(2)
	v1587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1581)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1581)), 20, 4))) = v1587
	v1590 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16020272, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1581)), 8, 8))) = v1590
	v1595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16020280, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1581+int32(16))), 0, 4))) = v1595
	v1602 = v1448
	goto L236
L279:
	;
	v1627 = v1216
	v1630 = v1602
	goto L280
L280:
	;
	v1652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1627)), 0, 4)))
	if v1652 == int32(1) {
		goto L282
	} else {
		goto L283
	}
L281:
	;
	if v1630 == int32(0) {
		v2204 = v1209
		v2206 = v1602
		v2207 = v1212
		v2215 = v1220
		v2217 = v1222
		v2222 = v1227
		v2223 = v1228
		goto L60
	} else {
		goto L286
	}
L282:
	;
	v1658 = v1630 - int32(1)
	if v1658 != 0 {
		v1627 = v1627 + int32(28)
		v1630 = v1658
		goto L280
	} else {
		goto L285
	}
L283:
	;
	goto L284
L284:
	;
	goto L281
L285:
	;
	v2204 = v1209
	v2206 = v1602
	v2207 = v1212
	v2215 = v1220
	v2217 = v1222
	v2222 = v1227
	v2223 = v1228
	goto L60
L286:
	;
	v1661 = int32(1)
	v1663 = v1212 + int32(44)
	goto L288
L287:
	;
	if int32(0) < v1602 {
		goto L294
	} else {
		goto L295
	}
L288:
	;
	v1667 = m.G1
	v1670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1667+int32(4))), 0, 4)))
	if v1663 != 0 {
		goto L291
	} else {
		goto L292
	}
L290:
	;
	goto L287
L291:
	;
	v1671 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1670)), 36, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1663)), 0, 4))) = v1671
	goto L293
L292:
	;
	goto L293
L293:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1670)), 36, 1))) = uint8(v1661)
	goto L290
L294:
	;
	v1682 = int32(8)
	v1683 = v1212 + int32(1232) | v1682
	v1687 = v1212 + int32(192) | v1682
	v1689 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16020296, 0, 8)))
	v1691 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16020288, 0, 8)))
	v1693 = int32(0)
	goto L297
L295:
	;
	goto L296
L296:
	;
	F_qsort(m, v1216, v1602, int32(28), int32(1931))
	mBase = m.M
	v2184 = m.ExcPending
	if v2184 != 0 {
		goto L57
	} else {
		goto L391
	}
L297:
	;
	v1721 = v1216 + v1693*int32(28)
	v1722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1721)), 0, 4)))
	v1725 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212+int32(216))), 0, 8))) = v1725
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212+int32(208))), 0, 8))) = v1725
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 200, 8))) = v1725
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 192, 8))) = v1725
	v1736 = v1212 + int32(1256)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1736)), 0, 8))) = v1725
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212+int32(1248))), 0, 8))) = v1725
	v1743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1721)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1736)), 0, 4))) = v1743
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 1232, 8))) = v1725
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 1240, 8))) = v1725
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 1232, 4))) = int32(-65534)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 56, 8))) = v1725
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 48, 8))) = v1725
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 24, 8))) = v1689
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 16, 8))) = v1691
	if v1722 == int32(2) {
		goto L300
	} else {
		goto L301
	}
L298:
	;
	goto L296
L299:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 12, 4))) = v1793
	v1800 = int32(16020304)
	goto L303
L300:
	;
	v1759 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1721)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683)), 0, 8))) = v1759
	v1765 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1721+int32(16))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683+int32(8))), 0, 8))) = v1765
	v1793 = int32(32)
	v1794 = v1212 + int32(1232)
	v1796 = v1212 + int32(192)
	goto L299
L301:
	;
	goto L302
L302:
	;
	v1772 = int32(8)
	v1775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16020280, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1687+v1772)), 0, 4))) = v1775
	v1778 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16020272, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1687)), 0, 8))) = v1778
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683)), 0, 8))) = v1778
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683+v1772)), 0, 4))) = v1775
	v1784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1721)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 1252, 4))) = v1784
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 20, 4))) = v1784
	v1787 = int32(16)
	v1793 = v1787
	v1794 = v1212 + v1787
	v1796 = v1212 + int32(48)
	goto L299
L303:
	;
	v1827 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800+int32(16))), 0, 1))))
	v1828 = int32(0)
	if v1827 == v1828 {
		v1852 = v1828
		goto L307
	} else {
		goto L308
	}
L304:
	;
	v1868 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 1240, 1))))
	switch v1868 - int32(254) {
	case 0:
		goto L321
	case 1:
		goto L322
	default:
		goto L320
	}
L305:
	;
	goto L304
L306:
	;
	if v1852 == int32(0) {
		goto L315
	} else {
		goto L316
	}
L307:
	;
	goto L306
L308:
	;
	v1833 = v1683
	v1834 = v1800
	v1835 = v1827
	goto L309
L309:
	;
	v1839 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1833)), 0, 1))))
	v1840 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1834)), 0, 1))))
	if v1839 == v1840 {
		goto L311
	} else {
		goto L312
	}
L310:
	;
	v1852 = v1839 - v1840
	goto L307
L311:
	;
	v1842 = int32(1)
	v1847 = v1835 - v1842
	if v1847 != 0 {
		v1833 = v1833 + v1842
		v1834 = v1834 + v1842
		v1835 = v1847
		goto L309
	} else {
		goto L314
	}
L312:
	;
	goto L313
L313:
	;
	goto L310
L314:
	;
	v1852 = v1828
	goto L307
L315:
	;
	v1858 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800+v1827)), 0, 1))))
	v1861 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800+int32(17))), 0, 1))))
	v1863 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1827+v1683)), 0, 1))))
	if v1858 == v1861&v1863 {
		goto L305
	} else {
		goto L318
	}
L316:
	;
	goto L317
L317:
	;
	v1800 = v1800 + int32(20)
	goto L303
L318:
	;
	goto L317
L319:
	;
	v1898 = int32(0)
	v1901 = F_socket(m, v1722, int32(8194), int32(17))
	mBase = m.M
	v1904 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800+int32(18))), 0, 1))))
	if v1898 <= v1901 {
		goto L335
	} else {
		goto L336
	}
L320:
	;
	v1878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 1240, 4)))
	if v1878 == int32(0) {
		goto L325
	} else {
		goto L326
	}
L321:
	;
	v1874 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 1241, 1))))
	if int32(-64) <= v1874 {
		goto L320
	} else {
		goto L323
	}
L322:
	;
	v1871 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 1241, 1))))
	v1897 = v1871 & int32(15)
	goto L319
L323:
	;
	v1897 = int32(2)
	goto L319
L324:
	;
	v1897 = int32(14)
	goto L319
L325:
	;
	v1881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 1244, 4)))
	if v1881 != 0 {
		goto L324
	} else {
		goto L328
	}
L326:
	;
	goto L327
L327:
	;
	if v1878&int32(49407) != int32(49406) {
		goto L324
	} else {
		goto L334
	}
L328:
	;
	v1882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 1248, 4)))
	if v1882 != 0 {
		goto L324
	} else {
		goto L329
	}
L329:
	;
	v1883 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 1252, 1))))
	if v1883 != 0 {
		goto L324
	} else {
		goto L330
	}
L330:
	;
	v1884 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 1253, 1))))
	if v1884 != 0 {
		goto L324
	} else {
		goto L331
	}
L331:
	;
	v1885 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 1254, 1))))
	if v1885 != 0 {
		goto L324
	} else {
		goto L332
	}
L332:
	;
	v1886 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 1255, 1))))
	if v1886 != int32(1) {
		goto L324
	} else {
		goto L333
	}
L333:
	;
	v1897 = int32(2)
	goto L319
L334:
	;
	v1897 = int32(5)
	goto L319
L335:
	;
	v1910 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1800+int32(19))), 0, 1))))
	v1911 = F_connect(m, v1901, v1794, v1793)
	mBase = m.M
	if v1911 != 0 {
		v2090 = v1898
		v2099 = v1898
		goto L338
	} else {
		goto L339
	}
L336:
	;
	v2117 = v1898
	v2126 = v1898
	goto L337
L337:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1721)), 24, 4))) = int32(48) - v1693 | (v1897<<(uint(int32(16))%32) ^ int32(983040)) | v1904<<(uint(int32(20))%32) | v2117 | v2126
	v2153 = v1693 + int32(1)
	if v2153 != v1602 {
		v1693 = v2153
		goto L297
	} else {
		goto L390
	}
L338:
	;
	v2112 = F___wrap_close(m, v1901)
	mBase = m.M
	v2117 = v2090
	v2126 = v2099
	goto L337
L339:
	;
	v1915 = F_getsockname(m, v1901, v1796, v1212+int32(12))
	mBase = m.M
	if v1915 != 0 {
		v2090 = int32(1073741824)
		v2099 = v1898
		goto L338
	} else {
		goto L340
	}
L340:
	;
	if v1722 == int32(1) {
		goto L341
	} else {
		goto L342
	}
L341:
	;
	v1918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 212, 4))) = v1918
	goto L343
L342:
	;
	goto L343
L343:
	;
	v1920 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 200, 1))))
	switch v1920 - int32(254) {
	case 0:
		goto L346
	case 1:
		goto L347
	default:
		goto L345
	}
L344:
	;
	v1952 = int32(16020304)
	goto L360
L345:
	;
	v1930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 200, 4)))
	if v1930 == int32(0) {
		goto L350
	} else {
		goto L351
	}
L346:
	;
	v1926 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 201, 1))))
	if int32(-64) <= v1926 {
		goto L345
	} else {
		goto L348
	}
L347:
	;
	v1923 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 201, 1))))
	v1949 = v1923 & int32(15)
	goto L344
L348:
	;
	v1949 = int32(2)
	goto L344
L349:
	;
	v1949 = int32(14)
	goto L344
L350:
	;
	v1933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 204, 4)))
	if v1933 != 0 {
		goto L349
	} else {
		goto L353
	}
L351:
	;
	goto L352
L352:
	;
	if v1930&int32(49407) != int32(49406) {
		goto L349
	} else {
		goto L359
	}
L353:
	;
	v1934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 208, 4)))
	if v1934 != 0 {
		goto L349
	} else {
		goto L354
	}
L354:
	;
	v1935 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 212, 1))))
	if v1935 != 0 {
		goto L349
	} else {
		goto L355
	}
L355:
	;
	v1936 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 213, 1))))
	if v1936 != 0 {
		goto L349
	} else {
		goto L356
	}
L356:
	;
	v1937 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 214, 1))))
	if v1937 != 0 {
		goto L349
	} else {
		goto L357
	}
L357:
	;
	v1938 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 215, 1))))
	if v1938 != int32(1) {
		goto L349
	} else {
		goto L358
	}
L358:
	;
	v1949 = int32(2)
	goto L344
L359:
	;
	v1949 = int32(5)
	goto L344
L360:
	;
	v1979 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1952+int32(16))), 0, 1))))
	v1980 = int32(0)
	if v1979 == v1980 {
		v2004 = v1980
		goto L364
	} else {
		goto L365
	}
L361:
	;
	if v1949 == v1897 {
		goto L376
	} else {
		goto L377
	}
L362:
	;
	goto L361
L363:
	;
	if v2004 == int32(0) {
		goto L372
	} else {
		goto L373
	}
L364:
	;
	goto L363
L365:
	;
	v1985 = v1687
	v1986 = v1952
	v1987 = v1979
	goto L366
L366:
	;
	v1991 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1985)), 0, 1))))
	v1992 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1986)), 0, 1))))
	if v1991 == v1992 {
		goto L368
	} else {
		goto L369
	}
L367:
	;
	v2004 = v1991 - v1992
	goto L364
L368:
	;
	v1994 = int32(1)
	v1999 = v1987 - v1994
	if v1999 != 0 {
		v1985 = v1985 + v1994
		v1986 = v1986 + v1994
		v1987 = v1999
		goto L366
	} else {
		goto L371
	}
L369:
	;
	goto L370
L370:
	;
	goto L367
L371:
	;
	v2004 = v1980
	goto L364
L372:
	;
	v2010 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1952+v1979)), 0, 1))))
	v2013 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1952+int32(17))), 0, 1))))
	v2015 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1979+v1687)), 0, 1))))
	if v2010 == v2013&v2015 {
		goto L362
	} else {
		goto L375
	}
L373:
	;
	goto L374
L374:
	;
	v1952 = v1952 + int32(20)
	goto L360
L375:
	;
	goto L374
L376:
	;
	v2023 = int32(1610612736)
	goto L378
L377:
	;
	v2023 = int32(1073741824)
	goto L378
L378:
	;
	v2028 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1952+int32(19))), 0, 1))))
	if v2028 == v1910 {
		goto L379
	} else {
		goto L380
	}
L379:
	;
	v2030 = v2023 | int32(268435456)
	goto L381
L380:
	;
	v2030 = v2023
	goto L381
L381:
	;
	v2033 = int32(0)
	goto L382
L382:
	;
	v2059 = int32(base.Ui32(v2033) >> (uint(int32(3)) % 32))
	v2061 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683+v2059)), 0, 1))))
	v2063 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1687+v2059)), 0, 1))))
	v2064 = v2061 ^ v2063
	if v2064<<(uint(v2033&int32(6))%32)&int32(128) != 0 {
		goto L385
	} else {
		goto L386
	}
L383:
	;
	v2090 = v2030
	v2099 = v2083 << (uint(int32(8)) % 32)
	goto L338
L384:
	;
	goto L383
L385:
	;
	v2083 = v2033
	goto L384
L386:
	;
	goto L387
L387:
	;
	v2071 = v2033 + int32(1)
	if v2064<<(uint(v2071&int32(7))%32)&int32(128) != 0 {
		v2083 = v2071
		goto L384
	} else {
		goto L388
	}
L388:
	;
	v2077 = int32(128)
	v2079 = v2033 + int32(2)
	if v2079 != v2077 {
		v2033 = v2079
		goto L382
	} else {
		goto L389
	}
L389:
	;
	v2083 = v2077
	goto L384
L390:
	;
	goto L298
L391:
	;
	v2185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1212)), 44, 4)))
	if base.Ui32(v2185) <= base.Ui32(int32(2)) {
		goto L393
	} else {
		goto L394
	}
L392:
	;
	v2204 = v1209
	v2206 = v1602
	v2207 = v1212
	v2215 = v1220
	v2217 = v1222
	v2222 = v1227
	v2223 = v1228
	goto L60
L393:
	;
	v2190 = m.G1
	v2193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2190+int32(4))), 0, 4)))
	goto L397
L394:
	;
	goto L395
L395:
	;
	goto L392
L397:
	;
	goto L398
L398:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2193)), 36, 1))) = uint8(v2185)
	goto L395
L399:
	;
	v2493 = v2206
	v2495 = v2217
	goto L1
L400:
	;
	goto L401
L401:
	;
	v2232 = int32(1)
	v2233 = F_strlen(m, v2217)
	mBase = m.M
	v2235 = v2233 + v2232
	v2236 = v2206 * v2215
	v2240 = F___wrap_calloc(m, v2232, v2235+v2236*int32(80))
	mBase = m.M
	v2241 = m.ExcPending
	if v2241 != 0 {
		goto L57
	} else {
		goto L402
	}
L402:
	;
	if v2240 == int32(0) {
		goto L403
	} else {
		goto L404
	}
L403:
	;
	v2493 = int32(-10)
	v2495 = v2217
	goto L1
L404:
	;
	goto L405
L405:
	;
	if v2233 == int32(0) {
		v2253 = v2222
		goto L406
	} else {
		goto L407
	}
L406:
	;
	if v2206 != 0 {
		goto L409
	} else {
		goto L410
	}
L407:
	;
	v2249 = v2240 + v2236*int32(80)
	if v2235 == int32(0) {
		v2253 = v2249
		goto L406
	} else {
		goto L408
	}
L408:
	;
	base.MemoryCopy(m, v2249, v2217, v2235)
	v2253 = v2249
	goto L406
L409:
	;
	v2254 = int32(1)
	if base.Ui32(v2215) <= base.Ui32(v2254) {
		goto L412
	} else {
		goto L413
	}
L410:
	;
	goto L411
L411:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2204)), 0, 4))) = v2240
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2240)), 70, 2))) = uint16(v2236)
	v2493 = int32(0)
	v2495 = v2217
	goto L1
L412:
	;
	v2257 = v2254
	goto L414
L413:
	;
	v2257 = v2215
	goto L414
L414:
	;
	v2263 = int32(0)
	v2283 = v2223
	goto L415
L415:
	;
	if v2215 != 0 {
		goto L417
	} else {
		goto L418
	}
L416:
	;
	goto L411
L417:
	;
	v2293 = v2217 + int32(256) + v2283*int32(28)
	v2294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2293)), 0, 4)))
	if v2294 == int32(1) {
		goto L420
	} else {
		goto L421
	}
L418:
	;
	v2423 = v2263
	goto L419
L419:
	;
	v2448 = v2283 + int32(1)
	if v2448 != v2206 {
		v2263 = v2423
		v2283 = v2448
		goto L415
	} else {
		goto L434
	}
L420:
	;
	v2297 = int32(16)
	goto L422
L421:
	;
	v2297 = int32(32)
	goto L422
L422:
	;
	v2302 = v2293 + int32(8)
	v2307 = v2217 + int32(1608)
	v2309 = v2263
	v2315 = v2257
	v2320 = v2240 - int32(52) + v2263*int32(80)
	goto L423
L423:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320+int32(120))), 0, 2))) = uint16(v2309)
	v2337 = v2320 + int32(80)
	v2338 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2337)), 0, 4))) = v2338
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320+int32(76))), 0, 4))) = v2253
	v2346 = v2320 + int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320+int32(72))), 0, 4))) = v2346
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320+int32(68))), 0, 4))) = v2297
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320+int32(56))), 0, 4))) = v2294
	v2355 = v2320 + int32(52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2355)), 0, 4))) = v2338
	v2362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2307+int32(2))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320-int32(-64))), 0, 4))) = v2362
	v2368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2307+int32(3))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320+int32(60))), 0, 4))) = v2368
	if v2309 != 0 {
		goto L425
	} else {
		goto L426
	}
L424:
	;
	v2423 = v2418
	goto L419
L425:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320)), 0, 4))) = v2355
	goto L427
L426:
	;
	goto L427
L427:
	;
	switch v2294 - int32(1) {
	case 0:
		goto L430
	case 1:
		goto L429
	default:
		goto L428
	}
L428:
	;
	v2417 = int32(1)
	v2418 = v2309 + v2417
	v2420 = v2315 - v2417
	if v2420 != 0 {
		v2307 = v2307 + int32(4)
		v2309 = v2418
		v2315 = v2420
		v2320 = v2337
		goto L423
	} else {
		goto L433
	}
L429:
	;
	v2388 = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2346)), 0, 2))) = uint16(v2388)
	v2392 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2307)), 0, 2))))
	v2393 = int32(8)
	v2399 = (v2392<<(uint(v2393)%32) | int32(base.Ui32(v2392)>>(uint(v2393)%32))) & int32(65535)
	goto L432
L430:
	;
	v2371 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2346)), 0, 2))) = uint16(v2371)
	v2375 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2307)), 0, 2))))
	v2376 = int32(8)
	v2382 = (v2375<<(uint(v2376)%32) | int32(base.Ui32(v2375)>>(uint(v2376)%32))) & int32(65535)
	goto L431
L431:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320+int32(86))), 0, 2))) = uint16(v2382)
	v2386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2302)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320+int32(88))), 0, 4))) = v2386
	goto L428
L432:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320+int32(86))), 0, 2))) = uint16(v2399)
	v2403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2293)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320+int32(108))), 0, 4))) = v2403
	v2407 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2302)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320+int32(92))), 0, 8))) = v2407
	v2413 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2293+int32(16))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2320+int32(100))), 0, 8))) = v2413
	goto L428
L433:
	;
	goto L424
L434:
	;
	goto L416
}
func F_getenv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int64
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v216 int32
	_ = v216
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v310 int32
	_ = v310
	v2 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128720, 0, 4)))
	if v7 == int32(-1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v18 = m.Wasi_snapshot_preview1.Environ_sizes_get(m, v12+int32(12), v12+int32(8))
	mBase = m.M
	if v18&int32(65535) == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	goto L38
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128720, 0, 4))) = v92
	m.G0 = v12 + int32(16)
	goto L3
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if v23 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	F__Exit(m, int32(71))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L14
	} else {
		goto L33
	}
L8:
	;
	v92 = int32(18774100)
	goto L4
L9:
	;
	goto L10
L10:
	;
	v28 = v23 + int32(1)
	if v28 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v58 = m.Wasi_snapshot_preview1.Environ_get(m, v39, v32)
	mBase = m.M
	if v58&int32(65535) == int32(0) {
		v92 = v39
		goto L4
	} else {
		goto L24
	}
L12:
	;
	F__Exit(m, int32(70))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L14
	} else {
		goto L23
	}
L13:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v32 = F___wrap_malloc(m, v31)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(0)
L15:
	;
	if v32 == int32(0) {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v39 = F___wrap_calloc(m, v28, int32(4))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	if v39 != 0 {
		goto L11
	} else {
		goto L18
	}
L18:
	;
	if v32 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L12
L20:
	;
	F_dlfree(m, v32)
	mBase = m.M
	goto L19
L21:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v44 == int32(0) {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v48 = F_malloc_usable_size(m, v32)
	mBase = m.M
	v51 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v48))
	goto L20
L23:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L24:
	;
	if v32 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v39 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	F_dlfree(m, v32)
	mBase = m.M
	goto L25
L27:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v66 == int32(0) {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v70 = F_malloc_usable_size(m, v32)
	mBase = m.M
	v73 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v70))
	goto L26
L29:
	;
	goto L7
L30:
	;
	F_dlfree(m, v39)
	mBase = m.M
	goto L29
L31:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v78 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v82 = F_malloc_usable_size(m, v39)
	mBase = m.M
	v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
	goto L30
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L34:
	;
	if l0 == v224 {
		goto L71
	} else {
		goto L72
	}
L35:
	;
	v224 = v216
	goto L34
L36:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	v165 = int32(-2139062144)
	if (int32(16843008)-v162|v162)&v165 != v165 {
		v194 = v158
		goto L61
	} else {
		goto L62
	}
L37:
	;
	v121 = l0 + int32(1)
	if v121&int32(3) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L38:
	;
	if l0&int32(3) == int32(0) {
		v158 = l0
		goto L36
	} else {
		goto L41
	}
L41:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v112 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v224 = l0
	goto L34
L43:
	;
	goto L44
L44:
	;
	if v112 != int32(61) {
		goto L37
	} else {
		goto L45
	}
L45:
	;
	v224 = l0
	goto L34
L46:
	;
	v158 = v121
	goto L36
L47:
	;
	goto L48
L48:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	if v126 == int32(0) {
		v216 = v121
		goto L35
	} else {
		goto L49
	}
L49:
	;
	if v126 == int32(61) {
		v216 = v121
		goto L35
	} else {
		goto L50
	}
L50:
	;
	v133 = l0 + int32(2)
	if v133&int32(3) == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v158 = v133
	goto L36
L52:
	;
	goto L53
L53:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))))
	if v138 == int32(0) {
		v216 = v133
		goto L35
	} else {
		goto L54
	}
L54:
	;
	if v138 == int32(61) {
		v216 = v133
		goto L35
	} else {
		goto L55
	}
L55:
	;
	v144 = int32(3)
	v145 = l0 + v144
	if v145&v144 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v158 = v145
	goto L36
L57:
	;
	goto L58
L58:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
	if v150 == int32(0) {
		v216 = v145
		goto L35
	} else {
		goto L59
	}
L59:
	;
	if v150 == int32(61) {
		v216 = v145
		goto L35
	} else {
		goto L60
	}
L60:
	;
	v158 = l0 + int32(4)
	goto L36
L61:
	;
	v203 = v194 - int32(1)
	goto L67
L62:
	;
	v171 = v158
	v173 = v162
	goto L63
L63:
	;
	v177 = v173 ^ int32(1027423549)
	v180 = int32(-2139062144)
	if (int32(16843008)-v177|v177)&v180 != v180 {
		v194 = v171
		goto L61
	} else {
		goto L65
	}
L64:
	;
	v194 = v186
	goto L61
L65:
	;
	v186 = v171 + int32(4)
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v190 = int32(-2139062144)
	if (int32(16843008)-v187|v187)&v190 == v190 {
		v171 = v186
		v173 = v187
		goto L63
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	v207 = v203 + int32(1)
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))))
	if v208 == int32(0) {
		v216 = v207
		goto L35
	} else {
		goto L69
	}
L68:
	;
	v216 = v207
	goto L35
L69:
	;
	if v208 != int32(61) {
		v203 = v207
		goto L67
	} else {
		goto L70
	}
L70:
	;
	goto L68
L71:
	;
	return int32(0)
L72:
	;
	goto L73
L73:
	;
	v228 = v224 - l0
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v228)), 0, 1))))
	if v230 != 0 {
		v310 = v2
		goto L74
	} else {
		goto L75
	}
L74:
	;
	return v310
L75:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128720, 0, 4)))
	if v232 == int32(0) {
		v310 = v2
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	if v235 == int32(0) {
		v310 = v2
		goto L74
	} else {
		goto L77
	}
L77:
	;
	v241 = v235
	v242 = v232 + int32(4)
	goto L78
L78:
	;
	if v228 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	v310 = v296 + int32(1)
	goto L74
L80:
	;
	goto L79
L81:
	;
	if v293 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L82:
	;
	v293 = int32(0)
	goto L81
L83:
	;
	goto L84
L84:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v250 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 1))))
	v293 = v284 - v286
	goto L81
L86:
	;
	v282 = v241
	v284 = int32(0)
	goto L85
L87:
	;
	goto L88
L88:
	;
	v254 = int32(1)
	v258 = l0 + v254
	v259 = v241
	v260 = v228 - v254
	v261 = v250
	goto L90
L89:
	;
	v282 = v278
	v284 = v280
	goto L85
L90:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))))
	if v261 != v263 {
		v278 = v259
		v280 = v261
		goto L89
	} else {
		goto L92
	}
L91:
	;
	v278 = v272
	v280 = int32(0)
	goto L89
L92:
	;
	if v263 == int32(0) {
		v278 = v259
		v280 = v261
		goto L89
	} else {
		goto L93
	}
L93:
	;
	if v260 == int32(0) {
		v278 = v259
		v280 = v261
		goto L89
	} else {
		goto L94
	}
L94:
	;
	v269 = int32(1)
	v272 = v259 + v269
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
	if v273 != 0 {
		v258 = v258 + v269
		v259 = v272
		v260 = v260 - v269
		v261 = v273
		goto L90
	} else {
		goto L95
	}
L95:
	;
	goto L91
L96:
	;
	v296 = v241 + v228
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
	if v297 == int32(61) {
		goto L80
	} else {
		goto L99
	}
L97:
	;
	goto L98
L98:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	if v301 != 0 {
		v241 = v301
		v242 = v242 + int32(4)
		goto L78
	} else {
		goto L100
	}
L99:
	;
	goto L98
L100:
	;
	v310 = v2
	goto L74
}
func F_getrlimit(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 8))) = v2
	return int32(0)
}
