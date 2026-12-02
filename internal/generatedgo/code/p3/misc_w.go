package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___wasm_init_tls(m *base.Module, l0 int32) {
	m.G1 = l0
	base.MemoryInit(m, 2, l0, int32(0), int32(489))
	return
}
func F_wmemchr(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	if l2 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v4 = l0
	v6 = l2
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	if l1 == v7 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return v4
L7:
	;
	goto L8
L8:
	;
	v13 = v6 - int32(1)
	if v13 != 0 {
		v4 = v4 + int32(4)
		v6 = v13
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
}
func F_wolfCrypt_Init(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	v1 = int32(0)
	v6 = base.AtomicRmwAdd32(m, int32(18995960), v1, int32(1))
	if v6 == v1 {
		v9 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995908, 0, 4))) = v9
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995904, 0, 4))) = v9
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995912, 0, 4))) = v9
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995916, 0, 4))) = v9
		v27 = int32(0)
		v28 = base.AtomicRmwAdd32(m, int32(18995960), v27, int32(1))
		return v27
	} else {
		if int32(1) < v6 {
			v38 = v1
		} else {
			v36 = base.AtomicRmwSub32(m, int32(18995960), int32(0), int32(1))
			v38 = int32(-1006)
		}
		return v38
	}
}
func F_wolfSSLeay_version(m *base.Module, l0 int32) int32 {
	return int32(8818259)
}
func F_wprintf_core(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v404 int32
	_ = v404
	var v411 int32
	_ = v411
	var v418 int32
	_ = v418
	var v425 int32
	_ = v425
	var v432 int32
	_ = v432
	var v439 int32
	_ = v439
	var v446 int32
	_ = v446
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v467 int32
	_ = v467
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v531 int32
	_ = v531
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v563 int32
	_ = v563
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v604 int32
	_ = v604
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v625 int32
	_ = v625
	var v629 int32
	_ = v629
	var v645 int32
	_ = v645
	var v651 int32
	_ = v651
	var v657 int32
	_ = v657
	var v676 int32
	_ = v676
	var v677 int64
	_ = v677
	var v681 int64
	_ = v681
	var v720 int32
	_ = v720
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v815 int32
	_ = v815
	var v823 int32
	_ = v823
	var v827 int32
	_ = v827
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v872 int32
	_ = v872
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v881 int32
	_ = v881
	var v889 int32
	_ = v889
	var v895 int32
	_ = v895
	var v905 int32
	_ = v905
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v914 int32
	_ = v914
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v949 int32
	_ = v949
	var v953 int32
	_ = v953
	var v956 int32
	_ = v956
	var v958 int32
	_ = v958
	var v960 int32
	_ = v960
	var v964 int32
	_ = v964
	var v967 int32
	_ = v967
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v977 int32
	_ = v977
	var v980 int32
	_ = v980
	var v984 int32
	_ = v984
	var v987 int32
	_ = v987
	var v995 int32
	_ = v995
	var v998 int32
	_ = v998
	var v1011 int32
	_ = v1011
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1028 int32
	_ = v1028
	var v1039 int32
	_ = v1039
	var v1044 int32
	_ = v1044
	var v1054 int32
	_ = v1054
	var v1056 int32
	_ = v1056
	var v1069 int32
	_ = v1069
	var v1077 int32
	_ = v1077
	var v1079 int32
	_ = v1079
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1092 int32
	_ = v1092
	var v1094 int32
	_ = v1094
	var v1108 int32
	_ = v1108
	var v1115 int32
	_ = v1115
	var v1119 int32
	_ = v1119
	var v1122 int32
	_ = v1122
	var v1124 int32
	_ = v1124
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1132 int32
	_ = v1132
	var v1142 int32
	_ = v1142
	var v1155 int32
	_ = v1155
	var v1157 int32
	_ = v1157
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1191 int32
	_ = v1191
	var v1200 int32
	_ = v1200
	var v1201 int32
	_ = v1201
	var v1208 int32
	_ = v1208
	var v1219 int32
	_ = v1219
	var v1224 int32
	_ = v1224
	var v1234 int32
	_ = v1234
	var v1236 int32
	_ = v1236
	var v1249 int32
	_ = v1249
	var v1257 int32
	_ = v1257
	var v1259 int32
	_ = v1259
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1272 int32
	_ = v1272
	var v1274 int32
	_ = v1274
	var v1288 int32
	_ = v1288
	var v1295 int32
	_ = v1295
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1305 int32
	_ = v1305
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1343 int32
	_ = v1343
	var v1346 int32
	_ = v1346
	var v1351 int32
	_ = v1351
	var v1352 int32
	_ = v1352
	var v1354 int32
	_ = v1354
	var v1391 int32
	_ = v1391
	var v1392 int32
	_ = v1392
	var v1394 int32
	_ = v1394
	var v1398 int32
	_ = v1398
	var v1409 int64
	_ = v1409
	var v1413 int64
	_ = v1413
	var v1419 int32
	_ = v1419
	var v1420 int32
	_ = v1420
	var v1423 int64
	_ = v1423
	var v1429 int32
	_ = v1429
	var v1430 int32
	_ = v1430
	var v1435 int32
	_ = v1435
	var v1442 int32
	_ = v1442
	var v1449 int32
	_ = v1449
	var v1514 int32
	_ = v1514
	v6 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(208)
	m.G0 = v24
	v26 = m.G1
	v28 = l3 - int32(768)
	v34 = l1
	v41 = v6
	v46 = v6
	v48 = v6
	goto L3
L1:
	;
	m.G0 = v24 + int32(208)
	return v1514
L2:
	;
	v1514 = int32(-1)
	goto L1
L3:
	;
	v54 = v41 + v46
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	if v55 != 0 {
		goto L13
	} else {
		goto L14
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(61)
	goto L2
L5:
	;
	goto L4
L6:
	;
	if v1442 <= v137 {
		v34 = v1435
		v41 = v1442
		v46 = v54
		v48 = v1449
		goto L3
	} else {
		goto L347
	}
L7:
	;
	v1435 = v651
	v1442 = int32(0)
	v1449 = v618
	goto L6
L8:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651-int32(4))), 0, 4)))
	if v720&int32(15) == int32(3) {
		goto L152
	} else {
		goto L153
	}
