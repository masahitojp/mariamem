package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN8Datafile14open_read_onlyEb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(160)
	m.G0 = v8
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 155, 1))) = uint8(v3)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v12 == v3 {
		v84 = int32(11)
		m.G0 = v8 + int32(160)
		return v84
	} else {
		v16 = int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v16
		v22 = F__Z44os_file_create_simple_no_error_handling_funcPKc16os_file_create_tmbPb(m, v12, int32(333), v16, v8+int32(155))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v22
			v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 155, 1))))
			if v27 == int32(1) {
				v30 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))) = uint8(v30)
				v34 = F_fstat(m, v22, l0-int32(-64))
				mBase = m.M
				v84 = int32(0)
				m.G0 = v8 + int32(160)
				return v84
			} else {
				v36 = int32(61)
				if l1 == int32(0) {
					v84 = v36
					m.G0 = v8 + int32(160)
					return v84
				} else {
					v41 = F__Z22os_file_get_last_errorbb(m, int32(1), int32(0))
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v41
						v45 = v8 + int32(12)
						base.MemoryFill(m, v45, int32(0), int32(140))
						v51 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v45)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = int32(8911110)
							v57 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v51, v8+int32(156))
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								v74 = int32(m.ExcTag)
								v75 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v8
								F__ZN2ib5errorD2Ev(m, v51)
								mBase = m.M
								v79 = m.ExcPending
								if v79 != 0 {
								} else {
									{
										m.ExcTag = uint32(v74)
										m.ExcVals[0] = uint64(v75)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v61 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v57, l0+int32(4))
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									v74 = int32(m.ExcTag)
									v75 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v8
									F__ZN2ib5errorD2Ev(m, v51)
									mBase = m.M
									v79 = m.ExcPending
									if v79 != 0 {
									} else {
										{
											m.ExcTag = uint32(v74)
											m.ExcVals[0] = uint64(v75)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4))) = int32(8927182)
									v67 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v61, v8+int32(156))
									mBase = m.M
									v68 = m.ExcPending
									if v68 != 0 {
										v74 = int32(m.ExcTag)
										v75 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v8
										F__ZN2ib5errorD2Ev(m, v51)
										mBase = m.M
										v79 = m.ExcPending
										if v79 != 0 {
										} else {
											{
												m.ExcTag = uint32(v74)
												m.ExcVals[0] = uint64(v75)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v71 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v67, l0+int32(52))
										mBase = m.M
										v72 = m.ExcPending
										if v72 != 0 {
											v74 = int32(m.ExcTag)
											v75 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v8
											F__ZN2ib5errorD2Ev(m, v51)
											mBase = m.M
											v79 = m.ExcPending
											if v79 != 0 {
											} else {
												{
													m.ExcTag = uint32(v74)
													m.ExcVals[0] = uint64(v75)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											F__ZN2ib5errorD2Ev(m, v51)
											mBase = m.M
											v82 = m.ExcPending
											if v82 != 0 {
												return int32(0)
											} else {
												v84 = v36
												m.G0 = v8 + int32(160)
												return v84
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
func F__ZN8Datafile21validate_for_recoveryEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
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
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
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
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v237 int64
	_ = v237
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v273 int64
	_ = v273
	var v276 int32
	_ = v276
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v291 int64
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v329 int32
	_ = v329
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int64
	_ = v360
	var v361 int32
	_ = v361
	var v362 int64
	_ = v362
	var v363 int64
	_ = v363
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v397 int64
	_ = v397
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v411 int32
	_ = v411
	var v436 int32
	_ = v436
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v512 int64
	_ = v512
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int64
	_ = v597
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v612 int32
	_ = v612
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v629 int32
	_ = v629
	var v633 int32
	_ = v633
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v668 int32
	_ = v668
	var v674 int32
	_ = v674
	var v683 int32
	_ = v683
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v721 int64
	_ = v721
	var v725 int32
	_ = v725
	var v730 int32
	_ = v730
	var v734 int32
	_ = v734
	var v737 int64
	_ = v737
	var v740 int32
	_ = v740
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v772 int64
	_ = v772
	var v776 int32
	_ = v776
	var v779 int32
	_ = v779
	var v788 int32
	_ = v788
	var v801 int32
	_ = v801
	var v805 int32
	_ = v805
	var v822 int32
	_ = v822
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v849 int32
	_ = v849
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v864 int32
	_ = v864
	var v865 int32
	_ = v865
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v879 int32
	_ = v879
	var v880 int64
	_ = v880
	var v884 int32
	_ = v884
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v895 int32
	_ = v895
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v912 int64
	_ = v912
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v937 int32
	_ = v937
	var v941 int32
	_ = v941
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v964 int32
	_ = v964
	var v967 int32
	_ = v967
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v989 int32
	_ = v989
	var v992 int32
	_ = v992
	var v997 int32
	_ = v997
	var v1011 int32
	_ = v1011
	var v1013 int32
	_ = v1013
	var v1015 int32
	_ = v1015
	var v1020 int32
	_ = v1020
	var v1024 int32
	_ = v1024
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1040 int32
	_ = v1040
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1055 int32
	_ = v1055
	var v1058 int32
	_ = v1058
	var v1062 int32
	_ = v1062
	var v1063 int32
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1065 int32
	_ = v1065
	var v1067 int32
	_ = v1067
	var v1070 int32
	_ = v1070
	var v1071 int32
	_ = v1071
	var v1077 int32
	_ = v1077
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1086 int32
	_ = v1086
	var v1092 int32
	_ = v1092
	var v1094 int32
	_ = v1094
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1098 int32
	_ = v1098
	var v1100 int32
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1104 int32
	_ = v1104
	var v1106 int32
	_ = v1106
	var v1114 int32
	_ = v1114
	var v1115 int32
	_ = v1115
	var v1123 int32
	_ = v1123
	var v1125 int32
	_ = v1125
	var v1128 int32
	_ = v1128
	var v1129 int32
	_ = v1129
	var v1131 int32
	_ = v1131
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	var v1141 int32
	_ = v1141
	var v1143 int32
	_ = v1143
	var v1145 int32
	_ = v1145
	var v1146 int32
	_ = v1146
	var v1149 int32
	_ = v1149
	var v1151 int32
	_ = v1151
	var v1167 int32
	_ = v1167
	var v1175 int32
	_ = v1175
	var v1189 int32
	_ = v1189
	var v1194 int32
	_ = v1194
	var v1198 int32
	_ = v1198
	var v1213 int32
	_ = v1213
	var v1234 int32
	_ = v1234
	var v1235 int64
	_ = v1235
	var v1239 int32
	_ = v1239
	var v1240 int32
	_ = v1240
	var v1241 int32
	_ = v1241
	var v1243 int32
	_ = v1243
	var v1248 int32
	_ = v1248
	var v1286 int32
	_ = v1286
	var v1293 int32
	_ = v1293
	var v1296 int32
	_ = v1296
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1313 int32
	_ = v1313
	var v1327 int32
	_ = v1327
	var v1329 int32
	_ = v1329
	var v1330 int32
	_ = v1330
	var v1332 int32
	_ = v1332
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1336 int32
	_ = v1336
	var v1346 int32
	_ = v1346
	var v1352 int32
	_ = v1352
	var v1356 int32
	_ = v1356
	var v1360 int32
	_ = v1360
	var v1363 int64
	_ = v1363
	var v1365 int32
	_ = v1365
	var v1369 int32
	_ = v1369
	var v1370 int32
	_ = v1370
	var v1373 int32
	_ = v1373
	var v1383 int32
	_ = v1383
	v2 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v24 = F__ZN8Datafile19validate_first_pageEPKh(m, l0, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v1383 + int32(16)
	return v1373
L2:
	;
	return int32(0)
L3:
	;
	if v24 == int32(39) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v1373 = v24
	v1383 = v21
	goto L1
L5:
	;
	goto L6
L6:
	;
	if v24 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v1352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1334)), 48, 4)))
	if v1352 == int32(0) {
		goto L352
	} else {
		goto L353
	}
L8:
	;
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	if v354 != 0 {
		v1301 = l0
		v1304 = v353
		v1305 = v24
		v1313 = v21
		goto L89
	} else {
		goto L90
	}
L9:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))))
	if v32 != int32(1) {
		v1373 = v2
		v1383 = v21
		goto L1
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v38 != 0 {
		v353 = v38
		goto L8
	} else {
		goto L14
	}
L12:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v35 == int32(0) {
		v1373 = v2
		v1383 = v21
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v353 = v35
	goto L8
L14:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v41 = int32(0)
	v42 = m.G0
	v44 = v42 - int32(32)
	m.G0 = v44
	v46 = F__Z16os_file_get_sizei(m, v40)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L2
	} else {
		goto L15
	}
L15:
	;
	if v46 != int64(-1) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739316, 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739328, 0, 4)))
	v58 = v51 + int32(base.Ui32(v53)>>(uint(int32(8))%32))&int32(16777212)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739320, 0, 4)))
	if v51 != v60 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v329 = v41
	goto L18
L18:
	;
	m.G0 = v44 + int32(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v329
	if v329 == int32(0) {
		v1373 = v24
		v1383 = v21
		goto L1
	} else {
		goto L88
	}
L19:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739332, 0, 4)))
	v64 = v63 + v53
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(base.Ui32(v64)>>(uint(int32(8))%32))&int32(16777212))), 0, 4)))
	v71 = int32(1023)
	v73 = int32(2)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v82 = v76 + v53&v71<<(uint(v73)%32)
	v83 = v70 + v64&v71<<(uint(v73)%32)
	goto L21
L20:
	;
	v82 = v41
	v83 = v2
	goto L21
L21:
	;
	goto L23
L22:
	;
	v329 = v320
	goto L18
L23:
	;
	v87 = v82
	v91 = v58
	goto L26
L24:
	;
	v320 = v239
	goto L22
L25:
	;
	m.ExcPending = 0
	m.G0 = v44
	F__ZSt9terminatev(m)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L2
	} else {
		goto L87
	}
L26:
	;
	if v87 == v83 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v250
	F__Z15sql_print_errorPKcz(m, int32(8533982), v44)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L25
	} else {
		goto L86
	}
L28:
	;
	v320 = int32(0)
	goto L22
L29:
	;
	goto L30
L30:
	;
	v104 = int32(0)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 34, 4)))
	if v106 == v104 {
		v276 = v104
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L27
L32:
	;
	if v276 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L33:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	if v109 != 0 {
		v276 = v104
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 54, 4)))
	v111 = int32(16)
	v116 = int32(8)
	v120 = int32(base.Ui32((v110^base.I32_rotr(v110, v111))&int32(-16711936))>>(uint(v116)%32)) ^ base.I32_rotr(v110, v116)
	if v120&v111 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	if base.Ui64(v46) < base.Ui64(base.I64_extend_i32_u(v144<<(uint(int32(2))%32))) {
		v276 = v104
		goto L32
	} else {
		goto L43
	}
L36:
	;
	v127 = v120&int32(15) - int32(3)
	if base.Ui32(int32(5)) <= base.Ui32(v127) {
		v144 = int32(0)
		goto L35
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v137 = int32(base.Ui32(v120)>>(uint(int32(1))%32)) & int32(7)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v137 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127<<(uint(int32(2))%32))), 16856552, 4)))
	v144 = v132
	goto L35
L40:
	;
	v141 = int32(512) << (uint(v137) % 32)
	goto L42
L41:
	;
	v141 = v140
	goto L42
L42:
	;
	v144 = v141
	goto L35
L43:
	;
	v152 = v144 * int32(3)
	v153 = F___wrap_posix_memalign(m, v44+int32(28), v144, v152)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L25
	} else {
		goto L44
	}
L44:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4)))
	if v153 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v158 = int32(0)
	goto L47
L46:
	;
	v158 = v157
	goto L47
L47:
	;
	v161 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16856444), v40, v158, base.I64_extend_i32_u(v144), v152, int32(0))
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L25
	} else {
		goto L48
	}
L48:
	;
	if v161 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v276 = v158
	goto L32
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4))) = v158
	v166 = v44 + int32(20)
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617392, 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
	v171 = F_memcmp(m, v167, v169, v170)
	mBase = m.M
	goto L53
L52:
	;
	if v158 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L53:
	;
	if v171 == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 4, 4)))
	if v174 != int32(16777216) {
		v276 = v157
		goto L32
	} else {
		goto L55
	}
L55:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 34, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 34, 4)))
	if v177 != v178 {
		v276 = v157
		goto L32
	} else {
		goto L56
	}
L56:
	;
	v181 = F__Z21buf_page_is_corruptedbPKhj(m, int32(0), v157, v120)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L25
	} else {
		goto L57
	}
L57:
	;
	if v181 != 0 {
		v276 = v157
		goto L32
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4))) = v144
	v184 = v144 + v158
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4))) = v184
	v187 = v44 + int32(20)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617392, 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4)))
	v192 = F_memcmp(m, v188, v190, v191)
	mBase = m.M
	goto L59
L59:
	;
	if v192 == int32(0) {
		goto L52
	} else {
		goto L60
	}
L60:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 4, 4)))
	if v195 != int32(33554432) {
		v276 = v157
		goto L32
	} else {
		goto L61
	}
L61:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 34, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 34, 4)))
	if v198 != v199 {
		v276 = v157
		goto L32
	} else {
		goto L62
	}
L62:
	;
	v202 = F__Z21buf_page_is_corruptedbPKhj(m, int32(0), v184, v120)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L25
	} else {
		goto L63
	}
L63:
	;
	if v202 != 0 {
		v276 = v157
		goto L32
	} else {
		goto L64
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4))) = v144
	v207 = v158 + v144<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 20, 4))) = v207
	v210 = v44 + int32(20)
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617392, 0, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 4, 4)))
	v215 = F_memcmp(m, v211, v213, v214)
	mBase = m.M
	goto L65
L65:
	;
	if v215 == int32(0) {
		goto L52
	} else {
		goto L66
	}
L66:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 4, 4)))
	if v218 != int32(50331648) {
		v276 = v157
		goto L32
	} else {
		goto L67
	}
L67:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 34, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 34, 4)))
	if v221 != v222 {
		v276 = v157
		goto L32
	} else {
		goto L68
	}
L68:
	;
	v225 = F__Z21buf_page_is_corruptedbPKhj(m, int32(0), v207, v120)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L25
	} else {
		goto L69
	}
L69:
	;
	if v225 != 0 {
		v276 = v157
		goto L32
	} else {
		goto L70
	}
L70:
	;
	if v158 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v239 = int32(0)
	v246 = int32(8)
	v250 = int32(base.Ui32((v106^base.I32_rotr(v106, int32(16)))&int32(-16711936))>>(uint(v246)%32)) ^ base.I32_rotr(v106, v246)
	v257 = F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh(m, int32(18739312), base.I64_extend_i32_u(v250)<<(uint(int64(32))%64), int64(-1), v239, v239)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L25
	} else {
		goto L75
	}
L72:
	;
	F_dlfree(m, v158)
	mBase = m.M
	goto L71
L73:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v230 == int32(0) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v234 = F_malloc_usable_size(m, v158)
	mBase = m.M
	v237 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v234))
	goto L72
L75:
	;
	if v257 == int32(0) {
		goto L31
	} else {
		goto L76
	}
L76:
	;
	v320 = v250
	goto L22
L77:
	;
	v320 = int32(0)
	goto L22
L78:
	;
	F_dlfree(m, v158)
	mBase = m.M
	goto L77
L79:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v266 == int32(0) {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v270 = F_malloc_usable_size(m, v158)
	mBase = m.M
	v273 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v270))
	goto L78
L81:
	;
	v294 = v87 + int32(4)
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	if v294-v295 != int32(4096) {
		v87 = v294
		goto L26
	} else {
		goto L85
	}
L82:
	;
	F_dlfree(m, v276)
	mBase = m.M
	goto L81
