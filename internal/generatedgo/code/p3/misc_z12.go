package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z12check_engineP3THDPKcS2_P14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v17 int64
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	v17 = v15 & int64(1073741824)
	v21 = F__Z12ha_checktypeP3THDP10handlertonb(m, l0, v14, base.I32_wrap_i64(int64(base.Ui64(v17)>>(uint(int64(30))%64))))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4))) = v21
	v26 = int32(1)
	if v21 == int32(0) {
		v127 = v26
		goto L3
	} else {
		goto L4
	}
L3:
	;
	m.G0 = v12 + int32(48)
	return v127
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	switch v30 - int32(2) {
	case 0:
		v58 = v21
		goto L5
	case 1:
		goto L7
	default:
		goto L6
	}
L5:
	;
	if v14 == int32(0) {
		v83 = v58
		goto L16
	} else {
		goto L17
	}
L6:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2476, 4)))
	if v38 == int32(0) {
		v58 = v21
		goto L5
	} else {
		goto L9
	}
L7:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 105, 1))))
	if v33&int32(16) == int32(0) {
		v58 = v21
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(36))), 0, 4)))
	if v43 == int32(0) {
		v58 = v21
		goto L5
	} else {
		goto L10
	}
L10:
	;
	if v21 == v43 {
		v58 = v21
		goto L5
	} else {
		goto L11
	}
L11:
	;
	if v17 != int64(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = int32(8750554)
	F_my_error(m, int32(1290), int32(0), v12+int32(32))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L1
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4))) = v43
	v58 = v43
	goto L5
L15:
	;
	v127 = v26
	goto L3
L16:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 128, 4)))
	if v86&int32(1) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L17:
	;
	if v58 == v14 {
		v83 = v58
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 1064, 4)))
	switch v58 {
	case 0:
		v73 = int32(8749734)
		goto L19
	case 1:
		goto L20
	default:
		goto L21
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v73
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(0), int32(1266), v65, v12+int32(16))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L1
	} else {
		goto L22
	}
L20:
	;
	v73 = int32(8722237)
	goto L19
L21:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67<<(uint(int32(2))%32))), 27460256, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v73 = v71
	goto L19
L22:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4)))
	v83 = v82
	goto L16
L23:
	;
	switch v83 {
	case 0:
		v120 = int32(8749734)
		goto L28
	case 1:
		goto L29
	default:
		goto L30
	}
L24:
	;
	if v83 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 1))))
	if v93&int32(64) == int32(0) {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98<<(uint(int32(2))%32))), 27460256, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(8718326)
	F_my_error(m, int32(1478), int32(0), v12)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4))) = int32(0)
	v127 = int32(1)
	goto L3
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4))) = v120
	v122 = F_strlen(m, v120)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4))) = v122
	v127 = int32(0)
	goto L3
L29:
	;
	v120 = int32(8722237)
	goto L28
L30:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114<<(uint(int32(2))%32))), 27460256, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v120 = v118
	goto L28
}
func F__Z12fil_ibd_openjjN11fil_space_t8validateEN3st_4spanIKcEEPS3_P7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int64
	_ = v83
	var v87 int64
	_ = v87
	var v96 int32
	_ = v96
	var v129 int64
	_ = v129
	var v138 int32
	_ = v138
	var v139 int64
	_ = v139
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v299 int64
	_ = v299
	var v301 int32
	_ = v301
	var v302 int64
	_ = v302
	var v304 int64
	_ = v304
	var v305 int64
	_ = v305
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v330 int32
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
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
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
	var v474 int32
	_ = v474
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v490 int32
	_ = v490
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v524 int32
	_ = v524
	var v530 int32
	_ = v530
	var v542 int32
	_ = v542
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v602 int32
	_ = v602
	var v606 int32
	_ = v606
	var v616 int32
	_ = v616
	var v625 int32
	_ = v625
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v649 int64
	_ = v649
	var v652 int32
	_ = v652
	var v659 int32
	_ = v659
	var v681 int32
	_ = v681
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v710 int32
	_ = v710
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v724 int32
	_ = v724
	var v730 int32
	_ = v730
	var v736 int32
	_ = v736
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v761 int32
	_ = v761
	v7 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(624)
	m.G0 = v17
	goto L4
L1:
	;
	m.G0 = v17 + int32(624)
	return v761
L2:
	;
	if l5 == int32(0) {
		v761 = v744
		goto L1
	} else {
		goto L193
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 192, 4))) = int32(16858684)
	goto L178
L4:
	;
	v20 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741612, 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741608, 0, 4)))
	v25 = base.I32_rem_u_s(l0, v24)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v25<<(uint(int32(2))%32))), 0, 4)))
	if v29 == int32(0) {
		v58 = v7
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v687 = int32(37)
	v690 = int32(0)
	goto L3
L6:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v681 = m.ExcPending
	if v681 != 0 {
		goto L176
	} else {
		goto L177
	}
L7:
	;
	v66 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	if v58 != 0 {
		goto L15
	} else {
		goto L16
	}
L8:
	;
	v40 = v29
	goto L9
L9:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(32))), 0, 4)))
	if l0 == v48 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v58 = v7
	goto L7
L11:
	;
	v58 = v40
	goto L7
L12:
	;
	goto L13
L13:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 36, 4)))
	if v50 != 0 {
		v40 = v50
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L10
L15:
	;
	if l2 != int32(2) {
		v761 = v58
		goto L1
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if l1 == int32(-1) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	if v70 != 0 {
		v761 = v58
		goto L1
	} else {
		goto L19
	}
L19:
	;
	F__Z20fsp_flags_try_adjustP11fil_space_tj(m, v58, l1&int32(134217727))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L6
	} else {
		goto L20
	}
L20:
	;
	v761 = v58
	goto L1
L21:
	;
	v741 = int32(37)
	v744 = int32(0)
	goto L2
L22:
	;
	goto L23
L23:
	;
	v79 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 452, 2))) = uint16(v79)
	v81 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 444, 4))) = v81
	v83 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 436, 8))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 428, 4))) = v79
	v87 = int64(8589934591)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 420, 8))) = v87
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 412, 8))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 408, 4))) = int32(16858644)
	v96 = int32(144)
	base.MemoryFill(m, v17+int32(472), v79, v96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 464, 1))) = uint8(v79)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 456, 8))) = v83
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 236, 2))) = uint16(v79)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 228, 4))) = v81
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 220, 8))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 212, 4))) = v79
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 204, 8))) = v87
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 196, 8))) = v83
	base.MemoryFill(m, v17+int32(256), v79, v96)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 248, 1))) = uint8(v79)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 240, 8))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 400, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 192, 4))) = int32(16858684)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 448, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 232, 4))) = l1
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 184, 8))) = v129
	F__ZN8Datafile13make_filepathEPKcN3st_4spanIS0_EE12ib_extention(m, v17+int32(408), v79, v17+int32(184), int32(1))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L6
	} else {
		goto L24
	}
L24:
	;
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 176, 8))) = v139
	v145 = F__ZN14RemoteDatafile14open_link_fileEN3st_4spanIKcEE(m, v17+int32(192), v17+int32(176))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L6
	} else {
		goto L28
	}
L25:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 412, 4)))
	if v251 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L26:
	;
	v243 = int32(1)
	v247 = int32(0)
	v249 = base.B2i32(v243 < l2)
	v250 = v243
	goto L25
L27:
	;
	v241 = int32(1)
	v247 = int32(0)
	v249 = v241
	v250 = v241
	goto L25
L28:
	;
	if v145 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v147 = int32(1)
	v151 = F__ZN8Datafile14open_read_onlyEb(m, v17+int32(192), v147)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L6
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	if l4 == int32(0) {
		goto L26
	} else {
		goto L44
	}
L32:
	;
	if v151 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v247 = v147
	v249 = int32(1)
	v250 = int32(0)
	goto L25
L34:
	;
	goto L35
L35:
	;
	v159 = F__Z22os_file_get_last_errorbb(m, int32(1), int32(0))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L6
	} else {
		goto L36
	}
L36:
	;
	v162 = v17 + int32(36)
	base.MemoryFill(m, v162, int32(0), int32(140))
	v168 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v162)
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L6
	} else {
		goto L37
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 620, 4))) = int32(8912686)
	v174 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v168, v17+int32(620))
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L6
	} else {
		goto L38
	}
L38:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 400, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v176
	v180 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v174, v17+int32(32))
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L6
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 620, 4))) = int32(8912656)
	v186 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v180, v17+int32(620))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L6
	} else {
		goto L40
	}
L40:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 196, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4))) = v188
	v192 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v186, v17+int32(28))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L6
	} else {
		goto L41
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 620, 4))) = int32(8828899)
	v198 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v192, v17+int32(620))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L6
	} else {
		goto L42
	}
L42:
	;
	F__ZN2ib5errorD2Ev(m, v168)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L6
	} else {
		goto L43
	}
L43:
	;
	goto L27
L44:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(408))), 4, 4)))
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 1))))
	if v210 == int32(0) {
		v233 = v209
		v234 = v210
		goto L46
	} else {
		goto L47
	}
L45:
	;
	if v234-v233 == int32(0) {
		goto L26
	} else {
		goto L53
	}
L46:
	;
	goto L45
L47:
	;
	if v209 != v210 {
		v233 = v209
		v234 = v210
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v214 = int32(1)
	v218 = v206 + v214
	v219 = l4 + v214
	goto L49
L49:
	;
	v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v223 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 1))))
	if v223 == int32(0) {
		v233 = v222
		v234 = v223
		goto L46
	} else {
		goto L51
	}
L50:
	;
	v233 = v222
	v234 = v223
	goto L46
L51:
	;
	v226 = int32(1)
	if v222 == v223 {
		v218 = v218 + v226
		v219 = v219 + v226
		goto L49
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	goto L27
L54:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8894960), int32(8704221), int32(2229))
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L6
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	v259 = int32(0)
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744960, 0, 4)))
	v263 = v261 & int32(-5)
	if base.B2i32(l2 == v259)|(v250^int32(1)) != 0 {
		v286 = v259
		goto L58
	} else {
		goto L59
	}
L57:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L58:
	;
	v289 = F__ZN8Datafile14open_read_onlyEb(m, v17+int32(408), v286)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L6
	} else {
		goto L67
	}
L59:
	;
	if v263 == int32(1) {
		v286 = v259
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v271 = int32(1)
	if v261 != 0 {
		v286 = v271
		goto L58
	} else {
		goto L61
	}
L61:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744964, 0, 1))))
	if v273&int32(1) == int32(0) {
		v286 = v271
		goto L58
	} else {
		goto L62
	}
L62:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v279) {
		v286 = v271
		goto L58
	} else {
		goto L63
	}
L63:
	;
	v283 = F_strstr(m, v251, int32(8573973))
	mBase = m.M
	v286 = base.B2i32(v283 == int32(0))
	goto L58
L64:
	;
	v649 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18756524, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v652
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = base.I64_rotl(v649, int64(32))
	F__Z15sql_print_errorPKcz(m, int32(8517695), v17)
	mBase = m.M
	v659 = m.ExcPending
	if v659 != 0 {
		goto L6
	} else {
		goto L175
	}
L65:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 420, 4)))
	if v542 == int32(-1) {
		goto L138
	} else {
		goto L139
	}
L66:
	;
	v334 = F__ZN8Datafile14validate_to_ddEjj(m, v17+int32(192), l0, l1)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L6
	} else {
		goto L78
	}
L67:
	;
	v293 = v247 + base.B2i32(v289 == int32(0))
	if base.Ui32(int32(2)) <= base.Ui32(v293) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v298 = v17 + int32(408)
	v299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 72, 8)))
	v301 = v17 + int32(192)
	v302 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 72, 8)))
	v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 64, 8)))
	v305 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 64, 8)))
	if base.B2i32(v299 == v302)&base.B2i32(v304 == v305) == int32(0) {
		v330 = int32(2)
		goto L66
	} else {
		goto L71
	}
L69:
	;
	v322 = v293
	goto L70
L70:
	;
	if (v249^int32(-1))&base.B2i32(v322 != int32(0)) != 0 {
		goto L65
	} else {
		goto L77
	}
L71:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(192))), 208, 4)))
	if v312 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v314 = F__Z29os_file_delete_if_exists_funcPKcPb(m, v312, int32(0))
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L6
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	F__ZN8Datafile5closeEv(m, v17+int32(192))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L6
	} else {
		goto L76
	}
L75:
	;
	goto L74
L76:
	;
	v322 = int32(1)
	goto L70
L77:
	;
	v330 = v322
	goto L66
