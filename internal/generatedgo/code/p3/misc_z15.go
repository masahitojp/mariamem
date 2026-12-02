package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"math"
	"sync/atomic"
	"unsafe"
)

func F__Z15comp_lt_creatorb(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	if l0 != 0 {
		v4 = int32(18544972)
	} else {
		v4 = int32(18544968)
	}
	return v4
}
func F__Z15compr_int_writePhy(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int64
	_ = v17
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	v10 = l0 & int32(-8)
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
	v12 = int64(-1)
	v14 = l0 & int32(7)
	v15 = int32(3)
	v16 = v14 << (uint(v15) % 32)
	v17 = base.I64_extend_i32_u(v16)
	v27 = int32(66) - base.I32_wrap_i64(base.I64_clz(l1|int64(1)))
	v29 = int32(base.Ui32(v27) >> (uint(v15) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v11&(v12<<(uint(v17)%64)^v12) | (base.I64_extend_i32_u(v29-int32(base.Ui32(v27)>>(uint(int32(6))%32)))|l1<<(uint(int64(3))%64))<<(uint(v17)%64)
	v41 = v29 + int32(1)
	v44 = int32(base.Ui32(v41)>>(uint(v15)%32)) | v41
	if base.Ui32(int32(8)) <= base.Ui32(v44+v14) {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = int64(base.Ui64(l1) >> (uint(base.I64_extend_i32_u(int32(61)-v16)) % 64))
	} else {
	}
	return l0 + v44
}
func F__Z15fil_crypt_checkP17fil_space_crypt_tPKc(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v11 = base.B2i32(v9 != int32(-1))
	if v11 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l1
		F__Z15sql_print_errorPKcz(m, int32(8508234), v7)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			m.ExcPending = 0
			m.G0 = v7
			F__ZSt9terminatev(m)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(100))), 0, 4)))
			if l0 == int32(0) {
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v40 == int32(0) {
				} else {
					v44 = F_malloc_usable_size(m, l0)
					mBase = m.M
					v47 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v44))
				}
			}
			F_dlfree(m, l0)
			mBase = m.M
			m.G0 = v7 + int32(16)
			return v11
		}
	} else {
		m.G0 = v7 + int32(16)
		return v11
	}
}
func F__Z15fsp_header_initP11fil_space_tjP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v129 int64
	_ = v129
	var v132 int64
	_ = v132
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v171 int32
	_ = v171
	var v175 int64
	_ = v175
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v203 int32
	_ = v203
	var v208 int64
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v253 int64
	_ = v253
	var v256 int64
	_ = v256
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v295 int32
	_ = v295
	var v299 int64
	_ = v299
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v327 int32
	_ = v327
	var v330 int64
	_ = v330
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v360 int64
	_ = v360
	var v363 int64
	_ = v363
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v402 int32
	_ = v402
	var v406 int64
	_ = v406
	var v407 int32
	_ = v407
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v434 int32
	_ = v434
	var v439 int64
	_ = v439
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v462 int64
	_ = v462
	var v465 int64
	_ = v465
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v504 int32
	_ = v504
	var v508 int64
	_ = v508
	var v509 int32
	_ = v509
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v536 int32
	_ = v536
	var v541 int64
	_ = v541
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v564 int64
	_ = v564
	var v567 int64
	_ = v567
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v578 int32
	_ = v578
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v594 int32
	_ = v594
	var v606 int32
	_ = v606
	var v610 int64
	_ = v610
	var v611 int32
	_ = v611
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v638 int32
	_ = v638
	var v643 int64
	_ = v643
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v666 int64
	_ = v666
	var v669 int64
	_ = v669
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v680 int32
	_ = v680
	var v685 int32
	_ = v685
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v696 int32
	_ = v696
	var v708 int32
	_ = v708
	var v712 int64
	_ = v712
	var v713 int32
	_ = v713
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v740 int32
	_ = v740
	var v745 int64
	_ = v745
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v757 int32
	_ = v757
	var v761 int32
	_ = v761
	var v768 int64
	_ = v768
	var v771 int64
	_ = v771
	var v774 int32
	_ = v774
	var v776 int32
	_ = v776
	var v782 int32
	_ = v782
	var v787 int32
	_ = v787
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v794 int32
	_ = v794
	var v798 int32
	_ = v798
	var v810 int32
	_ = v810
	var v814 int64
	_ = v814
	var v815 int32
	_ = v815
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v842 int32
	_ = v842
	var v847 int64
	_ = v847
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v854 int32
	_ = v854
	var v859 int32
	_ = v859
	var v863 int32
	_ = v863
	var v870 int64
	_ = v870
	var v873 int64
	_ = v873
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v884 int32
	_ = v884
	var v889 int32
	_ = v889
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v896 int32
	_ = v896
	var v900 int32
	_ = v900
	var v912 int32
	_ = v912
	var v916 int64
	_ = v916
	var v917 int32
	_ = v917
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v928 int32
	_ = v928
	var v931 int32
	_ = v931
	var v944 int32
	_ = v944
	var v949 int64
	_ = v949
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v961 int32
	_ = v961
	var v965 int32
	_ = v965
	var v972 int64
	_ = v972
	var v975 int64
	_ = v975
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v986 int32
	_ = v986
	var v991 int32
	_ = v991
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v998 int32
	_ = v998
	var v1002 int32
	_ = v1002
	var v1014 int32
	_ = v1014
	var v1018 int64
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1026 int32
	_ = v1026
	var v1027 int32
	_ = v1027
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1046 int32
	_ = v1046
	var v1051 int64
	_ = v1051
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1063 int32
	_ = v1063
	var v1067 int32
	_ = v1067
	var v1074 int64
	_ = v1074
	var v1077 int64
	_ = v1077
	var v1080 int32
	_ = v1080
	var v1082 int32
	_ = v1082
	var v1088 int32
	_ = v1088
	var v1093 int32
	_ = v1093
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1100 int32
	_ = v1100
	var v1104 int32
	_ = v1104
	var v1116 int32
	_ = v1116
	var v1120 int64
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1132 int32
	_ = v1132
	var v1135 int32
	_ = v1135
	var v1148 int32
	_ = v1148
	var v1153 int64
	_ = v1153
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1160 int32
	_ = v1160
	var v1165 int32
	_ = v1165
	var v1169 int32
	_ = v1169
	var v1176 int64
	_ = v1176
	var v1179 int64
	_ = v1179
	var v1182 int32
	_ = v1182
	var v1184 int32
	_ = v1184
	var v1190 int32
	_ = v1190
	var v1195 int32
	_ = v1195
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1202 int32
	_ = v1202
	var v1206 int32
	_ = v1206
	var v1218 int32
	_ = v1218
	var v1222 int64
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1230 int32
	_ = v1230
	var v1231 int32
	_ = v1231
	var v1234 int32
	_ = v1234
	var v1237 int32
	_ = v1237
	var v1250 int32
	_ = v1250
	var v1255 int64
	_ = v1255
	var v1258 int32
	_ = v1258
	var v1259 int32
	_ = v1259
	var v1260 int32
	_ = v1260
	var v1262 int32
	_ = v1262
	var v1267 int32
	_ = v1267
	var v1271 int32
	_ = v1271
	var v1278 int64
	_ = v1278
	var v1281 int64
	_ = v1281
	var v1284 int32
	_ = v1284
	var v1286 int32
	_ = v1286
	var v1292 int32
	_ = v1292
	var v1297 int32
	_ = v1297
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1304 int32
	_ = v1304
	var v1308 int32
	_ = v1308
	var v1320 int32
	_ = v1320
	var v1324 int64
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1332 int32
	_ = v1332
	var v1333 int32
	_ = v1333
	var v1336 int32
	_ = v1336
	var v1339 int32
	_ = v1339
	var v1352 int32
	_ = v1352
	var v1357 int64
	_ = v1357
	var v1360 int32
	_ = v1360
	var v1361 int32
	_ = v1361
	var v1362 int32
	_ = v1362
	var v1364 int32
	_ = v1364
	var v1369 int32
	_ = v1369
	var v1373 int32
	_ = v1373
	var v1377 int32
	_ = v1377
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
	var v1390 int32
	_ = v1390
	var v1395 int32
	_ = v1395
	var v1398 int32
	_ = v1398
	var v1405 int32
	_ = v1405
	v4 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v8&int32(16) == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = int32(base.Ui32(v8)>>(uint(int32(1))%32)) & int32(7)
	if v17 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v21 = v4
	goto L3
L3:
	;
	v23 = F__Z22buf_LRU_get_free_block11buf_LRU_get(m, int32(0))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v20 = int32(512) << (uint(v17) % 32)
	goto L6
L5:
	;
	v20 = int32(0)
	goto L6
L6:
	;
	v21 = v20
	goto L3
L7:
	;
	return int32(0)
L8:
	;
	F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, l2, l0)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v30 = F__Z15buf_page_createP11fil_space_tjmP5mtr_tP11buf_block_t(m, l0, int32(0), v21, l2, v23)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	if v30 != v23 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	F__ZN10buf_pool_t10free_blockEP11buf_block_t(m, v23)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L7
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = l1
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v39 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L13
L15:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	base.MemoryFill(m, v40, int32(0), v39)
	goto L17
L16:
	;
	goto L17
