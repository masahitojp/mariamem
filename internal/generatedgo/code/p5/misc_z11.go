package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z11choose_planP4JOINyP10TABLE_LIST(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 float64
	_ = v7
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v38 int64
	_ = v38
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v47 int64
	_ = v47
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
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
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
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
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int64
	_ = v312
	var v313 int64
	_ = v313
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v335 int64
	_ = v335
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int64
	_ = v344
	var v347 int64
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v370 int32
	_ = v370
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v400 int32
	_ = v400
	var v415 int32
	_ = v415
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int64
	_ = v445
	var v447 int32
	_ = v447
	var v458 int32
	_ = v458
	var v470, v470__h uint64
	_, _ = v470, v470__h
	var v483 int32
	_ = v483
	var v503 int32
	_ = v503
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v522 int64
	_ = v522
	var v523 int64
	_ = v523
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int64
	_ = v532
	var v533 int64
	_ = v533
	var v536 int64
	_ = v536
	var v537 int32
	_ = v537
	var v538 int64
	_ = v538
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v569 int32
	_ = v569
	var v576 int64
	_ = v576
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v582 float64
	_ = v582
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v639 float64
	_ = v639
	var v641 float64
	_ = v641
	var v645 float64
	_ = v645
	var v647 float64
	_ = v647
	var v648 float64
	_ = v648
	var v650 float64
	_ = v650
	var v654 float64
	_ = v654
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v669 float64
	_ = v669
	var v670 float64
	_ = v670
	var v673 float64
	_ = v673
	var v676 int32
	_ = v676
	var v682 float64
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v686 float64
	_ = v686
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 float64
	_ = v689
	var v691 float64
	_ = v691
	var v694 float64
	_ = v694
	var v698 float64
	_ = v698
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v704 int32
	_ = v704
	var v705 int64
	_ = v705
	var v708 int64
	_ = v708
	var v709 int32
	_ = v709
	var v712 float64
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v723 float64
	_ = v723
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v729 float64
	_ = v729
	var v731 float64
	_ = v731
	var v734 float64
	_ = v734
	var v738 float64
	_ = v738
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v748 int32
	_ = v748
	var v749 int64
	_ = v749
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v759 float64
	_ = v759
	var v764 float64
	_ = v764
	var v767 float64
	_ = v767
	var v771 float64
	_ = v771
	var v775 float64
	_ = v775
	var v781 float64
	_ = v781
	var v782 int32
	_ = v782
	var v785 int32
	_ = v785
	var v789 int32
	_ = v789
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v827 int32
	_ = v827
	var v828 int64
	_ = v828
	var v829 int32
	_ = v829
	var v830 int64
	_ = v830
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v839 int32
	_ = v839
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v869 int32
	_ = v869
	var v875 int32
	_ = v875
	var v879 int32
	_ = v879
	var v885 int32
	_ = v885
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v903 int64
	_ = v903
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v913 int32
	_ = v913
	var v914 int64
	_ = v914
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v928 int32
	_ = v928
	var v929 int32
	_ = v929
	var v930 float64
	_ = v930
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v940 int32
	_ = v940
	var v941 float64
	_ = v941
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v946 float64
	_ = v946
	var v947 float64
	_ = v947
	var v951 int32
	_ = v951
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v966 int32
	_ = v966
	var v969 float64
	_ = v969
	var v985 int32
	_ = v985
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v993 int32
	_ = v993
	var v994 int32
	_ = v994
	var v998 float64
	_ = v998
	var v1003 float64
	_ = v1003
	var v1006 float64
	_ = v1006
	var v1008 float64
	_ = v1008
	var v1011 float64
	_ = v1011
	var v1014 float64
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1023 int32
	_ = v1023
	var v1027 int32
	_ = v1027
	var v1031 int32
	_ = v1031
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1034 int64
	_ = v1034
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1065 int32
	_ = v1065
	var v1066 int64
	_ = v1066
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1095 int32
	_ = v1095
	var v1096 int64
	_ = v1096
	var v1101 int32
	_ = v1101
	var v1102 int32
	_ = v1102
	var v1106 int32
	_ = v1106
	var v1107 int32
	_ = v1107
	var v1109 float64
	_ = v1109
	var v1111 float64
	_ = v1111
	var v1115 float64
	_ = v1115
	var v1121 int32
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1126 float64
	_ = v1126
	var v1151 int32
	_ = v1151
	var v1177 int32
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1185 int32
	_ = v1185
	var v1189 int32
	_ = v1189
	var v1195 int32
	_ = v1195
	v4 = int32(0)
	v7 = float64(0)
	v18, v18__h = 0x0, 0x0
	v24 = m.G0
	v26 = v24 - int32(368)
	m.G0 = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2212, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2204, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 1))) = uint8(v4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))) = uint8(v4)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2200, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = l2
	v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8)))
	v40 = v38 & int64(2)
	if l2 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = v55
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	F_my_qsort2(m, v58+v59<<(uint(int32(2))%32), v63-v59, int32(4), v56, l2)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 8)))
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v55 = v41 & (v42 ^ int64(-1))
	v56 = int32(11411)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	if v40 == int64(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v54 = int32(11412)
	goto L7
L6:
	;
	v54 = int32(11413)
	goto L7
L7:
	;
	v55 = v47 ^ int64(-1)
	v56 = v54
	goto L1
L8:
	;
	return int32(0)
L9:
	;
	goto L14
L10:
	;
	if v130 != 0 {
		goto L280
	} else {
		goto L281
	}
L11:
	;
	v1151 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = v1151
	v1177 = v1151
	goto L10
L12:
	;
	v1121 = v966 * int32(296)
	if v1121 != 0 {
		goto L277
	} else {
		goto L278
	}
L13:
	;
	v1109 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 360, 8)))
	v1111 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v1111, v1014), v1109) != 0 {
		goto L274
	} else {
		goto L275
	}
L14:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 10300, 4)))
	if v70 != 0 {
		goto L23
	} else {
		goto L24
	}
L15:
	;
	v1106 = F__ZN18Json_writer_objectD2Ev(m, v26+int32(48))
	mBase = m.M
	v1107 = m.ExcPending
	if v1107 != 0 {
		goto L8
	} else {
		goto L273
	}
L16:
	;
	v1095 = int32(m.ExcTag)
	v1096 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v1101 = F__ZN18Json_writer_objectD2Ev(m, v26+int32(16))
	mBase = m.M
	v1102 = m.ExcPending
	if v1102 != 0 {
		goto L8
	} else {
		goto L272
	}
L17:
	;
	if l2 != 0 {
		goto L39
	} else {
		goto L40
	}
L18:
	;
	v113 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 1))) = uint8(v113)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16764744)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4))) = v117
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v117
	if v117 == v113 {
		goto L34
	} else {
		goto L35
	}
L19:
	;
	v107 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 1))) = uint8(v107)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16764744)
	v130 = v4
	v131 = v106
	goto L17
L20:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 36, 4)))
	if v101 == int32(0) {
		goto L18
	} else {
		goto L33
	}
L21:
	;
	if v93 == int32(0) {
		v106 = v95
		goto L19
	} else {
		goto L32
	}
L22:
	;
	v81 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 1))) = uint8(v81)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))) = int32(16259480)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 4))) = v85
	if v85 == v81 {
		v98 = v70
		v100 = v4
		goto L20
	} else {
		goto L27
	}