L83:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v284 == int32(0) {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	v288 = F_malloc_usable_size(m, v276)
	mBase = m.M
	v291 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v288))
	goto L82
L85:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 4)))
	v87 = v299
	v91 = v91 + int32(4)
	goto L26
L86:
	;
	goto L24
L87:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L88:
	;
	v350 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 1))) = uint8(v350)
	v1334 = l0
	v1336 = v350
	v1346 = v21
	goto L7
L89:
	;
	if v1304 == int32(-1) {
		goto L343
	} else {
		goto L344
	}
L90:
	;
	v355 = m.G0
	v357 = v355 - int32(176)
	m.G0 = v357
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v360 = F__Z16os_file_get_sizei(m, v359)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L2
	} else {
		goto L94
	}
L91:
	;
	m.G0 = v357 + int32(176)
	if v1286 == int32(0) {
		goto L338
	} else {
		goto L339
	}
L92:
	;
	v1286 = int32(37)
	goto L91
L93:
	;
	F__ZN2ib5errorD2Ev(m, v377)
	mBase = m.M
	v1248 = m.ExcPending
	if v1248 != 0 {
		goto L2
	} else {
		goto L337
	}
L94:
	;
	v362 = int64(1)
	v363 = v360 + v362
	if base.Ui64(v363) <= base.Ui64(v362) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	if base.I32_wrap_i64(v363) == int32(1) {
		v1286 = int32(0)
		goto L91
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v405 = v357 + int32(20)
	goto L107
L98:
	;
	v371 = v357 + int32(32)
	base.MemoryFill(m, v371, int32(0), int32(140))
	v377 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v371)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L2
	} else {
		goto L99
	}
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 16, 4))) = int32(8910373)
	goto L100
L100:
	;
	v383 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v377, v357+int32(16))
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v396 = int32(m.ExcTag)
	v397 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v357
	F__ZN2ib5errorD2Ev(m, v377)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L2
	} else {
		goto L106
	}
L103:
	;
	v387 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v383, l0+int32(4))
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 16, 4))) = int32(8911146)
	v393 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v387, v357+int32(16))
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L102
	} else {
		goto L105
	}
L105:
	;
	goto L93
L106:
	;
	{
		m.ExcTag = uint32(v396)
		m.ExcVals[0] = uint64(v397)
		m.ExcPending = 1
	}
	goto L2
L107:
	;
	v411 = int32(1024)
	goto L110
L109:
	;
	v1234 = int32(m.ExcTag)
	v1235 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v357
	v1239 = v357 + int32(16)
	v1240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 20, 4)))
	if v1240 != 0 {
		goto L334
	} else {
		goto L335
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 28, 4))) = v411
	if base.Ui32(int32(65536)) < base.Ui32(v411) {
		goto L92
	} else {
		goto L112
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 16, 4))) = v405
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 12, 4))) = int32(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 8, 4))) = int32(0)
	v436 = v411 << (uint(int32(6)) % 32)
	if base.Ui64(v360) < base.Ui64(base.I64_extend_i32_u(v436)) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v442 = int32(64)
	v443 = v436
	goto L116
L114:
	;
	goto L115
L115:
	;
	v482 = v357 + int32(32)
	base.MemoryFill(m, v482, int32(0), int32(140))
	v488 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v482)
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L109
	} else {
		goto L119
	}
L116:
	;
	v459 = v442 - int32(1)
	v460 = v443 - v411
	if base.Ui32(base.I32_wrap_i64(v360)) < base.Ui32(v460) {
		v442 = v459
		v443 = v460
		goto L116
	} else {
		goto L118
	}
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 12, 4))) = v459
	goto L115
L118:
	;
	goto L117
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 172, 4))) = int32(8807095)
	goto L120
L120:
	;
	v494 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v488, v357+int32(172))
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	F__ZN2ib4infoD2Ev(m, v488)
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L109
	} else {
		goto L128
	}
L122:
	;
	v511 = int32(m.ExcTag)
	v512 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v357
	F__ZN2ib4infoD2Ev(m, v488)
	mBase = m.M
	v516 = m.ExcPending
	if v516 != 0 {
		goto L109
	} else {
		goto L127
	}
L123:
	;
	v498 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v494, v357+int32(28))
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 172, 4))) = int32(8807063)
	v504 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v498, v357+int32(172))
	mBase = m.M
	v505 = m.ExcPending
	if v505 != 0 {
		goto L122
	} else {
		goto L125
	}
L125:
	;
	v508 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v504, v357+int32(12))
	mBase = m.M
	v509 = m.ExcPending
	if v509 != 0 {
		goto L122
	} else {
		goto L126
	}
L126:
	;
	goto L121
L127:
	;
	{
		m.ExcTag = uint32(v511)
		m.ExcVals[0] = uint64(v512)
		m.ExcPending = 1
	}
	goto L109
L128:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 28, 4)))
	v523 = F___wrap_posix_memalign(m, v357+int32(32), v522, v522)
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L109
	} else {
		goto L129
	}
L129:
	;
	v525 = int32(0)
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619124, 0, 4)))
	if v528&int32(-2) == int32(2) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619076, 0, 4)))
	v544 = v534 - int32(9) | v538<<(uint(int32(5))%32) | int32(16)
	goto L132
L131:
	;
	v544 = v525
	goto L132
L132:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 32, 4)))
	if v523 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v547 = int32(0)
	goto L135
L134:
	;
	v547 = v546
	goto L135
L135:
	;
	v550 = v525
	v551 = v544
	goto L136
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4))) = v550
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 12, 4)))
	if base.Ui32(v550) < base.Ui32(v567) {
		goto L141
	} else {
		goto L142
	}
L138:
	;
	v1213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
	v550 = v1213 + int32(1)
	v551 = v1198
	goto L136
L139:
	;
	F__ZN2ib4infoD2Ev(m, v584)
	mBase = m.M
	v1194 = m.ExcPending
	if v1194 != 0 {
		goto L109
	} else {
		goto L332
	}
L140:
	;
	F__ZN2ib4infoD2Ev(m, v689)
	mBase = m.M
	v984 = m.ExcPending
	if v984 != 0 {
		goto L109
	} else {
		goto L261
	}
L141:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 28, 4)))
	v575 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16856444), v570, v547, base.I64_extend_i32_u(v571*v550), v571, int32(0))
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L109
	} else {
		goto L144
	}
L142:
	;
	goto L143
L143:
	;
	if v547 == int32(0) {
		goto L193
	} else {
		goto L194
	}
L144:
	;
	if v575 != 0 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v578 = v357 + int32(32)
	base.MemoryFill(m, v578, int32(0), int32(140))
	v584 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v578)
	mBase = m.M
	v585 = m.ExcPending
	if v585 != 0 {
		goto L109
	} else {
		goto L148
	}
L146:
	;
	goto L147
L147:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 4, 4)))
	if v603 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 172, 4))) = int32(8806961)
	goto L149
L149:
	;
	v590 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v584, v357+int32(172))
	mBase = m.M
	v591 = m.ExcPending
	if v591 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v596 = int32(m.ExcTag)
	v597 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v357
	F__ZN2ib4infoD2Ev(m, v584)
	mBase = m.M
	v601 = m.ExcPending
	if v601 != 0 {
		goto L109
	} else {
		goto L154
	}
L152:
	;
	v594 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v590, v357+int32(4))
	mBase = m.M
	v595 = m.ExcPending
	if v595 != 0 {
		goto L151
	} else {
		goto L153
	}
L153:
	;
	goto L139
L154:
	;
	{
		m.ExcTag = uint32(v596)
		m.ExcVals[0] = uint64(v597)
		m.ExcPending = 1
	}
	goto L109
L155:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 54, 4)))
	v612 = int32(8)
	v618 = int32(base.Ui32((v606^base.I32_rotr(v606, int32(16)))&int32(-16711936))>>(uint(v612)%32)) ^ base.I32_rotr(v606, v612)
	goto L157
L156:
	;
	v618 = v551
	goto L157
L157:
	;
	v619 = int32(0)
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 28, 4)))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v620 != v622 {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	if base.Ui32(int32(16384)) < base.Ui32(v639) {
		goto L168
	} else {
		goto L169
	}
L159:
	;
	v639 = v622
	v640 = v619
	goto L158
L160:
	;
	goto L161
L161:
	;
	if v618&int32(14) != 0 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v629 = v618 & int32(16)
	goto L164
L163:
	;
	v629 = int32(1)
	goto L164
L164:
	;
	if v629 == int32(0) {
		v639 = v620
		v640 = v619
		goto L158
	} else {
		goto L165
	}
L165:
	;
	v633 = F__Z21buf_page_is_corruptedbPKhj(m, int32(0), v547, v618)
	mBase = m.M
	v634 = m.ExcPending
	if v634 != 0 {
		goto L109
	} else {
		goto L166
	}
L166:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v639 = v638
	v640 = base.B2i32(v633 == int32(0))
	goto L158
L167:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 34, 4)))
	v674 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4))) = int32(base.Ui32((v668^base.I32_rotr(v668, int32(16)))&int32(-16711936))>>(uint(v674)%32)) ^ base.I32_rotr(v668, v674)
	if v668 == int32(0) {
		v1198 = v618
		goto L138
	} else {
		goto L180
	}
L168:
	;
	if v640 == int32(0) {
		v1198 = v618
		goto L138
	} else {
		goto L179
	}
L169:
	;
	if v618&int32(16) != 0 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v655 = int32(0)
	goto L172
L171:
	;
	v650 = int32(base.Ui32(v618)>>(uint(int32(1))%32)) & int32(7)
	if v650 != 0 {
		goto L173
	} else {
		goto L174
	}
L172:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 28, 4)))
	if v655 != v656 {
		goto L168
	} else {
		goto L176
	}
L173:
	;
	v653 = int32(512) << (uint(v650) % 32)
	goto L175
L174:
	;
	v653 = int32(0)
	goto L175
L175:
	;
	v655 = v653
	goto L172
L176:
	;
	v659 = F__Z21buf_page_is_corruptedbPKhj(m, int32(0), v547, v618)
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L109
	} else {
		goto L177
	}
L177:
	;
	if v640|base.B2i32(v659 == int32(0)) != 0 {
		goto L167
	} else {
		goto L178
	}
L178:
	;
	v1198 = v618
	goto L138
L179:
	;
	goto L167
L180:
	;
	v683 = v357 + int32(32)
	base.MemoryFill(m, v683, int32(0), int32(140))
	v689 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v683)
	mBase = m.M
	v690 = m.ExcPending
	if v690 != 0 {
		goto L109
	} else {
		goto L181
	}
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 172, 4))) = int32(8807198)
	goto L182
L182:
	;
	v695 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v689, v357+int32(172))
	mBase = m.M
	v696 = m.ExcPending
	if v696 != 0 {
		goto L184
	} else {
		goto L185
	}
L184:
	;
	v720 = int32(m.ExcTag)
	v721 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v357
	F__ZN2ib4infoD2Ev(m, v689)
	mBase = m.M
	v725 = m.ExcPending
	if v725 != 0 {
		goto L109
	} else {
		goto L191
	}
L185:
	;
	v697 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v695, v357)
	mBase = m.M
	v698 = m.ExcPending
	if v698 != 0 {
		goto L184
	} else {
		goto L186
	}
L186:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 172, 4))) = int32(8806971)
	v703 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v697, v357+int32(172))
	mBase = m.M
	v704 = m.ExcPending
	if v704 != 0 {
		goto L184
	} else {
		goto L187
	}
L187:
	;
	v707 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v703, v357+int32(4))
	mBase = m.M
	v708 = m.ExcPending
	if v708 != 0 {
		goto L184
	} else {
		goto L188
	}
L188:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 172, 4))) = int32(8807083)
	v713 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v707, v357+int32(172))
	mBase = m.M
	v714 = m.ExcPending
	if v714 != 0 {
		goto L184
	} else {
		goto L189
	}
L189:
	;
	v717 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v713, v357+int32(28))
	mBase = m.M
	v718 = m.ExcPending
	if v718 != 0 {
		goto L184
	} else {
		goto L190
	}
L190:
	;
	goto L140
L191:
	;
	{
		m.ExcTag = uint32(v720)
		m.ExcVals[0] = uint64(v721)
		m.ExcPending = 1
	}
	goto L109
L192:
	;
	v740 = v357 + int32(32)
	base.MemoryFill(m, v740, int32(0), int32(140))
	v746 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v740)
	mBase = m.M
	v747 = m.ExcPending
	if v747 != 0 {
		goto L109
	} else {
		goto L196
	}
L193:
	;
	F_dlfree(m, v547)
	mBase = m.M
	goto L192
L194:
	;
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v730 == int32(0) {
		goto L193
	} else {
		goto L195
	}
L195:
	;
	v734 = F_malloc_usable_size(m, v547)
	mBase = m.M
	v737 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v734))
	goto L193
L196:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 172, 4))) = int32(8927627)
	goto L197
L197:
	;
	v752 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v746, v357+int32(172))
	mBase = m.M
	v753 = m.ExcPending
	if v753 != 0 {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	F__ZN2ib4infoD2Ev(m, v746)
	mBase = m.M
	v779 = m.ExcPending
	if v779 != 0 {
		goto L109
	} else {
		goto L205
	}
L199:
	;
	v771 = int32(m.ExcTag)
	v772 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v357
	F__ZN2ib4infoD2Ev(m, v746)
	mBase = m.M
	v776 = m.ExcPending
	if v776 != 0 {
		goto L109
	} else {
		goto L204
	}
L200:
	;
	v756 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v752, v357+int32(28))
	mBase = m.M
	v757 = m.ExcPending
	if v757 != 0 {
		goto L199
	} else {
		goto L201
	}
L201:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 172, 4))) = int32(8806671)
	v762 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v756, v357+int32(172))
	mBase = m.M
	v763 = m.ExcPending
	if v763 != 0 {
		goto L199
	} else {
		goto L202
	}
L202:
	;
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 172, 4))) = v764
	v768 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v762, v357+int32(172))
	mBase = m.M
	v769 = m.ExcPending
	if v769 != 0 {
		goto L199
	} else {
		goto L203
	}
L203:
	;
	goto L198
L204:
	;
	{
		m.ExcTag = uint32(v771)
		m.ExcVals[0] = uint64(v772)
		m.ExcPending = 1
	}
	goto L109
L205:
	;
	v788 = int32(0)
	goto L207
L206:
	;
	F__ZN2ib4infoD2Ev(m, v901)
	mBase = m.M
	v971 = m.ExcPending
	if v971 != 0 {
		goto L109
	} else {
		goto L256
	}
L207:
	;
	if base.Ui32(v788) <= base.Ui32(int32(3)) {
		goto L209
	} else {
		goto L210
	}
L208:
	;
	v960 = v357 + int32(16)
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 20, 4)))
	if v961 != 0 {
		goto L253
	} else {
		goto L254
	}
L209:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 16, 4)))
	v805 = v801
	goto L212
L210:
	;
	goto L211
L211:
	;
	goto L208
L212:
	;
	if v805 != v405 {
		goto L215
	} else {
		goto L216
	}
L214:
	;
	F__ZN2ib4infoD2Ev(m, v828)
	mBase = m.M
	v889 = m.ExcPending
	if v889 != 0 {
		goto L109
	} else {
		goto L232
	}
L215:
	;
	v822 = v357 + int32(32)
	base.MemoryFill(m, v822, int32(0), int32(140))
	v828 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v822)
	mBase = m.M
	v829 = m.ExcPending
	if v829 != 0 {
		goto L109
	} else {
		goto L218
	}
L216:
	;
	goto L217
L217:
	;
	v788 = v788 + int32(1)
	goto L207
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 172, 4))) = int32(8807219)
	goto L219
