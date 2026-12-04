package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_maria_delete_table(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	v2 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(368))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(0)
	v19 = F_maria_open(m, l0, int32(67108864), int32(8224))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		if v19 == int32(0) {
			v25 = m.G1
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(368))), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
			if v29 == int32(44) {
				v89 = v2
				v90 = v2
			} else {
				v32 = m.G1
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(368))), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				if v36 == int32(140) {
					v89 = v2
					v90 = v2
				} else {
					v39 = m.G1
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(368))), 0, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
					if v43 == int32(199) {
						v89 = v2
						v90 = v2
					} else {
						v46 = m.G1
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(368))), 0, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
						v89 = v50
						v90 = v2
					}
				}
			}
			v96 = F_maria_delete_table_files(m, l0, int32(0), v90|int32(16))
			mBase = m.M
			v97 = m.ExcPending
			if v97 != 0 {
				return int32(0)
			} else {
				if v96 != 0 {
					v98 = v96
				} else {
					v98 = v89
				}
				v102 = v98
				m.G0 = v9 + int32(32)
				return v102
			}
		} else {
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1543, 1))))
			if v52 != 0 {
				v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1529, 1))))
				v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 19001370, 0, 1))))
				if v55|v57 != 0 {
					v59 = int32(0)
				} else {
					v59 = int32(32768)
				}
				v60 = v59
			} else {
				v60 = v2
			}
			F__ma_reset_state(m, v19)
			mBase = m.M
			v62 = m.ExcPending
			if v62 != 0 {
				return int32(0)
			} else {
				v63 = F_maria_close(m, v19)
				mBase = m.M
				v64 = m.ExcPending
				if v64 != 0 {
					return int32(0)
				} else {
					if v60 == int32(0) {
						v67 = int32(0)
						v89 = v67
						v90 = v67
						v96 = F_maria_delete_table_files(m, l0, int32(0), v90|int32(16))
						mBase = m.M
						v97 = m.ExcPending
						if v97 != 0 {
							return int32(0)
						} else {
							if v96 != 0 {
								v98 = v96
							} else {
								v98 = v89
							}
							v102 = v98
							m.G0 = v9 + int32(32)
							return v102
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l0
						v70 = int32(1)
						v71 = F_strlen(m, l0)
						mBase = m.M
						v73 = v71 + v70
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v73
						v75 = int32(0)
						v84 = F_translog_write_record(m, v9+int32(24), int32(32), int32(27396200), v75, v73, int32(3), v9, v75, v75)
						mBase = m.M
						v85 = m.ExcPending
						if v85 != 0 {
							return int32(0)
						} else {
							if v84 != 0 {
								v102 = v70
								m.G0 = v9 + int32(32)
								return v102
							} else {
								v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8)))
								v87 = F_translog_flush(m, v86)
								mBase = m.M
								v88 = m.ExcPending
								if v88 != 0 {
									return int32(0)
								} else {
									if v87 != 0 {
										v102 = v70
										m.G0 = v9 + int32(32)
										return v102
									} else {
										v89 = v75
										v90 = v60
										v96 = F_maria_delete_table_files(m, l0, int32(0), v90|int32(16))
										mBase = m.M
										v97 = m.ExcPending
										if v97 != 0 {
											return int32(0)
										} else {
											if v96 != 0 {
												v98 = v96
											} else {
												v98 = v89
											}
											v102 = v98
											m.G0 = v9 + int32(32)
											return v102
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
func F_maria_ft_nlq_read_next(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v8 = v6 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v10 <= v8 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v6
		return int32(137)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1032, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1032, 4))) = v16 & int32(1025)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v20<<(uint(int32(4))%32)+int32(16))), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 8))) = v26
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 652, 4)))
		v29 = m.T0[v28].(func(*base.Module, int32, int32, int64) int32)(m, v15, l1, v26)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			if v29 == int32(0) {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1032, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1032, 4))) = v35 | int32(2)
				return int32(0)
			} else {
				v41 = m.G1
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(368))), 0, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
				return v45
			}
		}
	}
}
func F_maria_panic(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int64
	_ = v181
	var v183 int32
	_ = v183
	var v185 int64
	_ = v185
	var v187 int64
	_ = v187
	var v190 int32
	_ = v190
	var v192 int64
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v508 int32
	_ = v508
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v552 int32
	_ = v552
	var v556 int32
	_ = v556
	var v568 int32
	_ = v568
	var v571 int32
	_ = v571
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
	var v583 int32
	_ = v583
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v598 int32
	_ = v598
	var v602 int32
	_ = v602
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v658 int32
	_ = v658
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v688 int32
	_ = v688
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v702 int32
	_ = v702
	var v706 int32
	_ = v706
	var v718 int32
	_ = v718
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v735 int32
	_ = v735
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
	var v746 int32
	_ = v746
	var v750 int32
	_ = v750
	var v754 int32
	_ = v754
	var v758 int32
	_ = v758
	var v761 int32
	_ = v761
	var v765 int32
	_ = v765
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v779 int32
	_ = v779
	var v783 int32
	_ = v783
	var v793 int32
	_ = v793
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v808 int32
	_ = v808
	var v813 int32
	_ = v813
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v823 int32
	_ = v823
	var v827 int32
	_ = v827
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v838 int32
	_ = v838
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v852 int32
	_ = v852
	var v856 int32
	_ = v856
	var v864 int32
	_ = v864
	var v866 int32
	_ = v866
	var v868 int32
	_ = v868
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v907 int64
	_ = v907
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v924 int32
	_ = v924
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v931 int32
	_ = v931
	var v942 int32
	_ = v942
	var v949 int32
	_ = v949
	var v956 int32
	_ = v956
	var v963 int32
	_ = v963
	var v970 int32
	_ = v970
	var v977 int32
	_ = v977
	var v981 int32
	_ = v981
	var v984 int32
	_ = v984
	var v987 int32
	_ = v987
	var v991 int32
	_ = v991
	var v995 int32
	_ = v995
	var v999 int32
	_ = v999
	var v1002 int32
	_ = v1002
	var v1006 int32
	_ = v1006
	var v1010 int32
	_ = v1010
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1020 int32
	_ = v1020
	var v1024 int32
	_ = v1024
	var v1031 int32
	_ = v1031
	var v1034 int32
	_ = v1034
	var v1037 int32
	_ = v1037
	var v1041 int32
	_ = v1041
	var v1045 int32
	_ = v1045
	var v1049 int32
	_ = v1049
	var v1052 int32
	_ = v1052
	var v1056 int32
	_ = v1056
	var v1060 int32
	_ = v1060
	var v1062 int32
	_ = v1062
	var v1064 int32
	_ = v1064
	var v1070 int32
	_ = v1070
	var v1074 int32
	_ = v1074
	var v1083 int32
	_ = v1083
	var v1086 int32
	_ = v1086
	var v1088 int32
	_ = v1088
	var v1092 int32
	_ = v1092
	var v1093 int32
	_ = v1093
	var v1095 int32
	_ = v1095
	var v1099 int32
	_ = v1099
	var v1108 int32
	_ = v1108
	var v1111 int32
	_ = v1111
	var v1113 int32
	_ = v1113
	var v1115 int32
	_ = v1115
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1124 int32
	_ = v1124
	var v1128 int32
	_ = v1128
	var v1132 int32
	_ = v1132
	var v1134 int32
	_ = v1134
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1148 int32
	_ = v1148
	var v1164 int32
	_ = v1164
	var v1168 int32
	_ = v1168
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1173 int64
	_ = v1173
	var v1182 int32
	_ = v1182
	var v1190 int32
	_ = v1190
	var v1196 int32
	_ = v1196
	var v1215 int32
	_ = v1215
	var v1220 int32
	_ = v1220
	var v1222 int32
	_ = v1222
	var v1225 int32
	_ = v1225
	var v1228 int32
	_ = v1228
	var v1233 int32
	_ = v1233
	v2 = int32(0)
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395706, 0, 1))))
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = F___pthread_mutex_lock(m, int32(27396064))
	mBase = m.M
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395700, 0, 4)))
	if v13 == int32(0) {
		v139 = v2
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v1233 = v2
	goto L3
L3:
	;
	return v1233
L4:
	;
	v1225 = m.G1
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1225+int32(368))), 0, 4)))
	goto L383