L23:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 36, 4)))
	if v71 == int32(0) {
		goto L22
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v74 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 1))) = uint8(v74)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))) = int32(16259480)
	v93 = v70
	v95 = v74
	goto L21
L26:
	;
	goto L25
L27:
	;
	goto L28
L28:
	;
	F__ZN11Json_writer12start_objectEv(m, v85)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 10300, 4)))
	v93 = v92
	v95 = v85
	goto L21
L30:
	;
	goto L16
L31:
	;
	goto L29
L32:
	;
	v98 = v93
	v100 = v95
	goto L20
L33:
	;
	v106 = v100
	goto L19
L34:
	;
	v130 = int32(0)
	v131 = v100
	goto L17
L35:
	;
	goto L36
L36:
	;
	v124 = F__ZN11Json_writer10add_memberEPKc(m, v117, int32(8477630))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L16
	} else {
		goto L37
	}
L37:
	;
	F__ZN11Json_writer11start_arrayEv(m, v117)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L16
	} else {
		goto L38
	}
L38:
	;
	v130 = v117
	v131 = v100
	goto L17
L39:
	;
	goto L100
L40:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if (v132-v133)<<(uint(int32(2))%32) == int32(0) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v139 = int32(2)
	v140 = v133 << (uint(v139) % 32)
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v148 = v140 - v132<<(uint(v139)%32)
	v151 = v140 + v141
	goto L42
L42:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 0, 4)))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(144))), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 96, 4)))
	if v174 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v183 = int32(0) - v148
	if v183 != 0 {
		goto L51
	} else {
		goto L52
	}
L44:
	;
	goto L43
L45:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 604, 4)))
	if v175 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 84, 4)))
	if v176 != 0 {
		goto L44
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v177 = int32(4)
	v180 = v148 + v177
	if v180 != 0 {
		v148 = v180
		v151 = v151 + v177
		goto L42
	} else {
		goto L50
	}
L49:
	;
	goto L48
L50:
	;
	goto L39
L51:
	;
	base.MemoryCopy(m, v26-int32(-64), v151, v183)
	goto L53
L52:
	;
	goto L53
L53:
	;
	if v148 == int32(0) {
		goto L39
	} else {
		goto L54
	}
L54:
	;
	v190 = v26 - int32(-64)
	v191 = v190 - v148
	v197 = int32(0)
	v200 = v151
	v204 = v190
	goto L55
L55:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+int32(144))), 0, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 96, 4)))
	if v223 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	goto L39
L57:
	;
	v415 = v400 + int32(4)
	if base.Ui32(v415) < base.Ui32(v191) {
		v197 = v393
		v200 = v396
		v204 = v415
		goto L55
	} else {
		goto L99
	}
L58:
	;
	if base.Ui32(v191) <= base.Ui32(v204) {
		v282 = v204
		goto L71
	} else {
		goto L72
	}
L59:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 604, 4)))
	if v226 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	goto L61
L61:
	;
	if v197 == v222 {
		v393 = v197
		v396 = v200
		v400 = v204
		goto L57
	} else {
		goto L70
	}
L62:
	;
	if v197 != 0 {
		v237 = int32(0)
		goto L58
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 84, 4)))
	if v232 != 0 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	v393 = int32(0)
	v396 = v200
	v400 = v204
	goto L57
L66:
	;
	v233 = v226
	goto L68
L67:
	;
	v233 = int32(0)
	goto L68
L68:
	;
	if v233 != v197 {
		v237 = v233
		goto L58
	} else {
		goto L69
	}
L69:
	;
	v393 = v197
	v396 = v200
	v400 = v204
	goto L57
L70:
	;
	v237 = v222
	goto L58
L71:
	;
	v303 = v282 - v204
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v307 = v305 << (uint(int32(2)) % 32)
	v308 = v304 + v307
	if base.Ui32(v200) <= base.Ui32(v308) {
		v370 = v200
		goto L85
	} else {
		goto L86
	}
L72:
	;
	v241 = v204
	goto L73
L73:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263+int32(144))), 0, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 96, 4)))
	if v267 != 0 {
		v275 = v266
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v282 = v278
	goto L71
L75:
	;
	if v275 != v237 {
		v282 = v241
		goto L71
	} else {
		goto L83
	}
L76:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 604, 4)))
	if v268 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v275 = int32(0)
	goto L75
L78:
	;
	goto L79
L79:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 84, 4)))
	if v273 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v274 = v268
	goto L82
L81:
	;
	v274 = int32(0)
	goto L82
L82:
	;
	v275 = v274
	goto L75
L83:
	;
	v278 = v241 + int32(4)
	if base.Ui32(v278) < base.Ui32(v191) {
		v241 = v278
		goto L73
	} else {
		goto L84
	}
L84:
	;
	goto L74
L85:
	;
	v393 = v237
	v396 = v370
	v400 = v204 + v303 - int32(4)
	goto L57
L86:
	;
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 88, 8)))
	v313 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v321 = v308
	v323 = v200 - v304 - v307
	v335 = v312 & (v313 ^ int64(-1)) & int64(2305843009213693951)
	goto L87
L87:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4)))
	v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 440, 8)))
	v347 = v335 & (v344 ^ int64(-1))
	if v347 == int64(0) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v370 = v200
	goto L85
L89:
	;
	v350 = int32(4)
	v351 = v321 + v350
	v355 = v323&int32(-4) - v350
	if v355 != 0 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	goto L91
L91:
	;
	v360 = int32(4)
	v363 = v321 + v360
	if base.Ui32(v363) < base.Ui32(v200) {
		v321 = v363
		v323 = v323 - v360
		v335 = v347
		goto L87
	} else {
		goto L98
	}
L92:
	;
	base.MemoryCopy(m, v351+v303, v351, v355)
	goto L94
L93:
	;
	goto L94
L94:
	;
	if v303 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	base.MemoryCopy(m, v351, v204, v303)
	goto L97
L96:
	;
	goto L97
L97:
	;
	v370 = v200 + v303
	goto L85
L98:
	;
	goto L88
L99:
	;
	goto L56
L100:
	;
	if v40 != int64(0) {
		goto L104
	} else {
		goto L105
	}
L101:
	;
	goto L15
L102:
	;
	v1065 = int32(m.ExcTag)
	v1066 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v1069 = F__ZN17Json_writer_arrayD2Ev(m, v26)
	mBase = m.M
	v1070 = m.ExcPending
	if v1070 != 0 {
		goto L16
	} else {
		goto L271
	}
L103:
	;
	v985 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v985 == int32(0) {
		goto L12
	} else {
		goto L257
	}
L104:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 2132, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v445 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 360, 8))) = v445
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 2212, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 304, 4))) = int32(16945680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 272, 4))) = int32(16945936)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 240, 4))) = int32(16945868)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 216, 4))) = int32(16945792)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 224, 8))) = v445
	v458 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 176, 4))) = v458
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 160, 4))) = v458
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 144, 4))) = v458
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 128, 8))) = v445
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4))) = v458
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 8))) = v445
	v470, v470__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v26, int32(80), v470, v470__h)
	base.Simd_p_v128_store(m, v26, int32(104), v18, v18__h)
	base.Simd_p_v128_store(m, v26, int32(184), v18, v18__h)
	base.Simd_p_v128_store(m, v26, int32(200), v18, v18__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 352, 2))) = uint16(v458)
	base.Simd_p_v128_store(m, v26, int32(336), v18, v18__h)
	v483 = int32(61)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 220, 4))) = v483
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 244, 4))) = v483
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 264, 1))) = uint8(v458)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 276, 4))) = v483
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 296, 1))) = uint8(v458)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 320, 8))) = v445
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 232, 2))) = uint16(v458)
	base.Simd_p_v128_store(m, l0, int32(272), v18, v18__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 308, 1))) = uint8(v458)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 312, 4))) = v458
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 788, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 4)))
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 4, 4)))
	if v509 == v458 {
		goto L108
	} else {
		goto L109
	}
