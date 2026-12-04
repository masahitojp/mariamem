package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z15comp_le_creatorb(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	if l0 != 0 {
		v4 = int32(18547140)
	} else {
		v4 = int32(18547152)
	}
	return v4
}
func F__Z15fts_lock_tablesP5trx_tRK12dict_table_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int64
	_ = v14
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	v3 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(704)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 664, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 692, 4))) = l1
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 672, 8))) = v14
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18639600, 0, 4)))
	if v17 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(704)
	return v81
L2:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4)))
	if v46 == int32(0) {
		v81 = v3
		goto L1
	} else {
		goto L12
	}
L3:
	;
	v23 = v17
	v25 = int32(18639604)
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 688, 4))) = v23
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v9+int32(664), v9, int32(0))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v81 = v35
	goto L1
L6:
	;
	goto L5
L7:
	;
	return int32(0)
L8:
	;
	v35 = F__ZL14fts_lock_tableP5trx_tPKc(m, l0, v9)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if v35 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v37 != 0 {
		v23 = v37
		v25 = v25 + int32(4)
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L2
L12:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4)))
	if v49 == int32(0) {
		v81 = v3
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v53 = v49 + int32(8)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v54 == int32(0) {
		v81 = v3
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v60 = int32(0)
	goto L15
L15:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v65*v60)), 0, 4)))
	v69 = F__Z21fts_lock_index_tablesP5trx_tRK12dict_index_t(m, l0, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L7
	} else {
		goto L17
	}
L16:
	;
	v81 = int32(0)
	goto L1
L17:
	;
	if v69 != 0 {
		v81 = v69
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v72 = v60 + int32(1)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if base.Ui32(v72) < base.Ui32(v73) {
		v60 = v72
		goto L15
	} else {
		goto L19
	}
L19:
	;
	goto L16
}
func F__Z15ha_commit_transP3THDb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int64
	_ = v38
	var v40 int64
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v200 int32
	_ = v200
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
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
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int64
	_ = v264
	var v270 int32
	_ = v270
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v337 int64
	_ = v337
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int64
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int64
	_ = v393
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v436, v436__h uint64
	_, _ = v436, v436__h
	var v438 int32
	_ = v438
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v453, v453__h uint64
	_, _ = v453, v453__h
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v462, v462__h uint64
	_, _ = v462, v462__h
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int64
	_ = v479
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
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
	var v554 int32
	_ = v554
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v593 int32
	_ = v593
	var v602 int32
	_ = v602
	var v606 int32
	_ = v606
	var v610 int32
	_ = v610
	var v619 int32
	_ = v619
	v3 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(1792)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	if l1 == v3 {
		goto L16
	} else {
		goto L17
	}
L1:
	;
	m.G0 = v18 + int32(1792)
	return v619
L2:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4)))
	if v602 != v18+int32(1368) {
		v619 = v593
		goto L1
	} else {
		goto L162
	}
L3:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	if v580 != 0 {
		goto L157
	} else {
		goto L158
	}
L4:
	;
	if base.Ui32(v411) < base.Ui32(int32(2)) {
		goto L115
	} else {
		goto L116
	}
L5:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1360, 8))) = int64(0)
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4)))
	if v315 == int32(0) {
		v409 = v306
		v410 = v307
		v411 = v308
		v413 = v310
		goto L4
	} else {
		goto L73
	}
L6:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 4, 4)))
	if v287 != int32(3) {
		v409 = v279
		v410 = v280
		v411 = v281
		v413 = v283
		goto L4
	} else {
		goto L71
	}
L7:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4)))
	if v220 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1368, 4))) = int32(-1)
	v196 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1384, 4))) = v196
	v200 = v188 & base.B2i32(v189 != v196)
	if v200 != 0 {
		v207 = v200
		v213 = v187
		v214 = v188
		v215 = v189
		v216 = v190
		v217 = v191
		goto L7
	} else {
		goto L51
	}
L9:
	;
	v120 = v41
	v122 = v3
	v123 = v3
	v128 = v3
	goto L36
L10:
	;
	v77 = v71
	v79 = v3
	v85 = v3
	goto L30
L11:
	;
	v68 = base.B2i32(v40 == int64(0))
	if l1 != 0 {
		goto L9
	} else {
		goto L29
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 44, 4))) = int32(-1)
	v56 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 264, 4))) = v56
	F_free_root(m, v20+int32(268), int32(1))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L26
	} else {
		goto L28
	}
