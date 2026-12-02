package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8ha_maria11index_firstEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 852, 4)))
	m.T0[v6].(func(*base.Module, int32, int32))(m, l0, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 8))) = int64(-1)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1032, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1032, 4))) = v15 | int32(32)
		v19 = F_maria_rnext(m, v12, l1, v11)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			return v19
		}
	}
}
func F__ZN8ha_maria16remember_rnd_posEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 852, 4)))
	m.T0[v5].(func(*base.Module, int32, int32))(m, l0, v3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1256, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32, int32) int32)(m, v10, l0+int32(1256))
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return v15
		}
	}
}
func F__ZN8ha_maria20rowid_filter_changedEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4)))
	if v3 != 0 {
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1080, 1))))
		if v5 != 0 {
			v7 = int32(930)
		} else {
			v7 = int32(0)
		}
	} else {
		v7 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 1200, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 1196, 4))) = v7
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 1188, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 1121, 1))) = uint8(base.B2i32(v7|v10 != int32(0)))
	return
}
func F__ZN8ha_maria5closeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	if v3 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4))) = int32(0)
		v10 = F_maria_close(m, v3)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return v10
		}
	}
}
func F__ZN8ha_maria6createEPKcP5TABLEP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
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
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v65 int32
	_ = v65
	var v73 int32
	_ = v73
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v202 int32
	_ = v202
	var v211 int32
	_ = v211
	var v220 int32
	_ = v220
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
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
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
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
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
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v536 int32
	_ = v536
	var v556 int32
	_ = v556
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v608 int32
	_ = v608
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v659 int32
	_ = v659
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v689 int32
	_ = v689
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v776 int32
	_ = v776
	var v790 int64
	_ = v790
	var v792 int64
	_ = v792
	var v794 int32
	_ = v794
	var v798 int64
	_ = v798
	var v801 int64
	_ = v801
	var v805 int64
	_ = v805
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v822 int64
	_ = v822
	var v824 int32
	_ = v824
	var v829 int32
	_ = v829
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v838 int32
	_ = v838
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v864 int32
	_ = v864
	var v866 int32
	_ = v866
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v882 int32
	_ = v882
	var v886 int32
	_ = v886
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v915 int32
	_ = v915
	v5 = int32(0)
	v26 = m.G0
	v28 = v26 - int32(656)
	m.G0 = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 672, 4)))
	v32 = m.G1
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 644, 4)))
	if v36 == int32(0) {
		v92 = v5
		goto L2
	} else {
		goto L3
	}
L2:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 144, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 148, 4)))
	if v101 != int32(2) {
		goto L11
	} else {
		goto L12
	}
L3:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4)))
	v44 = v39
	v45 = v36
	goto L4
L4:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1, 1))))
	if v65&int32(64) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v92 = int32(128)
	goto L2
L6:
	;
	v73 = v45 - int32(1)
	if v73 != 0 {
		v44 = v44 + int32(120)
		v45 = v73
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	v92 = v5
	goto L2
L10:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 548, 4)))
	if v133 == int32(2) {
		goto L26
	} else {
		goto L27
	}
L11:
	;
	if v100 == int32(2) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v113 = int32(3)
	v114 = int32(1)
	v115 = v100 + v114
	if v114<<(uint(v115)%32)&int32(131) != 0 {
		goto L20
	} else {
		goto L21
	}
L14:
	;
	v108 = int32(1)
	goto L16
L15:
	;
	v108 = int32(3)
	goto L16
L16:
	;
	if v100 != int32(1) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v112 = v108
	goto L19
L18:
	;
	v112 = int32(0)
	goto L19
L19:
	;
	v132 = v112
	goto L10
L20:
	;
	v123 = base.B2i32(base.Ui32(v115) <= base.Ui32(int32(7)))
	goto L22
L21:
	;
	v123 = int32(0)
	goto L22
L22:
	;
	if v123 != 0 {
		v132 = v113
		goto L10
	} else {
		goto L23
	}
