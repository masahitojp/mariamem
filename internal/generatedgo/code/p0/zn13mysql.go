package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13MYSQL_BIN_LOG16write_gtid_eventEP3THDP17binlog_cache_databbybbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	var v71 int64
	_ = v71
	var v73 int64
	_ = v73
	var v74 int64
	_ = v74
	var v86 int32
	_ = v86
	var v90 int64
	_ = v90
	var v91 int64
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int64
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122, v122__h uint64
	_, _ = v122, v122__h
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int64
	_ = v189
	var v191 int64
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int64
	_ = v206
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216, v216__h uint64
	_, _ = v216, v216__h
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v254 int64
	_ = v254
	var v261 int64
	_ = v261
	var v270, v270__h uint64
	_, _ = v270, v270__h
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v288 int64
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v324 int64
	_ = v324
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int64
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v480 int64
	_ = v480
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v527 int32
	_ = v527
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v580 int32
	_ = v580
	var v581 int64
	_ = v581
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v585 int64
	_ = v585
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v600 int32
	_ = v600
	var v603 int64
	_ = v603
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v615 int64
	_ = v615
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v624 int32
	_ = v624
	var v626 int32
	_ = v626
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v712 int32
	_ = v712
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v730 int32
	_ = v730
	var v731 int64
	_ = v731
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v738 int64
	_ = v738
	var v739 int64
	_ = v739
	var v750 int32
	_ = v750
	var v753 int32
	_ = v753
	var v756 int32
	_ = v756
	var v762 int32
	_ = v762
	var v768 int32
	_ = v768
	var v780 int32
	_ = v780
	v24 = m.G0
	v26 = v24 - int32(560)
	m.G0 = v26
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2392, 8)))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	if v29&int64(33554432) != int64(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v29 & int64(-33554433)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2400, 4)))
	v39 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2392, 8))) = v39
	if v28 != v39 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	m.G0 = v26 + int32(560)
	return v780
L5:
	;
	base.Simd_p_fx132(m, v26, l0)
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v274 == int32(1) {
		goto L68
	} else {
		goto L69
	}
L6:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 552, 8))) = v28
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 548, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 544, 4))) = v38
	v47 = v26 + int32(544)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27405664, 0, 1))))
	v50 = int32(0)
	v53 = m.G0
	v55 = v53 - int32(32)
	m.G0 = v55
	v58 = F___pthread_mutex_lock(m, int32(27468816))
	mBase = m.M
	v61 = F_my_hash_search(m, int32(27468748), v47, int32(4))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	goto L8
L8:
	;
	v170 = m.G0
	v172 = v170 - int32(16)
	m.G0 = v172
	v175 = v26 + int32(544)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 4, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 12, 4))) = v38
	v180 = F___pthread_mutex_lock(m, int32(27468816))
	mBase = m.M
	v185 = F_my_hash_search(m, int32(27468748), v172+int32(12), int32(4))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L11
	} else {
		goto L46
	}
L9:
	;
	v155 = F___pthread_mutex_unlock(m, int32(27468816))
	mBase = m.M
	m.G0 = v55 + int32(32)
	if v147 == int32(0) {
		v261 = v28
		goto L5
	} else {
		goto L41
	}
L10:
	;
	v147 = int32(1)
	goto L9
L11:
	;
	return int32(0)
L12:
	;
	if v61 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if base.B2i32(v49 != v50) == int32(0) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v132 = F__ZN21rpl_binlog_state_base20alloc_element_nolockEPK8rpl_gtid(m, int32(27468748), v47)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L11
	} else {
		goto L38
	}
L16:
	;
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 8)))
	v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 72, 8)))
	if base.Ui64(v91) < base.Ui64(v90) {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 68, 4)))
	if v67 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 8)))
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 8)))
	if base.Ui64(v70) < base.Ui64(v71) {
		goto L16
	} else {
		goto L19
	}
L19:
	;
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8)))
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(24))), 0, 8))) = v70
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(16))), 0, 8))) = v74
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 8, 8))) = v71
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8))) = v73
	F_my_error(m, int32(1950), int32(0), v55)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L11
	} else {
		goto L20
	}
L20:
	;
	goto L10
L21:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 72, 8))) = v90
	goto L23
L22:
	;
	goto L23
L23:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 68, 4)))
	if v94 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v103 = int32(4)
	v104 = v61 + v103
	v108 = F_my_hash_search(m, v104, v26+int32(548), v103)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L11
	} else {
		goto L27
	}
