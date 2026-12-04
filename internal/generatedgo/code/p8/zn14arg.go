package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Arg_comparator12compare_timeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v17 int32
	_ = v17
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
	var v24 int32
	_ = v24
	var v25 int64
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
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 340, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32) int64)(m, v11, v9)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 74, 1))))
		if v20 != 0 {
			v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
			if v42 == int32(1) {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v46 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 74, 1))) = uint8(v46)
			} else {
			}
			return int32(-1)
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 340, 4)))
			v25 = m.T0[v24].(func(*base.Module, int32, int32) int64)(m, v22, v9)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 74, 1))))
				if v29 != 0 {
					v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
					if v42 == int32(1) {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v46 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 74, 1))) = uint8(v46)
					} else {
					}
					return int32(-1)
				} else {
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
					if v30 == int32(1) {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v34 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 74, 1))) = uint8(v34)
					} else {
					}
					return base.B2i32(v25 < v14) - base.B2i32(v14 < v25)
				}
			}
		}
	}
}
func F__ZN14Arg_comparator16compare_e_nativeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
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
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	v7 = m.G1
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(372))), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v15 = l0 + int32(56)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 592, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32, int32, int32, int32) int32)(m, v11, v10, v13, v15)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
		v26 = l0 + int32(156)
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 592, 4)))
		v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32) int32)(m, v22, v10, v24, v26)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			if v18|v29 != 0 {
				return v29 ^ v18 ^ int32(1)
			} else {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 548, 4)))
				v39 = m.T0[v38].(func(*base.Module, int32, int32, int32) int32)(m, v36, v15, v26)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					return base.B2i32(v39 == int32(0))
				}
			}
		}
	}
}
func F__ZN14Arg_comparator16compare_json_strEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = F__ZN14Arg_comparator22compare_json_str_basicEP4ItemS1_(m, l0, v3, v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__ZN14Arg_comparator17compare_e_decimalEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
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
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v237 int32
	_ = v237
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v397 int32
	_ = v397
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v468 int32
	_ = v468
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v490 int32
	_ = v490
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v515 int32
	_ = v515
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v536 int32
	_ = v536
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v571 int32
	_ = v571
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v597 int32
	_ = v597
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v617 int32
	_ = v617
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v639 int32
	_ = v639
	var v655 int32
	_ = v655
	var v672 int32
	_ = v672
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v730 int32
	_ = v730
	var v733 int32
	_ = v733
	var v734 int32
	_ = v734
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v759 int32
	_ = v759
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v806 int32
	_ = v806
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v822 int32
	_ = v822
	var v825 int32
	_ = v825
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v846 int32
	_ = v846
	var v850 int32
	_ = v850
	var v853 int32
	_ = v853
	var v861 int32
	_ = v861
	var v863 int32
	_ = v863
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v870 int32
	_ = v870
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v885 int32
	_ = v885
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v944 int32
	_ = v944
	var v945 int32
	_ = v945
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v965 int32
	_ = v965
	var v968 int32
	_ = v968
	var v982 int32
	_ = v982
	var v984 int32
	_ = v984
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1023 int32
	_ = v1023
	var v1027 int32
	_ = v1027
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1045 int32
	_ = v1045
	var v1051 int32
	_ = v1051
	var v1057 int32
	_ = v1057
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1063 int32
	_ = v1063
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1083 int32
	_ = v1083
	var v1091 int32
	_ = v1091
	var v1096 int32
	_ = v1096
	var v1101 int32
	_ = v1101
	var v1104 int32
	_ = v1104
	var v1116 int32
	_ = v1116
	var v1127 int32
	_ = v1127
	var v1131 int32
	_ = v1131
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1138 int32
	_ = v1138
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1150 int32
	_ = v1150
	var v1151 int32
	_ = v1151
	var v1154 int32
	_ = v1154
	var v1163 int32
	_ = v1163
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1178 int32
	_ = v1178
	var v1184 int32
	_ = v1184
	var v1195 int32
	_ = v1195
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1200 int32
	_ = v1200
	var v1208 int32
	_ = v1208
	var v1210 int32
	_ = v1210
	var v1213 int32
	_ = v1213
	var v1214 int32
	_ = v1214
	var v1219 int32
	_ = v1219
	var v1225 int32
	_ = v1225
	var v1227 int32
	_ = v1227
	var v1228 int32
	_ = v1228
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1232 int32
	_ = v1232
	var v1235 int32
	_ = v1235
	var v1237 int32
	_ = v1237
	var v1245 int32
	_ = v1245
	var v1255 int32
	_ = v1255
	var v1257 int32
	_ = v1257
	var v1260 int32
	_ = v1260
	var v1265 int32
	_ = v1265
	var v1270 int32
	_ = v1270
	var v1273 int32
	_ = v1273
	var v1276 int32
	_ = v1276
	var v1287 int32
	_ = v1287
	var v1303 int32
	_ = v1303
	var v1320 int32
	_ = v1320
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1328 int32
	_ = v1328
	var v1329 int32
	_ = v1329
	var v1331 int32
	_ = v1331
	var v1334 int32
	_ = v1334
	var v1335 int32
	_ = v1335
	var v1338 int32
	_ = v1338
	var v1344 int32
	_ = v1344
	var v1345 int32
	_ = v1345
	var v1350 int32
	_ = v1350
	v9 = m.G0
	v11 = v9 - int32(128)
	m.G0 = v11
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = F__ZN4VDecC2EP4Item(m, v11+int32(68), v16)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v25 = F__ZN4VDecC2EP4Item(m, v11+int32(8), v24)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v30 = int32(0)
	v31 = base.B2i32(v27|v28 == v30)
	if v27 == v30 {
		v1350 = v31
		goto L4
	} else {
		goto L5
	}
L4:
	;
	m.G0 = v11 + int32(128)
	return v1350
L5:
	;
	if v28 == int32(0) {
		v1350 = v31
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 2))))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	if v39 <= v38 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 0, 4)))
	v686 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 8, 2))))
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 4, 4)))
	if v687 <= v686 {
		goto L156
	} else {
		goto L157
	}