L9:
	;
	if l0 == int32(0) {
		goto L7
	} else {
		goto L143
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(28)
	goto L2
L11:
	;
	v625 = v604
	v629 = int32(0)
	goto L128
L12:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 4)))
	if v511 != int32(46) {
		goto L103
	} else {
		goto L104
	}
L13:
	;
	v61 = v34
	v62 = v55
	goto L16
L14:
	;
	goto L15
L15:
	;
	if l0 != 0 {
		v1514 = v54
		goto L1
	} else {
		goto L83
	}
L16:
	;
	if v62 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	v391 = v61 + int32(4)
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 4)))
	v61 = v391
	v62 = v392
	goto L16
L19:
	;
	v135 = (v123 - v34) >> (uint(int32(2)) % 32)
	v137 = v54 ^ int32(2147483647)
	if v137 < v135 {
		goto L5
	} else {
		goto L28
	}
L20:
	;
	if v62 != int32(37) {
		goto L18
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v117 = v61
	v123 = v61
	goto L19
L23:
	;
	v84 = v61
	v90 = v61
	goto L24
L24:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+int32(4))), 0, 4)))
	if v102 != int32(37) {
		v117 = v84
		v123 = v90
		goto L19
	} else {
		goto L26
	}
L25:
	;
	v117 = v108
	v123 = v106
	goto L19
L26:
	;
	v106 = v90 + int32(4)
	v108 = v84 + int32(8)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	if v109 == int32(37) {
		v84 = v108
		v90 = v106
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	if l0 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	if v34 != v123 {
		goto L38
	} else {
		goto L39
	}
L30:
	;
	if v34 == v123 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v148 = v34
	v151 = v135
	goto L32
L32:
	;
	v163 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v163&int32(32) != 0 {
		goto L29
	} else {
		goto L34
	}
L33:
	;
	goto L29
L34:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v167 = F_fputwc(m, v166, l0)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	return int32(0)
L36:
	;
	v174 = v151 - int32(1)
	if v174 != 0 {
		v148 = v148 + int32(4)
		v151 = v174
		goto L32
	} else {
		goto L37
	}
L37:
	;
	goto L33
L38:
	;
	v1435 = v117
	v1442 = v135
	v1449 = v48
	goto L6
L39:
	;
	goto L40
L40:
	;
	v198 = v117 + int32(4)
	v199 = int32(-1)
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	v203 = v201 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v203) {
		v214 = v198
		v215 = v201
		v216 = v48
		v217 = v199
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v220 = v215 - int32(32)
	if base.Ui32(int32(31)) < base.Ui32(v220) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	if v207 != int32(36) {
		v214 = v198
		v215 = v201
		v216 = v48
		v217 = int32(-1)
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 12, 4)))
	v214 = v117 + int32(12)
	v215 = v212
	v216 = int32(1)
	v217 = v203
	goto L41
L44:
	;
	v223 = int32(0)
	v604 = v214
	v611 = v223
	v613 = v223
	v614 = v223
	v615 = v199
	v618 = v216
	goto L11
L45:
	;
	goto L46
L46:
	;
	v227 = int32(1) << (uint(v220) % 32)
	if v227&int32(75913) == int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	if v281 == int32(42) {
		goto L57
	} else {
		goto L58
	}
L48:
	;
	v279 = v214
	v281 = v215
	v284 = int32(0)
	goto L47
L49:
	;
	goto L50
L50:
	;
	v235 = int32(0)
	v238 = v214 + int32(4)
	v246 = v227
	v248 = v235
	goto L52
L51:
	;
	v279 = v265 - int32(4)
	v281 = v259
	v284 = v258
	goto L47
L52:
	;
	v258 = v246 | v248
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	v260 = int32(32)
	v261 = v259 - v260
	if base.Ui32(v260) <= base.Ui32(v261) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v604 = v238
	v611 = int32(0)
	v613 = v235
	v614 = v258
	v615 = v199
	v618 = v216
	goto L11
L54:
	;
	goto L53
L55:
	;
	v265 = v238 + int32(4)
	v267 = int32(1) << (uint(v261) % 32)
	if v267&int32(75913) != 0 {
		v238 = v265
		v246 = v267
		v248 = v258
		goto L52
	} else {
		goto L56
	}
L56:
	;
	goto L51
L57:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 4, 4)))
	v298 = v296 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v298) {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	goto L59
L59:
	;
	v339 = int32(0)
	v341 = v281 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v341) {
		goto L69
	} else {
		goto L70
	}
L60:
	;
	if int32(0) <= v331 {
		v491 = v329
		v500 = v331
		v501 = v284
		v505 = v332
		goto L12
	} else {
		goto L68
	}
L61:
	;
	if v216 != 0 {
		goto L10
	} else {
		goto L64
	}
