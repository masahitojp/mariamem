package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL21fix_net_write_timeoutP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	if l2 != int32(2) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2184, 4)))
		F_my_net_set_write_timeout(m, l1+int32(576), v8)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		return int32(0)
	}
}
func F__ZL21fk_info_append_fieldsP3THDP6StringP4ListI25st_mysql_const_lex_stringE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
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
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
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
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v12 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v43 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v42 = v4
	goto L1
L3:
	;
	goto L4
L4:
	;
	v17 = v12
	v18 = v11
	v20 = v4
	goto L5
L5:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(4))), 0, 4)))
	v25 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l1, v21, v24)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v42 = v34
	goto L1
L7:
	;
	return int32(0)
L8:
	;
	v31 = F__ZN6String6appendEPKcm(m, l1, int32(8930938), int32(2))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v34 = v20 | (v25 | v31)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if v36 != 0 {
		v17 = v36
		v18 = v35
		v20 = v34
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	m.G0 = v9 + int32(16)
	return v42 & int32(1)
L12:
	;
	v47 = v43 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 104, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 92, 4)))
	v56 = m.T0[v55].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v49, v50, v50+v47, v47, v9+int32(4))
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L7
	} else {
		goto L13
	}
L13:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v59 = v58 - v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v59
	if v50 == v58 {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v63 = v59 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v63
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 104, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 92, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v65, v66, v63+v66, v63, v9+int32(4))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L7
	} else {
		goto L15
	}
L15:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v74 - v66
	goto L11
}
func F__ZL21fts_optimize_callbackPv(m *base.Module, l0 int32) {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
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
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v118 int64
	_ = v118
	var v121 int32
	_ = v121
	var v122 int64
	_ = v122
	var v124 int64
	_ = v124
	var v129 int64
	_ = v129
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v172 int64
	_ = v172
	var v175 int32
	_ = v175
	var v176 int64
	_ = v176
	var v178 int64
	_ = v178
	var v185 int32
	_ = v185
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v216 int64
	_ = v216
	var v219 int32
	_ = v219
	var v220 int64
	_ = v220
	var v222 int64
	_ = v222
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int64
	_ = v257
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v340 int64
	_ = v340
	var v343 int32
	_ = v343
	var v344 int64
	_ = v344
	var v346 int64
	_ = v346
	var v352 int64
	_ = v352
	var v354 float64
	_ = v354
	var v356 int32
	_ = v356
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v523, v523__h uint64
	_, _ = v523, v523__h
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v589 int32
	_ = v589
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v641 int32
	_ = v641
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v684 int32
	_ = v684
	var v689 int32
	_ = v689
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v724 int32
	_ = v724
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v793 int32
	_ = v793
	var v795 int32
	_ = v795
	var v800 int64
	_ = v800
	var v803 int32
	_ = v803
	var v804 int64
	_ = v804
	var v806 int64
	_ = v806
	var v812 int32
	_ = v812
	var v815 int32
	_ = v815
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v835 int32
	_ = v835
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v843 int64
	_ = v843
	var v849 int32
	_ = v849
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v924 int32
	_ = v924
	var v926 int32
	_ = v926
	var v931 int32
	_ = v931
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v954 int32
	_ = v954
	var v958 int32
	_ = v958
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v963 int32
	_ = v963
	var v966 int32
	_ = v966
	var v969 int32
	_ = v969
	var v972 int32
	_ = v972
	var v975 int32
	_ = v975
	var v979 int32
	_ = v979
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v986 int32
	_ = v986
	var v990 int32
	_ = v990
	var v993 int32
	_ = v993
	var v995 int32
	_ = v995
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1004 int32
	_ = v1004
	var v1007 int32
	_ = v1007
	var v1010 int32
	_ = v1010
	var v1024 int32
	_ = v1024
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1044 int32
	_ = v1044
	var v1046 int32
	_ = v1046
	var v1063 int32
	_ = v1063
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1068 int32
	_ = v1068
	var v1070 int32
	_ = v1070
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1077 int32
	_ = v1077
	var v1080 int32
	_ = v1080
	var v1084 int32
	_ = v1084
	var v1095 int32
	_ = v1095
	var v1096 int32
	_ = v1096
	var v1100 int32
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1106 int32
	_ = v1106
	var v1107 int32
	_ = v1107
	var v1108 int32
	_ = v1108
	var v1109 int64
	_ = v1109
	var v1113 int32
	_ = v1113
	var v1116 int32
	_ = v1116
	v16 = m.G0
	v18 = v16 - int32(144)
	m.G0 = v18
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	if v21 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v18 + int32(144)
	return
L2:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27570296, 0, 1))))
	if v25&int32(1) != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v30 = base.AtomicLoad32_8u(m, int32(27570308), int32(0))
	if v30&int32(1) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27570296, 0, 1))))
	if v49 != 0 {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	v34 = F___cxa_guard_acquire(m, int32(27570308))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return
L7:
	;
	if v34 == int32(0) {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570224, 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570304, 0, 4))) = v43
	F___cxa_guard_release(m, int32(27570308))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L4