L219:
	;
	v834 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v828, v357+int32(172))
	mBase = m.M
	v835 = m.ExcPending
	if v835 != 0 {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	v879 = int32(m.ExcTag)
	v880 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v357
	F__ZN2ib4infoD2Ev(m, v828)
	mBase = m.M
	v884 = m.ExcPending
	if v884 != 0 {
		goto L109
	} else {
		goto L231
	}
L222:
	;
	v837 = v805 + int32(16)
	v838 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v834, v837)
	mBase = m.M
	v839 = m.ExcPending
	if v839 != 0 {
		goto L221
	} else {
		goto L223
	}
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 172, 4))) = int32(8928096)
	v844 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v838, v357+int32(172))
	mBase = m.M
	v845 = m.ExcPending
	if v845 != 0 {
		goto L221
	} else {
		goto L224
	}
L224:
	;
	v847 = v805 + int32(20)
	v848 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v844, v847)
	mBase = m.M
	v849 = m.ExcPending
	if v849 != 0 {
		goto L221
	} else {
		goto L225
	}
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 172, 4))) = int32(8825485)
	v854 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v848, v357+int32(172))
	mBase = m.M
	v855 = m.ExcPending
	if v855 != 0 {
		goto L221
	} else {
		goto L226
	}
L226:
	;
	v858 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v854, v357+int32(8))
	mBase = m.M
	v859 = m.ExcPending
	if v859 != 0 {
		goto L221
	} else {
		goto L227
	}
L227:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 172, 4))) = int32(8896116)
	v864 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v858, v357+int32(172))
	mBase = m.M
	v865 = m.ExcPending
	if v865 != 0 {
		goto L221
	} else {
		goto L228
	}
L228:
	;
	v868 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v864, v357+int32(28))
	mBase = m.M
	v869 = m.ExcPending
	if v869 != 0 {
		goto L221
	} else {
		goto L229
	}
L229:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 172, 4))) = int32(8895429)
	v874 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v868, v357+int32(172))
	mBase = m.M
	v875 = m.ExcPending
	if v875 != 0 {
		goto L221
	} else {
		goto L230
	}
L230:
	;
	goto L214
L231:
	;
	{
		m.ExcTag = uint32(v879)
		m.ExcVals[0] = uint64(v880)
		m.ExcPending = 1
	}
	goto L109
L232:
	;
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 0, 4)))
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 8, 4)))
	if v890 == v891-v788 {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v895 = v357 + int32(32)
	base.MemoryFill(m, v895, int32(0), int32(140))
	v901 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v895)
	mBase = m.M
	v902 = m.ExcPending
	if v902 != 0 {
		goto L109
	} else {
		goto L236
	}
L234:
	;
	goto L235
L235:
	;
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 4, 4)))
	if v918 != 0 {
		goto L243
	} else {
		goto L244
	}
L236:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 172, 4))) = int32(8807184)
	goto L237
L237:
	;
	v907 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v901, v357+int32(172))
	mBase = m.M
	v908 = m.ExcPending
	if v908 != 0 {
		goto L239
	} else {
		goto L240
	}
L239:
	;
	v911 = int32(m.ExcTag)
	v912 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v357
	F__ZN2ib4infoD2Ev(m, v901)
	mBase = m.M
	v916 = m.ExcPending
	if v916 != 0 {
		goto L109
	} else {
		goto L242
	}
L240:
	;
	v909 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v907, v837)
	mBase = m.M
	v910 = m.ExcPending
	if v910 != 0 {
		goto L239
	} else {
		goto L241
	}
L241:
	;
	goto L206
L242:
	;
	{
		m.ExcTag = uint32(v911)
		m.ExcVals[0] = uint64(v912)
		m.ExcPending = 1
	}
	goto L109
L243:
	;
	v921 = v918
	goto L246
L244:
	;
	v941 = v805
	goto L249
L246:
	;
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921)), 0, 4)))
	if v937 != 0 {
		v921 = v937
		goto L246
	} else {
		goto L248
	}
L248:
	;
	v805 = v921
	goto L212
L249:
	;
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v941)), 8, 4)))
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v956)), 0, 4)))
	if v941 != v957 {
		v941 = v956
		goto L249
	} else {
		goto L251
	}
L250:
	;
	v805 = v956
	goto L212
L251:
	;
	goto L250
L252:
	;
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 28, 4)))
	v411 = v967 << (uint(int32(1)) % 32)
	goto L110
L253:
	;
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v960, v962)
	mBase = m.M
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v960, v964)
	mBase = m.M
	F___wrap_free(m, v961)
	mBase = m.M
	goto L255
L254:
	;
	goto L255
L255:
	;
	goto L252
L256:
	;
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v837)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v972
	v975 = v357 + int32(16)
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 20, 4)))
	if v976 != 0 {
		goto L258
	} else {
		goto L259
	}
L257:
	;
	v1286 = int32(0)
	goto L91
L258:
	;
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v975, v977)
	mBase = m.M
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v975, v979)
	mBase = m.M
	F___wrap_free(m, v976)
	mBase = m.M
	goto L260
L259:
	;
	goto L260
L260:
	;
	goto L257
L261:
	;
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 8, 4))) = v985 + int32(1)
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 20, 4)))
	if v989 == int32(0) {
		v1020 = v405
		v1024 = v405
		goto L263
	} else {
		goto L264
	}
L262:
	;
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 20, 4))) = v1189 + int32(1)
	v1198 = v618
	goto L138
L263:
	;
	v1036 = F__ZN12ut_allocatorINSt3__211__tree_nodeINS0_12__value_typeIjjEEPvEELb1EE8allocateEmPKS5_jbb(m)
	mBase = m.M
	v1037 = m.ExcPending
	if v1037 != 0 {
		goto L109
	} else {
		goto L275
	}
L264:
	;
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	v997 = v989
	goto L265
L265:
	;
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 16, 4)))
	if base.Ui32(v992) < base.Ui32(v1011) {
		goto L267
	} else {
		goto L268
	}
L266:
	;
	v1020 = v997
	v1024 = v997 + int32(4)
	goto L263
L267:
	;
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 0, 4)))
	if v1013 != 0 {
		v997 = v1013
		goto L265
	} else {
		goto L270
	}
L268:
	;
	goto L269
L269:
	;
	if base.Ui32(v992) <= base.Ui32(v1011) {
		goto L271
	} else {
		goto L272
	}
L270:
	;
	v1020 = v997
	v1024 = v997
	goto L263
L271:
	;
	v1175 = v997
	goto L262
L272:
	;
	goto L273
L273:
	;
	v1015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v997)), 4, 4)))
	if v1015 != 0 {
		v997 = v1015
		goto L265
	} else {
		goto L274
	}
L274:
	;
	goto L266
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 20, 4))) = int32(0)
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 16, 4))) = v1040
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1036)), 8, 4))) = v1020
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 0, 4))) = v1036
	v1046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 16, 4)))
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046)), 0, 4)))
	if v1047 != 0 {
		goto L276
	} else {
		goto L277
	}
L276:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 16, 4))) = v1047
	v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 0, 4)))
	v1050 = v1049
	goto L278
L277:
	;
	v1050 = v1036
	goto L278
L278:
	;
	v1051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 20, 4)))
	v1055 = base.B2i32(v1051 == v1050)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1050)), 12, 1))) = uint8(v1055)
	if v1051 == v1050 {
		goto L280
	} else {
		goto L281
	}
L279:
	;
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 24, 4))) = v1167 + int32(1)
	v1175 = v1036
	goto L262
L280:
	;
	goto L279
L281:
	;
	v1058 = v1050
	goto L282
L282:
	;
	v1062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1058)), 8, 4)))
	v1063 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 12, 1))))
	if v1063 != 0 {
		goto L280
	} else {
		goto L284
	}
L283:
	;
	v1123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 0, 4)))
	if v1123 != v1058 {
		goto L315
	} else {
		goto L316
	}
L284:
	;
	v1064 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 8, 4)))
	v1065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 0, 4)))
	if v1065 == v1062 {
		goto L287
	} else {
		goto L288
	}
L285:
	;
	goto L283
L286:
	;
	if v1051 != v1064 {
		v1058 = v1064
		goto L282
	} else {
		goto L313
	}
L287:
	;
	v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 4, 4)))
	if v1067 == int32(0) {
		goto L290
	} else {
		goto L291
	}
L288:
	;
	goto L289
L289:
	;
	if v1065 == int32(0) {
		goto L285
	} else {
		goto L311
	}
L290:
	;
	v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 0, 4)))
	if v1077 == v1058 {
		goto L294
	} else {
		goto L295
	}
L291:
	;
	v1070 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067)), 12, 1))))
	if v1070 != 0 {
		goto L290
	} else {
		goto L292
	}
L292:
	;
	v1071 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 12, 1))) = uint8(v1071)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 12, 1))) = uint8(base.B2i32(v1051 == v1064))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1067)), 12, 1))) = uint8(v1071)
	goto L286
L293:
	;
	v1096 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1094)), 12, 1))) = uint8(v1096)
	v1098 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1095)), 12, 1))) = uint8(v1098)
	v1100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1095)), 0, 4)))
	v1101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1095)), 0, 4))) = v1101
	if v1101 != 0 {
		goto L304
	} else {
		goto L305
	}
L294:
	;
	v1094 = v1062
	v1095 = v1064
	goto L293
L295:
	;
	goto L296
L296:
	;
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 4, 4)))
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 4, 4))) = v1080
	if v1080 != 0 {
		goto L297
	} else {
		goto L298
	}
L297:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1080)), 8, 4))) = v1062
	v1083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 8, 4)))
	v1084 = v1083
	goto L299
L298:
	;
	v1084 = v1064
	goto L299
L299:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 8, 4))) = v1084
	v1086 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 0, 4)))
	if v1086 == v1062 {
		goto L301
	} else {
		goto L302
	}
L300:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 0, 4))) = v1062
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 8, 4))) = v1079
	v1092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 8, 4)))
	v1094 = v1079
	v1095 = v1092
	goto L293
L301:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 0, 4))) = v1079
	goto L300
L302:
	;
	goto L303
L303:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084)), 4, 4))) = v1079
	goto L300
L304:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1101)), 8, 4))) = v1095
	goto L306
L305:
	;
	goto L306
L306:
	;
	v1104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1095)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 8, 4))) = v1104
	v1106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 0, 4)))
	if v1106 == v1095 {
		goto L308
	} else {
		goto L309
	}
L307:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 4, 4))) = v1095
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1095)), 8, 4))) = v1100
	goto L279
L308:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 0, 4))) = v1100
	goto L307
L309:
	;
	goto L310
L310:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1104)), 4, 4))) = v1100
	goto L307
L311:
	;
	v1114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065)), 12, 1))))
	if v1114 != 0 {
		goto L285
	} else {
		goto L312
	}
L312:
	;
	v1115 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 12, 1))) = uint8(v1115)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1064)), 12, 1))) = uint8(base.B2i32(v1051 == v1064))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065)), 12, 1))) = uint8(v1115)
	goto L286
L313:
	;
	goto L280
L314:
	;
	v1141 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1139)), 12, 1))) = uint8(v1141)
	v1143 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 12, 1))) = uint8(v1143)
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 4, 4)))
	v1146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1145)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 4, 4))) = v1146
	if v1146 != 0 {
		goto L325
	} else {
		goto L326
	}
L315:
	;
	v1139 = v1062
	v1140 = v1064
	goto L314
L316:
	;
	goto L317
L317:
	;
	v1125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1123)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 0, 4))) = v1125
	if v1125 != 0 {
		goto L318
	} else {
		goto L319
	}
L318:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1125)), 8, 4))) = v1062
	v1128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 8, 4)))
	v1129 = v1128
	goto L320
L319:
	;
	v1129 = v1064
	goto L320
L320:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1123)), 8, 4))) = v1129
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 0, 4)))
	if v1131 == v1062 {
		goto L322
	} else {
		goto L323
	}
L321:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1123)), 4, 4))) = v1062
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 8, 4))) = v1123
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1123)), 8, 4)))
	v1139 = v1123
	v1140 = v1137
	goto L314
L322:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 0, 4))) = v1123
	goto L321
L323:
	;
	goto L324
L324:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1129)), 4, 4))) = v1123
	goto L321
L325:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146)), 8, 4))) = v1140
	goto L327
L326:
	;
	goto L327
L327:
	;
	v1149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1145)), 8, 4))) = v1149
	v1151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149)), 0, 4)))
	if v1151 == v1140 {
		goto L329
	} else {
		goto L330
	}
L328:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1145)), 0, 4))) = v1140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1140)), 8, 4))) = v1145
	goto L280
L329:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149)), 0, 4))) = v1145
	goto L328
L330:
	;
	goto L331
L331:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149)), 4, 4))) = v1145
	goto L328
L332:
	;
	v1198 = v551
	goto L138
L333:
	;
	{
		m.ExcTag = uint32(v1234)
		m.ExcVals[0] = uint64(v1235)
		m.ExcPending = 1
	}
	goto L2
L334:
	;
	v1241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 0, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v1239, v1241)
	mBase = m.M
	v1243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1240)), 4, 4)))
	F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v1239, v1243)
	mBase = m.M
	F___wrap_free(m, v1240)
	mBase = m.M
	goto L336
L335:
	;
	goto L336
L336:
	;
	goto L333
L337:
	;
	goto L92
L338:
	;
	v1293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if v1293 != 0 {
		v1301 = l0
		v1304 = v1293
		v1305 = int32(0)
		v1313 = v21
		goto L89
	} else {
		goto L341
	}
L339:
	;
	goto L340
L340:
	;
	v1296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v1296
	F__Z15sql_print_errorPKcz(m, int32(8834485), v21)
	mBase = m.M
	v1300 = m.ExcPending
	if v1300 != 0 {
		goto L2
	} else {
		goto L342
	}
L341:
	;
	goto L340
L342:
	;
	v1373 = v1286
	v1383 = v21
	goto L1
L343:
	;
	v1373 = int32(0)
	v1383 = v1313
	goto L1
L344:
	;
	goto L345
L345:
	;
	v1327 = int32(0)
	v1329 = F__ZNK12recv_dblwr_t9find_pageE9page_id_tyPK11fil_space_tPh(m, int32(18739312), base.I64_extend_i32_u(v1304)<<(uint(int64(32))%64), int64(-1), v1327, v1327)
	mBase = m.M
	v1330 = m.ExcPending
	if v1330 != 0 {
		goto L2
	} else {
		goto L346
	}
L346:
	;
	if v1329 != 0 {
		v1334 = v1301
		v1336 = v1329
		v1346 = v1313
		goto L7
	} else {
		goto L347
	}
L347:
	;
	v1332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1301)), 56, 1))))
	if v1332 != 0 {
		goto L348
	} else {
		goto L349
	}
L348:
	;
	v1333 = v1305
	goto L350
L349:
	;
	v1333 = int32(37)
	goto L350
L350:
	;
	v1373 = v1333
	v1383 = v1313
	goto L1
L351:
	;
	v1365 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1334)), 56, 1))) = uint8(v1365)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1334)), 48, 4))) = v1365
	v1369 = F__ZN8Datafile19validate_first_pageEPKh(m, v1334, v1336)
	mBase = m.M
	v1370 = m.ExcPending
	if v1370 != 0 {
		goto L2
	} else {
		goto L355
	}
L352:
	;
	F_dlfree(m, v1352)
	mBase = m.M
	goto L351
L353:
	;
	v1356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v1356 == int32(0) {
		goto L352
	} else {
		goto L354
	}
L354:
	;
	v1360 = F_malloc_usable_size(m, v1352)
	mBase = m.M
	v1363 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v1360))
	goto L352