L8:
	;
	v682 = v27
	v683 = v28
	goto L7
L9:
	;
	goto L10
L10:
	;
	v42 = v17 + int32(4)
	v44 = int32(0)
	if v44 < v38 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v672&int32(30) != 0 {
		goto L151
	} else {
		goto L152
	}
L12:
	;
	v60 = base.I32_div_u_s(v38+int32(8), int32(9))
	v67 = v60
	goto L14
L13:
	;
	v61 = int32(0)
	v65 = base.I32_div_u_s(v61-v38, int32(9))
	v67 = v61 - v65
	goto L14
L14:
	;
	v69 = int32(0)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v69 < v70 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v73 = int32(8)
	goto L17
L16:
	;
	v73 = v69
	goto L17
L17:
	;
	v76 = base.I32_div_s(v73+v70, int32(9))
	v78 = int32(0)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	if v78 < v79 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v82 = int32(8)
	goto L20
L19:
	;
	v82 = v78
	goto L20
L20:
	;
	v85 = base.I32_div_s(v82+v79, int32(9))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	switch int32(2) {
	case 0:
		goto L22
	default:
		v97 = int32(5)
		goto L21
	case 3:
		goto L24
	case 4:
		goto L23
	}
L21:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	v99 = v67 + v76
	if v86 < v99 {
		goto L31
	} else {
		goto L32
	}
L22:
	;
	v97 = int32(10)
	goto L21
L23:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 1))))
	if v94 != 0 {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 1))))
	if v90 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v91 = int32(10)
	goto L27
L26:
	;
	v91 = int32(0)
	goto L27
L27:
	;
	v97 = v91
	goto L21
L28:
	;
	v95 = int32(0)
	goto L30
L29:
	;
	v95 = int32(10)
	goto L30
L30:
	;
	v97 = v95
	goto L21
L31:
	;
	v102 = v86 - v76
	v105 = v102 * int32(9)
	v106 = v102
	v107 = int32(1)
	goto L33
L32:
	;
	v105 = v38
	v106 = v67
	v107 = v44
	goto L33
L33:
	;
	if v105+v70 < int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v111 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v111
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 1))) = uint8(v111)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8))) = int64(1)
	v672 = v111
	goto L11
L35:
	;
	goto L36
L36:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 16, 4)))
	if v27 != v42 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	if v106 < v85 {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	v186 = v98
	v187 = v118
	goto L39
L39:
	;
	if v85 < v106 {
		goto L55
	} else {
		goto L56
	}
L40:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 1))) = uint8(v174)
	if v76 < v86 {
		goto L50
	} else {
		goto L51
	}
L41:
	;
	v121 = v85
	goto L43
L42:
	;
	v121 = v106
	goto L43
L43:
	;
	v124 = (v76 + v121) << (uint(int32(2)) % 32)
	if v124 <= int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v164 = v98
	v165 = v98
	goto L40
L45:
	;
	goto L46
L46:
	;
	v127 = int32(2)
	v140 = v76<<(uint(v127)%32) + v121<<(uint(v127)%32) + v98 - int32(4)
	v141 = v118 + v124
	goto L47
L47:
	;
	v151 = int32(4)
	v152 = v141 - v151
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = v153
	if base.Ui32(v118) < base.Ui32(v152) {
		v140 = v140 - v151
		v141 = v152
		goto L47
	} else {
		goto L49
	}
L48:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	v164 = v158
	v165 = v158
	goto L40
L49:
	;
	goto L48
L50:
	;
	v177 = v76
	goto L52
L51:
	;
	v177 = v86
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v177 * int32(9)
	v186 = v164
	v187 = v165
	goto L39