L17:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v45 = base.I32_wrap_i64(v44)
	v46 = int32(16)
	v49 = int32(-16711936)
	v51 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = int32(base.Ui32((v45^base.I32_rotr(v45, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v45, v51)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 8))) = int64(-1)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	v63 = base.I32_wrap_i64(int64(base.Ui64(v44) >> (uint(int64(32)) % 64)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 34, 4))) = int32(base.Ui32((v63^base.I32_rotr(v63, v46))&v49)>>(uint(v51)%32)) ^ base.I32_rotr(v63, v51)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 172, 4)))
	if v75 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v78 = base.AtomicLoad32_16u(m, v30, int32(178))
	v80 = v78 & int32(7)
	if v80 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	F__ZN5mtr_t4initEP11buf_block_t(m, l2, v30)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L7
	} else {
		goto L27
	}
L21:
	;
	v83 = int32(512) << (uint(v80) % 32)
	goto L23
L22:
	;
	v83 = int32(0)
	goto L23
L23:
	;
	if v83 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	base.MemoryFill(m, v75, int32(0), v83)
	goto L26
L25:
	;
	goto L26
L26:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 172, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4))) = v88
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 172, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 8))) = int64(-1)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 172, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 34, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 34, 4))) = v95
	goto L20
L27:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m, l2, v30, v100+int32(24), int32(8))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L7
	} else {
		goto L28
	}
L28:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v110 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l2, v30, v106+int32(38), v109)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	v118 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 46, 4))) = int32(base.Ui32((l1^base.I32_rotr(l1, int32(16)))&int32(-16711936))>>(uint(v118)%32)) ^ base.I32_rotr(l1, v118)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v129) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v203&int32(1) == int32(0) {
		goto L48
	} else {
		goto L49
	}
L31:
	;
	v132 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8))), uint64(v132))
	goto L30
L32:
	;
	goto L33
L33:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v137 = v135 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v137)
	if v135&int32(3) == int32(1) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	goto L30
L35:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v143 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v151 = v148
	v152 = v143 << (uint(int32(3)) % 32)
	goto L37
L37:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	if v155 != v30 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	goto L34
L39:
	;
	v187 = int32(8)
	v190 = v152 - v187
	if v190 != 0 {
		v151 = v151 + v187
		v152 = v190
		goto L37
	} else {
		goto L47
	}
L40:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(4))), 0, 4)))
	if v159&int32(6) == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	if v159&int32(16) != 0 {
		goto L34
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151+int32(4))), 0, 4))) = v159 | int32(16)
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v171&int32(8) != 0 {
		goto L34
	} else {
		goto L43
	}
L43:
	;
	v175 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8)))))
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v175) < base.Ui64(int64(2)) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v183 = int32(8)
	goto L46
L45:
	;
	v183 = int32(0)
	goto L46
L46:
	;
	v184 = v176&int32(247) | v183
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v184)
	goto L30
L47:
	;
	goto L38
L48:
	;
	v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v212 = v112 + int32(46)
	v213 = v212 - v124
	v216 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v208, v30, int32(4), int32(1), v213&int32(65535))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L7
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v233 = v231 & int32(134217727)
	if v233 == int32(0) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4))) = v218
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v222 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 516, 4))) = v216 - v220 - v222
	v226 = v213 + v222
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v226)
	goto L50
L52:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 66, 4))) = int32(-1)
	v360 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v360) {
		goto L75
	} else {
		goto L76
	}
L53:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	v242 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 54, 4))) = int32(base.Ui32((v233^base.I32_rotr(v233, int32(16)))&int32(-16711936))>>(uint(v242)%32)) ^ base.I32_rotr(v233, v242)
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v253) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v327&int32(1) != 0 {
		goto L52
	} else {
		goto L72
	}
L55:
	;
	v256 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8))), uint64(v256))
	goto L54
L56:
	;
	goto L57
L57:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v261 = v259 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v261)
	if v259&int32(3) == int32(1) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	goto L54
L59:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v267 == int32(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v275 = v272
	v276 = v267 << (uint(int32(3)) % 32)
	goto L61
L61:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4)))
	if v279 != v30 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L58
L63:
	;
	v311 = int32(8)
	v314 = v276 - v311
	if v314 != 0 {
		v275 = v275 + v311
		v276 = v314
		goto L61
	} else {
		goto L71
	}
L64:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+int32(4))), 0, 4)))
	if v283&int32(6) == int32(0) {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	if v283&int32(16) != 0 {
		goto L58
	} else {
		goto L66
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+int32(4))), 0, 4))) = v283 | int32(16)
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v295&int32(8) != 0 {
		goto L58
	} else {
		goto L67
	}
L67:
	;
	v299 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8)))))
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v299) < base.Ui64(int64(2)) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v307 = int32(8)
	goto L70
L69:
	;
	v307 = int32(0)
	goto L70
L70:
	;
	v308 = v300&int32(247) | v307
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v308)
	goto L54
L71:
	;
	goto L62
L72:
	;
	v330 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v334 = v236 + int32(54)
	v335 = v334 - v248
	v338 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v330, v30, int32(4), int32(1), v335&int32(65535))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L7
	} else {
		goto L73
	}
L73:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 4))) = v340
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v344 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 516, 4))) = v338 - v342 - v344
	v348 = v335 + v344
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v348)
	goto L52
L74:
	;
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v434&int32(1) == int32(0) {
		goto L92
	} else {
		goto L93
	}
L75:
	;
	v363 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8))), uint64(v363))
	goto L74
L76:
	;
	goto L77
L77:
	;
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v368 = v366 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v368)
	if v366&int32(3) == int32(1) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	goto L74
L79:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v374 == int32(0) {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v382 = v379
	v383 = v374 << (uint(int32(3)) % 32)
	goto L81
L81:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 4)))
	if v386 != v30 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	goto L78
L83:
	;
	v418 = int32(8)
	v421 = v383 - v418
	if v421 != 0 {
		v382 = v382 + v418
		v383 = v421
		goto L81
	} else {
		goto L91
	}
L84:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+int32(4))), 0, 4)))
	if v390&int32(6) == int32(0) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	if v390&int32(16) != 0 {
		goto L78
	} else {
		goto L86
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382+int32(4))), 0, 4))) = v390 | int32(16)
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v402&int32(8) != 0 {
		goto L78
	} else {
		goto L87
	}
L87:
	;
	v406 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8)))))
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v406) < base.Ui64(int64(2)) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v414 = int32(8)
	goto L90
L89:
	;
	v414 = int32(0)
	goto L90
L90:
	;
	v415 = v407&int32(247) | v414
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v415)
	goto L74
L91:
	;
	goto L82
L92:
	;
	v439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v442 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v439, v30, int32(2), int32(66))
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L7
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 72, 4))) = int32(-1)
	v462 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v462) {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	v444 = int32(65284)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 2))) = uint16(v444)
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 516, 4))) = v442 - v446 - int32(6)
	v451 = int32(70)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v451)
	goto L94
L96:
	;
	v536 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v536&int32(1) == int32(0) {
		goto L114
	} else {
		goto L115
	}
L97:
	;
	v465 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8))), uint64(v465))
	goto L96
L98:
	;
	goto L99
L99:
	;
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v470 = v468 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v470)
	if v468&int32(3) == int32(1) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	goto L96
L101:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v476 == int32(0) {
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v484 = v481
	v485 = v476 << (uint(int32(3)) % 32)
	goto L103
L103:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 4)))
	if v488 != v30 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	goto L100
L105:
	;
	v520 = int32(8)
	v523 = v485 - v520
	if v523 != 0 {
		v484 = v484 + v520
		v485 = v523
		goto L103
	} else {
		goto L113
	}
L106:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484+int32(4))), 0, 4)))
	if v492&int32(6) == int32(0) {
		goto L105
	} else {
		goto L107
	}
L107:
	;
	if v492&int32(16) != 0 {
		goto L100
	} else {
		goto L108
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484+int32(4))), 0, 4))) = v492 | int32(16)
	v504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v504&int32(8) != 0 {
		goto L100
	} else {
		goto L109
	}
L109:
	;
	v508 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8)))))
	v509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v508) < base.Ui64(int64(2)) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v516 = int32(8)
	goto L112
L111:
	;
	v516 = int32(0)
	goto L112
L112:
	;
	v517 = v509&int32(247) | v516
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v517)
	goto L96
L113:
	;
	goto L104
L114:
	;
	v541 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v544 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v541, v30, int32(2), int32(72))
	mBase = m.M
	v545 = m.ExcPending
	if v545 != 0 {
		goto L7
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 82, 4))) = int32(-1)
	v564 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v564) {
		goto L119
	} else {
		goto L120
	}
L117:
	;
	v546 = int32(65284)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 2))) = uint16(v546)
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 516, 4))) = v544 - v548 - int32(6)
	v553 = int32(76)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v553)
	goto L116
L118:
	;
	v638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v638&int32(1) == int32(0) {
		goto L136
	} else {
		goto L137
	}
L119:
	;
	v567 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8))), uint64(v567))
	goto L118
L120:
	;
	goto L121
L121:
	;
	v570 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v572 = v570 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v572)
	if v570&int32(3) == int32(1) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	goto L118