L10:
	;
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570224, 0, 4)))
	v926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570304, 0, 4)))
	if v926 == int32(0) {
		v1010 = v924
		goto L204
	} else {
		goto L205
	}
L11:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746564, 0, 4)))
	if int32(1) < v51 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	goto L13
L13:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v71 = int32(0)
	v73 = F___pthread_mutex_lock(m, v70)
	mBase = m.M
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 28, 4)))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	if v75 == v71 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L10
L15:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570300, 0, 4)))
	if v81 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L16:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	v81 = base.B2i32(v78 == int32(0))
	goto L18
L17:
	;
	v81 = v71
	goto L18
L18:
	;
	v82 = F___pthread_mutex_unlock(m, v70)
	mBase = m.M
	goto L15
L19:
	;
	v903 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27570296, 0, 1))))
	if v903 != 0 {
		goto L10
	} else {
		goto L202
	}
L20:
	;
	if v327 == int32(0) {
		goto L1
	} else {
		goto L201
	}
L21:
	;
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 8, 4)))
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 8, 4)))
	if v753 != 0 {
		goto L178
	} else {
		goto L179
	}
L22:
	;
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v707 = F___pthread_mutex_lock(m, v706)
	mBase = m.M
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 4, 4)))
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 4)))
	if v710 == int32(0) {
		goto L169
	} else {
		goto L170
	}
L23:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8632319), int32(8702357), int32(2736))
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L6
	} else {
		goto L167
	}
L24:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8676013), int32(8574850), int32(130))
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L6
	} else {
		goto L166
	}
L25:
	;
	if v84 != 0 {
		goto L68
	} else {
		goto L69
	}
L26:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570304, 0, 4)))
	if v88 == int32(0) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	if v84 == int32(0) {
		goto L25
	} else {
		goto L28
	}
L28:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570292, 0, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570224, 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
	if base.Ui32(v97) <= base.Ui32(v94) {
		goto L24
	} else {
		goto L29
	}
L29:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 16, 4)))
	v102 = v99 + v100*v94
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	if v103 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v193 = int32(27570292)
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570292, 0, 4)))
	v197 = v195 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570292, 0, 4))) = v197
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570224, 0, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200+int32(8))), 0, 4)))
	if base.Ui32(v197) < base.Ui32(v203) {
		goto L19
	} else {
		goto L51
	}
L31:
	;
	v106 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 1))) = uint8(v106)
	v111 = m.G0
	v113 = v111 - int32(16)
	m.G0 = v113
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 8))) = int64(0)
	v118 = int64(1000000000)
	v121 = F___wasi_clock_time_get(m, int32(0), v118, v113+int32(8))
	mBase = m.M
	v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 8, 8)))
	v124 = base.I64_div_u_s(v122, v118)
	goto L34
L32:
	;
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 16, 8)))
	if base.B2i32(int64(0) < v129)&base.B2i32(base.Ui32(base.I32_wrap_i64(v124-v129)) < base.Ui32(int32(300))) != 0 {
		goto L30
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	m.G0 = v113 + int32(16)
	goto L32
L36:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 38, 1))))
	if v138&int32(128) != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 16, 8))) = v124
	goto L30
L38:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 49, 1))))
	if v141&int32(8) != 0 {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 28, 4)))
	if v144 == int32(0) {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	v148 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v144, int32(92), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v148) {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 340, 4)))
	if v151 == int32(0) {
		goto L37
	} else {
		goto L42
	}
L42:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 8, 4)))
	if v154 == int32(0) {
		goto L37
	} else {
		goto L43
	}
L43:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 168, 4)))
	if base.Ui32(v157) < base.Ui32(int32(10000000)) {
		goto L37
	} else {
		goto L44
	}
