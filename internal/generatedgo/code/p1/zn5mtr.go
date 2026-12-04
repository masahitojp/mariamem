package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN5mtr_t12set_modifiedERK11buf_block_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int64
	_ = v7
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v49 int32
	_ = v49
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v7) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v10))
	return
L2:
	;
	goto L3
L3:
	;
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v15 = v13 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v15)
	if v13&int32(3) == int32(1) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v21 == int32(0) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v29 = v26
	v30 = v21 << (uint(int32(3)) % 32)
	goto L7
L7:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v33 != l1 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L4
L9:
	;
	v65 = int32(8)
	v68 = v30 - v65
	if v68 != 0 {
		v29 = v29 + v65
		v30 = v68
		goto L7
	} else {
		goto L17
	}
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(4))), 0, 4)))
	if v37&int32(6) == int32(0) {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	if v37&int32(16) != 0 {
		goto L4
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(4))), 0, 4))) = v37 | int32(16)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v49&int32(8) != 0 {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	v53 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v53) < base.Ui64(int64(2)) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v61 = int32(8)
	goto L16
L15:
	;
	v61 = int32(0)
	goto L16
L16:
	;
	v62 = v54&int32(247) | v61
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v62)
	return
L17:
	;
	goto L8
}
func F__ZN5mtr_t13finish_writerILb0EEENSt3__24pairIyyEEPS_m(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v29 int64
	_ = v29
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v38 int32
	_ = v38
	var v57 int32
	_ = v57
	var v58 int64
	_ = v58
	var v59 int32
	_ = v59
	var v60 int64
	_ = v60
	var v63 int64
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v174 int32
	_ = v174
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v216 int32
	_ = v216
	var v233 int64
	_ = v233
	var v241 int32
	_ = v241
	var v257 int32
	_ = v257
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v308 int64
	_ = v308
	var v312 int64
	_ = v312
	var v316 int64
	_ = v316
	var v318 int32
	_ = v318
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v347 int32
	_ = v347
	var v348 int64
	_ = v348
	var v351 int64
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v453 int32
	_ = v453
	var v457 int32
	_ = v457
	var v466 int32
	_ = v466
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v530 int32
	_ = v530
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v558 int32
	_ = v558
	var v590 int64
	_ = v590
	var v592 int64
	_ = v592
	var v601 int64
	_ = v601
	var v602 int64
	_ = v602
	var v615 int32
	_ = v615
	var v616 int64
	_ = v616
	var v617 int64
	_ = v617
	var v618 int64
	_ = v618
	var v621 int64
	_ = v621
	var v623 int64
	_ = v623
	var v627 int32
	_ = v627
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v659 int32
	_ = v659
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v669 int32
	_ = v669
	var v685 int64
	_ = v685
	var v690 int64
	_ = v690
	var v693 int64
	_ = v693
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v701 int32
	_ = v701
	var v702 int64
	_ = v702
	var v705 int32
	_ = v705
	var v706 int64
	_ = v706
	var v708 int64
	_ = v708
	var v710 int64
	_ = v710
	var v713 int64
	_ = v713
	var v715 int64
	_ = v715
	var v717 int64
	_ = v717
	var v719 int64
	_ = v719
	var v742 int32
	_ = v742
	var v749 int64
	_ = v749
	var v750 int32
	_ = v750
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v760 int32
	_ = v760
	var v763 int32
	_ = v763
	var v766 int64
	_ = v766
	var v767 int32
	_ = v767
	var v769 int64
	_ = v769
	var v776 int64
	_ = v776
	var v779 int64
	_ = v779
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v787 int64
	_ = v787
	var v793 int32
	_ = v793
	var v796 int64
	_ = v796
	var v799 int64
	_ = v799
	var v800 int64
	_ = v800
	var v804 int32
	_ = v804
	var v806 int64
	_ = v806
	var v807 int64
	_ = v807
	var v809 int64
	_ = v809
	var v814 int64
	_ = v814
	var v821 int64
	_ = v821
	var v822 int64
	_ = v822
	var v827 int64
	_ = v827
	var v834 int64
	_ = v834
	var v835 int64
	_ = v835
	var v840 int64
	_ = v840
	var v847 int64
	_ = v847
	var v848 int64
	_ = v848
	var v850 int32
	_ = v850
	var v854 int32
	_ = v854
	var v855 int64
	_ = v855
	var v858 int32
	_ = v858
	var v863 int32
	_ = v863
	var v865 int32
	_ = v865
	var v867 int32
	_ = v867
	var v871 int32
	_ = v871
	var v874 int32
	_ = v874
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v895 int32
	_ = v895
	var v897 int32
	_ = v897
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v908 int32
	_ = v908
	var v913 int32
	_ = v913
	var v919 int32
	_ = v919
	var v925 int32
	_ = v925
	var v927 int32
	_ = v927
	var v932 int32
	_ = v932
	var v937 int32
	_ = v937
	var v943 int32
	_ = v943
	var v949 int32
	_ = v949
	var v951 int32
	_ = v951
	var v956 int32
	_ = v956
	var v961 int32
	_ = v961
	var v967 int32
	_ = v967
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v984 int32
	_ = v984
	var v985 int64
	_ = v985
	var v986 int32
	_ = v986
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v996 int32
	_ = v996
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1005 int32
	_ = v1005
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1010 int32
	_ = v1010
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1018 int32
	_ = v1018
	var v1020 int32
	_ = v1020
	var v1024 int32
	_ = v1024
	var v1026 int32
	_ = v1026
	var v1031 int32
	_ = v1031
	var v1036 int32
	_ = v1036
	var v1042 int32
	_ = v1042
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1053 int32
	_ = v1053
	var v1059 int32
	_ = v1059
	var v1060 int64
	_ = v1060
	var v1066 int32
	_ = v1066
	var v1069 int32
	_ = v1069
	var v1072 int64
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1075 int64
	_ = v1075
	var v1082 int64
	_ = v1082
	var v1085 int64
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1087 int32
	_ = v1087
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1093 int64
	_ = v1093
	var v1099 int32
	_ = v1099
	var v1102 int64
	_ = v1102
	var v1105 int64
	_ = v1105
	var v1106 int64
	_ = v1106
	var v1110 int32
	_ = v1110
	var v1112 int64
	_ = v1112
	var v1113 int64
	_ = v1113
	var v1115 int64
	_ = v1115
	var v1120 int64
	_ = v1120
	var v1127 int64
	_ = v1127
	var v1128 int64
	_ = v1128
	var v1133 int64
	_ = v1133
	var v1140 int64
	_ = v1140
	var v1141 int64
	_ = v1141
	var v1146 int64
	_ = v1146
	var v1153 int64
	_ = v1153
	var v1154 int64
	_ = v1154
	var v1156 int32
	_ = v1156
	var v1161 int64
	_ = v1161
	var v1166 int32
	_ = v1166
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1177 int32
	_ = v1177
	var v1184 int32
	_ = v1184
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1190 int32
	_ = v1190
	var v1194 int32
	_ = v1194
	var v1198 int32
	_ = v1198
	var v1205 int64
	_ = v1205
	var v1207 int64
	_ = v1207
	var v1208 int64
	_ = v1208
	var v1210 int64
	_ = v1210
	var v1214 int32
	_ = v1214
	var v1216 int32
	_ = v1216
	var v1219 int64
	_ = v1219
	var v1225 int32
	_ = v1225
	var v1227 int32
	_ = v1227
	var v1232 int64
	_ = v1232
	var v1235 int32
	_ = v1235
	var v1236 int64
	_ = v1236
	var v1238 int64
	_ = v1238
	var v1244 int64
	_ = v1244
	var v1250 int64
	_ = v1250
	var v1259 int64
	_ = v1259
	var v1265 int32
	_ = v1265
	var v1268 int32
	_ = v1268
	var v1274 int32
	_ = v1274
	var v1284 int32
	_ = v1284
	var v1290 int64
	_ = v1290
	var v1293 int32
	_ = v1293
	var v1304 int64
	_ = v1304
	v19 = m.G0
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 696, 8)))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746200, 0, 4)))
	v25 = base.I64_extend_i32_u(l2)
	v27 = v25 | int64(17179869184)
	v29 = base.AtomicRmwAdd64(m, int32(0), int32(27746176), v27)
	v31 = v29 & int64(17179869183)
	v33 = base.I64_extend_i32_u(v23 - l2)
	if base.Ui64(v33) <= base.Ui64(v31) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v38 = base.B2i32(v21&int32(16) != int32(0))
	goto L4
L2:
	;
	v601 = v29
	v602 = v31
	goto L3
L3:
	;
	v615 = int32(0)
	v616 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8)))))
	v617 = v616 + v602
	v618 = v617 + v25
	v621 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746344), int32(0), 8)))))
	v623 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746416, 0, 8)))
	if base.Ui64(v621+v623) <= base.Ui64(v618) {
		goto L161
	} else {
		goto L162
	}
L4:
	;
	v57 = int32(0)
	v58 = int64(8589934592)
	v59 = int32(27746176)
	v60 = base.AtomicRmwOr64(m, v57, v59, v58)
	v63 = base.AtomicRmwSub64(m, v57, v59, v25)
	v69 = m.G0
	v71 = v69 - int32(16)
	m.G0 = v71
	if v21&int32(16) != int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v601 = v590
	v602 = v592
	goto L3
L6:
	;
	m.G0 = v71 + int32(16)
	v590 = base.AtomicRmwAdd64(m, int32(0), int32(27746176), v27)
	v592 = v590 & int64(17179869183)
	if base.Ui64(v33) <= base.Ui64(v592) {
		goto L4
	} else {
		goto L160
	}
L7:
	;
	goto L132
L8:
	;
	v347 = int32(0)
	v348 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746176), int32(0), 8)))))
	v351 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8)))))
	v352 = int32(27746448)
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746448, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746448, 0, 4))) = v354 + int32(1)
	goto L85
L9:
	;
	goto L10
L10:
	;
	v73 = int32(27746216)
	goto L14
L11:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v60&v58)>>(uint(int64(33))%64))) == int32(0) {
		goto L26
	} else {
		goto L27
	}
L13:
	;
	goto L11
L14:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	v85 = int32(1)
	v89 = v84 & int32(2147483647)
	if v89 != v85 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v96 != 0 {
		goto L23
	} else {
		goto L24
	}
L16:
	;
	v92 = v84 - v85
	goto L18
L17:
	;
	v92 = int32(0)
	goto L18
L18:
	;
	if v89 != int32(2147483647) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v96 = v92
	goto L21
L20:
	;
	v96 = int32(0)
	goto L21
L21:
	;
	v98 = base.AtomicRmwCmpxchg32(m, v73, int32(0), v84, v96)
	if v98 != v84 {
		goto L14
	} else {
		goto L22
	}
L22:
	;
	goto L15
L23:
	;
	goto L13
L24:
	;
	v100 = int32(0)
	if base.B2i32(v83 == v100)&base.B2i32(v100 <= v84) != 0 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	F___wasilibc_futex_wake_wasix(m, v73, v89)
	mBase = m.M
	goto L23
L26:
	;
	goto L29
L27:
	;
	goto L28
L28:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744952, 0, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744948, 0, 4)))
	goto L57
L29:
	;
	v111 = int32(27746216)
	v114 = F___pthread_rwlock_trywrlock(m, v111)
	mBase = m.M
	if v114 != int32(10) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L8
L33:
	;
	goto L32
L34:
	;
	v119 = int32(-100)
	goto L35
L35:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v121 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v134 = F___pthread_rwlock_trywrlock(m, v111)
	mBase = m.M
	if v134 != int32(10) {
		goto L33
	} else {
		goto L43
	}
L37:
	;
	goto L36
L38:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v124 != 0 {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v125 = base.AtomicFence(m)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v126 == int32(0) {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v129 != 0 {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	v130 = base.AtomicFence(m)
	v132 = v119 + int32(2)
	if v132 != 0 {
		v119 = v132
		goto L35
	} else {
		goto L42
	}
L42:
	;
	goto L37
L43:
	;
	goto L44
L44:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v140 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L33
L46:
	;
	v174 = F___pthread_rwlock_trywrlock(m, v111)
	mBase = m.M
	if v174 == int32(10) {
		goto L44
	} else {
		goto L56
	}
L47:
	;
	goto L48
L48:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v150 = base.AtomicRmwCmpxchg32(m, v111, int32(4), v146, v146+int32(1))
	if v146 != v150 {
		goto L48
	} else {
		goto L50
	}
L49:
	;
	v153 = v140 | int32(-2147483648)
	v155 = base.AtomicRmwCmpxchg32(m, v111, int32(0), v140, v153)
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 8, 4)))
	v157 = F___timedwait(m, v111, v153)
	mBase = m.M
	goto L51
L50:
	;
	goto L49
L51:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v165 = base.AtomicRmwCmpxchg32(m, v111, int32(4), v161, v161-int32(1))
	if v161 != v165 {
		goto L51
	} else {
		goto L53
	}
L52:
	;
	if v157 == int32(0) {
		goto L46
	} else {
		goto L54
	}
L53:
	;
	goto L52
L54:
	;
	if v157 != int32(27) {
		goto L33
	} else {
		goto L55
	}
L55:
	;
	goto L46
L56:
	;
	goto L45
L57:
	;
	goto L60
L60:
	;
	if base.B2i32(v190 == int32(-1)) == int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v216 = v190
	goto L65
L63:
	;
	goto L64
L64:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 8, 8))) = int64(100000)
	v304 = m.G0
	v306 = v304 - int32(16)
	m.G0 = v306
	v308 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(8))), 0, 8)))
	if v308 <= int64(0) {
		goto L76
	} else {
		goto L77
	}
L65:
	;
	__spinGuard++
	if __spinGuard&16383 == 0 {
		base.SpinRelax()
	}
	v233 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746176), int32(0), 8)))))
	if v233&int64(8589934592) == int64(0) {
		goto L7
	} else {
		goto L67
	}
L66:
	;
	goto L64
L67:
	;
	if v184*int32(50) != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v241 = v184 * int32(-50)
	goto L71
L69:
	;
	goto L70
L70:
	;
	if v216 != 0 {
		v216 = v216 - int32(1)
		goto L65
	} else {
		goto L74
	}
L71:
	;
	v257 = v241 + int32(1)
	if v257 != 0 {
		v241 = v257
		goto L71
	} else {
		goto L73
	}
L72:
	;
	goto L70
L73:
	;
	goto L72
L74:
	;
	goto L66
L75:
	;
	goto L60
L76:
	;
	m.G0 = v306 + int32(16)
	goto L75
L77:
	;
	v312 = base.I64_div_u_s(v308, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 8))) = v312
	v316 = v312*int64(3294967296) + v308
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 8, 4))) = uint32(v316)
	v318 = m.G1
	goto L78
L78:
	;
	v324 = F_clock_nanosleep(m, v306)
	mBase = m.M
	if v324 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	goto L76
