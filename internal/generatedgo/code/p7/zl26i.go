package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL26i_s_innodb_fill_buffer_lruP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v69 int64
	_ = v69
	var v72 int64
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int64
	_ = v125
	var v126 int64
	_ = v126
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v133 int64
	_ = v133
	var v135 int64
	_ = v135
	var v137 int64
	_ = v137
	var v139 int64
	_ = v139
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v181 int64
	_ = v181
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int64
	_ = v191
	var v193 int64
	_ = v193
	var v195 int64
	_ = v195
	var v198 int64
	_ = v198
	var v200 int64
	_ = v200
	var v202 int64
	_ = v202
	var v204 int64
	_ = v204
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v269 int32
	_ = v269
	var v279 int32
	_ = v279
	var v291 int32
	_ = v291
	var v302 int32
	_ = v302
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v335 int32
	_ = v335
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int64
	_ = v348
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int64
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v366 int64
	_ = v366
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
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int64
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int64
	_ = v414
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v425 int64
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v434 int64
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v443 int64
	_ = v443
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v531 int32
	_ = v531
	var v542 int64
	_ = v542
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v554 int64
	_ = v554
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v573 int64
	_ = v573
	var v575 int32
	_ = v575
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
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
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v645 int32
	_ = v645
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v658 int32
	_ = v658
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v717 int32
	_ = v717
	var v718 int64
	_ = v718
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v731 int64
	_ = v731
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v754 int64
	_ = v754
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v768 int32
	_ = v768
	var v771 int64
	_ = v771
	var v774 int64
	_ = v774
	var v776 int32
	_ = v776
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v781 int64
	_ = v781
	var v782 int64
	_ = v782
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v794 int32
	_ = v794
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
	var v803 int32
	_ = v803
	var v825 int32
	_ = v825
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v835 int32
	_ = v835
	v4 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(672)
	m.G0 = v17
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v20 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 + int32(672)
	return v835
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v23
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682754), v17)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v33 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740676, 0, 4)))
	v39 = F_my_malloc(m, v35*int32(56), int32(48))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L5
	} else {
		goto L7
	}
L5:
	;
	return int32(0)
L6:
	;
	v835 = v4
	goto L1
L7:
	;
	if v39 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740684, 0, 4)))
	if v42 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v829 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	v835 = int32(1)
	goto L1
L11:
	;
	v46 = v39
	v47 = v42
	v52 = v4
	goto L14
L12:
	;
	goto L13
L13:
	;
	v318 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	v319 = int32(0)
	if v35 == v319 {
		v825 = v319
		goto L47
	} else {
		goto L48
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v52
	v59 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(180), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4))) = v59
	if base.Ui32(v59) <= base.Ui32(int32(1073741823)) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L13
L16:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 192, 4)))
	if v302 != 0 {
		v46 = v46 + int32(56)
		v47 = v302
		v52 = v52 + int32(1)
		goto L14
	} else {
		goto L46
	}
L17:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4))) = v63&int32(-993) | int32(832)
	goto L16
L18:
	;
	goto L19
L19:
	;
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8))) = v69
	v72 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(16), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 8))) = v72
	v75 = base.AtomicLoad32_16u(m, v47, int32(30))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4))) = v75
	v78 = base.AtomicLoad32_16u(m, v47, int32(178))
	v81 = int32(2)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4)))
	v91 = int32(base.Ui32(v78)>>(uint(int32(4))%32))&v81 | (v83&int32(-31) | v78<<(uint(v81)%32)&int32(28))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4))) = v91
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4)))
	if v93 <= int32(-1073741825) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4))) = v91&int32(-961) | int32(832)
	goto L16
L21:
	;
	goto L22
L22:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 168, 4)))
	if v107 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v108 = int32(0)
	goto L25
L24:
	;
	v108 = int32(32)
	goto L25
L25:
	;
	v109 = v91&int32(-33) | v108
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4))) = v109
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 168, 4)))
	if v111 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 16, 8)))
	v126 = int64(56)
	v128 = int64(65280)
	v130 = int64(40)
	v133 = int64(16711680)
	v135 = int64(24)
	v137 = int64(4278190080)
	v139 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 8))) = v125<<(uint(v126)%64) | v125&v128<<(uint(v130)%64) | (v125&v133<<(uint(v135)%64) | v125&v137<<(uint(v139)%64)) | (int64(base.Ui64(v125)>>(uint(v139)%64))&v137 | int64(base.Ui64(v125)>>(uint(v135)%64))&v133 | (int64(base.Ui64(v125)>>(uint(v130)%64))&v128 | int64(base.Ui64(v125)>>(uint(v126)%64))))
	v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 24, 2))))
	v163 = int32(8)
	v167 = v162<<(uint(v163)%32) | int32(base.Ui32(v162)>>(uint(v163)%32))
	v169 = v167 & int32(65535)
	if base.B2i32(base.Ui32(int32(2)) <= base.Ui32(v169-int32(17854)))&base.B2i32(v169 != int32(18)) == int32(0) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	v113 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v47, int32(216), 4)))))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4)))
	v119 = v114&int32(-2) | base.B2i32(v113 != int32(0))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4))) = v119
	v123 = v111
	v124 = v119
	goto L26
L28:
	;
	goto L29
L29:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 172, 4)))
	v123 = v121
	v124 = v109
	goto L26
L30:
	;
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(66))), 0, 8)))
	if v162 == int32(48709) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v269 = v167 & int32(65535)
	if base.Ui32(int32(14)) <= base.Ui32(v269) {
		goto L39
	} else {
		goto L40
	}
L33:
	;
	v188 = int32(896)
	goto L35
L34:
	;
	v188 = int32(64)
	goto L35