L53:
	;
	v672 = v655
	goto L11
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v628
	v655 = v639
	goto L53
L55:
	;
	if v86 < v99 {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	goto L57
L57:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	if v213 <= v105 {
		v628 = v105
		v639 = v107
		goto L54
	} else {
		goto L62
	}
L58:
	;
	v198 = v86
	goto L60
L59:
	;
	v198 = v99
	goto L60
L60:
	;
	v202 = (v198 - (v76 + v85)) << (uint(int32(2)) % 32)
	if v202 == int32(0) {
		v628 = v105
		v639 = v107
		goto L54
	} else {
		goto L61
	}
L61:
	;
	v205 = int32(2)
	base.MemoryFill(m, v186+v76<<(uint(v205)%32)+v85<<(uint(v205)%32), int32(0), v202)
	v628 = v105
	v639 = v107
	goto L54
L62:
	;
	v215 = v106 + v76
	v219 = v215<<(uint(int32(2))%32) - int32(4)
	v220 = v186 + v219
	v222 = v106 * int32(9)
	if v222 == v105 {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	if v385 <= int32(999999999) {
		goto L94
	} else {
		goto L95
	}
L64:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))) = v375 + int32(1)
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	v384 = v220
	v385 = v379
	goto L63
L65:
	;
	if int32(0) < v215 {
		goto L64
	} else {
		goto L92
	}
L66:
	;
	v224 = v219 + v187
	switch v97 {
	case 0:
		goto L73
	default:
		goto L71
	case 5:
		goto L72
	}
L67:
	;
	goto L68
L68:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	v305 = int32(2)
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222<<(uint(v305)%32)+(v105^int32(-1))<<(uint(v305)%32)+int32(16037152))), 0, 4)))
	v315 = base.I32_div_s(v304, v314)
	v316 = int32(10)
	v317 = base.I32_div_s(v315, v316)
	v320 = v315 - v317*v316
	if v97 < v320 {
		goto L86
	} else {
		goto L87
	}
L69:
	;
	v297 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4))) = v297
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 1))) = uint8(v297)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 8))) = int64(1)
	v672 = v297
	goto L11
L70:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	v384 = v220
	v385 = v296
	goto L63
L71:
	;
	if v215 == int32(0) {
		goto L69
	} else {
		goto L84
	}
L72:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4)))
	if int32(599999999) < v250 {
		goto L65
	} else {
		goto L79
	}
L73:
	;
	v225 = v85 - v106
	if v225 <= int32(0) {
		goto L71
	} else {
		goto L74
	}
L74:
	;
	v237 = v224 + v225<<(uint(int32(2))%32)
	goto L75
L75:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	if v246 != 0 {
		goto L65
	} else {
		goto L77
	}
L76:
	;
	goto L71
L77:
	;
	v248 = v237 - int32(4)
	if base.Ui32(v224) < base.Ui32(v248) {
		v237 = v248
		goto L75
	} else {
		goto L78
	}
L78:
	;
	goto L76
L79:
	;
	if v250 < int32(500000000) {
		goto L71
	} else {
		goto L80
	}
L80:
	;
	goto L65
L84:
	;
	goto L70
L85:
	;
	v336 = (v334 - v320) * v314
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))) = v336
	v384 = v220
	v385 = v336
	goto L63
L86:
	;
	v334 = v315 + int32(10)
	goto L85
L87:
	;
	if v97 != int32(5) {
		v334 = v315
		goto L85
	} else {
		goto L88
	}
L88:
	;
	if v320 != int32(5) {
		v334 = v315
		goto L85
	} else {
		goto L89
	}
L89:
	;
	goto L86
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4))) = int32(1000000000)
	v358 = v220 + int32(4)
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
	v384 = v358
	v385 = v359
	goto L63
L93:
	;
	if v85 <= v565 {
		goto L135
	} else {
		goto L136
	}
L94:
	;
	v397 = int32(2)
	v403 = int32(8)
	v409 = int32(-5) - v384
	v413 = v384
	v414 = v384 + v215<<(uint(v397)%32) - v76<<(uint(v397)%32) + v403
	v415 = v384 + v403
	goto L97
L95:
	;
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4))) = v385 - int32(1000000000)
	v468 = v384 - int32(4)
	goto L110
L97:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4)))
	if v424 != 0 {
		v560 = v105
		v562 = v413
		v565 = v106
		v566 = v76
		v571 = v107
		goto L93
	} else {
		goto L99
	}
L98:
	;
	v435 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 1))) = uint8(v435)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(1)
	if v435 < v105 {
		goto L101
	} else {
		goto L102
	}
