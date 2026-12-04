package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10recv_sys_t10parse_mmapILNS_5storeE0ELj3496507763EEENS_16parse_mtr_resultEb(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int64
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	v10 = m.G0
	v11 = int32(16)
	v12 = v10 - v11
	m.G0 = v12
	v14 = m.G0
	v16 = v14 - v11
	m.G0 = v16
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4)))
	v22 = v19 + v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v22
	v27 = F__ZL15log_parse_startI8recv_bufEN10recv_sys_t16parse_mtr_resultERT_j(m, v16+int32(12), int32(8))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		return int32(0)
	} else {
		if v27 == int32(0) {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739368, 0, 4))) = v22 - v35
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
			v41 = int32(13)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4))) = v39 - v35 + v41
			v47 = F__ZN10recv_sys_t10parse_tailILb1ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm(m, v22, l0, v39-v22+v41)
			mBase = m.M
			v48 = m.ExcPending
			if v48 != 0 {
				return int32(0)
			} else {
				v49 = v47
				m.G0 = v16 + int32(16)
				if v49 != int32(1) {
					v137 = v49
					m.G0 = v12 + int32(16)
					return v137
				} else {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746328, 0, 4)))
					if v58 != 0 {
						v137 = int32(1)
						m.G0 = v12 + int32(16)
						return v137
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4)))
						v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
						if v63 == v65 {
							v67 = int32(12288)
						} else {
							v67 = v63
						}
						v68 = v60 + v67
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v68
						v73 = F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j(m, v12+int32(12), int32(8))
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							return int32(0)
						} else {
							if v73 != 0 {
								v137 = v73
								m.G0 = v12 + int32(16)
								return v137
							} else {
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739368, 0, 4))) = v68 - v77
								v81 = int32(12288)
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								v84 = v82 + int32(13)
								v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
								v88 = v81 - v87
								v90 = v77 + v87
								if base.Ui32(v90) <= base.Ui32(v84) {
									v92 = v88
								} else {
									v92 = int32(0)
								}
								v94 = v84 + v92 - v77
								v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746208, 0, 8)))
								if v96 == base.I64_extend_i32_u(v94) {
									v99 = v81
								} else {
									v99 = v94
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4))) = v99
								v103 = v82 - v68
								v107 = (v87-int32(12288))&(v103>>(uint(int32(31))%32)) + v103
								v109 = v82 + int32(8)
								if base.Ui32(v90) <= base.Ui32(v109) {
									v112 = v88
								} else {
									v112 = int32(0)
								}
								if base.Ui32(v68) <= base.Ui32(v109+v112) {
									v130 = v68
								} else {
									v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
									v117 = v90 - v68
									if v117 != 0 {
										base.MemoryCopy(m, v116, v68, v117)
									} else {
									}
									v121 = v107 - v117 + int32(9)
									if v121 == int32(0) {
										v130 = v116
									} else {
										v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
										base.MemoryCopy(m, v116+v117, v126+int32(12288), v121)
										v130 = v116
									}
								}
								v135 = F__ZN10recv_sys_t10parse_tailILb1ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm(m, v130, l0, v107+int32(13))
								mBase = m.M
								v136 = m.ExcPending
								if v136 != 0 {
									return int32(0)
								} else {
									v137 = v135
									m.G0 = v12 + int32(16)
									return v137
								}
							}
						}
					}
				}
			}
		} else {
			v49 = v27
			m.G0 = v16 + int32(16)
			if v49 != int32(1) {
				v137 = v49
				m.G0 = v12 + int32(16)
				return v137
			} else {
				v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746328, 0, 4)))
				if v58 != 0 {
					v137 = int32(1)
					m.G0 = v12 + int32(16)
					return v137
				} else {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
					if v63 == v65 {
						v67 = int32(12288)
					} else {
						v67 = v63
					}
					v68 = v60 + v67
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v68
					v73 = F__ZL15log_parse_startI9recv_ringEN10recv_sys_t16parse_mtr_resultERT_j(m, v12+int32(12), int32(8))
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						return int32(0)
					} else {
						if v73 != 0 {
							v137 = v73
							m.G0 = v12 + int32(16)
							return v137
						} else {
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739368, 0, 4))) = v68 - v77
							v81 = int32(12288)
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							v84 = v82 + int32(13)
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739360, 0, 4)))
							v88 = v81 - v87
							v90 = v77 + v87
							if base.Ui32(v90) <= base.Ui32(v84) {
								v92 = v88
							} else {
								v92 = int32(0)
							}
							v94 = v84 + v92 - v77
							v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746208, 0, 8)))
							if v96 == base.I64_extend_i32_u(v94) {
								v99 = v81
							} else {
								v99 = v94
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739364, 0, 4))) = v99
							v103 = v82 - v68
							v107 = (v87-int32(12288))&(v103>>(uint(int32(31))%32)) + v103
							v109 = v82 + int32(8)
							if base.Ui32(v90) <= base.Ui32(v109) {
								v112 = v88
							} else {
								v112 = int32(0)
							}
							if base.Ui32(v68) <= base.Ui32(v109+v112) {
								v130 = v68
							} else {
								v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739432, 0, 4)))
								v117 = v90 - v68
								if v117 != 0 {
									base.MemoryCopy(m, v116, v68, v117)
								} else {
								}
								v121 = v107 - v117 + int32(9)
								if v121 == int32(0) {
									v130 = v116
								} else {
									v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
									base.MemoryCopy(m, v116+v117, v126+int32(12288), v121)
									v130 = v116
								}
							}
							v135 = F__ZN10recv_sys_t10parse_tailILb1ELNS_5storeE0EEENS_16parse_mtr_resultEPKhbm(m, v130, l0, v107+int32(13))
							mBase = m.M
							v136 = m.ExcPending
							if v136 != 0 {
								return int32(0)
							} else {
								v137 = v135
								m.G0 = v12 + int32(16)
								return v137
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN10recv_sys_t10parse_tailILb1ELNS_5storeE2EEENS_16parse_mtr_resultEPKhbm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int64
	_ = v28
	var v31 int64
	_ = v31
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v57 int64
	_ = v57
	var v60 int32
	_ = v60
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v135 int32
	_ = v135
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v219 int32
	_ = v219
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v401 int64
	_ = v401
	var v402 int64
	_ = v402
	var v403 int64
	_ = v403
	var v404 int32
	_ = v404
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v439 int64
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v453 int64
	_ = v453
	var v457 int64
	_ = v457
	var v459 int32
	_ = v459
	var v464 int64
	_ = v464
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v509 int32
	_ = v509
	var v519 int32
	_ = v519
	var v525 int32
	_ = v525
	var v533 int32
	_ = v533
	var v538 int32
	_ = v538
	var v543 int32
	_ = v543
	var v553 int32
	_ = v553
	var v559 int32
	_ = v559
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v590 int64
	_ = v590
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v619 int32
	_ = v619
	var v623 int32
	_ = v623
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v634 int32
	_ = v634
	var v644 int32
	_ = v644
	var v650 int32
	_ = v650
	var v658 int32
	_ = v658
	var v663 int32
	_ = v663
	var v668 int32
	_ = v668
	var v678 int32
	_ = v678
	var v684 int32
	_ = v684
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v719 int32
	_ = v719
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v734 int32
	_ = v734
	var v744 int32
	_ = v744
	var v750 int32
	_ = v750
	var v758 int32
	_ = v758
	var v763 int32
	_ = v763
	var v768 int32
	_ = v768
	var v778 int32
	_ = v778
	var v784 int32
	_ = v784
	var v788 int32
	_ = v788
	var v790 int32
	_ = v790
	var v792 int32
	_ = v792
	var v795 int32
	_ = v795
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v810 int32
	_ = v810
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v821 int32
	_ = v821
	var v824 int32
	_ = v824
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v848 int32
	_ = v848
	var v852 int32
	_ = v852
	var v856 int32
	_ = v856
	var v876 int32
	_ = v876
	var v878 int32
	_ = v878
	var v882 int32
	_ = v882
	var v888 int32
	_ = v888
	var v889 int32
	_ = v889
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v916 int32
	_ = v916
	var v930 int32
	_ = v930
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v940 int32
	_ = v940
	var v943 int32
	_ = v943
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v951 int32
	_ = v951
	v21 = m.G0
	v23 = v21 - int32(32)
	m.G0 = v23
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+l2-int32(12))), 0, 8)))
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739384, 0, 8))) = v31
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 8))) = v28
	v48 = v23
	goto L1