L78:
	;
	v338 = F__ZN8Datafile14validate_to_ddEjj(m, v17+int32(408), l0, l1)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L6
	} else {
		goto L79
	}
L79:
	;
	v340 = int32(0)
	v341 = base.B2i32(v338 == v340)
	v343 = base.B2i32(v334 == v340)
	v344 = v341 + v343
	if v344 == v340 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	if v286 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	goto L82
L82:
	;
	if v249 == int32(0) {
		goto L65
	} else {
		goto L89
	}
L83:
	;
	v349 = int32(0)
	v350 = int32(37)
	v351 = m.G1
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4)))
	if v352 == int32(44) {
		v687 = v350
		v690 = v349
		goto L3
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	if v263 != int32(1) {
		goto L64
	} else {
		goto L88
	}
L86:
	;
	if v263 == int32(1) {
		v687 = v350
		v690 = v349
		goto L3
	} else {
		goto L87
	}
L87:
	;
	goto L64
L88:
	;
	v687 = int32(37)
	v690 = int32(0)
	goto L3
L89:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 420, 4)))
	if v363 == int32(-1) {
		v515 = v330
		goto L90
	} else {
		goto L91
	}
L90:
	;
	if v515 != int32(1) {
		goto L132
	} else {
		goto L133
	}
L91:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 204, 4)))
	if v366 == int32(-1) {
		v515 = v330
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v370 = v17 + int32(36)
	base.MemoryFill(m, v370, int32(0), int32(140))
	v376 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v370)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L6
	} else {
		goto L93
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 620, 4))) = int32(8928631)
	v382 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v376, v17+int32(620))
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L6
	} else {
		goto L94
	}
L94:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 412, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = v384
	v388 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v382, v17+int32(32))
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L6
	} else {
		goto L95
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 620, 4))) = int32(8802639)
	v394 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v388, v17+int32(620))
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L6
	} else {
		goto L96
	}
L96:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 444, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4))) = v396
	v400 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v394, v17+int32(28))
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L6
	} else {
		goto L97
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 620, 4))) = int32(8801769)
	v406 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v400, v17+int32(620))
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L6
	} else {
		goto L98
	}
L98:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 448, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = v408
	v412 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v406, v17+int32(24))
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L6
	} else {
		goto L99
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 620, 4))) = int32(8926189)
	v418 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v412, v17+int32(620))
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L6
	} else {
		goto L100
	}
L100:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 196, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v420
	v424 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v418, v17+int32(20))
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L6
	} else {
		goto L101
	}
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 620, 4))) = int32(8802639)
	v430 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v424, v17+int32(620))
	mBase = m.M
	v431 = m.ExcPending
	if v431 != 0 {
		goto L6
	} else {
		goto L102
	}
L102:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v432
	v436 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v430, v17+int32(16))
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L6
	} else {
		goto L103
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 620, 4))) = int32(8801769)
	v442 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v436, v17+int32(620))
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L6
	} else {
		goto L104
	}
L104:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 620, 4))) = v444
	v448 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v442, v17+int32(620))
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L6
	} else {
		goto L105
	}
L105:
	;
	v450 = int32(8568084)
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
	if v454 != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v455 = v450
	goto L108
L107:
	;
	v455 = int32(8897159)
	goto L108
L108:
	;
	v457 = base.B2i32(v344 != int32(1))
	if v344 != int32(1) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v458 = v450
	goto L111
L110:
	;
	v458 = v455
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4))) = v458
	v462 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v448, v17+int32(12))
	mBase = m.M
	v463 = m.ExcPending
	if v463 != 0 {
		goto L6
	} else {
		goto L112
	}
L112:
	;
	F__ZN2ib5errorD2Ev(m, v376)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L6
	} else {
		goto L113
	}
L113:
	;
	v466 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 453, 1))))
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 420, 4)))
	if v457 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	if v467 == int32(-1) {
		v501 = v330
		goto L125
	} else {
		goto L126
	}
L115:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
	if v471 == int32(0) {
		goto L114
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	v474 = int32(0)
	if (base.B2i32(v467 != int32(-1))^v466)&int32(1) != 0 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	goto L117
L119:
	;
	v687 = int32(37)
	v690 = v474
	goto L3
L120:
	;
	goto L121
L121:
	;
	v483 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 237, 1))))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 204, 4)))
	if (v483^base.B2i32(v484 != int32(-1)))&int32(1) != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v490 = int32(37)
	goto L124
L123:
	;
	v490 = int32(11)
	goto L124
L124:
	;
	v687 = v490
	v690 = v474
	goto L3
L125:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 204, 4)))
	if v502 == int32(-1) {
		v515 = v501
		goto L90
	} else {
		goto L129
	}
L126:
	;
	if v466&int32(1) != 0 {
		v501 = v330
		goto L125
	} else {
		goto L127
	}
L127:
	;
	F__ZN8Datafile5closeEv(m, v17+int32(408))
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L6
	} else {
		goto L128
	}
L128:
	;
	v501 = v330 - int32(1)
	goto L125
L129:
	;
	v505 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 237, 1))))
	if v505&int32(1) != 0 {
		v515 = v501
		goto L90
	} else {
		goto L130
	}
L130:
	;
	F__ZN8Datafile5closeEv(m, v17+int32(192))
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L6
	} else {
		goto L131
	}
L131:
	;
	v515 = v501 - int32(1)
	goto L90
L132:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8820571), int32(8704221), int32(2356))
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L6
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	if v343^v341 != 0 {
		goto L65
	} else {
		goto L136
	}
L135:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L136:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8820565), int32(8704221), int32(2357))
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L6
	} else {
		goto L137
	}
L137:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L138:
	;
	v545 = v17 + int32(192)
	goto L140
L139:
	;
	v545 = v17 + int32(408)
	goto L140
L140:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 48, 4)))
	if v546 != 0 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	if l1&int32(16) != 0 {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	v564 = int32(0)
	goto L143
L143:
	;
	v566 = F___pthread_mutex_lock(m, int32(18741572))
	mBase = m.M
	v567 = int32(0)
	v572 = F__ZN11fil_space_t6createEjjbP17fil_space_crypt_t16fil_encryption_tb(m, l0, l1, base.B2i32(l2 == int32(3)), v564, v567, v567)
	mBase = m.M
	v573 = m.ExcPending
	if v573 != 0 {
		goto L6
	} else {
		goto L151
	}
L144:
	;
	v559 = int32(0)
	goto L146
L145:
	;
	v554 = int32(base.Ui32(l1)>>(uint(int32(1))%32)) & int32(7)
	if v554 != 0 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	v560 = F__Z25fil_space_read_crypt_datamPKh(m, v559, v546)
	mBase = m.M
	v561 = m.ExcPending
	if v561 != 0 {
		goto L6
	} else {
		goto L150
	}
L147:
	;
	v557 = int32(512) << (uint(v554) % 32)
	goto L149
L148:
	;
	v557 = int32(0)
	goto L149
L149:
	;
	v559 = v557
	goto L146
L150:
	;
	v564 = v560
	goto L143
L151:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 204, 4)))
	if v578 == int32(-1) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v581 = v17 + int32(408)
	goto L154
L153:
	;
	v581 = v17 + int32(192)
	goto L154
L154:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 4, 4)))
	v583 = int32(-1)
	v584 = int32(0)
	v588 = F__ZN11fil_space_t3addEPKc13pfs_os_file_tjbbj(m, v572, v582, v583, v584, v584, int32(1), v583)
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L6
	} else {
		goto L155
	}
L155:
	;
	v591 = F___pthread_mutex_unlock(m, int32(18741572))
	mBase = m.M
	v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621232, 0, 1))))
	v594 = int32(0)
	if v249&base.B2i32(v593 == v594) == v594 {
		v687 = v567
		v690 = v572
		goto L3
	} else {
		goto L156
	}
L156:
	;
	F__ZN8Datafile5closeEv(m, v17+int32(192))
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L6
	} else {
		goto L157
	}
L157:
	;
	F__ZN8Datafile5closeEv(m, v17+int32(408))
	mBase = m.M
	v606 = m.ExcPending
	if v606 != 0 {
		goto L6
	} else {
		goto L158
	}
L158:
	;
	v616 = int32(0)
	goto L159
L159:
	;
	v625 = base.AtomicRmwCmpxchg32(m, v572, int32(92), v616, v616+int32(1))
	if v616 != v625 {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	v631 = v629 & int32(-536870912)
	if v631 != 0 {
		goto L165
	} else {
		goto L166
	}
L161:
	;
	if base.Ui32(v625) < base.Ui32(int32(536870912)) {
		v616 = v625
		goto L159
	} else {
		goto L164
	}
L162:
	;
	v629 = v616
	goto L163
L163:
	;
	goto L160
L164:
	;
	v629 = v625
	goto L163
L165:
	;
	if v631 != int32(536870912) {
		v687 = v567
		v690 = v572
		goto L3
	} else {
		goto L168
	}
L166:
	;
	goto L167
L167:
	;
	if l2 <= int32(2) {
		goto L171
	} else {
		goto L172
	}
L168:
	;
	v634 = F__ZN11fil_space_t19acquire_and_prepareEv(m, v572)
	mBase = m.M
	v635 = m.ExcPending
	if v635 != 0 {
		goto L6
	} else {
		goto L169
	}
L169:
	;
	if v634 == int32(0) {
		v687 = v567
		v690 = v572
		goto L3
	} else {
		goto L170
	}
L170:
	;
	goto L167
L171:
	;
	F__Z20fsp_flags_try_adjustP11fil_space_tj(m, v572, l1&int32(134217727))
	mBase = m.M
	v643 = m.ExcPending
	if v643 != 0 {
		goto L6
	} else {
		goto L174
	}
L172:
	;
	goto L173
L173:
	;
	v646 = base.AtomicRmwSub32(m, v572, int32(92), int32(1))
	v687 = v567
	v690 = v572
	goto L3
L174:
	;
	goto L173
L175:
	;
	goto L5
L176:
	;
	return int32(0)
L177:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L178:
	;
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16858692, 0, 4)))
	m.T0[v702].(func(*base.Module, int32))(m, v17+int32(192))
	mBase = m.M
	v704 = m.ExcPending
	if v704 != 0 {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 192, 4))) = int32(16858644)
	goto L183
L180:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v710 = m.ExcPending
	if v710 != 0 {
		goto L176
	} else {
		goto L182
	}
L181:
	;
	goto L179
L182:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L183:
	;
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16858652, 0, 4)))
	m.T0[v716].(func(*base.Module, int32))(m, v17+int32(192))
	mBase = m.M
	v718 = m.ExcPending
	if v718 != 0 {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 408, 4))) = int32(16858644)
	goto L188
L185:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v724 = m.ExcPending
	if v724 != 0 {
		goto L176
	} else {
		goto L187
	}
L186:
	;
	goto L184
L187:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L188:
	;
	m.T0[v716].(func(*base.Module, int32))(m, v17+int32(408))
	mBase = m.M
	v730 = m.ExcPending
	if v730 != 0 {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v736 = m.ExcPending
	if v736 != 0 {
		goto L176
	} else {
		goto L192
	}
L191:
	;
	v741 = v687
	v744 = v690
	goto L2
L192:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v741
	v761 = v744
	goto L1
}
func F__Z12get_key_namePKvPmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = F_strlen(m, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4
	return l0
}
func F__Z12init_ftfuncsP3THDP13st_select_lexb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 204, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	if v13 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v17 = v13
	v20 = v12
	v21 = v8
	goto L4
L4:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 1))))
	if v23&int32(4) == int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L1
L6:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	if v51 != 0 {
		v17 = v51
		v20 = v47
		v21 = v49
		goto L4
	} else {
		goto L20
	}
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	v31 = v29 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v31
	if v31 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L9
L9:
	;
	v40 = F__ZN15Item_func_match11init_searchEP3THDb(m, v17, l0, l2)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v28
	v47 = v28
	v49 = v21
	goto L6