L35:
	;
	v189 = v124&int32(-961) | v188
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4))) = v189
	v191 = int64(56)
	v193 = int64(65280)
	v195 = int64(40)
	v198 = int64(16711680)
	v200 = int64(24)
	v202 = int64(4278190080)
	v204 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 48, 8))) = v181<<(uint(v191)%64) | v181&v193<<(uint(v195)%64) | (v181&v198<<(uint(v200)%64) | v181&v202<<(uint(v204)%64)) | (int64(base.Ui64(v181)>>(uint(v204)%64))&v202 | int64(base.Ui64(v181)>>(uint(v200)%64))&v198 | (int64(base.Ui64(v181)>>(uint(v195)%64))&v193 | int64(base.Ui64(v181)>>(uint(v191)%64))))
	v229 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(40))), 0, 2))))
	v230 = int32(8)
	v237 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 42, 1))))
	if int32(0) <= v237 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v240 = int32(-125)
	goto L38
L37:
	;
	v240 = int32(-120)
	goto L38
L38:
	;
	v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(46))), 0, 2))))
	v245 = int32(8)
	v250 = v229<<(uint(v230)%32) | int32(base.Ui32(v229)>>(uint(v230)%32)) + v240 - (v244<<(uint(v245)%32) | int32(base.Ui32(v244)>>(uint(v245)%32)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 28, 2))) = uint16(v250)
	v256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+int32(54))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4))) = v189&int32(-16776193) | (v256<<(uint(v245)%32)|int32(base.Ui32(v256)>>(uint(v245)%32)))&int32(16383)<<(uint(int32(10))%32)
	goto L16
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4))) = v124&int32(-961) | int32(832)
	goto L16
L40:
	;
	goto L41
L41:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269<<(uint(int32(3))%32))), 16877076, 4)))
	if v269 == v279 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4))) = v124&int32(-961) | v269<<(uint(int32(6))%32)
	goto L16
L43:
	;
	goto L44
L44:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8616779), int32(8702865), int32(3833))
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L5
	} else {
		goto L45
	}
L45:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L46:
	;
	goto L15
L47:
	;
	F_my_free(m, v39)
	mBase = m.M
	v827 = m.ExcPending
	if v827 != 0 {
		goto L5
	} else {
		goto L214
	}
L48:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(148))), 0, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 116, 4)))
	v335 = v39
	v339 = v35
	goto L50
L49:
	;
	v825 = int32(1)
	goto L47
L50:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 72, 4)))
	v345 = m.T0[v344].(func(*base.Module, int32, int64, int32) int32)(m, v340, int64(0), int32(1))
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L5
	} else {
		goto L52
	}
L51:
	;
	v825 = int32(0)
	goto L47
L52:
	;
	if v345 != 0 {
		goto L49
	} else {
		goto L53
	}
L53:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	v348 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 72, 4)))
	v352 = m.T0[v351].(func(*base.Module, int32, int64, int32) int32)(m, v347, v348, int32(1))
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L5
	} else {
		goto L54
	}
L54:
	;
	if v352 != 0 {
		goto L49
	} else {
		goto L55
	}
L55:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 8, 4)))
	v357 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+int32(12))), 0, 4))))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 72, 4)))
	v361 = m.T0[v360].(func(*base.Module, int32, int64, int32) int32)(m, v354, v357, int32(1))
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L5
	} else {
		goto L56
	}
L56:
	;
	if v361 != 0 {
		goto L49
	} else {
		goto L57
	}
L57:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 12, 4)))
	v366 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+int32(8))), 0, 4))))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 72, 4)))
	v370 = m.T0[v369].(func(*base.Module, int32, int64, int32) int32)(m, v363, v366, int32(1))
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L5
	} else {
		goto L58
	}
L58:
	;
	if v370 != 0 {
		goto L49
	} else {
		goto L59
	}
L59:
	;
	v373 = v335 + int32(24)
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v374)>>(uint(int32(3))%32))&int32(120))), 16877072, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 16, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 8, 4)))
	if v381 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))))
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 102, 1))))
	v386 = v382 & (v383 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 1))) = uint8(v386)
	goto L62
L61:
	;
	goto L62
L62:
	;
	v388 = F_strlen(m, v379)
	mBase = m.M
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 48, 4)))
	v393 = m.T0[v392].(func(*base.Module, int32, int32, int32, int32) int32)(m, v380, v379, v388, v390)
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L5
	} else {
		goto L63
	}
L63:
	;
	if v393 != 0 {
		goto L49
	} else {
		goto L64
	}
L64:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 20, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 72, 4)))
	v400 = m.T0[v399].(func(*base.Module, int32, int64, int32) int32)(m, v395, int64(0), int32(1))
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L5
	} else {
		goto L65
	}
L65:
	;
	if v400 != 0 {
		goto L49
	} else {
		goto L66
	}
L66:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 24, 4)))
	v404 = v335 + int32(20)
	v405 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4))))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 72, 4)))
	v411 = m.T0[v410].(func(*base.Module, int32, int64, int32) int32)(m, v402, v405&int64(536870911), int32(1))
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L5
	} else {
		goto L67
	}
L67:
	;
	if v411 != 0 {
		goto L49
	} else {
		goto L68
	}
L68:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 28, 4)))
	v414 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4))))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 72, 4)))
	v420 = m.T0[v419].(func(*base.Module, int32, int64, int32) int32)(m, v413, v414&int64(1), int32(1))
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L5
	} else {
		goto L69
	}
L69:
	;
	if v420 != 0 {
		goto L49
	} else {
		goto L70
	}
L70:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 32, 4)))
	v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+int32(32))), 0, 8)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 72, 4)))
	v429 = m.T0[v428].(func(*base.Module, int32, int64, int32) int32)(m, v422, v425, int32(1))
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L5
	} else {
		goto L71
	}
L71:
	;
	if v429 != 0 {
		goto L49
	} else {
		goto L72
	}