L99:
	;
	v425 = int32(4)
	v426 = v409 + v425
	v428 = v415 - v425
	v430 = v414 - v425
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	if v413 != v431 {
		v409 = v426
		v413 = v413 - v425
		v414 = v430
		v415 = v428
		goto L97
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	v443 = v105
	goto L103
L102:
	;
	v443 = v435
	goto L103
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v443
	if v106 < int32(0) {
		v655 = v435
		goto L53
	} else {
		goto L104
	}
L104:
	;
	if base.Ui32(v428) < base.Ui32(v430) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v448 = v430
	goto L107
L106:
	;
	v448 = v428
	goto L107
L107:
	;
	v453 = (v448+v426)&int32(-4) + int32(4)
	if v453 == int32(0) {
		v655 = v435
		goto L53
	} else {
		goto L108
	}
L108:
	;
	v456 = int32(0)
	base.MemoryFill(m, v431, v456, v453)
	v672 = v456
	goto L11
L109:
	;
	v496 = v106 - int32(1)
	v497 = base.B2i32(v215 < v86)
	if v215 < v86 {
		goto L117
	} else {
		goto L118
	}
L110:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	if base.Ui32(v468) < base.Ui32(v479) {
		goto L109
	} else {
		goto L112
	}
L111:
	;
	v560 = v105
	v562 = v490 + int32(4)
	v565 = v106
	v566 = v76
	v571 = v107
	goto L93
L112:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4)))
	v485 = base.B2i32(v483 < int32(999999999))
	if v483 < int32(999999999) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v486 = int32(1)
	goto L115
L114:
	;
	v486 = int32(-999999999)
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 4))) = v486 + v483
	v490 = v468 - int32(4)
	if v485 == int32(0) {
		v468 = v490
		goto L110
	} else {
		goto L116
	}
L116:
	;
	goto L111
L117:
	;
	v498 = v106
	goto L119
L118:
	;
	v498 = v496
	goto L119
L119:
	;
	v499 = int32(0)
	if v499 < v498 {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v502 = v498
	goto L122
L121:
	;
	v502 = v499
	goto L122
L122:
	;
	v503 = v76 + v502
	v506 = v479 + v503<<(uint(int32(2))%32)
	if int32(0) < v503 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v515 = v506
	goto L126
L124:
	;
	v536 = v506
	goto L125
L125:
	;
	if v215 < v86 {
		goto L129
	} else {
		goto L130
	}
L126:
	;
	v527 = v515 - int32(4)
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 4))) = v528
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	if base.Ui32(v530) < base.Ui32(v527) {
		v515 = v527
		goto L126
	} else {
		goto L128
	}
L127:
	;
	v536 = v527
	goto L125
L128:
	;
	goto L127
L129:
	;
	v547 = v105
	goto L131
L130:
	;
	v547 = v496 * int32(9)
	goto L131
L131:
	;
	if v215 < v86 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v549 = v107
	goto L134
L133:
	;
	v549 = int32(1)
	goto L134
L134:
	;
	v550 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 4))) = v550
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v552 + v550
	v560 = v547
	v562 = v536
	v565 = v498
	v566 = v76 + v550
	v571 = v549
	goto L93
L135:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v609 = base.I32_rem_s(v607, int32(9))
	if v609 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L136:
	;
	if v560|v566 != 0 {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v577 = v565 + v566
	goto L139
L138:
	;
	v577 = int32(1)
	goto L139
L139:
	;
	if v86 <= v577 {
		goto L135
	} else {
		goto L140
	}
L140:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4)))
	v580 = int32(2)
	v581 = v577 << (uint(v580) % 32)
	v582 = v579 + v581
	v584 = v582 + int32(4)
	v587 = v86<<(uint(v580)%32) + v579
	if base.Ui32(v587) < base.Ui32(v584) {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v589 = v584
	goto L143
L142:
	;
	v589 = v587
	goto L143
L143:
	;
	v597 = (v589+(v579^int32(-1))-v581)&int32(-4) + int32(4)
	if v597 == int32(0) {
		goto L135
	} else {
		goto L144
	}
L144:
	;
	base.MemoryFill(m, v582, int32(0), v597)
	goto L135
L145:
	;
	v622 = int32(0)
	if v622 < v560 {
		goto L148
	} else {
		goto L149
	}
L146:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4)))
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609<<(uint(int32(2))%32)+int32(16037152))), 0, 4)))
	if v612 < v617 {
		goto L145
	} else {
		goto L147
	}
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = v607 + int32(1)
	goto L145
L148:
	;
	v625 = v560
	goto L150
L149:
	;
	v625 = v622
	goto L150
L150:
	;
	v628 = v625
	v639 = v571
	goto L54
L151:
	;
	v677 = F__Z25decimal_operation_resultsiPKcS0_(m, v672, int32(8953159), int32(8763149))
	mBase = m.M
	v678 = m.ExcPending
	if v678 != 0 {
		goto L1
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v42
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v682 = v42
	v683 = v680
	goto L7
L154:
	;
	goto L153
L155:
	;
	v1334 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1331)), 12, 1))))
	v1335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1329)), 12, 1))))
	if v1334 == v1335 {
		goto L304
	} else {
		goto L305
	}
