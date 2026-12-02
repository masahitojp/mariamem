package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL15buf_load_status15status_severityPKcz(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	v5 = m.G0
	v7 = v5 - int32(160)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4))) = l2
	v12 = F_vsnprintf(m, int32(27738232), int32(4128), l1, l2)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		if l0&int32(1) == int32(0) {
			v19 = v7 + int32(12)
			base.MemoryFill(m, v19, int32(0), int32(140))
			v25 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v19)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(27738232)
				v31 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v25, v7+int32(156))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					v33 = int32(m.ExcTag)
					v34 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZN2ib4infoD2Ev(m, v25)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
					} else {
						{
							m.ExcTag = uint32(v33)
							m.ExcVals[0] = uint64(v34)
							m.ExcPending = 1
						}
					}
					return
				} else {
					F__ZN2ib4infoD2Ev(m, v25)
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return
					} else {
						m.G0 = v7 + int32(160)
						return
					}
				}
			}
		} else {
			v41 = v7 + int32(12)
			base.MemoryFill(m, v41, int32(0), int32(140))
			v47 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v41)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 156, 4))) = int32(27738232)
				v53 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v47, v7+int32(156))
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					v55 = int32(m.ExcTag)
					v56 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZN2ib5errorD2Ev(m, v47)
					mBase = m.M
					v60 = m.ExcPending
					if v60 != 0 {
					} else {
						{
							m.ExcTag = uint32(v55)
							m.ExcVals[0] = uint64(v56)
							m.ExcPending = 1
						}
					}
					return
				} else {
					F__ZN2ib5errorD2Ev(m, v47)
					mBase = m.M
					v63 = m.ExcPending
					if v63 != 0 {
						return
					} else {
						m.G0 = v7 + int32(160)
						return
					}
				}
			}
		}
	}
}
func F__ZL15buffpek_comparePvPKvS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32, int32) int32)(m, v4, v5, v6)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}
func F__ZL15create_func_notP11my_xpath_stPP4Itemj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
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
	var v31 int64
	_ = v31
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v56 int64
	_ = v56
	var v61 int64
	_ = v61
	var v66 int32
	_ = v66
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 20, 4)))
	v10 = F_alloc_root(m, v8, int32(136))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v10 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v22 = F__ZL12nodeset2boolP11my_xpath_stP4Item(m, l0, v21)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				v24 = F__ZN4ItemC2EP3THD(m, v10, v20)
				mBase = m.M
				v25 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 4))) = v25
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 4))) = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 112, 1))) = uint8(v25)
				v31 = int64(0)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 104, 8))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 4))) = v22
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 120, 8))) = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16360184)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4))) = v24 + int32(88)
				v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 2))))
				v43 = v41 & int32(65531)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 2))) = uint16(v43)
				v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 70, 2))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 8))) = int64(957777707015)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = int32(18519836)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16361128)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 70, 2))) = uint16(v45)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 128, 4))) = int32(16225476)
				v56 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16224576)
				v61 = v56 * int64(21)
				if base.I32_wrap_i64(int64(base.Ui64(v61)>>(uint(int64(32))%64))) != 0 {
					v66 = int32(-1)
				} else {
					v66 = base.I32_wrap_i64(v61)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v66
				return v10
			}
		} else {
			return v10
		}
	}
}
func F__ZL15create_log_fileby(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v19 int64
	_ = v19
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	var v29 int32
	_ = v29
	var v32 int64
	_ = v32
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v85 int64
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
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
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int64
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int64
	_ = v126
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int64
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int64
	_ = v158
	var v159 int32
	_ = v159
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int64
	_ = v193
	var v195 int64
	_ = v195
	var v197 int64
	_ = v197
	var v200 int64
	_ = v200
	var v202 int64
	_ = v202
	var v204 int64
	_ = v204
	var v206 int64
	_ = v206
	var v230 int32
	_ = v230
	var v231, v231__h uint64
	_, _ = v231, v231__h
	var v232 int32
	_ = v232
	var v236, v236__h uint64
	_, _ = v236, v236__h
	var v244 int32
	_ = v244
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v264 int32
	_ = v264
	var v272, v272__h uint64
	_, _ = v272, v272__h
	var v276 int32
	_ = v276
	var v285 int64
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v302 int64
	_ = v302
	var v303 int32
	_ = v303
	var v305 int64
	_ = v305
	var v312 int64
	_ = v312
	var v315 int64
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int64
	_ = v323
	var v329 int32
	_ = v329
	var v332 int64
	_ = v332
	var v335 int64
	_ = v335
	var v336 int64
	_ = v336
	var v340 int32
	_ = v340
	var v342 int64
	_ = v342
	var v343 int64
	_ = v343
	var v345 int64
	_ = v345
	var v350 int64
	_ = v350
	var v357 int64
	_ = v357
	var v358 int64
	_ = v358
	var v363 int64
	_ = v363
	var v370 int64
	_ = v370
	var v371 int64
	_ = v371
	var v376 int64
	_ = v376
	var v383 int64
	_ = v383
	var v384 int64
	_ = v384
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v391 int64
	_ = v391
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v455 int32
	_ = v455
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v503 int32
	_ = v503
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v520 int32
	_ = v520
	var v521 int64
	_ = v521
	var v522 int32
	_ = v522
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v567 int32
	_ = v567
	var v572 int32
	_ = v572
	var v578 int32
	_ = v578
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v595 int32
	_ = v595
	var v596 int64
	_ = v596
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v608 int64
	_ = v608
	var v609 int32
	_ = v609
	var v611 int64
	_ = v611
	var v618 int64
	_ = v618
	var v621 int64
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v629 int64
	_ = v629
	var v635 int32
	_ = v635
	var v638 int64
	_ = v638
	var v641 int64
	_ = v641
	var v642 int64
	_ = v642
	var v646 int32
	_ = v646
	var v648 int64
	_ = v648
	var v649 int64
	_ = v649
	var v651 int64
	_ = v651
	var v656 int64
	_ = v656
	var v663 int64
	_ = v663
	var v664 int64
	_ = v664
	var v669 int64
	_ = v669
	var v676 int64
	_ = v676
	var v677 int64
	_ = v677
	var v682 int64
	_ = v682
	var v689 int64
	_ = v689
	var v690 int64
	_ = v690
	var v692 int32
	_ = v692
	var v697 int64
	_ = v697
	var v702 int32
	_ = v702
	var v711 int32
	_ = v711
	var v720 int32
	_ = v720
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v737 int32
	_ = v737
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v793 int32
	_ = v793
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v816 int32
	_ = v816
	var v818 int32
	_ = v818
	var v820 int32
	_ = v820
	var v831 int32
	_ = v831
	var v837 int32
	_ = v837
	var v838 int64
	_ = v838
	var v841 int32
	_ = v841
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v853 int32
	_ = v853
	var v856 int64
	_ = v856
	var v860 int32
	_ = v860
	var v864 int32
	_ = v864
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v872 int32
	_ = v872
	var v876 int32
	_ = v876
	var v879 int64
	_ = v879
	v2 = l1
	v8 = m.G0
	v10 = v8 - int32(176)
	m.G0 = v10
	F__ZL16delete_log_filesv(m)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27619088, 0, 8)))
		v21 = v19 - int64(12288)
		v22 = int64(10)
		v23 = base.I64_div_u_s(v21, v22)
		v24 = v21 - v23
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744240, 0, 8))) = v24
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
		v32 = v24 - base.I64_extend_i32_s(int32(48)<<(uint(v29)%32))
		v34 = base.I64_div_u_s(v32, v22)
		v35 = v32 - v34
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744256, 0, 8))) = v35
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744248, 0, 8))) = v35 - int64(base.Ui64(v35)>>(uint(int64(3))%64))
		F__Z17get_log_file_pathPKc(m, v10+int32(164), int32(8818138))
		mBase = m.M
		v46 = m.ExcPending
		if v46 != 0 {
			return int32(0)
		} else {
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
			v50 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
			if v50 < int32(0) {
				v53 = v47
			} else {
				v53 = v10 + int32(164)
			}
			v54 = int32(0)
			v59 = F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m, v53, v54, int32(101), v54, v10+int32(163))
			mBase = m.M
			v60 = m.ExcPending
			if v60 != 0 {
				return int32(0)
			} else {
				v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
				v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 163, 1))))
				if v62 == int32(0) {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 168, 4)))
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
					v70 = base.B2i32(v61 < int32(0))
					if v61 < int32(0) {
						v71 = v66
					} else {
						v71 = v10 + int32(164)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v71
					if v61 < int32(0) {
						v73 = v65
					} else {
						v73 = v61
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v73
					F__Z15sql_print_errorPKcz(m, int32(8505136), v10)
					mBase = m.M
					v77 = m.ExcPending
					if v77 != 0 {
						v837 = int32(m.ExcTag)
						v838 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v841 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
						if v841 < int32(0) {
							v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
							v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
							if v845 == int32(0) {
							} else {
								v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v849 == int32(0) {
								} else {
									v853 = F_malloc_usable_size(m, v845)
									mBase = m.M
									v856 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v853))
								}
							}
							F_dlfree(m, v845)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v837)
							m.ExcVals[0] = uint64(v838)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						v793 = int32(27744040)
						for {
							v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
							v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
							v805 = int32(1)
							v809 = v804 & int32(2147483647)
							if v809 != v805 {
								v812 = v804 - v805
							} else {
								v812 = int32(0)
							}
							if v809 != int32(2147483647) {
								v816 = v812
							} else {
								v816 = int32(0)
							}
							v818 = base.AtomicRmwCmpxchg32(m, v793, int32(0), v804, v816)
							if v818 != v804 {
								continue
							} else {
								break
							}
							break
						}
						if v816 != 0 {
						} else {
							v820 = int32(0)
							if base.B2i32(v803 == v820)&base.B2i32(v820 <= v804) != 0 {
							} else {
								F___wasilibc_futex_wake_wasix(m, v793, v809)
								mBase = m.M
							}
						}
						v831 = F___pthread_mutex_unlock(m, int32(18740352))
						mBase = m.M
						v860 = int32(11)
						v864 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
						if v864 < int32(0) {
							v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
							v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
							if v868 == int32(0) {
							} else {
								v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v872 == int32(0) {
								} else {
									v876 = F_malloc_usable_size(m, v868)
									mBase = m.M
									v879 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v876))
								}
							}
							F_dlfree(m, v868)
							mBase = m.M
						} else {
						}
						m.G0 = v10 + int32(176)
						return v860
					}
				} else {
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
					if v61 < int32(0) {
						v83 = v78
					} else {
						v83 = v10 + int32(164)
					}
					v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27619088, 0, 8)))
					v87 = F__Z16os_file_set_sizePKciyb(m, v83, v59, v85, int32(0))
					mBase = m.M
					v88 = m.ExcPending
					if v88 != 0 {
						v837 = int32(m.ExcTag)
						v838 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v841 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
						if v841 < int32(0) {
							v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
							v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
							if v845 == int32(0) {
							} else {
								v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v849 == int32(0) {
								} else {
									v853 = F_malloc_usable_size(m, v845)
									mBase = m.M
									v856 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v853))
								}
							}
							F_dlfree(m, v845)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v837)
							m.ExcVals[0] = uint64(v838)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 163, 1))) = uint8(v87)
						if v87 == int32(0) {
							v93 = v10 + int32(20)
							base.MemoryFill(m, v93, int32(0), int32(140))
							v99 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v93)
							mBase = m.M
							v100 = m.ExcPending
							if v100 != 0 {
								v837 = int32(m.ExcTag)
								v838 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v841 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
								if v841 < int32(0) {
									v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
									v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
									if v845 == int32(0) {
									} else {
										v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v849 == int32(0) {
										} else {
											v853 = F_malloc_usable_size(m, v845)
											mBase = m.M
											v856 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v853))
										}
									}
									F_dlfree(m, v845)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v837)
									m.ExcVals[0] = uint64(v838)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8921840)
								v105 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v99, v10+int32(8))
								mBase = m.M
								v106 = m.ExcPending
								if v106 != 0 {
									v125 = int32(m.ExcTag)
									v126 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									F__ZN2ib5errorD2Ev(m, v99)
									mBase = m.M
									v130 = m.ExcPending
									if v130 != 0 {
									} else {
										{
											m.ExcTag = uint32(v125)
											m.ExcVals[0] = uint64(v126)
											m.ExcPending = 1
										}
									}
									v837 = int32(m.ExcTag)
									v838 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v841 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
									if v841 < int32(0) {
										v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
										v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
										if v845 == int32(0) {
										} else {
											v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v849 == int32(0) {
											} else {
												v853 = F_malloc_usable_size(m, v845)
												mBase = m.M
												v856 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v853))
											}
										}
										F_dlfree(m, v845)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v837)
										m.ExcVals[0] = uint64(v838)
										m.ExcPending = 1
									}
									return int32(0)
								} else {
									v109 = F__ZN2ib6loggerlsINSt3__212basic_stringIcNS2_11char_traitsIcEENS2_9allocatorIcEEEEEERS0_RKT_(m, v105, v10+int32(164))
									mBase = m.M
									v110 = m.ExcPending
									if v110 != 0 {
										v125 = int32(m.ExcTag)
										v126 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										F__ZN2ib5errorD2Ev(m, v99)
										mBase = m.M
										v130 = m.ExcPending
										if v130 != 0 {
										} else {
											{
												m.ExcTag = uint32(v125)
												m.ExcVals[0] = uint64(v126)
												m.ExcPending = 1
											}
										}
										v837 = int32(m.ExcTag)
										v838 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v841 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
										if v841 < int32(0) {
											v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
											v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
											if v845 == int32(0) {
											} else {
												v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v849 == int32(0) {
												} else {
													v853 = F_malloc_usable_size(m, v845)
													mBase = m.M
													v856 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v853))
												}
											}
											F_dlfree(m, v845)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v837)
											m.ExcVals[0] = uint64(v838)
											m.ExcPending = 1
										}
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = int32(8919334)
										v115 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v109, v10+int32(8))
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
											v125 = int32(m.ExcTag)
											v126 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											F__ZN2ib5errorD2Ev(m, v99)
											mBase = m.M
											v130 = m.ExcPending
											if v130 != 0 {
											} else {
												{
													m.ExcTag = uint32(v125)
													m.ExcVals[0] = uint64(v126)
													m.ExcPending = 1
												}
											}
											v837 = int32(m.ExcTag)
											v838 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v841 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
											if v841 < int32(0) {
												v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
												v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
												if v845 == int32(0) {
												} else {
													v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v849 == int32(0) {
													} else {
														v853 = F_malloc_usable_size(m, v845)
														mBase = m.M
														v856 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v853))
													}
												}
												F_dlfree(m, v845)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v837)
												m.ExcVals[0] = uint64(v838)
												m.ExcPending = 1
											}
											return int32(0)
										} else {
											v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27619088, 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v118
											v122 = F__ZN2ib6loggerlsINS_9bytes_iecEEERS0_RKT_(m, v115, v10+int32(8))
											mBase = m.M
											v123 = m.ExcPending
											if v123 != 0 {
												v125 = int32(m.ExcTag)
												v126 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												F__ZN2ib5errorD2Ev(m, v99)
												mBase = m.M
												v130 = m.ExcPending
												if v130 != 0 {
												} else {
													{
														m.ExcTag = uint32(v125)
														m.ExcVals[0] = uint64(v126)
														m.ExcPending = 1
													}
												}
												v837 = int32(m.ExcTag)
												v838 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v841 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
												if v841 < int32(0) {
													v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
													v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
													if v845 == int32(0) {
													} else {
														v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v849 == int32(0) {
														} else {
															v853 = F_malloc_usable_size(m, v845)
															mBase = m.M
															v856 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v853))
														}
													}
													F_dlfree(m, v845)
													mBase = m.M
												} else {
												}
												{
													m.ExcTag = uint32(v837)
													m.ExcVals[0] = uint64(v838)
													m.ExcPending = 1
												}
												return int32(0)
											} else {
												F__ZN2ib5errorD2Ev(m, v99)
												mBase = m.M
												v785 = m.ExcPending
												if v785 != 0 {
													v837 = int32(m.ExcTag)
													v838 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v841 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
													if v841 < int32(0) {
														v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
														v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
														if v845 == int32(0) {
														} else {
															v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v849 == int32(0) {
															} else {
																v853 = F_malloc_usable_size(m, v845)
																mBase = m.M
																v856 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v853))
															}
														}
														F_dlfree(m, v845)
														mBase = m.M
													} else {
													}
													{
														m.ExcTag = uint32(v837)
														m.ExcVals[0] = uint64(v838)
														m.ExcPending = 1
													}
													return int32(0)
												} else {
													v788 = F__Z18os_file_close_funci(m, v59)
													mBase = m.M
													v789 = m.ExcPending
													if v789 != 0 {
														v837 = int32(m.ExcTag)
														v838 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v841 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
														if v841 < int32(0) {
															v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
															v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
															if v845 == int32(0) {
															} else {
																v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v849 == int32(0) {
																} else {
																	v853 = F_malloc_usable_size(m, v845)
																	mBase = m.M
																	v856 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v853))
																}
															}
															F_dlfree(m, v845)
															mBase = m.M
														} else {
														}
														{
															m.ExcTag = uint32(v837)
															m.ExcVals[0] = uint64(v838)
															m.ExcPending = 1
														}
														return int32(0)
													} else {
														v793 = int32(27744040)
														for {
															v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
															v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
															v805 = int32(1)
															v809 = v804 & int32(2147483647)
															if v809 != v805 {
																v812 = v804 - v805
															} else {
																v812 = int32(0)
															}
															if v809 != int32(2147483647) {
																v816 = v812
															} else {
																v816 = int32(0)
															}
															v818 = base.AtomicRmwCmpxchg32(m, v793, int32(0), v804, v816)
															if v818 != v804 {
																continue
															} else {
																break
															}
															break
														}
														if v816 != 0 {
														} else {
															v820 = int32(0)
															if base.B2i32(v803 == v820)&base.B2i32(v820 <= v804) != 0 {
															} else {
																F___wasilibc_futex_wake_wasix(m, v793, v809)
																mBase = m.M
															}
														}
														v831 = F___pthread_mutex_unlock(m, int32(18740352))
														mBase = m.M
														v860 = int32(11)
														v864 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
														if v864 < int32(0) {
															v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
															v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
															if v868 == int32(0) {
															} else {
																v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v872 == int32(0) {
																} else {
																	v876 = F_malloc_usable_size(m, v868)
																	mBase = m.M
																	v879 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v876))
																}
															}
															F_dlfree(m, v868)
															mBase = m.M
														} else {
														}
														m.G0 = v10 + int32(176)
														return v860
													}
												}
											}
										}
									}
								}
							}
						} else {
							v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744384, 0, 1))))
							if v136 != 0 {
								v137 = int32(-257976419)
							} else {
								v137 = int32(1349024115)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744228, 0, 4))) = v137
							v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27619088, 0, 8)))
							v141 = F__ZN5log_t6attachE10log_file_ty(m, v59, v140)
							mBase = m.M
							v142 = m.ExcPending
							if v142 != 0 {
								v837 = int32(m.ExcTag)
								v838 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v841 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
								if v841 < int32(0) {
									v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
									v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
									if v845 == int32(0) {
									} else {
										v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v849 == int32(0) {
										} else {
											v853 = F_malloc_usable_size(m, v845)
											mBase = m.M
											v856 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v853))
										}
									}
									F_dlfree(m, v845)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v837)
									m.ExcVals[0] = uint64(v838)
									m.ExcPending = 1
								}
								return int32(0)
							} else {
								if v141 == int32(0) {
									v788 = F__Z18os_file_close_funci(m, v59)
									mBase = m.M
									v789 = m.ExcPending
									if v789 != 0 {
										v837 = int32(m.ExcTag)
										v838 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v841 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
										if v841 < int32(0) {
											v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
											v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
											if v845 == int32(0) {
											} else {
												v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v849 == int32(0) {
												} else {
													v853 = F_malloc_usable_size(m, v845)
													mBase = m.M
													v856 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v853))
												}
											}
											F_dlfree(m, v845)
											mBase = m.M
										} else {
										}
										{
											m.ExcTag = uint32(v837)
											m.ExcVals[0] = uint64(v838)
											m.ExcPending = 1
										}
										return int32(0)
									} else {
										v793 = int32(27744040)
										for {
											v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
											v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
											v805 = int32(1)
											v809 = v804 & int32(2147483647)
											if v809 != v805 {
												v812 = v804 - v805
											} else {
												v812 = int32(0)
											}
											if v809 != int32(2147483647) {
												v816 = v812
											} else {
												v816 = int32(0)
											}
											v818 = base.AtomicRmwCmpxchg32(m, v793, int32(0), v804, v816)
											if v818 != v804 {
												continue
											} else {
												break
											}
											break
										}
										if v816 != 0 {
										} else {
											v820 = int32(0)
											if base.B2i32(v803 == v820)&base.B2i32(v820 <= v804) != 0 {
											} else {
												F___wasilibc_futex_wake_wasix(m, v793, v809)
												mBase = m.M
											}
										}
										v831 = F___pthread_mutex_unlock(m, int32(18740352))
										mBase = m.M
										v860 = int32(11)
										v864 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
										if v864 < int32(0) {
											v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
											v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
											if v868 == int32(0) {
											} else {
												v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v872 == int32(0) {
												} else {
													v876 = F_malloc_usable_size(m, v868)
													mBase = m.M
													v879 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v876))
												}
											}
											F_dlfree(m, v868)
											mBase = m.M
										} else {
										}
										m.G0 = v10 + int32(176)
										return v860
									}
								} else {
									v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744228, 0, 4)))
									if v146 < int32(0) {
										v149 = F__Z14log_crypt_initv(m)
										mBase = m.M
										v150 = m.ExcPending
										if v150 != 0 {
											v837 = int32(m.ExcTag)
											v838 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v841 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
											if v841 < int32(0) {
												v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
												v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
												if v845 == int32(0) {
												} else {
													v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v849 == int32(0) {
													} else {
														v853 = F_malloc_usable_size(m, v845)
														mBase = m.M
														v856 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v853))
													}
												}
												F_dlfree(m, v845)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v837)
												m.ExcVals[0] = uint64(v838)
												m.ExcPending = 1
											}
											return int32(0)
										} else {
											if v149 == int32(0) {
												v793 = int32(27744040)
												for {
													v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
													v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
													v805 = int32(1)
													v809 = v804 & int32(2147483647)
													if v809 != v805 {
														v812 = v804 - v805
													} else {
														v812 = int32(0)
													}
													if v809 != int32(2147483647) {
														v816 = v812
													} else {
														v816 = int32(0)
													}
													v818 = base.AtomicRmwCmpxchg32(m, v793, int32(0), v804, v816)
													if v818 != v804 {
														continue
													} else {
														break
													}
													break
												}
												if v816 != 0 {
												} else {
													v820 = int32(0)
													if base.B2i32(v803 == v820)&base.B2i32(v820 <= v804) != 0 {
													} else {
														F___wasilibc_futex_wake_wasix(m, v793, v809)
														mBase = m.M
													}
												}
												v831 = F___pthread_mutex_unlock(m, int32(18740352))
												mBase = m.M
												v860 = int32(11)
												v864 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
												if v864 < int32(0) {
													v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
													v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
													if v868 == int32(0) {
													} else {
														v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v872 == int32(0) {
														} else {
															v876 = F_malloc_usable_size(m, v868)
															mBase = m.M
															v879 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v876))
														}
													}
													F_dlfree(m, v868)
													mBase = m.M
												} else {
												}
												m.G0 = v10 + int32(176)
												return v860
											} else {
												v153 = m.G0
												v155 = v153 - int32(16)
												m.G0 = v155
												v158 = int64(0)
												v159 = int32(0)
												atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8))), uint64(v158))
												atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8))), uint64(v2))
												atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744016), int32(0), 8))), uint64(v2))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744144, 0, 8))) = v2
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744216, 0, 8))) = v2
												atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744168), int32(0), 8))), uint64(v158))
												v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744024, 0, 4)))
												if v176 != 0 {
													v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4)))
													base.MemoryFill(m, v178, int32(0), v176)
												} else {
												}
												v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744024, 0, 4)))
												if v182 != 0 {
													v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
													base.MemoryFill(m, v184, int32(0), v182)
												} else {
												}
												v187 = int32(27744228)
												v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744228, 0, 4)))
												v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744228, 0, 4)))
												v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
												v193 = int64(56)
												v195 = int64(65280)
												v197 = int64(40)
												v200 = int64(16711680)
												v202 = int64(24)
												v204 = int64(4278190080)
												v206 = int64(8)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 8))) = v2<<(uint(v193)%64) | v2&v195<<(uint(v197)%64) | (v2&v200<<(uint(v202)%64) | v2&v204<<(uint(v206)%64)) | (int64(base.Ui64(v2)>>(uint(v206)%64))&v204 | int64(base.Ui64(v2)>>(uint(v202)%64))&v200 | (int64(base.Ui64(v2)>>(uint(v197)%64))&v195 | int64(base.Ui64(v2)>>(uint(v193)%64))))
												v230 = int32(0)
												v232 = int32(16)
												v231, v231__h, v236, v236__h = base.Simd_p_fx846(m, v230, v192, v232)
												v244 = int32(8)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4))) = int32(base.Ui32((v190^base.I32_rotr(v190, v232))&int32(-16711936))>>(uint(v244)%32)) ^ base.I32_rotr(v190, v244)
												if v188 < int32(0) {
													v253 = v192 + int32(48)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4))) = int32(16777216)
													v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547908, 0, 4)))
													v264 = int32(8)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 4, 4))) = int32(base.Ui32((v258^base.I32_rotr(v258, int32(16)))&int32(-16711936))>>(uint(v264)%32)) ^ base.I32_rotr(v258, v264)
													v272, v272__h = base.Simd_p_fx847(m, v253, v264)
													v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547944, 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 24, 4))) = v276
												} else {
												}
												v285 = base.I64_extend_i32_u(int32(-1))
												v286 = v192 + int32(508)
												v290 = (v192 + int32(15)) & int32(-16)
												if base.Ui32(v286) < base.Ui32(v290) {
													v390 = v192
													v391 = v285
												} else {
													if v192 == v290 {
														v390 = v192
														v391 = v285
													} else {
														v293 = int32(0)
														v296 = (v293 - v192) & int32(3)
														if v296 == v293 {
															v320 = v192
															v323 = v285
														} else {
															v299 = v192
															v302 = v285
															v303 = v296
															for {
																v305 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 1))))
																v312 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v305^v302&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
																v315 = v312 ^ int64(base.Ui64(v302)>>(uint(int64(8))%64))
																v316 = int32(1)
																v317 = v299 + v316
																v319 = v303 - v316
																if v319 != 0 {
																	v299 = v317
																	v302 = v315
																	v303 = v319
																	continue
																} else {
																	break
																}
																break
															}
															v320 = v317
															v323 = v315
														}
														if base.Ui32(int32(-4)) < base.Ui32(v192-v290) {
															v390 = v290
															v391 = v323
														} else {
															v329 = v320
															v332 = v323
															for {
																v335 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 1))))
																v336 = int64(255)
																v340 = int32(2)
																v342 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v335^v332&v336)<<(uint(v340)%32))), 16320896, 4))))
																v343 = int64(8)
																v345 = v342 ^ int64(base.Ui64(v332)>>(uint(v343)%64))
																v350 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329+int32(1))), 0, 1))))
																v357 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v350^v345&v336)<<(uint(v340)%32))), 16320896, 4))))
																v358 = int64(base.Ui64(v345)>>(uint(v343)%64)) ^ v357
																v363 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329+v340)), 0, 1))))
																v370 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v363^v358&v336)<<(uint(v340)%32))), 16320896, 4))))
																v371 = int64(base.Ui64(v358)>>(uint(v343)%64)) ^ v370
																v376 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329+int32(3))), 0, 1))))
																v383 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v376^v371&v336)<<(uint(v340)%32))), 16320896, 4))))
																v384 = int64(base.Ui64(v371)>>(uint(v343)%64)) ^ v383
																v386 = v329 + int32(4)
																if v386 != v290 {
																	v329 = v386
																	v332 = v384
																	continue
																} else {
																	break
																}
																break
															}
															v390 = v290
															v391 = v384
														}
													}
												}
												v394 = v286 - v390
												if int32(16) <= v394 {
													v399 = base.I32_wrap_i64(v391)
													v401 = v390
													v403 = v286 - v390
													for {
														v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401+int32(12))), 0, 4)))
														v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401+int32(8))), 0, 4)))
														v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401+int32(4))), 0, 4)))
														v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 4)))
														v415 = v414 ^ v399
														v416 = int32(6)
														v418 = int32(1020)
														v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v415)>>(uint(v416)%32))&v418)), 16322944, 4)))
														v421 = int32(255)
														v423 = int32(2)
														v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415&v421<<(uint(v423)%32))), 16321920, 4)))
														v427 = int32(14)
														v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v415)>>(uint(v427)%32))&v418)), 16323968, 4)))
														v433 = int32(22)
														v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v415)>>(uint(v433)%32))&v418)), 16320896, 4)))
														v439 = v413 ^ (v420 ^ v425 ^ v431 ^ v437)
														v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v439)>>(uint(v416)%32))&v418)), 16322944, 4)))
														v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439&v421<<(uint(v423)%32))), 16321920, 4)))
														v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v439)>>(uint(v427)%32))&v418)), 16323968, 4)))
														v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v439)>>(uint(v433)%32))&v418)), 16320896, 4)))
														v463 = v410 ^ (v444 ^ v449 ^ v455 ^ v461)
														v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v463)>>(uint(v416)%32))&v418)), 16322944, 4)))
														v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463&v421<<(uint(v423)%32))), 16321920, 4)))
														v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v463)>>(uint(v427)%32))&v418)), 16323968, 4)))
														v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v463)>>(uint(v433)%32))&v418)), 16320896, 4)))
														v487 = v407 ^ (v468 ^ v473 ^ v479 ^ v485)
														v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v487)>>(uint(v416)%32))&v418)), 16322944, 4)))
														v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487&v421<<(uint(v423)%32))), 16321920, 4)))
														v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v487)>>(uint(v427)%32))&v418)), 16323968, 4)))
														v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v487)>>(uint(v433)%32))&v418)), 16320896, 4)))
														v510 = v492 ^ v497 ^ v503 ^ v509
														v511 = int32(16)
														v512 = v401 + v511
														v514 = v403 - v511
														if int32(15) < v514 {
															v399 = v510
															v401 = v512
															v403 = v514
															continue
														} else {
															break
														}
														break
													}
													v520 = v512
													v521 = base.I64_extend_i32_u(v510)
													v522 = v514
												} else {
													v520 = v390
													v521 = v391
													v522 = v394
												}
												if int32(8) <= v522 {
													v528 = base.I32_wrap_i64(v521)
													v530 = v520
													v532 = v286 - v520
													for {
														v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530+int32(4))), 0, 4)))
														v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 4)))
														v538 = v537 ^ v528
														v539 = int32(6)
														v541 = int32(1020)
														v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v538)>>(uint(v539)%32))&v541)), 16322944, 4)))
														v544 = int32(255)
														v546 = int32(2)
														v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538&v544<<(uint(v546)%32))), 16321920, 4)))
														v550 = int32(14)
														v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v538)>>(uint(v550)%32))&v541)), 16323968, 4)))
														v556 = int32(22)
														v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v538)>>(uint(v556)%32))&v541)), 16320896, 4)))
														v562 = v536 ^ (v543 ^ v548 ^ v554 ^ v560)
														v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v562)>>(uint(v539)%32))&v541)), 16322944, 4)))
														v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562&v544<<(uint(v546)%32))), 16321920, 4)))
														v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v562)>>(uint(v550)%32))&v541)), 16323968, 4)))
														v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v562)>>(uint(v556)%32))&v541)), 16320896, 4)))
														v585 = v567 ^ v572 ^ v578 ^ v584
														v586 = int32(8)
														v587 = v530 + v586
														v589 = v532 - v586
														if int32(7) < v589 {
															v528 = v585
															v530 = v587
															v532 = v589
															continue
														} else {
															break
														}
														break
													}
													v595 = v587
													v596 = base.I64_extend_i32_u(v585)
												} else {
													v595 = v520
													v596 = v521
												}
												if v595 == v286 {
													v697 = v596
												} else {
													v602 = (v286 - v595) & int32(3)
													if v602 == int32(0) {
														v626 = v595
														v629 = v596
													} else {
														v605 = v595
														v608 = v596
														v609 = v602
														for {
															v611 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 0, 1))))
															v618 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v611^v608&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
															v621 = v618 ^ int64(base.Ui64(v608)>>(uint(int64(8))%64))
															v622 = int32(1)
															v623 = v605 + v622
															v625 = v609 - v622
															if v625 != 0 {
																v605 = v623
																v608 = v621
																v609 = v625
																continue
															} else {
																break
															}
															break
														}
														v626 = v623
														v629 = v621
													}
													if base.Ui32(int32(-4)) < base.Ui32(v595-v286) {
														v697 = v629
													} else {
														v635 = v626
														v638 = v629
														for {
															v641 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 0, 1))))
															v642 = int64(255)
															v646 = int32(2)
															v648 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v641^v638&v642)<<(uint(v646)%32))), 16320896, 4))))
															v649 = int64(8)
															v651 = v648 ^ int64(base.Ui64(v638)>>(uint(v649)%64))
															v656 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+int32(1))), 0, 1))))
															v663 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v656^v651&v642)<<(uint(v646)%32))), 16320896, 4))))
															v664 = int64(base.Ui64(v651)>>(uint(v649)%64)) ^ v663
															v669 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+v646)), 0, 1))))
															v676 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v669^v664&v642)<<(uint(v646)%32))), 16320896, 4))))
															v677 = int64(base.Ui64(v664)>>(uint(v649)%64)) ^ v676
															v682 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+int32(3))), 0, 1))))
															v689 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v682^v677&v642)<<(uint(v646)%32))), 16320896, 4))))
															v690 = int64(base.Ui64(v677)>>(uint(v649)%64)) ^ v689
															v692 = v635 + int32(4)
															if v692 != v286 {
																v635 = v692
																v638 = v690
																continue
															} else {
																break
															}
															break
														}
														v697 = v690
													}
												}
												v702 = base.I32_wrap_i64(v697) ^ int32(-1)
												v711 = int32(8)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 508, 4))) = int32(base.Ui32((v702^base.I32_rotr(v702, int32(16)))&int32(-16711936))>>(uint(v711)%32)) ^ base.I32_rotr(v702, v711)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 12, 4))) = int32(4096)
												v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4))) = v720
												F__ZN10log_file_t5writeEyN3st_4spanIKhEE(m, int32(27744180), int64(0), v155+v711)
												mBase = m.M
												v727 = m.ExcPending
												if v727 != 0 {
													v837 = int32(m.ExcTag)
													v838 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v841 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
													if v841 < int32(0) {
														v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
														v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
														if v845 == int32(0) {
														} else {
															v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
															if v849 == int32(0) {
															} else {
																v853 = F_malloc_usable_size(m, v845)
																mBase = m.M
																v856 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v853))
															}
														}
														F_dlfree(m, v845)
														mBase = m.M
													} else {
													}
													{
														m.ExcTag = uint32(v837)
														m.ExcVals[0] = uint64(v838)
														m.ExcPending = 1
													}
													return int32(0)
												} else {
													v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
													base.MemoryFill(m, v729, int32(0), int32(512))
													m.G0 = v155 + int32(16)
													if l0 != 0 {
														v737 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744380, 0, 1))) = uint8(v737)
													} else {
													}
													v740 = int32(0)
													base.AtomicStore32_8(m, int32(18737182), v740, v740)
													v743 = int32(27744040)
													for {
														v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
														v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
														v755 = int32(1)
														v759 = v754 & int32(2147483647)
														if v759 != v755 {
															v762 = v754 - v755
														} else {
															v762 = int32(0)
														}
														if v759 != int32(2147483647) {
															v766 = v762
														} else {
															v766 = int32(0)
														}
														v768 = base.AtomicRmwCmpxchg32(m, v743, int32(0), v754, v766)
														if v768 != v754 {
															continue
														} else {
															break
														}
														break
													}
													if v766 != 0 {
													} else {
														v770 = int32(0)
														if base.B2i32(v753 == v770)&base.B2i32(v770 <= v754) != 0 {
														} else {
															F___wasilibc_futex_wake_wasix(m, v743, v759)
															mBase = m.M
														}
													}
													v780 = F___pthread_mutex_unlock(m, int32(18740352))
													mBase = m.M
													F__Z19log_make_checkpointv(m)
													mBase = m.M
													v782 = m.ExcPending
													if v782 != 0 {
														v837 = int32(m.ExcTag)
														v838 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v841 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
														if v841 < int32(0) {
															v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
															v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
															if v845 == int32(0) {
															} else {
																v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v849 == int32(0) {
																} else {
																	v853 = F_malloc_usable_size(m, v845)
																	mBase = m.M
																	v856 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v853))
																}
															}
															F_dlfree(m, v845)
															mBase = m.M
														} else {
														}
														{
															m.ExcTag = uint32(v837)
															m.ExcVals[0] = uint64(v838)
															m.ExcPending = 1
														}
														return int32(0)
													} else {
														v860 = int32(0)
														v864 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
														if v864 < int32(0) {
															v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
															v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
															if v868 == int32(0) {
															} else {
																v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v872 == int32(0) {
																} else {
																	v876 = F_malloc_usable_size(m, v868)
																	mBase = m.M
																	v879 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v876))
																}
															}
															F_dlfree(m, v868)
															mBase = m.M
														} else {
														}
														m.G0 = v10 + int32(176)
														return v860
													}
												}
											}
										}
									} else {
										v153 = m.G0
										v155 = v153 - int32(16)
										m.G0 = v155
										v158 = int64(0)
										v159 = int32(0)
										atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744000), int32(0), 8))), uint64(v158))
										atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744008), int32(0), 8))), uint64(v2))
										atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744016), int32(0), 8))), uint64(v2))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744144, 0, 8))) = v2
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744216, 0, 8))) = v2
										atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744168), int32(0), 8))), uint64(v158))
										v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744024, 0, 4)))
										if v176 != 0 {
											v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744152, 0, 4)))
											base.MemoryFill(m, v178, int32(0), v176)
										} else {
										}
										v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744024, 0, 4)))
										if v182 != 0 {
											v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
											base.MemoryFill(m, v184, int32(0), v182)
										} else {
										}
										v187 = int32(27744228)
										v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744228, 0, 4)))
										v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744228, 0, 4)))
										v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
										v193 = int64(56)
										v195 = int64(65280)
										v197 = int64(40)
										v200 = int64(16711680)
										v202 = int64(24)
										v204 = int64(4278190080)
										v206 = int64(8)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 8, 8))) = v2<<(uint(v193)%64) | v2&v195<<(uint(v197)%64) | (v2&v200<<(uint(v202)%64) | v2&v204<<(uint(v206)%64)) | (int64(base.Ui64(v2)>>(uint(v206)%64))&v204 | int64(base.Ui64(v2)>>(uint(v202)%64))&v200 | (int64(base.Ui64(v2)>>(uint(v197)%64))&v195 | int64(base.Ui64(v2)>>(uint(v193)%64))))
										v230 = int32(0)
										v232 = int32(16)
										v231, v231__h, v236, v236__h = base.Simd_p_fx846(m, v230, v192, v232)
										v244 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 4))) = int32(base.Ui32((v190^base.I32_rotr(v190, v232))&int32(-16711936))>>(uint(v244)%32)) ^ base.I32_rotr(v190, v244)
										if v188 < int32(0) {
											v253 = v192 + int32(48)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 0, 4))) = int32(16777216)
											v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547908, 0, 4)))
											v264 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 4, 4))) = int32(base.Ui32((v258^base.I32_rotr(v258, int32(16)))&int32(-16711936))>>(uint(v264)%32)) ^ base.I32_rotr(v258, v264)
											v272, v272__h = base.Simd_p_fx847(m, v253, v264)
											v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27547944, 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 24, 4))) = v276
										} else {
										}
										v285 = base.I64_extend_i32_u(int32(-1))
										v286 = v192 + int32(508)
										v290 = (v192 + int32(15)) & int32(-16)
										if base.Ui32(v286) < base.Ui32(v290) {
											v390 = v192
											v391 = v285
										} else {
											if v192 == v290 {
												v390 = v192
												v391 = v285
											} else {
												v293 = int32(0)
												v296 = (v293 - v192) & int32(3)
												if v296 == v293 {
													v320 = v192
													v323 = v285
												} else {
													v299 = v192
													v302 = v285
													v303 = v296
													for {
														v305 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 1))))
														v312 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v305^v302&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
														v315 = v312 ^ int64(base.Ui64(v302)>>(uint(int64(8))%64))
														v316 = int32(1)
														v317 = v299 + v316
														v319 = v303 - v316
														if v319 != 0 {
															v299 = v317
															v302 = v315
															v303 = v319
															continue
														} else {
															break
														}
														break
													}
													v320 = v317
													v323 = v315
												}
												if base.Ui32(int32(-4)) < base.Ui32(v192-v290) {
													v390 = v290
													v391 = v323
												} else {
													v329 = v320
													v332 = v323
													for {
														v335 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 1))))
														v336 = int64(255)
														v340 = int32(2)
														v342 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v335^v332&v336)<<(uint(v340)%32))), 16320896, 4))))
														v343 = int64(8)
														v345 = v342 ^ int64(base.Ui64(v332)>>(uint(v343)%64))
														v350 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329+int32(1))), 0, 1))))
														v357 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v350^v345&v336)<<(uint(v340)%32))), 16320896, 4))))
														v358 = int64(base.Ui64(v345)>>(uint(v343)%64)) ^ v357
														v363 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329+v340)), 0, 1))))
														v370 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v363^v358&v336)<<(uint(v340)%32))), 16320896, 4))))
														v371 = int64(base.Ui64(v358)>>(uint(v343)%64)) ^ v370
														v376 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329+int32(3))), 0, 1))))
														v383 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v376^v371&v336)<<(uint(v340)%32))), 16320896, 4))))
														v384 = int64(base.Ui64(v371)>>(uint(v343)%64)) ^ v383
														v386 = v329 + int32(4)
														if v386 != v290 {
															v329 = v386
															v332 = v384
															continue
														} else {
															break
														}
														break
													}
													v390 = v290
													v391 = v384
												}
											}
										}
										v394 = v286 - v390
										if int32(16) <= v394 {
											v399 = base.I32_wrap_i64(v391)
											v401 = v390
											v403 = v286 - v390
											for {
												v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401+int32(12))), 0, 4)))
												v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401+int32(8))), 0, 4)))
												v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401+int32(4))), 0, 4)))
												v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 4)))
												v415 = v414 ^ v399
												v416 = int32(6)
												v418 = int32(1020)
												v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v415)>>(uint(v416)%32))&v418)), 16322944, 4)))
												v421 = int32(255)
												v423 = int32(2)
												v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415&v421<<(uint(v423)%32))), 16321920, 4)))
												v427 = int32(14)
												v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v415)>>(uint(v427)%32))&v418)), 16323968, 4)))
												v433 = int32(22)
												v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v415)>>(uint(v433)%32))&v418)), 16320896, 4)))
												v439 = v413 ^ (v420 ^ v425 ^ v431 ^ v437)
												v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v439)>>(uint(v416)%32))&v418)), 16322944, 4)))
												v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439&v421<<(uint(v423)%32))), 16321920, 4)))
												v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v439)>>(uint(v427)%32))&v418)), 16323968, 4)))
												v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v439)>>(uint(v433)%32))&v418)), 16320896, 4)))
												v463 = v410 ^ (v444 ^ v449 ^ v455 ^ v461)
												v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v463)>>(uint(v416)%32))&v418)), 16322944, 4)))
												v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463&v421<<(uint(v423)%32))), 16321920, 4)))
												v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v463)>>(uint(v427)%32))&v418)), 16323968, 4)))
												v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v463)>>(uint(v433)%32))&v418)), 16320896, 4)))
												v487 = v407 ^ (v468 ^ v473 ^ v479 ^ v485)
												v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v487)>>(uint(v416)%32))&v418)), 16322944, 4)))
												v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487&v421<<(uint(v423)%32))), 16321920, 4)))
												v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v487)>>(uint(v427)%32))&v418)), 16323968, 4)))
												v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v487)>>(uint(v433)%32))&v418)), 16320896, 4)))
												v510 = v492 ^ v497 ^ v503 ^ v509
												v511 = int32(16)
												v512 = v401 + v511
												v514 = v403 - v511
												if int32(15) < v514 {
													v399 = v510
													v401 = v512
													v403 = v514
													continue
												} else {
													break
												}
												break
											}
											v520 = v512
											v521 = base.I64_extend_i32_u(v510)
											v522 = v514
										} else {
											v520 = v390
											v521 = v391
											v522 = v394
										}
										if int32(8) <= v522 {
											v528 = base.I32_wrap_i64(v521)
											v530 = v520
											v532 = v286 - v520
											for {
												v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530+int32(4))), 0, 4)))
												v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 4)))
												v538 = v537 ^ v528
												v539 = int32(6)
												v541 = int32(1020)
												v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v538)>>(uint(v539)%32))&v541)), 16322944, 4)))
												v544 = int32(255)
												v546 = int32(2)
												v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538&v544<<(uint(v546)%32))), 16321920, 4)))
												v550 = int32(14)
												v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v538)>>(uint(v550)%32))&v541)), 16323968, 4)))
												v556 = int32(22)
												v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v538)>>(uint(v556)%32))&v541)), 16320896, 4)))
												v562 = v536 ^ (v543 ^ v548 ^ v554 ^ v560)
												v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v562)>>(uint(v539)%32))&v541)), 16322944, 4)))
												v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562&v544<<(uint(v546)%32))), 16321920, 4)))
												v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v562)>>(uint(v550)%32))&v541)), 16323968, 4)))
												v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v562)>>(uint(v556)%32))&v541)), 16320896, 4)))
												v585 = v567 ^ v572 ^ v578 ^ v584
												v586 = int32(8)
												v587 = v530 + v586
												v589 = v532 - v586
												if int32(7) < v589 {
													v528 = v585
													v530 = v587
													v532 = v589
													continue
												} else {
													break
												}
												break
											}
											v595 = v587
											v596 = base.I64_extend_i32_u(v585)
										} else {
											v595 = v520
											v596 = v521
										}
										if v595 == v286 {
											v697 = v596
										} else {
											v602 = (v286 - v595) & int32(3)
											if v602 == int32(0) {
												v626 = v595
												v629 = v596
											} else {
												v605 = v595
												v608 = v596
												v609 = v602
												for {
													v611 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 0, 1))))
													v618 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v611^v608&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
													v621 = v618 ^ int64(base.Ui64(v608)>>(uint(int64(8))%64))
													v622 = int32(1)
													v623 = v605 + v622
													v625 = v609 - v622
													if v625 != 0 {
														v605 = v623
														v608 = v621
														v609 = v625
														continue
													} else {
														break
													}
													break
												}
												v626 = v623
												v629 = v621
											}
											if base.Ui32(int32(-4)) < base.Ui32(v595-v286) {
												v697 = v629
											} else {
												v635 = v626
												v638 = v629
												for {
													v641 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 0, 1))))
													v642 = int64(255)
													v646 = int32(2)
													v648 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v641^v638&v642)<<(uint(v646)%32))), 16320896, 4))))
													v649 = int64(8)
													v651 = v648 ^ int64(base.Ui64(v638)>>(uint(v649)%64))
													v656 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+int32(1))), 0, 1))))
													v663 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v656^v651&v642)<<(uint(v646)%32))), 16320896, 4))))
													v664 = int64(base.Ui64(v651)>>(uint(v649)%64)) ^ v663
													v669 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+v646)), 0, 1))))
													v676 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v669^v664&v642)<<(uint(v646)%32))), 16320896, 4))))
													v677 = int64(base.Ui64(v664)>>(uint(v649)%64)) ^ v676
													v682 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+int32(3))), 0, 1))))
													v689 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v682^v677&v642)<<(uint(v646)%32))), 16320896, 4))))
													v690 = int64(base.Ui64(v677)>>(uint(v649)%64)) ^ v689
													v692 = v635 + int32(4)
													if v692 != v286 {
														v635 = v692
														v638 = v690
														continue
													} else {
														break
													}
													break
												}
												v697 = v690
											}
										}
										v702 = base.I32_wrap_i64(v697) ^ int32(-1)
										v711 = int32(8)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 508, 4))) = int32(base.Ui32((v702^base.I32_rotr(v702, int32(16)))&int32(-16711936))>>(uint(v711)%32)) ^ base.I32_rotr(v702, v711)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 12, 4))) = int32(4096)
										v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4))) = v720
										F__ZN10log_file_t5writeEyN3st_4spanIKhEE(m, int32(27744180), int64(0), v155+v711)
										mBase = m.M
										v727 = m.ExcPending
										if v727 != 0 {
											v837 = int32(m.ExcTag)
											v838 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v841 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
											if v841 < int32(0) {
												v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
												v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
												if v845 == int32(0) {
												} else {
													v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v849 == int32(0) {
													} else {
														v853 = F_malloc_usable_size(m, v845)
														mBase = m.M
														v856 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v853))
													}
												}
												F_dlfree(m, v845)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v837)
												m.ExcVals[0] = uint64(v838)
												m.ExcPending = 1
											}
											return int32(0)
										} else {
											v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
											base.MemoryFill(m, v729, int32(0), int32(512))
											m.G0 = v155 + int32(16)
											if l0 != 0 {
												v737 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744380, 0, 1))) = uint8(v737)
											} else {
											}
											v740 = int32(0)
											base.AtomicStore32_8(m, int32(18737182), v740, v740)
											v743 = int32(27744040)
											for {
												v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 4, 4)))
												v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744040, 0, 4)))
												v755 = int32(1)
												v759 = v754 & int32(2147483647)
												if v759 != v755 {
													v762 = v754 - v755
												} else {
													v762 = int32(0)
												}
												if v759 != int32(2147483647) {
													v766 = v762
												} else {
													v766 = int32(0)
												}
												v768 = base.AtomicRmwCmpxchg32(m, v743, int32(0), v754, v766)
												if v768 != v754 {
													continue
												} else {
													break
												}
												break
											}
											if v766 != 0 {
											} else {
												v770 = int32(0)
												if base.B2i32(v753 == v770)&base.B2i32(v770 <= v754) != 0 {
												} else {
													F___wasilibc_futex_wake_wasix(m, v743, v759)
													mBase = m.M
												}
											}
											v780 = F___pthread_mutex_unlock(m, int32(18740352))
											mBase = m.M
											F__Z19log_make_checkpointv(m)
											mBase = m.M
											v782 = m.ExcPending
											if v782 != 0 {
												v837 = int32(m.ExcTag)
												v838 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v841 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
												if v841 < int32(0) {
													v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
													v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
													if v845 == int32(0) {
													} else {
														v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v849 == int32(0) {
														} else {
															v853 = F_malloc_usable_size(m, v845)
															mBase = m.M
															v856 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v853))
														}
													}
													F_dlfree(m, v845)
													mBase = m.M
												} else {
												}
												{
													m.ExcTag = uint32(v837)
													m.ExcVals[0] = uint64(v838)
													m.ExcPending = 1
												}
												return int32(0)
											} else {
												v860 = int32(0)
												v864 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 175, 1))))
												if v864 < int32(0) {
													v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4)))
													v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 164, 4)))
													if v868 == int32(0) {
													} else {
														v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v872 == int32(0) {
														} else {
															v876 = F_malloc_usable_size(m, v868)
															mBase = m.M
															v879 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v876))
														}
													}
													F_dlfree(m, v868)
													mBase = m.M
												} else {
												}
												m.G0 = v10 + int32(176)
												return v860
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
func F__ZL15fix_thd_charsetP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v37 int32
	_ = v37
	if l2 == int32(1) {
		v6 = int32(0)
		v7 = m.G0
		v8 = int32(16)
		v9 = v7 - v8
		m.G0 = v9
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
		v16 = v9 + int32(12)
		v17 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v6, v12, v14, v16)
		mBase = m.M
		v18 = int32(1)
		v19 = v17 ^ v18
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10456, 1))) = uint8(v19)
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2500, 4)))
		v26 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v6, v22, v23, v16)
		mBase = m.M
		v28 = v26 ^ v18
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10457, 1))) = uint8(v28)
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2480, 4)))
		v35 = F__ZN6String16needs_conversionEmPK15charset_info_stS2_Pj(m, v6, v31, v32, v16)
		mBase = m.M
		v37 = v35 ^ v18
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10458, 1))) = uint8(v37)
		m.G0 = v9 + v8
	} else {
	}
	return int32(0)
}
func F__ZL15hton_drop_tableP10handlertonPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	v5 = m.G1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
	v10 = l0
	goto L2
