package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_GetHashId(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	if l1 == int32(20) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v8
		v10 = int32(0)
		base.Simd_p_fx0(m, l0, l2)
		return v10
	} else {
		if l3 == int32(4) {
			v19 = int32(0)
			v21 = m.G0
			v23 = v21 - int32(112)
			m.G0 = v23
			v27 = F_wc_InitSha_ex(m, v23, v19, int32(-2))
			mBase = m.M
			if v27 == v19 {
				v30 = F_wc_ShaUpdate(m, v23, l0, l1)
				mBase = m.M
				if v30 == int32(0) {
					v33 = F_wc_ShaFinal(m, v23, l2)
					mBase = m.M
					v34 = v33
				} else {
					v34 = v30
				}
				v35 = v34
			} else {
				v35 = v27
			}
			m.G0 = v23 + int32(112)
			v39 = v35
		} else {
			v39 = int32(-174)
		}
		return v39
	}
}
func F_HashSkeData(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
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
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	v13 = l1 - int32(1)
	if base.Ui32(v13) <= base.Ui32(int32(19)) {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13<<(uint(int32(2))%32)+int32(15990304))), 0, 4)))
		v21 = v20
	} else {
		v21 = int32(-173)
	}
	if v21 <= int32(0) {
		return int32(-328)
	} else {
		v26 = int32(-125)
		if base.Ui32(int32(-65)) < base.Ui32(l3) {
			v104 = v26
			return v104
		} else {
			v30 = l3 - int32(-64)
			v31 = F_wolfSSL_Malloc(m, v30)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = v31
				if v31 == int32(0) {
					v104 = v26
					return v104
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v30
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					base.Simd_p_fx16(m, v39, v31)
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					base.Simd_p_fx17(m, v49, v48)
					if l3 != 0 {
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
						base.MemoryCopy(m, v58-int32(-64), l2, l3)
					} else {
					}
					if l4 == int32(9) {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v21
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
						if v67&int32(8192) != 0 {
							v77 = v67
							v79 = v21
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v77 & int32(-8193)
							v83 = F_wolfSSL_Malloc(m, v79)
							mBase = m.M
							v84 = m.ExcPending
							if v84 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v83
								if v83 == int32(0) {
									v104 = v26
									return v104
								} else {
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
									v93 = F_wc_Hash_ex(m, l1, v88, v89, v83, v90, int32(0), int32(-2))
									mBase = m.M
									v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
									if v94 != 0 {
										F_wolfSSL_Free(m, v94)
										mBase = m.M
										v96 = m.ExcPending
										if v96 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = int32(0)
											v104 = v93
											return v104
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = int32(0)
										v104 = v93
										return v104
									}
								}
							}
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
							if v70 == int32(0) {
								v77 = v67
								v79 = v21
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v77 & int32(-8193)
								v83 = F_wolfSSL_Malloc(m, v79)
								mBase = m.M
								v84 = m.ExcPending
								if v84 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v83
									if v83 == int32(0) {
										v104 = v26
										return v104
									} else {
										v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
										v93 = F_wc_Hash_ex(m, l1, v88, v89, v83, v90, int32(0), int32(-2))
										mBase = m.M
										v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
										if v94 != 0 {
											F_wolfSSL_Free(m, v94)
											mBase = m.M
											v96 = m.ExcPending
											if v96 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = int32(0)
												v104 = v93
												return v104
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = int32(0)
											v104 = v93
											return v104
										}
									}
								}
							} else {
								F_wolfSSL_Free(m, v70)
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
									v77 = v76
									v79 = v75
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v77 & int32(-8193)
									v83 = F_wolfSSL_Malloc(m, v79)
									mBase = m.M
									v84 = m.ExcPending
									if v84 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v83
										if v83 == int32(0) {
											v104 = v26
											return v104
										} else {
											v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
											v93 = F_wc_Hash_ex(m, l1, v88, v89, v83, v90, int32(0), int32(-2))
											mBase = m.M
											v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
											if v94 != 0 {
												F_wolfSSL_Free(m, v94)
												mBase = m.M
												v96 = m.ExcPending
												if v96 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = int32(0)
													v104 = v93
													return v104
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = int32(0)
												v104 = v93
												return v104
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
func F_Hash_DRBG_Generate(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int64
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v31, v31__h uint64
	_, _ = v31, v31__h
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v38 int64
	_ = v38
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v67 int32
	_ = v67
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v153 int32
	_ = v153
	var v165 int32
	_ = v165
	var v177 int32
	_ = v177
	var v189 int32
	_ = v189
	var v201 int32
	_ = v201
	var v213 int32
	_ = v213
	var v226, v226__h uint64
	_, _ = v226, v226__h
	var v229 int32
	_ = v229
	var v230, v230__h uint64
	_, _ = v230, v230__h
	var v233, v233__h uint64
	_, _ = v233, v233__h
	var v236, v236__h uint64
	_, _ = v236, v236__h
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v275 int32
	_ = v275
	var v284, v284__h uint64
	_, _ = v284, v284__h
	var v285 int32
	_ = v285
	var v288, v288__h uint64
	_, _ = v288, v288__h
	var v295 int32
	_ = v295
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v320 int32
	_ = v320
	var v331 int32
	_ = v331
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v349, v349__h uint64
	_, _ = v349, v349__h
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v362, v362__h uint64
	_, _ = v362, v362__h
	var v365, v365__h uint64
	_, _ = v365, v365__h
	var v366 int32
	_ = v366
	var v368, v368__h uint64
	_, _ = v368, v368__h
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v443 int32
	_ = v443
	var v455 int32
	_ = v455
	var v467 int32
	_ = v467
	var v479 int32
	_ = v479
	var v491 int32
	_ = v491
	var v503 int32
	_ = v503
	var v515 int32
	_ = v515
	var v528, v528__h uint64
	_, _ = v528, v528__h
	var v531 int32
	_ = v531
	var v532, v532__h uint64
	_, _ = v532, v532__h
	var v535, v535__h uint64
	_, _ = v535, v535__h
	var v538, v538__h uint64
	_, _ = v538, v538__h
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v577 int32
	_ = v577
	var v582 int32
	_ = v582
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v779 int32
	_ = v779
	var v782 int32
	_ = v782
	var v788 int32
	_ = v788
	var v792 int32
	_ = v792
	var v794 int64
	_ = v794
	var v796 int64
	_ = v796
	var v797 int64
	_ = v797
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v811 int64
	_ = v811
	var v814 int64
	_ = v814
	var v816 int64
	_ = v816
	var v818 int64
	_ = v818
	var v820 int64
	_ = v820
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v852 int32
	_ = v852
	var v854 int32
	_ = v854
	var v857 int32
	_ = v857
	var v859 int32
	_ = v859
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v867 int32
	_ = v867
	var v869 int32
	_ = v869
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v912 int32
	_ = v912
	var v914 int32
	_ = v914
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v927 int32
	_ = v927
	var v929 int32
	_ = v929
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v937 int32
	_ = v937
	var v939 int32
	_ = v939
	var v942 int32
	_ = v942
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v949 int32
	_ = v949
	var v952 int32
	_ = v952
	var v954 int32
	_ = v954
	var v957 int32
	_ = v957
	var v959 int32
	_ = v959
	var v962 int32
	_ = v962
	var v964 int32
	_ = v964
	var v967 int32
	_ = v967
	var v969 int32
	_ = v969
	var v972 int32
	_ = v972
	var v974 int32
	_ = v974
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v982 int32
	_ = v982
	var v984 int32
	_ = v984
	var v987 int32
	_ = v987
	var v989 int32
	_ = v989
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v997 int32
	_ = v997
	var v999 int32
	_ = v999
	var v1002 int32
	_ = v1002
	var v1004 int32
	_ = v1004
	var v1007 int32
	_ = v1007
	var v1009 int32
	_ = v1009
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1017 int32
	_ = v1017
	var v1019 int32
	_ = v1019
	var v1022 int32
	_ = v1022
	var v1024 int32
	_ = v1024
	var v1027 int32
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1032 int32
	_ = v1032
	var v1034 int32
	_ = v1034
	var v1037 int32
	_ = v1037
	var v1039 int32
	_ = v1039
	var v1042 int32
	_ = v1042
	var v1044 int32
	_ = v1044
	var v1047 int32
	_ = v1047
	var v1049 int32
	_ = v1049
	var v1052 int32
	_ = v1052
	var v1054 int32
	_ = v1054
	var v1057 int32
	_ = v1057
	var v1059 int32
	_ = v1059
	var v1062 int32
	_ = v1062
	var v1064 int32
	_ = v1064
	var v1067 int32
	_ = v1067
	var v1069 int32
	_ = v1069
	var v1072 int32
	_ = v1072
	var v1074 int32
	_ = v1074
	var v1077 int32
	_ = v1077
	var v1079 int32
	_ = v1079
	var v1082 int32
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1087 int32
	_ = v1087
	var v1089 int32
	_ = v1089
	var v1092 int32
	_ = v1092
	var v1094 int32
	_ = v1094
	var v1097 int32
	_ = v1097
	var v1099 int32
	_ = v1099
	var v1102 int32
	_ = v1102
	var v1104 int32
	_ = v1104
	var v1107 int32
	_ = v1107
	var v1122 int32
	_ = v1122
	var v1123 int64
	_ = v1123
	var v1128 int32
	_ = v1128
	var v1131, v1131__h uint64
	_, _ = v1131, v1131__h
	var v1138 int32
	_ = v1138
	var v1143 int32
	_ = v1143
	var v1152 int32
	_ = v1152
	var v1153, v1153__h uint64
	_, _ = v1153, v1153__h
	var v1158 int32
	_ = v1158
	var v1162 int32
	_ = v1162
	v4 = int32(0)
	v9, v9__h = 0x0, 0x0
	v13 = m.G0
	v15 = v13 - int32(224)
	m.G0 = v15
	if l0 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(224)
	return v1162
L2:
	;
	v1162 = int32(1)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(999999)) < base.Ui64(v20) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v1162 = int32(2)
	goto L1
L6:
	;
	goto L7
L7:
	;
	v24 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 15, 1))) = uint8(v24)
	v26 = int32(8)
	base.Simd_p_fx58(m, l0, v15)
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 55, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 95, 8))) = v38
	v47 = l1
	v48 = l2
	v52 = v4
	goto L10