L11:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v33 != v34 {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	v36 = v8
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v36
	goto L10
L14:
	;
	v36 = v21
	goto L13
L15:
	;
	return int32(0)
L16:
	;
	if v40 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(1)
L18:
	;
	goto L19
L19:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v47 = v46
	v49 = v20
	goto L6
L20:
	;
	goto L5
}
func F__Z12row_undo_modP11undo_node_tP9que_thr_t(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v60 int64
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int64
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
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
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v159 int64
	_ = v159
	var v162 int32
	_ = v162
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int64
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int64
	_ = v193
	var v196 int32
	_ = v196
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int64
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v362 int32
	_ = v362
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v418 int32
	_ = v418
	var v424 int32
	_ = v424
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v443 int32
	_ = v443
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int64
	_ = v459
	var v460 int64
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int64
	_ = v467
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v606 int32
	_ = v606
	var v611 int32
	_ = v611
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v636 int32
	_ = v636
	var v652 int32
	_ = v652
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v687 int32
	_ = v687
	var v692 int32
	_ = v692
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v717 int32
	_ = v717
	var v733 int32
	_ = v733
	var v738 int32
	_ = v738
	var v741 int32
	_ = v741
	var v747 int32
	_ = v747
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v764 int32
	_ = v764
	var v778 int32
	_ = v778
	var v784 int32
	_ = v784
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v813 int32
	_ = v813
	var v820 int32
	_ = v820
	var v832 int32
	_ = v832
	var v835 int32
	_ = v835
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v864 int32
	_ = v864
	var v869 int32
	_ = v869
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v888 int32
	_ = v888
	var v894 int32
	_ = v894
	var v910 int32
	_ = v910
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v941 int32
	_ = v941
	var v955 int32
	_ = v955
	var v962 int32
	_ = v962
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v990 int32
	_ = v990
	var v993 int32
	_ = v993
	var v1007 int32
	_ = v1007
	var v1010 int32
	_ = v1010
	var v1013 int32
	_ = v1013
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1020 int32
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1025 int32
	_ = v1025
	var v1027 int32
	_ = v1027
	var v1033 int32
	_ = v1033
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1044 int32
	_ = v1044
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1052 int32
	_ = v1052
	var v1057 int32
	_ = v1057
	var v1071 int32
	_ = v1071
	var v1073 int32
	_ = v1073
	var v1076 int32
	_ = v1076
	var v1082 int32
	_ = v1082
	var v1098 int32
	_ = v1098
	var v1103 int32
	_ = v1103
	var v1106 int32
	_ = v1106
	var v1123 int32
	_ = v1123
	var v1124 int32
	_ = v1124
	var v1129 int32
	_ = v1129
	var v1143 int32
	_ = v1143
	var v1150 int32
	_ = v1150
	var v1162 int32
	_ = v1162
	var v1164 int32
	_ = v1164
	var v1167 int32
	_ = v1167
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1200 int32
	_ = v1200
	var v1214 int32
	_ = v1214
	var v1217 int32
	_ = v1217
	var v1222 int32
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1241 int32
	_ = v1241
	var v1244 int32
	_ = v1244
	var v1248 int32
	_ = v1248
	var v1250 int32
	_ = v1250
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1256 int32
	_ = v1256
	var v1258 int32
	_ = v1258
	var v1260 int32
	_ = v1260
	var v1261 int32
	_ = v1261
	var v1266 int32
	_ = v1266
	var v1269 int32
	_ = v1269
	var v1270 int32
	_ = v1270
	var v1280 int32
	_ = v1280
	var v1289 int32
	_ = v1289
	var v1290 int32
	_ = v1290
	var v1295 int32
	_ = v1295
	var v1298 int32
	_ = v1298
	var v1315 int32
	_ = v1315
	var v1318 int32
	_ = v1318
	var v1322 int32
	_ = v1322
	var v1324 int32
	_ = v1324
	var v1326 int32
	_ = v1326
	var v1327 int32
	_ = v1327
	var v1330 int32
	_ = v1330
	var v1332 int32
	_ = v1332
	var v1334 int32
	_ = v1334
	var v1335 int32
	_ = v1335
	var v1345 int32
	_ = v1345
	var v1346 int32
	_ = v1346
	var v1353 int32
	_ = v1353
	var v1357 int32
	_ = v1357
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1367 int32
	_ = v1367
	var v1384 int32
	_ = v1384
	var v1387 int32
	_ = v1387
	var v1391 int32
	_ = v1391
	var v1393 int32
	_ = v1393
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1399 int32
	_ = v1399
	var v1402 int32
	_ = v1402
	var v1404 int32
	_ = v1404
	var v1407 int32
	_ = v1407
	var v1408 int32
	_ = v1408
	var v1417 int32
	_ = v1417
	var v1418 int32
	_ = v1418
	var v1419 int32
	_ = v1419
	var v1421 int64
	_ = v1421
	var v1422 int32
	_ = v1422
	var v1423 int32
	_ = v1423
	var v1426 int32
	_ = v1426
	var v1427 int32
	_ = v1427
	var v1428 int32
	_ = v1428
	var v1432 int32
	_ = v1432
	var v1435 int32
	_ = v1435
	var v1441 int32
	_ = v1441
	var v1444 int32
	_ = v1444
	var v1446 int32
	_ = v1446
	var v1447 int32
	_ = v1447
	var v1451 int32
	_ = v1451
	var v1454 int32
	_ = v1454
	var v1459 int32
	_ = v1459
	var v1460 int32
	_ = v1460
	var v1464 int32
	_ = v1464
	var v1467 int32
	_ = v1467
	var v1469 int64
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1471 int32
	_ = v1471
	var v1472 int32
	_ = v1472
	var v1484 int32
	_ = v1484
	var v1499 int32
	_ = v1499
	var v1500 int32
	_ = v1500
	var v1509 int32
	_ = v1509
	var v1515 int32
	_ = v1515
	var v1532 int32
	_ = v1532
	var v1535 int32
	_ = v1535
	var v1539 int32
	_ = v1539
	var v1541 int32
	_ = v1541
	var v1544 int32
	_ = v1544
	var v1545 int32
	_ = v1545
	var v1546 int32
	_ = v1546
	var v1547 int32
	_ = v1547
	var v1550 int32
	_ = v1550
	var v1552 int32
	_ = v1552
	var v1554 int32
	_ = v1554
	var v1556 int32
	_ = v1556
	var v1558 int64
	_ = v1558
	var v1559 int32
	_ = v1559
	var v1560 int32
	_ = v1560
	var v1561 int32
	_ = v1561
	var v1562 int32
	_ = v1562
	var v1563 int32
	_ = v1563
	var v1567 int32
	_ = v1567
	var v1570 int32
	_ = v1570
	var v1576 int32
	_ = v1576
	var v1579 int32
	_ = v1579
	var v1581 int32
	_ = v1581
	var v1582 int32
	_ = v1582
	var v1586 int32
	_ = v1586
	var v1589 int32
	_ = v1589
	var v1594 int32
	_ = v1594
	var v1595 int32
	_ = v1595
	var v1599 int32
	_ = v1599
	var v1602 int32
	_ = v1602
	var v1603 int64
	_ = v1603
	var v1604 int32
	_ = v1604
	var v1605 int32
	_ = v1605
	var v1606 int32
	_ = v1606
	var v1618 int32
	_ = v1618
	var v1634 int32
	_ = v1634
	var v1640 int32
	_ = v1640
	var v1641 int32
	_ = v1641
	var v1642 int32
	_ = v1642
	var v1653 int32
	_ = v1653
	var v1656 int32
	_ = v1656
	var v1657 int32
	_ = v1657
	var v1658 int32
	_ = v1658
	var v1659 int32
	_ = v1659
	var v1662 int64
	_ = v1662
	var v1665 int32
	_ = v1665
	var v1682 int32
	_ = v1682
	var v1685 int32
	_ = v1685
	var v1689 int32
	_ = v1689
	var v1691 int32
	_ = v1691
	var v1694 int32
	_ = v1694
	var v1695 int32
	_ = v1695
	var v1696 int64
	_ = v1696
	var v1697 int32
	_ = v1697
	var v1698 int32
	_ = v1698
	var v1701 int32
	_ = v1701
	var v1702 int32
	_ = v1702
	var v1706 int32
	_ = v1706
	var v1709 int32
	_ = v1709
	var v1710 int32
	_ = v1710
	var v1711 int32
	_ = v1711
	var v1715 int32
	_ = v1715
	var v1716 int32
	_ = v1716
	var v1717 int32
	_ = v1717
	var v1723 int32
	_ = v1723
	var v1726 int32
	_ = v1726
	var v1727 int32
	_ = v1727
	var v1728 int32
	_ = v1728
	var v1740 int32
	_ = v1740
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1752, v1752__h uint64
	_, _ = v1752, v1752__h
	var v1757 int32
	_ = v1757
	var v1758 int32
	_ = v1758
	var v1760 int32
	_ = v1760
	var v1761 int32
	_ = v1761
	var v1765 int32
	_ = v1765
	var v1766 int32
	_ = v1766
	var v1767 int32
	_ = v1767
	var v1770 int32
	_ = v1770
	var v1777 int32
	_ = v1777
	var v1778 int32
	_ = v1778
	var v1781 int32
	_ = v1781
	var v1788 int32
	_ = v1788
	var v1789 int32
	_ = v1789
	var v1792 int32
	_ = v1792
	var v1802, v1802__h uint64
	_, _ = v1802, v1802__h
	var v1806 int32
	_ = v1806
	var v1809, v1809__h uint64
	_, _ = v1809, v1809__h
	var v1814 int32
	_ = v1814
	var v1817 int32
	_ = v1817
	var v1819 int32
	_ = v1819
	var v1838 int32
	_ = v1838
	var v1839 int32
	_ = v1839
	var v1840 int32
	_ = v1840
	var v1853 int32
	_ = v1853
	var v1856 int32
	_ = v1856
	var v1860 int32
	_ = v1860
	var v1864 int32
	_ = v1864
	var v1868 int32
	_ = v1868
	var v1869 int32
	_ = v1869
	var v1873 int32
	_ = v1873
	var v1882 int32
	_ = v1882
	var v1883 int32
	_ = v1883
	var v1888 int32
	_ = v1888
	var v1894 int32
	_ = v1894
	var v1907 int64
	_ = v1907
	var v1908 int32
	_ = v1908
	var v1909 int32
	_ = v1909
	var v1910 int32
	_ = v1910
	var v1922 int32
	_ = v1922
	var v1936 int32
	_ = v1936
	var v1937 int32
	_ = v1937
	var v1938 int32
	_ = v1938
	var v1940 int32
	_ = v1940
	var v1941 int32
	_ = v1941
	var v1942 int32
	_ = v1942
	var v1946 int32
	_ = v1946
	var v1947 int32
	_ = v1947
	var v1948 int32
	_ = v1948
	var v1952 int32
	_ = v1952
	var v1953 int32
	_ = v1953
	var v1959 int32
	_ = v1959
	var v1965 int32
	_ = v1965
	var v1985 int32
	_ = v1985
	var v2004 int32
	_ = v2004
	var v2007 int32
	_ = v2007
	var v2012 int32
	_ = v2012
	var v2026 int32
	_ = v2026
	var v2028 int32
	_ = v2028
	var v2045 int32
	_ = v2045
	var v2046 int32
	_ = v2046
	var v2049 int32
	_ = v2049
	var v2063 int32
	_ = v2063
	var v2065 int32
	_ = v2065
	var v2082 int32
	_ = v2082
	var v2084 int32
	_ = v2084
	var v2085 int32
	_ = v2085
	var v2086 int32
	_ = v2086
	var v2087 int32
	_ = v2087
	var v2089 int32
	_ = v2089
	var v2094 int32
	_ = v2094
	var v2097 int32
	_ = v2097
	var v2098 int32
	_ = v2098
	var v2101 int32
	_ = v2101
	var v2102 int64
	_ = v2102
	var v2104 int64
	_ = v2104
	var v2108 int32
	_ = v2108
	var v2111 int32
	_ = v2111
	var v2115 int32
	_ = v2115
	var v2116 int64
	_ = v2116
	var v2122 int32
	_ = v2122
	var v2125 int32
	_ = v2125
	var v2129 int32
	_ = v2129
	var v2131 int32
	_ = v2131
	var v2138 int32
	_ = v2138
	var v2140 int32
	_ = v2140
	var v2141 int64
	_ = v2141
	var v2147 int32
	_ = v2147
	var v2161 int32
	_ = v2161
	var v2164 int32
	_ = v2164
	var v2171 int32
	_ = v2171
	var v2176 int32
	_ = v2176
	var v2178 int32
	_ = v2178
	var v2184 int32
	_ = v2184
	var v2195 int32
	_ = v2195
	var v2196 int64
	_ = v2196
	var v2200 int32
	_ = v2200
	var v2202 int32
	_ = v2202
	var v2208 int32
	_ = v2208
	var v2218 int32
	_ = v2218
	v17 = m.G0
	v19 = v17 - int32(848)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 1439, 1))))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v28 = int32(15)
	v35 = m.G0
	v36 = int32(16)
	v37 = v35 - v36
	m.G0 = v37
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2, 1))))
	v40 = int32(7)
	v41 = int32(base.Ui32(v39) >> (uint(v40) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v28)), 0, 1))) = uint8(v41)
	v44 = v39 & v28
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(40))), 0, 1))) = uint8(v44)
	v49 = int32(base.Ui32(v39)>>(uint(int32(4))%32)) & v40
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(36))), 0, 1))) = uint8(v49)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4))) = v23 + int32(3)
	v55 = v37 + int32(12)
	v56 = F__ZL30mach_read_next_much_compressedPPKh(m, v55)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(48))), 0, 8))) = v56
	v60 = F__ZL30mach_read_next_much_compressedPPKh(m, v55)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(768))), 0, 8))) = v60
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
	m.G0 = v37 + v36
	goto L1