L2:
	;
	if v10 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 700, 4)))
	v51 = m.T0[v50].(func(*base.Module, int32) int64)(m, v20)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L8
	} else {
		goto L20
	}
L4:
	;
	goto L3
L5:
	;
	v36 = m.G1
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(372))), 0, 4)))
	goto L15
L6:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 4)))
	if v16 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v20 = m.T0[v16].(func(*base.Module, int32, int32, int32) int32)(m, v10, int32(0), v9)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	if v20 != 0 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v26 = m.G1
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(368))), 0, 4)))
	goto L11
L11:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v30 == int32(48) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v33 = int32(48)
	goto L14
L13:
	;
	v33 = int32(44)
	goto L14
L14:
	;
	return v33
L15:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 2468, 4)))
	if v40 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v45 = v40
	goto L18
L17:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401348, 0, 4)))
	v43 = F__Z11plugin_lockP3THDP13st_plugin_int(m, v39, v42)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L8
	} else {
		goto L19
	}
L18:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(36))), 0, 4)))
	v10 = v48
	goto L2
L19:
	;
	v45 = v43
	goto L18
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = v51
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 620, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32) int32)(m, v20, l1)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L8
	} else {
		goto L21
	}
L21:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 16, 4)))
	m.T0[v59].(func(*base.Module, int32))(m, v20)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L8
	} else {
		goto L22
	}
