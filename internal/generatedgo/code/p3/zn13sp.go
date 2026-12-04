package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13sp_instr_hpop5printEP6String(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	v5 = l1 + int32(4)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v9 = F__ZN13Binary_string11realloc_rawEm(m, v5, v6+int32(14))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		if v9 == int32(0) {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			v17 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v6+int32(13))), 0, 1))) = uint8(v17)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
			base.MemoryCopy(m, v24+v25, int32(8920827), int32(6))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v28 + int32(5)
			v31 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
			v35 = v33 + v34
			v37 = F_longlong10_to_str(m, v31, v35, int32(10))
			mBase = m.M
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v37 - v35 + v39
		} else {
		}
		return
	}
}
func F__ZN13sp_instr_jump8opt_markEP7sp_headP4ListI8sp_instrE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l0)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v12
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v17+int32(1) != v12 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(1)
		} else {
		}
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2352, 4)))
		if base.Ui32(v12) < base.Ui32(v23) {
			v26 = l1 + int32(2348)
			v28 = v8 + int32(12)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
			if base.Ui32(v30) <= base.Ui32(v12) {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4)))
				if v32 == int32(0) {
				} else {
					base.MemoryFill(m, v28, int32(0), v32)
				}
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4)))
				if v37 == int32(0) {
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
					base.MemoryCopy(m, v28, v40+v12*v37, v37)
				}
			}
			v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
			v50 = v49
			v51 = v48
		} else {
			v50 = v12
			v51 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v51
		m.G0 = v8 + int32(16)
		return v50
	}
}
func F__ZN13sp_lex_keeper26validate_lex_and_exec_coreEP3THDPjbP12sp_lex_instr(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v36 int32
	_ = v36
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172, v172__h uint64
	_, _ = v172, v172__h
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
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
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v204 int32
	_ = v204
	var v213 int32
	_ = v213
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v342, v342__h uint64
	_, _ = v342, v342__h
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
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
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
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
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v589 int32
	_ = v589
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v640 int32
	_ = v640
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v653 int32
	_ = v653
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v685 int32
	_ = v685
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v703 int32
	_ = v703
	var v739 int32
	_ = v739
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
	var v781 int32
	_ = v781
	var v782 int64
	_ = v782
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v791 int32
	_ = v791
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v819 int32
	_ = v819
	var v839 int32
	_ = v839
	var v842 int32
	_ = v842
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
	var v859 int32
	_ = v859
	var v864 int32
	_ = v864
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v892 int32
	_ = v892
	var v897 int32
	_ = v897
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v919 int32
	_ = v919
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v940 int32
	_ = v940
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	v6 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(32)
	m.G0 = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v6
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v6)
	v36 = v6
	goto L1
L1:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 56, 4)))
	v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, l4)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 56, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, l4)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L4
	} else {
		goto L12
	}
L4:
	;
	return int32(0)
L5:
	;
	if v49 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 2356, 1))))
	if v54 != int32(1) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 60, 4)))
	m.T0[v58].(func(*base.Module, int32))(m, l4)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L3
L9:
	;
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 60, 4)))
	m.T0[v951].(func(*base.Module, int32))(m, l4)
	mBase = m.M
	v953 = m.ExcPending
	if v953 != 0 {
		goto L4
	} else {
		goto L238
	}
L10:
	;
	m.G0 = v22 + int32(32)
	return v940
L11:
	;
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 204, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 204, 4))) = v875
	v889 = F__ZN13sp_lex_keeper23reset_lex_and_exec_coreEP3THDPjbP8sp_instrb(m, l0, l1, l2, l3, l4, v876)
	mBase = m.M
	v890 = m.ExcPending
	if v890 != 0 {
		goto L4
	} else {
		goto L230
	}
L12:
	;
	if v63 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 556, 4)))
	if v66 == int32(5) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v851 = int32(0)
	v852 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	if v852 != 0 {
		v875 = v851
		v876 = v36
		goto L11
	} else {
		goto L225
	}
L16:
	;
	v69 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 544, 8))) = v69
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 8))) = v69
	v73 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 17, 2))) = uint16(v73)
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 564, 1))))
	if v75 == v73 {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	goto L18
L18:
	;
	v92 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10464, 1))) = uint8(v92)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	if v94 == int32(2) {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	goto L18
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 552, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 536, 8))) = int64(0)
	goto L22