L355:
	;
	v1373 = v1369
	v1383 = v1346
	goto L1
}
func F__ZN8PageBulk10finishPageILNS_6formatE2EEEvv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	v2 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v12 = v9 + v11
	v13 = int32(-10)
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 97, 2))))
	v15 = int32(8)
	v21 = v14<<(uint(v15)%32) | int32(base.Ui32(v14)>>(uint(v15)%32)) + int32(99)
	if v21&int32(65535) == int32(112) {
		v119 = v2
		v120 = v13
		v128 = v120 + v12 - int32(2)
		v130 = v119
	} else {
		v28 = v21
		v29 = v2
		v30 = v13
		v32 = v9
		v33 = v11
		for {
			v35 = v28 & int32(65535)
			v37 = v29 + int32(1)
			if v37 == int32(4) {
				v41 = v30 - int32(2)
				v43 = int32(8)
				v49 = v28<<(uint(v43)%32) | int32(base.Ui32(v28&int32(65280))>>(uint(v43)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v41)), 0, 2))) = uint16(v49)
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
				v54 = v51 + v35 - int32(5)
				v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
				v59 = v55&int32(240) | int32(4)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v59)
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
				v66 = int32(0)
				v67 = v41
				v68 = v63
				v69 = v62
			} else {
				v66 = v37
				v67 = v30
				v68 = v32
				v69 = v33
			}
			v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v68-int32(2))), 0, 2))))
			v74 = int32(8)
			v79 = int32(65535)
			v84 = ((v73<<(uint(v74)%32)|int32(base.Ui32(v73)>>(uint(v74)%32)))&v79 + v35) & (v69 + v79)
			if v84&v79 != int32(112) {
				v28 = v84
				v29 = v66
				v30 = v67
				v32 = v68
				v33 = v69
				continue
			} else {
				break
			}
			break
		}
		if v67 == int32(-10) {
			v119 = v66
			v120 = v67
			v128 = v120 + v12 - int32(2)
			v130 = v119
		} else {
			if base.Ui32(int32(8)) < base.Ui32(v66+int32(5)) {
				v119 = v66
				v120 = v67
				v128 = v120 + v12 - int32(2)
				v130 = v119
			} else {
				v95 = v67 + v12
				v99 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))))
				v100 = int32(8)
				v109 = v95&(int32(0)-v69) + (v99<<(uint(v100)%32)|int32(base.Ui32(v99)>>(uint(v100)%32)))&int32(65535) - int32(5)
				v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))))
				v112 = v110 & int32(240)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v112)
				v128 = v95
				v130 = v66 + int32(4)
			}
		}
	}
	v135 = int32(28672)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 2))) = uint16(v135)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 107, 1))))
	v143 = v130 + int32(1) | v140&int32(240)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 107, 1))) = uint8(v143)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
	if v145 != 0 {
		v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
		v150 = int32(2)
		v151 = base.I32_div_s(v12-int32(10)-v128, v150)
		v153 = v151 + int32(1)
		v154 = int32(8)
		v156 = int32(65280)
		v160 = v153<<(uint(v154)%32) | int32(base.Ui32(v153&v156)>>(uint(v154)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 38, 2))) = uint16(v160)
		v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
		v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
		v164 = v163 - v162
		v171 = v164<<(uint(v154)%32) | int32(base.Ui32(v164&v156)>>(uint(v154)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 40, 2))) = uint16(v171)
		v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
		v174 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 2))))
		v176 = v174 + v150
		v185 = v176<<(uint(v154)%32) | int32(base.Ui32((v176|int32(32768))&v156)>>(uint(v154)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 42, 2))) = uint16(v185)
		v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
		v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 2))))
		v193 = v188<<(uint(v154)%32) | int32(base.Ui32(v188)>>(uint(v154)%32))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 54, 2))) = uint16(v193)
	} else {
	}
	return
}
func F__ZN8ReadView4openEP5trx_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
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
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int64
	_ = v49
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int64
	_ = v64
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v69 int32
	_ = v69
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = base.AtomicLoad32_8u(m, l0, int32(40))
	if v13 != 0 {
		m.G0 = v10 + int32(16)
		return
	} else {
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
		if v15 != 0 {
			m.G0 = v10 + int32(16)
			return
		} else {
			v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8))) = v16
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1593, 1))))
			if v18 != int32(1) {
				v36 = l0 + int32(44)
				v37 = F___pthread_mutex_lock(m, v36)
				mBase = m.M
				v43 = F__ZNK9trx_sys_t12snapshot_idsERNSt3__26vectorIy12ut_allocatorIyLb1EEEERy(m, l0+int32(16), l0)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v43
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if v46 == v47 {
						v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v49
					} else {
						v58 = int32(1)
						F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m, v46, v47, int32(62)-base.I32_clz((v47-v46)>>(uint(int32(3))%32))<<(uint(v58)%32), v58)
						mBase = m.M
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v64
						v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
						v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						if v66 != v67 {
						} else {
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							if v66 != v64+base.I64_extend_i32_u((v69-v63)>>(uint(int32(3))%32)) {
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v64
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v63
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v64
							}
						}
					}
					v82 = int32(1)
					base.AtomicStore32_8(m, l0, int32(40), v82)
					v85 = F___pthread_mutex_unlock(m, v36)
					mBase = m.M
					m.G0 = v10 + int32(16)
					return
				}
			} else {
				v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1594, 1))))
				if v21&int32(1) != 0 {
					v36 = l0 + int32(44)
					v37 = F___pthread_mutex_lock(m, v36)
					mBase = m.M
					v43 = F__ZNK9trx_sys_t12snapshot_idsERNSt3__26vectorIy12ut_allocatorIyLb1EEEERy(m, l0+int32(16), l0)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v43
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						if v46 == v47 {
							v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v49
						} else {
							v58 = int32(1)
							F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m, v46, v47, int32(62)-base.I32_clz((v47-v46)>>(uint(int32(3))%32))<<(uint(v58)%32), v58)
							mBase = m.M
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v64
							v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
							v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							if v66 != v67 {
							} else {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								if v66 != v64+base.I64_extend_i32_u((v69-v63)>>(uint(int32(3))%32)) {
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v64
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v63
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v64
								}
							}
						}
						v82 = int32(1)
						base.AtomicStore32_8(m, l0, int32(40), v82)
						v85 = F___pthread_mutex_unlock(m, v36)
						mBase = m.M
						m.G0 = v10 + int32(16)
						return
					}
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if v24 != v25 {
						v36 = l0 + int32(44)
						v37 = F___pthread_mutex_lock(m, v36)
						mBase = m.M
						v43 = F__ZNK9trx_sys_t12snapshot_idsERNSt3__26vectorIy12ut_allocatorIyLb1EEEERy(m, l0+int32(16), l0)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v43
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							if v46 == v47 {
								v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v49
							} else {
								v58 = int32(1)
								F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m, v46, v47, int32(62)-base.I32_clz((v47-v46)>>(uint(int32(3))%32))<<(uint(v58)%32), v58)
								mBase = m.M
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v64
								v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
								v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
								if v66 != v67 {
								} else {
									v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									if v66 != v64+base.I64_extend_i32_u((v69-v63)>>(uint(int32(3))%32)) {
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v64
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v63
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v64
									}
								}
							}
							v82 = int32(1)
							base.AtomicStore32_8(m, l0, int32(40), v82)
							v85 = F___pthread_mutex_unlock(m, v36)
							mBase = m.M
							m.G0 = v10 + int32(16)
							return
						}
					} else {
						v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						v30 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18637568), int32(0), 8)))))
						if v27 != v30 {
							v36 = l0 + int32(44)
							v37 = F___pthread_mutex_lock(m, v36)
							mBase = m.M
							v43 = F__ZNK9trx_sys_t12snapshot_idsERNSt3__26vectorIy12ut_allocatorIyLb1EEEERy(m, l0+int32(16), l0)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v43
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								if v46 == v47 {
									v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v49
								} else {
									v58 = int32(1)
									F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPyLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m, v46, v47, int32(62)-base.I32_clz((v47-v46)>>(uint(int32(3))%32))<<(uint(v58)%32), v58)
									mBase = m.M
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
									v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v64
									v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
									v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
									if v66 != v67 {
									} else {
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										if v66 != v64+base.I64_extend_i32_u((v69-v63)>>(uint(int32(3))%32)) {
										} else {
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v64
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v63
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v64
										}
									}
								}
								v82 = int32(1)
								base.AtomicStore32_8(m, l0, int32(40), v82)
								v85 = F___pthread_mutex_unlock(m, v36)
								mBase = m.M
								m.G0 = v10 + int32(16)
								return
							}
						} else {
							v32 = int32(1)
							base.AtomicStore32_8(m, l0, int32(40), v32)
							m.G0 = v10 + int32(16)
							return
						}
					}
				}
			}
		}
	}
}
func F__ZN8SEL_TREEC2EP11st_mem_rootm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v4
	if l2 == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v85 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v85
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = l0 + int32(32)
	m.G0 = v10 + int32(16)
	return l0
L2:
	;
	v25 = F_alloc_root(m, l1, l2<<(uint(int32(2))%32))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	if v25 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v31 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L14
L7:
	;
	v34 = int32(0)
	v38 = v4
	goto L10
L8:
	;
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v25
	goto L6
L10:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v34)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v25)), 0, 4))) = v43
	v48 = v38 + int32(1)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if base.Ui32(v48) < base.Ui32(v49) {
		v34 = v34 + int32(4)
		v38 = v48
		goto L10
	} else {
		goto L12
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v25
	if l2 == v49 {
		goto L1
	} else {
		goto L13
	}
L12:
	;
	goto L11
L13:
	;
	goto L6
L14:
	;
	v74 = F__ZN14Mem_root_arrayIP10Item_paramLb1EE9push_backERKS1_(m, l0+int32(4), v10+int32(12))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L3
	} else {
		goto L16
	}
L15:
	;
	goto L1
L16:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if l2 != v76 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
}
func F__ZN8Temporal13make_from_strEP3THDPNS_4WarnEPKcmPK15charset_info_st11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v9 = l2 + int32(512)
	if l2 != 0 {
		v11 = v9
	} else {
		v11 = int32(0)
	}
	v12 = F__ZN8Temporal15str_to_temporalEP3THDP20st_mysql_time_statusPKcmPK15charset_info_st11date_mode_t(m, l0, l1, v11, l3, l4, l5, l6)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		if v12 != 0 {
			if l6&int32(4) != 0 {
				v18 = int32(2)
			} else {
				v18 = int32(1)
			}
			if l6&int32(1) != 0 {
				v22 = v18
			} else {
				v22 = int32(-2)
			}
			v23, v23__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l0, int32(16), v23, v23__h)
			base.Simd_p_v128_store(m, l0, int32(0), v23, v23__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v22
		} else {
		}
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		if v30 != 0 {
			v33 = F__Z8err_convPcjPKcjPK15charset_info_st(m, l2, int32(512), l3, l4, int32(18519724))
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN8feedbackL11send_reportEPKc(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int64
	_ = v7
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v35 int32
	_ = v35
	var v39 int64
	_ = v39
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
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
	var v111 int32
	_ = v111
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
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v171 int64
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v190 int64
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v310 int64
	_ = v310
	var v312 int32
	_ = v312
	var v313 int64
	_ = v313
	var v316 int64
	_ = v316
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v352 int64
	_ = v352
	var v355 int64
	_ = v355
	var v356 int64
	_ = v356
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v371 int64
	_ = v371
	var v372 int64
	_ = v372
	var v379 int64
	_ = v379
	var v380 int64
	_ = v380
	var v381 int64
	_ = v381
	var v382 int64
	_ = v382
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v393 int64
	_ = v393
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v428 int64
	_ = v428
	var v429 int64
	_ = v429
	var v437 int64
	_ = v437
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v447 int64
	_ = v447
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v508 int64
	_ = v508
	var v518 int32
	_ = v518
	var v529 int32
	_ = v529
	var v535 int32
	_ = v535
	var v556, v556__h uint64
	_, _ = v556, v556__h
	var v594 int32
	_ = v594
	var v595 int64
	_ = v595
	var v601 int32
	_ = v601
	var v606 int64
	_ = v606
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v652 int64
	_ = v652
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v679 int32
	_ = v679
	var v685 int32
	_ = v685
	var v698 int32
	_ = v698
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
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
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v740 int32
	_ = v740
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v776 int32
	_ = v776
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v784 int32
	_ = v784
	var v790 int32
	_ = v790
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
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v822 int32
	_ = v822
	var v823 int64
	_ = v823
	var v826 int32
	_ = v826
	var v829 int32
	_ = v829
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v843 int32
	_ = v843
	var v845 int32
	_ = v845
	var v847 int32
	_ = v847
	var v853 int32
	_ = v853
	var v855 int32
	_ = v855
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v862 int32
	_ = v862
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v882 int32
	_ = v882
	var v885 int32
	_ = v885
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v895 int32
	_ = v895
	var v915 int32
	_ = v915
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v925 int32
	_ = v925
	var v937 int32
	_ = v937
	var v940 int32
	_ = v940
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v961 int32
	_ = v961
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v971 int32
	_ = v971
	var v976 int32
	_ = v976
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v987 int32
	_ = v987
	var v990 int64
	_ = v990
	var v996 int32
	_ = v996
	var v998 int32
	_ = v998
	var v1000 int64
	_ = v1000
	var v1003 int64
	_ = v1003
	var v1005 int64
	_ = v1005
	var v1007 int64
	_ = v1007
	var v1011 int64
	_ = v1011
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1020 int32
	_ = v1020
	var v1024 int32
	_ = v1024
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1031 int32
	_ = v1031
	var v1036 int32
	_ = v1036
	var v1038 int32
	_ = v1038
	var v1048 int32
	_ = v1048
	var v1051 int32
	_ = v1051
	var v1054 int32
	_ = v1054
	var v1057 int32
	_ = v1057
	var v1060 int32
	_ = v1060
	var v1064 int32
	_ = v1064
	var v1085 int32
	_ = v1085
	var v1088 int32
	_ = v1088
	var v1090 int32
	_ = v1090
	var v1092 int32
	_ = v1092
	var v1093 int32
	_ = v1093
	var v1095 int32
	_ = v1095
	var v1097 int32
	_ = v1097
	var v1098 int32
	_ = v1098
	var v1101 int32
	_ = v1101
	var v1106 int32
	_ = v1106
	var v1108 int32
	_ = v1108
	var v1111 int32
	_ = v1111
	var v1112 int32
	_ = v1112
	var v1113 int32
	_ = v1113
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1119 int32
	_ = v1119
	var v1121 int32
	_ = v1121
	var v1127 int32
	_ = v1127
	var v1133 int32
	_ = v1133
	var v1137 int32
	_ = v1137
	var v1140 int32
	_ = v1140
	var v1142 int32
	_ = v1142
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1148 int32
	_ = v1148
	var v1152 int32
	_ = v1152
	var v1161 int32
	_ = v1161
	var v1167 int32
	_ = v1167
	var v1168 int32
	_ = v1168
	var v1170 int32
	_ = v1170
	var v1174 int32
	_ = v1174
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1190 int32
	_ = v1190
	var v1193 int32
	_ = v1193
	var v1197 int32
	_ = v1197
	var v1199 int32
	_ = v1199
	var v1201 int32
	_ = v1201
	var v1208 int32
	_ = v1208
	var v1216 int64
	_ = v1216
	var v1218 int64
	_ = v1218
	var v1235 int32
	_ = v1235
	var v1236 int64
	_ = v1236
	var v1239 int32
	_ = v1239
	var v1242 int32
	_ = v1242
	var v1244 int32
	_ = v1244
	var v1246 int32
	_ = v1246
	var v1252 int32
	_ = v1252
	var v1255 int32
	_ = v1255
	var v1258 int32
	_ = v1258
	var v1259 int32
	_ = v1259
	var v1261 int32
	_ = v1261
	var v1295 int32
	_ = v1295
	var v1298 int32
	_ = v1298
	var v1300 int32
	_ = v1300
	var v1302 int32
	_ = v1302
	var v1308 int32
	_ = v1308
	v2 = int32(0)
	v7 = int64(0)
	v10, v10__h = 0x0, 0x0
	v16 = m.G0
	v18 = v16 - int32(2912)
	m.G0 = v18
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 544, 8))) = v7
	base.Simd_p_v128_store(m, v18, int32(528), v10, v10__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 712, 4))) = v2
	base.Simd_p_v128_store(m, v18, int32(44), v10, v10__h)
	base.Simd_p_v128_store(m, v18, int32(60), v10, v10__h)
	base.Simd_p_v128_store(m, v18, int32(404), v10, v10__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 724, 4))) = v2
	v35 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 704, 4))) = v35
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1292, 8))) = v7
	v39 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1284, 8))) = v39
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1276, 8))) = v39
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1244, 8))) = v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1236, 8))) = v39
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1228, 8))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 796, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 780, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 716, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 708, 4))) = v18 + int32(704)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 720, 4))) = v18 + int32(716)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(18519724)
	base.Simd_p_v128_store(m, v18, int32(4), v10, v10__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 2))) = uint16(v2)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748168, 0, 4)))
	v75 = v18 - (v68<<(uint(int32(2))%32)+int32(15))&int32(-16)
	m.G0 = v75
	goto L3