L22:
	;
	return v56
}
func F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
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
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v150 int64
	_ = v150
	var v152 int64
	_ = v152
	var v156 int64
	_ = v156
	var v159 int64
	_ = v159
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v186 int64
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v203 int64
	_ = v203
	var v204 int32
	_ = v204
	var v206 int64
	_ = v206
	var v213 int64
	_ = v213
	var v216 int64
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int64
	_ = v224
	var v230 int32
	_ = v230
	var v233 int64
	_ = v233
	var v236 int64
	_ = v236
	var v237 int64
	_ = v237
	var v241 int32
	_ = v241
	var v243 int64
	_ = v243
	var v244 int64
	_ = v244
	var v246 int64
	_ = v246
	var v251 int64
	_ = v251
	var v258 int64
	_ = v258
	var v259 int64
	_ = v259
	var v264 int64
	_ = v264
	var v271 int64
	_ = v271
	var v272 int64
	_ = v272
	var v277 int64
	_ = v277
	var v284 int64
	_ = v284
	var v285 int64
	_ = v285
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v292 int64
	_ = v292
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v422 int64
	_ = v422
	var v423 int32
	_ = v423
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v496 int32
	_ = v496
	var v497 int64
	_ = v497
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v509 int64
	_ = v509
	var v510 int32
	_ = v510
	var v512 int64
	_ = v512
	var v519 int64
	_ = v519
	var v522 int64
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v530 int64
	_ = v530
	var v536 int32
	_ = v536
	var v539 int64
	_ = v539
	var v542 int64
	_ = v542
	var v543 int64
	_ = v543
	var v547 int32
	_ = v547
	var v549 int64
	_ = v549
	var v550 int64
	_ = v550
	var v552 int64
	_ = v552
	var v557 int64
	_ = v557
	var v564 int64
	_ = v564
	var v565 int64
	_ = v565
	var v570 int64
	_ = v570
	var v577 int64
	_ = v577
	var v578 int64
	_ = v578
	var v583 int64
	_ = v583
	var v590 int64
	_ = v590
	var v591 int64
	_ = v591
	var v593 int32
	_ = v593
	var v598 int64
	_ = v598
	var v611 int64
	_ = v611
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v628 int64
	_ = v628
	var v629 int32
	_ = v629
	var v631 int64
	_ = v631
	var v638 int64
	_ = v638
	var v641 int64
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v649 int64
	_ = v649
	var v655 int32
	_ = v655
	var v658 int64
	_ = v658
	var v661 int64
	_ = v661
	var v662 int64
	_ = v662
	var v666 int32
	_ = v666
	var v668 int64
	_ = v668
	var v669 int64
	_ = v669
	var v671 int64
	_ = v671
	var v676 int64
	_ = v676
	var v683 int64
	_ = v683
	var v684 int64
	_ = v684
	var v689 int64
	_ = v689
	var v696 int64
	_ = v696
	var v697 int64
	_ = v697
	var v702 int64
	_ = v702
	var v709 int64
	_ = v709
	var v710 int64
	_ = v710
	var v712 int32
	_ = v712
	var v716 int32
	_ = v716
	var v717 int64
	_ = v717
	var v720 int32
	_ = v720
	var v725 int32
	_ = v725
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v753 int32
	_ = v753
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v770 int32
	_ = v770
	var v775 int32
	_ = v775
	var v781 int32
	_ = v781
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v794 int32
	_ = v794
	var v799 int32
	_ = v799
	var v805 int32
	_ = v805
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v818 int32
	_ = v818
	var v823 int32
	_ = v823
	var v829 int32
	_ = v829
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v846 int32
	_ = v846
	var v847 int64
	_ = v847
	var v848 int32
	_ = v848
	var v854 int32
	_ = v854
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v893 int32
	_ = v893
	var v898 int32
	_ = v898
	var v904 int32
	_ = v904
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v921 int32
	_ = v921
	var v922 int64
	_ = v922
	var v928 int32
	_ = v928
	var v931 int32
	_ = v931
	var v934 int64
	_ = v934
	var v935 int32
	_ = v935
	var v937 int64
	_ = v937
	var v944 int64
	_ = v944
	var v947 int64
	_ = v947
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v955 int64
	_ = v955
	var v961 int32
	_ = v961
	var v964 int64
	_ = v964
	var v967 int64
	_ = v967
	var v968 int64
	_ = v968
	var v972 int32
	_ = v972
	var v974 int64
	_ = v974
	var v975 int64
	_ = v975
	var v977 int64
	_ = v977
	var v982 int64
	_ = v982
	var v989 int64
	_ = v989
	var v990 int64
	_ = v990
	var v995 int64
	_ = v995
	var v1002 int64
	_ = v1002
	var v1003 int64
	_ = v1003
	var v1008 int64
	_ = v1008
	var v1015 int64
	_ = v1015
	var v1016 int64
	_ = v1016
	var v1018 int32
	_ = v1018
	var v1023 int64
	_ = v1023
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1040 int64
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1045 int32
	_ = v1045
	var v1048 int32
	_ = v1048
	var v1051 int32
	_ = v1051
	var v1054 int32
	_ = v1054
	var v1057 int64
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1060 int64
	_ = v1060
	var v1067 int64
	_ = v1067
	var v1070 int64
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1072 int32
	_ = v1072
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1078 int64
	_ = v1078
	var v1084 int32
	_ = v1084
	var v1087 int64
	_ = v1087
	var v1090 int64
	_ = v1090
	var v1091 int64
	_ = v1091
	var v1095 int32
	_ = v1095
	var v1097 int64
	_ = v1097
	var v1098 int64
	_ = v1098
	var v1100 int64
	_ = v1100
	var v1105 int64
	_ = v1105
	var v1112 int64
	_ = v1112
	var v1113 int64
	_ = v1113
	var v1118 int64
	_ = v1118
	var v1125 int64
	_ = v1125
	var v1126 int64
	_ = v1126
	var v1131 int64
	_ = v1131
	var v1138 int64
	_ = v1138
	var v1139 int64
	_ = v1139
	var v1141 int32
	_ = v1141
	var v1145 int32
	_ = v1145
	var v1146 int64
	_ = v1146
	var v1149 int32
	_ = v1149
	var v1154 int32
	_ = v1154
	var v1156 int32
	_ = v1156
	var v1158 int32
	_ = v1158
	var v1162 int32
	_ = v1162
	var v1165 int32
	_ = v1165
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1173 int32
	_ = v1173
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1178 int32
	_ = v1178
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1186 int32
	_ = v1186
	var v1188 int32
	_ = v1188
	var v1192 int32
	_ = v1192
	var v1194 int32
	_ = v1194
	var v1199 int32
	_ = v1199
	var v1204 int32
	_ = v1204
	var v1210 int32
	_ = v1210
	var v1216 int32
	_ = v1216
	var v1218 int32
	_ = v1218
	var v1223 int32
	_ = v1223
	var v1228 int32
	_ = v1228
	var v1234 int32
	_ = v1234
	var v1240 int32
	_ = v1240
	var v1242 int32
	_ = v1242
	var v1247 int32
	_ = v1247
	var v1252 int32
	_ = v1252
	var v1258 int32
	_ = v1258
	var v1264 int32
	_ = v1264
	var v1265 int32
	_ = v1265
	var v1266 int32
	_ = v1266
	var v1267 int32
	_ = v1267
	var v1269 int32
	_ = v1269
	var v1275 int32
	_ = v1275
	var v1276 int64
	_ = v1276
	var v1277 int32
	_ = v1277
	var v1283 int32
	_ = v1283
	var v1285 int32
	_ = v1285
	var v1287 int32
	_ = v1287
	var v1291 int32
	_ = v1291
	var v1292 int32
	_ = v1292
	var v1293 int32
	_ = v1293
	var v1294 int32
	_ = v1294
	var v1296 int32
	_ = v1296
	var v1298 int32
	_ = v1298
	var v1299 int32
	_ = v1299
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1305 int32
	_ = v1305
	var v1309 int32
	_ = v1309
	var v1311 int32
	_ = v1311
	var v1315 int32
	_ = v1315
	var v1317 int32
	_ = v1317
	var v1322 int32
	_ = v1322
	var v1327 int32
	_ = v1327
	var v1333 int32
	_ = v1333
	var v1339 int32
	_ = v1339
	var v1340 int32
	_ = v1340
	var v1341 int32
	_ = v1341
	var v1342 int32
	_ = v1342
	var v1344 int32
	_ = v1344
	var v1350 int32
	_ = v1350
	var v1351 int64
	_ = v1351
	var v1357 int32
	_ = v1357
	var v1360 int32
	_ = v1360
	var v1363 int64
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1366 int64
	_ = v1366
	var v1373 int64
	_ = v1373
	var v1376 int64
	_ = v1376
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1380 int32
	_ = v1380
	var v1381 int32
	_ = v1381
	var v1384 int64
	_ = v1384
	var v1390 int32
	_ = v1390
	var v1393 int64
	_ = v1393
	var v1396 int64
	_ = v1396
	var v1397 int64
	_ = v1397
	var v1401 int32
	_ = v1401
	var v1403 int64
	_ = v1403
	var v1404 int64
	_ = v1404
	var v1406 int64
	_ = v1406
	var v1411 int64
	_ = v1411
	var v1418 int64
	_ = v1418
	var v1419 int64
	_ = v1419
	var v1424 int64
	_ = v1424
	var v1431 int64
	_ = v1431
	var v1432 int64
	_ = v1432
	var v1437 int64
	_ = v1437
	var v1444 int64
	_ = v1444
	var v1445 int64
	_ = v1445
	var v1447 int32
	_ = v1447
	var v1452 int64
	_ = v1452
	var v1461 int32
	_ = v1461
	var v1463 int32
	_ = v1463
	var v1465 int32
	_ = v1465
	var v1468 int32
	_ = v1468
	var v1472 int32
	_ = v1472
	var v1475 int32
	_ = v1475
	var v1480 int32
	_ = v1480
	var v1481 int32
	_ = v1481
	var v1484 int32
	_ = v1484
	var v1492 int64
	_ = v1492
	var v1493 int32
	_ = v1493
	var v1497 int32
	_ = v1497
	var v1500 int32
	_ = v1500
	var v1503 int32
	_ = v1503
	var v1506 int32
	_ = v1506
	var v1509 int64
	_ = v1509
	var v1510 int32
	_ = v1510
	var v1512 int64
	_ = v1512
	var v1519 int64
	_ = v1519
	var v1522 int64
	_ = v1522
	var v1523 int32
	_ = v1523
	var v1524 int32
	_ = v1524
	var v1526 int32
	_ = v1526
	var v1527 int32
	_ = v1527
	var v1530 int64
	_ = v1530
	var v1536 int32
	_ = v1536
	var v1539 int64
	_ = v1539
	var v1542 int64
	_ = v1542
	var v1543 int64
	_ = v1543
	var v1547 int32
	_ = v1547
	var v1549 int64
	_ = v1549
	var v1550 int64
	_ = v1550
	var v1552 int64
	_ = v1552
	var v1557 int64
	_ = v1557
	var v1564 int64
	_ = v1564
	var v1565 int64
	_ = v1565
	var v1570 int64
	_ = v1570
	var v1577 int64
	_ = v1577
	var v1578 int64
	_ = v1578
	var v1583 int64
	_ = v1583
	var v1590 int64
	_ = v1590
	var v1591 int64
	_ = v1591
	var v1593 int32
	_ = v1593
	var v1597 int32
	_ = v1597
	var v1598 int64
	_ = v1598
	var v1601 int32
	_ = v1601
	var v1606 int32
	_ = v1606
	var v1608 int32
	_ = v1608
	var v1610 int32
	_ = v1610
	var v1614 int32
	_ = v1614
	var v1617 int32
	_ = v1617
	var v1620 int32
	_ = v1620
	var v1621 int32
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1623 int32
	_ = v1623
	var v1625 int32
	_ = v1625
	var v1627 int32
	_ = v1627
	var v1628 int32
	_ = v1628
	var v1630 int32
	_ = v1630
	var v1632 int32
	_ = v1632
	var v1634 int32
	_ = v1634
	var v1638 int32
	_ = v1638
	var v1640 int32
	_ = v1640
	var v1644 int32
	_ = v1644
	var v1646 int32
	_ = v1646
	var v1651 int32
	_ = v1651
	var v1656 int32
	_ = v1656
	var v1662 int32
	_ = v1662
	var v1668 int32
	_ = v1668
	var v1670 int32
	_ = v1670
	var v1675 int32
	_ = v1675
	var v1680 int32
	_ = v1680
	var v1686 int32
	_ = v1686
	var v1692 int32
	_ = v1692
	var v1694 int32
	_ = v1694
	var v1699 int32
	_ = v1699
	var v1704 int32
	_ = v1704
	var v1710 int32
	_ = v1710
	var v1716 int32
	_ = v1716
	var v1717 int32
	_ = v1717
	var v1718 int32
	_ = v1718
	var v1719 int32
	_ = v1719
	var v1721 int32
	_ = v1721
	var v1727 int32
	_ = v1727
	var v1728 int64
	_ = v1728
	var v1729 int32
	_ = v1729
	var v1735 int32
	_ = v1735
	var v1737 int32
	_ = v1737
	var v1739 int32
	_ = v1739
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1745 int32
	_ = v1745
	var v1746 int32
	_ = v1746
	var v1748 int32
	_ = v1748
	var v1750 int32
	_ = v1750
	var v1751 int32
	_ = v1751
	var v1753 int32
	_ = v1753
	var v1755 int32
	_ = v1755
	var v1757 int32
	_ = v1757
	var v1761 int32
	_ = v1761
	var v1763 int32
	_ = v1763
	var v1767 int32
	_ = v1767
	var v1769 int32
	_ = v1769
	var v1774 int32
	_ = v1774
	var v1779 int32
	_ = v1779
	var v1785 int32
	_ = v1785
	var v1791 int32
	_ = v1791
	var v1792 int32
	_ = v1792
	var v1793 int32
	_ = v1793
	var v1794 int32
	_ = v1794
	var v1796 int32
	_ = v1796
	var v1802 int32
	_ = v1802
	var v1803 int64
	_ = v1803
	var v1809 int32
	_ = v1809
	var v1812 int32
	_ = v1812
	var v1815 int64
	_ = v1815
	var v1816 int32
	_ = v1816
	var v1818 int64
	_ = v1818
	var v1825 int64
	_ = v1825
	var v1828 int64
	_ = v1828
	var v1829 int32
	_ = v1829
	var v1830 int32
	_ = v1830
	var v1832 int32
	_ = v1832
	var v1833 int32
	_ = v1833
	var v1836 int64
	_ = v1836
	var v1842 int32
	_ = v1842
	var v1845 int64
	_ = v1845
	var v1848 int64
	_ = v1848
	var v1849 int64
	_ = v1849
	var v1853 int32
	_ = v1853
	var v1855 int64
	_ = v1855
	var v1856 int64
	_ = v1856
	var v1858 int64
	_ = v1858
	var v1863 int64
	_ = v1863
	var v1870 int64
	_ = v1870
	var v1871 int64
	_ = v1871
	var v1876 int64
	_ = v1876
	var v1883 int64
	_ = v1883
	var v1884 int64
	_ = v1884
	var v1889 int64
	_ = v1889
	var v1896 int64
	_ = v1896
	var v1897 int64
	_ = v1897
	var v1899 int32
	_ = v1899
	var v1904 int64
	_ = v1904
	var v1911 int32
	_ = v1911
	var v1913 int32
	_ = v1913
	var v1921 int64
	_ = v1921
	var v1922 int32
	_ = v1922
	var v1926 int32
	_ = v1926
	var v1929 int32
	_ = v1929
	var v1932 int32
	_ = v1932
	var v1935 int32
	_ = v1935
	var v1938 int64
	_ = v1938
	var v1939 int32
	_ = v1939
	var v1941 int64
	_ = v1941
	var v1948 int64
	_ = v1948
	var v1951 int64
	_ = v1951
	var v1952 int32
	_ = v1952
	var v1953 int32
	_ = v1953
	var v1955 int32
	_ = v1955
	var v1956 int32
	_ = v1956
	var v1959 int64
	_ = v1959
	var v1965 int32
	_ = v1965
	var v1968 int64
	_ = v1968
	var v1971 int64
	_ = v1971
	var v1972 int64
	_ = v1972
	var v1976 int32
	_ = v1976
	var v1978 int64
	_ = v1978
	var v1979 int64
	_ = v1979
	var v1981 int64
	_ = v1981
	var v1986 int64
	_ = v1986
	var v1993 int64
	_ = v1993
	var v1994 int64
	_ = v1994
	var v1999 int64
	_ = v1999
	var v2006 int64
	_ = v2006
	var v2007 int64
	_ = v2007
	var v2012 int64
	_ = v2012
	var v2019 int64
	_ = v2019
	var v2020 int64
	_ = v2020
	var v2022 int32
	_ = v2022
	var v2026 int32
	_ = v2026
	var v2027 int64
	_ = v2027
	var v2030 int32
	_ = v2030
	var v2035 int32
	_ = v2035
	var v2037 int32
	_ = v2037
	var v2039 int32
	_ = v2039
	var v2043 int32
	_ = v2043
	var v2046 int32
	_ = v2046
	var v2049 int32
	_ = v2049
	var v2050 int32
	_ = v2050
	var v2051 int32
	_ = v2051
	var v2052 int32
	_ = v2052
	var v2054 int32
	_ = v2054
	var v2056 int32
	_ = v2056
	var v2057 int32
	_ = v2057
	var v2059 int32
	_ = v2059
	var v2061 int32
	_ = v2061
	var v2063 int32
	_ = v2063
	var v2067 int32
	_ = v2067
	var v2069 int32
	_ = v2069
	var v2073 int32
	_ = v2073
	var v2075 int32
	_ = v2075
	var v2080 int32
	_ = v2080
	var v2085 int32
	_ = v2085
	var v2091 int32
	_ = v2091
	var v2097 int32
	_ = v2097
	var v2099 int32
	_ = v2099
	var v2104 int32
	_ = v2104
	var v2109 int32
	_ = v2109
	var v2115 int32
	_ = v2115
	var v2121 int32
	_ = v2121
	var v2123 int32
	_ = v2123
	var v2128 int32
	_ = v2128
	var v2133 int32
	_ = v2133
	var v2139 int32
	_ = v2139
	var v2145 int32
	_ = v2145
	var v2146 int32
	_ = v2146
	var v2147 int32
	_ = v2147
	var v2148 int32
	_ = v2148
	var v2150 int32
	_ = v2150
	var v2156 int32
	_ = v2156
	var v2157 int64
	_ = v2157
	var v2158 int32
	_ = v2158
	var v2164 int32
	_ = v2164
	var v2166 int32
	_ = v2166
	var v2168 int32
	_ = v2168
	var v2172 int32
	_ = v2172
	var v2173 int32
	_ = v2173
	var v2174 int32
	_ = v2174
	var v2175 int32
	_ = v2175
	var v2177 int32
	_ = v2177
	var v2179 int32
	_ = v2179
	var v2180 int32
	_ = v2180
	var v2182 int32
	_ = v2182
	var v2184 int32
	_ = v2184
	var v2186 int32
	_ = v2186
	var v2190 int32
	_ = v2190
	var v2192 int32
	_ = v2192
	var v2196 int32
	_ = v2196
	var v2198 int32
	_ = v2198
	var v2203 int32
	_ = v2203
	var v2208 int32
	_ = v2208
	var v2214 int32
	_ = v2214
	var v2220 int32
	_ = v2220
	var v2221 int32
	_ = v2221
	var v2222 int32
	_ = v2222
	var v2223 int32
	_ = v2223
	var v2225 int32
	_ = v2225
	var v2231 int32
	_ = v2231
	var v2232 int64
	_ = v2232
	var v2238 int32
	_ = v2238
	var v2241 int32
	_ = v2241
	var v2244 int64
	_ = v2244
	var v2245 int32
	_ = v2245
	var v2247 int64
	_ = v2247
	var v2254 int64
	_ = v2254
	var v2257 int64
	_ = v2257
	var v2258 int32
	_ = v2258
	var v2259 int32
	_ = v2259
	var v2261 int32
	_ = v2261
	var v2262 int32
	_ = v2262
	var v2265 int64
	_ = v2265
	var v2271 int32
	_ = v2271
	var v2274 int64
	_ = v2274
	var v2277 int64
	_ = v2277
	var v2278 int64
	_ = v2278
	var v2282 int32
	_ = v2282
	var v2284 int64
	_ = v2284
	var v2285 int64
	_ = v2285
	var v2287 int64
	_ = v2287
	var v2292 int64
	_ = v2292
	var v2299 int64
	_ = v2299
	var v2300 int64
	_ = v2300
	var v2305 int64
	_ = v2305
	var v2312 int64
	_ = v2312
	var v2313 int64
	_ = v2313
	var v2318 int64
	_ = v2318
	var v2325 int64
	_ = v2325
	var v2326 int64
	_ = v2326
	var v2328 int32
	_ = v2328
	var v2333 int64
	_ = v2333
	var v2340 int32
	_ = v2340
	var v2342 int32
	_ = v2342
	var v2343 int32
	_ = v2343
	var v2350 int64
	_ = v2350
	var v2351 int32
	_ = v2351
	var v2355 int32
	_ = v2355
	var v2358 int32
	_ = v2358
	var v2361 int32
	_ = v2361
	var v2364 int32
	_ = v2364
	var v2367 int64
	_ = v2367
	var v2368 int32
	_ = v2368
	var v2370 int64
	_ = v2370
	var v2377 int64
	_ = v2377
	var v2380 int64
	_ = v2380
	var v2381 int32
	_ = v2381
	var v2382 int32
	_ = v2382
	var v2384 int32
	_ = v2384
	var v2385 int32
	_ = v2385
	var v2388 int64
	_ = v2388
	var v2394 int32
	_ = v2394
	var v2397 int64
	_ = v2397
	var v2400 int64
	_ = v2400
	var v2401 int64
	_ = v2401
	var v2405 int32
	_ = v2405
	var v2407 int64
	_ = v2407
	var v2408 int64
	_ = v2408
	var v2410 int64
	_ = v2410
	var v2415 int64
	_ = v2415
	var v2422 int64
	_ = v2422
	var v2423 int64
	_ = v2423
	var v2428 int64
	_ = v2428
	var v2435 int64
	_ = v2435
	var v2436 int64
	_ = v2436
	var v2441 int64
	_ = v2441
	var v2448 int64
	_ = v2448
	var v2449 int64
	_ = v2449
	var v2451 int32
	_ = v2451
	var v2455 int32
	_ = v2455
	var v2456 int64
	_ = v2456
	var v2459 int32
	_ = v2459
	var v2464 int32
	_ = v2464
	var v2466 int32
	_ = v2466
	var v2468 int32
	_ = v2468
	var v2472 int32
	_ = v2472
	var v2475 int32
	_ = v2475
	var v2478 int32
	_ = v2478
	var v2479 int32
	_ = v2479
	var v2480 int32
	_ = v2480
	var v2481 int32
	_ = v2481
	var v2483 int32
	_ = v2483
	var v2485 int32
	_ = v2485
	var v2486 int32
	_ = v2486
	var v2488 int32
	_ = v2488
	var v2490 int32
	_ = v2490
	var v2492 int32
	_ = v2492
	var v2496 int32
	_ = v2496
	var v2498 int32
	_ = v2498
	var v2502 int32
	_ = v2502
	var v2504 int32
	_ = v2504
	var v2509 int32
	_ = v2509
	var v2514 int32
	_ = v2514
	var v2520 int32
	_ = v2520
	var v2526 int32
	_ = v2526
	var v2528 int32
	_ = v2528
	var v2533 int32
	_ = v2533
	var v2538 int32
	_ = v2538
	var v2544 int32
	_ = v2544
	var v2550 int32
	_ = v2550
	var v2552 int32
	_ = v2552
	var v2557 int32
	_ = v2557
	var v2562 int32
	_ = v2562
	var v2568 int32
	_ = v2568
	var v2574 int32
	_ = v2574
	var v2575 int32
	_ = v2575
	var v2576 int32
	_ = v2576
	var v2577 int32
	_ = v2577
	var v2579 int32
	_ = v2579
	var v2585 int32
	_ = v2585
	var v2586 int64
	_ = v2586
	var v2587 int32
	_ = v2587
	var v2593 int32
	_ = v2593
	var v2595 int32
	_ = v2595
	var v2597 int32
	_ = v2597
	var v2601 int32
	_ = v2601
	var v2602 int32
	_ = v2602
	var v2603 int32
	_ = v2603
	var v2604 int32
	_ = v2604
	var v2606 int32
	_ = v2606
	var v2608 int32
	_ = v2608
	var v2609 int32
	_ = v2609
	var v2611 int32
	_ = v2611
	var v2613 int32
	_ = v2613
	var v2615 int32
	_ = v2615
	var v2619 int32
	_ = v2619
	var v2621 int32
	_ = v2621
	var v2625 int32
	_ = v2625
	var v2627 int32
	_ = v2627
	var v2632 int32
	_ = v2632
	var v2637 int32
	_ = v2637
	var v2643 int32
	_ = v2643
	var v2649 int32
	_ = v2649
	var v2650 int32
	_ = v2650
	var v2651 int32
	_ = v2651
	var v2652 int32
	_ = v2652
	var v2654 int32
	_ = v2654
	var v2660 int32
	_ = v2660
	var v2661 int64
	_ = v2661
	var v2667 int32
	_ = v2667
	var v2670 int32
	_ = v2670
	var v2673 int64
	_ = v2673
	var v2674 int32
	_ = v2674
	var v2676 int64
	_ = v2676
	var v2683 int64
	_ = v2683
	var v2686 int64
	_ = v2686
	var v2687 int32
	_ = v2687
	var v2688 int32
	_ = v2688
	var v2690 int32
	_ = v2690
	var v2691 int32
	_ = v2691
	var v2694 int64
	_ = v2694
	var v2700 int32
	_ = v2700
	var v2703 int64
	_ = v2703
	var v2706 int64
	_ = v2706
	var v2707 int64
	_ = v2707
	var v2711 int32
	_ = v2711
	var v2713 int64
	_ = v2713
	var v2714 int64
	_ = v2714
	var v2716 int64
	_ = v2716
	var v2721 int64
	_ = v2721
	var v2728 int64
	_ = v2728
	var v2729 int64
	_ = v2729
	var v2734 int64
	_ = v2734
	var v2741 int64
	_ = v2741
	var v2742 int64
	_ = v2742
	var v2747 int64
	_ = v2747
	var v2754 int64
	_ = v2754
	var v2755 int64
	_ = v2755
	var v2757 int32
	_ = v2757
	var v2762 int64
	_ = v2762
	var v2771 int32
	_ = v2771
	var v2773 int32
	_ = v2773
	var v2776 int32
	_ = v2776
	var v2777 int32
	_ = v2777
	var v2780 int32
	_ = v2780
	var v2782 int32
	_ = v2782
	var v2784 int32
	_ = v2784
	var v2785 int32
	_ = v2785
	var v2796 int32
	_ = v2796
	var v2802 int32
	_ = v2802
	var v2807 int32
	_ = v2807
	var v2812 int32
	_ = v2812
	var v2819 int32
	_ = v2819
	var v2825 int32
	_ = v2825
	var v2832 int32
	_ = v2832
	var v2834 int32
	_ = v2834
	var v2839 int32
	_ = v2839
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = int32(2)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if base.Ui32(v20) < base.Ui32(v18) {
		v2839 = v18
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(16)
	return v2839
L2:
	;
	v25 = v20
	v26 = v19
	v30 = int32(0)
	goto L3
L3:
	;
	v37 = v26 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v37
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737184, 0, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
	if base.Ui32(v40+v42) <= base.Ui32(v37) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737184, 0, 4)))
	v143 = v131 - v19
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18737200, 0, 8)))
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744216, 0, 8)))
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744032, 0, 8)))
	v159 = base.I64_div_u_s(base.I64_extend_i32_u((v140-int32(12288))&(v143>>(uint(int32(31))%32))+v143)+(v150-v152), v156-int64(12288))
	v161 = int32(1)
	if base.I32_wrap_i64(v159)&v161^v136 != v161 {
		v2839 = v132
		goto L1
	} else {
		goto L28
	}