L8:
	;
	v1152 = base.AtomicFence(m)
	v1153, v1153__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(64), v1153, v1153__h)
	base.Simd_p_v128_store(m, v15, int32(48), v9, v9__h)
	v1158 = base.AtomicFence(m)
	v1162 = v1143
	goto L1
L9:
	;
	v1128 = base.AtomicFence(m)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 95, 8))) = int64(0)
	v1131, v1131__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(80), v1131, v1131__h)
	base.Simd_p_v128_store(m, v15, int32(64), v9, v9__h)
	base.Simd_p_v128_store(m, v15, int32(48), v9, v9__h)
	v1138 = base.AtomicFence(m)
	v1143 = int32(1)
	goto L8
L10:
	;
	v59 = v15 + int32(112)
	if v59 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v346 = base.AtomicFence(m)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 95, 8))) = int64(0)
	v349, v349__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(80), v349, v349__h)
	base.Simd_p_v128_store(m, v15, int32(64), v9, v9__h)
	base.Simd_p_v128_store(m, v15, int32(48), v9, v9__h)
	v356 = base.AtomicFence(m)
	v358 = v15 + int32(112)
	if v358 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L12:
	;
	v119 = v15 + int32(112)
	v121 = v15 + int32(16)
	v123 = int32(-173)
	if v119 == int32(0) {
		v244 = v123
		goto L35
	} else {
		goto L36
	}