L25:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 4, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	if v97 != v98 {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 8, 8))) = v100
	v147 = int32(0)
	goto L9
L27:
	;
	if v108 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 8, 8))) = v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 68, 4))) = v108
	v147 = int32(0)
	goto L9
L29:
	;
	goto L30
L30:
	;
	v114 = int32(1)
	v115 = int32(16)
	v117 = F_my_malloc(m, v115, v115)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L11
	} else {
		goto L31
	}
L31:
	;
	if v117 == int32(0) {
		v147 = v114
		goto L9
	} else {
		goto L32
	}
L32:
	;
	v121 = int32(0)
	base.Simd_p_fx0(m, v47, v117)
	v125 = F_my_hash_insert(m, v104, v117)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L11
	} else {
		goto L33
	}
L33:
	;
	if v125 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	F_my_free(m, v117)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L11
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 68, 4))) = v117
	v147 = int32(0)
	goto L9
L37:
	;
	v147 = v114
	goto L9
L38:
	;
	if v132 == int32(0) {
		v147 = v50
		goto L9
	} else {
		goto L39
	}
L39:
	;
	v137 = int32(0)
	F_my_error(m, int32(1041), v137, v137)
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		goto L11
	} else {
		goto L40
	}
L40:
	;
	goto L10
L41:
	;
	v161 = int32(1)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 8, 4)))
	if v163 != int32(1950) {
		v780 = v161
		goto L4
	} else {
		goto L42
	}
L42:
	;
	v166 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = int32(1950)
	v780 = v161
	goto L4
L43:
	;
	v250 = F___pthread_mutex_unlock(m, int32(27468816))
	mBase = m.M
	m.G0 = v172 + int32(16)
	if v248 != 0 {
		v780 = int32(1)
		goto L4
	} else {
		goto L67
	}
L44:
	;
	v239 = int32(0)
	F_my_error(m, int32(1041), v239, v239)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L11
	} else {
		goto L66
	}
L45:
	;
	v248 = int32(0)
	goto L43
L46:
	;
	if v185 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v188 = v26 + int32(548)
	v189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 72, 8)))
	v191 = v189 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 72, 8))) = v191
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 8, 8))) = v191
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 68, 4)))
	if v194 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	goto L49
L49:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 8, 8))) = int64(1)
	v227 = F__ZN21rpl_binlog_state_base20alloc_element_nolockEPK8rpl_gtid(m, int32(27468748), v175)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L11
	} else {
		goto L64
	}
L50:
	;
	v201 = int32(4)
	v202 = v185 + v201
	v204 = F_my_hash_search(m, v202, v188, v201)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L11
	} else {
		goto L53
	}
L51:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	if v197 != v198 {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 8, 8))) = v191
	goto L45
L53:
	;
	if v204 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 8))) = v206
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 68, 4))) = v204
	goto L45
L55:
	;
	goto L56
L56:
	;
	v209 = int32(16)
	v211 = F_my_malloc(m, v209, v209)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L11
	} else {
		goto L57
	}
L57:
	;
	if v211 == int32(0) {
		goto L44
	} else {
		goto L58
	}
L58:
	;
	v215 = int32(0)
	base.Simd_p_fx0(m, v175, v211)
	v219 = F_my_hash_insert(m, v202, v211)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L11
	} else {
		goto L59
	}
L59:
	;
	if v219 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	F_my_free(m, v211)
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L11
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 68, 4))) = v211
	goto L45
L63:
	;
	goto L44
L64:
	;
	if v227 != 0 {
		goto L44
	} else {
		goto L65
	}
L65:
	;
	goto L45
L66:
	;
	v248 = int32(1)
	goto L43
L67:
	;
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 552, 8)))
	v261 = v254
	goto L5
L68:
	;
	if l1 != 0 {
		goto L75
	} else {
		goto L76
	}
L69:
	;
	v277 = F__ZN3THD21binlog_setup_trx_dataEv(m, l0)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L11
	} else {
		goto L70
	}
L70:
	;
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 1233, 1))))
	if v279&int32(2) == int32(0) {
		goto L68
	} else {
		goto L71
	}
L71:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v285 == int32(1) {
		goto L68
	} else {
		goto L72
	}
L72:
	;
	v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 552, 8)))
	v289 = F__ZN3THD21binlog_setup_trx_dataEv(m, l0)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L11
	} else {
		goto L73
	}
L73:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 1240, 8))) = v288
	goto L68