L123:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v578 == int32(0) {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v586 = v583
	v587 = v578 << (uint(int32(3)) % 32)
	goto L125
L125:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 4)))
	if v590 != v30 {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	goto L122
L127:
	;
	v622 = int32(8)
	v625 = v587 - v622
	if v625 != 0 {
		v586 = v586 + v622
		v587 = v625
		goto L125
	} else {
		goto L135
	}
L128:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586+int32(4))), 0, 4)))
	if v594&int32(6) == int32(0) {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	if v594&int32(16) != 0 {
		goto L122
	} else {
		goto L130
	}
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586+int32(4))), 0, 4))) = v594 | int32(16)
	v606 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v606&int32(8) != 0 {
		goto L122
	} else {
		goto L131
	}
L131:
	;
	v610 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8)))))
	v611 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v610) < base.Ui64(int64(2)) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v618 = int32(8)
	goto L134
L133:
	;
	v618 = int32(0)
	goto L134
L134:
	;
	v619 = v611&int32(247) | v618
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v619)
	goto L118
L135:
	;
	goto L126
L136:
	;
	v643 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v646 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v643, v30, int32(2), int32(82))
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		goto L7
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 88, 4))) = int32(-1)
	v666 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v666) {
		goto L141
	} else {
		goto L142
	}
L139:
	;
	v648 = int32(65284)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 2))) = uint16(v648)
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 516, 4))) = v646 - v650 - int32(6)
	v655 = int32(86)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v655)
	goto L138
L140:
	;
	v740 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v740&int32(1) == int32(0) {
		goto L158
	} else {
		goto L159
	}
L141:
	;
	v669 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8))), uint64(v669))
	goto L140
L142:
	;
	goto L143
L143:
	;
	v672 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v674 = v672 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v674)
	if v672&int32(3) == int32(1) {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	goto L140
L145:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v680 == int32(0) {
		goto L144
	} else {
		goto L146
	}
L146:
	;
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v688 = v685
	v689 = v680 << (uint(int32(3)) % 32)
	goto L147
L147:
	;
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	if v692 != v30 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	goto L144
L149:
	;
	v724 = int32(8)
	v727 = v689 - v724
	if v727 != 0 {
		v688 = v688 + v724
		v689 = v727
		goto L147
	} else {
		goto L157
	}
L150:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688+int32(4))), 0, 4)))
	if v696&int32(6) == int32(0) {
		goto L149
	} else {
		goto L151
	}
L151:
	;
	if v696&int32(16) != 0 {
		goto L144
	} else {
		goto L152
	}
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688+int32(4))), 0, 4))) = v696 | int32(16)
	v708 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v708&int32(8) != 0 {
		goto L144
	} else {
		goto L153
	}
L153:
	;
	v712 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8)))))
	v713 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v712) < base.Ui64(int64(2)) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v720 = int32(8)
	goto L156
L155:
	;
	v720 = int32(0)
	goto L156
L156:
	;
	v721 = v713&int32(247) | v720
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v721)
	goto L140
L157:
	;
	goto L148
L158:
	;
	v745 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v748 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v745, v30, int32(2), int32(88))
	mBase = m.M
	v749 = m.ExcPending
	if v749 != 0 {
		goto L7
	} else {
		goto L161
	}
L159:
	;
	goto L160
L160:
	;
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 98, 4))) = int32(-1)
	v768 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v768) {
		goto L163
	} else {
		goto L164
	}
L161:
	;
	v750 = int32(65284)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 0, 2))) = uint16(v750)
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 516, 4))) = v748 - v752 - int32(6)
	v757 = int32(92)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v757)
	goto L160
L162:
	;
	v842 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v842&int32(1) == int32(0) {
		goto L180
	} else {
		goto L181
	}
L163:
	;
	v771 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8))), uint64(v771))
	goto L162
L164:
	;
	goto L165
L165:
	;
	v774 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v776 = v774 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v776)
	if v774&int32(3) == int32(1) {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	goto L162
L167:
	;
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v782 == int32(0) {
		goto L166
	} else {
		goto L168
	}
L168:
	;
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v790 = v787
	v791 = v782 << (uint(int32(3)) % 32)
	goto L169
L169:
	;
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 0, 4)))
	if v794 != v30 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	goto L166
L171:
	;
	v826 = int32(8)
	v829 = v791 - v826
	if v829 != 0 {
		v790 = v790 + v826
		v791 = v829
		goto L169
	} else {
		goto L179
	}
L172:
	;
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790+int32(4))), 0, 4)))
	if v798&int32(6) == int32(0) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	if v798&int32(16) != 0 {
		goto L166
	} else {
		goto L174
	}
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790+int32(4))), 0, 4))) = v798 | int32(16)
	v810 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v810&int32(8) != 0 {
		goto L166
	} else {
		goto L175
	}
L175:
	;
	v814 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8)))))
	v815 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v814) < base.Ui64(int64(2)) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v822 = int32(8)
	goto L178
L177:
	;
	v822 = int32(0)
	goto L178
L178:
	;
	v823 = v815&int32(247) | v822
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v823)
	goto L162
L179:
	;
	goto L170
L180:
	;
	v847 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v850 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v847, v30, int32(2), int32(98))
	mBase = m.M
	v851 = m.ExcPending
	if v851 != 0 {
		goto L7
	} else {
		goto L183
	}
L181:
	;
	goto L182
L182:
	;
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v863)), 104, 4))) = int32(-1)
	v870 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v870) {
		goto L185
	} else {
		goto L186
	}
L183:
	;
	v852 = int32(65284)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v850)), 0, 2))) = uint16(v852)
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 516, 4))) = v850 - v854 - int32(6)
	v859 = int32(102)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v859)
	goto L182
L184:
	;
	v944 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v944&int32(1) == int32(0) {
		goto L202
	} else {
		goto L203
	}
L185:
	;
	v873 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8))), uint64(v873))
	goto L184
L186:
	;
	goto L187
L187:
	;
	v876 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v878 = v876 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v878)
	if v876&int32(3) == int32(1) {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	goto L184
L189:
	;
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v884 == int32(0) {
		goto L188
	} else {
		goto L190
	}
L190:
	;
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v892 = v889
	v893 = v884 << (uint(int32(3)) % 32)
	goto L191
L191:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 0, 4)))
	if v896 != v30 {
		goto L193
	} else {
		goto L194
	}
L192:
	;
	goto L188
L193:
	;
	v928 = int32(8)
	v931 = v893 - v928
	if v931 != 0 {
		v892 = v892 + v928
		v893 = v931
		goto L191
	} else {
		goto L201
	}
L194:
	;
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892+int32(4))), 0, 4)))
	if v900&int32(6) == int32(0) {
		goto L193
	} else {
		goto L195
	}
L195:
	;
	if v900&int32(16) != 0 {
		goto L188
	} else {
		goto L196
	}
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892+int32(4))), 0, 4))) = v900 | int32(16)
	v912 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v912&int32(8) != 0 {
		goto L188
	} else {
		goto L197
	}
L197:
	;
	v916 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8)))))
	v917 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v916) < base.Ui64(int64(2)) {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v924 = int32(8)
	goto L200
L199:
	;
	v924 = int32(0)
	goto L200
L200:
	;
	v925 = v917&int32(247) | v924
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v925)
	goto L184
L201:
	;
	goto L192
L202:
	;
	v949 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v952 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v949, v30, int32(2), int32(104))
	mBase = m.M
	v953 = m.ExcPending
	if v953 != 0 {
		goto L7
	} else {
		goto L205
	}
L203:
	;
	goto L204
L204:
	;
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v965)), 122, 4))) = int32(-1)
	v972 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v972) {
		goto L207
	} else {
		goto L208
	}
L205:
	;
	v954 = int32(65284)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v952)), 0, 2))) = uint16(v954)
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956)), 516, 4))) = v952 - v956 - int32(6)
	v961 = int32(108)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v961)
	goto L204
L206:
	;
	v1046 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v1046&int32(1) == int32(0) {
		goto L224
	} else {
		goto L225
	}
L207:
	;
	v975 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8))), uint64(v975))
	goto L206
L208:
	;
	goto L209
L209:
	;
	v978 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v980 = v978 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v980)
	if v978&int32(3) == int32(1) {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	goto L206
L211:
	;
	v986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v986 == int32(0) {
		goto L210
	} else {
		goto L212
	}
L212:
	;
	v991 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v994 = v991
	v995 = v986 << (uint(int32(3)) % 32)
	goto L213
L213:
	;
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 0, 4)))
	if v998 != v30 {
		goto L215
	} else {
		goto L216
	}
L214:
	;
	goto L210
L215:
	;
	v1030 = int32(8)
	v1033 = v995 - v1030
	if v1033 != 0 {
		v994 = v994 + v1030
		v995 = v1033
		goto L213
	} else {
		goto L223
	}
L216:
	;
	v1002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994+int32(4))), 0, 4)))
	if v1002&int32(6) == int32(0) {
		goto L215
	} else {
		goto L217
	}
L217:
	;
	if v1002&int32(16) != 0 {
		goto L210
	} else {
		goto L218
	}
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994+int32(4))), 0, 4))) = v1002 | int32(16)
	v1014 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v1014&int32(8) != 0 {
		goto L210
	} else {
		goto L219
	}
L219:
	;
	v1018 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8)))))
	v1019 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v1018) < base.Ui64(int64(2)) {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	v1026 = int32(8)
	goto L222
L221:
	;
	v1026 = int32(0)
	goto L222
L222:
	;
	v1027 = v1019&int32(247) | v1026
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v1027)
	goto L206