L13:
	;
	if v73 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v73 = int32(-173)
	goto L13
L15:
	;
	goto L16
L16:
	;
	v63, v63__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
	base.Simd_p_v128_store(m, v59, int32(16), v63, v63__h)
	v66, v66__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
	v67 = int32(0)
	base.Simd_p_v128_store(m, v59, v67, v66, v66__h)
	v69, v69__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v59, int32(96), v69, v69__h)
	v73 = v67
	goto L13
L17:
	;
	v81 = F_wc_Sha256Update(m, v15+int32(112), v15+int32(48), int32(55))
	mBase = m.M
	if v81 == int32(0) {
		goto L12
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v85 = v15 + int32(112)
	if v85 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L19
L21:
	;
	goto L9
L22:
	;
	v88 = base.AtomicFence(m)
	v90 = v85 & int32(3)
	if v90 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	goto L24
L24:
	;
	goto L21
L25:
	;
	v114 = base.AtomicFence(m)
	goto L24
L26:
	;
	base.MemoryFill(m, v85, int32(0), int32(112))
	goto L25
L27:
	;
	goto L28
L28:
	;
	v97 = int32(4) - v90
	if v97 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	base.MemoryFill(m, v85, int32(0), v97)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v100 = v85 + v97
	v101 = int32(0)
	base.MemoryFill(m, v100, v101, int32(108))
	if v90 == v101 {
		goto L25
	} else {
		goto L32
	}
L32:
	;
	if v90 == int32(0) {
		goto L25
	} else {
		goto L33
	}
L33:
	;
	base.MemoryFill(m, v100+int32(108), int32(0), v90)
	goto L25
L34:
	;
	v246 = v15 + int32(112)
	if v246 != 0 {
		goto L40
	} else {
		goto L41
	}
L35:
	;
	goto L34
L36:
	;
	if v121 == int32(0) {
		v244 = v123
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v128 = F_Sha256Final(m, v119)
	mBase = m.M
	if v128 != 0 {
		v244 = v128
		goto L35
	} else {
		goto L38
	}
L38:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 16, 4)))
	v130 = int32(16)
	v133 = int32(-16711936)
	v135 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 16, 4))) = int32(base.Ui32((v129^base.I32_rotr(v129, v130))&v133)>>(uint(v135)%32)) ^ base.I32_rotr(v129, v135)
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 20, 4))) = int32(base.Ui32((v141^base.I32_rotr(v141, v130))&v133)>>(uint(v135)%32)) ^ base.I32_rotr(v141, v135)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 24, 4))) = int32(base.Ui32((v153^base.I32_rotr(v153, v130))&v133)>>(uint(v135)%32)) ^ base.I32_rotr(v153, v135)
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 28, 4))) = int32(base.Ui32((v165^base.I32_rotr(v165, v130))&v133)>>(uint(v135)%32)) ^ base.I32_rotr(v165, v135)
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4))) = int32(base.Ui32((v177^base.I32_rotr(v177, v130))&v133)>>(uint(v135)%32)) ^ base.I32_rotr(v177, v135)
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4))) = int32(base.Ui32((v189^base.I32_rotr(v189, v130))&v133)>>(uint(v135)%32)) ^ base.I32_rotr(v189, v135)
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4))) = int32(base.Ui32((v201^base.I32_rotr(v201, v130))&v133)>>(uint(v135)%32)) ^ base.I32_rotr(v201, v135)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 12, 4))) = int32(base.Ui32((v213^base.I32_rotr(v213, v130))&v133)>>(uint(v135)%32)) ^ base.I32_rotr(v213, v135)
	v229 = int32(0)
	v233, v233__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
	v236, v236__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
	base.Simd_p_fx59(m, v119, v121, v233, v233__h, v236, v236__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 104, 4))) = v229
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 96, 8))) = int64(0)
	v244 = v229
	goto L35