L5:
	;
	v1215 = v13
	goto L380
L6:
	;
	v144 = F___pthread_mutex_unlock(m, int32(27396064))
	mBase = m.M
	if l0 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L7:
	;
	switch l0 {
	case 0:
		goto L10
	case 1:
		goto L9
	case 2:
		goto L8
	default:
		goto L5
	}
L8:
	;
	v117 = v13
	v118 = v2
	goto L48
L9:
	;
	v41 = v13
	v42 = v2
	goto L20
L10:
	;
	v18 = v13
	v19 = l0
	goto L11
L11:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v26 = F___pthread_mutex_unlock(m, int32(27396064))
	mBase = m.M
	v27 = F_maria_close(m, v24)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v139 = v36
	goto L6
L13:
	;
	return int32(0)
L14:
	;
	if v27 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v31 = m.G1
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(368))), 0, 4)))
	goto L18
L16:
	;
	v36 = v19
	goto L17
L17:
	;
	v38 = F___pthread_mutex_lock(m, int32(27396064))
	mBase = m.M
	if v23 != 0 {
		v18 = v23
		v19 = v36
		goto L11
	} else {
		goto L19
	}
L18:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v36 = v35
	goto L17
L19:
	;
	goto L12
L20:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
	v49 = int32(1)
	v51 = F__ma_flush_table_files(m, v47, int32(3), v49, v49)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L13
	} else {
		goto L22
	}
L21:
	;
	v139 = v114
	goto L6
L22:
	;
	if v51 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v53 = m.G1
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(368))), 0, 4)))
	goto L26
L24:
	;
	v58 = v42
	goto L25
L25:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1024, 1))))
	if v59&int32(16) == int32(0) {
		v76 = v58
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v58 = v57
	goto L25
L27:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1024, 1))))
	if v77&int32(2) != 0 {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	v67 = F_my_b_flush_io_cache(m, v47+int32(808), int32(1))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L13
	} else {
		goto L29
	}
L29:
	;
	if v67 == int32(0) {
		v76 = v58
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v71 = m.G1
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(368))), 0, 4)))
	goto L31
L31:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	v76 = v75
	goto L27
L32:
	;
	v81 = v47 + int32(808)
	v83 = F_my_b_flush_io_cache(m, v81, int32(1))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L13
	} else {
		goto L35
	}
L33:
	;
	v97 = v76
	goto L34
L34:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1084, 4)))
	if v99 == int32(2) {
		v114 = v97
		goto L41
	} else {
		goto L42
	}
L35:
	;
	if v83 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v85 = m.G1
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+int32(368))), 0, 4)))
	goto L39
L37:
	;
	v90 = v76
	goto L38
L38:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1084, 4)))
	v92 = int32(1)
	v95 = F_reinit_io_cache(m, v81, v92, int64(0), v92)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L13
	} else {
		goto L40
	}
L39:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	v90 = v89
	goto L38
L40:
	;
	v97 = v90
	goto L34
L41:
	;
	if v46 != 0 {
		v41 = v46
		v42 = v114
		goto L20
	} else {
		goto L47
	}
L42:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1111, 1))))
	if v102 != 0 {
		v114 = v97
		goto L41
	} else {
		goto L43
	}
L43:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 1111, 1))) = uint8(v99)
	v105 = F_maria_lock_database(m, v47, int32(2))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L13
	} else {
		goto L44
	}
L44:
	;
	if v105 == int32(0) {
		v114 = v97
		goto L41
	} else {
		goto L45
	}
L45:
	;
	v109 = m.G1
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(368))), 0, 4)))
	goto L46
L46:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v114 = v113
	goto L41
L47:
	;
	goto L21
L48:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 4, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	v124 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1111, 1))))
	if v124 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v139 = v135
	goto L6
L50:
	;
	v125 = F_maria_lock_database(m, v123, v124)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L13
	} else {
		goto L53
	}
L51:
	;
	v135 = v118
	goto L52
L52:
	;
	if v122 != 0 {
		v117 = v122
		v118 = v135
		goto L48
	} else {
		goto L58
	}
L53:
	;
	if v125 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v127 = m.G1
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(368))), 0, 4)))
	goto L57
L55:
	;
	v132 = v118
	goto L56
L56:
	;
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 1111, 1))) = uint8(v133)
	v135 = v132
	goto L52
L57:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	v132 = v131
	goto L56
L58:
	;
	goto L49
L59:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395706, 0, 1))))
	if v149 != 0 {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	goto L61
L61:
	;
	if v139 != 0 {
		goto L4
	} else {
		goto L379
	}
L62:
	;
	v151 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395706, 0, 1))) = uint8(v151)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 19001369, 0, 1))) = uint8(v151)
	F_ft_free_stopwords(m)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L13
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	goto L61
L65:
	;
	F_ma_checkpoint_end(m)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L13
	} else {
		goto L66
	}
L66:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v161 != int32(1) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19000612, 0, 4)))
	if v174 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L68:
	;
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395713, 0, 1))))
	if v165 != 0 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18545225, 0, 1))))
	if v167 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	F_translog_sync(m)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L13
	} else {
		goto L74
	}
L71:
	;
	F_ma_service_thread_control_end(m, int32(18545220))
	mBase = m.M
	goto L73
L72:
	;
	goto L73
L73:
	;
	goto L70
L74:
	;
	goto L67
L75:
	;
	F_trnman_destroy(m)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L13
	} else {
		goto L83
	}
L76:
	;
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001360, 0, 8)))
	if base.Ui64(v185) <= base.Ui64(v187) {
		goto L75
	} else {
		goto L80
	}
L77:
	;
	v185 = int64(0)
	goto L76
L78:
	;
	goto L79
L79:
	;
	v178 = int32(19001208)
	v179 = F___pthread_mutex_lock(m, v178)
	mBase = m.M
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001080, 0, 8)))
	v183 = F___pthread_mutex_unlock(m, v178)
	mBase = m.M
	v185 = v181
	goto L76
L80:
	;
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395713, 0, 1))))
	if v190 != 0 {
		goto L75
	} else {
		goto L81
	}
L81:
	;
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001344, 0, 8)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001352, 0, 4)))
	v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 19001368, 0, 1))))
	v197 = F_ma_control_file_write_and_force(m, v192, v194, v185, v196)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L13
	} else {
		goto L82
	}