L5:
	;
	v47 = v37 - v40 + int32(12288)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v47
	v49 = v47
	goto L7
L6:
	;
	v49 = v37
	goto L7
L7:
	;
	v51 = v25 & int32(15)
	if v51 != 0 {
		v112 = v51
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v119 = v112 + v49
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v119
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737184, 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
	if base.Ui32(v122+v124) <= base.Ui32(v119) {
		goto L23
	} else {
		goto L24
	}
L9:
	;
	v52 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	v54 = v52 & int32(255)
	if v52 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v88 = int32(2)
	if base.Ui32(int32(-32)) <= base.Ui32(v52) {
		v2839 = v88
		goto L1
	} else {
		goto L18
	}
L11:
	;
	v58 = v49 + int32(1)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737184, 0, 4)))
	v62 = int32(12288) - v61
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
	v66 = v65 + v61
	if base.Ui32(v66) <= base.Ui32(v58) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v85 = v54
	goto L13
L13:
	;
	v112 = v85 + int32(15)
	goto L8
L14:
	;
	v68 = v62
	goto L16
L15:
	;
	v68 = int32(0)
	goto L16
L16:
	;
	v69 = v58 + v68
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	if base.Ui32(int32(-65)) < base.Ui32(v52) {
		goto L10
	} else {
		goto L17
	}