L44:
	;
	v160 = F__Z18fts_optimize_tableP12dict_table_t(m, v137)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L6
	} else {
		goto L45
	}
L45:
	;
	v165 = m.G0
	v167 = v165 - int32(16)
	m.G0 = v167
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 8))) = int64(0)
	v172 = int64(1000000000)
	v175 = F___wasi_clock_time_get(m, int32(0), v172, v167+int32(8))
	mBase = m.M
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 8, 8)))
	v178 = base.I64_div_u_s(v176, v172)
	goto L48
L46:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 16, 8))) = v178
	if v160 != 0 {
		goto L30
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	m.G0 = v167 + int32(16)
	goto L46
L50:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 24, 8))) = v178
	v185 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 1))) = uint8(v185)
	goto L30
L51:
	;
	v205 = int32(0)
	v209 = m.G0
	v211 = v209 - int32(16)
	m.G0 = v211
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 8, 8))) = int64(0)
	v216 = int64(1000000000)
	v219 = F___wasi_clock_time_get(m, v205, v216, v211+int32(8))
	mBase = m.M
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 8, 8)))
	v222 = base.I64_div_u_s(v220, v216)
	goto L54
L52:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570224, 0, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228+int32(8))), 0, 4)))
	if v231 != 0 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	goto L55
L55:
	;
	m.G0 = v211 + int32(16)
	goto L52
L56:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 16, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 4, 4)))
	v234 = v231
	v235 = v233
	v236 = v205
	goto L59
L57:
	;
	v269 = v205
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570300, 0, 4))) = v269
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570292, 0, 4))) = int32(0)
	goto L19
L59:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	if v249 != 0 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v269 = v263
	goto L58
L61:
	;
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+int32(4))), 0, 1))))
	if v254 != 0 {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	v263 = v236
	goto L63
L63:
	;
	v266 = v234 - int32(1)
	if v266 != 0 {
		v234 = v266
		v235 = v235 + v232
		v236 = v263
		goto L59
	} else {
		goto L67
	}
L64:
	;
	v255 = int32(16)
	goto L66
L65:
	;
	v255 = int32(24)
	goto L66
L66:
	;
	v257 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235+v255)), 0, 8)))
	v263 = v236 + base.B2i32(base.Ui32(int32(299)) < base.Ui32(base.I32_wrap_i64(v222-v257)))
	goto L63
L67:
	;
	goto L60
L68:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v289 = int32(0)
	v291 = F___pthread_mutex_lock(m, v288)
	mBase = m.M
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 28, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	if v293 == v289 {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	goto L70
L70:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v303 = F___pthread_mutex_lock(m, v302)
	mBase = m.M
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 28, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4)))
	if v305 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L71:
	;
	if v299 != 0 {
		goto L19
	} else {
		goto L75
	}
L72:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 4, 4)))
	v299 = base.B2i32(v296 == int32(0))
	goto L74
L73:
	;
	v299 = v289
	goto L74
L74:
	;
	v300 = F___pthread_mutex_unlock(m, v288)
	mBase = m.M
	goto L71
L75:
	;
	goto L70
L76:
	;
	if v327 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L77:
	;
	v308 = F___pthread_mutex_unlock(m, v302)
	mBase = m.M
	v327 = int32(0)
	goto L76
L78:
	;
	goto L79
L79:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 4, 4)))
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4)))
	if v311 != 0 {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4)))
	if v310 != 0 {
		goto L85
	} else {
		goto L86
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 4, 4))) = v310
	goto L80
L82:
	;
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4))) = v310
	goto L80
L84:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 8))) = int64(0)
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 32, 4))) = v319 - int32(1)
	v323 = F___pthread_mutex_unlock(m, v302)
	mBase = m.M
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 8, 4)))
	v327 = v324
	goto L76
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4))) = v314
	goto L84
L86:
	;
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4))) = v314
	goto L84
L88:
	;
	v333 = m.G0
	v335 = v333 - int32(16)
	m.G0 = v335
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 8, 8))) = int64(0)
	v340 = int64(1000000000)
	v343 = F___wasi_clock_time_get(m, int32(0), v340, v335+int32(8))
	mBase = m.M
	v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 8, 8)))
	v346 = base.I64_div_u_s(v344, v340)
	goto L93
L89:
	;
	goto L90
L90:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 0, 4)))
	switch v447 {
	case 0:
		goto L113
	case 1:
		goto L117
	case 2:
		goto L116
	case 3:
		goto L115
	default:
		goto L114
	}