L1:
	;
	v55 = int32(18739376)
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739376, 0, 8))) = v57 + base.I64_extend_i32_u(l2)
	v60 = int32(0)
	v69 = v60
	v73 = v60
	v74 = v60
	v76 = l0
	v77 = v48
	v79 = v60
	goto L3
L3:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v92 = v77 - (v87+int32(15))&int32(-16)
	m.G0 = v92
	if base.Ui32(v85) < base.Ui32(int32(2)) {
		v916 = int32(0)
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	v69 = v940
	v73 = v943
	v74 = v944
	v76 = v937 + v951
	v77 = v92
	v79 = v947
	goto L3
L6:
	;
	v937 = v930
	v940 = int32(0)
	v943 = v934
	v944 = v935
	v947 = v79
	goto L5
L7:
	;
	m.G0 = v23 + int32(32)
	return v916
L8:
	;
	v97 = v85 & int32(112)
	if v97 == int32(96) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v100 = F__ZL11log_unknownv(m)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v106 = v23 + int32(28)
	v109 = v76 + int32(1)
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	v112 = v110 & int32(15)
	if v112 != 0 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	return int32(0)
L13:
	;
	if v100 != 0 {
		v916 = v100
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	goto L24
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v112
	v135 = v109
	goto L15
L17:
	;
	goto L18
L18:
	;
	v114 = F__ZL18mlog_decode_varintPKh(m, v109)
	mBase = m.M
	v115 = int32(-1)
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
	if v116 == int32(255) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v126 = v115
	goto L21
L20:
	;
	v126 = base.I32_clz((v116^v115)<<(uint(int32(24))%32)) + int32(1)
	goto L21
L21:
	;
	v128 = v126 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v114 - v128 + int32(15)
	v135 = v128 + v109
	goto L15
L22:
	;
	v908 = F__ZL21log_page_id_corruptedv(m)
	mBase = m.M
	v909 = m.ExcPending
	if v909 != 0 {
		goto L12
	} else {
		goto L229
	}
L23:
	;
	v896 = int32(1)
	v898 = F__ZL20log_record_corruptedv(m)
	mBase = m.M
	v899 = m.ExcPending
	if v899 != 0 {
		goto L12
	} else {
		goto L227
	}
L24:
	;
	if v79&base.B2i32(v85<<(uint(int32(24))%32) < int32(0)) != 0 {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v878 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18739357, 0, 1))))
	if v878 == int32(0) {
		v48 = v92
		goto L1
	} else {
		goto L226
	}
L26:
	;
	m.ExcPending = 0
	m.G0 = v92
	F__ZSt9terminatev(m)
	mBase = m.M
	v876 = m.ExcPending
	if v876 != 0 {
		goto L12
	} else {
		goto L225
	}
L27:
	;
	if v387 != 0 {
		goto L93
	} else {
		goto L94
	}
