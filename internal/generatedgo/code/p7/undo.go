package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_exec_UNDO_LOGREC_UNDO_ROW_UPDATE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v36 int64
	_ = v36
	var v39 int64
	_ = v39
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v55 int64
	_ = v55
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int64
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int64
	_ = v159
	var v160 int64
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v174 int64
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v271 int64
	_ = v271
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v362 int32
	_ = v362
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v433 int32
	_ = v433
	var v439 int64
	_ = v439
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v478 int32
	_ = v478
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
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v586 int32
	_ = v586
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v618 int32
	_ = v618
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v668 int32
	_ = v668
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v687 int64
	_ = v687
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v707 int64
	_ = v707
	var v717 int32
	_ = v717
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v728 int64
	_ = v728
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v768 int32
	_ = v768
	var v770 int32
	_ = v770
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v791 int32
	_ = v791
	var v794 int32
	_ = v794
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v813 int32
	_ = v813
	var v817 int32
	_ = v817
	var v827 int32
	_ = v827
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v839 int32
	_ = v839
	var v842 int32
	_ = v842
	var v845 int32
	_ = v845
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v859 int32
	_ = v859
	var v860 int32
	_ = v860
	var v862 int32
	_ = v862
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v875 int32
	_ = v875
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v915 int32
	_ = v915
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v925 int32
	_ = v925
	var v930 int32
	_ = v930
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v937 int32
	_ = v937
	var v939 int64
	_ = v939
	var v944 int32
	_ = v944
	var v951 int32
	_ = v951
	var v954 int32
	_ = v954
	var v959 int32
	_ = v959
	var v992 int32
	_ = v992
	var v997 int32
	_ = v997
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1015 int32
	_ = v1015
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1023 int32
	_ = v1023
	var v1026 int32
	_ = v1026
	var v1028 int32
	_ = v1028
	var v1029 int64
	_ = v1029
	var v1032 int32
	_ = v1032
	var v1035 int32
	_ = v1035
	var v1045 int32
	_ = v1045
	var v1073 int32
	_ = v1073
	var v1082 int32
	_ = v1082
	var v1100 int32
	_ = v1100
	var v1108 int32
	_ = v1108
	var v1130 int64
	_ = v1130
	var v1133 int64
	_ = v1133
	var v1136 int32
	_ = v1136
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	v25 = m.G0
	v27 = v25 - int32(16)
	m.G0 = v27
	v29 = F_get_MARIA_HA_from_UNDO_record(m, l0)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v33 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 23, 4))))
	v36 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(22))), 0, 1))))
	v39 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 2))))
	v43 = v33 | (v36<<(uint(int64(48))%64) | v39<<(uint(int64(32))%64))
	if v29 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	m.G0 = v27 + int32(16)
	return v1140
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 336, 4))) = v45 | int32(393)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4)))
	if base.Ui32(v73) < base.Ui32(v71) {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 336, 4)))
	if v45&int32(2) == int32(0) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v43
	if v43 == int64(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L7
L9:
	;
	v55 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 103, 1))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v55 << (uint(int64(56)) % 64)
	goto L11
L10:
	;
	goto L11
L11:
	;
	v60 = int32(27394328)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394328, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394328, 0, 4))) = v62 + int32(1)
	v1140 = int32(0)
	goto L3
L12:
	;
	if v86 != 0 {
		goto L18
	} else {
		goto L19
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394356, 0, 4))) = v71
	v77 = int32(27394352)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v81 = F_my_realloc(m, v79, v71, int32(80))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L1
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v86 = v85
	goto L12
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4))) = v81
	v86 = v81
	goto L12
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = l1
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394352, 0, 4)))
	v109 = v107 + int32(9)
	v110 = m.G0
	v112 = v110 + int32(-64)
	m.G0 = v112
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 1288, 4)))
	if v118 != 0 {
		goto L25
	} else {
		goto L26
	}
L18:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v90 = l0 + int32(16)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v92 = F_translog_read_record(m, v87, int32(0), v91, v86)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L1
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_eprint(m, v98, int32(8661284), int32(0))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L1
	} else {
		goto L23
	}
