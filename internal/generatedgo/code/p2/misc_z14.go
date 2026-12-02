package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z14btr_page_allocP12dict_index_tjhmP5mtr_tS2_P7dberr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v49 int32
	_ = v49
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	if v12 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 168, 4)))
	if l3 != 0 {
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v13 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v15 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4)))
	v27 = v19
	v29 = v12
	goto L5
L3:
	;
	goto L4
L4:
	;
	v62 = F__Z18btr_root_block_getP12dict_index_t14rw_lock_type_tP5mtr_tP7dberr_t(m, l0, int32(4), l4, l6)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(4))), 0, 4)))
	if base.Ui32(int32(20)) < base.Ui32(v33) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v49 = v29 - int32(1)
	if v49 != 0 {
		v27 = v27 + int32(8)
		v29 = v49
		goto L5
	} else {
		goto L11
	}
L8:
	;
	if int32(1)<<(uint(v33)%32)&int32(1310740) == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8)))
	if v43 == v13|v15<<(uint(int64(32))%64) {
		v76 = v42
		goto L1
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	goto L6
L12:
	;
	return int32(0)
L13:
	;
	if v62 != 0 {
		v76 = v62
		goto L1
	} else {
		goto L14
	}
L14:
	;
	return int32(0)
L15:
	;
	v82 = int32(84)
	goto L17
L16:
	;
	v82 = int32(74)
	goto L17
L17:
	;
	v85 = F__Z28fseg_alloc_free_page_generalPhjhbP5mtr_tS1_P7dberr_t(m, v79+v82, l1, l2, int32(1), l4, l5, l6)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L12
	} else {
		goto L18
	}
L18:
	;
	return v85
}
func F__Z14end_send_groupP4JOINP13st_join_tableb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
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
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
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
	var v148 int64
	_ = v148
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int64
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int64
	_ = v225
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int64
	_ = v233
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v272 int64
	_ = v272
	var v274 int64
	_ = v274
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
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
	var v293 int64
	_ = v293
	var v294 int32
	_ = v294
	var v295 int64
	_ = v295
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int64
	_ = v308
	var v310 int64
	_ = v310
	var v321 int32
	_ = v321
	var v334 int64
	_ = v334
	var v336 int64
	_ = v336
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v379 int64
	_ = v379
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v390 int64
	_ = v390
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v421 int64
	_ = v421
	var v431 int32
	_ = v431
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int64
	_ = v446
	var v447 int32
	_ = v447
	var v448 int64
	_ = v448
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v465 int32
	_ = v465
	var v472 int64
	_ = v472
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v505 int32
	_ = v505
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v650 int64
	_ = v650
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v673 int32
	_ = v673
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v718 int64
	_ = v718
	var v726 int32
	_ = v726
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v20 = l1 - int32(72)
	goto L3
L2:
	;
	v20 = l0 + int32(328)
	goto L3
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 856, 4)))
	if v22 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v48 = int32(-1)
	if l2 != 0 {
		v91 = v48
		goto L16
	} else {
		goto L17
	}
L5:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 864, 4)))
	if v22 == v25 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 868, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 860, 4)))
	if v27 == v28 {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 856, 8)))
	v32 = int64(base.Ui64(v30) >> (uint(int64(32)) % 64))
	if v32 == int64(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L8
L10:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 864, 8))) = v30
	goto L4
L11:
	;
	v37 = base.I32_wrap_i64(v32) << (uint(int32(2)) % 32)
	if v37 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4)))
	base.MemoryCopy(m, v40, base.I32_wrap_i64(v30), v37)
	goto L10
L13:
	;
	m.G0 = v14 + int32(16)
	return v726
L14:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 4)))
	if v673 == int32(0) {
		goto L178
	} else {
		goto L179
	}
L15:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 0, 4)))
	if v612 == int32(0) {
		goto L167
	} else {
		goto L168
	}