L72:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 36, 4)))
	v434 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+int32(40))), 0, 8)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 72, 4)))
	v438 = m.T0[v437].(func(*base.Module, int32, int64, int32) int32)(m, v431, v434, int32(1))
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L5
	} else {
		goto L73
	}
L73:
	;
	if v438 != 0 {
		goto L49
	} else {
		goto L74
	}
L74:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 40, 4)))
	v443 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+int32(16))), 0, 4))))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 72, 4)))
	v447 = m.T0[v446].(func(*base.Module, int32, int64, int32) int32)(m, v440, v443, int32(1))
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L5
	} else {
		goto L75
	}
L75:
	;
	if v447 != 0 {
		goto L49
	} else {
		goto L76
	}
L76:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 44, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 8, 4)))
	if v450 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 1))))
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 102, 1))))
	v453 = v451 | v452
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 1))) = uint8(v453)
	goto L79
L78:
	;
	goto L79
L79:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 48, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 8, 4)))
	if v456 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 1))))
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 102, 1))))
	v459 = v457 | v458
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 1))) = uint8(v459)
	goto L82
L81:
	;
	goto L82
L82:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	if v461&int32(960) != int32(64) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 52, 4)))
	v718 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4))))
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 0, 4)))
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 72, 4)))
	v726 = m.T0[v725].(func(*base.Module, int32, int64, int32) int32)(m, v717, int64(base.Ui64(v718)>>(uint(int64(10))%64))&int64(16383), int32(1))
	mBase = m.M
	v727 = m.ExcPending
	if v727 != 0 {
		goto L5
	} else {
		goto L188
	}
L84:
	;
	goto L85
L85:
	;
	v466 = int32(18739648)
	v469 = F___pthread_rwlock_tryrdlock(m, v466)
	mBase = m.M
	if v469 != int32(10) {
		goto L89
	} else {
		goto L90
	}
L86:
	;
	v542 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+int32(48))), 0, 8)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739728, 0, 4)))
	if v546 != 0 {
		goto L117
	} else {
		goto L118
	}
L88:
	;
	goto L86
L89:
	;
	goto L88
L90:
	;
	v474 = int32(-100)
	goto L91
L91:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v476 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v489 = F___pthread_rwlock_tryrdlock(m, v466)
	mBase = m.M
	if v489 != int32(10) {
		goto L89
	} else {
		goto L99
	}
L93:
	;
	goto L92
L94:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v479 != 0 {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v480 = base.AtomicFence(m)
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	if v481 == int32(0) {
		goto L93
	} else {
		goto L96
	}
L96:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	if v484 != 0 {
		goto L93
	} else {
		goto L97
	}
L97:
	;
	v485 = base.AtomicFence(m)
	v487 = v474 + int32(2)
	if v487 != 0 {
		v474 = v487
		goto L91
	} else {
		goto L98
	}
L98:
	;
	goto L93
L99:
	;
	goto L100
L100:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v496 = int32(2147483647)
	if v495&v496 != v496 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	goto L89
L102:
	;
	v531 = F___pthread_rwlock_tryrdlock(m, v466)
	mBase = m.M
	if v531 == int32(10) {
		goto L100
	} else {
		goto L112
	}
L103:
	;
	goto L104
L104:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v507 = base.AtomicRmwCmpxchg32(m, v466, int32(4), v503, v503+int32(1))
	if v503 != v507 {
		goto L104
	} else {
		goto L106
	}
L105:
	;
	v509 = int32(-1)
	v511 = base.AtomicRmwCmpxchg32(m, v466, int32(0), v495, v509)
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 8, 4)))
	v514 = F___timedwait(m, v466, v509)
	mBase = m.M
	goto L107
L106:
	;
	goto L105
L107:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v522 = base.AtomicRmwCmpxchg32(m, v466, int32(4), v518, v518-int32(1))
	if v518 != v522 {
		goto L107
	} else {
		goto L109
	}
L108:
	;
	if v514 == int32(0) {
		goto L102
	} else {
		goto L110
	}
L109:
	;
	goto L108
L110:
	;
	if v514 != int32(27) {
		goto L89
	} else {
		goto L111
	}
L111:
	;
	goto L102
L112:
	;
	goto L101
L113:
	;
	if v621 != 0 {
		goto L49
	} else {
		goto L182
	}
L114:
	;
	goto L166
L115:
	;
	if v585 != 0 {
		goto L143
	} else {
		goto L144
	}
L116:
	;
	goto L115
L117:
	;
	v549 = v546
	goto L120
L118:
	;
	goto L119
L119:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739744, 0, 4)))
	if v565 != 0 {
		goto L130
	} else {
		goto L131
	}
L120:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 92, 4)))
	if v550 != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	goto L119
L122:
	;
	v552 = v550
	goto L125
L123:
	;
	goto L124
L124:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 156, 4)))
	if v560 != 0 {
		v549 = v560
		goto L120
	} else {
		goto L129
	}
L125:
	;
	v554 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 8)))
	if v542 == v554 {
		v585 = v552
		goto L116
	} else {
		goto L127
	}
L126:
	;
	goto L124
L127:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 60, 4)))
	if v556 != 0 {
		v552 = v556
		goto L125
	} else {
		goto L128
	}
L128:
	;
	goto L126
L129:
	;
	goto L121
L130:
	;
	v568 = v565
	goto L133
L131:
	;
	goto L132
L132:
	;
	v585 = int32(0)
	goto L116
L133:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 92, 4)))
	if v569 != 0 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	goto L132
L135:
	;
	v571 = v569
	goto L138
L136:
	;
	goto L137
L137:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 156, 4)))
	if v579 != 0 {
		v568 = v579
		goto L133
	} else {
		goto L142
	}