L23:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v35, int32(0), int32(1478), int32(8547804))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	return int32(0)
L25:
	;
	v132 = v113
	goto L10
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 148, 4))) = int32(1)
	v139 = int32(0)
	goto L28
L27:
	;
	v139 = v132
	goto L28
L28:
	;
	v142 = int32(0)
	v143 = int32(80)
	base.MemoryFill(m, v28+int32(56), v142, v143)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 672, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 588, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 652, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 644, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(40))), 0, 4))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(36))), 0, 4))) = (v149 + v148) * int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(32))), 0, 4))) = v28 + int32(144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4))) = v149 * int32(116)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4))) = v147*v143 + v143
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4))) = v28 + int32(140)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4))) = v28 + int32(136)
	v179 = int32(16)
	v182 = F_my_multi_malloc(m, v179, v28+v179)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L24
	} else {
		goto L30
	}
L29:
	;
	m.G0 = v28 + int32(656)
	return v915
L30:
	;
	if v182 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v915 = int32(128)
	goto L29
L32:
	;
	goto L33
L33:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 136, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 140, 4)))
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 644, 4)))
	if v189 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v906 = int32(0)
	F_my_error(m, int32(1904), v906, v906)
	mBase = m.M
	v909 = m.ExcPending
	if v909 != 0 {
		goto L24
	} else {
		goto L186
	}
L35:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 4)))
	v202 = v192
	v211 = v5
	goto L38
L36:
	;
	goto L37
L37:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
	if v592 != 0 {
		goto L105
	} else {
		goto L106
	}
L38:
	;
	v220 = v188 + v211*int32(116)
	v221 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 2))))
	v223 = v221 & int32(1153)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 42, 2))) = uint16(v223)
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 64, 4)))
	if v225 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L37
L40:
	;
	v227 = v225
	goto L42
L41:
	;
	v227 = int32(1)
	goto L42
L42:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 44, 1))) = uint8(v227)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 28, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 46, 2))) = uint16(v229)
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4))) = v231
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 16, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 40, 2))) = uint16(v233)
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 16, 4)))
	if v236 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v237 = int32(0)
	v244 = v237
	v250 = int32(12)
	v256 = v237
	goto L46
L44:
	;
	v536 = int32(0)
	goto L45
L45:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 144, 4))) = v556 + v536*int32(24)
	v564 = v211 + int32(1)
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 644, 4)))
	if base.Ui32(v564) < base.Ui32(v565) {
		v202 = v202 + int32(120)
		v211 = v564
		goto L38
	} else {
		goto L104
	}
L46:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 72, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266+v250-int32(12))), 0, 4)))
	v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 100, 2))))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+v271<<(uint(int32(2))%32))), 0, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 124, 4)))
	if v276 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v536 = v529
	goto L45
L48:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 216, 4)))
	v310 = m.T0[v309].(func(*base.Module, int32) int32)(m, v270)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L24
	} else {
		goto L59
	}
L49:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 4, 4)))
	if v279 == int32(1) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 136, 4)))
	F_my_free(m, v282)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L24
	} else {
		goto L51
	}
L51:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 733, 1))))
	if v286 != int32(1) {
		goto L34
	} else {
		goto L52
	}
L52:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 484, 4)))
	v292 = m.T0[v291].(func(*base.Module, int32) int32)(m, v289)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L24
	} else {
		goto L53
	}
L53:
	;
	if base.Ui32(v292) <= base.Ui32(int32(3072)) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 484, 4)))
	v298 = m.T0[v297].(func(*base.Module, int32) int32)(m, v289)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L24
	} else {
		goto L57
	}
L55:
	;
	v301 = int32(3072)
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4))) = v301
	F_my_error(m, int32(1071), int32(0), v28)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L24
	} else {
		goto L58
	}
L57:
	;
	v301 = v298
	goto L56
L58:
	;
	v915 = int32(179)
	goto L29
