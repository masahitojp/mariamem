package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__mi_fetch_keypage(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 472, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 592, 4)))
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
	v11 = F_key_cache_read(m, v8, v9, l2, l3, v10, v10, l4)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
		if v11 == v15 {
			v17 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v17)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8))) = l2
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1, 1))))
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
			v28 = v22 | v23<<(uint(int32(8))%32)&int32(32512)
			if base.Ui32(int32(4)) <= base.Ui32(v28) {
				v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
				if base.Ui32(v28) <= base.Ui32(v31) {
					v49 = v11
					return v49
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8))) = int64(-1)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 464, 4)))
					F_mi_report_error(m, int32(126), v38)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						v41 = m.G1
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(368))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(126)
						v49 = int32(0)
						return v49
					}
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8))) = int64(-1)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 464, 4)))
				F_mi_report_error(m, int32(126), v38)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					v41 = m.G1
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(126)
					v49 = int32(0)
					return v49
				}
			}
		} else {
			if v11 != 0 {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8))) = l2
				v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1, 1))))
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
				v28 = v22 | v23<<(uint(int32(8))%32)&int32(32512)
				if base.Ui32(int32(4)) <= base.Ui32(v28) {
					v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
					if base.Ui32(v28) <= base.Ui32(v31) {
						v49 = v11
						return v49
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8))) = int64(-1)
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 464, 4)))
						F_mi_report_error(m, int32(126), v38)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return int32(0)
						} else {
							v41 = m.G1
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(368))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(126)
							v49 = int32(0)
							return v49
						}
					}
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8))) = int64(-1)
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 464, 4)))
					F_mi_report_error(m, int32(126), v38)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return int32(0)
					} else {
						v41 = m.G1
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(368))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(126)
						v49 = int32(0)
						return v49
					}
				}
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8))) = int64(-1)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 464, 4)))
				F_mi_report_error(m, int32(126), v38)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					v41 = m.G1
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(126)
					v49 = int32(0)
					return v49
				}
			}
		}
	}
}
func F__mi_insert(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108, v108__h uint64
	_, _ = v108, v108__h
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v310 int32
	_ = v310
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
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
	var v374 int32
	_ = v374
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v401 int64
	_ = v401
	var v408 int64
	_ = v408
	var v416 int64
	_ = v416
	var v422 int64
	_ = v422
	var v430 int64
	_ = v430
	var v440 int64
	_ = v440
	var v451 int64
	_ = v451
	var v467 int32
	_ = v467
	var v473 int32
	_ = v473
	var v481 int64
	_ = v481
	var v485 int64
	_ = v485
	var v488 int64
	_ = v488
	var v492 int64
	_ = v492
	var v496 int64
	_ = v496
	var v500 int64
	_ = v500
	var v503 int64
	_ = v503
	var v507 int64
	_ = v507
	var v511 int64
	_ = v511
	var v514 int64
	_ = v514
	var v518 int64
	_ = v518
	var v521 int64
	_ = v521
	var v524 int64
	_ = v524
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v533 int64
	_ = v533
	var v540 int64
	_ = v540
	var v548 int64
	_ = v548
	var v554 int64
	_ = v554
	var v562 int64
	_ = v562
	var v572 int64
	_ = v572
	var v583 int64
	_ = v583
	var v599 int32
	_ = v599
	var v605 int32
	_ = v605
	var v613 int64
	_ = v613
	var v617 int64
	_ = v617
	var v620 int64
	_ = v620
	var v624 int64
	_ = v624
	var v628 int64
	_ = v628
	var v632 int64
	_ = v632
	var v635 int64
	_ = v635
	var v639 int64
	_ = v639
	var v643 int64
	_ = v643
	var v646 int64
	_ = v646
	var v650 int64
	_ = v650
	var v653 int64
	_ = v653
	var v656 int64
	_ = v656
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v663 int64
	_ = v663
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v689 int32
	_ = v689
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v702 int32
	_ = v702
	var v706 int32
	_ = v706
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v723 int32
	_ = v723
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v743 int32
	_ = v743
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v764 int32
	_ = v764
	var v771 int32
	_ = v771
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v783, v783__h uint64
	_, _ = v783, v783__h
	var v786 int32
	_ = v786
	var v791 int32
	_ = v791
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v798 int32
	_ = v798
	var v804 int32
	_ = v804
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v828 int32
	_ = v828
	var v833 int32
	_ = v833
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v870 int32
	_ = v870
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v889 int32
	_ = v889
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v914 int32
	_ = v914
	var v918 int32
	_ = v918
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v927 int32
	_ = v927
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v934 int32
	_ = v934
	var v937 int32
	_ = v937
	var v940 int32
	_ = v940
	var v942 int32
	_ = v942
	var v946 int32
	_ = v946
	var v949 int32
	_ = v949
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v961 int32
	_ = v961
	var v965 int32
	_ = v965
	var v978 int32
	_ = v978
	var v985 int32
	_ = v985
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v997, v997__h uint64
	_, _ = v997, v997__h
	var v1000 int32
	_ = v1000
	var v1005 int32
	_ = v1005
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1012 int32
	_ = v1012
	var v1018 int32
	_ = v1018
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1024 int32
	_ = v1024
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1042 int32
	_ = v1042
	var v1047 int32
	_ = v1047
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1059 int32
	_ = v1059
	var v1063 int32
	_ = v1063
	var v1065 int32
	_ = v1065
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1075 int32
	_ = v1075
	var v1077 int32
	_ = v1077
	var v1079 int32
	_ = v1079
	var v1084 int32
	_ = v1084
	var v1093 int32
	_ = v1093
	var v1095 int32
	_ = v1095
	var v1097 int32
	_ = v1097
	var v1106 int32
	_ = v1106
	var v1110 int32
	_ = v1110
	var v1114 int64
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1120 int32
	_ = v1120
	var v1121 int64
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1124 int32
	_ = v1124
	var v1125 int64
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1150 int32
	_ = v1150
	v11 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(1264)
	m.G0 = v24
	v26 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v26 < v11 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 300, 4)))
	v33 = v32
	goto L3
L2:
	;
	v33 = v11
	goto L3
L3:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	v40 = v35 | v26&int32(255)<<(uint(int32(8))%32)&int32(32512)
	v41 = l3 + v40
	v42 = base.B2i32(l4 != v41)
	if l4 != v41 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	m.G0 = v24 + int32(1264)
	return v1150
L5:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	m.T0[v232].(func(*base.Module, int32, int32, int32))(m, l1, l4, v24)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L12
	} else {
		goto L52
	}
L6:
	;
	v43 = l4
	goto L8
L7:
	;
	v43 = int32(0)
	goto L8
L8:
	;
	v45 = l3 + v33
	v47 = v45 + int32(2)
	if l4 != v47 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v49 = l5
	goto L11
L10:
	;
	v49 = int32(0)
	goto L11
L11:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v51 = m.T0[v50].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, v33, v43, v49, v49, l2, v24)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(0)
L13:
	;
	if int32(0) < v51 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v57 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 18, 2))))
	if base.Ui32(v57<<(uint(int32(1))%32)+int32(8)) <= base.Ui32(v51) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v205 = int32(0) - v51
	v206 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 18, 2))))
	if base.Ui32(v206<<(uint(int32(1))%32)+int32(8)) <= base.Ui32(v205) {
		goto L46
	} else {
		goto L47
	}
L17:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 464, 4)))
	F_mi_report_error(m, int32(126), v65)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L12
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v75 = v51 + v41
	v76 = v41 - l4
	if v76 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v68 = m.G1
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+int32(368))), 0, 4)))
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = int32(126)
	v1150 = int32(-1)
	goto L4
L22:
	;
	goto L5
L23:
	;
	goto L22
L24:
	;
	if base.Ui32(v76) < base.Ui32(int32(16)) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v129 = v123 & int32(3)
	if v129 != 0 {
		goto L36
	} else {
		goto L37
	}
L26:
	;
	v118 = v75
	v119 = v41
	v123 = v76
	goto L25
L27:
	;
	goto L28
L28:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v75-v41) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v118 = v75
	v119 = v41
	v123 = v76
	goto L25
L30:
	;
	goto L31
L31:
	;
	v89 = int32(16)
	v96 = v76 & int32(-16)
	v102 = v41 - v89
	v103 = v75 - v89
	v106 = v96
	goto L32
L32:
	;
	v107 = int32(0)
	base.Simd_p_fx0(m, v102, v103)
	v111 = int32(16)
	v116 = v106 - v111
	if v116 != 0 {
		v102 = v102 - v111
		v103 = v103 - v111
		v106 = v116
		goto L32
	} else {
		goto L34
	}
L33:
	;
	if v76 == v96 {
		goto L23
	} else {
		goto L35
	}
L34:
	;
	goto L33
L35:
	;
	v118 = v75 - v96
	v119 = v41 - v96
	v123 = v76 & int32(15)
	goto L25
L36:
	;
	v132 = v118
	v133 = v119
	v135 = v129
	goto L39
L37:
	;
	v148 = v118
	v149 = v119
	v153 = v123
	goto L38
L38:
	;
	if base.Ui32(v123-int32(1)) < base.Ui32(int32(3)) {
		goto L23
	} else {
		goto L42
	}
L39:
	;
	v140 = int32(1)
	v141 = v132 - v140
	v143 = v133 - v140
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))) = uint8(v144)
	v147 = v135 - v140
	if v147 != 0 {
		v132 = v141
		v133 = v143
		v135 = v147
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v148 = v141
	v149 = v143
	v153 = v123 & int32(-4)
	goto L38
L41:
	;
	goto L40
L42:
	;
	v158 = int32(4)
	v165 = v148 - v158
	v166 = v149 - v158
	v167 = v153
	goto L43
L43:
	;
	v170 = int32(3)
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v170)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v170)), 0, 1))) = uint8(v174)
	v176 = int32(2)
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v176)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v176)), 0, 1))) = uint8(v180)
	v182 = int32(1)
	v186 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166+v182)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v182)), 0, 1))) = uint8(v186)
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))) = uint8(v188)
	v190 = int32(4)
	v195 = v167 - v190
	if v195 != 0 {
		v165 = v165 - v190
		v166 = v166 - v190
		v167 = v195
		goto L43
	} else {
		goto L45
	}
L44:
	;
	goto L23
L45:
	;
	goto L44
L46:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 464, 4)))
	F_mi_report_error(m, int32(126), v214)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L12
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v225 = v51 - l4 + v41
	if v225 == int32(0) {
		goto L5
	} else {
		goto L51
	}
L49:
	;
	v217 = m.G1
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+int32(368))), 0, 4)))
	goto L50
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))) = int32(126)
	v1150 = int32(-1)
	goto L4
L51:
	;
	base.MemoryCopy(m, l4, l4+v205, v225)
	goto L5
L52:
	;
	v235 = v51 + v40
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))) = uint8(v235)
	v237 = int32(0)
	if v33 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v240 = int32(32768)
	goto L55
L54:
	;
	v240 = v237
	goto L55
L55:
	;
	v243 = int32(base.Ui32(v235+v240) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))) = uint8(v243)
	v245 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
	if base.Ui32(v235) <= base.Ui32(v245) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	if base.Ui32(int32(31)) < base.Ui32(v245-v235) {
		v1150 = v237
		goto L4
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	if v33 != 0 {
		goto L82
	} else {
		goto L83
	}
L59:
	;
	if l4 != v41 {
		v1150 = v237
		goto L4
	} else {
		goto L60
	}
L60:
	;
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
	if v250 != int32(4) {
		v1150 = v237
		goto L4
	} else {
		goto L61
	}
L61:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 300, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 576, 4)))
	if base.Ui32(v255) < base.Ui32(v254) {
		v1150 = v237
		goto L4
	} else {
		goto L62
	}
L62:
	;
	v257 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 560, 1))))
	if v257&int32(5) == int32(0) {
		v1150 = v237
		goto L4
	} else {
		goto L63
	}
L63:
	;
	v262 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v263 != int32(255) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v273 = v263
	v274 = int32(1)
	goto L66
L65:
	;
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	v273 = v267 | v268<<(uint(int32(8))%32)
	v274 = int32(3)
	goto L66
L66:
	;
	if v273 != v262 {
		v1150 = v237
		goto L4
	} else {
		goto L67
	}
L67:
	;
	v276 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 366, 2))))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 108, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 8, 4)))
	v284 = m.T0[v283].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v278, l2+v274, v262, v45+int32(3), v262)
	mBase = m.M
	v285 = m.ExcPending
	if v285 != 0 {
		goto L12
	} else {
		goto L68
	}
L68:
	;
	if v284 != 0 {
		v1150 = v237
		goto L4
	} else {
		goto L69
	}
L69:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997488, 0, 4)))
	v290 = F_my_malloc(m, int32(28), int32(16))
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L12
	} else {
		goto L70
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v290
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997488, 0, 4)))
	v295 = int32(0)
	v299 = F_init_dynamic_array2(m, v294, v290, v276, v295, int32(300), int32(50), v295)
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L12
	} else {
		goto L71
	}
L71:
	;
	if v33 != 0 {
		v1150 = v237
		goto L4
	} else {
		goto L72
	}
L72:
	;
	v310 = v276 + v33 + v262 + l3 + int32(5)
	goto L74
L73:
	;
	v351 = v276 + v262 + int32(4)
	v352 = int32(8)
	v358 = v351<<(uint(v352)%32) | int32(base.Ui32(v351&int32(65280))>>(uint(v352)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v358)
	v1150 = v237
	goto L4
L74:
	;
	if base.Ui32(l3+v235) <= base.Ui32(v310) {
		goto L73
	} else {
		goto L76
	}
L75:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 464, 4)))
	F_mi_report_error(m, int32(128), v339)
	mBase = m.M
	v341 = m.ExcPending
	if v341 != 0 {
		goto L12
	} else {
		goto L79
	}
L76:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v332 = F_insert_dynamic(m, v331, v310)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L12
	} else {
		goto L77
	}
L77:
	;
	if v332 == int32(0) {
		v310 = v310 + (v276 + int32(2))
		goto L74
	} else {
		goto L78
	}
L78:
	;
	goto L75
L79:
	;
	v342 = m.G1
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+int32(368))), 0, 4)))
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4))) = int32(128)
	v1150 = int32(-1)
	goto L4
L81:
	;
	v1144 = F__mi_split_page(m, l0, l1, l2, l3, l5, v361)
	mBase = m.M
	v1145 = m.ExcPending
	if v1145 != 0 {
		goto L12
	} else {
		goto L244
	}
L82:
	;
	v361 = int32(0)
	goto L84
L83:
	;
	v361 = l9
	goto L84
L84:
	;
	if v361 != 0 {
		goto L81
	} else {
		goto L85
	}
L85:
	;
	if l6 == int32(0) {
		goto L81
	} else {
		goto L86
	}
L86:
	;
	v364 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 2))))
	if v364&int32(40) != 0 {
		goto L81
	} else {
		goto L87
	}
L87:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1, 1))))
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 300, 4)))
	v371 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))))
	v372 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v372)
	v374 = v371 + v370
	if l7 == v367+(l6+v368<<(uint(int32(8))%32)&int32(32512)) {
		goto L91
	} else {
		goto L92
	}
L88:
	;
	v666 = F__mi_fetch_keypage(m, l0, l1, v663, v660, int32(0))
	mBase = m.M
	v667 = m.ExcPending
	if v667 != 0 {
		goto L12
	} else {
		goto L114
	}
L89:
	;
	v527 = l7 - v374
	v529 = v527 - v389
	switch v389 - int32(1) {
	case 0:
		goto L106
	case 1:
		goto L107
	case 2:
		goto L108
	case 3:
		goto L109
	case 4:
		goto L110
	case 5:
		goto L111
	case 6:
		goto L112
	default:
		v653 = int64(-1)
		goto L105
	}
L90:
	;
	v397 = l7 + v374 - v394
	switch v394 - int32(1) {
	case 0:
		goto L97
	case 1:
		goto L98
	case 2:
		goto L99
	case 3:
		goto L100
	case 4:
		goto L101
	case 5:
		goto L102
	case 6:
		goto L103
	default:
		v521 = int64(-1)
		goto L96
	}
L91:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 300, 4)))
	if l7 != l6+v389+int32(2) {
		goto L89
	} else {
		goto L94
	}
L92:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 1))))
	if v383&int32(1) == int32(0) {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 300, 4)))
	v394 = v388
	goto L90
L94:
	;
	v394 = v389
	goto L90
L95:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v659 = l3
	v660 = v525
	v661 = l7
	v662 = v525
	v663 = v524
	v664 = int32(0)
	goto L88
L96:
	;
	v524 = v521
	goto L95
L97:
	;
	v518 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))))
	v521 = v518 << (uint(int64(10)) % 64)
	goto L96
L98:
	;
	v511 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))))
	v514 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 1, 1))))
	v524 = v511<<(uint(int64(18))%64) | v514<<(uint(int64(10))%64)
	goto L95
L99:
	;
	v500 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 1, 1))))
	v503 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 2, 1))))
	v507 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))))
	v524 = v500<<(uint(int64(18))%64) | v503<<(uint(int64(10))%64) | v507<<(uint(int64(26))%64)
	goto L95
L100:
	;
	v485 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 2, 1))))
	v488 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 3, 1))))
	v492 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 1, 1))))
	v496 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))))
	v524 = v485<<(uint(int64(18))%64) | v488<<(uint(int64(10))%64) | v492<<(uint(int64(26))%64) | v496<<(uint(int64(34))%64)
	goto L95
L101:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397+int32(1))), 0, 4)))
	v473 = int32(8)
	v481 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))))
	v524 = base.I64_extend_i32_u(int32(base.Ui32((v467^base.I32_rotr(v467, int32(16)))&int32(-16711936))>>(uint(v473)%32))^base.I32_rotr(v467, v473))<<(uint(int64(10))%64) | v481<<(uint(int64(42))%64)
	goto L95
L102:
	;
	v430 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4))))
	v440 = int64(8)
	v451 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397+int32(4))), 0, 2))))
	v524 = (v430<<(uint(int64(40))%64)&int64(280375465082880) | v430<<(uint(int64(24))%64)&int64(1095216660480) | (v430<<(uint(v440)%64)&int64(4278190080) | int64(base.Ui64(v430)>>(uint(v440)%64))&int64(16711680) | (v451<<(uint(v440)%64)&int64(65280) | int64(base.Ui64(v451<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	goto L95
L103:
	;
	v401 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 4))))
	v408 = int64(16)
	v416 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 4, 2))))
	v422 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 6, 1))))
	v524 = (v401<<(uint(int64(48))%64) | (v401<<(uint(int64(32))%64)&int64(280375465082880) | v401<<(uint(v408)%64)&int64(1095216660480)) | (v401&int64(4278190080) | v416<<(uint(v408)%64)&int64(16711680) | (v422 | v416&int64(65280)))) << (uint(int64(10)) % 64)
	goto L95
L104:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v659 = v657
	v660 = v657
	v661 = v527
	v662 = l3
	v663 = v656
	v664 = int32(1)
	goto L88
L105:
	;
	v656 = v653
	goto L104
L106:
	;
	v650 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 1))))
	v653 = v650 << (uint(int64(10)) % 64)
	goto L105
L107:
	;
	v643 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 1))))
	v646 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 1, 1))))
	v656 = v643<<(uint(int64(18))%64) | v646<<(uint(int64(10))%64)
	goto L104
L108:
	;
	v632 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 1, 1))))
	v635 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 2, 1))))
	v639 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 1))))
	v656 = v632<<(uint(int64(18))%64) | v635<<(uint(int64(10))%64) | v639<<(uint(int64(26))%64)
	goto L104
L109:
	;
	v617 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 2, 1))))
	v620 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 3, 1))))
	v624 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 1, 1))))
	v628 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 1))))
	v656 = v617<<(uint(int64(18))%64) | v620<<(uint(int64(10))%64) | v624<<(uint(int64(26))%64) | v628<<(uint(int64(34))%64)
	goto L104
L110:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529+int32(1))), 0, 4)))
	v605 = int32(8)
	v613 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 1))))
	v656 = base.I64_extend_i32_u(int32(base.Ui32((v599^base.I32_rotr(v599, int32(16)))&int32(-16711936))>>(uint(v605)%32))^base.I32_rotr(v599, v605))<<(uint(int64(10))%64) | v613<<(uint(int64(42))%64)
	goto L104
L111:
	;
	v562 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 4))))
	v572 = int64(8)
	v583 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529+int32(4))), 0, 2))))
	v656 = (v562<<(uint(int64(40))%64)&int64(280375465082880) | v562<<(uint(int64(24))%64)&int64(1095216660480) | (v562<<(uint(v572)%64)&int64(4278190080) | int64(base.Ui64(v562)>>(uint(v572)%64))&int64(16711680) | (v583<<(uint(v572)%64)&int64(65280) | int64(base.Ui64(v583<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	goto L104
L112:
	;
	v533 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 4))))
	v540 = int64(16)
	v548 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 4, 2))))
	v554 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 6, 1))))
	v656 = (v533<<(uint(int64(48))%64) | (v533<<(uint(int64(32))%64)&int64(280375465082880) | v533<<(uint(v540)%64)&int64(1095216660480)) | (v533&int64(4278190080) | v548<<(uint(v540)%64)&int64(16711680) | (v554 | v548&int64(65280)))) << (uint(int64(10)) % 64)
	goto L104
L113:
	;
	v1150 = int32(-1)
	goto L4
L114:
	;
	if v666 == int32(0) {
		goto L113
	} else {
		goto L115
	}
L115:
	;
	v670 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 1, 1))))
	v671 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 0, 1))))
	v672 = int32(8)
	v674 = int32(32512)
	v676 = v670 | v671<<(uint(v672)%32)&v674
	v677 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 1, 1))))
	v678 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 1))))
	v683 = v677 | v678<<(uint(v672)%32)&v674
	v684 = v676 + v683
	v685 = int32(0)
	if base.I32_extend8_s(v243) < v685 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v689 = v370
	goto L118
L117:
	;
	v689 = v685
	goto L118
L118:
	;
	v695 = v371 + v689
	v696 = base.I32_div_u_s(v684-v689<<(uint(int32(1))%32)-int32(4), v695)
	v697 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
	if v664 != 0 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v698 = v683
	goto L121
L120:
	;
	v698 = v676
	goto L121
L121:
	;
	if base.Ui32(v698+v695) <= base.Ui32(v697) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v702 = v689 + int32(2)
	v706 = v702 + int32(base.Ui32(v696)>>(uint(int32(1))%32))*v695
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 1, 1))) = uint8(v706)
	if v689 != 0 {
		goto L125
	} else {
		goto L126
	}
L123:
	;
	goto L124
L124:
	;
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 320, 4)))
	v914 = base.I32_div_u_s(v696+int32(1), int32(3))
	v918 = v689 + v914*v695 + int32(2)
	if v696 == int32(5) {
		goto L177
	} else {
		goto L178
	}
L125:
	;
	v710 = int32(32768)
	goto L127
L126:
	;
	v710 = int32(0)
	goto L127
L127:
	;
	v712 = int32(8)
	v713 = int32(base.Ui32(v706+v710) >> (uint(v712) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 1))) = uint8(v713)
	v715 = int32(1)
	v719 = int32(base.Ui32(v696+v715)>>(uint(v715)%32)) * v695
	v720 = v719 + v702
	v723 = int32(base.Ui32(v720+v710) >> (uint(v712) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 0, 1))) = uint8(v723)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 1, 1))) = uint8(v720)
	if base.Ui32(v683) < base.Ui32(v706) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v903 = F__mi_write_keypage(m, l0, l1, v663, v902)
	mBase = m.M
	v904 = m.ExcPending
	if v904 != 0 {
		goto L12
	} else {
		goto L173
	}
L129:
	;
	v727 = v659 + v683
	v728 = int32(0)
	v729 = base.B2i32(v371 == v728)
	if v729 == v728 {
		goto L132
	} else {
		goto L133
	}
L130:
	;
	goto L131
L131:
	;
	v748 = v720 + v662
	v749 = v662 + v676
	v751 = v676 - int32(2)
	if v751 == int32(0) {
		goto L143
	} else {
		goto L144
	}
L132:
	;
	base.MemoryCopy(m, v727, v661, v371)
	goto L134
L133:
	;
	goto L134
L134:
	;
	v734 = v662 + int32(2)
	v736 = v706 - (v371 + v683)
	if v736 != 0 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	base.MemoryCopy(m, v371+v727, v734, v736)
	goto L137
L136:
	;
	goto L137
L137:
	;
	v739 = v734 + v736
	if v729 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	base.MemoryCopy(m, v661, v739, v371)
	goto L140
L139:
	;
	goto L140
L140:
	;
	v743 = v689 + v719
	if v743 == int32(0) {
		goto L128
	} else {
		goto L141
	}
L141:
	;
	base.MemoryCopy(m, v734, v371+v739, v743)
	goto L128
L142:
	;
	v880 = v662 + int32(2)
	v882 = v720 - (v371 + v676)
	v883 = int32(0)
	v884 = base.B2i32(v371 == v883)
	if v884 == v883 {
		goto L166
	} else {
		goto L167
	}
L143:
	;
	goto L142
L144:
	;
	if base.Ui32(v751) < base.Ui32(int32(16)) {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	v804 = v798 & int32(3)
	if v804 != 0 {
		goto L156
	} else {
		goto L157
	}
L146:
	;
	v793 = v748
	v794 = v749
	v798 = v751
	goto L145
L147:
	;
	goto L148
L148:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v748-v749) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v793 = v748
	v794 = v749
	v798 = v751
	goto L145
L150:
	;
	goto L151
L151:
	;
	v764 = int32(16)
	v771 = v751 & int32(-16)
	v777 = v749 - v764
	v778 = v748 - v764
	v781 = v771
	goto L152
L152:
	;
	v782 = int32(0)
	base.Simd_p_fx0(m, v777, v778)
	v786 = int32(16)
	v791 = v781 - v786
	if v791 != 0 {
		v777 = v777 - v786
		v778 = v778 - v786
		v781 = v791
		goto L152
	} else {
		goto L154
	}
L153:
	;
	if v751 == v771 {
		goto L143
	} else {
		goto L155
	}
L154:
	;
	goto L153
L155:
	;
	v793 = v748 - v771
	v794 = v749 - v771
	v798 = v751 & int32(15)
	goto L145
L156:
	;
	v807 = v793
	v808 = v794
	v810 = v804
	goto L159
L157:
	;
	v823 = v793
	v824 = v794
	v828 = v798
	goto L158
L158:
	;
	if base.Ui32(v798-int32(1)) < base.Ui32(int32(3)) {
		goto L143
	} else {
		goto L162
	}
L159:
	;
	v815 = int32(1)
	v816 = v807 - v815
	v818 = v808 - v815
	v819 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v818)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 1))) = uint8(v819)
	v822 = v810 - v815
	if v822 != 0 {
		v807 = v816
		v808 = v818
		v810 = v822
		goto L159
	} else {
		goto L161
	}
L160:
	;
	v823 = v816
	v824 = v818
	v828 = v798 & int32(-4)
	goto L158
L161:
	;
	goto L160
L162:
	;
	v833 = int32(4)
	v840 = v823 - v833
	v841 = v824 - v833
	v842 = v828
	goto L163
L163:
	;
	v845 = int32(3)
	v849 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841+v845)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+v845)), 0, 1))) = uint8(v849)
	v851 = int32(2)
	v855 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841+v851)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+v851)), 0, 1))) = uint8(v855)
	v857 = int32(1)
	v861 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841+v857)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+v857)), 0, 1))) = uint8(v861)
	v863 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 1))) = uint8(v863)
	v865 = int32(4)
	v870 = v842 - v865
	if v870 != 0 {
		v840 = v840 - v865
		v841 = v841 - v865
		v842 = v870
		goto L163
	} else {
		goto L165
	}
L164:
	;
	goto L143
L165:
	;
	goto L164
L166:
	;
	base.MemoryCopy(m, v882+v880, v661, v371)
	goto L168
L167:
	;
	goto L168
