package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL14check_func_strP3THDP16st_mysql_sys_varPvP14st_mysql_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v6 = m.G0
	v8 = v6 - int32(96)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(80)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32, int32) int32)(m, l3, v8+int32(16), v8+int32(12))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if v17 != 0 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v23 = F_strmake_root(m, v21, v17, v22)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v25 = v23
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v25
				m.G0 = v8 + int32(96)
				return int32(0)
			}
		} else {
			v25 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v25
			m.G0 = v8 + int32(96)
			return int32(0)
		}
	}
}
func F__ZL14fts_read_ulintPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 12, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v11 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(base.Ui32((v5^base.I32_rotr(v5, int32(16)))&int32(-16711936))>>(uint(v11)%32)) ^ base.I32_rotr(v5, v11)
	return int32(1)
}
func F__ZL14in_transactionP3THD(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))))
	return v2 & int64(1)
}
func F__ZL14join_read_lastP13st_join_table(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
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
	v2 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 472, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = int32(11416)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 404, 4)))
	if v12 == v2 {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
		v17 = F__ZN7handler13ha_index_initEjb(m, v11, v15, int32(1))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			if v17 != 0 {
				v35 = v17
				v36 = F__Z12report_errorP5TABLEi(m, v5, v35)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					v40 = v36
					return v40
				}
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
				v22 = v21
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
				v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v22)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					if v25 != 0 {
						v35 = v25
						v36 = F__Z12report_errorP5TABLEi(m, v5, v35)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return int32(0)
						} else {
							v40 = v36
							return v40
						}
					} else {
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4)))
						v30 = F__ZN7handler13ha_index_lastEPh(m, v28, v29)
						mBase = m.M
						v31 = m.ExcPending
						if v31 != 0 {
							return int32(0)
						} else {
							if v30 == int32(0) {
								v40 = v2
								return v40
							} else {
								v35 = v30
								v36 = F__Z12report_errorP5TABLEi(m, v5, v35)
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									return int32(0)
								} else {
									v40 = v36
									return v40
								}
							}
						}
					}
				}
			}
		}
	} else {
		v22 = v11
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v22)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			if v25 != 0 {
				v35 = v25
				v36 = F__Z12report_errorP5TABLEi(m, v5, v35)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					v40 = v36
					return v40
				}
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4)))
				v30 = F__ZN7handler13ha_index_lastEPh(m, v28, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					if v30 == int32(0) {
						v40 = v2
						return v40
					} else {
						v35 = v30
						v36 = F__Z12report_errorP5TABLEi(m, v5, v35)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return int32(0)
						} else {
							v40 = v36
							return v40
						}
					}
				}
			}
		}
	}
}
func F__ZL14myisammrg_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4))) = int32(13018)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = int32(13019)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = int32(10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = int32(13020)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = int32(18763304)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(256)
	return int32(0)
}
func F__ZL14parse_networksPKcPP6subnetPm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int64
	_ = v146
	var v149 int64
	_ = v149
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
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
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v484 int32
	_ = v484
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v510 int32
	_ = v510
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v535 int32
	_ = v535
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v646 int32
	_ = v646
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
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
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v723 int32
	_ = v723
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v765 int32
	_ = v765
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v776 int32
	_ = v776
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v793 int32
	_ = v793
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v807 int32
	_ = v807
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v824 int32
	_ = v824
	var v833 int32
	_ = v833
	var v843 int32
	_ = v843
	var v846 int32
	_ = v846
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v856 int32
	_ = v856
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v863 int32
	_ = v863
	var v866 int32
	_ = v866
	var v869 int32
	_ = v869
	var v871 int32
	_ = v871
	var v909 int32
	_ = v909
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v930 int32
	_ = v930
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v944 int32
	_ = v944
	var v946 int32
	_ = v946
	var v958 int32
	_ = v958
	var v960 int32
	_ = v960
	var v964 int32
	_ = v964
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(272)
	m.G0 = v16
	if l0 == v4 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v958
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v960
	m.G0 = v16 + int32(272)
	return v964
L2:
	;
	v958 = v944
	v960 = v946
	v964 = int32(0)
	goto L1