L13:
	;
	v47 = int32(0)
	F_my_error(m, int32(1422), v47, v47)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L26
	} else {
		goto L27
	}
L14:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v44 != 0 {
		v619 = v3
		goto L1
	} else {
		goto L24
	}
L15:
	;
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	v40 = v38 & int64(33554432)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	if v41 != 0 {
		goto L11
	} else {
		goto L22
	}
L16:
	;
	v24 = v20 + int32(24)
	v26 = v20 + int32(20)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if v27 != 0 {
		goto L14
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v31 != 0 {
		goto L13
	} else {
		goto L21
	}
L19:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v28 == int32(0) {
		v36 = v24
		v37 = v26
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v619 = v3
	goto L1
L21:
	;
	v36 = v20 + int32(8)
	v37 = v20 + int32(4)
	goto L15
L22:
	;
	if v40 == int64(0) {
		goto L12
	} else {
		goto L23
	}
L23:
	;
	v619 = v3
	goto L1
L24:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	if v45 != 0 {
		v69 = v3
		v71 = v45
		v73 = v24
		v74 = v26
		goto L10
	} else {
		goto L25
	}
L25:
	;
	v619 = v3
	goto L1
L26:
	;
	return int32(0)
L27:
	;
	v619 = int32(2)
	goto L1
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4))) = int32(0)
	v619 = v3
	goto L1
L29:
	;
	v69 = v68
	v71 = v41
	v73 = v36
	v74 = v37
	goto L10
L30:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 8, 1))))
	if v90&int32(1) == int32(0) {
		v114 = v79
		v116 = v85
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v183 = v114
	v187 = v71
	v188 = v69
	v189 = v116
	v190 = v73
	v191 = v74
	goto L8
L32:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if v117 != 0 {
		v77 = v117
		v79 = v114
		v85 = v116
		goto L30
	} else {
		goto L35
	}
L33:
	;
	v95 = int32(1)
	v96 = v85 + v95
	v101 = int32(base.Ui32(v90&int32(2))>>(uint(v95)%32)) | v79
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v106 = l0 + v103<<(uint(int32(5))%32)
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 7572, 4)))
	if v107 == int32(0) {
		v114 = v101
		v116 = v96
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 7576, 1))))
	v112 = v110 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 7576, 1))) = uint8(v112)
	v114 = v101
	v116 = v96
	goto L32
L35:
	;
	goto L31
L36:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 1))))
	if v133&int32(1) != 0 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v183 = v177
	v187 = v41
	v188 = v68
	v189 = v176
	v190 = v36
	v191 = v37
	goto L8
L38:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4)))
	if v178 != 0 {
		v120 = v178
		v122 = v177
		v123 = v175
		v128 = v176
		goto L36
	} else {
		goto L50
	}
L39:
	;
	v136 = int32(1)
	v137 = v128 + v136
	if v133&int32(2) != 0 {
		v175 = v136
		v176 = v137
		v177 = v136
		goto L38
	} else {
		goto L42
	}
L40:
	;
	v143 = v128
	goto L41
L41:
	;
	if base.Ui32(v143) < base.Ui32(int32(2)) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v143 = v137
	goto L41
L43:
	;
	v175 = v123
	v176 = v143
	v177 = v122
	goto L38
L44:
	;
	if v123&int32(255) != 0 {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v150 = v120
	goto L46
L46:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	if v163 == int32(0) {
		v183 = v122
		v187 = v41
		v188 = v68
		v189 = v143
		v190 = v36
		v191 = v37
		goto L8
	} else {
		goto L48
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1384, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1368, 4))) = int32(-1)
	v207 = v68
	v213 = v41
	v214 = v68
	v215 = v143
	v216 = v36
	v217 = v37
	goto L7
L48:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 8, 1))))
	v167 = int32(3)
	if v166&v167 != v167 {
		v150 = v163
		goto L46
	} else {
		goto L49
	}
L49:
	;
	goto L47
L50:
	;
	goto L37
L51:
	;
	if v183&int32(1) == int32(0) {
		v279 = v187
		v280 = v188
		v281 = v189
		v282 = v190
		v283 = v191
		goto L6
	} else {
		goto L52
	}
L52:
	;
	v207 = v200
	v213 = v187
	v214 = v188
	v215 = v189
	v216 = v190
	v217 = v191
	goto L7
L53:
	;
	v226 = int32(8953159)
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v18+int32(1368), int32(0), v226, v226, int32(13), int32(2), int32(8703411), int32(1902))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L26
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	if v207 == int32(0) {
		v279 = v213
		v280 = v214
		v281 = v215
		v282 = v216
		v283 = v217
		goto L6
	} else {
		goto L63
	}