L21:
	;
	goto L22
L22:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 688, 4)))
	v83 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 80, 4))) = v83
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 16, 1))) = uint8(v83)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 560, 4)))
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 564, 1))))
	if v89 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v90 = v87
	goto L25
L24:
	;
	v90 = v83
	goto L25
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 556, 4))) = v90
	goto L19
L26:
	;
	F__ZN3THD12reset_killedEv(m, l1)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L4
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v99 = m.G1
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+int32(368))), 0, 4)))
	goto L30
L29:
	;
	goto L28
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = int32(0)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	if v106 != int32(1) {
		v151 = v105
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 12, 4)))
	v154 = int32(0)
	v156 = m.G0
	v158 = v156 - int32(240)
	m.G0 = v158
	v161 = l4 + int32(60)
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 76, 1))))
	if v164 == int32(1) {
		goto L50
	} else {
		goto L51
	}
L32:
	;
	if v105 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v151 = int32(0)
	goto L31
L34:
	;
	goto L35
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4396, 4))) = int32(0)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__Z7lex_endP3LEX(m, v114)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L4
	} else {
		goto L36
	}
L36:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 12, 4)))
	v120 = m.T0[v119].(func(*base.Module, int32) int32)(m, v117)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L4
	} else {
		goto L38
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(0)
	v151 = v148
	goto L31
L38:
	;
	if v120 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v124 != 0 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	goto L41
L41:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4812, 4)))
	F__Z13cleanup_itemsP4Item(m, v141)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L4
	} else {
		goto L49
	}
L42:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4)))
	m.T0[v126].(func(*base.Module, int32))(m, v124)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L4
	} else {
		goto L45
	}
L43:
	;
	v131 = int32(0)
	goto L44
L44:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v131 == v132 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v131 = v129
	goto L44
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = int32(0)
	goto L48
L47:
	;
	goto L48
L48:
	;
	v136 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v136)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v136
	v148 = v136
	goto L37
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4812, 4))) = int32(0)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v148 = v146
	goto L37
L50:
	;
	v167 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 76, 1))) = uint8(v167)
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 60, 4)))
	F_my_free(m, v169)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L4
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v172, v172__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v161, int32(0), v172, v172__h)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 64, 4)))
	m.T0[v176].(func(*base.Module, int32, int32))(m, l4, l4+int32(56))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L4
	} else {
		goto L54
	}
L53:
	;
	goto L52
L54:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 64, 4)))
	if v179 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	m.G0 = v158 + int32(240)
	if v819 == int32(0) {
		goto L219
	} else {
		goto L220
	}
L56:
	;
	v182 = int32(0)
	F_my_error(m, int32(1105), v182, v182)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L4
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 80, 4)))
	if v188 != 0 {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v819 = v182
	goto L55
L60:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 188, 4)))
	v191 = v190
	goto L62
L61:
	;
	v191 = v154
	goto L62
L62:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 76, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 24, 4)))
	v195 = m.T0[v194].(func(*base.Module, int32) int32)(m, v192)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L4
	} else {
		goto L63
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 236, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 228, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 232, 4))) = v158 + int32(228)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if v204 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v213 = v204
	goto L67
L65:
	;
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(0)
	if v195 == int32(5) {
		goto L88
	} else {
		goto L89
	}
L67:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 24, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 268, 4)))
	v227 = m.T0[v226].(func(*base.Module, int32) int32)(m, v213)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L4
	} else {
		goto L71
	}
L68:
	;
	goto L66
L69:
	;
	if v224 != 0 {
		v213 = v224
		goto L67
	} else {
		goto L87
	}
L70:
	;
	if v234 == int32(0) {
		goto L69
	} else {
		goto L83
	}
L71:
	;
	if v227 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	goto L75
L73:
	;
	goto L74
L74:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 36, 4)))
	m.T0[v243].(func(*base.Module, int32))(m, v213)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L4
	} else {
		goto L81
	}
L75:
	;
	v229 = m.G1
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+int32(372))), 0, 4)))
	goto L78