L1:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))) = uint8(v66)
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
	if v68 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	if v263 != 0 {
		goto L78
	} else {
		goto L79
	}
L3:
	;
	v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 768, 8)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741948, 0, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741944, 0, 4)))
	v206 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v193)>>(uint(int64(32))%64)))+base.I32_wrap_i64(v193)*int32(31), v205)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+v206<<(uint(int32(2))%32))), 0, 4)))
	if v210 != 0 {
		goto L52
	} else {
		goto L53
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v191
	v263 = v191
	goto L2
L5:
	;
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 768, 8)))
	v74 = int32(0)
	v77 = F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket(m, v71, v22&int32(1), v74, v74, v74)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	if v22&int32(1) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	return int32(0)
L9:
	;
	v191 = v77
	goto L4
L10:
	;
	goto L13
L11:
	;
	goto L12
L12:
	;
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 768, 8)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741948, 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741944, 0, 4)))
	v172 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v159)>>(uint(int64(32))%64)))+base.I32_wrap_i64(v159)*int32(31), v171)
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+v172<<(uint(int32(2))%32))), 0, 4)))
	if v176 != 0 {
		goto L42
	} else {
		goto L43
	}
L13:
	;
	v85 = int32(18741824)
	v88 = F___pthread_rwlock_tryrdlock(m, v85)
	mBase = m.M
	if v88 != int32(10) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L3
L17:
	;
	goto L16
L18:
	;
	v93 = int32(-100)
	goto L19
L19:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v95 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v108 = F___pthread_rwlock_tryrdlock(m, v85)
	mBase = m.M
	if v108 != int32(10) {
		goto L17
	} else {
		goto L27
	}
L21:
	;
	goto L20
L22:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v98 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	v99 = base.AtomicFence(m)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v100 == int32(0) {
		goto L21
	} else {
		goto L24
	}
L24:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v103 != 0 {
		goto L21
	} else {
		goto L25
	}
L25:
	;
	v104 = base.AtomicFence(m)
	v106 = v93 + int32(2)
	if v106 != 0 {
		v93 = v106
		goto L19
	} else {
		goto L26
	}
L26:
	;
	goto L21
L27:
	;
	goto L28
L28:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v115 = int32(2147483647)
	if v114&v115 != v115 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L17
L30:
	;
	v150 = F___pthread_rwlock_tryrdlock(m, v85)
	mBase = m.M
	if v150 == int32(10) {
		goto L28
	} else {
		goto L40
	}
L31:
	;
	goto L32
L32:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v126 = base.AtomicRmwCmpxchg32(m, v85, int32(4), v122, v122+int32(1))
	if v122 != v126 {
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v128 = int32(-1)
	v130 = base.AtomicRmwCmpxchg32(m, v85, int32(0), v114, v128)
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 8, 4)))
	v133 = F___timedwait(m, v85, v128)
	mBase = m.M
	goto L35
L34:
	;
	goto L33
L35:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v141 = base.AtomicRmwCmpxchg32(m, v85, int32(4), v137, v137-int32(1))
	if v137 != v141 {
		goto L35
	} else {
		goto L37
	}
L36:
	;
	if v133 == int32(0) {
		goto L30
	} else {
		goto L38
	}
L37:
	;
	goto L36
L38:
	;
	if v133 != int32(27) {
		goto L17
	} else {
		goto L39
	}
L39:
	;
	goto L30
L40:
	;
	goto L29
L41:
	;
	v191 = v190
	goto L4
L42:
	;
	v178 = v176
	goto L45
L43:
	;
	goto L44
L44:
	;
	v190 = int32(0)
	goto L41
L45:
	;
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 8)))
	if v159 == v179 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L44
L47:
	;
	v183 = base.AtomicRmwAdd32(m, v178, int32(352), int32(1))
	v190 = v178
	goto L41
L48:
	;
	goto L49
L49:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 4)))
	if v184 != 0 {
		v178 = v184
		goto L45
	} else {
		goto L50
	}
L50:
	;
	goto L46
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v224
	goto L61
L52:
	;
	v212 = v210
	goto L55
L53:
	;
	goto L54
L54:
	;
	v224 = int32(0)
	goto L51
L55:
	;
	v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 8)))
	if v193 == v213 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L54
L57:
	;
	v217 = base.AtomicRmwAdd32(m, v212, int32(352), int32(1))
	v224 = v212
	goto L51
L58:
	;
	goto L59
L59:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 4)))
	if v218 != 0 {
		v212 = v218
		goto L55
	} else {
		goto L60
	}
L60:
	;
	goto L56
L61:
	;
	v226 = int32(18741824)
	goto L65
L62:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v263 = v262
	goto L2
L64:
	;
	goto L62
L65:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v238 = int32(1)
	v242 = v237 & int32(2147483647)
	if v242 != v238 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v249 != 0 {
		goto L74
	} else {
		goto L75
	}
L67:
	;
	v245 = v237 - v238
	goto L69
L68:
	;
	v245 = int32(0)
	goto L69
L69:
	;
	if v242 != int32(2147483647) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v249 = v245
	goto L72
L71:
	;
	v249 = int32(0)
	goto L72
L72:
	;
	v251 = base.AtomicRmwCmpxchg32(m, v226, int32(0), v237, v249)
	if v251 != v237 {
		goto L65
	} else {
		goto L73
	}
L73:
	;
	goto L66
L74:
	;
	goto L64
L75:
	;
	v253 = int32(0)
	if base.B2i32(v236 == v253)&base.B2i32(v253 <= v237) != 0 {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	F___wasilibc_futex_wake_wasix(m, v226, v242)
	mBase = m.M
	goto L74
L77:
	;
	m.G0 = v19 + int32(848)
	return v2218
L78:
	;
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 38, 1))))
	if v264&int32(128) != 0 {
		v2202 = v263
		goto L81
	} else {
		goto L82
	}
L79:
	;
	goto L80
L80:
	;
	v2218 = int32(0)
	goto L77
L81:
	;
	v2208 = base.AtomicRmwSub32(m, v2202, int32(352), int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = int32(0)
	goto L80
L82:
	;
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 49, 1))))
	if v267&int32(8) != 0 {
		v2202 = v263
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 28, 4)))
	if v270 == int32(0) {
		v2202 = v263
		goto L81
	} else {
		goto L84
	}
L84:
	;
	v274 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v270, int32(92), 4)))))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if base.Ui32(int32(1073741824)) <= base.Ui32(v274) {
		v2202 = v275
		goto L81
	} else {
		goto L85
	}
L85:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 92, 4)))
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(44))), 0, 1))) = uint8(v286)
	v288 = int32(1)
	v290 = v62 + v288
	v291 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 1))))
	if int32(0) <= v291 {
		goto L88
	} else {
		goto L89
	}
L86:
	;
	v454 = l0 + int32(204)
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v456 = F__Z24trx_undo_rec_get_row_refPKhP12dict_index_tPPK8dtuple_tP16mem_block_info_t(m, v436+int32(4), v278, v454, v455)
	mBase = m.M
	v457 = m.ExcPending
	if v457 != 0 {
		goto L8
	} else {
		goto L113
	}
L87:
	;
	v355 = v350 + v290
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 4)))
	v362 = int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(24))), 0, 8))) = base.I64_extend_i32_u(v351)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v356^base.I32_rotr(v356, int32(16)))&int32(-16711936))>>(uint(v362)%32))^base.I32_rotr(v356, v362))
	v371 = v355 + int32(4)
	v372 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 4, 1))))
	if int32(0) <= v372 {
		goto L101
	} else {
		goto L102
	}
L88:
	;
	v350 = v288
	v351 = v291 & int32(255)
	goto L87
L89:
	;
	goto L90
L90:
	;
	if base.Ui32(v291) <= base.Ui32(int32(-65)) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v299 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 2))))
	v300 = int32(8)
	v350 = int32(2)
	v351 = (v299<<(uint(v300)%32) | int32(base.Ui32(v299)>>(uint(v300)%32))) & int32(16383)
	goto L87
L92:
	;
	goto L93
L93:
	;
	if base.Ui32(v291) <= base.Ui32(int32(-33)) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v309 = int32(3)
	v312 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v309)), 0, 1))))
	v313 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 2))))
	v350 = v309
	v351 = v312 | (v313<<(uint(int32(16))%32)|v313)&int32(2096896)
	goto L87
L95:
	;
	goto L96
L96:
	;
	if base.Ui32(v291) <= base.Ui32(int32(-17)) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4)))
	v325 = v323 & int32(-241)
	v331 = int32(8)
	v350 = int32(4)
	v351 = int32(base.Ui32((v323^base.I32_rotr(v325, int32(16)))&int32(-16711936))>>(uint(v331)%32)) ^ base.I32_rotr(v325, v331)
	goto L87
L98:
	;
	goto L99
L99:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 2, 4)))
	v343 = int32(8)
	v350 = int32(5)
	v351 = int32(base.Ui32((v337^base.I32_rotr(v337, int32(16)))&int32(-16711936))>>(uint(v343)%32)) ^ base.I32_rotr(v337, v343)
	goto L87
L100:
	;
	v436 = v371 + v432
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4)))
	v443 = int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(16))), 0, 8))) = base.I64_extend_i32_u(v430)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v437^base.I32_rotr(v437, int32(16)))&int32(-16711936))>>(uint(v443)%32))^base.I32_rotr(v437, v443))
	goto L86
L101:
	;
	v430 = v372 & int32(255)
	v432 = int32(1)
	goto L100
L102:
	;
	goto L103
L103:
	;
	if base.Ui32(v372) <= base.Ui32(int32(-65)) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v380 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 2))))
	v381 = int32(8)
	v430 = (v380<<(uint(v381)%32) | int32(base.Ui32(v380)>>(uint(v381)%32))) & int32(16383)
	v432 = int32(2)
	goto L100
L105:
	;
	goto L106
L106:
	;
	if base.Ui32(v372) <= base.Ui32(int32(-33)) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355+int32(6))), 0, 1))))
	v394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 4, 2))))
	v430 = v393 | (v394<<(uint(int32(16))%32)|v394)&int32(2096896)
	v432 = int32(3)
	goto L100
L108:
	;
	goto L109
L109:
	;
	if base.Ui32(v372) <= base.Ui32(int32(-17)) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	v406 = v404 & int32(-241)
	v412 = int32(8)
	v430 = int32(base.Ui32((v404^base.I32_rotr(v406, int32(16)))&int32(-16711936))>>(uint(v412)%32)) ^ base.I32_rotr(v406, v412)
	v432 = int32(4)
	goto L100
L111:
	;
	goto L112
L112:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 5, 4)))
	v424 = int32(8)
	v430 = int32(base.Ui32((v418^base.I32_rotr(v418, int32(16)))&int32(-16711936))>>(uint(v424)%32)) ^ base.I32_rotr(v418, v424)
	v432 = int32(5)
	goto L100
L113:
	;
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 1))))
	v459 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8)))
	v460 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 8)))
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 1))))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v465 = F__Z30trx_undo_update_rec_get_updatePKhP12dict_index_tmyyhP16mem_block_info_tPP5upd_t(m, v456, v278, v458, v459, v460, v461, v462, l0+int32(200))
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L8
	} else {
		goto L114
	}
L114:
	;
	v467 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = v467
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v469
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 4, 1))))
	if v472&int32(16) != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	if v472&int32(223) != int32(16) {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	goto L117
L117:
	;
	v488 = F__Z29row_undo_search_clust_to_pcurP11undo_node_t(m, l0)
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L8
	} else {
		goto L121
	}
L118:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v2202 = v479
	goto L81
L119:
	;
	goto L120
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4))) = int32(16862108)
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 4, 1))))
	v486 = v482&int32(32) | int32(20)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 4, 1))) = uint8(v486)
	goto L117
L121:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v488 == int32(0) {
		v2202 = v490
		goto L81
	} else {
		goto L122
	}