L62:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 8, 4)))
	if v301 != int32(36) {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v298<<(uint(int32(2))%32))), 0, 4))) = int32(10)
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 4, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v311<<(uint(int32(4))%32))), 0, 4)))
	v329 = v279 + int32(12)
	v331 = v315
	v332 = int32(1)
	goto L60
L64:
	;
	v318 = v279 + int32(4)
	if l0 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v321 = int32(0)
	v491 = v318
	v500 = v321
	v501 = v284
	v505 = v321
	goto L12
L66:
	;
	goto L67
L67:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v323 + int32(4)
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 4)))
	v329 = v318
	v331 = v327
	v332 = int32(0)
	goto L60
L68:
	;
	v491 = v329
	v500 = int32(0) - v331
	v501 = v284 | int32(8192)
	v505 = v332
	goto L12
L69:
	;
	v491 = v279
	v500 = v339
	v501 = v284
	v505 = v216
	goto L12
L70:
	;
	goto L71
L71:
	;
	v350 = v279
	v353 = v341
	v354 = v339
	goto L72
L72:
	;
	if base.Ui32(v354) <= base.Ui32(int32(214748364)) {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	goto L5
L74:
	;
	v369 = v354 * int32(10)
	v373 = base.B2i32(base.Ui32(v369^int32(2147483647)) < base.Ui32(v353))
	if base.Ui32(v369^int32(2147483647)) < base.Ui32(v353) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L76
L76:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 4, 4)))
	v387 = v382 - int32(48)
	if base.Ui32(v387) < base.Ui32(int32(10)) {
		v350 = v350 + int32(4)
		v353 = v387
		v354 = int32(-1)
		goto L72
	} else {
		goto L82
	}
L77:
	;
	v374 = int32(-1)
	goto L79
L78:
	;
	v374 = v369 + v353
	goto L79
L79:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 4, 4)))
	v377 = v350 + int32(4)
	v379 = v375 - int32(48)
	if base.Ui32(v379) < base.Ui32(int32(10)) {
		v350 = v377
		v353 = v379
		v354 = v374
		goto L72
	} else {
		goto L80
	}
L80:
	;
	if base.Ui32(v369^int32(2147483647)) < base.Ui32(v353) {
		goto L5
	} else {
		goto L81
	}
L81:
	;
	v491 = v377
	v500 = v374
	v501 = v284
	v505 = v216
	goto L12
L82:
	;
	goto L73
L83:
	;
	if v48 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v1514 = int32(0)
	goto L1
L85:
	;
	goto L86
L86:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if v397 == int32(0) {
		v455 = int32(1)
		goto L89
	} else {
		goto L90
	}
L87:
	;
	v467 = v455 << (uint(int32(2)) % 32)
	goto L99
L88:
	;
	F_pop_arg(m, l3+int32(144), v452, l2)
	mBase = m.M
	v1514 = int32(1)
	goto L1
L89:
	;
	goto L87
L90:
	;
	F_pop_arg(m, l3+int32(16), v397, l2)
	mBase = m.M
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	if v404 == int32(0) {
		v455 = int32(2)
		goto L89
	} else {
		goto L91
	}
L91:
	;
	F_pop_arg(m, l3+int32(32), v404, l2)
	mBase = m.M
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	if v411 == int32(0) {
		v455 = int32(3)
		goto L89
	} else {
		goto L92
	}
L92:
	;
	F_pop_arg(m, l3+int32(48), v411, l2)
	mBase = m.M
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4)))
	if v418 == int32(0) {
		v455 = int32(4)
		goto L89
	} else {
		goto L93
	}
L93:
	;
	F_pop_arg(m, l3-int32(-64), v418, l2)
	mBase = m.M
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	if v425 == int32(0) {
		v455 = int32(5)
		goto L89
	} else {
		goto L94
	}
L94:
	;
	F_pop_arg(m, l3+int32(80), v425, l2)
	mBase = m.M
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v432 == int32(0) {
		v455 = int32(6)
		goto L89
	} else {
		goto L95
	}
L95:
	;
	F_pop_arg(m, l3+int32(96), v432, l2)
	mBase = m.M
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4)))
	if v439 == int32(0) {
		v455 = int32(7)
		goto L89
	} else {
		goto L96
	}
L96:
	;
	F_pop_arg(m, l3+int32(112), v439, l2)
	mBase = m.M
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4)))
	if v446 == int32(0) {
		v455 = int32(8)
		goto L89
	} else {
		goto L97
	}
L97:
	;
	F_pop_arg(m, l3+int32(128), v446, l2)
	mBase = m.M
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 36, 4)))
	if v452 != 0 {
		goto L88
	} else {
		goto L98
	}
L98:
	;
	v455 = int32(9)
	goto L89
L99:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v467)), 0, 4)))
	if v484 != 0 {
		goto L2
	} else {
		goto L101
	}
L100:
	;
	v1514 = int32(1)
	goto L1
L101:
	;
	v487 = v467 + int32(4)
	if v487 != int32(40) {
		v467 = v487
		goto L99
	} else {
		goto L102
	}
L102:
	;
	goto L100
L103:
	;
	v604 = v491
	v611 = int32(0)
	v613 = v500
	v614 = v501
	v615 = v199
	v618 = v505
	goto L11
L104:
	;
	goto L105
L105:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 4, 4)))
	if v515 == int32(42) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 8, 4)))
	v520 = v518 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v520) {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	goto L108
L108:
	;
	v554 = v491 + int32(4)
	v555 = int32(1)
	v557 = v515 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v557) {
		goto L116
	} else {
		goto L117
	}