L1:
	;
	v1295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 1))))
	if v1295 == int32(1) {
		goto L280
	} else {
		goto L281
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4))) = int32(0)
	goto L1
L3:
	;
	v78 = v18 + int32(4)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18759412, 0, 4)))
	v81 = F__ZN13Binary_string10real_allocEm(m, v78, v80)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 10404, 4))) = int32(12)
	v1258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 0, 4)))
	v1259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258)), 4, 4)))
	m.T0[v1259].(func(*base.Module, int32))(m, v1255)
	mBase = m.M
	v1261 = m.ExcPending
	if v1261 != 0 {
		goto L277
	} else {
		goto L279
	}
L5:
	;
	v1235 = int32(m.ExcTag)
	v1236 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v75
	v1239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 1))))
	if v1239 == int32(1) {
		goto L270
	} else {
		goto L271
	}
L6:
	;
	if l0 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v1085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	if v1085 == int32(0) {
		goto L1
	} else {
		goto L216
	}
L8:
	;
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748168, 0, 4)))
	v917 = v915 << (uint(int32(2)) % 32)
	if v917 != 0 {
		goto L181
	} else {
		goto L182
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = int32(0)
	v87 = F__ZN6String6appendEPKcm(m, v18, int32(8787525), int32(19))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L5
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	goto L25
L12:
	;
	v89 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2144, 1))) = uint8(v89)
	v94 = F__ZN6String6appendEPKcm(m, v18, v18+int32(2144), int32(1))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	v98 = F__ZN6String6appendEPKcm(m, v18, int32(27395584), int32(29))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v100 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2144, 1))) = uint8(v100)
	v105 = F__ZN6String6appendEPKcm(m, v18, v18+int32(2144), int32(1))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L5
	} else {
		goto L15
	}
L15:
	;
	v109 = F__ZN6String6appendEPKcm(m, v18, int32(8756681), int32(13))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L5
	} else {
		goto L16
	}
L16:
	;
	v111 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2144, 1))) = uint8(v111)
	v116 = F__ZN6String6appendEPKcm(m, v18, v18+int32(2144), int32(1))
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L5
	} else {
		goto L17
	}
L17:
	;
	v118 = F_strlen(m, l0)
	mBase = m.M
	v119 = F__ZN6String6appendEPKcm(m, v18, l0, v118)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L5
	} else {
		goto L18
	}
L18:
	;
	v121 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2144, 1))) = uint8(v121)
	v126 = F__ZN6String6appendEPKcm(m, v18, v18+int32(2144), int32(1))
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	v130 = F__ZN6String6appendEPKcm(m, v18, int32(8749018), int32(18))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v132 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2144, 1))) = uint8(v132)
	v137 = F__ZN6String6appendEPKcm(m, v18, v18+int32(2144), int32(1))
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L5
	} else {
		goto L21
	}
L21:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748068, 0, 4)))
	v141 = F_strlen(m, v140)
	mBase = m.M
	v142 = F__ZN6String6appendEPKcm(m, v18, v140, v141)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L5
	} else {
		goto L22
	}
L22:
	;
	v144 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2144, 1))) = uint8(v144)
	v149 = F__ZN6String6appendEPKcm(m, v18, v18+int32(2144), int32(1))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L5
	} else {
		goto L23
	}
L23:
	;
	v151 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2144, 1))) = uint8(v151)
	v156 = F__ZN6String6appendEPKcm(m, v18, v18+int32(2144), int32(1))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L5
	} else {
		goto L24
	}
L24:
	;
	goto L8
L25:
	;
	v160 = F_my_malloc(m, int32(16552), int32(4120))
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if v160 == int32(0) {
		goto L2
	} else {
		goto L30
	}
L27:
	;
	m.ExcPending = 0
	m.G0 = v75
	F__ZSt9terminatev(m)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L5
	} else {
		goto L29
	}
L28:
	;
	goto L26
L29:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L30:
	;
	goto L31
L31:
	;
	v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748056, 0, 8)))
	v173 = F__ZN3THDC2Eybb(m, v160, v171, int32(0))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4))) = v173
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 2384, 8))) = v190
	v192 = int32(27400632)
	v195 = F___pthread_rwlock_trywrlock(m, v192)
	mBase = m.M
	if v195 != int32(10) {
		goto L41
	} else {
		goto L42
	}
L33:
	;
	v175 = int32(m.ExcTag)
	v176 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v75
	goto L35
L34:
	;
	goto L32
L35:
	;
	F_my_free(m, v160)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	{
		m.ExcTag = uint32(v175)
		m.ExcVals[0] = uint64(v176)
		m.ExcPending = 1
	}
	goto L5
L37:
	;
	m.ExcPending = 0
	m.G0 = v75
	F__ZSt9terminatev(m)
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L5
	} else {
		goto L39
	}
L38:
	;
	goto L36
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	v261 = int32(27400616)
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400616, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 4, 4))) = v173 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400616, 0, 4))) = v173
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 8, 4))) = v262
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4))) = v261
	goto L66
L41:
	;
	goto L40
L42:
	;
	v200 = int32(-100)
	goto L43
L43:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	if v202 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v215 = F___pthread_rwlock_trywrlock(m, v192)
	mBase = m.M
	if v215 != int32(10) {
		goto L41
	} else {
		goto L51
	}
L45:
	;
	goto L44
L46:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	if v205 != 0 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v206 = base.AtomicFence(m)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	if v207 == int32(0) {
		goto L45
	} else {
		goto L48
	}
L48:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	if v210 != 0 {
		goto L45
	} else {
		goto L49
	}
L49:
	;
	v211 = base.AtomicFence(m)
	v213 = v200 + int32(2)
	if v213 != 0 {
		v200 = v213
		goto L43
	} else {
		goto L50
	}
L50:
	;
	goto L45
L51:
	;
	goto L52
L52:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	if v221 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L41
L54:
	;
	v255 = F___pthread_rwlock_trywrlock(m, v192)
	mBase = m.M
	if v255 == int32(10) {
		goto L52
	} else {
		goto L64
	}
L55:
	;
	goto L56
L56:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v231 = base.AtomicRmwCmpxchg32(m, v192, int32(4), v227, v227+int32(1))
	if v227 != v231 {
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v234 = v221 | int32(-2147483648)
	v236 = base.AtomicRmwCmpxchg32(m, v192, int32(0), v221, v234)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 8, 4)))
	v238 = F___timedwait(m, v192, v234)
	mBase = m.M
	goto L59
L58:
	;
	goto L57
L59:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v246 = base.AtomicRmwCmpxchg32(m, v192, int32(4), v242, v242-int32(1))
	if v242 != v246 {
		goto L59
	} else {
		goto L61
	}
L60:
	;
	if v238 == int32(0) {
		goto L54
	} else {
		goto L62
	}
L61:
	;
	goto L60
L62:
	;
	if v238 != int32(27) {
		goto L41
	} else {
		goto L63
	}
L63:
	;
	goto L54
L64:
	;
	goto L53
L65:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	F__Z15set_current_thdP3THD(m, v304)
	mBase = m.M
	v308 = F__my_thread_var(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 7396, 4))) = v308
	v310 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 120, 8))) = v310
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 7396, 4)))
	v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 10320, 8)))
	if v313 == int64(0) {
		goto L80
	} else {
		goto L81
	}
L66:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	v282 = int32(1)
	v286 = v281 & int32(2147483647)
	if v286 != v282 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	if v293 != 0 {
		goto L75
	} else {
		goto L76
	}
L68:
	;
	v289 = v281 - v282
	goto L70
L69:
	;
	v289 = int32(0)
	goto L70
L70:
	;
	if v286 != int32(2147483647) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v293 = v289
	goto L73
L72:
	;
	v293 = int32(0)
	goto L73
L73:
	;
	v295 = base.AtomicRmwCmpxchg32(m, v192, int32(0), v281, v293)
	if v295 != v281 {
		goto L66
	} else {
		goto L74
	}
L74:
	;
	goto L67
L75:
	;
	goto L65
L76:
	;
	v297 = int32(0)
	if base.B2i32(v280 == v297)&base.B2i32(v297 <= v281) != 0 {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	F___wasilibc_futex_wake_wasix(m, v192, v286)
	mBase = m.M
	goto L75
L78:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 7396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 96, 4))) = int32(27748108)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 7396, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 92, 4))) = int32(27748080)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 10348, 4))) = int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 7164, 4))) = int32(8582892)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 7404, 4))) = int32(0)
	v352 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 7424, 8)))
	if v352 != int64(0) {
		goto L87
	} else {
		goto L88
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 10328, 4))) = int32(0)
	v323 = F___pthread_self_internal(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 10308, 4))) = v323
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519696, 0, 4)))
	F_my_get_stack_bounds(m, v304+int32(5428), v320+int32(108), v330)
	mBase = m.M
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 576, 4)))
	if v332 != 0 {
		goto L83
	} else {
		goto L84
	}
L80:
	;
	v316 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 10320, 8))) = v316
	v320 = v312
	goto L79
L81:
	;
	goto L82
L82:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 128, 8))) = v313
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 7396, 4)))
	v320 = v319
	goto L79
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 660, 4))) = v304
	goto L85
L84:
	;
	goto L85
L85:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 7396, 4)))
	F_thr_lock_info_init(m, v304+int32(5192), v336)
	mBase = m.M
	goto L78
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 7420, 4))) = v413
	v422 = m.G0
	v423 = int32(16)
	v424 = v422 - v423
	m.G0 = v424
	v427 = F___clock_gettime(m, int32(1), v424)
	mBase = m.M
	v428 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8)))
	v429 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 8, 4))))
	m.G0 = v424 + v423
	goto L103
L87:
	;
	v355 = int64(1000000)
	v356 = base.I64_div_u_s(v352, v355)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 7416, 4))) = uint32(v356)
	v413 = base.I32_wrap_i64(v352 - v356*v355)
	goto L86
L88:
	;
	goto L89
L89:
	;
	v365 = m.G0
	v366 = int32(16)
	v367 = v365 - v366
	m.G0 = v367
	v370 = F___clock_gettime(m, int32(0), v367)
	mBase = m.M
	v371 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 8)))
	v372 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 8, 4))))
	m.G0 = v367 + v366
	v379 = base.I64_div_u_s(v372, int64(1000))
	v380 = v371*int64(1000000) + v379
	goto L90
L90:
	;
	v381 = int64(1000000)
	v382 = base.I64_div_u_s(v380, v381)
	v386 = base.I32_wrap_i64(v380 - v382*v381)
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 10664, 4)))
	v388 = base.I32_wrap_i64(v382)
	if v387 < v388 {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 7416, 4))) = v411
	v413 = v410
	goto L86
L92:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 10668, 4)))
	if base.Ui32(v398) <= base.Ui32(int32(999998)) {
		goto L100
	} else {
		goto L101
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 10668, 4))) = v386
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 10664, 4))) = v388
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 10656, 8))) = v380
	v410 = v386
	v411 = v388
	goto L91
L94:
	;
	if v388 == v387 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 10668, 4)))
	if base.Ui32(v391) < base.Ui32(v386) {
		goto L93
	} else {
		goto L98
	}
L96:
	;
	goto L97
L97:
	;
	v393 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 10656, 8)))
	if base.Ui64(v393) <= base.Ui64(v380) {
		goto L92
	} else {
		goto L99
	}
L98:
	;
	goto L97
L99:
	;
	goto L93
L100:
	;
	v402 = v398 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 10668, 4))) = v402
	v410 = v402
	v411 = v387
	goto L91
L101:
	;
	goto L102
L102:
	;
	v404 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 10668, 4))) = v404
	v408 = v387 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 10664, 4))) = v408
	v410 = v404
	v411 = v408
	goto L91
L103:
	;
	v437 = base.I64_div_u_s(v429+v428*int64(1000000000), int64(1000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 7448, 8))) = v437
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 7456, 8))) = v437
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	F__ZN3THD16init_for_queriesEv(m, v441)
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L5
	} else {
		goto L104
	}
L104:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	v447 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 100, 8))) = v447
	v449 = m.G1
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449+int32(4))), 0, 4)))
	goto L105
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 10308, 4))) = v452
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 7160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 1688, 4))) = int32(8951523)
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 7160, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1704, 8))) = int64(550525942847)
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 7160, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 1696, 8))) = int64(1099511627775)
	base.MemoryFill(m, v445+int32(576), int32(0), int32(620))
	F__Z9lex_startP3THD(m, v445)
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L5
	} else {
		goto L106
	}
L106:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 48, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 2320, 4)))
	v474 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 264, 4))) = v474
	v477 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 244, 4))) = v477
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 252, 4))) = v474
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 332, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 256, 4))) = v477
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 248, 4))) = v473 + int32(244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 340, 4))) = v473 + int32(336)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 260, 4))) = v473 + int32(256)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 356, 4)))
	if v494 == v474 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 2384, 8))) = int64(0)
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748172, 0, 4)))
	v595 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 8)))
	base.MemoryFill(m, v18+int32(24), int32(0), int32(1304))
	v601 = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 580, 4))) = v601
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 8))) = v595
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 8))) = v595
	v606 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18630440, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 8))) = v606
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v18+int32(780), int32(2), base.I32_wrap_i64(v606), base.I32_wrap_i64(v595), v601, int32(1), int32(8595233), int32(2687))
	mBase = m.M
	v618 = m.ExcPending
	if v618 != 0 {
		goto L5
	} else {
		goto L111
	}
L108:
	;
	v502 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 592, 4))) = v502
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 508, 4))) = v502
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 108, 4))) = v502
	v508 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 88, 8))) = v508
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 168, 4))) = v502
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 580, 8))) = v508
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 216, 4))) = v502
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 32, 8))) = v508
	v518 = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 208, 4))) = v518
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 436, 8))) = v508
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 432, 2))) = uint16(v502)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 396, 8))) = v508
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 136, 4))) = v502
	v529 = v473 + int32(208)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 212, 4))) = v529
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 404, 4))) = v473 + int32(400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 204, 4))) = v529
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 496, 4))) = v535 & int32(-16259085)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 612, 4))) = int32(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 196, 8))) = v508
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 180, 4))) = v502
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 172, 4))) = v518
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 176, 4))) = v473 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 556, 4))) = v502
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 164, 4))) = v502
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 144, 4))) = v502
	v556, v556__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v473, int32(656), v556, v556__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 676, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 476, 4))) = v518
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 480, 4))) = v473 + int32(476)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 484, 8))) = v508
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 152, 4))) = v502
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 276, 4))) = v502
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 604, 4))) = v502
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 544, 4))) = v502
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 272, 4))) = v473 + int32(268)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 268, 4))) = v518
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 629, 1))) = uint8(v502)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 548, 1))) = uint8(v502)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 472, 4))) = v502
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 492, 4))) = int32(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 640, 8))) = v508
	goto L107