L105:
	;
	goto L106
L106:
	;
	if v30 == int32(0) {
		goto L199
	} else {
		goto L200
	}
L107:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v563 = v560 + v444<<(uint(int32(2))%32)
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 4)))
	if v564 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L108:
	;
	goto L107
L109:
	;
	goto L110
L110:
	;
	v514 = v509
	v517 = v508
	goto L111
L111:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 600, 4)))
	if v519 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L112:
	;
	goto L107
L113:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4)))
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 4, 4)))
	if v552 != 0 {
		v514 = v552
		v517 = v551
		goto L111
	} else {
		goto L125
	}
L114:
	;
	goto L113
L115:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 148, 4)))
	v538 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 440, 8)))
	if v538&(v536^int64(-1)) == int64(0) {
		goto L113
	} else {
		goto L124
	}
L116:
	;
	v522 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v523 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
	v536 = v522 | v523
	goto L115
L117:
	;
	goto L118
L118:
	;
	v525 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 36, 4))) = v525
	v527 = F__ZL17reset_nj_countersP4JOINP4ListI10TABLE_LISTE(m, l0, v519)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 40, 4))) = v527
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 600, 4)))
	if v530 != 0 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v531 = v527
	goto L121
L120:
	;
	v531 = v525
	goto L121
L121:
	;
	if v531 != 0 {
		goto L114
	} else {
		goto L122
	}
L122:
	;
	if v530 != 0 {
		goto L113
	} else {
		goto L123
	}
L123:
	;
	v532 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v533 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
	v536 = v532 | v533
	goto L115
L124:
	;
	goto L114
L125:
	;
	goto L112
L126:
	;
	v966 = v444
	v969 = float64(1)
	goto L103
L127:
	;
	goto L128
L128:
	;
	v569 = v26 + int32(52)
	v576 = l1
	v577 = v563
	v579 = v444
	v580 = v564
	v582 = float64(1)
	goto L129
L129:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	goto L134
L130:
	;
	v966 = v797
	v969 = v781
	goto L103
L131:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 88, 8))) = v775
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = int32(16259480)
	v781 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 8)))
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 4)))
	if v782 == int32(0) {
		goto L190
	} else {
		goto L191
	}
L132:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 40, 8))) = v712
	v764 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 24, 8))) = v764
	v767 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_div(v767, v764), v582) != 0 {
		goto L187
	} else {
		goto L188
	}
L133:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 40, 8))) = int64(4607182418800017408)
	v759 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 8)))
	v775 = v759
	goto L131
L134:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 10300, 4)))
	if v599 != 0 {
		goto L141
	} else {
		goto L142
	}
L136:
	;
	v748 = int32(m.ExcTag)
	v749 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v754 = F__ZN18Json_writer_objectD2Ev(m, v26+int32(48))
	mBase = m.M
	v755 = m.ExcPending
	if v755 != 0 {
		goto L102
	} else {
		goto L186
	}
L137:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v634 = v598 + v579*int32(296)
	F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_(m, l0, v580, v576, v631, v579, base.B2i32(v443 == int32(0)), v582, v634, v26-int32(-64))
	mBase = m.M
	v638 = m.ExcPending
	if v638 != 0 {
		goto L136
	} else {
		goto L153
	}
L138:
	;
	F__Z17trace_plan_prefixP18Json_writer_objectP4JOINjy(m, v26+int32(48), l0, v579, v576)
	mBase = m.M
	v629 = m.ExcPending
	if v629 != 0 {
		goto L136
	} else {
		goto L152
	}
L139:
	;
	if v621 == int32(0) {
		goto L137
	} else {
		goto L150
	}
L140:
	;
	v609 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 1))) = uint8(v609)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = int32(16259480)
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 4))) = v613
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 4))) = v613
	if v613 == v609 {
		goto L138
	} else {
		goto L145
	}
L141:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599)), 36, 4)))
	if v600 == int32(0) {
		goto L140
	} else {
		goto L144
	}
L142:
	;
	goto L143
L143:
	;
	v603 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 8, 1))) = uint8(v603)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = int32(16259480)
	v621 = v599
	goto L139
L144:
	;
	goto L143
L145:
	;
	goto L146
L146:
	;
	F__ZN11Json_writer12start_objectEv(m, v613)
	mBase = m.M
	v619 = m.ExcPending
	if v619 != 0 {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 10300, 4)))
	v621 = v620
	goto L139
L148:
	;
	goto L102
L149:
	;
	goto L147
L150:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 36, 4)))
	if v624 != 0 {
		goto L137
	} else {
		goto L151
	}
L151:
	;
	goto L138
L152:
	;
	goto L137
L153:
	;
	v639 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 24, 8)))
	v641 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_div(v641, v639), v582) != 0 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v645 = base.F64_mul(v582, v639)
	goto L156
L155:
	;
	v645 = v641
	goto L156
L156:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 8))) = v645
	v647 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 360, 8)))
	v648 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 48, 8)))
	v650 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v650, v648), v647) != 0 {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v654 = base.F64_add(v647, v648)
	goto L159
L158:
	;
	v654 = v650
	goto L159
L159:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 360, 8))) = v654
	F__Z19optimize_semi_joinsP4JOINyjPdS1_P8POSITION(m, l0, v576, v579, v26+int32(40), v26+int32(360), v26-int32(-64))
	mBase = m.M
	v663 = m.ExcPending
	if v663 != 0 {
		goto L136
	} else {
		goto L160
	}
L160:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 272, 4)))
	if v664 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 0, 4)))
	v705 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 440, 8)))
	v708 = v576 & (v705 ^ int64(-1))
	if base.Ui32(v447) < base.Ui32(int32(2)) {
		goto L133
	} else {
		goto L174
	}
L162:
	;
	if base.F64_eq(v645, float64(0)) != 0 {
		goto L161
	} else {
		goto L163
	}
L163:
	;
	v669 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 8)))
	v670 = base.F64_div(v669, v645)
	if base.F64_lt(v670, float64(1)) != 0 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v673 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 24, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 24, 8))) = base.F64_mul(v670, v673)
	goto L166
L165:
	;
	goto L166
L166:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 4)))
	if v676 == int32(0) {
		goto L161
	} else {
		goto L167
	}
L167:
	;
	v682 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 24, 8)))
	v683 = F__ZN18Json_writer_object3addEPKcd(m, v26+int32(48), int32(8434366), v682)
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L136
	} else {
		goto L168
	}
L168:
	;
	v686 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 8)))
	v687 = F__ZN18Json_writer_object3addEPKcd(m, v683, int32(8569421), v686)
	mBase = m.M
	v688 = m.ExcPending
	if v688 != 0 {
		goto L136
	} else {
		goto L169
	}
L169:
	;
	v689 = float64(0)
	v691 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 8, 8)))
	if base.F64_ne(v691, v689) != 0 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v694 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 24, 8)))
	v698 = base.F64_mul(base.F64_div(v694, v691), float64(100))
	goto L172
L171:
	;
	v698 = v689
	goto L172