L122:
	;
	v493 = int32(16862108)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	if v494 == v493 {
		v513 = v490
		v514 = v493
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v515
	goto L129
L124:
	;
	v497 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 46, 2))))
	if v497&int32(16368) == int32(0) {
		v513 = v490
		v514 = v494
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	if v506&int32(1) != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v509 = int32(0)
	goto L128
L127:
	;
	v509 = v465
	goto L128
L128:
	;
	F__Z20row_upd_replace_vcolP8dtuple_tPK12dict_table_tPK5upd_tbS0_PKh(m, v502, v490, v503, v504, v509)
	mBase = m.M
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	v513 = v511
	v514 = v512
	goto L123
L129:
	;
	v517 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 1))))
	if v517 != 0 {
		goto L136
	} else {
		goto L137
	}
L131:
	;
	v2195 = int32(m.ExcTag)
	v2196 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	F__ZN5mtr_tD2Ev(m, v2184)
	mBase = m.M
	v2200 = m.ExcPending
	if v2200 != 0 {
		goto L8
	} else {
		goto L534
	}
L132:
	;
	F_abort(m)
	mBase = m.M
	v2178 = m.ExcPending
	if v2178 != 0 {
		v2184 = v465
		goto L131
	} else {
		goto L533
	}
L133:
	;
	goto L529
L134:
	;
	goto L525
L135:
	;
	v2161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v2164 = base.AtomicRmwSub32(m, v2161, int32(352), int32(1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = int32(0)
	v2218 = v2147
	goto L77
L136:
	;
	goto L375
L137:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v518
	if v518 == int32(0) {
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v522 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
	switch v522 - int32(12) {
	case 0:
		goto L142
	case 1:
		goto L140
	case 2:
		goto L141
	default:
		goto L132
	}
L139:
	;
	if v1167 != 0 {
		v2147 = v1167
		goto L135
	} else {
		goto L374
	}
L140:
	;
	goto L310
L141:
	;
	goto L251
L142:
	;
	v525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 1))))
	if v525&int32(1) != 0 {
		goto L136
	} else {
		goto L143
	}
L143:
	;
	goto L144
L144:
	;
	v528 = int32(0)
	v531 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v528, int32(1024), v528)
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	if v531 != 0 {
		goto L148
	} else {
		goto L149
	}
L146:
	;
	v2184 = v465
	goto L131
L147:
	;
	goto L145
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 8, 4))) = v531
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 4, 4))) = v531
	goto L150
L149:
	;
	goto L150
L150:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v543 = v531 + int32(40)
	v547 = v541
	v549 = v465
	goto L152
L151:
	;
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 8, 4)))
	if v778 == int32(0) {
		v1167 = v764
		goto L139
	} else {
		goto L243
	}
L152:
	;
	v560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 25, 1))))
	if v560&int32(12) != 0 {
		v747 = v549
		goto L154
	} else {
		goto L155
	}
L153:
	;
	v764 = int32(0)
	goto L151
L154:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v759
	if v759 != 0 {
		v547 = v759
		v549 = v747
		goto L152
	} else {
		goto L242
	}
L155:
	;
	v563 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 37, 1))))
	if v563&int32(16) != 0 {
		v747 = v549
		goto L154
	} else {
		goto L156
	}
L156:
	;
	goto L157
L157:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	v570 = F__Z37row_upd_changes_ord_field_binary_funcP12dict_index_tPK5upd_tPK8dtuple_tPK9row_ext_tm(m, v547, v566, v567, v568, int32(2))
	mBase = m.M
	v571 = m.ExcPending
	if v571 != 0 {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	if v570 == int32(0) {
		v747 = v549
		goto L154
	} else {
		goto L161
	}
L159:
	;
	v2184 = v549
	goto L131
L160:
	;
	goto L158
L161:
	;
	goto L162
L162:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	v577 = F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m, v574, v575, v547, v531, int32(0))
	mBase = m.M
	v578 = m.ExcPending
	if v578 != 0 {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	if v577 == int32(0) {
		goto L167
	} else {
		goto L168
	}
L164:
	;
	v2184 = v549
	goto L131
L165:
	;
	goto L163
L166:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 8, 4)))
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4)))
	v602 = v531 + v601
	if base.Ui32(v600) <= base.Ui32(v602) {
		goto L186
	} else {
		goto L187
	}
L167:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 16, 4)))
	v582 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v581)), 36, 1))))
	if v582&int32(32) != 0 {
		goto L166
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	goto L175
L170:
	;
	goto L171
L171:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8879338), int32(8705700), int32(1170))
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L173
	} else {
		goto L174
	}
L172:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L173:
	;
	v2184 = v549
	goto L131
L174:
	;
	goto L172
L175:
	;
	v591 = F__ZL39row_undo_mod_del_mark_or_remove_sec_lowP11undo_node_tP9que_thr_tP12dict_index_tP8dtuple_t14btr_latch_mode(m, l0, l1, v547, v577, int32(2))
	mBase = m.M
	v592 = m.ExcPending
	if v592 != 0 {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	if v591 == int32(0) {
		goto L166
	} else {
		goto L179
	}
L177:
	;
	v2184 = v549
	goto L131
L178:
	;
	goto L176
L179:
	;
	goto L180
L180:
	;
	v596 = F__ZL39row_undo_mod_del_mark_or_remove_sec_lowP11undo_node_tP9que_thr_tP12dict_index_tP8dtuple_t14btr_latch_mode(m, l0, l1, v547, v577, int32(42))
	mBase = m.M
	v597 = m.ExcPending
	if v597 != 0 {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	if v596 != 0 {
		v764 = v596
		goto L151
	} else {
		goto L184
	}
L182:
	;
	v2184 = v591
	goto L131
L183:
	;
	goto L181
L184:
	;
	goto L166
L185:
	;
	v652 = v602 - v636
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636+int32(36))), 0, 4))) = v652
	if v636 == v531 {
		goto L198
	} else {
		goto L199
	}
L186:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600+int32(36))), 0, 4)))
	if base.Ui32(v602) <= base.Ui32(v600+v606) {
		v636 = v600
		goto L185
	} else {
		goto L189
	}
L187:
	;
	goto L188
L188:
	;
	v611 = v600
	goto L190
L189:
	;
	goto L188
L190:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 16, 4)))
	goto L192
L191:
	;
	v636 = v625
	goto L185
L192:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v531, v611)
	mBase = m.M
	v627 = m.ExcPending
	if v627 != 0 {
		goto L194
	} else {
		goto L195
	}
L193:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625+int32(36))), 0, 4)))
	if base.Ui32(v602) < base.Ui32(v625) {
		v611 = v625
		goto L190
	} else {
		goto L196
	}
L194:
	;
	v2184 = v611
	goto L131
L195:
	;
	goto L193
L196:
	;
	if base.Ui32(v625+v630) < base.Ui32(v602) {
		v611 = v625
		goto L190
	} else {
		goto L197
	}
L197:
	;
	goto L191
L198:
	;
	goto L205
L199:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636+int32(40))), 0, 4)))
	if v652 != v657 {
		goto L198
	} else {
		goto L200
	}
L200:
	;
	goto L201
L201:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v531, v636)
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	goto L198
L203:
	;
	v2184 = v652
	goto L131
L204:
	;
	goto L202
L205:
	;
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 4)))
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	v664 = F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m, v661, v662, v547, v531, int32(2))
	mBase = m.M
	v665 = m.ExcPending
	if v665 != 0 {
		goto L207
	} else {
		goto L208
	}
L206:
	;
	if v664 == int32(0) {
		goto L134
	} else {
		goto L209
	}
L207:
	;
	v2184 = v652
	goto L131
L208:
	;
	goto L206
L209:
	;
	goto L210
L210:
	;
	v669 = F__ZL43row_undo_mod_del_unmark_sec_and_undo_update14btr_latch_modeP9que_thr_tP12dict_index_tP8dtuple_t(m, int32(2), l1, v547, v664)
	mBase = m.M
	v670 = m.ExcPending
	if v670 != 0 {
		goto L212
	} else {
		goto L213
	}
L211:
	;
	if v669 == int32(1000) {
		goto L214
	} else {
		goto L215
	}
L212:
	;
	v2184 = v664
	goto L131
L213:
	;
	goto L211
L214:
	;
	goto L217
L215:
	;
	v676 = v669
	goto L216
L216:
	;
	switch v676 {
	case 0:
		goto L221
	default:
		v764 = v676
		goto L151
	case 17:
		goto L222
	}
L217:
	;
	v674 = F__ZL43row_undo_mod_del_unmark_sec_and_undo_update14btr_latch_modeP9que_thr_tP12dict_index_tP8dtuple_t(m, int32(10), l1, v547, v664)
	mBase = m.M
	v675 = m.ExcPending
	if v675 != 0 {
		goto L219
	} else {
		goto L220
	}
L218:
	;
	v676 = v674
	goto L216
L219:
	;
	v2184 = v664
	goto L131
L220:
	;
	goto L218
L221:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 8, 4)))
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4)))
	v683 = v531 + v682
	if base.Ui32(v681) <= base.Ui32(v683) {
		goto L224
	} else {
		goto L225
	}
L222:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547)), 24, 4))) = v677 | int32(1024)
	goto L221
L223:
	;
	v733 = v683 - v717
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717+int32(36))), 0, 4))) = v733
	if v717 == v531 {
		v747 = v683
		goto L154
	} else {
		goto L236
	}
L224:
	;
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681+int32(36))), 0, 4)))
	if base.Ui32(v683) <= base.Ui32(v681+v687) {
		v717 = v681
		goto L223
	} else {
		goto L227
	}
L225:
	;
	goto L226
L226:
	;
	v692 = v681
	goto L228
L227:
	;
	goto L226
L228:
	;
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 16, 4)))
	goto L230
L229:
	;
	v717 = v706
	goto L223
L230:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v531, v692)
	mBase = m.M
	v708 = m.ExcPending
	if v708 != 0 {
		goto L232
	} else {
		goto L233
	}
L231:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706+int32(36))), 0, 4)))
	if base.Ui32(v683) < base.Ui32(v706) {
		v692 = v706
		goto L228
	} else {
		goto L234
	}
L232:
	;
	v2184 = v683
	goto L131
L233:
	;
	goto L231
L234:
	;
	if base.Ui32(v706+v711) < base.Ui32(v683) {
		v692 = v706
		goto L228
	} else {
		goto L235
	}
L235:
	;
	goto L229
L236:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717+int32(40))), 0, 4)))
	if v733 != v738 {
		v747 = v683
		goto L154
	} else {
		goto L237
	}
L237:
	;
	goto L238
L238:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v531, v717)
	mBase = m.M
	v741 = m.ExcPending
	if v741 != 0 {
		goto L240
	} else {
		goto L241
	}
L239:
	;
	v747 = v683
	goto L154
L240:
	;
	v2184 = v683
	goto L131
L241:
	;
	goto L239
L242:
	;
	goto L153
L243:
	;
	v784 = v778
	goto L244
L244:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 16, 4)))
	goto L246
L245:
	;
	v1167 = v764
	goto L139
L246:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v531, v784)
	mBase = m.M
	v799 = m.ExcPending
	if v799 != 0 {
		goto L248
	} else {
		goto L249
	}
L247:
	;
	if v797 != 0 {
		v784 = v797
		goto L244
	} else {
		goto L250
	}
L248:
	;
	v2184 = v797
	goto L131
L249:
	;
	goto L247
L250:
	;
	goto L245
L251:
	;
	v800 = int32(0)
	v803 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v800, int32(1024), v800)
	mBase = m.M
	v804 = m.ExcPending
	if v804 != 0 {
		goto L253
	} else {
		goto L254
	}
L252:
	;
	if v803 != 0 {
		goto L255
	} else {
		goto L256
	}
L253:
	;
	v2184 = v465
	goto L131
L254:
	;
	goto L252
L255:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 8, 4))) = v803
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 4, 4))) = v803
	goto L257
L256:
	;
	goto L257
L257:
	;
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v820 = v813
	goto L259
L258:
	;
	v955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 8, 4)))
	if v955 == int32(0) {
		v1167 = v941
		goto L139
	} else {
		goto L302
	}
L259:
	;
	v832 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 25, 1))))
	if v832&int32(12) != 0 {
		goto L261
	} else {
		goto L262
	}
L260:
	;
	v941 = int32(0)
	goto L258
L261:
	;
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v935)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v936
	if v936 != 0 {
		v820 = v936
		goto L259
	} else {
		goto L301
	}
L262:
	;
	v835 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 37, 1))))
	if v835&int32(16) != 0 {
		goto L261
	} else {
		goto L263
	}