L77:
	;
	m.ExcPending = 0
	m.G0 = v158
	F__ZSt9terminatev(m)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L4
	} else {
		goto L80
	}
L78:
	;
	v234 = F_thd_alloc(m, v232, int32(8))
	mBase = m.M
	v235 = m.ExcPending
	if v235 != 0 {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	goto L70
L80:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L81:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 4, 4)))
	m.T0[v247].(func(*base.Module, int32))(m, v213)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L4
	} else {
		goto L82
	}
L82:
	;
	goto L69
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4))) = v213
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4))) = v253
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 232, 4)))
	if v255 == v158+int32(228) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 232, 4))) = v234
	goto L86
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 228, 4))) = v234
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 236, 4))) = v261 + int32(1)
	goto L69
L87:
	;
	goto L68
L88:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 80, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 88, 4))) = l4 + int32(84)
	goto L90
L89:
	;
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 208, 4))) = int32(16782440)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 92, 4)))
	if v298 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414876, 0, 4)))
	v315 = int32(8192)
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v314, v312, v315, v315, int32(0))
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L4
	} else {
		goto L98
	}
L92:
	;
	v301 = int32(36)
	v304 = F_alloc_root(m, v153+v301, v301)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L4
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	F_free_root(m, v298, int32(0))
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L4
	} else {
		goto L97
	}
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 92, 4))) = v304
	if v304 != 0 {
		v312 = v304
		goto L91
	} else {
		goto L96
	}
L96:
	;
	v819 = int32(0)
	goto L55
L97:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 92, 4)))
	v312 = v311
	goto L91
L98:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v320
	v323 = v158 + int32(208)
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 8, 4))) = v324
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 4, 4))) = v326
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 12, 4))) = v328
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v330
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v332
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v334
	goto L99
L99:
	;
	v336 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v336
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 136, 8))) = int64(0)
	v341 = v158 + int32(144)
	v342, v342__h = 0x0, 0x0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 48, 4))) = v336
	base.Simd_p_v128_store(m, v341, int32(32), v342, v342__h)
	base.Simd_p_v128_store(m, v341, int32(16), v342, v342__h)
	base.Simd_p_v128_store(m, v341, v336, v342, v342__h)
	goto L100
L100:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 196, 8))) = int64(12884901889)
	v355 = v158 + int32(136)
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 64, 4)))
	goto L102
L101:
	;
	F__ZN10Yacc_stateD2Ev(m, v355)
	mBase = m.M
	v813 = m.ExcPending
	if v813 != 0 {
		goto L4
	} else {
		goto L218
	}
L102:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 60, 4)))
	if v357 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L103:
	;
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v392
	if v739 != 0 {
		goto L215
	} else {
		goto L216
	}
L104:
	;
	v781 = int32(m.ExcTag)
	v782 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v158
	F__ZN10Yacc_stateD2Ev(m, v355)
	mBase = m.M
	v786 = m.ExcPending
	if v786 != 0 {
		goto L4
	} else {
		goto L214
	}
L105:
	;
	v386 = F__ZN16Lex_input_stream4initEP3THDPcm(m, v158+int32(20), l1, v382, v381)
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L104
	} else {
		goto L119
	}
L106:
	;
	v381 = v356
	v382 = int32(8953159)
	goto L105
L107:
	;
	goto L108
L108:
	;
	v361 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 76, 1))))
	if v361 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356+v357)), 0, 1))))
	if v365 == int32(0) {
		v381 = v356
		v382 = v357
		goto L105
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 68, 4)))
	if base.Ui32(v368) <= base.Ui32(v356) {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	goto L111
L113:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 64, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 60, 4)))
	v381 = v379
	v382 = v380
	goto L105
L114:
	;
	v372 = F__ZN13Binary_string11realloc_rawEm(m, v161, v356+int32(1))
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L104
	} else {
		goto L117
	}
L115:
	;
	v375 = v357
	goto L116
L116:
	;
	v377 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375+v356)), 0, 1))) = uint8(v377)
	goto L113
L117:
	;
	if v372 != 0 {
		goto L113
	} else {
		goto L118
	}
L118:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v375 = v374
	goto L116