L16:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 1))))
	if v96 != 0 {
		goto L30
	} else {
		goto L31
	}
L17:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 79, 1))))
	if v49&int32(1) == int32(0) {
		v91 = v48
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	if v55 == int32(0) {
		goto L15
	} else {
		goto L19
	}
L19:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v62 = v55
	v64 = v58 - int32(1)
	v65 = v54
	v67 = v48
	goto L20
L20:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32) int32)(m, v62)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	if v78 < int32(0) {
		goto L15
	} else {
		goto L28
	}
L22:
	;
	return int32(0)
L23:
	;
	if v74 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v78 = v64
	goto L26
L25:
	;
	v78 = v67
	goto L26
L26:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	if v82 != 0 {
		v62 = v82
		v64 = v64 - int32(1)
		v65 = v81
		v67 = v78
		goto L20
	} else {
		goto L27
	}
L27:
	;
	goto L21
L28:
	;
	v91 = v78
	goto L16
L29:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v512 <= v91 {
		goto L15
	} else {
		goto L145
	}
L30:
	;
	if l2 != 0 {
		goto L137
	} else {
		goto L138
	}
L31:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 79, 1))))
	if v98 != 0 {
		v115 = int32(0)
		goto L32
	} else {
		goto L33
	}
L32:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = int64(0)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v118 != 0 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	v100 = int32(0)
	v102 = l2 & base.B2i32(v99 != v100)
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 598, 1))))
	v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))))
	if (v103|(v104|(l2^int32(-1))))&int32(1) == v100 {
		v115 = v102
		goto L32
	} else {
		goto L34
	}
L34:
	;
	if v102 == int32(0) {
		goto L30
	} else {
		goto L35
	}
L35:
	;
	v115 = v102
	goto L32
L36:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 12, 4)))
	m.T0[v120].(func(*base.Module, int32))(m, v118)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L22
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v123 <= v91 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L38
L40:
	;
	v505 = int32(0)
	goto L29
L41:
	;
	goto L42
L42:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v126 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v442 = int32(0)
	v444 = base.B2i32(v442 < v431)
	if v442 < v431 {
		goto L122
	} else {
		goto L123
	}
L44:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	if v127 != 0 {
		goto L48
	} else {
		goto L49
	}
L45:
	;
	goto L46
L46:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 79, 1))))
	if v167 != 0 {
		goto L59
	} else {
		goto L60
	}
L47:
	;
	if l2 == int32(0) {
		v431 = v152
		goto L43
	} else {
		goto L57
	}
L48:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 172, 4)))
	v131 = m.T0[v130].(func(*base.Module, int32) int32)(m, v127)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L22
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 83, 1))))
	if v137 == int32(1) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	if v131 == int32(0) {
		v152 = int32(-1)
		goto L47
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 16, 4)))
	v143 = m.T0[v142].(func(*base.Module, int32, int32) int32)(m, v140, v21)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L22
	} else {
		goto L56
	}
L54:
	;
	v147 = int32(0)
	goto L55
L55:
	;
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = v148 + int64(1)
	v152 = v147
	goto L47
L56:
	;
	v147 = base.B2i32(v143 != int32(0))
	goto L55
L57:
	;
	v155 = int32(0)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 28, 4)))
	v161 = m.T0[v160].(func(*base.Module, int32) int32)(m, v158)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L22
	} else {
		goto L58
	}
L58:
	;
	v726 = v155 - (base.B2i32(v155 < v152) | base.B2i32(v161 != int32(0)))
	goto L13
L59:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	if v205 != 0 {
		goto L67
	} else {
		goto L68
	}
L60:
	;
	v168 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 573, 1))) = uint8(v168)
	F__ZN4JOIN5clearEPy(m, l0, v14+int32(8))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L22
	} else {
		goto L61
	}
L61:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v176 = v174
	goto L62
L62:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4)))
	if v186 == int32(0) {
		goto L59
	} else {
		goto L64
	}