L156:
	;
	v1329 = v683
	v1331 = v682
	goto L155
L157:
	;
	goto L158
L158:
	;
	v690 = v25 + int32(4)
	v692 = int32(0)
	if v692 < v686 {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	if v1320&int32(30) != 0 {
		goto L299
	} else {
		goto L300
	}
L160:
	;
	v708 = base.I32_div_u_s(v686+int32(8), int32(9))
	v715 = v708
	goto L162
L161:
	;
	v709 = int32(0)
	v713 = base.I32_div_u_s(v709-v686, int32(9))
	v715 = v709 - v713
	goto L162
L162:
	;
	v717 = int32(0)
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4)))
	if v717 < v718 {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v721 = int32(8)
	goto L165
L164:
	;
	v721 = v717
	goto L165
L165:
	;
	v724 = base.I32_div_s(v721+v718, int32(9))
	v726 = int32(0)
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 4, 4)))
	if v726 < v727 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v730 = int32(8)
	goto L168
L167:
	;
	v730 = v726
	goto L168
L168:
	;
	v733 = base.I32_div_s(v730+v727, int32(9))
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 8, 4)))
	switch int32(2) {
	case 0:
		goto L170
	default:
		v745 = int32(5)
		goto L169
	case 3:
		goto L172
	case 4:
		goto L171
	}
L169:
	;
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 16, 4)))
	v747 = v715 + v724
	if v734 < v747 {
		goto L179
	} else {
		goto L180
	}
L170:
	;
	v745 = int32(10)
	goto L169
L171:
	;
	v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 12, 1))))
	if v742 != 0 {
		goto L176
	} else {
		goto L177
	}
L172:
	;
	v738 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 12, 1))))
	if v738 != 0 {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v739 = int32(10)
	goto L175
L174:
	;
	v739 = int32(0)
	goto L175
L175:
	;
	v745 = v739
	goto L169
L176:
	;
	v743 = int32(0)
	goto L178
L177:
	;
	v743 = int32(10)
	goto L178
L178:
	;
	v745 = v743
	goto L169
L179:
	;
	v750 = v734 - v724
	v753 = v750 * int32(9)
	v754 = v750
	v755 = int32(1)
	goto L181
L180:
	;
	v753 = v686
	v754 = v715
	v755 = v692
	goto L181
L181:
	;
	if v753+v718 < int32(0) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v759 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 4))) = v759
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 12, 1))) = uint8(v759)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 8))) = int64(1)
	v1320 = v759
	goto L159
L183:
	;
	goto L184
L184:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 16, 4)))
	if v683 != v690 {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	if v754 < v733 {
		goto L189
	} else {
		goto L190
	}
L186:
	;
	v834 = v746
	v835 = v766
	goto L187
L187:
	;
	if v733 < v754 {
		goto L203
	} else {
		goto L204
	}
L188:
	;
	v822 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 12, 1))) = uint8(v822)
	if v724 < v734 {
		goto L198
	} else {
		goto L199
	}
L189:
	;
	v769 = v733
	goto L191
L190:
	;
	v769 = v754
	goto L191
L191:
	;
	v772 = (v724 + v769) << (uint(int32(2)) % 32)
	if v772 <= int32(0) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v812 = v746
	v813 = v746
	goto L188
L193:
	;
	goto L194
L194:
	;
	v775 = int32(2)
	v788 = v724<<(uint(v775)%32) + v769<<(uint(v775)%32) + v746 - int32(4)
	v789 = v766 + v772
	goto L195
L195:
	;
	v799 = int32(4)
	v800 = v789 - v799
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 0, 4))) = v801
	if base.Ui32(v766) < base.Ui32(v800) {
		v788 = v788 - v799
		v789 = v800
		goto L195
	} else {
		goto L197
	}
L196:
	;
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 16, 4)))
	v812 = v806
	v813 = v806
	goto L188
L197:
	;
	goto L196
L198:
	;
	v825 = v724
	goto L200
L199:
	;
	v825 = v734
	goto L200
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 4))) = v825 * int32(9)
	v834 = v812
	v835 = v813
	goto L187
L201:
	;
	v1320 = v1303
	goto L159
L202:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 4, 4))) = v1276
	v1303 = v1287
	goto L201
L203:
	;
	if v734 < v747 {
		goto L206
	} else {
		goto L207
	}
L204:
	;
	goto L205
L205:
	;
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 4, 4)))
	if v861 <= v753 {
		v1276 = v753
		v1287 = v755
		goto L202
	} else {
		goto L210
	}
L206:
	;
	v846 = v734
	goto L208
L207:
	;
	v846 = v747
	goto L208
L208:
	;
	v850 = (v846 - (v724 + v733)) << (uint(int32(2)) % 32)
	if v850 == int32(0) {
		v1276 = v753
		v1287 = v755
		goto L202
	} else {
		goto L209
	}