L119:
	;
	if v386 != 0 {
		v811 = int32(0)
		goto L101
	} else {
		goto L120
	}
L120:
	;
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 104, 1))))
	v390 = v388 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 104, 1))) = uint8(v390)
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	if v151 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 4396, 4))) = v153
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 4444, 4))) = v472
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10180, 4)))
	v475 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10180, 4))) = v475
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10132, 4))) = v475
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 224, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 60, 4)))
	if v481 == v475 {
		goto L146
	} else {
		goto L147
	}
L122:
	;
	v429 = F__ZN3LEXC2Ev(m, v397)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L104
	} else {
		goto L138
	}
L123:
	;
	goto L126
L124:
	;
	goto L125
L125:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 12, 4)))
	v407 = m.T0[v406].(func(*base.Module, int32) int32)(m, v151)
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L104
	} else {
		goto L131
	}
L126:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v397 = F_alloc_root(m, v395, int32(4808))
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	m.ExcPending = 0
	m.G0 = v158
	F__ZSt9terminatev(m)
	mBase = m.M
	v404 = m.ExcPending
	if v404 != 0 {
		goto L104
	} else {
		goto L130
	}
L129:
	;
	goto L122
L130:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L131:
	;
	if v298 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	F__ZN11Query_arena10free_itemsEv(m, v407+int32(4808))
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L104
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	v415 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 4812, 4))) = v415
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 4816, 4))) = v418
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 8, 4)))
	v422 = m.T0[v421].(func(*base.Module, int32) int32)(m, v407)
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L104
	} else {
		goto L136
	}
L135:
	;
	goto L134
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 8, 4))) = v418
	F__Z9lex_startP3THD(m, l1)
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L104
	} else {
		goto L137
	}
L137:
	;
	v467 = v415
	v468 = v407 + int32(4812)
	goto L121
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 0, 4))) = int32(16829072)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v429
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 236, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 4800, 4))) = v434
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 228, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 4792, 4))) = v436
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 4804, 4))) = v436
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 232, 4)))
	if v434 != 0 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v442 = v439
	goto L141
L140:
	;
	v442 = v429 + int32(4792)
	goto L141
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 4796, 4))) = v442
	F__Z9lex_startP3THD(m, l1)
	mBase = m.M
	v445 = m.ExcPending
	if v445 != 0 {
		goto L104
	} else {
		goto L142
	}
L142:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 76, 4)))
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 24, 4)))
	v449 = m.T0[v448].(func(*base.Module, int32) int32)(m, v446)
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L104
	} else {
		goto L143
	}
L143:
	;
	if v449 != int32(5) {
		v467 = v429
		v468 = v154
		goto L121
	} else {
		goto L144
	}
L144:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 12, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 2500, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 4488, 4))) = v457
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 12, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 2500, 4)))
	v463 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 160, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 4492, 1))) = uint8(v463)
	v467 = v429
	v468 = v154
	goto L121
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 224, 4))) = v505
	v508 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16544, 1))) = uint8(v508)
	v514 = F__Z9parse_sqlP3THDP12Parser_stateP19Object_creation_ctxb(m, l1, v158+int32(20), int32(0))
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L104
	} else {
		goto L159
	}
L146:
	;
	v505 = int32(8953159)
	goto L145
L147:
	;
	goto L148
L148:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 64, 4)))
	v486 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 76, 1))))
	if v486 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481+v485)), 0, 1))))
	if v490 == int32(0) {
		v505 = v481
		goto L145
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 68, 4)))
	if base.Ui32(v493) <= base.Ui32(v485) {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	goto L151
L153:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v505 = v504
	goto L145
L154:
	;
	v497 = F__ZN13Binary_string11realloc_rawEm(m, v161, v485+int32(1))
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L104
	} else {
		goto L157
	}
L155:
	;
	v500 = v481
	goto L156
L156:
	;
	v502 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500+v485)), 0, 1))) = uint8(v502)
	goto L153
L157:
	;
	if v497 != 0 {
		goto L153
	} else {
		goto L158
	}
L158:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v500 = v499
	goto L156