L223:
	;
	goto L214
L224:
	;
	v1051 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v1054 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v1051, v30, int32(2), int32(122))
	mBase = m.M
	v1055 = m.ExcPending
	if v1055 != 0 {
		goto L7
	} else {
		goto L227
	}
L225:
	;
	goto L226
L226:
	;
	v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067)), 128, 4))) = int32(-1)
	v1074 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v1074) {
		goto L229
	} else {
		goto L230
	}
L227:
	;
	v1056 = int32(65284)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 0, 2))) = uint16(v1056)
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1058)), 516, 4))) = v1054 - v1058 - int32(6)
	v1063 = int32(126)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v1063)
	goto L226
L228:
	;
	v1148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v1148&int32(1) == int32(0) {
		goto L246
	} else {
		goto L247
	}
L229:
	;
	v1077 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8))), uint64(v1077))
	goto L228
L230:
	;
	goto L231
L231:
	;
	v1080 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v1082 = v1080 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v1082)
	if v1080&int32(3) == int32(1) {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	goto L228
L233:
	;
	v1088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v1088 == int32(0) {
		goto L232
	} else {
		goto L234
	}
L234:
	;
	v1093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v1096 = v1093
	v1097 = v1088 << (uint(int32(3)) % 32)
	goto L235
L235:
	;
	v1100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1096)), 0, 4)))
	if v1100 != v30 {
		goto L237
	} else {
		goto L238
	}
L236:
	;
	goto L232
L237:
	;
	v1132 = int32(8)
	v1135 = v1097 - v1132
	if v1135 != 0 {
		v1096 = v1096 + v1132
		v1097 = v1135
		goto L235
	} else {
		goto L245
	}
L238:
	;
	v1104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1096+int32(4))), 0, 4)))
	if v1104&int32(6) == int32(0) {
		goto L237
	} else {
		goto L239
	}
L239:
	;
	if v1104&int32(16) != 0 {
		goto L232
	} else {
		goto L240
	}
L240:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1096+int32(4))), 0, 4))) = v1104 | int32(16)
	v1116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v1116&int32(8) != 0 {
		goto L232
	} else {
		goto L241
	}
L241:
	;
	v1120 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8)))))
	v1121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v1120) < base.Ui64(int64(2)) {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v1128 = int32(8)
	goto L244
L243:
	;
	v1128 = int32(0)
	goto L244
L244:
	;
	v1129 = v1121&int32(247) | v1128
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v1129)
	goto L228
L245:
	;
	goto L236
L246:
	;
	v1153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v1156 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v1153, v30, int32(2), int32(128))
	mBase = m.M
	v1157 = m.ExcPending
	if v1157 != 0 {
		goto L7
	} else {
		goto L249
	}
L247:
	;
	goto L248
L248:
	;
	v1169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1169)), 138, 4))) = int32(-1)
	v1176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v1176) {
		goto L251
	} else {
		goto L252
	}
L249:
	;
	v1158 = int32(65284)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1156)), 0, 2))) = uint16(v1158)
	v1160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1160)), 516, 4))) = v1156 - v1160 - int32(6)
	v1165 = int32(132)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v1165)
	goto L248
L250:
	;
	v1250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v1250&int32(1) == int32(0) {
		goto L268
	} else {
		goto L269
	}
L251:
	;
	v1179 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8))), uint64(v1179))
	goto L250
L252:
	;
	goto L253
L253:
	;
	v1182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v1184 = v1182 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v1184)
	if v1182&int32(3) == int32(1) {
		goto L254
	} else {
		goto L255
	}
L254:
	;
	goto L250
L255:
	;
	v1190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v1190 == int32(0) {
		goto L254
	} else {
		goto L256
	}
L256:
	;
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v1198 = v1195
	v1199 = v1190 << (uint(int32(3)) % 32)
	goto L257
L257:
	;
	v1202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 0, 4)))
	if v1202 != v30 {
		goto L259
	} else {
		goto L260
	}
L258:
	;
	goto L254
L259:
	;
	v1234 = int32(8)
	v1237 = v1199 - v1234
	if v1237 != 0 {
		v1198 = v1198 + v1234
		v1199 = v1237
		goto L257
	} else {
		goto L267
	}
L260:
	;
	v1206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198+int32(4))), 0, 4)))
	if v1206&int32(6) == int32(0) {
		goto L259
	} else {
		goto L261
	}
L261:
	;
	if v1206&int32(16) != 0 {
		goto L254
	} else {
		goto L262
	}
L262:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198+int32(4))), 0, 4))) = v1206 | int32(16)
	v1218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v1218&int32(8) != 0 {
		goto L254
	} else {
		goto L263
	}
L263:
	;
	v1222 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8)))))
	v1223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v1222) < base.Ui64(int64(2)) {
		goto L264
	} else {
		goto L265
	}
L264:
	;
	v1230 = int32(8)
	goto L266
L265:
	;
	v1230 = int32(0)
	goto L266
L266:
	;
	v1231 = v1223&int32(247) | v1230
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v1231)
	goto L250
L267:
	;
	goto L258
L268:
	;
	v1255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v1258 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v1255, v30, int32(2), int32(138))
	mBase = m.M
	v1259 = m.ExcPending
	if v1259 != 0 {
		goto L7
	} else {
		goto L271
	}
L269:
	;
	goto L270
L270:
	;
	v1271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1271)), 144, 4))) = int32(-1)
	v1278 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v1278) {
		goto L273
	} else {
		goto L274
	}
L271:
	;
	v1260 = int32(65284)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258)), 0, 2))) = uint16(v1260)
	v1262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 516, 4))) = v1258 - v1262 - int32(6)
	v1267 = int32(142)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v1267)
	goto L270
L272:
	;
	v1352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v1352&int32(1) == int32(0) {
		goto L290
	} else {
		goto L291
	}
L273:
	;
	v1281 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8))), uint64(v1281))
	goto L272
L274:
	;
	goto L275
L275:
	;
	v1284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v1286 = v1284 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v1286)
	if v1284&int32(3) == int32(1) {
		goto L276
	} else {
		goto L277
	}
L276:
	;
	goto L272
L277:
	;
	v1292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v1292 == int32(0) {
		goto L276
	} else {
		goto L278
	}
L278:
	;
	v1297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v1300 = v1297
	v1301 = v1292 << (uint(int32(3)) % 32)
	goto L279
L279:
	;
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1300)), 0, 4)))
	if v1304 != v30 {
		goto L281
	} else {
		goto L282
	}
L280:
	;
	goto L276
L281:
	;
	v1336 = int32(8)
	v1339 = v1301 - v1336
	if v1339 != 0 {
		v1300 = v1300 + v1336
		v1301 = v1339
		goto L279
	} else {
		goto L289
	}
L282:
	;
	v1308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1300+int32(4))), 0, 4)))
	if v1308&int32(6) == int32(0) {
		goto L281
	} else {
		goto L283
	}
L283:
	;
	if v1308&int32(16) != 0 {
		goto L276
	} else {
		goto L284
	}
L284:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1300+int32(4))), 0, 4))) = v1308 | int32(16)
	v1320 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v1320&int32(8) != 0 {
		goto L276
	} else {
		goto L285
	}
L285:
	;
	v1324 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v30, int32(16), 8)))))
	v1325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v1324) < base.Ui64(int64(2)) {
		goto L286
	} else {
		goto L287
	}
L286:
	;
	v1332 = int32(8)
	goto L288
L287:
	;
	v1332 = int32(0)
	goto L288
L288:
	;
	v1333 = v1325&int32(247) | v1332
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v1333)
	goto L272
L289:
	;
	goto L280
L290:
	;
	v1357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	v1360 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v1357, v30, int32(2), int32(144))
	mBase = m.M
	v1361 = m.ExcPending
	if v1361 != 0 {
		goto L7
	} else {
		goto L293
	}
L291:
	;
	goto L292
L292:
	;
	v1373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 168, 4)))
	v1377 = F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l2, v30, v1373+int32(110), int32(1))
	mBase = m.M
	v1378 = m.ExcPending
	if v1378 != 0 {
		goto L7
	} else {
		goto L294
	}
L293:
	;
	v1362 = int32(65284)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 0, 2))) = uint16(v1362)
	v1364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 516, 4))) = v1360 - v1364 - int32(6)
	v1369 = int32(148)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v1369)
	goto L292
L294:
	;
	v1379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v1385 = F__ZL18fsp_fill_free_listbP11fil_space_tP11buf_block_tP5mtr_t(m, base.B2i32(v1379 != int32(0))&base.B2i32(v1379 != int32(-2)), l0, v30, l2)
	mBase = m.M
	v1386 = m.ExcPending
	if v1386 != 0 {
		goto L7
	} else {
		goto L296
	}
L295:
	;
	return v1385
L296:
	;
	if v1385 != 0 {
		goto L295
	} else {
		goto L297
	}
L297:
	;
	v1387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v1387 == int32(0) {
		goto L295
	} else {
		goto L298
	}
L298:
	;
	v1390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1387)), 96, 4)))
	if v1390 == int32(1) {
		goto L299
	} else {
		goto L300
	}
L299:
	;
	F__ZN17fil_space_crypt_t11write_page0EP11buf_block_tP5mtr_t(m, v1387, v30, l2)
	mBase = m.M
	v1405 = m.ExcPending
	if v1405 != 0 {
		goto L7
	} else {
		goto L303
	}