L3:
	;
	v944 = v4
	v946 = v4
	goto L2
L4:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v20 == int32(0) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v24 = F_strlen(m, l0)
	mBase = m.M
	if base.Ui32(int32(6)) <= base.Ui32(v24) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v28 = base.I32_div_u_s(v24, int32(3))
	v29 = int32(20)
	v33 = v28*v29 + v29
	goto L8
L7:
	;
	v33 = int32(60)
	goto L8
L8:
	;
	v35 = F_my_malloc(m, v33, int32(32))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return int32(0)
L10:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v39 == int32(42) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v930 = int32(3)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 56, 2))) = uint16(v930)
	v933 = int32(2)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 36, 2))) = uint16(v933)
	v935 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 2))) = uint16(v935)
	v944 = v35
	v946 = v930
	goto L2
L12:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v42 == int32(0) {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v45 = l0
	v54 = v4
	goto L16
L15:
	;
	goto L14
L16:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
	switch v58 - int32(32) {
	case 0, 12:
		goto L18
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto L19
	default:
		goto L20
	}
L18:
	;
	v45 = v45 + int32(1)
	goto L16
L19:
	;
	v68 = v58
	v70 = int32(0)
	goto L22
L20:
	;
	if v58 == int32(0) {
		v944 = v35
		v946 = v54
		goto L2
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v78 = v68 & int32(255)
	if v78 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v100 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(16)+v70)), 0, 1))) = uint8(v100)
	if v70 != int32(255) {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	goto L23
L25:
	;
	if v78 == int32(44) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	if v78 == int32(32) {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	if base.Ui32(int32(254)) < base.Ui32(v70) {
		goto L24
	} else {
		goto L28
	}
L28:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(16)+v70)), 0, 1))) = uint8(v68)
	v92 = int32(1)
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+v70+v92)), 0, 1))))
	v68 = v94
	v70 = v70 + v92
	goto L22
L29:
	;
	v106 = v35 + v54*int32(20)
	v109 = int32(58)
	v110 = F___strchrnul(m, v16+int32(16), v109)
	mBase = m.M
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
	if v112 == v109 {
		goto L38
	} else {
		goto L39
	}
L30:
	;
	goto L31
L31:
	;
	F_my_free(m, v35)
	mBase = m.M
	v924 = m.ExcPending
	if v924 != 0 {
		goto L9
	} else {
		goto L246
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v16 + int32(16)
	F_my_printf_error(m, int32(1064), int32(8905788), int32(0), v16)
	mBase = m.M
	v909 = m.ExcPending
	if v909 != 0 {
		goto L9
	} else {
		goto L245
	}
L33:
	;
	v45 = v45 + v70
	v54 = v54 + int32(1)
	goto L16
L34:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 18, 2))) = uint16(v209)
	v213 = int32(16)
	v214 = v16 + v213
	v215 = int32(0)
	v220 = m.G0
	v222 = v220 - v213
	switch v210 - int32(1) {
	case 0:
		goto L70
	case 1:
		goto L68
	default:
		goto L69
	}
L35:
	;
	v157 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))) = uint8(v157)
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 1, 1))))
	v167 = v162
	v171 = v142 + int32(2)
	v173 = v157
	goto L58
L36:
	;
	v146 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8)))
	v149 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 2))))
	if v146^int64(8317981851476258668)|(v149^int64(116)) != int64(0) {
		goto L32
	} else {
		goto L57
	}
L37:
	;
	if v116 != 0 {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	v116 = v110
	goto L40
L39:
	;
	v116 = int32(0)
	goto L40
L40:
	;
	goto L37
L41:
	;
	v131 = int32(2)
	goto L43
L42:
	;
	v120 = int32(46)
	v121 = F___strchrnul(m, v16+int32(16), v120)
	mBase = m.M
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	if v123 == v120 {
		goto L45
	} else {
		goto L46
	}
L43:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16, 2))) = uint16(v131)
	v135 = int32(47)
	v136 = F___strchrnul(m, v16+int32(16), v135)
	mBase = m.M
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
	if v138 == v135 {
		goto L50
	} else {
		goto L51
	}
