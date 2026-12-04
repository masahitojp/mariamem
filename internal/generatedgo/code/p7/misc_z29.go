package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z29decimal_to_datetime_with_warnP3THDPK10my_decimalP13st_mysql_time11date_mode_tPK11TABLE_SHAREPKc(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int64
	_ = v40
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	v7 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(560)
	m.G0 = v12
	if l4 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 352, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 344, 4)))
		v16 = v15
		v17 = v14
	} else {
		v16 = v7
		v17 = v7
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4))) = l0
	v24 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 532, 4))) = v24
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 524, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 1))) = uint8(v24)
	if l1 == v24 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(-2)
		v96 = int32(1)
		m.G0 = v12 + int32(560)
		return v96
	} else {
		F__ZN8Temporal17make_from_decimalEP3THDPNS_4WarnEPK10my_decimal11date_mode_t(m, l2, l0, v12+int32(12), l1, l3)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			v39 = int32(m.ExcTag)
			v40 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v12
			F__ZN8Temporal9Warn_pushD2Ev(m, v12+int32(12))
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
			} else {
				{
					m.ExcTag = uint32(v39)
					m.ExcVals[0] = uint64(v40)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
			v52 = base.B2i32(v50 == int32(-2))
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 524, 4)))
			if v53 == int32(0) {
				v96 = v52
				m.G0 = v12 + int32(560)
				return v96
			} else {
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 548, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 544, 4)))
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 540, 4)))
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 536, 4)))
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 552, 4)))
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 32, 4)))
				if int32(0) <= v61 {
					if v61 == int32(2) {
						v68 = int32(8635969)
					} else {
						v68 = int32(8634795)
					}
					if v61 != 0 {
						v70 = v68
					} else {
						v70 = int32(8623537)
					}
					v81 = v70
				} else {
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 556, 4)))
					if v72&int32(24) != 0 {
						v81 = int32(8577824)
					} else {
						if v72&int32(4) != 0 {
							v79 = int32(8635969)
						} else {
							v79 = int32(8634795)
						}
						v81 = v79
					}
				}
				F__ZN8Temporal24push_conversion_warningsEP3THDbiPKcS3_S3_S3_S3_(m, v59, int32(base.Ui32(v61)>>(uint(int32(31))%32)), v53, v81, v58, v57, v56, v12+int32(12))
				mBase = m.M
				v87 = m.ExcPending
				if v87 != 0 {
					m.ExcPending = 0
					m.G0 = v12
					F__ZSt9terminatev(m)
					mBase = m.M
					v93 = m.ExcPending
					if v93 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v96 = v52
					m.G0 = v12 + int32(560)
					return v96
				}
			}
		}
	}
}
func F__Z29mysqld_show_create_get_fieldsP3THDP10TABLE_LISTP4ListI4ItemEP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int64
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v196 int32
	_ = v196
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v231 int32
	_ = v231
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int64
	_ = v285
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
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
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int64
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int64
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int64
	_ = v392
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int64
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int64
	_ = v409
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int64
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v472 int32
	_ = v472
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v521 int64
	_ = v521
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v649 int32
	_ = v649
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v710 int32
	_ = v710
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v768 int32
	_ = v768
	var v774 int32
	_ = v774
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v802 int32
	_ = v802
	var v805 int32
	_ = v805
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v828 int32
	_ = v828
	var v834 int32
	_ = v834
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v862 int32
	_ = v862
	var v865 int32
	_ = v865
	var v866 int32
	_ = v866
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v901 int32
	_ = v901
	v15 = m.G0
	v17 = v15 - int32(576)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 564, 4))) = l1
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2624, 4)))
	if v22 == int32(3) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v17 + int32(576)
	return v901
L2:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4162, 1))))
	v36 = v34 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4162, 1))) = uint8(v36)
	v38 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 556, 4))) = v38
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 1))) = uint8(v38)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = int32(16837668)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4))) = l1
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 308, 4)))
	if v47 != 0 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 616, 4))) = int32(2)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v28 = F__ZN3THD21open_temporary_tablesEP10TABLE_LIST(m, l0, l1)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	if v28 != 0 {
		v901 = int32(1)
		goto L1
	} else {
		goto L8
	}
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 504, 8))) = int64(140523583)
	goto L2
L9:
	;
	v49 = v47
	goto L11