L21:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	if v92 == v94 {
		goto L17
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	v1140 = int32(1)
	goto L3
L24:
	;
	v159 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(13))), 0, 1))))
	v160 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))))
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 5, 1))))
	v162 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 2))))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 852, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 836, 4)))
	v168 = F_my_malloc(m, v164<<(uint(int32(1))%32), int32(16))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L1
	} else {
		goto L35
	}
L25:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 6, 4)))
	v124 = v119
	v125 = v107 + int32(19)
	goto L27
L26:
	;
	v124 = int32(0)
	v125 = v107 + int32(15)
	goto L27
L27:
	;
	v127 = v125 + int32(4)
	v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 2, 2))))
	v131 = v127 + v128*int32(7)
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 1))))
	if base.Ui32(v132) <= base.Ui32(int32(250)) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v157 = v132
	v158 = v131 + int32(1)
	goto L24
L29:
	;
	goto L30
L30:
	;
	switch v132 - int32(251) {
	case 0:
		goto L34
	case 1:
		goto L33
	case 2:
		goto L32
	default:
		goto L31
	}
L31:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 1, 4)))
	v157 = v154
	v158 = v131 + int32(5)
	goto L24
L32:
	;
	v145 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 1, 2))))
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(3))), 0, 1))))
	v157 = v145 | v148<<(uint(int32(16))%32)
	v158 = v131 + int32(4)
	goto L24
L33:
	;
	v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 1, 2))))
	v157 = v142
	v158 = v131 + int32(3)
	goto L24
L34:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 1, 1))))
	v157 = v139
	v158 = v131 + int32(2)
	goto L24
L35:
	;
	if v168 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 836, 4)))
	v174 = v159<<(uint(int64(32))%64) | v160
	v178 = F__ma_read_block_record(m, v29, v168, base.I64_extend_i32_u(v161)|v174<<(uint(int64(8))%64))
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L1
	} else {
		goto L40
	}
L37:
	;
	v1108 = int32(1)
	goto L38
L38:
	;
	m.G0 = v112 - int32(-64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = int32(0)
	v1130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = uint32(v1130)
	v1133 = int64(base.Ui64(v1130) >> (uint(int64(32)) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = uint32(v1133)
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v1136, int32(8949170), v27)
	mBase = m.M
	v1139 = m.ExcPending
	if v1139 != 0 {
		goto L1
	} else {
		goto L255
	}
L39:
	;
	F_my_free(m, v168)
	mBase = m.M
	v1100 = m.ExcPending
	if v1100 != 0 {
		goto L1
	} else {
		goto L254
	}
L40:
	;
	if v178 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v182 = v158 + v157
	v183 = v170 + v168
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	if v184 == int32(255) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	goto L43
L43:
	;
	F__ma_mark_file_crashed(m, v117)
	mBase = m.M
	v1073 = m.ExcPending
	if v1073 != 0 {
		goto L1
	} else {
		goto L253
	}
L44:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1008, 4)))
	v204 = int32(base.Ui32(v198+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v204 != 0 {
		goto L54
	} else {
		goto L55
	}
L45:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 912, 4)))
	if v187 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L47
L47:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 912, 4)))
	if v193 != 0 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	base.MemoryCopy(m, v183, v182, v187)
	goto L50
L49:
	;
	goto L50
L50:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 912, 4)))
	v196 = v158 + int32(1)
	v197 = v182 + v191
	goto L44
L51:
	;
	base.MemoryCopy(m, v183, v168, v193)
	goto L53
L52:
	;
	goto L53
L53:
	;
	v196 = v158
	v197 = v182
	goto L44
L54:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 992, 4)))
	base.MemoryFill(m, v205, int32(0), v204)
	goto L56
L55:
	;
	goto L56
L56:
	;
	if base.Ui32(v196) < base.Ui32(v182) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v212 = v196
	v216 = v197
	goto L60
L58:
	;
	goto L59
L59:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 860, 4)))
	if v403 != 0 {
		goto L112
	} else {
		goto L113
	}