L64:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 380, 4)))
	m.T0[v190].(func(*base.Module, int32))(m, v186)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L22
	} else {
		goto L65
	}
L65:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v176 = v193
	goto L62
L66:
	;
	if int32(0) < v237 {
		v364 = v237
		goto L76
	} else {
		goto L77
	}
L67:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 172, 4)))
	v209 = m.T0[v208].(func(*base.Module, int32) int32)(m, v205)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L22
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 83, 1))))
	if v215 != int32(1) {
		v230 = int32(0)
		goto L72
	} else {
		goto L73
	}
L70:
	;
	if v209 == int32(0) {
		v237 = int32(-1)
		goto L66
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	v231 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 1))) = uint8(v231)
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = v233 + int64(1)
	v237 = v230
	goto L66
L73:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4)))
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	v221 = F__ZN18select_result_sink20send_data_with_checkER4ListI4ItemEP18st_select_lex_unity(m, v218, v21, v219, v220)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L22
	} else {
		goto L74
	}
L74:
	;
	if int32(0) <= v221 {
		v230 = v221
		goto L72
	} else {
		goto L75
	}
L75:
	;
	v225 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8))) = v225 + int64(1)
	v230 = int32(0)
	goto L72
L76:
	;
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 573, 1))))
	if v374 != int32(1) {
		v431 = v364
		goto L43
	} else {
		goto L107
	}
L77:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 576, 4)))
	if (base.B2i32(v240 == int32(0))|v115)&int32(1) != 0 {
		v364 = v237
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v246 = int32(1)
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v249 = v91 + v246
	if base.Ui32(v249) < base.Ui32(v247) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	if v361 != 0 {
		goto L104
	} else {
		goto L105
	}
L80:
	;
	v255 = int32(12)
	v262 = v247<<(uint(int32(3))%32) - int32(8)
	v263 = v247*v255 - v255
	v266 = v247
	goto L83
L81:
	;
	goto L82
L82:
	;
	v334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 864, 8)))
	v336 = int64(base.Ui64(v334) >> (uint(int64(32)) % 64))
	if v336 == int64(0) {
		goto L101
	} else {
		goto L102
	}
L83:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 588, 4)))
	v272 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v262)), 0, 8)))
	v274 = int64(base.Ui64(v272) >> (uint(int64(32)) % 64))
	if v274 == int64(0) {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	goto L82
L85:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	if v286 != 0 {
		goto L89
	} else {
		goto L90
	}
L86:
	;
	v279 = base.I32_wrap_i64(v274) << (uint(int32(2)) % 32)
	if v279 == int32(0) {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4)))
	base.MemoryCopy(m, v282, base.I32_wrap_i64(v272), v279)
	goto L85
L88:
	;
	v321 = v266 - int32(1)
	if base.Ui32(v249) < base.Ui32(v321) {
		v262 = v262 - int32(8)
		v263 = v263 - int32(12)
		v266 = v321
		goto L83
	} else {
		goto L100
	}
L89:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 172, 4)))
	v289 = m.T0[v288].(func(*base.Module, int32) int32)(m, v286)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L22
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	v293 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4)))
	v295 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 1384, 8)))
	if base.Ui64(v295) <= base.Ui64(v293) {
		v310 = v293
		goto L94
	} else {
		goto L95
	}
L92:
	;
	if v289 == int32(0) {
		goto L88
	} else {
		goto L93
	}
L93:
	;
	goto L91
L94:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = v310 + int64(1)
	goto L88
L95:
	;
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 83, 1))))
	if v297 != int32(1) {
		v310 = v293
		goto L94
	} else {
		goto L96
	}
L96:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 436, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 4)))
	v304 = F__ZN18select_result_sink20send_data_with_checkER4ListI4ItemEP18st_select_lex_unity(m, v301, v302+v263, v294, v293)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L22
	} else {
		goto L97
	}