L209:
	;
	v853 = int32(2)
	base.MemoryFill(m, v834+v724<<(uint(v853)%32)+v733<<(uint(v853)%32), int32(0), v850)
	v1276 = v753
	v1287 = v755
	goto L202
L210:
	;
	v863 = v754 + v724
	v867 = v863<<(uint(int32(2))%32) - int32(4)
	v868 = v834 + v867
	v870 = v754 * int32(9)
	if v870 == v753 {
		goto L214
	} else {
		goto L215
	}
L211:
	;
	if v1033 <= int32(999999999) {
		goto L242
	} else {
		goto L243
	}
L212:
	;
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 0, 4))) = v1023 + int32(1)
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 0, 4)))
	v1032 = v868
	v1033 = v1027
	goto L211
L213:
	;
	if int32(0) < v863 {
		goto L212
	} else {
		goto L240
	}
L214:
	;
	v872 = v867 + v835
	switch v745 {
	case 0:
		goto L221
	default:
		goto L219
	case 5:
		goto L220
	}
L215:
	;
	goto L216
L216:
	;
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 0, 4)))
	v953 = int32(2)
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870<<(uint(v953)%32)+(v753^int32(-1))<<(uint(v953)%32)+int32(16037152))), 0, 4)))
	v963 = base.I32_div_s(v952, v962)
	v964 = int32(10)
	v965 = base.I32_div_s(v963, v964)
	v968 = v963 - v965*v964
	if v745 < v968 {
		goto L234
	} else {
		goto L235
	}
L217:
	;
	v945 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 0, 4))) = v945
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 12, 1))) = uint8(v945)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 8))) = int64(1)
	v1320 = v945
	goto L159
L218:
	;
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 0, 4)))
	v1032 = v868
	v1033 = v944
	goto L211
L219:
	;
	if v863 == int32(0) {
		goto L217
	} else {
		goto L232
	}
L220:
	;
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 4, 4)))
	if int32(599999999) < v898 {
		goto L213
	} else {
		goto L227
	}
L221:
	;
	v873 = v733 - v754
	if v873 <= int32(0) {
		goto L219
	} else {
		goto L222
	}
L222:
	;
	v885 = v872 + v873<<(uint(int32(2))%32)
	goto L223
L223:
	;
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885)), 0, 4)))
	if v894 != 0 {
		goto L213
	} else {
		goto L225
	}
L224:
	;
	goto L219
L225:
	;
	v896 = v885 - int32(4)
	if base.Ui32(v872) < base.Ui32(v896) {
		v885 = v896
		goto L223
	} else {
		goto L226
	}
L226:
	;
	goto L224
L227:
	;
	if v898 < int32(500000000) {
		goto L219
	} else {
		goto L228
	}
L228:
	;
	goto L213
L232:
	;
	goto L218
L233:
	;
	v984 = (v982 - v968) * v962
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 0, 4))) = v984
	v1032 = v868
	v1033 = v984
	goto L211
L234:
	;
	v982 = v963 + int32(10)
	goto L233
L235:
	;
	if v745 != int32(5) {
		v982 = v963
		goto L233
	} else {
		goto L236
	}
L236:
	;
	if v968 != int32(5) {
		v982 = v963
		goto L233
	} else {
		goto L237
	}
L237:
	;
	goto L234
L240:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 4, 4))) = int32(1000000000)
	v1006 = v868 + int32(4)
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1006)), 0, 4)))
	v1032 = v1006
	v1033 = v1007
	goto L211
L241:
	;
	if v733 <= v1213 {
		goto L283
	} else {
		goto L284
	}
L242:
	;
	v1045 = int32(2)
	v1051 = int32(8)
	v1057 = int32(-5) - v1032
	v1061 = v1032
	v1062 = v1032 + v863<<(uint(v1045)%32) - v724<<(uint(v1045)%32) + v1051
	v1063 = v1032 + v1051
	goto L245
L243:
	;
	goto L244
L244:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1032)), 0, 4))) = v1033 - int32(1000000000)
	v1116 = v1032 - int32(4)
	goto L258
L245:
	;
	v1072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1061)), 0, 4)))
	if v1072 != 0 {
		v1208 = v753
		v1210 = v1061
		v1213 = v754
		v1214 = v724
		v1219 = v755
		goto L241
	} else {
		goto L247
	}
L246:
	;
	v1083 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 12, 1))) = uint8(v1083)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 4))) = int32(1)
	if v1083 < v753 {
		goto L249
	} else {
		goto L250
	}
L247:
	;
	v1073 = int32(4)
	v1074 = v1057 + v1073
	v1076 = v1063 - v1073
	v1078 = v1062 - v1073
	v1079 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 16, 4)))
	if v1061 != v1079 {
		v1057 = v1074
		v1061 = v1061 - v1073
		v1062 = v1078
		v1063 = v1076
		goto L245
	} else {
		goto L248
	}