L17:
	;
	v85 = v70 | v54<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L13
L18:
	;
	v96 = v69 + int32(1)
	if base.Ui32(v66) <= base.Ui32(v96) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v99 = v62
	goto L21
L20:
	;
	v99 = int32(0)
	goto L21
L21:
	;
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+v99)), 0, 1))))
	v105 = v54<<(uint(int32(16))%32)&int32(2031616) | (v101 | v70<<(uint(int32(8))%32))
	if base.Ui32(int32(1048575)) < base.Ui32(v105+int32(16512)) {
		v2839 = v88
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v112 = v105 + int32(16527)
	goto L8
L23:
	;
	v129 = v119 - v122 + int32(12288)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v129
	v131 = v129
	goto L25
L24:
	;
	v131 = v119
	goto L25
L25:
	;
	v132 = int32(2)
	v133 = v112 + v30
	if base.Ui32(int32(1048575)) < base.Ui32(v133) {
		v2839 = v132
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
	if base.Ui32(int32(2)) <= base.Ui32(v136) {
		v25 = v136
		v26 = v131
		v30 = v133
		goto L3
	} else {
		goto L27
	}
L27:
	;
	goto L4
L28:
	;
	v168 = l1 + v131 + int32(1)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
	v174 = v173 + v140
	if base.Ui32(v174) <= base.Ui32(v168) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v176 = int32(12288) - v140
	goto L31
L30:
	;
	v176 = int32(0)
	goto L31
L31:
	;
	v177 = v168 + v176
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v177
	goto L33
L32:
	;
	if l1 != 0 {
		goto L171
	} else {
		goto L172
	}
L33:
	;
	if base.Ui32(v19) <= base.Ui32(v131) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v1461 = base.I32_wrap_i64(v1452) ^ int32(-1)
	goto L32
L36:
	;
	v186 = base.I64_extend_i32_u(int32(-1))
	v187 = v19 + v143
	v191 = (v19 + int32(15)) & int32(-16)
	if base.Ui32(v187) < base.Ui32(v191) {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	goto L38
L38:
	;
	v611 = base.I64_extend_i32_u(int32(-1))
	v612 = v19 + (v174 - v19)
	v616 = (v19 + int32(15)) & int32(-16)
	if base.Ui32(v612) < base.Ui32(v616) {
		goto L85
	} else {
		goto L86
	}
L39:
	;
	v1461 = base.I32_wrap_i64(v598) ^ int32(-1)
	goto L32
L40:
	;
	v295 = v187 - v291
	if int32(16) <= v295 {
		goto L58
	} else {
		goto L59
	}
L41:
	;
	v291 = v19
	v292 = v186
	goto L40
L42:
	;
	goto L43
L43:
	;
	if v19 == v191 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v291 = v19
	v292 = v186
	goto L40
L45:
	;
	goto L46
L46:
	;
	v194 = int32(0)
	v197 = (v194 - v19) & int32(3)
	if v197 == v194 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v19-v191) {
		v291 = v191
		v292 = v224
		goto L40
	} else {
		goto L54
	}
L48:
	;
	v221 = v19
	v224 = v186
	goto L47
L49:
	;
	goto L50
L50:
	;
	v200 = v19
	v203 = v186
	v204 = v197
	goto L51
L51:
	;
	v206 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
	v213 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v206^v203&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v216 = v213 ^ int64(base.Ui64(v203)>>(uint(int64(8))%64))
	v217 = int32(1)
	v218 = v200 + v217
	v220 = v204 - v217
	if v220 != 0 {
		v200 = v218
		v203 = v216
		v204 = v220
		goto L51
	} else {
		goto L53
	}
L52:
	;
	v221 = v218
	v224 = v216
	goto L47
L53:
	;
	goto L52
L54:
	;
	v230 = v221
	v233 = v224
	goto L55
L55:
	;
	v236 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
	v237 = int64(255)
	v241 = int32(2)
	v243 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v236^v233&v237)<<(uint(v241)%32))), 16320896, 4))))
	v244 = int64(8)
	v246 = v243 ^ int64(base.Ui64(v233)>>(uint(v244)%64))
	v251 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+int32(1))), 0, 1))))
	v258 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v251^v246&v237)<<(uint(v241)%32))), 16320896, 4))))
	v259 = int64(base.Ui64(v246)>>(uint(v244)%64)) ^ v258
	v264 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+v241)), 0, 1))))
	v271 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v264^v259&v237)<<(uint(v241)%32))), 16320896, 4))))
	v272 = int64(base.Ui64(v259)>>(uint(v244)%64)) ^ v271
	v277 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230+int32(3))), 0, 1))))
	v284 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v277^v272&v237)<<(uint(v241)%32))), 16320896, 4))))
	v285 = int64(base.Ui64(v272)>>(uint(v244)%64)) ^ v284
	v287 = v230 + int32(4)
	if v287 != v191 {
		v230 = v287
		v233 = v285
		goto L55
	} else {
		goto L57
	}
L56:
	;
	v291 = v191
	v292 = v285
	goto L40
L57:
	;
	goto L56
L58:
	;
	v300 = base.I32_wrap_i64(v292)
	v302 = v291
	v304 = v187 - v291
	goto L61
L59:
	;
	v421 = v291
	v422 = v292
	v423 = v295
	goto L60
L60:
	;
	if int32(8) <= v423 {
		goto L64
	} else {
		goto L65
	}
L61:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302+int32(12))), 0, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302+int32(8))), 0, 4)))
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302+int32(4))), 0, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v316 = v315 ^ v300
	v317 = int32(6)
	v319 = int32(1020)
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v316)>>(uint(v317)%32))&v319)), 16322944, 4)))
	v322 = int32(255)
	v324 = int32(2)
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316&v322<<(uint(v324)%32))), 16321920, 4)))
	v328 = int32(14)
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v316)>>(uint(v328)%32))&v319)), 16323968, 4)))
	v334 = int32(22)
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v316)>>(uint(v334)%32))&v319)), 16320896, 4)))
	v340 = v314 ^ (v321 ^ v326 ^ v332 ^ v338)
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v340)>>(uint(v317)%32))&v319)), 16322944, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340&v322<<(uint(v324)%32))), 16321920, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v340)>>(uint(v328)%32))&v319)), 16323968, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v340)>>(uint(v334)%32))&v319)), 16320896, 4)))
	v364 = v311 ^ (v345 ^ v350 ^ v356 ^ v362)
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v364)>>(uint(v317)%32))&v319)), 16322944, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364&v322<<(uint(v324)%32))), 16321920, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v364)>>(uint(v328)%32))&v319)), 16323968, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v364)>>(uint(v334)%32))&v319)), 16320896, 4)))
	v388 = v308 ^ (v369 ^ v374 ^ v380 ^ v386)
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v388)>>(uint(v317)%32))&v319)), 16322944, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388&v322<<(uint(v324)%32))), 16321920, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v388)>>(uint(v328)%32))&v319)), 16323968, 4)))
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v388)>>(uint(v334)%32))&v319)), 16320896, 4)))
	v411 = v393 ^ v398 ^ v404 ^ v410
	v412 = int32(16)
	v413 = v302 + v412
	v415 = v304 - v412
	if int32(15) < v415 {
		v300 = v411
		v302 = v413
		v304 = v415
		goto L61
	} else {
		goto L63
	}
L62:
	;
	v421 = v413
	v422 = base.I64_extend_i32_u(v411)
	v423 = v415
	goto L60
L63:
	;
	goto L62
L64:
	;
	v429 = base.I32_wrap_i64(v422)
	v431 = v421
	v433 = v187 - v421
	goto L67
L65:
	;
	v496 = v421
	v497 = v422
	goto L66
L66:
	;
	if v496 == v187 {
		v598 = v497
		goto L70
	} else {
		goto L71
	}
L67:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431+int32(4))), 0, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 4)))
	v439 = v438 ^ v429
	v440 = int32(6)
	v442 = int32(1020)
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v439)>>(uint(v440)%32))&v442)), 16322944, 4)))
	v445 = int32(255)
	v447 = int32(2)
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439&v445<<(uint(v447)%32))), 16321920, 4)))
	v451 = int32(14)
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v439)>>(uint(v451)%32))&v442)), 16323968, 4)))
	v457 = int32(22)
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v439)>>(uint(v457)%32))&v442)), 16320896, 4)))
	v463 = v437 ^ (v444 ^ v449 ^ v455 ^ v461)
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v463)>>(uint(v440)%32))&v442)), 16322944, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463&v445<<(uint(v447)%32))), 16321920, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v463)>>(uint(v451)%32))&v442)), 16323968, 4)))
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v463)>>(uint(v457)%32))&v442)), 16320896, 4)))
	v486 = v468 ^ v473 ^ v479 ^ v485
	v487 = int32(8)
	v488 = v431 + v487
	v490 = v433 - v487
	if int32(7) < v490 {
		v429 = v486
		v431 = v488
		v433 = v490
		goto L67
	} else {
		goto L69
	}
L68:
	;
	v496 = v488
	v497 = base.I64_extend_i32_u(v486)
	goto L66
L69:
	;
	goto L68
L70:
	;
	goto L39
L71:
	;
	v503 = (v187 - v496) & int32(3)
	if v503 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v496-v187) {
		v598 = v530
		goto L70
	} else {
		goto L79
	}
L73:
	;
	v527 = v496
	v530 = v497
	goto L72
L74:
	;
	goto L75
L75:
	;
	v506 = v496
	v509 = v497
	v510 = v503
	goto L76
L76:
	;
	v512 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 1))))
	v519 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v512^v509&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v522 = v519 ^ int64(base.Ui64(v509)>>(uint(int64(8))%64))
	v523 = int32(1)
	v524 = v506 + v523
	v526 = v510 - v523
	if v526 != 0 {
		v506 = v524
		v509 = v522
		v510 = v526
		goto L76
	} else {
		goto L78
	}
L77:
	;
	v527 = v524
	v530 = v522
	goto L72
L78:
	;
	goto L77
L79:
	;
	v536 = v527
	v539 = v530
	goto L80
L80:
	;
	v542 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 1))))
	v543 = int64(255)
	v547 = int32(2)
	v549 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v542^v539&v543)<<(uint(v547)%32))), 16320896, 4))))
	v550 = int64(8)
	v552 = v549 ^ int64(base.Ui64(v539)>>(uint(v550)%64))
	v557 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536+int32(1))), 0, 1))))
	v564 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v557^v552&v543)<<(uint(v547)%32))), 16320896, 4))))
	v565 = int64(base.Ui64(v552)>>(uint(v550)%64)) ^ v564
	v570 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536+v547)), 0, 1))))
	v577 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v570^v565&v543)<<(uint(v547)%32))), 16320896, 4))))
	v578 = int64(base.Ui64(v565)>>(uint(v550)%64)) ^ v577
	v583 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536+int32(3))), 0, 1))))
	v590 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v583^v578&v543)<<(uint(v547)%32))), 16320896, 4))))
	v591 = int64(base.Ui64(v578)>>(uint(v550)%64)) ^ v590
	v593 = v536 + int32(4)
	if v593 != v187 {
		v536 = v593
		v539 = v591
		goto L80
	} else {
		goto L82
	}
L81:
	;
	v598 = v591
	goto L70
L82:
	;
	goto L81
L83:
	;
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
	v1032 = v1030 + int32(12288)
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1040 = base.I64_extend_i32_u(base.I32_wrap_i64(v1023) ^ int32(-1) ^ int32(-1))
	v1041 = v1032 + (v1033 - v1032)
	v1045 = (v1030 + int32(12303)) & int32(-16)
	if base.Ui32(v1041) < base.Ui32(v1045) {
		goto L129
	} else {
		goto L130
	}
L84:
	;
	v720 = v612 - v716
	if int32(16) <= v720 {
		goto L102
	} else {
		goto L103
	}
L85:
	;
	v716 = v19
	v717 = v611
	goto L84
L86:
	;
	goto L87
L87:
	;
	if v19 == v616 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v716 = v19
	v717 = v611
	goto L84
L89:
	;
	goto L90
L90:
	;
	v619 = int32(0)
	v622 = (v619 - v19) & int32(3)
	if v622 == v619 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v19-v616) {
		v716 = v616
		v717 = v649
		goto L84
	} else {
		goto L98
	}
L92:
	;
	v646 = v19
	v649 = v611
	goto L91
L93:
	;
	goto L94
L94:
	;
	v625 = v19
	v628 = v611
	v629 = v622
	goto L95
L95:
	;
	v631 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 1))))
	v638 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v631^v628&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v641 = v638 ^ int64(base.Ui64(v628)>>(uint(int64(8))%64))
	v642 = int32(1)
	v643 = v625 + v642
	v645 = v629 - v642
	if v645 != 0 {
		v625 = v643
		v628 = v641
		v629 = v645
		goto L95
	} else {
		goto L97
	}