L91:
	;
	v352 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27570280, 0, 8)))
	v354 = base.F64_convert_i64_s(v346 - v352)
	goto L95
L93:
	;
	goto L94
L94:
	;
	m.G0 = v335 + int32(16)
	goto L91
L95:
	;
	v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27570316, 0, 1))))
	if v356 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570304, 0, 4)))
	if v436 == int32(0) {
		goto L20
	} else {
		goto L111
	}
L97:
	;
	if base.F64_lt(v354, float64(5))&base.F64_ge(v354, float64(0)) != 0 {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27570280, 0, 8))) = v346
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570224, 0, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365+int32(8))), 0, 4)))
	if v368 == int32(0) {
		goto L96
	} else {
		goto L99
	}
L99:
	;
	v371 = int32(0)
	v373 = v371
	v374 = v365
	v376 = v371
	goto L100
L100:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 4, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 16, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388+v389*v373)), 0, 4)))
	if v392 != 0 {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	v418 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27570316, 0, 1))) = uint8(v418)
	goto L96
L102:
	;
	goto L101
L103:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 340, 4)))
	if v393 == int32(0) {
		v402 = v376
		goto L106
	} else {
		goto L107
	}
L104:
	;
	v409 = v374
	v410 = v376
	goto L105
L105:
	;
	v412 = v373 + int32(1)
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+int32(8))), 0, 4)))
	if base.Ui32(v412) < base.Ui32(v415) {
		v373 = v412
		v374 = v409
		v376 = v410
		goto L100
	} else {
		goto L110
	}
L106:
	;
	v405 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27570320), int32(0), 4)))))
	if base.Ui32(v405) < base.Ui32(v402) {
		goto L102
	} else {
		goto L109
	}
L107:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 8, 4)))
	if v396 == int32(0) {
		v402 = v376
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 124, 4)))
	v402 = v399 + v376
	goto L106
L109:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570224, 0, 4)))
	v409 = v408
	v410 = v402
	goto L105
L110:
	;
	goto L96
L111:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570220, 0, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 0, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 4)))
	m.T0[v444].(func(*base.Module, int32, int32, int32))(m, v440, int32(5000), int32(0))
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L6
	} else {
		goto L112
	}
L112:
	;
	goto L20
L113:
	;
	v678 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27570296, 0, 1))) = uint8(v678)
	goto L21
L114:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702357), int32(2765))
	mBase = m.M
	v676 = m.ExcPending
	if v676 != 0 {
		goto L6
	} else {
		goto L165
	}
L115:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4)))
	v611 = m.G0
	v613 = v611 - int32(16)
	m.G0 = v613
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 12, 4))) = int32(0)
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570228, 0, 4)))
	v621 = F__Z23dict_acquire_mdl_sharedILb1EEP12dict_table_tS1_P3THDPP10MDL_ticket15dict_table_op_t(m, v610, v618, v613+int32(12))
	mBase = m.M
	v622 = m.ExcPending
	if v622 != 0 {
		goto L6
	} else {
		goto L153
	}
L116:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4)))
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570224, 0, 4)))
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538+int32(8))), 0, 4)))
	if v541 == int32(0) {
		goto L22
	} else {
		goto L135
	}
L117:
	;
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27570296, 0, 1))))
	if v449 != 0 {
		goto L23
	} else {
		goto L118
	}
L118:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570224, 0, 4)))
	v454 = v452 + int32(8)
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	if v455 != 0 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	v523, v523__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v508, int32(0), v523, v523__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 4))) = v450
	base.Simd_p_v128_store(m, v508, int32(16), v523, v523__h)
	v530 = int32(27570304)
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570304, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570304, 0, 4))) = v532 + int32(1)
	goto L21
L120:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 16, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 4, 4)))
	v460 = v457
	v461 = v455
	v462 = int32(0)
	goto L123
L121:
	;
	goto L122
L122:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 12, 4)))
	if base.Ui32(v495) <= base.Ui32(v455) {
		goto L131
	} else {
		goto L132
	}
L123:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 4)))
	if v474 != 0 {
		goto L125
	} else {
		goto L126
	}
L124:
	;
	if v476 != 0 {
		v508 = v476
		goto L119
	} else {
		goto L130
	}
L125:
	;
	if v474 == v450 {
		goto L21
	} else {
		goto L128
	}
L126:
	;
	v476 = v460
	goto L127