L138:
	;
	v573 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 0, 8)))
	if v542 == v573 {
		v585 = v571
		goto L116
	} else {
		goto L140
	}
L139:
	;
	goto L137
L140:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 60, 4)))
	if v575 != 0 {
		v571 = v575
		goto L138
	} else {
		goto L141
	}
L141:
	;
	goto L139
L142:
	;
	goto L134
L143:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 16, 4)))
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 12, 4)))
	v592 = F_strlen(m, v591)
	mBase = m.M
	v593 = F__Z21innobase_convert_namePcmPKcmP3THD(m, v17+int32(16), int32(655), v591, v592, l0)
	mBase = m.M
	v594 = m.ExcPending
	if v594 != 0 {
		goto L5
	} else {
		goto L146
	}
L144:
	;
	v621 = int32(0)
	goto L145
L145:
	;
	goto L150
L146:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 44, 4)))
	v597 = v17 + int32(16)
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 4)))
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 48, 4)))
	v605 = m.T0[v604].(func(*base.Module, int32, int32, int32, int32) int32)(m, v595, v597, v593-v597, v602)
	mBase = m.M
	v606 = m.ExcPending
	if v606 != 0 {
		goto L5
	} else {
		goto L147
	}
L147:
	;
	if v605 != 0 {
		goto L114
	} else {
		goto L148
	}
L148:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 48, 4)))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 12, 4)))
	v609 = F_strlen(m, v608)
	mBase = m.M
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 4)))
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 48, 4)))
	v614 = m.T0[v613].(func(*base.Module, int32, int32, int32, int32) int32)(m, v607, v608, v609, v611)
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L5
	} else {
		goto L149
	}
L149:
	;
	v621 = base.B2i32(v614 != int32(0))
	goto L145
L150:
	;
	v622 = int32(18739648)
	goto L154
L153:
	;
	goto L113
L154:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v634 = int32(1)
	v638 = v633 & int32(2147483647)
	if v638 != v634 {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	if v645 != 0 {
		goto L163
	} else {
		goto L164
	}
L156:
	;
	v641 = v633 - v634
	goto L158
L157:
	;
	v641 = int32(0)
	goto L158
L158:
	;
	if v638 != int32(2147483647) {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v645 = v641
	goto L161
L160:
	;
	v645 = int32(0)
	goto L161
L161:
	;
	v647 = base.AtomicRmwCmpxchg32(m, v622, int32(0), v633, v645)
	if v647 != v633 {
		goto L154
	} else {
		goto L162
	}
L162:
	;
	goto L155
L163:
	;
	goto L153
L164:
	;
	v649 = int32(0)
	if base.B2i32(v632 == v649)&base.B2i32(v649 <= v633) != 0 {
		goto L163
	} else {
		goto L165
	}
L165:
	;
	F___wasilibc_futex_wake_wasix(m, v622, v638)
	mBase = m.M
	goto L163
L166:
	;
	v658 = int32(18739648)
	goto L170
L169:
	;
	goto L49
L170:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v670 = int32(1)
	v674 = v669 & int32(2147483647)
	if v674 != v670 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	if v681 != 0 {
		goto L179
	} else {
		goto L180
	}
L172:
	;
	v677 = v669 - v670
	goto L174
L173:
	;
	v677 = int32(0)
	goto L174
L174:
	;
	if v674 != int32(2147483647) {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v681 = v677
	goto L177
L176:
	;
	v681 = int32(0)
	goto L177
L177:
	;
	v683 = base.AtomicRmwCmpxchg32(m, v658, int32(0), v669, v681)
	if v683 != v669 {
		goto L170
	} else {
		goto L178
	}
L178:
	;
	goto L171
L179:
	;
	goto L169
L180:
	;
	v685 = int32(0)
	if base.B2i32(v668 == v685)&base.B2i32(v685 <= v669) != 0 {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	F___wasilibc_futex_wake_wasix(m, v658, v674)
	mBase = m.M
	goto L179
L182:
	;
	if v585 == int32(0) {
		goto L83
	} else {
		goto L183
	}
L183:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 44, 4)))
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 8, 4)))
	if v697 != 0 {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v698 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 1))))
	v699 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 102, 1))))
	v702 = v698 & (v699 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 1))) = uint8(v702)
	goto L186
L185:
	;
	goto L186
L186:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 48, 4)))
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 8, 4)))
	if v705 == int32(0) {
		goto L83
	} else {
		goto L187
	}
L187:
	;
	v708 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 1))))
	v709 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 102, 1))))
	v712 = v708 & (v709 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 1))) = uint8(v712)
	goto L83
L188:
	;
	if v726 != 0 {
		goto L49
	} else {
		goto L189
	}
L189:
	;
	v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 56, 4)))
	v731 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+int32(28))), 0, 2))))
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 0, 4)))
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v733)), 72, 4)))
	v735 = m.T0[v734].(func(*base.Module, int32, int64, int32) int32)(m, v728, v731, int32(1))
	mBase = m.M
	v736 = m.ExcPending
	if v736 != 0 {
		goto L5
	} else {
		goto L190
	}
L190:
	;
	if v735 != 0 {
		goto L49
	} else {
		goto L191
	}
L191:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 60, 4)))
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	v743 = int32(base.Ui32(v739)>>(uint(int32(2))%32)) & int32(7)
	if v743 != 0 {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v746 = int32(512) << (uint(v743) % 32)
	goto L194
L193:
	;
	v746 = int32(0)
	goto L194
L194:
	;
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 0, 4)))
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 72, 4)))
	v751 = m.T0[v750].(func(*base.Module, int32, int64, int32) int32)(m, v737, base.I64_extend_i32_u(v746), int32(1))
	mBase = m.M
	v752 = m.ExcPending
	if v752 != 0 {
		goto L5
	} else {
		goto L195
	}