L263:
	;
	goto L264
L264:
	;
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	v841 = F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m, v838, v839, v820, v803, int32(0))
	mBase = m.M
	v842 = m.ExcPending
	if v842 != 0 {
		goto L266
	} else {
		goto L267
	}
L265:
	;
	if v841 == int32(0) {
		goto L133
	} else {
		goto L268
	}
L266:
	;
	v2184 = v803
	goto L131
L267:
	;
	goto L265
L268:
	;
	goto L269
L269:
	;
	v846 = F__ZL43row_undo_mod_del_unmark_sec_and_undo_update14btr_latch_modeP9que_thr_tP12dict_index_tP8dtuple_t(m, int32(2), l1, v820, v841)
	mBase = m.M
	v847 = m.ExcPending
	if v847 != 0 {
		goto L271
	} else {
		goto L272
	}
L270:
	;
	if v846 == int32(1000) {
		goto L273
	} else {
		goto L274
	}
L271:
	;
	v2184 = v803
	goto L131
L272:
	;
	goto L270
L273:
	;
	goto L276
L274:
	;
	v853 = v846
	goto L275
L275:
	;
	switch v853 {
	case 0:
		goto L280
	default:
		v941 = v853
		goto L258
	case 17:
		goto L281
	}
L276:
	;
	v851 = F__ZL43row_undo_mod_del_unmark_sec_and_undo_update14btr_latch_modeP9que_thr_tP12dict_index_tP8dtuple_t(m, int32(10), l1, v820, v841)
	mBase = m.M
	v852 = m.ExcPending
	if v852 != 0 {
		goto L278
	} else {
		goto L279
	}
L277:
	;
	v853 = v851
	goto L275
L278:
	;
	v2184 = v803
	goto L131
L279:
	;
	goto L277
L280:
	;
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 8, 4)))
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803+int32(40))), 0, 4)))
	v860 = v803 + v859
	if base.Ui32(v858) <= base.Ui32(v860) {
		goto L283
	} else {
		goto L284
	}
L281:
	;
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v820)), 24, 4))) = v854 | int32(1024)
	goto L280
L282:
	;
	v910 = v860 - v894
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894+int32(36))), 0, 4))) = v910
	if v894 == v803 {
		goto L261
	} else {
		goto L295
	}
L283:
	;
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858+int32(36))), 0, 4)))
	if base.Ui32(v860) <= base.Ui32(v858+v864) {
		v894 = v858
		goto L282
	} else {
		goto L286
	}
L284:
	;
	goto L285
L285:
	;
	v869 = v858
	goto L287
L286:
	;
	goto L285
L287:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 16, 4)))
	goto L289
L288:
	;
	v894 = v883
	goto L282
L289:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v803, v869)
	mBase = m.M
	v885 = m.ExcPending
	if v885 != 0 {
		goto L291
	} else {
		goto L292
	}
L290:
	;
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v883+int32(36))), 0, 4)))
	if base.Ui32(v860) < base.Ui32(v883) {
		v869 = v883
		goto L287
	} else {
		goto L293
	}
L291:
	;
	v2184 = v803
	goto L131
L292:
	;
	goto L290
L293:
	;
	if base.Ui32(v883+v888) < base.Ui32(v860) {
		v869 = v883
		goto L287
	} else {
		goto L294
	}
L294:
	;
	goto L288
L295:
	;
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894+int32(40))), 0, 4)))
	if v910 != v915 {
		goto L261
	} else {
		goto L296
	}
L296:
	;
	goto L297
L297:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v803, v894)
	mBase = m.M
	v918 = m.ExcPending
	if v918 != 0 {
		goto L299
	} else {
		goto L300
	}
L298:
	;
	goto L261
L299:
	;
	v2184 = v803
	goto L131
L300:
	;
	goto L298
L301:
	;
	goto L260
L302:
	;
	v962 = v955
	goto L303
L303:
	;
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v962)), 16, 4)))
	goto L305
L304:
	;
	v1167 = v941
	goto L139
L305:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v803, v962)
	mBase = m.M
	v976 = m.ExcPending
	if v976 != 0 {
		goto L307
	} else {
		goto L308
	}
L306:
	;
	if v974 != 0 {
		v962 = v974
		goto L303
	} else {
		goto L309
	}
L307:
	;
	v2184 = v803
	goto L131
L308:
	;
	goto L306
L309:
	;
	goto L304
L310:
	;
	v977 = int32(0)
	v980 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v977, int32(1024), v977)
	mBase = m.M
	v981 = m.ExcPending
	if v981 != 0 {
		goto L312
	} else {
		goto L313
	}
L311:
	;
	if v980 != 0 {
		goto L314
	} else {
		goto L315
	}
L312:
	;
	v2184 = v465
	goto L131
L313:
	;
	goto L311
L314:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 8, 4))) = v980
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 4, 4))) = v980
	goto L316
L315:
	;
	goto L316
L316:
	;
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v993 = v990
	goto L318
L317:
	;
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 8, 4)))
	if v1143 == int32(0) {
		v1167 = v1129
		goto L139
	} else {
		goto L366
	}
L318:
	;
	v1007 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 25, 1))))
	if v1007&int32(12) != 0 {
		goto L320
	} else {
		goto L321
	}
L319:
	;
	v1129 = int32(0)
	goto L317
L320:
	;
	v1123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	v1124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1123)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4))) = v1124
	if v1124 != 0 {
		v993 = v1124
		goto L318
	} else {
		goto L365
	}
L321:
	;
	v1010 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 37, 1))))
	if v1010&int32(16) != 0 {
		goto L320
	} else {
		goto L322
	}
L322:
	;
	goto L323
L323:
	;
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	v1016 = F__Z25row_build_index_entry_lowPK8dtuple_tPK9row_ext_tPK12dict_index_tP16mem_block_info_tm(m, v1013, v1014, v993, v980, int32(0))
	mBase = m.M
	v1017 = m.ExcPending
	if v1017 != 0 {
		goto L325
	} else {
		goto L326
	}
L324:
	;
	if v1016 == int32(0) {
		goto L328
	} else {
		goto L329
	}
L325:
	;
	v2184 = v980
	goto L131
L326:
	;
	goto L324
L327:
	;
	v1044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 8, 4)))
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980+int32(40))), 0, 4)))
	v1048 = v980 + v1047
	if base.Ui32(v1044) <= base.Ui32(v1048) {
		goto L347
	} else {
		goto L348
	}
L328:
	;
	v1020 = int32(40)
	v1022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v1020)), 0, 4)))
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1022+v1020)), 0, 4)))
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569920, 0, 4)))
	if v1025 == v1027 {
		goto L327
	} else {
		goto L331
	}
L329:
	;
	goto L330
L330:
	;
	goto L336
L331:
	;
	goto L332
L332:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8418813), int32(8705700), int32(1040))
	mBase = m.M
	v1033 = m.ExcPending
	if v1033 != 0 {
		goto L334
	} else {
		goto L335
	}
L333:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L334:
	;
	v2184 = v980
	goto L131
L335:
	;
	goto L333
L336:
	;
	v1035 = F__ZL39row_undo_mod_del_mark_or_remove_sec_lowP11undo_node_tP9que_thr_tP12dict_index_tP8dtuple_t14btr_latch_mode(m, l0, l1, v993, v1016, int32(2))
	mBase = m.M
	v1036 = m.ExcPending
	if v1036 != 0 {
		goto L338
	} else {
		goto L339
	}
L337:
	;
	if v1035 == int32(0) {
		goto L327
	} else {
		goto L340
	}
L338:
	;
	v2184 = v980
	goto L131
L339:
	;
	goto L337
L340:
	;
	goto L341
L341:
	;
	v1040 = F__ZL39row_undo_mod_del_mark_or_remove_sec_lowP11undo_node_tP9que_thr_tP12dict_index_tP8dtuple_t14btr_latch_mode(m, l0, l1, v993, v1016, int32(42))
	mBase = m.M
	v1041 = m.ExcPending
	if v1041 != 0 {
		goto L343
	} else {
		goto L344
	}
L342:
	;
	if v1040 != 0 {
		v1129 = v1040
		goto L317
	} else {
		goto L345
	}
L343:
	;
	v2184 = v980
	goto L131
L344:
	;
	goto L342
L345:
	;
	goto L327
L346:
	;
	v1098 = v1048 - v1082
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082+int32(36))), 0, 4))) = v1098
	if v1082 == v980 {
		goto L320
	} else {
		goto L359
	}
L347:
	;
	v1052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1044+int32(36))), 0, 4)))
	if base.Ui32(v1048) <= base.Ui32(v1044+v1052) {
		v1082 = v1044
		goto L346
	} else {
		goto L350
	}
L348:
	;
	goto L349
L349:
	;
	v1057 = v1044
	goto L351
L350:
	;
	goto L349
L351:
	;
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 16, 4)))
	goto L353
L352:
	;
	v1082 = v1071
	goto L346
L353:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v980, v1057)
	mBase = m.M
	v1073 = m.ExcPending
	if v1073 != 0 {
		goto L355
	} else {
		goto L356
	}
L354:
	;
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1071+int32(36))), 0, 4)))
	if base.Ui32(v1048) < base.Ui32(v1071) {
		v1057 = v1071
		goto L351
	} else {
		goto L357
	}
L355:
	;
	v2184 = v980
	goto L131
L356:
	;
	goto L354
L357:
	;
	if base.Ui32(v1071+v1076) < base.Ui32(v1048) {
		v1057 = v1071
		goto L351
	} else {
		goto L358
	}
L358:
	;
	goto L352
L359:
	;
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1082+int32(40))), 0, 4)))
	if v1098 != v1103 {
		goto L320
	} else {
		goto L360
	}
L360:
	;
	goto L361
L361:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v980, v1082)
	mBase = m.M
	v1106 = m.ExcPending
	if v1106 != 0 {
		goto L363
	} else {
		goto L364
	}
L362:
	;
	goto L320
L363:
	;
	v2184 = v980
	goto L131
L364:
	;
	goto L362
L365:
	;
	goto L319
L366:
	;
	v1150 = v1143
	goto L367
L367:
	;
	v1162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1150)), 16, 4)))
	goto L369
L368:
	;
	v1167 = v1129
	goto L139
L369:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v980, v1150)
	mBase = m.M
	v1164 = m.ExcPending
	if v1164 != 0 {
		goto L371
	} else {
		goto L372
	}
L370:
	;
	if v1162 != 0 {
		v1150 = v1162
		goto L367
	} else {
		goto L373
	}
L371:
	;
	v2184 = v980
	goto L131
L372:
	;
	goto L370
L373:
	;
	goto L368
L374:
	;
	goto L136
L375:
	;
	v1198 = v19 + int32(48)
	v1199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v1200 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 688, 4))) = v1200
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 160, 4))) = v1200
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 12, 4))) = v1199
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 20, 4))) = v19 + int32(80)
	v1214 = v19 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 176, 4))) = v1214
	v1217 = v19 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 168, 4))) = v1217
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 164, 4))) = v1217
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 172, 4))) = v1214
	goto L378
L376:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v1222 = m.ExcPending
	if v1222 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L379
	}
L378:
	;
	goto L376
L379:
	;
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v1224 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 688, 4))) = v1224
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 160, 4))) = v1224
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 4, 2))) = uint16(v1224)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 0, 4))) = v1224
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 16, 4))) = v1224
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 712, 4))) = v1224
	v1241 = v19 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 176, 4))) = v1241
	v1244 = v19 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 168, 4))) = v1244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 164, 4))) = v1244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 172, 4))) = v1241
	v1248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))))
	v1250 = v1248 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))) = uint8(v1250)
	goto L380
L380:
	;
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 16, 4)))
	v1253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252)), 37, 1))))
	if v1253&int32(64) != 0 {
		goto L382
	} else {
		goto L383
	}
L381:
	;
	v1266 = int32(0)
	v1269 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v1266, int32(1024), v1266)
	mBase = m.M
	v1270 = m.ExcPending
	if v1270 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L386
	}
L382:
	;
	v1256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))))
	v1258 = v1256 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))) = uint8(v1258)
	goto L381
L383:
	;
	goto L384
L384:
	;
	v1260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252)), 28, 4)))
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1260)), 32, 4)))
	if v1261 == int32(0) {
		goto L381
	} else {
		goto L385
	}
L385:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 16, 4))) = v1260
	goto L381
L386:
	;
	if v1269 != 0 {
		goto L387
	} else {
		goto L388
	}
L387:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1269)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1269)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1269)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1269)), 8, 4))) = v1269
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1269)), 4, 4))) = v1269
	goto L389