L96:
	;
	v646 = v643
	v649 = v641
	goto L91
L97:
	;
	goto L96
L98:
	;
	v655 = v646
	v658 = v649
	goto L99
L99:
	;
	v661 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))))
	v662 = int64(255)
	v666 = int32(2)
	v668 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v661^v658&v662)<<(uint(v666)%32))), 16320896, 4))))
	v669 = int64(8)
	v671 = v668 ^ int64(base.Ui64(v658)>>(uint(v669)%64))
	v676 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655+int32(1))), 0, 1))))
	v683 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v676^v671&v662)<<(uint(v666)%32))), 16320896, 4))))
	v684 = int64(base.Ui64(v671)>>(uint(v669)%64)) ^ v683
	v689 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655+v666)), 0, 1))))
	v696 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v689^v684&v662)<<(uint(v666)%32))), 16320896, 4))))
	v697 = int64(base.Ui64(v684)>>(uint(v669)%64)) ^ v696
	v702 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655+int32(3))), 0, 1))))
	v709 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v702^v697&v662)<<(uint(v666)%32))), 16320896, 4))))
	v710 = int64(base.Ui64(v697)>>(uint(v669)%64)) ^ v709
	v712 = v655 + int32(4)
	if v712 != v616 {
		v655 = v712
		v658 = v710
		goto L99
	} else {
		goto L101
	}
L100:
	;
	v716 = v616
	v717 = v710
	goto L84
L101:
	;
	goto L100
L102:
	;
	v725 = base.I32_wrap_i64(v717)
	v727 = v716
	v729 = v612 - v716
	goto L105
L103:
	;
	v846 = v716
	v847 = v717
	v848 = v720
	goto L104
L104:
	;
	if int32(8) <= v848 {
		goto L108
	} else {
		goto L109
	}
L105:
	;
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727+int32(12))), 0, 4)))
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727+int32(8))), 0, 4)))
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727+int32(4))), 0, 4)))
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727)), 0, 4)))
	v741 = v740 ^ v725
	v742 = int32(6)
	v744 = int32(1020)
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v741)>>(uint(v742)%32))&v744)), 16322944, 4)))
	v747 = int32(255)
	v749 = int32(2)
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v741&v747<<(uint(v749)%32))), 16321920, 4)))
	v753 = int32(14)
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v741)>>(uint(v753)%32))&v744)), 16323968, 4)))
	v759 = int32(22)
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v741)>>(uint(v759)%32))&v744)), 16320896, 4)))
	v765 = v739 ^ (v746 ^ v751 ^ v757 ^ v763)
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v765)>>(uint(v742)%32))&v744)), 16322944, 4)))
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765&v747<<(uint(v749)%32))), 16321920, 4)))
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v765)>>(uint(v753)%32))&v744)), 16323968, 4)))
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v765)>>(uint(v759)%32))&v744)), 16320896, 4)))
	v789 = v736 ^ (v770 ^ v775 ^ v781 ^ v787)
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v789)>>(uint(v742)%32))&v744)), 16322944, 4)))
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789&v747<<(uint(v749)%32))), 16321920, 4)))
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v789)>>(uint(v753)%32))&v744)), 16323968, 4)))
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v789)>>(uint(v759)%32))&v744)), 16320896, 4)))
	v813 = v733 ^ (v794 ^ v799 ^ v805 ^ v811)
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v813)>>(uint(v742)%32))&v744)), 16322944, 4)))
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813&v747<<(uint(v749)%32))), 16321920, 4)))
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v813)>>(uint(v753)%32))&v744)), 16323968, 4)))
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v813)>>(uint(v759)%32))&v744)), 16320896, 4)))
	v836 = v818 ^ v823 ^ v829 ^ v835
	v837 = int32(16)
	v838 = v727 + v837
	v840 = v729 - v837
	if int32(15) < v840 {
		v725 = v836
		v727 = v838
		v729 = v840
		goto L105
	} else {
		goto L107
	}
L106:
	;
	v846 = v838
	v847 = base.I64_extend_i32_u(v836)
	v848 = v840
	goto L104
L107:
	;
	goto L106
L108:
	;
	v854 = base.I32_wrap_i64(v847)
	v856 = v846
	v858 = v612 - v846
	goto L111
L109:
	;
	v921 = v846
	v922 = v847
	goto L110
L110:
	;
	if v921 == v612 {
		v1023 = v922
		goto L114
	} else {
		goto L115
	}
L111:
	;
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856+int32(4))), 0, 4)))
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 0, 4)))
	v864 = v863 ^ v854
	v865 = int32(6)
	v867 = int32(1020)
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v864)>>(uint(v865)%32))&v867)), 16322944, 4)))
	v870 = int32(255)
	v872 = int32(2)
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v864&v870<<(uint(v872)%32))), 16321920, 4)))
	v876 = int32(14)
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v864)>>(uint(v876)%32))&v867)), 16323968, 4)))
	v882 = int32(22)
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v864)>>(uint(v882)%32))&v867)), 16320896, 4)))
	v888 = v862 ^ (v869 ^ v874 ^ v880 ^ v886)
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v888)>>(uint(v865)%32))&v867)), 16322944, 4)))
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888&v870<<(uint(v872)%32))), 16321920, 4)))
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v888)>>(uint(v876)%32))&v867)), 16323968, 4)))
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v888)>>(uint(v882)%32))&v867)), 16320896, 4)))
	v911 = v893 ^ v898 ^ v904 ^ v910
	v912 = int32(8)
	v913 = v856 + v912
	v915 = v858 - v912
	if int32(7) < v915 {
		v854 = v911
		v856 = v913
		v858 = v915
		goto L111
	} else {
		goto L113
	}
L112:
	;
	v921 = v913
	v922 = base.I64_extend_i32_u(v911)
	goto L110
L113:
	;
	goto L112
L114:
	;
	goto L83
L115:
	;
	v928 = (v612 - v921) & int32(3)
	if v928 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v921-v612) {
		v1023 = v955
		goto L114
	} else {
		goto L123
	}
L117:
	;
	v952 = v921
	v955 = v922
	goto L116
L118:
	;
	goto L119
L119:
	;
	v931 = v921
	v934 = v922
	v935 = v928
	goto L120
L120:
	;
	v937 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v931)), 0, 1))))
	v944 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v937^v934&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v947 = v944 ^ int64(base.Ui64(v934)>>(uint(int64(8))%64))
	v948 = int32(1)
	v949 = v931 + v948
	v951 = v935 - v948
	if v951 != 0 {
		v931 = v949
		v934 = v947
		v935 = v951
		goto L120
	} else {
		goto L122
	}
L121:
	;
	v952 = v949
	v955 = v947
	goto L116
L122:
	;
	goto L121
L123:
	;
	v961 = v952
	v964 = v955
	goto L124
L124:
	;
	v967 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 0, 1))))
	v968 = int64(255)
	v972 = int32(2)
	v974 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v967^v964&v968)<<(uint(v972)%32))), 16320896, 4))))
	v975 = int64(8)
	v977 = v974 ^ int64(base.Ui64(v964)>>(uint(v975)%64))
	v982 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961+int32(1))), 0, 1))))
	v989 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v982^v977&v968)<<(uint(v972)%32))), 16320896, 4))))
	v990 = int64(base.Ui64(v977)>>(uint(v975)%64)) ^ v989
	v995 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961+v972)), 0, 1))))
	v1002 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v995^v990&v968)<<(uint(v972)%32))), 16320896, 4))))
	v1003 = int64(base.Ui64(v990)>>(uint(v975)%64)) ^ v1002
	v1008 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961+int32(3))), 0, 1))))
	v1015 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1008^v1003&v968)<<(uint(v972)%32))), 16320896, 4))))
	v1016 = int64(base.Ui64(v1003)>>(uint(v975)%64)) ^ v1015
	v1018 = v961 + int32(4)
	if v1018 != v612 {
		v961 = v1018
		v964 = v1016
		goto L124
	} else {
		goto L126
	}
L125:
	;
	v1023 = v1016
	goto L114
L126:
	;
	goto L125
L127:
	;
	goto L34
L128:
	;
	v1149 = v1041 - v1145
	if int32(16) <= v1149 {
		goto L146
	} else {
		goto L147
	}
L129:
	;
	v1145 = v1032
	v1146 = v1040
	goto L128
L130:
	;
	goto L131
L131:
	;
	if v1032 == v1045 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v1145 = v1032
	v1146 = v1040
	goto L128
L133:
	;
	goto L134
L134:
	;
	v1048 = int32(0)
	v1051 = (v1048 - v1032) & int32(3)
	if v1051 == v1048 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v1032-v1045) {
		v1145 = v1045
		v1146 = v1078
		goto L128
	} else {
		goto L142
	}
L136:
	;
	v1075 = v1032
	v1078 = v1040
	goto L135
L137:
	;
	goto L138
L138:
	;
	v1054 = v1032
	v1057 = v1040
	v1058 = v1051
	goto L139
L139:
	;
	v1060 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 0, 1))))
	v1067 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1060^v1057&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v1070 = v1067 ^ int64(base.Ui64(v1057)>>(uint(int64(8))%64))
	v1071 = int32(1)
	v1072 = v1054 + v1071
	v1074 = v1058 - v1071
	if v1074 != 0 {
		v1054 = v1072
		v1057 = v1070
		v1058 = v1074
		goto L139
	} else {
		goto L141
	}
L140:
	;
	v1075 = v1072
	v1078 = v1070
	goto L135
L141:
	;
	goto L140
L142:
	;
	v1084 = v1075
	v1087 = v1078
	goto L143
L143:
	;
	v1090 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 0, 1))))
	v1091 = int64(255)
	v1095 = int32(2)
	v1097 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1090^v1087&v1091)<<(uint(v1095)%32))), 16320896, 4))))
	v1098 = int64(8)
	v1100 = v1097 ^ int64(base.Ui64(v1087)>>(uint(v1098)%64))
	v1105 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084+int32(1))), 0, 1))))
	v1112 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1105^v1100&v1091)<<(uint(v1095)%32))), 16320896, 4))))
	v1113 = int64(base.Ui64(v1100)>>(uint(v1098)%64)) ^ v1112
	v1118 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084+v1095)), 0, 1))))
	v1125 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1118^v1113&v1091)<<(uint(v1095)%32))), 16320896, 4))))
	v1126 = int64(base.Ui64(v1113)>>(uint(v1098)%64)) ^ v1125
	v1131 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084+int32(3))), 0, 1))))
	v1138 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1131^v1126&v1091)<<(uint(v1095)%32))), 16320896, 4))))
	v1139 = int64(base.Ui64(v1126)>>(uint(v1098)%64)) ^ v1138
	v1141 = v1084 + int32(4)
	if v1141 != v1045 {
		v1084 = v1141
		v1087 = v1139
		goto L143
	} else {
		goto L145
	}
L144:
	;
	v1145 = v1045
	v1146 = v1139
	goto L128
L145:
	;
	goto L144
L146:
	;
	v1154 = base.I32_wrap_i64(v1146)
	v1156 = v1145
	v1158 = v1041 - v1145
	goto L149
L147:
	;
	v1275 = v1145
	v1276 = v1146
	v1277 = v1149
	goto L148
L148:
	;
	if int32(8) <= v1277 {
		goto L152
	} else {
		goto L153
	}
L149:
	;
	v1162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1156+int32(12))), 0, 4)))
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1156+int32(8))), 0, 4)))
	v1168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1156+int32(4))), 0, 4)))
	v1169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1156)), 0, 4)))
	v1170 = v1169 ^ v1154
	v1171 = int32(6)
	v1173 = int32(1020)
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1170)>>(uint(v1171)%32))&v1173)), 16322944, 4)))
	v1176 = int32(255)
	v1178 = int32(2)
	v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1170&v1176<<(uint(v1178)%32))), 16321920, 4)))
	v1182 = int32(14)
	v1186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1170)>>(uint(v1182)%32))&v1173)), 16323968, 4)))
	v1188 = int32(22)
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1170)>>(uint(v1188)%32))&v1173)), 16320896, 4)))
	v1194 = v1168 ^ (v1175 ^ v1180 ^ v1186 ^ v1192)
	v1199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1194)>>(uint(v1171)%32))&v1173)), 16322944, 4)))
	v1204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1194&v1176<<(uint(v1178)%32))), 16321920, 4)))
	v1210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1194)>>(uint(v1182)%32))&v1173)), 16323968, 4)))
	v1216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1194)>>(uint(v1188)%32))&v1173)), 16320896, 4)))
	v1218 = v1165 ^ (v1199 ^ v1204 ^ v1210 ^ v1216)
	v1223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1218)>>(uint(v1171)%32))&v1173)), 16322944, 4)))
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1218&v1176<<(uint(v1178)%32))), 16321920, 4)))
	v1234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1218)>>(uint(v1182)%32))&v1173)), 16323968, 4)))
	v1240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1218)>>(uint(v1188)%32))&v1173)), 16320896, 4)))
	v1242 = v1162 ^ (v1223 ^ v1228 ^ v1234 ^ v1240)
	v1247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1242)>>(uint(v1171)%32))&v1173)), 16322944, 4)))
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1242&v1176<<(uint(v1178)%32))), 16321920, 4)))
	v1258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1242)>>(uint(v1182)%32))&v1173)), 16323968, 4)))
	v1264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1242)>>(uint(v1188)%32))&v1173)), 16320896, 4)))
	v1265 = v1247 ^ v1252 ^ v1258 ^ v1264
	v1266 = int32(16)
	v1267 = v1156 + v1266
	v1269 = v1158 - v1266
	if int32(15) < v1269 {
		v1154 = v1265
		v1156 = v1267
		v1158 = v1269
		goto L149
	} else {
		goto L151
	}
L150:
	;
	v1275 = v1267
	v1276 = base.I64_extend_i32_u(v1265)
	v1277 = v1269
	goto L148
L151:
	;
	goto L150
L152:
	;
	v1283 = base.I32_wrap_i64(v1276)
	v1285 = v1275
	v1287 = v1041 - v1275
	goto L155
L153:
	;
	v1350 = v1275
	v1351 = v1276
	goto L154
L154:
	;
	if v1350 == v1041 {
		v1452 = v1351
		goto L158
	} else {
		goto L159
	}
L155:
	;
	v1291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285+int32(4))), 0, 4)))
	v1292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 0, 4)))
	v1293 = v1292 ^ v1283
	v1294 = int32(6)
	v1296 = int32(1020)
	v1298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1293)>>(uint(v1294)%32))&v1296)), 16322944, 4)))
	v1299 = int32(255)
	v1301 = int32(2)
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1293&v1299<<(uint(v1301)%32))), 16321920, 4)))
	v1305 = int32(14)
	v1309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1293)>>(uint(v1305)%32))&v1296)), 16323968, 4)))
	v1311 = int32(22)
	v1315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1293)>>(uint(v1311)%32))&v1296)), 16320896, 4)))
	v1317 = v1291 ^ (v1298 ^ v1303 ^ v1309 ^ v1315)
	v1322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1317)>>(uint(v1294)%32))&v1296)), 16322944, 4)))
	v1327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1317&v1299<<(uint(v1301)%32))), 16321920, 4)))
	v1333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1317)>>(uint(v1305)%32))&v1296)), 16323968, 4)))
	v1339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1317)>>(uint(v1311)%32))&v1296)), 16320896, 4)))
	v1340 = v1322 ^ v1327 ^ v1333 ^ v1339
	v1341 = int32(8)
	v1342 = v1285 + v1341
	v1344 = v1287 - v1341
	if int32(7) < v1344 {
		v1283 = v1340
		v1285 = v1342
		v1287 = v1344
		goto L155
	} else {
		goto L157
	}
L156:
	;
	v1350 = v1342
	v1351 = base.I64_extend_i32_u(v1340)
	goto L154
L157:
	;
	goto L156
L158:
	;
	goto L127
L159:
	;
	v1357 = (v1041 - v1350) & int32(3)
	if v1357 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v1350-v1041) {
		v1452 = v1384
		goto L158
	} else {
		goto L167
	}
L161:
	;
	v1381 = v1350
	v1384 = v1351
	goto L160
L162:
	;
	goto L163
L163:
	;
	v1360 = v1350
	v1363 = v1351
	v1364 = v1357
	goto L164
L164:
	;
	v1366 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1360)), 0, 1))))
	v1373 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1366^v1363&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v1376 = v1373 ^ int64(base.Ui64(v1363)>>(uint(int64(8))%64))
	v1377 = int32(1)
	v1378 = v1360 + v1377
	v1380 = v1364 - v1377
	if v1380 != 0 {
		v1360 = v1378
		v1363 = v1376
		v1364 = v1380
		goto L164
	} else {
		goto L166
	}
L165:
	;
	v1381 = v1378
	v1384 = v1376
	goto L160
L166:
	;
	goto L165
L167:
	;
	v1390 = v1381
	v1393 = v1384
	goto L168
L168:
	;
	v1396 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390)), 0, 1))))
	v1397 = int64(255)
	v1401 = int32(2)
	v1403 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1396^v1393&v1397)<<(uint(v1401)%32))), 16320896, 4))))
	v1404 = int64(8)
	v1406 = v1403 ^ int64(base.Ui64(v1393)>>(uint(v1404)%64))
	v1411 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390+int32(1))), 0, 1))))
	v1418 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1411^v1406&v1397)<<(uint(v1401)%32))), 16320896, 4))))
	v1419 = int64(base.Ui64(v1406)>>(uint(v1404)%64)) ^ v1418
	v1424 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390+v1401)), 0, 1))))
	v1431 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1424^v1419&v1397)<<(uint(v1401)%32))), 16320896, 4))))
	v1432 = int64(base.Ui64(v1419)>>(uint(v1404)%64)) ^ v1431
	v1437 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390+int32(3))), 0, 1))))
	v1444 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1437^v1432&v1397)<<(uint(v1401)%32))), 16320896, 4))))
	v1445 = int64(base.Ui64(v1432)>>(uint(v1404)%64)) ^ v1444
	v1447 = v1390 + int32(4)
	if v1447 != v1041 {
		v1390 = v1447
		v1393 = v1445
		goto L168
	} else {
		goto L170
	}
L169:
	;
	v1452 = v1445
	goto L158
L170:
	;
	goto L169
L171:
	;
	v1463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1465 = v1463 + int32(1)
	v1468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737184, 0, 4)))
	v1472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
	if base.Ui32(v1472+v1468) <= base.Ui32(v1465) {
		goto L174
	} else {
		goto L175
	}
L172:
	;
	v2776 = v177
	v2777 = v1461
	goto L173
L173:
	;
	v2780 = int32(0)
	v2782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
	v2784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737184, 0, 4)))
	v2785 = v2782 + v2784
	if base.B2i32(base.Ui32(v2785) <= base.Ui32(v2776+int32(3)))&base.B2i32(v2780 <= v2784-int32(12292)) == v2780 {
		goto L317
	} else {
		goto L318
	}
L174:
	;
	v1475 = int32(12288) - v1468
	goto L176
L175:
	;
	v1475 = int32(0)
	goto L176
L176:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v1465 + v1475
	goto L178
L177:
	;
	v2773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v2776 = v2773
	v2777 = v2771
	goto L173
L178:
	;
	v1480 = v16 + int32(12)
	v1481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1480)), 0, 4)))
	v1484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(8))), 0, 4)))
	if base.Ui32(v1484) <= base.Ui32(v1481) {
		goto L181
	} else {
		goto L182
	}