L82:
	;
	goto L75
L83:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	v203 = int32(1)
	if base.Ui32(v202-v203) <= base.Ui32(v203) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v207 = int32(27395174)
	v208 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v212 = v208*int32(1048800) + int32(20053408)
	v213 = F___pthread_mutex_lock(m, v212)
	mBase = m.M
	v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v215 != v208 {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	goto L86
L86:
	;
	v1108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545276, 0, 4)))
	F_end_pagecache(m, v1108, int32(1))
	mBase = m.M
	v1111 = m.ExcPending
	if v1111 != 0 {
		goto L13
	} else {
		goto L358
	}
L87:
	;
	v217 = v212
	goto L90
L88:
	;
	v236 = v208
	goto L89
L89:
	;
	v242 = int32(19001504)
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v246 != int32(2) {
		goto L93
	} else {
		goto L94
	}
L90:
	;
	v224 = F___pthread_mutex_unlock(m, v217)
	mBase = m.M
	v225 = int32(27395174)
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v230 = v226*int32(1048800) + int32(20053408)
	v231 = F___pthread_mutex_lock(m, v230)
	mBase = m.M
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v226 != v233 {
		v217 = v230
		goto L90
	} else {
		goto L92
	}
L91:
	;
	v236 = v226
	goto L89
L92:
	;
	goto L91
L93:
	;
	v249 = int32(3)
	goto L95
L94:
	;
	v249 = int32(0)
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4))) = v249
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 1048632, 4)))
	if v253 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	F_translog_finish_page(m, int32(27395136), int32(27395144))
	mBase = m.M
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v259 = v258
	goto L98
L97:
	;
	v259 = v252
	goto L98
L98:
	;
	v262 = F___pthread_mutex_unlock(m, v259+int32(1048704))
	mBase = m.M
	v268 = (v236 + int32(1)) & int32(7) * int32(1048800)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 20053336, 4)))
	if v271 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v273 = v268 + int32(20053408)
	v274 = F___pthread_mutex_lock(m, v273)
	mBase = m.M
	v275 = F_translog_buffer_flush(m, v268+int32(19004704))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L13
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268+int32(20053408))), 0, 4)))
	goto L104
L102:
	;
	v277 = F___pthread_mutex_unlock(m, v273)
	mBase = m.M
	goto L101
L103:
	;
	v288 = v268 + int32(20053340)
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
	if v291 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L104:
	;
	goto L106
L106:
	;
	goto L103
L107:
	;
	v343 = (v236 + int32(2)) & int32(7) * int32(1048800)
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 20053336, 4)))
	if v346 != 0 {
		goto L121
	} else {
		goto L122
	}
L108:
	;
	goto L107
L109:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 12, 4)))
	if v294 == int32(0) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v298 = v268 + int32(20053352)
	goto L111
L111:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4)))
	v306 = base.AtomicRmwCmpxchg32(m, v298, int32(0), v302, v302|int32(-2147483648))
	if v302 != v306 {
		goto L111
	} else {
		goto L113
	}
L112:
	;
	v309 = v268 + int32(20053348)
	goto L114
L113:
	;
	goto L112
L114:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4)))
	v317 = base.AtomicRmwCmpxchg32(m, v309, int32(0), v313, v313+int32(1))
	if v313 != v317 {
		goto L114
	} else {
		goto L116
	}
L115:
	;
	v319 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v309, v319)
	mBase = m.M
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4)))
	if v321&v319 == int32(0) {
		goto L108
	} else {
		goto L117
	}
L116:
	;
	goto L115
L117:
	;
	v327 = v321
	goto L118
L118:
	;
	F___wait(m, v298, int32(0), v327)
	mBase = m.M
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298)), 0, 4)))
	if v331&int32(2147483647) != 0 {
		v327 = v331
		goto L118
	} else {
		goto L120
	}
L119:
	;
	goto L108
L120:
	;
	goto L119
L121:
	;
	v348 = v343 + int32(20053408)
	v349 = F___pthread_mutex_lock(m, v348)
	mBase = m.M
	v350 = F_translog_buffer_flush(m, v343+int32(19004704))
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L13
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+int32(20053408))), 0, 4)))
	goto L126
L124:
	;
	v352 = F___pthread_mutex_unlock(m, v348)
	mBase = m.M
	goto L123
L125:
	;
	v363 = v343 + int32(20053340)
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4)))
	if v366 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L126:
	;
	goto L128
L128:
	;
	goto L125
L129:
	;
	v418 = (v236 + int32(3)) & int32(7) * int32(1048800)
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 20053336, 4)))
	if v421 != 0 {
		goto L143
	} else {
		goto L144
	}
L130:
	;
	goto L129
L131:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 12, 4)))
	if v369 == int32(0) {
		goto L130
	} else {
		goto L132
	}
L132:
	;
	v373 = v343 + int32(20053352)
	goto L133
L133:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	v381 = base.AtomicRmwCmpxchg32(m, v373, int32(0), v377, v377|int32(-2147483648))
	if v377 != v381 {
		goto L133
	} else {
		goto L135
	}
L134:
	;
	v384 = v343 + int32(20053348)
	goto L136
L135:
	;
	goto L134
L136:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	v392 = base.AtomicRmwCmpxchg32(m, v384, int32(0), v388, v388+int32(1))
	if v388 != v392 {
		goto L136
	} else {
		goto L138
	}
L137:
	;
	v394 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v384, v394)
	mBase = m.M
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	if v396&v394 == int32(0) {
		goto L130
	} else {
		goto L139
	}
L138:
	;
	goto L137
L139:
	;
	v402 = v396
	goto L140
L140:
	;
	F___wait(m, v373, int32(0), v402)
	mBase = m.M
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	if v406&int32(2147483647) != 0 {
		v402 = v406
		goto L140
	} else {
		goto L142
	}
L141:
	;
	goto L130
L142:
	;
	goto L141
L143:
	;
	v423 = v418 + int32(20053408)
	v424 = F___pthread_mutex_lock(m, v423)
	mBase = m.M
	v425 = F_translog_buffer_flush(m, v418+int32(19004704))
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L13
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418+int32(20053408))), 0, 4)))
	goto L148
L146:
	;
	v427 = F___pthread_mutex_unlock(m, v423)
	mBase = m.M
	goto L145
L147:
	;
	v438 = v418 + int32(20053340)
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4)))
	if v441 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L148:
	;
	goto L150
L150:
	;
	goto L147
L151:
	;
	v493 = (v236&int32(7) ^ int32(4)) * int32(1048800)
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 20053336, 4)))
	if v496 != 0 {
		goto L165
	} else {
		goto L166
	}
L152:
	;
	goto L151
L153:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 12, 4)))
	if v444 == int32(0) {
		goto L152
	} else {
		goto L154
	}
L154:
	;
	v448 = v418 + int32(20053352)
	goto L155
L155:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4)))
	v456 = base.AtomicRmwCmpxchg32(m, v448, int32(0), v452, v452|int32(-2147483648))
	if v452 != v456 {
		goto L155
	} else {
		goto L157
	}
L156:
	;
	v459 = v418 + int32(20053348)
	goto L158
L157:
	;
	goto L156
L158:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	v467 = base.AtomicRmwCmpxchg32(m, v459, int32(0), v463, v463+int32(1))
	if v463 != v467 {
		goto L158
	} else {
		goto L160
	}