L248:
	;
	goto L246
L249:
	;
	v1091 = v753
	goto L251
L250:
	;
	v1091 = v1083
	goto L251
L251:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 4, 4))) = v1091
	if v754 < int32(0) {
		v1303 = v1083
		goto L201
	} else {
		goto L252
	}
L252:
	;
	if base.Ui32(v1076) < base.Ui32(v1078) {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v1096 = v1078
	goto L255
L254:
	;
	v1096 = v1076
	goto L255
L255:
	;
	v1101 = (v1096+v1074)&int32(-4) + int32(4)
	if v1101 == int32(0) {
		v1303 = v1083
		goto L201
	} else {
		goto L256
	}
L256:
	;
	v1104 = int32(0)
	base.MemoryFill(m, v1079, v1104, v1101)
	v1320 = v1104
	goto L159
L257:
	;
	v1144 = v754 - int32(1)
	v1145 = base.B2i32(v863 < v734)
	if v863 < v734 {
		goto L265
	} else {
		goto L266
	}
L258:
	;
	v1127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 16, 4)))
	if base.Ui32(v1116) < base.Ui32(v1127) {
		goto L257
	} else {
		goto L260
	}
L259:
	;
	v1208 = v753
	v1210 = v1138 + int32(4)
	v1213 = v754
	v1214 = v724
	v1219 = v755
	goto L241
L260:
	;
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 0, 4)))
	v1133 = base.B2i32(v1131 < int32(999999999))
	if v1131 < int32(999999999) {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	v1134 = int32(1)
	goto L263
L262:
	;
	v1134 = int32(-999999999)
	goto L263
L263:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1116)), 0, 4))) = v1134 + v1131
	v1138 = v1116 - int32(4)
	if v1133 == int32(0) {
		v1116 = v1138
		goto L258
	} else {
		goto L264
	}
L264:
	;
	goto L259
L265:
	;
	v1146 = v754
	goto L267
L266:
	;
	v1146 = v1144
	goto L267
L267:
	;
	v1147 = int32(0)
	if v1147 < v1146 {
		goto L268
	} else {
		goto L269
	}
L268:
	;
	v1150 = v1146
	goto L270
L269:
	;
	v1150 = v1147
	goto L270
L270:
	;
	v1151 = v724 + v1150
	v1154 = v1127 + v1151<<(uint(int32(2))%32)
	if int32(0) < v1151 {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1163 = v1154
	goto L274
L272:
	;
	v1184 = v1154
	goto L273
L273:
	;
	if v863 < v734 {
		goto L277
	} else {
		goto L278
	}
L274:
	;
	v1175 = v1163 - int32(4)
	v1176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1175)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1163)), 0, 4))) = v1176
	v1178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 16, 4)))
	if base.Ui32(v1178) < base.Ui32(v1175) {
		v1163 = v1175
		goto L274
	} else {
		goto L276
	}
L275:
	;
	v1184 = v1175
	goto L273
L276:
	;
	goto L275
L277:
	;
	v1195 = v753
	goto L279
L278:
	;
	v1195 = v1144 * int32(9)
	goto L279
L279:
	;
	if v863 < v734 {
		goto L280
	} else {
		goto L281
	}
L280:
	;
	v1197 = v755
	goto L282
L281:
	;
	v1197 = int32(1)
	goto L282
L282:
	;
	v1198 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1184)), 0, 4))) = v1198
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 4))) = v1200 + v1198
	v1208 = v1195
	v1210 = v1184
	v1213 = v1146
	v1214 = v724 + v1198
	v1219 = v1197
	goto L241
L283:
	;
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 4)))
	v1257 = base.I32_rem_s(v1255, int32(9))
	if v1257 == int32(0) {
		goto L293
	} else {
		goto L294
	}
L284:
	;
	if v1208|v1214 != 0 {
		goto L285
	} else {
		goto L286
	}
L285:
	;
	v1225 = v1213 + v1214
	goto L287
L286:
	;
	v1225 = int32(1)
	goto L287
L287:
	;
	if v734 <= v1225 {
		goto L283
	} else {
		goto L288
	}
L288:
	;
	v1227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 16, 4)))
	v1228 = int32(2)
	v1229 = v1225 << (uint(v1228) % 32)
	v1230 = v1227 + v1229
	v1232 = v1230 + int32(4)
	v1235 = v734<<(uint(v1228)%32) + v1227
	if base.Ui32(v1235) < base.Ui32(v1232) {
		goto L289
	} else {
		goto L290
	}
L289:
	;
	v1237 = v1232
	goto L291
L290:
	;
	v1237 = v1235
	goto L291
L291:
	;
	v1245 = (v1237+(v1227^int32(-1))-v1229)&int32(-4) + int32(4)
	if v1245 == int32(0) {
		goto L283
	} else {
		goto L292
	}