L300:
	;
	if v1390 == int32(2) {
		goto L299
	} else {
		goto L301
	}
L301:
	;
	v1395 = int32(0)
	v1398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586848, 0, 4)))
	if base.B2i32(v1390 == v1395)&base.B2i32(v1398 != v1395) == v1395 {
		goto L295
	} else {
		goto L302
	}
L302:
	;
	goto L299
L303:
	;
	goto L295
}
func F__Z15gcalc_sub_coordPjiPKjS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v197 int32
	_ = v197
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v280 int32
	_ = v280
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v332 int32
	_ = v332
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v415 int32
	_ = v415
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	v5 = int32(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v13^v14 < v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v19 = l1 - int32(1)
	if l1 != int32(2) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	v129 = int32(2147483647)
	v130 = v14 & v129
	v132 = v13 & v129
	if v130 == v132 {
		goto L24
	} else {
		goto L25
	}
L4:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v122 + v118 + v124&int32(2147483647)
	return
L5:
	;
	v29 = l1<<(uint(int32(2))%32) - int32(8)
	v37 = l2 + v29
	v39 = l0 + v29
	v40 = l3 + v29
	v41 = v5
	v42 = v19
	v43 = v19 & int32(-2)
	goto L8
L6:
	;
	v91 = v5
	v92 = v19
	goto L7
L7:
	;
	v96 = v92 << (uint(int32(2)) % 32)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v96)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v96)), 0, 4)))
	v103 = v99 + (v101 + v91)
	v107 = base.B2i32(base.Ui32(int32(999999999)) < base.Ui32(v103))
	if base.Ui32(int32(999999999)) < base.Ui32(v103) {
		goto L18
	} else {
		goto L19
	}
L8:
	;
	v45 = int32(4)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v45)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v45)), 0, 4)))
	v54 = v49 + (v52 + v41)
	v58 = base.B2i32(base.Ui32(int32(999999999)) < base.Ui32(v54))
	if base.Ui32(int32(999999999)) < base.Ui32(v54) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v19&int32(1) == int32(0) {
		v118 = v68
		goto L4
	} else {
		goto L17
	}
L10:
	;
	v59 = v54 - int32(1000000000)
	goto L12
L11:
	;
	v59 = v54
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v45)), 0, 4))) = v59
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v64 = v61 + (v62 + v58)
	v68 = base.B2i32(base.Ui32(int32(999999999)) < base.Ui32(v64))
	if base.Ui32(int32(999999999)) < base.Ui32(v64) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v69 = v64 - int32(1000000000)
	goto L15
L14:
	;
	v69 = v64
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v69
	v71 = int32(8)
	v77 = int32(2)
	v78 = v42 - v77
	v80 = v43 - v77
	if v80 != 0 {
		v37 = v37 - v71
		v39 = v39 - v71
		v40 = v40 - v71
		v41 = v68
		v42 = v78
		v43 = v80
		goto L8
	} else {
		goto L16
	}
L16:
	;
	goto L9
L17:
	;
	v91 = v68
	v92 = v78
	goto L7
L18:
	;
	v108 = v103 - int32(1000000000)
	goto L20
L19:
	;
	v108 = v103
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v96)), 0, 4))) = v108
	v118 = v107
	goto L4
L21:
	;
	v321 = l1 - int32(1)
	v322 = int32(0)
	if l1 != int32(2) {
		goto L57
	} else {
		goto L58
	}
L22:
	;
	return
L23:
	;
	v186 = l1 - int32(1)
	v187 = int32(0)
	if l1 != int32(2) {
		goto L40
	} else {
		goto L41
	}
L24:
	;
	v134 = int32(4)
	v138 = int32(2)
	if l1 <= v138 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	if base.Ui32(v132) < base.Ui32(v130) {
		goto L21
	} else {
		goto L38
	}
L27:
	;
	v141 = v138
	goto L29
L28:
	;
	v141 = l1
	goto L29
L29:
	;
	v148 = l2 + v134
	v150 = v141 - int32(1)
	v151 = l3 + v134
	goto L30
L30:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	if v156 != v157 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v167 = l1 << (uint(int32(2)) % 32)
	if v167 == int32(0) {
		goto L22
	} else {
		goto L37
	}
L32:
	;
	if base.Ui32(v156) <= base.Ui32(v157) {
		goto L23
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v160 = int32(4)
	v165 = v150 - int32(1)
	if v165 != 0 {
		v148 = v148 + v160
		v150 = v165
		v151 = v151 + v160
		goto L30
	} else {
		goto L36
	}
L35:
	;
	goto L21
L36:
	;
	goto L31
L37:
	;
	base.MemoryFill(m, l0, int32(0), v167)
	return
L38:
	;
	goto L23
L39:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v287 - v280 - v289&int32(2147483647) ^ int32(-2147483648)
	goto L22
L40:
	;
	v197 = l1<<(uint(int32(2))%32) - int32(8)
	v205 = l2 + v197
	v206 = v187
	v207 = l0 + v197
	v208 = l3 + v197
	v209 = v186
	v210 = v186 & int32(-2)
	goto L43
L41:
	;
	v254 = v187
	v257 = v186
	goto L42
L42:
	;
	v262 = v257 << (uint(int32(2)) % 32)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v262)), 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v262)), 0, 4)))
	v268 = v267 + v254
	v269 = v265 - v268
	v272 = base.B2i32(base.Ui32(v265) < base.Ui32(v268))
	if base.Ui32(v265) < base.Ui32(v268) {
		goto L53
	} else {
		goto L54
	}
L43:
	;
	v213 = int32(4)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208+v213)), 0, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205+v213)), 0, 4)))
	v221 = v220 + v206
	v222 = v217 - v221
	v225 = base.B2i32(base.Ui32(v217) < base.Ui32(v221))
	if base.Ui32(v217) < base.Ui32(v221) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v186&int32(1) == int32(0) {
		v280 = v234
		goto L39
	} else {
		goto L52
	}
L45:
	;
	v226 = v222 + int32(1000000000)
	goto L47
L46:
	;
	v226 = v222
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207+v213)), 0, 4))) = v226
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v230 = v229 + v225
	v231 = v228 - v230
	v234 = base.B2i32(base.Ui32(v228) < base.Ui32(v230))
	if base.Ui32(v228) < base.Ui32(v230) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v235 = v231 + int32(1000000000)
	goto L50
L49:
	;
	v235 = v231
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4))) = v235
	v237 = int32(8)
	v243 = int32(2)
	v244 = v209 - v243
	v246 = v210 - v243
	if v246 != 0 {
		v205 = v205 - v237
		v206 = v234
		v207 = v207 - v237
		v208 = v208 - v237
		v209 = v244
		v210 = v246
		goto L43
	} else {
		goto L51
	}
L51:
	;
	goto L44
L52:
	;
	v254 = v234
	v257 = v244
	goto L42
L53:
	;
	v273 = v269 + int32(1000000000)
	goto L55
L54:
	;
	v273 = v269
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v262)), 0, 4))) = v273
	v280 = v272
	goto L39
L56:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v422 - v415 - v424&int32(2147483647)
	return
L57:
	;
	v332 = l1<<(uint(int32(2))%32) - int32(8)
	v340 = l3 + v332
	v341 = v322
	v342 = l0 + v332
	v343 = l2 + v332
	v344 = v321
	v345 = v321 & int32(-2)
	goto L60
L58:
	;
	v389 = v322
	v392 = v321
	goto L59
L59:
	;
	v397 = v392 << (uint(int32(2)) % 32)
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v397)), 0, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v397)), 0, 4)))
	v403 = v402 + v389
	v404 = v400 - v403
	v407 = base.B2i32(base.Ui32(v400) < base.Ui32(v403))
	if base.Ui32(v400) < base.Ui32(v403) {
		goto L70
	} else {
		goto L71
	}
L60:
	;
	v348 = int32(4)
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v348)), 0, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340+v348)), 0, 4)))
	v356 = v355 + v341
	v357 = v352 - v356
	v360 = base.B2i32(base.Ui32(v352) < base.Ui32(v356))
	if base.Ui32(v352) < base.Ui32(v356) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	if v321&int32(1) == int32(0) {
		v415 = v369
		goto L56
	} else {
		goto L69
	}
L62:
	;
	v361 = v357 + int32(1000000000)
	goto L64
L63:
	;
	v361 = v357
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+v348)), 0, 4))) = v361
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4)))
	v365 = v364 + v360
	v366 = v363 - v365
	v369 = base.B2i32(base.Ui32(v363) < base.Ui32(v365))
	if base.Ui32(v363) < base.Ui32(v365) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v370 = v366 + int32(1000000000)
	goto L67
L66:
	;
	v370 = v366
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4))) = v370
	v372 = int32(8)
	v378 = int32(2)
	v379 = v344 - v378
	v381 = v345 - v378
	if v381 != 0 {
		v340 = v340 - v372
		v341 = v369
		v342 = v342 - v372
		v343 = v343 - v372
		v344 = v379
		v345 = v381
		goto L60
	} else {
		goto L68
	}
L68:
	;
	goto L61
L69:
	;
	v389 = v369
	v392 = v379
	goto L59
L70:
	;
	v408 = v404 + int32(1000000000)
	goto L72