L97:
	;
	if int32(0) < v304 {
		v361 = int32(1)
		goto L79
	} else {
		goto L98
	}
L98:
	;
	if v304 != 0 {
		goto L88
	} else {
		goto L99
	}
L99:
	;
	v308 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	v310 = v308
	goto L94
L100:
	;
	goto L84
L101:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 864, 8))) = v334
	v361 = int32(0)
	goto L79
L102:
	;
	v341 = base.I32_wrap_i64(v336) << (uint(int32(2)) % 32)
	if v341 == int32(0) {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 824, 4)))
	base.MemoryCopy(m, v344, base.I32_wrap_i64(v334), v341)
	goto L101
L104:
	;
	v362 = v246
	goto L106
L105:
	;
	v362 = v237
	goto L106
L106:
	;
	v364 = v362
	goto L76
L107:
	;
	v377 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 573, 1))) = uint8(v377)
	v379 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8)))
	if v379 == int64(0) {
		v431 = v364
		goto L43
	} else {
		goto L108
	}
L108:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v386 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v431 = v364
	goto L43
L110:
	;
	v389 = v386
	v390 = int64(0)
	v391 = int32(0)
	goto L113
L111:
	;
	goto L112
L112:
	;
	goto L109
L113:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v379)>>(uint(v390)%64))&int64(1)) != 0 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	goto L112
L115:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397+v391)), 0, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 576, 4)))
	if v401 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	v416 = v389
	goto L117
L117:
	;
	v421 = v390 + int64(1)
	if base.Ui64(v421) < base.Ui64(base.I64_extend_i32_u(v416)) {
		v389 = v416
		v390 = v421
		v391 = v391 + int32(4)
		goto L113
	} else {
		goto L121
	}
L118:
	;
	v409 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 506, 1))) = uint8(v409)
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 472, 4))) = v411 & int32(-33)
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v416 = v415
	goto L117
L119:
	;
	if v401 == int32(0) {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 188, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 40, 4)))
	base.MemoryCopy(m, v406, v407, v401)
	goto L118
L121:
	;
	goto L114
L122:
	;
	v445 = int32(-1)
	goto L124
L123:
	;
	v445 = v442
	goto L124
L124:
	;
	if l2 != 0 {
		v726 = v445
		goto L13
	} else {
		goto L125
	}
L125:
	;
	if v442 < v431 {
		v726 = v445
		goto L13
	} else {
		goto L126
	}
L126:
	;
	v446 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4)))
	v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 1384, 8)))
	if base.Ui64(v446) < base.Ui64(v448) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v472 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	if base.Ui64(v472) <= base.Ui64(v446) {
		goto L134
	} else {
		goto L135
	}
L128:
	;
	v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 83, 1))))
	if v450 != int32(1) {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 1400, 1))))
	if v453 != int32(1) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 1))))
	if v460&int32(32) == int32(0) {
		v726 = int32(3)
		goto L13
	} else {
		goto L133
	}
L131:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v91 < v456 {
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v505 = int32(0)
	goto L29
L133:
	;
	v465 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 83, 1))) = uint8(v465)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 1384, 8))) = int64(-1)
	v505 = v465
	goto L29
L134:
	;
	v474 = int32(4)
	goto L136
L135:
	;
	v474 = int32(0)
	goto L136
L136:
	;
	v505 = v474
	goto L29
L137:
	;
	v726 = int32(0)
	goto L13
L138:
	;
	goto L139
L139:
	;
	v477 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 79, 1))) = uint8(v477)
	v479 = int32(0)
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 4, 4)))
	if v481 == v479 {
		v505 = v479
		goto L29
	} else {
		goto L140
	}
L140:
	;
	v485 = v481
	v487 = v480
	goto L141
L141:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 0, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4)))
	v497 = m.T0[v496].(func(*base.Module, int32) int32)(m, v485)
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L22
	} else {
		goto L143
	}