L109:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 8, 4)))
	if v497 == int32(0) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 8, 4))) = int32(0)
	goto L108
L111:
	;
	v619 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 256, 1))) = uint8(v619)
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748172, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 248, 4))) = v622
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 48, 4)))
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 264, 4))) = v627
	v631 = F__Z19create_schema_tableP3THDP10TABLE_LIST(m, v625, v18+int32(24))
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L5
	} else {
		goto L112
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 172, 4))) = v631
	if v631 == int32(0) {
		goto L7
	} else {
		goto L113
	}
L113:
	;
	v637 = v18 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 144, 4))) = v637
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	v644 = F__ZN8feedback13fill_feedbackEP3THDP10TABLE_LISTP4Item(m, v640, v637, int32(0))
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		goto L5
	} else {
		goto L114
	}
L114:
	;
	if v644 != 0 {
		goto L7
	} else {
		goto L115
	}
L115:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 172, 4)))
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1352, 4))) = v648
	v650 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1368, 4))) = v650
	v652 = int64(3289944949502)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1360, 8))) = v652
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1372, 2))) = uint16(v650)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1356, 4))) = v18 + int32(2144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1344, 4))) = v650
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1336, 8))) = v652
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1348, 2))) = uint16(v650)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1328, 4))) = v648
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1332, 4))) = v18 + int32(1376)
	goto L116
L116:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 4, 4)))
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 4)))
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 640, 4)))
	v673 = m.T0[v672].(func(*base.Module, int32, int32) int32)(m, v669, int32(1))
	mBase = m.M
	v674 = m.ExcPending
	if v674 != 0 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	v855 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1348, 1))))
	if v855 == int32(1) {
		goto L163
	} else {
		goto L164
	}
L118:
	;
	v822 = int32(m.ExcTag)
	v823 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v75
	v826 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1348, 1))))
	if v826 == int32(1) {
		goto L147
	} else {
		goto L148
	}
L119:
	;
	v675 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 352, 4))) = v675
	if v673 != 0 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v679 = v675
	goto L122
L121:
	;
	v679 = int32(2)
	goto L122
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 404, 4))) = v679
	v685 = base.B2i32(v673 == int32(0))
	goto L124
L123:
	;
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 4, 4)))
	v799 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 352, 4))) = v799
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 404, 4))) = v799
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 0, 4)))
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 644, 4)))
	v805 = m.T0[v804].(func(*base.Module, int32) int32)(m, v798)
	mBase = m.M
	v806 = m.ExcPending
	if v806 != 0 {
		goto L118
	} else {
		goto L146
	}
L124:
	;
	v698 = int32(1)
	if v685&v698 == int32(0) {
		v797 = v698
		goto L123
	} else {
		goto L126
	}
L125:
	;
	v790 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2911, 1))) = uint8(v790)
	v795 = F__ZN6String6appendEPKcm(m, v18, v18+int32(2911), int32(1))
	mBase = m.M
	v796 = m.ExcPending
	if v796 != 0 {
		goto L118
	} else {
		goto L145
	}
L126:
	;
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 4, 4)))
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 36, 4)))
	v705 = F__ZN7handler11ha_rnd_nextEPh(m, v703, v704)
	mBase = m.M
	v706 = m.ExcPending
	if v706 != 0 {
		goto L118
	} else {
		goto L127
	}
L127:
	;
	if v705 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 116, 4)))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v709)), 0, 4)))
	v712 = v18 + int32(1352)
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710)), 0, 4)))
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 132, 4)))
	v717 = m.T0[v716].(func(*base.Module, int32, int32, int32) int32)(m, v710, v712, v712)
	mBase = m.M
	v718 = m.ExcPending
	if v718 != 0 {
		goto L118
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	goto L125
L131:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 116, 4)))
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 4, 4)))
	v722 = v18 + int32(1328)
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 0, 4)))
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v725)), 132, 4)))
	v727 = m.T0[v726].(func(*base.Module, int32, int32, int32) int32)(m, v720, v722, v722)
	mBase = m.M
	v728 = m.ExcPending
	if v728 != 0 {
		goto L118
	} else {
		goto L132
	}
L132:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1360, 4)))
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1336, 4)))
	v733 = v729 + (v730 + v731)
	v736 = F__ZN13Binary_string11realloc_rawEm(m, v78, v733+int32(4))
	mBase = m.M
	v737 = m.ExcPending
	if v737 != 0 {
		goto L118
	} else {
		goto L133
	}
L133:
	;
	if v736 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v744 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740+(v733+int32(3)))), 0, 1))) = uint8(v744)
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1356, 4)))
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1360, 4)))
	v750 = v747 + int32(1)
	if v750 != 0 {
		goto L138
	} else {
		goto L139
	}
L135:
	;
	goto L136
L136:
	;
	v685 = v736 ^ int32(1)
	goto L124
L137:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v761 = int32(9)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758+v759)), 0, 1))) = uint8(v761)
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v764 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v763 + v764
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1332, 4)))
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1336, 4)))
	v771 = v768 + v764
	if v771 != 0 {
		goto L142
	} else {
		goto L143
	}
L138:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4)))
	base.MemoryCopy(m, v751+v752, v746, v750)
	goto L140
L139:
	;
	goto L140
L140:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v755 + v747
	goto L137
L141:
	;
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v782 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779+v780)), 0, 1))) = uint8(v782)
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v784 + int32(1)
	goto L136
L142:
	;
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4)))
	base.MemoryCopy(m, v772+v773, v767, v771)
	goto L144
L143:
	;
	goto L144
L144:
	;
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v776 + v768
	goto L141
L145:
	;
	v797 = v795
	goto L123
L146:
	;
	goto L117
L147:
	;
	v829 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1348, 1))) = uint8(v829)
	goto L150
L148:
	;
	goto L149
L149:
	;
	v840 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1372, 1))))
	if v840 == int32(1) {
		goto L155
	} else {
		goto L156
	}
L150:
	;
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1332, 4)))
	F_my_free(m, v831)
	mBase = m.M
	v833 = m.ExcPending
	if v833 != 0 {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	goto L149
L152:
	;
	m.ExcPending = 0
	m.G0 = v75
	F__ZSt9terminatev(m)
	mBase = m.M
	v839 = m.ExcPending
	if v839 != 0 {
		goto L5
	} else {
		goto L154
	}
L153:
	;
	goto L151
L154:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L155:
	;
	v843 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1372, 1))) = uint8(v843)
	goto L158
L156:
	;
	goto L157
L157:
	;
	{
		m.ExcTag = uint32(v822)
		m.ExcVals[0] = uint64(v823)
		m.ExcPending = 1
	}
	goto L5
L158:
	;
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1356, 4)))
	F_my_free(m, v845)
	mBase = m.M
	v847 = m.ExcPending
	if v847 != 0 {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	goto L157
L160:
	;
	m.ExcPending = 0
	m.G0 = v75
	F__ZSt9terminatev(m)
	mBase = m.M
	v853 = m.ExcPending
	if v853 != 0 {
		goto L5
	} else {
		goto L162
	}
L161:
	;
	goto L159
L162:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L163:
	;
	v858 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1348, 1))) = uint8(v858)
	goto L166
L164:
	;
	goto L165
L165:
	;
	v869 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1372, 1))))
	if v869 == int32(1) {
		goto L171
	} else {
		goto L172
	}
L166:
	;
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1332, 4)))
	F_my_free(m, v860)
	mBase = m.M
	v862 = m.ExcPending
	if v862 != 0 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	goto L165
L168:
	;
	m.ExcPending = 0
	m.G0 = v75
	F__ZSt9terminatev(m)
	mBase = m.M
	v868 = m.ExcPending
	if v868 != 0 {
		goto L5
	} else {
		goto L170
	}
L169:
	;
	goto L167
L170:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L171:
	;
	v872 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1372, 1))) = uint8(v872)
	goto L174
L172:
	;
	goto L173
L173:
	;
	if v805|v797 != 0 {
		goto L7
	} else {
		goto L179
	}
L174:
	;
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1356, 4)))
	F_my_free(m, v874)
	mBase = m.M
	v876 = m.ExcPending
	if v876 != 0 {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	goto L173
L176:
	;
	m.ExcPending = 0
	m.G0 = v75
	F__ZSt9terminatev(m)
	mBase = m.M
	v882 = m.ExcPending
	if v882 != 0 {
		goto L5
	} else {
		goto L178
	}
L177:
	;
	goto L175
L178:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L179:
	;
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18759412, 0, 4))) = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(v885), float64(1.1)))
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 172, 4)))
	F__Z14free_tmp_tableP3THDP5TABLE(m, v892, v893)
	mBase = m.M
	v895 = m.ExcPending
	if v895 != 0 {
		goto L5
	} else {
		goto L180
	}
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 172, 4))) = int32(0)
	goto L8
L181:
	;
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748164, 0, 4)))
	base.MemoryCopy(m, v75, v919, v917)
	goto L183
L182:
	;
	goto L183
L183:
	;
	v921 = int32(0)
	v925 = v915
	goto L184
L184:
	;
	v937 = v925 - int32(1)
	v940 = v921
	goto L186
L185:
	;
	goto L7
L186:
	;
	if v940 <= v937 {
		goto L188
	} else {
		goto L189
	}
L187:
	;
	goto L185
L188:
	;
	v958 = v75 + v940<<(uint(int32(2))%32)
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 0, 4)))
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	if v961 != 0 {
		goto L191
	} else {
		goto L192
	}
L189:
	;
	goto L190
L190:
	;
	if v937 < int32(0) {
		goto L7
	} else {
		goto L198
	}
L191:
	;
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 2484, 4)))
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 8, 4)))
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 4, 4)))
	v966 = v961 + int32(5216)
	v967 = F___pthread_mutex_lock(m, v966)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 72, 4))) = v962
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 68, 4))) = v963
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961)), 64, 4))) = v964
	v971 = F___pthread_mutex_unlock(m, v966)
	mBase = m.M
	goto L193
L192:
	;
	goto L193
L193:
	;
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	v978 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 0, 4)))
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 12, 4)))
	v980 = m.T0[v979].(func(*base.Module, int32, int32, int32) int32)(m, v959, v976, v977)
	mBase = m.M
	v981 = m.ExcPending
	if v981 != 0 {
		goto L5
	} else {
		goto L194
	}
L194:
	;
	if v980 != 0 {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v940 = v940 + int32(1)
	goto L186
L196:
	;
	goto L197
L197:
	;
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v937<<(uint(int32(2))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958)), 0, 4))) = v987
	v921 = v940
	v925 = v937
	goto L184
L198:
	;
	v990 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27748076, 0, 4))))
	v996 = m.G0
	v998 = v996 - int32(16)
	m.G0 = v998
	v1000 = F_my_hrtime(m)
	mBase = m.M
	v1003 = int64(1000000000)
	v1005 = v1000*int64(1000) + v990*v1003
	v1007 = base.I64_div_u_s(v1005, v1003)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 0, 8))) = v1007
	v1011 = v1005 - v1007*v1003
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v998)), 8, 4))) = uint32(v1011)
	v1014 = F___pthread_mutex_lock(m, int32(27748080))
	mBase = m.M
	v1016 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v1016 != 0 {
		goto L200
	} else {
		goto L201
	}
L199:
	;
	if v1064 != 0 {
		v940 = int32(0)
		goto L186
	} else {
		goto L215
	}
L200:
	;
	v1048 = F___pthread_mutex_unlock(m, int32(27748080))
	mBase = m.M
	v1051 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v1051 != 0 {
		v1064 = int32(0)
		goto L211
	} else {
		goto L212
	}
L201:
	;
	v1020 = int32(0)
	goto L202
L202:
	;
	v1024 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395665, 0, 1))))
	if v1024 != 0 {
		goto L200
	} else {
		goto L204
	}
L203:
	;
	goto L200
L204:
	;
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	if v1027 != 0 {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 10404, 4)))
	v1031 = base.B2i32(v1028 != int32(0))
	goto L207
L206:
	;
	v1031 = int32(0)
	goto L207
L207:
	;
	if v1020 == int32(73) {
		goto L200
	} else {
		goto L208
	}
L208:
	;
	if v1031 != 0 {
		goto L200
	} else {
		goto L209
	}
L209:
	;
	v1036 = F___pthread_cond_timedwait(m, int32(27748108), int32(27748080), v998)
	mBase = m.M
	v1038 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))))
	if v1038 != int32(1) {
		v1020 = v1036
		goto L202
	} else {
		goto L210
	}
L210:
	;
	goto L203
L211:
	;
	m.G0 = v998 + int32(16)
	goto L199
L212:
	;
	v1054 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395665, 0, 1))))
	if v1054 != 0 {
		v1064 = int32(0)
		goto L211
	} else {
		goto L213
	}
L213:
	;
	v1057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	if v1057 == int32(0) {
		v1064 = int32(1)
		goto L211
	} else {
		goto L214
	}
L214:
	;
	v1060 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1057)), 10404, 4)))
	v1064 = base.B2i32(v1060 == int32(0))
	goto L211
L215:
	;
	goto L187
L216:
	;
	v1088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 172, 4)))
	if v1088 != 0 {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	F__Z14free_tmp_tableP3THDP5TABLE(m, v1085, v1088)
	mBase = m.M
	v1090 = m.ExcPending
	if v1090 != 0 {
		goto L5
	} else {
		goto L220
	}
L218:
	;
	v1093 = v1085
	goto L219
L219:
	;
	F__ZN3THD19cleanup_after_queryEv(m, v1093)
	mBase = m.M
	v1095 = m.ExcPending
	if v1095 != 0 {
		goto L5
	} else {
		goto L221
	}
L220:
	;
	v1092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	v1093 = v1092
	goto L219
L221:
	;
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	v1098 = int32(27400632)
	v1101 = F___pthread_rwlock_trywrlock(m, v1098)
	mBase = m.M
	if v1101 != int32(10) {
		goto L223
	} else {
		goto L224
	}
L222:
	;
	v1167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1097)), 8, 4)))
	v1168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1097)), 4, 4)))
	if v1168 != 0 {
		goto L247
	} else {
		goto L248
	}
L223:
	;
	goto L222
L224:
	;
	v1106 = int32(-100)
	goto L225
L225:
	;
	v1108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	if v1108 == int32(0) {
		goto L227
	} else {
		goto L228
	}
L226:
	;
	v1121 = F___pthread_rwlock_trywrlock(m, v1098)
	mBase = m.M
	if v1121 != int32(10) {
		goto L223
	} else {
		goto L233
	}
L227:
	;
	goto L226
L228:
	;
	v1111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	if v1111 != 0 {
		goto L227
	} else {
		goto L229
	}
L229:
	;
	v1112 = base.AtomicFence(m)
	v1113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	if v1113 == int32(0) {
		goto L227
	} else {
		goto L230
	}
L230:
	;
	v1116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	if v1116 != 0 {
		goto L227
	} else {
		goto L231
	}
L231:
	;
	v1117 = base.AtomicFence(m)
	v1119 = v1106 + int32(2)
	if v1119 != 0 {
		v1106 = v1119
		goto L225
	} else {
		goto L232
	}
L232:
	;
	goto L227
L233:
	;
	goto L234
L234:
	;
	v1127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	if v1127 == int32(0) {
		goto L236
	} else {
		goto L237
	}
L235:
	;
	goto L223
L236:
	;
	v1161 = F___pthread_rwlock_trywrlock(m, v1098)
	mBase = m.M
	if v1161 == int32(10) {
		goto L234
	} else {
		goto L246
	}
L237:
	;
	goto L238