L159:
	;
	v469 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v459, v469)
	mBase = m.M
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4)))
	if v471&v469 == int32(0) {
		goto L152
	} else {
		goto L161
	}
L160:
	;
	goto L159
L161:
	;
	v477 = v471
	goto L162
L162:
	;
	F___wait(m, v448, int32(0), v477)
	mBase = m.M
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4)))
	if v481&int32(2147483647) != 0 {
		v477 = v481
		goto L162
	} else {
		goto L164
	}
L163:
	;
	goto L152
L164:
	;
	goto L163
L165:
	;
	v498 = v493 + int32(20053408)
	v499 = F___pthread_mutex_lock(m, v498)
	mBase = m.M
	v500 = F_translog_buffer_flush(m, v493+int32(19004704))
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L13
	} else {
		goto L168
	}
L166:
	;
	goto L167
L167:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493+int32(20053408))), 0, 4)))
	goto L170
L168:
	;
	v502 = F___pthread_mutex_unlock(m, v498)
	mBase = m.M
	goto L167
L169:
	;
	v513 = v493 + int32(20053340)
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 4)))
	if v516 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L170:
	;
	goto L172
L172:
	;
	goto L169
L173:
	;
	v568 = (v236 + int32(5)) & int32(7) * int32(1048800)
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 20053336, 4)))
	if v571 != 0 {
		goto L187
	} else {
		goto L188
	}
L174:
	;
	goto L173
L175:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 12, 4)))
	if v519 == int32(0) {
		goto L174
	} else {
		goto L176
	}
L176:
	;
	v523 = v493 + int32(20053352)
	goto L177
L177:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 4)))
	v531 = base.AtomicRmwCmpxchg32(m, v523, int32(0), v527, v527|int32(-2147483648))
	if v527 != v531 {
		goto L177
	} else {
		goto L179
	}
L178:
	;
	v534 = v493 + int32(20053348)
	goto L180
L179:
	;
	goto L178
L180:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 4)))
	v542 = base.AtomicRmwCmpxchg32(m, v534, int32(0), v538, v538+int32(1))
	if v538 != v542 {
		goto L180
	} else {
		goto L182
	}
L181:
	;
	v544 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v534, v544)
	mBase = m.M
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 4)))
	if v546&v544 == int32(0) {
		goto L174
	} else {
		goto L183
	}
L182:
	;
	goto L181
L183:
	;
	v552 = v546
	goto L184
L184:
	;
	F___wait(m, v523, int32(0), v552)
	mBase = m.M
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 4)))
	if v556&int32(2147483647) != 0 {
		v552 = v556
		goto L184
	} else {
		goto L186
	}
L185:
	;
	goto L174
L186:
	;
	goto L185
L187:
	;
	v573 = v568 + int32(20053408)
	v574 = F___pthread_mutex_lock(m, v573)
	mBase = m.M
	v575 = F_translog_buffer_flush(m, v568+int32(19004704))
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L13
	} else {
		goto L190
	}
L188:
	;
	goto L189
L189:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568+int32(20053408))), 0, 4)))
	goto L192
L190:
	;
	v577 = F___pthread_mutex_unlock(m, v573)
	mBase = m.M
	goto L189
L191:
	;
	v588 = v568 + int32(20053340)
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 4)))
	if v591 == int32(0) {
		goto L196
	} else {
		goto L197
	}
L192:
	;
	goto L194
L194:
	;
	goto L191
L195:
	;
	v643 = (v236 + int32(6)) & int32(7) * int32(1048800)
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 20053336, 4)))
	if v646 != 0 {
		goto L209
	} else {
		goto L210
	}
L196:
	;
	goto L195
L197:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 12, 4)))
	if v594 == int32(0) {
		goto L196
	} else {
		goto L198
	}
L198:
	;
	v598 = v568 + int32(20053352)
	goto L199
L199:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 0, 4)))
	v606 = base.AtomicRmwCmpxchg32(m, v598, int32(0), v602, v602|int32(-2147483648))
	if v602 != v606 {
		goto L199
	} else {
		goto L201
	}
L200:
	;
	v609 = v568 + int32(20053348)
	goto L202
L201:
	;
	goto L200
L202:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 0, 4)))
	v617 = base.AtomicRmwCmpxchg32(m, v609, int32(0), v613, v613+int32(1))
	if v613 != v617 {
		goto L202
	} else {
		goto L204
	}
L203:
	;
	v619 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v609, v619)
	mBase = m.M
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 0, 4)))
	if v621&v619 == int32(0) {
		goto L196
	} else {
		goto L205
	}
L204:
	;
	goto L203
L205:
	;
	v627 = v621
	goto L206
L206:
	;
	F___wait(m, v598, int32(0), v627)
	mBase = m.M
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 0, 4)))
	if v631&int32(2147483647) != 0 {
		v627 = v631
		goto L206
	} else {
		goto L208
	}
L207:
	;
	goto L196
L208:
	;
	goto L207
L209:
	;
	v648 = v643 + int32(20053408)
	v649 = F___pthread_mutex_lock(m, v648)
	mBase = m.M
	v650 = F_translog_buffer_flush(m, v643+int32(19004704))
	mBase = m.M
	v651 = m.ExcPending
	if v651 != 0 {
		goto L13
	} else {
		goto L212
	}
L210:
	;
	goto L211
L211:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643+int32(20053408))), 0, 4)))
	goto L214
L212:
	;
	v652 = F___pthread_mutex_unlock(m, v648)
	mBase = m.M
	goto L211
L213:
	;
	v663 = v643 + int32(20053340)
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 4)))
	if v666 == int32(0) {
		goto L218
	} else {
		goto L219
	}
L214:
	;
	goto L216
L216:
	;
	goto L213
L217:
	;
	v718 = (v236 - int32(1)) & int32(7) * int32(1048800)
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718+int32(20053336))), 0, 4)))
	if v723 != 0 {
		goto L231
	} else {
		goto L232
	}
L218:
	;
	goto L217
L219:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 12, 4)))
	if v669 == int32(0) {
		goto L218
	} else {
		goto L220
	}
L220:
	;
	v673 = v643 + int32(20053352)
	goto L221
L221:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 4)))
	v681 = base.AtomicRmwCmpxchg32(m, v673, int32(0), v677, v677|int32(-2147483648))
	if v677 != v681 {
		goto L221
	} else {
		goto L223
	}
L222:
	;
	v684 = v643 + int32(20053348)
	goto L224
L223:
	;
	goto L222
L224:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 0, 4)))
	v692 = base.AtomicRmwCmpxchg32(m, v684, int32(0), v688, v688+int32(1))
	if v688 != v692 {
		goto L224
	} else {
		goto L226
	}
L225:
	;
	v694 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v684, v694)
	mBase = m.M
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 4)))
	if v696&v694 == int32(0) {
		goto L218
	} else {
		goto L227
	}
L226:
	;
	goto L225
L227:
	;
	v702 = v696
	goto L228
L228:
	;
	F___wait(m, v673, int32(0), v702)
	mBase = m.M
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v673)), 0, 4)))
	if v706&int32(2147483647) != 0 {
		v702 = v706
		goto L228
	} else {
		goto L230
	}
L229:
	;
	goto L218
L230:
	;
	goto L229