L142:
	;
	v505 = v479
	goto L29
L143:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 4, 4)))
	if v500 != 0 {
		v485 = v500
		v487 = v499
		goto L141
	} else {
		goto L144
	}
L144:
	;
	goto L142
L145:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 456, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 460, 4)))
	if v514 != v515 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v518 = v514
	goto L149
L147:
	;
	goto L148
L148:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
	v549 = v547
	goto L153
L149:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518+int32(68))), 0, 4)))
	m.T0[v530].(func(*base.Module, int32))(m, v518)
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		goto L22
	} else {
		goto L151
	}
L150:
	;
	goto L148
L151:
	;
	v534 = v518 + int32(76)
	if v534 != v515 {
		v518 = v534
		goto L149
	} else {
		goto L152
	}
L152:
	;
	goto L150
L153:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 4, 4)))
	if v559 != 0 {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4)))
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566+v91<<(uint(int32(2))%32)+int32(4))), 0, 4)))
	if v565 == v572 {
		v663 = v565
		goto L14
	} else {
		goto L159
	}
L155:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 856, 4)))
	m.T0[v561].(func(*base.Module, int32))(m, v559)
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L22
	} else {
		goto L158
	}
L156:
	;
	goto L157
L157:
	;
	goto L154
L158:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 4)))
	v549 = v564
	goto L153
L159:
	;
	v575 = v565
	goto L160
L160:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 0, 4)))
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 116, 4)))
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 4)))
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v587)), 16, 4)))
	m.T0[v588].(func(*base.Module, int32))(m, v586)
	mBase = m.M
	v590 = m.ExcPending
	if v590 != 0 {
		goto L22
	} else {
		goto L163
	}
L161:
	;
	v726 = int32(-1)
	goto L13
L162:
	;
	goto L161
L163:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 116, 4)))
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 20, 4)))
	v594 = m.T0[v593].(func(*base.Module, int32) int32)(m, v591)
	mBase = m.M
	v595 = m.ExcPending
	if v595 != 0 {
		goto L22
	} else {
		goto L164
	}
L164:
	;
	if v594 != 0 {
		goto L162
	} else {
		goto L165
	}
L165:
	;
	v597 = v575 + int32(4)
	if v572 != v597 {
		v575 = v597
		goto L160
	} else {
		goto L166
	}
L166:
	;
	v663 = v597
	goto L14
L167:
	;
	v650 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v650 + int64(1)
	v654 = int32(0)
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v655 == v654 {
		v726 = v654
		goto L13
	} else {
		goto L176
	}
L168:
	;
	v618 = v612
	v620 = v611 + int32(4)
	goto L169
L169:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 116, 4)))
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 4)))
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 20, 4)))
	v631 = m.T0[v630].(func(*base.Module, int32) int32)(m, v628)
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L22
	} else {
		goto L171
	}
L170:
	;
	v726 = int32(-1)
	goto L13
L171:
	;
	if v631 == int32(0) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 0, 4)))
	if v635 != 0 {
		v618 = v635
		v620 = v620 + int32(4)
		goto L169
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	goto L170
L175:
	;
	goto L167
L176:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 4)))
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 8, 4)))
	m.T0[v659].(func(*base.Module, int32))(m, v655)
	mBase = m.M
	v661 = m.ExcPending
	if v661 != 0 {
		goto L22
	} else {
		goto L177
	}
L177:
	;
	v726 = v654
	goto L13
L178:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v711 != 0 {
		goto L187
	} else {
		goto L188
	}
L179:
	;
	v679 = v663 + int32(4)
	v681 = v673
	goto L180
L180:
	;
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 116, 4)))
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 4)))
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 20, 4)))
	v692 = m.T0[v691].(func(*base.Module, int32) int32)(m, v689)
	mBase = m.M
	v693 = m.ExcPending
	if v693 != 0 {
		goto L22
	} else {
		goto L182
	}