L10:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	v49 = v48
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4))) = v49
	v52 = v17 + int32(24)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	if v54 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 568, 4))) = int32(16771120)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v69 = F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy(m, l0, v59+int32(3528), v17+int32(564), v17+int32(560), int32(1024), v17+int32(568))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L6
	} else {
		goto L18
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v54
	goto L15
L14:
	;
	goto L15
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v52
	goto L12
L16:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 564, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2624, 4)))
	switch v93 - int32(2) {
	case 0:
		goto L31
	case 1:
		goto L32
	default:
		goto L30
	}
L17:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v83 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L18:
	;
	if v69 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v74 = F__Z20mysql_handle_derivedP3LEXj(m, v21, int32(3))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L6
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v80
	goto L25
L22:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10680, 4))) = v77
	goto L23
L23:
	;
	if v74 != 0 {
		goto L17
	} else {
		goto L24
	}
L24:
	;
	goto L16
L25:
	;
	goto L17
L26:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 556, 4)))
	if v87 != int32(5) {
		goto L16
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v901 = int32(1)
	goto L1
L29:
	;
	goto L28
L30:
	;
	v125 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v125
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 244, 4)))
	if v127 == v125 {
		goto L43
	} else {
		goto L44
	}
L31:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 148, 4)))
	if v108 != 0 {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 244, 4)))
	if v96 != 0 {
		goto L30
	} else {
		goto L33
	}
L33:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = int32(8722237)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v97
	F_my_error(m, int32(1347), int32(0), v17)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L6
	} else {
		goto L34
	}
L34:
	;
	v901 = int32(1)
	goto L1
L35:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 548, 4)))
	if v110 == int32(2) {
		goto L30
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v114
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v113
	F_my_error(m, int32(4089), int32(0), v17+int32(16))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L6
	} else {
		goto L39
	}
L38:
	;
	goto L37
L39:
	;
	v901 = int32(1)
	goto L1
L40:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 564, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 244, 4)))
	if v550 != 0 {
		goto L189
	} else {
		goto L190
	}
L41:
	;
	v482 = F__ZN6String6appendEPKcm(m, l3, int32(8927713), int32(7))
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L6
	} else {
		goto L166
	}
L42:
	;
	v464 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 1))) = uint8(v464)
	v472 = v456
	goto L41
L43:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 2624, 4)))
	if v282 == int32(2) {
		goto L94
	} else {
		goto L95
	}
L44:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 704, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v131
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 244, 4)))
	if v133 == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v139 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v217 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 621, 1))) = uint8(v217)
	v219 = int32(0)
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4)))
	if v221 == v219 {
		v472 = v219
		goto L41
	} else {
		goto L73
	}
L47:
	;
	v182 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 621, 1))) = uint8(v182)
	v184 = int32(0)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 8, 4)))
	if v186 == v184 {
		v472 = v184
		goto L41
	} else {
		goto L62
	}
L48:
	;
	v179 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 621, 1))) = uint8(v179)
	v472 = int32(1)
	goto L41
L49:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 384, 4)))
	if v142 != v143 {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	if v142 == int32(0) {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 380, 4)))
	v148 = int32(0)
	if v142 == v148 {
		v172 = v148
		goto L53
	} else {
		goto L54
	}
L52:
	;
	if v172 == int32(0) {
		goto L46
	} else {
		goto L61
	}
L53:
	;
	goto L52
L54:
	;
	v153 = v139
	v154 = v147
	v155 = v142
	goto L55
L55:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
	v160 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	if v159 == v160 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v172 = v159 - v160
	goto L53
L57:
	;
	v162 = int32(1)
	v167 = v155 - v162
	if v167 != 0 {
		v153 = v153 + v162
		v154 = v154 + v162
		v155 = v167
		goto L55
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	goto L56
L60:
	;
	v172 = v148
	goto L53
L61:
	;
	goto L48
L62:
	;
	v196 = v186
	goto L63
L63:
	;
	v205 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 481, 1))))
	if v205&int32(2) == int32(0) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v472 = v184
	goto L41
L65:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 244, 4)))
	if v212 != 0 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 4, 4)))
	if v216 != 0 {
		v196 = v216
		goto L63
	} else {
		goto L72
	}
L68:
	;
	v213 = int32(384)
	goto L70
L69:
	;
	v213 = int32(24)
	goto L70
L70:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+v213)), 0, 4)))
	if v215 != 0 {
		v456 = v184
		v460 = v92 + int32(621)
		goto L42
	} else {
		goto L71
	}