L168:
	;
	v889 = v706 + v659
	if v884 == int32(0) {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	base.MemoryCopy(m, v661, v889, v371)
	goto L171
L170:
	;
	goto L171
L171:
	;
	if v882 == int32(0) {
		goto L128
	} else {
		goto L172
	}
L172:
	;
	base.MemoryCopy(m, v880, v889+v371, v882)
	goto L128
L173:
	;
	if v903 != 0 {
		goto L113
	} else {
		goto L174
	}
L174:
	;
	v905 = F__mi_write_keypage(m, l0, l1, l8, l6)
	mBase = m.M
	v906 = m.ExcPending
	if v906 != 0 {
		goto L12
	} else {
		goto L175
	}
L175:
	;
	if v905 != 0 {
		goto L113
	} else {
		goto L176
	}
L176:
	;
	v1150 = int32(0)
	goto L4
L177:
	;
	v922 = v695
	goto L179
L178:
	;
	v922 = int32(0)
	goto L179
L179:
	;
	v923 = v918 - v922
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 1, 1))) = uint8(v923)
	if v689 != 0 {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v927 = int32(32768)
	goto L182
L181:
	;
	v927 = int32(0)
	goto L182
L182:
	;
	v929 = int32(8)
	v930 = int32(base.Ui32(v923+v927) >> (uint(v929) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 1))) = uint8(v930)
	v934 = int32(base.Ui32(v918+v927) >> (uint(v929) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 0, 1))) = uint8(v934)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 1, 1))) = uint8(v918)
	v937 = v908 + v910
	v940 = v684 - (v371 + v918 + v923)
	v942 = v940 + int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 1, 1))) = uint8(v942)
	v946 = int32(base.Ui32(v927+v942) >> (uint(v929) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 0, 1))) = uint8(v946)
	v949 = v662 + v676 - v940
	if v940 != 0 {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	base.MemoryCopy(m, v937+int32(2), v949, v940)
	goto L185
L184:
	;
	goto L185
L185:
	;
	v953 = v949 - v371
	v954 = int32(0)
	v955 = base.B2i32(v371 == v954)
	if v955 == v954 {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	base.MemoryCopy(m, v24+int32(48), v953, v371)
	goto L188
L187:
	;
	goto L188
L188:
	;
	v961 = v918 + v662
	v965 = v676 - (v371 + v940) - int32(2)
	if v965 == int32(0) {
		goto L190
	} else {
		goto L191
	}
L189:
	;
	v1093 = v659 + v923
	v1095 = v662 + int32(2)
	v1097 = v683 - (v371 + v923)
	if v1097 != 0 {
		goto L213
	} else {
		goto L214
	}
L190:
	;
	goto L189
L191:
	;
	if base.Ui32(v965) < base.Ui32(int32(16)) {
		goto L193
	} else {
		goto L194
	}
L192:
	;
	v1018 = v1012 & int32(3)
	if v1018 != 0 {
		goto L203
	} else {
		goto L204
	}
L193:
	;
	v1007 = v961
	v1008 = v953
	v1012 = v965
	goto L192
L194:
	;
	goto L195
L195:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v961-v953) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v1007 = v961
	v1008 = v953
	v1012 = v965
	goto L192
L197:
	;
	goto L198
L198:
	;
	v978 = int32(16)
	v985 = v965 & int32(-16)
	v991 = v953 - v978
	v992 = v961 - v978
	v995 = v985
	goto L199
L199:
	;
	v996 = int32(0)
	base.Simd_p_fx0(m, v991, v992)
	v1000 = int32(16)
	v1005 = v995 - v1000
	if v1005 != 0 {
		v991 = v991 - v1000
		v992 = v992 - v1000
		v995 = v1005
		goto L199
	} else {
		goto L201
	}
L200:
	;
	if v965 == v985 {
		goto L190
	} else {
		goto L202
	}
L201:
	;
	goto L200
L202:
	;
	v1007 = v961 - v985
	v1008 = v953 - v985
	v1012 = v965 & int32(15)
	goto L192
L203:
	;
	v1021 = v1007
	v1022 = v1008
	v1024 = v1018
	goto L206
L204:
	;
	v1037 = v1007
	v1038 = v1008
	v1042 = v1012
	goto L205
L205:
	;
	if base.Ui32(v1012-int32(1)) < base.Ui32(int32(3)) {
		goto L190
	} else {
		goto L209
	}
L206:
	;
	v1029 = int32(1)
	v1030 = v1021 - v1029
	v1032 = v1022 - v1029
	v1033 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1032)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 1))) = uint8(v1033)
	v1036 = v1024 - v1029
	if v1036 != 0 {
		v1021 = v1030
		v1022 = v1032
		v1024 = v1036
		goto L206
	} else {
		goto L208
	}
L207:
	;
	v1037 = v1030
	v1038 = v1032
	v1042 = v1012 & int32(-4)
	goto L205
L208:
	;
	goto L207
L209:
	;
	v1047 = int32(4)
	v1054 = v1037 - v1047
	v1055 = v1038 - v1047
	v1056 = v1042
	goto L210
L210:
	;
	v1059 = int32(3)
	v1063 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1055+v1059)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054+v1059)), 0, 1))) = uint8(v1063)
	v1065 = int32(2)
	v1069 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1055+v1065)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054+v1065)), 0, 1))) = uint8(v1069)
	v1071 = int32(1)
	v1075 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1055+v1071)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054+v1071)), 0, 1))) = uint8(v1075)
	v1077 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1055)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 0, 1))) = uint8(v1077)
	v1079 = int32(4)
	v1084 = v1056 - v1079
	if v1084 != 0 {
		v1054 = v1054 - v1079
		v1055 = v1055 - v1079
		v1056 = v1084
		goto L210
	} else {
		goto L212
	}
L211:
	;
	goto L190
L212:
	;
	goto L211
L213:
	;
	base.MemoryCopy(m, v1095, v1093+v371, v1097)
	goto L215
L214:
	;
	goto L215
L215:
	;
	if v955 == int32(0) {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	base.MemoryCopy(m, v1095+v1097, v661, v371)
	goto L218
L217:
	;
	goto L218
L218:
	;
	if v955 == int32(0) {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	if v664 != 0 {
		goto L222
	} else {
		goto L223
	}
L220:
	;
	goto L221
L221:
	;
	if v955 == int32(0) {
		goto L225
	} else {
		goto L226
	}
L222:
	;
	v1106 = v661
	goto L224
L223:
	;
	v1106 = l2
	goto L224
L224:
	;
	base.MemoryCopy(m, v1106, v1093, v371)
	goto L221
L225:
	;
	if v664 != 0 {
		goto L228
	} else {
		goto L229
	}
L226:
	;
	goto L227
L227:
	;
	v1114 = F__mi_new(m, l0, l1)
	mBase = m.M
	v1115 = m.ExcPending
	if v1115 != 0 {
		goto L12
	} else {
		goto L231
	}
L228:
	;
	v1110 = l2
	goto L230
L229:
	;
	v1110 = v661
	goto L230
L230:
	;
	base.MemoryCopy(m, v1110, v24+int32(48), v371)
	goto L227
L231:
	;
	if v1114 == int64(-1) {
		goto L113
	} else {
		goto L232
	}
L232:
	;
	F__mi_kpointer(m, l0, l2+v371, v1114)
	mBase = m.M
	v1120 = m.ExcPending
	if v1120 != 0 {
		goto L12
	} else {
		goto L233
	}
L233:
	;
	if v664 != 0 {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	v1121 = v663
	goto L236
L235:
	;
	v1121 = v1114
	goto L236
L236:
	;
	v1122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v1123 = F__mi_write_keypage(m, l0, l1, v1121, v1122)
	mBase = m.M
	v1124 = m.ExcPending
	if v1124 != 0 {
		goto L12
	} else {
		goto L237
	}
L237:
	;
	if v1123 != 0 {
		goto L113
	} else {
		goto L238
	}
L238:
	;
	if v664 != 0 {
		goto L239
	} else {
		goto L240
	}
L239:
	;
	v1125 = v1114
	goto L241
L240:
	;
	v1125 = v663
	goto L241
L241:
	;
	v1126 = F__mi_write_keypage(m, l0, l1, v1125, v937)
	mBase = m.M
	v1127 = m.ExcPending
	if v1127 != 0 {
		goto L12
	} else {
		goto L242
	}
L242:
	;
	if v1126 != 0 {
		goto L113
	} else {
		goto L243
	}
L243:
	;
	v1150 = int32(1)
	goto L4
L244:
	;
	v1150 = v1144
	goto L4
}
func F__mi_make_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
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
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70, v70__h uint64
	_, _ = v70, v70__h
	var v74 int32
	_ = v74
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 float64
	_ = v116
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v179 int32
	_ = v179
	var v180, v180__h uint64
	_, _ = v180, v180__h
	var v183, v183__h uint64
	_, _ = v183, v183__h
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v271 int32
	_ = v271
	var v279 int32
	_ = v279
	var v292 int32
	_ = v292
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v386 int32
	_ = v386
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
	var v404 int32
	_ = v404
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v427 int32
	_ = v427
	var v445 int32
	_ = v445
	var v456 int32
	_ = v456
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
	var v465 int32
	_ = v465
	var v470 int32
	_ = v470
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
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
	var v510 int32
	_ = v510
	var v515 int32
	_ = v515
	var v521 int32
	_ = v521
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v586 float32
	_ = v586
	var v592 float64
	_ = v592
	var v602 int32
	_ = v602
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v634 int32
	_ = v634
	var v635, v635__h uint64
	_, _ = v635, v635__h
	var v638, v638__h uint64
	_, _ = v638, v638__h
	var v641 int32
	_ = v641
	var v646 int32
	_ = v646
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v696 int32
	_ = v696
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v776 int32
	_ = v776
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v794 int32
	_ = v794
	var v807 int32
	_ = v807
	var v814 int32
	_ = v814
	var v826 int32
	_ = v826
	v6 = int32(0)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 420, 4)))
	v22 = v19 + l1*int32(68)
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 1))))
	if v23 == int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v26 = m.G0
	v28 = v26 - int32(48)
	m.G0 = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 420, 4)))
	v34 = v31 + l1*int32(68)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 4)))
	v37 = v35 - int32(2)
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35-int32(20))), 0, 4)))
	v42 = l3 + v41
	switch v38 - int32(1) {
	case 0:
		goto L9
	case 1:
		goto L8
	case 2:
		goto L7
	case 3:
		goto L6
	default:
		v56 = int32(0)
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4)))
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 20, 1))))
	if v302 != 0 {
		goto L52
	} else {
		goto L53
	}
L4:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v59)), 0, 4)))
	if v61 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L5:
	;
	v58 = v56
	goto L4
L6:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v56 = v55
	goto L5
L7:
	;
	v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))))
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(2))), 0, 1))))
	v58 = v48 | v51<<(uint(int32(16))%32)
	goto L4
L8:
	;
	v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))))
	v58 = v47
	goto L4
L9:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	v58 = v46
	goto L4
L10:
	;
	m.G0 = v28 + int32(48)
	return v292
L11:
	;
	v64 = m.G1
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(368))), 0, 4)))
	goto L14
L12:
	;
	goto L13
L13:
	;
	v70, v70__h = 0x7fefffffffffffff, 0xffefffffffffffff
	base.Simd_p_v128_store(m, v28, int32(32), v70, v70__h)
	v74 = int32(16)
	base.Simd_p_v128_store(m, v28, v74, v70, v70__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4))) = v61 + int32(4)
	v85 = F_sp_get_geometry_mbr_1(m, v28+int32(8), v61+v58, v28+v74, int32(1))
	mBase = m.M
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 4)))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 1))))
	if v87 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = int32(158)
	v292 = v6
	goto L10
L15:
	;
	v93 = v86
	v94 = l2
	v104 = v6
	goto L18
L16:
	;
	v261 = l2
	v271 = v6
	goto L17
L17:
	;
	F__mi_dpointer(m, l0, v261, l4)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L50
	} else {
		goto L51
	}
L18:
	;
	v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 16, 2))))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 4, 4)))
	v116 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(16)+v112&int32(-8))), 0, 8)))
	if base.F64_ne(v116, v116) != 0 {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v261 = v240
	v271 = v257
	goto L17
L20:
	;
	v257 = v109 + v104
	v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 44, 1))))
	if v258 != 0 {
		v93 = v93 + int32(24)
		v94 = v240
		v104 = v257
		goto L18
	} else {
		goto L49
	}
L21:
	;
	v240 = v94 + v109
	goto L20
L22:
	;
	if v109 == int32(0) {
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 14, 1))))
	if v122&int32(64) != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	base.MemoryFill(m, v94, int32(0), v109)
	goto L21
L26:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 8))) = v116
	if v109 == int32(0) {
		v240 = v94
		goto L20
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 8))) = v116
	goto L21
L29:
	;
	v129 = v28 + int32(8)
	v130 = v129 + v109
	v133 = v109 + (v28 + int32(7))
	v134 = v129 - v133
	if base.Ui32(v134) <= base.Ui32(v129) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v211 = v194
	v212 = v195
	goto L46
L31:
	;
	v139 = v134
	goto L33
L32:
	;
	v139 = int32(0)
	goto L33
L33:
	;
	v140 = v139 + v109
	if base.Ui32(v140) < base.Ui32(int32(16)) {
		v194 = v130
		v195 = v94
		goto L30
	} else {
		goto L34
	}
L34:
	;
	if base.Ui32(v94) < base.Ui32(v130) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v145 = v28 + int32(8)
	if base.Ui32(v145) < base.Ui32(v133) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	v159 = v140 & int32(-16)
	v161 = v94 + v159
	v162 = v159
	v164 = v94
	v165 = v109 + (v28 - int32(8))
	goto L42
L38:
	;
	v149 = v145
	goto L40
L39:
	;
	v149 = v133
	goto L40
L40:
	;
	if base.Ui32(v149) < base.Ui32(v94+(v28+int32(8))+(v109-v149)) {
		v194 = v130
		v195 = v94
		goto L30
	} else {
		goto L41
	}
L41:
	;
	goto L37
L42:
	;
	v179 = int32(0)
	base.Simd_p_fx196(m, v165, v164, 0x7fefffffffffffff, 0xffefffffffffffff)
	v186 = int32(16)
	v191 = v162 - v186
	if v191 != 0 {
		v162 = v191
		v164 = v164 + v186
		v165 = v165 - v186
		goto L42
	} else {
		goto L44
	}
L43:
	;
	if v159 == v140 {
		v240 = v161
		goto L20
	} else {
		goto L45
	}
L44:
	;
	goto L43
L45:
	;
	v194 = v130 - v159
	v195 = v161
	goto L30
L46:
	;
	v227 = int32(1)
	v228 = v211 - v227
	v229 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))) = uint8(v229)
	v232 = v212 + v227
	if base.Ui32(v28+int32(8)) < base.Ui32(v228) {
		v211 = v228
		v212 = v232
		goto L46
	} else {
		goto L48
	}
L47:
	;
	v240 = v232
	goto L20
L48:
	;
	goto L47
L49:
	;
	goto L19
L50:
	;
	return int32(0)
L51:
	;
	v292 = v271
	goto L10
L52:
	;
	v312 = v301
	v313 = l2
	v318 = v302
	goto L55
L53:
	;
	v814 = l2
	goto L54
L54:
	;
	F__mi_dpointer(m, l0, v814, l4)
	mBase = m.M
	v826 = m.ExcPending
	if v826 != 0 {
		goto L50
	} else {
		goto L206
	}
L55:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
	v325 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 16, 2))))
	v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 21, 1))))
	if v326 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	v814 = v794
	goto L54
L57:
	;
	v807 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 44, 1))))
	if v807 != 0 {
		v312 = v312 + int32(24)
		v313 = v794
		v318 = v807
		goto L55
	} else {
		goto L205
	}
L58:
	;
	if v23 == int32(4) {
		v347 = v325
		goto L65
	} else {
		goto L66
	}
L59:
	;
	v339 = v313
	goto L58
L60:
	;
	goto L61
L61:
	;
	v330 = v313 + int32(1)
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 8, 4)))
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v331)), 0, 1))))
	if v333&v326 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v335 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))) = uint8(v335)
	v794 = v330
	goto L57
L63:
	;
	goto L64
L64:
	;
	v337 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))) = uint8(v337)
	v339 = v330
	goto L58
L65:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 4, 4)))
	v349 = l3 + v348
	v351 = v318 & int32(255)
	if v351 == int32(19) {
		goto L72
	} else {
		goto L73
	}
L66:
	;
	if v324 == int32(0) {
		v347 = v325
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 88, 4)))
	if base.Ui32(v342) < base.Ui32(int32(2)) {
		v347 = v325
		goto L65
	} else {
		goto L68
	}
L68:
	;
	v345 = base.I32_div_u_s(v325, v342)
	v347 = v345
	goto L65
L69:
	;
	v696 = v685 & int32(3)
	if v696 != 0 {
		goto L195
	} else {
		goto L196
	}
L70:
	;
	v682 = v339
	v683 = v602
	v685 = v325
	goto L69
L71:
	;
	v794 = v666 + v668
	goto L57
L72:
	;
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 23, 1))))
	if v354 != 0 {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	goto L74
L74:
	;
	v386 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 14, 2))))
	if v386&int32(1) != 0 {
		goto L82
	} else {
		goto L83
	}
L75:
	;
	v355 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 12, 2))))
	v356 = l3 + v355
	v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))))
	v358 = int32(-1)
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 22, 1))))
	if base.Ui32(int32(9)) <= base.Ui32(v362+v354) {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	v378 = v325
	v379 = v339
	goto L77
L77:
	;
	if v378 == int32(0) {
		v666 = v378
		v668 = v379
		goto L71
	} else {
		goto L81
	}
L78:
	;
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 1, 1))))
	v370 = v366<<(uint(int32(8))%32) | v357
	goto L80
L79:
	;
	v370 = v357
	goto L80
L80:
	;
	v372 = (v358<<(uint(v354)%32) ^ v358) & int32(base.Ui32(v370)>>(uint(v362)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 1))) = uint8(v372)
	v374 = int32(1)
	v378 = v325 - v374
	v379 = v339 + v374
	goto L77
L81:
	;
	base.MemoryCopy(m, v379, v349, v378)
	v666 = v378
	v668 = v379
	goto L71
L82:
	;
	if v351 != int32(7) {
		goto L87
	} else {
		goto L88
	}
L83:
	;
	goto L84
L84:
	;
	if v386&int32(8) != 0 {
		goto L110
	} else {
		goto L111
	}
L85:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 1))) = uint8(v481)
	if v465 != 0 {
		goto L107
	} else {
		goto L108
	}
L86:
	;
	if base.Ui32(v347) < base.Ui32(v456) {
		goto L97
	} else {
		goto L98
	}
L87:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 104, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 12, 4)))
	v393 = m.T0[v392].(func(*base.Module, int32, int32, int32) int32)(m, v324, v349, v325)
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L50
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v395 = v325 + v349
	if v325 == int32(0) {
		v427 = v349
		goto L91
	} else {
		goto L92
	}
L90:
	;
	v445 = v349
	v456 = v393
	goto L86
L91:
	;
	v445 = v427
	v456 = v395 - v427
	goto L86
L92:
	;
	v404 = v349
	goto L93
L93:
	;
	v415 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404)), 0, 1))))
	if v415 != int32(32) {
		v427 = v404
		goto L91
	} else {
		goto L95
	}
L94:
	;
	v427 = v419
	goto L91
L95:
	;
	v419 = v404 + int32(1)
	if base.Ui32(v419) < base.Ui32(v395) {
		v404 = v419
		goto L93
	} else {
		goto L96
	}
L96:
	;
	goto L94
L97:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 104, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 8, 4)))
	v461 = m.T0[v460].(func(*base.Module, int32, int32, int32, int32) int32)(m, v324, v445, v456+v445, v347)
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		goto L50
	} else {
		goto L100
	}
L98:
	;
	v463 = v347
	goto L99
L99:
	;
	if base.Ui32(v463) < base.Ui32(v456) {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	v463 = v461
	goto L99
L101:
	;
	v465 = v463
	goto L103
L102:
	;
	v465 = v456
	goto L103
L103:
	;
	if base.Ui32(v465) < base.Ui32(int32(255)) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v481 = v465
	v482 = v339 + int32(1)
	goto L85
L105:
	;
	goto L106
L106:
	;
	v470 = int32(8)
	v476 = v465<<(uint(v470)%32) | int32(base.Ui32(v465&int32(65280))>>(uint(v470)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 1, 2))) = uint16(v476)
	v481 = int32(255)
	v482 = v339 + int32(3)
	goto L85
L107:
	;
	base.MemoryCopy(m, v482, v445, v465)
	goto L109
L108:
	;
	goto L109
L109:
	;
	v794 = v465 + v482
	goto L57
L110:
	;
	v488 = int32(1)
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 22, 1))))
	if v490 == v488 {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	goto L112
L112:
	;
	if v386&int32(32) != 0 {
		goto L137
	} else {
		goto L138
	}
L113:
	;
	v493 = v488
	goto L115
L114:
	;
	v493 = int32(2)
	goto L115
L115:
	;
	v494 = v493 + v349
	if v490 == int32(1) {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 1))) = uint8(v526)
	if v510 != 0 {
		goto L134
	} else {
		goto L135
	}
L117:
	;
	if base.Ui32(v499) < base.Ui32(v325) {
		goto L121
	} else {
		goto L122
	}
L118:
	;
	v497 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
	v499 = v497
	goto L117
L119:
	;
	goto L120
L120:
	;
	v498 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 2))))
	v499 = v498
	goto L117
L121:
	;
	v501 = v499
	goto L123
L122:
	;
	v501 = v325
	goto L123
L123:
	;
	if base.Ui32(v347) < base.Ui32(v501) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 104, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 8, 4)))
	v506 = m.T0[v505].(func(*base.Module, int32, int32, int32, int32) int32)(m, v324, v494, v501+v494, v347)
	mBase = m.M
	v507 = m.ExcPending
	if v507 != 0 {
		goto L50
	} else {
		goto L127
	}
L125:
	;
	v508 = v347
	goto L126
L126:
	;
	if base.Ui32(v508) < base.Ui32(v501) {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	v508 = v506
	goto L126
L128:
	;
	v510 = v508
	goto L130
L129:
	;
	v510 = v501
	goto L130
L130:
	;
	if base.Ui32(v510) < base.Ui32(int32(255)) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v526 = v510
	v527 = v339 + int32(1)
	goto L116
L132:
	;
	goto L133
L133:
	;
	v515 = int32(8)
	v521 = v510<<(uint(v515)%32) | int32(base.Ui32(v510&int32(65280))>>(uint(v515)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 1, 2))) = uint16(v521)
	v526 = int32(255)
	v527 = v339 + int32(3)
	goto L116
L134:
	;
	base.MemoryCopy(m, v527, v494, v510)
	goto L136
L135:
	;
	goto L136
L136:
	;
	v794 = v527 + v510
	goto L57
L137:
	;
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 22, 1))))
	switch v533 - int32(1) {
	case 0:
		goto L145
	case 1:
		goto L144
	case 2:
		goto L143
	case 3:
		goto L142
	default:
		v547 = int32(0)
		goto L141
	}
L138:
	;
	goto L139
L139:
	;
	if v386&int32(64) != 0 {
		goto L164
	} else {
		goto L165
	}
L140:
	;
	v550 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 22, 1))))
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349+v550)), 0, 4)))
	if base.Ui32(v549) < base.Ui32(v325) {
		goto L146
	} else {
		goto L147
	}
L141:
	;
	v549 = v547
	goto L140
L142:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4)))
	v547 = v546
	goto L141
L143:
	;
	v539 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 2))))
	v542 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349+int32(2))), 0, 1))))
	v549 = v539 | v542<<(uint(int32(16))%32)
	goto L140
L144:
	;
	v538 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 2))))
	v549 = v538
	goto L140
L145:
	;
	v537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 1))))
	v549 = v537
	goto L140
L146:
	;
	v554 = v549
	goto L148
L147:
	;
	v554 = v325
	goto L148
L148:
	;
	if base.Ui32(v347) < base.Ui32(v554) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 104, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 8, 4)))
	v559 = m.T0[v558].(func(*base.Module, int32, int32, int32, int32) int32)(m, v324, v552, v554+v552, v347)
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L50
	} else {
		goto L152
	}
L150:
	;
	v561 = v347
	goto L151
L151:
	;
	if base.Ui32(v561) < base.Ui32(v554) {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	v561 = v559
	goto L151
L153:
	;
	if v563 != 0 {
		goto L161
	} else {
		goto L162
	}
L154:
	;
	v563 = v561
	goto L156
L155:
	;
	v563 = v554
	goto L156
L156:
	;
	if base.Ui32(int32(255)) <= base.Ui32(v563) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 2, 1))) = uint8(v563)
	v567 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 1))) = uint8(v567)
	v570 = int32(base.Ui32(v563) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 1, 1))) = uint8(v570)
	v579 = v339 + int32(3)
	goto L153
L158:
	;
	goto L159
L159:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 1))) = uint8(v563)
	v576 = v339 + int32(1)
	if v563 == int32(0) {
		v794 = v576
		goto L57
	} else {
		goto L160
	}
L160:
	;
	v579 = v576
	goto L153
L161:
	;
	base.MemoryCopy(m, v579, v552, v563)
	goto L163
L162:
	;
	goto L163
L163:
	;
	v794 = v563 + v579
	goto L57
L164:
	;
	switch v351 - int32(5) {
	case 0:
		goto L169
	case 1:
		goto L168
	default:
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	if base.Ui32(v347) < base.Ui32(v325) {
		goto L183
	} else {
		goto L184
	}
L167:
	;
	if v325 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L168:
	;
	v592 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 8)))
	if base.F64_eq(v592, v592) != 0 {
		goto L167
	} else {
		goto L172
	}
L169:
	;
	v586 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4)))
	if base.F32_eq(v586, v586) != 0 {
		goto L167
	} else {
		goto L170
	}
L170:
	;
	if v325 == int32(0) {
		v666 = v325
		v668 = v339
		goto L71
	} else {
		goto L171
	}
L171:
	;
	base.MemoryFill(m, v339, int32(0), v325)
	v666 = v325
	v668 = v339
	goto L71
L172:
	;
	if v325 == int32(0) {
		v666 = v325
		v668 = v339
		goto L71
	} else {
		goto L173
	}
L173:
	;
	base.MemoryFill(m, v339, int32(0), v325)
	v666 = v325
	v668 = v339
	goto L71
L174:
	;
	v794 = v339
	goto L57
L175:
	;
	goto L176
L176:
	;
	v602 = v325 + v349
	if base.Ui32(v325) < base.Ui32(int32(16)) {
		goto L70
	} else {
		goto L177
	}
L177:
	;
	if base.B2i32(base.Ui32(v349) < base.Ui32(v325+v339))&base.B2i32(base.Ui32(v339) < base.Ui32(v602)) != 0 {
		goto L70
	} else {
		goto L178
	}
L178:
	;
	v614 = v325 & int32(65520)
	v616 = v339 + v614
	v625 = v339
	v627 = v614
	v628 = l3 - int32(16) + (v325 + v348)
	goto L179
L179:
	;
	v634 = int32(0)
	base.Simd_p_fx196(m, v628, v625, 0x0, 0x0)
	v641 = int32(16)
	v646 = v627 - v641
	if v646 != 0 {
		v625 = v625 + v641
		v627 = v646
		v628 = v628 - v641
		goto L179
	} else {
		goto L181
	}
L180:
	;
	if v325 == v614 {
		v794 = v616
		goto L57
	} else {
		goto L182
	}
L181:
	;
	goto L180
L182:
	;
	v682 = v616
	v683 = v602 - v614
	v685 = v325 & int32(15)
	goto L69
L183:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 104, 4)))
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 8, 4)))
	v652 = m.T0[v651].(func(*base.Module, int32, int32, int32, int32) int32)(m, v324, v349, v325+v349, v347)
	mBase = m.M
	v653 = m.ExcPending
	if v653 != 0 {
		goto L50
	} else {
		goto L186
	}
L184:
	;
	v656 = v347
	goto L185
L185:
	;
	if v656 != 0 {
		goto L190
	} else {
		goto L191
	}
L186:
	;
	if base.Ui32(v652) < base.Ui32(v325) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v655 = v652
	goto L189
L188:
	;
	v655 = v325
	goto L189
L189:
	;
	v656 = v655
	goto L185
L190:
	;
	base.MemoryCopy(m, v339, v349, v656)
	goto L192
L191:
	;
	goto L192
L192:
	;
	if base.Ui32(v325) <= base.Ui32(v656) {
		v666 = v325
		v668 = v339
		goto L71
	} else {
		goto L193
	}
L193:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 104, 4)))
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 52, 4)))
	m.T0[v663].(func(*base.Module, int32, int32, int32, int32))(m, v324, v656+v339, v325-v656, int32(32))
	mBase = m.M
	v665 = m.ExcPending
	if v665 != 0 {
		goto L50
	} else {
		goto L194
	}
L194:
	;
	v666 = v325
	v668 = v339
	goto L71
L195:
	;
	v704 = v696
	v705 = v682
	v706 = v683
	goto L198
L196:
	;
	v730 = v682
	v731 = v683
	v733 = v685
	goto L197
L197:
	;
	if base.Ui32(v685-int32(1)) < base.Ui32(int32(3)) {
		v794 = v730
		goto L57
	} else {
		goto L201
	}