L238:
	;
	v1133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v1137 = base.AtomicRmwCmpxchg32(m, v1098, int32(4), v1133, v1133+int32(1))
	if v1133 != v1137 {
		goto L238
	} else {
		goto L240
	}
L239:
	;
	v1140 = v1127 | int32(-2147483648)
	v1142 = base.AtomicRmwCmpxchg32(m, v1098, int32(0), v1127, v1140)
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 8, 4)))
	v1144 = F___timedwait(m, v1098, v1140)
	mBase = m.M
	goto L241
L240:
	;
	goto L239
L241:
	;
	v1148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v1152 = base.AtomicRmwCmpxchg32(m, v1098, int32(4), v1148, v1148-int32(1))
	if v1148 != v1152 {
		goto L241
	} else {
		goto L243
	}
L242:
	;
	if v1144 == int32(0) {
		goto L236
	} else {
		goto L244
	}
L243:
	;
	goto L242
L244:
	;
	if v1144 != int32(27) {
		goto L223
	} else {
		goto L245
	}
L245:
	;
	goto L236
L246:
	;
	goto L235
L247:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1168)), 0, 4))) = v1167
	goto L249
L248:
	;
	goto L249
L249:
	;
	if v1167 != 0 {
		goto L250
	} else {
		goto L251
	}
L250:
	;
	v1170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1097)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1167)), 4, 4))) = v1170
	goto L252
L251:
	;
	goto L252
L252:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1097)), 4, 8))) = int64(0)
	v1174 = int32(27400632)
	goto L254
L253:
	;
	v1208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748064, 0, 4)))
	goto L267
L254:
	;
	v1184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	v1186 = int32(1)
	v1190 = v1185 & int32(2147483647)
	if v1190 != v1186 {
		goto L256
	} else {
		goto L257
	}
L255:
	;
	if v1197 != 0 {
		goto L263
	} else {
		goto L264
	}
L256:
	;
	v1193 = v1185 - v1186
	goto L258
L257:
	;
	v1193 = int32(0)
	goto L258
L258:
	;
	if v1190 != int32(2147483647) {
		goto L259
	} else {
		goto L260
	}
L259:
	;
	v1197 = v1193
	goto L261
L260:
	;
	v1197 = int32(0)
	goto L261
L261:
	;
	v1199 = base.AtomicRmwCmpxchg32(m, v1174, int32(0), v1185, v1197)
	if v1199 != v1185 {
		goto L254
	} else {
		goto L262
	}
L262:
	;
	goto L255
L263:
	;
	goto L253
L264:
	;
	v1201 = int32(0)
	if base.B2i32(v1184 == v1201)&base.B2i32(v1201 <= v1185) != 0 {
		goto L263
	} else {
		goto L265
	}
L265:
	;
	F___wasilibc_futex_wake_wasix(m, v1174, v1190)
	mBase = m.M
	goto L263
L266:
	;
	goto L4
L267:
	;
	base.MemoryFill(m, v1208+int32(2784), int32(0), int32(1112))
	goto L269
L269:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1208)), 3888, 4))) = int32(1)
	v1216 = F_my_hrtime(m)
	mBase = m.M
	v1218 = base.I64_div_u_s(v1216, int64(1000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1208)), 3936, 8))) = v1218
	goto L266
L270:
	;
	v1242 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 1))) = uint8(v1242)
	goto L273
L271:
	;
	goto L272
L272:
	;
	{
		m.ExcTag = uint32(v1235)
		m.ExcVals[0] = uint64(v1236)
		m.ExcPending = 1
	}
	goto L277
L273:
	;
	v1244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	F_my_free(m, v1244)
	mBase = m.M
	v1246 = m.ExcPending
	if v1246 != 0 {
		goto L275
	} else {
		goto L276
	}
L274:
	;
	goto L272
L275:
	;
	m.ExcPending = 0
	m.G0 = v75
	F__ZSt9terminatev(m)
	mBase = m.M
	v1252 = m.ExcPending
	if v1252 != 0 {
		goto L277
	} else {
		goto L278
	}
L276:
	;
	goto L274
L277:
	;
	return
L278:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L279:
	;
	goto L2
L280:
	;
	v1298 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 1))) = uint8(v1298)
	goto L283
L281:
	;
	goto L282
L282:
	;
	m.G0 = v18 + int32(2912)
	return
L283:
	;
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	F_my_free(m, v1300)
	mBase = m.M
	v1302 = m.ExcPending
	if v1302 != 0 {
		goto L285
	} else {
		goto L286
	}
L284:
	;
	goto L282
L285:
	;
	m.ExcPending = 0
	m.G0 = v75
	F__ZSt9terminatev(m)
	mBase = m.M
	v1308 = m.ExcPending
	if v1308 != 0 {
		goto L277
	} else {
		goto L287
	}
L286:
	;
	goto L284
L287:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN8feedbackL12show_pluginsEP3THDP13st_plugin_intPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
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
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v87 int32
	_ = v87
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
	var v93 int32
	_ = v93
	v8 = m.G0
	v10 = v8 - int32(464)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v12
	v20 = F_my_snprintf(m, v10+int32(80), int32(384), int32(8560564), v10+int32(32))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v25 & int32(255)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(base.Ui32(v25) >> (uint(int32(8)) % 32))
		v38 = F_my_snprintf(m, v10+int32(48), int32(20), int32(8695944), v10+int32(16))
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return int32(0)
		} else {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 48, 4)))
			v48 = m.T0[v47].(func(*base.Module, int32, int32, int32, int32) int32)(m, v41, v10+int32(80), v20, v45)
			mBase = m.M
			v49 = m.ExcPending
			if v49 != 0 {
				return int32(0)
			} else {
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 48, 4)))
				v58 = m.T0[v57].(func(*base.Module, int32, int32, int32, int32) int32)(m, v51, v10+int32(48), v38, v55)
				mBase = m.M
				v59 = m.ExcPending
				if v59 != 0 {
					return int32(0)
				} else {
					v61 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, l2)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return int32(0)
					} else {
						if v61 == int32(0) {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v65
							v71 = F_my_snprintf(m, v10+int32(80), int32(384), int32(8677666), v10)
							mBase = m.M
							v72 = m.ExcPending
							if v72 != 0 {
								return int32(0)
							} else {
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
								v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 48, 4)))
								v81 = m.T0[v80].(func(*base.Module, int32, int32, int32, int32) int32)(m, v74, v10+int32(80), v71, v78)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									return int32(0)
								} else {
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4)))
									v85 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
									v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 72, 4)))
									v89 = m.T0[v88].(func(*base.Module, int32, int64, int32) int32)(m, v84, v85, int32(1))
									mBase = m.M
									v90 = m.ExcPending
									if v90 != 0 {
										return int32(0)
									} else {
										v91 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, l2)
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											return int32(0)
										} else {
											v93 = v91
											m.G0 = v10 + int32(464)
											return v93
										}
									}
								}
							}
						} else {
							v93 = int32(1)
							m.G0 = v10 + int32(464)
							return v93
						}
					}
				}
			}
		}
	}
}
func F__ZN8feedbackL4initEPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int64
	_ = v42
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v221 int32
	_ = v221
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v351 int32
	_ = v351
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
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
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v428 int32
	_ = v428
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v498 int32
	_ = v498
	var v505 int32
	_ = v505
	var v509 int32
	_ = v509
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v523 int64
	_ = v523
	var v526 int32
	_ = v526
	var v531 int64
	_ = v531
	var v535 int64
	_ = v535
	var v539 int64
	_ = v539
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v559 int64
	_ = v559
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v579 int64
	_ = v579
	var v583 int64
	_ = v583
	var v587 int64
	_ = v587
	var v591 int64
	_ = v591
	var v595 int64
	_ = v595
	var v599 int64
	_ = v599
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v618 int64
	_ = v618
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v629 int32
	_ = v629
	var v634 int64
	_ = v634
	var v638 int64
	_ = v638
	var v642 int64
	_ = v642
	var v646 int64
	_ = v646
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v705 int32
	_ = v705
	var v712 int32
	_ = v712
	v2 = int32(0)
	v17 = m.G0
	v19 = v17 + int32(-64)
	m.G0 = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12909)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18759424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748172, 0, 4))) = l0
	v30 = int32(27747660)
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8583812, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27747664, 0, 1))) = uint8(v36)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8583808, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27747660, 0, 4))) = v39
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8592382, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27747660, 65, 8))) = v42
	v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8592390, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27747733, 0, 2))) = uint16(v47)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8820973, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27747660, 130, 4))) = v50
	v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8820977, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27747794, 0, 2))) = uint16(v55)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27747660, 195, 4))) = v50
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27747859, 0, 2))) = uint16(v55)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8815917, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27747923, 0, 4))) = v64
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8815914, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27747660, 260, 4))) = v67
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8876982, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27747988, 0, 4))) = v72
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8876979, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27747660, 325, 4))) = v75
	goto L1
L1:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748050, 0, 1))) = uint8(int32(1))
	v82 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748168, 0, 4))) = v82
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748184, 0, 4)))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
	if v86 == v82 {
		v705 = v19
		v712 = v2
		goto L2
	} else {
		goto L3
	}
L2:
	;
	m.G0 = v705 - int32(-64)
	return v712
L3:
	;
	v90 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748168, 0, 4))) = v90
	v93 = v85
	v100 = v90
	goto L4
L4:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	if v109 != int32(32) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v93 = v93 + int32(1)
	v100 = v696
	goto L4
L7:
	;
	if v109 != 0 {
		v696 = v100
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v694 = v100 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748168, 0, 4))) = v694
	v696 = v694
	goto L6
L10:
	;
	v116 = F_my_malloc(m, v100<<(uint(int32(2))%32), int32(16))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748164, 0, 4))) = v116
	v121 = int32(1)
	if v116 == int32(0) {
		v705 = v19
		v712 = v121
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748184, 0, 4)))
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	if v126 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v128 = v125 + int32(1)
	v129 = v128
	v133 = v125
	v136 = v128
	v144 = v2
	goto L17
L15:
	;
	v498 = v19
	v505 = v121
	goto L16
L16:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748168, 0, 4)))
	if v509 != 0 {
		goto L105
	} else {
		goto L106
	}
L17:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
	v146 = int32(32)
	if v145|v146 == v146 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v498 = v19
	v505 = v121
	goto L16
L19:
	;
	if base.Ui32(v133) < base.Ui32(v129) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v471 = v145
	v474 = v133
	v485 = v144
	goto L21
L21:
	;
	v486 = int32(1)
	if v471&int32(255) != 0 {
		v129 = v129 + v486
		v133 = v474
		v136 = v136 + v486
		v144 = v485
		goto L17
	} else {
		goto L103
	}
L22:
	;
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 1))))
	v471 = v469
	v474 = v129 + int32(1)
	v485 = v466
	goto L21
L23:
	;
	v151 = int32(0)
	v153 = v136 - v133
	v155 = F_my_strndup(m, v133, v153, int32(16))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L11
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v445 = int32(27748168)
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748168, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748168, 0, 4))) = v447 - int32(1)
	v466 = v144
	goto L22
L26:
	;
	v393 = v144 << (uint(int32(2)) % 32)
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748164, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393+v395)), 0, 4))) = v377
	if v377 != 0 {
		goto L88
	} else {
		goto L89
	}
L27:
	;
	if v155 == int32(0) {
		v377 = v151
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v164 = v155
	v165 = int32(8825258)
	goto L33
L29:
	;
	if v372 != 0 {
		v377 = v372
		goto L26
	} else {
		goto L86
	}
L30:
	;
	v372 = int32(0)
	goto L29
L31:
	;
	if v181 != 0 {
		goto L37
	} else {
		goto L38
	}
L32:
	;
	goto L31
L33:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 1))))
	if v169 == int32(0) {
		v181 = int32(1)
		goto L32
	} else {
		goto L35
	}
L34:
	;
	v181 = int32(0)
	goto L32
L35:
	;
	v172 = int32(1)
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 1))))
	if v169 == v174 {
		v164 = v164 + v172
		v165 = v165 + v172
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	v211 = int32(7)
	goto L39
L38:
	;
	v189 = v155
	v190 = int32(8825249)
	goto L42
L39:
	;
	v212 = v211 + v155
	v221 = v151
	goto L47
L40:
	;
	if v206 == int32(0) {
		goto L30
	} else {
		goto L46
	}
L41:
	;
	goto L40
L42:
	;
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))))
	if v194 == int32(0) {
		v206 = int32(1)
		goto L41
	} else {
		goto L44
	}
L43:
	;
	v206 = int32(0)
	goto L41
L44:
	;
	v197 = int32(1)
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))))
	if v194 == v199 {
		v189 = v189 + v197
		v190 = v190 + v197
		goto L42
	} else {
		goto L45
	}
L45:
	;
	goto L43
L46:
	;
	v211 = int32(8)
	goto L39
L47:
	;
	v229 = v221 + v212
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 1))))
	switch v230 - int32(47) {
	case 0, 11:
		goto L49
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto L50
	default:
		goto L51
	}
L48:
	;
	if v230 == int32(58) {
		goto L54
	} else {
		goto L55
	}
L49:
	;
	goto L48
L50:
	;
	v221 = v221 + int32(1)
	goto L47
L51:
	;
	if v230 == int32(0) {
		goto L49
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	if v280&int32(255) == int32(0) {
		goto L67
	} else {
		goto L68
	}
L54:
	;
	v239 = v221 + v212
	v246 = int32(0)
	goto L57
L55:
	;
	goto L56
L56:
	;
	if v181 != 0 {
		goto L60
	} else {
		goto L61
	}
L57:
	;
	v259 = int32(1)
	v260 = v246 + v259
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246+v239+v259)), 0, 1))))
	if base.Ui32((v264-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		v246 = v260
		goto L57
	} else {
		goto L59
	}
L58:
	;
	v279 = v246
	v280 = v264
	v281 = v260 + v239
	v288 = v239 + int32(1)
	goto L53
L59:
	;
	goto L58
L60:
	;
	v274 = int32(8820049)
	goto L62
L61:
	;
	v274 = int32(8813825)
	goto L62
L62:
	;
	if v181 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v277 = int32(2)
	goto L65
L64:
	;
	v277 = int32(3)
	goto L65
L65:
	;
	v279 = v277
	v280 = v230
	v281 = v229
	v288 = v274
	goto L53
L66:
	;
	v303 = int32(0)
	if v221 == v303 {
		v351 = v303
		goto L70
	} else {
		goto L71
	}
L67:
	;
	v301 = int32(8825485)
	v302 = int32(1)
	goto L66
L68:
	;
	goto L69
L69:
	;
	v300 = F_strlen(m, v281)
	mBase = m.M
	v301 = v281
	v302 = v300
	goto L66
L70:
	;
	v372 = v351
	goto L29
L71:
	;
	if v279 == int32(0) {
		v351 = v303
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))))
	if v308 != int32(47) {
		v351 = v303
		goto L70
	} else {
		goto L73
	}
L73:
	;
	v312 = F_my_strndup(m, v212, v221, int32(16))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L11
	} else {
		goto L74
	}
L74:
	;
	v315 = F_my_strndup(m, v288, v279, int32(16))
	mBase = m.M
	v316 = m.ExcPending
	if v316 != 0 {
		goto L11
	} else {
		goto L75
	}
L75:
	;
	v318 = F_my_strndup(m, v301, v302, int32(16))
	mBase = m.M
	v319 = m.ExcPending
	if v319 != 0 {
		goto L11
	} else {
		goto L76
	}
L76:
	;
	if v312 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v332 = F__Znwm(m, int32(60))
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L11
	} else {
		goto L85
	}
L78:
	;
	F_my_free(m, v312)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L11
	} else {
		goto L82
	}
L79:
	;
	if v315 == int32(0) {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	if v318 != 0 {
		goto L77
	} else {
		goto L81
	}
L81:
	;
	goto L78
L82:
	;
	F_my_free(m, v315)
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L11
	} else {
		goto L83
	}