L159:
	;
	v516 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16544, 1))) = uint8(v516)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 224, 4))) = v480
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10180, 4))) = v474
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10132, 4))) = v477
	if v514 == v516 {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v524 = int32(0)
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 4, 4)))
	switch v526 - int32(1) {
	case 0, 4, 5, 29, 39, 40:
		goto L167
	case 1, 2, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 33, 34, 35, 36, 37, 38, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69:
		v535 = v524
		goto L164
	case 3, 71:
		goto L166
	case 6, 70:
		goto L165
	case 31:
		goto L169
	default:
		goto L168
	}
L161:
	;
	v739 = v508
	goto L162
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = int32(16782440)
	v749 = v158 + int32(208)
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 8, 4))) = v750
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4))) = v752
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 12, 4))) = v754
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v756
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v758
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v760
	goto L213
L163:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 72, 4)))
	m.T0[v569].(func(*base.Module, int32, int32))(m, l4, v567)
	mBase = m.M
	v571 = m.ExcPending
	if v571 != 0 {
		goto L104
	} else {
		goto L188
	}
L164:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 4080, 4)))
	switch v536 - int32(1) {
	case 0:
		goto L172
	case 1:
		goto L173
	default:
		v543 = v535
		goto L171
	}
L165:
	;
	v535 = int32(4)
	goto L164
L166:
	;
	v535 = int32(2)
	goto L164
L167:
	;
	v535 = int32(1)
	goto L164
L168:
	;
	if v526 != int32(147) {
		v535 = v524
		goto L164
	} else {
		goto L170
	}
L169:
	;
	v535 = int32(7)
	goto L164
L170:
	;
	goto L167
L171:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 4732, 4)))
	if v544 == int32(0) {
		v553 = v543
		goto L174
	} else {
		goto L175
	}
L172:
	;
	v543 = v535 | int32(4)
	goto L171
L173:
	;
	v543 = v535 | int32(2)
	goto L171
L174:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 132, 4)))
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 324, 4)))
	if v555 != 0 {
		goto L179
	} else {
		goto L180
	}
L175:
	;
	switch v526 - int32(4) {
	case 0, 3:
		goto L176
	case 1, 2:
		v553 = v543
		goto L174
	default:
		goto L177
	}
L176:
	;
	v553 = v543 | int32(1)
	goto L174
L177:
	;
	if v526 != int32(40) {
		v553 = v543
		goto L174
	} else {
		goto L178
	}
L178:
	;
	goto L176
L179:
	;
	v556 = v555
	goto L182
L180:
	;
	goto L181
L181:
	;
	goto L163
L182:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 556, 4)))
	if int32(7) <= v559 {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	goto L181
L184:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 732, 1))) = uint8(v553)
	goto L186
L185:
	;
	goto L186
L186:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 4)))
	if v563 != 0 {
		v556 = v563
		goto L182
	} else {
		goto L187
	}
L187:
	;
	goto L183
L188:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 76, 4)))
	v574 = m.T0[v573].(func(*base.Module, int32, int32) int32)(m, l4, l1)
	mBase = m.M
	v575 = m.ExcPending
	if v575 != 0 {
		goto L104
	} else {
		goto L189
	}
L189:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 76, 4)))
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 4)))
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 24, 4)))
	v579 = m.T0[v578].(func(*base.Module, int32) int32)(m, v576)
	mBase = m.M
	v580 = m.ExcPending
	if v580 != 0 {
		goto L104
	} else {
		goto L191
	}
L190:
	;
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v468 != 0 {
		goto L206
	} else {
		goto L207
	}
L191:
	;
	if v579 != int32(5) {
		goto L190
	} else {
		goto L192
	}
L192:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 2508, 4)))
	if v583 != 0 {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v589 = v583
	goto L196
L194:
	;
	goto L195
L195:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 2504, 4)))
	if v640 == int32(0) {
		goto L190
	} else {
		goto L204
	}
L196:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 2500, 4)))
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 0, 4)))
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 48, 4)))
	F__ZN18Item_trigger_field11setup_fieldEP3THDP5TABLEP13st_grant_info(m, v589, l1, v605, v603+int32(80))
	mBase = m.M
	v609 = m.ExcPending
	if v609 != 0 {
		goto L104
	} else {
		goto L198
	}