L172:
	;
	v699 = F__ZN18Json_writer_object3addEPKcd(m, v687, int32(8680724), v698)
	mBase = m.M
	v700 = m.ExcPending
	if v700 != 0 {
		goto L136
	} else {
		goto L173
	}
L173:
	;
	goto L161
L174:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 272, 4)))
	if v709 != 0 {
		goto L133
	} else {
		goto L175
	}
L175:
	;
	v712 = F__ZL28table_after_join_selectivityP4JOINjP13st_join_tableyPd(m, l0, v579, v580, v708, v26+int32(32))
	mBase = m.M
	v713 = m.ExcPending
	if v713 != 0 {
		goto L136
	} else {
		goto L176
	}
L176:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 10300, 4)))
	if v714 == int32(0) {
		goto L132
	} else {
		goto L177
	}
L177:
	;
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 36, 4)))
	if v717 != 0 {
		goto L132
	} else {
		goto L178
	}
L178:
	;
	if base.F64_eq(v712, float64(1)) != 0 {
		goto L132
	} else {
		goto L179
	}
L179:
	;
	v723 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 32, 8)))
	v724 = F__ZN18Json_writer_object3addEPKcd(m, v26+int32(48), int32(8434369), v723)
	mBase = m.M
	v725 = m.ExcPending
	if v725 != 0 {
		goto L136
	} else {
		goto L180
	}
L180:
	;
	v727 = F__ZN18Json_writer_object3addEPKcd(m, v724, int32(8408068), v712)
	mBase = m.M
	v728 = m.ExcPending
	if v728 != 0 {
		goto L136
	} else {
		goto L181
	}
L181:
	;
	v729 = float64(0)
	v731 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 8, 8)))
	if base.F64_ne(v731, v729) != 0 {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v734 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 24, 8)))
	v738 = base.F64_mul(base.F64_div(v734, v731), float64(100))
	goto L184
L183:
	;
	v738 = v729
	goto L184
L184:
	;
	v739 = F__ZN18Json_writer_object3addEPKcd(m, v727, int32(8680727), v738)
	mBase = m.M
	v740 = m.ExcPending
	if v740 != 0 {
		goto L136
	} else {
		goto L185
	}
L185:
	;
	goto L132
L186:
	;
	{
		m.ExcTag = uint32(v748)
		m.ExcVals[0] = uint64(v749)
		m.ExcPending = 1
	}
	goto L102
L187:
	;
	v771 = base.F64_mul(v582, v764)
	goto L189
L188:
	;
	v771 = v767
	goto L189
L189:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 40, 8))) = v771
	v775 = v771
	goto L131
L190:
	;
	v797 = v579 + int32(1)
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 4, 4)))
	if v800 != 0 {
		v576 = v708
		v577 = v577 + int32(4)
		v579 = v797
		v580 = v800
		v582 = v781
		goto L129
	} else {
		goto L198
	}
L191:
	;
	v785 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 1))))
	if v785&int32(1) != 0 {
		goto L190
	} else {
		goto L192
	}
L192:
	;
	goto L193
L193:
	;
	F__ZN11Json_writer10end_objectEv(m, v782)
	mBase = m.M
	v789 = m.ExcPending
	if v789 != 0 {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	goto L190
L195:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v795 = m.ExcPending
	if v795 != 0 {
		goto L102
	} else {
		goto L197
	}
L196:
	;
	goto L194
L197:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L198:
	;
	goto L130
L199:
	;
	v803 = int32(7)
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v806 = v804 - v805
	if base.Ui32(v803) < base.Ui32(v806) {
		goto L202
	} else {
		goto L203
	}
L200:
	;
	v813 = v30
	goto L201
L201:
	;
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	if v814 == int32(0) {
		goto L205
	} else {
		goto L206
	}
L202:
	;
	v811 = v803
	goto L204
L203:
	;
	v811 = v806 + int32(1)
	goto L204
L204:
	;
	v813 = v811
	goto L201
L205:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 360, 8))) = int64(9218868437227405311)
	v823 = int32(0)
	v824 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 1))))
	if v824 != int32(1) {
		v940 = v823
		v941 = v7
		goto L209
	} else {
		goto L210
	}
L206:
	;
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 2188, 4)))
	if base.Ui32(v813) < base.Ui32(v817) {
		goto L205
	} else {
		goto L207
	}
L207:
	;
	v819 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 1))) = uint8(v819)
	goto L205
L208:
	;
	v1177 = int32(1)
	goto L10
L209:
	;
	v942 = F__ZL13greedy_searchP4JOINyjj(m, l0, l1, v813, v29)
	mBase = m.M
	v943 = m.ExcPending
	if v943 != 0 {
		goto L102
	} else {
		goto L250
	}
L210:
	;
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	if v827 != 0 {
		v940 = v823
		v941 = v7
		goto L209
	} else {
		goto L211
	}
L211:
	;
	v828 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v830 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v829)), 440, 8)))
	if v828&v830 != int64(0) {
		v940 = v823
		v941 = v7
		goto L209
	} else {
		goto L212
	}
L212:
	;
	goto L215
L213:
	;
	v930 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 8)))
	v933 = F__ZN17Json_writer_arrayD2Ev(m, v26+int32(48))
	mBase = m.M
	v934 = m.ExcPending
	if v934 != 0 {
		goto L102
	} else {
		goto L248
	}
L214:
	;
	v924 = F__ZN17Json_writer_arrayD2Ev(m, v26+int32(48))
	mBase = m.M
	v925 = m.ExcPending
	if v925 != 0 {
		goto L102
	} else {
		goto L246
	}
L215:
	;
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 10300, 4)))
	if v835 != 0 {
		goto L224
	} else {
		goto L225
	}
L217:
	;
	v913 = int32(m.ExcTag)
	v914 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v919 = F__ZN18Json_writer_objectD2Ev(m, v26-int32(-64))
	mBase = m.M
	v920 = m.ExcPending
	if v920 != 0 {
		goto L102
	} else {
		goto L245
	}
L218:
	;
	v891 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))) = uint8(v891)
	goto L238
L219:
	;
	v875 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 1))) = uint8(v875)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = int32(16764744)
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 4))) = v879
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 4))) = v879
	if v879 == v875 {
		goto L218
	} else {
		goto L235
	}
L220:
	;
	v869 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 1))) = uint8(v869)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = int32(16764744)
	goto L218
L221:
	;
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v862)), 36, 4)))
	if v864 == int32(0) {
		goto L219
	} else {
		goto L234
	}
L222:
	;
	if v858 == int32(0) {
		goto L220
	} else {
		goto L233
	}
L223:
	;
	v845 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 1))) = uint8(v845)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4))) = int32(16259480)
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 72, 4))) = v849
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 4))) = v849
	if v849 == v845 {
		v862 = v835
		goto L221
	} else {
		goto L228
	}
L224:
	;
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 36, 4)))
	if v836 == int32(0) {
		goto L223
	} else {
		goto L227
	}
L225:
	;
	goto L226
L226:
	;
	v839 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 76, 1))) = uint8(v839)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 68, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 64, 4))) = int32(16259480)
	v858 = v835
	goto L222
L227:
	;
	goto L226
L228:
	;
	goto L229
L229:
	;
	F__ZN11Json_writer12start_objectEv(m, v849)
	mBase = m.M
	v855 = m.ExcPending
	if v855 != 0 {
		goto L231
	} else {
		goto L232
	}
L230:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 10300, 4)))
	v858 = v857
	goto L222
L231:
	;
	goto L102