L74:
	;
	v302 = v26 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 52, 4))) = l0
	v304 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 48, 4))) = v304
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 28, 4))) = v304
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 16, 4))) = v304
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4))) = int32(16749940)
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 36, 4))) = v314
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 20, 4))) = v316
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7420, 4)))
	if l3 != 0 {
		goto L81
	} else {
		goto L82
	}
L75:
	;
	v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 236, 1))))
	if v295 != 0 {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	goto L77
L77:
	;
	v299 = int32(3)
	v300 = int32(27465288)
	goto L74
L78:
	;
	v296 = int32(2)
	goto L80
L79:
	;
	v296 = int32(1)
	goto L80
L80:
	;
	v299 = v296
	v300 = l1
	goto L74
L81:
	;
	v321 = int32(2)
	goto L83
L82:
	;
	v321 = int32(1)
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 44, 4))) = v321
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 24, 4))) = v318
	v324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	v325 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 521, 2))) = uint16(v325)
	if l4 == int64(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v331 = v325
	goto L86
L85:
	;
	v331 = int32(2)
	goto L86
L86:
	;
	v332 = v331 | l2
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 520, 1))) = uint8(v332)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 512, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 72, 4))) = v38
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 64, 8))) = l4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 56, 8))) = v261
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4))) = int32(16752380)
	v346 = int32(8)
	v347 = base.I32_wrap_i64(int64(base.Ui64(v324)>>(uint(int64(22))%64)))&int32(32768) | v346
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 40, 2))) = uint16(v347)
	v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2384, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 44, 4))) = v299
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 528, 8))) = v349
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 112, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 32, 4)))
	if v355&v346 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v373 = int32(32)
	if v371&int32(54) != 0 {
		v391 = v373
		goto L93
	} else {
		goto L94
	}
L88:
	;
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 16, 1))))
	if v360&int32(8) == int32(0) {
		v370 = v332
		v371 = v355
		v372 = v354
		goto L87
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v366 = v332 | int32(16)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 520, 1))) = uint8(v366)
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 32, 4)))
	v370 = v366
	v371 = v369
	v372 = v368
	goto L87
L91:
	;
	goto L90
L92:
	;
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1908, 1))))
	if v396&int32(64) == int32(0) {
		goto L101
	} else {
		goto L102
	}
L93:
	;
	v392 = v370 | v391
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 520, 1))) = uint8(v392)
	v394 = v392
	goto L92
L94:
	;
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 16, 1))))
	if v376&int32(54) != 0 {
		v391 = v373
		goto L93
	} else {
		goto L95
	}
L95:
	;
	if l3 == int32(0) {
		v394 = v370
		goto L92
	} else {
		goto L96
	}
L96:
	;
	if v353&int32(204) != 0 {
		v394 = v370
		goto L92
	} else {
		goto L97
	}
L97:
	;
	v383 = int32(4)
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 12, 1))))
	if v384 != int32(1) {
		v391 = v383
		goto L93
	} else {
		goto L98
	}
L98:
	;
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2455, 1))))
	if v387 != 0 {
		v391 = v383
		goto L93
	} else {
		goto L99
	}
L99:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9620, 4)))
	if v388 != int32(2) {
		v394 = v370
		goto L92
	} else {
		goto L100
	}
L100:
	;
	v391 = v383
	goto L93
L101:
	;
	v402 = v394 | int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 520, 1))) = uint8(v402)
	v404 = v402
	goto L103
L102:
	;
	v404 = v394
	goto L103
L103:
	;
	v405 = m.G0
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	if v406 == int32(0) {
		v422 = v404
		goto L105
	} else {
		goto L106
	}
L104:
	;
	goto L111
L105:
	;
	v424 = int32(16)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 521, 1))) = uint8(v424)
	v426 = v422
	goto L104
L106:
	;
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 1457, 1))))
	v412 = v404 | v409&int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 520, 1))) = uint8(v412)
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4)))
	if v414 == int32(0) {
		v422 = v412
		goto L105
	} else {
		goto L107
	}
L107:
	;
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 1458, 1))))
	if v417&int32(16) == int32(0) {
		v426 = v412
		goto L104
	} else {
		goto L108
	}
L108:
	;
	v422 = v412
	goto L105
L109:
	;
	goto L182
L110:
	;
	v593 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 520, 1))))
	v595 = v593 | int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 520, 1))) = uint8(v595)
	goto L109
L111:
	;
	if v299 != int32(3) {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 80, 8))) = v581
	goto L110