L56:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
	v240 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, l0+int32(296), v18+int32(1368), base.F64_convert_i32_u(v238))
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L26
	} else {
		goto L57
	}
L57:
	;
	if v240 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v242 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v242
	F_my_error(m, int32(1180), int32(0), v18)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L26
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4))) = v18 + int32(1368)
	goto L55
L61:
	;
	v249 = F__Z17ha_rollback_transP3THDb(m, l0, l1)
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L26
	} else {
		goto L62
	}
L62:
	;
	v619 = v242
	goto L1
L63:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397908, 0, 4)))
	if v257 == int32(0) {
		v306 = v213
		v307 = v214
		v308 = v215
		v309 = v216
		v310 = v217
		goto L5
	} else {
		goto L64
	}
L64:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v260 != 0 {
		v306 = v213
		v307 = v214
		v308 = v215
		v309 = v216
		v310 = v217
		goto L5
	} else {
		goto L65
	}
L65:
	;
	if v257 != int32(3) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	v264 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 1696, 8)))
	if v264&int64(8589934592) != int64(0) {
		v306 = v213
		v307 = v214
		v308 = v215
		v309 = v216
		v310 = v217
		goto L5
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	F__Z23mariadb_error_read_onlyv(m)
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L26
	} else {
		goto L70
	}
L69:
	;
	goto L68
L70:
	;
	goto L3
L71:
	;
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 4275, 1))))
	if base.B2i32(v290&int32(128) == int32(0))|(v280^int32(1)) != 0 {
		v409 = v279
		v410 = v280
		v411 = v281
		v413 = v283
		goto L4
	} else {
		goto L72
	}
L72:
	;
	v306 = v279
	v307 = v280
	v308 = v281
	v309 = v282
	v310 = v283
	goto L5
L73:
	;
	v320 = v315
	goto L74
L74:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 4, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 80, 4)))
	if v334 != 0 {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	if v337 == int64(-1) {
		goto L83
	} else {
		goto L84
	}
L76:
	;
	goto L75
L77:
	;
	v337 = m.T0[v334].(func(*base.Module, int32, int32) int64)(m, l0, v18+int32(1360))
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L26
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4)))
	if v342 != 0 {
		v320 = v342
		goto L74
	} else {
		goto L82
	}
L80:
	;
	if v337 != int64(0) {
		goto L76
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	v409 = v306
	v410 = v307
	v411 = v308
	v413 = v310
	goto L4
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = int32(1)
	F_my_error(m, int32(1180), int32(0), v18+int32(32))
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L26
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18632720, 0, 4)))
	if v354 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	goto L3
L87:
	;
	v358 = int32(0)
	F_my_error(m, int32(4133), v358, v358)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L26
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	goto L92
L90:
	;
	goto L3
L91:
	;
	F__ZN8TR_tableD2Ev(m, v365)
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L26
	} else {
		goto L109
	}
L92:
	;
	goto L95
L93:
	;
	goto L91
L94:
	;
	v392 = int32(m.ExcTag)
	v393 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	F__ZN8TR_tableD2Ev(m, v390)
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L26
	} else {
		goto L108
	}
L95:
	;
	v365 = F__ZN8TR_tableC2EP3THDb(m, v18+int32(48), l0, int32(1))
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v367 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1360, 8)))
	v368 = F__ZN8TR_table6updateEyy(m, v365, v367, v337)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		v390 = v365
		goto L94
	} else {
		goto L99
	}
L97:
	;
	v390 = v320
	goto L94
L98:
	;
	goto L96
L99:
	;
	if v368 != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v370 = F__Z19trans_rollback_stmtP3THD(m, l0)
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		v390 = v365
		goto L94
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 148, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 4, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 340, 4)))
	v379 = m.T0[v378].(func(*base.Module, int32, int32) int32)(m, v375, int32(24))
	mBase = m.M
	v380 = m.ExcPending
	if v380 != 0 {
		v390 = v365
		goto L94
	} else {
		goto L105
	}
L103:
	;
	F__ZN8TR_tableD2Ev(m, v365)
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		v390 = v365
		goto L94
	} else {
		goto L104
	}
L104:
	;
	goto L3
L105:
	;
	if l1 == int32(0) {
		goto L91
	} else {
		goto L106
	}
L106:
	;
	v383 = int32(0)
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v388 = F__ZL18commit_one_phase_2P3THDbP9THD_TRANSb(m, l0, v383, v384+int32(20), v383)
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		v390 = v365
		goto L94
	} else {
		goto L107
	}