L198:
	;
	v716 = int32(1)
	v717 = v706 - v716
	v718 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 1))) = uint8(v718)
	v721 = v705 + v716
	v723 = v704 - v716
	if v723 != 0 {
		v704 = v723
		v705 = v721
		v706 = v717
		goto L198
	} else {
		goto L200
	}
L199:
	;
	v730 = v721
	v731 = v717
	v733 = v685 & int32(65532)
	goto L197
L200:
	;
	goto L199
L201:
	;
	v750 = v731 - int32(4)
	v751 = v730
	v754 = v733
	goto L202
L202:
	;
	v762 = int32(3)
	v764 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750+v762)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751)), 0, 1))) = uint8(v764)
	v766 = int32(1)
	v768 = int32(2)
	v770 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750+v768)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751+v766)), 0, 1))) = uint8(v770)
	v776 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750+v766)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751+v768)), 0, 1))) = uint8(v776)
	v780 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v751+v762)), 0, 1))) = uint8(v780)
	v782 = int32(4)
	v785 = v751 + v782
	v787 = v754 - v782
	if v787 != 0 {
		v750 = v750 - v782
		v751 = v785
		v754 = v787
		goto L202
	} else {
		goto L204
	}
L203:
	;
	v794 = v785
	goto L57
L204:
	;
	goto L203
L205:
	;
	goto L56
L206:
	;
	return v814 - l2
}
func F__mi_read_dynamic_record(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int64
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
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
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int64
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int64
	_ = v88
	var v89 int32
	_ = v89
	var v94 int64
	_ = v94
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v118 int64
	_ = v118
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v136 int64
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v156 int64
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int64
	_ = v177
	var v178 int32
	_ = v178
	var v183 int64
	_ = v183
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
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
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int64
	_ = v205
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v302 int32
	_ = v302
	v13 = m.G0
	v15 = v13 - int32(80)
	m.G0 = v15
	if l1 != int64(-1) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v15 + int32(80)
	return v302
L2:
	;
	v290 = F__mi_writeinfo(m, l0, int32(0))
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L11
	} else {
		goto L86
	}
L3:
	;
	v272 = m.G1
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272+int32(368))), 0, 4)))
	goto L85
L4:
	;
	if v246&int32(20) == int32(0) {
		goto L2
	} else {
		goto L84
	}
L5:
	;
	v19 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 4))) = v19
	v22 = l0 + int32(376)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
	if v24&int32(16) == v19 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L7
L7:
	;
	v237 = int32(-1)
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 620, 4)))
	if v239 != 0 {
		v302 = v237
		goto L1
	} else {
		goto L82
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
	v42 = F__mi_get_block_info(m, v15+int32(8), v23, l1)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L11
	} else {
		goto L14
	}
L9:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	if base.Ui64(l1+int64(20)) <= base.Ui64(v29) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v34 = F_my_b_flush_io_cache(m, v22, int32(1))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v34 != 0 {
		goto L2
	} else {
		goto L13
	}
L13:
	;
	goto L8
L14:
	;
	if base.Ui32(int32(3)) < base.Ui32(v42) {
		v246 = v42
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v46 = int32(127)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 280, 4)))
	if base.Ui32(v49) < base.Ui32(v47) {
		v271 = v46
		goto L3
	} else {
		goto L16
	}
L16:
	;
	v52 = l0 + int32(180)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 312, 4)))
	if v53 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	if base.Ui32(v61) <= base.Ui32(v62-int32(1)) {
		v271 = v46
		goto L3
	} else {
		goto L23
	}
L18:
	;
	v54 = F_mi_alloc_rec_buff(m, l0, v47, v52)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L11
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v60 = v59
	v61 = v47
	goto L17
L21:
	;
	if v54 == int32(0) {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	v60 = v54
	v61 = v58
	goto L17
L23:
	;
	v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 8)))
	v69 = base.I32_wrap_i64(v67 - l1)
	v70 = int32(20) - v69
	if base.Ui32(v70) < base.Ui32(v62) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v115 != 0 {
		goto L42
	} else {
		goto L43
	}
L25:
	;
	v72 = v70
	goto L27
L26:
	;
	v72 = v62
	goto L27
L27:
	;
	if v72 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	if v72 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v84 = v62
	v85 = v60
	v86 = v61
	goto L30
L30:
	;
	v88 = l1 + int64(20)
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
	if v89&int32(16) == int32(0) {
		v102 = v84
		goto L35
	} else {
		goto L36
	}
L31:
	;
	base.MemoryCopy(m, v60, v15+int32(8)+v69, v72)
	goto L33
L32:
	;
	goto L33
L33:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v78 = v77 - v72
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v78
	v80 = v60 + v72
	v81 = v61 - v72
	if v78 == int32(0) {
		v113 = v80
		v115 = v81
		goto L24
	} else {
		goto L34
	}
L34:
	;
	v84 = v78
	v85 = v80
	v86 = v81
	goto L30
L35:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 532, 4)))
	v106 = m.T0[v105].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v85, v102, v88, int32(4))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L11
	} else {
		goto L40
	}
L36:
	;
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	if base.Ui64(v88+base.I64_extend_i32_u(v84)) <= base.Ui64(v94) {
		v102 = v84
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v99 = F_my_b_flush_io_cache(m, v22, int32(1))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L11
	} else {
		goto L38
	}
L38:
	;
	if v99 != 0 {
		goto L2
	} else {
		goto L39
	}
L39:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v102 = v101
	goto L35
L40:
	;
	if v106 != 0 {
		v271 = v46
		goto L3
	} else {
		goto L41
	}
L41:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v113 = v85 + v108
	v115 = v86 - v108
	goto L24
L42:
	;
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 8)))
	v118 = v116
	v122 = v113
	v124 = v115
	goto L45
L43:
	;
	goto L44
L44:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v218 | int32(2)
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 620, 4)))
	if v223 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L45:
	;
	if v118 == int64(-1) {
		v271 = v46
		goto L3
	} else {
		goto L47
	}
L46:
	;
	goto L44
L47:
	;
	v131 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
	if v131&int32(16) == int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
	v147 = F__mi_get_block_info(m, v15+int32(8), v23, v118)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L11
	} else {
		goto L53
	}
L49:
	;
	v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	if base.Ui64(v118+int64(20)) <= base.Ui64(v136) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v141 = F_my_b_flush_io_cache(m, v22, int32(1))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L11
	} else {
		goto L51
	}
L51:
	;
	if v141 != 0 {
		goto L2
	} else {
		goto L52
	}
L52:
	;
	goto L48
L53:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v147) {
		v246 = v147
		goto L4
	} else {
		goto L54
	}
L54:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	if base.Ui32(v124) <= base.Ui32(v151-int32(1)) {
		v271 = v46
		goto L3
	} else {
		goto L55
	}
L55:
	;
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 8)))
	v158 = base.I32_wrap_i64(v156 - v118)
	v159 = int32(20) - v158
	if base.Ui32(v159) < base.Ui32(v151) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 8)))
	if v204 != 0 {
		v118 = v205
		v122 = v202
		v124 = v204
		goto L45
	} else {
		goto L74
	}
L57:
	;
	v161 = v159
	goto L59
L58:
	;
	v161 = v151
	goto L59
L59:
	;
	if v161 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	if v161 != 0 {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	v173 = v151
	v174 = v122
	v175 = v124
	goto L62
L62:
	;
	v177 = v118 + int64(20)
	v178 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
	if v178&int32(16) == int32(0) {
		v191 = v173
		goto L67
	} else {
		goto L68
	}
L63:
	;
	base.MemoryCopy(m, v122, v15+int32(8)+v158, v161)
	goto L65
L64:
	;
	goto L65
L65:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v167 = v166 - v161
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v167
	v169 = v122 + v161
	v170 = v124 - v161
	if v167 == int32(0) {
		v202 = v169
		v204 = v170
		goto L56
	} else {
		goto L66
	}
L66:
	;
	v173 = v167
	v174 = v169
	v175 = v170
	goto L62
L67:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 532, 4)))
	v195 = m.T0[v194].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v174, v191, v177, int32(4))
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L11
	} else {
		goto L72
	}
L68:
	;
	v183 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	if base.Ui64(v177+base.I64_extend_i32_u(v173)) <= base.Ui64(v183) {
		v191 = v173
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v188 = F_my_b_flush_io_cache(m, v22, int32(1))
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L11
	} else {
		goto L70
	}
L70:
	;
	if v188 != 0 {
		goto L2
	} else {
		goto L71
	}
L71:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v191 = v190
	goto L67
L72:
	;
	if v195 != 0 {
		v271 = v46
		goto L3
	} else {
		goto L73
	}
L73:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
	v202 = v174 + v197
	v204 = v175 - v197
	goto L56
L74:
	;
	goto L46
L75:
	;
	v227 = F__mi_writeinfo(m, l0, int32(0))
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L11
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v229 = int32(-1)
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4)))
	v233 = F__mi_rec_unpack(m, l0, l2, v231, v232)
	mBase = m.M
	if v233 == v229 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L77
L79:
	;
	v236 = v229
	goto L81
L80:
	;
	v236 = int32(0)
	goto L81
L81:
	;
	v302 = v236
	goto L1
L82:
	;
	v241 = F__mi_writeinfo(m, l0, int32(0))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L11
	} else {
		goto L83
	}
L83:
	;
	v302 = v237
	goto L1
L84:
	;
	v271 = int32(134)
	goto L3
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4))) = v271
	goto L2
L86:
	;
	v302 = int32(-1)
	goto L1
}
func F__mi_read_static_record(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int64
	_ = v12
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	if l1 != int64(-1) {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
		if v7&int32(16) == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 268, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 532, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, l2, v28, l1, int32(4))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 620, 4)))
				if v34 == int32(0) {
					v38 = F__mi_writeinfo(m, l0, int32(0))
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						if v31 != 0 {
							return int32(-1)
						} else {
							v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
							if v42 == int32(0) {
								v45 = m.G1
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(368))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(134)
								return int32(1)
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v53 | int32(2)
								return int32(0)
							}
						}
					}
				} else {
					if v31 != 0 {
						return int32(-1)
					} else {
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
						if v42 == int32(0) {
							v45 = m.G1
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(368))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(134)
							return int32(1)
						} else {
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v53 | int32(2)
							return int32(0)
						}
					}
				}
			}
		} else {
			v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 8)))
			if base.Ui64(l1) < base.Ui64(v12) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 268, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 532, 4)))
				v31 = m.T0[v30].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, l2, v28, l1, int32(4))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 620, 4)))
					if v34 == int32(0) {
						v38 = F__mi_writeinfo(m, l0, int32(0))
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							if v31 != 0 {
								return int32(-1)
							} else {
								v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
								if v42 == int32(0) {
									v45 = m.G1
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(368))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(134)
									return int32(1)
								} else {
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v53 | int32(2)
									return int32(0)
								}
							}
						}
					} else {
						if v31 != 0 {
							return int32(-1)
						} else {
							v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
							if v42 == int32(0) {
								v45 = m.G1
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(368))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(134)
								return int32(1)
							} else {
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v53 | int32(2)
								return int32(0)
							}
						}
					}
				}
			} else {
				v17 = F_my_b_flush_io_cache(m, l0+int32(376), int32(1))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					if v17 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 268, 4)))
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 532, 4)))
						v31 = m.T0[v30].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, l2, v28, l1, int32(4))
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 620, 4)))
							if v34 == int32(0) {
								v38 = F__mi_writeinfo(m, l0, int32(0))
								mBase = m.M
								v39 = m.ExcPending
								if v39 != 0 {
									return int32(0)
								} else {
									if v31 != 0 {
										return int32(-1)
									} else {
										v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
										if v42 == int32(0) {
											v45 = m.G1
											v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(368))), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(134)
											return int32(1)
										} else {
											v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v53 | int32(2)
											return int32(0)
										}
									}
								}
							} else {
								if v31 != 0 {
									return int32(-1)
								} else {
									v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
									if v42 == int32(0) {
										v45 = m.G1
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(368))), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(134)
										return int32(1)
									} else {
										v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v53 | int32(2)
										return int32(0)
									}
								}
							}
						}
					} else {
						return int32(-1)
					}
				}
			}
		}
	} else {
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 620, 4)))
		if v60 == int32(0) {
			v64 = F__mi_writeinfo(m, l0, int32(0))
			mBase = m.M
			v65 = m.ExcPending
			if v65 != 0 {
				return int32(0)
			} else {
				return int32(-1)
			}
		} else {
			return int32(-1)
		}
	}
}
func F__mi_search_first(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int64
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v54 int64
	_ = v54
	var v61 int64
	_ = v61
	var v69 int64
	_ = v69
	var v75 int64
	_ = v75
	var v83 int64
	_ = v83
	var v93 int64
	_ = v93
	var v104 int64
	_ = v104
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v134 int64
	_ = v134
	var v138 int64
	_ = v138
	var v141 int64
	_ = v141
	var v145 int64
	_ = v145
	var v149 int64
	_ = v149
	var v153 int64
	_ = v153
	var v156 int64
	_ = v156
	var v160 int64
	_ = v160
	var v164 int64
	_ = v164
	var v167 int64
	_ = v167
	var v171 int64
	_ = v171
	var v174 int64
	_ = v174
	var v177 int64
	_ = v177
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v209 int64
	_ = v209
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int64
	_ = v222
	var v223 int64
	_ = v223
	var v225 int64
	_ = v225
	var v227 int64
	_ = v227
	var v230 int64
	_ = v230
	var v232 int64
	_ = v232
	var v234 int64
	_ = v234
	var v236 int64
	_ = v236
	var v258 int64
	_ = v258
	var v267 int64
	_ = v267
	var v275 int64
	_ = v275
	var v281 int64
	_ = v281
	var v287 int64
	_ = v287
	var v297 int64
	_ = v297
	var v308 int64
	_ = v308
	var v320 int64
	_ = v320
	var v325 int32
	_ = v325
	var v331 int32
	_ = v331
	var v338 int64
	_ = v338
	var v339 int64
	_ = v339
	var v343 int64
	_ = v343
	var v347 int64
	_ = v347
	var v351 int64
	_ = v351
	var v352 int64
	_ = v352
	var v356 int64
	_ = v356
	var v360 int64
	_ = v360
	var v361 int64
	_ = v361
	var v366 int64
	_ = v366
	var v367 int32
	_ = v367
	var v370 int64
	_ = v370
	var v372 int64
	_ = v372
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v384 int32
	_ = v384
	var v388 int64
	_ = v388
	var v395 int32
	_ = v395
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = int64(-1)
	if l2 != v15 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v395
L2:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v388
	v395 = v384
	goto L1
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v19 = int32(-1)
	v22 = l2
	v23 = v18
	goto L6
L4:
	;
	goto L5
L5:
	;
	v373 = m.G1
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+int32(368))), 0, 4)))
	goto L42
L6:
	;
	v31 = F__mi_fetch_keypage(m, l0, l1, v22, v23, int32(0))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v184 = m.T0[v183].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v44, v13+int32(12), v182)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L8
	} else {
		goto L26
	}
L8:
	;
	return int32(0)
L9:
	;
	if v31 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v384 = v19
	v388 = v15
	goto L2
L11:
	;
	goto L12
L12:
	;
	v37 = int32(0)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v39 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if v39 < v37 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 300, 4)))
	v44 = v43
	goto L15
L14:
	;
	v44 = v37
	goto L15
L15:
	;
	v47 = v38 + v44 + int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v47
	v50 = v47 - v44
	switch v44 - int32(1) {
	case 0:
		goto L18
	case 1:
		goto L19
	case 2:
		goto L20
	case 3:
		goto L21
	case 4:
		goto L22
	case 5:
		goto L23
	case 6:
		goto L24
	default:
		v174 = int64(-1)
		goto L17
	}
L16:
	;
	if v177 != int64(-1) {
		v22 = v177
		v23 = v38
		goto L6
	} else {
		goto L25
	}
L17:
	;
	v177 = v174
	goto L16
L18:
	;
	v171 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v174 = v171 << (uint(int64(10)) % 64)
	goto L17
L19:
	;
	v164 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v167 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1, 1))))
	v177 = v164<<(uint(int64(18))%64) | v167<<(uint(int64(10))%64)
	goto L16
L20:
	;
	v153 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1, 1))))
	v156 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2, 1))))
	v160 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v177 = v153<<(uint(int64(18))%64) | v156<<(uint(int64(10))%64) | v160<<(uint(int64(26))%64)
	goto L16
L21:
	;
	v138 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 2, 1))))
	v141 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 3, 1))))
	v145 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 1, 1))))
	v149 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v177 = v138<<(uint(int64(18))%64) | v141<<(uint(int64(10))%64) | v145<<(uint(int64(26))%64) | v149<<(uint(int64(34))%64)
	goto L16
L22:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(1))), 0, 4)))
	v126 = int32(8)
	v134 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v177 = base.I64_extend_i32_u(int32(base.Ui32((v120^base.I32_rotr(v120, int32(16)))&int32(-16711936))>>(uint(v126)%32))^base.I32_rotr(v120, v126))<<(uint(int64(10))%64) | v134<<(uint(int64(42))%64)
	goto L16
L23:
	;
	v83 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))))
	v93 = int64(8)
	v104 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(4))), 0, 2))))
	v177 = (v83<<(uint(int64(40))%64)&int64(280375465082880) | v83<<(uint(int64(24))%64)&int64(1095216660480) | (v83<<(uint(v93)%64)&int64(4278190080) | int64(base.Ui64(v83)>>(uint(v93)%64))&int64(16711680) | (v104<<(uint(v93)%64)&int64(65280) | int64(base.Ui64(v104<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	goto L16
L24:
	;
	v54 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4))))
	v61 = int64(16)
	v69 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 2))))
	v75 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 6, 1))))
	v177 = (v54<<(uint(int64(48))%64) | (v54<<(uint(int64(32))%64)&int64(280375465082880) | v54<<(uint(v61)%64)&int64(1095216660480)) | (v54&int64(4278190080) | v69<<(uint(v61)%64)&int64(16711680) | (v75 | v69&int64(65280)))) << (uint(int64(10)) % 64)
	goto L16
L25:
	;
	goto L7
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = v184
	if v184 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v395 = v19
	goto L1
L28:
	;
	goto L29
L29:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4))) = v189
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 1, 1))))
	v193 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v192 + (v191 + v193<<(uint(int32(8))%32)&int32(32512)) - int32(1)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4))) = v204
	v206 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 2))) = uint16(v206)
	v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 8))) = v209
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 576, 4)))
	v219 = v212 + v184 - (v206 + v217)
	switch v217 - int32(2) {
	case 0:
		goto L32
	case 1:
		goto L33
	case 2:
		goto L34
	case 3:
		goto L35
	case 4:
		goto L36
	case 5:
		goto L37
	case 6:
		goto L38
	default:
		v366 = int64(0)
		goto L31
	}
L30:
	;
	v384 = v206
	v388 = v372
	goto L2
L31:
	;
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 560, 1))))
	if v367&int32(5) != 0 {
		goto L39
	} else {
		goto L40
	}
L32:
	;
	v360 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 1, 1))))
	v361 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v366 = v360 | v361<<(uint(int64(8))%64)
	goto L31
L33:
	;
	v351 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 2, 1))))
	v352 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 1, 1))))
	v356 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v366 = v351 | v352<<(uint(int64(8))%64) | v356<<(uint(int64(16))%64)
	goto L31
L34:
	;
	v338 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 3, 1))))
	v339 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 2, 1))))
	v343 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 1, 1))))
	v347 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v366 = v338 | v339<<(uint(int64(8))%64) | v343<<(uint(int64(16))%64) | v347<<(uint(int64(24))%64)
	goto L31
L35:
	;
	v320 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+int32(1))), 0, 4)))
	v331 = int32(8)
	v366 = v320<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v325^base.I32_rotr(v325, int32(16)))&int32(-16711936))>>(uint(v331)%32))^base.I32_rotr(v325, v331))
	goto L31
L36:
	;
	v287 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))))
	v297 = int64(8)
	v308 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+int32(4))), 0, 2))))
	v366 = v287<<(uint(int64(40))%64)&int64(280375465082880) | v287<<(uint(int64(24))%64)&int64(1095216660480) | (v287<<(uint(v297)%64)&int64(4278190080) | int64(base.Ui64(v287)>>(uint(v297)%64))&int64(16711680) | (v308<<(uint(v297)%64)&int64(65280) | int64(base.Ui64(v308<<(uint(int64(48))%64))>>(uint(int64(56))%64))))
	goto L31
L37:
	;
	v258 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))))
	v267 = int64(16)
	v275 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 2))))
	v281 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 6, 1))))
	v366 = v258<<(uint(int64(48))%64)&int64(71776119061217280) | (v258<<(uint(int64(32))%64)&int64(280375465082880) | v258<<(uint(v267)%64)&int64(1095216660480)) | (v258&int64(4278190080) | v275<<(uint(v267)%64)&int64(16711680) | (v281 | v275&int64(65280)))
	goto L31
L38:
	;
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 8)))
	v223 = int64(56)
	v225 = int64(65280)
	v227 = int64(40)
	v230 = int64(16711680)
	v232 = int64(24)
	v234 = int64(4278190080)
	v236 = int64(8)
	v366 = v222<<(uint(v223)%64) | v222&v225<<(uint(v227)%64) | (v222&v230<<(uint(v232)%64) | v222&v234<<(uint(v236)%64)) | (int64(base.Ui64(v222)>>(uint(v236)%64))&v234 | int64(base.Ui64(v222)>>(uint(v232)%64))&v230 | (int64(base.Ui64(v222)>>(uint(v227)%64))&v225 | int64(base.Ui64(v222)>>(uint(v223)%64))))
	goto L31
L39:
	;
	v372 = v366
	goto L41
L40:
	;
	v370 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 272, 4))))
	v372 = v366 * v370
	goto L41