L179:
	;
	v2771 = base.I32_wrap_i64(v2762) ^ int32(-1)
	goto L177
L181:
	;
	v1492 = base.I64_extend_i32_u(v1461 ^ int32(-1))
	v1493 = v1484 + (v1481 - v1484)
	v1497 = (v1484 + int32(15)) & int32(-16)
	if base.Ui32(v1493) < base.Ui32(v1497) {
		goto L186
	} else {
		goto L187
	}
L182:
	;
	goto L183
L183:
	;
	v1911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
	v1913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737184, 0, 4)))
	v1921 = base.I64_extend_i32_u(v1461 ^ int32(-1))
	v1922 = v1484 + (v1911 + v1913 - v1484)
	v1926 = (v1484 + int32(15)) & int32(-16)
	if base.Ui32(v1922) < base.Ui32(v1926) {
		goto L230
	} else {
		goto L231
	}
L184:
	;
	v2771 = base.I32_wrap_i64(v1904) ^ int32(-1)
	goto L177
L185:
	;
	v1601 = v1493 - v1597
	if int32(16) <= v1601 {
		goto L203
	} else {
		goto L204
	}
L186:
	;
	v1597 = v1484
	v1598 = v1492
	goto L185
L187:
	;
	goto L188
L188:
	;
	if v1484 == v1497 {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	v1597 = v1484
	v1598 = v1492
	goto L185
L190:
	;
	goto L191
L191:
	;
	v1500 = int32(0)
	v1503 = (v1500 - v1484) & int32(3)
	if v1503 == v1500 {
		goto L193
	} else {
		goto L194
	}
L192:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v1484-v1497) {
		v1597 = v1497
		v1598 = v1530
		goto L185
	} else {
		goto L199
	}
L193:
	;
	v1527 = v1484
	v1530 = v1492
	goto L192
L194:
	;
	goto L195
L195:
	;
	v1506 = v1484
	v1509 = v1492
	v1510 = v1503
	goto L196
L196:
	;
	v1512 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1506)), 0, 1))))
	v1519 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1512^v1509&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v1522 = v1519 ^ int64(base.Ui64(v1509)>>(uint(int64(8))%64))
	v1523 = int32(1)
	v1524 = v1506 + v1523
	v1526 = v1510 - v1523
	if v1526 != 0 {
		v1506 = v1524
		v1509 = v1522
		v1510 = v1526
		goto L196
	} else {
		goto L198
	}
L197:
	;
	v1527 = v1524
	v1530 = v1522
	goto L192
L198:
	;
	goto L197
L199:
	;
	v1536 = v1527
	v1539 = v1530
	goto L200
L200:
	;
	v1542 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1536)), 0, 1))))
	v1543 = int64(255)
	v1547 = int32(2)
	v1549 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1542^v1539&v1543)<<(uint(v1547)%32))), 16320896, 4))))
	v1550 = int64(8)
	v1552 = v1549 ^ int64(base.Ui64(v1539)>>(uint(v1550)%64))
	v1557 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1536+int32(1))), 0, 1))))
	v1564 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1557^v1552&v1543)<<(uint(v1547)%32))), 16320896, 4))))
	v1565 = int64(base.Ui64(v1552)>>(uint(v1550)%64)) ^ v1564
	v1570 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1536+v1547)), 0, 1))))
	v1577 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1570^v1565&v1543)<<(uint(v1547)%32))), 16320896, 4))))
	v1578 = int64(base.Ui64(v1565)>>(uint(v1550)%64)) ^ v1577
	v1583 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1536+int32(3))), 0, 1))))
	v1590 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1583^v1578&v1543)<<(uint(v1547)%32))), 16320896, 4))))
	v1591 = int64(base.Ui64(v1578)>>(uint(v1550)%64)) ^ v1590
	v1593 = v1536 + int32(4)
	if v1593 != v1497 {
		v1536 = v1593
		v1539 = v1591
		goto L200
	} else {
		goto L202
	}
L201:
	;
	v1597 = v1497
	v1598 = v1591
	goto L185
L202:
	;
	goto L201
L203:
	;
	v1606 = base.I32_wrap_i64(v1598)
	v1608 = v1597
	v1610 = v1493 - v1597
	goto L206
L204:
	;
	v1727 = v1597
	v1728 = v1598
	v1729 = v1601
	goto L205
L205:
	;
	if int32(8) <= v1729 {
		goto L209
	} else {
		goto L210
	}
L206:
	;
	v1614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1608+int32(12))), 0, 4)))
	v1617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1608+int32(8))), 0, 4)))
	v1620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1608+int32(4))), 0, 4)))
	v1621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1608)), 0, 4)))
	v1622 = v1621 ^ v1606
	v1623 = int32(6)
	v1625 = int32(1020)
	v1627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1622)>>(uint(v1623)%32))&v1625)), 16322944, 4)))
	v1628 = int32(255)
	v1630 = int32(2)
	v1632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622&v1628<<(uint(v1630)%32))), 16321920, 4)))
	v1634 = int32(14)
	v1638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1622)>>(uint(v1634)%32))&v1625)), 16323968, 4)))
	v1640 = int32(22)
	v1644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1622)>>(uint(v1640)%32))&v1625)), 16320896, 4)))
	v1646 = v1620 ^ (v1627 ^ v1632 ^ v1638 ^ v1644)
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1646)>>(uint(v1623)%32))&v1625)), 16322944, 4)))
	v1656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1646&v1628<<(uint(v1630)%32))), 16321920, 4)))
	v1662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1646)>>(uint(v1634)%32))&v1625)), 16323968, 4)))
	v1668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1646)>>(uint(v1640)%32))&v1625)), 16320896, 4)))
	v1670 = v1617 ^ (v1651 ^ v1656 ^ v1662 ^ v1668)
	v1675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1670)>>(uint(v1623)%32))&v1625)), 16322944, 4)))
	v1680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1670&v1628<<(uint(v1630)%32))), 16321920, 4)))
	v1686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1670)>>(uint(v1634)%32))&v1625)), 16323968, 4)))
	v1692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1670)>>(uint(v1640)%32))&v1625)), 16320896, 4)))
	v1694 = v1614 ^ (v1675 ^ v1680 ^ v1686 ^ v1692)
	v1699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1694)>>(uint(v1623)%32))&v1625)), 16322944, 4)))
	v1704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1694&v1628<<(uint(v1630)%32))), 16321920, 4)))
	v1710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1694)>>(uint(v1634)%32))&v1625)), 16323968, 4)))
	v1716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1694)>>(uint(v1640)%32))&v1625)), 16320896, 4)))
	v1717 = v1699 ^ v1704 ^ v1710 ^ v1716
	v1718 = int32(16)
	v1719 = v1608 + v1718
	v1721 = v1610 - v1718
	if int32(15) < v1721 {
		v1606 = v1717
		v1608 = v1719
		v1610 = v1721
		goto L206
	} else {
		goto L208
	}
L207:
	;
	v1727 = v1719
	v1728 = base.I64_extend_i32_u(v1717)
	v1729 = v1721
	goto L205
L208:
	;
	goto L207
L209:
	;
	v1735 = base.I32_wrap_i64(v1728)
	v1737 = v1727
	v1739 = v1493 - v1727
	goto L212
L210:
	;
	v1802 = v1727
	v1803 = v1728
	goto L211
L211:
	;
	if v1802 == v1493 {
		v1904 = v1803
		goto L215
	} else {
		goto L216
	}
L212:
	;
	v1743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1737+int32(4))), 0, 4)))
	v1744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1737)), 0, 4)))
	v1745 = v1744 ^ v1735
	v1746 = int32(6)
	v1748 = int32(1020)
	v1750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1745)>>(uint(v1746)%32))&v1748)), 16322944, 4)))
	v1751 = int32(255)
	v1753 = int32(2)
	v1755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1745&v1751<<(uint(v1753)%32))), 16321920, 4)))
	v1757 = int32(14)
	v1761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1745)>>(uint(v1757)%32))&v1748)), 16323968, 4)))
	v1763 = int32(22)
	v1767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1745)>>(uint(v1763)%32))&v1748)), 16320896, 4)))
	v1769 = v1743 ^ (v1750 ^ v1755 ^ v1761 ^ v1767)
	v1774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1769)>>(uint(v1746)%32))&v1748)), 16322944, 4)))
	v1779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1769&v1751<<(uint(v1753)%32))), 16321920, 4)))
	v1785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1769)>>(uint(v1757)%32))&v1748)), 16323968, 4)))
	v1791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1769)>>(uint(v1763)%32))&v1748)), 16320896, 4)))
	v1792 = v1774 ^ v1779 ^ v1785 ^ v1791
	v1793 = int32(8)
	v1794 = v1737 + v1793
	v1796 = v1739 - v1793
	if int32(7) < v1796 {
		v1735 = v1792
		v1737 = v1794
		v1739 = v1796
		goto L212
	} else {
		goto L214
	}
L213:
	;
	v1802 = v1794
	v1803 = base.I64_extend_i32_u(v1792)
	goto L211
L214:
	;
	goto L213
L215:
	;
	goto L184
L216:
	;
	v1809 = (v1493 - v1802) & int32(3)
	if v1809 == int32(0) {
		goto L218
	} else {
		goto L219
	}
L217:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v1802-v1493) {
		v1904 = v1836
		goto L215
	} else {
		goto L224
	}
L218:
	;
	v1833 = v1802
	v1836 = v1803
	goto L217
L219:
	;
	goto L220
L220:
	;
	v1812 = v1802
	v1815 = v1803
	v1816 = v1809
	goto L221
L221:
	;
	v1818 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1812)), 0, 1))))
	v1825 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1818^v1815&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v1828 = v1825 ^ int64(base.Ui64(v1815)>>(uint(int64(8))%64))
	v1829 = int32(1)
	v1830 = v1812 + v1829
	v1832 = v1816 - v1829
	if v1832 != 0 {
		v1812 = v1830
		v1815 = v1828
		v1816 = v1832
		goto L221
	} else {
		goto L223
	}
L222:
	;
	v1833 = v1830
	v1836 = v1828
	goto L217
L223:
	;
	goto L222
L224:
	;
	v1842 = v1833
	v1845 = v1836
	goto L225
L225:
	;
	v1848 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842)), 0, 1))))
	v1849 = int64(255)
	v1853 = int32(2)
	v1855 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1848^v1845&v1849)<<(uint(v1853)%32))), 16320896, 4))))
	v1856 = int64(8)
	v1858 = v1855 ^ int64(base.Ui64(v1845)>>(uint(v1856)%64))
	v1863 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842+int32(1))), 0, 1))))
	v1870 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1863^v1858&v1849)<<(uint(v1853)%32))), 16320896, 4))))
	v1871 = int64(base.Ui64(v1858)>>(uint(v1856)%64)) ^ v1870
	v1876 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842+v1853)), 0, 1))))
	v1883 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1876^v1871&v1849)<<(uint(v1853)%32))), 16320896, 4))))
	v1884 = int64(base.Ui64(v1871)>>(uint(v1856)%64)) ^ v1883
	v1889 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1842+int32(3))), 0, 1))))
	v1896 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1889^v1884&v1849)<<(uint(v1853)%32))), 16320896, 4))))
	v1897 = int64(base.Ui64(v1884)>>(uint(v1856)%64)) ^ v1896
	v1899 = v1842 + int32(4)
	if v1899 != v1493 {
		v1842 = v1899
		v1845 = v1897
		goto L225
	} else {
		goto L227
	}
L226:
	;
	v1904 = v1897
	goto L215
L227:
	;
	goto L226
L228:
	;
	v2340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744128, 0, 4)))
	v2342 = v2340 + int32(12288)
	v2343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1480)), 0, 4)))
	v2350 = base.I64_extend_i32_u(base.I32_wrap_i64(v2333) ^ int32(-1) ^ int32(-1))
	v2351 = v2342 + (v2343 - v2342)
	v2355 = (v2340 + int32(12303)) & int32(-16)
	if base.Ui32(v2351) < base.Ui32(v2355) {
		goto L274
	} else {
		goto L275
	}
L229:
	;
	v2030 = v1922 - v2026
	if int32(16) <= v2030 {
		goto L247
	} else {
		goto L248
	}
L230:
	;
	v2026 = v1484
	v2027 = v1921
	goto L229
L231:
	;
	goto L232
L232:
	;
	if v1484 == v1926 {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v2026 = v1484
	v2027 = v1921
	goto L229
L234:
	;
	goto L235
L235:
	;
	v1929 = int32(0)
	v1932 = (v1929 - v1484) & int32(3)
	if v1932 == v1929 {
		goto L237
	} else {
		goto L238
	}
L236:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v1484-v1926) {
		v2026 = v1926
		v2027 = v1959
		goto L229
	} else {
		goto L243
	}
L237:
	;
	v1956 = v1484
	v1959 = v1921
	goto L236
L238:
	;
	goto L239
L239:
	;
	v1935 = v1484
	v1938 = v1921
	v1939 = v1932
	goto L240
L240:
	;
	v1941 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1935)), 0, 1))))
	v1948 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1941^v1938&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v1951 = v1948 ^ int64(base.Ui64(v1938)>>(uint(int64(8))%64))
	v1952 = int32(1)
	v1953 = v1935 + v1952
	v1955 = v1939 - v1952
	if v1955 != 0 {
		v1935 = v1953
		v1938 = v1951
		v1939 = v1955
		goto L240
	} else {
		goto L242
	}
L241:
	;
	v1956 = v1953
	v1959 = v1951
	goto L236
L242:
	;
	goto L241
L243:
	;
	v1965 = v1956
	v1968 = v1959
	goto L244
L244:
	;
	v1971 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1965)), 0, 1))))
	v1972 = int64(255)
	v1976 = int32(2)
	v1978 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1971^v1968&v1972)<<(uint(v1976)%32))), 16320896, 4))))
	v1979 = int64(8)
	v1981 = v1978 ^ int64(base.Ui64(v1968)>>(uint(v1979)%64))
	v1986 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1965+int32(1))), 0, 1))))
	v1993 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1986^v1981&v1972)<<(uint(v1976)%32))), 16320896, 4))))
	v1994 = int64(base.Ui64(v1981)>>(uint(v1979)%64)) ^ v1993
	v1999 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1965+v1976)), 0, 1))))
	v2006 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1999^v1994&v1972)<<(uint(v1976)%32))), 16320896, 4))))
	v2007 = int64(base.Ui64(v1994)>>(uint(v1979)%64)) ^ v2006
	v2012 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1965+int32(3))), 0, 1))))
	v2019 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v2012^v2007&v1972)<<(uint(v1976)%32))), 16320896, 4))))
	v2020 = int64(base.Ui64(v2007)>>(uint(v1979)%64)) ^ v2019
	v2022 = v1965 + int32(4)
	if v2022 != v1926 {
		v1965 = v2022
		v1968 = v2020
		goto L244
	} else {
		goto L246
	}
L245:
	;
	v2026 = v1926
	v2027 = v2020
	goto L229
L246:
	;
	goto L245
L247:
	;
	v2035 = base.I32_wrap_i64(v2027)
	v2037 = v2026
	v2039 = v1922 - v2026
	goto L250
L248:
	;
	v2156 = v2026
	v2157 = v2027
	v2158 = v2030
	goto L249
L249:
	;
	if int32(8) <= v2158 {
		goto L253
	} else {
		goto L254
	}
L250:
	;
	v2043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2037+int32(12))), 0, 4)))
	v2046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2037+int32(8))), 0, 4)))
	v2049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2037+int32(4))), 0, 4)))
	v2050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2037)), 0, 4)))
	v2051 = v2050 ^ v2035
	v2052 = int32(6)
	v2054 = int32(1020)
	v2056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2051)>>(uint(v2052)%32))&v2054)), 16322944, 4)))
	v2057 = int32(255)
	v2059 = int32(2)
	v2061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2051&v2057<<(uint(v2059)%32))), 16321920, 4)))
	v2063 = int32(14)
	v2067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2051)>>(uint(v2063)%32))&v2054)), 16323968, 4)))
	v2069 = int32(22)
	v2073 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2051)>>(uint(v2069)%32))&v2054)), 16320896, 4)))
	v2075 = v2049 ^ (v2056 ^ v2061 ^ v2067 ^ v2073)
	v2080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2075)>>(uint(v2052)%32))&v2054)), 16322944, 4)))
	v2085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2075&v2057<<(uint(v2059)%32))), 16321920, 4)))
	v2091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2075)>>(uint(v2063)%32))&v2054)), 16323968, 4)))
	v2097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2075)>>(uint(v2069)%32))&v2054)), 16320896, 4)))
	v2099 = v2046 ^ (v2080 ^ v2085 ^ v2091 ^ v2097)
	v2104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2099)>>(uint(v2052)%32))&v2054)), 16322944, 4)))
	v2109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2099&v2057<<(uint(v2059)%32))), 16321920, 4)))
	v2115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2099)>>(uint(v2063)%32))&v2054)), 16323968, 4)))
	v2121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2099)>>(uint(v2069)%32))&v2054)), 16320896, 4)))
	v2123 = v2043 ^ (v2104 ^ v2109 ^ v2115 ^ v2121)
	v2128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2123)>>(uint(v2052)%32))&v2054)), 16322944, 4)))
	v2133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2123&v2057<<(uint(v2059)%32))), 16321920, 4)))
	v2139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2123)>>(uint(v2063)%32))&v2054)), 16323968, 4)))
	v2145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2123)>>(uint(v2069)%32))&v2054)), 16320896, 4)))
	v2146 = v2128 ^ v2133 ^ v2139 ^ v2145
	v2147 = int32(16)
	v2148 = v2037 + v2147
	v2150 = v2039 - v2147
	if int32(15) < v2150 {
		v2035 = v2146
		v2037 = v2148
		v2039 = v2150
		goto L250
	} else {
		goto L252
	}
L251:
	;
	v2156 = v2148
	v2157 = base.I64_extend_i32_u(v2146)
	v2158 = v2150
	goto L249
L252:
	;
	goto L251
L253:
	;
	v2164 = base.I32_wrap_i64(v2157)
	v2166 = v2156
	v2168 = v1922 - v2156
	goto L256
L254:
	;
	v2231 = v2156
	v2232 = v2157
	goto L255
L255:
	;
	if v2231 == v1922 {
		v2333 = v2232
		goto L259
	} else {
		goto L260
	}
L256:
	;
	v2172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166+int32(4))), 0, 4)))
	v2173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2166)), 0, 4)))
	v2174 = v2173 ^ v2164
	v2175 = int32(6)
	v2177 = int32(1020)
	v2179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2174)>>(uint(v2175)%32))&v2177)), 16322944, 4)))
	v2180 = int32(255)
	v2182 = int32(2)
	v2184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2174&v2180<<(uint(v2182)%32))), 16321920, 4)))
	v2186 = int32(14)
	v2190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2174)>>(uint(v2186)%32))&v2177)), 16323968, 4)))
	v2192 = int32(22)
	v2196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2174)>>(uint(v2192)%32))&v2177)), 16320896, 4)))
	v2198 = v2172 ^ (v2179 ^ v2184 ^ v2190 ^ v2196)
	v2203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2198)>>(uint(v2175)%32))&v2177)), 16322944, 4)))
	v2208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2198&v2180<<(uint(v2182)%32))), 16321920, 4)))
	v2214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2198)>>(uint(v2186)%32))&v2177)), 16323968, 4)))
	v2220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2198)>>(uint(v2192)%32))&v2177)), 16320896, 4)))
	v2221 = v2203 ^ v2208 ^ v2214 ^ v2220
	v2222 = int32(8)
	v2223 = v2166 + v2222
	v2225 = v2168 - v2222
	if int32(7) < v2225 {
		v2164 = v2221
		v2166 = v2223
		v2168 = v2225
		goto L256
	} else {
		goto L258
	}