L231:
	;
	v725 = v718 + int32(20053408)
	v726 = F___pthread_mutex_lock(m, v725)
	mBase = m.M
	v727 = F_translog_buffer_flush(m, v718+int32(19004704))
	mBase = m.M
	v728 = m.ExcPending
	if v728 != 0 {
		goto L13
	} else {
		goto L234
	}
L232:
	;
	goto L233
L233:
	;
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718+int32(20053408))), 0, 4)))
	goto L236
L234:
	;
	v729 = F___pthread_mutex_unlock(m, v725)
	mBase = m.M
	goto L233
L235:
	;
	v740 = v718 + int32(20053340)
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 0, 4)))
	if v743 == int32(0) {
		goto L240
	} else {
		goto L241
	}
L236:
	;
	goto L238
L238:
	;
	goto L235
L239:
	;
	v793 = v236 & int32(7) * int32(1048800)
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 20053336, 4)))
	if v796 != 0 {
		goto L253
	} else {
		goto L254
	}
L240:
	;
	goto L239
L241:
	;
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 12, 4)))
	if v746 == int32(0) {
		goto L240
	} else {
		goto L242
	}
L242:
	;
	v750 = v718 + int32(20053352)
	goto L243
L243:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 0, 4)))
	v758 = base.AtomicRmwCmpxchg32(m, v750, int32(0), v754, v754|int32(-2147483648))
	if v754 != v758 {
		goto L243
	} else {
		goto L245
	}
L244:
	;
	v761 = v718 + int32(20053348)
	goto L246
L245:
	;
	goto L244
L246:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 4)))
	v769 = base.AtomicRmwCmpxchg32(m, v761, int32(0), v765, v765+int32(1))
	if v765 != v769 {
		goto L246
	} else {
		goto L248
	}
L247:
	;
	v771 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v761, v771)
	mBase = m.M
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 0, 4)))
	if v773&v771 == int32(0) {
		goto L240
	} else {
		goto L249
	}
L248:
	;
	goto L247
L249:
	;
	v779 = v773
	goto L250
L250:
	;
	F___wait(m, v750, int32(0), v779)
	mBase = m.M
	v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 0, 4)))
	if v783&int32(2147483647) != 0 {
		v779 = v783
		goto L250
	} else {
		goto L252
	}
L251:
	;
	goto L240
L252:
	;
	goto L251
L253:
	;
	v798 = v793 + int32(20053408)
	v799 = F___pthread_mutex_lock(m, v798)
	mBase = m.M
	v800 = F_translog_buffer_flush(m, v793+int32(19004704))
	mBase = m.M
	v801 = m.ExcPending
	if v801 != 0 {
		goto L13
	} else {
		goto L256
	}
L254:
	;
	goto L255
L255:
	;
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793+int32(20053408))), 0, 4)))
	goto L258
L256:
	;
	v802 = F___pthread_mutex_unlock(m, v798)
	mBase = m.M
	goto L255
L257:
	;
	v813 = v793 + int32(20053340)
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 0, 4)))
	if v816 == int32(0) {
		goto L262
	} else {
		goto L263
	}
L258:
	;
	goto L260
L260:
	;
	goto L257
L261:
	;
	v864 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4))) = v864
	v866 = int32(19004628)
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 4, 4)))
	if v868 == v864 {
		goto L276
	} else {
		goto L277
	}
L262:
	;
	goto L261
L263:
	;
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v813)), 12, 4)))
	if v819 == int32(0) {
		goto L262
	} else {
		goto L264
	}
L264:
	;
	v823 = v793 + int32(20053352)
	goto L265
L265:
	;
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v823)), 0, 4)))
	v831 = base.AtomicRmwCmpxchg32(m, v823, int32(0), v827, v827|int32(-2147483648))
	if v827 != v831 {
		goto L265
	} else {
		goto L267
	}
L266:
	;
	v834 = v793 + int32(20053348)
	goto L268
L267:
	;
	goto L266
L268:
	;
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 0, 4)))
	v842 = base.AtomicRmwCmpxchg32(m, v834, int32(0), v838, v838+int32(1))
	if v838 != v842 {
		goto L268
	} else {
		goto L270
	}
L269:
	;
	v844 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v834, v844)
	mBase = m.M
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v823)), 0, 4)))
	if v846&v844 == int32(0) {
		goto L262
	} else {
		goto L271
	}
L270:
	;
	goto L269
L271:
	;
	v852 = v846
	goto L272
L272:
	;
	F___wait(m, v823, int32(0), v852)
	mBase = m.M
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v823)), 0, 4)))
	if v856&int32(2147483647) != 0 {
		v852 = v856
		goto L272
	} else {
		goto L274
	}
L273:
	;
	goto L262
L274:
	;
	goto L273
L275:
	;
	if v880 != 0 {
		goto L279
	} else {
		goto L280
	}
L276:
	;
	v880 = int32(0)
	goto L275
L277:
	;
	goto L278
L278:
	;
	v873 = v868 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 4, 4))) = v873
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 0, 4)))
	v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 16, 4)))
	v880 = v875 + v876*v873
	goto L275
L279:
	;
	v882 = v880
	goto L282
L280:
	;
	goto L281
L281:
	;
	v942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395232, 0, 4)))
	goto L297
L282:
	;
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v882)), 0, 4)))
	v894 = int32(0)
	v896 = F_flush_pagecache_blocks_with_filter(m, v889, v890+int32(4), int32(1), v894, v894)
	mBase = m.M
	v897 = m.ExcPending
	if v897 != 0 {
		goto L13
	} else {
		goto L284
	}
L283:
	;
	goto L281
L284:
	;
	v898 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 45, 1))))
	if v898 == int32(0) {
		goto L285
	} else {
		goto L286
	}
L285:
	;
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 12, 4)))
	v903 = F_my_sync(m, v901, int32(16))
	mBase = m.M
	v904 = m.ExcPending
	if v904 != 0 {
		goto L13
	} else {
		goto L288
	}
L286:
	;
	goto L287
L287:
	;
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v890)), 12, 4)))
	v913 = F_my_close(m, v911, int32(16))
	mBase = m.M
	v914 = m.ExcPending
	if v914 != 0 {
		goto L13
	} else {
		goto L289
	}
L288:
	;
	v905 = int32(19001512)
	v907 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8))) = v907 + int64(1)
	goto L287
L289:
	;
	F_my_free(m, v890)
	mBase = m.M
	v916 = m.ExcPending
	if v916 != 0 {
		goto L13
	} else {
		goto L290
	}
L290:
	;
	v917 = int32(19004628)
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 4, 4)))
	if v919 == int32(0) {
		goto L292
	} else {
		goto L293
	}
L291:
	;
	if v931 != 0 {
		v882 = v931
		goto L282
	} else {
		goto L295
	}
L292:
	;
	v931 = int32(0)
	goto L291
L293:
	;
	goto L294
L294:
	;
	v924 = v919 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 4, 4))) = v924
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 0, 4)))
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 16, 4)))
	v931 = v926 + v927*v924
	goto L291
L295:
	;
	goto L283
L296:
	;
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395392, 0, 4)))
	goto L301
L297:
	;
	goto L299
L299:
	;
	goto L296
L300:
	;
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395420, 0, 4)))
	goto L305
L301:
	;
	goto L303
L303:
	;
	goto L300