L80:
	;
	v325 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 0, 4))) = v324
	v329 = int32(-1)
	goto L82
L81:
	;
	v329 = int32(0)
	goto L82
L82:
	;
	if v329 != int32(-1) {
		goto L76
	} else {
		goto L83
	}
L83:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4)))
	if v332 == int32(27) {
		goto L78
	} else {
		goto L84
	}
L84:
	;
	goto L79
L85:
	;
	v358 = int32(27746216)
	goto L89
L86:
	;
	v397 = int32(0)
	F__Z15log_write_up_toybPK19completion_callback(m, v351+v348&int64(8589934591), v397, v397)
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L101
	} else {
		goto L102
	}
L88:
	;
	goto L86
L89:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	v370 = int32(1)
	v374 = v369 & int32(2147483647)
	if v374 != v370 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	if v381 != 0 {
		goto L98
	} else {
		goto L99
	}
L91:
	;
	v377 = v369 - v370
	goto L93
L92:
	;
	v377 = int32(0)
	goto L93
L93:
	;
	if v374 != int32(2147483647) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v381 = v377
	goto L96
L95:
	;
	v381 = int32(0)
	goto L96
L96:
	;
	v383 = base.AtomicRmwCmpxchg32(m, v358, int32(0), v369, v381)
	if v383 != v369 {
		goto L89
	} else {
		goto L97
	}
L97:
	;
	goto L90
L98:
	;
	goto L88
L99:
	;
	v385 = int32(0)
	if base.B2i32(v368 == v385)&base.B2i32(v385 <= v369) != 0 {
		goto L98
	} else {
		goto L100
	}
L100:
	;
	F___wasilibc_futex_wake_wasix(m, v358, v374)
	mBase = m.M
	goto L98
L101:
	;
	return
L102:
	;
	if v38 == int32(0) {
		goto L7
	} else {
		goto L103
	}
L103:
	;
	goto L104
L104:
	;
	v403 = int32(27746216)
	v406 = F___pthread_rwlock_trywrlock(m, v403)
	mBase = m.M
	if v406 != int32(10) {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	goto L6
L108:
	;
	goto L107
L109:
	;
	v411 = int32(-100)
	goto L110
L110:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v413 == int32(0) {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	v426 = F___pthread_rwlock_trywrlock(m, v403)
	mBase = m.M
	if v426 != int32(10) {
		goto L108
	} else {
		goto L118
	}
L112:
	;
	goto L111
L113:
	;
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v416 != 0 {
		goto L112
	} else {
		goto L114
	}
L114:
	;
	v417 = base.AtomicFence(m)
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v418 == int32(0) {
		goto L112
	} else {
		goto L115
	}
L115:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v421 != 0 {
		goto L112
	} else {
		goto L116
	}
L116:
	;
	v422 = base.AtomicFence(m)
	v424 = v411 + int32(2)
	if v424 != 0 {
		v411 = v424
		goto L110
	} else {
		goto L117
	}
L117:
	;
	goto L112
L118:
	;
	goto L119
L119:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v432 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	goto L108
L121:
	;
	v466 = F___pthread_rwlock_trywrlock(m, v403)
	mBase = m.M
	if v466 == int32(10) {
		goto L119
	} else {
		goto L131
	}
L122:
	;
	goto L123
L123:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v442 = base.AtomicRmwCmpxchg32(m, v403, int32(4), v438, v438+int32(1))
	if v438 != v442 {
		goto L123
	} else {
		goto L125
	}
L124:
	;
	v445 = v432 | int32(-2147483648)
	v447 = base.AtomicRmwCmpxchg32(m, v403, int32(0), v432, v445)
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 8, 4)))
	v449 = F___timedwait(m, v403, v445)
	mBase = m.M
	goto L126
L125:
	;
	goto L124
L126:
	;
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v457 = base.AtomicRmwCmpxchg32(m, v403, int32(4), v453, v453-int32(1))
	if v453 != v457 {
		goto L126
	} else {
		goto L128
	}
L127:
	;
	if v449 == int32(0) {
		goto L121
	} else {
		goto L129
	}
L128:
	;
	goto L127
L129:
	;
	if v449 != int32(27) {
		goto L108
	} else {
		goto L130
	}
L130:
	;
	goto L121
L131:
	;
	goto L120
L132:
	;
	v493 = int32(27746216)
	v496 = F___pthread_rwlock_tryrdlock(m, v493)
	mBase = m.M
	if v496 != int32(10) {
		goto L136
	} else {
		goto L137
	}
L133:
	;
	goto L6
L135:
	;
	goto L133
L136:
	;
	goto L135
L137:
	;
	v501 = int32(-100)
	goto L138
L138:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v503 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	v516 = F___pthread_rwlock_tryrdlock(m, v493)
	mBase = m.M
	if v516 != int32(10) {
		goto L136
	} else {
		goto L146
	}
L140:
	;
	goto L139
L141:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v506 != 0 {
		goto L140
	} else {
		goto L142
	}
L142:
	;
	v507 = base.AtomicFence(m)
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v508 == int32(0) {
		goto L140
	} else {
		goto L143
	}
L143:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v511 != 0 {
		goto L140
	} else {
		goto L144
	}
L144:
	;
	v512 = base.AtomicFence(m)
	v514 = v501 + int32(2)
	if v514 != 0 {
		v501 = v514
		goto L138
	} else {
		goto L145
	}
L145:
	;
	goto L140
L146:
	;
	goto L147
L147:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	v523 = int32(2147483647)
	if v522&v523 != v523 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	goto L136
L149:
	;
	v558 = F___pthread_rwlock_tryrdlock(m, v493)
	mBase = m.M
	if v558 == int32(10) {
		goto L147
	} else {
		goto L159
	}
L150:
	;
	goto L151
L151:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v534 = base.AtomicRmwCmpxchg32(m, v493, int32(4), v530, v530+int32(1))
	if v530 != v534 {
		goto L151
	} else {
		goto L153
	}
L152:
	;
	v536 = int32(-1)
	v538 = base.AtomicRmwCmpxchg32(m, v493, int32(0), v522, v536)
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 8, 4)))
	v541 = F___timedwait(m, v493, v536)
	mBase = m.M
	goto L154
L153:
	;
	goto L152
L154:
	;
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v549 = base.AtomicRmwCmpxchg32(m, v493, int32(4), v545, v545-int32(1))
	if v545 != v549 {
		goto L154
	} else {
		goto L156
	}
L155:
	;
	if v541 == int32(0) {
		goto L149
	} else {
		goto L157
	}
L156:
	;
	goto L155
L157:
	;
	if v541 != int32(27) {
		goto L136
	} else {
		goto L158
	}
L158:
	;
	goto L149
L159:
	;
	goto L148
L160:
	;
	goto L5
L161:
	;
	v627 = int32(1)
	base.AtomicStore32_8(m, int32(27746204), int32(0), v627)
	goto L163
L162:
	;
	goto L163
L163:
	;
	if v20 == int64(0) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v632 = int32(5)
	goto L166
L165:
	;
	v632 = int32(13)
	goto L166
L166:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
	v636 = v634 + base.I32_wrap_i64(v601)
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4)))
	v639 = l1 + int32(164)
	if v637 != v639 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v644 = v636
	v645 = v637
	goto L170
L168:
	;
	v669 = v636
	goto L169
L169:
	;
	v685 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746392, 0, 8)))
	v690 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746208, 0, 8)))
	v693 = base.I64_div_u_s(v618-(v685+base.I64_extend_i32_u(v632)), v690-int64(12288))
	v697 = int32(1)
	v698 = (base.I32_wrap_i64(v693) ^ int32(-1)) & v697
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 1))) = uint8(v698)
	v701 = v669 + v697
	v702 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 696, 8)))
	if v702 == int64(0) {
		goto L177
	} else {
		goto L178
	}
L170:
	;
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 516, 4)))
	if v659 != 0 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	v669 = v663
	goto L169
L172:
	;
	base.MemoryCopy(m, v644, v645+int32(8), v659)
	goto L174
L173:
	;
	goto L174
L174:
	;
	v663 = v644 + v659
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v645)), 0, 4)))
	if v664 != v639 {
		v644 = v663
		v645 = v664
		goto L170
	} else {
		goto L175
	}
L175:
	;
	goto L171
L176:
	;
	v1177 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1171)), 0, 4))) = int32(base.Ui32((v1170^base.I32_rotr(v1170, int32(16)))&int32(-16711936))>>(uint(v1177)%32)) ^ base.I32_rotr(v1170, v1177)
	v1184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746376, 0, 4)))
	if v1184 != 0 {
		goto L224
	} else {
		goto L225
	}
L177:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1170 = v705
	v1171 = v701
	goto L176
L178:
	;
	goto L179
L179:
	;
	v706 = int64(56)
	v708 = int64(65280)
	v710 = int64(40)
	v713 = int64(16711680)
	v715 = int64(24)
	v717 = int64(4278190080)
	v719 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 1, 8))) = v702<<(uint(v706)%64) | v702&v708<<(uint(v710)%64) | (v702&v713<<(uint(v715)%64) | v702&v717<<(uint(v719)%64)) | (int64(base.Ui64(v702)>>(uint(v719)%64))&v717 | int64(base.Ui64(v702)>>(uint(v715)%64))&v713 | (int64(base.Ui64(v702)>>(uint(v710)%64))&v708 | int64(base.Ui64(v702)>>(uint(v706)%64))))
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v749 = base.I64_extend_i32_u(v742 ^ int32(-1))
	v750 = v669 + int32(9)
	v754 = (v669 + int32(16)) & int32(-16)
	if base.Ui32(v750) < base.Ui32(v754) {
		goto L182
	} else {
		goto L183
	}
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v1166
	v1170 = v1166
	v1171 = v669 + int32(9)
	goto L176
L181:
	;
	v858 = v750 - v854
	if int32(16) <= v858 {
		goto L199
	} else {
		goto L200
	}
L182:
	;
	v854 = v701
	v855 = v749
	goto L181
L183:
	;
	goto L184
L184:
	;
	if v701 == v754 {
		goto L185
	} else {
		goto L186
	}
L185:
	;
	v854 = v701
	v855 = v749
	goto L181
L186:
	;
	goto L187
L187:
	;
	v757 = int32(0)
	v760 = (v757 - v701) & int32(3)
	if v760 == v757 {
		goto L189
	} else {
		goto L190
	}
L188:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v701-v754) {
		v854 = v754
		v855 = v787
		goto L181
	} else {
		goto L195
	}
L189:
	;
	v784 = v701
	v787 = v749
	goto L188
L190:
	;
	goto L191
L191:
	;
	v763 = v701
	v766 = v749
	v767 = v760
	goto L192
L192:
	;
	v769 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 0, 1))))
	v776 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v769^v766&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
	v779 = v776 ^ int64(base.Ui64(v766)>>(uint(int64(8))%64))
	v780 = int32(1)
	v781 = v763 + v780
	v783 = v767 - v780
	if v783 != 0 {
		v763 = v781
		v766 = v779
		v767 = v783
		goto L192
	} else {
		goto L194
	}
L193:
	;
	v784 = v781
	v787 = v779
	goto L188
L194:
	;
	goto L193
L195:
	;
	v793 = v784
	v796 = v787
	goto L196
L196:
	;
	v799 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 0, 1))))
	v800 = int64(255)
	v804 = int32(2)
	v806 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v799^v796&v800)<<(uint(v804)%32))), 16323072, 4))))
	v807 = int64(8)
	v809 = v806 ^ int64(base.Ui64(v796)>>(uint(v807)%64))
	v814 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793+int32(1))), 0, 1))))
	v821 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v814^v809&v800)<<(uint(v804)%32))), 16323072, 4))))
	v822 = int64(base.Ui64(v809)>>(uint(v807)%64)) ^ v821
	v827 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793+v804)), 0, 1))))
	v834 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v827^v822&v800)<<(uint(v804)%32))), 16323072, 4))))
	v835 = int64(base.Ui64(v822)>>(uint(v807)%64)) ^ v834
	v840 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793+int32(3))), 0, 1))))
	v847 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v840^v835&v800)<<(uint(v804)%32))), 16323072, 4))))
	v848 = int64(base.Ui64(v835)>>(uint(v807)%64)) ^ v847
	v850 = v793 + int32(4)
	if v850 != v754 {
		v793 = v850
		v796 = v848
		goto L196
	} else {
		goto L198
	}
L197:
	;
	v854 = v754
	v855 = v848
	goto L181
L198:
	;
	goto L197
L199:
	;
	v863 = base.I32_wrap_i64(v855)
	v865 = v854
	v867 = v750 - v854
	goto L202
L200:
	;
	v984 = v854
	v985 = v855
	v986 = v858
	goto L201
L201:
	;
	if int32(8) <= v986 {
		goto L205
	} else {
		goto L206
	}
L202:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865+int32(12))), 0, 4)))
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865+int32(8))), 0, 4)))
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865+int32(4))), 0, 4)))
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v865)), 0, 4)))
	v879 = v878 ^ v863
	v880 = int32(6)
	v882 = int32(1020)
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v879)>>(uint(v880)%32))&v882)), 16325120, 4)))
	v885 = int32(255)
	v887 = int32(2)
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v879&v885<<(uint(v887)%32))), 16324096, 4)))
	v891 = int32(14)
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v879)>>(uint(v891)%32))&v882)), 16326144, 4)))
	v897 = int32(22)
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v879)>>(uint(v897)%32))&v882)), 16323072, 4)))
	v903 = v877 ^ (v884 ^ v889 ^ v895 ^ v901)
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v903)>>(uint(v880)%32))&v882)), 16325120, 4)))
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903&v885<<(uint(v887)%32))), 16324096, 4)))
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v903)>>(uint(v891)%32))&v882)), 16326144, 4)))
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v903)>>(uint(v897)%32))&v882)), 16323072, 4)))
	v927 = v874 ^ (v908 ^ v913 ^ v919 ^ v925)
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v927)>>(uint(v880)%32))&v882)), 16325120, 4)))
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927&v885<<(uint(v887)%32))), 16324096, 4)))
	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v927)>>(uint(v891)%32))&v882)), 16326144, 4)))
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v927)>>(uint(v897)%32))&v882)), 16323072, 4)))
	v951 = v871 ^ (v932 ^ v937 ^ v943 ^ v949)
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v951)>>(uint(v880)%32))&v882)), 16325120, 4)))
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v951&v885<<(uint(v887)%32))), 16324096, 4)))
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v951)>>(uint(v891)%32))&v882)), 16326144, 4)))
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v951)>>(uint(v897)%32))&v882)), 16323072, 4)))
	v974 = v956 ^ v961 ^ v967 ^ v973
	v975 = int32(16)
	v976 = v865 + v975
	v978 = v867 - v975
	if int32(15) < v978 {
		v863 = v974
		v865 = v976
		v867 = v978
		goto L202
	} else {
		goto L204
	}
L203:
	;
	v984 = v976
	v985 = base.I64_extend_i32_u(v974)
	v986 = v978
	goto L201