L109:
	;
	if v505 != 0 {
		goto L10
	} else {
		goto L112
	}
L110:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 12, 4)))
	if v523 != int32(36) {
		goto L109
	} else {
		goto L111
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v520<<(uint(int32(2))%32))), 0, 4))) = int32(10)
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 8, 4)))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v531<<(uint(int32(4))%32))), 0, 4)))
	v604 = v491 + int32(16)
	v611 = base.B2i32(int32(0) <= v537)
	v613 = v500
	v614 = v501
	v615 = v537
	v618 = v505
	goto L11
L112:
	;
	v541 = v491 + int32(8)
	if l0 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v604 = v541
	v611 = int32(1)
	v613 = v500
	v614 = v501
	v615 = int32(0)
	v618 = v505
	goto L11
L114:
	;
	goto L115
L115:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v546 + int32(4)
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 0, 4)))
	v604 = v541
	v611 = base.B2i32(int32(0) <= v550)
	v613 = v500
	v614 = v501
	v615 = v550
	v618 = v505
	goto L11
L116:
	;
	v604 = v554
	v611 = v555
	v613 = v500
	v614 = v501
	v615 = int32(0)
	v618 = v505
	goto L11
L117:
	;
	goto L118
L118:
	;
	v563 = v554
	v568 = int32(0)
	v571 = v557
	goto L119
L119:
	;
	if base.Ui32(v568) <= base.Ui32(int32(214748364)) {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	v604 = v597
	v611 = v555
	v613 = v500
	v614 = v501
	v615 = v595
	v618 = v505
	goto L11
L121:
	;
	v588 = v568 * int32(10)
	if base.Ui32(v588^int32(2147483647)) < base.Ui32(v571) {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	v595 = int32(-1)
	goto L123
L123:
	;
	v597 = v563 + int32(4)
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 4)))
	v600 = v598 - int32(48)
	if base.Ui32(v600) < base.Ui32(int32(10)) {
		v563 = v597
		v568 = v595
		v571 = v600
		goto L119
	} else {
		goto L127
	}
L124:
	;
	v593 = int32(-1)
	goto L126
L125:
	;
	v593 = v588 + v571
	goto L126
L126:
	;
	v595 = v593
	goto L123
L127:
	;
	goto L120
L128:
	;
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 4)))
	if base.Ui32(v645-int32(123)) < base.Ui32(int32(-58)) {
		goto L10
	} else {
		goto L130
	}
L129:
	;
	if v657 != int32(27) {
		goto L132
	} else {
		goto L133
	}
L130:
	;
	v651 = v625 + int32(4)
	v657 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645+v629*int32(58)+int32(8960735))), 0, 1))))
	if base.Ui32((v657-int32(1))&int32(255)) < base.Ui32(int32(8)) {
		v625 = v651
		v629 = v657
		goto L128
	} else {
		goto L131
	}
L131:
	;
	goto L129
L132:
	;
	if v657 == int32(0) {
		goto L10
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	if v217 < int32(0) {
		goto L9
	} else {
		goto L142
	}
L135:
	;
	if int32(0) <= v217 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v217<<(uint(int32(2))%32))), 0, 4))) = v657
	v676 = l3 + v217<<(uint(int32(4))%32)
	v677 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 8))) = v677
	v681 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676+int32(8))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 200, 8))) = v681
	goto L9
L137:
	;
	goto L138
L138:
	;
	if l0 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v1514 = int32(0)
	goto L1
L140:
	;
	goto L141
L141:
	;
	F_pop_arg(m, v24+int32(192), v657, l2)
	mBase = m.M
	goto L8
L142:
	;
	goto L10
L143:
	;
	goto L8
L144:
	;
	if v611&base.B2i32(v615 < int32(0)) != 0 {
		goto L5
	} else {
		goto L338
	}
L145:
	;
	if v974 == int32(0) {
		goto L235
	} else {
		goto L236
	}
L146:
	;
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 4)))
	v974 = v973
	goto L145
L147:
	;
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v949 == int32(0) {
		goto L229
	} else {
		goto L230
	}
L148:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 4)))
	v803 = int32(2147483647)
	if base.Ui32(v803) <= base.Ui32(v615) {
		goto L187
	} else {
		goto L188
	}
L149:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 4)))
	v798 = F_fputwc(m, v797, l0)
	mBase = m.M
	v799 = m.ExcPending
	if v799 != 0 {
		goto L35
	} else {
		goto L186
	}
L150:
	;
	v747 = int32(1)
	if base.Ui32(v613) <= base.Ui32(v747) {
		goto L165
	} else {
		goto L166
	}
L151:
	;
	switch v629 {
	case 0:
		goto L164
	case 1:
		goto L163
	case 2:
		goto L162
	case 3:
		goto L161
	case 4:
		goto L160
	default:
		goto L7
	case 6:
		goto L159
	case 7:
		goto L158
	}
L152:
	;
	v727 = v720 & int32(-45)
	goto L154
L153:
	;
	v727 = v720
	goto L154
L154:
	;
	if v629 != 0 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v728 = v727
	goto L157
L156:
	;
	v728 = v720
	goto L157
L157:
	;
	switch v728 - int32(67) {
	case 0:
		goto L149
	default:
		goto L144
	case 16:
		goto L148
	case 32:
		goto L150
	case 42:
		goto L147
	case 43:
		goto L151
	case 48:
		goto L146
	}
L158:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 8))) = base.I64_extend_i32_s(v54)
	goto L7
L159:
	;
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 0, 4))) = v54
	goto L7
L160:
	;
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 0, 1))) = uint8(v54)
	goto L7