L127:
	;
	v479 = v461 - int32(1)
	if v479 != 0 {
		v460 = v460 + v456
		v461 = v479
		v462 = v476
		goto L123
	} else {
		goto L129
	}
L128:
	;
	v476 = v462
	goto L127
L129:
	;
	goto L124
L130:
	;
	goto L122
L131:
	;
	F__Z16ib_vector_resizeP11ib_vector_t(m, v452)
	mBase = m.M
	v498 = m.ExcPending
	if v498 != 0 {
		goto L6
	} else {
		goto L134
	}
L132:
	;
	v500 = v455
	goto L133
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4))) = v500 + int32(1)
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 4, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 16, 4)))
	v508 = v504 + v505*v500
	goto L119
L134:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	v500 = v499
	goto L133
L135:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 0, 4)))
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 16, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 4, 4)))
	v547 = v541
	v548 = v546
	goto L136
L136:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 4)))
	if v544 != v562 {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v569 = F___pthread_mutex_lock(m, v568)
	mBase = m.M
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 340, 4)))
	v571 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 20, 1))) = uint8(v571)
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 4, 4)))
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 4)))
	if v575 == v571 {
		goto L143
	} else {
		goto L144
	}
L138:
	;
	v566 = v547 - int32(1)
	if v566 != 0 {
		v547 = v566
		v548 = v548 + v545
		goto L136
	} else {
		goto L141
	}
L139:
	;
	goto L140
L140:
	;
	goto L137
L141:
	;
	goto L22
L142:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v601 = F___pthread_mutex_unlock(m, v600)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 4))) = int32(0)
	v604 = int32(27570304)
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570304, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570304, 0, 4))) = v606 - int32(1)
	goto L21
L143:
	;
	v579 = F___private_cond_signal(m, v573, int32(1))
	mBase = m.M
	goto L142
L144:
	;
	goto L145
L145:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 12, 4)))
	if v580 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v582 = v573 + int32(8)
	goto L149
L147:
	;
	goto L148
L148:
	;
	goto L142
L149:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 0, 4)))
	v589 = base.AtomicRmwCmpxchg32(m, v582, int32(0), v585, v585+int32(1))
	if v585 != v589 {
		goto L149
	} else {
		goto L151
	}
L150:
	;
	F___wasilibc_futex_wake_wasix(m, v582, int32(1))
	mBase = m.M
	goto L148
L151:
	;
	goto L150
L152:
	;
	m.G0 = v613 + int32(16)
	goto L21
L153:
	;
	if v621 == int32(0) {
		goto L152
	} else {
		goto L154
	}
L154:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 340, 4)))
	if v625 == int32(0) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 12, 4)))
	if v657 == int32(0) {
		goto L152
	} else {
		goto L163
	}
L156:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 8, 4)))
	if v628 == int32(0) {
		goto L155
	} else {
		goto L157
	}
L157:
	;
	v631 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 38, 1))))
	if v631&int32(128) != 0 {
		goto L155
	} else {
		goto L158
	}
L158:
	;
	v634 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 49, 1))))
	if v634&int32(8) != 0 {
		goto L155
	} else {
		goto L159
	}
L159:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 28, 4)))
	if v637 == int32(0) {
		goto L155
	} else {
		goto L160
	}
L160:
	;
	v641 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v637, int32(92), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v641) {
		goto L155
	} else {
		goto L161
	}
L161:
	;
	v645 = F__Z14fts_sync_tableP12dict_table_tb(m, v621, int32(0))
	mBase = m.M
	v646 = m.ExcPending
	if v646 != 0 {
		goto L6
	} else {
		goto L162
	}
L162:
	;
	v647 = int32(27569976)
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v649 = F___pthread_mutex_lock(m, v648)
	mBase = m.M
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 340, 4)))
	v651 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 21, 1))) = uint8(v651)
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v655 = F___pthread_mutex_unlock(m, v654)
	mBase = m.M
	goto L155
L163:
	;
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570228, 0, 4)))
	v664 = base.AtomicRmwSub32(m, v621, int32(352), int32(1))
	F__Z11mdl_releaseP3THDP10MDL_ticket(m, v661, v657)
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L6
	} else {
		goto L164
	}
L164:
	;
	goto L152
L165:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L166:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L167:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L168:
	;
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v736 = F___pthread_mutex_unlock(m, v735)
	mBase = m.M
	goto L21
L169:
	;
	v714 = F___private_cond_signal(m, v708, int32(1))
	mBase = m.M
	goto L168