L292:
	;
	base.MemoryFill(m, v1230, int32(0), v1245)
	goto L283
L293:
	;
	v1270 = int32(0)
	if v1270 < v1208 {
		goto L296
	} else {
		goto L297
	}
L294:
	;
	v1260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1210)), 0, 4)))
	v1265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1257<<(uint(int32(2))%32)+int32(16037152))), 0, 4)))
	if v1260 < v1265 {
		goto L293
	} else {
		goto L295
	}
L295:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 4))) = v1255 + int32(1)
	goto L293
L296:
	;
	v1273 = v1208
	goto L298
L297:
	;
	v1273 = v1270
	goto L298
L298:
	;
	v1276 = v1273
	v1287 = v1219
	goto L202
L299:
	;
	v1325 = F__Z25decimal_operation_resultsiPKcS0_(m, v1320, int32(8953159), int32(8763149))
	mBase = m.M
	v1326 = m.ExcPending
	if v1326 != 0 {
		goto L1
	} else {
		goto L302
	}
L300:
	;
	goto L301
L301:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v690
	v1328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v1329 = v690
	v1331 = v1328
	goto L155
L302:
	;
	goto L301
L303:
	;
	v1350 = base.B2i32(v1345 == int32(0))
	goto L4
L304:
	;
	v1338 = F_do_sub(m, v1331, v1329, int32(0))
	mBase = m.M
	v1345 = v1338
	goto L303
L305:
	;
	goto L306
L306:
	;
	if base.I32_extend8_s(v1335) < base.I32_extend8_s(v1334) {
		goto L307
	} else {
		goto L308
	}
L307:
	;
	v1344 = int32(-1)
	goto L309
L308:
	;
	v1344 = int32(1)
	goto L309
L309:
	;
	v1345 = v1344
	goto L303
}
func F__ZN14Arg_comparator18compare_e_datetimeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int64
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
	var v32 int32
	_ = v32
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32, int32) int64)(m, v11, v9)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 336, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32, int32) int64)(m, v19, v9)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 74, 1))))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 74, 1))))
			if v29 != 0 {
				v32 = v26
			} else {
				if v26 != 0 {
					v32 = int32(0)
				} else {
					v32 = base.B2i32(v14 == v22)
				}
			}
			return v32
		}
	}
}
func F__ZN14Arg_comparator18compare_real_fixedEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 float64
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v24 float64
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 float64
	_ = v37
	var v38 float64
	_ = v38
	var v40 float64
	_ = v40
	var v41 float64
	_ = v41
	var v42 float64
	_ = v42
	var v48 float64
	_ = v48
	var v49 float64
	_ = v49
	var v51 int32
	_ = v51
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
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 128, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) float64)(m, v9)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8))) = v12
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 74, 1))))
		if v19 != 0 {
			v53 = int32(-1)
			v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
			if v54 != int32(1) {
				v60 = v53
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v58 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 74, 1))) = uint8(v58)
				v60 = v53
			}
			m.G0 = v6 + int32(16)
			return v60
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 128, 4)))
			v24 = m.T0[v23].(func(*base.Module, int32) float64)(m, v21)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v24
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 74, 1))))
				if v29 != 0 {
					v53 = int32(-1)
					v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
					if v54 != int32(1) {
						v60 = v53
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v58 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 74, 1))) = uint8(v58)
						v60 = v53
					}
				} else {
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 1))))
					if v30 == int32(1) {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v34 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 74, 1))) = uint8(v34)
					} else {
					}
					v36 = int32(0)
					v37 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8)))
					v38 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8)))
					if base.F64_eq(v37, v38) != 0 {
						v60 = v36
					} else {
						v40 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
						v41 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8)))
						v42 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8)))
						if base.F64_gt(v40, base.F64_abs(base.F64_sub(v41, v42))) != 0 {
							v60 = v36
						} else {
							v48 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 8)))
							v49 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8)))
							if base.F64_lt(v48, v49) != 0 {
								v51 = int32(-1)
							} else {
								v51 = int32(1)
							}
							v60 = v51
						}
					}
				}
				m.G0 = v6 + int32(16)
				return v60
			}
		}
	}
}
func F__ZN14Arg_comparator20compare_e_real_fixedEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 float64
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 float64
	_ = v17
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
	var v24 int32
	_ = v24
	var v30 float64
	_ = v30
	var v34 int32
	_ = v34
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 128, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) float64)(m, v6)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) float64)(m, v14)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 74, 1))))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 74, 1))))
			if v24 != 0 {
				v34 = v21
				return v34
			} else {
				if v21 != 0 {
					return int32(0)
				} else {
					if base.F64_eq(v9, v17) != 0 {
						return int32(1)
					} else {
						v30 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
						v34 = base.F64_gt(v30, base.F64_abs(base.F64_sub(v9, v17)))
						return v34
					}
				}
			}
		}
	}
}