L60:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))))
	if base.Ui32(v235) <= base.Ui32(int32(250)) {
		v258 = v235
		v259 = v212 + int32(1)
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L59
L62:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 1132, 4)))
	v263 = v260 + v258*int32(40)
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 992, 4)))
	v270 = v265 + int32(base.Ui32(v258)>>(uint(int32(3))%32))&int32(536870904)
	v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 8))) = v271 | int64(1)<<(uint(base.I64_extend_i32_u(v258))%64)
	v277 = v264 + v183
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 864, 4)))
	if base.Ui32(v278) <= base.Ui32(v258) {
		goto L70
	} else {
		goto L71
	}
L63:
	;
	switch v235 - int32(251) {
	case 0:
		goto L67
	case 1:
		goto L66
	case 2:
		goto L65
	default:
		goto L64
	}
L64:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 1, 4)))
	v258 = v255
	v259 = v212 + int32(5)
	goto L62
L65:
	;
	v246 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 1, 2))))
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+int32(3))), 0, 1))))
	v258 = v246 | v249<<(uint(int32(16))%32)
	v259 = v212 + int32(4)
	goto L62
L66:
	;
	v243 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 1, 2))))
	v258 = v243
	v259 = v212 + int32(3)
	goto L62
L67:
	;
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 1, 1))))
	v258 = v240
	v259 = v212 + int32(2)
	goto L62
L68:
	;
	if base.Ui32(v373) < base.Ui32(v182) {
		v212 = v373
		v216 = v375
		goto L60
	} else {
		goto L111
	}
L69:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	switch v320 {
	case 0, 2, 7, 9:
		goto L88
	case 1, 3:
		goto L87
	case 4:
		goto L85
	default:
		v373 = v319
		v375 = v216
		goto L68
	case 8:
		goto L86
	}
L70:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))))
	if base.Ui32(v282) <= base.Ui32(int32(250)) {
		v305 = v282
		v306 = v259 + int32(1)
		goto L73
	} else {
		goto L74
	}
L71:
	;
	goto L72
L72:
	;
	v317 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 8, 2))))
	v318 = v317
	v319 = v259
	goto L69
L73:
	;
	if v305 != 0 {
		v318 = v305
		v319 = v306
		goto L69
	} else {
		goto L79
	}
L74:
	;
	switch v282 - int32(251) {
	case 0:
		goto L78
	case 1:
		goto L77
	case 2:
		goto L76
	default:
		goto L75
	}
L75:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 1, 4)))
	v305 = v302
	v306 = v259 + int32(5)
	goto L73
L76:
	;
	v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 1, 2))))
	v296 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(3))), 0, 1))))
	v305 = v293 | v296<<(uint(int32(16))%32)
	v306 = v259 + int32(4)
	goto L73
L77:
	;
	v290 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 1, 2))))
	v305 = v290
	v306 = v259 + int32(3)
	goto L73
L78:
	;
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 1, 1))))
	v305 = v287
	v306 = v259 + int32(2)
	goto L73
L79:
	;
	v307 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 12, 2))))
	if v307 == int32(0) {
		v373 = v306
		v375 = v216
		goto L68
	} else {
		goto L80
	}
L80:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	if v312 == int32(1) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v315 = int32(32)
	goto L83
L82:
	;
	v315 = int32(0)
	goto L83
L83:
	;
	base.MemoryFill(m, v277, v315, v307)
	v373 = v306
	v375 = v216
	goto L68
L84:
	;
	v373 = v319
	v375 = v318 + v216
	goto L68
L85:
	;
	v353 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 8, 2))))
	v355 = v353 - int32(8)
	switch v355 - int32(1) {
	case 0:
		goto L110
	case 1:
		goto L109
	case 2:
		goto L108
	case 3:
		goto L107
	default:
		goto L106
	}
L86:
	;
	v340 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 8, 2))))
	if base.Ui32(v340) <= base.Ui32(int32(256)) {
		goto L101
	} else {
		goto L102
	}
L87:
	;
	if v318 != 0 {
		goto L92
	} else {
		goto L93
	}