L44:
	;
	if v127 == int32(0) {
		goto L36
	} else {
		goto L48
	}
L45:
	;
	v127 = v121
	goto L47
L46:
	;
	v127 = int32(0)
	goto L47
L47:
	;
	goto L44
L48:
	;
	v131 = int32(1)
	goto L43
L49:
	;
	if v142 != 0 {
		goto L35
	} else {
		goto L53
	}
L50:
	;
	v142 = v136
	goto L52
L51:
	;
	v142 = int32(0)
	goto L52
L52:
	;
	goto L49
L53:
	;
	if v116 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v145 = int32(128)
	goto L56
L55:
	;
	v145 = int32(32)
	goto L56
L56:
	;
	v209 = v145
	v210 = v131
	goto L34
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16, 4))) = int32(3)
	goto L33
L58:
	;
	if base.Ui32((v167-int32(58))&int32(255)) < base.Ui32(int32(246)) {
		goto L32
	} else {
		goto L60
	}
L59:
	;
	v209 = v188
	v210 = v191
	goto L34
L60:
	;
	v188 = v173*int32(10) + v167&int32(255) - int32(48)
	v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16, 2))))
	if v191 == int32(1) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v194 = int32(32)
	goto L63
L62:
	;
	v194 = int32(128)
	goto L63
L63:
	;
	if v194 < v188 {
		goto L32
	} else {
		goto L64
	}
L64:
	;
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 1))))
	if v196 != 0 {
		v167 = v196
		v171 = v171 + int32(1)
		v173 = v188
		goto L58
	} else {
		goto L65
	}
L65:
	;
	goto L59
L66:
	;
	if v843 == int32(0) {
		goto L32
	} else {
		goto L232
	}
L67:
	;
	v843 = v833
	goto L66
L68:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	if v395 == int32(58) {
		goto L122
	} else {
		goto L123
	}
L69:
	;
	v391 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 4))) = int32(5)
	v843 = int32(-1)
	goto L66
L70:
	;
	v225 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
	v227 = v225 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v227) {
		v833 = v215
		goto L67
	} else {
		goto L71
	}
L71:
	;
	v230 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 1, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v230-int32(48)) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v257 = v227
	v259 = int32(1)
	goto L74
L73:
	;
	if v225 == int32(48) {
		v833 = v215
		goto L67
	} else {
		goto L75
	}
L74:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v257)
	v261 = v214 + v259
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))))
	if v262 != int32(46) {
		v833 = v215
		goto L67
	} else {
		goto L83
	}
L75:
	;
	v238 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 2, 1))))
	v239 = int32(48)
	v240 = v238 - v239
	v241 = int32(10)
	v245 = v227*v241 + v230 - v239
	v250 = base.B2i32(base.Ui32(v240) < base.Ui32(v241))
	if base.Ui32(v240) < base.Ui32(v241) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v251 = v240 + v245*v241
	goto L78
L77:
	;
	v251 = v245
	goto L78
L78:
	;
	if base.Ui32(int32(255)) < base.Ui32(v251) {
		v833 = v215
		goto L67
	} else {
		goto L79
	}
L79:
	;
	if base.Ui32(v240) < base.Ui32(v241) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v256 = int32(3)
	goto L82
L81:
	;
	v256 = int32(2)
	goto L82
L82:
	;
	v257 = v251
	v259 = v256
	goto L74
L83:
	;
	v266 = v261 + int32(1)
	v267 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))))
	v269 = v267 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v269) {
		v833 = v215
		goto L67
	} else {
		goto L84
	}
L84:
	;
	v272 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 2, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v272-int32(48)) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v300 = v269
	v301 = int32(1)
	goto L87
L86:
	;
	if v267 == int32(48) {
		v833 = v215
		goto L67
	} else {
		goto L88
	}
L87:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 1))) = uint8(v300)
	v303 = v301 + v266
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 1))))
	if v304 != int32(46) {
		v833 = v215
		goto L67
	} else {
		goto L96
	}