L197:
	;
	goto L195
L198:
	;
	v610 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 68, 1))))
	if v610&int32(4) == int32(0) {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 4)))
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 44, 4)))
	v618 = m.T0[v617].(func(*base.Module, int32, int32, int32) int32)(m, v589, l1, int32(0))
	mBase = m.M
	v619 = m.ExcPending
	if v619 != 0 {
		goto L104
	} else {
		goto L202
	}
L200:
	;
	goto L201
L201:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 184, 4)))
	if v620 != 0 {
		v589 = v620
		goto L196
	} else {
		goto L203
	}
L202:
	;
	goto L201
L203:
	;
	goto L197
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 80, 4))) = v640
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 2508, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4))) = v644
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 2512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 88, 4))) = v646
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 2512, 4))) = v153 + int32(2508)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 2504, 8))) = int64(0)
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 188, 4))) = v191
	goto L190
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = int32(0)
	v739 = v574
	goto L162
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4))) = v674
	goto L205
L207:
	;
	goto L208
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v674
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 4792, 4)))
	if v677 == int32(18586424) {
		goto L205
	} else {
		goto L209
	}
L209:
	;
	v685 = v677
	goto L210
L210:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v700
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 24, 4))) = v699
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 0, 4)))
	if v703 != int32(18586424) {
		v685 = v703
		goto L210
	} else {
		goto L212
	}
L211:
	;
	goto L205
L212:
	;
	goto L211
L213:
	;
	goto L103
L214:
	;
	{
		m.ExcTag = uint32(v781)
		m.ExcVals[0] = uint64(v782)
		m.ExcPending = 1
	}
	goto L4
L215:
	;
	v791 = int32(0)
	goto L217
L216:
	;
	v791 = v788
	goto L217
L217:
	;
	v811 = v791
	goto L101
L218:
	;
	v819 = v811
	goto L55
L219:
	;
	v940 = int32(1)
	goto L10
L220:
	;
	goto L221
L221:
	;
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v839 == int32(0) {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v842 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))) = uint8(v842)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v819
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 4057, 1))) = uint8(v842)
	goto L224
L223:
	;
	goto L224
L224:
	;
	v847 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v847)
	v875 = int32(0)
	v876 = v847
	goto L11
L225:
	;
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 4, 4)))
	if v854 != int32(162) {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854<<(uint(int32(2))%32))), 27475920, 4)))
	if v859&int32(32) == int32(0) {
		v875 = v851
		v876 = v36
		goto L11
	} else {
		goto L229
	}
L227:
	;
	goto L228
L228:
	;
	v864 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v864)
	v875 = v22 + int32(4)
	v876 = v36
	goto L11
L229:
	;
	goto L228
L230:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 204, 4))) = v887
	v892 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v892)
	if v889 == v892 {
		v940 = v892
		goto L10
	} else {
		goto L231
	}
L231:
	;
	v897 = int32(1)
	if v875 == int32(0) {
		v940 = v897
		goto L10
	} else {
		goto L232
	}
L232:
	;
	v900 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10448, 1))))
	if v900 != 0 {
		v940 = v897
		goto L10
	} else {
		goto L233
	}
L233:
	;
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	if v901 != 0 {
		v940 = v897
		goto L10
	} else {
		goto L234
	}
L234:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 8, 4)))
	if v903 != int32(1615) {
		v940 = v897
		goto L10
	} else {
		goto L235
	}
L235:
	;
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875)), 4, 4)))
	if v906 < int32(4) {
		goto L9
	} else {
		goto L236
	}
L236:
	;
	v909 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 1))) = uint8(v909)
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v911
	v913 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4))) = v913
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 8))) = int64(8589936207)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 17, 1))) = uint8(v913)
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 688, 4)))
	v925 = F__ZN12Warning_info12push_warningEP3THDPK22Sql_condition_identityPKcm(m, v919, l1, v22+int32(12), v902+int32(18), v913)
	mBase = m.M
	v926 = m.ExcPending
	if v926 != 0 {
		goto L4
	} else {
		goto L237
	}
L237:
	;
	v940 = v897
	goto L10
L238:
	;
	v36 = v876
	goto L1
}