L113:
	;
	v584 = int32(m.ExcTag)
	v585 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v405
	v588 = F__ZN9Log_eventD2Ev(m, v302)
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L11
	} else {
		goto L180
	}
L114:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 52, 4)))
	v566 = F__ZN3THD26get_binlog_flags_for_alterEv(m, v565)
	mBase = m.M
	v567 = m.ExcPending
	if v567 != 0 {
		goto L113
	} else {
		goto L175
	}
L115:
	;
	if l3 == int32(0) {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 40, 4)))
	if v433 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	if l6 != 0 {
		goto L134
	} else {
		goto L135
	}
L118:
	;
	v437 = v432 + int32(40)
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 4, 4)))
	if v440 != int32(105) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	if v443 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L120:
	;
	v460 = int32(64)
	v461 = v426
	goto L121
L121:
	;
	v462 = v461 | v460
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 520, 1))) = uint8(v462)
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	v466 = v464 + int32(12)
	goto L130
L122:
	;
	if v448 != int32(2) {
		goto L117
	} else {
		goto L126
	}
L123:
	;
	v448 = int32(4)
	goto L122
L124:
	;
	goto L125
L125:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 8, 4)))
	v448 = v447
	goto L122
L126:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 52, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 48, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 4, 4)))
	if v455 == int32(105) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v458 = int32(64)
	goto L129
L128:
	;
	v458 = int32(-128)
	goto L129
L129:
	;
	v459 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 520, 1))))
	v460 = v458
	v461 = v459
	goto L121
L130:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 4, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 8, 4)))
	v471 = v467 + v468 + int32(12)
	if v471 == int32(0) {
		goto L117
	} else {
		goto L131
	}
L131:
	;
	base.MemoryCopy(m, v26+int32(96), v466, v471)
	goto L117
L132:
	;
	v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 521, 1))))
	v559 = v557 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 521, 1))) = uint8(v559)
	goto L114
L133:
	;
	if v551&int32(255) == int32(0) {
		goto L114
	} else {
		goto L174
	}
L134:
	;
	v480 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	if v480&int64(1572864) != int64(0) {
		goto L139
	} else {
		goto L140
	}
L135:
	;
	goto L136
L136:
	;
	if l7 != 0 {
		goto L151
	} else {
		goto L152
	}
L137:
	;
	v510 = v507 - int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 522, 1))) = uint8(v510)
	v551 = v510
	goto L133
L138:
	;
	goto L137
L139:
	;
	v488 = int32(8)
	goto L141
L140:
	;
	v488 = int32(24)
	goto L141
L141:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485+v488)), 0, 4)))
	if v490 == int32(0) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v507 = int32(0)
	goto L138
L143:
	;
	goto L144
L144:
	;
	v495 = int32(0)
	v496 = v490
	goto L145
L145:
	;
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 8, 1))))
	if v497&int32(1) != 0 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	v507 = v505
	goto L138
L147:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 4, 4)))
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 44, 4)))
	v505 = v495 + base.B2i32(v501 != int32(0))
	goto L149
L148:
	;
	v505 = v495
	goto L149
L149:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 4)))
	if v506 != 0 {
		v495 = v505
		v496 = v506
		goto L145
	} else {
		goto L150
	}
L150:
	;
	goto L146
L151:
	;
	v512 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 522, 1))) = uint8(v512)
	goto L132
L152:
	;
	goto L153
L153:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 52, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 48, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 4, 4)))
	if v516 == int32(105) {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
	goto L159
L155:
	;
	goto L156
L156:
	;
	v550 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 522, 1))))
	v551 = v550
	goto L133
L157:
	;
	if v544&int32(254) != 0 {
		goto L171
	} else {
		goto L172
	}
L158:
	;
	goto L157
L159:
	;
	goto L161
L161:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522+int32(8))), 0, 4)))
	if v527 == int32(0) {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v544 = int32(0)
	goto L158
L163:
	;
	goto L164
L164:
	;
	v532 = int32(0)
	v533 = v527
	goto L165
L165:
	;
	v534 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 8, 1))))
	if v534&int32(1) != 0 {
		goto L167
	} else {
		goto L168
	}
L166:
	;
	v544 = v542
	goto L158
L167:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 4, 4)))
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 44, 4)))
	v542 = v532 + base.B2i32(v538 != int32(0))
	goto L169
L168:
	;
	v542 = v532
	goto L169
L169:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 0, 4)))
	if v543 != 0 {
		v532 = v542
		v533 = v543
		goto L165
	} else {
		goto L170
	}