L181:
	;
	v726 = int32(-1)
	goto L13
L182:
	;
	if v692 == int32(0) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 4)))
	if v696 != 0 {
		v679 = v679 + int32(4)
		v681 = v696
		goto L180
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	goto L181
L186:
	;
	goto L178
L187:
	;
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4)))
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 8, 4)))
	m.T0[v713].(func(*base.Module, int32))(m, v711)
	mBase = m.M
	v715 = m.ExcPending
	if v715 != 0 {
		goto L22
	} else {
		goto L190
	}
L188:
	;
	goto L189
L189:
	;
	v716 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 1))) = uint8(v716)
	v718 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8))) = v718 + int64(1)
	v726 = v505
	goto L13
L190:
	;
	goto L189
}
func F__Z14fil_space_freejb(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	var v123 int64
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int64
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v180 int32
	_ = v180
	v2 = int32(0)
	v5 = m.G0
	goto L1
L1:
	;
	v7 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739436, 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
	v12 = base.I32_rem_u_s(l0, v11)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v12<<(uint(int32(2))%32))), 0, 4)))
	if v16 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	if v36 != 0 {
		goto L16
	} else {
		goto L17
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L14
	} else {
		goto L15
	}
L4:
	;
	v39 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	goto L2
L5:
	;
	v35 = int32(0)
	v36 = v2
	goto L4
L6:
	;
	goto L7
L7:
	;
	v21 = v16
	goto L9
L8:
	;
	v31 = F__ZN12fil_system_t6detachEP11fil_space_tb(m, v21, int32(0))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L13
	}
L9:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(32))), 0, 4)))
	if v26 == l0 {
		goto L8
	} else {
		goto L11
	}
L10:
	;
	v35 = int32(0)
	v36 = v2
	goto L4
L11:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 4)))
	if v28 != 0 {
		v21 = v28
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v35 = v21
	v36 = int32(1)
	goto L4
L14:
	;
	return
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	v47 = int32(0)
	v48 = base.AtomicLoad32_8u(m, int32(18737182), v47)
	if v48 == v47 {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	goto L18
L18:
	;
	return
L19:
	;
	F__ZL18fil_space_free_lowP11fil_space_t(m, v35)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L14
	} else {
		goto L72
	}
L20:
	;
	v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 8)))
	if v132 != int64(0) {
		goto L53
	} else {
		goto L54
	}
L21:
	;
	goto L24
L22:
	;
	goto L23
L23:
	;
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 8)))
	if v123 == int64(0) {
		goto L19
	} else {
		goto L52
	}
L24:
	;
	v51 = int32(27744040)
	v54 = F___pthread_rwlock_trywrlock(m, v51)
	mBase = m.M
	if v54 != int32(10) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L20
L28:
	;
	goto L27
L29:
	;
	v59 = int32(-100)
	goto L30
L30:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v61 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v74 = F___pthread_rwlock_trywrlock(m, v51)
	mBase = m.M
	if v74 != int32(10) {
		goto L28
	} else {
		goto L38
	}
L32:
	;
	goto L31
L33:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v64 != 0 {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v65 = base.AtomicFence(m)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v66 == int32(0) {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	if v69 != 0 {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	v70 = base.AtomicFence(m)
	v72 = v59 + int32(2)
	if v72 != 0 {
		v59 = v72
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
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	if v80 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L28
L41:
	;
	v114 = F___pthread_rwlock_trywrlock(m, v51)
	mBase = m.M
	if v114 == int32(10) {
		goto L39
	} else {
		goto L51
	}
L42:
	;
	goto L43
L43:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v90 = base.AtomicRmwCmpxchg32(m, v51, int32(4), v86, v86+int32(1))
	if v86 != v90 {
		goto L43
	} else {
		goto L45
	}
L44:
	;
	v93 = v80 | int32(-2147483648)
	v95 = base.AtomicRmwCmpxchg32(m, v51, int32(0), v80, v93)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 8, 4)))
	v97 = F___timedwait(m, v51, v93)
	mBase = m.M
	goto L46
L45:
	;
	goto L44
L46:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v105 = base.AtomicRmwCmpxchg32(m, v51, int32(4), v101, v101-int32(1))
	if v101 != v105 {
		goto L46
	} else {
		goto L48
	}
L47:
	;
	if v97 == int32(0) {
		goto L41
	} else {
		goto L49
	}
L48:
	;
	goto L47
L49:
	;
	if v97 != int32(27) {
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
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 8))) = int64(0)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4))) = v128
	goto L19