L232:
	;
	goto L230
L233:
	;
	v862 = v858
	goto L221
L234:
	;
	goto L220
L235:
	;
	v885 = F__ZN11Json_writer10add_memberEPKc(m, v879, int32(8594202))
	mBase = m.M
	v886 = m.ExcPending
	if v886 != 0 {
		goto L217
	} else {
		goto L236
	}
L236:
	;
	F__ZN11Json_writer11start_arrayEv(m, v879)
	mBase = m.M
	v888 = m.ExcPending
	if v888 != 0 {
		goto L217
	} else {
		goto L237
	}
L237:
	;
	goto L218
L238:
	;
	v893 = F__ZL13greedy_searchP4JOINyjj(m, l0, l1, v813, v29)
	mBase = m.M
	v894 = m.ExcPending
	if v894 != 0 {
		goto L240
	} else {
		goto L241
	}
L240:
	;
	v902 = int32(m.ExcTag)
	v903 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v908 = F__ZN17Json_writer_arrayD2Ev(m, v26+int32(48))
	mBase = m.M
	v909 = m.ExcPending
	if v909 != 0 {
		goto L217
	} else {
		goto L244
	}
L241:
	;
	v895 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))) = uint8(v895)
	if v893 != 0 {
		goto L214
	} else {
		goto L242
	}
L242:
	;
	v899 = F__Z33join_limit_shortcut_finalize_planP4JOINPd(m, l0, v26+int32(360))
	mBase = m.M
	v900 = m.ExcPending
	if v900 != 0 {
		goto L240
	} else {
		goto L243
	}
L243:
	;
	goto L213
L244:
	;
	{
		m.ExcTag = uint32(v902)
		m.ExcVals[0] = uint64(v903)
		m.ExcPending = 1
	}
	goto L217
L245:
	;
	{
		m.ExcTag = uint32(v913)
		m.ExcVals[0] = uint64(v914)
		m.ExcPending = 1
	}
	goto L102
L246:
	;
	v928 = F__ZN18Json_writer_objectD2Ev(m, v26-int32(-64))
	mBase = m.M
	v929 = m.ExcPending
	if v929 != 0 {
		goto L102
	} else {
		goto L247
	}
L247:
	;
	goto L208
L248:
	;
	v937 = F__ZN18Json_writer_objectD2Ev(m, v26-int32(-64))
	mBase = m.M
	v938 = m.ExcPending
	if v938 != 0 {
		goto L102
	} else {
		goto L249
	}
L249:
	;
	v940 = v899
	v941 = v930
	goto L209
L250:
	;
	if v942 != 0 {
		goto L208
	} else {
		goto L251
	}
L251:
	;
	if v940 == int32(0) {
		goto L11
	} else {
		goto L252
	}
L252:
	;
	v946 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 360, 8)))
	v947 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 8)))
	if base.F64_lt(v946, v947) == int32(0) {
		goto L11
	} else {
		goto L253
	}
L253:
	;
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v953 = v951 * int32(296)
	if v953 != 0 {
		goto L254
	} else {
		goto L255
	}
L254:
	;
	v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	base.MemoryCopy(m, v954, v940, v953)
	goto L256
L255:
	;
	goto L256
L256:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 8))) = v941
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 8))) = v946
	goto L11
L257:
	;
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v988+v989*int32(296))), 0, 4)))
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v993)), 0, 4)))
	if v985 == v994 {
		goto L12
	} else {
		goto L258
	}
L258:
	;
	v998 = base.F64_convert_i64_u(base.I64_trunc_sat_f64_u(v969))
	v1003 = F_log2(m, base.F64_add(v998, float64(1)))
	mBase = m.M
	goto L259
L259:
	;
	v1006 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475488, 0, 8)))
	v1008 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475520, 0, 8)))
	v1011 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27475512, 0, 8)))
	v1014 = base.F64_add(base.F64_mul(v969, base.F64_add(base.F64_add(v1006, v1008), v1011)), base.F64_mul(base.F64_mul(v998, float64(2.7046e-06)), v1003))
	v1015 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 10300, 4)))
	if v1015 == int32(0) {
		goto L13
	} else {
		goto L260
	}
L260:
	;
	v1018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 36, 4)))
	if v1018 != 0 {
		goto L13
	} else {
		goto L261
	}
L261:
	;
	v1019 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 60, 1))) = uint8(v1019)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4))) = int32(16259480)
	v1023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1015)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 56, 4))) = v1023
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 52, 4))) = v1023
	if v1023 != 0 {
		goto L262
	} else {
		goto L263
	}
L262:
	;
	F__ZN11Json_writer12start_objectEv(m, v1023)
	mBase = m.M
	v1027 = m.ExcPending
	if v1027 != 0 {
		goto L102
	} else {
		goto L265
	}
L263:
	;
	goto L264
L264:
	;
	goto L266
L265:
	;
	goto L264
L266:
	;
	v1031 = F__ZN18Json_writer_object3addEPKcd(m, v26+int32(48), int32(8600920), v1014)
	mBase = m.M
	v1032 = m.ExcPending
	if v1032 != 0 {
		goto L268
	} else {
		goto L269
	}
L267:
	;
	goto L101
L268:
	;
	v1033 = int32(m.ExcTag)
	v1034 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v26
	v1039 = F__ZN18Json_writer_objectD2Ev(m, v26+int32(48))
	mBase = m.M
	v1040 = m.ExcPending
	if v1040 != 0 {
		goto L102
	} else {
		goto L270
	}
L269:
	;
	goto L267
L270:
	;
	{
		m.ExcTag = uint32(v1033)
		m.ExcVals[0] = uint64(v1034)
		m.ExcPending = 1
	}
	goto L102
L271:
	;
	{
		m.ExcTag = uint32(v1065)
		m.ExcVals[0] = uint64(v1066)
		m.ExcPending = 1
	}
	goto L16
L272:
	;
	{
		m.ExcTag = uint32(v1095)
		m.ExcVals[0] = uint64(v1096)
		m.ExcPending = 1
	}
	goto L8
L273:
	;
	goto L13
L274:
	;
	v1115 = base.F64_add(v1014, v1109)
	goto L276
L275:
	;
	v1115 = v1111
	goto L276
L276:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 360, 8))) = v1115
	goto L12
L277:
	;
	v1122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v1123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	base.MemoryCopy(m, v1122, v1123, v1121)
	goto L279
L278:
	;
	goto L279
L279:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 8))) = v969
	v1126 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 360, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 8))) = v1126
	goto L11
L280:
	;
	goto L283
L281:
	;
	goto L282
L282:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))) = int32(16259480)
	if v131 != 0 {
		goto L288
	} else {
		goto L289
	}
