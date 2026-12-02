package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL16buf_page_encryptP11fil_space_tP10buf_page_tPhPP16buf_tmp_buffer_tPm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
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
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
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
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v274 int64
	_ = v274
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v291 int64
	_ = v291
	var v292 int32
	_ = v292
	var v294 int64
	_ = v294
	var v301 int64
	_ = v301
	var v304 int64
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int64
	_ = v312
	var v318 int32
	_ = v318
	var v321 int64
	_ = v321
	var v324 int64
	_ = v324
	var v325 int64
	_ = v325
	var v329 int32
	_ = v329
	var v331 int64
	_ = v331
	var v332 int64
	_ = v332
	var v334 int64
	_ = v334
	var v339 int64
	_ = v339
	var v346 int64
	_ = v346
	var v347 int64
	_ = v347
	var v352 int64
	_ = v352
	var v359 int64
	_ = v359
	var v360 int64
	_ = v360
	var v365 int64
	_ = v365
	var v372 int64
	_ = v372
	var v373 int64
	_ = v373
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v380 int64
	_ = v380
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v438 int32
	_ = v438
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v462 int32
	_ = v462
	var v468 int32
	_ = v468
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v492 int32
	_ = v492
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v509 int32
	_ = v509
	var v510 int64
	_ = v510
	var v511 int32
	_ = v511
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v556 int32
	_ = v556
	var v561 int32
	_ = v561
	var v567 int32
	_ = v567
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v584 int32
	_ = v584
	var v585 int64
	_ = v585
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v597 int64
	_ = v597
	var v598 int32
	_ = v598
	var v600 int64
	_ = v600
	var v607 int64
	_ = v607
	var v610 int64
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v618 int64
	_ = v618
	var v624 int32
	_ = v624
	var v627 int64
	_ = v627
	var v630 int64
	_ = v630
	var v631 int64
	_ = v631
	var v635 int32
	_ = v635
	var v637 int64
	_ = v637
	var v638 int64
	_ = v638
	var v640 int64
	_ = v640
	var v645 int64
	_ = v645
	var v652 int64
	_ = v652
	var v653 int64
	_ = v653
	var v658 int64
	_ = v658
	var v665 int64
	_ = v665
	var v666 int64
	_ = v666
	var v671 int64
	_ = v671
	var v678 int64
	_ = v678
	var v679 int64
	_ = v679
	var v681 int32
	_ = v681
	var v686 int64
	_ = v686
	var v691 int32
	_ = v691
	var v697 int32
	_ = v697
	var v717 int32
	_ = v717
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v724 int64
	_ = v724
	var v726 int32
	_ = v726
	var v727, v727__h uint64
	_, _ = v727, v727__h
	var v730 int32
	_ = v730
	var v737 int32
	_ = v737
	var v741 int32
	_ = v741
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v748 int32
	_ = v748
	var v750 int32
	_ = v750
	var v756 int64
	_ = v756
	var v757 int32
	_ = v757
	var v761 int32
	_ = v761
	var v764 int32
	_ = v764
	var v767 int32
	_ = v767
	var v770 int32
	_ = v770
	var v773 int64
	_ = v773
	var v774 int32
	_ = v774
	var v776 int64
	_ = v776
	var v783 int64
	_ = v783
	var v786 int64
	_ = v786
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v794 int64
	_ = v794
	var v800 int32
	_ = v800
	var v803 int64
	_ = v803
	var v806 int64
	_ = v806
	var v807 int64
	_ = v807
	var v811 int32
	_ = v811
	var v813 int64
	_ = v813
	var v814 int64
	_ = v814
	var v816 int64
	_ = v816
	var v821 int64
	_ = v821
	var v828 int64
	_ = v828
	var v829 int64
	_ = v829
	var v834 int64
	_ = v834
	var v841 int64
	_ = v841
	var v842 int64
	_ = v842
	var v847 int64
	_ = v847
	var v854 int64
	_ = v854
	var v855 int64
	_ = v855
	var v857 int32
	_ = v857
	var v861 int32
	_ = v861
	var v862 int64
	_ = v862
	var v865 int32
	_ = v865
	var v870 int32
	_ = v870
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v878 int32
	_ = v878
	var v881 int32
	_ = v881
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v898 int32
	_ = v898
	var v902 int32
	_ = v902
	var v904 int32
	_ = v904
	var v908 int32
	_ = v908
	var v910 int32
	_ = v910
	var v915 int32
	_ = v915
	var v920 int32
	_ = v920
	var v926 int32
	_ = v926
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v939 int32
	_ = v939
	var v944 int32
	_ = v944
	var v950 int32
	_ = v950
	var v956 int32
	_ = v956
	var v958 int32
	_ = v958
	var v963 int32
	_ = v963
	var v968 int32
	_ = v968
	var v974 int32
	_ = v974
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v985 int32
	_ = v985
	var v991 int32
	_ = v991
	var v992 int64
	_ = v992
	var v993 int32
	_ = v993
	var v999 int32
	_ = v999
	var v1001 int32
	_ = v1001
	var v1003 int32
	_ = v1003
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1017 int32
	_ = v1017
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1025 int32
	_ = v1025
	var v1027 int32
	_ = v1027
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1038 int32
	_ = v1038
	var v1043 int32
	_ = v1043
	var v1049 int32
	_ = v1049
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1066 int32
	_ = v1066
	var v1067 int64
	_ = v1067
	var v1073 int32
	_ = v1073
	var v1076 int32
	_ = v1076
	var v1079 int64
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1082 int64
	_ = v1082
	var v1089 int64
	_ = v1089
	var v1092 int64
	_ = v1092
	var v1093 int32
	_ = v1093
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1100 int64
	_ = v1100
	var v1106 int32
	_ = v1106
	var v1109 int64
	_ = v1109
	var v1112 int64
	_ = v1112
	var v1113 int64
	_ = v1113
	var v1117 int32
	_ = v1117
	var v1119 int64
	_ = v1119
	var v1120 int64
	_ = v1120
	var v1122 int64
	_ = v1122
	var v1127 int64
	_ = v1127
	var v1134 int64
	_ = v1134
	var v1135 int64
	_ = v1135
	var v1140 int64
	_ = v1140
	var v1147 int64
	_ = v1147
	var v1148 int64
	_ = v1148
	var v1153 int64
	_ = v1153
	var v1160 int64
	_ = v1160
	var v1161 int64
	_ = v1161
	var v1163 int32
	_ = v1163
	var v1168 int64
	_ = v1168
	var v1173 int32
	_ = v1173
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1181 int32
	_ = v1181
	var v1201 int32
	_ = v1201
	var v1208 int32
	_ = v1208
	var v1215 int32
	_ = v1215
	var v1217 int32
	_ = v1217
	var v1221 int32
	_ = v1221
	var v1224 int32
	_ = v1224
	var v1236 int32
	_ = v1236
	var v1240 int32
	_ = v1240
	v6 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = base.I32_wrap_i64(l1)
	switch v19 {
	case 0:
		v1240 = l2
		goto L2
	default:
		goto L3
	case 5:
		goto L4
	}
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	m.G0 = v17 + int32(16)
	return v1240
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v22 == int32(-2) {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	if base.Ui64(l1) < base.Ui64(int64(4294967296)) {
		v1240 = l2
		goto L2
	} else {
		goto L5
	}
L5:
	;
	goto L3
L6:
	;
	if v87 != 0 {
		goto L22
	} else {
		goto L23
	}
L7:
	;
	if v75 != 0 {
		goto L18
	} else {
		goto L19
	}
L8:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 1))))
	v29 = int32(base.Ui32(v25&int32(16)) >> (uint(int32(4)) % 32))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742800, 0, 1))))
	if v31 == int32(0) {
		v74 = v6
		v75 = v29
		goto L7
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v35 = int32(0)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v36 == v35 {
		v53 = v35
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v86 = v6
	v87 = v29
	v88 = int32(1)
	goto L6
L12:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v57 = int32(16)
	v62 = int32(base.Ui32(v54&v57) >> (uint(int32(4)) % 32))
	v65 = int32(0)
	v68 = int32(base.Ui32(v54&int32(65536))>>(uint(v57)%32)) | v62&base.B2i32(v54&int32(224) != v65)
	if v53 == v65 {
		v74 = v68
		v75 = v62
		goto L7
	} else {
		goto L16
	}
L13:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 96, 4)))
	if v40 == int32(2) {
		v53 = int32(0)
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v43 = int32(0)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 84, 4)))
	if v44 == v43 {
		v53 = v43
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586848, 0, 4)))
	v53 = base.B2i32(v40|v48 != int32(0))
	goto L12