L170:
	;
	goto L171
L171:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 12, 4)))
	if v715 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v717 = v708 + int32(8)
	goto L175
L173:
	;
	goto L174
L174:
	;
	goto L168
L175:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v717)), 0, 4)))
	v724 = base.AtomicRmwCmpxchg32(m, v717, int32(0), v720, v720+int32(1))
	if v720 != v724 {
		goto L175
	} else {
		goto L177
	}
L176:
	;
	F___wasilibc_futex_wake_wasix(m, v717, int32(1))
	mBase = m.M
	goto L174
L177:
	;
	goto L176
L178:
	;
	v755 = v753
	goto L181
L179:
	;
	goto L180
L180:
	;
	v787 = int32(0)
	v789 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27570296, 0, 1))))
	if v789 != 0 {
		v855 = v787
		goto L185
	} else {
		goto L186
	}
L181:
	;
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v752, v755)
	mBase = m.M
	v771 = m.ExcPending
	if v771 != 0 {
		goto L6
	} else {
		goto L183
	}
L182:
	;
	goto L180
L183:
	;
	if v769 != 0 {
		v755 = v769
		goto L181
	} else {
		goto L184
	}
L184:
	;
	goto L182
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570300, 0, 4))) = v855
	goto L20
L186:
	;
	v793 = m.G0
	v795 = v793 - int32(16)
	m.G0 = v795
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 8, 8))) = int64(0)
	v800 = int64(1000000000)
	v803 = F___wasi_clock_time_get(m, int32(0), v800, v795+int32(8))
	mBase = m.M
	v804 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v795)), 8, 8)))
	v806 = base.I64_div_u_s(v804, v800)
	goto L189
L187:
	;
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570224, 0, 4)))
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812+int32(8))), 0, 4)))
	if v815 == int32(0) {
		v855 = v787
		goto L185
	} else {
		goto L191
	}
L189:
	;
	goto L190
L190:
	;
	m.G0 = v795 + int32(16)
	goto L187
L191:
	;
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 16, 4)))
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 4, 4)))
	v820 = v815
	v821 = v819
	v822 = v787
	goto L192
L192:
	;
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 0, 4)))
	if v835 != 0 {
		goto L194
	} else {
		goto L195
	}
L193:
	;
	v855 = v849
	goto L185
L194:
	;
	v840 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821+int32(4))), 0, 1))))
	if v840 != 0 {
		goto L197
	} else {
		goto L198
	}
L195:
	;
	v849 = v822
	goto L196
L196:
	;
	v852 = v820 - int32(1)
	if v852 != 0 {
		v820 = v852
		v821 = v821 + v818
		v822 = v849
		goto L192
	} else {
		goto L200
	}
L197:
	;
	v841 = int32(16)
	goto L199
L198:
	;
	v841 = int32(24)
	goto L199
L199:
	;
	v843 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821+v841)), 0, 8)))
	v849 = v822 + base.B2i32(base.Ui32(int32(299)) < base.Ui32(base.I32_wrap_i64(v806-v843)))
	goto L196
L200:
	;
	goto L193
L201:
	;
	goto L19
L202:
	;
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746564, 0, 4)))
	if v905 < int32(2) {
		goto L13
	} else {
		goto L203
	}
L203:
	;
	goto L14
L204:
	;
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010)), 0, 4)))
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024+int32(12))), 0, 4)))
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 8, 4)))
	if v1028 != 0 {
		goto L226
	} else {
		goto L227
	}
L205:
	;
	v931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924+int32(8))), 0, 4)))
	if v931 == int32(0) {
		v1010 = v924
		goto L204
	} else {
		goto L206
	}
L206:
	;
	v935 = int32(0)
	v936 = v924
	goto L207
L207:
	;
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 4, 4)))
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v936)), 16, 4)))
	v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950+v951*v935)), 0, 4)))
	if v954 != 0 {
		goto L209
	} else {
		goto L210
	}
L208:
	;
	v1010 = v1000
	goto L204
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(0)
	v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570228, 0, 4)))
	v959 = F__Z23dict_acquire_mdl_sharedILb1EEP12dict_table_tS1_P3THDPP10MDL_ticket15dict_table_op_t(m, v954, v958, v18)
	mBase = m.M
	v960 = m.ExcPending
	if v960 != 0 {
		goto L6
	} else {
		goto L213
	}
L210:
	;
	v1000 = v936
	goto L211