L39:
	;
	if v244 != 0 {
		goto L9
	} else {
		goto L52
	}
L40:
	;
	v249 = base.AtomicFence(m)
	v251 = v246 & int32(3)
	if v251 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L41:
	;
	goto L42
L42:
	;
	goto L39
L43:
	;
	v275 = base.AtomicFence(m)
	goto L42
L44:
	;
	base.MemoryFill(m, v246, int32(0), int32(112))
	goto L43
L45:
	;
	goto L46
L46:
	;
	v258 = int32(4) - v251
	if v258 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	base.MemoryFill(m, v246, int32(0), v258)
	goto L49
L48:
	;
	goto L49
L49:
	;
	v261 = v246 + v258
	v262 = int32(0)
	base.MemoryFill(m, v261, v262, int32(108))
	if v251 == v262 {
		goto L43
	} else {
		goto L50
	}
L50:
	;
	if v251 == int32(0) {
		goto L43
	} else {
		goto L51
	}
L51:
	;
	base.MemoryFill(m, v261+int32(108), int32(0), v251)
	goto L43
L52:
	;
	if v48 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v344 = v52 + int32(1)
	if v344 != int32(base.Ui32(l2+int32(31))>>(uint(int32(5))%32)) {
		v47 = v331
		v48 = v342
		v52 = v344
		goto L10
	} else {
		goto L65
	}
L54:
	;
	v331 = v47
	v342 = int32(0)
	goto L53
L55:
	;
	if base.Ui32(int32(32)) <= base.Ui32(v48) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v285 = int32(16)
	base.Simd_p_fx60(m, v15, v47)
	v295 = int32(54)
	goto L59
L57:
	;
	goto L58
L58:
	;
	if v48 == int32(0) {
		goto L54
	} else {
		goto L64
	}
L59:
	;
	v306 = v15 + int32(48) + v295
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))))
	v309 = v307 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))) = uint8(v309)
	if v295 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v320 = int32(32)
	v331 = v47 + v320
	v342 = v48 - v320
	goto L53
L61:
	;
	goto L60
L62:
	;
	if v309&int32(255) == int32(0) {
		v295 = v295 - int32(1)
		goto L59
	} else {
		goto L63
	}