L195:
	;
	if v751 != 0 {
		goto L49
	} else {
		goto L196
	}
L196:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 64, 4)))
	v754 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4))))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 0, 4)))
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 72, 4)))
	v762 = m.T0[v761].(func(*base.Module, int32, int64, int32) int32)(m, v753, int64(base.Ui64(v754)>>(uint(int64(5))%64))&int64(1), int32(1))
	mBase = m.M
	v763 = m.ExcPending
	if v763 != 0 {
		goto L5
	} else {
		goto L197
	}
L197:
	;
	if v762 != 0 {
		goto L49
	} else {
		goto L198
	}
L198:
	;
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 68, 4)))
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 4)))
	if v768 < int32(-1610612736) {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v771 = int64(2)
	goto L201
L200:
	;
	v771 = int64(3)
	goto L201
L201:
	;
	if int32(0) <= v768 {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v774 = int64(1)
	goto L204
L203:
	;
	v774 = v771
	goto L204
L204:
	;
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 0, 4)))
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v776)), 72, 4)))
	v778 = m.T0[v777].(func(*base.Module, int32, int64, int32) int32)(m, v764, v774, int32(1))
	mBase = m.M
	v779 = m.ExcPending
	if v779 != 0 {
		goto L5
	} else {
		goto L205
	}
L205:
	;
	if v778 != 0 {
		goto L49
	} else {
		goto L206
	}
L206:
	;
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 72, 4)))
	v781 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4))))
	v782 = int64(1)
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 0, 4)))
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 72, 4)))
	v789 = m.T0[v788].(func(*base.Module, int32, int64, int32) int32)(m, v780, int64(base.Ui64(v781)>>(uint(v782)%64))&v782, int32(1))
	mBase = m.M
	v790 = m.ExcPending
	if v790 != 0 {
		goto L5
	} else {
		goto L207
	}
L207:
	;
	if v789 != 0 {
		goto L49
	} else {
		goto L208
	}
L208:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 76, 4)))
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 0, 4)))
	v795 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 72, 4)))
	v796 = m.T0[v795].(func(*base.Module, int32, int64, int32) int32)(m, v791, int64(0), int32(1))
	mBase = m.M
	v797 = m.ExcPending
	if v797 != 0 {
		goto L5
	} else {
		goto L209
	}
L209:
	;
	if v796 != 0 {
		goto L49
	} else {
		goto L210
	}
L210:
	;
	v798 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v324)
	mBase = m.M
	v799 = m.ExcPending
	if v799 != 0 {
		goto L5
	} else {
		goto L211
	}
L211:
	;
	if v798 != 0 {
		goto L49
	} else {
		goto L212
	}
L212:
	;
	v803 = v339 - int32(1)
	if v803 != 0 {
		v335 = v335 + int32(56)
		v339 = v803
		goto L50
	} else {
		goto L213
	}
L213:
	;
	goto L51
L214:
	;
	v835 = v825
	goto L1
}
func F__ZL26i_s_sys_foreign_fill_tableP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int64
	_ = v42
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v54 int32
	_ = v54
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v102 int32
	_ = v102
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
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
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v344 int32
	_ = v344
	var v352 int32
	_ = v352
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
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
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v565 int32
	_ = v565
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v578 int32
	_ = v578
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v658 int32
	_ = v658
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v669 int64
	_ = v669
	var v672 int32
	_ = v672
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v753 int32
	_ = v753
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v782 int32
	_ = v782
	var v783 int64
	_ = v783
	var v787 int32
	_ = v787
	var v792 int32
	_ = v792
	v4 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(912)
	m.G0 = v21
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v24 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v21 + int32(912)
	return v792
L2:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v27
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682754), v21+int32(16))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739712, 0, 4)))
	if v39 == int32(0) {
		v792 = v4
		goto L1
	} else {
		goto L7
	}
L5:
	;
	return int32(0)
L6:
	;
	v792 = v4
	goto L1
L7:
	;
	v42 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 840, 8))) = v42
	v44, v44__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v21, int32(824), v44, v44__h)
	base.Simd_p_v128_store(m, v21, int32(808), v44, v44__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 856, 8))) = v42
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 848, 8))) = int64(34359738368)
	v54 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 864, 4))) = v54
	base.Simd_p_v128_store(m, v21, int32(872), v44, v44__h)
	base.Simd_p_v128_store(m, v21, int32(888), v44, v44__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 904, 4))) = v54
	v65 = v21 + int32(88)
	v66 = F__Z10thd_to_trxPK3THD(m, l0)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v68 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 688, 4))) = v68
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 160, 4))) = v68
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4))) = v66
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 4))) = v21 + int32(120)
	v82 = v21 + int32(252)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 176, 4))) = v82
	v85 = v21 + int32(260)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 168, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 164, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 172, 4))) = v82
	goto L9
L9:
	;
	goto L11
L10:
	;
	v792 = v607
	goto L1
L11:
	;
	v89 = int32(0)
	v92 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v89, int32(1000), v89)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v782 = int32(m.ExcTag)
	v783 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	F__ZN5mtr_tD2Ev(m, v65)
	mBase = m.M
	v787 = m.ExcPending
	if v787 != 0 {
		goto L5
	} else {
		goto L200
	}
L14:
	;
	if v92 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4))) = v92
	goto L17
L16:
	;
	goto L17
L17:
	;
	v102 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 688, 4))) = v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 160, 4))) = v102
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 2))) = uint16(v102)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v102
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4))) = v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 712, 4))) = v102
	v119 = v21 + int32(252)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 176, 4))) = v119
	v122 = v21 + int32(260)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 168, 4))) = v122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 164, 4))) = v122
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 172, 4))) = v119
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 6, 1))))
	v128 = v126 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 6, 1))) = uint8(v128)
	goto L18
L18:
	;
	goto L19