L161:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 2))) = uint16(v54)
	goto L7
L162:
	;
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 0, 8))) = base.I64_extend_i32_s(v54)
	goto L7
L163:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733)), 0, 4))) = v54
	goto L7
L164:
	;
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 0, 4))) = v54
	goto L7
L165:
	;
	v750 = v747
	goto L167
L166:
	;
	v750 = v613
	goto L167
L167:
	;
	v752 = v614 & int32(8192)
	v754 = base.B2i32(base.Ui32(v613) < base.Ui32(int32(2)))
	if base.Ui32(v613) < base.Ui32(int32(2)) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 4)))
	v768 = v765 & int32(255)
	if base.Ui32(int32(128)) <= base.Ui32(v768) {
		goto L173
	} else {
		goto L174
	}
L169:
	;
	if v752 != 0 {
		goto L168
	} else {
		goto L170
	}
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 100, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 4))) = v750 - int32(1)
	v763 = F_fprintf(m, l0, int32(8505376), v24+int32(96))
	mBase = m.M
	v764 = m.ExcPending
	if v764 != 0 {
		goto L35
	} else {
		goto L171
	}
L171:
	;
	goto L168
L172:
	;
	v783 = F_fputwc(m, v782, l0)
	mBase = m.M
	v784 = m.ExcPending
	if v784 != 0 {
		goto L35
	} else {
		goto L182
	}
L173:
	;
	v771 = int32(-1)
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v777 != 0 {
		goto L176
	} else {
		goto L177
	}
L174:
	;
	v782 = v768
	goto L175
L175:
	;
	goto L172
L176:
	;
	v778 = v771
	goto L178
L177:
	;
	v778 = base.I32_extend8_s(v765) & int32(57343)
	goto L178
L178:
	;
	if v765 == int32(-1) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v781 = v771
	goto L181
L180:
	;
	v781 = v778
	goto L181
L181:
	;
	v782 = v781
	goto L175
L182:
	;
	if base.Ui32(v613) < base.Ui32(int32(2)) {
		v1435 = v651
		v1442 = v750
		v1449 = v618
		goto L6
	} else {
		goto L183
	}
L183:
	;
	if v752 == int32(0) {
		v1435 = v651
		v1442 = v750
		v1449 = v618
		goto L6
	} else {
		goto L184
	}
L184:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 4))) = v750 - int32(1)
	v795 = F_fprintf(m, l0, int32(8505376), v24+int32(80))
	mBase = m.M
	v796 = m.ExcPending
	if v796 != 0 {
		goto L35
	} else {
		goto L185
	}
L185:
	;
	v1435 = v651
	v1442 = v750
	v1449 = v618
	goto L6
L186:
	;
	v1435 = v651
	v1442 = int32(1)
	v1449 = v618
	goto L6
L187:
	;
	v806 = v803
	goto L189
L188:
	;
	v806 = v615
	goto L189
L189:
	;
	if v806 != 0 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	if v823 != 0 {
		goto L200
	} else {
		goto L201
	}
L191:
	;
	v807 = v801
	v809 = v806
	goto L194
L192:
	;
	goto L193
L193:
	;
	v823 = int32(0)
	goto L190
L194:
	;
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 0, 4)))
	if int32(0) == v810 {
		goto L196
	} else {
		goto L197
	}
L195:
	;
	goto L193
L196:
	;
	v823 = v807
	goto L190
L197:
	;
	goto L198
L198:
	;
	v815 = v809 - int32(1)
	if v815 != 0 {
		v807 = v807 + int32(4)
		v809 = v815
		goto L194
	} else {
		goto L199
	}
L199:
	;
	goto L195
L200:
	;
	v827 = (v823 - v801) >> (uint(int32(2)) % 32)
	goto L202
L201:
	;
	v827 = v806
	goto L202
L202:
	;
	if v615 < int32(0) {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801+v827<<(uint(int32(2))%32))), 0, 4)))
	if v833 != 0 {
		goto L5
	} else {
		goto L206
	}
L204:
	;
	goto L205
L205:
	;
	if v827 < v613 {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	goto L205
L207:
	;
	v835 = v613
	goto L209
L208:
	;
	v835 = v827
	goto L209
L209:
	;
	if v614&int32(8192) == int32(0) {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 116, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 112, 4))) = v835 - v827
	v847 = F_fprintf(m, l0, int32(8505376), v24+int32(112))
	mBase = m.M
	v848 = m.ExcPending
	if v848 != 0 {
		goto L35
	} else {
		goto L213
	}
L211:
	;
	goto L212
L212:
	;
	if v827 == int32(0) {
		goto L220
	} else {
		goto L221
	}
L213:
	;
	if v827 == int32(0) {
		v1435 = v651
		v1442 = v835
		v1449 = v618
		goto L6
	} else {
		goto L214
	}
L214:
	;
	v856 = v801
	v857 = v827
	goto L215
L215:
	;
	v872 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v872&int32(32) != 0 {
		v1435 = v651
		v1442 = v835
		v1449 = v618
		goto L6
	} else {
		goto L217
	}
L216:
	;
	v1435 = v651
	v1442 = v835
	v1449 = v618
	goto L6
L217:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 0, 4)))
	v876 = F_fputwc(m, v875, l0)
	mBase = m.M
	v877 = m.ExcPending
	if v877 != 0 {
		goto L35
	} else {
		goto L218
	}
L218:
	;
	v881 = v857 - int32(1)
	if v881 != 0 {
		v856 = v856 + int32(4)
		v857 = v881
		goto L215
	} else {
		goto L219
	}