L16:
	;
	v86 = v68
	v87 = v62
	v88 = int32(1)
	goto L6
L17:
	;
	if v74 == int32(0) {
		v1240 = l2
		goto L2
	} else {
		goto L21
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	goto L17
L19:
	;
	goto L20
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 26, 8))) = int64(0)
	goto L17
L21:
	;
	v86 = int32(1)
	v87 = v75
	v88 = int32(0)
	goto L6
L22:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v90-int32(8))), 0, 4))) = v94
	goto L24
L23:
	;
	goto L24
L24:
	;
	v97 = F__ZN10buf_pool_t8io_buf_t7reserveEb(m, int32(1))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	return int32(0)
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v97
	goto L29
L27:
	;
	v1236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1236)), 12, 4))) = v1224
	v1240 = v1224
	goto L2
L28:
	;
	v1208 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750+v126)), 0, 4))) = int32(base.Ui32((v1173^base.I32_rotr(v1173, int32(16)))&int32(-16711936))>>(uint(v1208)%32)) ^ base.I32_rotr(v1173, v1208)
	v1215 = int32(1)
	v1217 = base.AtomicRmwAdd32(m, int32(41024), int32(27619200), v1215)
	v1221 = base.AtomicRmwAdd32(m, int32(27717632), int32(0), v1215)
	v1224 = v126
	goto L27
L29:
	;
	if v97 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v1201 = m.ExcPending
	if v1201 != 0 {
		goto L25
	} else {
		goto L192
	}
L32:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8443973), int32(8701699), int32(697))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L31
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	goto L38
L35:
	;
	goto L1
L36:
	;
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v717 == int32(-2) {
		goto L138
	} else {
		goto L139
	}
L37:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v185 == int32(0) {
		v227 = int32(512)
		goto L67
	} else {
		goto L68
	}
L38:
	;
	goto L43
L39:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	if v163 != 0 {
		goto L64
	} else {
		goto L65
	}
L40:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L31
	} else {
		goto L63
	}
L41:
	;
	v163 = F___wrap_posix_memalign(m, v17+int32(12), v159, v160)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L40
	} else {
		goto L62
	}
L42:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
	v155 = m.T0[v154].(func(*base.Module, int32) int32)(m, v132)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L40
	} else {
		goto L61
	}
L43:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	if v109 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L40
	} else {
		goto L60
	}
L46:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8608998), int32(8595136), int32(441))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L45
	} else {
		goto L59
	}
L47:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v116 = F___wrap_posix_memalign(m, v17+int32(8), v115, v115)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L45
	} else {
		goto L50
	}
L48:
	;
	v126 = v109
	v127 = v97
	goto L49
L49:
	;
	if v86 == int32(0) {
		goto L36
	} else {
		goto L55
	}
L50:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v116 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v120 = int32(0)
	goto L53
L52:
	;
	v120 = v119
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4))) = v120
	if v120 == int32(0) {
		goto L46
	} else {
		goto L54
	}
L54:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	v126 = v125
	v127 = v124
	goto L49
L55:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 4)))
	if v130 != 0 {
		v181 = v130
		goto L37
	} else {
		goto L56
	}
L56:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18620192, 0, 4)))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 1))))
	if v136 != 0 {
		v159 = v132
		v160 = int32(131072)
		goto L41
	} else {
		goto L57
	}
L57:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18620256, 0, 4)))
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 1))))
	if v139 == int32(1) {
		goto L42
	} else {
		goto L58
	}
L58:
	;
	v159 = v132
	v160 = v132
	goto L41
L59:
	;
	goto L1
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L61:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v159 = v158
	v160 = v155
	goto L41
L62:
	;
	goto L39
L63:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L64:
	;
	v177 = int32(0)
	goto L66
L65:
	;
	v177 = v176
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 4))) = v177
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4)))
	v181 = v180
	goto L37
L67:
	;
	v228 = F__Z17fil_page_compressPKhPhjmb(m, l2, v181, v183, v227, v88)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L31
	} else {
		goto L78
	}
L68:
	;
	v194 = v185
	v196 = v19
	goto L69
L69:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 16, 4)))
	if base.Ui32(v202) <= base.Ui32(v196) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 36, 4)))
	if base.Ui32(int32(4096)) < base.Ui32(v209) {
		goto L75
	} else {
		goto L76
	}
L71:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 32, 4)))
	if v205 != 0 {
		v194 = v205
		v196 = v196 - v202
		goto L69
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	goto L70
L74:
	;
	goto L73
L75:
	;
	v212 = int32(512)
	goto L77
L76:
	;
	v212 = v209
	goto L77
L77:
	;
	v227 = v212
	goto L67
L78:
	;
	if v228 == int32(0) {
		goto L36
	} else {
		goto L79
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v228
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v87 == int32(0) {
		v253 = v228
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v254 = v234 - v253
	if v254 != 0 {
		goto L86
	} else {
		goto L87
	}
L81:
	;
	v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 24, 2))))
	v238 = int32(8)
	v243 = base.I32_extend16_s(v237<<(uint(v238)%32) | int32(base.Ui32(v237)>>(uint(v238)%32)))
	if int32(0) <= v243 {
		v253 = v234
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v249 = v243 & int32(32767) << (uint(int32(8)) % 32)
	if base.Ui32(v249) < base.Ui32(v234) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v251 = v249
	goto L85
L84:
	;
	v251 = v234
	goto L85
L85:
	;
	v253 = v251
	goto L80
L86:
	;
	base.MemoryFill(m, v253+v181, int32(0), v254)
	goto L88
L87:
	;
	goto L88
L88:
	;
	if v88 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v258 = F__Z17fil_space_encryptPK11fil_space_tmPhS2_(m, l0, v19, v181, v126)
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L31
	} else {
		goto L92
	}
L90:
	;
	v260 = v181
	goto L91
L91:
	;
	if v87 == int32(0) {
		v1224 = v260
		goto L27
	} else {
		goto L93
	}
L92:
	;
	v260 = v258
	goto L91
L93:
	;
	v264 = int32(4)
	v274 = base.I64_extend_i32_u(int32(-1))
	v275 = v260 + (v253 - v264)
	v279 = (v260 + int32(15)) & int32(-16)
	if base.Ui32(v275) < base.Ui32(v279) {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	v697 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260+v253-v264)), 0, 4))) = int32(base.Ui32((base.I32_rotr(v691, int32(16))^v691)&int32(-16711936))>>(uint(v697)%32)) ^ base.I32_rotr(v691, v697)
	v1224 = v260
	goto L27
L95:
	;
	v383 = v275 - v379
	if int32(16) <= v383 {
		goto L113
	} else {
		goto L114
	}
L96:
	;
	v379 = v260
	v380 = v274
	goto L95
L97:
	;
	goto L98
L98:
	;
	if v260 == v279 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v379 = v260
	v380 = v274
	goto L95
L100:
	;
	goto L101
L101:
	;
	v282 = int32(0)
	v285 = (v282 - v260) & int32(3)
	if v285 == v282 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v260-v279) {
		v379 = v279
		v380 = v312
		goto L95
	} else {
		goto L109
	}
L103:
	;
	v309 = v260
	v312 = v274
	goto L102
L104:
	;
	goto L105
L105:
	;
	v288 = v260
	v291 = v274
	v292 = v285
	goto L106
L106:
	;
	v294 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 1))))
	v301 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v294^v291&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v304 = v301 ^ int64(base.Ui64(v291)>>(uint(int64(8))%64))
	v305 = int32(1)
	v306 = v288 + v305
	v308 = v292 - v305
	if v308 != 0 {
		v288 = v306
		v291 = v304
		v292 = v308
		goto L106
	} else {
		goto L108
	}
L107:
	;
	v309 = v306
	v312 = v304
	goto L102
L108:
	;
	goto L107
L109:
	;
	v318 = v309
	v321 = v312
	goto L110
L110:
	;
	v324 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 1))))
	v325 = int64(255)
	v329 = int32(2)
	v331 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v324^v321&v325)<<(uint(v329)%32))), 16320896, 4))))
	v332 = int64(8)
	v334 = v331 ^ int64(base.Ui64(v321)>>(uint(v332)%64))
	v339 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318+int32(1))), 0, 1))))
	v346 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v339^v334&v325)<<(uint(v329)%32))), 16320896, 4))))
	v347 = int64(base.Ui64(v334)>>(uint(v332)%64)) ^ v346
	v352 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318+v329)), 0, 1))))
	v359 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v352^v347&v325)<<(uint(v329)%32))), 16320896, 4))))
	v360 = int64(base.Ui64(v347)>>(uint(v332)%64)) ^ v359
	v365 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318+int32(3))), 0, 1))))
	v372 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v365^v360&v325)<<(uint(v329)%32))), 16320896, 4))))
	v373 = int64(base.Ui64(v360)>>(uint(v332)%64)) ^ v372
	v375 = v318 + int32(4)
	if v375 != v279 {
		v318 = v375
		v321 = v373
		goto L110
	} else {
		goto L112
	}