L71:
	;
	goto L67
L72:
	;
	goto L64
L73:
	;
	v225 = v92 + int32(621)
	v231 = v221
	goto L74
L74:
	;
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 481, 1))))
	if v240&int32(2) == int32(0) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	v472 = v219
	goto L41
L76:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 244, 4)))
	if v247 != 0 {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L78
L78:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	if v281 != 0 {
		v231 = v281
		goto L74
	} else {
		goto L93
	}
L79:
	;
	v248 = int32(380)
	goto L81
L80:
	;
	v248 = int32(20)
	goto L81
L81:
	;
	v249 = v231 + v248
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4)))
	if v142 != v250 {
		v456 = v219
		v460 = v225
		goto L42
	} else {
		goto L82
	}
L82:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v253 = int32(0)
	if v142 == v253 {
		v277 = v253
		goto L84
	} else {
		goto L85
	}
L83:
	;
	if v277 != 0 {
		v456 = v219
		v460 = v225
		goto L42
	} else {
		goto L92
	}
L84:
	;
	goto L83
L85:
	;
	v258 = v147
	v259 = v252
	v260 = v142
	goto L86
L86:
	;
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))))
	if v264 == v265 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	v277 = v264 - v265
	goto L84
L88:
	;
	v267 = int32(1)
	v272 = v260 - v267
	if v272 != 0 {
		v258 = v258 + v267
		v259 = v259 + v267
		v260 = v272
		goto L86
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	goto L87
L91:
	;
	v277 = v253
	goto L84
L92:
	;
	goto L78
L93:
	;
	goto L75
L94:
	;
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 8)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(148))), 0, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 752, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v292 == int32(2) {
		goto L98
	} else {
		goto L99
	}
L95:
	;
	goto L96
L96:
	;
	v443 = int32(0)
	v445 = F__Z20show_create_table_exP3THDP10TABLE_LISTPKcS4_P6StringP22Table_specification_st17enum_with_db_name(m, l0, v92, l3, v443, v443)
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L6
	} else {
		goto L164
	}
L97:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4)))
	v335 = F__ZN6String6appendEPKcm(m, l3, int32(8927876), int32(16))
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L6
	} else {
		goto L115
	}
L98:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 168, 4)))
	if v295 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L99:
	;
	goto L100
L100:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 352, 4)))
	v329 = v328
	v330 = v289 + int32(356)
	goto L97
L101:
	;
	v329 = v321
	v330 = v288 + int32(172)
	goto L97
L102:
	;
	v321 = int32(8953159)
	goto L101
L103:
	;
	goto L104
L104:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 172, 4)))
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 184, 1))))
	if v300 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+v299)), 0, 1))))
	if v304 == int32(0) {
		v321 = v295
		goto L101
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v308 = v288 + int32(168)
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 176, 4)))
	if base.Ui32(v309) <= base.Ui32(v299) {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	goto L107
L109:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	v321 = v320
	goto L101
L110:
	;
	v313 = F__ZN13Binary_string11realloc_rawEm(m, v308, v299+int32(1))
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L6
	} else {
		goto L113
	}
L111:
	;
	v316 = v295
	goto L112
L112:
	;
	v318 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316+v299)), 0, 1))) = uint8(v318)
	goto L109
L113:
	;
	if v313 != 0 {
		goto L109
	} else {
		goto L114
	}
L114:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	v316 = v315
	goto L112
L115:
	;
	v337 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l3, v329, v332)
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L6
	} else {
		goto L116
	}
L116:
	;
	if v285&int64(512) != int64(0) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v360 = F__ZN6String6appendEPKcm(m, l3, int32(8922242), int32(12))
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L6
	} else {
		goto L124
	}
L118:
	;
	v343 = F__ZN19sequence_definition18value_type_handlerEv(m, v290)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L6
	} else {
		goto L119
	}
L119:
	;
	if v343 == int32(18769752) {
		goto L117
	} else {
		goto L120
	}
L120:
	;
	v349 = F__ZN6String6appendEPKcm(m, l3, int32(8919266), int32(4))
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L6
	} else {
		goto L121
	}
L121:
	;
	v351 = F__ZN19sequence_definition18value_type_handlerEv(m, v290)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L6
	} else {
		goto L122
	}