L257:
	;
	v2231 = v2223
	v2232 = base.I64_extend_i32_u(v2221)
	goto L255
L258:
	;
	goto L257
L259:
	;
	goto L228
L260:
	;
	v2238 = (v1922 - v2231) & int32(3)
	if v2238 == int32(0) {
		goto L262
	} else {
		goto L263
	}
L261:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v2231-v1922) {
		v2333 = v2265
		goto L259
	} else {
		goto L268
	}
L262:
	;
	v2262 = v2231
	v2265 = v2232
	goto L261
L263:
	;
	goto L264
L264:
	;
	v2241 = v2231
	v2244 = v2232
	v2245 = v2238
	goto L265
L265:
	;
	v2247 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2241)), 0, 1))))
	v2254 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v2247^v2244&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v2257 = v2254 ^ int64(base.Ui64(v2244)>>(uint(int64(8))%64))
	v2258 = int32(1)
	v2259 = v2241 + v2258
	v2261 = v2245 - v2258
	if v2261 != 0 {
		v2241 = v2259
		v2244 = v2257
		v2245 = v2261
		goto L265
	} else {
		goto L267
	}
L266:
	;
	v2262 = v2259
	v2265 = v2257
	goto L261
L267:
	;
	goto L266
L268:
	;
	v2271 = v2262
	v2274 = v2265
	goto L269
L269:
	;
	v2277 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2271)), 0, 1))))
	v2278 = int64(255)
	v2282 = int32(2)
	v2284 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v2277^v2274&v2278)<<(uint(v2282)%32))), 16320896, 4))))
	v2285 = int64(8)
	v2287 = v2284 ^ int64(base.Ui64(v2274)>>(uint(v2285)%64))
	v2292 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2271+int32(1))), 0, 1))))
	v2299 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v2292^v2287&v2278)<<(uint(v2282)%32))), 16320896, 4))))
	v2300 = int64(base.Ui64(v2287)>>(uint(v2285)%64)) ^ v2299
	v2305 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2271+v2282)), 0, 1))))
	v2312 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v2305^v2300&v2278)<<(uint(v2282)%32))), 16320896, 4))))
	v2313 = int64(base.Ui64(v2300)>>(uint(v2285)%64)) ^ v2312
	v2318 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2271+int32(3))), 0, 1))))
	v2325 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v2318^v2313&v2278)<<(uint(v2282)%32))), 16320896, 4))))
	v2326 = int64(base.Ui64(v2313)>>(uint(v2285)%64)) ^ v2325
	v2328 = v2271 + int32(4)
	if v2328 != v1922 {
		v2271 = v2328
		v2274 = v2326
		goto L269
	} else {
		goto L271
	}
L270:
	;
	v2333 = v2326
	goto L259
L271:
	;
	goto L270
L272:
	;
	goto L179
L273:
	;
	v2459 = v2351 - v2455
	if int32(16) <= v2459 {
		goto L291
	} else {
		goto L292
	}
L274:
	;
	v2455 = v2342
	v2456 = v2350
	goto L273
L275:
	;
	goto L276
L276:
	;
	if v2342 == v2355 {
		goto L277
	} else {
		goto L278
	}
L277:
	;
	v2455 = v2342
	v2456 = v2350
	goto L273
L278:
	;
	goto L279
L279:
	;
	v2358 = int32(0)
	v2361 = (v2358 - v2342) & int32(3)
	if v2361 == v2358 {
		goto L281
	} else {
		goto L282
	}
L280:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v2342-v2355) {
		v2455 = v2355
		v2456 = v2388
		goto L273
	} else {
		goto L287
	}
L281:
	;
	v2385 = v2342
	v2388 = v2350
	goto L280
L282:
	;
	goto L283
L283:
	;
	v2364 = v2342
	v2367 = v2350
	v2368 = v2361
	goto L284
L284:
	;
	v2370 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2364)), 0, 1))))
	v2377 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v2370^v2367&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v2380 = v2377 ^ int64(base.Ui64(v2367)>>(uint(int64(8))%64))
	v2381 = int32(1)
	v2382 = v2364 + v2381
	v2384 = v2368 - v2381
	if v2384 != 0 {
		v2364 = v2382
		v2367 = v2380
		v2368 = v2384
		goto L284
	} else {
		goto L286
	}
L285:
	;
	v2385 = v2382
	v2388 = v2380
	goto L280
L286:
	;
	goto L285
L287:
	;
	v2394 = v2385
	v2397 = v2388
	goto L288
L288:
	;
	v2400 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2394)), 0, 1))))
	v2401 = int64(255)
	v2405 = int32(2)
	v2407 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v2400^v2397&v2401)<<(uint(v2405)%32))), 16320896, 4))))
	v2408 = int64(8)
	v2410 = v2407 ^ int64(base.Ui64(v2397)>>(uint(v2408)%64))
	v2415 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2394+int32(1))), 0, 1))))
	v2422 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v2415^v2410&v2401)<<(uint(v2405)%32))), 16320896, 4))))
	v2423 = int64(base.Ui64(v2410)>>(uint(v2408)%64)) ^ v2422
	v2428 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2394+v2405)), 0, 1))))
	v2435 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v2428^v2423&v2401)<<(uint(v2405)%32))), 16320896, 4))))
	v2436 = int64(base.Ui64(v2423)>>(uint(v2408)%64)) ^ v2435
	v2441 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2394+int32(3))), 0, 1))))
	v2448 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v2441^v2436&v2401)<<(uint(v2405)%32))), 16320896, 4))))
	v2449 = int64(base.Ui64(v2436)>>(uint(v2408)%64)) ^ v2448
	v2451 = v2394 + int32(4)
	if v2451 != v2355 {
		v2394 = v2451
		v2397 = v2449
		goto L288
	} else {
		goto L290
	}
L289:
	;
	v2455 = v2355
	v2456 = v2449
	goto L273
L290:
	;
	goto L289
L291:
	;
	v2464 = base.I32_wrap_i64(v2456)
	v2466 = v2455
	v2468 = v2351 - v2455
	goto L294
L292:
	;
	v2585 = v2455
	v2586 = v2456
	v2587 = v2459
	goto L293
L293:
	;
	if int32(8) <= v2587 {
		goto L297
	} else {
		goto L298
	}
L294:
	;
	v2472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2466+int32(12))), 0, 4)))
	v2475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2466+int32(8))), 0, 4)))
	v2478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2466+int32(4))), 0, 4)))
	v2479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2466)), 0, 4)))
	v2480 = v2479 ^ v2464
	v2481 = int32(6)
	v2483 = int32(1020)
	v2485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2480)>>(uint(v2481)%32))&v2483)), 16322944, 4)))
	v2486 = int32(255)
	v2488 = int32(2)
	v2490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2480&v2486<<(uint(v2488)%32))), 16321920, 4)))
	v2492 = int32(14)
	v2496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2480)>>(uint(v2492)%32))&v2483)), 16323968, 4)))
	v2498 = int32(22)
	v2502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2480)>>(uint(v2498)%32))&v2483)), 16320896, 4)))
	v2504 = v2478 ^ (v2485 ^ v2490 ^ v2496 ^ v2502)
	v2509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2504)>>(uint(v2481)%32))&v2483)), 16322944, 4)))
	v2514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2504&v2486<<(uint(v2488)%32))), 16321920, 4)))
	v2520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2504)>>(uint(v2492)%32))&v2483)), 16323968, 4)))
	v2526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2504)>>(uint(v2498)%32))&v2483)), 16320896, 4)))
	v2528 = v2475 ^ (v2509 ^ v2514 ^ v2520 ^ v2526)
	v2533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2528)>>(uint(v2481)%32))&v2483)), 16322944, 4)))
	v2538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2528&v2486<<(uint(v2488)%32))), 16321920, 4)))
	v2544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2528)>>(uint(v2492)%32))&v2483)), 16323968, 4)))
	v2550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2528)>>(uint(v2498)%32))&v2483)), 16320896, 4)))
	v2552 = v2472 ^ (v2533 ^ v2538 ^ v2544 ^ v2550)
	v2557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2552)>>(uint(v2481)%32))&v2483)), 16322944, 4)))
	v2562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2552&v2486<<(uint(v2488)%32))), 16321920, 4)))
	v2568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2552)>>(uint(v2492)%32))&v2483)), 16323968, 4)))
	v2574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2552)>>(uint(v2498)%32))&v2483)), 16320896, 4)))
	v2575 = v2557 ^ v2562 ^ v2568 ^ v2574
	v2576 = int32(16)
	v2577 = v2466 + v2576
	v2579 = v2468 - v2576
	if int32(15) < v2579 {
		v2464 = v2575
		v2466 = v2577
		v2468 = v2579
		goto L294
	} else {
		goto L296
	}
L295:
	;
	v2585 = v2577
	v2586 = base.I64_extend_i32_u(v2575)
	v2587 = v2579
	goto L293
L296:
	;
	goto L295
L297:
	;
	v2593 = base.I32_wrap_i64(v2586)
	v2595 = v2585
	v2597 = v2351 - v2585
	goto L300
L298:
	;
	v2660 = v2585
	v2661 = v2586
	goto L299
L299:
	;
	if v2660 == v2351 {
		v2762 = v2661
		goto L303
	} else {
		goto L304
	}
L300:
	;
	v2601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2595+int32(4))), 0, 4)))
	v2602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2595)), 0, 4)))
	v2603 = v2602 ^ v2593
	v2604 = int32(6)
	v2606 = int32(1020)
	v2608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2603)>>(uint(v2604)%32))&v2606)), 16322944, 4)))
	v2609 = int32(255)
	v2611 = int32(2)
	v2613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2603&v2609<<(uint(v2611)%32))), 16321920, 4)))
	v2615 = int32(14)
	v2619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2603)>>(uint(v2615)%32))&v2606)), 16323968, 4)))
	v2621 = int32(22)
	v2625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2603)>>(uint(v2621)%32))&v2606)), 16320896, 4)))
	v2627 = v2601 ^ (v2608 ^ v2613 ^ v2619 ^ v2625)
	v2632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2627)>>(uint(v2604)%32))&v2606)), 16322944, 4)))
	v2637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2627&v2609<<(uint(v2611)%32))), 16321920, 4)))
	v2643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2627)>>(uint(v2615)%32))&v2606)), 16323968, 4)))
	v2649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v2627)>>(uint(v2621)%32))&v2606)), 16320896, 4)))
	v2650 = v2632 ^ v2637 ^ v2643 ^ v2649
	v2651 = int32(8)
	v2652 = v2595 + v2651
	v2654 = v2597 - v2651
	if int32(7) < v2654 {
		v2593 = v2650
		v2595 = v2652
		v2597 = v2654
		goto L300
	} else {
		goto L302
	}
L301:
	;
	v2660 = v2652
	v2661 = base.I64_extend_i32_u(v2650)
	goto L299
L302:
	;
	goto L301
L303:
	;
	goto L272
L304:
	;
	v2667 = (v2351 - v2660) & int32(3)
	if v2667 == int32(0) {
		goto L306
	} else {
		goto L307
	}
L305:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v2660-v2351) {
		v2762 = v2694
		goto L303
	} else {
		goto L312
	}
L306:
	;
	v2691 = v2660
	v2694 = v2661
	goto L305
L307:
	;
	goto L308
L308:
	;
	v2670 = v2660
	v2673 = v2661
	v2674 = v2667
	goto L309
L309:
	;
	v2676 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2670)), 0, 1))))
	v2683 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v2676^v2673&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v2686 = v2683 ^ int64(base.Ui64(v2673)>>(uint(int64(8))%64))
	v2687 = int32(1)
	v2688 = v2670 + v2687
	v2690 = v2674 - v2687
	if v2690 != 0 {
		v2670 = v2688
		v2673 = v2686
		v2674 = v2690
		goto L309
	} else {
		goto L311
	}
L310:
	;
	v2691 = v2688
	v2694 = v2686
	goto L305
L311:
	;
	goto L310
L312:
	;
	v2700 = v2691
	v2703 = v2694
	goto L313
L313:
	;
	v2706 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2700)), 0, 1))))
	v2707 = int64(255)
	v2711 = int32(2)
	v2713 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v2706^v2703&v2707)<<(uint(v2711)%32))), 16320896, 4))))
	v2714 = int64(8)
	v2716 = v2713 ^ int64(base.Ui64(v2703)>>(uint(v2714)%64))
	v2721 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2700+int32(1))), 0, 1))))
	v2728 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v2721^v2716&v2707)<<(uint(v2711)%32))), 16320896, 4))))
	v2729 = int64(base.Ui64(v2716)>>(uint(v2714)%64)) ^ v2728
	v2734 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2700+v2711)), 0, 1))))
	v2741 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v2734^v2729&v2707)<<(uint(v2711)%32))), 16320896, 4))))
	v2742 = int64(base.Ui64(v2729)>>(uint(v2714)%64)) ^ v2741
	v2747 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2700+int32(3))), 0, 1))))
	v2754 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v2747^v2742&v2707)<<(uint(v2711)%32))), 16320896, 4))))
	v2755 = int64(base.Ui64(v2742)>>(uint(v2714)%64)) ^ v2754
	v2757 = v2700 + int32(4)
	if v2757 != v2351 {
		v2700 = v2757
		v2703 = v2755
		goto L313
	} else {
		goto L315
	}
L314:
	;
	v2762 = v2755
	goto L303
L315:
	;
	goto L314
L316:
	;
	if v2832 != v2777 {
		goto L326
	} else {
		goto L327
	}
L317:
	;
	v2796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2776)), 0, 4)))
	v2802 = int32(8)
	v2832 = int32(base.Ui32((v2796^base.I32_rotr(v2796, int32(16)))&int32(-16711936))>>(uint(v2802)%32)) ^ base.I32_rotr(v2796, v2802)
	goto L316
L318:
	;
	goto L319
L319:
	;
	v2807 = v2785 - v2776
	if v2807 != 0 {
		goto L320
	} else {
		goto L321
	}
L320:
	;
	base.MemoryCopy(m, v16+int32(4), v2776, v2807)
	goto L322
L321:
	;
	goto L322
L322:
	;
	v2812 = int32(4) - v2807
	if v2812 != 0 {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	base.MemoryCopy(m, v16+int32(4)+v2807, v2782+int32(12288), v2812)
	goto L325
L324:
	;
	goto L325
L325:
	;
	v2819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v2825 = int32(8)
	v2832 = int32(base.Ui32((v2819^base.I32_rotr(v2819, int32(16)))&int32(-16711936))>>(uint(v2825)%32)) ^ base.I32_rotr(v2819, v2825)
	goto L316
L326:
	;
	v2834 = int32(2)
	goto L328
L327:
	;
	v2834 = v2780
	goto L328
L328:
	;
	v2839 = v2834
	goto L1
}
func F__ZL15log_set_corruptv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v3 = int32(18737152)
	v4 = F___pthread_mutex_lock(m, v3)
	mBase = m.M
	v6 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18737180, 0, 1))) = uint8(v6)
	v9 = F___pthread_mutex_unlock(m, v3)
	mBase = m.M
	return
}
func F__ZL15rr_handle_errorP11READ_RECORDi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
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
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 10404, 4)))
	if v6 != 0 {
		v8 = v5 + int32(5244)
		v9 = F___pthread_mutex_lock(m, v8)
		mBase = m.M
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 10408, 4)))
		if v11 != 0 {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
			v28 = v12
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 10404, 4)))
			switch v14 - int32(4) {
			case 0, 1:
				v28 = int32(1317)
			default:
				v26 = int32(0)
				v28 = v26
			case 4, 5:
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 10446, 1))))
				if v20 != 0 {
					v21 = int32(4192)
				} else {
					v21 = int32(1969)
				}
				v28 = v21
			case 6:
				v28 = int32(4052)
			case 8, 9, 10, 11:
				v26 = int32(1927)
				v28 = v26
			case 12, 13:
				v28 = int32(1053)
			case 14, 15:
				v28 = int32(1159)
			}
		}
		if v28 != 0 {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 10408, 4)))
			if v29 != 0 {
				v47 = v29 + int32(4)
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 2516, 4)))
				v33 = int32(1000)
				v36 = base.I32_div_s(v28-v33, v33)
				v37 = int32(2)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v36<<(uint(v37)%32))), 0, 4)))
				v42 = base.I32_rem_s(v28, v33)
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+v42<<(uint(v37)%32))), 0, 4)))
				v47 = v46
			}
			F_my_message(m, v28, v47, int32(0))
			mBase = m.M
			v52 = m.ExcPending
			if v52 != 0 {
				return int32(0)
			} else {
				v54 = F___pthread_mutex_unlock(m, v8)
				mBase = m.M
				return int32(1)
			}
		} else {
			v54 = F___pthread_mutex_unlock(m, v8)
			mBase = m.M
			return int32(1)
		}
	} else {
		if l1 != int32(137) {
			v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
			if v60 == int32(1) {
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
				v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 40, 4)))
				m.T0[v67].(func(*base.Module, int32, int32, int32))(m, v64, l1, int32(0))
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					return int32(0)
				} else {
					if l1 < int32(0) {
						v74 = int32(1)
					} else {
						v74 = l1
					}
					v76 = v74
					return v76
				}
			} else {
				if l1 < int32(0) {
					v74 = int32(1)
				} else {
					v74 = l1
				}
				v76 = v74
				return v76
			}
		} else {
			v76 = int32(-1)
			return v76
		}
	}
}
func F__ZL15tc_remove_tableP5TABLE(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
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
	var v38 int32
	_ = v38
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 232, 4)))
	v8 = v6 + int32(400)
	v9 = F___pthread_mutex_lock(m, v8)
	mBase = m.M
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 492, 4)))
	if v10 != 0 {
		for {
			v18 = F___pthread_cond_timedwait(m, v6+int32(428), v8, int32(0))
			mBase = m.M
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 492, 4)))
			if v19 != 0 {
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v25 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4))) = v24
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = v25
	v28 = F___pthread_mutex_unlock(m, v8)
	mBase = m.M
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v29 != 0 {
		F__ZN19Table_triggers_listD2Ev(m, v29)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return
		} else {
			F__Z8closefrmP5TABLE(m, l0)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				F__Z17tdc_release_shareP11TABLE_SHARE(m, v34)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return
				} else {
					F_my_free(m, l0)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return
					} else {
						return
					}
				}
			}
		}
	} else {
		F__Z8closefrmP5TABLE(m, l0)
		mBase = m.M
		v33 = m.ExcPending
		if v33 != 0 {
			return
		} else {
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			F__Z17tdc_release_shareP11TABLE_SHARE(m, v34)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return
			} else {
				F_my_free(m, l0)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return
				} else {
					return
				}
			}
		}
	}
}
func F__ZL15update_func_strP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v7&int32(128) != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		if v6 != 0 {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412640, 0, 4)))
			v14 = F_my_strdup(m, v6, int32(0))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return
			} else {
				v18 = v14
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v18
				F_my_free(m, v10)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			v18 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v18
			F_my_free(m, v10)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v6
		return
	}
}