L304:
	;
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395484, 0, 4)))
	goto L309
L305:
	;
	goto L307
L307:
	;
	goto L304
L308:
	;
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395260, 0, 4)))
	goto L313
L309:
	;
	goto L311
L311:
	;
	goto L308
L312:
	;
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395108, 0, 4)))
	goto L317
L313:
	;
	goto L315
L315:
	;
	goto L312
L316:
	;
	v981 = int32(27395288)
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395288, 0, 4)))
	if v984 == int32(0) {
		goto L321
	} else {
		goto L322
	}
L317:
	;
	goto L319
L319:
	;
	goto L316
L320:
	;
	v1031 = int32(27395340)
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395340, 0, 4)))
	if v1034 == int32(0) {
		goto L335
	} else {
		goto L336
	}
L321:
	;
	goto L320
L322:
	;
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395288, 12, 4)))
	if v987 == int32(0) {
		goto L321
	} else {
		goto L323
	}
L323:
	;
	v991 = int32(27395300)
	goto L324
L324:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395300, 0, 4)))
	v999 = base.AtomicRmwCmpxchg32(m, v991, int32(0), v995, v995|int32(-2147483648))
	if v995 != v999 {
		goto L324
	} else {
		goto L326
	}
L325:
	;
	v1002 = int32(27395296)
	goto L327
L326:
	;
	goto L325
L327:
	;
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395296, 0, 4)))
	v1010 = base.AtomicRmwCmpxchg32(m, v1002, int32(0), v1006, v1006+int32(1))
	if v1006 != v1010 {
		goto L327
	} else {
		goto L329
	}
L328:
	;
	v1012 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v1002, v1012)
	mBase = m.M
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395300, 0, 4)))
	if v1014&v1012 == int32(0) {
		goto L321
	} else {
		goto L330
	}
L329:
	;
	goto L328
L330:
	;
	v1020 = v1014
	goto L331
L331:
	;
	F___wait(m, v991, int32(0), v1020)
	mBase = m.M
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395300, 0, 4)))
	if v1024&int32(2147483647) != 0 {
		v1020 = v1024
		goto L331
	} else {
		goto L333
	}
L332:
	;
	goto L321
L333:
	;
	goto L332
L334:
	;
	F_delete_dynamic(m, int32(19004628))
	mBase = m.M
	v1083 = m.ExcPending
	if v1083 != 0 {
		goto L13
	} else {
		goto L348
	}
L335:
	;
	goto L334
L336:
	;
	v1037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395340, 12, 4)))
	if v1037 == int32(0) {
		goto L335
	} else {
		goto L337
	}
L337:
	;
	v1041 = int32(27395352)
	goto L338
L338:
	;
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395352, 0, 4)))
	v1049 = base.AtomicRmwCmpxchg32(m, v1041, int32(0), v1045, v1045|int32(-2147483648))
	if v1045 != v1049 {
		goto L338
	} else {
		goto L340
	}
L339:
	;
	v1052 = int32(27395348)
	goto L341
L340:
	;
	goto L339
L341:
	;
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395348, 0, 4)))
	v1060 = base.AtomicRmwCmpxchg32(m, v1052, int32(0), v1056, v1056+int32(1))
	if v1056 != v1060 {
		goto L341
	} else {
		goto L343
	}
L342:
	;
	v1062 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v1052, v1062)
	mBase = m.M
	v1064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395352, 0, 4)))
	if v1064&v1062 == int32(0) {
		goto L335
	} else {
		goto L344
	}
L343:
	;
	goto L342
L344:
	;
	v1070 = v1064
	goto L345
L345:
	;
	F___wait(m, v1041, int32(0), v1070)
	mBase = m.M
	v1074 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395352, 0, 4)))
	if v1074&int32(2147483647) != 0 {
		v1070 = v1074
		goto L345
	} else {
		goto L347
	}
L346:
	;
	goto L335
L347:
	;
	goto L346
L348:
	;
	F_delete_dynamic(m, int32(27395448))
	mBase = m.M
	v1086 = m.ExcPending
	if v1086 != 0 {
		goto L13
	} else {
		goto L349
	}
L349:
	;
	v1088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004700, 0, 4)))
	if int32(0) <= v1088 {
		goto L350
	} else {
		goto L351
	}
L350:
	;
	v1092 = F_my_close(m, v1088, int32(16))
	mBase = m.M
	v1093 = m.ExcPending
	if v1093 != 0 {
		goto L13
	} else {
		goto L353
	}
L351:
	;
	goto L352
L352:
	;
	v1095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395592, 0, 4)))
	if v1095 != 0 {
		goto L354
	} else {
		goto L355
	}
L353:
	;
	goto L352
L354:
	;
	F_my_free(m, v1095+int32(4))
	mBase = m.M
	v1099 = m.ExcPending
	if v1099 != 0 {
		goto L13
	} else {
		goto L357
	}
L355:
	;
	goto L356
L356:
	;
	goto L86
L357:
	;
	goto L356
L358:
	;
	v1113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27396116, 0, 1))))
	if v1113 != 0 {
		goto L359
	} else {
		goto L360
	}
L359:
	;
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396112, 0, 4)))
	if v1115 != 0 {
		goto L362
	} else {
		goto L363
	}
L360:
	;
	goto L361
L361:
	;
	v1164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545152, 0, 4)))
	if int32(0) <= v1164 {
		goto L370
	} else {
		goto L371
	}
L362:
	;
	v1120 = int32(0)
	v1121 = v2
	goto L365
L363:
	;
	goto L364
L364:
	;
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396096, 0, 4)))
	F_my_free(m, v1144)
	mBase = m.M
	v1146 = m.ExcPending
	if v1146 != 0 {
		goto L13
	} else {
		goto L369
	}
L365:
	;
	v1124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396096, 0, 4)))
	F_end_pagecache(m, v1124+v1120, int32(1))
	mBase = m.M
	v1128 = m.ExcPending
	if v1128 != 0 {
		goto L13
	} else {
		goto L367
	}
L366:
	;
	goto L364
L367:
	;
	v1132 = v1121 + int32(1)
	v1134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396112, 0, 4)))
	if base.Ui32(v1132) < base.Ui32(v1134) {
		v1120 = v1120 + int32(312)
		v1121 = v1132
		goto L365
	} else {
		goto L368
	}
L368:
	;
	goto L366
L369:
	;
	v1148 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27396116, 0, 1))) = uint8(v1148)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396096, 0, 4))) = v1148
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396112, 0, 4))) = v1148
	goto L361
L370:
	;
	v1168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545152, 0, 4)))
	v1170 = F_my_close(m, v1168, int32(16))
	mBase = m.M
	v1171 = m.ExcPending
	if v1171 != 0 {
		goto L13
	} else {
		goto L373
	}
L371:
	;
	goto L372
L372:
	;
	v1190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396064, 0, 4)))
	goto L375
L373:
	;
	v1173 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001344, 0, 8))) = v1173
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545152, 0, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001360, 0, 8))) = v1173
	v1182 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001352, 0, 4))) = v1182
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 19001368, 0, 1))) = uint8(v1182)
	goto L372
L374:
	;
	F_my_hash_free(m, int32(27396128))
	mBase = m.M
	v1196 = m.ExcPending
	if v1196 != 0 {
		goto L13
	} else {
		goto L378
	}