L111:
	;
	v379 = v279
	v380 = v373
	goto L95
L112:
	;
	goto L111
L113:
	;
	v388 = base.I32_wrap_i64(v380)
	v390 = v379
	v392 = v275 - v379
	goto L116
L114:
	;
	v509 = v379
	v510 = v380
	v511 = v383
	goto L115
L115:
	;
	if int32(8) <= v511 {
		goto L119
	} else {
		goto L120
	}
L116:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(12))), 0, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(8))), 0, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+int32(4))), 0, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4)))
	v404 = v403 ^ v388
	v405 = int32(6)
	v407 = int32(1020)
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v404)>>(uint(v405)%32))&v407)), 16322944, 4)))
	v410 = int32(255)
	v412 = int32(2)
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404&v410<<(uint(v412)%32))), 16321920, 4)))
	v416 = int32(14)
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v404)>>(uint(v416)%32))&v407)), 16323968, 4)))
	v422 = int32(22)
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v404)>>(uint(v422)%32))&v407)), 16320896, 4)))
	v428 = v402 ^ (v409 ^ v414 ^ v420 ^ v426)
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v428)>>(uint(v405)%32))&v407)), 16322944, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428&v410<<(uint(v412)%32))), 16321920, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v428)>>(uint(v416)%32))&v407)), 16323968, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v428)>>(uint(v422)%32))&v407)), 16320896, 4)))
	v452 = v399 ^ (v433 ^ v438 ^ v444 ^ v450)
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v452)>>(uint(v405)%32))&v407)), 16322944, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452&v410<<(uint(v412)%32))), 16321920, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v452)>>(uint(v416)%32))&v407)), 16323968, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v452)>>(uint(v422)%32))&v407)), 16320896, 4)))
	v476 = v396 ^ (v457 ^ v462 ^ v468 ^ v474)
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v476)>>(uint(v405)%32))&v407)), 16322944, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476&v410<<(uint(v412)%32))), 16321920, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v476)>>(uint(v416)%32))&v407)), 16323968, 4)))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v476)>>(uint(v422)%32))&v407)), 16320896, 4)))
	v499 = v481 ^ v486 ^ v492 ^ v498
	v500 = int32(16)
	v501 = v390 + v500
	v503 = v392 - v500
	if int32(15) < v503 {
		v388 = v499
		v390 = v501
		v392 = v503
		goto L116
	} else {
		goto L118
	}
L117:
	;
	v509 = v501
	v510 = base.I64_extend_i32_u(v499)
	v511 = v503
	goto L115
L118:
	;
	goto L117
L119:
	;
	v517 = base.I32_wrap_i64(v510)
	v519 = v509
	v521 = v275 - v509
	goto L122
L120:
	;
	v584 = v509
	v585 = v510
	goto L121
L121:
	;
	if v584 == v275 {
		v686 = v585
		goto L125
	} else {
		goto L126
	}
L122:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519+int32(4))), 0, 4)))
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 0, 4)))
	v527 = v526 ^ v517
	v528 = int32(6)
	v530 = int32(1020)
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v527)>>(uint(v528)%32))&v530)), 16322944, 4)))
	v533 = int32(255)
	v535 = int32(2)
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527&v533<<(uint(v535)%32))), 16321920, 4)))
	v539 = int32(14)
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v527)>>(uint(v539)%32))&v530)), 16323968, 4)))
	v545 = int32(22)
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v527)>>(uint(v545)%32))&v530)), 16320896, 4)))
	v551 = v525 ^ (v532 ^ v537 ^ v543 ^ v549)
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v551)>>(uint(v528)%32))&v530)), 16322944, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551&v533<<(uint(v535)%32))), 16321920, 4)))
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v551)>>(uint(v539)%32))&v530)), 16323968, 4)))
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v551)>>(uint(v545)%32))&v530)), 16320896, 4)))
	v574 = v556 ^ v561 ^ v567 ^ v573
	v575 = int32(8)
	v576 = v519 + v575
	v578 = v521 - v575
	if int32(7) < v578 {
		v517 = v574
		v519 = v576
		v521 = v578
		goto L122
	} else {
		goto L124
	}
L123:
	;
	v584 = v576
	v585 = base.I64_extend_i32_u(v574)
	goto L121
L124:
	;
	goto L123
L125:
	;
	v691 = base.I32_wrap_i64(v686) ^ int32(-1)
	goto L94
L126:
	;
	v591 = (v275 - v584) & int32(3)
	if v591 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v584-v275) {
		v686 = v618
		goto L125
	} else {
		goto L134
	}
L128:
	;
	v615 = v584
	v618 = v585
	goto L127
L129:
	;
	goto L130
L130:
	;
	v594 = v584
	v597 = v585
	v598 = v591
	goto L131
L131:
	;
	v600 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 1))))
	v607 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v600^v597&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v610 = v607 ^ int64(base.Ui64(v597)>>(uint(int64(8))%64))
	v611 = int32(1)
	v612 = v594 + v611
	v614 = v598 - v611
	if v614 != 0 {
		v594 = v612
		v597 = v610
		v598 = v614
		goto L131
	} else {
		goto L133
	}
L132:
	;
	v615 = v612
	v618 = v610
	goto L127
L133:
	;
	goto L132
L134:
	;
	v624 = v615
	v627 = v618
	goto L135
L135:
	;
	v630 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 0, 1))))
	v631 = int64(255)
	v635 = int32(2)
	v637 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v630^v627&v631)<<(uint(v635)%32))), 16320896, 4))))
	v638 = int64(8)
	v640 = v637 ^ int64(base.Ui64(v627)>>(uint(v638)%64))
	v645 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624+int32(1))), 0, 1))))
	v652 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v645^v640&v631)<<(uint(v635)%32))), 16320896, 4))))
	v653 = int64(base.Ui64(v640)>>(uint(v638)%64)) ^ v652
	v658 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624+v635)), 0, 1))))
	v665 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v658^v653&v631)<<(uint(v635)%32))), 16320896, 4))))
	v666 = int64(base.Ui64(v653)>>(uint(v638)%64)) ^ v665
	v671 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624+int32(3))), 0, 1))))
	v678 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v671^v666&v631)<<(uint(v635)%32))), 16320896, 4))))
	v679 = int64(base.Ui64(v666)>>(uint(v638)%64)) ^ v678
	v681 = v624 + int32(4)
	if v681 != v275 {
		v624 = v681
		v627 = v679
		goto L135
	} else {
		goto L137
	}
L136:
	;
	v686 = v679
	goto L125
L137:
	;
	goto L136
L138:
	;
	v721 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v722 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 24, 2))) = uint16(v722)
	v724 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 8))) = v724
	v726 = int32(0)
	base.Simd_p_fx0(m, l2, v126)
	goto L141
L139:
	;
	goto L140
L140:
	;
	v1180 = F__Z17fil_space_encryptPK11fil_space_tmPhS2_(m, l0, v19, l2, v126)
	mBase = m.M
	v1181 = m.ExcPending
	if v1181 != 0 {
		goto L31
	} else {
		goto L191
	}
L141:
	;
	v730 = int32(26)
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v741 = F__Z21log_tmp_block_encryptPKhmPhyb(m, l2+v730, v721-int32(30), v126+v730, base.I64_extend_i32_u(v737*v19), int32(1))
	mBase = m.M
	v742 = m.ExcPending
	if v742 != 0 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v1179 = m.ExcPending
	if v1179 != 0 {
		goto L31
	} else {
		goto L190
	}
L144:
	;
	v743 = int32(0)
	if v741 == v743 {
		v1224 = v743
		goto L27
	} else {
		goto L145
	}
L145:
	;
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v750 = v748 - int32(4)
	v756 = base.I64_extend_i32_u(int32(-1))
	v757 = v126 + v750
	v761 = (v126 + int32(15)) & int32(-16)
	if base.Ui32(v757) < base.Ui32(v761) {
		goto L148
	} else {
		goto L149
	}
L146:
	;
	goto L28
L147:
	;
	v865 = v757 - v861
	if int32(16) <= v865 {
		goto L165
	} else {
		goto L166
	}
L148:
	;
	v861 = v126
	v862 = v756
	goto L147
L149:
	;
	goto L150
L150:
	;
	if v126 == v761 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v861 = v126
	v862 = v756
	goto L147
L152:
	;
	goto L153