L63:
	;
	goto L61
L64:
	;
	base.MemoryCopy(m, v47, v15+int32(16), v48)
	goto L54
L65:
	;
	goto L11
L66:
	;
	v1123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v1123 + int64(1)
	v1143 = v1122
	goto L8
L67:
	;
	v421 = v15 + int32(112)
	v423 = v15 + int32(48)
	v425 = int32(-173)
	if v421 == int32(0) {
		v546 = v425
		goto L90
	} else {
		goto L91
	}
L68:
	;
	v386 = v15 + int32(112)
	if v386 != 0 {
		goto L77
	} else {
		goto L78
	}
L69:
	;
	if v372 != 0 {
		goto L68
	} else {
		goto L73
	}
L70:
	;
	v372 = int32(-173)
	goto L69
L71:
	;
	goto L72
L72:
	;
	v362, v362__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
	base.Simd_p_v128_store(m, v358, int32(16), v362, v362__h)
	v365, v365__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
	v366 = int32(0)
	base.Simd_p_v128_store(m, v358, v366, v365, v365__h)
	v368, v368__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v358, int32(96), v368, v368__h)
	v372 = v366
	goto L69
L73:
	;
	v378 = F_wc_Sha256Update(m, v15+int32(112), v15+int32(15), int32(1))
	mBase = m.M
	if v378 != 0 {
		goto L68
	} else {
		goto L74
	}
L74:
	;
	v382 = F_wc_Sha256Update(m, v15+int32(112), l0+v26, int32(55))
	mBase = m.M
	if v382 == int32(0) {
		goto L67
	} else {
		goto L75
	}
L75:
	;
	goto L68
L76:
	;
	v1122 = int32(1)
	goto L66
L77:
	;
	v389 = base.AtomicFence(m)
	v391 = v386 & int32(3)
	if v391 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L78:
	;
	goto L79
L79:
	;
	goto L76
L80:
	;
	v415 = base.AtomicFence(m)
	goto L79
L81:
	;
	base.MemoryFill(m, v386, int32(0), int32(112))
	goto L80
L82:
	;
	goto L83
L83:
	;
	v398 = int32(4) - v391
	if v398 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	base.MemoryFill(m, v386, int32(0), v398)
	goto L86
L85:
	;
	goto L86
L86:
	;
	v401 = v386 + v398
	v402 = int32(0)
	base.MemoryFill(m, v401, v402, int32(108))
	if v391 == v402 {
		goto L80
	} else {
		goto L87
	}
L87:
	;
	if v391 == int32(0) {
		goto L80
	} else {
		goto L88
	}
L88:
	;
	base.MemoryFill(m, v401+int32(108), int32(0), v391)
	goto L80
L89:
	;
	v548 = v15 + int32(112)
	if v548 != 0 {
		goto L95
	} else {
		goto L96
	}
L90:
	;
	goto L89
L91:
	;
	if v423 == int32(0) {
		v546 = v425
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v430 = F_Sha256Final(m, v421)
	mBase = m.M
	if v430 != 0 {
		v546 = v430
		goto L90
	} else {
		goto L93
	}
L93:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 16, 4)))
	v432 = int32(16)
	v435 = int32(-16711936)
	v437 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 16, 4))) = int32(base.Ui32((v431^base.I32_rotr(v431, v432))&v435)>>(uint(v437)%32)) ^ base.I32_rotr(v431, v437)
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 20, 4))) = int32(base.Ui32((v443^base.I32_rotr(v443, v432))&v435)>>(uint(v437)%32)) ^ base.I32_rotr(v443, v437)
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 24, 4))) = int32(base.Ui32((v455^base.I32_rotr(v455, v432))&v435)>>(uint(v437)%32)) ^ base.I32_rotr(v455, v437)
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 28, 4))) = int32(base.Ui32((v467^base.I32_rotr(v467, v432))&v435)>>(uint(v437)%32)) ^ base.I32_rotr(v467, v437)
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4))) = int32(base.Ui32((v479^base.I32_rotr(v479, v432))&v435)>>(uint(v437)%32)) ^ base.I32_rotr(v479, v437)
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 4))) = int32(base.Ui32((v491^base.I32_rotr(v491, v432))&v435)>>(uint(v437)%32)) ^ base.I32_rotr(v491, v437)
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 8, 4))) = int32(base.Ui32((v503^base.I32_rotr(v503, v432))&v435)>>(uint(v437)%32)) ^ base.I32_rotr(v503, v437)
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 12, 4))) = int32(base.Ui32((v515^base.I32_rotr(v515, v432))&v435)>>(uint(v437)%32)) ^ base.I32_rotr(v515, v437)
	v531 = int32(0)
	v535, v535__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
	v538, v538__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
	base.Simd_p_fx59(m, v421, v423, v535, v535__h, v538, v538__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 104, 4))) = v531
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 96, 8))) = int64(0)
	v546 = v531
	goto L90