L83:
	;
	F_my_free(m, v318)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L11
	} else {
		goto L84
	}
L84:
	;
	v372 = int32(0)
	goto L29
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 8, 4))) = v153
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 4, 4))) = v155
	v336 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 56, 1))) = uint8(base.B2i32(v181 == v336))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 52, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 32, 4))) = v302
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 28, 4))) = v318
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 24, 4))) = v279
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 20, 4))) = v315
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 16, 4))) = v221
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 12, 4))) = v312
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4))) = int32(16880896)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 40, 4))) = v336
	v351 = v332
	goto L70
L86:
	;
	F_my_free(m, v155)
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L11
	} else {
		goto L87
	}
L87:
	;
	v377 = int32(0)
	goto L26
L88:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748164, 0, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400+v393)), 0, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748188, 0, 4)))
	if v404 != 0 {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v153
	F__Z15sql_print_errorPKcz(m, int32(8902216), v19)
	mBase = m.M
	v428 = m.ExcPending
	if v428 != 0 {
		goto L11
	} else {
		goto L102
	}
L91:
	;
	v405 = F_strlen(m, v404)
	mBase = m.M
	v406 = v405
	goto L93
L92:
	;
	v406 = int32(0)
	goto L93
L93:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 16, 4)))
	v409 = m.T0[v408].(func(*base.Module, int32, int32, int32) int32)(m, v402, v404, v406)
	mBase = m.M
	v410 = m.ExcPending
	if v410 != 0 {
		goto L11
	} else {
		goto L94
	}
L94:
	;
	if v409 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748188, 0, 4)))
	if v412 != 0 {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	goto L97
L97:
	;
	v466 = v144 + int32(1)
	goto L22
L98:
	;
	v414 = v412
	goto L100
L99:
	;
	v414 = int32(8951523)
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v414
	F__Z15sql_print_errorPKcz(m, int32(8903094), v19+int32(16))
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L11
	} else {
		goto L101
	}
L101:
	;
	goto L97
L102:
	;
	goto L25
L103:
	;
	goto L18
L104:
	;
	v705 = v498
	v712 = int32(0)
	goto L2
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748104, 0, 4))) = int32(0)
	v518 = m.G0
	v520 = v518 - int32(32)
	v522 = v520 + int32(16)
	v523 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 8))) = v523
	v526 = v520 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 8))) = v523
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 8, 8))) = v523
	v531 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748080, 0, 8))) = v531
	v535 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748088, 0, 8))) = v535
	v539 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748096, 0, 8))) = v539
	goto L110
L106:
	;
	goto L107
L107:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748164, 0, 4)))
	F_my_free(m, v688)
	mBase = m.M
	v690 = m.ExcPending
	if v690 != 0 {
		goto L11
	} else {
		goto L121
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27748156, 0, 4))) = int32(0)
	v554 = m.G0
	v556 = v554 - int32(48)
	v558 = v556 + int32(8)
	v559 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 8))) = v559
	v562 = v556 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 8))) = v559
	v566 = v556 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 8))) = v559
	v570 = v556 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 8))) = v559
	v574 = v556 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 8))) = v559
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 8))) = v559
	v579 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748108, 0, 8))) = v579
	v583 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748116, 0, 8))) = v583
	v587 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748124, 0, 8))) = v587
	v591 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748132, 0, 8))) = v591
	v595 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748140, 0, 8))) = v595
	v599 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27748148, 0, 8))) = v599
	goto L112
L110:
	;
	goto L111
L111:
	;
	goto L108
L112:
	;
	v603 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27748160, 0, 1))) = uint8(v603)
	v606 = v498 + int32(28)
	v612 = m.G0
	v613 = int32(48)
	v614 = v612 - v613
	m.G0 = v614
	v617 = v614 + int32(16)
	v618 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 8))) = v618
	v621 = v614 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 8))) = v618
	v625 = v614 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 8))) = v618
	v629 = v614 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 0, 4))) = v603
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 8, 8))) = v618
	v634 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 8))) = v634
	v638 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498+int32(36))), 0, 8))) = v638
	v642 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498+int32(44))), 0, 8))) = v642
	v646 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498+int32(52))), 0, 8))) = v646
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498+int32(60))), 0, 4))) = v650
	v652 = int32(18889888)
	F___pthread_rwlock_rdlock(m, v652)
	mBase = m.M
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126564, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 4))) = v655
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126568, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 4, 4))) = v658
	F___pthread_rwlock_unlock(m, v652)
	mBase = m.M
	m.G0 = v614 + v613
	goto L113
L113:
	;
	goto L115
L114:
	;
	v679 = F___wrap_pthread_create(m, int32(27748192), v498+int32(28), int32(12910), int32(0))
	mBase = m.M
	v680 = m.ExcPending
	if v680 != 0 {
		goto L11
	} else {
		goto L118
	}
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498+int32(28))), 12, 4))) = int32(0)
	goto L117
L117:
	;
	goto L114
L118:
	;
	if v679 == int32(0) {
		goto L104
	} else {
		goto L119
	}
L119:
	;
	F__Z15sql_print_errorPKcz(m, int32(8694365), int32(0))
	mBase = m.M
	v686 = m.ExcPending
	if v686 != 0 {
		goto L11
	} else {
		goto L120
	}
L120:
	;
	v705 = v498
	v712 = v505
	goto L2
L121:
	;
	goto L104
}
func F__ZN8feedbackL9make_condEP3THDP10TABLE_LISTP19st_mysql_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v37, v37__h uint64
	_, _ = v37, v37__h
	var v38 int32
	_ = v38
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int64
	_ = v76
	var v78 int32
	_ = v78
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v108 int64
	_ = v108
	var v113 int64
	_ = v113
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int64
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178, v178__h uint64
	_, _ = v178, v178__h
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v211 int64
	_ = v211
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int64
	_ = v238
	var v240 int64
	_ = v240
	var v242 int64
	_ = v242
	var v245 int64
	_ = v245
	var v247 int64
	_ = v247
	var v249 int64
	_ = v249
	var v255 int64
	_ = v255
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int64
	_ = v342
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v368, v368__h uint64
	_, _ = v368, v368__h
	var v371 int32
	_ = v371
	var v385 int64
	_ = v385
	var v390 int64
	_ = v390
	var v395 int32
	_ = v395
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v468 int32
	_ = v468
	v4 = int32(0)
	v11, v11__h = 0x0, 0x0
	v19 = m.G0
	v21 = v19 - int32(16)
	m.G0 = v21
	goto L1
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v25 = F_alloc_root(m, v23, int32(44))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v25 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	v35 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 8))) = v35
	v37, v37__h = 0x0, 0x0
	v38 = int32(0)
	base.Simd_p_v128_store(m, v25, v38, v37, v37__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 8))) = v35
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 1))) = uint8(v38)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 4))) = v38
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 24, 4))) = int32(4229)
	goto L9
L8:
	;
	goto L9
L9:
	;
	if v25 == int32(0) {
		v468 = v4
		goto L10
	} else {
		goto L11
	}
L10:
	;
	m.G0 = v21 + int32(16)
	return v468
L11:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v50 == int32(0) {
		v468 = v4
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 116, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v56 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 1))) = uint8(v56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = l1
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4))) = v60
	goto L13
L13:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v64 = F_alloc_root(m, v62, int32(152))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	if v64 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L5
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L18:
	;
	v468 = int32(1)
	goto L10
L19:
	;
	goto L20
L20:
	;
	v75 = F__ZN4ItemC2EP3THD(m, v64, l0)
	mBase = m.M
	v76 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 80, 8))) = v76
	v78 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 70, 2))) = uint16(v78)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = int32(16361128)
	v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 68, 2))))
	v88 = v86 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 68, 2))) = uint16(v88)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 120, 8))) = v76
	v92 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 112, 1))) = uint8(v92)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 104, 8))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 96, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 140, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 128, 4))) = int32(16214972)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 132, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 136, 4))) = v75 + int32(132)
	v108 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = int32(16214072)
	v113 = v108 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v113)>>(uint(int64(32))%64))) != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v118 = int32(-1)
	goto L23
L22:
	;
	v118 = base.I32_wrap_i64(v113)
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4))) = v118
	goto L24
L24:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16214180, 0, 4)))
	m.T0[v121].(func(*base.Module, int32))(m, v75)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4))) = int32(16250428)
	v133 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 112, 1))) = uint8(v133)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 128, 4))) = int32(16251328)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4))) = v75
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v138 != 0 {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	v124 = int32(m.ExcTag)
	v125 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v128 = F__ZN16Item_basic_valueD2Ev(m, v75)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L5
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	{
		m.ExcTag = uint32(v124)
		m.ExcVals[0] = uint64(v125)
		m.ExcPending = 1
	}
	goto L5
L29:
	;
	v140 = l1 + int32(44)
	v142 = l1 + int32(20)
	v144 = v55 + int32(24)
	v150 = l2
	goto L32
L30:
	;
	goto L31
L31:
	;
	v455 = F__ZN9Item_cond10fix_fieldsEP3THDPP4Item(m, v75, l0, v21+int32(12))
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L5
	} else {
		goto L89
	}
L32:
	;
	goto L34
L33:
	;
	goto L31
L34:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v168 = F_alloc_root(m, v166, int32(176))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	if v168 != 0 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L5
	} else {
		goto L38
	}
L37:
	;
	goto L35
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	v177 = int32(0)
	v178, v178__h = 0x0, 0x0
	v179 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 12, 4))) = v179
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 10, 1))) = uint8(v177)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 2))) = uint16(v177)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4))) = v177
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = int32(16258368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 28, 4))) = v179
	base.Simd_p_v128_store(m, v168, int32(32), v178, v178__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 48, 2))) = uint16(v177)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 68, 8))) = int64(-72057594037927932)
	v202 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 76, 1))) = uint8(v202)
	if v188&int32(4096) != 0 {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	goto L41
L41:
	;
	goto L52
L42:
	;
	goto L41
L43:
	;
	v208 = int32(223)
	goto L45
L44:
	;
	v208 = int32(255)
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 20, 4))) = v208
	v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 60, 8))) = v211
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 52, 8))) = v211
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 24, 4))) = v214
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v168
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 2320, 4)))
	if v218 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v230 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 80, 4))) = v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = int32(16259232)
	v234 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 68, 2))))
	v236 = v234 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 68, 2))) = uint16(v236)
	v238 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 84, 8))) = v238
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 92, 8))) = v240
	v242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 108, 4))) = v25
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 100, 8))) = v242
	v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 112, 8))) = v245
	v247 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 120, 8))) = v247
	v249 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 144, 4))) = int32(131071)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 136, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 128, 8))) = v249
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 172, 4))) = v230
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 148, 4))) = int32(16264684)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = int32(16263796)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 52, 8))) = v255
	base.Simd_p_v128_store(m, v168, int32(152), v178, v178__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 168, 1))) = uint8(v230)
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 16, 4))) = int32(2)
	if v268 == v230 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 560, 4)))
	v222 = int32(1)
	if base.Ui32(v222) < base.Ui32(v221-v222) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 512, 4))) = v226 + int32(1)
	goto L46
L49:
	;
	v280 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 70, 2))))
	v282 = v280 | int32(4)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 70, 2))) = uint16(v282)
	goto L42
L50:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 560, 4)))
	if v273 == int32(1) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 528, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 528, 4))) = v276 + int32(1)
	goto L49
L52:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v286 = F_alloc_root(m, v284, int32(84))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	if v286 != 0 {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v293 = m.ExcPending
	if v293 != 0 {
		goto L5
	} else {
		goto L56
	}
L55:
	;
	goto L53
L56:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L57:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(4))), 0, 4)))
	v299 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v286, l0, v294, v297, int32(18519836))
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L5
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	goto L61
L60:
	;
	goto L59
L61:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v303 = F_alloc_root(m, v301, int32(84))
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v311 = int32(1)
	if v303 == int32(0) {
		v468 = v311
		goto L10
	} else {
		goto L66
	}
L63:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L5
	} else {
		goto L65
	}
L64:
	;
	goto L62
L65:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L66:
	;
	v317 = F__ZN11Item_stringC2EP3THDPKcmPK15charset_info_st10Derivation(m, v303, l0, int32(8716895), int32(1), int32(18519836))
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L5
	} else {
		goto L67
	}
L67:
	;
	if v168 == int32(0) {
		v468 = v311
		goto L10
	} else {
		goto L68
	}
L68:
	;
	if v286 == int32(0) {
		v468 = v311
		goto L10
	} else {
		goto L69
	}
L69:
	;
	goto L70
L70:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v325 = F_alloc_root(m, v323, int32(232))
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	if v325 == int32(0) {
		v468 = v311
		goto L10
	} else {
		goto L75
	}
L72:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L5
	} else {
		goto L74
	}
L73:
	;
	goto L71
L74:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L75:
	;
	v335 = F__ZN4ItemC2EP3THD(m, v325, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 96, 4))) = int32(2)
	v338 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 80, 4))) = v338
	v340 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 112, 1))) = uint8(v340)
	v342 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 104, 8))) = v342
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 92, 4))) = v286
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 88, 4))) = v168
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 120, 8))) = v342
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 84, 4))) = v335 + int32(88)
	v352 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 68, 2))))
	v354 = v352 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 68, 2))) = uint16(v354)
	v356 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 70, 2))))
	v357 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = int32(16361128)
	v363 = v357 | v356
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 70, 2))) = uint16(v363)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 132, 1))) = uint8(v338)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 128, 4))) = int32(16761508)
	v368, v368__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v335, int32(136), v368, v368__h)
	v371 = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 172, 4))) = v371
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 164, 8))) = int64(1095216660481)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 160, 4))) = v371
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 156, 2))) = uint16(v338)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 152, 4))) = v317
	base.Simd_p_v128_store(m, v335, int32(176), v11, v11__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 192, 2))) = uint16(v338)
	v385 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = int32(16760604)
	v390 = v385 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v390)>>(uint(int64(32))%64))) != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v395 = int32(-1)
	goto L78
L77:
	;
	v395 = base.I32_wrap_i64(v390)
	goto L78
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 4))) = v395
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 196, 4))) = int32(18519724)
	v399 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 216, 2))) = uint16(v399)
	base.Simd_p_v128_store(m, v335, int32(200), v11, v11__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 224, 1))) = uint8(v399)
	goto L79
L79:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v407 = F_alloc_root(m, v405, int32(8))
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	if v407 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L81:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L5
	} else {
		goto L83
	}
L82:
	;
	goto L80
L83:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L84:
	;
	v433 = v150 + int32(8)
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4)))
	if v434 != 0 {
		v150 = v433
		goto L32
	} else {
		goto L88
	}
L85:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4))) = int32(0)
	goto L84
L86:
	;
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 4, 4))) = v335
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4))) = int32(18584248)
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 136, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 0, 4))) = v407
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 136, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 136, 4))) = v426
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 140, 4))) = v428 + int32(1)
	goto L84
L88:
	;
	goto L33
L89:
	;
	if v455 != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v468 = int32(1)
	goto L10
L91:
	;
	goto L92
L92:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	v468 = v458
	goto L10
}
func F__ZN8sp_instr8opt_markEP7sp_headP4ListIS_E(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v4
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	return v6 + v4
}
func F__ZN8sux_lockI14ssux_lock_implILb1EEE8x_unlockEb(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v5 = v3 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v5
	if v5 != 0 {
		return
	} else {
		v7 = int32(0)
		atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(132), 4))), uint32(v7))
		atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(124), 4))), uint32(v7))
		v13 = int32(3)
		v15 = base.AtomicRmwSub32(m, l0, v7, v13)
		if v15 == v13 {
			return
		} else {
			F__ZN14srw_mutex_implILb1EE4wakeEv(m, l0)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				return
			}
		}
	}
}