L28:
	;
	if base.Ui32(v97) < base.Ui32(int32(17)) {
		v882 = v135
		v888 = v73
		v889 = v74
		goto L23
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v144 = int32(-1)
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	if v145 == int32(255) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	v386 = v135
	v387 = v143
	v388 = v69
	v391 = v73
	v392 = v74
	goto L27
L32:
	;
	v168 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	v170 = v168 & int32(255)
	if int32(0) <= v168 {
		v236 = v170
		goto L43
	} else {
		goto L44
	}
L33:
	;
	v155 = v144
	goto L35
L34:
	;
	v155 = base.I32_clz((v145^v144)<<(uint(int32(24))%32)) + int32(1)
	goto L35
L35:
	;
	if base.Ui32(v155) <= base.Ui32(int32(5)) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	v160 = v155 & int32(255)
	if base.Ui32(v160) < base.Ui32(v158) {
		goto L32
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	if v85 != int32(241) {
		v902 = v135
		v906 = v73
		v907 = v74
		goto L22
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	if v145 != 0 {
		v902 = v135
		v906 = v73
		v907 = v74
		goto L22
	} else {
		goto L41
	}
L41:
	;
	v930 = v135
	v934 = v73
	v935 = v74
	goto L6
L42:
	;
	if v240 == int32(-1) {
		goto L58
	} else {
		goto L59
	}
L43:
	;
	v240 = v236
	goto L42
L44:
	;
	if base.Ui32(v168) <= base.Ui32(int32(-65)) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1, 1))))
	v240 = v175 | v170<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L42
L46:
	;
	goto L47
L47:
	;
	if base.Ui32(v168) <= base.Ui32(int32(-33)) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 2, 1))))
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1, 1))))
	v240 = v185 | v170<<(uint(int32(16))%32)&int32(2031616) | v191<<(uint(int32(8))%32) + int32(16512)
	goto L42
L49:
	;
	goto L50
L50:
	;
	if base.Ui32(v168) <= base.Ui32(int32(-17)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 3, 1))))
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1, 1))))
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 2, 1))))
	v240 = v199 | (v170<<(uint(int32(24))%32)&int32(251658240) | v204<<(uint(int32(16))%32)) | v209<<(uint(int32(8))%32) + int32(2113664)
	goto L42
L52:
	;
	goto L53
L53:
	;
	if v168 != int32(-16) {
		v236 = int32(-1)
		goto L43
	} else {
		goto L54
	}
L54:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1, 4)))
	v225 = int32(8)
	v229 = int32(base.Ui32((v219^base.I32_rotr(v219, int32(16)))&int32(-16711936))>>(uint(v225)%32)) ^ base.I32_rotr(v219, v225)
	v231 = v229 + int32(270549120)
	if base.Ui32(v231) < base.Ui32(v229) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v233 = int32(-1)
	goto L57
L56:
	;
	v233 = v231
	goto L57
L57:
	;
	v236 = v233
	goto L43
L58:
	;
	v902 = v135
	v906 = int32(-1)
	v907 = v74
	goto L22
L59:
	;
	goto L60
L60:
	;
	v244 = v158 - v160
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4))) = v244
	v246 = int32(-1)
	v247 = v135 + v160
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))))
	if v248 == int32(255) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v258 = v246
	goto L63
L62:
	;
	v258 = base.I32_clz((v248^v246)<<(uint(int32(24))%32)) + int32(1)
	goto L63
L63:
	;
	if base.Ui32(int32(5)) < base.Ui32(v258) {
		v902 = v247
		v906 = v240
		v907 = v74
		goto L22
	} else {
		goto L64
	}
L64:
	;
	v262 = v258 & int32(255)
	if base.Ui32(v244) < base.Ui32(v262) {
		v902 = v247
		v906 = v240
		v907 = v74
		goto L22
	} else {
		goto L65
	}
L65:
	;
	v266 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))))
	v268 = v266 & int32(255)
	if int32(0) <= v266 {
		v334 = v268
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v338 == int32(-1) {
		goto L82
	} else {
		goto L83
	}
L67:
	;
	v338 = v334
	goto L66
L68:
	;
	if base.Ui32(v266) <= base.Ui32(int32(-65)) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 1, 1))))
	v338 = v273 | v268<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L66
L70:
	;
	goto L71
L71:
	;
	if base.Ui32(v266) <= base.Ui32(int32(-33)) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 2, 1))))
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 1, 1))))
	v338 = v283 | v268<<(uint(int32(16))%32)&int32(2031616) | v289<<(uint(int32(8))%32) + int32(16512)
	goto L66
L73:
	;
	goto L74
L74:
	;
	if base.Ui32(v266) <= base.Ui32(int32(-17)) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 3, 1))))
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 1, 1))))
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 2, 1))))
	v338 = v297 | (v268<<(uint(int32(24))%32)&int32(251658240) | v302<<(uint(int32(16))%32)) | v307<<(uint(int32(8))%32) + int32(2113664)
	goto L66
L76:
	;
	goto L77
L77:
	;
	if v266 != int32(-16) {
		v334 = int32(-1)
		goto L67
	} else {
		goto L78
	}
L78:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 1, 4)))
	v323 = int32(8)
	v327 = int32(base.Ui32((v317^base.I32_rotr(v317, int32(16)))&int32(-16711936))>>(uint(v323)%32)) ^ base.I32_rotr(v317, v323)
	v329 = v327 + int32(270549120)
	if base.Ui32(v329) < base.Ui32(v327) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v331 = int32(-1)
	goto L81
L80:
	;
	v331 = v329
	goto L81
L81:
	;
	v334 = v331
	goto L67