L41:
	;
	goto L30
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 4))) = int32(120)
	v384 = int32(-1)
	v388 = v15
	goto L2
}
func F__mi_store_bin_pack_key(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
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
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.Ui32(v5) <= base.Ui32(int32(254)) {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v5)
		v23 = l1 + int32(1)
	} else {
		v11 = int32(255)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v11)
		v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
		v14 = int32(8)
		v18 = v13<<(uint(v14)%32) | int32(base.Ui32(v13)>>(uint(v14)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 2))) = uint16(v18)
		v23 = l1 + int32(3)
	}
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v26 = v24 - v25
	if v26 != 0 {
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
		base.MemoryCopy(m, v23, v27+v25, v26)
	} else {
	}
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	if v30 == int32(0) {
	} else {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v36 = v23 + (v33 - v34)
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		if base.Ui32(v37) <= base.Ui32(int32(254)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v37)
			v55 = v36 + int32(1)
		} else {
			v43 = int32(255)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v43)
			v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))))
			v46 = int32(8)
			v50 = v45<<(uint(v46)%32) | int32(base.Ui32(v45)>>(uint(v46)%32))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 2))) = uint16(v50)
			v55 = v36 + int32(3)
		}
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
		if v56 == int32(0) {
		} else {
			if v56 == int32(0) {
			} else {
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
				base.MemoryCopy(m, v55, v61, v56)
			}
		}
	}
	return
}
func F__mi_write_part_record(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h, __sv27, __sv27__h, __sv28, __sv28__h, __sv29, __sv29__h, __sv30, __sv30__h, __sv31, __sv31__h, __sv32, __sv32__h, __sv33, __sv33__h, __sv34, __sv34__h, __sv35, __sv35__h, __sv36, __sv36__h, __sv37, __sv37__h, __sv38, __sv38__h, __sv39, __sv39__h, __sv40, __sv40__h, __sv41, __sv41__h, __sv42, __sv42__h, __sv43, __sv43__h, __sv44, __sv44__h, __sv45, __sv45__h, __sv46, __sv46__h, __sv47, __sv47__h, __sv48, __sv48__h, __sv49, __sv49__h, __sv50, __sv50__h, __sv51, __sv51__h, __sv52, __sv52__h, __sv53, __sv53__h, __sv54, __sv54__h, __sv55, __sv55__h, __sv56, __sv56__h, __sv57, __sv57__h, __sv58, __sv58__h, __sv59, __sv59__h, __sv60, __sv60__h, __sv61, __sv61__h, __sv62, __sv62__h, __sv63, __sv63__h, __sv64, __sv64__h, __sv65, __sv65__h, __sv66, __sv66__h, __sv67, __sv67__h, __sv68, __sv68__h, __sv69, __sv69__h, __sv70, __sv70__h, __sv71, __sv71__h, __sv72, __sv72__h, __sv73, __sv73__h, __sv74, __sv74__h, __sv75, __sv75__h, __sv76, __sv76__h, __sv77, __sv77__h, __sv78, __sv78__h, __sv79, __sv79__h, __sv80, __sv80__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h, __sv27, __sv27__h, __sv28, __sv28__h, __sv29, __sv29__h, __sv30, __sv30__h, __sv31, __sv31__h, __sv32, __sv32__h, __sv33, __sv33__h, __sv34, __sv34__h, __sv35, __sv35__h, __sv36, __sv36__h, __sv37, __sv37__h, __sv38, __sv38__h, __sv39, __sv39__h, __sv40, __sv40__h, __sv41, __sv41__h, __sv42, __sv42__h, __sv43, __sv43__h, __sv44, __sv44__h, __sv45, __sv45__h, __sv46, __sv46__h, __sv47, __sv47__h, __sv48, __sv48__h, __sv49, __sv49__h, __sv50, __sv50__h, __sv51, __sv51__h, __sv52, __sv52__h, __sv53, __sv53__h, __sv54, __sv54__h, __sv55, __sv55__h, __sv56, __sv56__h, __sv57, __sv57__h, __sv58, __sv58__h, __sv59, __sv59__h, __sv60, __sv60__h, __sv61, __sv61__h, __sv62, __sv62__h, __sv63, __sv63__h, __sv64, __sv64__h, __sv65, __sv65__h, __sv66, __sv66__h, __sv67, __sv67__h, __sv68, __sv68__h, __sv69, __sv69__h, __sv70, __sv70__h, __sv71, __sv71__h, __sv72, __sv72__h, __sv73, __sv73__h, __sv74, __sv74__h, __sv75, __sv75__h, __sv76, __sv76__h, __sv77, __sv77__h, __sv78, __sv78__h, __sv79, __sv79__h, __sv80, __sv80__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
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
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v123 int32
	_ = v123
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v180 int32
	_ = v180
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v226 int32
	_ = v226
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v282 int32
	_ = v282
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
	var v325 int32
	_ = v325
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v400 int64
	_ = v400
	var v402 int64
	_ = v402
	var v403 int32
	_ = v403
	var v404 int64
	_ = v404
	var v406 int32
	_ = v406
	var v407 int64
	_ = v407
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int64
	_ = v443
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v483 int32
	_ = v483
	var v484 int64
	_ = v484
	var v486 int32
	_ = v486
	var v487 int64
	_ = v487
	var v488 int64
	_ = v488
	var v491 int32
	_ = v491
	var v492 int64
	_ = v492
	var v496 int32
	_ = v496
	var v497 int64
	_ = v497
	var v501 int64
	_ = v501
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v513 int32
	_ = v513
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v542 int32
	_ = v542
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v571 int32
	_ = v571
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v581 int64
	_ = v581
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v593 int32
	_ = v593
	v8 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(160)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v27 = (l2 - v22 - int32(17)) & int32(-4)
	if base.Ui32(v22+int32(48)) < base.Ui32(l2) {
		v32 = v27
	} else {
		v32 = v8
	}
	v33 = l2 - v32
	v36 = int32(65519)
	v40 = base.B2i32(base.Ui32(v36) < base.Ui32(v22)) | base.B2i32(base.Ui32(v36) < base.Ui32(v33))
	if v40 != 0 {
		v41 = int32(4)
	} else {
		v41 = int32(3)
	}
	if v33 == v41+v22 {
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
		if v40 != 0 {
			v47 = int32(2)
		} else {
			v47 = int32(1)
		}
		v48 = v44 + v47
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 1))) = uint8(v48)
		v51 = int32(base.Ui32(v22) >> (uint(int32(8)) % 32))
		if v40 != 0 {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 1))) = uint8(v51)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 83, 1))) = uint8(v22)
			v55 = int32(base.Ui32(v22) >> (uint(int32(16)) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v55)
			v365 = v33
			v368 = v8
			v369 = int32(4)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v51)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 1))) = uint8(v22)
			v365 = v33
			v368 = v8
			v369 = int32(3)
		}
	} else {
		if base.Ui32(v33-v40) < base.Ui32(v22+int32(4)) {
			if l3 != int64(-1) {
				v76 = l3
			} else {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 88, 8)))
				if v68 != int64(-1) {
					v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 546, 1))))
					if v71 == int32(0) {
						v76 = v68
					} else {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 40, 8)))
						v76 = v75
					}
				} else {
					v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 40, 8)))
					v76 = v75
				}
			}
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
			if v77 == int32(0) {
				if base.Ui32(int32(16777213)) <= base.Ui32(v22) {
					v82 = int32(13)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 1))) = uint8(v82)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 1))) = uint8(v22)
					v85 = int32(8)
					v86 = int32(base.Ui32(v22) >> (uint(v85) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 83, 1))) = uint8(v86)
					v88 = int32(16)
					v90 = int32(base.Ui32(v22) >> (uint(v88) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 1))) = uint8(v90)
					v92 = int32(24)
					v93 = int32(base.Ui32(v22) >> (uint(v92) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v93)
					v96 = v33 - v88
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 87, 1))) = uint8(v96)
					v99 = int32(base.Ui32(v96) >> (uint(v85) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 86, 1))) = uint8(v99)
					v102 = int32(base.Ui32(v96) >> (uint(v88) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 85, 1))) = uint8(v102)
					v123 = base.I32_wrap_i64(v76)
					v139 = int32(0)
					__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v76) >> (uint(int64(56)) % 64))))
					__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(48))%64))))
					__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(40))%64))))
					__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(32))%64))))
					__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(4), int32(base.Ui32(v123)>>(uint(v92)%32)))
					__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(5), int32(base.Ui32(v123)>>(uint(v88)%32)))
					__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(6), int32(base.Ui32(v123)>>(uint(v85)%32)))
					__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, int32(7), v123)
					base.Simd_p_v128_store64_lane(m, v20, int32(88), v139, __sv1, __sv1__h)
					v365 = v33
					v368 = v8
					v369 = v88
				} else {
					if v40 != 0 {
						v143 = int32(6)
					} else {
						v143 = int32(5)
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 1))) = uint8(v143)
					v146 = int32(base.Ui32(v22) >> (uint(int32(8)) % 32))
					if v40 != 0 {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 1))) = uint8(v146)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 83, 1))) = uint8(v22)
						v149 = int32(16)
						v150 = int32(base.Ui32(v22) >> (uint(v149) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v150)
						v152 = int32(15)
						v153 = v33 - v152
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 86, 1))) = uint8(v153)
						v155 = int32(8)
						v156 = int32(base.Ui32(v153) >> (uint(v155) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 85, 1))) = uint8(v156)
						v159 = int32(base.Ui32(v153) >> (uint(v149) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 1))) = uint8(v159)
						v180 = base.I32_wrap_i64(v76)
						v196 = int32(0)
						__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v76) >> (uint(int64(56)) % 64))))
						__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(48))%64))))
						__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(40))%64))))
						__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(32))%64))))
						__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(__sv13, __sv13__h, int32(4), int32(base.Ui32(v180)>>(uint(int32(24))%32)))
						__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, int32(5), int32(base.Ui32(v180)>>(uint(v149)%32)))
						__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, int32(6), int32(base.Ui32(v180)>>(uint(v155)%32)))
						__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, int32(7), v180)
						base.Simd_p_v128_store64_lane(m, v20, int32(87), v196, __sv9, __sv9__h)
						v365 = v33
						v368 = v8
						v369 = v152
					} else {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v146)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 1))) = uint8(v22)
						v201 = int32(13)
						v202 = v33 - v201
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 1))) = uint8(v202)
						v204 = int32(8)
						v205 = int32(base.Ui32(v202) >> (uint(v204) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 83, 1))) = uint8(v205)
						v226 = base.I32_wrap_i64(v76)
						v242 = int32(0)
						__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v76) >> (uint(int64(56)) % 64))))
						__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(48))%64))))
						__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(40))%64))))
						__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(32))%64))))
						__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, int32(4), int32(base.Ui32(v226)>>(uint(int32(24))%32)))
						__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, int32(5), int32(base.Ui32(v226)>>(uint(int32(16))%32)))
						__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, int32(6), int32(base.Ui32(v226)>>(uint(v204)%32)))
						__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, int32(7), v226)
						base.Simd_p_v128_store64_lane(m, v20, int32(85), v242, __sv17, __sv17__h)
						v365 = v33
						v368 = v8
						v369 = v201
					}
				}
			} else {
				v245 = int32(12)
				if v40 != 0 {
					v248 = v245
				} else {
					v248 = int32(11)
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 1))) = uint8(v248)
				if v40 != 0 {
					v251 = v33 - int32(12)
					v252 = int32(16)
					v253 = int32(base.Ui32(v251) >> (uint(v252) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v253)
					v255 = int32(8)
					v261 = v251<<(uint(v255)%32) | int32(base.Ui32(v251&int32(65280))>>(uint(v255)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 2))) = uint16(v261)
					v282 = base.I32_wrap_i64(v76)
					v298 = int32(0)
					__sv32, __sv32__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v76) >> (uint(int64(56)) % 64))))
					__sv31, __sv31__h = base.Simd_p_i8x16_replace_lane(__sv32, __sv32__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(48))%64))))
					__sv30, __sv30__h = base.Simd_p_i8x16_replace_lane(__sv31, __sv31__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(40))%64))))
					__sv29, __sv29__h = base.Simd_p_i8x16_replace_lane(__sv30, __sv30__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(32))%64))))
					__sv28, __sv28__h = base.Simd_p_i8x16_replace_lane(__sv29, __sv29__h, int32(4), int32(base.Ui32(v282)>>(uint(int32(24))%32)))
					__sv27, __sv27__h = base.Simd_p_i8x16_replace_lane(__sv28, __sv28__h, int32(5), int32(base.Ui32(v282)>>(uint(v252)%32)))
					__sv26, __sv26__h = base.Simd_p_i8x16_replace_lane(__sv27, __sv27__h, int32(6), int32(base.Ui32(v282)>>(uint(v255)%32)))
					__sv25, __sv25__h = base.Simd_p_i8x16_replace_lane(__sv26, __sv26__h, int32(7), v282)
					base.Simd_p_v128_store64_lane(m, v20, int32(84), v298, __sv25, __sv25__h)
					v365 = v33
					v368 = v8
					v369 = v245
				} else {
					v300 = int32(11)
					v301 = v33 - v300
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 1))) = uint8(v301)
					v303 = int32(8)
					v304 = int32(base.Ui32(v301) >> (uint(v303) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v304)
					v325 = base.I32_wrap_i64(v76)
					v341 = int32(0)
					__sv40, __sv40__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v76) >> (uint(int64(56)) % 64))))
					__sv39, __sv39__h = base.Simd_p_i8x16_replace_lane(__sv40, __sv40__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(48))%64))))
					__sv38, __sv38__h = base.Simd_p_i8x16_replace_lane(__sv39, __sv39__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(40))%64))))
					__sv37, __sv37__h = base.Simd_p_i8x16_replace_lane(__sv38, __sv38__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v76)>>(uint(int64(32))%64))))
					__sv36, __sv36__h = base.Simd_p_i8x16_replace_lane(__sv37, __sv37__h, int32(4), int32(base.Ui32(v325)>>(uint(int32(24))%32)))
					__sv35, __sv35__h = base.Simd_p_i8x16_replace_lane(__sv36, __sv36__h, int32(5), int32(base.Ui32(v325)>>(uint(int32(16))%32)))
					__sv34, __sv34__h = base.Simd_p_i8x16_replace_lane(__sv35, __sv35__h, int32(6), int32(base.Ui32(v325)>>(uint(v303)%32)))
					__sv33, __sv33__h = base.Simd_p_i8x16_replace_lane(__sv34, __sv34__h, int32(7), v325)
					base.Simd_p_v128_store64_lane(m, v20, int32(83), v341, __sv33, __sv33__h)
					v365 = v33
					v368 = v8
					v369 = v300
				}
			}
		} else {
			v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
			v345 = v41 + v344
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 1))) = uint8(v345)
			v348 = int32(base.Ui32(v22) >> (uint(int32(8)) % 32))
			v349 = int32(4)
			v352 = v22 + v40 + v349
			v353 = v33 - v352
			if v40 != 0 {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 1))) = uint8(v348)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 1))) = uint8(v353)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 83, 1))) = uint8(v22)
				v358 = int32(base.Ui32(v22) >> (uint(int32(16)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v358)
				v364 = int32(5)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 83, 1))) = uint8(v353)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 81, 1))) = uint8(v348)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 82, 1))) = uint8(v22)
				v364 = v349
			}
			v365 = v352
			v368 = v353
			v369 = v364
		}
	}
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	if v369 != 0 {
		base.MemoryCopy(m, v372-v369, v20+int32(80), v369)
	} else {
	}
	v378 = v365 + v372 - v369
	if v32 != 0 {
		v381 = int32(20)
	} else {
		v381 = int32(0)
	}
	v382 = v368 + v381
	v383 = int32(0)
	v384 = base.B2i32(v382 == v383)
	if v384 == v383 {
		base.MemoryCopy(m, v20+int32(80), v378, v382)
	} else {
	}
	if v368 != 0 {
		base.MemoryFill(m, v378, int32(0), v368)
	} else {
	}
	if v32 == int32(0) {
		v501 = int64(-1)
		v506 = int32(0)
		v507 = v506 - v369
		v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
		if v508&int32(16) == v506 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
			v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
			v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 628, 4)))
			v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 536, 4)))
			v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
			mBase = m.M
			v561 = m.ExcPending
			if v561 != 0 {
				return int32(0)
			} else {
				if v560 != 0 {
					v593 = int32(1)
					m.G0 = v20 + int32(160)
					return v593
				} else {
					if v384 == int32(0) {
						base.MemoryCopy(m, v378, v20+int32(80), v382)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
					v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
					v577 = int32(0)
					if v32 == v577 {
						v593 = v577
						m.G0 = v20 + int32(160)
						return v593
					} else {
						v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
						v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
						mBase = m.M
						v583 = m.ExcPending
						if v583 != 0 {
							return int32(0)
						} else {
							if v582 == int32(0) {
								v593 = v577
							} else {
								v593 = int32(1)
							}
							m.G0 = v20 + int32(160)
							return v593
						}
					}
				}
			}
		} else {
			v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
			if v513&int32(256) == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
				v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 628, 4)))
				v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 536, 4)))
				v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
				mBase = m.M
				v561 = m.ExcPending
				if v561 != 0 {
					return int32(0)
				} else {
					if v560 != 0 {
						v593 = int32(1)
						m.G0 = v20 + int32(160)
						return v593
					} else {
						if v384 == int32(0) {
							base.MemoryCopy(m, v378, v20+int32(80), v382)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
						v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
						v577 = int32(0)
						if v32 == v577 {
							v593 = v577
							m.G0 = v20 + int32(160)
							return v593
						} else {
							v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
							v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
							mBase = m.M
							v583 = m.ExcPending
							if v583 != 0 {
								return int32(0)
							} else {
								if v582 == int32(0) {
									v593 = v577
								} else {
									v593 = int32(1)
								}
								m.G0 = v20 + int32(160)
								return v593
							}
						}
					}
				}
			} else {
				if v513&int32(2048) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v513 & int32(-2049)
					v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					v528 = F_my_block_write(m, l0+int32(376), v525+v507, v365+v382, l1)
					mBase = m.M
					v529 = m.ExcPending
					if v529 != 0 {
						return int32(0)
					} else {
						if v528 == int32(0) {
							if v384 == int32(0) {
								base.MemoryCopy(m, v378, v20+int32(80), v382)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
							v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
							v577 = int32(0)
							if v32 == v577 {
								v593 = v577
								m.G0 = v20 + int32(160)
								return v593
							} else {
								v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
								v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
								mBase = m.M
								v583 = m.ExcPending
								if v583 != 0 {
									return int32(0)
								} else {
									if v582 == int32(0) {
										v593 = v577
									} else {
										v593 = int32(1)
									}
									m.G0 = v20 + int32(160)
									return v593
								}
							}
						} else {
							v593 = int32(1)
							m.G0 = v20 + int32(160)
							return v593
						}
					}
				} else {
					v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					v533 = v532 + v507
					v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 420, 4)))
					v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
					v536 = v365 + v382
					if base.Ui32(v535+v536) <= base.Ui32(v534) {
						if v536 == int32(0) {
						} else {
							if v536 != 0 {
								base.MemoryCopy(m, v535, v533, v536)
							} else {
							}
							v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4))) = v542 + v536
						}
						if v384 == int32(0) {
							base.MemoryCopy(m, v378, v20+int32(80), v382)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
						v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
						v577 = int32(0)
						if v32 == v577 {
							v593 = v577
							m.G0 = v20 + int32(160)
							return v593
						} else {
							v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
							v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
							mBase = m.M
							v583 = m.ExcPending
							if v583 != 0 {
								return int32(0)
							} else {
								if v582 == int32(0) {
									v593 = v577
								} else {
									v593 = int32(1)
								}
								m.G0 = v20 + int32(160)
								return v593
							}
						}
					} else {
						v547 = F__my_b_write(m, l0+int32(376), v533, v536)
						mBase = m.M
						v548 = m.ExcPending
						if v548 != 0 {
							return int32(0)
						} else {
							if v547 == int32(0) {
								if v384 == int32(0) {
									base.MemoryCopy(m, v378, v20+int32(80), v382)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
								v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
								v577 = int32(0)
								if v32 == v577 {
									v593 = v577
									m.G0 = v20 + int32(160)
									return v593
								} else {
									v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
									v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
									mBase = m.M
									v583 = m.ExcPending
									if v583 != 0 {
										return int32(0)
									} else {
										if v582 == int32(0) {
											v593 = v577
										} else {
											v593 = int32(1)
										}
										m.G0 = v20 + int32(160)
										return v593
									}
								}
							} else {
								v593 = int32(1)
								m.G0 = v20 + int32(160)
								return v593
							}
						}
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 72, 4))) = int32(0)
		v400 = base.I64_extend_i32_u(v365) + (l1 + base.I64_extend_i32_u(v368))
		v402 = v400 + base.I64_extend_i32_u(v32)
		v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v404 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 40, 8)))
		if base.Ui64(v404) <= base.Ui64(v402) {
			v431 = v27
			v432 = v368 + v378
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 3, 1))) = uint8(v431)
			v434 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 1))) = uint8(v434)
			v436 = int32(8)
			v437 = int32(base.Ui32(v431) >> (uint(v436) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 2, 1))) = uint8(v437)
			v439 = int32(16)
			v440 = int32(base.Ui32(v431) >> (uint(v439) % 32))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 1, 1))) = uint8(v440)
			v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 88, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 12, 8))) = int64(-1)
			v465 = base.I32_wrap_i64(v443)
			v468 = int32(4)
			__sv48, __sv48__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v443) >> (uint(int64(56)) % 64))))
			__sv47, __sv47__h = base.Simd_p_i8x16_replace_lane(__sv48, __sv48__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(48))%64))))
			__sv46, __sv46__h = base.Simd_p_i8x16_replace_lane(__sv47, __sv47__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(40))%64))))
			__sv45, __sv45__h = base.Simd_p_i8x16_replace_lane(__sv46, __sv46__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(32))%64))))
			__sv44, __sv44__h = base.Simd_p_i8x16_replace_lane(__sv45, __sv45__h, v468, int32(base.Ui32(v465)>>(uint(int32(24))%32)))
			__sv43, __sv43__h = base.Simd_p_i8x16_replace_lane(__sv44, __sv44__h, int32(5), int32(base.Ui32(v465)>>(uint(v439)%32)))
			__sv42, __sv42__h = base.Simd_p_i8x16_replace_lane(__sv43, __sv43__h, int32(6), int32(base.Ui32(v465)>>(uint(v436)%32)))
			__sv41, __sv41__h = base.Simd_p_i8x16_replace_lane(__sv42, __sv42__h, int32(7), v465)
			base.Simd_p_v128_store64_lane(m, v432, v468, v434, __sv41, __sv41__h)
			v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 88, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 88, 8))) = v400
			v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8)))
			v488 = int64(1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8))) = v487 + v488
			v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v492 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8))) = v492 + base.I64_extend_i32_u(v431)
			v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v497 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 80, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 80, 8))) = v497 + v488
			v501 = v484
			v506 = int32(0)
			v507 = v506 - v369
			v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
			if v508&int32(16) == v506 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
				v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
				v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 628, 4)))
				v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 536, 4)))
				v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
				mBase = m.M
				v561 = m.ExcPending
				if v561 != 0 {
					return int32(0)
				} else {
					if v560 != 0 {
						v593 = int32(1)
						m.G0 = v20 + int32(160)
						return v593
					} else {
						if v384 == int32(0) {
							base.MemoryCopy(m, v378, v20+int32(80), v382)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
						v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
						v577 = int32(0)
						if v32 == v577 {
							v593 = v577
							m.G0 = v20 + int32(160)
							return v593
						} else {
							v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
							v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
							mBase = m.M
							v583 = m.ExcPending
							if v583 != 0 {
								return int32(0)
							} else {
								if v582 == int32(0) {
									v593 = v577
								} else {
									v593 = int32(1)
								}
								m.G0 = v20 + int32(160)
								return v593
							}
						}
					}
				}
			} else {
				v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
				if v513&int32(256) == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
					v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 628, 4)))
					v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 536, 4)))
					v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
					mBase = m.M
					v561 = m.ExcPending
					if v561 != 0 {
						return int32(0)
					} else {
						if v560 != 0 {
							v593 = int32(1)
							m.G0 = v20 + int32(160)
							return v593
						} else {
							if v384 == int32(0) {
								base.MemoryCopy(m, v378, v20+int32(80), v382)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
							v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
							v577 = int32(0)
							if v32 == v577 {
								v593 = v577
								m.G0 = v20 + int32(160)
								return v593
							} else {
								v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
								v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
								mBase = m.M
								v583 = m.ExcPending
								if v583 != 0 {
									return int32(0)
								} else {
									if v582 == int32(0) {
										v593 = v577
									} else {
										v593 = int32(1)
									}
									m.G0 = v20 + int32(160)
									return v593
								}
							}
						}
					}
				} else {
					if v513&int32(2048) != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v513 & int32(-2049)
						v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v528 = F_my_block_write(m, l0+int32(376), v525+v507, v365+v382, l1)
						mBase = m.M
						v529 = m.ExcPending
						if v529 != 0 {
							return int32(0)
						} else {
							if v528 == int32(0) {
								if v384 == int32(0) {
									base.MemoryCopy(m, v378, v20+int32(80), v382)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
								v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
								v577 = int32(0)
								if v32 == v577 {
									v593 = v577
									m.G0 = v20 + int32(160)
									return v593
								} else {
									v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
									v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
									mBase = m.M
									v583 = m.ExcPending
									if v583 != 0 {
										return int32(0)
									} else {
										if v582 == int32(0) {
											v593 = v577
										} else {
											v593 = int32(1)
										}
										m.G0 = v20 + int32(160)
										return v593
									}
								}
							} else {
								v593 = int32(1)
								m.G0 = v20 + int32(160)
								return v593
							}
						}
					} else {
						v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v533 = v532 + v507
						v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 420, 4)))
						v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
						v536 = v365 + v382
						if base.Ui32(v535+v536) <= base.Ui32(v534) {
							if v536 == int32(0) {
							} else {
								if v536 != 0 {
									base.MemoryCopy(m, v535, v533, v536)
								} else {
								}
								v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4))) = v542 + v536
							}
							if v384 == int32(0) {
								base.MemoryCopy(m, v378, v20+int32(80), v382)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
							v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
							v577 = int32(0)
							if v32 == v577 {
								v593 = v577
								m.G0 = v20 + int32(160)
								return v593
							} else {
								v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
								v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
								mBase = m.M
								v583 = m.ExcPending
								if v583 != 0 {
									return int32(0)
								} else {
									if v582 == int32(0) {
										v593 = v577
									} else {
										v593 = int32(1)
									}
									m.G0 = v20 + int32(160)
									return v593
								}
							}
						} else {
							v547 = F__my_b_write(m, l0+int32(376), v533, v536)
							mBase = m.M
							v548 = m.ExcPending
							if v548 != 0 {
								return int32(0)
							} else {
								if v547 == int32(0) {
									if v384 == int32(0) {
										base.MemoryCopy(m, v378, v20+int32(80), v382)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
									v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
									v577 = int32(0)
									if v32 == v577 {
										v593 = v577
										m.G0 = v20 + int32(160)
										return v593
									} else {
										v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
										v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
										mBase = m.M
										v583 = m.ExcPending
										if v583 != 0 {
											return int32(0)
										} else {
											if v582 == int32(0) {
												v593 = v577
											} else {
												v593 = int32(1)
											}
											m.G0 = v20 + int32(160)
											return v593
										}
									}
								} else {
									v593 = int32(1)
									m.G0 = v20 + int32(160)
									return v593
								}
							}
						}
					}
				}
			}
		} else {
			v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v407 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 88, 8)))
			if v407 == int64(-1) {
				v431 = v27
				v432 = v368 + v378
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 3, 1))) = uint8(v431)
				v434 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 1))) = uint8(v434)
				v436 = int32(8)
				v437 = int32(base.Ui32(v431) >> (uint(v436) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 2, 1))) = uint8(v437)
				v439 = int32(16)
				v440 = int32(base.Ui32(v431) >> (uint(v439) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 1, 1))) = uint8(v440)
				v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 88, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 12, 8))) = int64(-1)
				v465 = base.I32_wrap_i64(v443)
				v468 = int32(4)
				__sv56, __sv56__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v443) >> (uint(int64(56)) % 64))))
				__sv55, __sv55__h = base.Simd_p_i8x16_replace_lane(__sv56, __sv56__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(48))%64))))
				__sv54, __sv54__h = base.Simd_p_i8x16_replace_lane(__sv55, __sv55__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(40))%64))))
				__sv53, __sv53__h = base.Simd_p_i8x16_replace_lane(__sv54, __sv54__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(32))%64))))
				__sv52, __sv52__h = base.Simd_p_i8x16_replace_lane(__sv53, __sv53__h, v468, int32(base.Ui32(v465)>>(uint(int32(24))%32)))
				__sv51, __sv51__h = base.Simd_p_i8x16_replace_lane(__sv52, __sv52__h, int32(5), int32(base.Ui32(v465)>>(uint(v439)%32)))
				__sv50, __sv50__h = base.Simd_p_i8x16_replace_lane(__sv51, __sv51__h, int32(6), int32(base.Ui32(v465)>>(uint(v436)%32)))
				__sv49, __sv49__h = base.Simd_p_i8x16_replace_lane(__sv50, __sv50__h, int32(7), v465)
				base.Simd_p_v128_store64_lane(m, v432, v468, v434, __sv49, __sv49__h)
				v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 88, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 88, 8))) = v400
				v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8)))
				v488 = int64(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8))) = v487 + v488
				v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v492 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8))) = v492 + base.I64_extend_i32_u(v431)
				v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v497 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 80, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 80, 8))) = v497 + v488
				v501 = v484
				v506 = int32(0)
				v507 = v506 - v369
				v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
				if v508&int32(16) == v506 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
					v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
					v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 628, 4)))
					v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 536, 4)))
					v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
					mBase = m.M
					v561 = m.ExcPending
					if v561 != 0 {
						return int32(0)
					} else {
						if v560 != 0 {
							v593 = int32(1)
							m.G0 = v20 + int32(160)
							return v593
						} else {
							if v384 == int32(0) {
								base.MemoryCopy(m, v378, v20+int32(80), v382)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
							v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
							v577 = int32(0)
							if v32 == v577 {
								v593 = v577
								m.G0 = v20 + int32(160)
								return v593
							} else {
								v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
								v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
								mBase = m.M
								v583 = m.ExcPending
								if v583 != 0 {
									return int32(0)
								} else {
									if v582 == int32(0) {
										v593 = v577
									} else {
										v593 = int32(1)
									}
									m.G0 = v20 + int32(160)
									return v593
								}
							}
						}
					}
				} else {
					v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
					if v513&int32(256) == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
						v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
						v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 628, 4)))
						v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 536, 4)))
						v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
						mBase = m.M
						v561 = m.ExcPending
						if v561 != 0 {
							return int32(0)
						} else {
							if v560 != 0 {
								v593 = int32(1)
								m.G0 = v20 + int32(160)
								return v593
							} else {
								if v384 == int32(0) {
									base.MemoryCopy(m, v378, v20+int32(80), v382)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
								v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
								v577 = int32(0)
								if v32 == v577 {
									v593 = v577
									m.G0 = v20 + int32(160)
									return v593
								} else {
									v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
									v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
									mBase = m.M
									v583 = m.ExcPending
									if v583 != 0 {
										return int32(0)
									} else {
										if v582 == int32(0) {
											v593 = v577
										} else {
											v593 = int32(1)
										}
										m.G0 = v20 + int32(160)
										return v593
									}
								}
							}
						}
					} else {
						if v513&int32(2048) != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v513 & int32(-2049)
							v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							v528 = F_my_block_write(m, l0+int32(376), v525+v507, v365+v382, l1)
							mBase = m.M
							v529 = m.ExcPending
							if v529 != 0 {
								return int32(0)
							} else {
								if v528 == int32(0) {
									if v384 == int32(0) {
										base.MemoryCopy(m, v378, v20+int32(80), v382)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
									v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
									v577 = int32(0)
									if v32 == v577 {
										v593 = v577
										m.G0 = v20 + int32(160)
										return v593
									} else {
										v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
										v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
										mBase = m.M
										v583 = m.ExcPending
										if v583 != 0 {
											return int32(0)
										} else {
											if v582 == int32(0) {
												v593 = v577
											} else {
												v593 = int32(1)
											}
											m.G0 = v20 + int32(160)
											return v593
										}
									}
								} else {
									v593 = int32(1)
									m.G0 = v20 + int32(160)
									return v593
								}
							}
						} else {
							v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							v533 = v532 + v507
							v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 420, 4)))
							v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
							v536 = v365 + v382
							if base.Ui32(v535+v536) <= base.Ui32(v534) {
								if v536 == int32(0) {
								} else {
									if v536 != 0 {
										base.MemoryCopy(m, v535, v533, v536)
									} else {
									}
									v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4))) = v542 + v536
								}
								if v384 == int32(0) {
									base.MemoryCopy(m, v378, v20+int32(80), v382)
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
								v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
								v577 = int32(0)
								if v32 == v577 {
									v593 = v577
									m.G0 = v20 + int32(160)
									return v593
								} else {
									v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
									v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
									mBase = m.M
									v583 = m.ExcPending
									if v583 != 0 {
										return int32(0)
									} else {
										if v582 == int32(0) {
											v593 = v577
										} else {
											v593 = int32(1)
										}
										m.G0 = v20 + int32(160)
										return v593
									}
								}
							} else {
								v547 = F__my_b_write(m, l0+int32(376), v533, v536)
								mBase = m.M
								v548 = m.ExcPending
								if v548 != 0 {
									return int32(0)
								} else {
									if v547 == int32(0) {
										if v384 == int32(0) {
											base.MemoryCopy(m, v378, v20+int32(80), v382)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
										v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
										v577 = int32(0)
										if v32 == v577 {
											v593 = v577
											m.G0 = v20 + int32(160)
											return v593
										} else {
											v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
											v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
											mBase = m.M
											v583 = m.ExcPending
											if v583 != 0 {
												return int32(0)
											} else {
												if v582 == int32(0) {
													v593 = v577
												} else {
													v593 = int32(1)
												}
												m.G0 = v20 + int32(160)
												return v593
											}
										}
									} else {
										v593 = int32(1)
										m.G0 = v20 + int32(160)
										return v593
									}
								}
							}
						}
					}
				}
			} else {
				v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
				v413 = F__mi_get_block_info(m, v20+int32(8), v412, v402)
				mBase = m.M
				v416 = m.ExcPending
				if v416 != 0 {
					return int32(0)
				} else {
					if v413&int32(4) == int32(0) {
						v431 = v27
						v432 = v368 + v378
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 3, 1))) = uint8(v431)
						v434 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 1))) = uint8(v434)
						v436 = int32(8)
						v437 = int32(base.Ui32(v431) >> (uint(v436) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 2, 1))) = uint8(v437)
						v439 = int32(16)
						v440 = int32(base.Ui32(v431) >> (uint(v439) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 1, 1))) = uint8(v440)
						v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 88, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 12, 8))) = int64(-1)
						v465 = base.I32_wrap_i64(v443)
						v468 = int32(4)
						__sv64, __sv64__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v443) >> (uint(int64(56)) % 64))))
						__sv63, __sv63__h = base.Simd_p_i8x16_replace_lane(__sv64, __sv64__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(48))%64))))
						__sv62, __sv62__h = base.Simd_p_i8x16_replace_lane(__sv63, __sv63__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(40))%64))))
						__sv61, __sv61__h = base.Simd_p_i8x16_replace_lane(__sv62, __sv62__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(32))%64))))
						__sv60, __sv60__h = base.Simd_p_i8x16_replace_lane(__sv61, __sv61__h, v468, int32(base.Ui32(v465)>>(uint(int32(24))%32)))
						__sv59, __sv59__h = base.Simd_p_i8x16_replace_lane(__sv60, __sv60__h, int32(5), int32(base.Ui32(v465)>>(uint(v439)%32)))
						__sv58, __sv58__h = base.Simd_p_i8x16_replace_lane(__sv59, __sv59__h, int32(6), int32(base.Ui32(v465)>>(uint(v436)%32)))
						__sv57, __sv57__h = base.Simd_p_i8x16_replace_lane(__sv58, __sv58__h, int32(7), v465)
						base.Simd_p_v128_store64_lane(m, v432, v468, v434, __sv57, __sv57__h)
						v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 88, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 88, 8))) = v400
						v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8)))
						v488 = int64(1)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8))) = v487 + v488
						v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v492 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8))) = v492 + base.I64_extend_i32_u(v431)
						v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v497 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 80, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 80, 8))) = v497 + v488
						v501 = v484
						v506 = int32(0)
						v507 = v506 - v369
						v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
						if v508&int32(16) == v506 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
							v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
							v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 628, 4)))
							v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 536, 4)))
							v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
							mBase = m.M
							v561 = m.ExcPending
							if v561 != 0 {
								return int32(0)
							} else {
								if v560 != 0 {
									v593 = int32(1)
									m.G0 = v20 + int32(160)
									return v593
								} else {
									if v384 == int32(0) {
										base.MemoryCopy(m, v378, v20+int32(80), v382)
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
									v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
									v577 = int32(0)
									if v32 == v577 {
										v593 = v577
										m.G0 = v20 + int32(160)
										return v593
									} else {
										v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
										v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
										mBase = m.M
										v583 = m.ExcPending
										if v583 != 0 {
											return int32(0)
										} else {
											if v582 == int32(0) {
												v593 = v577
											} else {
												v593 = int32(1)
											}
											m.G0 = v20 + int32(160)
											return v593
										}
									}
								}
							}
						} else {
							v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
							if v513&int32(256) == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
								v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 628, 4)))
								v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 536, 4)))
								v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
								mBase = m.M
								v561 = m.ExcPending
								if v561 != 0 {
									return int32(0)
								} else {
									if v560 != 0 {
										v593 = int32(1)
										m.G0 = v20 + int32(160)
										return v593
									} else {
										if v384 == int32(0) {
											base.MemoryCopy(m, v378, v20+int32(80), v382)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
										v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
										v577 = int32(0)
										if v32 == v577 {
											v593 = v577
											m.G0 = v20 + int32(160)
											return v593
										} else {
											v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
											v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
											mBase = m.M
											v583 = m.ExcPending
											if v583 != 0 {
												return int32(0)
											} else {
												if v582 == int32(0) {
													v593 = v577
												} else {
													v593 = int32(1)
												}
												m.G0 = v20 + int32(160)
												return v593
											}
										}
									}
								}
							} else {
								if v513&int32(2048) != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v513 & int32(-2049)
									v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
									v528 = F_my_block_write(m, l0+int32(376), v525+v507, v365+v382, l1)
									mBase = m.M
									v529 = m.ExcPending
									if v529 != 0 {
										return int32(0)
									} else {
										if v528 == int32(0) {
											if v384 == int32(0) {
												base.MemoryCopy(m, v378, v20+int32(80), v382)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
											v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
											v577 = int32(0)
											if v32 == v577 {
												v593 = v577
												m.G0 = v20 + int32(160)
												return v593
											} else {
												v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
												v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
												mBase = m.M
												v583 = m.ExcPending
												if v583 != 0 {
													return int32(0)
												} else {
													if v582 == int32(0) {
														v593 = v577
													} else {
														v593 = int32(1)
													}
													m.G0 = v20 + int32(160)
													return v593
												}
											}
										} else {
											v593 = int32(1)
											m.G0 = v20 + int32(160)
											return v593
										}
									}
								} else {
									v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
									v533 = v532 + v507
									v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 420, 4)))
									v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
									v536 = v365 + v382
									if base.Ui32(v535+v536) <= base.Ui32(v534) {
										if v536 == int32(0) {
										} else {
											if v536 != 0 {
												base.MemoryCopy(m, v535, v533, v536)
											} else {
											}
											v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4))) = v542 + v536
										}
										if v384 == int32(0) {
											base.MemoryCopy(m, v378, v20+int32(80), v382)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
										v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
										v577 = int32(0)
										if v32 == v577 {
											v593 = v577
											m.G0 = v20 + int32(160)
											return v593
										} else {
											v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
											v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
											mBase = m.M
											v583 = m.ExcPending
											if v583 != 0 {
												return int32(0)
											} else {
												if v582 == int32(0) {
													v593 = v577
												} else {
													v593 = int32(1)
												}
												m.G0 = v20 + int32(160)
												return v593
											}
										}
									} else {
										v547 = F__my_b_write(m, l0+int32(376), v533, v536)
										mBase = m.M
										v548 = m.ExcPending
										if v548 != 0 {
											return int32(0)
										} else {
											if v547 == int32(0) {
												if v384 == int32(0) {
													base.MemoryCopy(m, v378, v20+int32(80), v382)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
												v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
												v577 = int32(0)
												if v32 == v577 {
													v593 = v577
													m.G0 = v20 + int32(160)
													return v593
												} else {
													v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
													v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
													mBase = m.M
													v583 = m.ExcPending
													if v583 != 0 {
														return int32(0)
													} else {
														if v582 == int32(0) {
															v593 = v577
														} else {
															v593 = int32(1)
														}
														m.G0 = v20 + int32(160)
														return v593
													}
												}
											} else {
												v593 = int32(1)
												m.G0 = v20 + int32(160)
												return v593
											}
										}
									}
								}
							}
						}
					} else {
						v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
						if base.Ui32(int32(16777211)) < base.Ui32(v421+v32) {
							v431 = v27
							v432 = v368 + v378
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 3, 1))) = uint8(v431)
							v434 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 1))) = uint8(v434)
							v436 = int32(8)
							v437 = int32(base.Ui32(v431) >> (uint(v436) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 2, 1))) = uint8(v437)
							v439 = int32(16)
							v440 = int32(base.Ui32(v431) >> (uint(v439) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 1, 1))) = uint8(v440)
							v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 88, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 12, 8))) = int64(-1)
							v465 = base.I32_wrap_i64(v443)
							v468 = int32(4)
							__sv72, __sv72__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v443) >> (uint(int64(56)) % 64))))
							__sv71, __sv71__h = base.Simd_p_i8x16_replace_lane(__sv72, __sv72__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(48))%64))))
							__sv70, __sv70__h = base.Simd_p_i8x16_replace_lane(__sv71, __sv71__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(40))%64))))
							__sv69, __sv69__h = base.Simd_p_i8x16_replace_lane(__sv70, __sv70__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(32))%64))))
							__sv68, __sv68__h = base.Simd_p_i8x16_replace_lane(__sv69, __sv69__h, v468, int32(base.Ui32(v465)>>(uint(int32(24))%32)))
							__sv67, __sv67__h = base.Simd_p_i8x16_replace_lane(__sv68, __sv68__h, int32(5), int32(base.Ui32(v465)>>(uint(v439)%32)))
							__sv66, __sv66__h = base.Simd_p_i8x16_replace_lane(__sv67, __sv67__h, int32(6), int32(base.Ui32(v465)>>(uint(v436)%32)))
							__sv65, __sv65__h = base.Simd_p_i8x16_replace_lane(__sv66, __sv66__h, int32(7), v465)
							base.Simd_p_v128_store64_lane(m, v432, v468, v434, __sv65, __sv65__h)
							v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 88, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 88, 8))) = v400
							v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8)))
							v488 = int64(1)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8))) = v487 + v488
							v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v492 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8))) = v492 + base.I64_extend_i32_u(v431)
							v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v497 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 80, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 80, 8))) = v497 + v488
							v501 = v484
							v506 = int32(0)
							v507 = v506 - v369
							v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
							if v508&int32(16) == v506 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
								v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
								v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 628, 4)))
								v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 536, 4)))
								v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
								mBase = m.M
								v561 = m.ExcPending
								if v561 != 0 {
									return int32(0)
								} else {
									if v560 != 0 {
										v593 = int32(1)
										m.G0 = v20 + int32(160)
										return v593
									} else {
										if v384 == int32(0) {
											base.MemoryCopy(m, v378, v20+int32(80), v382)
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
										v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
										v577 = int32(0)
										if v32 == v577 {
											v593 = v577
											m.G0 = v20 + int32(160)
											return v593
										} else {
											v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
											v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
											mBase = m.M
											v583 = m.ExcPending
											if v583 != 0 {
												return int32(0)
											} else {
												if v582 == int32(0) {
													v593 = v577
												} else {
													v593 = int32(1)
												}
												m.G0 = v20 + int32(160)
												return v593
											}
										}
									}
								}
							} else {
								v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
								if v513&int32(256) == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
									v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
									v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 628, 4)))
									v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 536, 4)))
									v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
									mBase = m.M
									v561 = m.ExcPending
									if v561 != 0 {
										return int32(0)
									} else {
										if v560 != 0 {
											v593 = int32(1)
											m.G0 = v20 + int32(160)
											return v593
										} else {
											if v384 == int32(0) {
												base.MemoryCopy(m, v378, v20+int32(80), v382)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
											v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
											v577 = int32(0)
											if v32 == v577 {
												v593 = v577
												m.G0 = v20 + int32(160)
												return v593
											} else {
												v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
												v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
												mBase = m.M
												v583 = m.ExcPending
												if v583 != 0 {
													return int32(0)
												} else {
													if v582 == int32(0) {
														v593 = v577
													} else {
														v593 = int32(1)
													}
													m.G0 = v20 + int32(160)
													return v593
												}
											}
										}
									}
								} else {
									if v513&int32(2048) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v513 & int32(-2049)
										v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
										v528 = F_my_block_write(m, l0+int32(376), v525+v507, v365+v382, l1)
										mBase = m.M
										v529 = m.ExcPending
										if v529 != 0 {
											return int32(0)
										} else {
											if v528 == int32(0) {
												if v384 == int32(0) {
													base.MemoryCopy(m, v378, v20+int32(80), v382)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
												v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
												v577 = int32(0)
												if v32 == v577 {
													v593 = v577
													m.G0 = v20 + int32(160)
													return v593
												} else {
													v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
													v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
													mBase = m.M
													v583 = m.ExcPending
													if v583 != 0 {
														return int32(0)
													} else {
														if v582 == int32(0) {
															v593 = v577
														} else {
															v593 = int32(1)
														}
														m.G0 = v20 + int32(160)
														return v593
													}
												}
											} else {
												v593 = int32(1)
												m.G0 = v20 + int32(160)
												return v593
											}
										}
									} else {
										v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
										v533 = v532 + v507
										v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 420, 4)))
										v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
										v536 = v365 + v382
										if base.Ui32(v535+v536) <= base.Ui32(v534) {
											if v536 == int32(0) {
											} else {
												if v536 != 0 {
													base.MemoryCopy(m, v535, v533, v536)
												} else {
												}
												v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4))) = v542 + v536
											}
											if v384 == int32(0) {
												base.MemoryCopy(m, v378, v20+int32(80), v382)
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
											v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
											v577 = int32(0)
											if v32 == v577 {
												v593 = v577
												m.G0 = v20 + int32(160)
												return v593
											} else {
												v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
												v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
												mBase = m.M
												v583 = m.ExcPending
												if v583 != 0 {
													return int32(0)
												} else {
													if v582 == int32(0) {
														v593 = v577
													} else {
														v593 = int32(1)
													}
													m.G0 = v20 + int32(160)
													return v593
												}
											}
										} else {
											v547 = F__my_b_write(m, l0+int32(376), v533, v536)
											mBase = m.M
											v548 = m.ExcPending
											if v548 != 0 {
												return int32(0)
											} else {
												if v547 == int32(0) {
													if v384 == int32(0) {
														base.MemoryCopy(m, v378, v20+int32(80), v382)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
													v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
													v577 = int32(0)
													if v32 == v577 {
														v593 = v577
														m.G0 = v20 + int32(160)
														return v593
													} else {
														v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
														v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
														mBase = m.M
														v583 = m.ExcPending
														if v583 != 0 {
															return int32(0)
														} else {
															if v582 == int32(0) {
																v593 = v577
															} else {
																v593 = int32(1)
															}
															m.G0 = v20 + int32(160)
															return v593
														}
													}
												} else {
													v593 = int32(1)
													m.G0 = v20 + int32(160)
													return v593
												}
											}
										}
									}
								}
							}
						} else {
							v427 = F_unlink_deleted_block_1(m, l0, v20+int32(8))
							mBase = m.M
							v428 = m.ExcPending
							if v428 != 0 {
								return int32(0)
							} else {
								if v427 != 0 {
									v593 = int32(1)
									m.G0 = v20 + int32(160)
									return v593
								} else {
									v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 36, 4)))
									v431 = v429 + v32
									v432 = v368 + v378
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 3, 1))) = uint8(v431)
									v434 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 1))) = uint8(v434)
									v436 = int32(8)
									v437 = int32(base.Ui32(v431) >> (uint(v436) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 2, 1))) = uint8(v437)
									v439 = int32(16)
									v440 = int32(base.Ui32(v431) >> (uint(v439) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 1, 1))) = uint8(v440)
									v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 88, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 12, 8))) = int64(-1)
									v465 = base.I32_wrap_i64(v443)
									v468 = int32(4)
									__sv80, __sv80__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v443) >> (uint(int64(56)) % 64))))
									__sv79, __sv79__h = base.Simd_p_i8x16_replace_lane(__sv80, __sv80__h, int32(1), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(48))%64))))
									__sv78, __sv78__h = base.Simd_p_i8x16_replace_lane(__sv79, __sv79__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(40))%64))))
									__sv77, __sv77__h = base.Simd_p_i8x16_replace_lane(__sv78, __sv78__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v443)>>(uint(int64(32))%64))))
									__sv76, __sv76__h = base.Simd_p_i8x16_replace_lane(__sv77, __sv77__h, v468, int32(base.Ui32(v465)>>(uint(int32(24))%32)))
									__sv75, __sv75__h = base.Simd_p_i8x16_replace_lane(__sv76, __sv76__h, int32(5), int32(base.Ui32(v465)>>(uint(v439)%32)))
									__sv74, __sv74__h = base.Simd_p_i8x16_replace_lane(__sv75, __sv75__h, int32(6), int32(base.Ui32(v465)>>(uint(v436)%32)))
									__sv73, __sv73__h = base.Simd_p_i8x16_replace_lane(__sv74, __sv74__h, int32(7), v465)
									base.Simd_p_v128_store64_lane(m, v432, v468, v434, __sv73, __sv73__h)
									v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v484 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 88, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 88, 8))) = v400
									v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8)))
									v488 = int64(1)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 8, 8))) = v487 + v488
									v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									v492 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 16, 8))) = v492 + base.I64_extend_i32_u(v431)
									v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v497 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 80, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 80, 8))) = v497 + v488
									v501 = v484
									v506 = int32(0)
									v507 = v506 - v369
									v508 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
									if v508&int32(16) == v506 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
										v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
										v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 628, 4)))
										v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 536, 4)))
										v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
										mBase = m.M
										v561 = m.ExcPending
										if v561 != 0 {
											return int32(0)
										} else {
											if v560 != 0 {
												v593 = int32(1)
												m.G0 = v20 + int32(160)
												return v593
											} else {
												if v384 == int32(0) {
													base.MemoryCopy(m, v378, v20+int32(80), v382)
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
												v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
												v577 = int32(0)
												if v32 == v577 {
													v593 = v577
													m.G0 = v20 + int32(160)
													return v593
												} else {
													v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
													v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
													mBase = m.M
													v583 = m.ExcPending
													if v583 != 0 {
														return int32(0)
													} else {
														if v582 == int32(0) {
															v593 = v577
														} else {
															v593 = int32(1)
														}
														m.G0 = v20 + int32(160)
														return v593
													}
												}
											}
										}
									} else {
										v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
										if v513&int32(256) == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
											v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
											v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 628, 4)))
											v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 536, 4)))
											v560 = m.T0[v559].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v554+v507, v365+v382, l1, v558)
											mBase = m.M
											v561 = m.ExcPending
											if v561 != 0 {
												return int32(0)
											} else {
												if v560 != 0 {
													v593 = int32(1)
													m.G0 = v20 + int32(160)
													return v593
												} else {
													if v384 == int32(0) {
														base.MemoryCopy(m, v378, v20+int32(80), v382)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
													v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
													v577 = int32(0)
													if v32 == v577 {
														v593 = v577
														m.G0 = v20 + int32(160)
														return v593
													} else {
														v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
														v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
														mBase = m.M
														v583 = m.ExcPending
														if v583 != 0 {
															return int32(0)
														} else {
															if v582 == int32(0) {
																v593 = v577
															} else {
																v593 = int32(1)
															}
															m.G0 = v20 + int32(160)
															return v593
														}
													}
												}
											}
										} else {
											if v513&int32(2048) != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v513 & int32(-2049)
												v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
												v528 = F_my_block_write(m, l0+int32(376), v525+v507, v365+v382, l1)
												mBase = m.M
												v529 = m.ExcPending
												if v529 != 0 {
													return int32(0)
												} else {
													if v528 == int32(0) {
														if v384 == int32(0) {
															base.MemoryCopy(m, v378, v20+int32(80), v382)
														} else {
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
														v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
														v577 = int32(0)
														if v32 == v577 {
															v593 = v577
															m.G0 = v20 + int32(160)
															return v593
														} else {
															v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
															v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
															v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
															mBase = m.M
															v583 = m.ExcPending
															if v583 != 0 {
																return int32(0)
															} else {
																if v582 == int32(0) {
																	v593 = v577
																} else {
																	v593 = int32(1)
																}
																m.G0 = v20 + int32(160)
																return v593
															}
														}
													} else {
														v593 = int32(1)
														m.G0 = v20 + int32(160)
														return v593
													}
												}
											} else {
												v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
												v533 = v532 + v507
												v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 420, 4)))
												v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
												v536 = v365 + v382
												if base.Ui32(v535+v536) <= base.Ui32(v534) {
													if v536 == int32(0) {
													} else {
														if v536 != 0 {
															base.MemoryCopy(m, v535, v533, v536)
														} else {
														}
														v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4))) = v542 + v536
													}
													if v384 == int32(0) {
														base.MemoryCopy(m, v378, v20+int32(80), v382)
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
													v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
													v577 = int32(0)
													if v32 == v577 {
														v593 = v577
														m.G0 = v20 + int32(160)
														return v593
													} else {
														v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
														v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
														v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
														mBase = m.M
														v583 = m.ExcPending
														if v583 != 0 {
															return int32(0)
														} else {
															if v582 == int32(0) {
																v593 = v577
															} else {
																v593 = int32(1)
															}
															m.G0 = v20 + int32(160)
															return v593
														}
													}
												} else {
													v547 = F__my_b_write(m, l0+int32(376), v533, v536)
													mBase = m.M
													v548 = m.ExcPending
													if v548 != 0 {
														return int32(0)
													} else {
														if v547 == int32(0) {
															if v384 == int32(0) {
																base.MemoryCopy(m, v378, v20+int32(80), v382)
															} else {
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v378
															v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v571 + (v369 - v365)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(6)
															v577 = int32(0)
															if v32 == v577 {
																v593 = v577
																m.G0 = v20 + int32(160)
																return v593
															} else {
																v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
																v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 88, 8)))
																v582 = F_update_backward_delete_link_1(m, l0, v501, v581)
																mBase = m.M
																v583 = m.ExcPending
																if v583 != 0 {
																	return int32(0)
																} else {
																	if v582 == int32(0) {
																		v593 = v577
																	} else {
																		v593 = int32(1)
																	}
																	m.G0 = v20 + int32(160)
																	return v593
																}
															}
														} else {
															v593 = int32(1)
															m.G0 = v20 + int32(160)
															return v593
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
		}
	}
}
func F_mi_assign_to_key_cache(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v183 int32
	_ = v183
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 472, 4)))
	if l1 == v10 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v15 = v10 + int32(76)
	v16 = F___pthread_mutex_lock(m, v15)
	mBase = m.M
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 592, 4)))
	v19 = v9 + int32(480)
	v21 = F_flush_key_blocks(m, v10, v17, v19, int32(1))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v49 = F___pthread_mutex_unlock(m, v15)
	mBase = m.M
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 592, 4)))
	v52 = F_flush_key_blocks(m, l1, v50, v19, int32(1))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L5
	} else {
		goto L13
	}