L283:
	;
	F__ZN11Json_writer9end_arrayEv(m, v130)
	mBase = m.M
	v1179 = m.ExcPending
	if v1179 != 0 {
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
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v1185 = m.ExcPending
	if v1185 != 0 {
		goto L8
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
L288:
	;
	goto L291
L289:
	;
	goto L290
L290:
	;
	m.G0 = v26 + int32(368)
	return v1177
L291:
	;
	F__ZN11Json_writer10end_objectEv(m, v131)
	mBase = m.M
	v1189 = m.ExcPending
	if v1189 != 0 {
		goto L293
	} else {
		goto L294
	}
L292:
	;
	goto L290
L293:
	;
	m.ExcPending = 0
	m.G0 = v26
	F__ZSt9terminatev(m)
	mBase = m.M
	v1195 = m.ExcPending
	if v1195 != 0 {
		goto L8
	} else {
		goto L295
	}
L294:
	;
	goto L292
L295:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z11fseg_createP11fil_space_tmP5mtr_tP7dberr_tbP11buf_block_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v62 int32
	_ = v62
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v180 int64
	_ = v180
	var v186 int32
	_ = v186
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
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
	var v247 int32
	_ = v247
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v283 int64
	_ = v283
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v338 int64
	_ = v338
	var v343 int32
	_ = v343
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v384 int32
	_ = v384
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v441 int32
	_ = v441
	var v444 int64
	_ = v444
	var v445 int64
	_ = v445
	var v447 int64
	_ = v447
	var v449 int64
	_ = v449
	var v452 int64
	_ = v452
	var v454 int64
	_ = v454
	var v456 int64
	_ = v456
	var v458 int64
	_ = v458
	var v479 int64
	_ = v479
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v527 int64
	_ = v527
	var v530 int64
	_ = v530
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v541 int32
	_ = v541
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v569 int32
	_ = v569
	var v573 int64
	_ = v573
	var v574 int32
	_ = v574
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v601 int32
	_ = v601
	var v606 int64
	_ = v606
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v637 int32
	_ = v637
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v651 int32
	_ = v651
	var v664 int32
	_ = v664
	var v672 int32
	_ = v672
	var v682 int32
	_ = v682
	var v687 int32
	_ = v687
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v713 int32
	_ = v713
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v723 int64
	_ = v723
	var v726 int64
	_ = v726
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v737 int32
	_ = v737
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v753 int32
	_ = v753
	var v765 int32
	_ = v765
	var v769 int64
	_ = v769
	var v770 int32
	_ = v770
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v797 int32
	_ = v797
	var v800 int64
	_ = v800
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v816 int32
	_ = v816
	var v825 int32
	_ = v825
	var v840 int32
	_ = v840
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v865 int32
	_ = v865
	var v880 int32
	_ = v880
	var v883 int32
	_ = v883
	var v889 int32
	_ = v889
	var v895 int32
	_ = v895
	var v903 int32
	_ = v903
	v7 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4))) = v7
	F__ZN5mtr_t12x_lock_spaceEP11fil_space_t(m, l2, l0)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v31 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
	v33 = v31 << (uint(int64(32)) % 64)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v37 != 0 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L4:
	;
	m.G0 = v23 + int32(16)
	return v903
L5:
	;
	v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	if v880 == int32(0) {
		v903 = v865
		goto L4
	} else {
		goto L191
	}
L6:
	;
	v125 = l5
	v129 = v7
	v137 = v7
	goto L33
L7:
	;
	if v72 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L8:
	;
	goto L7
L9:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v39 = v38
	v43 = v37
	goto L12
L10:
	;
	goto L11
L11:
	;
	v72 = int32(0)
	goto L8
L12:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(4))), 0, 4)))
	v48 = v46 & int32(-17)
	if base.B2i32(v48 != int32(2))&base.B2i32(int32(4) != v48) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 8)))
	if v56 == v33 {
		v72 = v55
		goto L8
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v62 = v43 - int32(1)
	if v62 != 0 {
		v39 = v39 + int32(8)
		v43 = v62
		goto L12
	} else {
		goto L18
	}
L17:
	;
	goto L16
L18:
	;
	goto L13
L19:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v76&int32(16) != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	v118 = v72
	goto L6
L22:
	;
	goto L24
L23:
	;
	goto L25
L24:
	;
	v92 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v33, int32(4), int32(0), int32(16), l2, l3)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L1
	} else {
		goto L28
	}
L25:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	if v92 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v865 = int32(0)
	goto L5
L30:
	;
	goto L31
L31:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 168, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 38, 4)))
	v105 = int32(8)
	if v97 == int32(base.Ui32((v99^base.I32_rotr(v99, int32(16)))&int32(-16711936))>>(uint(v105)%32))^base.I32_rotr(v99, v105) {
		v118 = v92
		goto L6
	} else {
		goto L32
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(37)
	v865 = int32(0)
	goto L5
L33:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 168, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 134, 4)))
	if v141 != 0 {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 168, 4)))
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 168, 4)))
	v846 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, l2, v825, v840+l1+int32(8), v427-v844)
	mBase = m.M
	v847 = m.ExcPending
	if v847 != 0 {
		goto L1
	} else {
		goto L188
	}
L35:
	;
	if v427 != 0 {
		goto L97
	} else {
		goto L98
	}
L36:
	;
	if v406 != int32(63) {
		v427 = v404
		v430 = v407
		goto L35
	} else {
		goto L95
	}
L37:
	;
	v167 = v140
	goto L39
L38:
	;
	v145 = F__ZL19fsp_alloc_free_pageP11fil_space_tjP5mtr_tS2_P7dberr_t(m, l0, int32(0), l2, l2, v23+int32(12))
	mBase = m.M
	v146 = m.ExcPending
	if v146 != 0 {
		goto L1
	} else {
		goto L41
	}
L39:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 138, 4)))
	v169 = int32(16)
	v174 = int32(8)
	v180 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v186&v169 != 0 {
		goto L49
	} else {
		goto L50
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v161
	if v161 != 0 {
		v404 = int32(0)
		v406 = v161
		v407 = v129
		goto L36
	} else {
		goto L47
	}
L41:
	;
	if v145 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	v161 = v149
	goto L40
L43:
	;
	goto L44
L44:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 168, 4)))
	F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EtEEbRK11buf_block_tPvT1_(m, l2, v145, v150+int32(24), int32(3))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v159 = F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m, v118, int32(134), v145, int32(38), v158, l2)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L1
	} else {
		goto L46
	}
L46:
	;
	v161 = v159
	goto L40
L47:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 168, 4)))
	v167 = v164
	goto L39
L48:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v404 = v384
	v406 = v397
	v407 = v392
	goto L36
L49:
	;
	goto L51
L50:
	;
	goto L52
L51:
	;
	v202 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, base.I64_extend_i32_u(int32(base.Ui32((v168^base.I32_rotr(v168, v169))&int32(-16711936))>>(uint(v174)%32))^base.I32_rotr(v168, v174))|v180<<(uint(int64(32))%64), int32(4), int32(0), int32(16), l2, l3)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L1
	} else {
		goto L55
	}
L52:
	;
	goto L54
L54:
	;
	goto L51
L55:
	;
	if v202 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v384 = int32(0)
	v392 = v129
	goto L48
L57:
	;
	goto L58
L58:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	if v206&int32(16) != 0 {
		v217 = v206
		goto L59
	} else {
		goto L60
	}
L59:
	;
	if v217&int32(16) != 0 {
		goto L64
	} else {
		goto L65
	}
L60:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 168, 4)))
	v210 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 24, 2))))
	if v210 == int32(768) {
		v217 = v206
		goto L59
	} else {
		goto L61
	}
L61:
	;
	F__Z20fil_block_reset_typeRK11buf_block_tmP5mtr_t(m, v202, int32(3), l2)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L1
	} else {
		goto L62
	}
L62:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v217 = v216
	goto L59
L63:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	if base.Ui32(int32(14)) <= base.Ui32(v247) {
		goto L71
	} else {
		goto L72
	}
L64:
	;
	v224 = v217&int32(15) - int32(3)
	if base.Ui32(int32(5)) <= base.Ui32(v224) {
		v243 = int32(-60)
		goto L63
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v234 = int32(base.Ui32(v217)>>(uint(int32(1))%32)) & int32(7)
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v234 != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v229 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224<<(uint(int32(1))%32))), 16875420, 2))))
	v243 = v229
	goto L63