L107:
	;
	goto L93
L108:
	;
	{
		m.ExcTag = uint32(v392)
		m.ExcVals[0] = uint64(v393)
		m.ExcPending = 1
	}
	goto L26
L109:
	;
	v409 = v306
	v410 = v307
	v411 = v308
	v413 = v310
	goto L4
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4))) = int32(0)
	v593 = v554
	goto L2
L111:
	;
	v543 = F__ZL18commit_one_phase_2P3THDbP9THD_TRANSb(m, l0, l1, v541, v540)
	mBase = m.M
	v544 = m.ExcPending
	if v544 != 0 {
		goto L26
	} else {
		goto L152
	}
L112:
	;
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1907, 1))))
	if v521&int32(2) != 0 {
		goto L140
	} else {
		goto L141
	}
L113:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 4)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507<<(uint(int32(2))%32))), 27460256, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v511
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v446
	F_my_error(m, int32(1030), int32(0), v18+int32(16))
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L26
	} else {
		goto L139
	}
L114:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471160, 0, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v479 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 68, 8)))
	v482 = int32(1)
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 16, 4)))
	v490 = m.T0[v489].(func(*base.Module, int32, int32, int64, int32, int32, int32) int32)(m, v477, l0, v479, l1, base.Simd_p_i32x4_extract_lane(v462, v462__h, int32(2))&v482, base.Simd_p_i32x4_extract_lane(v462, v462__h, int32(0))&v482)
	mBase = m.M
	v491 = m.ExcPending
	if v491 != 0 {
		goto L26
	} else {
		goto L132
	}
L115:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	if l1 != 0 {
		goto L128
	} else {
		goto L129
	}
L116:
	;
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 1))))
	if v418&int32(1) != 0 {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	v427 = v422
	v431 = v409
	v436, v436__h = 0x0, 0x0
	goto L118
L118:
	;
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 8, 1))))
	if v438&int32(1) == int32(0) {
		v461 = v427
		v462, v462__h = v436, v436__h
		goto L120
	} else {
		goto L121
	}
L119:
	;
	if v410 != 0 {
		goto L114
	} else {
		goto L126
	}
L120:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 4)))
	if v463 != 0 {
		v427 = v461
		v431 = v463
		v436, v436__h = v462, v462__h
		goto L118
	} else {
		goto L125
	}
L121:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 4, 4)))
	if v443 == v427 {
		v461 = v427
		v462, v462__h = v436, v436__h
		goto L120
	} else {
		goto L122
	}
L122:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 40, 4)))
	v446 = m.T0[v445].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L26
	} else {
		goto L123
	}
L123:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3576, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3576, 4))) = v448 + int32(1)
	if v446 != 0 {
		goto L113
	} else {
		goto L124
	}
L124:
	;
	v453, v453__h = base.Simd_p_v128_load64_zero(m, v443, int32(68))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	v461 = v459
	v462, v462__h = base.Simd_p_fx940(m, v436, v436__h, v453, v453__h, 0x0, 0x0)
	goto L120
L125:
	;
	goto L119
L126:
	;
	v465 = F__ZL18commit_one_phase_2P3THDbP9THD_TRANSb(m, l0, l1, v413, int32(0))
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L26
	} else {
		goto L127
	}
L127:
	;
	v593 = v465
	goto L2
L128:
	;
	v520 = v467 + int32(4)
	goto L112
L129:
	;
	goto L130
L130:
	;
	v471 = v467 + int32(20)
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 8, 4)))
	if v472 == int32(0) {
		v520 = v471
		goto L112
	} else {
		goto L131
	}
L131:
	;
	v540 = int32(0)
	v541 = v471
	goto L111
L132:
	;
	if v490 == int32(0) {
		goto L3
	} else {
		goto L133
	}
L133:
	;
	v497 = F__ZL18commit_one_phase_2P3THDbP9THD_TRANSb(m, l0, l1, v413, int32(1))
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L26
	} else {
		goto L134
	}
L134:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471160, 0, 4)))
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 20, 4)))
	v503 = m.T0[v502].(func(*base.Module, int32, int32, int32, int64) int32)(m, v500, l0, v490, v479)
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L26
	} else {
		goto L135
	}
L135:
	;
	if v497|v503 != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v506 = int32(2)
	goto L138
L137:
	;
	v506 = int32(0)
	goto L138
L138:
	;
	v554 = v506
	goto L110