L88:
	;
	v280 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 3, 1))))
	v281 = int32(48)
	v282 = v280 - v281
	v283 = int32(10)
	v287 = v269*v283 + v272 - v281
	v292 = base.B2i32(base.Ui32(v282) < base.Ui32(v283))
	if base.Ui32(v282) < base.Ui32(v283) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v293 = v282 + v287*v283
	goto L91
L90:
	;
	v293 = v287
	goto L91
L91:
	;
	if base.Ui32(int32(255)) < base.Ui32(v293) {
		v833 = v215
		goto L67
	} else {
		goto L92
	}
L92:
	;
	if base.Ui32(v282) < base.Ui32(v283) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v298 = int32(3)
	goto L95
L94:
	;
	v298 = int32(2)
	goto L95
L95:
	;
	v300 = v293
	v301 = v298
	goto L87
L96:
	;
	v308 = v303 + int32(1)
	v309 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 1))))
	v311 = v309 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v311) {
		v833 = v215
		goto L67
	} else {
		goto L97
	}
L97:
	;
	v314 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 2, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v314-int32(48)) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v342 = v311
	v343 = int32(1)
	goto L100
L99:
	;
	if v309 == int32(48) {
		v833 = v215
		goto L67
	} else {
		goto L101
	}
L100:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 1))) = uint8(v342)
	v345 = v343 + v308
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 1))))
	if v346 != int32(46) {
		v833 = v215
		goto L67
	} else {
		goto L109
	}
L101:
	;
	v322 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 3, 1))))
	v323 = int32(48)
	v324 = v322 - v323
	v325 = int32(10)
	v329 = v311*v325 + v314 - v323
	v334 = base.B2i32(base.Ui32(v324) < base.Ui32(v325))
	if base.Ui32(v324) < base.Ui32(v325) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v335 = v324 + v329*v325
	goto L104
L103:
	;
	v335 = v329
	goto L104
L104:
	;
	if base.Ui32(int32(255)) < base.Ui32(v335) {
		v833 = v215
		goto L67
	} else {
		goto L105
	}
L105:
	;
	if base.Ui32(v324) < base.Ui32(v325) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v340 = int32(3)
	goto L108
L107:
	;
	v340 = int32(2)
	goto L108
L108:
	;
	v342 = v335
	v343 = v340
	goto L100
L109:
	;
	v350 = v345 + int32(1)
	v351 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))))
	v353 = v351 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v353) {
		v833 = v215
		goto L67
	} else {
		goto L110
	}
L110:
	;
	v357 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 2, 1))))
	if base.Ui32(v357-int32(48)) <= base.Ui32(int32(9)) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	if v351 == int32(48) {
		v833 = v215
		goto L67
	} else {
		goto L114
	}
L112:
	;
	v384 = v353
	v385 = int32(1)
	goto L113
L113:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 3, 1))) = uint8(v384)
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+v385)), 0, 1))))
	v843 = base.B2i32(v388 == int32(0))
	goto L66
L114:
	;
	v364 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 3, 1))))
	v365 = int32(48)
	v366 = v364 - v365
	v367 = int32(10)
	v371 = v353*v367 + v357 - v365
	v376 = base.B2i32(base.Ui32(v366) < base.Ui32(v367))
	if base.Ui32(v366) < base.Ui32(v367) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v377 = v366 + v371*v367
	goto L117
L116:
	;
	v377 = v371
	goto L117
L117:
	;
	if base.Ui32(int32(255)) < base.Ui32(v377) {
		v833 = v215
		goto L67
	} else {
		goto L118
	}
L118:
	;
	if base.Ui32(v366) < base.Ui32(v367) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v382 = int32(3)
	goto L121
L120:
	;
	v382 = int32(2)
	goto L121
L121:
	;
	v384 = v377
	v385 = v382
	goto L113
L122:
	;
	v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 1, 1))))
	if v398 != int32(58) {
		goto L125
	} else {
		goto L126
	}
L123:
	;
	v404 = v214
	goto L124
L124:
	;
	v407 = int32(0)
	v408 = v404
	v410 = v395
	v414 = int32(-1)
	goto L128
L125:
	;
	v843 = int32(0)
	goto L66
L126:
	;
	goto L127