L5:
	;
	return int32(0)
L6:
	;
	if v21 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v47 = int32(0)
	goto L4
L8:
	;
	goto L9
L9:
	;
	v28 = m.G1
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(368))), 0, 4)))
	goto L10
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 464, 4)))
	F_mi_report_error(m, int32(126), v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 200, 1))))
	v41 = v39 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 200, 1))) = uint8(v41)
	F__mi_report_crashed(m, l0, int32(8707058), int32(87))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v47 = v32
	goto L4
L13:
	;
	v55 = v9 + int32(764)
	v56 = F___pthread_mutex_lock(m, v55)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 480, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 472, 4))) = l1
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 456, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 584, 4)))
	v63 = int32(18997560)
	v66 = F___pthread_rwlock_trywrlock(m, v63)
	mBase = m.M
	if v66 != int32(10) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	if v326 != 0 {
		goto L118
	} else {
		goto L119
	}
L15:
	;
	v133 = F_my_hash_search(m, int32(18997596), v60, v61)
	mBase = m.M
	v134 = m.ExcPending
	if v134 != 0 {
		goto L5
	} else {
		goto L40
	}
L16:
	;
	goto L15
L17:
	;
	v71 = int32(-100)
	goto L18
L18:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997560, 0, 4)))
	if v73 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v86 = F___pthread_rwlock_trywrlock(m, v63)
	mBase = m.M
	if v86 != int32(10) {
		goto L16
	} else {
		goto L26
	}
L20:
	;
	goto L19
L21:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997560, 4, 4)))
	if v76 != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v77 = base.AtomicFence(m)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997560, 0, 4)))
	if v78 == int32(0) {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997560, 4, 4)))
	if v81 != 0 {
		goto L20
	} else {
		goto L24
	}
L24:
	;
	v82 = base.AtomicFence(m)
	v84 = v71 + int32(2)
	if v84 != 0 {
		v71 = v84
		goto L18
	} else {
		goto L25
	}
L25:
	;
	goto L20
L26:
	;
	goto L27
L27:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997560, 0, 4)))
	if v92 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L16
L29:
	;
	v126 = F___pthread_rwlock_trywrlock(m, v63)
	mBase = m.M
	if v126 == int32(10) {
		goto L27
	} else {
		goto L39
	}
L30:
	;
	goto L31
L31:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997560, 4, 4)))
	v102 = base.AtomicRmwCmpxchg32(m, v63, int32(4), v98, v98+int32(1))
	if v98 != v102 {
		goto L31
	} else {
		goto L33
	}
L32:
	;
	v105 = v92 | int32(-2147483648)
	v107 = base.AtomicRmwCmpxchg32(m, v63, int32(0), v92, v105)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997560, 8, 4)))
	v109 = F___timedwait(m, v63, v105)
	mBase = m.M
	goto L34
L33:
	;
	goto L32
L34:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997560, 4, 4)))
	v117 = base.AtomicRmwCmpxchg32(m, v63, int32(4), v113, v113-int32(1))
	if v113 != v117 {
		goto L34
	} else {
		goto L36
	}
L35:
	;
	if v109 == int32(0) {
		goto L29
	} else {
		goto L37
	}
L36:
	;
	goto L35
L37:
	;
	if v109 != int32(27) {
		goto L16
	} else {
		goto L38
	}
L38:
	;
	goto L29
L39:
	;
	goto L28
L40:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997660, 0, 4)))
	if v136 == l1 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v288 = int32(18997560)
	goto L106
L42:
	;
	if v133 == int32(0) {
		v286 = int32(0)
		goto L41
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	if v133 != 0 {
		goto L63
	} else {
		goto L64
	}
L45:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 16, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = v141
	if v141 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 16, 4))) = v143
	goto L48
L47:
	;
	goto L48
L48:
	;
	v146 = F_my_hash_delete(m, int32(18997596), v133)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L5
	} else {
		goto L49
	}
L49:
	;
	v148 = int32(18997560)
	goto L51
L50:
	;
	v326 = int32(0)
	goto L14
L51:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997560, 4, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997560, 0, 4)))
	v160 = int32(1)
	v164 = v159 & int32(2147483647)
	if v164 != v160 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	if v171 != 0 {
		goto L60
	} else {
		goto L61
	}
L53:
	;
	v167 = v159 - v160
	goto L55
L54:
	;
	v167 = int32(0)
	goto L55
L55:
	;
	if v164 != int32(2147483647) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v171 = v167
	goto L58
L57:
	;
	v171 = int32(0)
	goto L58
L58:
	;
	v173 = base.AtomicRmwCmpxchg32(m, v148, int32(0), v159, v171)
	if v173 != v159 {
		goto L51
	} else {
		goto L59
	}
L59:
	;
	goto L52
L60:
	;
	goto L50
L61:
	;
	v175 = int32(0)
	if base.B2i32(v158 == v175)&base.B2i32(v175 <= v159) != 0 {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	F___wasilibc_futex_wake_wasix(m, v148, v164)
	mBase = m.M
	goto L60
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 8, 4))) = l1
	v183 = int32(18997560)
	goto L67
L64:
	;
	goto L65
L65:
	;
	v217 = int32(1)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893396, 0, 4)))
	v223 = F_my_malloc(m, v61+int32(20), int32(16))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L5
	} else {
		goto L79
	}
L66:
	;
	v326 = int32(0)
	goto L14
L67:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997560, 4, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997560, 0, 4)))
	v195 = int32(1)
	v199 = v194 & int32(2147483647)
	if v199 != v195 {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if v206 != 0 {
		goto L76
	} else {
		goto L77
	}
L69:
	;
	v202 = v194 - v195
	goto L71
L70:
	;
	v202 = int32(0)
	goto L71
L71:
	;
	if v199 != int32(2147483647) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v206 = v202
	goto L74
L73:
	;
	v206 = int32(0)
	goto L74
L74:
	;
	v208 = base.AtomicRmwCmpxchg32(m, v183, int32(0), v194, v206)
	if v208 != v194 {
		goto L67
	} else {
		goto L75
	}
L75:
	;
	goto L68
L76:
	;
	goto L66
L77:
	;
	v210 = int32(0)
	if base.B2i32(v193 == v210)&base.B2i32(v210 <= v194) != 0 {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	F___wasilibc_futex_wake_wasix(m, v183, v199)
	mBase = m.M
	goto L76
L79:
	;
	if v223 == int32(0) {
		v286 = v217
		goto L41
	} else {
		goto L80
	}
L80:
	;
	v228 = v223 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))) = v228
	if v61 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	base.MemoryCopy(m, v228, v60, v61)
	goto L83
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 4, 4))) = v61
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997664, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 12, 4))) = v234
	if v234 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 16, 4))) = v223 + int32(12)
	goto L86
L85:
	;
	goto L86
L86:
	;
	v239 = int32(18997664)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 16, 4))) = v239
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997664, 0, 4))) = v223
	v244 = F_my_hash_insert(m, int32(18997596), v223)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L5
	} else {
		goto L87
	}
L87:
	;
	if v244 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v248 = int32(18997560)
	goto L92
L89:
	;
	goto L90
L90:
	;
	F_my_free(m, v223)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L5
	} else {
		goto L104
	}
L91:
	;
	v326 = int32(0)
	goto L14
L92:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997560, 4, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997560, 0, 4)))
	v260 = int32(1)
	v264 = v259 & int32(2147483647)
	if v264 != v260 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	if v271 != 0 {
		goto L101
	} else {
		goto L102
	}
L94:
	;
	v267 = v259 - v260
	goto L96
L95:
	;
	v267 = int32(0)
	goto L96
L96:
	;
	if v264 != int32(2147483647) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v271 = v267
	goto L99
L98:
	;
	v271 = int32(0)
	goto L99
L99:
	;
	v273 = base.AtomicRmwCmpxchg32(m, v248, int32(0), v259, v271)
	if v273 != v259 {
		goto L92
	} else {
		goto L100
	}
L100:
	;
	goto L93
L101:
	;
	goto L91
L102:
	;
	v275 = int32(0)
	if base.B2i32(v258 == v275)&base.B2i32(v275 <= v259) != 0 {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	F___wasilibc_futex_wake_wasix(m, v248, v264)
	mBase = m.M
	goto L101
L104:
	;
	v286 = v217
	goto L41
L105:
	;
	v326 = v286
	goto L14
L106:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997560, 4, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997560, 0, 4)))
	v300 = int32(1)
	v304 = v299 & int32(2147483647)
	if v304 != v300 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	if v311 != 0 {
		goto L115
	} else {
		goto L116
	}