L122:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 4, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 8, 4)))
	v355 = F__ZN6String6appendEPKcm(m, l3, v353, v354)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L6
	} else {
		goto L123
	}
L123:
	;
	goto L117
L124:
	;
	v363 = l3 + int32(4)
	v364 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 24, 8)))
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 140, 1))))
	if v365 == int32(1) {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	v374 = F__ZN6String6appendEPKcm(m, l3, int32(8923029), int32(10))
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L6
	} else {
		goto L131
	}
L126:
	;
	v368 = F__ZN13Binary_string16append_ulonglongEy(m, v363, v364)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L6
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	v370 = F__ZN13Binary_string15append_longlongEx(m, v363, v364)
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L6
	} else {
		goto L130
	}
L129:
	;
	goto L125
L130:
	;
	goto L125
L131:
	;
	v377 = l3 + int32(4)
	v378 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 8, 8)))
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 140, 1))))
	if v379 == int32(1) {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	v388 = F__ZN6String6appendEPKcm(m, l3, int32(8923018), int32(10))
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L6
	} else {
		goto L138
	}
L133:
	;
	v382 = F__ZN13Binary_string16append_ulonglongEy(m, v377, v378)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L6
	} else {
		goto L136
	}
L134:
	;
	goto L135
L135:
	;
	v384 = F__ZN13Binary_string15append_longlongEx(m, v377, v378)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L6
	} else {
		goto L137
	}
L136:
	;
	goto L132
L137:
	;
	goto L132
L138:
	;
	v391 = l3 + int32(4)
	v392 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 16, 8)))
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 140, 1))))
	if v393 == int32(1) {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	v402 = F__ZN6String6appendEPKcm(m, l3, int32(8917072), int32(14))
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L6
	} else {
		goto L145
	}
L140:
	;
	v396 = F__ZN13Binary_string16append_ulonglongEy(m, v391, v392)
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L6
	} else {
		goto L143
	}
L141:
	;
	goto L142
L142:
	;
	v398 = F__ZN13Binary_string15append_longlongEx(m, v391, v392)
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L6
	} else {
		goto L144
	}
L143:
	;
	goto L139
L144:
	;
	goto L139
L145:
	;
	v405 = l3 + int32(4)
	v406 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 80, 8)))
	v407 = F__ZN13Binary_string15append_longlongEx(m, v405, v406)
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L6
	} else {
		goto L146
	}
L146:
	;
	v409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 88, 8)))
	if v409 != int64(0) {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	v425 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 128, 1))))
	if v425 == int32(1) {
		goto L155
	} else {
		goto L156
	}
L148:
	;
	v414 = F__ZN6String6appendEPKcm(m, l3, int32(8925514), int32(7))
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L6
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	v421 = F__ZN6String6appendEPKcm(m, l3, int32(8649582), int32(8))
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L6
	} else {
		goto L153
	}
L151:
	;
	v416 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 88, 8)))
	v417 = F__ZN13Binary_string15append_longlongEx(m, v405, v416)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L6
	} else {
		goto L152
	}
L152:
	;
	goto L147
L153:
	;
	goto L147
L154:
	;
	if v285&int64(286464) == int64(0) {
		goto L160
	} else {
		goto L161
	}
L155:
	;
	v430 = F__ZN6String6appendEPKcm(m, l3, int32(8642156), int32(6))
	mBase = m.M
	v431 = m.ExcPending
	if v431 != 0 {
		goto L6
	} else {
		goto L158
	}
L156:
	;
	goto L157
L157:
	;
	v434 = F__ZN6String6appendEPKcm(m, l3, int32(8642147), int32(8))
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L6
	} else {
		goto L159
	}
L158:
	;
	goto L154
L159:
	;
	goto L154
L160:
	;
	v438 = int32(0)
	F__ZL17add_table_optionsP3THDP5TABLEP22Table_specification_stbbP6String(m, l0, v288, v438, v438, int32(1), l3)
	mBase = m.M
	v442 = m.ExcPending
	if v442 != 0 {
		goto L6
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	goto L40
L163:
	;
	goto L162
L164:
	;
	if v445 == int32(0) {
		goto L40
	} else {
		goto L165
	}
L165:
	;
	v901 = int32(1)
	goto L1
L166:
	;
	if v136&int64(270080) == int64(0) {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	F__Z18view_store_optionsP3THDP10TABLE_LISTP6String(m, l0, v92, l3)
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		goto L6
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	v490 = F__ZN6String6appendEPKcm(m, l3, int32(8926888), int32(5))
	mBase = m.M
	v491 = m.ExcPending
	if v491 != 0 {
		goto L6
	} else {
		goto L171
	}
L170:
	;
	goto L169
L171:
	;
	if v472 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 380, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(384))), 0, 4)))
	v496 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l3, v492, v495)
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L6
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 388, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(392))), 0, 4)))
	v509 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l3, v505, v508)
	mBase = m.M
	v510 = m.ExcPending
	if v510 != 0 {
		goto L6
	} else {
		goto L177
	}