L170:
	;
	goto L166
L171:
	;
	v548 = int32(0)
	goto L173
L172:
	;
	v548 = int32(-1)
	goto L173
L173:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 522, 1))) = uint8(v548)
	v551 = v548
	goto L133
L174:
	;
	goto L132
L175:
	;
	if v566 == int32(0) {
		goto L109
	} else {
		goto L176
	}
L176:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 52, 4)))
	v571 = F__ZN3THD26get_binlog_flags_for_alterEv(m, v570)
	mBase = m.M
	v572 = m.ExcPending
	if v572 != 0 {
		goto L113
	} else {
		goto L177
	}
L177:
	;
	v573 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 521, 1))))
	v574 = v571 | v573
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 521, 1))) = uint8(v574)
	if v574&int32(12) == int32(0) {
		goto L110
	} else {
		goto L178
	}
L178:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 52, 4)))
	v581 = F__ZN3THD29get_binlog_start_alter_seq_noEv(m, v580)
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		goto L113
	} else {
		goto L179
	}
L179:
	;
	goto L112
L180:
	;
	{
		m.ExcTag = uint32(v584)
		m.ExcVals[0] = uint64(v585)
		m.ExcPending = 1
	}
	goto L11
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4))) = int32(16749940)
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 16, 4)))
	if v753 == int32(0) {
		v780 = v750
		goto L4
	} else {
		goto L229
	}
L182:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v600 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L183:
	;
	if v722 != 0 {
		v750 = int32(1)
		goto L181
	} else {
		goto L228
	}
L184:
	;
	v730 = int32(m.ExcTag)
	v731 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v734 = F__ZN9Log_eventD2Ev(m, v302)
	mBase = m.M
	v735 = m.ExcPending
	if v735 != 0 {
		goto L11
	} else {
		goto L227
	}
L185:
	;
	if l5 != 0 {
		goto L212
	} else {
		goto L213
	}
L186:
	;
	v603 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 8)))
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 104, 4)))
	if v606 == int32(2) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v609 = int32(40)
	goto L189
L188:
	;
	v609 = int32(16)
	goto L189
L189:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+v609)), 0, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 28, 4)))
	v615 = v603 + base.I64_extend_i32_s(v611-v612)
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468960, 0, 4)))
	if base.Ui64(v615) < base.Ui64(base.I64_extend_i32_u(v617)) {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 44, 4)))
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 40, 4)))
	v622 = v620 - v621
	v624 = v617 - base.I32_wrap_i64(v615)
	if base.Ui32(v622) < base.Ui32(v624) {
		goto L193
	} else {
		goto L194
	}
L191:
	;
	v631 = int32(0)
	goto L192
L192:
	;
	v633 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 521, 1))))
	v638 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 520, 1))))
	if v638&int32(2) != 0 {
		goto L197
	} else {
		goto L198
	}
L193:
	;
	v626 = v622
	goto L195
L194:
	;
	v626 = v624
	goto L195
L195:
	;
	if base.Ui32(int32(187)) < base.Ui32(v626) {
		goto L185
	} else {
		goto L196
	}
L196:
	;
	v631 = v626
	goto L192
L197:
	;
	v641 = int32(21)
	goto L199
L198:
	;
	v641 = int32(13)
	goto L199
L199:
	;
	if v633&int32(12) != 0 {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v655 = int32(8)
	goto L202
L201:
	;
	v655 = int32(0)
	goto L202
L202:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 96, 4)))
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 92, 4)))
	if base.Ui32(int32(63)) < base.Ui32(v638) {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v665 = v657 + v658 + int32(6)
	goto L205
L204:
	;
	v665 = int32(0)
	goto L205
L205:
	;
	v666 = base.B2i32(v633 != int32(0)) + v641 + v633&int32(1) + int32(base.Ui32(v633)>>(uint(int32(2))%32))&int32(4) + v655 + v665
	if base.Ui32(v666) <= base.Ui32(int32(19)) {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v669 = int32(19)
	goto L208
L207:
	;
	v669 = v666
	goto L208
L208:
	;
	if base.Ui32(v669+int32(19)) <= base.Ui32(v631) {
		goto L185
	} else {
		goto L209
	}
L209:
	;
	v674 = F_my_b_flush_io_cache(m, v300, int32(0))
	mBase = m.M
	v675 = m.ExcPending
	if v675 != 0 {
		goto L184
	} else {
		goto L210
	}
L210:
	;
	if v674 == int32(0) {
		goto L185
	} else {
		goto L211
	}
L211:
	;
	v750 = int32(1)
	goto L181
L212:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468736, 0, 4)))
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 256, 4)))
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465316, 0, 4)))
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 4)))
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465392, 0, 4)))
	if v695 == int32(2) {
		goto L215
	} else {
		goto L216
	}