L82:
	;
	v902 = v247
	v906 = v240
	v907 = int32(-1)
	goto L22
L83:
	;
	goto L84
L84:
	;
	v342 = v244 - v262
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4))) = v342
	v344 = int32(16)
	v347 = int32(-16711936)
	v349 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = int32(base.Ui32((v338^base.I32_rotr(v338, v344))&v347)>>(uint(v349)%32)) ^ base.I32_rotr(v338, v349)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = int32(base.Ui32((v240^base.I32_rotr(v240, v344))&v347)>>(uint(v349)%32)) ^ base.I32_rotr(v240, v349)
	v366 = v247 + v262
	if int32(0) <= base.I32_extend8_s(v85) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v384 = F__ZL15log_page_modifyjj(m, v240, v338)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L26
	} else {
		goto L92
	}
L86:
	;
	if v240 != 0 {
		goto L85
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v377 = F__ZL14log_parse_file9page_id_tbhPKhj(m, base.I64_extend_i32_u(v338)|base.I64_extend_i32_u(v240)<<(uint(int64(32))%64), l1, v85, v366, v342)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L26
	} else {
		goto L90
	}
L89:
	;
	v370 = int32(0)
	v386 = v366
	v387 = v342
	v388 = v370
	v391 = v370
	v392 = v338
	goto L27
L90:
	;
	v379 = int32(0)
	if v377 != 0 {
		v916 = v377
		goto L7
	} else {
		goto L91
	}
L91:
	;
	v937 = v366
	v940 = v379
	v943 = v240
	v944 = v338
	v947 = v379
	goto L5
L92:
	;
	switch v384 {
	case 0:
		v386 = v366
		v387 = v342
		v388 = v384
		v391 = v240
		v392 = v338
		goto L27
	case 1:
		v937 = v366
		v940 = int32(0)
		v943 = v240
		v944 = v338
		v947 = int32(1)
		goto L5
	default:
		v916 = int32(2)
		goto L7
	}
L93:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if base.Ui32(v395) < base.Ui32(v386-v76+v387) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v401 = base.I64_extend_i32_u(v391) << (uint(int64(32)) % 64)
	v402 = base.I64_extend_i32_u(v392)
	v403 = v401 | v402
	v404 = int32(1)
	switch int32(base.Ui32(v97)>>(uint(int32(4))%32)) - v404 {
	case 0:
		goto L102
	case 1:
		goto L100
	case 2, 3, 4:
		goto L98
	case 5:
		v937 = v386
		v940 = v388
		v943 = v391
		v944 = v392
		v947 = v404
		goto L5
	case 6:
		goto L99
	default:
		v411 = v404
		goto L101
	}
L96:
	;
	goto L95
L97:
	;
	if l1 != 0 {
		goto L209
	} else {
		goto L210
	}
L98:
	;
	if v387 == int32(0) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L119
	}
L99:
	;
	if v387 != int32(5) {
		v937 = v386
		v940 = v388
		v943 = v391
		v944 = v392
		v947 = v404
		goto L5
	} else {
		goto L116
	}
L100:
	;
	if v387 == int32(0) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L105
	}
L101:
	;
	if v387 != 0 {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L103
	}
L102:
	;
	v411 = int32(24)
	goto L101
L103:
	;
	F__ZL23store_freed_or_init_rec9page_id_tb(m, v403, base.B2i32(v97 == int32(0)))
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L26
	} else {
		goto L104
	}
L104:
	;
	v826 = v386
	v827 = v386
	v829 = v411
	goto L97
L105:
	;
	v418 = F__ZL18log_decrypt_legacyPhPKhS1_jS_(m, v23, v76, v386, v387, v92)
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L26
	} else {
		goto L106
	}
L106:
	;
	v420 = int32(24)
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	if v421 != int32(1) {
		v826 = v386
		v827 = v418
		v829 = v420
		goto L97
	} else {
		goto L107
	}
L107:
	;
	v424 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 1))))
	if v424 != int32(10) {
		v826 = v386
		v827 = v418
		v829 = v420
		goto L97
	} else {
		goto L108
	}
L108:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4)))
	if base.Ui32(v391) <= base.Ui32(v428-int32(1)) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	if v391 != 0 {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L114
	}
L110:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621212, 0, 4)))
	if base.Ui32(v433+v428) <= base.Ui32(v391) {
		goto L109
	} else {
		goto L111
	}
L111:
	;
	if v392 != int32(640) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L112
	}
L112:
	;
	v439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739384, 0, 8)))
	F__ZN10recv_sys_t4trimE9page_id_ty(m, v401, v439)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L26
	} else {
		goto L113
	}
L113:
	;
	v442 = int32(640)
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746552, 0, 4)))
	v449 = (v391-v444)<<(uint(int32(4))%32) + int32(18739440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 8, 4))) = v442
	v453 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739384, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 8))) = v453
	v937 = v386
	v940 = int32(1)
	v943 = v391
	v944 = v442
	v947 = v404
	goto L5
L114:
	;
	v457 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739384, 0, 8)))
	F__ZN10recv_sys_t4trimE9page_id_ty(m, v402, v457)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L26
	} else {
		goto L115
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741480, 0, 4))) = v392
	v464 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739384, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18741472, 0, 8))) = v464
	v937 = v386
	v940 = int32(1)
	v943 = int32(0)
	v944 = v392
	v947 = v404
	goto L5
L116:
	;
	v471 = F__ZL18log_decrypt_legacyPhPKhS1_jS_(m, v23, v76, v386, int32(5), v92)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L26
	} else {
		goto L117
	}
L117:
	;
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 1))))
	if v473 == int32(0) {
		v826 = v386
		v827 = v471
		v829 = v388
		goto L97
	} else {
		goto L118
	}