L139:
	;
	goto L3
L140:
	;
	v540 = int32(0)
	v541 = v520
	goto L111
L141:
	;
	goto L142
L142:
	;
	v525 = int32(1)
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10676, 4)))
	if v526 == int32(0) {
		v540 = v525
		v541 = v520
		goto L111
	} else {
		goto L143
	}
L143:
	;
	v530 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v526, int32(88), 4)))))
	if v530 != 0 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	if v539 != 0 {
		goto L3
	} else {
		goto L151
	}
L145:
	;
	v531 = F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m, v526, l0)
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		goto L26
	} else {
		goto L148
	}
L146:
	;
	goto L147
L147:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 96, 4)))
	if v533 == int32(0) {
		v540 = v525
		v541 = v520
		goto L111
	} else {
		goto L149
	}
L148:
	;
	v539 = v531
	goto L144
L149:
	;
	F__ZN15wait_for_commit18prior_commit_errorEP3THD(m, l0)
	mBase = m.M
	v537 = m.ExcPending
	if v537 != 0 {
		goto L26
	} else {
		goto L150
	}
L150:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 96, 4)))
	v539 = v538
	goto L144
L151:
	;
	v540 = v525
	v541 = v520
	goto L111
L152:
	;
	if v543 != 0 {
		goto L3
	} else {
		goto L153
	}
L153:
	;
	v545 = int32(0)
	if v410 == v545 {
		v593 = v545
		goto L2
	} else {
		goto L154
	}
L154:
	;
	v554 = v545
	goto L110
L155:
	;
	v593 = int32(1)
	goto L2
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10184, 4))) = int32(0)
	goto L155
L157:
	;
	v581 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 1448, 1))))
	if v581 != 0 {
		goto L156
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	v582 = F__Z17ha_rollback_transP3THDb(m, l0, l1)
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L26
	} else {
		goto L161
	}
L160:
	;
	goto L159
L161:
	;
	goto L155
L162:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1384, 4)))
	if v606 != 0 {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, l0+int32(296), v606)
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L26
	} else {
		goto L166
	}
L164:
	;
	goto L165
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 524, 4))) = int32(0)
	v619 = v593
	goto L1
L166:
	;
	goto L165
}
func F__Z15ibb_xa_rollbackP3THDPK5xid_tPPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v61 int64
	_ = v61
	var v68 int32
	_ = v68
	var v69 int64
	_ = v69
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v103 int64
	_ = v103
	var v104 int64
	_ = v104
	var v109 int32
	_ = v109
	var v113 int64
	_ = v113
	var v116 int64
	_ = v116
	var v117 int64
	_ = v117
	var v119 int64
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int64
	_ = v127
	var v131 int64
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int64
	_ = v140
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621272, 0, 4)))
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 8)))
	F__Z15log_write_up_toybPK19completion_callback(m, v8, v7&int32(1), int32(0))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 8)))
	if v16 != int64(-1) {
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
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 8))) = int64(-1)
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 8)))
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8)))
	v28 = F___pthread_mutex_lock(m, int32(27589428))
	mBase = m.M
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614384, 0, 8)))
	if base.Ui64(v21) <= base.Ui64(v30) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L8
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 8))) = int64(0)
	return int32(0)
L9:
	;
	goto L8
L10:
	;
	v151 = F___pthread_mutex_unlock(m, int32(27589428))
	mBase = m.M
	goto L9
L11:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614400, 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614404, 0, 4)))
	if v33 != v35+int32(1024) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v41 = v33 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614400, 0, 4))) = v41
	v43 = v41
	goto L14
L13:
	;
	v43 = v33
	goto L14
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614384, 0, 8))) = v21
	v51 = (v43 - int32(1)) & int32(1023) * int32(24)
	v53 = v51 + int32(27589800)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 8))) = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8))) = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(27589816))), 0, 8))) = v22
	v61 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746192), int32(0), 8)))))
	if v43 == v35 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614376, 0, 8)))
	if v140 != int64(0) {
		goto L10
	} else {
		goto L32
	}
L16:
	;
	v68 = v35&int32(1023)*int32(24) + int32(27589800)
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 8)))
	if base.Ui64(v61) < base.Ui64(v69) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v72 = v35 + int32(1)
	if v43 == v72 {
		v95 = v43
		v98 = v68
		goto L18
	} else {
		goto L19
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27614404, 0, 4))) = v95
	v103 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27589512), int32(0), 8)))))
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 8)))
	if base.Ui64(v103) <= base.Ui64(v104+int64(1)) {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	v78 = v72
	v80 = v68
	goto L20
L20:
	;
	v86 = v78&int32(1023)*int32(24) + int32(27589800)
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8)))
	if base.Ui64(v61) < base.Ui64(v87) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v95 = v43
	v98 = v86
	goto L18