L219:
	;
	goto L216
L220:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 128, 4))) = v835 - v827
	v943 = F_fprintf(m, l0, int32(8505376), v24+int32(128))
	mBase = m.M
	v944 = m.ExcPending
	if v944 != 0 {
		goto L35
	} else {
		goto L227
	}
L221:
	;
	v889 = v801
	v895 = v827
	goto L222
L222:
	;
	v905 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v905&int32(32) != 0 {
		goto L220
	} else {
		goto L224
	}
L223:
	;
	goto L220
L224:
	;
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 0, 4)))
	v909 = F_fputwc(m, v908, l0)
	mBase = m.M
	v910 = m.ExcPending
	if v910 != 0 {
		goto L35
	} else {
		goto L225
	}
L225:
	;
	v914 = v895 - int32(1)
	if v914 != 0 {
		v889 = v889 + int32(4)
		v895 = v914
		goto L222
	} else {
		goto L226
	}
L226:
	;
	goto L223
L227:
	;
	v1435 = v651
	v1442 = v835
	v1449 = v618
	goto L6
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 4))) = v971
	v974 = v971
	goto L145
L229:
	;
	v953 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v953
	v956 = v953
	goto L231
L230:
	;
	v956 = v949
	goto L231
L231:
	;
	v958 = v945 >> (uint(int32(31)) % 32)
	v960 = v945 ^ v958 - v958
	if base.Ui32(v960) <= base.Ui32(int32(79)) {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v964 = v960
	goto L234
L233:
	;
	v964 = int32(0)
	goto L234
L234:
	;
	v967 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v964<<(uint(int32(1))%32))), 8390192, 2))))
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956)), 20, 4)))
	v971 = F___lctrans_impl(m, v967+int32(8388608), v970)
	mBase = m.M
	goto L228
L235:
	;
	v977 = int32(8875817)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 4))) = v977
	v980 = v977
	goto L237
L236:
	;
	v980 = v974
	goto L237
L237:
	;
	if v615 == int32(0) {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	if base.Ui32(v1142) < base.Ui32(v613) {
		goto L288
	} else {
		goto L289
	}
L239:
	;
	v1142 = int32(0)
	goto L238
L240:
	;
	goto L241
L241:
	;
	v984 = int32(2147483647)
	if base.Ui32(v984) <= base.Ui32(v615) {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v987 = v984
	goto L244
L243:
	;
	v987 = v615
	goto L244
L244:
	;
	v995 = v980
	v998 = int32(0)
	goto L247
L245:
	;
	if int32(0) <= v615 {
		v1142 = v1129
		goto L238
	} else {
		goto L286
	}
L246:
	;
	if v1119 < int32(0) {
		goto L2
	} else {
		goto L285
	}
L247:
	;
	v1011 = v24 + int32(172)
	if v995 == int32(0) {
		goto L250
	} else {
		goto L251
	}
L248:
	;
	v1128 = v1122
	v1129 = v987
	goto L245
L249:
	;
	if v1119 <= int32(0) {
		goto L246
	} else {
		goto L283
	}
L250:
	;
	v1119 = int32(0)
	goto L249
L251:
	;
	goto L252
L252:
	;
	goto L255
L253:
	;
	v1119 = v1115
	goto L249
L254:
	;
	v1108 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1108)), 0, 4))) = int32(25)
	v1115 = int32(-1)
	goto L253
L255:
	;
	v1020 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995)), 0, 1))))
	v1021 = base.I32_extend8_s(v1020)
	if int32(0) <= v1021 {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	if v1011 != 0 {
		goto L259
	} else {
		goto L260
	}
L257:
	;
	goto L258
L258:
	;
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v1028 == int32(0) {
		goto L262
	} else {
		goto L263
	}
L259:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 0, 4))) = v1020
	goto L261
L260:
	;
	goto L261
L261:
	;
	v1119 = base.B2i32(v1021 != int32(0))
	goto L249
L262:
	;
	if v1011 == int32(0) {
		v1115 = int32(1)
		goto L253
	} else {
		goto L265
	}
L263:
	;
	goto L264
L264:
	;
	v1039 = v1020 - int32(194)
	if base.Ui32(int32(50)) < base.Ui32(v1039) {
		goto L254
	} else {
		goto L266
	}
L265:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 0, 4))) = v1021 & int32(57343)
	v1119 = int32(1)
	goto L249
L266:
	;
	v1044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1039<<(uint(int32(2))%32))), 8960560, 4)))
	goto L268
L268:
	;
	goto L269
L269:
	;
	v1054 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995)), 1, 1))))
	v1056 = int32(base.Ui32(v1054) >> (uint(int32(3)) % 32))
	if base.Ui32(int32(7)) < base.Ui32(v1056-int32(16)|(v1056+v1044>>(uint(int32(26))%32))) {
		goto L254
	} else {
		goto L271
	}
L271:
	;
	v1069 = v1054 - int32(128) | v1044<<(uint(int32(6))%32)
	if int32(0) <= v1069 {
		goto L272
	} else {
		goto L273
	}
L272:
	;
	if v1011 == int32(0) {
		v1115 = int32(2)
		goto L253
	} else {
		goto L275
	}
L273:
	;
	goto L274
L274:
	;
	v1077 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995)), 2, 1))))
	v1079 = v1077 - int32(128)
	if base.Ui32(int32(63)) < base.Ui32(v1079) {
		goto L254
	} else {
		goto L276
	}
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 0, 4))) = v1069
	v1119 = int32(2)
	goto L249