L71:
	;
	v408 = v404
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v397)), 0, 4))) = v408
	v415 = v407
	goto L56
}
func F__Z15insert_precheckP3THDP10TABLE_LIST(m *base.Module, l0 int32) int32 {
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
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2688, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2676, 4)))
	if v5 != v6 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 232, 4)))
		F_my_message(m, int32(1058), v11, int32(0))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v6 != v5)
		}
	} else {
		return base.B2i32(v6 != v5)
	}
}
func F__Z15log_write_up_toybPK19completion_callback(m *base.Module, l0 int64, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int64
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v98 int64
	_ = v98
	var v99 int32
	_ = v99
	var v101 int64
	_ = v101
	var v102 int32
	_ = v102
	var v104 int64
	_ = v104
	var v107 int64
	_ = v107
	var v108 int64
	_ = v108
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v115 int64
	_ = v115
	var v116 int64
	_ = v116
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int64
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v214 int32
	_ = v214
	var v215 int64
	_ = v215
	var v216 int32
	_ = v216
	var v218 int64
	_ = v218
	var v219 int32
	_ = v219
	var v221 int64
	_ = v221
	var v224 int64
	_ = v224
	var v225 int64
	_ = v225
	var v226 int32
	_ = v226
	var v227 int64
	_ = v227
	var v232 int64
	_ = v232
	var v248 int32
	_ = v248
	var v259 int32
	_ = v259
	v6 = m.G0
	goto L1
L1:
	;
	goto L4
L3:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L131
	} else {
		goto L132
	}
L4:
	;
	if l1 == int32(0) {
		v20 = l2
		goto L8
	} else {
		goto L9
	}
L6:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L3
	} else {
		goto L130
	}
L7:
	;
	return
L8:
	;
	goto L20
L9:
	;
	goto L10
L10:
	;
	v10 = F__ZN17group_commit_lock7acquireEyPK19completion_callback(m, int32(27743872), l0, l2)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v10 != 0 {
		goto L7
	} else {
		goto L14
	}
L12:
	;
	goto L3
L13:
	;
	goto L11
L14:
	;
	v12 = int32(0)
	v15 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744016), int32(0), 8)))))
	if base.Ui64(l0) <= base.Ui64(v15) {
		v20 = v12
		goto L8
	} else {
		goto L15
	}
L15:
	;
	goto L16
L16:
	;
	F__ZN17group_commit_lock11set_pendingEy(m, int32(27743872), l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v20 = v12
	goto L8
L18:
	;
	goto L3
L19:
	;
	goto L17
L20:
	;
	v22 = F__ZN17group_commit_lock7acquireEyPK19completion_callback(m, int32(27743936), l0, v20)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v22 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	goto L3
L23:
	;
	goto L21
L24:
	;
	v27 = int32(27744040)
	v30 = F___pthread_rwlock_trywrlock(m, v27)
	mBase = m.M
	if v30 != int32(10) {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v104 = int64(0)
	goto L26
L26:
	;
	if l1 != 0 {
		goto L60
	} else {
		goto L61
	}
L27:
	;
	goto L52
L28:
	;
	goto L27
L29:
	;
	v35 = int32(-100)
	goto L30
L30:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v37 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v50 = F___pthread_rwlock_trywrlock(m, v27)
	mBase = m.M
	if v50 != int32(10) {
		goto L28
	} else {
		goto L38
	}
L32:
	;
	goto L31
L33:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v40 != 0 {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v41 = base.AtomicFence(m)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v42 == int32(0) {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v45 != 0 {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	v46 = base.AtomicFence(m)
	v48 = v35 + int32(2)
	if v48 != 0 {
		v35 = v48
		goto L30
	} else {
		goto L37
	}
L37:
	;
	goto L32
L38:
	;
	goto L39
L39:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v56 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L28
L41:
	;
	v90 = F___pthread_rwlock_trywrlock(m, v27)
	mBase = m.M
	if v90 == int32(10) {
		goto L39
	} else {
		goto L51
	}
L42:
	;
	goto L43
L43:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v66 = base.AtomicRmwCmpxchg32(m, v27, int32(4), v62, v62+int32(1))
	if v62 != v66 {
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v69 = v56 | int32(-2147483648)
	v71 = base.AtomicRmwCmpxchg32(m, v27, int32(0), v56, v69)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v73 = F___timedwait(m, v27, v69)
	mBase = m.M
	goto L46
L45:
	;
	goto L44
L46:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v81 = base.AtomicRmwCmpxchg32(m, v27, int32(4), v77, v77-int32(1))
	if v77 != v81 {
		goto L46
	} else {
		goto L48
	}
L47:
	;
	if v73 == int32(0) {
		goto L41
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	if v73 != int32(27) {
		goto L28
	} else {
		goto L50
	}
L50:
	;
	goto L41
L51:
	;
	goto L40
L52:
	;
	goto L55
L53:
	;
	v104 = v101
	goto L26
L54:
	;
	goto L3
L55:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744176, 0, 4)))
	v98 = m.T0[v97].(func(*base.Module) int64)(m)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v101 = F__ZN17group_commit_lock7releaseEy(m, int32(27743936), v98)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L54
	} else {
		goto L59
	}
L57:
	;
	goto L54
L58:
	;
	goto L56
L59:
	;
	goto L53
L60:
	;
	v107 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27743960), int32(0), 8)))))
	v108 = F__ZL9log_flushy(m, v107)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L6
	} else {
		goto L63
	}
L61:
	;
	v110 = int64(0)
	goto L62
L62:
	;
	if v110|v104 == int64(0) {
		goto L7
	} else {
		goto L64
	}
L63:
	;
	v110 = v108
	goto L62
L64:
	;
	if base.Ui64(v110) < base.Ui64(v104) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v115 = v104
	goto L67
L66:
	;
	v115 = v110
	goto L67
L67:
	;
	v116 = v115
	goto L68
L68:
	;
	if l1 == int32(0) {
		v136 = int32(16875064)
		goto L70
	} else {
		goto L71
	}
L70:
	;
	goto L82
L71:
	;
	goto L72
L72:
	;
	v126 = F__ZN17group_commit_lock7acquireEyPK19completion_callback(m, int32(27743872), v116, int32(16875064))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	if v126 != 0 {
		goto L7
	} else {
		goto L76
	}
L74:
	;
	goto L3
L75:
	;
	goto L73
L76:
	;
	v128 = int32(0)
	v131 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744016), int32(0), 8)))))
	if base.Ui64(v116) <= base.Ui64(v131) {
		v136 = v128
		goto L70
	} else {
		goto L77
	}
L77:
	;
	goto L78
L78:
	;
	F__ZN17group_commit_lock11set_pendingEy(m, int32(27743872), v116)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v136 = v128
	goto L70
L80:
	;
	goto L3
L81:
	;
	goto L79
L82:
	;
	v138 = F__ZN17group_commit_lock7acquireEyPK19completion_callback(m, int32(27743936), v116, v136)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	v140 = int64(0)
	if v138 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	goto L3
L85:
	;
	goto L83
L86:
	;
	v144 = int32(27744040)
	v147 = F___pthread_rwlock_trywrlock(m, v144)
	mBase = m.M
	if v147 != int32(10) {
		goto L90
	} else {
		goto L91
	}
L87:
	;
	v221 = v140
	goto L88
L88:
	;
	if l1 != 0 {
		goto L122
	} else {
		goto L123
	}
L89:
	;
	goto L114
L90:
	;
	goto L89
L91:
	;
	v152 = int32(-100)
	goto L92
L92:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v154 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v167 = F___pthread_rwlock_trywrlock(m, v144)
	mBase = m.M
	if v167 != int32(10) {
		goto L90
	} else {
		goto L100
	}
L94:
	;
	goto L93
L95:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v157 != 0 {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v158 = base.AtomicFence(m)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v159 == int32(0) {
		goto L94
	} else {
		goto L97
	}
L97:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v162 != 0 {
		goto L94
	} else {
		goto L98
	}
L98:
	;
	v163 = base.AtomicFence(m)
	v165 = v152 + int32(2)
	if v165 != 0 {
		v152 = v165
		goto L92
	} else {
		goto L99
	}
L99:
	;
	goto L94
L100:
	;
	goto L101
L101:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v173 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	goto L90
L103:
	;
	v207 = F___pthread_rwlock_trywrlock(m, v144)
	mBase = m.M
	if v207 == int32(10) {
		goto L101
	} else {
		goto L113
	}
L104:
	;
	goto L105
L105:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v183 = base.AtomicRmwCmpxchg32(m, v144, int32(4), v179, v179+int32(1))
	if v179 != v183 {
		goto L105
	} else {
		goto L107
	}
L106:
	;
	v186 = v173 | int32(-2147483648)
	v188 = base.AtomicRmwCmpxchg32(m, v144, int32(0), v173, v186)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v190 = F___timedwait(m, v144, v186)
	mBase = m.M
	goto L108
L107:
	;
	goto L106
L108:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v198 = base.AtomicRmwCmpxchg32(m, v144, int32(4), v194, v194-int32(1))
	if v194 != v198 {
		goto L108
	} else {
		goto L110
	}
L109:
	;
	if v190 == int32(0) {
		goto L103
	} else {
		goto L111
	}
L110:
	;
	goto L109
L111:
	;
	if v190 != int32(27) {
		goto L90
	} else {
		goto L112
	}
L112:
	;
	goto L103
L113:
	;
	goto L102
L114:
	;
	goto L117
L115:
	;
	v221 = v218
	goto L88
L116:
	;
	goto L3
L117:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744176, 0, 4)))
	v215 = m.T0[v214].(func(*base.Module) int64)(m)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	v218 = F__ZN17group_commit_lock7releaseEy(m, int32(27743936), v215)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L116
	} else {
		goto L121
	}