L22:
	;
	v95 = v78
	v98 = v80
	goto L18
L23:
	;
	goto L24
L24:
	;
	v90 = v78 + int32(1)
	if v43 != v90 {
		v78 = v90
		v80 = v86
		goto L20
	} else {
		goto L25
	}
L25:
	;
	goto L21
L26:
	;
	v109 = int32(3)
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 16, 8)))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, base.I32_wrap_i64(v104)&v109<<(uint(v109)%32), int32(27589536), 8))), uint64(v113))
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 8)))
	v117 = v116
	goto L28
L27:
	;
	v117 = v104
	goto L28
L28:
	;
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8)))
	if v117 != v119 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v122 = int32(3)
	v125 = base.I32_wrap_i64(v119) & v122 << (uint(v122) % 32)
	v127 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v125, int32(27589568), 8)))))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v125, int32(27589536), 8))), uint64(v127))
	v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27614392, 0, 8))) = v131
	goto L31
L30:
	;
	goto L31
L31:
	;
	v135 = F_pthread_cond_broadcast(m, int32(27589456))
	mBase = m.M
	v137 = F___pthread_mutex_unlock(m, int32(27589428))
	mBase = m.M
	goto L9
L32:
	;
	v144 = F_pthread_cond_signal(m, int32(27589456))
	mBase = m.M
	goto L10
}
func F__Z15merge_many_buffP10Sort_param20Bounds_checked_arrayIhEP11Merge_chunkPjP11st_io_cache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var __phi79 int32
	_ = __phi79
	var v82 int32
	_ = v82
	var __phi82 int32
	_ = __phi82
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int64
	_ = v114
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int64
	_ = v137
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v165 int32
	_ = v165
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v188 int32
	_ = v188
	v15 = m.G0
	v17 = v15 - int32(192)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v19) < base.Ui32(int32(15)) {
		v188 = int32(0)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v17 + int32(192)
	return v188
L2:
	;
	v22 = int32(1)
	v24 = F_my_b_flush_io_cache(m, l4, v22)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v24 != 0 {
		v188 = v22
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v30 = int32(27405984)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 36, 4)))
	if v34 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v63 = F_open_cached_file(m, v17+int32(32), v59, int32(8718604), int32(65536), int32(2097168))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L3
	} else {
		goto L13
	}
L7:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 28, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v59 = v38
	goto L6
L8:
	;
	goto L9
L9:
	;
	v40 = int32(27406024)
	v41 = F___pthread_mutex_lock(m, v40)
	mBase = m.M
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 28, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 32, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v43<<(uint(int32(2))%32))), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 36, 4)))
	if v43 != v51 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v53 = v43 + int32(1)
	goto L12
L11:
	;
	v53 = int32(0)
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405984, 32, 4))) = v53
	v55 = F___pthread_mutex_unlock(m, v40)
	mBase = m.M
	v59 = v47
	goto L6
L13:
	;
	if v63 != 0 {
		v188 = v22
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v67) < base.Ui32(int32(15)) {
		v165 = v17 + int32(32)
		goto L15
	} else {
		goto L16
	}
L15:
	;
	F_close_cached_file(m, v165)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L3
	} else {
		goto L43
	}
L16:
	;
	v71 = l2 + int32(288)
	__phi79 = v17 + int32(32)
	__phi82 = l4
	v79 = __phi79
	v82 = __phi82
	goto L17
L17:
	;
	v91 = F_reinit_io_cache(m, v82, int32(1), int64(0), int32(0))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L3
	} else {
		goto L19
	}
L18:
	;
	v165 = v82
	goto L15
L19:
	;
	if v91 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v165 = v79
	goto L15
L21:
	;
	goto L22
L22:
	;
	v96 = F_reinit_io_cache(m, v79, int32(2), int64(0), int32(0))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L3
	} else {
		goto L23
	}
L23:
	;
	if v96 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v165 = v79
	goto L15
L25:
	;
	goto L26
L26:
	;
	v105 = l2
	v109 = int32(48)
	v112 = int32(0)
	goto L27
L27:
	;
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = v114
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v114
	v125 = F__Z13merge_buffersP10Sort_paramP11st_io_cacheS2_20Bounds_checked_arrayIhEP11Merge_chunkS6_S6_i(m, l0, v82, v79, v17+int32(8), v109+v71-int32(336), v105, v105+int32(288), int32(0))
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L3
	} else {
		goto L29
	}