L153:
	;
	v764 = int32(0)
	v767 = (v764 - v126) & int32(3)
	if v767 == v764 {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v126-v761) {
		v861 = v761
		v862 = v794
		goto L147
	} else {
		goto L161
	}
L155:
	;
	v791 = v126
	v794 = v756
	goto L154
L156:
	;
	goto L157
L157:
	;
	v770 = v126
	v773 = v756
	v774 = v767
	goto L158
L158:
	;
	v776 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 0, 1))))
	v783 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v776^v773&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v786 = v783 ^ int64(base.Ui64(v773)>>(uint(int64(8))%64))
	v787 = int32(1)
	v788 = v770 + v787
	v790 = v774 - v787
	if v790 != 0 {
		v770 = v788
		v773 = v786
		v774 = v790
		goto L158
	} else {
		goto L160
	}
L159:
	;
	v791 = v788
	v794 = v786
	goto L154
L160:
	;
	goto L159
L161:
	;
	v800 = v791
	v803 = v794
	goto L162
L162:
	;
	v806 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800)), 0, 1))))
	v807 = int64(255)
	v811 = int32(2)
	v813 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v806^v803&v807)<<(uint(v811)%32))), 16320896, 4))))
	v814 = int64(8)
	v816 = v813 ^ int64(base.Ui64(v803)>>(uint(v814)%64))
	v821 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800+int32(1))), 0, 1))))
	v828 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v821^v816&v807)<<(uint(v811)%32))), 16320896, 4))))
	v829 = int64(base.Ui64(v816)>>(uint(v814)%64)) ^ v828
	v834 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800+v811)), 0, 1))))
	v841 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v834^v829&v807)<<(uint(v811)%32))), 16320896, 4))))
	v842 = int64(base.Ui64(v829)>>(uint(v814)%64)) ^ v841
	v847 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v800+int32(3))), 0, 1))))
	v854 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v847^v842&v807)<<(uint(v811)%32))), 16320896, 4))))
	v855 = int64(base.Ui64(v842)>>(uint(v814)%64)) ^ v854
	v857 = v800 + int32(4)
	if v857 != v761 {
		v800 = v857
		v803 = v855
		goto L162
	} else {
		goto L164
	}
L163:
	;
	v861 = v761
	v862 = v855
	goto L147
L164:
	;
	goto L163
L165:
	;
	v870 = base.I32_wrap_i64(v862)
	v872 = v861
	v874 = v757 - v861
	goto L168
L166:
	;
	v991 = v861
	v992 = v862
	v993 = v865
	goto L167
L167:
	;
	if int32(8) <= v993 {
		goto L171
	} else {
		goto L172
	}
L168:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872+int32(12))), 0, 4)))
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872+int32(8))), 0, 4)))
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872+int32(4))), 0, 4)))
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 0, 4)))
	v886 = v885 ^ v870
	v887 = int32(6)
	v889 = int32(1020)
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v886)>>(uint(v887)%32))&v889)), 16322944, 4)))
	v892 = int32(255)
	v894 = int32(2)
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886&v892<<(uint(v894)%32))), 16321920, 4)))
	v898 = int32(14)
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v886)>>(uint(v898)%32))&v889)), 16323968, 4)))
	v904 = int32(22)
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v886)>>(uint(v904)%32))&v889)), 16320896, 4)))
	v910 = v884 ^ (v891 ^ v896 ^ v902 ^ v908)
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v910)>>(uint(v887)%32))&v889)), 16322944, 4)))
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910&v892<<(uint(v894)%32))), 16321920, 4)))
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v910)>>(uint(v898)%32))&v889)), 16323968, 4)))
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v910)>>(uint(v904)%32))&v889)), 16320896, 4)))
	v934 = v881 ^ (v915 ^ v920 ^ v926 ^ v932)
	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v934)>>(uint(v887)%32))&v889)), 16322944, 4)))
	v944 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v934&v892<<(uint(v894)%32))), 16321920, 4)))
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v934)>>(uint(v898)%32))&v889)), 16323968, 4)))
	v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v934)>>(uint(v904)%32))&v889)), 16320896, 4)))
	v958 = v878 ^ (v939 ^ v944 ^ v950 ^ v956)
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v958)>>(uint(v887)%32))&v889)), 16322944, 4)))
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v958&v892<<(uint(v894)%32))), 16321920, 4)))
	v974 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v958)>>(uint(v898)%32))&v889)), 16323968, 4)))
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v958)>>(uint(v904)%32))&v889)), 16320896, 4)))
	v981 = v963 ^ v968 ^ v974 ^ v980
	v982 = int32(16)
	v983 = v872 + v982
	v985 = v874 - v982
	if int32(15) < v985 {
		v870 = v981
		v872 = v983
		v874 = v985
		goto L168
	} else {
		goto L170
	}
L169:
	;
	v991 = v983
	v992 = base.I64_extend_i32_u(v981)
	v993 = v985
	goto L167
L170:
	;
	goto L169
L171:
	;
	v999 = base.I32_wrap_i64(v992)
	v1001 = v991
	v1003 = v757 - v991
	goto L174
L172:
	;
	v1066 = v991
	v1067 = v992
	goto L173
L173:
	;
	if v1066 == v757 {
		v1168 = v1067
		goto L177
	} else {
		goto L178
	}
L174:
	;
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001+int32(4))), 0, 4)))
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1001)), 0, 4)))
	v1009 = v1008 ^ v999
	v1010 = int32(6)
	v1012 = int32(1020)
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1009)>>(uint(v1010)%32))&v1012)), 16322944, 4)))
	v1015 = int32(255)
	v1017 = int32(2)
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1009&v1015<<(uint(v1017)%32))), 16321920, 4)))
	v1021 = int32(14)
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1009)>>(uint(v1021)%32))&v1012)), 16323968, 4)))
	v1027 = int32(22)
	v1031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1009)>>(uint(v1027)%32))&v1012)), 16320896, 4)))
	v1033 = v1007 ^ (v1014 ^ v1019 ^ v1025 ^ v1031)
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1033)>>(uint(v1010)%32))&v1012)), 16322944, 4)))
	v1043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033&v1015<<(uint(v1017)%32))), 16321920, 4)))
	v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1033)>>(uint(v1021)%32))&v1012)), 16323968, 4)))
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v1033)>>(uint(v1027)%32))&v1012)), 16320896, 4)))
	v1056 = v1038 ^ v1043 ^ v1049 ^ v1055
	v1057 = int32(8)
	v1058 = v1001 + v1057
	v1060 = v1003 - v1057
	if int32(7) < v1060 {
		v999 = v1056
		v1001 = v1058
		v1003 = v1060
		goto L174
	} else {
		goto L176
	}
L175:
	;
	v1066 = v1058
	v1067 = base.I64_extend_i32_u(v1056)
	goto L173
L176:
	;
	goto L175
L177:
	;
	v1173 = base.I32_wrap_i64(v1168) ^ int32(-1)
	goto L146
L178:
	;
	v1073 = (v757 - v1066) & int32(3)
	if v1073 == int32(0) {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v1066-v757) {
		v1168 = v1100
		goto L177
	} else {
		goto L186
	}
L180:
	;
	v1097 = v1066
	v1100 = v1067
	goto L179
L181:
	;
	goto L182
L182:
	;
	v1076 = v1066
	v1079 = v1067
	v1080 = v1073
	goto L183
L183:
	;
	v1082 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 0, 1))))
	v1089 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1082^v1079&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v1092 = v1089 ^ int64(base.Ui64(v1079)>>(uint(int64(8))%64))
	v1093 = int32(1)
	v1094 = v1076 + v1093
	v1096 = v1080 - v1093
	if v1096 != 0 {
		v1076 = v1094
		v1079 = v1092
		v1080 = v1096
		goto L183
	} else {
		goto L185
	}
L184:
	;
	v1097 = v1094
	v1100 = v1092
	goto L179
L185:
	;
	goto L184
L186:
	;
	v1106 = v1097
	v1109 = v1100
	goto L187
L187:
	;
	v1112 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1106)), 0, 1))))
	v1113 = int64(255)
	v1117 = int32(2)
	v1119 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1112^v1109&v1113)<<(uint(v1117)%32))), 16320896, 4))))
	v1120 = int64(8)
	v1122 = v1119 ^ int64(base.Ui64(v1109)>>(uint(v1120)%64))
	v1127 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1106+int32(1))), 0, 1))))
	v1134 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1127^v1122&v1113)<<(uint(v1117)%32))), 16320896, 4))))
	v1135 = int64(base.Ui64(v1122)>>(uint(v1120)%64)) ^ v1134
	v1140 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1106+v1117)), 0, 1))))
	v1147 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1140^v1135&v1113)<<(uint(v1117)%32))), 16320896, 4))))
	v1148 = int64(base.Ui64(v1135)>>(uint(v1120)%64)) ^ v1147
	v1153 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1106+int32(3))), 0, 1))))
	v1160 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v1153^v1148&v1113)<<(uint(v1117)%32))), 16320896, 4))))
	v1161 = int64(base.Ui64(v1148)>>(uint(v1120)%64)) ^ v1160
	v1163 = v1106 + int32(4)
	if v1163 != v757 {
		v1106 = v1163
		v1109 = v1161
		goto L187
	} else {
		goto L189
	}