L59:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 72, 4)))
	v320 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316+v250+int32(12))), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312+v244+int32(14))), 0, 2))) = uint16(v320)
	if v146&int32(2) == int32(0) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+v244+int32(20))), 0, 1))) = uint8(v310)
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 72, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399+v250-int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395+v244+int32(4))), 0, 4))) = v403
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 72, 4)))
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v250)), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405+v244+int32(16))), 0, 2))) = uint16(v411)
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	v417 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413+v244+int32(23))), 0, 1))) = uint8(v417)
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419+v244+int32(22))), 0, 1))) = uint8(v417)
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425+v244+int32(12))), 0, 2))) = uint16(v417)
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 444, 4)))
	v433 = m.T0[v432].(func(*base.Module, int32) int32)(m, v270)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L24
	} else {
		goto L87
	}
L61:
	;
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))))
	if v324&int32(38) == int32(0) {
		goto L60
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 72, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329+v250)), 0, 4)))
	if base.Ui32(v331) < base.Ui32(int32(9)) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L63
L65:
	;
	if v256 != 0 {
		goto L60
	} else {
		goto L82
	}
L66:
	;
	switch v310 - int32(1) {
	case 0, 6:
		goto L67
	case 1:
		goto L68
	default:
		goto L65
	}
L67:
	;
	if v256 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 212, 4)))
	v338 = m.T0[v337].(func(*base.Module, int32) int32)(m, v270)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L24
	} else {
		goto L69
	}
L69:
	;
	if v338 != 0 {
		goto L65
	} else {
		goto L70
	}
L70:
	;
	goto L67
L71:
	;
	v342 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 42, 2))))
	v344 = v342 | int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 42, 2))) = uint16(v344)
	goto L73
L72:
	;
	goto L73
L73:
	;
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 96, 1))))
	if v346&int32(64) != 0 {
		goto L60
	} else {
		goto L74
	}
L74:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 240, 4)))
	v351 = m.T0[v350].(func(*base.Module, int32) int32)(m, v270)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L24
	} else {
		goto L76
	}
L75:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	v374 = v371 + v244 + int32(14)
	v375 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 2))))
	v377 = v375 | int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 2))) = uint16(v377)
	goto L60
L76:
	;
	if v351 == int32(254) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 240, 4)))
	v357 = m.T0[v356].(func(*base.Module, int32) int32)(m, v270)
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L24
	} else {
		goto L78
	}
L78:
	;
	if v357 == int32(253) {
		goto L75
	} else {
		goto L79
	}
L79:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 72, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361+v250)), 0, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 304, 4)))
	v366 = m.T0[v365].(func(*base.Module, int32) int32)(m, v270)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L24
	} else {
		goto L80
	}
L80:
	;
	if v363-v366 < int32(4) {
		goto L60
	} else {
		goto L81
	}
L81:
	;
	goto L75
L82:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 1))))
	if v379&int32(1) != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 12, 4)))
	if base.Ui32(v382) < base.Ui32(int32(17)) {
		goto L60
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v385 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 42, 2))))
	v387 = v385 | int32(32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 42, 2))) = uint16(v387)
	goto L60
L86:
	;
	goto L85
L87:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435+v244+int32(18))), 0, 2))) = uint16(v439)
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 8, 4)))
	if v441 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459+v244+int32(8))), 0, 4))) = v458
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 240, 4)))
	v466 = m.T0[v465].(func(*base.Module, int32) int32)(m, v270)
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L24
	} else {
		goto L94
	}
L89:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 102, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442+v244+int32(21))), 0, 1))) = uint8(v446)
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 8, 4)))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v458 = v448 - v449
	goto L88
L90:
	;
	goto L91
L91:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	v455 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451+v244+int32(21))), 0, 1))) = uint8(v455)
	v458 = v455
	goto L88
L92:
	;
	v528 = v256 + int32(1)
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 16, 4)))
	if base.Ui32(v528) < base.Ui32(v529) {
		v244 = v244 + int32(24)
		v250 = v250 + int32(28)
		v256 = v528
		goto L46
	} else {
		goto L103
	}