L88:
	;
	v321 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 8, 2))))
	if v321 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	base.MemoryCopy(m, v277, v216, v321)
	goto L91
L90:
	;
	goto L91
L91:
	;
	v323 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 8, 2))))
	v373 = v319
	v375 = v216 + v323
	goto L68
L92:
	;
	base.MemoryCopy(m, v277, v216, v318)
	goto L94
L93:
	;
	goto L94
L94:
	;
	v326 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 8, 2))))
	if v326 == v318 {
		goto L84
	} else {
		goto L95
	}
L95:
	;
	v328 = v326 - v318
	if v328 == int32(0) {
		goto L84
	} else {
		goto L96
	}
L96:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	if v335 == int32(1) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v338 = int32(32)
	goto L99
L98:
	;
	v338 = int32(0)
	goto L99
L99:
	;
	base.MemoryFill(m, v326+v277-v328, v338, v328)
	goto L84
L100:
	;
	if v318 == int32(0) {
		goto L84
	} else {
		goto L104
	}
L101:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))) = uint8(v318)
	v349 = v277 + int32(1)
	goto L100
L102:
	;
	goto L103
L103:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 2))) = uint16(v318)
	v349 = v277 + int32(2)
	goto L100
L104:
	;
	base.MemoryCopy(m, v349, v216, v318)
	goto L84
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355+v277)), 0, 4))) = v216
	goto L84
L106:
	;
	goto L105
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4))) = v318
	goto L106
L108:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 2))) = uint16(v318)
	v362 = int32(base.Ui32(v318) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 2, 1))) = uint8(v362)
	goto L105
L109:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 2))) = uint16(v318)
	goto L105
L110:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))) = uint8(v318)
	goto L105
L111:
	;
	goto L61
L112:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 1132, 4)))
	v411 = int32(0)
	v412 = v404
	goto L115
L113:
	;
	goto L114
L114:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 1288, 4)))
	if v504 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L115:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 992, 4)))
	v439 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433+int32(base.Ui32(v411)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v439)>>(uint(base.I64_extend_i32_u(v411))%64)))&int32(1) != 0 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	goto L114
L117:
	;
	v478 = v412 + int32(40)
	if base.Ui32(v478) < base.Ui32(v404+v403*int32(40)) {
		v411 = v411 + int32(1)
		v412 = v478
		goto L115
	} else {
		goto L127
	}
L118:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412+int32(4))), 0, 4)))
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4)))
	if v448 != int32(8) {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	if v467 == int32(0) {
		goto L117
	} else {
		goto L126
	}
L120:
	;
	v453 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412+int32(8))), 0, 2))))
	v467 = v453
	goto L119
L121:
	;
	goto L122
L122:
	;
	v454 = v447 + v168
	v457 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412+int32(12))), 0, 2))))
	if v457 == int32(1) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 1))))
	v467 = v460 + int32(1)
	goto L119
L124:
	;
	goto L125
L125:
	;
	v463 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 2))))
	v467 = v463 + int32(2)
	goto L119
L126:
	;
	base.MemoryCopy(m, v447+v183, v447+v168, v467)
	goto L117
L127:
	;
	goto L116
L128:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 664, 8))) = int64(-1)
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 1464, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 260, 4))) = v514
	v522 = v29 + int32(224)
	F_calc_record_size(m, v29, v183, v522)
	mBase = m.M
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 1543, 1))))
	if v530 != 0 {
		goto L134
	} else {
		goto L135
	}
L129:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 132, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 260, 4)))
	v514 = v507
	v515 = v508
	goto L128
L130:
	;
	goto L131
L131:
	;
	v509 = m.T0[v504].(func(*base.Module, int32, int32) int32)(m, v29, v183)
	mBase = m.M
	v510 = m.ExcPending
	if v510 != 0 {
		goto L1
	} else {
		goto L132
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 132, 4))) = v509
	v512 = v509 + v124
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 260, 4))) = v512
	v514 = v509
	v515 = v512
	goto L128