L28:
	;
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 8))) = v137
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = v137
	v147 = F__Z13merge_buffersP10Sort_paramP11st_io_cacheS2_20Bounds_checked_arrayIhEP11Merge_chunkS6_S6_i(m, l0, v82, v79, v17, v130+v71-int32(336), v128, l2+v133*int32(48), int32(0))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L3
	} else {
		goto L34
	}
L29:
	;
	if v125 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v165 = v79
	goto L15
L31:
	;
	goto L32
L32:
	;
	v128 = v105 + int32(336)
	v130 = v109 + int32(48)
	v132 = v112 + int32(7)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v132) <= base.Ui32(v133-int32(10)) {
		v105 = v128
		v109 = v130
		v112 = v132
		goto L27
	} else {
		goto L33
	}
L33:
	;
	goto L28
L34:
	;
	if v147 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v165 = v79
	goto L15
L36:
	;
	goto L37
L37:
	;
	v150 = F_my_b_flush_io_cache(m, v79, int32(1))
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L3
	} else {
		goto L38
	}
L38:
	;
	if v150 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v165 = v79
	goto L15
L40:
	;
	goto L41
L41:
	;
	v153 = base.I32_div_s(v130, int32(48))
	v155 = v153 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v155
	if base.Ui32(int32(14)) < base.Ui32(v155) {
		__phi79 = v82
		__phi82 = v79
		v79 = __phi79
		v82 = __phi82
		goto L17
	} else {
		goto L42
	}
L42:
	;
	goto L18
L43:
	;
	if l4 == v165 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	base.MemoryCopy(m, l4, v17+int32(32), int32(160))
	goto L46
L45:
	;
	goto L46
L46:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v188 = base.B2i32(base.Ui32(int32(14)) < base.Ui32(v180))
	goto L1
}
func F__Z15my_decimal_trimPyPt(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v3 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v3 != int64(0) {
	} else {
		v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
		if v6 != 0 {
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(10)
			v9 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v9)
		}
	}
	return
}
func F__Z15row_upd_replaceP8dtuple_tPP9row_ext_tPK12dict_index_tPK5upd_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v260 int32
	_ = v260
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v341 int64
	_ = v341
	var v346 int32
	_ = v346
	var v363 int32
	_ = v363
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(24))), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(36))), 0, 4)))
	v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
	v26 = v24 << (uint(int32(2)) % 32)
	v30 = (v26 + int32(4)) & int32(524280)
	v31 = v23 + v30
	if base.Ui32(v20) < base.Ui32(v31) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v53)
	v55 = int32(0)
	if v24 == v55 {
		v247 = v55
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v34 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l4, v26)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v42 = v17
	v43 = v23
	v44 = v31
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(36))), 0, 4))) = v44
	v52 = v42 + v43
	goto L1
L5:
	;
	return
L6:
	;
	if v34 == int32(0) {
		v52 = int32(0)
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(36))), 0, 4)))
	v42 = v34
	v43 = v40
	v44 = v40 + v30
	goto L4
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v247
	v249 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 2))))
	if v249 != 0 {
		goto L35
	} else {
		goto L36
	}
L9:
	;
	v60 = int32(0)
	v69 = int32(0)
	goto L10
L10:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v78 = int32(base.Ui32(v74)>>(uint(int32(20))%32)) & int32(1023)
	if v78 == int32(0) {
		v219 = v69
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v227 = int32(0)
	if v219 == v227 {
		v247 = v227
		goto L8
	} else {
		goto L33
	}
L12:
	;
	v225 = v60 + int32(1)
	if v225 != v24 {
		v60 = v225
		v69 = v219
		goto L10
	} else {
		goto L32
	}
L13:
	;
	v82 = v60 * int32(20)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	v84 = v82 + v83
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v94 = int32(0)
	goto L14
L14:
	;
	v104 = v94 + v87
	v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+int32(8))), 0, 2))))
	if v107&int32(4095) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v118 = v117 + v82
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(12))), 0, 4)))
	if v121 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	goto L15
L17:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	if v112 == v84 {
		goto L16
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v115 = v94 + int32(12)
	if v78*int32(12) != v115 {
		v94 = v115
		goto L14
	} else {
		goto L21
	}
L20:
	;
	goto L19
L21:
	;
	v219 = v69
	goto L12
L22:
	;
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 1))))
	if v193&int32(1) == int32(0) {
		v219 = v69
		goto L12
	} else {
		goto L30
	}