L211:
	;
	v1004 = v935 + int32(1)
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000+int32(8))), 0, 4)))
	if base.Ui32(v1004) < base.Ui32(v1007) {
		v935 = v1004
		v936 = v1000
		goto L207
	} else {
		goto L225
	}
L212:
	;
	v999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570224, 0, 4)))
	v1000 = v999
	goto L211
L213:
	;
	if v959 == int32(0) {
		goto L212
	} else {
		goto L214
	}
L214:
	;
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 340, 4)))
	if v963 == int32(0) {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	v986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v986 == int32(0) {
		goto L212
	} else {
		goto L223
	}
L216:
	;
	v966 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 8, 4)))
	if v966 == int32(0) {
		goto L215
	} else {
		goto L217
	}
L217:
	;
	v969 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 38, 1))))
	if v969&int32(128) != 0 {
		goto L215
	} else {
		goto L218
	}
L218:
	;
	v972 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 49, 1))))
	if v972&int32(8) != 0 {
		goto L215
	} else {
		goto L219
	}
L219:
	;
	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 28, 4)))
	if v975 == int32(0) {
		goto L215
	} else {
		goto L220
	}
L220:
	;
	v979 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v975, int32(92), 4)))))
	if base.Ui32(int32(1073741823)) < base.Ui32(v979) {
		goto L215
	} else {
		goto L221
	}
L221:
	;
	v983 = F__Z14fts_sync_tableP12dict_table_tb(m, v959, int32(0))
	mBase = m.M
	v984 = m.ExcPending
	if v984 != 0 {
		goto L6
	} else {
		goto L222
	}
L222:
	;
	goto L215
L223:
	;
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570228, 0, 4)))
	v993 = base.AtomicRmwSub32(m, v959, int32(352), int32(1))
	F__Z11mdl_releaseP3THDP10MDL_ticket(m, v990, v986)
	mBase = m.M
	v995 = m.ExcPending
	if v995 != 0 {
		goto L6
	} else {
		goto L224
	}
L224:
	;
	goto L212
L225:
	;
	goto L208
L226:
	;
	v1030 = v1028
	goto L229
L227:
	;
	goto L228
L228:
	;
	v1063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v1064 = F___pthread_mutex_lock(m, v1063)
	mBase = m.M
	v1066 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570224, 0, 4))) = v1066
	v1068 = int32(27570232)
	v1070 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570232, 0, 4)))
	if v1070 == v1066 {
		goto L234
	} else {
		goto L235
	}
L229:
	;
	v1044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v1027, v1030)
	mBase = m.M
	v1046 = m.ExcPending
	if v1046 != 0 {
		goto L6
	} else {
		goto L231
	}
L230:
	;
	goto L228
L231:
	;
	if v1044 != 0 {
		v1030 = v1044
		goto L229
	} else {
		goto L232
	}
L232:
	;
	goto L230
L233:
	;
	v1095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27569976, 0, 4)))
	v1096 = F___pthread_mutex_unlock(m, v1095)
	mBase = m.M
	base.MemoryFill(m, v18, int32(0), int32(140))
	v1100 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v18)
	mBase = m.M
	v1101 = m.ExcPending
	if v1101 != 0 {
		goto L6
	} else {
		goto L243
	}
L234:
	;
	v1074 = F___private_cond_signal(m, v1068, int32(-1))
	mBase = m.M
	goto L233
L235:
	;
	goto L236
L236:
	;
	v1075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570232, 12, 4)))
	if v1075 != 0 {
		goto L237
	} else {
		goto L238
	}
L237:
	;
	v1077 = int32(27570240)
	goto L240
L238:
	;
	goto L239
L239:
	;
	goto L233
L240:
	;
	v1080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27570240, 0, 4)))
	v1084 = base.AtomicRmwCmpxchg32(m, v1077, int32(0), v1080, v1080+int32(1))
	if v1080 != v1084 {
		goto L240
	} else {
		goto L242
	}
L241:
	;
	F___wasilibc_futex_wake_wasix(m, v1077, int32(2147483647))
	mBase = m.M
	goto L239
L242:
	;
	goto L241
L243:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 140, 4))) = int32(8845705)
	goto L244
L244:
	;
	v1106 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1100, v18+int32(140))
	mBase = m.M
	v1107 = m.ExcPending
	if v1107 != 0 {
		goto L246
	} else {
		goto L247
	}