L108:
	;
	v307 = v299 - v300
	goto L110
L109:
	;
	v307 = int32(0)
	goto L110
L110:
	;
	if v304 != int32(2147483647) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v311 = v307
	goto L113
L112:
	;
	v311 = int32(0)
	goto L113
L113:
	;
	v313 = base.AtomicRmwCmpxchg32(m, v288, int32(0), v299, v311)
	if v313 != v299 {
		goto L106
	} else {
		goto L114
	}
L114:
	;
	goto L107
L115:
	;
	goto L105
L116:
	;
	v315 = int32(0)
	if base.B2i32(v298 == v315)&base.B2i32(v315 <= v299) != 0 {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	F___wasilibc_futex_wake_wasix(m, v288, v304)
	mBase = m.M
	goto L115
L118:
	;
	v327 = m.G1
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327+int32(368))), 0, 4)))
	goto L121
L119:
	;
	v332 = v47
	goto L120
L120:
	;
	v333 = F___pthread_mutex_unlock(m, v55)
	mBase = m.M
	return v332
L121:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4)))
	v332 = v331
	goto L120
}
func F_mi_check_index_tuple_real(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	v5 = F__mi_put_key_in_record(m, l0, l1, int32(0), l2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 != 0 {
			v9 = int32(126)
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 464, 4)))
			F_mi_report_error(m, v9, v12)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				v39 = v9
				v40 = int32(-1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
				v43 = m.G1
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v39
				v49 = v40
				return v49
			}
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 552, 4)))
			if v16 == int32(0) {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
				if v27 == int32(0) {
					return int32(1)
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4)))
					v33 = m.T0[v27].(func(*base.Module, int32) int32)(m, v32)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						if v33 != int32(2) {
							v49 = v33
						} else {
							v39 = int32(137)
							v40 = int32(2)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
							v43 = m.G1
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(368))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v39
							v49 = v40
						}
						return v49
					}
				}
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 556, 4)))
				v21 = m.T0[v16].(func(*base.Module, int32) int32)(m, v20)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					switch v21 - int32(1) {
					case 0:
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
						if v27 == int32(0) {
							return int32(1)
						} else {
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 564, 4)))
							v33 = m.T0[v27].(func(*base.Module, int32) int32)(m, v32)
							mBase = m.M
							v34 = m.ExcPending
							if v34 != 0 {
								return int32(0)
							} else {
								if v33 != int32(2) {
									v49 = v33
								} else {
									v39 = int32(137)
									v40 = int32(2)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
									v43 = m.G1
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(368))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v39
									v49 = v40
								}
								return v49
							}
						}
					case 1:
						v39 = int32(137)
						v40 = v21
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
						v43 = m.G1
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(368))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v39
						v49 = v40
						return v49
					default:
						v49 = v21
						return v49
					}
				}
			}
		}
	}
}
func F_mi_drop_all_indexes(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v20 int64
	_ = v20
	var v23 int64
	_ = v23
	var v32 int64
	_ = v32
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v115 int64
	_ = v115
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2808, 1))))
	if v8&int32(64) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 304, 4)))
	if v11 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 472, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 592, 4)))
	v60 = F_flush_key_blocks(m, v55, v56, v7+int32(480), int32(2))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L15
	} else {
		goto L17
	}
L4:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 8))) = int64(0)
	goto L3
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 128, 4)))
	v17 = v13
	v18 = int64(0)
	goto L8
L6:
	;
	goto L7
L7:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 472, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 592, 4)))
	v45 = F_flush_key_blocks(m, v40, v41, v7+int32(480), int32(3))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L15
	} else {
		goto L16
	}
L8:
	;
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
	if v20 != int64(-1) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 8)))
	if int64(base.Ui64(v23)>>(uint(v18)%64))&int64(1) == int64(0) {
		goto L4
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v32 = v18 + int64(1)
	if base.I64_extend_i32_u(v11) != v32 {
		v17 = v17 + int32(8)
		v18 = v32
		goto L8
	} else {
		goto L14
	}
L13:
	;
	goto L12
L14:
	;
	goto L9
L15:
	;
	return
L16:
	;
	return
L17:
	;
	if v60 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 304, 4)))
	if v64 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	return
L21:
	;
	v65 = int32(0)
	v67 = v65
	v70 = v65
	goto L24
L22:
	;
	goto L23
L23:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 21, 1))))
	if v89 != 0 {
		goto L27
	} else {
		goto L28
	}
L24:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 128, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v70)), 0, 8))) = int64(-1)
	v80 = v67 + int32(1)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 304, 4)))
	if base.Ui32(v80) < base.Ui32(v81) {
		v67 = v80
		v70 = v70 + int32(8)
		goto L24
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	goto L25
L27:
	;
	v90 = int32(0)
	v92 = v90
	v95 = v90
	goto L30
L28:
	;
	goto L29
L29:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 216, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 32, 8))) = v115
	goto L20