L19:
	;
	v132 = int32(0)
	v136 = base.AtomicRmwCmpxchg32(m, int32(18739648), v132, v132, int32(2147483647))
	goto L23
L20:
	;
	if v136 != 0 {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	goto L20
L23:
	;
	goto L25
L25:
	;
	goto L22
L26:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L13
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739712, 0, 4)))
	v147 = F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t(m, v21+int32(808), v65, v146)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L13
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	v153 = v147
	goto L31
L31:
	;
	if v153 != 0 {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	if v696 == v92 {
		goto L183
	} else {
		goto L184
	}
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 36, 0, 4))) = v572
	v696 = int32(0)
	v697 = v572
	goto L33
L35:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	if v618 != 0 {
		goto L171
	} else {
		goto L172
	}
L36:
	;
	if v352 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L37:
	;
	v169 = int32(32)
	v170 = v21 + v169
	v171 = m.G0
	v173 = v171 - int32(16)
	m.G0 = v173
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(6))), 0, 1))))
	if v177&v169 != 0 {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	goto L39
L39:
	;
	F__ZN5mtr_t6commitEv(m, v65)
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L13
	} else {
		goto L95
	}
L40:
	;
	m.G0 = v173 + int32(16)
	F__ZN5mtr_t6commitEv(m, v65)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L13
	} else {
		goto L78
	}
L41:
	;
	v352 = int32(8756064)
	goto L40
L42:
	;
	goto L43
L43:
	;
	v183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153-int32(4))), 0, 2))))
	if v183&int32(65031) != int32(3072) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v352 = int32(8661636)
	goto L40
L45:
	;
	goto L46
L46:
	;
	v192 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v153, int32(0), v173+int32(12))
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L13
	} else {
		goto L47
	}
L47:
	;
	v194 = int32(8755930)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
	v197 = v195 + int32(1)
	if base.Ui32(v197) < base.Ui32(int32(2)) {
		v352 = v194
		goto L40
	} else {
		goto L48
	}
L48:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(24))), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(36))), 0, 4)))
	v210 = v195&int32(-8) + int32(8)
	v211 = v206 + v210
	if base.Ui32(v203) < base.Ui32(v211) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v234 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232+v195)), 0, 1))) = uint8(v234)
	if v195 != 0 {
		goto L55
	} else {
		goto L56
	}
L50:
	;
	v214 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v92, v197)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L13
	} else {
		goto L53
	}
L51:
	;
	v222 = v200
	v223 = v211
	v224 = v206
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+int32(36))), 0, 4))) = v223
	v232 = v222 + v224
	goto L49
L53:
	;
	if v214 == int32(0) {
		v232 = int32(0)
		goto L49
	} else {
		goto L54
	}
L54:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+int32(36))), 0, 4)))
	v222 = v214
	v223 = v220 + v210
	v224 = v220
	goto L52
L55:
	;
	base.MemoryCopy(m, v232, v153+v192, v195)
	goto L57
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4))) = v232
	v242 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v153, int32(1), v173+int32(12))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L13
	} else {
		goto L58
	}
L58:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
	switch v244 + int32(1) {
	case 0, 7:
		goto L59
	default:
		v352 = v194
		goto L40
	}
L59:
	;
	v250 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v153, int32(2), v173+int32(12))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L13
	} else {
		goto L60
	}
L60:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
	switch v252 + int32(1) {
	case 0, 8:
		goto L61
	default:
		v352 = v194
		goto L40
	}
L61:
	;
	v258 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v153, int32(3), v173+int32(12))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L13
	} else {
		goto L62
	}
L62:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
	v262 = v260 + int32(1)
	if base.Ui32(v262) < base.Ui32(int32(2)) {
		v352 = v194
		goto L40
	} else {
		goto L63
	}
L63:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(24))), 0, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(36))), 0, 4)))
	v275 = v260&int32(-8) + int32(8)
	v276 = v271 + v275
	if base.Ui32(v268) < base.Ui32(v276) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v299 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+v260)), 0, 1))) = uint8(v299)
	if v260 != 0 {
		goto L70
	} else {
		goto L71
	}
L65:
	;
	v279 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v92, v262)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L13
	} else {
		goto L68
	}
L66:
	;
	v287 = v265
	v288 = v276
	v289 = v271
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+int32(36))), 0, 4))) = v288
	v297 = v287 + v289
	goto L64
L68:
	;
	if v279 == int32(0) {
		v297 = int32(0)
		goto L64
	} else {
		goto L69
	}
L69:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+int32(36))), 0, 4)))
	v287 = v279
	v288 = v285 + v275
	v289 = v285
	goto L67
L70:
	;
	base.MemoryCopy(m, v297, v153+v258, v260)
	goto L72
L71:
	;
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 12, 4))) = v297
	v307 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v153, int32(4), v173+int32(12))
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L13
	} else {
		goto L73
	}
L73:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
	if base.Ui32(v309+int32(1)) < base.Ui32(int32(2)) {
		v352 = v194
		goto L40
	} else {
		goto L74
	}
L74:
	;
	v315 = F__Z16mem_heap_strduplP16mem_block_info_tPKcm(m, v92, v153+v307, v309)
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L13
	} else {
		goto L75
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 28, 4))) = v315
	v321 = F__Z26rec_get_nth_field_offs_oldPKhmPm(m, v153, int32(5), v173+int32(12))
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L13
	} else {
		goto L76
	}
L76:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 4)))
	if v323 != int32(4) {
		v352 = v194
		goto L40
	} else {
		goto L77
	}
L77:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+v321)), 0, 4)))
	v328 = int32(8)
	v329 = base.I32_rotr(v327, v328)
	v344 = int32(base.Ui32(v329)>>(uint(int32(14))%32))&int32(64512) | (int32(base.Ui32((v327^int32(base.Ui32(v327)>>(uint(int32(16))%32)))&int32(65280))>>(uint(v328)%32))^v329)&int32(1023)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 8, 2))) = uint16(v344)
	v352 = int32(0)
	goto L40