L93:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 240, 4)))
	v497 = m.T0[v496].(func(*base.Module, int32) int32)(m, v270)
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L24
	} else {
		goto L101
	}
L94:
	;
	if v466 != int32(252) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 240, 4)))
	v472 = m.T0[v471].(func(*base.Module, int32) int32)(m, v270)
	mBase = m.M
	v473 = m.ExcPending
	if v473 != 0 {
		goto L24
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	v479 = v476 + v244 + int32(14)
	v480 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 2))))
	v482 = v480 | int32(32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 2))) = uint16(v482)
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 152, 4)))
	v486 = m.T0[v485].(func(*base.Module, int32) int32)(m, v270)
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		goto L24
	} else {
		goto L100
	}
L98:
	;
	if v472 != int32(255) {
		goto L93
	} else {
		goto L99
	}
L99:
	;
	goto L97
L100:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	v493 = v486 - int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488+v244+int32(22))), 0, 1))) = uint8(v493)
	goto L92
L101:
	;
	if v497 != int32(16) {
		goto L92
	} else {
		goto L102
	}
L102:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 144, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501+v244+int32(23))), 0, 1))) = uint8(v505)
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 140, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507+v244+int32(22))), 0, 1))) = uint8(v511)
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 72, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 136, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v519 = v517 - v518
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513+v244+int32(12))), 0, 2))) = uint16(v519)
	goto L92
L103:
	;
	goto L47
L104:
	;
	goto L39
L105:
	;
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 688, 4)))
	v596 = v188 + v593*int32(116)
	v597 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 42, 2))))
	v599 = v597 | int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 42, 2))) = uint16(v599)
	goto L107
L106:
	;
	goto L107
L107:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 576, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 108, 4))) = v603
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 428, 4)))
	if v605 == int32(0) {
		v776 = v187
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v790 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 408, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 64, 8))) = v790
	v792 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 400, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 8))) = v792
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 692, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 130, 1))) = uint8(base.B2i32(v794 == int32(0)))
	v798 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 416, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 88, 8))) = v790 * v798
	v801 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 60, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 56, 8))) = base.I64_rotl(v801, int64(32))
	v805 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 8))) = v805 - base.I64_extend_i32_u(base.B2i32(v805 != int64(0)))
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 300, 4)))
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 0, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 2))) = uint16(v812)
	v816 = base.I32_div_s(v776-v187, int32(40))
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394480, 0, 4)))
	if v817 != v819 {
		goto L159
	} else {
		goto L160
	}
L109:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v622 = v605
	v623 = int32(0)
	v624 = v187
	goto L110
L110:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v638)), 0, 4)))
	if v639 == int32(0) {
		v776 = v624
		goto L108
	} else {
		goto L112
	}
L111:
	;
	v776 = v761
	goto L108
L112:
	;
	v642 = int32(0)
	v648 = v639
	v649 = v638
	v652 = v642
	v653 = v622
	v659 = v642
	goto L113
L113:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 4, 4)))
	v670 = v669 - v608
	if base.Ui32(v670) < base.Ui32(v623) {
		v681 = v652
		v682 = v653
		v683 = v659
		goto L115
	} else {
		goto L116
	}
L114:
	;
	if v681 == int32(0) {
		v776 = v624
		goto L108
	} else {
		goto L121
	}
L115:
	;
	v685 = v649 + int32(4)
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 0, 4)))
	if v686 != 0 {
		v648 = v686
		v649 = v685
		v652 = v681
		v653 = v682
		v659 = v683
		goto L113
	} else {
		goto L120
	}
L116:
	;
	if base.Ui32(v653) <= base.Ui32(v670) {
		v681 = v652
		v682 = v653
		v683 = v659
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648)), 0, 4)))
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 156, 4)))
	v675 = m.T0[v674].(func(*base.Module, int32) int32)(m, v648)
	mBase = m.M
	v676 = m.ExcPending
	if v676 != 0 {
		goto L24
	} else {
		goto L118
	}