L388:
	;
	goto L389
L389:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4))) = v1269
	v1280 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v1280
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v1280
	v1289 = F__ZL22row_undo_mod_clust_lowP11undo_node_tPPtPP16mem_block_info_tS4_PhP9que_thr_tP5mtr_t14btr_latch_mode(m, l0, v19+int32(36), v19+int32(40), v1269, l1, v1198, int32(2))
	mBase = m.M
	v1290 = m.ExcPending
	if v1290 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L390
	}
L390:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v1289
	if v1289 != 0 {
		goto L391
	} else {
		goto L392
	}
L391:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(8)
	F__ZN5mtr_t6commitEv(m, v1198)
	mBase = m.M
	v1295 = m.ExcPending
	if v1295 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L394
	}
L392:
	;
	v1353 = int32(1)
	goto L393
L393:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(8)
	F__ZN5mtr_t6commitEv(m, v1198)
	mBase = m.M
	v1357 = m.ExcPending
	if v1357 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L402
	}
L394:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(1)
	v1298 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 688, 4))) = v1298
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 160, 4))) = v1298
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 4, 2))) = uint16(v1298)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 0, 4))) = v1298
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 16, 4))) = v1298
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 712, 4))) = v1298
	v1315 = v19 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 176, 4))) = v1315
	v1318 = v19 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 168, 4))) = v1318
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 164, 4))) = v1318
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 172, 4))) = v1315
	v1322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))))
	v1324 = v1322 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))) = uint8(v1324)
	goto L395
L395:
	;
	v1326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 16, 4)))
	v1327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1326)), 37, 1))))
	if v1327&int32(64) != 0 {
		goto L397
	} else {
		goto L398
	}
L396:
	;
	v1345 = F__ZL22row_undo_mod_clust_lowP11undo_node_tPPtPP16mem_block_info_tS4_PhP9que_thr_tP5mtr_t14btr_latch_mode(m, l0, v19+int32(36), v19+int32(40), v1269, l1, v1198, int32(10))
	mBase = m.M
	v1346 = m.ExcPending
	if v1346 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L401
	}
L397:
	;
	v1330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))))
	v1332 = v1330 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))) = uint8(v1332)
	goto L396
L398:
	;
	goto L399
L399:
	;
	v1334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1326)), 28, 4)))
	v1335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1334)), 32, 4)))
	if v1335 == int32(0) {
		goto L396
	} else {
		goto L400
	}
L400:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 16, 4))) = v1334
	goto L396
L401:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v1345
	v1353 = base.B2i32(v1345 == int32(0))
	goto L393
L402:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(1)
	if v1353 == int32(0) {
		goto L403
	} else {
		goto L404
	}
L403:
	;
	v2004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	if v2004 == int32(0) {
		goto L495
	} else {
		goto L496
	}
L404:
	;
	v1363 = l0 + int32(88)
	v1364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
	if v1364 == int32(13) {
		goto L406
	} else {
		goto L407
	}
L405:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(8)
	F__ZN5mtr_t6commitEv(m, v1198)
	mBase = m.M
	v1985 = m.ExcPending
	if v1985 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L494
	}
L406:
	;
	v1367 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 688, 4))) = v1367
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 160, 4))) = v1367
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 4, 2))) = uint16(v1367)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 0, 4))) = v1367
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 16, 4))) = v1367
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 712, 4))) = v1367
	v1384 = v19 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 176, 4))) = v1384
	v1387 = v19 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 168, 4))) = v1387
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 164, 4))) = v1387
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 172, 4))) = v1384
	v1391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))))
	v1393 = v1391 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))) = uint8(v1393)
	goto L409
L407:
	;
	goto L408
L408:
	;
	v1658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 16, 4)))
	v1659 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1658)), 37, 1))))
	if v1659&int32(64) != 0 {
		goto L403
	} else {
		goto L456
	}
L409:
	;
	v1396 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, v1363, int32(2), v1198)
	mBase = m.M
	v1397 = m.ExcPending
	if v1397 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L410
	}
L410:
	;
	if v1396 != 0 {
		goto L405
	} else {
		goto L411
	}
L411:
	;
	v1398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 16, 4)))
	v1399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 37, 1))))
	if v1399&int32(64) != 0 {
		goto L413
	} else {
		goto L414
	}
L412:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(1)
	v1515 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 688, 4))) = v1515
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 160, 4))) = v1515
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 4, 2))) = uint16(v1515)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 0, 4))) = v1515
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 16, 4))) = v1515
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 712, 4))) = v1515
	v1532 = v19 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 176, 4))) = v1532
	v1535 = v19 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 168, 4))) = v1535
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 164, 4))) = v1535
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 172, 4))) = v1532
	v1539 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))))
	v1541 = v1539 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))) = uint8(v1541)
	goto L435
L413:
	;
	v1402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))))
	v1404 = v1402 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))) = uint8(v1404)
	v1407 = F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t(m, v1363, int32(0), v1198)
	mBase = m.M
	v1408 = m.ExcPending
	if v1408 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L416
	}
L414:
	;
	goto L415
L415:
	;
	v1418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1398)), 28, 4)))
	v1419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1418)), 32, 4)))
	if v1419 != 0 {
		goto L419
	} else {
		goto L420
	}
L416:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v1407
	if v1407 != int32(1000) {
		goto L405
	} else {
		goto L417
	}
L417:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = int32(0)
	F__ZN5mtr_t6commitEv(m, v1198)
	mBase = m.M
	v1417 = m.ExcPending
	if v1417 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L418
	}
L418:
	;
	goto L412
L419:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 16, 4))) = v1418
	goto L421
L420:
	;
	goto L421
L421:
	;
	v1421 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	v1422 = F__ZNK11purge_sys_t12is_purgeableEy(m, v1421)
	mBase = m.M
	v1423 = m.ExcPending
	if v1423 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L422
	}
L422:
	;
	if v1422 == int32(0) {
		goto L405
	} else {
		goto L423
	}
L423:
	;
	v1426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v1427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v1428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1427)), 24, 4)))
	v1432 = int32(base.Ui32(v1428)>>(uint(int32(14))%32)) & int32(4095)
	if v1432 == int32(0) {
		goto L424
	} else {
		goto L425
	}
L424:
	;
	v1435 = int32(36)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 768, 2))) = uint16(v1435)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = int32(0)
	v1441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1427)), 32, 4)))
	v1444 = int32(1023)
	v1446 = int32(1)
	v1447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1427)), 28, 4)))
	v1451 = int32(base.Ui32(v1447)>>(uint(int32(10))%32)) & v1444
	if base.Ui32(v1451) <= base.Ui32(v1446) {
		goto L427
	} else {
		goto L428
	}
L425:
	;
	v1467 = v1432
	goto L426
L426:
	;
	v1469 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	v1470 = v1467 + v1426
	v1471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470)), 0, 2))))
	v1472 = int32(8)
	v1484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470+int32(2))), 0, 4)))
	if v1469 != base.I64_extend_i32_u(v1471<<(uint(v1472)%32)|int32(base.Ui32(v1471)>>(uint(v1472)%32)))&int64(65535)<<(uint(int64(32))%64)|base.I64_extend_i32_u(int32(base.Ui32((v1484^base.I32_rotr(v1484, int32(16)))&int32(-16711936))>>(uint(v1472)%32))^base.I32_rotr(v1484, v1472)) {
		goto L405
	} else {
		goto L431
	}
L427:
	;
	v1454 = v1446
	goto L429
L428:
	;
	v1454 = v1451
	goto L429
L429:
	;
	v1459 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v1426, v1427, v19+int32(768), int32(base.Ui32(v1441)>>(uint(int32(20))%32))&v1444, v1454+int32(1), v19+int32(24))
	mBase = m.M
	v1460 = m.ExcPending
	if v1460 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L430
	}
L430:
	;
	v1464 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1459+v1454<<(uint(int32(1))%32))), 4, 2))))
	v1467 = v1464 & int32(16383)
	goto L426
L431:
	;
	v1499 = F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t(m, v1363, int32(0), v1198)
	mBase = m.M
	v1500 = m.ExcPending
	if v1500 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L432
	}
L432:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v1499
	if v1499 != int32(1000) {
		goto L405
	} else {
		goto L433
	}
L433:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = int32(0)
	F__ZN5mtr_t6commitEv(m, v1198)
	mBase = m.M
	v1509 = m.ExcPending
	if v1509 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L434
	}
L434:
	;
	goto L412
L435:
	;
	v1544 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, v1363, int32(42), v1198)
	mBase = m.M
	v1545 = m.ExcPending
	if v1545 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L436
	}
L436:
	;
	if v1544 != 0 {
		goto L405
	} else {
		goto L437
	}
L437:
	;
	v1546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 16, 4)))
	v1547 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1546)), 37, 1))))
	if v1547&int32(64) != 0 {
		goto L439
	} else {
		goto L440
	}
L438:
	;
	v1653 = int32(0)
	v1656 = F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m, v19+int32(16), v1653, v1363, v1653, v1653, v1198)
	mBase = m.M
	v1657 = m.ExcPending
	if v1657 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L455
	}
L439:
	;
	v1550 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))))
	v1552 = v1550 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))) = uint8(v1552)
	goto L438
L440:
	;
	goto L441
L441:
	;
	v1554 = m.G0
	v1556 = v1554 - int32(96)
	m.G0 = v1556
	v1558 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	v1559 = F__ZNK11purge_sys_t12is_purgeableEy(m, v1558)
	mBase = m.M
	v1560 = m.ExcPending
	if v1560 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L442
	}
L442:
	;
	if v1559 != 0 {
		goto L443
	} else {
		goto L444
	}
L443:
	;
	v1561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v1562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v1563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1562)), 24, 4)))
	v1567 = int32(base.Ui32(v1563)>>(uint(int32(14))%32)) & int32(4095)
	if v1567 == int32(0) {
		goto L446
	} else {
		goto L447
	}
L444:
	;
	v1634 = int32(0)
	goto L445
L445:
	;
	m.G0 = v1556 + int32(96)
	if v1634 == int32(0) {
		goto L405
	} else {
		goto L453
	}
L446:
	;
	v1570 = int32(36)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1556)), 16, 2))) = uint16(v1570)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1556)), 12, 4))) = int32(0)
	v1576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1562)), 32, 4)))
	v1579 = int32(1023)
	v1581 = int32(1)
	v1582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1562)), 28, 4)))
	v1586 = int32(base.Ui32(v1582)>>(uint(int32(10))%32)) & v1579
	if base.Ui32(v1586) <= base.Ui32(v1581) {
		goto L449
	} else {
		goto L450
	}
L447:
	;
	v1602 = v1567
	goto L448
L448:
	;
	v1603 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	v1604 = v1602 + v1561
	v1605 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1604)), 0, 2))))
	v1606 = int32(8)
	v1618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1604+int32(2))), 0, 4)))
	v1634 = base.B2i32(v1603 == base.I64_extend_i32_u(v1605<<(uint(v1606)%32)|int32(base.Ui32(v1605)>>(uint(v1606)%32)))&int64(65535)<<(uint(int64(32))%64)|base.I64_extend_i32_u(int32(base.Ui32((v1618^base.I32_rotr(v1618, int32(16)))&int32(-16711936))>>(uint(v1606)%32))^base.I32_rotr(v1618, v1606)))
	goto L445
L449:
	;
	v1589 = v1581
	goto L451
L450:
	;
	v1589 = v1586
	goto L451
L451:
	;
	v1594 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v1561, v1562, v1556+int32(16), int32(base.Ui32(v1576)>>(uint(int32(20))%32))&v1579, v1589+int32(1), v1556+int32(12))
	mBase = m.M
	v1595 = m.ExcPending
	if v1595 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L452
	}
L452:
	;
	v1599 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1594+v1589<<(uint(int32(1))%32))), 4, 2))))
	v1602 = v1599 & int32(16383)
	goto L448
L453:
	;
	v1640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 16, 4)))
	v1641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1640)), 28, 4)))
	v1642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1641)), 32, 4)))
	if v1642 == int32(0) {
		goto L438
	} else {
		goto L454
	}
L454:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 16, 4))) = v1641
	goto L438
L455:
	;
	goto L405
L456:
	;
	v1662 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	if v1662 == int64(0) {
		goto L403
	} else {
		goto L457
	}
L457:
	;
	v1665 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 688, 4))) = v1665
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 160, 4))) = v1665
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 4, 2))) = uint16(v1665)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 0, 4))) = v1665
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 16, 4))) = v1665
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 712, 4))) = v1665
	v1682 = v19 + int32(212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 176, 4))) = v1682
	v1685 = v19 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 168, 4))) = v1685
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 164, 4))) = v1685
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 172, 4))) = v1682
	v1689 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))))
	v1691 = v1689 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 6, 1))) = uint8(v1691)
	goto L458