L68:
	;
	v238 = int32(512) << (uint(v234) % 32)
	goto L70
L69:
	;
	v238 = v237
	goto L70
L70:
	;
	v243 = v238 - int32(60)
	goto L63
L71:
	;
	v255 = int32(192)
	goto L73
L72:
	;
	v255 = int32(base.Ui32(int32(524288))>>(uint(v247)%32))<<(uint(int32(2))%32) - int32(-64)
	goto L73
L73:
	;
	v256 = base.I32_div_u_s(v243, v255)
	if base.Ui32(v243) < base.Ui32(v255) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	if base.Ui32(v269) < base.Ui32(v256) {
		goto L84
	} else {
		goto L85
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(37)
	v427 = int32(0)
	v430 = v129
	goto L35
L76:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 168, 4)))
	v260 = v258 + int32(50)
	v269 = int32(1)
	v270 = v260
	v271 = v260 + v255
	goto L77
L77:
	;
	v283 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 8)))
	if v283 != int64(0) {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	if base.Ui32(v269-int32(1)) < base.Ui32(v256) {
		goto L74
	} else {
		goto L83
	}
L79:
	;
	if base.Ui32(v269) < base.Ui32(v256) {
		v269 = v269 + int32(1)
		v270 = v270 + v255
		v271 = v271 + v255
		goto L77
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	goto L78
L82:
	;
	goto L75
L83:
	;
	goto L75
L84:
	;
	v324 = v269
	v326 = v271
	goto L87
L85:
	;
	goto L86
L86:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	v368 = F__Z11flst_removeP11buf_block_ttS0_tjP5mtr_t(m, v118, int32(134), v202, int32(38), v367, l2)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L1
	} else {
		goto L91
	}
L87:
	;
	v338 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 8)))
	if v338 == int64(0) {
		v384 = v270
		v392 = v202
		goto L48
	} else {
		goto L89
	}
L88:
	;
	goto L86
L89:
	;
	v343 = v324 + int32(1)
	if base.Ui32(v343) < base.Ui32(v256) {
		v324 = v343
		v326 = v326 + v255
		goto L87
	} else {
		goto L90
	}
L90:
	;
	goto L88
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v368
	v371 = int32(0)
	if v368 != 0 {
		v404 = v371
		v406 = v368
		v407 = v129
		goto L36
	} else {
		goto L92
	}
L92:
	;
	v374 = F__Z13flst_add_lastP11buf_block_ttS0_tjP5mtr_t(m, v118, int32(118), v202, int32(38), v367, l2)
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L1
	} else {
		goto L93
	}
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v374
	if v374 != 0 {
		v404 = v371
		v406 = v374
		v407 = v129
		goto L36
	} else {
		goto L94
	}
L94:
	;
	v384 = v270
	v392 = v202
	goto L48
L95:
	;
	v865 = int32(0)
	goto L5
L96:
	;
	goto L34
L97:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 168, 4)))
	v444 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 110, 8)))
	v445 = int64(56)
	v447 = int64(65280)
	v449 = int64(40)
	v452 = int64(16711680)
	v454 = int64(24)
	v456 = int64(4278190080)
	v458 = int64(8)
	v479 = v444<<(uint(v445)%64) | v444&v447<<(uint(v449)%64) | (v444&v452<<(uint(v454)%64) | v444&v456<<(uint(v458)%64)) | (int64(base.Ui64(v444)>>(uint(v458)%64))&v456 | int64(base.Ui64(v444)>>(uint(v454)%64))&v452 | (int64(base.Ui64(v444)>>(uint(v449)%64))&v447 | int64(base.Ui64(v444)>>(uint(v445)%64))))
	F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m, l2, v118, v441+int32(110), v479+int64(1))
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L1
	} else {
		goto L100
	}
L98:
	;
	v664 = int32(0)
	goto L99
L99:
	;
	v672 = v664
	v682 = v137
	goto L146
L100:
	;
	F__ZN5mtr_t5writeILj8ELNS_10write_typeE1EyEEbRK11buf_block_tPvT1_(m, l2, v430, v427, v479)
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L1
	} else {
		goto L101
	}
L101:
	;
	F__Z9flst_initRK11buf_block_tPhP5mtr_t(m, v430, v427+int32(12), l2)
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L1
	} else {
		goto L102
	}
L102:
	;
	F__Z9flst_initRK11buf_block_tPhP5mtr_t(m, v430, v427+int32(28), l2)
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L1
	} else {
		goto L103
	}
L103:
	;
	F__Z9flst_initRK11buf_block_tPhP5mtr_t(m, v430, v427+int32(44), l2)
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L1
	} else {
		goto L104
	}
L104:
	;
	F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m, l2, v430, v427+int32(60), int32(16875232), int32(4))
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L1
	} else {
		goto L105
	}
L105:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 168, 4)))
	v509 = (v427-v504)&int32(65535) - int32(-64)
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621284, 0, 4)))
	v516 = int32(base.Ui32(int32(524288))>>(uint(v513)%32)) << (uint(int32(2)) % 32)
	if base.Ui32(int32(14)) <= base.Ui32(v513) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v519 = int32(128)
	goto L108
L107:
	;
	v519 = v516
	goto L108
L108:
	;
	if v519 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	base.MemoryFill(m, v504+v509, int32(255), v519)
	goto L111
L110:
	;
	goto L111
L111:
	;
	v527 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v527) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	v601 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v601&int32(1) == int32(0) {
		goto L130
	} else {
		goto L131
	}
L113:
	;
	v530 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v430, int32(16), 8))), uint64(v530))
	goto L112
L114:
	;
	goto L115
L115:
	;
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v535 = v533 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v535)
	if v533&int32(3) == int32(1) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	goto L112
L117:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v541 == int32(0) {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v549 = v546
	v550 = v541 << (uint(int32(3)) % 32)
	goto L119
L119:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 0, 4)))
	if v553 != v430 {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	goto L116
L121:
	;
	v585 = int32(8)
	v588 = v550 - v585
	if v588 != 0 {
		v549 = v549 + v585
		v550 = v588
		goto L119
	} else {
		goto L129
	}
L122:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549+int32(4))), 0, 4)))
	if v557&int32(6) == int32(0) {
		goto L121
	} else {
		goto L123
	}
L123:
	;
	if v557&int32(16) != 0 {
		goto L116
	} else {
		goto L124
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549+int32(4))), 0, 4))) = v557 | int32(16)
	v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v569&int32(8) != 0 {
		goto L116
	} else {
		goto L125
	}
L125:
	;
	v573 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v430, int32(16), 8)))))
	v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v573) < base.Ui64(int64(2)) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v581 = int32(8)
	goto L128
L127:
	;
	v581 = int32(0)
	goto L128
L128:
	;
	v582 = v574&int32(247) | v581
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v582)
	goto L112
L129:
	;
	goto L120
L130:
	;
	v606 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 8)))
	if base.Ui32(v519) < base.Ui32(int32(16512)) {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	goto L132
L132:
	;
	if v125 != 0 {
		v825 = v125
		goto L96
	} else {
		goto L145
	}
L133:
	;
	v612 = int32(3)
	goto L135
L134:
	;
	v612 = int32(4)
	goto L135
L135:
	;
	v614 = base.B2i32(base.Ui32(v519) < base.Ui32(int32(128)))
	if base.Ui32(v519) < base.Ui32(int32(128)) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v615 = int32(2)
	goto L138
L137:
	;
	v615 = v612
	goto L138
L138:
	;
	v616 = F__ZN5mtr_t9log_writeILh64EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v606, v430, v615, v509)
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L1
	} else {
		goto L139
	}