L118:
	;
	if v675 == int32(0) {
		v681 = v652
		v682 = v653
		v683 = v659
		goto L115
	} else {
		goto L119
	}
L119:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v649)), 0, 4)))
	v681 = v679
	v682 = v670
	v683 = v675
	goto L115
L120:
	;
	goto L114
L121:
	;
	v689 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 96, 1))))
	if v689&int32(16) != 0 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 0, 4))) = v745
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 8, 4)))
	if v748 != 0 {
		goto L155
	} else {
		goto L156
	}
L123:
	;
	v745 = int32(4)
	goto L122
L124:
	;
	goto L125
L125:
	;
	v693 = int32(0)
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4)))
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 240, 4)))
	v696 = m.T0[v695].(func(*base.Module, int32) int32)(m, v681)
	mBase = m.M
	v697 = m.ExcPending
	if v697 != 0 {
		goto L24
	} else {
		goto L126
	}
L126:
	;
	if v696 == int32(7) {
		v745 = v693
		goto L122
	} else {
		goto L127
	}
L127:
	;
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4)))
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 240, 4)))
	v702 = m.T0[v701].(func(*base.Module, int32) int32)(m, v681)
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L24
	} else {
		goto L128
	}
L128:
	;
	v705 = base.B2i32(v702 != int32(15))
	if (base.B2i32(v139 == int32(3))|v146)&v705 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	if v702 != int32(15) {
		goto L132
	} else {
		goto L133
	}
L130:
	;
	goto L131
L131:
	;
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4)))
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 212, 4)))
	v714 = m.T0[v713].(func(*base.Module, int32) int32)(m, v681)
	mBase = m.M
	v715 = m.ExcPending
	if v715 != 0 {
		goto L24
	} else {
		goto L135
	}
L132:
	;
	v711 = int32(0)
	goto L134
L133:
	;
	v711 = int32(8)
	goto L134
L134:
	;
	v745 = v711
	goto L122
L135:
	;
	if v714 != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v716 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 96, 1))))
	if v716&int32(2) != 0 {
		v745 = v693
		goto L122
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4)))
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 212, 4)))
	v721 = m.T0[v720].(func(*base.Module, int32) int32)(m, v681)
	mBase = m.M
	v722 = m.ExcPending
	if v722 != 0 {
		goto L24
	} else {
		goto L140
	}
L139:
	;
	goto L138
L140:
	;
	if v721 != 0 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v745 = int32(3)
	goto L122
L142:
	;
	goto L143
L143:
	;
	if base.Ui32(v683) < base.Ui32(int32(4)) {
		v745 = v693
		goto L122
	} else {
		goto L144
	}
L144:
	;
	v726 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 96, 1))))
	if v726&int32(64) != 0 {
		v745 = v693
		goto L122
	} else {
		goto L145
	}
L145:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4)))
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 240, 4)))
	v731 = m.T0[v730].(func(*base.Module, int32) int32)(m, v681)
	mBase = m.M
	v732 = m.ExcPending
	if v732 != 0 {
		goto L24
	} else {
		goto L146
	}
L146:
	;
	if v731 == int32(254) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v745 = int32(1)
	goto L122
L148:
	;
	goto L149
L149:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4)))
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 240, 4)))
	v740 = m.T0[v739].(func(*base.Module, int32) int32)(m, v681)
	mBase = m.M
	v741 = m.ExcPending
	if v741 != 0 {
		goto L24
	} else {
		goto L150
	}
L150:
	;
	if v740 == int32(253) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v744 = int32(1)
	goto L153
L152:
	;
	v744 = int32(2)
	goto L153
L153:
	;
	v745 = v744
	goto L122
L154:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 8, 2))) = uint16(v683)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 14, 2))) = uint16(v757)
	v761 = v624 + int32(40)
	v762 = v682 + v683
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 428, 4)))
	if base.Ui32(v762) < base.Ui32(v763) {
		v622 = v763
		v623 = v762
		v624 = v761
		goto L110
	} else {
		goto L158
	}