L119:
	;
	goto L116
L120:
	;
	goto L118
L121:
	;
	goto L115
L122:
	;
	v224 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27743960), int32(0), 8)))))
	v225 = F__ZL9log_flushy(m, v224)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L6
	} else {
		goto L125
	}
L123:
	;
	v227 = v140
	goto L124
L124:
	;
	if v227|v221 == int64(0) {
		goto L7
	} else {
		goto L126
	}
L125:
	;
	v227 = v225
	goto L124
L126:
	;
	if base.Ui64(v227) < base.Ui64(v221) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v232 = v221
	goto L129
L128:
	;
	v232 = v227
	goto L129
L129:
	;
	v116 = v232
	goto L68
L130:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L131:
	;
	return
L132:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z15mhnsw_read_nextP5TABLE(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int64
	_ = v80
	var v81 int64
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v218 int32
	_ = v218
	var v219 int64
	_ = v219
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v227 int64
	_ = v227
	var v229 int32
	_ = v229
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v262 int64
	_ = v262
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v330, v330__h uint64
	_, _ = v330, v330__h
	var v345 int32
	_ = v345
	var v346, v346__h uint64
	_, _ = v346, v346__h
	var v349, v349__h uint64
	_, _ = v349, v349__h
	var v352, v352__h uint64
	_, _ = v352, v352__h
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v363 int64
	_ = v363
	var v371 int64
	_ = v371
	var v376 int32
	_ = v376
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v401 int64
	_ = v401
	var v418 int64
	_ = v418
	var v419 int64
	_ = v419
	var v421 int64
	_ = v421
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v434 int64
	_ = v434
	var v466 float32
	_ = v466
	var v475 float32
	_ = v475
	var v476 float32
	_ = v476
	var v477 float32
	_ = v477
	var v478 float32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v484, v484__h uint64
	_, _ = v484, v484__h
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 float64
	_ = v494
	var v495 int64
	_ = v495
	var v496 int32
	_ = v496
	var v497 float32
	_ = v497
	var v498 float64
	_ = v498
	var v499 int32
	_ = v499
	var v507 int32
	_ = v507
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v524 float32
	_ = v524
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v563 int32
	_ = v563
	var v564 int64
	_ = v564
	var v570 int32
	_ = v570
	var v576 int32
	_ = v576
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v601 int64
	_ = v601
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v616 int32
	_ = v616
	var v621 int32
	_ = v621
	v2 = int32(0)
	v24 = m.G0
	v26 = v24 - int32(112)
	m.G0 = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 160, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	if base.Ui32(v30) < base.Ui32(v31) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v26 + int32(112)
	return v621
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))) = v30 + int32(1)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+v30<<(uint(int32(2))%32))), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 476, 4)))
	v48 = F__ZN7handler10ha_rnd_posEPhS0_(m, v36, v37, v42+v44+int32(14))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if v31 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	return int32(0)
L6:
	;
	v621 = v48
	goto L1
L7:
	;
	v55 = m.G1
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(368))), 0, 4)))
	goto L10
L8:
	;
	goto L9
L9:
	;
	v61 = int32(4)
	v62 = v29 + v61
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v61)), 0, 4)))
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 8)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32, int32) int32)(m, v63, base.B2i32(v67&int64(281474976710657) == int64(0)))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = int32(137)
	v621 = int32(137)
	goto L1
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 108, 4))) = v74
	v77 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 104, 1))) = uint8(v77)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 100, 4))) = l0
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 416, 8)))
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 96, 4))) = v26 + int32(108)
	goto L13
L12:
	;
	goto L83
L13:
	;
	if v80 != v81 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v576 = v538
	goto L12
L15:
	;
	v563 = int32(m.ExcTag)
	v564 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	F__ZN6detail10scope_exitIZ15mhnsw_read_nextP5TABLEE3_x24_1ED2Ev(m, v26+int32(96))
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L5
	} else {
		goto L82
	}
L16:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v87 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 352, 4))) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 404, 4))) = v87
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 644, 4)))
	v93 = m.T0[v92].(func(*base.Module, int32) int32)(m, v86)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+v305<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 4, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 460, 4)))
	switch v315 {
	case 0:
		v466 = float32(0)
		goto L62
	case 1:
		v371 = int64(0)
		v376 = v2
		goto L64
	default:
		goto L65
	}
L19:
	;
	v98 = F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb(m, v26+int32(92), l0, int32(1))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v100 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 1))) = uint8(v100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v26 + int32(92)
	goto L22
L21:
	;
	goto L56
L22:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 640, 4)))
	v110 = m.T0[v109].(func(*base.Module, int32, int32) int32)(m, v106, int32(0))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4))) = v193
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4)))
	v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 416, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 8))) = v227
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4))) = v229
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 108, 4))) = v226
	v237 = v125
	v240 = int32(1)
	goto L21
L24:
	;
	v218 = int32(m.ExcTag)
	v219 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	F__ZN6detail10scope_exitIZ15mhnsw_read_nextP5TABLEE3_x24_1ED2Ev(m, v26)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L15
	} else {
		goto L55
	}
L25:
	;
	v112 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 352, 4))) = v112
	if v110 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v116 = v112
	goto L28
L27:
	;
	v116 = int32(2)
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 404, 4))) = v116
	if v110 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v118 = v110
	goto L31
L30:
	;
	v118 = v98
	goto L31
L31:
	;
	if v98 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v119 = v98
	goto L34
L33:
	;
	v119 = v118
	goto L34
L34:
	;
	if v119 != 0 {
		v237 = v119
		v240 = v2
		goto L21
	} else {
		goto L35
	}
L35:
	;
	v122 = int32(0)
	v125 = v119
	goto L36
L36:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	if base.Ui32(v122) < base.Ui32(v144) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 108, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 12, 4)))
	m.T0[v186].(func(*base.Module, int32, int32, int32))(m, v182, int32(0), v184)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L24
	} else {
		goto L53
	}
L38:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4)))
	v148 = v122 << (uint(int32(2)) % 32)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v149)), 0, 4)))
	v154 = F__ZN11MHNSW_Share8get_nodeEPKv(m, v146, v151+int32(14))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L24
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	goto L37
L41:
	;
	if v154 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v158 = m.G1
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+int32(368))), 0, 4)))
	goto L45
L43:
	;
	goto L44
L44:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	if v165 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v162 = int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = v162
	v237 = v162
	v240 = v2
	goto L21
L46:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 4)))
	v172 = F__ZN7handler10ha_rnd_posEPhS0_(m, v168, v169, v154+int32(14))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L24
	} else {
		goto L49
	}
L47:
	;
	v176 = v125
	goto L48
L48:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+v148)), 0, 4))) = v154
	v122 = v122 + int32(1)
	v125 = v176
	goto L36
L49:
	;
	if v172 != 0 {
		v237 = v172
		v240 = v2
		goto L21
	} else {
		goto L50
	}
L50:
	;
	v174 = F__ZN11FVectorNode16load_from_recordEP5TABLE(m, v154, v28)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L24
	} else {
		goto L51
	}
L51:
	;
	if v174 != 0 {
		v237 = v174
		v240 = v2
		goto L21
	} else {
		goto L52
	}
L52:
	;
	v176 = v174
	goto L48
L53:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 16, 4)))
	v193 = m.T0[v192].(func(*base.Module, int32, int32) int32)(m, v189, int32(0))
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L24
	} else {
		goto L54
	}
L54:
	;
	goto L23
L55:
	;
	{
		m.ExcTag = uint32(v218)
		m.ExcVals[0] = uint64(v219)
		m.ExcPending = 1
	}
	goto L15
L56:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 92, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
	v262 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(16))), 0, 8)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 12, 4)))
	m.T0[v269].(func(*base.Module, int32, int32, int32))(m, v256, base.B2i32(v262&int64(281474976710657) == int64(0)), v267)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v240 == int32(0) {
		v576 = v237
		goto L12
	} else {
		goto L61
	}
L58:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L15
	} else {
		goto L60
	}
L59:
	;
	goto L57
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L61:
	;
	goto L18
L62:
	;
	v475 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 8, 4)))
	v476 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
	v477 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 8, 4)))
	v478 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	v479 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v479
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v28
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v482
	v484, v484__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v26, int32(24), v484, v484__h)
	base.Simd_p_v128_store(m, v26, int32(40), v484, v484__h)
	base.Simd_p_v128_store(m, v26, int32(56), v484, v484__h)
	v492 = v482 + int32(4)
	v493 = F___pthread_mutex_lock(m, v492)
	mBase = m.M
	v494 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 328, 8)))
	v495 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 312, 8)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 308, 4)))
	v497 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 304, 4)))
	v498 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 296, 8)))
	v499 = F___pthread_mutex_unlock(m, v492)
	mBase = m.M
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4))) = v497
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 8))) = v498
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 80, 8))) = base.F64_div(base.F64_convert_i32_u(v496), float64(1.3))
	v507 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 488, 1))))
	if v507 != int32(1) {
		v521 = v479
		goto L73
	} else {
		goto L74
	}