L30:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 132, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+v95)), 0, 8))) = int64(-1)
	v105 = v92 + int32(1)
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 21, 1))))
	if base.Ui32(v105) < base.Ui32(v106) {
		v92 = v105
		v95 = v95 + int32(8)
		goto L30
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	goto L31
}
func F_mi_state_info_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h, __sv27, __sv27__h, __sv28, __sv28__h, __sv29, __sv29__h, __sv30, __sv30__h, __sv31, __sv31__h, __sv32, __sv32__h, __sv33, __sv33__h, __sv34, __sv34__h, __sv35, __sv35__h, __sv36, __sv36__h, __sv37, __sv37__h, __sv38, __sv38__h, __sv39, __sv39__h, __sv40, __sv40__h, __sv41, __sv41__h, __sv42, __sv42__h, __sv43, __sv43__h, __sv44, __sv44__h, __sv45, __sv45__h, __sv46, __sv46__h, __sv47, __sv47__h, __sv48, __sv48__h, __sv49, __sv49__h, __sv50, __sv50__h, __sv51, __sv51__h, __sv52, __sv52__h, __sv53, __sv53__h, __sv54, __sv54__h, __sv55, __sv55__h, __sv56, __sv56__h, __sv57, __sv57__h, __sv58, __sv58__h, __sv59, __sv59__h, __sv60, __sv60__h, __sv61, __sv61__h, __sv62, __sv62__h, __sv63, __sv63__h, __sv64, __sv64__h, __sv65, __sv65__h, __sv66, __sv66__h, __sv67, __sv67__h, __sv68, __sv68__h, __sv69, __sv69__h, __sv70, __sv70__h, __sv71, __sv71__h, __sv72, __sv72__h, __sv73, __sv73__h, __sv74, __sv74__h, __sv75, __sv75__h, __sv76, __sv76__h, __sv77, __sv77__h, __sv78, __sv78__h, __sv79, __sv79__h, __sv80, __sv80__h, __sv81, __sv81__h, __sv82, __sv82__h, __sv83, __sv83__h, __sv84, __sv84__h, __sv85, __sv85__h, __sv86, __sv86__h, __sv87, __sv87__h, __sv88, __sv88__h, __sv89, __sv89__h, __sv90, __sv90__h, __sv91, __sv91__h, __sv92, __sv92__h, __sv93, __sv93__h, __sv94, __sv94__h, __sv95, __sv95__h, __sv96, __sv96__h, __sv97, __sv97__h, __sv98, __sv98__h, __sv99, __sv99__h, __sv100, __sv100__h, __sv101, __sv101__h, __sv102, __sv102__h, __sv103, __sv103__h, __sv104, __sv104__h, __sv105, __sv105__h, __sv106, __sv106__h, __sv107, __sv107__h, __sv108, __sv108__h, __sv109, __sv109__h, __sv110, __sv110__h, __sv111, __sv111__h, __sv112, __sv112__h, __sv113, __sv113__h, __sv114, __sv114__h, __sv115, __sv115__h, __sv116, __sv116__h, __sv117, __sv117__h, __sv118, __sv118__h, __sv119, __sv119__h, __sv120, __sv120__h, __sv121, __sv121__h, __sv122, __sv122__h, __sv123, __sv123__h, __sv124, __sv124__h, __sv125, __sv125__h, __sv126, __sv126__h, __sv127, __sv127__h, __sv128, __sv128__h, __sv129, __sv129__h, __sv130, __sv130__h, __sv131, __sv131__h, __sv132, __sv132__h, __sv133, __sv133__h, __sv134, __sv134__h, __sv135, __sv135__h, __sv136, __sv136__h, __sv137, __sv137__h, __sv138, __sv138__h, __sv139, __sv139__h, __sv140, __sv140__h, __sv141, __sv141__h, __sv142, __sv142__h, __sv143, __sv143__h, __sv144, __sv144__h, __sv145, __sv145__h, __sv146, __sv146__h, __sv147, __sv147__h, __sv148, __sv148__h, __sv149, __sv149__h, __sv150, __sv150__h, __sv151, __sv151__h, __sv152, __sv152__h, __sv153, __sv153__h, __sv154, __sv154__h, __sv155, __sv155__h, __sv156, __sv156__h, __sv157, __sv157__h, __sv158, __sv158__h, __sv159, __sv159__h, __sv160, __sv160__h, __sv161, __sv161__h, __sv162, __sv162__h, __sv163, __sv163__h, __sv164, __sv164__h, __sv165, __sv165__h, __sv166, __sv166__h, __sv167, __sv167__h, __sv168, __sv168__h, __sv169, __sv169__h, __sv170, __sv170__h, __sv171, __sv171__h, __sv172, __sv172__h, __sv173, __sv173__h, __sv174, __sv174__h, __sv175, __sv175__h, __sv176, __sv176__h, __sv177, __sv177__h, __sv178, __sv178__h, __sv179, __sv179__h, __sv180, __sv180__h, __sv181, __sv181__h, __sv182, __sv182__h, __sv183, __sv183__h, __sv184, __sv184__h, __sv185, __sv185__h, __sv186, __sv186__h, __sv187, __sv187__h, __sv188, __sv188__h, __sv189, __sv189__h, __sv190, __sv190__h, __sv191, __sv191__h, __sv192, __sv192__h, __sv193, __sv193__h, __sv194, __sv194__h, __sv195, __sv195__h, __sv196, __sv196__h, __sv197, __sv197__h, __sv198, __sv198__h, __sv199, __sv199__h, __sv200, __sv200__h, __sv201, __sv201__h, __sv202, __sv202__h, __sv203, __sv203__h, __sv204, __sv204__h, __sv205, __sv205__h, __sv206, __sv206__h, __sv207, __sv207__h, __sv208, __sv208__h, __sv209, __sv209__h, __sv210, __sv210__h, __sv211, __sv211__h, __sv212, __sv212__h, __sv213, __sv213__h, __sv214, __sv214__h, __sv215, __sv215__h, __sv216, __sv216__h, __sv217, __sv217__h, __sv218, __sv218__h, __sv219, __sv219__h, __sv220, __sv220__h, __sv221, __sv221__h, __sv222, __sv222__h, __sv223, __sv223__h, __sv224, __sv224__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h, __sv13, __sv13__h, __sv14, __sv14__h, __sv15, __sv15__h, __sv16, __sv16__h, __sv17, __sv17__h, __sv18, __sv18__h, __sv19, __sv19__h, __sv20, __sv20__h, __sv21, __sv21__h, __sv22, __sv22__h, __sv23, __sv23__h, __sv24, __sv24__h, __sv25, __sv25__h, __sv26, __sv26__h, __sv27, __sv27__h, __sv28, __sv28__h, __sv29, __sv29__h, __sv30, __sv30__h, __sv31, __sv31__h, __sv32, __sv32__h, __sv33, __sv33__h, __sv34, __sv34__h, __sv35, __sv35__h, __sv36, __sv36__h, __sv37, __sv37__h, __sv38, __sv38__h, __sv39, __sv39__h, __sv40, __sv40__h, __sv41, __sv41__h, __sv42, __sv42__h, __sv43, __sv43__h, __sv44, __sv44__h, __sv45, __sv45__h, __sv46, __sv46__h, __sv47, __sv47__h, __sv48, __sv48__h, __sv49, __sv49__h, __sv50, __sv50__h, __sv51, __sv51__h, __sv52, __sv52__h, __sv53, __sv53__h, __sv54, __sv54__h, __sv55, __sv55__h, __sv56, __sv56__h, __sv57, __sv57__h, __sv58, __sv58__h, __sv59, __sv59__h, __sv60, __sv60__h, __sv61, __sv61__h, __sv62, __sv62__h, __sv63, __sv63__h, __sv64, __sv64__h, __sv65, __sv65__h, __sv66, __sv66__h, __sv67, __sv67__h, __sv68, __sv68__h, __sv69, __sv69__h, __sv70, __sv70__h, __sv71, __sv71__h, __sv72, __sv72__h, __sv73, __sv73__h, __sv74, __sv74__h, __sv75, __sv75__h, __sv76, __sv76__h, __sv77, __sv77__h, __sv78, __sv78__h, __sv79, __sv79__h, __sv80, __sv80__h, __sv81, __sv81__h, __sv82, __sv82__h, __sv83, __sv83__h, __sv84, __sv84__h, __sv85, __sv85__h, __sv86, __sv86__h, __sv87, __sv87__h, __sv88, __sv88__h, __sv89, __sv89__h, __sv90, __sv90__h, __sv91, __sv91__h, __sv92, __sv92__h, __sv93, __sv93__h, __sv94, __sv94__h, __sv95, __sv95__h, __sv96, __sv96__h, __sv97, __sv97__h, __sv98, __sv98__h, __sv99, __sv99__h, __sv100, __sv100__h, __sv101, __sv101__h, __sv102, __sv102__h, __sv103, __sv103__h, __sv104, __sv104__h, __sv105, __sv105__h, __sv106, __sv106__h, __sv107, __sv107__h, __sv108, __sv108__h, __sv109, __sv109__h, __sv110, __sv110__h, __sv111, __sv111__h, __sv112, __sv112__h, __sv113, __sv113__h, __sv114, __sv114__h, __sv115, __sv115__h, __sv116, __sv116__h, __sv117, __sv117__h, __sv118, __sv118__h, __sv119, __sv119__h, __sv120, __sv120__h, __sv121, __sv121__h, __sv122, __sv122__h, __sv123, __sv123__h, __sv124, __sv124__h, __sv125, __sv125__h, __sv126, __sv126__h, __sv127, __sv127__h, __sv128, __sv128__h, __sv129, __sv129__h, __sv130, __sv130__h, __sv131, __sv131__h, __sv132, __sv132__h, __sv133, __sv133__h, __sv134, __sv134__h, __sv135, __sv135__h, __sv136, __sv136__h, __sv137, __sv137__h, __sv138, __sv138__h, __sv139, __sv139__h, __sv140, __sv140__h, __sv141, __sv141__h, __sv142, __sv142__h, __sv143, __sv143__h, __sv144, __sv144__h, __sv145, __sv145__h, __sv146, __sv146__h, __sv147, __sv147__h, __sv148, __sv148__h, __sv149, __sv149__h, __sv150, __sv150__h, __sv151, __sv151__h, __sv152, __sv152__h, __sv153, __sv153__h, __sv154, __sv154__h, __sv155, __sv155__h, __sv156, __sv156__h, __sv157, __sv157__h, __sv158, __sv158__h, __sv159, __sv159__h, __sv160, __sv160__h, __sv161, __sv161__h, __sv162, __sv162__h, __sv163, __sv163__h, __sv164, __sv164__h, __sv165, __sv165__h, __sv166, __sv166__h, __sv167, __sv167__h, __sv168, __sv168__h, __sv169, __sv169__h, __sv170, __sv170__h, __sv171, __sv171__h, __sv172, __sv172__h, __sv173, __sv173__h, __sv174, __sv174__h, __sv175, __sv175__h, __sv176, __sv176__h, __sv177, __sv177__h, __sv178, __sv178__h, __sv179, __sv179__h, __sv180, __sv180__h, __sv181, __sv181__h, __sv182, __sv182__h, __sv183, __sv183__h, __sv184, __sv184__h, __sv185, __sv185__h, __sv186, __sv186__h, __sv187, __sv187__h, __sv188, __sv188__h, __sv189, __sv189__h, __sv190, __sv190__h, __sv191, __sv191__h, __sv192, __sv192__h, __sv193, __sv193__h, __sv194, __sv194__h, __sv195, __sv195__h, __sv196, __sv196__h, __sv197, __sv197__h, __sv198, __sv198__h, __sv199, __sv199__h, __sv200, __sv200__h, __sv201, __sv201__h, __sv202, __sv202__h, __sv203, __sv203__h, __sv204, __sv204__h, __sv205, __sv205__h, __sv206, __sv206__h, __sv207, __sv207__h, __sv208, __sv208__h, __sv209, __sv209__h, __sv210, __sv210__h, __sv211, __sv211__h, __sv212, __sv212__h, __sv213, __sv213__h, __sv214, __sv214__h, __sv215, __sv215__h, __sv216, __sv216__h, __sv217, __sv217__h, __sv218, __sv218__h, __sv219, __sv219__h, __sv220, __sv220__h, __sv221, __sv221__h, __sv222, __sv222__h, __sv223, __sv223__h, __sv224, __sv224__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v60 int64
	_ = v60
	var v61 int64
	_ = v61
	var v65 int64
	_ = v65
	var v68 int32
	_ = v68
	var v70 int64
	_ = v70
	var v75 int64
	_ = v75
	var v80 int64
	_ = v80
	var v83 int32
	_ = v83
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v90 int64
	_ = v90
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v98 int64
	_ = v98
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v137, v137__h uint64
	_, _ = v137, v137__h
	var v140 int64
	_ = v140
	var v178 int64
	_ = v178
	var v217, v217__h uint64
	_, _ = v217, v217__h
	var v220 int64
	_ = v220
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v258 int64
	_ = v258
	var v278 int32
	_ = v278
	var v296 int64
	_ = v296
	var v316 int32
	_ = v316
	var v334 int64
	_ = v334
	var v354 int32
	_ = v354
	var v372 int64
	_ = v372
	var v392 int32
	_ = v392
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	var v435 int32
	_ = v435
	var v447 int32
	_ = v447
	var v459 int32
	_ = v459
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v516 int32
	_ = v516
	var v517, v517__h uint64
	_, _ = v517, v517__h
	var v525, v525__h uint64
	_, _ = v525, v525__h
	var v528 int32
	_ = v528
	var v531, v531__h uint64
	_, _ = v531, v531__h
	var v537, v537__h uint64
	_, _ = v537, v537__h
	var v542 int32
	_ = v542
	var v543, v543__h uint64
	_, _ = v543, v543__h
	var v549, v549__h uint64
	_, _ = v549, v549__h
	var v581, v581__h uint64
	_, _ = v581, v581__h
	var v589 int32
	_ = v589
	var v594 int32
	_ = v594
	var v602 int32
	_ = v602
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v641 int64
	_ = v641
	var v649 int32
	_ = v649
	var v661 int32
	_ = v661
	var v670 int32
	_ = v670
	var v676 int32
	_ = v676
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v688 int32
	_ = v688
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v715 int32
	_ = v715
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v734 int32
	_ = v734
	var v748 int32
	_ = v748
	var v749, v749__h uint64
	_, _ = v749, v749__h
	var v757, v757__h uint64
	_, _ = v757, v757__h
	var v760 int32
	_ = v760
	var v763, v763__h uint64
	_, _ = v763, v763__h
	var v769, v769__h uint64
	_, _ = v769, v769__h
	var v774 int32
	_ = v774
	var v775, v775__h uint64
	_, _ = v775, v775__h
	var v781, v781__h uint64
	_, _ = v781, v781__h
	var v813, v813__h uint64
	_, _ = v813, v813__h
	var v821 int32
	_ = v821
	var v828 int32
	_ = v828
	var v833 int32
	_ = v833
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v859 int32
	_ = v859
	var v873 int64
	_ = v873
	var v881 int32
	_ = v881
	var v893 int32
	_ = v893
	var v902 int32
	_ = v902
	var v908 int32
	_ = v908
	var v914 int32
	_ = v914
	var v916 int32
	_ = v916
	var v922 int32
	_ = v922
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v948 int32
	_ = v948
	var v950 int32
	_ = v950
	var v956 int32
	_ = v956
	var v968 int32
	_ = v968
	var v980 int64
	_ = v980
	var v981 int64
	_ = v981
	var v985 int64
	_ = v985
	var v988 int32
	_ = v988
	var v990 int64
	_ = v990
	var v993 int32
	_ = v993
	var v995 int64
	_ = v995
	var v998 int32
	_ = v998
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1003 int32
	_ = v1003
	var v1007 int32
	_ = v1007
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1016 int32
	_ = v1016
	var v1018 int64
	_ = v1018
	var v1038 int32
	_ = v1038
	var v1056 int64
	_ = v1056
	var v1076 int32
	_ = v1076
	var v1094 int64
	_ = v1094
	var v1114 int32
	_ = v1114
	var v1132 int64
	_ = v1132
	var v1152 int32
	_ = v1152
	var v1171 int32
	_ = v1171
	var v1178 int32
	_ = v1178
	var v1181 int32
	_ = v1181
	var v1186 int32
	_ = v1186
	var v1192 int32
	_ = v1192
	var v1206 int32
	_ = v1206
	var v1209 int32
	_ = v1209
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1215 int32
	_ = v1215
	var v1217 int32
	_ = v1217
	var v1225 int32
	_ = v1225
	var v1229 int32
	_ = v1229
	var v1242 int32
	_ = v1242
	var v1244 int32
	_ = v1244
	var v1248 int32
	_ = v1248
	var v1256 int32
	_ = v1256
	var v1259 int32
	_ = v1259
	var v1276 int32
	_ = v1276
	var v1280 int32
	_ = v1280
	var v1286 int32
	_ = v1286
	var v1299 int32
	_ = v1299
	var v1317 int32
	_ = v1317
	var v1322 int32
	_ = v1322
	var v1325 int32
	_ = v1325
	var v1327 int32
	_ = v1327
	var v1328 int32
	_ = v1328
	var v1329 int32
	_ = v1329
	v4 = int32(0)
	v24 = m.G0
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 21, 1))))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 18, 1))))
	v27 = int32(3)
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 1))))
	v30 = int32(8)
	v31 = v29 << (uint(v30) % 32)
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 15, 1))))
	v33 = v31 | v32
	v34 = int32(2)
	v41 = v24 - (v26<<(uint(v27)%32)+v33<<(uint(v34)%32)+int32(319))&int32(1048560)
	m.G0 = v41
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 8))) = v43
	base.Simd_p_fx0(m, l1, v41)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 200, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 26, 1))) = uint8(v49)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 27, 1))) = uint8(v51)
	v53 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 196, 2))))
	v58 = v53<<(uint(v30)%32) | int32(base.Ui32(v53)>>(uint(v30)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 2))) = uint16(v58)
	v60 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	v61 = int64(56)
	v65 = int64(48)
	v68 = int32(1)
	v70 = int64(40)
	v75 = int64(32)
	v80 = int64(24)
	v83 = int32(4)
	v85 = int64(16)
	v88 = int32(5)
	v90 = int64(8)
	v93 = int32(6)
	v96 = int32(7)
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	v136, v136__h = 0x706050403020100, 0x1716151413121110
	__sv8, __sv8__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v60) >> (uint(v61) % 64))))
	__sv7, __sv7__h = base.Simd_p_i8x16_replace_lane(__sv8, __sv8__h, v68, base.I32_wrap_i64(int64(base.Ui64(v60)>>(uint(v65)%64))))
	__sv6, __sv6__h = base.Simd_p_i8x16_replace_lane(__sv7, __sv7__h, v34, base.I32_wrap_i64(int64(base.Ui64(v60)>>(uint(v70)%64))))
	__sv5, __sv5__h = base.Simd_p_i8x16_replace_lane(__sv6, __sv6__h, v27, base.I32_wrap_i64(int64(base.Ui64(v60)>>(uint(v75)%64))))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, v83, base.I32_wrap_i64(int64(base.Ui64(v60)>>(uint(v80)%64))))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, v88, base.I32_wrap_i64(int64(base.Ui64(v60)>>(uint(v85)%64))))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, v93, base.I32_wrap_i64(int64(base.Ui64(v60)>>(uint(v90)%64))))
	__sv1, __sv1__h = base.Simd_p_i8x16_replace_lane(__sv2, __sv2__h, v96, base.I32_wrap_i64(v60))
	__sv16, __sv16__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v98) >> (uint(v61) % 64))))
	__sv15, __sv15__h = base.Simd_p_i8x16_replace_lane(__sv16, __sv16__h, v68, base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(v65)%64))))
	__sv14, __sv14__h = base.Simd_p_i8x16_replace_lane(__sv15, __sv15__h, v34, base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(v70)%64))))
	__sv13, __sv13__h = base.Simd_p_i8x16_replace_lane(__sv14, __sv14__h, v27, base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(v75)%64))))
	__sv12, __sv12__h = base.Simd_p_i8x16_replace_lane(__sv13, __sv13__h, v83, base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(v80)%64))))
	__sv11, __sv11__h = base.Simd_p_i8x16_replace_lane(__sv12, __sv12__h, v88, base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(v85)%64))))
	__sv10, __sv10__h = base.Simd_p_i8x16_replace_lane(__sv11, __sv11__h, v93, base.I32_wrap_i64(int64(base.Ui64(v98)>>(uint(v90)%64))))
	__sv9, __sv9__h = base.Simd_p_i8x16_replace_lane(__sv10, __sv10__h, v96, base.I32_wrap_i64(v98))
	base.Simd_p_fx642(m, v41, __sv1, __sv1__h, __sv9, __sv9__h, v136, v136__h)
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 8)))
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
	__sv24, __sv24__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v140) >> (uint(v61) % 64))))
	__sv23, __sv23__h = base.Simd_p_i8x16_replace_lane(__sv24, __sv24__h, v68, base.I32_wrap_i64(int64(base.Ui64(v140)>>(uint(v65)%64))))
	__sv22, __sv22__h = base.Simd_p_i8x16_replace_lane(__sv23, __sv23__h, v34, base.I32_wrap_i64(int64(base.Ui64(v140)>>(uint(v70)%64))))
	__sv21, __sv21__h = base.Simd_p_i8x16_replace_lane(__sv22, __sv22__h, v27, base.I32_wrap_i64(int64(base.Ui64(v140)>>(uint(v75)%64))))
	__sv20, __sv20__h = base.Simd_p_i8x16_replace_lane(__sv21, __sv21__h, v83, base.I32_wrap_i64(int64(base.Ui64(v140)>>(uint(v80)%64))))
	__sv19, __sv19__h = base.Simd_p_i8x16_replace_lane(__sv20, __sv20__h, v88, base.I32_wrap_i64(int64(base.Ui64(v140)>>(uint(v85)%64))))
	__sv18, __sv18__h = base.Simd_p_i8x16_replace_lane(__sv19, __sv19__h, v93, base.I32_wrap_i64(int64(base.Ui64(v140)>>(uint(v90)%64))))
	__sv17, __sv17__h = base.Simd_p_i8x16_replace_lane(__sv18, __sv18__h, v96, base.I32_wrap_i64(v140))
	__sv32, __sv32__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v178) >> (uint(v61) % 64))))
	__sv31, __sv31__h = base.Simd_p_i8x16_replace_lane(__sv32, __sv32__h, v68, base.I32_wrap_i64(int64(base.Ui64(v178)>>(uint(v65)%64))))
	__sv30, __sv30__h = base.Simd_p_i8x16_replace_lane(__sv31, __sv31__h, v34, base.I32_wrap_i64(int64(base.Ui64(v178)>>(uint(v70)%64))))
	__sv29, __sv29__h = base.Simd_p_i8x16_replace_lane(__sv30, __sv30__h, v27, base.I32_wrap_i64(int64(base.Ui64(v178)>>(uint(v75)%64))))
	__sv28, __sv28__h = base.Simd_p_i8x16_replace_lane(__sv29, __sv29__h, v83, base.I32_wrap_i64(int64(base.Ui64(v178)>>(uint(v80)%64))))
	__sv27, __sv27__h = base.Simd_p_i8x16_replace_lane(__sv28, __sv28__h, v88, base.I32_wrap_i64(int64(base.Ui64(v178)>>(uint(v85)%64))))
	__sv26, __sv26__h = base.Simd_p_i8x16_replace_lane(__sv27, __sv27__h, v93, base.I32_wrap_i64(int64(base.Ui64(v178)>>(uint(v90)%64))))
	__sv25, __sv25__h = base.Simd_p_i8x16_replace_lane(__sv26, __sv26__h, v96, base.I32_wrap_i64(v178))
	base.Simd_p_fx643(m, v41, __sv17, __sv17__h, __sv25, __sv25__h, v136, v136__h)
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
	v240 = base.I32_wrap_i64(v220)
	v241 = int32(24)
	v245 = int32(16)
	__sv40, __sv40__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v220) >> (uint(v61) % 64))))
	__sv39, __sv39__h = base.Simd_p_i8x16_replace_lane(__sv40, __sv40__h, v68, base.I32_wrap_i64(int64(base.Ui64(v220)>>(uint(v65)%64))))
	__sv38, __sv38__h = base.Simd_p_i8x16_replace_lane(__sv39, __sv39__h, v34, base.I32_wrap_i64(int64(base.Ui64(v220)>>(uint(v70)%64))))
	__sv37, __sv37__h = base.Simd_p_i8x16_replace_lane(__sv38, __sv38__h, v27, base.I32_wrap_i64(int64(base.Ui64(v220)>>(uint(v75)%64))))
	__sv36, __sv36__h = base.Simd_p_i8x16_replace_lane(__sv37, __sv37__h, v83, int32(base.Ui32(v240)>>(uint(v241)%32)))
	__sv35, __sv35__h = base.Simd_p_i8x16_replace_lane(__sv36, __sv36__h, v88, int32(base.Ui32(v240)>>(uint(v245)%32)))
	__sv34, __sv34__h = base.Simd_p_i8x16_replace_lane(__sv35, __sv35__h, v93, int32(base.Ui32(v240)>>(uint(v30)%32)))
	__sv33, __sv33__h = base.Simd_p_i8x16_replace_lane(__sv34, __sv34__h, v96, v240)
	base.Simd_p_v128_store64_lane(m, v41, int32(60), v4, __sv33, __sv33__h)
	v258 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8)))
	v278 = base.I32_wrap_i64(v258)
	__sv48, __sv48__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v258) >> (uint(v61) % 64))))
	__sv47, __sv47__h = base.Simd_p_i8x16_replace_lane(__sv48, __sv48__h, v68, base.I32_wrap_i64(int64(base.Ui64(v258)>>(uint(v65)%64))))
	__sv46, __sv46__h = base.Simd_p_i8x16_replace_lane(__sv47, __sv47__h, v34, base.I32_wrap_i64(int64(base.Ui64(v258)>>(uint(v70)%64))))
	__sv45, __sv45__h = base.Simd_p_i8x16_replace_lane(__sv46, __sv46__h, v27, base.I32_wrap_i64(int64(base.Ui64(v258)>>(uint(v75)%64))))
	__sv44, __sv44__h = base.Simd_p_i8x16_replace_lane(__sv45, __sv45__h, v83, int32(base.Ui32(v278)>>(uint(v241)%32)))
	__sv43, __sv43__h = base.Simd_p_i8x16_replace_lane(__sv44, __sv44__h, v88, int32(base.Ui32(v278)>>(uint(v245)%32)))
	__sv42, __sv42__h = base.Simd_p_i8x16_replace_lane(__sv43, __sv43__h, v93, int32(base.Ui32(v278)>>(uint(v30)%32)))
	__sv41, __sv41__h = base.Simd_p_i8x16_replace_lane(__sv42, __sv42__h, v96, v278)
	base.Simd_p_v128_store64_lane(m, v41, int32(68), v4, __sv41, __sv41__h)
	v296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
	v316 = base.I32_wrap_i64(v296)
	__sv56, __sv56__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v296) >> (uint(v61) % 64))))
	__sv55, __sv55__h = base.Simd_p_i8x16_replace_lane(__sv56, __sv56__h, v68, base.I32_wrap_i64(int64(base.Ui64(v296)>>(uint(v65)%64))))
	__sv54, __sv54__h = base.Simd_p_i8x16_replace_lane(__sv55, __sv55__h, v34, base.I32_wrap_i64(int64(base.Ui64(v296)>>(uint(v70)%64))))
	__sv53, __sv53__h = base.Simd_p_i8x16_replace_lane(__sv54, __sv54__h, v27, base.I32_wrap_i64(int64(base.Ui64(v296)>>(uint(v75)%64))))
	__sv52, __sv52__h = base.Simd_p_i8x16_replace_lane(__sv53, __sv53__h, v83, int32(base.Ui32(v316)>>(uint(v241)%32)))
	__sv51, __sv51__h = base.Simd_p_i8x16_replace_lane(__sv52, __sv52__h, v88, int32(base.Ui32(v316)>>(uint(v245)%32)))
	__sv50, __sv50__h = base.Simd_p_i8x16_replace_lane(__sv51, __sv51__h, v93, int32(base.Ui32(v316)>>(uint(v30)%32)))
	__sv49, __sv49__h = base.Simd_p_i8x16_replace_lane(__sv50, __sv50__h, v96, v316)
	base.Simd_p_v128_store64_lane(m, v41, int32(76), v4, __sv49, __sv49__h)
	v334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
	v354 = base.I32_wrap_i64(v334)
	__sv64, __sv64__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v334) >> (uint(v61) % 64))))
	__sv63, __sv63__h = base.Simd_p_i8x16_replace_lane(__sv64, __sv64__h, v68, base.I32_wrap_i64(int64(base.Ui64(v334)>>(uint(v65)%64))))
	__sv62, __sv62__h = base.Simd_p_i8x16_replace_lane(__sv63, __sv63__h, v34, base.I32_wrap_i64(int64(base.Ui64(v334)>>(uint(v70)%64))))
	__sv61, __sv61__h = base.Simd_p_i8x16_replace_lane(__sv62, __sv62__h, v27, base.I32_wrap_i64(int64(base.Ui64(v334)>>(uint(v75)%64))))
	__sv60, __sv60__h = base.Simd_p_i8x16_replace_lane(__sv61, __sv61__h, v83, int32(base.Ui32(v354)>>(uint(v241)%32)))
	__sv59, __sv59__h = base.Simd_p_i8x16_replace_lane(__sv60, __sv60__h, v88, int32(base.Ui32(v354)>>(uint(v245)%32)))
	__sv58, __sv58__h = base.Simd_p_i8x16_replace_lane(__sv59, __sv59__h, v93, int32(base.Ui32(v354)>>(uint(v30)%32)))
	__sv57, __sv57__h = base.Simd_p_i8x16_replace_lane(__sv58, __sv58__h, v96, v354)
	base.Simd_p_v128_store64_lane(m, v41, int32(84), v4, __sv57, __sv57__h)
	v372 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8)))
	v392 = base.I32_wrap_i64(v372)
	__sv72, __sv72__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v372) >> (uint(v61) % 64))))
	__sv71, __sv71__h = base.Simd_p_i8x16_replace_lane(__sv72, __sv72__h, v68, base.I32_wrap_i64(int64(base.Ui64(v372)>>(uint(v65)%64))))
	__sv70, __sv70__h = base.Simd_p_i8x16_replace_lane(__sv71, __sv71__h, v34, base.I32_wrap_i64(int64(base.Ui64(v372)>>(uint(v70)%64))))
	__sv69, __sv69__h = base.Simd_p_i8x16_replace_lane(__sv70, __sv70__h, v27, base.I32_wrap_i64(int64(base.Ui64(v372)>>(uint(v75)%64))))
	__sv68, __sv68__h = base.Simd_p_i8x16_replace_lane(__sv69, __sv69__h, v83, int32(base.Ui32(v392)>>(uint(v241)%32)))
	__sv67, __sv67__h = base.Simd_p_i8x16_replace_lane(__sv68, __sv68__h, v88, int32(base.Ui32(v392)>>(uint(v245)%32)))
	__sv66, __sv66__h = base.Simd_p_i8x16_replace_lane(__sv67, __sv67__h, v93, int32(base.Ui32(v392)>>(uint(v30)%32)))
	__sv65, __sv65__h = base.Simd_p_i8x16_replace_lane(__sv66, __sv66__h, v96, v392)
	base.Simd_p_v128_store64_lane(m, v41, int32(92), v4, __sv65, __sv65__h)
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 107, 1))) = uint8(v410)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 100, 4))) = v4
	v415 = int32(base.Ui32(v410) >> (uint(v30) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 106, 1))) = uint8(v415)
	v418 = int32(base.Ui32(v410) >> (uint(v245) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 105, 1))) = uint8(v418)
	v421 = int32(base.Ui32(v410) >> (uint(v241) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 104, 1))) = uint8(v421)
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	v427 = int32(-16711936)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 108, 4))) = int32(base.Ui32((v423^base.I32_rotr(v423, v245))&v427)>>(uint(v30)%32)) ^ base.I32_rotr(v423, v30)
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 112, 4))) = int32(base.Ui32((v435^base.I32_rotr(v435, v245))&v427)>>(uint(v30)%32)) ^ base.I32_rotr(v435, v30)
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 116, 4))) = int32(base.Ui32((v447^base.I32_rotr(v447, v245))&v427)>>(uint(v30)%32)) ^ base.I32_rotr(v447, v30)
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 120, 4))) = int32(base.Ui32((v459^base.I32_rotr(v459, v245))&v427)>>(uint(v30)%32)) ^ base.I32_rotr(v459, v30)
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 204, 4)))
	v472 = v41 + v471
	v474 = v472 + int32(124)
	if v26 == v4 {
		v688 = v474
	} else {
		v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4)))
		if base.Ui32(v26) < base.Ui32(int32(10)) {
			v594 = v474
			v602 = v4
			v621 = v594
			v624 = v477 + v602<<(uint(int32(3))%32)
			v627 = v26 - v602
			for {
				v641 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 0, 8)))
				v649 = int32(1)
				v661 = base.I32_wrap_i64(v641)
				v670 = int32(8)
				v676 = int32(0)
				__sv80, __sv80__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v641) >> (uint(int64(56)) % 64))))
				__sv79, __sv79__h = base.Simd_p_i8x16_replace_lane(__sv80, __sv80__h, v649, base.I32_wrap_i64(int64(base.Ui64(v641)>>(uint(int64(48))%64))))
				__sv78, __sv78__h = base.Simd_p_i8x16_replace_lane(__sv79, __sv79__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v641)>>(uint(int64(40))%64))))
				__sv77, __sv77__h = base.Simd_p_i8x16_replace_lane(__sv78, __sv78__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v641)>>(uint(int64(32))%64))))
				__sv76, __sv76__h = base.Simd_p_i8x16_replace_lane(__sv77, __sv77__h, int32(4), int32(base.Ui32(v661)>>(uint(int32(24))%32)))
				__sv75, __sv75__h = base.Simd_p_i8x16_replace_lane(__sv76, __sv76__h, int32(5), int32(base.Ui32(v661)>>(uint(int32(16))%32)))
				__sv74, __sv74__h = base.Simd_p_i8x16_replace_lane(__sv75, __sv75__h, int32(6), int32(base.Ui32(v661)>>(uint(v670)%32)))
				__sv73, __sv73__h = base.Simd_p_i8x16_replace_lane(__sv74, __sv74__h, int32(7), v661)
				base.Simd_p_v128_store64_lane(m, v621, v676, v676, __sv73, __sv73__h)
				v682 = v621 + v670
				v684 = v627 - v649
				if v684 != 0 {
					v621 = v682
					v624 = v624 + v670
					v627 = v684
					continue
				} else {
					break
				}
				break
			}
			v688 = v682
		} else {
			v481 = v26 << (uint(int32(3)) % 32)
			if base.Ui32(v477+v481) <= base.Ui32(v474) {
				v489 = v26 & int32(254)
				v492 = v474 + v489<<(uint(int32(3))%32)
				v498 = v474
				v499 = v477
				v502 = v489
				for {
					v516 = int32(0)
					v528 = int32(2)
					v517, v517__h, v525, v525__h, v531, v531__h, v537, v537__h = base.Simd_p_fx644(m, v499, v516)
					v542 = int32(16)
					v543, v543__h = base.Simd_p_i64x2_shr_u(v517, v517__h, v542)
					v549, v549__h = base.Simd_p_i64x2_shr_u(v517, v517__h, int32(8))
					__sv92, __sv92__h = base.Simd_p_fx645(m, v517, v517__h)
					__sv91, __sv91__h = base.Simd_p_i8x16_replace_lane(__sv92, __sv92__h, v528, base.Simd_p_i32x4_extract_lane(v525, v525__h, v516))
					__sv90, __sv90__h = base.Simd_p_i8x16_replace_lane(__sv91, __sv91__h, int32(3), base.Simd_p_i32x4_extract_lane(v531, v531__h, v516))
					__sv89, __sv89__h = base.Simd_p_i8x16_replace_lane(__sv90, __sv90__h, int32(4), base.Simd_p_i32x4_extract_lane(v537, v537__h, v516))
					__sv88, __sv88__h = base.Simd_p_i8x16_replace_lane(__sv89, __sv89__h, int32(5), base.Simd_p_i32x4_extract_lane(v543, v543__h, v516))
					__sv87, __sv87__h = base.Simd_p_i8x16_replace_lane(__sv88, __sv88__h, int32(6), base.Simd_p_i32x4_extract_lane(v549, v549__h, v516))
					__sv86, __sv86__h = base.Simd_p_i8x16_replace_lane(__sv87, __sv87__h, int32(7), base.Simd_p_i32x4_extract_lane(v517, v517__h, v516))
					__sv85, __sv85__h = base.Simd_p_i8x16_replace_lane(__sv86, __sv86__h, int32(10), base.Simd_p_i32x4_extract_lane(v525, v525__h, v528))
					__sv84, __sv84__h = base.Simd_p_i8x16_replace_lane(__sv85, __sv85__h, int32(11), base.Simd_p_i32x4_extract_lane(v531, v531__h, v528))
					__sv83, __sv83__h = base.Simd_p_i8x16_replace_lane(__sv84, __sv84__h, int32(12), base.Simd_p_i32x4_extract_lane(v537, v537__h, v528))
					__sv82, __sv82__h = base.Simd_p_i8x16_replace_lane(__sv83, __sv83__h, int32(13), base.Simd_p_i32x4_extract_lane(v543, v543__h, v528))
					__sv81, __sv81__h = base.Simd_p_i8x16_replace_lane(__sv82, __sv82__h, int32(14), base.Simd_p_i32x4_extract_lane(v549, v549__h, v528))
					v581, v581__h = base.Simd_p_i8x16_replace_lane(__sv81, __sv81__h, int32(15), base.Simd_p_i32x4_extract_lane(v517, v517__h, v528))
					base.Simd_p_v128_store(m, v498, v516, v581, v581__h)
					v589 = v502 - v528
					if v589 != 0 {
						v498 = v498 + v542
						v499 = v499 + v542
						v502 = v589
						continue
					} else {
						break
					}
					break
				}
				if v26 == v489 {
					v688 = v492
				} else {
					v594 = v492
					v602 = v489
					v621 = v594
					v624 = v477 + v602<<(uint(int32(3))%32)
					v627 = v26 - v602
					for {
						v641 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 0, 8)))
						v649 = int32(1)
						v661 = base.I32_wrap_i64(v641)
						v670 = int32(8)
						v676 = int32(0)
						__sv100, __sv100__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v641) >> (uint(int64(56)) % 64))))
						__sv99, __sv99__h = base.Simd_p_i8x16_replace_lane(__sv100, __sv100__h, v649, base.I32_wrap_i64(int64(base.Ui64(v641)>>(uint(int64(48))%64))))
						__sv98, __sv98__h = base.Simd_p_i8x16_replace_lane(__sv99, __sv99__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v641)>>(uint(int64(40))%64))))
						__sv97, __sv97__h = base.Simd_p_i8x16_replace_lane(__sv98, __sv98__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v641)>>(uint(int64(32))%64))))
						__sv96, __sv96__h = base.Simd_p_i8x16_replace_lane(__sv97, __sv97__h, int32(4), int32(base.Ui32(v661)>>(uint(int32(24))%32)))
						__sv95, __sv95__h = base.Simd_p_i8x16_replace_lane(__sv96, __sv96__h, int32(5), int32(base.Ui32(v661)>>(uint(int32(16))%32)))
						__sv94, __sv94__h = base.Simd_p_i8x16_replace_lane(__sv95, __sv95__h, int32(6), int32(base.Ui32(v661)>>(uint(v670)%32)))
						__sv93, __sv93__h = base.Simd_p_i8x16_replace_lane(__sv94, __sv94__h, int32(7), v661)
						base.Simd_p_v128_store64_lane(m, v621, v676, v676, __sv93, __sv93__h)
						v682 = v621 + v670
						v684 = v627 - v649
						if v684 != 0 {
							v621 = v682
							v624 = v624 + v670
							v627 = v684
							continue
						} else {
							break
						}
						break
					}
					v688 = v682
				}
			} else {
				if base.Ui32(v472+v481+int32(124)) <= base.Ui32(v477) {
					v489 = v26 & int32(254)
					v492 = v474 + v489<<(uint(int32(3))%32)
					v498 = v474
					v499 = v477
					v502 = v489
					for {
						v516 = int32(0)
						v528 = int32(2)
						v517, v517__h, v525, v525__h, v531, v531__h, v537, v537__h = base.Simd_p_fx644(m, v499, v516)
						v542 = int32(16)
						v543, v543__h = base.Simd_p_i64x2_shr_u(v517, v517__h, v542)
						v549, v549__h = base.Simd_p_i64x2_shr_u(v517, v517__h, int32(8))
						__sv112, __sv112__h = base.Simd_p_fx645(m, v517, v517__h)
						__sv111, __sv111__h = base.Simd_p_i8x16_replace_lane(__sv112, __sv112__h, v528, base.Simd_p_i32x4_extract_lane(v525, v525__h, v516))
						__sv110, __sv110__h = base.Simd_p_i8x16_replace_lane(__sv111, __sv111__h, int32(3), base.Simd_p_i32x4_extract_lane(v531, v531__h, v516))
						__sv109, __sv109__h = base.Simd_p_i8x16_replace_lane(__sv110, __sv110__h, int32(4), base.Simd_p_i32x4_extract_lane(v537, v537__h, v516))
						__sv108, __sv108__h = base.Simd_p_i8x16_replace_lane(__sv109, __sv109__h, int32(5), base.Simd_p_i32x4_extract_lane(v543, v543__h, v516))
						__sv107, __sv107__h = base.Simd_p_i8x16_replace_lane(__sv108, __sv108__h, int32(6), base.Simd_p_i32x4_extract_lane(v549, v549__h, v516))
						__sv106, __sv106__h = base.Simd_p_i8x16_replace_lane(__sv107, __sv107__h, int32(7), base.Simd_p_i32x4_extract_lane(v517, v517__h, v516))
						__sv105, __sv105__h = base.Simd_p_i8x16_replace_lane(__sv106, __sv106__h, int32(10), base.Simd_p_i32x4_extract_lane(v525, v525__h, v528))
						__sv104, __sv104__h = base.Simd_p_i8x16_replace_lane(__sv105, __sv105__h, int32(11), base.Simd_p_i32x4_extract_lane(v531, v531__h, v528))
						__sv103, __sv103__h = base.Simd_p_i8x16_replace_lane(__sv104, __sv104__h, int32(12), base.Simd_p_i32x4_extract_lane(v537, v537__h, v528))
						__sv102, __sv102__h = base.Simd_p_i8x16_replace_lane(__sv103, __sv103__h, int32(13), base.Simd_p_i32x4_extract_lane(v543, v543__h, v528))
						__sv101, __sv101__h = base.Simd_p_i8x16_replace_lane(__sv102, __sv102__h, int32(14), base.Simd_p_i32x4_extract_lane(v549, v549__h, v528))
						v581, v581__h = base.Simd_p_i8x16_replace_lane(__sv101, __sv101__h, int32(15), base.Simd_p_i32x4_extract_lane(v517, v517__h, v528))
						base.Simd_p_v128_store(m, v498, v516, v581, v581__h)
						v589 = v502 - v528
						if v589 != 0 {
							v498 = v498 + v542
							v499 = v499 + v542
							v502 = v589
							continue
						} else {
							break
						}
						break
					}
					if v26 == v489 {
						v688 = v492
					} else {
						v594 = v492
						v602 = v489
						v621 = v594
						v624 = v477 + v602<<(uint(int32(3))%32)
						v627 = v26 - v602
						for {
							v641 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 0, 8)))
							v649 = int32(1)
							v661 = base.I32_wrap_i64(v641)
							v670 = int32(8)
							v676 = int32(0)
							__sv120, __sv120__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v641) >> (uint(int64(56)) % 64))))
							__sv119, __sv119__h = base.Simd_p_i8x16_replace_lane(__sv120, __sv120__h, v649, base.I32_wrap_i64(int64(base.Ui64(v641)>>(uint(int64(48))%64))))
							__sv118, __sv118__h = base.Simd_p_i8x16_replace_lane(__sv119, __sv119__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v641)>>(uint(int64(40))%64))))
							__sv117, __sv117__h = base.Simd_p_i8x16_replace_lane(__sv118, __sv118__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v641)>>(uint(int64(32))%64))))
							__sv116, __sv116__h = base.Simd_p_i8x16_replace_lane(__sv117, __sv117__h, int32(4), int32(base.Ui32(v661)>>(uint(int32(24))%32)))
							__sv115, __sv115__h = base.Simd_p_i8x16_replace_lane(__sv116, __sv116__h, int32(5), int32(base.Ui32(v661)>>(uint(int32(16))%32)))
							__sv114, __sv114__h = base.Simd_p_i8x16_replace_lane(__sv115, __sv115__h, int32(6), int32(base.Ui32(v661)>>(uint(v670)%32)))
							__sv113, __sv113__h = base.Simd_p_i8x16_replace_lane(__sv114, __sv114__h, int32(7), v661)
							base.Simd_p_v128_store64_lane(m, v621, v676, v676, __sv113, __sv113__h)
							v682 = v621 + v670
							v684 = v627 - v649
							if v684 != 0 {
								v621 = v682
								v624 = v624 + v670
								v627 = v684
								continue
							} else {
								break
							}
							break
						}
						v688 = v682
					}
				} else {
					v594 = v474
					v602 = v4
					v621 = v594
					v624 = v477 + v602<<(uint(int32(3))%32)
					v627 = v26 - v602
					for {
						v641 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 0, 8)))
						v649 = int32(1)
						v661 = base.I32_wrap_i64(v641)
						v670 = int32(8)
						v676 = int32(0)
						__sv128, __sv128__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v641) >> (uint(int64(56)) % 64))))
						__sv127, __sv127__h = base.Simd_p_i8x16_replace_lane(__sv128, __sv128__h, v649, base.I32_wrap_i64(int64(base.Ui64(v641)>>(uint(int64(48))%64))))
						__sv126, __sv126__h = base.Simd_p_i8x16_replace_lane(__sv127, __sv127__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v641)>>(uint(int64(40))%64))))
						__sv125, __sv125__h = base.Simd_p_i8x16_replace_lane(__sv126, __sv126__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v641)>>(uint(int64(32))%64))))
						__sv124, __sv124__h = base.Simd_p_i8x16_replace_lane(__sv125, __sv125__h, int32(4), int32(base.Ui32(v661)>>(uint(int32(24))%32)))
						__sv123, __sv123__h = base.Simd_p_i8x16_replace_lane(__sv124, __sv124__h, int32(5), int32(base.Ui32(v661)>>(uint(int32(16))%32)))
						__sv122, __sv122__h = base.Simd_p_i8x16_replace_lane(__sv123, __sv123__h, int32(6), int32(base.Ui32(v661)>>(uint(v670)%32)))
						__sv121, __sv121__h = base.Simd_p_i8x16_replace_lane(__sv122, __sv122__h, int32(7), v661)
						base.Simd_p_v128_store64_lane(m, v621, v676, v676, __sv121, __sv121__h)
						v682 = v621 + v670
						v684 = v627 - v649
						if v684 != 0 {
							v621 = v682
							v624 = v624 + v670
							v627 = v684
							continue
						} else {
							break
						}
						break
					}
					v688 = v682
				}
			}
		}
	}
	if v25 == int32(0) {
		v922 = v688
	} else {
		v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 132, 4)))
		v711 = int32(0)
		if base.Ui32(v25) < base.Ui32(int32(8)) {
			v828 = v688
			v833 = v711
			v855 = v828
			v856 = v710 + v833<<(uint(int32(3))%32)
			v859 = v25 - v833
			for {
				v873 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 0, 8)))
				v881 = int32(1)
				v893 = base.I32_wrap_i64(v873)
				v902 = int32(8)
				v908 = int32(0)
				__sv136, __sv136__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v873) >> (uint(int64(56)) % 64))))
				__sv135, __sv135__h = base.Simd_p_i8x16_replace_lane(__sv136, __sv136__h, v881, base.I32_wrap_i64(int64(base.Ui64(v873)>>(uint(int64(48))%64))))
				__sv134, __sv134__h = base.Simd_p_i8x16_replace_lane(__sv135, __sv135__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v873)>>(uint(int64(40))%64))))
				__sv133, __sv133__h = base.Simd_p_i8x16_replace_lane(__sv134, __sv134__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v873)>>(uint(int64(32))%64))))
				__sv132, __sv132__h = base.Simd_p_i8x16_replace_lane(__sv133, __sv133__h, int32(4), int32(base.Ui32(v893)>>(uint(int32(24))%32)))
				__sv131, __sv131__h = base.Simd_p_i8x16_replace_lane(__sv132, __sv132__h, int32(5), int32(base.Ui32(v893)>>(uint(int32(16))%32)))
				__sv130, __sv130__h = base.Simd_p_i8x16_replace_lane(__sv131, __sv131__h, int32(6), int32(base.Ui32(v893)>>(uint(v902)%32)))
				__sv129, __sv129__h = base.Simd_p_i8x16_replace_lane(__sv130, __sv130__h, int32(7), v893)
				base.Simd_p_v128_store64_lane(m, v855, v908, v908, __sv129, __sv129__h)
				v914 = v855 + v902
				v916 = v859 - v881
				if v916 != 0 {
					v855 = v914
					v856 = v856 + v902
					v859 = v916
					continue
				} else {
					break
				}
				break
			}
			v922 = v914
		} else {
			v715 = v25 << (uint(int32(3)) % 32)
			if base.Ui32(v710+v715) <= base.Ui32(v688) {
				v721 = v25 & int32(254)
				v724 = v688 + v721<<(uint(int32(3))%32)
				v728 = v688
				v731 = v710
				v734 = v721
				for {
					v748 = int32(0)
					v760 = int32(2)
					v749, v749__h, v757, v757__h, v763, v763__h, v769, v769__h = base.Simd_p_fx644(m, v731, v748)
					v774 = int32(16)
					v775, v775__h = base.Simd_p_i64x2_shr_u(v749, v749__h, v774)
					v781, v781__h = base.Simd_p_i64x2_shr_u(v749, v749__h, int32(8))
					__sv148, __sv148__h = base.Simd_p_fx645(m, v749, v749__h)
					__sv147, __sv147__h = base.Simd_p_i8x16_replace_lane(__sv148, __sv148__h, v760, base.Simd_p_i32x4_extract_lane(v757, v757__h, v748))
					__sv146, __sv146__h = base.Simd_p_i8x16_replace_lane(__sv147, __sv147__h, int32(3), base.Simd_p_i32x4_extract_lane(v763, v763__h, v748))
					__sv145, __sv145__h = base.Simd_p_i8x16_replace_lane(__sv146, __sv146__h, int32(4), base.Simd_p_i32x4_extract_lane(v769, v769__h, v748))
					__sv144, __sv144__h = base.Simd_p_i8x16_replace_lane(__sv145, __sv145__h, int32(5), base.Simd_p_i32x4_extract_lane(v775, v775__h, v748))
					__sv143, __sv143__h = base.Simd_p_i8x16_replace_lane(__sv144, __sv144__h, int32(6), base.Simd_p_i32x4_extract_lane(v781, v781__h, v748))
					__sv142, __sv142__h = base.Simd_p_i8x16_replace_lane(__sv143, __sv143__h, int32(7), base.Simd_p_i32x4_extract_lane(v749, v749__h, v748))
					__sv141, __sv141__h = base.Simd_p_i8x16_replace_lane(__sv142, __sv142__h, int32(10), base.Simd_p_i32x4_extract_lane(v757, v757__h, v760))
					__sv140, __sv140__h = base.Simd_p_i8x16_replace_lane(__sv141, __sv141__h, int32(11), base.Simd_p_i32x4_extract_lane(v763, v763__h, v760))
					__sv139, __sv139__h = base.Simd_p_i8x16_replace_lane(__sv140, __sv140__h, int32(12), base.Simd_p_i32x4_extract_lane(v769, v769__h, v760))
					__sv138, __sv138__h = base.Simd_p_i8x16_replace_lane(__sv139, __sv139__h, int32(13), base.Simd_p_i32x4_extract_lane(v775, v775__h, v760))
					__sv137, __sv137__h = base.Simd_p_i8x16_replace_lane(__sv138, __sv138__h, int32(14), base.Simd_p_i32x4_extract_lane(v781, v781__h, v760))
					v813, v813__h = base.Simd_p_i8x16_replace_lane(__sv137, __sv137__h, int32(15), base.Simd_p_i32x4_extract_lane(v749, v749__h, v760))
					base.Simd_p_v128_store(m, v728, v748, v813, v813__h)
					v821 = v734 - v760
					if v821 != 0 {
						v728 = v728 + v774
						v731 = v731 + v774
						v734 = v821
						continue
					} else {
						break
					}
					break
				}
				if v721 == v25 {
					v922 = v724
				} else {
					v828 = v724
					v833 = v721
					v855 = v828
					v856 = v710 + v833<<(uint(int32(3))%32)
					v859 = v25 - v833
					for {
						v873 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 0, 8)))
						v881 = int32(1)
						v893 = base.I32_wrap_i64(v873)
						v902 = int32(8)
						v908 = int32(0)
						__sv156, __sv156__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v873) >> (uint(int64(56)) % 64))))
						__sv155, __sv155__h = base.Simd_p_i8x16_replace_lane(__sv156, __sv156__h, v881, base.I32_wrap_i64(int64(base.Ui64(v873)>>(uint(int64(48))%64))))
						__sv154, __sv154__h = base.Simd_p_i8x16_replace_lane(__sv155, __sv155__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v873)>>(uint(int64(40))%64))))
						__sv153, __sv153__h = base.Simd_p_i8x16_replace_lane(__sv154, __sv154__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v873)>>(uint(int64(32))%64))))
						__sv152, __sv152__h = base.Simd_p_i8x16_replace_lane(__sv153, __sv153__h, int32(4), int32(base.Ui32(v893)>>(uint(int32(24))%32)))
						__sv151, __sv151__h = base.Simd_p_i8x16_replace_lane(__sv152, __sv152__h, int32(5), int32(base.Ui32(v893)>>(uint(int32(16))%32)))
						__sv150, __sv150__h = base.Simd_p_i8x16_replace_lane(__sv151, __sv151__h, int32(6), int32(base.Ui32(v893)>>(uint(v902)%32)))
						__sv149, __sv149__h = base.Simd_p_i8x16_replace_lane(__sv150, __sv150__h, int32(7), v893)
						base.Simd_p_v128_store64_lane(m, v855, v908, v908, __sv149, __sv149__h)
						v914 = v855 + v902
						v916 = v859 - v881
						if v916 != 0 {
							v855 = v914
							v856 = v856 + v902
							v859 = v916
							continue
						} else {
							break
						}
						break
					}
					v922 = v914
				}
			} else {
				if base.Ui32(v688+v715) <= base.Ui32(v710) {
					v721 = v25 & int32(254)
					v724 = v688 + v721<<(uint(int32(3))%32)
					v728 = v688
					v731 = v710
					v734 = v721
					for {
						v748 = int32(0)
						v760 = int32(2)
						v749, v749__h, v757, v757__h, v763, v763__h, v769, v769__h = base.Simd_p_fx644(m, v731, v748)
						v774 = int32(16)
						v775, v775__h = base.Simd_p_i64x2_shr_u(v749, v749__h, v774)
						v781, v781__h = base.Simd_p_i64x2_shr_u(v749, v749__h, int32(8))
						__sv168, __sv168__h = base.Simd_p_fx645(m, v749, v749__h)
						__sv167, __sv167__h = base.Simd_p_i8x16_replace_lane(__sv168, __sv168__h, v760, base.Simd_p_i32x4_extract_lane(v757, v757__h, v748))
						__sv166, __sv166__h = base.Simd_p_i8x16_replace_lane(__sv167, __sv167__h, int32(3), base.Simd_p_i32x4_extract_lane(v763, v763__h, v748))
						__sv165, __sv165__h = base.Simd_p_i8x16_replace_lane(__sv166, __sv166__h, int32(4), base.Simd_p_i32x4_extract_lane(v769, v769__h, v748))
						__sv164, __sv164__h = base.Simd_p_i8x16_replace_lane(__sv165, __sv165__h, int32(5), base.Simd_p_i32x4_extract_lane(v775, v775__h, v748))
						__sv163, __sv163__h = base.Simd_p_i8x16_replace_lane(__sv164, __sv164__h, int32(6), base.Simd_p_i32x4_extract_lane(v781, v781__h, v748))
						__sv162, __sv162__h = base.Simd_p_i8x16_replace_lane(__sv163, __sv163__h, int32(7), base.Simd_p_i32x4_extract_lane(v749, v749__h, v748))
						__sv161, __sv161__h = base.Simd_p_i8x16_replace_lane(__sv162, __sv162__h, int32(10), base.Simd_p_i32x4_extract_lane(v757, v757__h, v760))
						__sv160, __sv160__h = base.Simd_p_i8x16_replace_lane(__sv161, __sv161__h, int32(11), base.Simd_p_i32x4_extract_lane(v763, v763__h, v760))
						__sv159, __sv159__h = base.Simd_p_i8x16_replace_lane(__sv160, __sv160__h, int32(12), base.Simd_p_i32x4_extract_lane(v769, v769__h, v760))
						__sv158, __sv158__h = base.Simd_p_i8x16_replace_lane(__sv159, __sv159__h, int32(13), base.Simd_p_i32x4_extract_lane(v775, v775__h, v760))
						__sv157, __sv157__h = base.Simd_p_i8x16_replace_lane(__sv158, __sv158__h, int32(14), base.Simd_p_i32x4_extract_lane(v781, v781__h, v760))
						v813, v813__h = base.Simd_p_i8x16_replace_lane(__sv157, __sv157__h, int32(15), base.Simd_p_i32x4_extract_lane(v749, v749__h, v760))
						base.Simd_p_v128_store(m, v728, v748, v813, v813__h)
						v821 = v734 - v760
						if v821 != 0 {
							v728 = v728 + v774
							v731 = v731 + v774
							v734 = v821
							continue
						} else {
							break
						}
						break
					}
					if v721 == v25 {
						v922 = v724
					} else {
						v828 = v724
						v833 = v721
						v855 = v828
						v856 = v710 + v833<<(uint(int32(3))%32)
						v859 = v25 - v833
						for {
							v873 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 0, 8)))
							v881 = int32(1)
							v893 = base.I32_wrap_i64(v873)
							v902 = int32(8)
							v908 = int32(0)
							__sv176, __sv176__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v873) >> (uint(int64(56)) % 64))))
							__sv175, __sv175__h = base.Simd_p_i8x16_replace_lane(__sv176, __sv176__h, v881, base.I32_wrap_i64(int64(base.Ui64(v873)>>(uint(int64(48))%64))))
							__sv174, __sv174__h = base.Simd_p_i8x16_replace_lane(__sv175, __sv175__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v873)>>(uint(int64(40))%64))))
							__sv173, __sv173__h = base.Simd_p_i8x16_replace_lane(__sv174, __sv174__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v873)>>(uint(int64(32))%64))))
							__sv172, __sv172__h = base.Simd_p_i8x16_replace_lane(__sv173, __sv173__h, int32(4), int32(base.Ui32(v893)>>(uint(int32(24))%32)))
							__sv171, __sv171__h = base.Simd_p_i8x16_replace_lane(__sv172, __sv172__h, int32(5), int32(base.Ui32(v893)>>(uint(int32(16))%32)))
							__sv170, __sv170__h = base.Simd_p_i8x16_replace_lane(__sv171, __sv171__h, int32(6), int32(base.Ui32(v893)>>(uint(v902)%32)))
							__sv169, __sv169__h = base.Simd_p_i8x16_replace_lane(__sv170, __sv170__h, int32(7), v893)
							base.Simd_p_v128_store64_lane(m, v855, v908, v908, __sv169, __sv169__h)
							v914 = v855 + v902
							v916 = v859 - v881
							if v916 != 0 {
								v855 = v914
								v856 = v856 + v902
								v859 = v916
								continue
							} else {
								break
							}
							break
						}
						v922 = v914
					}
				} else {
					v828 = v688
					v833 = v711
					v855 = v828
					v856 = v710 + v833<<(uint(int32(3))%32)
					v859 = v25 - v833
					for {
						v873 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 0, 8)))
						v881 = int32(1)
						v893 = base.I32_wrap_i64(v873)
						v902 = int32(8)
						v908 = int32(0)
						__sv184, __sv184__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v873) >> (uint(int64(56)) % 64))))
						__sv183, __sv183__h = base.Simd_p_i8x16_replace_lane(__sv184, __sv184__h, v881, base.I32_wrap_i64(int64(base.Ui64(v873)>>(uint(int64(48))%64))))
						__sv182, __sv182__h = base.Simd_p_i8x16_replace_lane(__sv183, __sv183__h, int32(2), base.I32_wrap_i64(int64(base.Ui64(v873)>>(uint(int64(40))%64))))
						__sv181, __sv181__h = base.Simd_p_i8x16_replace_lane(__sv182, __sv182__h, int32(3), base.I32_wrap_i64(int64(base.Ui64(v873)>>(uint(int64(32))%64))))
						__sv180, __sv180__h = base.Simd_p_i8x16_replace_lane(__sv181, __sv181__h, int32(4), int32(base.Ui32(v893)>>(uint(int32(24))%32)))
						__sv179, __sv179__h = base.Simd_p_i8x16_replace_lane(__sv180, __sv180__h, int32(5), int32(base.Ui32(v893)>>(uint(int32(16))%32)))
						__sv178, __sv178__h = base.Simd_p_i8x16_replace_lane(__sv179, __sv179__h, int32(6), int32(base.Ui32(v893)>>(uint(v902)%32)))
						__sv177, __sv177__h = base.Simd_p_i8x16_replace_lane(__sv178, __sv178__h, int32(7), v893)
						base.Simd_p_v128_store64_lane(m, v855, v908, v908, __sv177, __sv177__h)
						v914 = v855 + v902
						v916 = v859 - v881
						if v916 != 0 {
							v855 = v914
							v856 = v856 + v902
							v859 = v916
							continue
						} else {
							break
						}
						break
					}
					v922 = v914
				}
			}
		}
	}
	if l2&int32(2) == int32(0) {
		v1299 = v922
	} else {
		v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
		v945 = int32(16)
		v948 = int32(-16711936)
		v950 = int32(8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v922)), 0, 4))) = int32(base.Ui32((v944^base.I32_rotr(v944, v945))&v948)>>(uint(v950)%32)) ^ base.I32_rotr(v944, v950)
		v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v922)), 4, 4))) = int32(base.Ui32((v956^base.I32_rotr(v956, v945))&v948)>>(uint(v950)%32)) ^ base.I32_rotr(v956, v950)
		v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v922)), 8, 4))) = int32(base.Ui32((v968^base.I32_rotr(v968, v945))&v948)>>(uint(v950)%32)) ^ base.I32_rotr(v968, v950)
		v980 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 8)))
		v981 = int64(56)
		v985 = int64(48)
		v988 = int32(1)
		v990 = int64(40)
		v993 = int32(2)
		v995 = int64(32)
		v998 = int32(3)
		v1000 = base.I32_wrap_i64(v980)
		v1001 = int32(24)
		v1003 = int32(4)
		v1007 = int32(5)
		v1011 = int32(6)
		v1013 = int32(7)
		v1016 = int32(0)
		__sv192, __sv192__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v980) >> (uint(v981) % 64))))
		__sv191, __sv191__h = base.Simd_p_i8x16_replace_lane(__sv192, __sv192__h, v988, base.I32_wrap_i64(int64(base.Ui64(v980)>>(uint(v985)%64))))
		__sv190, __sv190__h = base.Simd_p_i8x16_replace_lane(__sv191, __sv191__h, v993, base.I32_wrap_i64(int64(base.Ui64(v980)>>(uint(v990)%64))))
		__sv189, __sv189__h = base.Simd_p_i8x16_replace_lane(__sv190, __sv190__h, v998, base.I32_wrap_i64(int64(base.Ui64(v980)>>(uint(v995)%64))))
		__sv188, __sv188__h = base.Simd_p_i8x16_replace_lane(__sv189, __sv189__h, v1003, int32(base.Ui32(v1000)>>(uint(v1001)%32)))
		__sv187, __sv187__h = base.Simd_p_i8x16_replace_lane(__sv188, __sv188__h, v1007, int32(base.Ui32(v1000)>>(uint(v945)%32)))
		__sv186, __sv186__h = base.Simd_p_i8x16_replace_lane(__sv187, __sv187__h, v1011, int32(base.Ui32(v1000)>>(uint(v950)%32)))
		__sv185, __sv185__h = base.Simd_p_i8x16_replace_lane(__sv186, __sv186__h, v1013, v1000)
		base.Simd_p_v128_store64_lane(m, v922, int32(12), v1016, __sv185, __sv185__h)
		v1018 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 8)))
		v1038 = base.I32_wrap_i64(v1018)
		__sv200, __sv200__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v1018) >> (uint(v981) % 64))))
		__sv199, __sv199__h = base.Simd_p_i8x16_replace_lane(__sv200, __sv200__h, v988, base.I32_wrap_i64(int64(base.Ui64(v1018)>>(uint(v985)%64))))
		__sv198, __sv198__h = base.Simd_p_i8x16_replace_lane(__sv199, __sv199__h, v993, base.I32_wrap_i64(int64(base.Ui64(v1018)>>(uint(v990)%64))))
		__sv197, __sv197__h = base.Simd_p_i8x16_replace_lane(__sv198, __sv198__h, v998, base.I32_wrap_i64(int64(base.Ui64(v1018)>>(uint(v995)%64))))
		__sv196, __sv196__h = base.Simd_p_i8x16_replace_lane(__sv197, __sv197__h, v1003, int32(base.Ui32(v1038)>>(uint(v1001)%32)))
		__sv195, __sv195__h = base.Simd_p_i8x16_replace_lane(__sv196, __sv196__h, v1007, int32(base.Ui32(v1038)>>(uint(v945)%32)))
		__sv194, __sv194__h = base.Simd_p_i8x16_replace_lane(__sv195, __sv195__h, v1011, int32(base.Ui32(v1038)>>(uint(v950)%32)))
		__sv193, __sv193__h = base.Simd_p_i8x16_replace_lane(__sv194, __sv194__h, v1013, v1038)
		base.Simd_p_v128_store64_lane(m, v922, int32(20), v1016, __sv193, __sv193__h)
		v1056 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 176, 8)))
		v1076 = base.I32_wrap_i64(v1056)
		__sv208, __sv208__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v1056) >> (uint(v981) % 64))))
		__sv207, __sv207__h = base.Simd_p_i8x16_replace_lane(__sv208, __sv208__h, v988, base.I32_wrap_i64(int64(base.Ui64(v1056)>>(uint(v985)%64))))
		__sv206, __sv206__h = base.Simd_p_i8x16_replace_lane(__sv207, __sv207__h, v993, base.I32_wrap_i64(int64(base.Ui64(v1056)>>(uint(v990)%64))))
		__sv205, __sv205__h = base.Simd_p_i8x16_replace_lane(__sv206, __sv206__h, v998, base.I32_wrap_i64(int64(base.Ui64(v1056)>>(uint(v995)%64))))
		__sv204, __sv204__h = base.Simd_p_i8x16_replace_lane(__sv205, __sv205__h, v1003, int32(base.Ui32(v1076)>>(uint(v1001)%32)))
		__sv203, __sv203__h = base.Simd_p_i8x16_replace_lane(__sv204, __sv204__h, v1007, int32(base.Ui32(v1076)>>(uint(v945)%32)))
		__sv202, __sv202__h = base.Simd_p_i8x16_replace_lane(__sv203, __sv203__h, v1011, int32(base.Ui32(v1076)>>(uint(v950)%32)))
		__sv201, __sv201__h = base.Simd_p_i8x16_replace_lane(__sv202, __sv202__h, v1013, v1076)
		base.Simd_p_v128_store64_lane(m, v922, int32(28), v1016, __sv201, __sv201__h)
		v1094 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 8)))
		v1114 = base.I32_wrap_i64(v1094)
		__sv216, __sv216__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v1094) >> (uint(v981) % 64))))
		__sv215, __sv215__h = base.Simd_p_i8x16_replace_lane(__sv216, __sv216__h, v988, base.I32_wrap_i64(int64(base.Ui64(v1094)>>(uint(v985)%64))))
		__sv214, __sv214__h = base.Simd_p_i8x16_replace_lane(__sv215, __sv215__h, v993, base.I32_wrap_i64(int64(base.Ui64(v1094)>>(uint(v990)%64))))
		__sv213, __sv213__h = base.Simd_p_i8x16_replace_lane(__sv214, __sv214__h, v998, base.I32_wrap_i64(int64(base.Ui64(v1094)>>(uint(v995)%64))))
		__sv212, __sv212__h = base.Simd_p_i8x16_replace_lane(__sv213, __sv213__h, v1003, int32(base.Ui32(v1114)>>(uint(v1001)%32)))
		__sv211, __sv211__h = base.Simd_p_i8x16_replace_lane(__sv212, __sv212__h, v1007, int32(base.Ui32(v1114)>>(uint(v945)%32)))
		__sv210, __sv210__h = base.Simd_p_i8x16_replace_lane(__sv211, __sv211__h, v1011, int32(base.Ui32(v1114)>>(uint(v950)%32)))
		__sv209, __sv209__h = base.Simd_p_i8x16_replace_lane(__sv210, __sv210__h, v1013, v1114)
		base.Simd_p_v128_store64_lane(m, v922, int32(36), v1016, __sv209, __sv209__h)
		v1132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 8)))
		v1152 = base.I32_wrap_i64(v1132)
		__sv224, __sv224__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v1132) >> (uint(v981) % 64))))
		__sv223, __sv223__h = base.Simd_p_i8x16_replace_lane(__sv224, __sv224__h, v988, base.I32_wrap_i64(int64(base.Ui64(v1132)>>(uint(v985)%64))))
		__sv222, __sv222__h = base.Simd_p_i8x16_replace_lane(__sv223, __sv223__h, v993, base.I32_wrap_i64(int64(base.Ui64(v1132)>>(uint(v990)%64))))
		__sv221, __sv221__h = base.Simd_p_i8x16_replace_lane(__sv222, __sv222__h, v998, base.I32_wrap_i64(int64(base.Ui64(v1132)>>(uint(v995)%64))))
		__sv220, __sv220__h = base.Simd_p_i8x16_replace_lane(__sv221, __sv221__h, v1003, int32(base.Ui32(v1152)>>(uint(v1001)%32)))
		__sv219, __sv219__h = base.Simd_p_i8x16_replace_lane(__sv220, __sv220__h, v1007, int32(base.Ui32(v1152)>>(uint(v945)%32)))
		__sv218, __sv218__h = base.Simd_p_i8x16_replace_lane(__sv219, __sv219__h, v1011, int32(base.Ui32(v1152)>>(uint(v950)%32)))
		__sv217, __sv217__h = base.Simd_p_i8x16_replace_lane(__sv218, __sv218__h, v1013, v1152)
		base.Simd_p_v128_store64_lane(m, v922, int32(44), v1016, __sv217, __sv217__h)
		v1171 = v922 + int32(52)
		if v33 == v1016 {
			v1299 = v1171
		} else {
			if v33 != int32(1) {
				v1178 = v32 & int32(1)
				v1181 = int32(0)
				v1186 = v1181
				v1192 = v1181
				for {
					v1206 = v1186 + v922
					v1209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
					v1211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1209+v1186)), 0, 4)))
					v1212 = int32(16)
					v1215 = int32(-16711936)
					v1217 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1206+int32(52))), 0, 4))) = int32(base.Ui32((v1211^base.I32_rotr(v1211, v1212))&v1215)>>(uint(v1217)%32)) ^ base.I32_rotr(v1211, v1217)
					v1225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
					v1229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1225+v1186+int32(4))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1206+int32(56))), 0, 4))) = int32(base.Ui32((v1229^base.I32_rotr(v1229, v1212))&v1215)>>(uint(v1217)%32)) ^ base.I32_rotr(v1229, v1217)
					v1242 = v1186 + v1217
					v1244 = v1192 - int32(2)
					if v1178-v32-v31 != v1244 {
						v1186 = v1242
						v1192 = v1244
						continue
					} else {
						break
					}
					break
				}
				v1248 = v1242 + v922 + int32(52)
				if v1178 == int32(0) {
					v1299 = v1248
				} else {
					v1256 = v1248
					v1259 = int32(0) - v1244
					v1276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
					v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1276+v1259<<(uint(int32(2))%32))), 0, 4)))
					v1286 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 0, 4))) = int32(base.Ui32((v1280^base.I32_rotr(v1280, int32(16)))&int32(-16711936))>>(uint(v1286)%32)) ^ base.I32_rotr(v1280, v1286)
					v1299 = v1256 + int32(4)
				}
			} else {
				v1256 = v1171
				v1259 = int32(0)
				v1276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4)))
				v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1276+v1259<<(uint(int32(2))%32))), 0, 4)))
				v1286 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 0, 4))) = int32(base.Ui32((v1280^base.I32_rotr(v1280, int32(16)))&int32(-16711936))>>(uint(v1286)%32)) ^ base.I32_rotr(v1280, v1286)
				v1299 = v1256 + int32(4)
			}
		}
	}
	v1317 = v1299 - v41
	if l2&int32(1) != 0 {
		v1322 = F_my_pwrite(m, l0, v41, v1317, int64(0), int32(2052))
		mBase = m.M
		v1325 = m.ExcPending
		if v1325 != 0 {
			return int32(0)
		} else {
			v1329 = v1322
			m.G0 = v24
			return base.B2i32(v1329 != int32(0))
		}
	} else {
		v1327 = F_my_write(m, l0, v41, v1317, int32(4))
		mBase = m.M
		v1328 = m.ExcPending
		if v1328 != 0 {
			return int32(0)
		} else {
			v1329 = v1327
			m.G0 = v24
			return base.B2i32(v1329 != int32(0))
		}
	}
}
func F_mi_too_big_key_for_sort(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int64
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v24 int32
	_ = v24
	var v32 int64
	_ = v32
	var v36 int32
	_ = v36
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 18, 2))))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	switch v7 - int32(2) {
	case 0:
		v36 = int32(1)
		return v36
	default:
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
		if v24&int32(40) == int32(0) {
			return int32(0)
		} else {
			v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542144, 0, 8)))
			v36 = base.B2i32(base.Ui64(v32) < base.Ui64(l1*base.I64_extend_i32_u(v5)))
			return v36
		}
	case 2:
		v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18542144, 0, 8)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 4)))
		return base.B2i32(base.Ui64(v11) < base.Ui64(l1*base.I64_extend_i32_u(v5+v14*int32(31)-int32(254))))
	}
}
func F_mi_unique_comp(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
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
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v222 int32
	_ = v222
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v14) < base.Ui32(v15) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v222
L2:
	;
	v24 = v14
	goto L5