L155:
	;
	v749 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 102, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 18, 1))) = uint8(v749)
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 8, 4)))
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v757 = v751 - v752
	goto L154
L156:
	;
	goto L157
L157:
	;
	v754 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 18, 1))) = uint8(v754)
	v757 = v754
	goto L154
L158:
	;
	goto L111
L159:
	;
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v822 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 104, 4))) = uint32(v822)
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 120, 4))) = v824
	goto L161
L160:
	;
	goto L161
L161:
	;
	if v139 == int32(3) {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 148, 4)))
	v833 = base.B2i32(v829 != int32(1))
	goto L164
L163:
	;
	v833 = int32(0)
	goto L164
L164:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 131, 1))) = uint8(v833)
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 128, 4)))
	if v835&int32(1) != 0 {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v838 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 131, 1))) = uint8(v838)
	if v835&int32(128) != 0 {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	v846 = v92
	goto L167
L167:
	;
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 64, 4)))
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 68, 4)))
	v851 = int32(2)
	v864 = v835&int32(16) | (int32(base.Ui32(v31)>>(uint(v851)%32))&int32(8) | (v31<<(uint(int32(1))%32)&v851 | v31&int32(64))) | v846
	v866 = v864 | int32(32)
	v868 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18543076, 0, 1))))
	if v868 != 0 {
		goto L171
	} else {
		goto L172
	}
L168:
	;
	v844 = int32(2116)
	goto L170
L169:
	;
	v844 = int32(68)
	goto L170
L170:
	;
	v846 = v844 | v92
	goto L167
L171:
	;
	v869 = v866
	goto L173
L172:
	;
	v869 = v864
	goto L173
L173:
	;
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 156, 4)))
	if v870 != 0 {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v871 = v864
	goto L176
L175:
	;
	v871 = v869
	goto L176
L176:
	;
	if v870 == int32(2) {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v874 = v866
	goto L179
L178:
	;
	v874 = v871
	goto L179
L179:
	;
	v876 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393536, 0, 1))))
	if v876 != 0 {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394480, 0, 4)))
	v882 = base.B2i32(v877 == v879)
	goto L182
L181:
	;
	v882 = int32(0)
	goto L182
L182:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 132, 1))) = uint8(v882)
	v886 = int32(8951523)
	v889 = F_fn_format(m, v28+int32(144), l1, v886, v886, int32(260))
	mBase = m.M
	v890 = m.ExcPending
	if v890 != 0 {
		goto L24
	} else {
		goto L183
	}
L183:
	;
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 644, 4)))
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 140, 4)))
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 136, 4)))
	v894 = int32(0)
	v898 = F_maria_create(m, v889, v139, v891, v892, v816, v893, v894, v894, v28+int32(56), v874)
	mBase = m.M
	v899 = m.ExcPending
	if v899 != 0 {
		goto L24
	} else {
		goto L184
	}
L184:
	;
	v900 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 136, 4)))
	F_my_free(m, v900)
	mBase = m.M
	v902 = m.ExcPending
	if v902 != 0 {
		goto L24
	} else {
		goto L185
	}
L185:
	;
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v903
	v915 = v898
	goto L29