L204:
	;
	goto L203
L205:
	;
	v992 = base.I32_wrap_i64(v985)
	v994 = v984
	v996 = v750 - v984
	goto L208
L206:
	;
	v1059 = v984
	v1060 = v985
	goto L207
L207:
	;
	if v1059 == v750 {
		v1161 = v1060
		goto L211
	} else {
		goto L212
	}
L208:
	;
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994+int32(4))), 0, 4)))
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 0, 4)))
	v1002 = v1001 ^ v992
	v1003 = int32(6)
	v1005 = int32(1020)
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1002)>>(uint(v1003)%32))&v1005)), 16325120, 4)))
	v1008 = int32(255)
	v1010 = int32(2)
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1002&v1008<<(uint(v1010)%32))), 16324096, 4)))
	v1014 = int32(14)
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1002)>>(uint(v1014)%32))&v1005)), 16326144, 4)))
	v1020 = int32(22)
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1002)>>(uint(v1020)%32))&v1005)), 16323072, 4)))
	v1026 = v1000 ^ (v1007 ^ v1012 ^ v1018 ^ v1024)
	v1031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1026)>>(uint(v1003)%32))&v1005)), 16325120, 4)))
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1026&v1008<<(uint(v1010)%32))), 16324096, 4)))
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1026)>>(uint(v1014)%32))&v1005)), 16326144, 4)))
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1026)>>(uint(v1020)%32))&v1005)), 16323072, 4)))
	v1049 = v1031 ^ v1036 ^ v1042 ^ v1048
	v1050 = int32(8)
	v1051 = v994 + v1050
	v1053 = v996 - v1050
	if int32(7) < v1053 {
		v992 = v1049
		v994 = v1051
		v996 = v1053
		goto L208
	} else {
		goto L210
	}
L209:
	;
	v1059 = v1051
	v1060 = base.I64_extend_i32_u(v1049)
	goto L207
L210:
	;
	goto L209
L211:
	;
	v1166 = base.I32_wrap_i64(v1161) ^ int32(-1)
	goto L180
L212:
	;
	v1066 = (v750 - v1059) & int32(3)
	if v1066 == int32(0) {
		goto L214
	} else {
		goto L215
	}
L213:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v1059-v750) {
		v1161 = v1093
		goto L211
	} else {
		goto L220
	}
L214:
	;
	v1090 = v1059
	v1093 = v1060
	goto L213
L215:
	;
	goto L216
L216:
	;
	v1069 = v1059
	v1072 = v1060
	v1073 = v1066
	goto L217
L217:
	;
	v1075 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1069)), 0, 1))))
	v1082 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1075^v1072&int64(255))<<(uint(int32(2))%32))), 16323072, 4))))
	v1085 = v1082 ^ int64(base.Ui64(v1072)>>(uint(int64(8))%64))
	v1086 = int32(1)
	v1087 = v1069 + v1086
	v1089 = v1073 - v1086
	if v1089 != 0 {
		v1069 = v1087
		v1072 = v1085
		v1073 = v1089
		goto L217
	} else {
		goto L219
	}
L218:
	;
	v1090 = v1087
	v1093 = v1085
	goto L213
L219:
	;
	goto L218
L220:
	;
	v1099 = v1090
	v1102 = v1093
	goto L221
L221:
	;
	v1105 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1099)), 0, 1))))
	v1106 = int64(255)
	v1110 = int32(2)
	v1112 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1105^v1102&v1106)<<(uint(v1110)%32))), 16323072, 4))))
	v1113 = int64(8)
	v1115 = v1112 ^ int64(base.Ui64(v1102)>>(uint(v1113)%64))
	v1120 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1099+int32(1))), 0, 1))))
	v1127 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1120^v1115&v1106)<<(uint(v1110)%32))), 16323072, 4))))
	v1128 = int64(base.Ui64(v1115)>>(uint(v1113)%64)) ^ v1127
	v1133 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1099+v1110)), 0, 1))))
	v1140 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1133^v1128&v1106)<<(uint(v1110)%32))), 16323072, 4))))
	v1141 = int64(base.Ui64(v1128)>>(uint(v1113)%64)) ^ v1140
	v1146 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1099+int32(3))), 0, 1))))
	v1153 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1146^v1141&v1106)<<(uint(v1110)%32))), 16323072, 4))))
	v1154 = int64(base.Ui64(v1141)>>(uint(v1113)%64)) ^ v1153
	v1156 = v1099 + int32(4)
	if v1156 != v750 {
		v1099 = v1156
		v1102 = v1154
		goto L221
	} else {
		goto L223
	}
L222:
	;
	v1161 = v1154
	goto L211
L223:
	;
	goto L222
L224:
	;
	v1187 = v1171 - l2 + int32(4)
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746304, 0, 4)))
	v1190 = v1187 - v1189
	if l2 != 0 {
		goto L227
	} else {
		goto L228
	}
L225:
	;
	goto L226
L226:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 696, 8))) = v618
	v1205 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746344), int32(0), 8)))))
	v1207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746424, 0, 8)))
	v1208 = v618 - v1205
	v1210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746416, 0, 8)))
	if base.Ui64(v1208) < base.Ui64(v1210) {
		goto L232
	} else {
		goto L233
	}
L227:
	;
	base.MemoryCopy(m, v1190+v1184, v1187, l2)
	goto L229
L228:
	;
	goto L229
L229:
	;
	v1194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746376, 0, 4)))
	v1198 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1194+v1190+(l2-v632))), 0, 1))) = uint8(v1198)
	goto L226
L230:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v1304
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v617
	return
L231:
	;
	v1290 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746432, 0, 8)))
	if base.Ui64(v1290) <= base.Ui64(v1208) {
		goto L255
	} else {
		goto L256
	}
L232:
	;
	if base.Ui64(v1208) <= base.Ui64(v1207) {
		v1304 = int64(0)
		goto L230
	} else {
		goto L254
	}
L233:
	;
	if v1205 == int64(0) {
		goto L232
	} else {
		goto L234
	}
L234:
	;
	goto L235
L235:
	;
	v1214 = m.G0
	v1216 = v1214 - int32(32)
	m.G0 = v1216
	v1219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746336, 0, 8)))
	if v1219 != int64(0) {
		goto L238
	} else {
		goto L239
	}
L237:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v1284 = m.ExcPending
	if v1284 != 0 {
		goto L101
	} else {
		goto L253
	}
L238:
	;
	m.G0 = v1216 + int32(32)
	goto L231
L239:
	;
	v1225 = m.G0
	v1227 = v1225 - int32(16)
	m.G0 = v1227
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1227)), 8, 8))) = int64(0)
	v1232 = int64(1000000000)
	v1235 = F___wasi_clock_time_get(m, int32(0), v1232, v1227+int32(8))
	mBase = m.M
	v1236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1227)), 8, 8)))
	v1238 = base.I64_div_u_s(v1236, v1232)
	goto L242
L240:
	;
	v1244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27618992, 0, 8)))
	goto L244
L242:
	;
	goto L243
L243:
	;
	m.G0 = v1227 + int32(16)
	goto L240
L244:
	;
	if base.F64_lt(base.F64_convert_i64_s(v1238-v1244), float64(15)) != 0 {
		goto L238
	} else {
		goto L245
	}
L245:
	;
	v1250 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746336, 0, 8)))
	if v1250 == int64(0) {
		goto L246
	} else {
		goto L247
	}
L246:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746336, 0, 8))) = v618
	goto L248
L247:
	;
	goto L248
L248:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27618992, 0, 8))) = v1238
	v1259 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746344), int32(0), 8)))))
	v1265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746564, 0, 4)))
	if int32(1) < v1265 {
		goto L249
	} else {
		goto L250
	}
L249:
	;
	v1268 = int32(8465264)
	goto L251
L250:
	;
	v1268 = int32(8953159)
	goto L251
L251:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216+int32(16))), 0, 4))) = v1268
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 0, 8))) = v1259
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 8, 8))) = v618
	F__Z15sql_print_errorPKcz(m, int32(8836776), v1216)
	mBase = m.M
	v1274 = m.ExcPending
	if v1274 != 0 {
		goto L237
	} else {
		goto L252
	}
L252:
	;
	goto L238
L253:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L254:
	;
	goto L231
L255:
	;
	v1293 = int32(1)
	base.AtomicStore32_8(m, int32(27746204), int32(0), v1293)
	goto L257
L256:
	;
	goto L257
L257:
	;
	v1304 = base.I64_extend_i32_u(base.B2i32(base.Ui64(v1290) <= base.Ui64(v1208))) | (v618-v1207)&int64(-2)
	goto L230
}
func F__ZN5mtr_t5startEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 688, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v2
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 712, 4))) = v2
	v19 = l0 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = v19
	v22 = l0 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v19
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v28 = v26 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v28)
	return
}
func F__ZN5mtr_t5writeILj4ELNS_10write_typeE2EjEEbRK11buf_block_tPvT1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v21 int64
	_ = v21
	var v24 int64
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v63 int32
	_ = v63
	var v67 int64
	_ = v67
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v95 int32
	_ = v95
	var v100 int64
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	v10 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(base.Ui32((l3^base.I32_rotr(l3, int32(16)))&int32(-16711936))>>(uint(v10)%32)) ^ base.I32_rotr(l3, v10)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v21) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v95&int32(1) == int32(0) {
		goto L19
	} else {
		goto L20
	}
L2:
	;
	v24 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v24))
	goto L1
L3:
	;
	goto L4
L4:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v29 = v27 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v29)
	if v27&int32(3) == int32(1) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	goto L1
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v35 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v43 = v40
	v44 = v35 << (uint(int32(3)) % 32)
	goto L8
L8:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v47 != l1 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L5
L10:
	;
	v79 = int32(8)
	v82 = v44 - v79
	if v82 != 0 {
		v43 = v43 + v79
		v44 = v82
		goto L8
	} else {
		goto L18
	}
L11:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(4))), 0, 4)))
	if v51&int32(6) == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	if v51&int32(16) != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(4))), 0, 4))) = v51 | int32(16)
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v63&int32(8) != 0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v67 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v67) < base.Ui64(int64(2)) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v75 = int32(8)
	goto L17
L16:
	;
	v75 = int32(0)
	goto L17
L17:
	;
	v76 = v68&int32(247) | v75
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v76)
	goto L1
L18:
	;
	goto L9
L19:
	;
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v103 = l2 - v16
	v106 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v100, l1, int32(4), int32(1), v103&int32(65535))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	return
L22:
	;
	return
L23:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4))) = v108
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v112 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 516, 4))) = v106 - v110 - v112
	v116 = v103 + v112
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v116)
	goto L21
}
func F__ZN5mtr_t6memsetEPK11buf_block_tmmh(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v16 int64
	_ = v16
	var v19 int64
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v58 int32
	_ = v58
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v90 int32
	_ = v90
	var v95 int64
	_ = v95
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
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
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	v5 = l4
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4)))
	base.MemoryFill(m, v9+l2, v5, l3)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v16) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v90&int32(1) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L5:
	;
	v19 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v19))
	goto L4
L6:
	;
	goto L7
L7:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v24 = v22 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v24)
	if v22&int32(3) == int32(1) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	goto L4
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v30 == int32(0) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v38 = v35
	v39 = v30 << (uint(int32(3)) % 32)
	goto L11
L11:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v42 != l1 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L8
L13:
	;
	v74 = int32(8)
	v77 = v39 - v74
	if v77 != 0 {
		v38 = v38 + v74
		v39 = v77
		goto L11
	} else {
		goto L21
	}
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(4))), 0, 4)))
	if v46&int32(6) == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	if v46&int32(16) != 0 {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(4))), 0, 4))) = v46 | int32(16)
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v58&int32(8) != 0 {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	v62 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v62) < base.Ui64(int64(2)) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v70 = int32(8)
	goto L20
L19:
	;
	v70 = int32(0)
	goto L20
L20:
	;
	v71 = v63&int32(247) | v70
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v71)
	goto L4
L21:
	;
	goto L12
L22:
	;
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui32(l3) < base.Ui32(int32(16512)) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	return
L25:
	;
	v101 = int32(3)
	goto L27
L26:
	;
	v101 = int32(4)
	goto L27
L27:
	;
	v103 = base.B2i32(base.Ui32(l3) < base.Ui32(int32(128)))
	if base.Ui32(l3) < base.Ui32(int32(128)) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v104 = int32(2)
	goto L30
L29:
	;
	v104 = v101
	goto L30
L30:
	;
	v105 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v95, l1, v104, l2)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	return
L32:
	;
	if base.Ui32(l3) < base.Ui32(int32(128)) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 1, 1))) = uint8(v5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v161)
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 516, 4))) = v160 - v166 - int32(6)
	v171 = l2 + l3
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v171)
	goto L24
L34:
	;
	v160 = v105
	v161 = l3
	goto L33
L35:
	;
	goto L36
L36:
	;
	if base.Ui32(l3) <= base.Ui32(int32(16511)) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v109 = int32(128)
	v110 = l3 - v109
	v114 = int32(base.Ui32(v110)>>(uint(int32(8))%32)) | v109
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v114)
	v160 = v105 + int32(1)
	v161 = v110
	goto L33
L38:
	;
	goto L39
L39:
	;
	if base.Ui32(l3) <= base.Ui32(int32(2113663)) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v156 = int32(base.Ui32(v152) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 1, 1))) = uint8(v156)
	v160 = v153 + int32(2)
	v161 = v152
	goto L33
L41:
	;
	v121 = l3 - int32(16512)
	v125 = int32(base.Ui32(v121)>>(uint(int32(16))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v125)
	v152 = v121
	v153 = v105
	goto L40
L42:
	;
	goto L43
L43:
	;
	if base.Ui32(l3) <= base.Ui32(int32(270549119)) {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v146)
	v150 = int32(base.Ui32(v145) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 1))) = uint8(v150)
	v152 = v145
	v153 = v147
	goto L40
L45:
	;
	v130 = l3 - int32(2113664)
	v145 = v130
	v146 = int32(base.Ui32(v130)>>(uint(int32(24))%32)) | int32(-32)
	v147 = v105 + int32(1)
	goto L44
L46:
	;
	goto L47
L47:
	;
	v138 = l3 - int32(270549120)
	v140 = int32(base.Ui32(v138) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v140)
	v145 = v138
	v146 = int32(240)
	v147 = v105 + int32(2)
	goto L44
}
func F__ZN5mtr_t7encryptEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int64
	_ = v45
	var v49 int64
	_ = v49
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v56 int64
	_ = v56
	var v58 int64
	_ = v58
	var v60 int64
	_ = v60
	var v62 int64
	_ = v62
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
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
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v309 int32
	_ = v309
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v342 int32
	_ = v342
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v377 int32
	_ = v377
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v514 int32
	_ = v514
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	v18 = m.G0
	v20 = v18 - int32(688)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 516, 4)))
	goto L3
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	v159 = v20 + int32(532)
	v161 = v20 + int32(272)
	v165 = v117
	v167 = v86 + v23
	v170 = v22
	goto L22
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550084, 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752088, 0, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32, int32) int32)(m, int32(1), v26)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		v145 = v20
		goto L5
	} else {
		goto L6
	}