L94:
	;
	if v546 != 0 {
		v1122 = int32(1)
		goto L66
	} else {
		goto L107
	}
L95:
	;
	v551 = base.AtomicFence(m)
	v553 = v548 & int32(3)
	if v553 == int32(0) {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	goto L97
L97:
	;
	goto L94
L98:
	;
	v577 = base.AtomicFence(m)
	goto L97
L99:
	;
	base.MemoryFill(m, v548, int32(0), int32(112))
	goto L98
L100:
	;
	goto L101
L101:
	;
	v560 = int32(4) - v553
	if v560 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	base.MemoryFill(m, v548, int32(0), v560)
	goto L104
L103:
	;
	goto L104
L104:
	;
	v563 = v548 + v560
	v564 = int32(0)
	base.MemoryFill(m, v563, v564, int32(108))
	if v553 == v564 {
		goto L98
	} else {
		goto L105
	}
L105:
	;
	if v553 == int32(0) {
		goto L98
	} else {
		goto L106
	}
L106:
	;
	base.MemoryFill(m, v563+int32(108), int32(0), v553)
	goto L98
L107:
	;
	v582 = int32(0)
	v587 = v582
	v589 = v582
	goto L108
L108:
	;
	v596 = l0 + v587
	v598 = v596 + int32(62)
	v599 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 0, 1))))
	v603 = v15 + int32(48) + v587
	v606 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603+int32(31))), 0, 1))))
	v607 = v589 + v599 + v606
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 0, 1))) = uint8(v607)
	v610 = v596 + int32(61)
	v613 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603+int32(30))), 0, 1))))
	v614 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 1))))
	v617 = int32(8)
	v620 = v613 + (v614 + int32(base.Ui32(v607&int32(65280))>>(uint(v617)%32)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 1))) = uint8(v620)
	v623 = int32(base.Ui32(v620) >> (uint(v617) % 32))
	v625 = v587 - int32(2)
	if v625 != int32(-32) {
		v587 = v625
		v589 = v623
		goto L108
	} else {
		goto L110
	}