L118:
	;
	v937 = v386
	v940 = v388
	v943 = v391
	v944 = v392
	v947 = v404
	goto L5
L119:
	;
	if v388 == int32(1) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L120
	}
L120:
	;
	v481 = F__ZL18log_decrypt_legacyPhPKhS1_jS_(m, v23, v76, v386, v387, v92)
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L26
	} else {
		goto L121
	}
L121:
	;
	v483 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 1))))
	if v483 == int32(255) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v493 = int32(-1)
	goto L124
L123:
	;
	v493 = base.I32_clz((v483^int32(-1))<<(uint(int32(24))%32)) + int32(1)
	goto L124
L124:
	;
	if base.Ui32(int32(3)) < base.Ui32(v493) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L125
	}
L125:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	v498 = v493 & int32(255)
	if base.Ui32(v496) <= base.Ui32(v498) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L126
	}
L126:
	;
	v502 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 1))))
	v504 = v502 & int32(255)
	if int32(0) <= v502 {
		v570 = v504
		goto L128
	} else {
		goto L129
	}
L127:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if base.Ui32(v576) <= base.Ui32(v574) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L143
	}
L128:
	;
	v574 = v570
	goto L127
L129:
	;
	if base.Ui32(v502) <= base.Ui32(int32(-65)) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v509 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 1, 1))))
	v574 = v509 | v504<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L127
L131:
	;
	goto L132
L132:
	;
	if base.Ui32(v502) <= base.Ui32(int32(-33)) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v519 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 2, 1))))
	v525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 1, 1))))
	v574 = v519 | v504<<(uint(int32(16))%32)&int32(2031616) | v525<<(uint(int32(8))%32) + int32(16512)
	goto L127
L134:
	;
	goto L135
L135:
	;
	if base.Ui32(v502) <= base.Ui32(int32(-17)) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 3, 1))))
	v538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 1, 1))))
	v543 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 2, 1))))
	v574 = v533 | (v504<<(uint(int32(24))%32)&int32(251658240) | v538<<(uint(int32(16))%32)) | v543<<(uint(int32(8))%32) + int32(2113664)
	goto L127
L137:
	;
	goto L138
L138:
	;
	if v502 != int32(-16) {
		v570 = int32(-1)
		goto L128
	} else {
		goto L139
	}
L139:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 1, 4)))
	v559 = int32(8)
	v563 = int32(base.Ui32((v553^base.I32_rotr(v553, int32(16)))&int32(-16711936))>>(uint(v559)%32)) ^ base.I32_rotr(v553, v559)
	v565 = v563 + int32(270549120)
	if base.Ui32(v565) < base.Ui32(v563) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v567 = int32(-1)
	goto L142
L141:
	;
	v567 = v565
	goto L142
L142:
	;
	v570 = v567
	goto L128
L143:
	;
	v578 = v574 + v388
	if base.Ui32(v578) < base.Ui32(int32(8)) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L144
	}
L144:
	;
	if base.Ui32(v576) <= base.Ui32(v578) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L145
	}
L145:
	;
	v582 = v496 - v498
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4))) = v582
	v584 = v481 + v498
	if v97 == int32(48) {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	v821 = v815 - v92
	if base.Ui32(v821) < base.Ui32(v817) {
		goto L206
	} else {
		goto L207
	}
L147:
	;
	v587 = v578 + v582
	if base.Ui32(v576) < base.Ui32(v587) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	v608 = int32(-1)
	v609 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 0, 1))))
	if v609 == int32(255) {
		goto L154
	} else {
		goto L155
	}
L150:
	;
	if v392 != 0 {
		v815 = v584
		v816 = v582
		v817 = v576
		goto L146
	} else {
		goto L151
	}
L151:
	;
	v590 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739400, 0, 8)))
	if v590 == int64(0) {
		v815 = v584
		v816 = v582
		v817 = v576
		goto L146
	} else {
		goto L152
	}
L152:
	;
	F__ZN10recv_sys_t11parse_page0E9page_id_tPKhbb(m, v403, v584-v578, base.B2i32(base.Ui32(v578) < base.Ui32(int32(47)))&base.B2i32(base.Ui32(int32(49)) < base.Ui32(v587)), base.B2i32(base.Ui32(v578) < base.Ui32(int32(55)))&base.B2i32(base.Ui32(int32(57)) < base.Ui32(v587)))
	mBase = m.M
	v605 = m.ExcPending
	if v605 != 0 {
		goto L26
	} else {
		goto L153
	}
L153:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v815 = v584
	v816 = v582
	v817 = v607
	goto L146
L154:
	;
	v619 = v608
	goto L156
L155:
	;
	v619 = base.I32_clz((v609^v608)<<(uint(int32(24))%32)) + int32(1)
	goto L156
L156:
	;
	if base.Ui32(int32(3)) < base.Ui32(v619) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L157
	}
L157:
	;
	v623 = v619 & int32(255)
	if base.Ui32(v582) < base.Ui32(v623) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L158
	}
L158:
	;
	v627 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 0, 1))))
	v629 = v627 & int32(255)
	if int32(0) <= v627 {
		v695 = v629
		goto L160
	} else {
		goto L161
	}
L159:
	;
	if base.Ui32(v576) < base.Ui32(v699+v578) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L175
	}
L160:
	;
	v699 = v695
	goto L159
L161:
	;
	if base.Ui32(v627) <= base.Ui32(int32(-65)) {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v634 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1, 1))))
	v699 = v634 | v629<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L159
L163:
	;
	goto L164
L164:
	;
	if base.Ui32(v627) <= base.Ui32(int32(-33)) {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 2, 1))))
	v650 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1, 1))))
	v699 = v644 | v629<<(uint(int32(16))%32)&int32(2031616) | v650<<(uint(int32(8))%32) + int32(16512)
	goto L159