L276:
	;
	v1083 = v1069 << (uint(int32(6)) % 32)
	v1084 = v1079 | v1083
	if int32(0) <= v1083 {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	if v1011 == int32(0) {
		v1115 = int32(3)
		goto L253
	} else {
		goto L280
	}
L278:
	;
	goto L279
L279:
	;
	v1092 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995)), 3, 1))))
	v1094 = v1092 - int32(128)
	if base.Ui32(int32(63)) < base.Ui32(v1094) {
		goto L254
	} else {
		goto L281
	}
L280:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 0, 4))) = v1084
	v1119 = int32(3)
	goto L249
L281:
	;
	if v1011 == int32(0) {
		v1115 = int32(4)
		goto L253
	} else {
		goto L282
	}
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 0, 4))) = v1094 | v1084<<(uint(int32(6))%32)
	v1119 = int32(4)
	goto L249
L283:
	;
	v1122 = v995 + v1119
	v1124 = v998 + int32(1)
	if v987 != v1124 {
		v995 = v1122
		v998 = v1124
		goto L247
	} else {
		goto L284
	}
L284:
	;
	goto L248
L285:
	;
	v1128 = v995
	v1129 = v998
	goto L245
L286:
	;
	v1132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1128)), 0, 1))))
	if v1132 != 0 {
		goto L5
	} else {
		goto L287
	}
L287:
	;
	v1142 = v1129
	goto L238
L288:
	;
	v1155 = v613
	goto L290
L289:
	;
	v1155 = v1142
	goto L290
L290:
	;
	v1157 = v614 & int32(8192)
	if v1157 == int32(0) {
		goto L291
	} else {
		goto L292
	}
L291:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 164, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 160, 4))) = v1155 - v1142
	v1167 = F_fprintf(m, l0, int32(8505376), v24+int32(160))
	mBase = m.M
	v1168 = m.ExcPending
	if v1168 != 0 {
		goto L35
	} else {
		goto L294
	}
L292:
	;
	goto L293
L293:
	;
	if v1142 != 0 {
		goto L295
	} else {
		goto L296
	}
L294:
	;
	goto L293
L295:
	;
	v1174 = v980
	v1175 = v1142
	goto L298
L296:
	;
	goto L297
L297:
	;
	if v1157 == int32(0) {
		v1435 = v651
		v1442 = v1155
		v1449 = v618
		goto L6
	} else {
		goto L336
	}
L298:
	;
	v1191 = v24 + int32(172)
	if v1174 == int32(0) {
		goto L301
	} else {
		goto L302
	}
L299:
	;
	goto L297
L300:
	;
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 172, 4)))
	v1301 = F_fputwc(m, v1300, l0)
	mBase = m.M
	v1302 = m.ExcPending
	if v1302 != 0 {
		goto L35
	} else {
		goto L334
	}
L301:
	;
	v1299 = int32(0)
	goto L300
L302:
	;
	goto L303
L303:
	;
	goto L306
L304:
	;
	v1299 = v1295
	goto L300
L305:
	;
	v1288 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1288)), 0, 4))) = int32(25)
	v1295 = int32(-1)
	goto L304
L306:
	;
	v1200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 0, 1))))
	v1201 = base.I32_extend8_s(v1200)
	if int32(0) <= v1201 {
		goto L307
	} else {
		goto L308
	}
L307:
	;
	if v1191 != 0 {
		goto L310
	} else {
		goto L311
	}
L308:
	;
	goto L309
L309:
	;
	v1208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18769992, 0, 4)))
	if v1208 == int32(0) {
		goto L313
	} else {
		goto L314
	}
L310:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 0, 4))) = v1200
	goto L312
L311:
	;
	goto L312
L312:
	;
	v1299 = base.B2i32(v1201 != int32(0))
	goto L300
L313:
	;
	if v1191 == int32(0) {
		v1295 = int32(1)
		goto L304
	} else {
		goto L316
	}
L314:
	;
	goto L315
L315:
	;
	v1219 = v1200 - int32(194)
	if base.Ui32(int32(50)) < base.Ui32(v1219) {
		goto L305
	} else {
		goto L317
	}
L316:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 0, 4))) = v1201 & int32(57343)
	v1299 = int32(1)
	goto L300
L317:
	;
	v1224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1219<<(uint(int32(2))%32))), 8960560, 4)))
	goto L319
L319:
	;
	goto L320
L320:
	;
	v1234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 1, 1))))
	v1236 = int32(base.Ui32(v1234) >> (uint(int32(3)) % 32))
	if base.Ui32(int32(7)) < base.Ui32(v1236-int32(16)|(v1236+v1224>>(uint(int32(26))%32))) {
		goto L305
	} else {
		goto L322
	}
L322:
	;
	v1249 = v1234 - int32(128) | v1224<<(uint(int32(6))%32)
	if int32(0) <= v1249 {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	if v1191 == int32(0) {
		v1295 = int32(2)
		goto L304
	} else {
		goto L326
	}
L324:
	;
	goto L325
L325:
	;
	v1257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 2, 1))))
	v1259 = v1257 - int32(128)
	if base.Ui32(int32(63)) < base.Ui32(v1259) {
		goto L305
	} else {
		goto L327
	}
L326:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 0, 4))) = v1249
	v1299 = int32(2)
	goto L300
L327:
	;
	v1263 = v1249 << (uint(int32(6)) % 32)
	v1264 = v1259 | v1263
	if int32(0) <= v1263 {
		goto L328
	} else {
		goto L329
	}