L139:
	;
	if base.Ui32(v519) < base.Ui32(int32(128)) {
		v641 = v616
		v642 = v516
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v643 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 1, 1))) = uint8(v643)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v641)), 0, 1))) = uint8(v642)
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 516, 4))) = v641 - v646 - int32(6)
	v651 = v519 + v509
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v651)
	goto L132
L141:
	;
	if base.Ui32(v519) <= base.Ui32(int32(16511)) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v620 = int32(128)
	v621 = v519 - v620
	v625 = int32(base.Ui32(v621)>>(uint(int32(8))%32)) | v620
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 1))) = uint8(v625)
	v641 = v616 + int32(1)
	v642 = v621
	goto L140
L143:
	;
	goto L144
L144:
	;
	v630 = v519 - int32(16512)
	v632 = int32(base.Ui32(v630) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 1, 1))) = uint8(v632)
	v637 = int32(base.Ui32(v630)>>(uint(int32(16))%32)) | int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 1))) = uint8(v637)
	v641 = v616 + int32(2)
	v642 = v630
	goto L140
L145:
	;
	v664 = int32(1)
	goto L99
L146:
	;
	if v672 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	v672 = int32(1)
	v682 = v695
	goto L146
L149:
	;
	if l4 != 0 {
		goto L152
	} else {
		goto L153
	}
L150:
	;
	goto L151
L151:
	;
	v703 = F__ZL24fseg_alloc_free_page_lowP11fil_space_tPhP11buf_block_tjhP5mtr_tS5_P7dberr_t(m, l0, v427, v430, int32(0), int32(111), l2, l2, l3)
	mBase = m.M
	v704 = m.ExcPending
	if v704 != 0 {
		goto L1
	} else {
		goto L160
	}
L152:
	;
	v696 = int32(0)
	if v427 == v696 {
		v865 = v696
		goto L5
	} else {
		goto L158
	}
L153:
	;
	if v682 != 0 {
		goto L152
	} else {
		goto L154
	}
L154:
	;
	v687 = int32(0)
	v692 = F__Z24fsp_reserve_free_extentsPjP11fil_space_tj13fsp_reserve_tP5mtr_tj(m, v23+int32(8), l0, int32(2), v687, l2)
	mBase = m.M
	v693 = m.ExcPending
	if v693 != 0 {
		goto L1
	} else {
		goto L155
	}
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v692
	if v692 != 0 {
		v903 = v687
		goto L4
	} else {
		goto L156
	}
L156:
	;
	v695 = int32(1)
	if v427 != 0 {
		goto L148
	} else {
		goto L157
	}
L157:
	;
	v125 = v687
	v129 = v430
	v137 = v695
	goto L33
L158:
	;
	v699 = F__ZL18fsp_free_seg_inodeP11fil_space_tPhP11buf_block_tP5mtr_t(m, l0, v427, v430, l2)
	mBase = m.M
	v700 = m.ExcPending
	if v700 != 0 {
		goto L1
	} else {
		goto L159
	}
L159:
	;
	v865 = v696
	goto L5
L160:
	;
	if v703 != 0 {
		goto L161
	} else {
		goto L162
	}
L161:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 168, 4)))
	v707 = v705 + int32(25)
	v708 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v708&int32(1) == int32(0) {
		goto L164
	} else {
		goto L165
	}
L162:
	;
	goto L163
L163:
	;
	v672 = int32(0)
	goto L146
L164:
	;
	v713 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 0, 1))))
	if v713 == int32(6) {
		v825 = v703
		goto L96
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	v716 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 0, 1))) = uint8(v716)
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 168, 4)))
	v723 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v723) {
		goto L169
	} else {
		goto L170
	}
L167:
	;
	goto L166
L168:
	;
	v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v797&int32(1) != 0 {
		v825 = v703
		goto L96
	} else {
		goto L186
	}
L169:
	;
	v726 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v703, int32(16), 8))), uint64(v726))
	goto L168
L170:
	;
	goto L171
L171:
	;
	v729 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	v731 = v729 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v731)
	if v729&int32(3) == int32(1) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	goto L168
L173:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v737 == int32(0) {
		goto L172
	} else {
		goto L174
	}
L174:
	;
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v745 = v742
	v746 = v737 << (uint(int32(3)) % 32)
	goto L175
L175:
	;
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 0, 4)))
	if v749 != v703 {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	goto L172
L177:
	;
	v781 = int32(8)
	v784 = v746 - v781
	if v784 != 0 {
		v745 = v745 + v781
		v746 = v784
		goto L175
	} else {
		goto L185
	}
L178:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745+int32(4))), 0, 4)))
	if v753&int32(6) == int32(0) {
		goto L177
	} else {
		goto L179
	}
L179:
	;
	if v753&int32(16) != 0 {
		goto L172
	} else {
		goto L180
	}
L180:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745+int32(4))), 0, 4))) = v753 | int32(16)
	v765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if v765&int32(8) != 0 {
		goto L172
	} else {
		goto L181
	}
L181:
	;
	v769 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v703, int32(16), 8)))))
	v770 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))))
	if base.Ui64(v769) < base.Ui64(int64(2)) {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v777 = int32(8)
	goto L184
L183:
	;
	v777 = int32(0)
	goto L184
L184:
	;
	v778 = v770&int32(247) | v777
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 6, 1))) = uint8(v778)
	goto L168
L185:
	;
	goto L176
L186:
	;
	v800 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 0, 8)))
	v801 = int32(1)
	v803 = v707 - v718
	v806 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, l2, v800, v703, v801, v801, v803&int32(65535))
	mBase = m.M
	v807 = m.ExcPending
	if v807 != 0 {
		goto L1
	} else {
		goto L187
	}
L187:
	;
	v808 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 1))) = uint8(v808)
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 516, 4))) = v806 - v810 - int32(7)
	v816 = v803 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))) = uint16(v816)
	v825 = v703
	goto L96
L188:
	;
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 168, 4)))
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 4)))
	v853 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l2, v825, v848+l1+int32(4), v852)
	mBase = m.M
	v854 = m.ExcPending
	if v854 != 0 {
		goto L1
	} else {
		goto L189
	}
L189:
	;
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 168, 4)))
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v858 = F__ZN5mtr_t5writeILj4ELNS_10write_typeE1EjEEbRK11buf_block_tPvT1_(m, l2, v825, v855+l1, v857)
	mBase = m.M
	v859 = m.ExcPending
	if v859 != 0 {
		goto L1
	} else {
		goto L190
	}
L190:
	;
	v865 = v825
	goto L5
L191:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if base.Ui32(v883) < base.Ui32(v880) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	goto L195
L193:
	;
	goto L194
L194:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v883 - v880
	v903 = v865
	goto L4
L195:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8668956), int32(8595107), int32(487))
	mBase = m.M
	v889 = m.ExcPending
	if v889 != 0 {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	m.ExcPending = 0
	m.G0 = v23
	F__ZSt9terminatev(m)
	mBase = m.M
	v895 = m.ExcPending
	if v895 != 0 {
		goto L1
	} else {
		goto L199
	}
L198:
	;
	goto L3
L199:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