L166:
	;
	goto L167
L167:
	;
	if base.Ui32(v627) <= base.Ui32(int32(-17)) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 3, 1))))
	v663 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1, 1))))
	v668 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 2, 1))))
	v699 = v658 | (v629<<(uint(int32(24))%32)&int32(251658240) | v663<<(uint(int32(16))%32)) | v668<<(uint(int32(8))%32) + int32(2113664)
	goto L159
L169:
	;
	goto L170
L170:
	;
	if v627 != int32(-16) {
		v695 = int32(-1)
		goto L160
	} else {
		goto L171
	}
L171:
	;
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1, 4)))
	v684 = int32(8)
	v688 = int32(base.Ui32((v678^base.I32_rotr(v678, int32(16)))&int32(-16711936))>>(uint(v684)%32)) ^ base.I32_rotr(v678, v684)
	v690 = v688 + int32(270549120)
	if base.Ui32(v690) < base.Ui32(v688) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v692 = int32(-1)
	goto L174
L173:
	;
	v692 = v690
	goto L174
L174:
	;
	v695 = v692
	goto L160
L175:
	;
	v702 = v582 - v623
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4))) = v702
	v704 = v584 + v623
	if v97 == int32(64) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	if base.Ui32(v699) < base.Ui32(v702) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	v708 = int32(-1)
	v709 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 0, 1))))
	if v709 == int32(255) {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	v815 = v704
	v816 = v702
	v817 = v576
	goto L146
L180:
	;
	v719 = v708
	goto L182
L181:
	;
	v719 = base.I32_clz((v709^v708)<<(uint(int32(24))%32)) + int32(1)
	goto L182
L182:
	;
	if base.Ui32(int32(3)) < base.Ui32(v719) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L183
	}
L183:
	;
	if v702 != v719&int32(255) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L184
	}
L184:
	;
	v727 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 0, 1))))
	v729 = v727 & int32(255)
	if int32(0) <= v727 {
		v795 = v729
		goto L186
	} else {
		goto L187
	}
L185:
	;
	v800 = int32(1)
	v801 = int32(base.Ui32(v799) >> (uint(v800) % 32))
	if v799&v800 != 0 {
		goto L201
	} else {
		goto L202
	}
L186:
	;
	v799 = v795
	goto L185
L187:
	;
	if base.Ui32(v727) <= base.Ui32(int32(-65)) {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v734 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 1, 1))))
	v799 = v734 | v729<<(uint(int32(8))%32)&int32(16128) + int32(128)
	goto L185
L189:
	;
	goto L190
L190:
	;
	if base.Ui32(v727) <= base.Ui32(int32(-33)) {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v744 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 2, 1))))
	v750 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 1, 1))))
	v799 = v744 | v729<<(uint(int32(16))%32)&int32(2031616) | v750<<(uint(int32(8))%32) + int32(16512)
	goto L185
L192:
	;
	goto L193
L193:
	;
	if base.Ui32(v727) <= base.Ui32(int32(-17)) {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v758 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 3, 1))))
	v763 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 1, 1))))
	v768 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 2, 1))))
	v799 = v758 | (v729<<(uint(int32(24))%32)&int32(251658240) | v763<<(uint(int32(16))%32)) | v768<<(uint(int32(8))%32) + int32(2113664)
	goto L185
L195:
	;
	goto L196
L196:
	;
	if v727 != int32(-16) {
		v795 = int32(-1)
		goto L186
	} else {
		goto L197
	}
L197:
	;
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 1, 4)))
	v784 = int32(8)
	v788 = int32(base.Ui32((v778^base.I32_rotr(v778, int32(16)))&int32(-16711936))>>(uint(v784)%32)) ^ base.I32_rotr(v778, v784)
	v790 = v788 + int32(270549120)
	if base.Ui32(v790) < base.Ui32(v788) {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v792 = int32(-1)
	goto L200
L199:
	;
	v792 = v790
	goto L200
L200:
	;
	v795 = v792
	goto L186
L201:
	;
	v810 = v578 + (v801 ^ int32(-1))
	goto L203
L202:
	;
	v810 = v578 + v801 + v800
	goto L203
L203:
	;
	if base.Ui32(v810) < base.Ui32(int32(8)) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L204
	}
L204:
	;
	if base.Ui32(v576) < base.Ui32(v810+v699) {
		v882 = v386
		v888 = v391
		v889 = v392
		goto L23
	} else {
		goto L205
	}
L205:
	;
	v815 = v704
	v816 = v702
	v817 = v576
	goto L146
L206:
	;
	v824 = v76 + v821
	goto L208
L207:
	;
	v824 = v386
	goto L208
L208:
	;
	v826 = v824
	v827 = v815
	v829 = v578 + v816
	goto L97
L209:
	;
	v834 = F__ZNK10recv_sys_t21parse_store_if_existsEj(m, v391)
	mBase = m.M
	v835 = m.ExcPending
	if v835 != 0 {
		goto L26
	} else {
		goto L212
	}
L210:
	;
	goto L211
L211:
	;
	if v826 == v827 {
		goto L214
	} else {
		goto L215
	}
L212:
	;
	if v834 == int32(0) {
		v937 = v826
		v940 = v829
		v943 = v391
		v944 = v392
		v947 = v404
		goto L5
	} else {
		goto L213
	}
L213:
	;
	goto L211
L214:
	;
	v839 = v76
	goto L216
L215:
	;
	v839 = v92
	goto L216