L188:
	;
	v1168 = v1161
	goto L177
L189:
	;
	goto L188
L190:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L191:
	;
	v1224 = v1180
	goto L27
L192:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL16check_ftb_syntaxP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v51 int32
	_ = v51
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
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v14 = int32(1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 84, 4)))
	if v15 != v14 {
		v105 = v14
		goto L4
	} else {
		goto L5
	}
L3:
	;
	return base.B2i32(v112 != int32(0))
L4:
	;
	v112 = v105
	goto L3
L5:
	;
	if v4 == int32(0) {
		v105 = v14
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v5 != int32(14) {
		v105 = v14
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
	if v22 != int32(32) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1, 1))))
	if v25 != int32(32) {
		v105 = v14
		goto L4
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v30 = int32(0)
	goto L12
L11:
	;
	goto L10
L12:
	;
	v35 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v30)), 0, 1))))
	if v35 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v105 = int32(0)
	goto L4
L14:
	;
	v112 = int32(1)
	goto L3
L15:
	;
	goto L16
L16:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4)))
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v35)), 1, 1))))
	if v41&int32(7) != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v112 = int32(1)
	goto L3
L18:
	;
	goto L19
L19:
	;
	switch v30 {
	case 0:
		goto L20
	default:
		goto L22
	case 11:
		goto L21
	}
L20:
	;
	v99 = v30 + int32(1)
	if v99 != int32(15) {
		v30 = v99
		goto L12
	} else {
		goto L57
	}
L21:
	;
	v61 = v35 & int32(255)
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 1))))
	if v61 == v62 {
		goto L29
	} else {
		goto L30
	}
L22:
	;
	v51 = int32(0)
	goto L23
L23:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4+v51)), 0, 1))))
	if v54 == v35&int32(255) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L20
L25:
	;
	v112 = int32(1)
	goto L3
L26:
	;
	goto L27
L27:
	;
	v58 = v51 + int32(1)
	if v30 != v58 {
		v51 = v58
		goto L23
	} else {
		goto L28
	}
L28:
	;
	goto L24
L29:
	;
	v112 = int32(1)
	goto L3
L30:
	;
	goto L31
L31:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1, 1))))
	if v65 == v61 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v112 = int32(1)
	goto L3
L33:
	;
	goto L34
L34:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 2, 1))))
	if v68 == v61 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v112 = int32(1)
	goto L3
L36:
	;
	goto L37
L37:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 3, 1))))
	if v71 == v61 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v112 = int32(1)
	goto L3
L39:
	;
	goto L40
L40:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 1))))
	if v74 == v61 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v112 = int32(1)
	goto L3
L42:
	;
	goto L43
L43:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 5, 1))))
	if v77 == v61 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v112 = int32(1)
	goto L3
L45:
	;
	goto L46
L46:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 6, 1))))
	if v80 == v61 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v112 = int32(1)
	goto L3
L48:
	;
	goto L49
L49:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 7, 1))))
	if v83 == v61 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v112 = int32(1)
	goto L3
L51:
	;
	goto L52
L52:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 1))))
	if v86 == v61 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v112 = int32(1)
	goto L3
L54:
	;
	goto L55
L55:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 9, 1))))
	if v61 != v89 {
		goto L20
	} else {
		goto L56
	}
L56:
	;
	v112 = int32(1)
	goto L3
L57:
	;
	goto L13
}
func F__ZL16create_spike_thdmb(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v63 int64
	_ = v63
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v69 int64
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v96 int64
	_ = v96
	var v100 int32
	_ = v100
	var v104 int64
	_ = v104
	var v107 int64
	_ = v107
	var v108 int64
	_ = v108
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v124 int64
	_ = v124
	var v131 int64
	_ = v131
	var v132 int64
	_ = v132
	var v133 int64
	_ = v133
	var v134 int64
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int64
	_ = v145
	var v150 int32
	_ = v150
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
	var v165 int32
	_ = v165
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v180 int64
	_ = v180
	var v181 int64
	_ = v181
	var v189 int64
	_ = v189
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v209 int64
	_ = v209
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v295 int32
	_ = v295
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	v8 = m.G0
	goto L1
L1:
	;
	v11 = F_my_malloc(m, int32(16552), int32(4120))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v11 != 0 {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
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
	goto L10
L8:
	;
	goto L9
L9:
	;
	F__Z15set_current_thdP3THD(m, v11)
	mBase = m.M
	v61 = F__my_thread_var(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7396, 4))) = v61
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 120, 8))) = v63
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7396, 4)))
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10320, 8)))
	if v66 == int64(0) {
		goto L25
	} else {
		goto L26
	}
L10:
	;
	v22 = F___pthread_mutex_lock(m, int32(27404492))
	mBase = m.M
	v23 = int32(27396184)
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396184, 0, 8)))
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18548088, 0, 8)))
	if v25 == v27-int64(1) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L9
L12:
	;
	v44 = int32(m.ExcTag)
	v45 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v8
	goto L18
L13:
	;
	F__ZL27recalculate_thread_id_rangePyS_(m)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	v35 = v25
	goto L15
L15:
	;
	v37 = v35 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396184, 0, 8))) = v37
	v40 = F___pthread_mutex_unlock(m, int32(27404492))
	mBase = m.M
	v41 = F__ZN3THDC2Eybb(m, v11, v37, l1)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L12
	} else {
		goto L17
	}
L16:
	;
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396184, 0, 8)))
	v35 = v34
	goto L15
L17:
	;
	goto L11
L18:
	;
	F_my_free(m, v11)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	{
		m.ExcTag = uint32(v44)
		m.ExcVals[0] = uint64(v45)
		m.ExcPending = 1
	}
	goto L5
L20:
	;
	m.ExcPending = 0
	m.G0 = v8
	F__ZSt9terminatev(m)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L5
	} else {
		goto L22
	}
L21:
	;
	goto L19
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L23:
	;
	F__Z9lex_startP3THD(m, v11)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L5
	} else {
		goto L31
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10328, 4))) = int32(0)
	v76 = F___pthread_self_internal(m)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10308, 4))) = v76
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519696, 0, 4)))
	F_my_get_stack_bounds(m, v11+int32(5428), v73+int32(108), v83)
	mBase = m.M
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 576, 4)))
	if v85 != 0 {
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10320, 8))) = v69
	v73 = v65
	goto L24
L26:
	;
	goto L27
L27:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 128, 8))) = v66
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7396, 4)))
	v73 = v72
	goto L24
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 660, 4))) = v11
	goto L30
L29:
	;
	goto L30
L30:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7396, 4)))
	F_thr_lock_info_init(m, v11+int32(5192), v89)
	mBase = m.M
	goto L23
L31:
	;
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2096, 8)))
	if v93 == int64(-1) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v96 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1904, 8))) = v96 | int64(512)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v100 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7404, 4))) = v100
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7164, 4))) = v100
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7424, 8)))
	if v104 != int64(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7420, 4))) = v165
	v174 = m.G0
	v175 = int32(16)
	v176 = v174 - v175
	m.G0 = v176
	v179 = F___clock_gettime(m, int32(1), v176)
	mBase = m.M
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 8)))
	v181 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 8, 4))))
	m.G0 = v176 + v175
	goto L52
L36:
	;
	v107 = int64(1000000)
	v108 = base.I64_div_u_s(v104, v107)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7416, 4))) = uint32(v108)
	v165 = base.I32_wrap_i64(v104 - v108*v107)
	goto L35
L37:
	;
	goto L38
L38:
	;
	v117 = m.G0
	v118 = int32(16)
	v119 = v117 - v118
	m.G0 = v119
	v122 = F___clock_gettime(m, int32(0), v119)
	mBase = m.M
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 8)))
	v124 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4))))
	m.G0 = v119 + v118
	v131 = base.I64_div_u_s(v124, int64(1000))
	v132 = v123*int64(1000000) + v131
	goto L39
L39:
	;
	v133 = int64(1000000)
	v134 = base.I64_div_u_s(v132, v133)
	v138 = base.I32_wrap_i64(v132 - v134*v133)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10664, 4)))
	v140 = base.I32_wrap_i64(v134)
	if v139 < v140 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7416, 4))) = v163
	v165 = v162
	goto L35