L78:
	;
	goto L79
L79:
	;
	v362 = int32(18739648)
	goto L83
L82:
	;
	goto L36
L83:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v374 = int32(1)
	v378 = v373 & int32(2147483647)
	if v378 != v374 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	if v385 != 0 {
		goto L92
	} else {
		goto L93
	}
L85:
	;
	v381 = v373 - v374
	goto L87
L86:
	;
	v381 = int32(0)
	goto L87
L87:
	;
	if v378 != int32(2147483647) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v385 = v381
	goto L90
L89:
	;
	v385 = int32(0)
	goto L90
L90:
	;
	v387 = base.AtomicRmwCmpxchg32(m, v362, int32(0), v373, v385)
	if v387 != v373 {
		goto L83
	} else {
		goto L91
	}
L91:
	;
	goto L84
L92:
	;
	goto L82
L93:
	;
	v389 = int32(0)
	if base.B2i32(v372 == v389)&base.B2i32(v389 <= v373) != 0 {
		goto L92
	} else {
		goto L94
	}
L94:
	;
	F___wasilibc_futex_wake_wasix(m, v362, v378)
	mBase = m.M
	goto L92
L95:
	;
	goto L96
L96:
	;
	v401 = int32(18739648)
	goto L100
L99:
	;
	v607 = int32(0)
	goto L35
L100:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v413 = int32(1)
	v417 = v412 & int32(2147483647)
	if v417 != v413 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	if v424 != 0 {
		goto L109
	} else {
		goto L110
	}
L102:
	;
	v420 = v412 - v413
	goto L104
L103:
	;
	v420 = int32(0)
	goto L104
L104:
	;
	if v417 != int32(2147483647) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v424 = v420
	goto L107
L106:
	;
	v424 = int32(0)
	goto L107
L107:
	;
	v426 = base.AtomicRmwCmpxchg32(m, v401, int32(0), v412, v424)
	if v426 != v412 {
		goto L100
	} else {
		goto L108
	}
L108:
	;
	goto L101
L109:
	;
	goto L99
L110:
	;
	v428 = int32(0)
	if base.B2i32(v411 == v428)&base.B2i32(v428 <= v412) != 0 {
		goto L109
	} else {
		goto L111
	}
L111:
	;
	F___wasilibc_futex_wake_wasix(m, v401, v417)
	mBase = m.M
	goto L109
L112:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(40))), 0, 4)))
	v572 = v92 + v571
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	if v573 == int32(0) {
		goto L34
	} else {
		goto L163
	}
L113:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 116, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 36, 4)))
	v444 = F___strchrnul(m, v442, int32(-1))
	mBase = m.M
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 1))))
	if v446 == int32(255) {
		goto L118
	} else {
		goto L119
	}
L114:
	;
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v352
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8519065), v21)
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L13
	} else {
		goto L162
	}
L116:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 8, 4)))
	if v468 != 0 {
		goto L129
	} else {
		goto L130
	}
L117:
	;
	if v450 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L118:
	;
	v450 = v444
	goto L120
L119:
	;
	v450 = int32(0)
	goto L120
L120:
	;
	goto L117
L121:
	;
	v453 = int32(47)
	v454 = F___strchrnul(m, v442, v453)
	mBase = m.M
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))))
	if v456 == v453 {
		goto L125
	} else {
		goto L126
	}
L122:
	;
	v463 = v450
	goto L123
L123:
	;
	v466 = v463 + int32(1)
	goto L116
L124:
	;
	if v460 == int32(0) {
		v466 = v442
		goto L116
	} else {
		goto L128
	}
L125:
	;
	v460 = v454
	goto L127
L126:
	;
	v460 = int32(0)
	goto L127
L127:
	;
	goto L124
L128:
	;
	v463 = v460
	goto L123
L129:
	;
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 1))))
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 102, 1))))
	v473 = v469 & (v470 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 1))) = uint8(v473)
	goto L131
L130:
	;
	goto L131
L131:
	;
	v475 = F_strlen(m, v466)
	mBase = m.M
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 48, 4)))
	v480 = m.T0[v479].(func(*base.Module, int32, int32, int32, int32) int32)(m, v441, v466, v475, v477)
	mBase = m.M
	v481 = m.ExcPending
	if v481 != 0 {
		goto L13
	} else {
		goto L133
	}
L132:
	;
	v556 = F_thd_kill_level(m, l0)
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L13
	} else {
		goto L161
	}
L133:
	;
	if v480 != 0 {
		goto L132
	} else {
		goto L134
	}
L134:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 4, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 8, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 4)))
	if v484 == int32(0) {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 8, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 60, 4)))
	if v508 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L136:
	;
	if v483 == int32(0) {
		goto L135
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	if v483 != 0 {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 1))))
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 102, 1))))
	v491 = v489 | v490
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 1))) = uint8(v491)
	goto L135
L140:
	;
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 1))))
	v494 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 102, 1))))
	v497 = v493 & (v494 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 1))) = uint8(v497)
	goto L142
L141:
	;
	goto L142
L142:
	;
	v499 = F_strlen(m, v484)
	mBase = m.M
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 0, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 48, 4)))
	v504 = m.T0[v503].(func(*base.Module, int32, int32, int32, int32) int32)(m, v482, v484, v499, v501)
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L13
	} else {
		goto L143
	}
L143:
	;
	if v504 != 0 {
		goto L132
	} else {
		goto L144
	}
L144:
	;
	goto L135