L23:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v131 = v124
	v133 = v121
	goto L24
L24:
	;
	v140 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 2))))
	if v140*int32(12) != v94 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L22
L26:
	;
	v177 = v133 - int32(1)
	if v177 != 0 {
		v131 = v131 + int32(32)
		v133 = v177
		goto L24
	} else {
		goto L29
	}
L27:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(21))), 0, 1))))
	if v146&int32(32) != 0 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = v151
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(16))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 8, 4))) = v155
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 1))))
	v161 = v131 + int32(12)
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
	v165 = v157&int32(-2) | v162&int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 1))) = uint8(v165)
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
	v172 = v165&int32(249) | v169&int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 1))) = uint8(v172)
	goto L22
L29:
	;
	goto L25
L30:
	;
	v198 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 9, 1))))
	if v198&int32(4) == int32(0) {
		v219 = v69
		goto L12
	} else {
		goto L31
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+v69<<(uint(int32(2))%32))), 0, 4))) = v60
	v219 = v69 + int32(1)
	goto L12
L32:
	;
	goto L11
L33:
	;
	v230 = F__Z14row_ext_createmPKmRK12dict_table_tPK8dtuple_tP16mem_block_info_t(m, v219, v52, v16, l0, l4)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L5
	} else {
		goto L34
	}
L34:
	;
	v247 = v230
	goto L8
L35:
	;
	v260 = int32(0)
	goto L38
L36:
	;
	goto L37
L37:
	;
	return
L38:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4)))
	v271 = v268 + v260<<(uint(int32(5))%32)
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 9, 1))))
	if v272&int32(4) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L37
L40:
	;
	v363 = v260 + int32(1)
	if v363 != v249 {
		v260 = v363
		goto L38
	} else {
		goto L49
	}
L41:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+int32(12))), 0, 4)))
	if v277 == int32(0) {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v283 = v280 + v260*int32(20)
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v290 = v284
	v291 = v277
	goto L43
L43:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+int32(21))), 0, 1))))
	if v302&int32(32) == int32(0) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L40
L45:
	;
	v346 = v291 - int32(1)
	if v346 != 0 {
		v290 = v290 + int32(32)
		v291 = v346
		goto L43
	} else {
		goto L48
	}
L46:
	;
	v307 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 2))))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 24, 4)))
	if v307 != int32(base.Ui32(v308)>>(uint(int32(10))%32))&int32(1023) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = v316
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+int32(16))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 8, 4))) = v320
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 1))))
	v326 = v290 + int32(12)
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	v330 = v322&int32(-2) | v327&int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 1))) = uint8(v330)
	v334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	v337 = v330&int32(249) | v334&int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 4, 1))) = uint8(v337)
	v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+int32(20))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 12, 8))) = v341
	goto L40
L48:
	;
	goto L44
L49:
	;
	goto L39
}
func F__Z15rtr_search_leafP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v8 = F__Z23rtr_search_to_nth_levelP9btr_cur_tP9que_thr_tPK8dtuple_t14btr_latch_modeP5mtr_t15page_cur_mode_tm(m, l0, l1, l2, l3, l4, int32(12), int32(0))
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__Z15set_current_thdP3THD(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2+int32(372))), 0, 4))) = l0
	return
}
func F__Z15sp_cache_lookupPP8sp_cachePK23Database_qualified_name(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(400)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v12 == v3 {
		v50 = v3
		m.G0 = v10 + int32(400)
		return v50
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v15 == int32(0) {
			v50 = v3
			m.G0 = v10 + int32(400)
			return v50
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v20 = int32(384)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if base.Ui32(v20) <= base.Ui32(v21) {
				v24 = v20
			} else {
				v24 = v21
			}
			if v24 != 0 {
				base.MemoryCopy(m, v10, v15, v24)
			} else {
			}
			v26 = v24 + v10
			v27 = int32(46)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v27)
			v31 = v26 + int32(1)
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485192, 0, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 4)))
			v37 = m.T0[v36].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18485088), v19, v18, v31, int32(384)-v24)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v42 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v31)), 0, 1))) = uint8(v42)
				v47 = F_my_hash_search(m, v12, v10, v24+v37+int32(1))
				mBase = m.M
				v48 = m.ExcPending
				if v48 != 0 {
					return int32(0)
				} else {
					v50 = v47
					m.G0 = v10 + int32(400)
					return v50
				}
			}
		}
	}
}