L41:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10668, 4)))
	if base.Ui32(v150) <= base.Ui32(int32(999998)) {
		goto L49
	} else {
		goto L50
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10668, 4))) = v138
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10664, 4))) = v140
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10656, 8))) = v132
	v162 = v138
	v163 = v140
	goto L40
L43:
	;
	if v140 == v139 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10668, 4)))
	if base.Ui32(v143) < base.Ui32(v138) {
		goto L42
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10656, 8)))
	if base.Ui64(v145) <= base.Ui64(v132) {
		goto L41
	} else {
		goto L48
	}
L47:
	;
	goto L46
L48:
	;
	goto L42
L49:
	;
	v154 = v150 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10668, 4))) = v154
	v162 = v154
	v163 = v139
	goto L40
L50:
	;
	goto L51
L51:
	;
	v156 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10668, 4))) = v156
	v160 = v139 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10664, 4))) = v160
	v162 = v156
	v163 = v160
	goto L40
L52:
	;
	v189 = base.I64_div_u_s(v181+v180*int64(1000000000), int64(1000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7448, 8))) = v189
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7456, 8))) = v189
	F__ZN3THD16init_for_queriesEv(m, v11)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L5
	} else {
		goto L53
	}
L53:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7192, 8))) = base.I64_extend_i32_u(l0) | int64(34359738368)
	v198 = m.G1
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(4))), 0, 4)))
	goto L54
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 10308, 4))) = v201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 560, 4))) = v11 + int32(556)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 552, 8))) = int64(0)
	v209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 100, 8))) = v209
	base.MemoryFill(m, v11+int32(576), int32(0), int32(620))
	v216 = int32(27400632)
	v219 = F___pthread_rwlock_trywrlock(m, v216)
	mBase = m.M
	if v219 != int32(10) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v285 = int32(27400616)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400616, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 4, 4))) = v11 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400616, 0, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v286
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v285
	v295 = int32(27400632)
	goto L81
L56:
	;
	goto L55
L57:
	;
	v224 = int32(-100)
	goto L58
L58:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	if v226 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	v239 = F___pthread_rwlock_trywrlock(m, v216)
	mBase = m.M
	if v239 != int32(10) {
		goto L56
	} else {
		goto L66
	}
L60:
	;
	goto L59
L61:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	if v229 != 0 {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v230 = base.AtomicFence(m)
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	if v231 == int32(0) {
		goto L60
	} else {
		goto L63
	}
L63:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	if v234 != 0 {
		goto L60
	} else {
		goto L64
	}
L64:
	;
	v235 = base.AtomicFence(m)
	v237 = v224 + int32(2)
	if v237 != 0 {
		v224 = v237
		goto L58
	} else {
		goto L65
	}
L65:
	;
	goto L60
L66:
	;
	goto L67
L67:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	if v245 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	goto L56
L69:
	;
	v279 = F___pthread_rwlock_trywrlock(m, v216)
	mBase = m.M
	if v279 == int32(10) {
		goto L67
	} else {
		goto L79
	}
L70:
	;
	goto L71
L71:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v255 = base.AtomicRmwCmpxchg32(m, v216, int32(4), v251, v251+int32(1))
	if v251 != v255 {
		goto L71
	} else {
		goto L73
	}
L72:
	;
	v258 = v245 | int32(-2147483648)
	v260 = base.AtomicRmwCmpxchg32(m, v216, int32(0), v245, v258)
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 8, 4)))
	v262 = F___timedwait(m, v216, v258)
	mBase = m.M
	goto L74
L73:
	;
	goto L72
L74:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v270 = base.AtomicRmwCmpxchg32(m, v216, int32(4), v266, v266-int32(1))
	if v266 != v270 {
		goto L74
	} else {
		goto L76
	}
L75:
	;
	if v262 == int32(0) {
		goto L69
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	if v262 != int32(27) {
		goto L56
	} else {
		goto L78
	}
L78:
	;
	goto L69
L79:
	;
	goto L68
L80:
	;
	v328 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7396, 4))) = v328
	v332 = v11 + int32(5244)
	v333 = F___pthread_mutex_lock(m, v332)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7396, 4))) = v328
	v336 = F___pthread_mutex_unlock(m, v332)
	mBase = m.M
	F__Z15set_current_thdP3THD(m, v328)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 660, 4))) = v328
	goto L93
L81:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 4, 4)))
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27400632, 0, 4)))
	v307 = int32(1)
	v311 = v306 & int32(2147483647)
	if v311 != v307 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	if v318 != 0 {
		goto L90
	} else {
		goto L91
	}
L83:
	;
	v314 = v306 - v307
	goto L85
L84:
	;
	v314 = int32(0)
	goto L85
L85:
	;
	if v311 != int32(2147483647) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v318 = v314
	goto L88
L87:
	;
	v318 = int32(0)
	goto L88
L88:
	;
	v320 = base.AtomicRmwCmpxchg32(m, v295, int32(0), v306, v318)
	if v320 != v306 {
		goto L81
	} else {
		goto L89
	}
L89:
	;
	goto L82
L90:
	;
	goto L80
L91:
	;
	v322 = int32(0)
	if base.B2i32(v305 == v322)&base.B2i32(v322 <= v306) != 0 {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	F___wasilibc_futex_wake_wasix(m, v295, v311)
	mBase = m.M
	goto L90
L93:
	;
	return v11
}
func F__ZL16do_expand_binaryPK10Copy_field(m *base.Module, l0 int32) {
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
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 444, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v4)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		if v9 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			base.MemoryCopy(m, v10, v11, v9)
		} else {
		}
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 104, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4)))
		m.T0[v20].(func(*base.Module, int32, int32, int32, int32))(m, v7, v13+v14, v16-v13, int32(0))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return
		} else {
			return
		}
	}
}
func F__ZL16do_varstring1_mbPK10Copy_field(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 444, 4)))
	v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v10)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v16 = int32(1)
		v17 = v15 + v16
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 88, 4)))
		v24 = base.I32_div_u_s(v20-v16, v23)
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 104, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 4)))
		v29 = m.T0[v28].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v13, v17, v17+v18, v24, v8+int32(4))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v17
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
			if base.Ui32(v18) <= base.Ui32(v32-v17) {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				v50 = v48 - v49
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v50)
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
				v54 = v52 - v53
				if v54 != 0 {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					base.MemoryCopy(m, v55+int32(1), v17, v54)
				} else {
				}
				m.G0 = v8 + int32(16)
				return
			} else {
				v35 = m.G1
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(372))), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 10364, 4)))
				if v39 < int32(2) {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					v50 = v48 - v49
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v50)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
					v54 = v52 - v53
					if v54 != 0 {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						base.MemoryCopy(m, v55+int32(1), v17, v54)
					} else {
					}
					m.G0 = v8 + int32(16)
					return
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
					F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m, v42, int32(1265), int32(0))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return
					} else {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v50 = v48 - v49
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v50)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
						v54 = v52 - v53
						if v54 != 0 {
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							base.MemoryCopy(m, v55+int32(1), v17, v54)
						} else {
						}
						m.G0 = v8 + int32(16)
						return
					}
				}
			}
		}
	}
}
func F__ZL16page_rec_is_lastPKhS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	v3 = int32(0)
	v11 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(2))), 0, 2))))
	v12 = int32(8)
	v18 = (v11<<(uint(v12)%32) | int32(base.Ui32(v11)>>(uint(v12)%32))) & int32(65535)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v24 = (v3 - v22) & l0
	v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 42, 1))))
	if v25 < v3 {
		if v11 == int32(0) {
			v54 = v3
		} else {
			v35 = (v22 - int32(1)) & (l0 + v18)
			v36 = int32(112)
			if base.Ui32(v35) < base.Ui32(v36) {
				v54 = v3
			} else {
				v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(40))), 0, 2))))
				v43 = int32(8)
				if base.Ui32(v35) <= base.Ui32((v42<<(uint(v43)%32)|int32(base.Ui32(v42)>>(uint(v43)%32)))&int32(65535)) {
					v51 = v35 + v24
				} else {
					v51 = int32(0)
				}
				v54 = v51
			}
		}
	} else {
		v35 = v18
		v36 = int32(116)
		if base.Ui32(v35) < base.Ui32(v36) {
			v54 = v3
		} else {
			v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(40))), 0, 2))))
			v43 = int32(8)
			if base.Ui32(v35) <= base.Ui32((v42<<(uint(v43)%32)|int32(base.Ui32(v42)>>(uint(v43)%32)))&int32(65535)) {
				v51 = v35 + v24
			} else {
				v51 = int32(0)
			}
			v54 = v51
		}
	}
	v58 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 42, 1))))
	if int32(0) <= v58 {
		v61 = int32(116)
	} else {
		v61 = int32(112)
	}
	return base.B2i32(v54 == l1+v61)
}
func F__ZL16push_string_listP3THDP4ListI4ItemER11String_listP6String(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v12 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__ZL11push_stringP3THDP4ListI4ItemEP6String(m, l0, l1, l3)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L3
	} else {
		goto L11
	}