L5:
	;
	m.ExcPending = 0
	m.G0 = v145
	F__ZSt9terminatev(m)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L20
	} else {
		goto L21
	}
L6:
	;
	v31 = int32(15)
	v35 = v20 - (v29+v31)&int32(-16)
	m.G0 = v35
	v38 = v20 + int32(528)
	v39 = int32(0)
	base.MemoryFill(m, v38, v39, int32(128))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 656, 4))) = v35
	v45 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746192), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 696, 8))) = v45
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = int64(0)
	v49 = int64(56)
	v51 = int64(65280)
	v53 = int64(40)
	v56 = int64(16711680)
	v58 = int64(24)
	v60 = int64(4278190080)
	v62 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = v45<<(uint(v49)%64) | v45&v51<<(uint(v53)%64) | (v45&v56<<(uint(v58)%64) | v45&v60<<(uint(v62)%64)) | (int64(base.Ui64(v45)>>(uint(v62)%64))&v60 | int64(base.Ui64(v45)>>(uint(v58)%64))&v56 | (int64(base.Ui64(v45)>>(uint(v53)%64))&v51 | int64(base.Ui64(v45)>>(uint(v49)%64))))
	v86 = v22 + int32(8)
	v88 = v20 + int32(684)
	v91 = v22 + int32(9)
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
	v94 = v92 & v31
	if v94 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v118 = v117 - v86
	if v118 != 0 {
		goto L14
	} else {
		goto L15
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v94
	v117 = v91
	goto L7
L9:
	;
	goto L10
L10:
	;
	v96 = F__ZL18mlog_decode_varintPKh(m, v91)
	mBase = m.M
	v97 = int32(-1)
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
	if v98 == int32(255) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v108 = v97
	goto L13
L12:
	;
	v108 = base.I32_clz((v98^v97)<<(uint(int32(24))%32)) + int32(1)
	goto L13
L13:
	;
	v110 = v108 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v96 - v110 + int32(15)
	v117 = v110 + v91
	goto L7
L14:
	;
	base.MemoryCopy(m, v20+int32(8), v86, v118)
	goto L16
L15:
	;
	goto L16
L16:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 656, 4)))
	v124 = int32(16)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27550084, 0, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752092, 0, 4)))
	v132 = m.T0[v131].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v122, int32(27550104), v124, v20, v124, int32(3), int32(1), v129)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		v145 = v35
		goto L5
	} else {
		goto L17
	}
L17:
	;
	if v132 == int32(0) {
		goto L2
	} else {
		goto L18
	}
L18:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8876036), int32(8702310), int32(666))
	mBase = m.M
	v140 = m.ExcPending
	if v140 != 0 {
		v145 = v35
		goto L5
	} else {
		goto L19
	}
L19:
	;
	goto L1
L20:
	;
	return int32(0)
L21:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L22:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 684, 4)))
	if base.Ui32(v167) < base.Ui32(v165+v179) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	F__ZN9log_crypt6finishEv(m, v20+int32(16))
	mBase = m.M
	v518 = m.ExcPending
	if v518 != 0 {
		goto L20
	} else {
		goto L106
	}
L24:
	;
	if v165 == v167 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v335 = v165
	v342 = v179
	goto L61
L27:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	v329 = v327 + int32(8)
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 516, 4)))
	v165 = v329
	v167 = v329 + v330
	v170 = v327
	goto L22
L28:
	;
	v183 = v167 - v165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 684, 4))) = v179 - v183
	v189 = v165
	v191 = v183
	goto L29
L29:
	;
	v203 = int32(256)
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 648, 4)))
	v205 = v204 + v191
	if base.Ui32(v203) <= base.Ui32(v205) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L27
L31:
	;
	v208 = v203
	goto L33
L32:
	;
	v208 = v205
	goto L33
L33:
	;
	v209 = v208 - v204
	if v209 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	base.MemoryCopy(m, v20+int32(16)+v204, v189, v209)
	goto L36
L35:
	;
	goto L36
L36:
	;
	if base.Ui32(int32(16)) <= base.Ui32(v205) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 648, 4)))
	v251 = v220 - v250
	if v251 != 0 {
		goto L48
	} else {
		goto L49
	}
L38:
	;
	goto L41
L39:
	;
	goto L40
L40:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 652, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 652, 4))) = v238 + int32(1)
	v244 = v38 + v238<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 4, 4))) = v191
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 648, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 648, 4))) = v246 + v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = v189
	goto L27
L41:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 656, 4)))
	v220 = v208 & int32(496)
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752096, 0, 4)))
	v223 = m.T0[v222].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v216, v20+int32(16), v220, v161, v20)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	m.ExcPending = 0
	m.G0 = v35
	F__ZSt9terminatev(m)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L20
	} else {
		goto L47
	}
L44:
	;
	if v223 == int32(0) {
		goto L37
	} else {
		goto L45
	}
L45:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8882951), int32(8702310), int32(584))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L43
	} else {
		goto L46
	}
L46:
	;
	goto L1
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	base.MemoryCopy(m, v189, v250+v161, v251)
	goto L50
L49:
	;
	goto L50
L50:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 652, 4)))
	if v254 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v258 = v159
	v260 = v161
	v262 = int32(0)
	goto L54
L52:
	;
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 652, 4))) = int32(0)
	v309 = v191 - v251
	if v309 != 0 {
		v189 = v189 + v251
		v191 = v309
		goto L29
	} else {
		goto L60
	}
L54:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	if v273 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L53
L56:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258-int32(4))), 0, 4)))
	base.MemoryCopy(m, v276, v260, v273)
	goto L58
L57:
	;
	goto L58
L58:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 648, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 648, 4))) = v278 - v279
	v286 = v262 + int32(1)
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 652, 4)))
	if base.Ui32(v286) < base.Ui32(v287) {
		v258 = v258 + int32(8)
		v260 = v260 + v279
		v262 = v286
		goto L54
	} else {
		goto L59
	}
L59:
	;
	goto L55
L60:
	;
	goto L30
L61:
	;
	v349 = int32(256)
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 648, 4)))
	v351 = v350 + v342
	if base.Ui32(v349) <= base.Ui32(v351) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	if base.Ui32(v167) <= base.Ui32(v460) {
		goto L95
	} else {
		goto L96
	}
L63:
	;
	v354 = v349
	goto L65
L64:
	;
	v354 = v351
	goto L65
L65:
	;
	v355 = v354 - v350
	if v355 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	base.MemoryCopy(m, v20+int32(16)+v350, v335, v355)
	goto L68
L67:
	;
	goto L68
L68:
	;
	if base.Ui32(int32(16)) <= base.Ui32(v351) {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	goto L62
L70:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 648, 4)))
	v398 = v366 - v397
	if v398 != 0 {
		goto L81
	} else {
		goto L82
	}
L71:
	;
	goto L74
L72:
	;
	goto L73
L73:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 652, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 652, 4))) = v384 + int32(1)
	v390 = v38 + v384<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 4, 4))) = v342
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 648, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 648, 4))) = v392 + v342
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4))) = v335
	v460 = v335 + v342
	goto L69
L74:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 656, 4)))
	v366 = v354 & int32(496)
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752096, 0, 4)))
	v369 = m.T0[v368].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v362, v20+int32(16), v366, v161, v20)
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	m.ExcPending = 0
	m.G0 = v35
	F__ZSt9terminatev(m)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L20
	} else {
		goto L80
	}
L77:
	;
	if v369 == int32(0) {
		goto L70
	} else {
		goto L78
	}
L78:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8882951), int32(8702310), int32(584))
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L76
	} else {
		goto L79
	}
L79:
	;
	goto L1
L80:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L81:
	;
	base.MemoryCopy(m, v335, v397+v161, v398)
	goto L83
L82:
	;
	goto L83
L83:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 652, 4)))
	if v401 != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v405 = v159
	v407 = v161
	v409 = int32(0)
	goto L87
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 652, 4))) = int32(0)
	v455 = v335 + v398
	v456 = v342 - v398
	if v456 != 0 {
		v335 = v455
		v342 = v456
		goto L61
	} else {
		goto L93
	}
L87:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 4)))
	if v420 != 0 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	goto L86
L89:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405-int32(4))), 0, 4)))
	base.MemoryCopy(m, v423, v407, v420)
	goto L91
L90:
	;
	goto L91
L91:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 648, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 648, 4))) = v425 - v426
	v433 = v409 + int32(1)
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 652, 4)))
	if base.Ui32(v433) < base.Ui32(v434) {
		v405 = v405 + int32(8)
		v407 = v407 + v426
		v409 = v433
		goto L87
	} else {
		goto L92
	}
L92:
	;
	goto L88
L93:
	;
	v460 = v455
	goto L69
L94:
	;
	goto L23
L95:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	if v475 == l0+int32(164) {
		goto L94
	} else {
		goto L98
	}
L96:
	;
	v481 = v460
	v482 = v167
	v483 = v170
	goto L97
L97:
	;
	v485 = v20 + int32(684)
	v488 = v481 + int32(1)
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 1))))
	v491 = v489 & int32(15)
	if v491 != 0 {
		goto L100
	} else {
		goto L101
	}
L98:
	;
	v478 = v475 + int32(8)
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 516, 4)))
	v481 = v478
	v482 = v478 + v479
	v483 = v475
	goto L97
L99:
	;
	v165 = v514
	v167 = v482
	v170 = v483
	goto L22
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 0, 4))) = v491
	v514 = v488
	goto L99
L101:
	;
	goto L102
L102:
	;
	v493 = F__ZL18mlog_decode_varintPKh(m, v488)
	mBase = m.M
	v494 = int32(-1)
	v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 1))))
	if v495 == int32(255) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v505 = v494
	goto L105
L104:
	;
	v505 = base.I32_clz((v495^v494)<<(uint(int32(24))%32)) + int32(1)
	goto L105
L105:
	;
	v507 = v505 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 0, 4))) = v493 - v507 + int32(15)
	v514 = v507 + v488
	goto L99
L106:
	;
	v519 = F__ZN5mtr_t6crc32cEv(m, l0)
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		goto L20
	} else {
		goto L107
	}
L107:
	;
	m.G0 = v20 + int32(688)
	return v519
}
func F__ZN5mtr_t7memmoveERK11buf_block_tmmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v15 int64
	_ = v15
	var v18 int64
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v57 int32
	_ = v57
	var v61 int64
	_ = v61
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v89 int32
	_ = v89
	var v94 int64
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v15) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v89&int32(1) == int32(0) {
		goto L19
	} else {
		goto L20
	}
L2:
	;
	v18 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8))), uint64(v18))
	goto L1
L3:
	;
	goto L4
L4:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	v23 = v21 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v23)
	if v21&int32(3) == int32(1) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	goto L1
L6:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v29 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v37 = v34
	v38 = v29 << (uint(int32(3)) % 32)
	goto L8
L8:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v41 != l1 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L5
L10:
	;
	v73 = int32(8)
	v76 = v38 - v73
	if v76 != 0 {
		v37 = v37 + v73
		v38 = v76
		goto L8
	} else {
		goto L18
	}
L11:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(4))), 0, 4)))
	if v45&int32(6) == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	if v45&int32(16) != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(4))), 0, 4))) = v45 | int32(16)
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v57&int32(8) != 0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v61 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(16), 8)))))
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if base.Ui64(v61) < base.Ui64(int64(2)) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v69 = int32(8)
	goto L17
L16:
	;
	v69 = int32(0)
	goto L17
L17:
	;
	v70 = v62&int32(247) | v69
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))) = uint8(v70)
	goto L1
L18:
	;
	goto L9
L19:
	;
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.Ui32(l4) < base.Ui32(int32(16512)) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	return
L22:
	;
	v100 = int32(2)
	goto L24
L23:
	;
	v100 = int32(3)
	goto L24
L24:
	;
	if base.Ui32(l4) < base.Ui32(int32(128)) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v103 = int32(1)
	goto L27
L26:
	;
	v103 = v100
	goto L27
L27:
	;
	if base.Ui32(l2) < base.Ui32(l3) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v116 = (l3 - l2) << (uint(int32(1)) % 32)
	goto L30
L29:
	;
	v112 = int32(1)
	v116 = (l2-l3)<<(uint(v112)%32) | v112
	goto L30
L30:
	;
	v118 = v116 - int32(2)
	if base.Ui32(v118) < base.Ui32(int32(16512)) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v121 = int32(2)
	goto L33
L32:
	;
	v121 = int32(3)
	goto L33
L33:
	;
	v123 = base.B2i32(base.Ui32(v118) < base.Ui32(int32(128)))
	if base.Ui32(v118) < base.Ui32(int32(128)) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v124 = int32(1)
	goto L36
L35:
	;
	v124 = v121
	goto L36
L36:
	;
	v126 = F__ZN5mtr_t9log_writeILh80EEEPh9page_id_tPK10buf_page_tmbm(m, l0, v94, l1, v103+v124, l2)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	return
L38:
	;
	if base.Ui32(l4) < base.Ui32(int32(128)) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 1))) = uint8(v184)
	v189 = v183 + int32(1)
	if base.Ui32(v118) < base.Ui32(int32(128)) {
		v244 = v118
		v246 = v189
		goto L54
	} else {
		goto L55
	}
L40:
	;
	v183 = v126
	v184 = l4
	goto L39
L41:
	;
	goto L42
L42:
	;
	if base.Ui32(l4) <= base.Ui32(int32(16511)) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v132 = int32(128)
	v133 = l4 - v132
	v137 = int32(base.Ui32(v133)>>(uint(int32(8))%32)) | v132
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))) = uint8(v137)
	v183 = v126 + int32(1)
	v184 = v133
	goto L39
L44:
	;
	goto L45
L45:
	;
	if base.Ui32(l4) <= base.Ui32(int32(2113663)) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v179 = int32(base.Ui32(v175) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 1, 1))) = uint8(v179)
	v183 = v176 + int32(2)
	v184 = v175
	goto L39
L47:
	;
	v144 = l4 - int32(16512)
	v148 = int32(base.Ui32(v144)>>(uint(int32(16))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))) = uint8(v148)
	v175 = v144
	v176 = v126
	goto L46
L48:
	;
	goto L49
L49:
	;
	if base.Ui32(l4) <= base.Ui32(int32(270549119)) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))) = uint8(v169)
	v173 = int32(base.Ui32(v168) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v173)
	v175 = v168
	v176 = v170
	goto L46
L51:
	;
	v153 = l4 - int32(2113664)
	v168 = v153
	v169 = int32(base.Ui32(v153)>>(uint(int32(24))%32)) | int32(-32)
	v170 = v126 + int32(1)
	goto L50
L52:
	;
	goto L53