L245:
	;
	F__ZN2ib4infoD2Ev(m, v1100)
	mBase = m.M
	v1116 = m.ExcPending
	if v1116 != 0 {
		goto L6
	} else {
		goto L249
	}
L246:
	;
	v1108 = int32(m.ExcTag)
	v1109 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	F__ZN2ib4infoD2Ev(m, v1100)
	mBase = m.M
	v1113 = m.ExcPending
	if v1113 != 0 {
		goto L6
	} else {
		goto L248
	}
L247:
	;
	goto L245
L248:
	;
	{
		m.ExcTag = uint32(v1108)
		m.ExcVals[0] = uint64(v1109)
		m.ExcPending = 1
	}
	goto L6
L249:
	;
	goto L1
}
func F__ZL21i_s_cmpmem_reset_fillP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZL19i_s_cmpmem_fill_lowP3THDP10TABLE_LISTP4Itemm(m, l0, l1, int32(1))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZL21innobase_rename_tableP5trx_tPKcS2_9rename_fk(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	v6 = m.G0
	v8 = v6 - int32(1552)
	m.G0 = v8
	v13 = F__Z20normalize_table_namePcmPKc(m, v8+int32(1040), int32(512), l2)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v20 = F__Z20normalize_table_namePcmPKc(m, v8+int32(528), int32(512), l1)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v26 = F__Z26row_rename_table_for_mysqlPKcS0_P5trx_t9rename_fk(m, v8+int32(528), v8+int32(1040), l0, l3)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L5
	}
L4:
	;
	m.G0 = v8 + int32(1552)
	return v95
L5:
	;
	if v26 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	if v26 != int32(31) {
		v95 = v26
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v95 = int32(0)
	goto L4
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397976, 0, 4)))
	if v31 != int32(1) {
		v95 = v26
		goto L4
	} else {
		goto L10
	}
L10:
	;
	v37 = F_strchr(m, v8+int32(528), int32(35))
	mBase = m.M
	if v37 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v54 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L12:
	;
	v38 = v37
	goto L15
L13:
	;
	goto L14
L14:
	;
	v54 = int32(0)
	goto L11
L15:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	if v39|int32(32) != int32(112) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v50 = F_strchr(m, v38+int32(1), int32(35))
	mBase = m.M
	if v50 != 0 {
		v38 = v50
		goto L15
	} else {
		goto L20
	}
L18:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2, 1))))
	if v44 != int32(35) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v54 = v38
	goto L11
L20:
	;
	goto L16
L21:
	;
	v95 = int32(31)
	goto L4
L22:
	;
	goto L23
L23:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v61 = v8 + int32(528)
	v64 = F_strlen(m, v61)
	mBase = m.M
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 104, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 36, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v59, v61, v64, v8+int32(16), int32(511))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v75 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+(v8+int32(16)))), 0, 1))) = uint8(v75)
	F__Z28trx_start_if_not_started_lowP5trx_tb(m, l0, int32(1))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v85 = F__Z26row_rename_table_for_mysqlPKcS0_P5trx_t9rename_fk(m, v8+int32(16), v8+int32(1040), l0, int32(0))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L1
	} else {
		goto L26
	}
L26:
	;
	if v85 != 0 {
		v95 = v85
		goto L4
	} else {
		goto L27
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v8 + int32(528)
	F__Z17sql_print_warningPKcz(m, int32(8949346), v8)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	goto L8
}
func F__ZL21option_error_reporter8loglevelPKcz(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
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
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	if l0 == int32(0) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
		v15 = F_vsnprintf(m, int32(27459136), int32(512), l1, v14)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459120, 0, 4))) = int32(2000)
			v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27414912, 0, 1))))
			if v21 == int32(0) {
				m.G0 = v7 + int32(16)
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = int32(2000)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(27459136)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = int32(8742351)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
				v33 = F_fprintf(m, v31, int32(8939610), v7)
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return
				} else {
					m.G0 = v7 + int32(16)
					return
				}
			}
		}
	} else {
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403360, 0, 4)))
		v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27407274, 0, 1))))
		if v40 != 0 {
			v41 = int32(2)
		} else {
			v41 = int32(1)
		}
		if base.Ui32(v36) <= base.Ui32(v41) {
			m.G0 = v7 + int32(16)
			return
		} else {
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4)))
			v46 = F_vsnprintf(m, int32(27459136), int32(512), l1, v45)
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27459120, 0, 4))) = int32(2000)
				m.G0 = v7 + int32(16)
				return
			}
		}
	}
}