L328:
	;
	if v1191 == int32(0) {
		v1295 = int32(3)
		goto L304
	} else {
		goto L331
	}
L329:
	;
	goto L330
L330:
	;
	v1272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 3, 1))))
	v1274 = v1272 - int32(128)
	if base.Ui32(int32(63)) < base.Ui32(v1274) {
		goto L305
	} else {
		goto L332
	}
L331:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 0, 4))) = v1264
	v1299 = int32(3)
	goto L300
L332:
	;
	if v1191 == int32(0) {
		v1295 = int32(4)
		goto L304
	} else {
		goto L333
	}
L333:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 0, 4))) = v1274 | v1264<<(uint(int32(6))%32)
	v1299 = int32(4)
	goto L300
L334:
	;
	v1305 = v1175 - int32(1)
	if v1305 != 0 {
		v1174 = v1174 + v1299
		v1175 = v1305
		goto L298
	} else {
		goto L335
	}
L335:
	;
	goto L299
L336:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 148, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 144, 4))) = v1155 - v1142
	v1336 = F_fprintf(m, l0, int32(8505376), v24+int32(144))
	mBase = m.M
	v1337 = m.ExcPending
	if v1337 != 0 {
		goto L35
	} else {
		goto L337
	}
L337:
	;
	v1435 = v651
	v1442 = v1155
	v1449 = v618
	goto L6
L338:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(72))), 0, 4))) = v728
	v1343 = v728 | int32(32)
	v1346 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1343+int32(8960671))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(68))), 0, 4))) = v1346
	v1351 = v614 ^ int32(-1)
	v1352 = int32(16)
	v1354 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24-int32(-64))), 0, 4))) = int32(base.Ui32(v1351)>>(uint(v1352)%32))&v1354 + int32(8824529)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 60, 4))) = v1351&v1354 + int32(8929410)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 56, 4))) = int32(base.Ui32(v1351)>>(uint(int32(13))%32))&v1354 + int32(8862721)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 52, 4))) = int32(base.Ui32(v1351)>>(uint(int32(11))%32))&v1354 + int32(8863483)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 48, 4))) = int32(base.Ui32(v1351)>>(uint(int32(3))%32))&v1354 + int32(8912119)
	v1391 = F_snprintf(m, v24+int32(176), v1352, int32(8707339), v24+int32(48))
	mBase = m.M
	v1392 = m.ExcPending
	if v1392 != 0 {
		goto L35
	} else {
		goto L339
	}
L339:
	;
	v1394 = v1343 - int32(97)
	if base.Ui32(int32(23)) < base.Ui32(v1394) {
		goto L7
	} else {
		goto L340
	}
L340:
	;
	v1398 = int32(1) << (uint(v1394) % 32)
	if v1398&int32(9486600) == int32(0) {
		goto L341
	} else {
		goto L342
	}
L341:
	;
	if v1398&int32(113) == int32(0) {
		goto L7
	} else {
		goto L344
	}
L342:
	;
	goto L343
L343:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4))) = v613
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 36, 4))) = v615
	v1423 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 8))) = v1423
	v1429 = F_fprintf(m, l0, v24+int32(176), v24+int32(32))
	mBase = m.M
	v1430 = m.ExcPending
	if v1430 != 0 {
		goto L35
	} else {
		goto L346
	}
L344:
	;
	v1409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(16))), 0, 8))) = v1409
	v1413 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 200, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(24))), 0, 8))) = v1413
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v613
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v615
	v1419 = F_fprintf(m, l0, v24+int32(176), v24)
	mBase = m.M
	v1420 = m.ExcPending
	if v1420 != 0 {
		goto L35
	} else {
		goto L345
	}
L345:
	;
	v1435 = v651
	v1442 = v1419
	v1449 = v618
	goto L6
L346:
	;
	v1435 = v651
	v1442 = v1429
	v1449 = v618
	goto L6
L347:
	;
	goto L5
}
func F_wqueue_unlink_from_queue(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	if l1 == v4 {
		v17 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 88, 4))) = v7
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v9
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v11 != l1 {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
			v17 = v13 - int32(84)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v17
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4))) = int32(0)
	return
}
func F_write_data_suffix(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l1 == v3 {
		v62 = v3
		m.G0 = v7 + int32(16)
		return v62
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 560, 4)))
		if v13&int32(4) == int32(0) {
			v62 = v3
			m.G0 = v7 + int32(16)
			return v62
		} else {
			v18 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 11, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v18
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 420, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 416, 4)))
			if base.Ui32(v23+int32(7)) <= base.Ui32(v22) {
				v27 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3, 4))) = v27
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v27
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 416, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 416, 4))) = v31 + int32(7)
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 101392, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 101392, 8))) = v45 + int64(7)
				v62 = int32(0)
				m.G0 = v7 + int32(16)
				return v62
			} else {
				v40 = F__my_b_write(m, v11+int32(376), v7+int32(8), int32(7))
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					if v40 != 0 {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v51 = m.G1
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(368))), 0, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v55
						F_mi_check_print_error(m, v50, int32(8638779), v7)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							v62 = int32(1)
							m.G0 = v7 + int32(16)
							return v62
						}
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 101392, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 101392, 8))) = v45 + int64(7)
						v62 = int32(0)
						m.G0 = v7 + int32(16)
						return v62
					}
				}
			}
		}
	}
}
func F_wt_resource_id_memcmp(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v12 int64
	_ = v12
	v3 = int32(8)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v3)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v3)), 0, 4)))
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	return base.B2i32(base.I64_extend_i32_u(v5^v8)|(v11^v12) != int64(0))
}