L133:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 1196, 4)))
	v629 = int32(0)
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 1484, 4)))
	v635 = F_pagecache_read(m, v626, v29+int32(768), v174, v629, v629, v631, int32(4), v110+int32(-16))
	mBase = m.M
	v636 = m.ExcPending
	if v636 != 0 {
		goto L1
	} else {
		goto L155
	}
L134:
	;
	v532 = v529 + int32(1920)
	v533 = F___pthread_mutex_lock(m, v532)
	mBase = m.M
	goto L139
L135:
	;
	goto L136
L136:
	;
	goto L133
L137:
	;
	v618 = F___pthread_mutex_unlock(m, v532)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4))) = v581
	goto L136
L139:
	;
	goto L140
L140:
	;
	v581 = int32(1)
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 1868, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 1868, 4))) = v582 + v581
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 1864, 4)))
	if v586 != 0 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	goto L152
L150:
	;
	v606 = v582
	goto L151
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 1868, 4))) = v606
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 1872, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 1872, 4))) = v608 + int32(1)
	goto L137
L152:
	;
	v595 = F_pthread_cond_wait(m, v529+int32(1948), v532)
	mBase = m.M
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 1864, 4)))
	if v596 != 0 {
		goto L152
	} else {
		goto L154
	}
L153:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 1868, 4)))
	v606 = v597 - int32(1)
	goto L151
L154:
	;
	goto L153
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 52, 4))) = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 60, 1))) = uint8(base.B2i32(v635 != int32(0)))
	v646 = F_insert_dynamic(m, v29+int32(512), v110+int32(-16))
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		goto L1
	} else {
		goto L156
	}
L156:
	;
	if v635 == int32(0) {
		goto L159
	} else {
		goto L160
	}
L157:
	;
	F__ma_mark_file_crashed(m, v518)
	mBase = m.M
	v901 = m.ExcPending
	if v901 != 0 {
		goto L1
	} else {
		goto L220
	}
L158:
	;
	F__ma_set_fatal_error(m, v29, v871)
	mBase = m.M
	v875 = m.ExcPending
	if v875 != 0 {
		goto L1
	} else {
		goto L219
	}
L159:
	;
	v650 = m.G1
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650+int32(368))), 0, 4)))
	goto L162
L160:
	;
	goto L161
L161:
	;
	if base.Ui32(v162) < base.Ui32(v163) {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v653)), 0, 4)))
	v871 = v654
	goto L158
L163:
	;
	v657 = v163
	goto L165
L164:
	;
	v657 = v162
	goto L165
L165:
	;
	v658 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 10, 2))))
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 196, 4)))
	if base.Ui32(v658+v659) < base.Ui32(v657) {
		v871 = int32(127)
		goto L158
	} else {
		goto L166
	}
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 44, 4))) = v658
	v668 = v519 + v635 - v161<<(uint(int32(2))%32) - int32(8)
	v676 = F_extend_area_on_page(m, v29, v635, v668, v161, v657, v110+int32(-20), v110+int32(-48), v110+int32(-52), int32(1))
	mBase = m.M
	v677 = m.ExcPending
	if v677 != 0 {
		goto L1
	} else {
		goto L167
	}
L167:
	;
	if v676 != 0 {
		goto L157
	} else {
		goto L168
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 36, 4))) = v161
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 40, 4))) = v679
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 28, 4))) = v668
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 20, 4))) = v635
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 24, 4))) = v635 + v683
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 128, 4)))
	v687 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v686)), 0, 8)))
	if v687 != int64(0) {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v695 = v686 + int32(8)
	v696 = int32(0)
	v707 = v687
	goto L172
L170:
	;
	goto L171
L171:
	;
	v760 = v29 + int32(96)
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 208, 4)))
	if v761 != 0 {
		goto L180
	} else {
		goto L181
	}
L172:
	;
	v717 = int32(1)
	v725 = F_delete_head_or_tail(m, v29, int64(base.Ui64(v707)>>(uint(int64(8))%64)), base.I32_wrap_i64(v707)&int32(255), int32(0), v717)
	mBase = m.M
	v726 = m.ExcPending
	if v726 != 0 {
		goto L1
	} else {
		goto L174
	}