L2:
	;
	v15 = F_strlen(m, v12)
	mBase = m.M
	v16 = F__ZN6String6appendEPKcm(m, l3, v12, v15)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	if v19 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v24 = v19
	v26 = v18
	goto L6
L6:
	;
	v28 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v28)
	v33 = F__ZN6String6appendEPKcm(m, l3, v9+int32(15), int32(1))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L3
	} else {
		goto L8
	}
L7:
	;
	goto L1
L8:
	;
	v35 = F_strlen(m, v24)
	mBase = m.M
	v36 = F__ZN6String6appendEPKcm(m, l3, v24, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L3
	} else {
		goto L9
	}
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	if v39 != 0 {
		v24 = v39
		v26 = v38
		goto L6
	} else {
		goto L10
	}
L10:
	;
	goto L7
L11:
	;
	m.G0 = v9 + int32(16)
	return
}
func F__ZL16row_log_apply_opP12dict_index_tP15row_merge_dup_tP7dberr_tP16mem_block_info_tS6_bPKhS8_Pt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v63 int32
	_ = v63
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v150, v150__h uint64
	_, _ = v150, v150__h
	var v158 int32
	_ = v158
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v349 int32
	_ = v349
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v393 int32
	_ = v393
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v529 int32
	_ = v529
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v558 int32
	_ = v558
	var v565 int32
	_ = v565
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int64
	_ = v607
	var v608 int64
	_ = v608
	var v610 int64
	_ = v610
	var v612 int64
	_ = v612
	var v615 int64
	_ = v615
	var v617 int64
	_ = v617
	var v619 int64
	_ = v619
	var v621 int64
	_ = v621
	var v645 int32
	_ = v645
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v693 int32
	_ = v693
	var v710 int32
	_ = v710
	var v711 int64
	_ = v711
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v731 int32
	_ = v731
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))))
	if v17&int32(8) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v36 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v36
	if base.Ui32(l7) <= base.Ui32(l6+int32(2)) {
		v731 = v36
		goto L8
	} else {
		goto L9
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(52)
	return int32(0)
L3:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))))
	if v20&int32(4) != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v23 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 49, 1))))
	if v26&int32(8) == int32(0) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	goto L2
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(37)
	return int32(0)
L8:
	;
	return v731
L9:
	;
	v42 = int32(1)
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))))
	switch v44 - int32(97) {
	case 0:
		goto L11
	case 1:
		v78 = v42
		v79 = v44
		v80 = int64(0)
		goto L10
	default:
		goto L7
	}
L10:
	;
	v81 = l6 + v78
	v82 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 1))))
	v84 = v82 & int32(255)
	if v82 < int32(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	if base.Ui32(l7) <= base.Ui32(l6+int32(8)) {
		v731 = v36
		goto L8
	} else {
		goto L12
	}
L12:
	;
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 1, 2))))
	v51 = int32(8)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+int32(3))), 0, 4)))
	v78 = int32(7)
	v79 = int32(97)
	v80 = base.I64_extend_i32_u(v50<<(uint(v51)%32)|int32(base.Ui32(v50)>>(uint(v51)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v63^base.I32_rotr(v63, int32(16)))&int32(-16711936))>>(uint(v51)%32))^base.I32_rotr(v63, v51))
	goto L10
L13:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 1, 1))))
	v94 = int32(2)
	v95 = v88 | v84<<(uint(int32(8))%32)&int32(32512)
	goto L15
L14:
	;
	v94 = v42
	v95 = v84
	goto L15
L15:
	;
	v97 = v95 + (v81 + v94)
	if base.Ui32(l7) < base.Ui32(v97) {
		v731 = v36
		goto L8
	} else {
		goto L16
	}
L16:
	;
	F__Z21rec_init_offsets_tempPKhPK12dict_index_tPt(m, v97, l0, l8)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return int32(0)
L18:
	;
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 5, 1))))
	if v103&int32(64) != 0 {
		goto L7
	} else {
		goto L19
	}
L19:
	;
	v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 2, 2))))
	v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8+int32(4)+v108<<(uint(int32(1))%32))), 0, 2))))
	v115 = v97 + v112&int32(16383)
	if base.Ui32(l7) < base.Ui32(v115) {
		v731 = v36
		goto L8
	} else {
		goto L20
	}
L20:
	;
	v117 = F__Z26row_rec_to_index_entry_lowPKhPK12dict_index_tPKtP16mem_block_info_t(m, v97, l0, l8, l4)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v119 = m.G0
	v121 = v119 - int32(784)
	m.G0 = v121
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 780, 4))) = l3
	v125 = v121 + int32(56)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v127 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 688, 4))) = v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 160, 4))) = v127
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 12, 4))) = v126
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 20, 4))) = v121 + int32(88)
	v141 = v121 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 176, 4))) = v141
	v144 = v121 + int32(228)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 168, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 164, 4))) = v144
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 172, 4))) = v141
	goto L22
L22:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 48, 8))) = int64(0)
	v150, v150__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v121, int32(32), v150, v150__h)
	base.Simd_p_v128_store(m, v121, int32(16), v150, v150__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4))) = int32(0)
	goto L23
L23:
	;
	v158 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 688, 4))) = v158
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 160, 4))) = v158
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 2))) = uint16(v158)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v158
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4))) = v158
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 712, 4))) = v158
	v175 = v121 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 176, 4))) = v175
	v178 = v121 + int32(228)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 168, 4))) = v178
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 164, 4))) = v178
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 172, 4))) = v175
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 6, 1))))
	v184 = v182 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 6, 1))) = uint8(v184)
	goto L26
L24:
	;
	F__ZN5mtr_tD2Ev(m, v125)
	mBase = m.M
	v718 = m.ExcPending
	if v718 != 0 {
		goto L17
	} else {
		goto L135
	}
L25:
	;
	v710 = int32(m.ExcTag)
	v711 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v121
	F__ZN5mtr_tD2Ev(m, v125)
	mBase = m.M
	v715 = m.ExcPending
	if v715 != 0 {
		goto L17
	} else {
		goto L134
	}
L26:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 28, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 32, 4)))
	if v188 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4))) = v187
	goto L29
L28:
	;
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 12, 4))) = l0
	if l5 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v195 = l0 + int32(160)
	v196 = m.G1
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196+int32(4))), 0, 4)))
	goto L34
L31:
	;
	v251 = int32(2)
	goto L32
L32:
	;
	v252 = F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m, v121+int32(12), v117, int32(4), v251, v125)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L25
	} else {
		goto L50
	}
L33:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 28, 4)))
	if base.Ui32(v224) <= base.Ui32(v223) {
		goto L46
	} else {
		goto L47
	}
L34:
	;
	v201 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(292), 4)))))
	if v199 == v201 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = v203 + int32(1)
	goto L33
L36:
	;
	goto L37
L37:
	;
	v207 = int32(0)
	v210 = base.AtomicRmwCmpxchg32(m, v195, v207, v207, int32(3))
	if v210 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v195)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L25
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v215 = base.AtomicRmwOr32(m, l0, int32(284), int32(-2147483648))
	if v215 != 0 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	goto L40
L42:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v195, v215)
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L25
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(292), 4))), uint32(v199))
	goto L33
L45:
	;
	goto L44
L46:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, v121+int32(76), v121+int32(88), int32(8))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L25
	} else {
		goto L49
	}
L47:
	;
	v234 = v223
	goto L48
L48:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 20, 4)))
	v238 = v235 + v234<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 4, 4))) = int32(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4))) = v195
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4))) = v242 + int32(1)
	v251 = int32(26)
	goto L32
L49:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 24, 4)))
	v234 = v233
	goto L48
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v252
	if v252 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	F__ZN5mtr_t6commitEv(m, v125)
	mBase = m.M
	v693 = m.ExcPending
	if v693 != 0 {
		goto L25
	} else {
		goto L133
	}