L53:
	;
	v161 = l4 - int32(270549120)
	v163 = int32(base.Ui32(v161) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 1, 1))) = uint8(v163)
	v168 = v161
	v169 = int32(240)
	v170 = v126 + int32(2)
	goto L50
L54:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))) = uint8(v244)
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 516, 4))) = v246 - v248 - int32(7)
	v253 = l2 + l4
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))) = uint16(v253)
	goto L21
L55:
	;
	if base.Ui32(v118) <= base.Ui32(int32(16511)) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v193 = v116 - int32(130)
	v197 = int32(base.Ui32(v193)>>(uint(int32(8))%32)) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 1, 1))) = uint8(v197)
	v244 = v193
	v246 = v183 + int32(2)
	goto L54
L57:
	;
	goto L58
L58:
	;
	if base.Ui32(v118) <= base.Ui32(int32(2113663)) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v239 = int32(base.Ui32(v236) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 1, 1))) = uint8(v239)
	v244 = v236
	v246 = v235 + int32(2)
	goto L54
L60:
	;
	v204 = v116 - int32(16514)
	v208 = int32(base.Ui32(v204)>>(uint(int32(16))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))) = uint8(v208)
	v235 = v189
	v236 = v204
	goto L59
L61:
	;
	goto L62
L62:
	;
	if base.Ui32(v118) <= base.Ui32(int32(270549119)) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 1))) = uint8(v229)
	v233 = int32(base.Ui32(v228) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))) = uint8(v233)
	v235 = v230
	v236 = v228
	goto L59
L64:
	;
	v213 = v116 - int32(2113666)
	v228 = v213
	v229 = int32(base.Ui32(v213)>>(uint(int32(24))%32)) | int32(-32)
	v230 = v183 + int32(2)
	goto L63
L65:
	;
	goto L66