L3:
	;
	goto L4
L4:
	;
	v222 = int32(0)
	goto L1
L5:
	;
	v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 2))))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 1))))
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 21, 1))))
	if v32 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	goto L4
L7:
	;
	v200 = v24 + int32(24)
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v200) < base.Ui32(v201) {
		v24 = v200
		goto L5
	} else {
		goto L74
	}
L8:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v50 = l2 + v49
	v51 = l1 + v49
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 14, 2))))
	if v52&int32(8) != 0 {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	v35 = int32(1)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v36)), 0, 1))))
	v39 = v38 & v32
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v36)), 0, 1))))
	if v39 != v41&v32 {
		v222 = v35
		goto L1
	} else {
		goto L10
	}
L10:
	;
	if v39 == int32(0) {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	if l3 != 0 {
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v222 = v35
	goto L1
L13:
	;
	switch v31 - int32(1) {
	case 0:
		goto L60
	default:
		goto L61
	case 14, 16:
		goto L62
	}
L14:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 22, 1))))
	if v55 == int32(1) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	goto L16
L16:
	;
	if v52&int32(32) == int32(0) {
		goto L27
	} else {
		goto L28
	}
L17:
	;
	if base.Ui32(v72) < base.Ui32(v30) {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v58 = int32(1)
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	v70 = v50 + v58
	v71 = v61
	v72 = v60
	v73 = v51 + v58
	goto L17
L19:
	;
	goto L20
L20:
	;
	v64 = int32(2)
	v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
	v67 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
	v70 = v50 + v64
	v71 = v67
	v72 = v66
	v73 = v51 + v64
	goto L17
L21:
	;
	v75 = v72
	goto L23
L22:
	;
	v75 = v30
	goto L23
L23:
	;
	if base.Ui32(v71) < base.Ui32(v30) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v77 = v71
	goto L26
L25:
	;
	v77 = v30
	goto L26
L26:
	;
	v132 = v70
	v134 = v73
	v135 = v30
	v136 = v77
	v137 = v75
	goto L13
L27:
	;
	v132 = v50
	v134 = v51
	v135 = v30
	v136 = v30
	v137 = v30
	goto L13
L28:
	;
	goto L29
L29:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 22, 1))))
	switch v82 - int32(1) {
	case 0:
		goto L35
	case 1:
		goto L34
	case 2:
		goto L33
	case 3:
		goto L32
	default:
		v96 = int32(0)
		goto L31
	}
L30:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 22, 1))))
	switch v99 - int32(1) {
	case 0:
		goto L41
	case 1:
		goto L40
	case 2:
		goto L39
	case 3:
		goto L38
	default:
		v113 = int32(0)
		goto L37
	}
L31:
	;
	v98 = v96
	goto L30
L32:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v96 = v95
	goto L31
L33:
	;
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(2))), 0, 1))))
	v98 = v88 | v91<<(uint(int32(16))%32)
	goto L30
L34:
	;
	v87 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
	v98 = v87
	goto L30
L35:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	v98 = v86
	goto L30
L36:
	;
	v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 2))))
	if base.Ui32(v115) < base.Ui32(v116) {
		goto L42
	} else {
		goto L43
	}
L37:
	;
	v115 = v113
	goto L36
L38:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v113 = v112
	goto L37
L39:
	;
	v105 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(2))), 0, 1))))
	v115 = v105 | v108<<(uint(int32(16))%32)
	goto L36
L40:
	;
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 2))))
	v115 = v104
	goto L36
L41:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v115 = v103
	goto L36
L42:
	;
	v118 = v115
	goto L44
L43:
	;
	v118 = v116
	goto L44
L44:
	;
	if v116 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v119 = v118
	goto L47
L46:
	;
	v119 = v115
	goto L47
L47:
	;
	if base.Ui32(v98) < base.Ui32(v116) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v121 = v98
	goto L50
L49:
	;
	v121 = v116
	goto L50
L50:
	;
	if v116 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v122 = v121
	goto L53
L52:
	;
	v122 = v98
	goto L53
L53:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 22, 1))))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v123)), 0, 4)))
	if v125 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v127 = v125
	goto L56
L55:
	;
	v127 = int32(8951523)
	goto L56
L56:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+v51)), 0, 4)))
	if v129 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v131 = v129
	goto L59
L58:
	;
	v131 = int32(8951523)
	goto L59
L59:
	;
	v132 = v127
	v134 = v131
	v135 = v116
	v136 = v122
	v137 = v119
	goto L13
L60:
	;
	v177 = int32(1)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 88, 4)))
	v180 = base.I32_div_u_s(v135, v179)
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 108, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 12, 4)))
	v184 = m.T0[v183].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v178, v134, v136, v132, v137, v180, v177)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L63
	} else {
		goto L72
	}
L61:
	;
	v151 = int32(1)
	if v136 != v137 {
		v222 = v151
		goto L1
	} else {
		goto L66
	}
L62:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 108, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4)))
	v143 = m.T0[v142].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v140, v134, v136, v132, v137)
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	return int32(0)
L64:
	;
	if v143 == int32(0) {
		goto L7
	} else {
		goto L65
	}
L65:
	;
	return int32(1)
L66:
	;
	if v136 == int32(0) {
		goto L7
	} else {
		goto L67
	}
L67:
	;
	v159 = v132
	v161 = v134
	v164 = v136
	goto L68
L68:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 1))))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 1))))
	if v168 != v169 {
		v222 = v151
		goto L1
	} else {
		goto L70
	}
L69:
	;
	goto L7
L70:
	;
	v171 = int32(1)
	v176 = v164 - v171
	if v176 != 0 {
		v159 = v159 + v171
		v161 = v161 + v171
		v164 = v176
		goto L68
	} else {
		goto L71
	}
L71:
	;
	goto L69
L72:
	;
	if v184 != 0 {
		v222 = v177
		goto L1
	} else {
		goto L73
	}
L73:
	;
	goto L7
L74:
	;
	goto L6
}