L173:
	;
	if v727&int32(255) != 0 {
		goto L157
	} else {
		goto L179
	}
L174:
	;
	if v725 != 0 {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v727 = v717
	goto L177
L176:
	;
	v727 = v696
	goto L177
L177:
	;
	v728 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 0, 8)))
	if v728 != int64(0) {
		v695 = v695 + int32(8)
		v696 = v727
		v707 = v728
		goto L172
	} else {
		goto L178
	}
L178:
	;
	goto L173
L179:
	;
	goto L171
L180:
	;
	v762 = F_free_full_pages(m, v29, v760)
	mBase = m.M
	v763 = m.ExcPending
	if v763 != 0 {
		goto L1
	} else {
		goto L183
	}
L181:
	;
	goto L182
L182:
	;
	v764 = F_extent_to_bitmap_blocks(m, v29, v760, v174, v128, v127)
	mBase = m.M
	v765 = m.ExcPending
	if v765 != 0 {
		goto L1
	} else {
		goto L185
	}
L183:
	;
	if v762 != 0 {
		goto L157
	} else {
		goto L184
	}
L184:
	;
	goto L182
L185:
	;
	if v764 != 0 {
		goto L157
	} else {
		goto L186
	}
L186:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 12, 4))) = v679
	v768 = int32(0)
	v770 = v518 + int32(1824)
	v775 = int32(1)
	v776 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 7, 1))))
	if v776&int32(127) == v775 {
		goto L189
	} else {
		goto L190
	}
L187:
	;
	if v834 != 0 {
		goto L201
	} else {
		goto L202
	}
L188:
	;
	v834 = v827
	goto L187
L189:
	;
	v781 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 8, 1))))
	if v781 != int32(255) {
		v827 = v775
		goto L188
	} else {
		goto L192
	}
L190:
	;
	goto L191
L191:
	;
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 900, 4)))
	v788 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 8, 1))))
	v791 = v787 + v788 + int32(1)
	if base.Ui32(v791) < base.Ui32(int32(256)) {
		v827 = v775
		goto L188
	} else {
		goto L193
	}
L192:
	;
	v784 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 9, 1))))
	v834 = base.B2i32(v784 != int32(255))
	goto L187
L193:
	;
	v794 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 9, 1))))
	if v794 == int32(255) {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v827 = int32(0)
	goto L188
L195:
	;
	v798 = v791 - int32(256)
	if v798 == int32(0) {
		v827 = v775
		goto L188
	} else {
		goto L196
	}
L196:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 1464, 4)))
	v805 = v798
	v807 = v794
	goto L197
L197:
	;
	v813 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+v801-v807<<(uint(int32(2))%32)-int32(5))), 0, 1))))
	if v813 == int32(255) {
		goto L194
	} else {
		goto L199
	}
L198:
	;
	v827 = v775
	goto L188
L199:
	;
	v817 = v805 - int32(1)
	if v817 != 0 {
		v805 = v817
		v807 = v813
		goto L197
	} else {
		goto L200
	}
L200:
	;
	goto L198
L201:
	;
	v835 = v658
	goto L203
L202:
	;
	v835 = v768
	goto L203
L203:
	;
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 188, 4)))
	if base.Ui32(v835) < base.Ui32(v836) {
		goto L205
	} else {
		goto L206
	}
L204:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 21, 1))) = uint8(v847)
	v849 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 20, 1))))
	v851 = v849 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v766)), 20, 1))) = uint8(v851)
	v853 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 100, 4)))
	v859 = (v128-v853)*int32(-7) + v657 - int32(7)
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 852, 4)))
	if base.Ui32(v860) < base.Ui32(v859) {
		goto L214
	} else {
		goto L215
	}
L205:
	;
	v847 = int32(4)
	goto L204
L206:
	;
	goto L207