L458:
	;
	v1694 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, v1363, int32(2), v1198)
	mBase = m.M
	v1695 = m.ExcPending
	if v1695 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L459
	}
L459:
	;
	if v1694 != 0 {
		goto L405
	} else {
		goto L460
	}
L460:
	;
	v1696 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	v1697 = F__ZNK11purge_sys_t12is_purgeableEy(m, v1696)
	mBase = m.M
	v1698 = m.ExcPending
	if v1698 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L461
	}
L461:
	;
	if v1697 == int32(0) {
		goto L405
	} else {
		goto L462
	}
L462:
	;
	v1701 = int32(1)
	v1702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 28, 4)))
	v1706 = int32(base.Ui32(v1702)>>(uint(int32(10))%32)) & int32(1023)
	if base.Ui32(v1706) <= base.Ui32(v1701) {
		goto L463
	} else {
		goto L464
	}
L463:
	;
	v1709 = v1701
	goto L465
L464:
	;
	v1709 = v1706
	goto L465
L465:
	;
	v1710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v1711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 24, 4)))
	v1715 = int32(base.Ui32(v1711)>>(uint(int32(14))%32)) & int32(4095)
	if v1715 != 0 {
		v1894 = v1715
		goto L466
	} else {
		goto L467
	}
L466:
	;
	v1907 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	v1908 = v1894 + v1710
	v1909 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908)), 0, 2))))
	v1910 = int32(8)
	v1922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908+int32(2))), 0, 4)))
	if v1907 != base.I64_extend_i32_u(v1909<<(uint(v1910)%32)|int32(base.Ui32(v1909)>>(uint(v1910)%32)))&int64(65535)<<(uint(int64(32))%64)|base.I64_extend_i32_u(int32(base.Ui32((v1922^base.I32_rotr(v1922, int32(16)))&int32(-16711936))>>(uint(v1910)%32))^base.I32_rotr(v1922, v1910)) {
		goto L405
	} else {
		goto L483
	}
L467:
	;
	v1716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 16, 4)))
	v1717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1716)), 36, 4)))
	v1723 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710+v1717&int32(1)-int32(6))), 0, 1))))
	if v1723&int32(16) != 0 {
		goto L468
	} else {
		goto L469
	}
L468:
	;
	v1726 = int32(2)
	v1727 = v1706 + v1726
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 40, 4)))
	if base.Ui32(v1706) < base.Ui32(v1726) {
		goto L472
	} else {
		goto L473
	}
L469:
	;
	goto L470
L470:
	;
	v1869 = int32(36)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 768, 2))) = uint16(v1869)
	v1873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 32, 4)))
	v1882 = F__Z20rec_get_offsets_funcPKhPK12dict_index_tPtmmPP16mem_block_info_t(m, v1710, v1223, v19+int32(768), int32(base.Ui32(v1873)>>(uint(int32(20))%32))&int32(1023), v1709+int32(2), v19+int32(44))
	mBase = m.M
	v1883 = m.ExcPending
	if v1883 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L482
	}
L471:
	;
	v1838 = v1817
	v1839 = v1817*int32(12) + v1728 - int32(4)
	v1840 = v1819
	goto L479
L472:
	;
	v1817 = v1727
	v1819 = int32(0)
	goto L471
L473:
	;
	goto L474
L474:
	;
	v1740 = v1727 & int32(2044)
	v1743 = v1706*int32(12) + v1728 + int32(20)
	v1744 = v1740
	v1752, v1752__h = 0x0, 0x0
	goto L475
L475:
	;
	v1757 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1743)), 0, 2))))
	v1758 = int32(2)
	v1760 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1743+v1758)), 0, 1))))
	v1761 = int32(16)
	v1765 = int32(12)
	v1766 = v1743 - v1765
	v1767 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1766)), 0, 2))))
	v1770 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1766+v1758)), 0, 1))))
	v1777 = v1743 - int32(24)
	v1778 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1777)), 0, 2))))
	v1781 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1777+v1758)), 0, 1))))
	v1788 = v1743 - int32(36)
	v1789 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1788)), 0, 2))))
	v1792 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1788+v1758)), 0, 1))))
	__sv4, __sv4__h = base.Simd_p_i32x4_splat(v1757 | v1760<<(uint(v1761)%32))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, int32(1), v1767|v1770<<(uint(v1761)%32))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v1758, v1778|v1781<<(uint(v1761)%32))
	__sv1, __sv1__h = base.Simd_p_i32x4_replace_lane(__sv2, __sv2__h, int32(3), v1789|v1792<<(uint(v1761)%32))
	v1802, v1802__h = base.Simd_p_fx327(m, v1752, v1752__h, __sv1, __sv1__h, 0x3ff000003ff, 0x3ff000003ff)
	v1806 = v1744 - int32(4)
	if v1806 != 0 {
		v1743 = v1743 - int32(48)
		v1744 = v1806
		v1752, v1752__h = v1802, v1802__h
		goto L475
	} else {
		goto L477
	}
L476:
	;
	v1809, v1809__h = base.Simd_p_fx96(m, v1802, v1802__h)
	__sv5, __sv5__h = base.Simd_p_fx97(m, v1809, v1809__h)
	v1814 = base.Simd_p_i32x4_extract_lane(__sv5, __sv5__h, int32(0))
	if v1727 == v1740 {
		v1894 = v1814
		goto L466
	} else {
		goto L478
	}
L477:
	;
	goto L476
L478:
	;
	v1817 = v1727 & int32(3)
	v1819 = v1814
	goto L471
L479:
	;
	v1853 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1839)), 0, 2))))
	v1856 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1839+int32(2))), 0, 1))))
	v1860 = int32(12)
	v1864 = v1840 + int32(base.Ui32(v1853|v1856<<(uint(int32(16))%32))>>(uint(v1860)%32))&int32(1023)
	v1868 = v1838 - int32(1)
	if v1868 != 0 {
		v1838 = v1868
		v1839 = v1839 - v1860
		v1840 = v1864
		goto L479
	} else {
		goto L481
	}
L480:
	;
	v1894 = v1864
	goto L466
L481:
	;
	goto L480
L482:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))) = v1882
	v1888 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1882+v1709<<(uint(int32(1))%32))), 4, 2))))
	v1894 = v1888 & int32(16383)
	goto L466
L483:
	;
	v1936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1223)), 16, 4)))
	v1937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1936)), 28, 4)))
	v1938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1937)), 32, 4)))
	if v1938 != 0 {
		goto L484
	} else {
		goto L485
	}
L484:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 16, 4))) = v1937
	goto L486
L485:
	;
	goto L486
L486:
	;
	v1940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v1941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1940)), 172, 4)))
	if v1941 != 0 {
		goto L487
	} else {
		goto L488
	}
L487:
	;
	v1942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4)))
	F__Z34page_zip_write_trx_id_and_roll_ptrP11buf_block_tPhPKtmyyP5mtr_t(m, v1940, v1710, v1942, v1709, int64(0), int64(36028797018963968), v1198)
	mBase = m.M
	v1946 = m.ExcPending
	if v1946 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L490
	}
L488:
	;
	goto L489
L489:
	;
	v1947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1940)), 168, 4)))
	v1948 = v1908 - v1947
	F__ZN5mtr_t6memsetEPK11buf_block_tmmh(m, v1198, v1940, v1948, int32(6), int32(0))
	mBase = m.M
	v1952 = m.ExcPending
	if v1952 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L491
	}
L490:
	;
	goto L405
L491:
	;
	v1953 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1940)), 168, 4)))
	F__ZN5mtr_t5writeILj1ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, v1198, v1940, v1953+v1948+int32(6), int32(128))
	mBase = m.M
	v1959 = m.ExcPending
	if v1959 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L492
	}
L492:
	;
	F__ZN5mtr_t6memsetEPK11buf_block_tmmh(m, v1198, v1940, v1948+int32(7), int32(6), int32(0))
	mBase = m.M
	v1965 = m.ExcPending
	if v1965 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L493
	}
L493:
	;
	goto L405
L494:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = int32(1)
	goto L403
L495:
	;
	v2045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
	v2046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2045)), 8, 4)))
	if v2046 != 0 {
		goto L502
	} else {
		goto L503
	}
L496:
	;
	v2007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2004)), 8, 4)))
	if v2007 == int32(0) {
		goto L495
	} else {
		goto L497
	}
L497:
	;
	v2012 = v2007
	goto L498
L498:
	;
	v2026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2012)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v2004, v2012)
	mBase = m.M
	v2028 = m.ExcPending
	if v2028 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L500
	}
L499:
	;
	goto L495
L500:
	;
	if v2026 != 0 {
		v2012 = v2026
		goto L498
	} else {
		goto L501
	}
L501:
	;
	goto L499
L502:
	;
	v2049 = v2046
	goto L505
L503:
	;
	goto L504
L504:
	;
	v2082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	F__ZN5mtr_tD2Ev(m, v1198)
	mBase = m.M
	v2084 = m.ExcPending
	if v2084 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L509
	}
L505:
	;
	v2063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2049)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v2045, v2049)
	mBase = m.M
	v2065 = m.ExcPending
	if v2065 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L507
	}
L506:
	;
	goto L504
L507:
	;
	if v2063 != 0 {
		v2049 = v2063
		goto L505
	} else {
		goto L508
	}
L508:
	;
	goto L506
L509:
	;
	if v2082 != 0 {
		v2147 = v2082
		goto L135
	} else {
		goto L510
	}
L510:
	;
	v2085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v2086 = int32(0)
	v2087 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v2089 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v2087, int32(216), 4)))))
	if v2089&int32(1) == v2086 {
		v2147 = v2086
		goto L135
	} else {
		goto L511
	}
L511:
	;
	v2094 = int32(1)
	v2097 = v2085 & v2094
	v2098 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 1))))
	switch v2098 - int32(13) {
	case 0:
		goto L513
	case 1:
		goto L514
	default:
		v2129 = v2085 ^ v2094
		goto L512
	}
L512:
	;
	v2131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v22&int32(1) != 0 {
		goto L521
	} else {
		goto L522
	}
L513:
	;
	v2115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v2116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2115)), 232, 8)))
	if v2116 != int64(0) {
		goto L518
	} else {
		goto L519
	}
L514:
	;
	v2101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v2102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2101)), 232, 8)))
	v2104 = v2102 + int64(1)
	if v2104 != int64(0) {
		goto L515
	} else {
		goto L516
	}
L515:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2101)), 232, 8))) = v2104
	goto L517
L516:
	;
	goto L517
L517:
	;
	v2108 = int32(0)
	v2111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744925, 0, 1))))
	v2129 = base.B2i32(v2097 == v2108) | base.B2i32(v2111 == v2108)
	goto L512
L518:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2115)), 232, 8))) = v2116 - int64(1)
	goto L520
L519:
	;
	goto L520
L520:
	;
	v2122 = int32(0)
	v2125 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744925, 0, 1))))
	v2129 = base.B2i32(v2097 == v2122) | base.B2i32(v2125 == v2122)
	goto L512
L521:
	;
	v2141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2131)), 240, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2131)), 240, 8))) = v2141 + int64(1)
	v2147 = v2086
	goto L135
L522:
	;
	if v2129&int32(1) == int32(0) {
		goto L521
	} else {
		goto L523
	}
L523:
	;
	v2138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	F__Z27dict_stats_update_if_neededP12dict_table_tR5trx_t(m, v2131, v2138)
	mBase = m.M
	v2140 = m.ExcPending
	if v2140 != 0 {
		v2184 = v1198
		goto L131
	} else {
		goto L524
	}
L524:
	;
	v2147 = v2086
	goto L135
L525:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8409192), int32(8705700), int32(1202))
	mBase = m.M
	v2171 = m.ExcPending
	if v2171 != 0 {
		goto L527
	} else {
		goto L528
	}
L526:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L527:
	;
	v2184 = v664
	goto L131
L528:
	;
	goto L526
L529:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8409192), int32(8705700), int32(1094))
	mBase = m.M
	v2176 = m.ExcPending
	if v2176 != 0 {
		goto L531
	} else {
		goto L532
	}
L530:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L531:
	;
	v2184 = v803
	goto L131
L532:
	;
	goto L530
L533:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L534:
	;
	{
		m.ExcTag = uint32(v2195)
		m.ExcVals[0] = uint64(v2196)
		m.ExcPending = 1
	}
	goto L8
}