L375:
	;
	goto L377
L377:
	;
	goto L374
L378:
	;
	goto L64
L379:
	;
	return int32(0)
L380:
	;
	v1220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1215)), 4, 4)))
	if v1220 != 0 {
		v1215 = v1220
		goto L380
	} else {
		goto L382
	}
L381:
	;
	v1222 = F___pthread_mutex_unlock(m, int32(27396064))
	mBase = m.M
	return int32(0)
L382:
	;
	goto L381
L383:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1228)), 0, 4))) = v139
	v1233 = v139
	goto L3
}
func F_maria_rnext(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int64
	_ = v27
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int64
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int64
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int64
	_ = v210
	var v213 int32
	_ = v213
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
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
	var v238 int32
	_ = v238
	var v242 int64
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int64
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v291 int32
	_ = v291
	var v314 int32
	_ = v314
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int64
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int64
	_ = v455
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int64
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = F__ma_check_index(m, l0, l2)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v15 < int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v21 = m.G1
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(368))), 0, 4)))
	goto L6
L4:
	;
	goto L5
L5:
	;
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	if v27 != int64(-1) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	return v25
L7:
	;
	v39 = int32(0)
	v40 = int32(8)
	goto L9
L8:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 1))))
	v37 = int32(base.Ui32(v33&int32(32)) >> (uint(int32(5)) % 32))
	if v37 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
	goto L13
L10:
	;
	v38 = int32(0)
	goto L12
L11:
	;
	v38 = int32(8)
	goto L12
L12:
	;
	v39 = v37
	v40 = v38
	goto L9
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1120, 4)))
	v47 = v44 + v15*int32(116)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1539, 1))))
	if v48 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v50 = v47 + int32(4)
	v53 = F___pthread_rwlock_tryrdlock(m, v50)
	mBase = m.M
	if v53 != int32(10) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	goto L17
L17:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	goto L43
L18:
	;
	goto L17
L19:
	;
	goto L18
L20:
	;
	v58 = int32(-100)
	goto L21
L21:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v60 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v73 = F___pthread_rwlock_tryrdlock(m, v50)
	mBase = m.M
	if v73 != int32(10) {
		goto L19
	} else {
		goto L29
	}
L23:
	;
	goto L22
L24:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	if v63 != 0 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v64 = base.AtomicFence(m)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v65 == int32(0) {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	if v68 != 0 {
		goto L23
	} else {
		goto L27
	}
L27:
	;
	v69 = base.AtomicFence(m)
	v71 = v58 + int32(2)
	if v71 != 0 {
		v58 = v71
		goto L21
	} else {
		goto L28
	}
L28:
	;
	goto L23
L29:
	;
	goto L30
L30:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v80 = int32(2147483647)
	if v79&v80 != v80 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L19
L32:
	;
	v115 = F___pthread_rwlock_tryrdlock(m, v50)
	mBase = m.M
	if v115 == int32(10) {
		goto L30
	} else {
		goto L42
	}
L33:
	;
	goto L34
L34:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	v91 = base.AtomicRmwCmpxchg32(m, v50, int32(4), v87, v87+int32(1))
	if v87 != v91 {
		goto L34
	} else {
		goto L36
	}
L35:
	;
	v93 = int32(-1)
	v95 = base.AtomicRmwCmpxchg32(m, v50, int32(0), v79, v93)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
	v98 = F___timedwait(m, v50, v93)
	mBase = m.M
	goto L37
L36:
	;
	goto L35
L37:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	v106 = base.AtomicRmwCmpxchg32(m, v50, int32(4), v102, v102-int32(1))
	if v102 != v106 {
		goto L37
	} else {
		goto L39
	}
L38:
	;
	if v98 == int32(0) {
		goto L32
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	if v98 != int32(27) {
		goto L19
	} else {
		goto L41
	}
L41:
	;
	goto L32
L42:
	;
	goto L31
L43:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 44, 1))))
	if v39 != 0 {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1539, 1))))
	if v385 != 0 {
		goto L106
	} else {
		goto L107
	}
L45:
	;
	v373 = v369
	v384 = int32(16)
	goto L44
L46:
	;
	v314 = int32(1)
	goto L87
L47:
	;
	if v126&int32(255) == int32(2) {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	goto L49
L49:
	;
	if v126&int32(255) == int32(2) {
		goto L63
	} else {
		goto L64
	}
L50:
	;
	if v170 == int32(0) {
		goto L46
	} else {
		goto L61
	}
L51:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 260, 4)))
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v15<<(uint(int32(3))%32))), 0, 8)))
	if v138 == int64(-1) {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	goto L53
L53:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 260, 4)))
	v165 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161+v15<<(uint(int32(3))%32))), 0, 8)))
	v166 = F__ma_search_first(m, l0, v47, v165)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L1
	} else {
		goto L60
	}
L54:
	;
	v170 = v160
	goto L50
L55:
	;
	v141 = m.G1
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141+int32(368))), 0, 4)))
	goto L58
L56:
	;
	goto L57
L57:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 1120, 4)))
	v149 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1117, 1))) = uint8(v149)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1180, 4))) = int32(-1)
	v157 = F_maria_rtree_get_req(m, l0, v148+v15*int32(116), v138, int32(0))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L1
	} else {
		goto L59
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4))) = int32(137)
	v160 = int32(-1)
	goto L54
L59:
	;
	v160 = v157
	goto L54
L60:
	;
	v170 = v166
	goto L50
L61:
	;
	v373 = int32(1)
	v384 = int32(48)
	goto L44
L62:
	;
	if v291 == int32(0) {
		goto L46
	} else {
		goto L85
	}
L63:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
	v181 = m.G0
	v183 = v181 - int32(32)
	m.G0 = v183
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 1120, 4)))
	v189 = v186 + v15*int32(116)
	v190 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1117, 1))))
	if v190 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	goto L65
L65:
	;
	v269 = l0 + int32(352)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v271 = v270 | v40
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 260, 4)))
	v276 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+v15<<(uint(int32(3))%32))), 0, 8)))
	if base.B2i32(v121&int32(142) != int32(2)) == int32(0) {
		goto L80
	} else {
		goto L81
	}
L66:
	;
	m.G0 = v183 + int32(32)
	v291 = v259
	goto L62
L67:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 600, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	v196 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 50, 2))))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 884, 4)))
	v198 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 28, 4))) = v198
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 24, 4))) = v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 20, 4))) = v196 - v197
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 16, 4))) = v189
	v205 = v196 + v195
	v206 = v193 + v205
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 12, 4))) = v206
	v209 = v183 + int32(12)
	v210 = F__ma_row_pos_from_key(m, v209)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v210
	v213 = l0 + int32(352)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 12, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 8, 4)))
	v219 = v217 + v218
	if v219 != 0 {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	goto L69
L69:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 260, 4)))
	v242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238+v15<<(uint(int32(3))%32))), 0, 8)))
	if v242 == int64(-1) {
		goto L75
	} else {
		goto L76
	}
L70:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4))) = v205
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4)))
	if base.Ui32(v206+v196) < base.Ui32(v233) {
		v259 = v198
		goto L66
	} else {
		goto L74
	}
L71:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
	base.MemoryCopy(m, v220, v221, v219)
	goto L73
L72:
	;
	goto L73