L66:
	;
	v221 = v116 - int32(270549122)
	v223 = int32(base.Ui32(v221) >> (uint(int32(24)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 2, 1))) = uint8(v223)
	v228 = v221
	v229 = int32(240)
	v230 = v183 + int32(3)
	goto L63
}
func F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v136 int32
	_ = v136
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v272 int32
	_ = v272
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v355 int32
	_ = v355
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v416 int32
	_ = v416
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v481 int32
	_ = v481
	var v487 int32
	_ = v487
	var v489 int32
	_ = v489
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v517 int32
	_ = v517
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v545 int32
	_ = v545
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v579 int32
	_ = v579
	var v586 int32
	_ = v586
	v6 = int32(0)
	v15 = int32(17)
	v16 = int32(1)
	if l2 == v6 {
		v30 = l4
		v31 = v15
		v33 = v16
		v34 = v6
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if l2 != v21 {
			v30 = l4
			v31 = v15
			v33 = v16
			v34 = int32(0)
		} else {
			v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 2))))
			if base.Ui32(l4) < base.Ui32(v24) {
				v30 = l4
				v31 = v15
				v33 = v16
				v34 = int32(0)
			} else {
				v30 = l4 - v24
				v31 = int32(7)
				v33 = int32(0)
				v34 = int32(128)
			}
		}
	}
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 516, 4)))
	if base.Ui32(int32(509)) <= base.Ui32(l3+v31+v37) {
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
		if v41 == int32(0) {
			v44 = int32(0)
			v47 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v44, int32(520), v44)
			mBase = m.M
			v50 = m.ExcPending
			if v50 != 0 {
				return int32(0)
			} else {
				if v47 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 8))) = int64(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = v47
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v47
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4))) = v47
				v60 = v47
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(24))), 0, 4)))
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(36))), 0, 4)))
				v69 = v67 + int32(520)
				if base.Ui32(v64) < base.Ui32(v69) {
					v72 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v60, int32(520))
					mBase = m.M
					v73 = m.ExcPending
					if v73 != 0 {
						return int32(0)
					} else {
						v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(36))), 0, 4)))
						v79 = v72
						v80 = v76 + int32(520)
						v81 = v76
						v82 = v79 + v81
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4))) = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4))) = v80
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v82
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v82
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = l0 + int32(164)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4))) = v88
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4)))
						v97 = v82
						v100 = v95
						v101 = v100 + v97
						v103 = v101 + int32(9)
						v105 = v101 + int32(8)
						if v33 != 0 {
							v109 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
							if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
								v166 = v109
								v169 = int32(1)
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
									v115 = int32(128)
									v116 = v109 - v115
									v120 = int32(base.Ui32(v116)>>(uint(int32(8))%32)) | v115
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v120)
									v166 = v116
									v169 = int32(2)
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
										v126 = v109 - int32(16512)
										v130 = int32(base.Ui32(v126)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v130)
										v157 = v126
										v158 = int32(1)
									} else {
										if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
											v136 = v109 - int32(2113664)
											v149 = v136
											v150 = int32(base.Ui32(v136)>>(uint(int32(24))%32)) | int32(-32)
											v151 = int32(2)
										} else {
											v143 = v109 - int32(270549120)
											v145 = int32(base.Ui32(v143) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v145)
											v149 = v143
											v150 = int32(240)
											v151 = int32(3)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v150)
										v155 = int32(base.Ui32(v149) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v151)), 0, 1))) = uint8(v155)
										v157 = v149
										v158 = v151
									}
									v162 = int32(base.Ui32(v157) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v158)), 1, 1))) = uint8(v162)
									v166 = v157
									v169 = v158 + int32(2)
								}
							}
							v170 = v169 + v105
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v166)
							v173 = v169 + int32(1)
							v174 = base.I32_wrap_i64(l1)
							if base.Ui32(v174) < base.Ui32(int32(128)) {
								v233 = v174
								v235 = v173
							} else {
								v177 = v173 + v105
								if base.Ui32(v174) <= base.Ui32(int32(16511)) {
									v180 = int32(128)
									v181 = v174 - v180
									v185 = int32(base.Ui32(v181)>>(uint(int32(8))%32)) | v180
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v185)
									v233 = v181
									v235 = v169 + int32(2)
								} else {
									if base.Ui32(v174) <= base.Ui32(int32(2113663)) {
										v192 = v174 - int32(16512)
										v196 = int32(base.Ui32(v192)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v196)
										v224 = v173
										v225 = v192
									} else {
										if base.Ui32(v174) <= base.Ui32(int32(270549119)) {
											v203 = v174 - int32(2113664)
											v216 = v169 + int32(2)
											v217 = v203
											v218 = int32(base.Ui32(v203)>>(uint(int32(24))%32)) | int32(-32)
										} else {
											v209 = v174 - int32(270549120)
											v211 = int32(base.Ui32(v209) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 2, 1))) = uint8(v211)
											v216 = v169 + int32(3)
											v217 = v209
											v218 = int32(240)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v218)
										v222 = int32(base.Ui32(v217) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v105)), 0, 1))) = uint8(v222)
										v224 = v216
										v225 = v217
									}
									v228 = int32(base.Ui32(v225) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v105)), 1, 1))) = uint8(v228)
									v233 = v225
									v235 = v224 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v235)), 0, 1))) = uint8(v233)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
							v241 = v235 + int32(1)
						} else {
							v241 = int32(1)
						}
						if base.Ui32(v30) < base.Ui32(int32(128)) {
							v304 = v30
							v306 = v241
						} else {
							v248 = v241 + v105
							if base.Ui32(v30) <= base.Ui32(int32(16511)) {
								v251 = int32(128)
								v252 = v30 - v251
								v256 = int32(base.Ui32(v252)>>(uint(int32(8))%32)) | v251
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v256)
								v304 = v252
								v306 = v241 + int32(1)
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
									v263 = v30 - int32(16512)
									v267 = int32(base.Ui32(v263)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v267)
									v295 = v263
									v296 = v241
								} else {
									if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
										v272 = v30 - int32(2113664)
										v287 = v272
										v288 = int32(base.Ui32(v272)>>(uint(int32(24))%32)) | int32(-32)
										v289 = v241 + int32(1)
									} else {
										v280 = v30 - int32(270549120)
										v282 = int32(base.Ui32(v280) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 1, 1))) = uint8(v282)
										v287 = v280
										v288 = int32(240)
										v289 = v241 + int32(2)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v288)
									v293 = int32(base.Ui32(v287) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v105)), 0, 1))) = uint8(v293)
									v295 = v287
									v296 = v289
								}
								v300 = int32(base.Ui32(v295) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v105)), 1, 1))) = uint8(v300)
								v304 = v295
								v306 = v296 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v105)), 0, 1))) = uint8(v304)
						v311 = v306 + int32(1)
						if int32(17) <= v311+l3 {
							v316 = v34 | int32(64)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v316)
							v321 = l3 + v306 - int32(14)
							if base.Ui32(int32(16510)) < base.Ui32(v321) {
								v326 = int32(2)
							} else {
								v326 = base.B2i32(base.Ui32(int32(127)) < base.Ui32(v321))
							}
							v327 = v326 + v321
							if base.Ui32(v327) < base.Ui32(int32(128)) {
								v382 = v327
								v384 = v103
							} else {
								if base.Ui32(v327) <= base.Ui32(int32(16511)) {
									v332 = int32(128)
									v333 = v327 - v332
									v337 = int32(base.Ui32(v333)>>(uint(int32(8))%32)) | v332
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v337)
									v382 = v333
									v384 = v101 + int32(10)
								} else {
									if base.Ui32(v327) <= base.Ui32(int32(2113663)) {
										v344 = v327 - int32(16512)
										v348 = int32(base.Ui32(v344)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v348)
										v375 = v344
										v376 = v103
									} else {
										if base.Ui32(v327) <= base.Ui32(int32(270549119)) {
											v355 = v327 - int32(2113664)
											v368 = v355
											v369 = v101 + int32(10)
											v370 = int32(base.Ui32(v355)>>(uint(int32(24))%32)) | int32(-32)
										} else {
											v361 = v327 - int32(270549120)
											v363 = int32(base.Ui32(v361) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v363)
											v368 = v361
											v369 = v101 + int32(11)
											v370 = int32(240)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v370)
										v373 = int32(base.Ui32(v368) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))) = uint8(v373)
										v375 = v368
										v376 = v369
									}
									v378 = int32(base.Ui32(v375) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 1, 1))) = uint8(v378)
									v382 = v375
									v384 = v376 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v382)
							v387 = v384 + int32(1)
							if v33 != 0 {
								v390 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
								if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
									v448 = v390
									v449 = v387
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
										v395 = int32(128)
										v396 = v390 - v395
										v400 = int32(base.Ui32(v396)>>(uint(int32(8))%32)) | v395
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1, 1))) = uint8(v400)
										v448 = v396
										v449 = v384 + int32(2)
									} else {
										if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
											v407 = v390 - int32(16512)
											v411 = int32(base.Ui32(v407)>>(uint(int32(16))%32)) | int32(192)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v411)
											v438 = v387
											v440 = v407
										} else {
											if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
												v416 = v390 - int32(2113664)
												v431 = int32(base.Ui32(v416)>>(uint(int32(24))%32)) | int32(-32)
												v432 = v416
												v433 = v384 + int32(2)
											} else {
												v424 = v390 - int32(270549120)
												v426 = int32(base.Ui32(v424) >> (uint(int32(24)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 2, 1))) = uint8(v426)
												v431 = int32(240)
												v432 = v424
												v433 = v384 + int32(3)
											}
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v431)
											v436 = int32(base.Ui32(v432) >> (uint(int32(16)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))) = uint8(v436)
											v438 = v433
											v440 = v432
										}
										v442 = int32(base.Ui32(v440) >> (uint(int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 1, 1))) = uint8(v442)
										v448 = v440
										v449 = v438 + int32(2)
									}
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v448)
								v452 = v449 + int32(1)
								v453 = base.I32_wrap_i64(l1)
								if base.Ui32(v453) < base.Ui32(int32(128)) {
									v508 = v453
									v510 = v452
								} else {
									if base.Ui32(v453) <= base.Ui32(int32(16511)) {
										v458 = int32(128)
										v459 = v453 - v458
										v463 = int32(base.Ui32(v459)>>(uint(int32(8))%32)) | v458
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 1, 1))) = uint8(v463)
										v508 = v459
										v510 = v449 + int32(2)
									} else {
										if base.Ui32(v453) <= base.Ui32(int32(2113663)) {
											v470 = v453 - int32(16512)
											v474 = int32(base.Ui32(v470)>>(uint(int32(16))%32)) | int32(192)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v474)
											v501 = v470
											v502 = v452
										} else {
											if base.Ui32(v453) <= base.Ui32(int32(270549119)) {
												v481 = v453 - int32(2113664)
												v494 = v481
												v495 = v449 + int32(2)
												v496 = int32(base.Ui32(v481)>>(uint(int32(24))%32)) | int32(-32)
											} else {
												v487 = v453 - int32(270549120)
												v489 = int32(base.Ui32(v487) >> (uint(int32(24)) % 32))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 2, 1))) = uint8(v489)
												v494 = v487
												v495 = v449 + int32(3)
												v496 = int32(240)
											}
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v496)
											v499 = int32(base.Ui32(v494) >> (uint(int32(16)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))) = uint8(v499)
											v501 = v494
											v502 = v495
										}
										v504 = int32(base.Ui32(v501) >> (uint(int32(8)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 1, 1))) = uint8(v504)
										v508 = v501
										v510 = v502 + int32(2)
									}
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))) = uint8(v508)
								v517 = v510 + int32(1)
							} else {
								v517 = v387
							}
							if base.Ui32(v30) < base.Ui32(int32(128)) {
								v572 = v30
								v574 = v517
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(16511)) {
									v522 = int32(128)
									v523 = v30 - v522
									v527 = int32(base.Ui32(v523)>>(uint(int32(8))%32)) | v522
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v527)
									v572 = v523
									v574 = v517 + int32(1)
								} else {
									if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
										v534 = v30 - int32(16512)
										v538 = int32(base.Ui32(v534)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v538)
										v565 = v534
										v566 = v517
									} else {
										if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
											v545 = v30 - int32(2113664)
											v558 = v545
											v559 = v517 + int32(1)
											v560 = int32(base.Ui32(v545)>>(uint(int32(24))%32)) | int32(-32)
										} else {
											v551 = v30 - int32(270549120)
											v553 = int32(base.Ui32(v551) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 1, 1))) = uint8(v553)
											v558 = v551
											v559 = v517 + int32(2)
											v560 = int32(240)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v560)
										v563 = int32(base.Ui32(v558) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 1))) = uint8(v563)
										v565 = v558
										v566 = v559
									}
									v568 = int32(base.Ui32(v565) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 1, 1))) = uint8(v568)
									v572 = v565
									v574 = v566 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 1))) = uint8(v572)
							return v574 + int32(1)
						} else {
							v579 = v311 + v105
							v586 = v579 + l3 + (v105 ^ int32(-1)) | v34 | int32(64)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v586)
							return v579
						}
					}
				} else {
					v79 = v61
					v80 = v69
					v81 = v67
					v82 = v79 + v81
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4))) = v80
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v82
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v82
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = l0 + int32(164)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4))) = v88
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4)))
					v97 = v82
					v100 = v95
					v101 = v100 + v97
					v103 = v101 + int32(9)
					v105 = v101 + int32(8)
					if v33 != 0 {
						v109 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
						if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
							v166 = v109
							v169 = int32(1)
						} else {
							if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
								v115 = int32(128)
								v116 = v109 - v115
								v120 = int32(base.Ui32(v116)>>(uint(int32(8))%32)) | v115
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v120)
								v166 = v116
								v169 = int32(2)
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
									v126 = v109 - int32(16512)
									v130 = int32(base.Ui32(v126)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v130)
									v157 = v126
									v158 = int32(1)
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
										v136 = v109 - int32(2113664)
										v149 = v136
										v150 = int32(base.Ui32(v136)>>(uint(int32(24))%32)) | int32(-32)
										v151 = int32(2)
									} else {
										v143 = v109 - int32(270549120)
										v145 = int32(base.Ui32(v143) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v145)
										v149 = v143
										v150 = int32(240)
										v151 = int32(3)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v150)
									v155 = int32(base.Ui32(v149) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v151)), 0, 1))) = uint8(v155)
									v157 = v149
									v158 = v151
								}
								v162 = int32(base.Ui32(v157) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v158)), 1, 1))) = uint8(v162)
								v166 = v157
								v169 = v158 + int32(2)
							}
						}
						v170 = v169 + v105
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v166)
						v173 = v169 + int32(1)
						v174 = base.I32_wrap_i64(l1)
						if base.Ui32(v174) < base.Ui32(int32(128)) {
							v233 = v174
							v235 = v173
						} else {
							v177 = v173 + v105
							if base.Ui32(v174) <= base.Ui32(int32(16511)) {
								v180 = int32(128)
								v181 = v174 - v180
								v185 = int32(base.Ui32(v181)>>(uint(int32(8))%32)) | v180
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v185)
								v233 = v181
								v235 = v169 + int32(2)
							} else {
								if base.Ui32(v174) <= base.Ui32(int32(2113663)) {
									v192 = v174 - int32(16512)
									v196 = int32(base.Ui32(v192)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v196)
									v224 = v173
									v225 = v192
								} else {
									if base.Ui32(v174) <= base.Ui32(int32(270549119)) {
										v203 = v174 - int32(2113664)
										v216 = v169 + int32(2)
										v217 = v203
										v218 = int32(base.Ui32(v203)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v209 = v174 - int32(270549120)
										v211 = int32(base.Ui32(v209) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 2, 1))) = uint8(v211)
										v216 = v169 + int32(3)
										v217 = v209
										v218 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v218)
									v222 = int32(base.Ui32(v217) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v105)), 0, 1))) = uint8(v222)
									v224 = v216
									v225 = v217
								}
								v228 = int32(base.Ui32(v225) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v105)), 1, 1))) = uint8(v228)
								v233 = v225
								v235 = v224 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v235)), 0, 1))) = uint8(v233)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
						v241 = v235 + int32(1)
					} else {
						v241 = int32(1)
					}
					if base.Ui32(v30) < base.Ui32(int32(128)) {
						v304 = v30
						v306 = v241
					} else {
						v248 = v241 + v105
						if base.Ui32(v30) <= base.Ui32(int32(16511)) {
							v251 = int32(128)
							v252 = v30 - v251
							v256 = int32(base.Ui32(v252)>>(uint(int32(8))%32)) | v251
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v256)
							v304 = v252
							v306 = v241 + int32(1)
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
								v263 = v30 - int32(16512)
								v267 = int32(base.Ui32(v263)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v267)
								v295 = v263
								v296 = v241
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
									v272 = v30 - int32(2113664)
									v287 = v272
									v288 = int32(base.Ui32(v272)>>(uint(int32(24))%32)) | int32(-32)
									v289 = v241 + int32(1)
								} else {
									v280 = v30 - int32(270549120)
									v282 = int32(base.Ui32(v280) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 1, 1))) = uint8(v282)
									v287 = v280
									v288 = int32(240)
									v289 = v241 + int32(2)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v288)
								v293 = int32(base.Ui32(v287) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v105)), 0, 1))) = uint8(v293)
								v295 = v287
								v296 = v289
							}
							v300 = int32(base.Ui32(v295) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v105)), 1, 1))) = uint8(v300)
							v304 = v295
							v306 = v296 + int32(2)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v105)), 0, 1))) = uint8(v304)
					v311 = v306 + int32(1)
					if int32(17) <= v311+l3 {
						v316 = v34 | int32(64)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v316)
						v321 = l3 + v306 - int32(14)
						if base.Ui32(int32(16510)) < base.Ui32(v321) {
							v326 = int32(2)
						} else {
							v326 = base.B2i32(base.Ui32(int32(127)) < base.Ui32(v321))
						}
						v327 = v326 + v321
						if base.Ui32(v327) < base.Ui32(int32(128)) {
							v382 = v327
							v384 = v103
						} else {
							if base.Ui32(v327) <= base.Ui32(int32(16511)) {
								v332 = int32(128)
								v333 = v327 - v332
								v337 = int32(base.Ui32(v333)>>(uint(int32(8))%32)) | v332
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v337)
								v382 = v333
								v384 = v101 + int32(10)
							} else {
								if base.Ui32(v327) <= base.Ui32(int32(2113663)) {
									v344 = v327 - int32(16512)
									v348 = int32(base.Ui32(v344)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v348)
									v375 = v344
									v376 = v103
								} else {
									if base.Ui32(v327) <= base.Ui32(int32(270549119)) {
										v355 = v327 - int32(2113664)
										v368 = v355
										v369 = v101 + int32(10)
										v370 = int32(base.Ui32(v355)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v361 = v327 - int32(270549120)
										v363 = int32(base.Ui32(v361) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v363)
										v368 = v361
										v369 = v101 + int32(11)
										v370 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v370)
									v373 = int32(base.Ui32(v368) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))) = uint8(v373)
									v375 = v368
									v376 = v369
								}
								v378 = int32(base.Ui32(v375) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 1, 1))) = uint8(v378)
								v382 = v375
								v384 = v376 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v382)
						v387 = v384 + int32(1)
						if v33 != 0 {
							v390 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
							if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
								v448 = v390
								v449 = v387
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
									v395 = int32(128)
									v396 = v390 - v395
									v400 = int32(base.Ui32(v396)>>(uint(int32(8))%32)) | v395
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1, 1))) = uint8(v400)
									v448 = v396
									v449 = v384 + int32(2)
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
										v407 = v390 - int32(16512)
										v411 = int32(base.Ui32(v407)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v411)
										v438 = v387
										v440 = v407
									} else {
										if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
											v416 = v390 - int32(2113664)
											v431 = int32(base.Ui32(v416)>>(uint(int32(24))%32)) | int32(-32)
											v432 = v416
											v433 = v384 + int32(2)
										} else {
											v424 = v390 - int32(270549120)
											v426 = int32(base.Ui32(v424) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 2, 1))) = uint8(v426)
											v431 = int32(240)
											v432 = v424
											v433 = v384 + int32(3)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v431)
										v436 = int32(base.Ui32(v432) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))) = uint8(v436)
										v438 = v433
										v440 = v432
									}
									v442 = int32(base.Ui32(v440) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 1, 1))) = uint8(v442)
									v448 = v440
									v449 = v438 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v448)
							v452 = v449 + int32(1)
							v453 = base.I32_wrap_i64(l1)
							if base.Ui32(v453) < base.Ui32(int32(128)) {
								v508 = v453
								v510 = v452
							} else {
								if base.Ui32(v453) <= base.Ui32(int32(16511)) {
									v458 = int32(128)
									v459 = v453 - v458
									v463 = int32(base.Ui32(v459)>>(uint(int32(8))%32)) | v458
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 1, 1))) = uint8(v463)
									v508 = v459
									v510 = v449 + int32(2)
								} else {
									if base.Ui32(v453) <= base.Ui32(int32(2113663)) {
										v470 = v453 - int32(16512)
										v474 = int32(base.Ui32(v470)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v474)
										v501 = v470
										v502 = v452
									} else {
										if base.Ui32(v453) <= base.Ui32(int32(270549119)) {
											v481 = v453 - int32(2113664)
											v494 = v481
											v495 = v449 + int32(2)
											v496 = int32(base.Ui32(v481)>>(uint(int32(24))%32)) | int32(-32)
										} else {
											v487 = v453 - int32(270549120)
											v489 = int32(base.Ui32(v487) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 2, 1))) = uint8(v489)
											v494 = v487
											v495 = v449 + int32(3)
											v496 = int32(240)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v496)
										v499 = int32(base.Ui32(v494) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))) = uint8(v499)
										v501 = v494
										v502 = v495
									}
									v504 = int32(base.Ui32(v501) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 1, 1))) = uint8(v504)
									v508 = v501
									v510 = v502 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))) = uint8(v508)
							v517 = v510 + int32(1)
						} else {
							v517 = v387
						}
						if base.Ui32(v30) < base.Ui32(int32(128)) {
							v572 = v30
							v574 = v517
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(16511)) {
								v522 = int32(128)
								v523 = v30 - v522
								v527 = int32(base.Ui32(v523)>>(uint(int32(8))%32)) | v522
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v527)
								v572 = v523
								v574 = v517 + int32(1)
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
									v534 = v30 - int32(16512)
									v538 = int32(base.Ui32(v534)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v538)
									v565 = v534
									v566 = v517
								} else {
									if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
										v545 = v30 - int32(2113664)
										v558 = v545
										v559 = v517 + int32(1)
										v560 = int32(base.Ui32(v545)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v551 = v30 - int32(270549120)
										v553 = int32(base.Ui32(v551) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 1, 1))) = uint8(v553)
										v558 = v551
										v559 = v517 + int32(2)
										v560 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v560)
									v563 = int32(base.Ui32(v558) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 1))) = uint8(v563)
									v565 = v558
									v566 = v559
								}
								v568 = int32(base.Ui32(v565) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 1, 1))) = uint8(v568)
								v572 = v565
								v574 = v566 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 1))) = uint8(v572)
						return v574 + int32(1)
					} else {
						v579 = v311 + v105
						v586 = v579 + l3 + (v105 ^ int32(-1)) | v34 | int32(64)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v586)
						return v579
					}
				}
			}
		} else {
			v60 = v41
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(24))), 0, 4)))
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(36))), 0, 4)))
			v69 = v67 + int32(520)
			if base.Ui32(v64) < base.Ui32(v69) {
				v72 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v60, int32(520))
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return int32(0)
				} else {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(36))), 0, 4)))
					v79 = v72
					v80 = v76 + int32(520)
					v81 = v76
					v82 = v79 + v81
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4))) = v80
					v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v82
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v82
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = l0 + int32(164)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4))) = v88
					v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4)))
					v97 = v82
					v100 = v95
					v101 = v100 + v97
					v103 = v101 + int32(9)
					v105 = v101 + int32(8)
					if v33 != 0 {
						v109 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
						if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
							v166 = v109
							v169 = int32(1)
						} else {
							if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
								v115 = int32(128)
								v116 = v109 - v115
								v120 = int32(base.Ui32(v116)>>(uint(int32(8))%32)) | v115
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v120)
								v166 = v116
								v169 = int32(2)
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
									v126 = v109 - int32(16512)
									v130 = int32(base.Ui32(v126)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v130)
									v157 = v126
									v158 = int32(1)
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
										v136 = v109 - int32(2113664)
										v149 = v136
										v150 = int32(base.Ui32(v136)>>(uint(int32(24))%32)) | int32(-32)
										v151 = int32(2)
									} else {
										v143 = v109 - int32(270549120)
										v145 = int32(base.Ui32(v143) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v145)
										v149 = v143
										v150 = int32(240)
										v151 = int32(3)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v150)
									v155 = int32(base.Ui32(v149) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v151)), 0, 1))) = uint8(v155)
									v157 = v149
									v158 = v151
								}
								v162 = int32(base.Ui32(v157) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v158)), 1, 1))) = uint8(v162)
								v166 = v157
								v169 = v158 + int32(2)
							}
						}
						v170 = v169 + v105
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v166)
						v173 = v169 + int32(1)
						v174 = base.I32_wrap_i64(l1)
						if base.Ui32(v174) < base.Ui32(int32(128)) {
							v233 = v174
							v235 = v173
						} else {
							v177 = v173 + v105
							if base.Ui32(v174) <= base.Ui32(int32(16511)) {
								v180 = int32(128)
								v181 = v174 - v180
								v185 = int32(base.Ui32(v181)>>(uint(int32(8))%32)) | v180
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v185)
								v233 = v181
								v235 = v169 + int32(2)
							} else {
								if base.Ui32(v174) <= base.Ui32(int32(2113663)) {
									v192 = v174 - int32(16512)
									v196 = int32(base.Ui32(v192)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v196)
									v224 = v173
									v225 = v192
								} else {
									if base.Ui32(v174) <= base.Ui32(int32(270549119)) {
										v203 = v174 - int32(2113664)
										v216 = v169 + int32(2)
										v217 = v203
										v218 = int32(base.Ui32(v203)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v209 = v174 - int32(270549120)
										v211 = int32(base.Ui32(v209) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 2, 1))) = uint8(v211)
										v216 = v169 + int32(3)
										v217 = v209
										v218 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v218)
									v222 = int32(base.Ui32(v217) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v105)), 0, 1))) = uint8(v222)
									v224 = v216
									v225 = v217
								}
								v228 = int32(base.Ui32(v225) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v105)), 1, 1))) = uint8(v228)
								v233 = v225
								v235 = v224 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v235)), 0, 1))) = uint8(v233)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
						v241 = v235 + int32(1)
					} else {
						v241 = int32(1)
					}
					if base.Ui32(v30) < base.Ui32(int32(128)) {
						v304 = v30
						v306 = v241
					} else {
						v248 = v241 + v105
						if base.Ui32(v30) <= base.Ui32(int32(16511)) {
							v251 = int32(128)
							v252 = v30 - v251
							v256 = int32(base.Ui32(v252)>>(uint(int32(8))%32)) | v251
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v256)
							v304 = v252
							v306 = v241 + int32(1)
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
								v263 = v30 - int32(16512)
								v267 = int32(base.Ui32(v263)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v267)
								v295 = v263
								v296 = v241
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
									v272 = v30 - int32(2113664)
									v287 = v272
									v288 = int32(base.Ui32(v272)>>(uint(int32(24))%32)) | int32(-32)
									v289 = v241 + int32(1)
								} else {
									v280 = v30 - int32(270549120)
									v282 = int32(base.Ui32(v280) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 1, 1))) = uint8(v282)
									v287 = v280
									v288 = int32(240)
									v289 = v241 + int32(2)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v288)
								v293 = int32(base.Ui32(v287) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v105)), 0, 1))) = uint8(v293)
								v295 = v287
								v296 = v289
							}
							v300 = int32(base.Ui32(v295) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v105)), 1, 1))) = uint8(v300)
							v304 = v295
							v306 = v296 + int32(2)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v105)), 0, 1))) = uint8(v304)
					v311 = v306 + int32(1)
					if int32(17) <= v311+l3 {
						v316 = v34 | int32(64)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v316)
						v321 = l3 + v306 - int32(14)
						if base.Ui32(int32(16510)) < base.Ui32(v321) {
							v326 = int32(2)
						} else {
							v326 = base.B2i32(base.Ui32(int32(127)) < base.Ui32(v321))
						}
						v327 = v326 + v321
						if base.Ui32(v327) < base.Ui32(int32(128)) {
							v382 = v327
							v384 = v103
						} else {
							if base.Ui32(v327) <= base.Ui32(int32(16511)) {
								v332 = int32(128)
								v333 = v327 - v332
								v337 = int32(base.Ui32(v333)>>(uint(int32(8))%32)) | v332
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v337)
								v382 = v333
								v384 = v101 + int32(10)
							} else {
								if base.Ui32(v327) <= base.Ui32(int32(2113663)) {
									v344 = v327 - int32(16512)
									v348 = int32(base.Ui32(v344)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v348)
									v375 = v344
									v376 = v103
								} else {
									if base.Ui32(v327) <= base.Ui32(int32(270549119)) {
										v355 = v327 - int32(2113664)
										v368 = v355
										v369 = v101 + int32(10)
										v370 = int32(base.Ui32(v355)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v361 = v327 - int32(270549120)
										v363 = int32(base.Ui32(v361) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v363)
										v368 = v361
										v369 = v101 + int32(11)
										v370 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v370)
									v373 = int32(base.Ui32(v368) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))) = uint8(v373)
									v375 = v368
									v376 = v369
								}
								v378 = int32(base.Ui32(v375) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 1, 1))) = uint8(v378)
								v382 = v375
								v384 = v376 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v382)
						v387 = v384 + int32(1)
						if v33 != 0 {
							v390 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
							if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
								v448 = v390
								v449 = v387
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
									v395 = int32(128)
									v396 = v390 - v395
									v400 = int32(base.Ui32(v396)>>(uint(int32(8))%32)) | v395
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1, 1))) = uint8(v400)
									v448 = v396
									v449 = v384 + int32(2)
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
										v407 = v390 - int32(16512)
										v411 = int32(base.Ui32(v407)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v411)
										v438 = v387
										v440 = v407
									} else {
										if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
											v416 = v390 - int32(2113664)
											v431 = int32(base.Ui32(v416)>>(uint(int32(24))%32)) | int32(-32)
											v432 = v416
											v433 = v384 + int32(2)
										} else {
											v424 = v390 - int32(270549120)
											v426 = int32(base.Ui32(v424) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 2, 1))) = uint8(v426)
											v431 = int32(240)
											v432 = v424
											v433 = v384 + int32(3)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v431)
										v436 = int32(base.Ui32(v432) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))) = uint8(v436)
										v438 = v433
										v440 = v432
									}
									v442 = int32(base.Ui32(v440) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 1, 1))) = uint8(v442)
									v448 = v440
									v449 = v438 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v448)
							v452 = v449 + int32(1)
							v453 = base.I32_wrap_i64(l1)
							if base.Ui32(v453) < base.Ui32(int32(128)) {
								v508 = v453
								v510 = v452
							} else {
								if base.Ui32(v453) <= base.Ui32(int32(16511)) {
									v458 = int32(128)
									v459 = v453 - v458
									v463 = int32(base.Ui32(v459)>>(uint(int32(8))%32)) | v458
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 1, 1))) = uint8(v463)
									v508 = v459
									v510 = v449 + int32(2)
								} else {
									if base.Ui32(v453) <= base.Ui32(int32(2113663)) {
										v470 = v453 - int32(16512)
										v474 = int32(base.Ui32(v470)>>(uint(int32(16))%32)) | int32(192)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v474)
										v501 = v470
										v502 = v452
									} else {
										if base.Ui32(v453) <= base.Ui32(int32(270549119)) {
											v481 = v453 - int32(2113664)
											v494 = v481
											v495 = v449 + int32(2)
											v496 = int32(base.Ui32(v481)>>(uint(int32(24))%32)) | int32(-32)
										} else {
											v487 = v453 - int32(270549120)
											v489 = int32(base.Ui32(v487) >> (uint(int32(24)) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 2, 1))) = uint8(v489)
											v494 = v487
											v495 = v449 + int32(3)
											v496 = int32(240)
										}
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v496)
										v499 = int32(base.Ui32(v494) >> (uint(int32(16)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))) = uint8(v499)
										v501 = v494
										v502 = v495
									}
									v504 = int32(base.Ui32(v501) >> (uint(int32(8)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 1, 1))) = uint8(v504)
									v508 = v501
									v510 = v502 + int32(2)
								}
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))) = uint8(v508)
							v517 = v510 + int32(1)
						} else {
							v517 = v387
						}
						if base.Ui32(v30) < base.Ui32(int32(128)) {
							v572 = v30
							v574 = v517
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(16511)) {
								v522 = int32(128)
								v523 = v30 - v522
								v527 = int32(base.Ui32(v523)>>(uint(int32(8))%32)) | v522
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v527)
								v572 = v523
								v574 = v517 + int32(1)
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
									v534 = v30 - int32(16512)
									v538 = int32(base.Ui32(v534)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v538)
									v565 = v534
									v566 = v517
								} else {
									if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
										v545 = v30 - int32(2113664)
										v558 = v545
										v559 = v517 + int32(1)
										v560 = int32(base.Ui32(v545)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v551 = v30 - int32(270549120)
										v553 = int32(base.Ui32(v551) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 1, 1))) = uint8(v553)
										v558 = v551
										v559 = v517 + int32(2)
										v560 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v560)
									v563 = int32(base.Ui32(v558) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 1))) = uint8(v563)
									v565 = v558
									v566 = v559
								}
								v568 = int32(base.Ui32(v565) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 1, 1))) = uint8(v568)
								v572 = v565
								v574 = v566 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 1))) = uint8(v572)
						return v574 + int32(1)
					} else {
						v579 = v311 + v105
						v586 = v579 + l3 + (v105 ^ int32(-1)) | v34 | int32(64)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v586)
						return v579
					}
				}
			} else {
				v79 = v61
				v80 = v69
				v81 = v67
				v82 = v79 + v81
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(36))), 0, 4))) = v80
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v82
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v82
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = l0 + int32(164)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 4))) = v88
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 516, 4)))
				v97 = v82
				v100 = v95
				v101 = v100 + v97
				v103 = v101 + int32(9)
				v105 = v101 + int32(8)
				if v33 != 0 {
					v109 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
					if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
						v166 = v109
						v169 = int32(1)
					} else {
						if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
							v115 = int32(128)
							v116 = v109 - v115
							v120 = int32(base.Ui32(v116)>>(uint(int32(8))%32)) | v115
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v120)
							v166 = v116
							v169 = int32(2)
						} else {
							if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
								v126 = v109 - int32(16512)
								v130 = int32(base.Ui32(v126)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v130)
								v157 = v126
								v158 = int32(1)
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
									v136 = v109 - int32(2113664)
									v149 = v136
									v150 = int32(base.Ui32(v136)>>(uint(int32(24))%32)) | int32(-32)
									v151 = int32(2)
								} else {
									v143 = v109 - int32(270549120)
									v145 = int32(base.Ui32(v143) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v145)
									v149 = v143
									v150 = int32(240)
									v151 = int32(3)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v150)
								v155 = int32(base.Ui32(v149) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v151)), 0, 1))) = uint8(v155)
								v157 = v149
								v158 = v151
							}
							v162 = int32(base.Ui32(v157) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v158)), 1, 1))) = uint8(v162)
							v166 = v157
							v169 = v158 + int32(2)
						}
					}
					v170 = v169 + v105
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v166)
					v173 = v169 + int32(1)
					v174 = base.I32_wrap_i64(l1)
					if base.Ui32(v174) < base.Ui32(int32(128)) {
						v233 = v174
						v235 = v173
					} else {
						v177 = v173 + v105
						if base.Ui32(v174) <= base.Ui32(int32(16511)) {
							v180 = int32(128)
							v181 = v174 - v180
							v185 = int32(base.Ui32(v181)>>(uint(int32(8))%32)) | v180
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v185)
							v233 = v181
							v235 = v169 + int32(2)
						} else {
							if base.Ui32(v174) <= base.Ui32(int32(2113663)) {
								v192 = v174 - int32(16512)
								v196 = int32(base.Ui32(v192)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v196)
								v224 = v173
								v225 = v192
							} else {
								if base.Ui32(v174) <= base.Ui32(int32(270549119)) {
									v203 = v174 - int32(2113664)
									v216 = v169 + int32(2)
									v217 = v203
									v218 = int32(base.Ui32(v203)>>(uint(int32(24))%32)) | int32(-32)
								} else {
									v209 = v174 - int32(270549120)
									v211 = int32(base.Ui32(v209) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 2, 1))) = uint8(v211)
									v216 = v169 + int32(3)
									v217 = v209
									v218 = int32(240)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v218)
								v222 = int32(base.Ui32(v217) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v105)), 0, 1))) = uint8(v222)
								v224 = v216
								v225 = v217
							}
							v228 = int32(base.Ui32(v225) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v105)), 1, 1))) = uint8(v228)
							v233 = v225
							v235 = v224 + int32(2)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v235)), 0, 1))) = uint8(v233)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
					v241 = v235 + int32(1)
				} else {
					v241 = int32(1)
				}
				if base.Ui32(v30) < base.Ui32(int32(128)) {
					v304 = v30
					v306 = v241
				} else {
					v248 = v241 + v105
					if base.Ui32(v30) <= base.Ui32(int32(16511)) {
						v251 = int32(128)
						v252 = v30 - v251
						v256 = int32(base.Ui32(v252)>>(uint(int32(8))%32)) | v251
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v256)
						v304 = v252
						v306 = v241 + int32(1)
					} else {
						if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
							v263 = v30 - int32(16512)
							v267 = int32(base.Ui32(v263)>>(uint(int32(16))%32)) | int32(192)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v267)
							v295 = v263
							v296 = v241
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
								v272 = v30 - int32(2113664)
								v287 = v272
								v288 = int32(base.Ui32(v272)>>(uint(int32(24))%32)) | int32(-32)
								v289 = v241 + int32(1)
							} else {
								v280 = v30 - int32(270549120)
								v282 = int32(base.Ui32(v280) >> (uint(int32(24)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 1, 1))) = uint8(v282)
								v287 = v280
								v288 = int32(240)
								v289 = v241 + int32(2)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v288)
							v293 = int32(base.Ui32(v287) >> (uint(int32(16)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v105)), 0, 1))) = uint8(v293)
							v295 = v287
							v296 = v289
						}
						v300 = int32(base.Ui32(v295) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v105)), 1, 1))) = uint8(v300)
						v304 = v295
						v306 = v296 + int32(2)
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v105)), 0, 1))) = uint8(v304)
				v311 = v306 + int32(1)
				if int32(17) <= v311+l3 {
					v316 = v34 | int32(64)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v316)
					v321 = l3 + v306 - int32(14)
					if base.Ui32(int32(16510)) < base.Ui32(v321) {
						v326 = int32(2)
					} else {
						v326 = base.B2i32(base.Ui32(int32(127)) < base.Ui32(v321))
					}
					v327 = v326 + v321
					if base.Ui32(v327) < base.Ui32(int32(128)) {
						v382 = v327
						v384 = v103
					} else {
						if base.Ui32(v327) <= base.Ui32(int32(16511)) {
							v332 = int32(128)
							v333 = v327 - v332
							v337 = int32(base.Ui32(v333)>>(uint(int32(8))%32)) | v332
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v337)
							v382 = v333
							v384 = v101 + int32(10)
						} else {
							if base.Ui32(v327) <= base.Ui32(int32(2113663)) {
								v344 = v327 - int32(16512)
								v348 = int32(base.Ui32(v344)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v348)
								v375 = v344
								v376 = v103
							} else {
								if base.Ui32(v327) <= base.Ui32(int32(270549119)) {
									v355 = v327 - int32(2113664)
									v368 = v355
									v369 = v101 + int32(10)
									v370 = int32(base.Ui32(v355)>>(uint(int32(24))%32)) | int32(-32)
								} else {
									v361 = v327 - int32(270549120)
									v363 = int32(base.Ui32(v361) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v363)
									v368 = v361
									v369 = v101 + int32(11)
									v370 = int32(240)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v370)
								v373 = int32(base.Ui32(v368) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))) = uint8(v373)
								v375 = v368
								v376 = v369
							}
							v378 = int32(base.Ui32(v375) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 1, 1))) = uint8(v378)
							v382 = v375
							v384 = v376 + int32(2)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v382)
					v387 = v384 + int32(1)
					if v33 != 0 {
						v390 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
						if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
							v448 = v390
							v449 = v387
						} else {
							if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
								v395 = int32(128)
								v396 = v390 - v395
								v400 = int32(base.Ui32(v396)>>(uint(int32(8))%32)) | v395
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1, 1))) = uint8(v400)
								v448 = v396
								v449 = v384 + int32(2)
							} else {
								if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
									v407 = v390 - int32(16512)
									v411 = int32(base.Ui32(v407)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v411)
									v438 = v387
									v440 = v407
								} else {
									if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
										v416 = v390 - int32(2113664)
										v431 = int32(base.Ui32(v416)>>(uint(int32(24))%32)) | int32(-32)
										v432 = v416
										v433 = v384 + int32(2)
									} else {
										v424 = v390 - int32(270549120)
										v426 = int32(base.Ui32(v424) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 2, 1))) = uint8(v426)
										v431 = int32(240)
										v432 = v424
										v433 = v384 + int32(3)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v431)
									v436 = int32(base.Ui32(v432) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))) = uint8(v436)
									v438 = v433
									v440 = v432
								}
								v442 = int32(base.Ui32(v440) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 1, 1))) = uint8(v442)
								v448 = v440
								v449 = v438 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v448)
						v452 = v449 + int32(1)
						v453 = base.I32_wrap_i64(l1)
						if base.Ui32(v453) < base.Ui32(int32(128)) {
							v508 = v453
							v510 = v452
						} else {
							if base.Ui32(v453) <= base.Ui32(int32(16511)) {
								v458 = int32(128)
								v459 = v453 - v458
								v463 = int32(base.Ui32(v459)>>(uint(int32(8))%32)) | v458
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 1, 1))) = uint8(v463)
								v508 = v459
								v510 = v449 + int32(2)
							} else {
								if base.Ui32(v453) <= base.Ui32(int32(2113663)) {
									v470 = v453 - int32(16512)
									v474 = int32(base.Ui32(v470)>>(uint(int32(16))%32)) | int32(192)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v474)
									v501 = v470
									v502 = v452
								} else {
									if base.Ui32(v453) <= base.Ui32(int32(270549119)) {
										v481 = v453 - int32(2113664)
										v494 = v481
										v495 = v449 + int32(2)
										v496 = int32(base.Ui32(v481)>>(uint(int32(24))%32)) | int32(-32)
									} else {
										v487 = v453 - int32(270549120)
										v489 = int32(base.Ui32(v487) >> (uint(int32(24)) % 32))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 2, 1))) = uint8(v489)
										v494 = v487
										v495 = v449 + int32(3)
										v496 = int32(240)
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v496)
									v499 = int32(base.Ui32(v494) >> (uint(int32(16)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))) = uint8(v499)
									v501 = v494
									v502 = v495
								}
								v504 = int32(base.Ui32(v501) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 1, 1))) = uint8(v504)
								v508 = v501
								v510 = v502 + int32(2)
							}
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))) = uint8(v508)
						v517 = v510 + int32(1)
					} else {
						v517 = v387
					}
					if base.Ui32(v30) < base.Ui32(int32(128)) {
						v572 = v30
						v574 = v517
					} else {
						if base.Ui32(v30) <= base.Ui32(int32(16511)) {
							v522 = int32(128)
							v523 = v30 - v522
							v527 = int32(base.Ui32(v523)>>(uint(int32(8))%32)) | v522
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v527)
							v572 = v523
							v574 = v517 + int32(1)
						} else {
							if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
								v534 = v30 - int32(16512)
								v538 = int32(base.Ui32(v534)>>(uint(int32(16))%32)) | int32(192)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v538)
								v565 = v534
								v566 = v517
							} else {
								if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
									v545 = v30 - int32(2113664)
									v558 = v545
									v559 = v517 + int32(1)
									v560 = int32(base.Ui32(v545)>>(uint(int32(24))%32)) | int32(-32)
								} else {
									v551 = v30 - int32(270549120)
									v553 = int32(base.Ui32(v551) >> (uint(int32(24)) % 32))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 1, 1))) = uint8(v553)
									v558 = v551
									v559 = v517 + int32(2)
									v560 = int32(240)
								}
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v560)
								v563 = int32(base.Ui32(v558) >> (uint(int32(16)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 1))) = uint8(v563)
								v565 = v558
								v566 = v559
							}
							v568 = int32(base.Ui32(v565) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 1, 1))) = uint8(v568)
							v572 = v565
							v574 = v566 + int32(2)
						}
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 1))) = uint8(v572)
					return v574 + int32(1)
				} else {
					v579 = v311 + v105
					v586 = v579 + l3 + (v105 ^ int32(-1)) | v34 | int32(64)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v586)
					return v579
				}
			}
		}
	} else {
		v97 = v36
		v100 = v37
		v101 = v100 + v97
		v103 = v101 + int32(9)
		v105 = v101 + int32(8)
		if v33 != 0 {
			v109 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
			if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
				v166 = v109
				v169 = int32(1)
			} else {
				if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
					v115 = int32(128)
					v116 = v109 - v115
					v120 = int32(base.Ui32(v116)>>(uint(int32(8))%32)) | v115
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v120)
					v166 = v116
					v169 = int32(2)
				} else {
					if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
						v126 = v109 - int32(16512)
						v130 = int32(base.Ui32(v126)>>(uint(int32(16))%32)) | int32(192)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v130)
						v157 = v126
						v158 = int32(1)
					} else {
						if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
							v136 = v109 - int32(2113664)
							v149 = v136
							v150 = int32(base.Ui32(v136)>>(uint(int32(24))%32)) | int32(-32)
							v151 = int32(2)
						} else {
							v143 = v109 - int32(270549120)
							v145 = int32(base.Ui32(v143) >> (uint(int32(24)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v145)
							v149 = v143
							v150 = int32(240)
							v151 = int32(3)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v150)
						v155 = int32(base.Ui32(v149) >> (uint(int32(16)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v151)), 0, 1))) = uint8(v155)
						v157 = v149
						v158 = v151
					}
					v162 = int32(base.Ui32(v157) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v158)), 1, 1))) = uint8(v162)
					v166 = v157
					v169 = v158 + int32(2)
				}
			}
			v170 = v169 + v105
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v166)
			v173 = v169 + int32(1)
			v174 = base.I32_wrap_i64(l1)
			if base.Ui32(v174) < base.Ui32(int32(128)) {
				v233 = v174
				v235 = v173
			} else {
				v177 = v173 + v105
				if base.Ui32(v174) <= base.Ui32(int32(16511)) {
					v180 = int32(128)
					v181 = v174 - v180
					v185 = int32(base.Ui32(v181)>>(uint(int32(8))%32)) | v180
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v185)
					v233 = v181
					v235 = v169 + int32(2)
				} else {
					if base.Ui32(v174) <= base.Ui32(int32(2113663)) {
						v192 = v174 - int32(16512)
						v196 = int32(base.Ui32(v192)>>(uint(int32(16))%32)) | int32(192)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v196)
						v224 = v173
						v225 = v192
					} else {
						if base.Ui32(v174) <= base.Ui32(int32(270549119)) {
							v203 = v174 - int32(2113664)
							v216 = v169 + int32(2)
							v217 = v203
							v218 = int32(base.Ui32(v203)>>(uint(int32(24))%32)) | int32(-32)
						} else {
							v209 = v174 - int32(270549120)
							v211 = int32(base.Ui32(v209) >> (uint(int32(24)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 2, 1))) = uint8(v211)
							v216 = v169 + int32(3)
							v217 = v209
							v218 = int32(240)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 1))) = uint8(v218)
						v222 = int32(base.Ui32(v217) >> (uint(int32(16)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+v105)), 0, 1))) = uint8(v222)
						v224 = v216
						v225 = v217
					}
					v228 = int32(base.Ui32(v225) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v105)), 1, 1))) = uint8(v228)
					v233 = v225
					v235 = v224 + int32(2)
				}
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+v235)), 0, 1))) = uint8(v233)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l2
			v241 = v235 + int32(1)
		} else {
			v241 = int32(1)
		}
		if base.Ui32(v30) < base.Ui32(int32(128)) {
			v304 = v30
			v306 = v241
		} else {
			v248 = v241 + v105
			if base.Ui32(v30) <= base.Ui32(int32(16511)) {
				v251 = int32(128)
				v252 = v30 - v251
				v256 = int32(base.Ui32(v252)>>(uint(int32(8))%32)) | v251
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v256)
				v304 = v252
				v306 = v241 + int32(1)
			} else {
				if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
					v263 = v30 - int32(16512)
					v267 = int32(base.Ui32(v263)>>(uint(int32(16))%32)) | int32(192)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v267)
					v295 = v263
					v296 = v241
				} else {
					if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
						v272 = v30 - int32(2113664)
						v287 = v272
						v288 = int32(base.Ui32(v272)>>(uint(int32(24))%32)) | int32(-32)
						v289 = v241 + int32(1)
					} else {
						v280 = v30 - int32(270549120)
						v282 = int32(base.Ui32(v280) >> (uint(int32(24)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 1, 1))) = uint8(v282)
						v287 = v280
						v288 = int32(240)
						v289 = v241 + int32(2)
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 1))) = uint8(v288)
					v293 = int32(base.Ui32(v287) >> (uint(int32(16)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v105)), 0, 1))) = uint8(v293)
					v295 = v287
					v296 = v289
				}
				v300 = int32(base.Ui32(v295) >> (uint(int32(8)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296+v105)), 1, 1))) = uint8(v300)
				v304 = v295
				v306 = v296 + int32(2)
			}
		}
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v105)), 0, 1))) = uint8(v304)
		v311 = v306 + int32(1)
		if int32(17) <= v311+l3 {
			v316 = v34 | int32(64)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v316)
			v321 = l3 + v306 - int32(14)
			if base.Ui32(int32(16510)) < base.Ui32(v321) {
				v326 = int32(2)
			} else {
				v326 = base.B2i32(base.Ui32(int32(127)) < base.Ui32(v321))
			}
			v327 = v326 + v321
			if base.Ui32(v327) < base.Ui32(int32(128)) {
				v382 = v327
				v384 = v103
			} else {
				if base.Ui32(v327) <= base.Ui32(int32(16511)) {
					v332 = int32(128)
					v333 = v327 - v332
					v337 = int32(base.Ui32(v333)>>(uint(int32(8))%32)) | v332
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))) = uint8(v337)
					v382 = v333
					v384 = v101 + int32(10)
				} else {
					if base.Ui32(v327) <= base.Ui32(int32(2113663)) {
						v344 = v327 - int32(16512)
						v348 = int32(base.Ui32(v344)>>(uint(int32(16))%32)) | int32(192)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v348)
						v375 = v344
						v376 = v103
					} else {
						if base.Ui32(v327) <= base.Ui32(int32(270549119)) {
							v355 = v327 - int32(2113664)
							v368 = v355
							v369 = v101 + int32(10)
							v370 = int32(base.Ui32(v355)>>(uint(int32(24))%32)) | int32(-32)
						} else {
							v361 = v327 - int32(270549120)
							v363 = int32(base.Ui32(v361) >> (uint(int32(24)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 2, 1))) = uint8(v363)
							v368 = v361
							v369 = v101 + int32(11)
							v370 = int32(240)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 1))) = uint8(v370)
						v373 = int32(base.Ui32(v368) >> (uint(int32(16)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 1))) = uint8(v373)
						v375 = v368
						v376 = v369
					}
					v378 = int32(base.Ui32(v375) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 1, 1))) = uint8(v378)
					v382 = v375
					v384 = v376 + int32(2)
				}
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))) = uint8(v382)
			v387 = v384 + int32(1)
			if v33 != 0 {
				v390 = base.I32_wrap_i64(int64(base.Ui64(l1) >> (uint(int64(32)) % 64)))
				if base.Ui64(l1) < base.Ui64(int64(549755813888)) {
					v448 = v390
					v449 = v387
				} else {
					if base.Ui64(l1) <= base.Ui64(int64(70918499991551)) {
						v395 = int32(128)
						v396 = v390 - v395
						v400 = int32(base.Ui32(v396)>>(uint(int32(8))%32)) | v395
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1, 1))) = uint8(v400)
						v448 = v396
						v449 = v384 + int32(2)
					} else {
						if base.Ui64(l1) <= base.Ui64(int64(9078117754732543)) {
							v407 = v390 - int32(16512)
							v411 = int32(base.Ui32(v407)>>(uint(int32(16))%32)) | int32(192)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v411)
							v438 = v387
							v440 = v407
						} else {
							if base.Ui64(l1) <= base.Ui64(int64(1161999622361579519)) {
								v416 = v390 - int32(2113664)
								v431 = int32(base.Ui32(v416)>>(uint(int32(24))%32)) | int32(-32)
								v432 = v416
								v433 = v384 + int32(2)
							} else {
								v424 = v390 - int32(270549120)
								v426 = int32(base.Ui32(v424) >> (uint(int32(24)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 2, 1))) = uint8(v426)
								v431 = int32(240)
								v432 = v424
								v433 = v384 + int32(3)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 1))) = uint8(v431)
							v436 = int32(base.Ui32(v432) >> (uint(int32(16)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))) = uint8(v436)
							v438 = v433
							v440 = v432
						}
						v442 = int32(base.Ui32(v440) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 1, 1))) = uint8(v442)
						v448 = v440
						v449 = v438 + int32(2)
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 1))) = uint8(v448)
				v452 = v449 + int32(1)
				v453 = base.I32_wrap_i64(l1)
				if base.Ui32(v453) < base.Ui32(int32(128)) {
					v508 = v453
					v510 = v452
				} else {
					if base.Ui32(v453) <= base.Ui32(int32(16511)) {
						v458 = int32(128)
						v459 = v453 - v458
						v463 = int32(base.Ui32(v459)>>(uint(int32(8))%32)) | v458
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 1, 1))) = uint8(v463)
						v508 = v459
						v510 = v449 + int32(2)
					} else {
						if base.Ui32(v453) <= base.Ui32(int32(2113663)) {
							v470 = v453 - int32(16512)
							v474 = int32(base.Ui32(v470)>>(uint(int32(16))%32)) | int32(192)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v474)
							v501 = v470
							v502 = v452
						} else {
							if base.Ui32(v453) <= base.Ui32(int32(270549119)) {
								v481 = v453 - int32(2113664)
								v494 = v481
								v495 = v449 + int32(2)
								v496 = int32(base.Ui32(v481)>>(uint(int32(24))%32)) | int32(-32)
							} else {
								v487 = v453 - int32(270549120)
								v489 = int32(base.Ui32(v487) >> (uint(int32(24)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 2, 1))) = uint8(v489)
								v494 = v487
								v495 = v449 + int32(3)
								v496 = int32(240)
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 1))) = uint8(v496)
							v499 = int32(base.Ui32(v494) >> (uint(int32(16)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 1))) = uint8(v499)
							v501 = v494
							v502 = v495
						}
						v504 = int32(base.Ui32(v501) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 1, 1))) = uint8(v504)
						v508 = v501
						v510 = v502 + int32(2)
					}
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 1))) = uint8(v508)
				v517 = v510 + int32(1)
			} else {
				v517 = v387
			}
			if base.Ui32(v30) < base.Ui32(int32(128)) {
				v572 = v30
				v574 = v517
			} else {
				if base.Ui32(v30) <= base.Ui32(int32(16511)) {
					v522 = int32(128)
					v523 = v30 - v522
					v527 = int32(base.Ui32(v523)>>(uint(int32(8))%32)) | v522
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v527)
					v572 = v523
					v574 = v517 + int32(1)
				} else {
					if base.Ui32(v30) <= base.Ui32(int32(2113663)) {
						v534 = v30 - int32(16512)
						v538 = int32(base.Ui32(v534)>>(uint(int32(16))%32)) | int32(192)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v538)
						v565 = v534
						v566 = v517
					} else {
						if base.Ui32(v30) <= base.Ui32(int32(270549119)) {
							v545 = v30 - int32(2113664)
							v558 = v545
							v559 = v517 + int32(1)
							v560 = int32(base.Ui32(v545)>>(uint(int32(24))%32)) | int32(-32)
						} else {
							v551 = v30 - int32(270549120)
							v553 = int32(base.Ui32(v551) >> (uint(int32(24)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 1, 1))) = uint8(v553)
							v558 = v551
							v559 = v517 + int32(2)
							v560 = int32(240)
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))) = uint8(v560)
						v563 = int32(base.Ui32(v558) >> (uint(int32(16)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 1))) = uint8(v563)
						v565 = v558
						v566 = v559
					}
					v568 = int32(base.Ui32(v565) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 1, 1))) = uint8(v568)
					v572 = v565
					v574 = v566 + int32(2)
				}
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 1))) = uint8(v572)
			return v574 + int32(1)
		} else {
			v579 = v311 + v105
			v586 = v579 + l3 + (v105 ^ int32(-1)) | v34 | int32(64)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v586)
			return v579
		}
	}
}