L127:
	;
	v404 = v16 + int32(17)
	goto L124
L128:
	;
	v419 = int32(0)
	if base.B2i32(v410&int32(255) == int32(58))&base.B2i32(v414 < v419) == v419 {
		goto L138
	} else {
		goto L139
	}
L129:
	;
	v660 = int32(0)
	v661 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 1))))
	v663 = v661 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v663) {
		v833 = v660
		goto L67
	} else {
		goto L181
	}
L130:
	;
	goto L129
L131:
	;
	v407 = v407 + int32(1)
	v408 = v655
	v410 = v654
	v414 = v657
	goto L128
L132:
	;
	v653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 1, 1))))
	v654 = v653
	v655 = v525 + int32(1)
	v657 = v414
	goto L131
L133:
	;
	if v554 < int32(0) {
		goto L170
	} else {
		goto L171
	}
L134:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222|v407&int32(7)<<(uint(int32(1))%32))), 0, 2))) = uint16(v515)
	v525 = v408 + v518
	v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 0, 1))))
	if v526 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L135:
	;
	v473 = int32(4)
	v475 = v472 + v437<<(uint(v473)%32)
	v478 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 2, 1))))
	v480 = v478 - int32(48)
	if base.Ui32(int32(10)) <= base.Ui32(v480) {
		goto L153
	} else {
		goto L154
	}
L136:
	;
	v472 = v444 - int32(87)
	goto L135
L137:
	;
	v843 = int32(0)
	goto L66
L138:
	;
	v424 = base.I32_extend8_s(v410)
	v426 = v424 - int32(48)
	if base.Ui32(int32(10)) <= base.Ui32(v426) {
		goto L141
	} else {
		goto L142
	}
L139:
	;
	goto L140
L140:
	;
	v450 = int32(1)
	v456 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222|v407&int32(7)<<(uint(v450)%32))), 0, 2))) = uint16(v456)
	v459 = v408 + v450
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 1, 1))))
	if v460 == v456 {
		goto L147
	} else {
		goto L148
	}
L141:
	;
	v430 = v424 | int32(32)
	if base.Ui32(int32(5)) < base.Ui32(v430-int32(97)) {
		goto L137
	} else {
		goto L144
	}
L142:
	;
	v437 = v426
	goto L143
L143:
	;
	v438 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 1, 1))))
	v440 = v438 - int32(48)
	if base.Ui32(v440) < base.Ui32(int32(10)) {
		v472 = v440
		goto L135
	} else {
		goto L145
	}
L144:
	;
	v437 = v430 - int32(87)
	goto L143
L145:
	;
	v444 = v438 | int32(32)
	if base.Ui32(v444-int32(97)) <= base.Ui32(int32(5)) {
		goto L136
	} else {
		goto L146
	}
L146:
	;
	v515 = v437
	v518 = int32(1)
	goto L134
L147:
	;
	v549 = v407
	v550 = v459
	v553 = v450
	v554 = v407
	goto L133
L148:
	;
	goto L149
L149:
	;
	if v407 != int32(7) {
		v654 = v460
		v655 = v459
		v657 = v407
		goto L131
	} else {
		goto L150
	}
L150:
	;
	goto L137
L151:
	;
	v515 = v493
	v518 = int32(3)
	goto L134
L152:
	;
	v515 = v475
	v518 = int32(2)
	goto L134
L153:
	;
	v484 = v478 | int32(32)
	if base.Ui32(int32(5)) < base.Ui32(v484-int32(97)) {
		goto L152
	} else {
		goto L156
	}
L154:
	;
	v492 = v480
	goto L155