L175:
	;
	v498 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 1))) = uint8(v498)
	v503 = F__ZN6String6appendEPKcm(m, l3, v17+int32(24), int32(1))
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L6
	} else {
		goto L176
	}
L176:
	;
	goto L174
L177:
	;
	v513 = F__ZN6String6appendEPKcm(m, l3, int32(8927209), int32(4))
	mBase = m.M
	v514 = m.ExcPending
	if v514 != 0 {
		goto L6
	} else {
		goto L178
	}
L178:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 244, 4)))
	F__ZN18st_select_lex_unit5printEP6String15enum_query_type(m, v515+int32(120), l3, int32(4228))
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		goto L6
	} else {
		goto L179
	}
L179:
	;
	v521 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 472, 8)))
	if base.Ui64(v521) <= base.Ui64(int64(1)) {
		goto L181
	} else {
		goto L182
	}
L180:
	;
	v533 = F__ZN6String6appendEPKcm(m, l3, int32(8750861), int32(24))
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L6
	} else {
		goto L186
	}
L181:
	;
	if base.I32_wrap_i64(v521)-int32(1) != 0 {
		goto L40
	} else {
		goto L184
	}
L182:
	;
	goto L183
L183:
	;
	v529 = F__ZN6String6appendEPKcm(m, l3, int32(8750886), int32(27))
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		goto L6
	} else {
		goto L185
	}
L184:
	;
	goto L180
L185:
	;
	goto L40
L186:
	;
	goto L40
L187:
	;
	v901 = int32(0)
	goto L1
L188:
	;
	if v552 != 0 {
		goto L235
	} else {
		goto L236
	}
L189:
	;
	goto L192
L190:
	;
	goto L191
L191:
	;
	goto L197
L192:
	;
	v552 = F_alloc_root(m, v20, int32(84))
	mBase = m.M
	v553 = m.ExcPending
	if v553 != 0 {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L6
	} else {
		goto L196
	}
L195:
	;
	goto L188
L196:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L197:
	;
	v561 = F_alloc_root(m, v20, int32(84))
	mBase = m.M
	v562 = m.ExcPending
	if v562 != 0 {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	if v561 != 0 {
		goto L202
	} else {
		goto L203
	}
L199:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L6
	} else {
		goto L201
	}
L200:
	;
	goto L198
L201:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L202:
	;
	F__ZN17Item_empty_stringC2EP3THDPKcjPK15charset_info_st(m, v561, l0, int32(8649084), int32(64))
	mBase = m.M
	v572 = m.ExcPending
	if v572 != 0 {
		goto L6
	} else {
		goto L205
	}
L203:
	;
	goto L204
L204:
	;
	goto L206
L205:
	;
	goto L204
L206:
	;
	v574 = F_alloc_root(m, v20, int32(8))
	mBase = m.M
	v575 = m.ExcPending
	if v575 != 0 {
		goto L208
	} else {
		goto L209
	}
L207:
	;
	if v574 == int32(0) {
		goto L212
	} else {
		goto L213
	}
L208:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v581 = m.ExcPending
	if v581 != 0 {
		goto L6
	} else {
		goto L210
	}
L209:
	;
	goto L207
L210:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L211:
	;
	goto L215
L212:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 0, 4))) = int32(0)
	goto L211
L213:
	;
	goto L214
L214:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 4, 4))) = v561
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 4))) = int32(18586424)
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 4))) = v574
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v593
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v595 + int32(1)
	goto L211
L215:
	;
	v600 = F_alloc_root(m, v20, int32(84))
	mBase = m.M
	v601 = m.ExcPending
	if v601 != 0 {
		goto L217
	} else {
		goto L218
	}
L216:
	;
	if v600 != 0 {
		goto L220
	} else {
		goto L221
	}
L217:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		goto L6
	} else {
		goto L219
	}