L73:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 4))) = v223
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4))) = v225
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 12, 4))) = v227
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 16, 4))) = v229
	goto L70
L74:
	;
	v236 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1117, 1))) = uint8(v236)
	v259 = v198
	goto L66
L75:
	;
	v245 = m.G1
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+int32(368))), 0, 4)))
	goto L78
L76:
	;
	goto L77
L77:
	;
	v256 = F_maria_rtree_get_req(m, l0, v189+v15*int32(116), v242, int32(0))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L1
	} else {
		goto L79
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4))) = int32(137)
	v259 = int32(-1)
	goto L66
L79:
	;
	v259 = v256
	goto L66
L80:
	;
	v279 = F__ma_search_next(m, l0, v269, v271, v276)
	mBase = m.M
	v280 = m.ExcPending
	if v280 != 0 {
		goto L1
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v281 = F__ma_search(m, l0, v269, v271, v276)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L1
	} else {
		goto L84
	}
L83:
	;
	v291 = v279
	goto L62
L84:
	;
	v291 = v281
	goto L62
L85:
	;
	v369 = int32(1)
	goto L45
L86:
	;
	v369 = v352 | base.B2i32(v350 != int32(1))
	goto L45
L87:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1312, 4)))
	v322 = m.T0[v321].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L1
	} else {
		goto L89
	}
L88:
	;
	v350 = v334
	v352 = int32(1)
	goto L86
L89:
	;
	if v322 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1121, 1))))
	if v324 == int32(0) {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	v334 = v314
	goto L92
L92:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 624, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 628, 4)))
	if base.Ui32(v337) <= base.Ui32(v336) {
		goto L99
	} else {
		goto L100
	}
L93:
	;
	v350 = int32(1)
	v352 = int32(0)
	goto L86
L94:
	;
	goto L95
L95:
	;
	v329 = int32(0)
	v331 = F_ma_check_index_cond_real(m, l0, v15, l1)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L1
	} else {
		goto L96
	}
L96:
	;
	if v331 != 0 {
		v350 = v331
		v352 = v329
		goto L86
	} else {
		goto L97
	}
L97:
	;
	v334 = v329
	goto L92
L98:
	;
	goto L88
L99:
	;
	v339 = F_ma_yield_and_check_if_killed(m, l0, v15)
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L1
	} else {
		goto L102
	}
L100:
	;
	goto L101
L101:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 260, 4)))
	v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+v15<<(uint(int32(3))%32))), 0, 8)))
	v345 = F__ma_search_next(m, l0, l0+int32(352), int32(8), v344)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L1
	} else {
		goto L104
	}
L102:
	;
	if v339 != 0 {
		goto L98
	} else {
		goto L103
	}
L103:
	;
	goto L101
L104:
	;
	if v345 == int32(0) {
		v314 = v334
		goto L87
	} else {
		goto L105
	}
L105:
	;
	goto L98
L106:
	;
	v387 = v47 + int32(4)
	goto L110
L107:
	;
	goto L108
L108:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v420&int32(1025) | v384
	if v373 != 0 {
		goto L123
	} else {
		goto L124
	}
L109:
	;
	goto L108
L110:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 4, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4)))
	v399 = int32(1)
	v403 = v398 & int32(2147483647)
	if v403 != v399 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	if v410 != 0 {
		goto L119
	} else {
		goto L120
	}
L112:
	;
	v406 = v398 - v399
	goto L114
L113:
	;
	v406 = int32(0)
	goto L114
L114:
	;
	if v403 != int32(2147483647) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v410 = v406
	goto L117
L116:
	;
	v410 = int32(0)
	goto L117
L117:
	;
	v412 = base.AtomicRmwCmpxchg32(m, v387, int32(0), v398, v410)
	if v412 != v398 {
		goto L110
	} else {
		goto L118
	}
L118:
	;
	goto L111
L119:
	;
	goto L109
L120:
	;
	v414 = int32(0)
	if base.B2i32(v397 == v414)&base.B2i32(v414 <= v398) != 0 {
		goto L119
	} else {
		goto L121
	}
L121:
	;
	F___wasilibc_futex_wake_wasix(m, v387, v403)
	mBase = m.M
	goto L119
L122:
	;
	v475 = m.G1
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475+int32(368))), 0, 4)))
	goto L145
L123:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 1460, 4)))
	if v426 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	goto L125
L125:
	;
	if l1 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L126:
	;
	v430 = F__ma_writeinfo(m, l0, int32(0))
	mBase = m.M
	v431 = m.ExcPending
	if v431 != 0 {
		goto L1
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	v432 = m.G1
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432+int32(368))), 0, 4)))
	goto L130
L129:
	;
	goto L128
L130:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4)))
	if v436 != int32(120) {
		goto L122
	} else {
		goto L131
	}
L131:
	;
	v439 = m.G1
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439+int32(368))), 0, 4)))
	goto L132
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4))) = int32(137)
	goto L122
L133:
	;
	return v473
L134:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447)), 1460, 4)))
	if v448 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L135:
	;
	goto L136
L136:
	;
	v464 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4)))
	v466 = m.T0[v465].(func(*base.Module, int32, int32, int64) int32)(m, l0, l1, v464)
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L1
	} else {
		goto L143
	}
L137:
	;
	v452 = F__ma_writeinfo(m, l0, int32(0))
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L1
	} else {
		goto L140
	}
L138:
	;
	goto L139
L139:
	;
	v455 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	if v455 != int64(-1) {
		v473 = int32(0)
		goto L133
	} else {
		goto L141
	}
L140:
	;
	goto L139
L141:
	;
	v458 = m.G1
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458+int32(368))), 0, 4)))
	goto L142
L142:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4)))
	return v462
L143:
	;
	if v466 != 0 {
		goto L122
	} else {
		goto L144
	}
L144:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v468 | int32(2)
	v473 = int32(0)
	goto L133
L145:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 4)))
	return v479
}
func F_maria_rtree_find_first(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v13 int64
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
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
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 260, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 45, 1))))
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v9<<(uint(int32(3))%32))), 0, 8)))
	if v13 == int64(-1) {
		v16 = m.G1
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(368))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(137)
		return int32(-1)
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		v26 = v24 + v25
		if v26 != 0 {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 612, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			base.MemoryCopy(m, v27, v28, v26)
		} else {
		}
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1180, 4))) = int32(-1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4))) = v30
		v34 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1117, 1))) = uint8(v34)
		v37 = F_maria_rtree_find_req(m, l0, v8, v13, int32(0))
		mBase = m.M
		v40 = m.ExcPending
		if v40 != 0 {
			return int32(0)
		} else {
			return v37
		}
	}
}
func F_maria_scan_init(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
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
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1136, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = v5
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
	if v9&int32(16) != 0 {
		v15 = F_my_b_flush_io_cache(m, l0+int32(808), int32(1))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v15 != 0 {
				v26 = m.G1
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(368))), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
				return v30
			} else {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v20 = v19
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1244, 4)))
				v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					if v22 != 0 {
						v26 = m.G1
						v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(368))), 0, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
						return v30
					} else {
						return int32(0)
					}
				}
			}
		}
	} else {
		v20 = v4
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1244, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v22 != 0 {
				v26 = m.G1
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+int32(368))), 0, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
				return v30
			} else {
				return int32(0)
			}
		}
	}
}