L52:
	;
	v255 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 40, 2))))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(28))), 0, 4)))
	v262 = int32(base.Ui32(v258)>>(uint(int32(10))%32)) & int32(1023)
	if base.Ui32(v255) < base.Ui32(v262) {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v663 + int32(1)
	if v663 != 0 {
		goto L129
	} else {
		goto L130
	}
L54:
	;
	if v80 == int64(0) {
		goto L51
	} else {
		goto L122
	}
L55:
	;
	v438 = int32(0)
	v440 = F__Z25btr_cur_optimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m, int32(19), v121+int32(12), v121+int32(8), v121+int32(780), v117, v121+int32(4), v121, v438, v438, v125)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L25
	} else {
		goto L94
	}
L56:
	;
	if v79 == int32(98) {
		goto L51
	} else {
		goto L82
	}
L57:
	;
	v264 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 16, 2))))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	switch v264&(v266-int32(1)) - int32(99) {
	case 0, 2:
		goto L56
	default:
		goto L58
	}
L58:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(32))), 0, 4)))
	v276 = v274 & int32(1023)
	if v79 == int32(98) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	if v276 != v255 {
		goto L51
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	if v276 == v255 {
		goto L51
	} else {
		goto L76
	}
L62:
	;
	v283 = F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t(m, v121+int32(12), int32(16), v125)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L25
	} else {
		goto L63
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v283
	if v283 != int32(1000) {
		goto L54
	} else {
		goto L64
	}
L64:
	;
	if l5 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	F__ZN5mtr_t6commitEv(m, v125)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L25
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v332 = int32(0)
	v337 = F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m, l2, v332, v121+int32(12), int32(16), v332, v125)
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L25
	} else {
		goto L75
	}
L68:
	;
	v292 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 688, 4))) = v292
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 160, 4))) = v292
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 2))) = uint16(v292)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v292
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4))) = v292
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 712, 4))) = v292
	v309 = v121 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 176, 4))) = v309
	v312 = v121 + int32(228)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 168, 4))) = v312
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 164, 4))) = v312
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 172, 4))) = v309
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 6, 1))))
	v318 = v316 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 6, 1))) = uint8(v318)
	goto L69
L69:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 28, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 32, 4)))
	if v322 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4))) = v321
	goto L72
L71:
	;
	goto L72
L72:
	;
	v328 = F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m, v121+int32(12), v117, int32(4), int32(10), v125)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L25
	} else {
		goto L73
	}
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v328
	if v328 != 0 {
		goto L51
	} else {
		goto L74
	}
L74:
	;
	goto L67
L75:
	;
	goto L54
L76:
	;
	v340 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 2, 2))))
	if v340 == int32(0) {
		goto L53
	} else {
		goto L77
	}
L77:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	v349 = v343 + int32(8)
	v357 = v340
	goto L78
L78:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4)))
	if v362 == int32(-1) {
		goto L55
	} else {
		goto L80
	}
L79:
	;
	goto L53
L80:
	;
	v368 = v357 - int32(1)
	if v368 != 0 {
		v349 = v349 + int32(20)
		v357 = v368
		goto L78
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
	if v371&int32(128) == int32(0) {
		goto L55
	} else {
		goto L83
	}
L83:
	;
	if base.Ui32(v255) < base.Ui32(v262) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v377 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 36, 2))))
	if base.Ui32(v377) < base.Ui32(v262) {
		goto L55
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 33, 2))))
	if v379&int32(4092) == int32(0) {
		goto L53
	} else {
		goto L88
	}
L87:
	;
	goto L86
L88:
	;
	v384 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 2, 2))))
	if v384 == int32(0) {
		goto L53
	} else {
		goto L89
	}
L89:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	v393 = v387 + int32(8)
	v401 = v384
	goto L90
L90:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4)))
	if v406 == int32(-1) {
		goto L55
	} else {
		goto L92
	}
L91:
	;
	goto L53
L92:
	;
	v412 = v401 - int32(1)
	if v412 != 0 {
		v393 = v393 + int32(20)
		v401 = v412
		goto L90
	} else {
		goto L93
	}
L93:
	;
	goto L91
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v440
	if v440 != int32(1000) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 780, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504+int32(40))), 0, 4)))
	v508 = v504 + v507
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 8, 4)))
	if v509 != 0 {
		goto L109
	} else {
		goto L110
	}
L96:
	;
	if l5 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	F__ZN5mtr_t6commitEv(m, v125)
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L25
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v498 = int32(0)
	v500 = F__Z26btr_cur_pessimistic_insertmP9btr_cur_tPPtPP16mem_block_info_tP8dtuple_tPPhPP9big_rec_tmP9que_thr_tP5mtr_t(m, int32(19), v121+int32(12), v121+int32(8), v121+int32(780), v117, v121+int32(4), v121, v498, v498, v125)
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L25
	} else {
		goto L107
	}
L100:
	;
	v449 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 688, 4))) = v449
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 160, 4))) = v449
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 2))) = uint16(v449)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4))) = v449
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4))) = v449
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 712, 4))) = v449
	v466 = v121 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 176, 4))) = v466
	v469 = v121 + int32(228)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 168, 4))) = v469
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 164, 4))) = v469
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 172, 4))) = v466
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 6, 1))))
	v475 = v473 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 6, 1))) = uint8(v475)
	goto L101
L101:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 28, 4)))
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 32, 4)))
	if v479 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 16, 4))) = v478
	goto L104
L103:
	;
	goto L104
L104:
	;
	v485 = F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m, v121+int32(12), v117, int32(4), int32(10), v125)
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L25
	} else {
		goto L105
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v485
	if v485 != 0 {
		goto L95
	} else {
		goto L106
	}
L106:
	;
	goto L99
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v500
	goto L95
L108:
	;
	if v558 == v504 {
		goto L54
	} else {
		goto L119
	}
L109:
	;
	v510 = v509
	goto L112
L110:
	;
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 36, 0, 4))) = v508
	v558 = int32(0)
	v565 = v508
	goto L108
L112:
	;
	if base.Ui32(v508) < base.Ui32(v510) {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	goto L111
L114:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v504, v510)
	mBase = m.M
	v538 = m.ExcPending
	if v538 != 0 {
		goto L25
	} else {
		goto L117
	}
L115:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510+int32(36))), 0, 4)))
	if base.Ui32(v510+v529) < base.Ui32(v508) {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v534 = v508 - v510
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510+int32(36))), 0, 4))) = v534
	v558 = v510
	v565 = v534
	goto L108
L117:
	;
	if v536 != 0 {
		v510 = v536
		goto L112
	} else {
		goto L118
	}
L118:
	;
	goto L113
L119:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558+int32(40))), 0, 4)))
	if v565 != v577 {
		goto L54
	} else {
		goto L120
	}
L120:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v504, v558)
	mBase = m.M
	v580 = m.ExcPending
	if v580 != 0 {
		goto L25
	} else {
		goto L121
	}
L121:
	;
	goto L54
L122:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v599 != 0 {
		goto L51
	} else {
		goto L123
	}
L123:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 24, 4)))
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 172, 4)))
	if v602 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v605 = v601 + int32(172)
	goto L126
L125:
	;
	v605 = int32(0)
	goto L126
L126:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 168, 4)))
	v607 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 56, 8)))
	v608 = int64(56)
	v610 = int64(65280)
	v612 = int64(40)
	v615 = int64(16711680)
	v617 = int64(24)
	v619 = int64(4278190080)
	v621 = int64(8)
	if base.Ui64(v80) <= base.Ui64(v607<<(uint(v608)%64)|v607&v610<<(uint(v612)%64)|(v607&v615<<(uint(v617)%64)|v607&v619<<(uint(v621)%64))|(int64(base.Ui64(v607)>>(uint(v621)%64))&v619|int64(base.Ui64(v607)>>(uint(v617)%64))&v615|(int64(base.Ui64(v607)>>(uint(v612)%64))&v610|int64(base.Ui64(v607)>>(uint(v608)%64))))) {
		goto L51
	} else {
		goto L127
	}
L127:
	;
	F__Z19page_set_max_trx_idP11buf_block_tP14page_zip_des_tyP5mtr_t(m, v601, v605, v80, v125)
	mBase = m.M
	v645 = m.ExcPending
	if v645 != 0 {
		goto L25
	} else {
		goto L128
	}
L128:
	;
	goto L51
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(17)
	goto L51
L130:
	;
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v667 == int32(0) {
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	F__Z24innobase_fields_to_mysqlP5TABLEPK12dict_index_tPK8dfield_t(m, v667, v670, v662)
	mBase = m.M
	v672 = m.ExcPending
	if v672 != 0 {
		goto L25
	} else {
		goto L132
	}
L132:
	;
	goto L129
L133:
	;
	goto L24
L134:
	;
	{
		m.ExcTag = uint32(v710)
		m.ExcVals[0] = uint64(v711)
		m.ExcPending = 1
	}
	goto L17
L135:
	;
	m.G0 = v121 + int32(784)
	v731 = v115
	goto L8
}