L145:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 12, 4)))
	v531 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 2))))
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 4)))
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 68, 4)))
	v537 = m.T0[v536].(func(*base.Module, int32, float64) int32)(m, v530, base.F64_convert_i32_u(v531&int32(1023)))
	mBase = m.M
	v538 = m.ExcPending
	if v538 != 0 {
		goto L13
	} else {
		goto L155
	}
L146:
	;
	if v507 == int32(0) {
		goto L145
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	if v507 != 0 {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	v513 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 1))))
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 102, 1))))
	v515 = v513 | v514
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 1))) = uint8(v515)
	goto L145
L150:
	;
	v517 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 1))))
	v518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 102, 1))))
	v521 = v517 & (v518 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 1))) = uint8(v521)
	goto L152
L151:
	;
	goto L152
L152:
	;
	v523 = F_strlen(m, v508)
	mBase = m.M
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 4)))
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 48, 4)))
	v528 = m.T0[v527].(func(*base.Module, int32, int32, int32, int32) int32)(m, v506, v508, v523, v525)
	mBase = m.M
	v529 = m.ExcPending
	if v529 != 0 {
		goto L13
	} else {
		goto L153
	}
L153:
	;
	if v528 != 0 {
		goto L132
	} else {
		goto L154
	}
L154:
	;
	goto L145
L155:
	;
	if v537 != 0 {
		goto L132
	} else {
		goto L156
	}
L156:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 16, 4)))
	v540 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 2))))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 4)))
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 68, 4)))
	v546 = m.T0[v545].(func(*base.Module, int32, float64) int32)(m, v539, base.F64_convert_i32_u(int32(base.Ui32(v540)>>(uint(int32(10))%32))))
	mBase = m.M
	v547 = m.ExcPending
	if v547 != 0 {
		goto L13
	} else {
		goto L157
	}
L157:
	;
	if v546 != 0 {
		goto L132
	} else {
		goto L158
	}
L158:
	;
	v548 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v439)
	mBase = m.M
	v549 = m.ExcPending
	if v549 != 0 {
		goto L13
	} else {
		goto L159
	}
L159:
	;
	if v548 == int32(0) {
		goto L112
	} else {
		goto L160
	}
L160:
	;
	goto L132
L161:
	;
	v607 = base.B2i32(v556 == int32(0))
	goto L35
L162:
	;
	goto L112
L163:
	;
	v578 = v573
	goto L164
L164:
	;
	if base.Ui32(v572) < base.Ui32(v578) {
		goto L166
	} else {
		goto L167
	}
L165:
	;
	goto L34
L166:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v92, v578)
	mBase = m.M
	v605 = m.ExcPending
	if v605 != 0 {
		goto L13
	} else {
		goto L169
	}
L167:
	;
	v596 = v578 + int32(36)
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 4)))
	if base.Ui32(v578+v597) < base.Ui32(v572) {
		goto L166
	} else {
		goto L168
	}
L168:
	;
	v600 = v572 - v578
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 4))) = v600
	v696 = v578
	v697 = v600
	goto L33
L169:
	;
	if v603 != 0 {
		v578 = v603
		goto L164
	} else {
		goto L170
	}
L170:
	;
	goto L165
L171:
	;
	v621 = v618
	goto L174
L172:
	;
	goto L173
L173:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 900, 4)))
	if v658 == int32(0) {
		goto L179
	} else {
		goto L180
	}
L174:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v92, v621)
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		goto L13
	} else {
		goto L176
	}
L175:
	;
	goto L173
L176:
	;
	if v637 != 0 {
		v621 = v637
		goto L174
	} else {
		goto L177
	}
L177:
	;
	goto L175
L178:
	;
	F__ZN5mtr_tD2Ev(m, v65)
	mBase = m.M
	v672 = m.ExcPending
	if v672 != 0 {
		goto L13
	} else {
		goto L182
	}
L179:
	;
	F_dlfree(m, v658)
	mBase = m.M
	goto L178
L180:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v662 == int32(0) {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	v666 = F_malloc_usable_size(m, v658)
	mBase = m.M
	v669 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v666))
	goto L179
L182:
	;
	goto L10
L183:
	;
	v719 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 688, 4))) = v719
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 160, 4))) = v719
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 4, 2))) = uint16(v719)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = v719
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 4))) = v719
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 712, 4))) = v719
	v736 = v21 + int32(252)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 176, 4))) = v736
	v739 = v21 + int32(260)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 168, 4))) = v739
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 164, 4))) = v739
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 172, 4))) = v736
	v743 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 6, 1))))
	v745 = v743 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 6, 1))) = uint8(v745)
	goto L187
L184:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696+int32(40))), 0, 4)))
	if v697 != v715 {
		goto L183
	} else {
		goto L185
	}
L185:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v92, v696)
	mBase = m.M
	v718 = m.ExcPending
	if v718 != 0 {
		goto L13
	} else {
		goto L186
	}
L186:
	;
	goto L183
L187:
	;
	goto L188
L188:
	;
	v749 = int32(0)
	v753 = base.AtomicRmwCmpxchg32(m, int32(18739648), v749, v749, int32(2147483647))
	goto L192
L189:
	;
	if v753 != 0 {
		goto L195
	} else {
		goto L196
	}
L191:
	;
	goto L189
L192:
	;
	goto L194
L194:
	;
	goto L191
L195:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v759 = m.ExcPending
	if v759 != 0 {
		goto L13
	} else {
		goto L198
	}
L196:
	;
	goto L197
L197:
	;
	v762 = F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t(m, v21+int32(808), v65)
	mBase = m.M
	v763 = m.ExcPending
	if v763 != 0 {
		goto L13
	} else {
		goto L199
	}
L198:
	;
	goto L197
L199:
	;
	v153 = v762
	goto L31
L200:
	;
	{
		m.ExcTag = uint32(v782)
		m.ExcVals[0] = uint64(v783)
		m.ExcPending = 1
	}
	goto L5
}