L216:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	v841 = v826 + v840
	v843 = F__ZN10recv_sys_t11parse_storeE9page_id_tPKhm(m, v403, v839, v841-v76)
	mBase = m.M
	v844 = m.ExcPending
	if v844 != 0 {
		goto L26
	} else {
		goto L217
	}
L217:
	;
	if v843 == int32(0) {
		v937 = v826
		v940 = v829
		v943 = v391
		v944 = v392
		v947 = v404
		goto L5
	} else {
		goto L218
	}
L218:
	;
	F__ZN10recv_sys_t6rewindEPKhS1_(m, l0, v841)
	mBase = m.M
	v848 = m.ExcPending
	if v848 != 0 {
		goto L26
	} else {
		goto L219
	}
L219:
	;
	if l1 == int32(0) {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	F__ZN10recv_sys_t9parse_oomEv(m)
	mBase = m.M
	v852 = m.ExcPending
	if v852 != 0 {
		goto L26
	} else {
		goto L223
	}
L221:
	;
	goto L222
L222:
	;
	F__ZN10recv_sys_t5applyEb(m, int32(0))
	mBase = m.M
	v856 = m.ExcPending
	if v856 != 0 {
		goto L26
	} else {
		goto L224
	}
L223:
	;
	v916 = int32(3)
	goto L7
L224:
	;
	goto L25
L225:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L226:
	;
	v916 = int32(2)
	goto L7
L227:
	;
	if v898 == int32(0) {
		v937 = v882
		v940 = v896
		v943 = v888
		v944 = v889
		v947 = v896
		goto L5
	} else {
		goto L228
	}
L228:
	;
	v916 = v898
	goto L7
L229:
	;
	if v908 == int32(0) {
		v930 = v902
		v934 = v906
		v935 = v907
		goto L6
	} else {
		goto L230
	}
L230:
	;
	v916 = v908
	goto L7
}
func F__ZN10recv_sys_t19free_corrupted_pageE9page_id_tRK10fil_node_t(m *base.Module, l0 int64, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v1 int64
	_ = v1
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int64
	_ = v41
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	v1 = l0
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v14 = base.AtomicLoad32_8u(m, int32(18739358), v3)
	if v14 == int32(1) {
		v18 = F___pthread_mutex_lock(m, int32(18739328))
		mBase = m.M
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739420, 0, 4)))
		if v20 == int32(0) {
			v51 = F___pthread_mutex_unlock(m, int32(18739328))
			mBase = m.M
			v91 = v3
			v98 = v91
			m.G0 = v10 + int32(16)
			return v98
		} else {
			v26 = v20
			v28 = int32(18739420)
			for {
				v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 8)))
				v32 = base.B2i32(base.Ui64(v31) < base.Ui64(v1))
				if base.Ui64(v31) < base.Ui64(v1) {
					v33 = v28
				} else {
					v33 = v26
				}
				if base.Ui64(v31) < base.Ui64(v1) {
					v36 = int32(4)
				} else {
					v36 = int32(0)
				}
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v36)), 0, 4)))
				if v38 != 0 {
					v26 = v38
					v28 = v33
					continue
				} else {
					break
				}
				break
			}
			if v33 == int32(18739420) {
				v51 = F___pthread_mutex_unlock(m, int32(18739328))
				mBase = m.M
				v91 = v3
				v98 = v91
				m.G0 = v10 + int32(16)
				return v98
			} else {
				v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 16, 8)))
				if base.Ui64(v41) <= base.Ui64(v1) {
					v52 = int32(255)
					base.AtomicStore32_8(m, v33, int32(24), v52)
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
					if v56 == int32(0) {
						F__ZN10recv_sys_t14set_corrupt_fsEv(m)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v62 = F___pthread_mutex_unlock(m, int32(18739328))
							mBase = m.M
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v66
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = uint32(v1)
							if v64 != 0 {
								v72 = int32(1570)
							} else {
								v72 = int32(1571)
							}
							m.T0[v72].(func(*base.Module, int32, int32))(m, int32(8510651), v10)
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v91 = int32(1)
								v98 = v91
								m.G0 = v10 + int32(16)
								return v98
							}
						}
					} else {
						v62 = F___pthread_mutex_unlock(m, int32(18739328))
						mBase = m.M
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744904, 0, 4)))
						v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v66
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = uint32(v1)
						if v64 != 0 {
							v72 = int32(1570)
						} else {
							v72 = int32(1571)
						}
						m.T0[v72].(func(*base.Module, int32, int32))(m, int32(8510651), v10)
						mBase = m.M
						v74 = m.ExcPending
						if v74 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v91 = int32(1)
							v98 = v91
							m.G0 = v10 + int32(16)
							return v98
						}
					}
				} else {
					v51 = F___pthread_mutex_unlock(m, int32(18739328))
					mBase = m.M
					v91 = v3
					v98 = v91
					m.G0 = v10 + int32(16)
					return v98
				}
			}
		}
	} else {
		v98 = v3
		m.G0 = v10 + int32(16)
		return v98
	}
}
func F__ZN10recv_sys_t5closeEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int64
	_ = v79
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v149 int64
	_ = v149
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v170 int64
	_ = v170
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739392, 0, 8)))
	if v5 != int64(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741508, 0, 4))) = int32(0)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741496, 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741492, 0, 4)))
	v17 = (v12 - v14) >> (uint(int32(2)) % 32)
	if base.Ui32(int32(3)) <= base.Ui32(v17) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v94 = int32(27618792)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618796, 0, 4)))
	if v96 != 0 {
		goto L31
	} else {
		goto L32
	}
L4:
	;
	v20 = v14
	goto L7
L5:
	;
	v50 = v17
	goto L6