L155:
	;
	v493 = v475<<(uint(v473)%32) + v492
	v496 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 3, 1))))
	v498 = v496 - int32(48)
	if base.Ui32(int32(10)) <= base.Ui32(v498) {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	v492 = v484 - int32(87)
	goto L155
L157:
	;
	v502 = v496 | int32(32)
	if base.Ui32(int32(5)) < base.Ui32(v502-int32(97)) {
		goto L151
	} else {
		goto L160
	}
L158:
	;
	v510 = v498
	goto L159
L159:
	;
	v515 = v493<<(uint(int32(4))%32) + v510
	v518 = int32(4)
	goto L134
L160:
	;
	v510 = v502 - int32(87)
	goto L159
L161:
	;
	v529 = int32(1)
	if int32(0) <= v414 {
		v549 = v407
		v550 = v408
		v553 = v529
		v554 = v414
		goto L133
	} else {
		goto L164
	}
L162:
	;
	goto L163
L163:
	;
	v535 = int32(0)
	if v407 == int32(7) {
		v833 = v535
		goto L67
	} else {
		goto L166
	}
L164:
	;
	if v407 == int32(7) {
		v549 = v407
		v550 = v408
		v553 = v529
		v554 = v414
		goto L133
	} else {
		goto L165
	}
L165:
	;
	v843 = int32(0)
	goto L66
L166:
	;
	if v526 == int32(58) {
		goto L132
	} else {
		goto L167
	}
L167:
	;
	if v526 != int32(46) {
		v833 = v535
		goto L67
	} else {
		goto L168
	}
L168:
	;
	if base.B2i32(v414 < int32(0))&base.B2i32(base.Ui32(v407) <= base.Ui32(int32(5))) != 0 {
		v833 = v535
		goto L67
	} else {
		goto L169
	}
L169:
	;
	v549 = v407 + int32(1)
	v550 = v408
	v553 = v535
	v554 = v414
	goto L133
L170:
	;
	v592 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 2))))
	v593 = int32(8)
	v597 = v592<<(uint(v593)%32) | int32(base.Ui32(v592)>>(uint(v593)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 2))) = uint16(v597)
	v599 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 2, 2))))
	v604 = v599<<(uint(v593)%32) | int32(base.Ui32(v599)>>(uint(v593)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 2))) = uint16(v604)
	v606 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 4, 2))))
	v611 = v606<<(uint(v593)%32) | int32(base.Ui32(v606)>>(uint(v593)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 2))) = uint16(v611)
	v613 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 6, 2))))
	v618 = v613<<(uint(v593)%32) | int32(base.Ui32(v613)>>(uint(v593)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 6, 2))) = uint16(v618)
	v620 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 8, 2))))
	v625 = v620<<(uint(v593)%32) | int32(base.Ui32(v620)>>(uint(v593)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 2))) = uint16(v625)
	v627 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 10, 2))))
	v632 = v627<<(uint(v593)%32) | int32(base.Ui32(v627)>>(uint(v593)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 10, 2))) = uint16(v632)
	v634 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 12, 2))))
	v639 = v634<<(uint(v593)%32) | int32(base.Ui32(v634)>>(uint(v593)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 12, 2))) = uint16(v639)
	v641 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 14, 2))))
	v646 = v641<<(uint(v593)%32) | int32(base.Ui32(v641)>>(uint(v593)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 14, 2))) = uint16(v646)
	if v553 == int32(0) {
		goto L130
	} else {
		goto L180
	}
L171:
	;
	v561 = (v549-v554)<<(uint(int32(1))%32) + int32(2)
	if v561 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v562 = int32(1)
	v564 = v222 + v554<<(uint(v562)%32)
	base.MemoryCopy(m, v564-v549<<(uint(v562)%32)+int32(14), v564, v561)
	goto L174
L173:
	;
	goto L174
L174:
	;
	if int32(6) < v549 {
		goto L170
	} else {
		goto L175
	}
L175:
	;
	v574 = int32(1)
	v576 = int32(7) - v549
	if v576 <= v574 {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v579 = v574
	goto L178
L177:
	;
	v579 = v576
	goto L178
L178:
	;
	v581 = v579 << (uint(int32(1)) % 32)
	if v581 == int32(0) {
		goto L170
	} else {
		goto L179
	}
L179:
	;
	base.MemoryFill(m, v222+v554<<(uint(int32(1))%32), int32(0), v581)
	goto L170
L180:
	;
	v843 = int32(1)
	goto L66
L181:
	;
	v666 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 1, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v666-int32(48)) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v693 = v663
	v695 = int32(1)
	goto L184
L183:
	;
	if v661 == int32(48) {
		v833 = v660
		goto L67
	} else {
		goto L185
	}