L218:
	;
	goto L216
L219:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L220:
	;
	v609 = int32(1024)
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	if base.Ui32(v610) <= base.Ui32(v609) {
		goto L223
	} else {
		goto L224
	}
L221:
	;
	goto L222
L222:
	;
	goto L227
L223:
	;
	v613 = v609
	goto L225
L224:
	;
	v613 = v610
	goto L225
L225:
	;
	F__ZN17Item_empty_stringC2EP3THDPKcjPK15charset_info_st(m, v600, l0, int32(8649077), v613)
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L6
	} else {
		goto L226
	}
L226:
	;
	goto L222
L227:
	;
	v618 = F_alloc_root(m, v20, int32(8))
	mBase = m.M
	v619 = m.ExcPending
	if v619 != 0 {
		goto L229
	} else {
		goto L230
	}
L228:
	;
	if v618 == int32(0) {
		goto L232
	} else {
		goto L233
	}
L229:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v625 = m.ExcPending
	if v625 != 0 {
		goto L6
	} else {
		goto L231
	}
L230:
	;
	goto L228
L231:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L232:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v629 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 0, 4))) = v629
	v901 = v629
	goto L1
L233:
	;
	goto L234
L234:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 4, 4))) = v600
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4))) = int32(18586424)
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 0, 4))) = v618
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v638
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v640 + int32(1)
	goto L187
L235:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 572, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 568, 4))) = int32(8423196)
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = int64(0)
	v658 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v552, l0, v17+int32(568), v17+int32(24), int32(18485088), int32(6))
	mBase = m.M
	v659 = m.ExcPending
	if v659 != 0 {
		goto L6
	} else {
		goto L238
	}
L236:
	;
	goto L237
L237:
	;
	goto L239
L238:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 4, 4))) = v649 << (uint(int32(6)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 80, 4))) = int32(16284916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 0, 4))) = int32(16284036)
	goto L237
L239:
	;
	v670 = F_alloc_root(m, v20, int32(8))
	mBase = m.M
	v671 = m.ExcPending
	if v671 != 0 {
		goto L241
	} else {
		goto L242
	}
L240:
	;
	if v670 == int32(0) {
		goto L245
	} else {
		goto L246
	}
L241:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v677 = m.ExcPending
	if v677 != 0 {
		goto L6
	} else {
		goto L243
	}
L242:
	;
	goto L240
L243:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L244:
	;
	goto L248
L245:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 4))) = int32(0)
	goto L244
L246:
	;
	goto L247
L247:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 4, 4))) = v552
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 0, 4))) = int32(18586424)
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 0, 4))) = v670
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v689
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v691 + int32(1)
	goto L244
L248:
	;
	v696 = F_alloc_root(m, v20, int32(84))
	mBase = m.M
	v697 = m.ExcPending
	if v697 != 0 {
		goto L250
	} else {
		goto L251
	}
L249:
	;
	if v696 != 0 {
		goto L253
	} else {
		goto L254
	}
L250:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L6
	} else {
		goto L252
	}
L251:
	;
	goto L249
L252:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L253:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 572, 4))) = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 568, 4))) = int32(8423189)
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = int64(0)
	v719 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v696, l0, v17+int32(568), v17+int32(24), int32(18485088), int32(6))
	mBase = m.M
	v720 = m.ExcPending
	if v720 != 0 {
		goto L6
	} else {
		goto L256
	}
L254:
	;
	goto L255
L255:
	;
	goto L260
L256:
	;
	v721 = int32(1024)
	if base.Ui32(v704) <= base.Ui32(v721) {
		goto L257
	} else {
		goto L258
	}
L257:
	;
	v724 = v721
	goto L259
L258:
	;
	v724 = v704
	goto L259
L259:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 4, 4))) = v710 * v724
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 80, 4))) = int32(16284916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4))) = int32(16284036)
	goto L255
L260:
	;
	v735 = F_alloc_root(m, v20, int32(8))
	mBase = m.M
	v736 = m.ExcPending
	if v736 != 0 {
		goto L262
	} else {
		goto L263
	}
L261:
	;
	if v735 == int32(0) {
		goto L266
	} else {
		goto L267
	}
L262:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v742 = m.ExcPending
	if v742 != 0 {
		goto L6
	} else {
		goto L264
	}
L263:
	;
	goto L261
L264:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L265:
	;
	goto L269