L6:
	;
	switch v50 - int32(1) {
	case 0:
		v56 = int32(512)
		goto L15
	case 1:
		goto L16
	default:
		goto L14
	}
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v23 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v50 = v46
	goto L6
L9:
	;
	v36 = int32(18741492)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741492, 0, 4)))
	v40 = v38 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741492, 0, 4))) = v40
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741496, 0, 4)))
	v45 = int32(2)
	v46 = (v43 - v40) >> (uint(v45) % 32)
	if base.Ui32(v45) < base.Ui32(v46) {
		v20 = v40
		goto L7
	} else {
		goto L13
	}
L10:
	;
	F_dlfree(m, v23)
	mBase = m.M
	goto L9
L11:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v27 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v31 = F_malloc_usable_size(m, v23)
	mBase = m.M
	v34 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v31))
	goto L10
L13:
	;
	goto L8
L14:
	;
	F__ZN10recv_sys_t5clearEv(m)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741504, 0, 4))) = v56
	goto L14
L16:
	;
	v56 = int32(1024)
	goto L15
L17:
	;
	return
L18:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618820, 0, 4)))
	if v63 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v76 = int32(27618820)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618816, 0, 4))) = v76
	v79 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27618820, 0, 8))) = v79
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18739392, 0, 8))) = v79
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739328, 0, 4)))
	goto L27
L20:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIKjN3_x24_04itemEEENS_19__map_value_compareIS2_S5_NS_4lessIS2_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v64)
	mBase = m.M
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIKjN3_x24_04itemEEENS_19__map_value_compareIS2_S5_NS_4lessIS2_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v66)
	mBase = m.M
	v68 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 31, 1))))
	if v68 < int32(0) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	goto L19
L23:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 28, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 20, 4)))
	F___wrap_free(m, v72)
	mBase = m.M
	goto L25
L24:
	;
	goto L25
L25:
	;
	F___wrap_free(m, v63)
	mBase = m.M
	goto L22
L26:
	;
	goto L3
L27:
	;
	goto L29
L29:
	;
	goto L26
L30:
	;
	v113 = int32(27618796)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618792, 0, 4))) = v113
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27618796, 0, 8))) = int64(0)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618804, 0, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618808, 0, 4)))
	if v119 != v121 {
		goto L37
	} else {
		goto L38
	}
L31:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIj11file_name_tEENS_19__map_value_compareIjS3_NS_4lessIjEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, v94, v97)
	mBase = m.M
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIj11file_name_tEENS_19__map_value_compareIjS3_NS_4lessIjEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, v94, v99)
	mBase = m.M
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 72, 4)))
	F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v96+int32(68), v103)
	mBase = m.M
	v105 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 35, 1))))
	if v105 < int32(0) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	goto L30
L34:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 32, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 24, 4)))
	F___wrap_free(m, v109)
	mBase = m.M
	goto L36
L35:
	;
	goto L36
L36:
	;
	F___wrap_free(m, v96)
	mBase = m.M
	goto L33
L37:
	;
	v125 = v121 - int32(24)
	goto L40
L38:
	;
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618808, 0, 4))) = v119
	v182 = int32(27618832)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618836, 0, 4)))
	if v184 != 0 {
		goto L58
	} else {
		goto L59
	}
L40:
	;
	v130 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(23))), 0, 1))))
	if v130 < int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L39
L42:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(20))), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(12))), 0, 4)))
	if v138 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	goto L44
L44:
	;
	v153 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(11))), 0, 1))))
	if v153 < int32(0) {
		goto L49
	} else {
		goto L50
	}
L45:
	;
	goto L44
L46:
	;
	F_dlfree(m, v138)
	mBase = m.M
	goto L45
L47:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v142 == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v146 = F_malloc_usable_size(m, v138)
	mBase = m.M
	v149 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v146))
	goto L46
L49:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+int32(8))), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	if v159 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L50:
	;
	goto L51
L51:
	;
	if v125-int32(4) != v119 {
		v125 = v125 - int32(28)
		goto L40
	} else {
		goto L56
	}
L52:
	;
	goto L51
L53:
	;
	F_dlfree(m, v159)
	mBase = m.M
	goto L52
L54:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v163 == int32(0) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v167 = F_malloc_usable_size(m, v159)
	mBase = m.M
	v170 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v167))
	goto L53
L56:
	;
	goto L41
L57:
	;
	v191 = int32(27618836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618844, 0, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618832, 0, 4))) = v191
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27618836, 0, 8))) = int64(0)
	v199 = int32(18741516)
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741512, 0, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741516, 0, 4)))
	if v201 != v203 {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m, v182, v185)
	mBase = m.M
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIK9page_id_tyEENS_19__map_value_compareIS3_S4_NS_4lessIS3_EELb1EEE12ut_allocatorIS4_Lb1EEE7destroyEPNS_11__tree_nodeIS4_PvEE(m, v182, v187)
	mBase = m.M
	F___wrap_free(m, v184)
	mBase = m.M
	goto L60
L59:
	;
	goto L60
L60:
	;
	goto L57
L61:
	;
	v205 = v201
	goto L64
L62:
	;
	v221 = v201
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741516, 0, 4))) = v221
	F__ZNSt3__26vectorI10log_file_tNS_9allocatorIS1_EEE13shrink_to_fitEv(m)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L17
	} else {
		goto L71
	}
L64:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4)))
	if v208 != int32(-1) {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741512, 0, 4)))
	v221 = v217
	goto L63
L66:
	;
	F__ZN10log_file_t5closeEv(m, v205)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L17
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v214 = v205 + int32(4)
	if v214 != v203 {
		v205 = v214
		goto L64
	} else {
		goto L70
	}
L69:
	;
	goto L68
L70:
	;
	goto L65
L71:
	;
	return
}