L207:
	;
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 184, 4)))
	if base.Ui32(v835) < base.Ui32(v839) {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v847 = int32(3)
	goto L204
L209:
	;
	goto L210
L210:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 180, 4)))
	if base.Ui32(v835) < base.Ui32(v842) {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v847 = int32(2)
	goto L204
L212:
	;
	goto L213
L213:
	;
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v770)), 176, 4)))
	v847 = base.B2i32(base.Ui32(v835) < base.Ui32(v845))
	goto L204
L214:
	;
	v862 = v859
	goto L216
L215:
	;
	v862 = v860
	goto L216
L216:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 32, 4))) = v862
	v867 = F_write_block_record(m, v29, v168, v183, v522, v760, int32(1), v110+int32(-44), v43, v515)
	mBase = m.M
	v868 = m.ExcPending
	if v868 != 0 {
		goto L1
	} else {
		goto L217
	}
L217:
	;
	if v867 == int32(0) {
		v1082 = v768
		goto L39
	} else {
		goto L218
	}
L218:
	;
	goto L157
L219:
	;
	goto L157
L220:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4)))
	if v902 != 0 {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	v908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v909 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 1543, 1))))
	if v909 != 0 {
		goto L225
	} else {
		goto L226
	}
L222:
	;
	goto L223
L223:
	;
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 516, 4)))
	if v1009 != 0 {
		goto L247
	} else {
		goto L248
	}
L224:
	;
	goto L223
L225:
	;
	v911 = v908 + int32(1920)
	v912 = F___pthread_mutex_lock(m, v911)
	mBase = m.M
	goto L229
L226:
	;
	goto L227
L227:
	;
	goto L224
L228:
	;
	v997 = F___pthread_mutex_unlock(m, v911)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 1056, 4))) = v992
	goto L227
L229:
	;
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 1872, 4)))
	v917 = v915 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 1872, 4))) = v917
	if v917 != 0 {
		v992 = int32(0)
		goto L228
	} else {
		goto L232
	}
L232:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 2056, 4)))
	if v920 != 0 {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 2052, 4)))
	v925 = v920 << (uint(int32(4)) % 32)
	goto L236
L234:
	;
	goto L235
L235:
	;
	v951 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 2056, 4))) = v951
	v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 1876, 4)))
	if v954 == v951 {
		v992 = v951
		goto L228
	} else {
		goto L239
	}
L236:
	;
	v930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v908)), 1196, 4)))
	v931 = v925 + v921
	v932 = int32(16)
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v931-v932)), 0, 4)))
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v931-int32(12))), 0, 4)))
	v939 = int64(0)
	F_pagecache_unlock_by_link(m, v930, v934, v937, int32(3), v939, v939, int32(0))
	mBase = m.M
	v944 = v925 - v932
	if v944 != 0 {
		v925 = v944
		goto L236
	} else {
		goto L238
	}
L237:
	;
	goto L235
L238:
	;
	goto L237
L239:
	;
	v959 = F_pthread_cond_broadcast(m, v908+int32(1948))
	mBase = m.M
	v992 = v951
	goto L228
L246:
	;
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+int32(4))), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 80, 8))) = int64(0)
	goto L43
L247:
	;
	v1010 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 512, 4)))
	v1015 = v1009 << (uint(int32(4)) % 32)
	goto L250
L248:
	;
	goto L249
L249:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 516, 4))) = int32(0)
	goto L246
L250:
	;
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1018)), 1196, 4)))
	v1020 = v1015 + v1010
	v1021 = int32(16)
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020-v1021)), 0, 4)))
	v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020-int32(12))), 0, 4)))
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	v1029 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1028)), 80, 8)))
	v1032 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020-int32(4))), 0, 1))))
	F_pagecache_unlock_by_link(m, v1019, v1023, v1026, int32(3), v1029, int64(0), v1032)
	mBase = m.M
	v1035 = v1015 - v1021
	if v1035 != 0 {
		v1015 = v1035
		goto L250
	} else {
		goto L252
	}
L251:
	;
	goto L249
L252:
	;
	goto L251
L253:
	;
	v1082 = int32(1)
	goto L39
L254:
	;
	v1108 = v1082
	goto L38
L255:
	;
	v1140 = v1108
	goto L3
}