L184:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 12, 1))) = uint8(v693)
	v697 = v550 + v695
	v698 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 0, 1))))
	if v698 != int32(46) {
		v833 = v660
		goto L67
	} else {
		goto L193
	}
L185:
	;
	v674 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 2, 1))))
	v675 = int32(48)
	v676 = v674 - v675
	v677 = int32(10)
	v681 = v663*v677 + v666 - v675
	v686 = base.B2i32(base.Ui32(v676) < base.Ui32(v677))
	if base.Ui32(v676) < base.Ui32(v677) {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v687 = v676 + v681*v677
	goto L188
L187:
	;
	v687 = v681
	goto L188
L188:
	;
	if base.Ui32(int32(255)) < base.Ui32(v687) {
		v833 = v660
		goto L67
	} else {
		goto L189
	}
L189:
	;
	if base.Ui32(v676) < base.Ui32(v677) {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	v692 = int32(3)
	goto L192
L191:
	;
	v692 = int32(2)
	goto L192
L192:
	;
	v693 = v687
	v695 = v692
	goto L184
L193:
	;
	v702 = v697 + int32(1)
	v703 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702)), 0, 1))))
	v705 = v703 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v705) {
		v833 = v660
		goto L67
	} else {
		goto L194
	}
L194:
	;
	v708 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 2, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v708-int32(48)) {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v736 = v705
	v737 = int32(1)
	goto L197
L196:
	;
	if v703 == int32(48) {
		v833 = v660
		goto L67
	} else {
		goto L198
	}
L197:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 13, 1))) = uint8(v736)
	v739 = v737 + v702
	v740 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 0, 1))))
	if v740 != int32(46) {
		v833 = v660
		goto L67
	} else {
		goto L206
	}
L198:
	;
	v716 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 3, 1))))
	v717 = int32(48)
	v718 = v716 - v717
	v719 = int32(10)
	v723 = v705*v719 + v708 - v717
	v728 = base.B2i32(base.Ui32(v718) < base.Ui32(v719))
	if base.Ui32(v718) < base.Ui32(v719) {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v729 = v718 + v723*v719
	goto L201
L200:
	;
	v729 = v723
	goto L201
L201:
	;
	if base.Ui32(int32(255)) < base.Ui32(v729) {
		v833 = v660
		goto L67
	} else {
		goto L202
	}
L202:
	;
	if base.Ui32(v718) < base.Ui32(v719) {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v734 = int32(3)
	goto L205
L204:
	;
	v734 = int32(2)
	goto L205
L205:
	;
	v736 = v729
	v737 = v734
	goto L197
L206:
	;
	v744 = v739 + int32(1)
	v745 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 1))))
	v747 = v745 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v747) {
		v833 = v660
		goto L67
	} else {
		goto L207
	}
L207:
	;
	v750 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 2, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v750-int32(48)) {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v778 = v747
	v779 = int32(1)
	goto L210
L209:
	;
	if v745 == int32(48) {
		v833 = v660
		goto L67
	} else {
		goto L211
	}
L210:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 14, 1))) = uint8(v778)
	v781 = v779 + v744
	v782 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 0, 1))))
	if v782 != int32(46) {
		v833 = v660
		goto L67
	} else {
		goto L219
	}
L211:
	;
	v758 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v739)), 3, 1))))
	v759 = int32(48)
	v760 = v758 - v759
	v761 = int32(10)
	v765 = v747*v761 + v750 - v759
	v770 = base.B2i32(base.Ui32(v760) < base.Ui32(v761))
	if base.Ui32(v760) < base.Ui32(v761) {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v771 = v760 + v765*v761
	goto L214
L213:
	;
	v771 = v765
	goto L214
L214:
	;
	if base.Ui32(int32(255)) < base.Ui32(v771) {
		v833 = v660
		goto L67
	} else {
		goto L215
	}
L215:
	;
	if base.Ui32(v760) < base.Ui32(v761) {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	v776 = int32(3)
	goto L218
L217:
	;
	v776 = int32(2)
	goto L218
L218:
	;
	v778 = v771
	v779 = v776
	goto L210
L219:
	;
	v786 = v781 + int32(1)
	v787 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786)), 0, 1))))
	v789 = v787 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v789) {
		v833 = v660
		goto L67
	} else {
		goto L220
	}