L266:
	;
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 0, 4))) = int32(0)
	goto L265
L267:
	;
	goto L268
L268:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 4, 4))) = v696
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 0, 4))) = int32(18586424)
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 0, 4))) = v735
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v754
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v756 + int32(1)
	goto L265
L269:
	;
	v761 = F_alloc_root(m, v20, int32(84))
	mBase = m.M
	v762 = m.ExcPending
	if v762 != 0 {
		goto L271
	} else {
		goto L272
	}
L270:
	;
	if v761 != 0 {
		goto L274
	} else {
		goto L275
	}
L271:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v768 = m.ExcPending
	if v768 != 0 {
		goto L6
	} else {
		goto L273
	}
L272:
	;
	goto L270
L273:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L274:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 572, 4))) = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 568, 4))) = int32(8448656)
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = int64(0)
	v783 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v761, l0, v17+int32(568), v17+int32(24), int32(18485088), int32(6))
	mBase = m.M
	v784 = m.ExcPending
	if v784 != 0 {
		goto L6
	} else {
		goto L277
	}
L275:
	;
	goto L276
L276:
	;
	goto L278
L277:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 4, 4))) = v774 << (uint(int32(5)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 80, 4))) = int32(16284916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 0, 4))) = int32(16284036)
	goto L276
L278:
	;
	v795 = F_alloc_root(m, v20, int32(8))
	mBase = m.M
	v796 = m.ExcPending
	if v796 != 0 {
		goto L280
	} else {
		goto L281
	}
L279:
	;
	if v795 == int32(0) {
		goto L284
	} else {
		goto L285
	}
L280:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v802 = m.ExcPending
	if v802 != 0 {
		goto L6
	} else {
		goto L282
	}
L281:
	;
	goto L279
L282:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L283:
	;
	goto L287
L284:
	;
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 0, 4))) = int32(0)
	goto L283
L285:
	;
	goto L286
L286:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 4, 4))) = v761
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 0, 4))) = int32(18586424)
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v811)), 0, 4))) = v795
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v814
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v816 + int32(1)
	goto L283
L287:
	;
	v821 = F_alloc_root(m, v20, int32(84))
	mBase = m.M
	v822 = m.ExcPending
	if v822 != 0 {
		goto L289
	} else {
		goto L290
	}
L288:
	;
	if v821 != 0 {
		goto L292
	} else {
		goto L293
	}
L289:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v828 = m.ExcPending
	if v828 != 0 {
		goto L6
	} else {
		goto L291
	}
L290:
	;
	goto L288
L291:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L292:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 572, 4))) = int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 568, 4))) = int32(8551242)
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485176, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = int64(0)
	v843 = F__ZN11Item_stringC2EP3THDRK25st_mysql_const_lex_stringS4_PK15charset_info_st10Derivation(m, v821, l0, v17+int32(568), v17+int32(24), int32(18485088), int32(6))
	mBase = m.M
	v844 = m.ExcPending
	if v844 != 0 {
		goto L6
	} else {
		goto L295
	}
L293:
	;
	goto L294
L294:
	;
	goto L296
L295:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 4, 4))) = v834 << (uint(int32(6)) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 80, 4))) = int32(16284916)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 0, 4))) = int32(16284036)
	goto L294
L296:
	;
	v855 = F_alloc_root(m, v20, int32(8))
	mBase = m.M
	v856 = m.ExcPending
	if v856 != 0 {
		goto L298
	} else {
		goto L299
	}
L297:
	;
	if v855 == int32(0) {
		goto L301
	} else {
		goto L302
	}
L298:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v862 = m.ExcPending
	if v862 != 0 {
		goto L6
	} else {
		goto L300
	}
L299:
	;
	goto L297
L300:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L301:
	;
	v865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v866 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 0, 4))) = v866
	v901 = v866
	goto L1
L302:
	;
	goto L303
L303:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 4, 4))) = v821
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 0, 4))) = int32(18586424)
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 0, 4))) = v855
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v875
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v877 + int32(1)
	goto L187
}
func F__Z29update_create_info_from_tableP14HA_CREATE_INFOP5TABLE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v7 int64
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int64
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v3 = int32(0)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 408, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v5
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 400, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 668, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 564, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 300, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = v17
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 292, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8))) = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 556, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4))) = v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v29
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 752, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 169, 1))) = uint8(base.B2i32(v31 != v3))
	return
}