L213:
	;
	goto L214
L214:
	;
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 44, 4)))
	if v712 == int32(3) {
		goto L222
	} else {
		goto L223
	}
L215:
	;
	v698 = int32(40)
	goto L217
L216:
	;
	v698 = int32(16)
	goto L217
L217:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 27465288, 4)))
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
	if v706 != 0 {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v707 = int32(-23)
	goto L220
L219:
	;
	v707 = int32(-19)
	goto L220
L220:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 512, 8))) = base.I64_extend_i32_u(v687 + (v689 - (v691 + v699)) + v707)
	goto L214
L221:
	;
	v722 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, int32(27464520), v302, v721, l1, v300)
	mBase = m.M
	v723 = m.ExcPending
	if v723 != 0 {
		goto L184
	} else {
		goto L226
	}
L222:
	;
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
	v721 = v716
	goto L221
L223:
	;
	goto L224
L224:
	;
	v717 = int32(0)
	if l1 == v717 {
		v721 = v717
		goto L221
	} else {
		goto L225
	}
L225:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 4)))
	v721 = v720
	goto L221
L226:
	;
	goto L183
L227:
	;
	{
		m.ExcTag = uint32(v730)
		m.ExcVals[0] = uint64(v731)
		m.ExcPending = 1
	}
	goto L11
L228:
	;
	v738 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3824, 8)))
	v739 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 32, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3824, 8))) = v738 + v739
	v750 = int32(0)
	goto L181
L229:
	;
	v756 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 42, 1))))
	if v756&int32(1) == int32(0) {
		v780 = v750
		goto L4
	} else {
		goto L230
	}
L230:
	;
	goto L231
L231:
	;
	F_my_free(m, v753)
	mBase = m.M
	v762 = m.ExcPending
	if v762 != 0 {
		goto L233
	} else {
		goto L234
	}
L232:
	;
	v780 = v750
	goto L4
L233:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v768 = m.ExcPending
	if v768 != 0 {
		goto L11
	} else {
		goto L235
	}
L234:
	;
	goto L232
L235:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN13MYSQL_BIN_LOG24commit_checkpoint_notifyEPv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v55 int32
	_ = v55
	v4 = F___pthread_mutex_lock(m, int32(27467376))
	mBase = m.M
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469832, 0, 4)))
	if v6 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27469832, 0, 4))) = v8
		v16 = v6
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l1
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(0)
		v20 = int32(18558304)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18558304, 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v16
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18558304, 0, 4))) = v16 + int32(16)
		v27 = int32(27467404)
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467404, 0, 4)))
		if v29 == int32(0) {
			v33 = F___private_cond_signal(m, v27, int32(1))
			mBase = m.M
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467404, 12, 4)))
			if v34 != 0 {
				v36 = int32(27467412)
				for {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467412, 0, 4)))
					v43 = base.AtomicRmwCmpxchg32(m, v36, int32(0), v39, v39+int32(1))
					if v39 != v43 {
						continue
					} else {
						break
					}
					break
				}
				F___wasilibc_futex_wake_wasix(m, v36, int32(1))
				mBase = m.M
			} else {
			}
		}
		v55 = F___pthread_mutex_unlock(m, int32(27467376))
		mBase = m.M
		return
	} else {
		v12 = F_my_malloc(m, int32(24), int32(16))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return
		} else {
			if v12 == int32(0) {
			} else {
				v16 = v12
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = l1
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = int64(0)
				v20 = int32(18558304)
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18558304, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v16
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18558304, 0, 4))) = v16 + int32(16)
				v27 = int32(27467404)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467404, 0, 4)))
				if v29 == int32(0) {
					v33 = F___private_cond_signal(m, v27, int32(1))
					mBase = m.M
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467404, 12, 4)))
					if v34 != 0 {
						v36 = int32(27467412)
						for {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467412, 0, 4)))
							v43 = base.AtomicRmwCmpxchg32(m, v36, int32(0), v39, v39+int32(1))
							if v39 != v43 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v36, int32(1))
						mBase = m.M
					} else {
					}
				}
			}
			v55 = F___pthread_mutex_unlock(m, int32(27467376))
			mBase = m.M
			return
		}
	}
}