L220:
	;
	v793 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 2, 1))))
	if base.Ui32(v793-int32(48)) <= base.Ui32(int32(9)) {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	if v787 == int32(48) {
		v833 = v660
		goto L67
	} else {
		goto L224
	}
L222:
	;
	v820 = v789
	v821 = int32(1)
	goto L223
L223:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 15, 1))) = uint8(v820)
	v824 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786+v821)), 0, 1))))
	v833 = base.B2i32(v824 == int32(0))
	goto L67
L224:
	;
	v800 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 3, 1))))
	v801 = int32(48)
	v802 = v800 - v801
	v803 = int32(10)
	v807 = v789*v803 + v793 - v801
	v812 = base.B2i32(base.Ui32(v802) < base.Ui32(v803))
	if base.Ui32(v802) < base.Ui32(v803) {
		goto L225
	} else {
		goto L226
	}
L225:
	;
	v813 = v802 + v807*v803
	goto L227
L226:
	;
	v813 = v807
	goto L227
L227:
	;
	if base.Ui32(int32(255)) < base.Ui32(v813) {
		v833 = v660
		goto L67
	} else {
		goto L228
	}
L228:
	;
	if base.Ui32(v802) < base.Ui32(v803) {
		goto L229
	} else {
		goto L230
	}
L229:
	;
	v818 = int32(3)
	goto L231
L230:
	;
	v818 = int32(2)
	goto L231
L231:
	;
	v820 = v813
	v821 = v818
	goto L223
L232:
	;
	v846 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16, 2))))
	if v846 != int32(2) {
		goto L33
	} else {
		goto L233
	}
L233:
	;
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	if v849 != 0 {
		goto L33
	} else {
		goto L234
	}
L234:
	;
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
	if v850 != 0 {
		goto L33
	} else {
		goto L235
	}
L235:
	;
	v851 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 1))))
	if v851 != 0 {
		goto L237
	} else {
		goto L238
	}
L236:
	;
	v863 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 18, 2))))
	if base.Ui32(v863) < base.Ui32(int32(96)) {
		goto L32
	} else {
		goto L244
	}
L237:
	;
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 4)))
	if v859 != 0 {
		goto L33
	} else {
		goto L242
	}
L238:
	;
	v852 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 9, 1))))
	if v852 != 0 {
		goto L237
	} else {
		goto L239
	}
L239:
	;
	v853 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 10, 1))))
	if v853 != int32(255) {
		goto L237
	} else {
		goto L240
	}
L240:
	;
	v856 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 11, 1))))
	if v856 == int32(255) {
		goto L236
	} else {
		goto L241
	}
L241:
	;
	goto L237
L242:
	;
	v860 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 15, 1))))
	if base.Ui32(v860) < base.Ui32(int32(2)) {
		goto L33
	} else {
		goto L243
	}
L243:
	;
	goto L236
L244:
	;
	v866 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 16, 2))) = uint16(v866)
	v869 = v863 - int32(96)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 18, 2))) = uint16(v869)
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v871
	goto L33
L245:
	;
	goto L31
L246:
	;
	v925 = int32(0)
	v958 = v925
	v960 = v925
	v964 = int32(-1)
	goto L1
}
func F__ZL14spike_shutdownP6st_vioi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(2)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
	m.T0[v7].(func(*base.Module, int32))(m, v5)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return int32(0)
	}
}
func F__ZL14vcol_type_name19enum_vcol_info_type(m *base.Module, l0 int32) int32 {
	var v13 int32
	_ = v13
	switch l0 {
	case 0, 1, 6:
		v13 = int32(8739119)
		return v13
	case 2:
		return int32(8728568)
	case 3, 4:
		return int32(8764256)
	case 5:
		return int32(8765733)
	default:
		if l0 == int32(127) {
			return int32(8792350)
		} else {
			v13 = int32(0)
			return v13
		}
	}
}