L63:
	;
	v466 = base.F32_convert_i64_s(v434)
	goto L62
L64:
	;
	v392 = v376<<(uint(int32(1))%32) + int32(12)
	v396 = v312 + v392
	v398 = v392 + v303
	v399 = v315 - v376
	v401 = v371
	goto L70
L65:
	;
	v316 = int32(12)
	v321 = v315 & int32(-2)
	v323 = v303 + v316
	v325 = v312 + v316
	v326 = v321
	v330, v330__h = 0x0, 0x0
	goto L66
L66:
	;
	v345 = int32(0)
	v352, v352__h = base.Simd_p_fx594(m, v323, v325, v330, v330__h)
	v353 = int32(4)
	v358 = v326 - int32(2)
	if v358 != 0 {
		v323 = v323 + v353
		v325 = v325 + v353
		v326 = v358
		v330, v330__h = v352, v352__h
		goto L66
	} else {
		goto L68
	}
L67:
	;
	__sv1, __sv1__h = base.Simd_p_fx62(m, v352, v352__h)
	v363 = base.Simd_p_i64x2_extract_lane(__sv1, __sv1__h, int32(0))
	if v321 == v315 {
		v434 = v363
		goto L63
	} else {
		goto L69
	}
L68:
	;
	goto L67
L69:
	;
	v371 = v363
	v376 = v321
	goto L64
L70:
	;
	v418 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 2))))
	v419 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 2))))
	v421 = v418*v419 + v401
	v422 = int32(2)
	v427 = v399 - int32(1)
	if v427 != 0 {
		v396 = v396 + v422
		v398 = v398 + v422
		v399 = v427
		v401 = v421
		goto L70
	} else {
		goto L72
	}
L71:
	;
	v434 = v421
	goto L63
L72:
	;
	goto L71
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 4))) = v521
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	v524 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4)))
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4)))
	v527 = F__ZL12search_layerP11MHNSW_paramPK7FVectorfjP12Neighborhoodb(m, v26, v523, v524, v525, v62, int32(0))
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L15
	} else {
		goto L79
	}
L74:
	;
	if base.Ui64(v495) < base.Ui64(int64(10001)) {
		v521 = int32(1)
		goto L73
	} else {
		goto L75
	}
L75:
	;
	if base.F64_lt(base.F64_sqrt(base.F64_div(v494, base.F64_convert_i64_u(v495))), float64(0.05)) != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v520 = int32(2)
	goto L78
L77:
	;
	v520 = int32(0)
	goto L78
L78:
	;
	v521 = v520
	goto L73
L79:
	;
	if v527 != 0 {
		v576 = v527
		goto L12
	} else {
		goto L80
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))) = int32(0)
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4))) = base.F32_add(base.F32_sub(base.F32_add(v476, v478), base.F32_mul(base.F32_mul(v475, v477), v466)), float32(1.1920929e-07))
	v538 = F__Z15mhnsw_read_nextP5TABLE(m, l0)
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L15
	} else {
		goto L81
	}
L81:
	;
	goto L14
L82:
	;
	{
		m.ExcTag = uint32(v563)
		m.ExcVals[0] = uint64(v564)
		m.ExcPending = 1
	}
	goto L5
L83:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 108, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
	v601 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598+int32(16))), 0, 8)))
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 4)))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 12, 4)))
	m.T0[v608].(func(*base.Module, int32, int32, int32))(m, v595, base.B2i32(v601&int64(281474976710657) == int64(0)), v606)
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	v621 = v576
	goto L1
L85:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v616 = m.ExcPending
	if v616 != 0 {
		goto L5
	} else {
		goto L87
	}
L86:
	;
	goto L84
L87:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z15my_double_rounddxbb(m *base.Module, l0 float64, l1 int64) float64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v19 float64
	_ = v19
	var v22 float64
	_ = v22
	var v23 float64
	_ = v23
	var v33 float64
	_ = v33
	var v41 float64
	_ = v41
	var v44 float64
	_ = v44
	var v47 float64
	_ = v47
	var v49 float64
	_ = v49
	var v51 float64
	_ = v51
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	v11 = l1 >> (uint(int64(63)) % 64)
	v13 = l1 ^ v11 - v11
	if base.Ui64(v13) <= base.Ui64(int64(308)) {
		v19 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v13)<<(uint(int32(3))%32))), 16005168, 8)))
		v23 = v19
	} else {
		v22 = F_pow(m, float64(10), base.F64_convert_i64_u(v13))
		mBase = m.M
		v23 = v22
	}
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = base.F64_div(l0, v23)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8))) = base.F64_mul(l0, v23)
	if int64(0) <= l1 {
		if base.F64_eq(base.F64_abs(v23), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
			v51 = l0
		} else {
			v33 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8)))
			if base.F64_eq(base.F64_abs(v33), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
				v47 = l0
			} else {
				v44 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8)))
				v47 = base.F64_div(base.F64_nearest(v44), v23)
			}
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = v47
			v49 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8)))
			v51 = v49
		}
	} else {
		if base.F64_eq(base.F64_abs(v23), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
			v51 = float64(0)
		} else {
			v41 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8)))
			v47 = base.F64_mul(v23, base.F64_nearest(v41))
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8))) = v47
			v49 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8)))
			v51 = v49
		}
	}
	m.G0 = v8 + int32(32)
	return v51
}
func F__Z15my_time_comparePK13st_mysql_timeS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v7 int64
	_ = v7
	var v8 int64
	_ = v8
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v12 int64
	_ = v12
	var v22 int64
	_ = v22
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v39 int64
	_ = v39
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v51 int64
	_ = v51
	var v59 int64
	_ = v59
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	v6 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))))
	v7 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
	v8 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))))
	v9 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
	v10 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))))
	v11 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))))
	v12 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
	v22 = int64(60)
	v30 = v6 + (v7+(v8+(v9+(v10+(v11+v12*int64(13))<<(uint(int64(5))%64))*int64(24))*v22)*v22)*int64(1000000)
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	if v32 != 0 {
		v33 = int64(0) - v30
	} else {
		v33 = v30
	}
	v35 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
	v36 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))))
	v37 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	v38 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))))
	v39 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))))
	v40 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))))
	v41 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
	v51 = int64(60)
	v59 = v35 + (v36+(v37+(v38+(v39+(v40+v41*int64(13))<<(uint(int64(5))%64))*int64(24))*v51)*v51)*int64(1000000)
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 1))))
	if v61 != 0 {
		v62 = int64(0) - v59
	} else {
		v62 = v59
	}
	return base.B2i32(base.Ui64(v62) < base.Ui64(v33)) - base.B2i32(base.Ui64(v33) < base.Ui64(v62))
}
func F__Z15os_file_set_eofP8_IO_FILE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v6 < int32(0) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		v15 = v9
	} else {
		v10 = F___lockfile(m, l0)
		mBase = m.M
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
		if v10 == int32(0) {
			v15 = v11
		} else {
			F___unlockfile(m, l0)
			mBase = m.M
			v15 = v11
		}
	}
	if v15 < int32(0) {
		v19 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(8)
		v23 = int32(-1)
	} else {
		v23 = v15
	}
	v24 = F_ftell(m, l0)
	mBase = m.M
	v26 = F___wrap_ftruncate(m, v23, base.I64_extend_i32_s(v24))
	mBase = m.M
	return base.B2i32(v26 == int32(0))
}
func F__Z15sp_cache_insertPP8sp_cacheP7sp_head(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 == int32(0) {
		v8 = m.G0
		v10 = F__Znwm(m, int32(64))
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412688, 0, 4)))
			v14 = int32(0)
			v22 = F_my_hash_init2(m, v13, v10, v14, int32(18519724), v14, v14, v14, int32(10132), int32(10133), v14)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				v24 = int32(m.ExcTag)
				v25 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				if v10 == int32(0) {
				} else {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v31 == int32(0) {
					} else {
						v35 = F_malloc_usable_size(m, v10)
						mBase = m.M
						v38 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v35))
					}
				}
				F_dlfree(m, v10)
				mBase = m.M
				{
					m.ExcTag = uint32(v24)
					m.ExcVals[0] = uint64(v25)
					m.ExcPending = 1
				}
				return
			} else {
				v41 = v10
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559224, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 452, 4))) = v44
				v46 = F_my_hash_insert(m, v41, l1)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v41
					return
				}
			}
		}
	} else {
		v41 = v5
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18559224, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 452, 4))) = v44
		v46 = F_my_hash_insert(m, v41, l1)
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v41
			return
		}
	}
}
func F__Z15sql_print_errorPKcz(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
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
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l1
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(372))), 0, 4)))
	goto L1
L1:
	;
	if v14 != 0 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	v15 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10465, 1))) = uint8(v15)
	goto L4
L3:
	;
	goto L4
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464452, 0, 4)))
	if v18 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v22 = v18
	v23 = int32(27464456)
	goto L8
L6:
	;
	goto L7
L7:
	;
	m.G0 = v8 + int32(16)
	return
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32, int32, int32, int32) int32)(m, v22, int32(0), l0, l1)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	return
L11:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v30 != 0 {
		v22 = v30
		v23 = v23 + int32(4)
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L9
}