L109:
	;
	v628 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 30, 1))))
	v629 = v623 + v628
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 30, 1))) = uint8(v629)
	v631 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 29, 1))))
	v632 = int32(8)
	v634 = v631 + int32(base.Ui32(v629)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 29, 1))) = uint8(v634)
	v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	v639 = v636 + int32(base.Ui32(v634)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v639)
	v641 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 1))))
	v644 = v641 + int32(base.Ui32(v639)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 1))) = uint8(v644)
	v646 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 1))))
	v649 = v646 + int32(base.Ui32(v644)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 1))) = uint8(v649)
	v651 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))))
	v654 = v651 + int32(base.Ui32(v649)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))) = uint8(v654)
	v656 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	v659 = v656 + int32(base.Ui32(v654)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v659)
	v661 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
	v664 = v661 + int32(base.Ui32(v659)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))) = uint8(v664)
	v666 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 1))))
	v669 = v666 + int32(base.Ui32(v664)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 1))) = uint8(v669)
	v671 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
	v674 = v671 + int32(base.Ui32(v669)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))) = uint8(v674)
	v676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	v679 = v676 + int32(base.Ui32(v674)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v679)
	v681 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))))
	v684 = v681 + int32(base.Ui32(v679)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))) = uint8(v684)
	v686 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))))
	v689 = v686 + int32(base.Ui32(v684)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))) = uint8(v689)
	v691 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
	v694 = v691 + int32(base.Ui32(v689)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))) = uint8(v694)
	v696 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	v699 = v696 + int32(base.Ui32(v694)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v699)
	v701 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 15, 1))))
	v704 = v701 + int32(base.Ui32(v699)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 15, 1))) = uint8(v704)
	v706 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	v709 = v706 + int32(base.Ui32(v704)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v709)
	v711 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
	v714 = v711 + int32(base.Ui32(v709)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(v714)
	v716 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v719 = v716 + int32(base.Ui32(v714)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v719)
	v721 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v724 = v721 + int32(base.Ui32(v719)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v724)
	v726 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
	v729 = v726 + int32(base.Ui32(v724)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v729)
	v731 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))))
	v734 = v731 + int32(base.Ui32(v729)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))) = uint8(v734)
	v736 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	v739 = v736 + int32(base.Ui32(v734)>>(uint(v632)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v739)
	v741 = int32(0)
	v745 = v741
	v746 = v741
	goto L111
L110:
	;
	goto L109
L111:
	;
	v755 = l0 + v746
	v757 = v755 + int32(62)
	v760 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755+int32(117))), 0, 1))))
	v761 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 0, 1))))
	v763 = v760 + (v745 + v761)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v757)), 0, 1))) = uint8(v763)
	if base.B2i32(base.Ui32(v746+int32(55)) < base.Ui32(int32(2))) == int32(0) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v788 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 62, 1))))
	v792 = v788 + base.I32_wrap_i64(v20&int64(255))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 62, 1))) = uint8(v792)
	v794 = int64(65280)
	v796 = int64(40)
	v797 = v20 & v794 << (uint(v796) % 64)
	v801 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 61, 1))))
	v802 = int32(8)
	v805 = base.I32_wrap_i64(int64(base.Ui64(v797)>>(uint(int64(48))%64))) + (v801 + int32(base.Ui32(v792)>>(uint(v802)%32)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 61, 1))) = uint8(v805)
	v807 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 1))))
	v811 = int64(56)
	v814 = int64(16711680)
	v816 = int64(24)
	v818 = int64(4278190080)
	v820 = int64(8)
	v847 = v807 + int32(base.Ui32(v805)>>(uint(v802)%32)) + base.I32_wrap_i64(int64(base.Ui64(v20<<(uint(v811)%64)|v797|(v20&v814<<(uint(v816)%64)|v20&v818<<(uint(v820)%64))|(int64(base.Ui64(v20)>>(uint(v820)%64))&v818|int64(base.Ui64(v20)>>(uint(v816)%64))&v814|(int64(base.Ui64(v20)>>(uint(v796)%64))&v794|int64(base.Ui64(v20)>>(uint(v811)%64)))))>>(uint(v796)%64)))&int32(15)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 1))) = uint8(v847)
	v849 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 59, 1))))
	v852 = v849 + int32(base.Ui32(v847)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 59, 1))) = uint8(v852)
	v854 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 58, 1))))
	v857 = v854 + int32(base.Ui32(v852)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 58, 1))) = uint8(v857)
	v859 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 57, 1))))
	v862 = v859 + int32(base.Ui32(v857)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 57, 1))) = uint8(v862)
	v864 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	v867 = v864 + int32(base.Ui32(v862)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v867)
	v869 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 55, 1))))
	v872 = v869 + int32(base.Ui32(v867)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 55, 1))) = uint8(v872)
	v874 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 54, 1))))
	v877 = v874 + int32(base.Ui32(v872)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 54, 1))) = uint8(v877)
	v879 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 53, 1))))
	v882 = v879 + int32(base.Ui32(v877)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 53, 1))) = uint8(v882)
	v884 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))))
	v887 = v884 + int32(base.Ui32(v882)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 1))) = uint8(v887)
	v889 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 51, 1))))
	v892 = v889 + int32(base.Ui32(v887)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 51, 1))) = uint8(v892)
	v894 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 50, 1))))
	v897 = v894 + int32(base.Ui32(v892)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 50, 1))) = uint8(v897)
	v899 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))))
	v902 = v899 + int32(base.Ui32(v897)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))) = uint8(v902)
	v904 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
	v907 = v904 + int32(base.Ui32(v902)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v907)
	v909 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))))
	v912 = v909 + int32(base.Ui32(v907)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 47, 1))) = uint8(v912)
	v914 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 46, 1))))
	v917 = v914 + int32(base.Ui32(v912)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 46, 1))) = uint8(v917)
	v919 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))))
	v922 = v919 + int32(base.Ui32(v917)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))) = uint8(v922)
	v924 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))))
	v927 = v924 + int32(base.Ui32(v922)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))) = uint8(v927)
	v929 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))))
	v932 = v929 + int32(base.Ui32(v927)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 43, 1))) = uint8(v932)
	v934 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
	v937 = v934 + int32(base.Ui32(v932)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))) = uint8(v937)
	v939 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 41, 1))))
	v942 = v939 + int32(base.Ui32(v937)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 41, 1))) = uint8(v942)
	v944 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	v947 = v944 + int32(base.Ui32(v942)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))) = uint8(v947)
	v949 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))))
	v952 = v949 + int32(base.Ui32(v947)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))) = uint8(v952)
	v954 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 38, 1))))
	v957 = v954 + int32(base.Ui32(v952)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 38, 1))) = uint8(v957)
	v959 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))))
	v962 = v959 + int32(base.Ui32(v957)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))) = uint8(v962)
	v964 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
	v967 = v964 + int32(base.Ui32(v962)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))) = uint8(v967)
	v969 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 35, 1))))
	v972 = v969 + int32(base.Ui32(v967)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 35, 1))) = uint8(v972)
	v974 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 1))))
	v977 = v974 + int32(base.Ui32(v972)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 34, 1))) = uint8(v977)
	v979 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 33, 1))))
	v982 = v979 + int32(base.Ui32(v977)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 33, 1))) = uint8(v982)
	v984 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))))
	v987 = v984 + int32(base.Ui32(v982)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 1))) = uint8(v987)
	v989 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 31, 1))))
	v992 = v989 + int32(base.Ui32(v987)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 31, 1))) = uint8(v992)
	v994 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 30, 1))))
	v997 = v994 + int32(base.Ui32(v992)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 30, 1))) = uint8(v997)
	v999 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 29, 1))))
	v1002 = v999 + int32(base.Ui32(v997)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 29, 1))) = uint8(v1002)
	v1004 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
	v1007 = v1004 + int32(base.Ui32(v1002)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))) = uint8(v1007)
	v1009 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 1))))
	v1012 = v1009 + int32(base.Ui32(v1007)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 1))) = uint8(v1012)
	v1014 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 1))))
	v1017 = v1014 + int32(base.Ui32(v1012)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 26, 1))) = uint8(v1017)
	v1019 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))))
	v1022 = v1019 + int32(base.Ui32(v1017)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))) = uint8(v1022)
	v1024 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	v1027 = v1024 + int32(base.Ui32(v1022)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v1027)
	v1029 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))))
	v1032 = v1029 + int32(base.Ui32(v1027)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 1))) = uint8(v1032)
	v1034 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 1))))
	v1037 = v1034 + int32(base.Ui32(v1032)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 1))) = uint8(v1037)
	v1039 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))))
	v1042 = v1039 + int32(base.Ui32(v1037)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 21, 1))) = uint8(v1042)
	v1044 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))))
	v1047 = v1044 + int32(base.Ui32(v1042)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 1))) = uint8(v1047)
	v1049 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))))
	v1052 = v1049 + int32(base.Ui32(v1047)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 19, 1))) = uint8(v1052)
	v1054 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))))
	v1057 = v1054 + int32(base.Ui32(v1052)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 1))) = uint8(v1057)
	v1059 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))))
	v1062 = v1059 + int32(base.Ui32(v1057)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 17, 1))) = uint8(v1062)
	v1064 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
	v1067 = v1064 + int32(base.Ui32(v1062)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v1067)
	v1069 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 15, 1))))
	v1072 = v1069 + int32(base.Ui32(v1067)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 15, 1))) = uint8(v1072)
	v1074 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	v1077 = v1074 + int32(base.Ui32(v1072)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))) = uint8(v1077)
	v1079 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
	v1082 = v1079 + int32(base.Ui32(v1077)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))) = uint8(v1082)
	v1084 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
	v1087 = v1084 + int32(base.Ui32(v1082)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))) = uint8(v1087)
	v1089 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	v1092 = v1089 + int32(base.Ui32(v1087)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v1092)
	v1094 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
	v1097 = v1094 + int32(base.Ui32(v1092)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v1097)
	v1099 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))))
	v1102 = v1099 + int32(base.Ui32(v1097)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))) = uint8(v1102)
	v1104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	v1107 = v1104 + int32(base.Ui32(v1102)>>(uint(v802)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v1107)
	v1122 = int32(0)
	goto L66
L113:
	;
	v772 = v755 + int32(61)
	v775 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755+int32(116))), 0, 1))))
	v776 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 0, 1))))
	v779 = int32(8)
	v782 = v775 + (v776 + int32(base.Ui32(v763&int32(65280))>>(uint(v779)%32)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 0, 1))) = uint8(v782)
	v745 = int32(base.Ui32(v782) >> (uint(v779) % 32))
	v746 = v746 - int32(2)
	goto L111
L114:
	;
	goto L115
L115:
	;
	goto L112
}
func F_hash_free_sp_head(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	F__ZN7sp_head7destroyEPS_(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