L53:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 4, 4))) = v135
	goto L55
L54:
	;
	goto L55
L55:
	;
	goto L56
L56:
	;
	v141 = int32(27744040)
	goto L60
L57:
	;
	goto L19
L59:
	;
	goto L57
L60:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
	v153 = int32(1)
	v157 = v152 & int32(2147483647)
	if v157 != v153 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	if v164 != 0 {
		goto L69
	} else {
		goto L70
	}
L62:
	;
	v160 = v152 - v153
	goto L64
L63:
	;
	v160 = int32(0)
	goto L64
L64:
	;
	if v157 != int32(2147483647) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v164 = v160
	goto L67
L66:
	;
	v164 = int32(0)
	goto L67
L67:
	;
	v166 = base.AtomicRmwCmpxchg32(m, v141, int32(0), v152, v164)
	if v166 != v152 {
		goto L60
	} else {
		goto L68
	}
L68:
	;
	goto L61
L69:
	;
	goto L59
L70:
	;
	v168 = int32(0)
	if base.B2i32(v151 == v168)&base.B2i32(v168 <= v152) != 0 {
		goto L69
	} else {
		goto L71
	}
L71:
	;
	F___wasilibc_futex_wake_wasix(m, v141, v157)
	mBase = m.M
	goto L69
L72:
	;
	goto L18
}
func F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int64
	_ = v125
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	v13 = m.G0
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v17 = base.I32_wrap_i64(int64(base.Ui64(v14) >> (uint(int64(32)) % 64)))
	v18 = F__ZN5mtr_t12x_lock_spaceEj(m, l2, v17)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		m.ExcPending = 0
		m.G0 = v13
		F__ZSt9terminatev(m)
		mBase = m.M
		v174 = m.ExcPending
		if v174 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v20 = base.I32_wrap_i64(v14)
		v21 = int32(0)
		v23 = F__ZL19xdes_get_descriptorPK11fil_space_tjP5mtr_tP7dberr_tPP11buf_block_t(m, v18, v20, l2, v21, v21)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			m.ExcPending = 0
			m.G0 = v13
			F__ZSt9terminatev(m)
			mBase = m.M
			v174 = m.ExcPending
			if v174 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v23 == int32(0) {
				return int32(1)
			} else {
				v29 = int32(1)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
				if base.Ui32(int32(14)) <= base.Ui32(v33) {
					v39 = int32(63)
				} else {
					v39 = int32(base.Ui32(int32(1048576))>>(uint(v33)%32)) - v29
				}
				v41 = int32(1)
				v42 = v20 & v39 << (uint(v41) % 32)
				v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(base.Ui32(v42)>>(uint(int32(3))%32)))), 24, 1))))
				if int32(base.Ui32(v46)>>(uint(v42&int32(6))%32))&v41 != 0 {
					v181 = v29
					return v181
				} else {
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 192, 4)))
					if v53&int32(16) == int32(0) {
					} else {
					}
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
					v69 = v68 + l1
					v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
					v76 = int32(8)
					if int32(base.Ui32((v70^base.I32_rotr(v70, int32(16)))&int32(-16711936))>>(uint(v76)%32))^base.I32_rotr(v70, v76) != v17 {
						v181 = v29
						return v181
					} else {
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
						v83 = int32(16)
						v88 = int32(8)
						v98 = int32(0)
						v101 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(int32(base.Ui32((v82^base.I32_rotr(v82, v83))&int32(-16711936))>>(uint(v88)%32))^base.I32_rotr(v82, v88))|v14&int64(-4294967296), int32(4), v98, v83, l2, v98)
						mBase = m.M
						v102 = m.ExcPending
						if v102 != 0 {
							m.ExcPending = 0
							m.G0 = v13
							F__ZSt9terminatev(m)
							mBase = m.M
							v174 = m.ExcPending
							if v174 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v101 == int32(0) {
								v181 = v29
								return v181
							} else {
								v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 8, 2))))
								v106 = int32(8)
								v112 = (v105<<(uint(v106)%32) | int32(base.Ui32(v105)>>(uint(v106)%32))) & int32(65535)
								v115 = base.AtomicLoad32_16u(m, v101, int32(178))
								v117 = v115 & int32(7)
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
								if v117 != 0 {
									v121 = int32(512) << (uint(v117) % 32)
								} else {
									v121 = v120
								}
								if base.Ui32(v121) <= base.Ui32(v112) {
									v181 = v29
									return v181
								} else {
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 168, 4)))
									v124 = v123 + v112
									v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8)))
									if v125 == int64(0) {
										v181 = v29
										return v181
									} else {
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 60, 4)))
										v134 = int32(8)
										v138 = int32(base.Ui32((v128^base.I32_rotr(v128, int32(16)))&int32(-16711936))>>(uint(v134)%32)) ^ base.I32_rotr(v128, v134)
										v139 = int32(97937874)
										if base.B2i32(base.Ui32(v138) < base.Ui32(v139))-base.B2i32(base.Ui32(v139) < base.Ui32(v138)) != 0 {
											v181 = v29
											return v181
										} else {
											v145 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v18, int32(92), 4)))))
											if base.Ui32(int32(1073741823)) < base.Ui32(v145) {
												v181 = v29
												return v181
											} else {
												v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 192, 1))))
												if v148&int32(16) != 0 {
													v159 = F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb(m, v18, v124, v101, l2, int32(0), l3)
													mBase = m.M
													v160 = m.ExcPending
													if v160 != 0 {
														m.ExcPending = 0
														m.G0 = v13
														F__ZSt9terminatev(m)
														mBase = m.M
														v174 = m.ExcPending
														if v174 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														v181 = base.B2i32(v159 != int32(9))
														return v181
													}
												} else {
													v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 168, 4)))
													v152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 24, 2))))
													if v152 == int32(768) {
														v159 = F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb(m, v18, v124, v101, l2, int32(0), l3)
														mBase = m.M
														v160 = m.ExcPending
														if v160 != 0 {
															m.ExcPending = 0
															m.G0 = v13
															F__ZSt9terminatev(m)
															mBase = m.M
															v174 = m.ExcPending
															if v174 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v181 = base.B2i32(v159 != int32(9))
															return v181
														}
													} else {
														F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t(m, v101, int32(3), l2)
														mBase = m.M
														v157 = m.ExcPending
														if v157 != 0 {
															m.ExcPending = 0
															m.G0 = v13
															F__ZSt9terminatev(m)
															mBase = m.M
															v174 = m.ExcPending
															if v174 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v159 = F__ZL18fseg_free_step_lowP11fil_space_tPhP11buf_block_tP5mtr_tPKhb(m, v18, v124, v101, l2, int32(0), l3)
															mBase = m.M
															v160 = m.ExcPending
															if v160 != 0 {
																m.ExcPending = 0
																m.G0 = v13
																F__ZSt9terminatev(m)
																mBase = m.M
																v174 = m.ExcPending
																if v174 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v181 = base.B2i32(v159 != int32(9))
																return v181
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