L186:
	;
	v915 = int32(138)
	goto L29
}
func F__ZN8ha_maria7ft_readEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4)))
	if v4 == int32(0) {
		return int32(-1)
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 852, 4)))
		m.T0[v11].(func(*base.Module, int32, int32))(m, l0, v9)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v16 = int32(27404044)
			v17 = F___pthread_mutex_lock(m, v16)
			mBase = m.M
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 3516, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 3516, 4))) = v20 + int32(1)
			v25 = F___pthread_mutex_unlock(m, v16)
			mBase = m.M
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
			v29 = m.T0[v28].(func(*base.Module, int32, int32) int32)(m, v26, l1)
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				return v29
			}
		}
	}
}
func F__ZN8ha_maria8optimizeEP3THDP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v31 int64
	_ = v31
	var v35 int32
	_ = v35
	var v51 int32
	_ = v51
	var v62 int64
	_ = v62
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v99, v99__h uint64
	_, _ = v99, v99__h
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v124 int32
	_ = v124
	var v125 int64
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(-4)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v14 = F_alloc_root(m, v12, int32(101632))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 == int32(0) {
			v141 = v11
			m.G0 = v9 + int32(16)
			return v141
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
			if v20 == int32(0) {
				v141 = v11
				m.G0 = v9 + int32(16)
				return v141
			} else {
				base.MemoryFill(m, v14, int32(0), int32(101632))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2864, 8))) = int64(1121501860592640)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2856, 8))) = int64(268427264)
				v31 = int64(-1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 592, 8))) = v31
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 8))) = v31
				v35 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 100863, 1))) = uint8(v35)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 100852, 4))) = int32(52)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 100844, 4))) = int32(335593472)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2872, 4))) = int32(16)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2848, 8))) = int64(268434432)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 101556, 4))) = v35
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 100836, 4))) = int32(1024)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 8))) = int64(9223372036854775807)
				v51 = F__my_thread_var(m)
				mBase = m.M
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 101628, 4))) = int32(65536)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 584, 8))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 101544, 4))) = v51 + int32(108)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = int32(8613245)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = l1
				v62 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2808, 8))) = v62 | int64(46401536)
				v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543572, 0, 4)))
				v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543608, 0, 4)))
				v71 = m.T0[v70].(func(*base.Module, int32, int32) int32)(m, l1, v68)
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					return int32(0)
				} else {
					v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2848, 8))) = v73
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
					if v77 == int32(0) {
						v80 = int32(0)
						v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7196, 1))))
						if v81&int32(1) == v80 {
							v93 = v80
						} else {
							v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7480, 1))))
							if v87 != int32(1) {
								v93 = int32(0)
							} else {
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
								v93 = base.B2i32(v90 == int32(0))
							}
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7496, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7484, 4))) = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7481, 1))) = uint8(v93)
						v99, v99__h = 0x0, 0x0
						base.Simd_p_v128_store(m, l1, int32(7504), v99, v99__h)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7488, 4))) = int32(1)
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = v103
					} else {
					}
					v107 = F__ZN8ha_maria6repairEP3THDP22st_handler_check_paramb(m, l0, l1, v14, int32(1))
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						return int32(0)
					} else {
						if v107 == int32(0) {
							v132 = int32(0)
							v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
							v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
							if v133 == v134 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
							} else {
							}
							v141 = v132
							m.G0 = v9 + int32(16)
							return v141
						} else {
							v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 100864, 1))))
							if v111 == int32(0) {
								v132 = v107
								v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
								v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
								if v133 == v134 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
								} else {
								}
								v141 = v132
								m.G0 = v9 + int32(16)
								return v141
							} else {
								v114 = m.G1
								v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114+int32(368))), 0, 4)))
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
								v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 8))) = v119
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v118
								F__Z17sql_print_warningPKcz(m, int32(8599705), v9)
								mBase = m.M
								v124 = m.ExcPending
								if v124 != 0 {
									return int32(0)
								} else {
									v125 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2808, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 2808, 8))) = v125 & int64(4294705151)
									v130 = F__ZN8ha_maria6repairEP3THDP22st_handler_check_paramb(m, l0, l1, v14, int32(0))
									mBase = m.M
									v131 = m.ExcPending
									if v131 != 0 {
										return int32(0)
									} else {
										v132 = v130
										v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4)))
										if v133 == v134 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7520, 4))) = int32(0)
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7504, 8))) = int64(0)
										} else {
										}
										v141 = v132
										m.G0 = v9 + int32(16)
										return v141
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
func F__ZN8ha_maria9index_endEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4))) = int32(64)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1196, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1188, 4))) = v2
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1121, 1))) = uint8(v2)
	F__ZN10DsMrr_impl11dsmrr_closeEv(m, l0+int32(1280))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		return int32(0)
	}
}
