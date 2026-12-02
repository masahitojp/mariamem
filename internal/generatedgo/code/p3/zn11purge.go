package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11purge_sys_t8stop_FTSERK12dict_table_tb(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v58 int64
	_ = v58
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v99 int32
	_ = v99
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int64
	_ = v147
	var v151 int64
	_ = v151
	var v155 int64
	_ = v155
	var v157 int32
	_ = v157
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v209 int32
	_ = v209
	var v221 int32
	_ = v221
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v261 int64
	_ = v261
	var v264 int64
	_ = v264
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v289 int32
	_ = v289
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int64
	_ = v334
	var v338 int64
	_ = v338
	var v342 int64
	_ = v342
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v393 int32
	_ = v393
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v425 int32
	_ = v425
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v470 int64
	_ = v470
	var v474 int64
	_ = v474
	var v478 int64
	_ = v478
	var v480 int32
	_ = v480
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v529 int32
	_ = v529
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v561 int32
	_ = v561
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v606 int64
	_ = v606
	var v610 int64
	_ = v610
	var v614 int64
	_ = v614
	var v616 int32
	_ = v616
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v643 int32
	_ = v643
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v665 int32
	_ = v665
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v697 int32
	_ = v697
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v716 int32
	_ = v716
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v724 int32
	_ = v724
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v742 int64
	_ = v742
	var v746 int64
	_ = v746
	var v750 int64
	_ = v750
	var v752 int32
	_ = v752
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v766 int32
	_ = v766
	var v779 int32
	_ = v779
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v801 int32
	_ = v801
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v822 int32
	_ = v822
	var v833 int32
	_ = v833
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v852 int32
	_ = v852
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v878 int64
	_ = v878
	var v882 int64
	_ = v882
	var v886 int64
	_ = v886
	var v888 int32
	_ = v888
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v915 int32
	_ = v915
	var v919 int32
	_ = v919
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v937 int32
	_ = v937
	var v952 int32
	_ = v952
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v958 int32
	_ = v958
	var v969 int32
	_ = v969
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v985 int32
	_ = v985
	var v988 int32
	_ = v988
	var v992 int32
	_ = v992
	var v994 int32
	_ = v994
	var v996 int32
	_ = v996
	var v1010 int32
	_ = v1010
	var v1012 int32
	_ = v1012
	var v1014 int64
	_ = v1014
	var v1018 int64
	_ = v1018
	var v1022 int64
	_ = v1022
	var v1024 int32
	_ = v1024
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1035 int32
	_ = v1035
	var v1038 int32
	_ = v1038
	var v1051 int32
	_ = v1051
	var v1055 int32
	_ = v1055
	var v1058 int32
	_ = v1058
	var v1060 int32
	_ = v1060
	var v1073 int32
	_ = v1073
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1094 int32
	_ = v1094
	var v1104 int32
	_ = v1104
	var v1105 int32
	_ = v1105
	var v1106 int32
	_ = v1106
	var v1110 int32
	_ = v1110
	var v1113 int32
	_ = v1113
	var v1117 int32
	_ = v1117
	var v1119 int32
	_ = v1119
	var v1121 int32
	_ = v1121
	var v1143 int32
	_ = v1143
	var v1149 int32
	_ = v1149
	v3 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(704)
	m.G0 = v11
	if l1 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	v21 = int32(1)
	v23 = base.AtomicRmwAdd32(m, int32(27584832), int32(80), v21)
	v26 = base.AtomicLoad32_8u(m, int32(27584907), int32(0))
	if v26 == v21 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	goto L11
L4:
	;
	goto L3
L5:
	;
	goto L8
L6:
	;
	goto L7
L7:
	;
	m.G0 = v18 + int32(16)
	goto L4
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 8))) = int64(1000000000)
	F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE(m, v18+int32(8))
	mBase = m.M
	v37 = base.AtomicLoad32_8u(m, int32(27584907), int32(0))
	if v37 != 0 {
		goto L8
	} else {
		goto L10
	}
L9:
	;
	goto L7
L10:
	;
	goto L9
L11:
	;
	v44 = int32(0)
	v48 = base.AtomicRmwCmpxchg32(m, int32(18739648), v44, v44, int32(2147483647))
	goto L15
L12:
	;
	if v48 != 0 {
		goto L18
	} else {
		goto L19
	}
L14:
	;
	goto L12
L15:
	;
	goto L17
L17:
	;
	goto L14
L18:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 656, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 684, 4))) = l0
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 664, 8))) = v58
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 680, 4))) = int32(0)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637424, 0, 4)))
	if v63 != 0 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	return
L22:
	;
	goto L20
L23:
	;
	v66 = v63
	v68 = int32(18637428)
	goto L26
L24:
	;
	goto L25
L25:
	;
	goto L77
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 680, 4))) = v66
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v11+int32(656), v11, int32(1))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L21
	} else {
		goto L28
	}
L27:
	;
	goto L25
L28:
	;
	v79 = m.G0
	v81 = v79 - int32(16)
	m.G0 = v81
	v85 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v11, int32(1), int32(15))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L21
	} else {
		goto L29
	}
L29:
	;
	if v85 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v88 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v85, int32(352), 4)))))
	if base.Ui32(int32(2)) <= base.Ui32(v88) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	m.G0 = v81 + int32(16)
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v221 != 0 {
		v66 = v221
		v68 = v68 + int32(4)
		goto L26
	} else {
		goto L76
	}
L33:
	;
	goto L36
L34:
	;
	goto L35
L35:
	;
	v209 = base.AtomicRmwSub32(m, v85, int32(352), int32(1))
	goto L32
L36:
	;
	goto L38
L37:
	;
	goto L35
L38:
	;
	v99 = int32(18739648)
	goto L42
L39:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 8))) = int64(50000000)
	v143 = m.G0
	v145 = v143 - int32(16)
	m.G0 = v145
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+int32(8))), 0, 8)))
	if v147 <= int64(0) {
		goto L55
	} else {
		goto L56
	}
L41:
	;
	goto L39
L42:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v111 = int32(1)
	v115 = v110 & int32(2147483647)
	if v115 != v111 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	if v122 != 0 {
		goto L51
	} else {
		goto L52
	}
L44:
	;
	v118 = v110 - v111
	goto L46
L45:
	;
	v118 = int32(0)
	goto L46
L46:
	;
	if v115 != int32(2147483647) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v122 = v118
	goto L49
L48:
	;
	v122 = int32(0)
	goto L49
L49:
	;
	v124 = base.AtomicRmwCmpxchg32(m, v99, int32(0), v110, v122)
	if v124 != v110 {
		goto L42
	} else {
		goto L50
	}
L50:
	;
	goto L43
L51:
	;
	goto L41
L52:
	;
	v126 = int32(0)
	if base.B2i32(v109 == v126)&base.B2i32(v126 <= v110) != 0 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	F___wasilibc_futex_wake_wasix(m, v99, v115)
	mBase = m.M
	goto L51
L54:
	;
	goto L64
L55:
	;
	m.G0 = v145 + int32(16)
	goto L54
L56:
	;
	v151 = base.I64_div_u_s(v147, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 8))) = v151
	v155 = v151*int64(3294967296) + v147
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 4))) = uint32(v155)
	v157 = m.G1
	goto L57
L57:
	;
	v163 = F_clock_nanosleep(m, v145)
	mBase = m.M
	if v163 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	goto L55
L59:
	;
	v164 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v163
	v168 = int32(-1)
	goto L61
L60:
	;
	v168 = int32(0)
	goto L61
L61:
	;
	if v168 != int32(-1) {
		goto L55
	} else {
		goto L62
	}
L62:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	if v171 == int32(27) {
		goto L57
	} else {
		goto L63
	}
L63:
	;
	goto L58
L64:
	;
	v184 = int32(0)
	v188 = base.AtomicRmwCmpxchg32(m, int32(18739648), v184, v184, int32(2147483647))
	goto L68
L65:
	;
	if v188 != 0 {
		goto L71
	} else {
		goto L72
	}
L67:
	;
	goto L65
L68:
	;
	goto L70
L70:
	;
	goto L67
L71:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L21
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v196 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v85, int32(352), 4)))))
	if base.Ui32(int32(1)) < base.Ui32(v196) {
		goto L36
	} else {
		goto L75
	}
L74:
	;
	goto L73
L75:
	;
	goto L37
L76:
	;
	goto L27
L77:
	;
	goto L80
L78:
	;
	m.G0 = v11 + int32(704)
	return
L79:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v1149 = m.ExcPending
	if v1149 != 0 {
		goto L21
	} else {
		goto L431
	}
L80:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	if v232 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	goto L78
L82:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v1143 = m.ExcPending
	if v1143 != 0 {
		goto L79
	} else {
		goto L430
	}
L83:
	;
	goto L414
L84:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 16, 4)))
	if v235 == int32(0) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v239 = v235 + int32(8)
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	if v240 == int32(0) {
		goto L83
	} else {
		goto L86
	}
L86:
	;
	v249 = v3
	goto L87
L87:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 16, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251+v252*v249)), 0, 4)))
	v256 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 680, 4))) = v256
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 656, 4))) = v256
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 16, 4)))
	v261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 684, 4))) = v260
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 664, 8))) = v261
	v264 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 680, 4))) = int32(8817081)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 672, 8))) = v264
	goto L89
L88:
	;
	goto L83
L89:
	;
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v11+int32(656), v11, int32(1))
	mBase = m.M
	v272 = m.ExcPending
	if v272 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L93
L91:
	;
	goto L82
L92:
	;
	goto L90
L93:
	;
	v275 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v11, int32(1), int32(15))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if v275 != 0 {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	goto L82
L96:
	;
	goto L94
L97:
	;
	v278 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v275, int32(352), 4)))))
	if base.Ui32(int32(2)) <= base.Ui32(v278) {
		goto L100
	} else {
		goto L101
	}
L98:
	;
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 680, 4))) = int32(8815363)
	goto L143
L100:
	;
	goto L103
L101:
	;
	goto L102
L102:
	;
	v393 = base.AtomicRmwSub32(m, v275, int32(352), int32(1))
	goto L99
L103:
	;
	goto L105
L104:
	;
	goto L102
L105:
	;
	v289 = int32(18739648)
	goto L109
L106:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 696, 8))) = int64(50000000)
	goto L121
L108:
	;
	goto L106
L109:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v301 = int32(1)
	v305 = v300 & int32(2147483647)
	if v305 != v301 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	if v312 != 0 {
		goto L118
	} else {
		goto L119
	}
L111:
	;
	v308 = v300 - v301
	goto L113
L112:
	;
	v308 = int32(0)
	goto L113
L113:
	;
	if v305 != int32(2147483647) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v312 = v308
	goto L116
L115:
	;
	v312 = int32(0)
	goto L116
L116:
	;
	v314 = base.AtomicRmwCmpxchg32(m, v289, int32(0), v300, v312)
	if v314 != v300 {
		goto L109
	} else {
		goto L117
	}
L117:
	;
	goto L110
L118:
	;
	goto L108
L119:
	;
	v316 = int32(0)
	if base.B2i32(v299 == v316)&base.B2i32(v316 <= v300) != 0 {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	F___wasilibc_futex_wake_wasix(m, v289, v305)
	mBase = m.M
	goto L118
L121:
	;
	v330 = m.G0
	v332 = v330 - int32(16)
	m.G0 = v332
	v334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(696))), 0, 8)))
	if v334 <= int64(0) {
		goto L125
	} else {
		goto L126
	}
L122:
	;
	v371 = int32(0)
	v375 = base.AtomicRmwCmpxchg32(m, int32(18739648), v371, v371, int32(2147483647))
	goto L135
L124:
	;
	goto L122
L125:
	;
	m.G0 = v332 + int32(16)
	goto L124
L126:
	;
	v338 = base.I64_div_u_s(v334, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 8))) = v338
	v342 = v338*int64(3294967296) + v334
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 8, 4))) = uint32(v342)
	v344 = m.G1
	goto L127
L127:
	;
	v350 = F_clock_nanosleep(m, v332)
	mBase = m.M
	if v350 != 0 {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	goto L125
L129:
	;
	v351 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 4))) = v350
	v355 = int32(-1)
	goto L131
L130:
	;
	v355 = int32(0)
	goto L131
L131:
	;
	if v355 != int32(-1) {
		goto L125
	} else {
		goto L132
	}
L132:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4)))
	if v358 == int32(27) {
		goto L127
	} else {
		goto L133
	}
L133:
	;
	goto L128
L134:
	;
	if v375 != 0 {
		goto L138
	} else {
		goto L139
	}
L135:
	;
	goto L137
L137:
	;
	goto L134
L138:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L82
	} else {
		goto L141
	}
L139:
	;
	goto L140
L140:
	;
	v380 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v275, int32(352), 4)))))
	if base.Ui32(int32(1)) < base.Ui32(v380) {
		goto L103
	} else {
		goto L142
	}
L141:
	;
	goto L140
L142:
	;
	goto L104
L143:
	;
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v11+int32(656), v11, int32(1))
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	goto L147
L145:
	;
	goto L82
L146:
	;
	goto L144
L147:
	;
	v411 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v11, int32(1), int32(15))
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	if v411 != 0 {
		goto L151
	} else {
		goto L152
	}
L149:
	;
	goto L82
L150:
	;
	goto L148
L151:
	;
	v414 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v411, int32(352), 4)))))
	if base.Ui32(int32(2)) <= base.Ui32(v414) {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	goto L153
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 680, 4))) = int32(8813598)
	goto L197
L154:
	;
	goto L157
L155:
	;
	goto L156
L156:
	;
	v529 = base.AtomicRmwSub32(m, v411, int32(352), int32(1))
	goto L153
L157:
	;
	goto L159
L158:
	;
	goto L156
L159:
	;
	v425 = int32(18739648)
	goto L163
L160:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 696, 8))) = int64(50000000)
	goto L175
L162:
	;
	goto L160
L163:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v437 = int32(1)
	v441 = v436 & int32(2147483647)
	if v441 != v437 {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	if v448 != 0 {
		goto L172
	} else {
		goto L173
	}
L165:
	;
	v444 = v436 - v437
	goto L167
L166:
	;
	v444 = int32(0)
	goto L167
L167:
	;
	if v441 != int32(2147483647) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v448 = v444
	goto L170
L169:
	;
	v448 = int32(0)
	goto L170
L170:
	;
	v450 = base.AtomicRmwCmpxchg32(m, v425, int32(0), v436, v448)
	if v450 != v436 {
		goto L163
	} else {
		goto L171
	}
L171:
	;
	goto L164
L172:
	;
	goto L162
L173:
	;
	v452 = int32(0)
	if base.B2i32(v435 == v452)&base.B2i32(v452 <= v436) != 0 {
		goto L172
	} else {
		goto L174
	}
L174:
	;
	F___wasilibc_futex_wake_wasix(m, v425, v441)
	mBase = m.M
	goto L172
L175:
	;
	v466 = m.G0
	v468 = v466 - int32(16)
	m.G0 = v468
	v470 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(696))), 0, 8)))
	if v470 <= int64(0) {
		goto L179
	} else {
		goto L180
	}
L176:
	;
	v507 = int32(0)
	v511 = base.AtomicRmwCmpxchg32(m, int32(18739648), v507, v507, int32(2147483647))
	goto L189
L178:
	;
	goto L176
L179:
	;
	m.G0 = v468 + int32(16)
	goto L178
L180:
	;
	v474 = base.I64_div_u_s(v470, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 0, 8))) = v474
	v478 = v474*int64(3294967296) + v470
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 8, 4))) = uint32(v478)
	v480 = m.G1
	goto L181
L181:
	;
	v486 = F_clock_nanosleep(m, v468)
	mBase = m.M
	if v486 != 0 {
		goto L183
	} else {
		goto L184
	}
L182:
	;
	goto L179
L183:
	;
	v487 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4))) = v486
	v491 = int32(-1)
	goto L185
L184:
	;
	v491 = int32(0)
	goto L185
L185:
	;
	if v491 != int32(-1) {
		goto L179
	} else {
		goto L186
	}
L186:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 4)))
	if v494 == int32(27) {
		goto L181
	} else {
		goto L187
	}
L187:
	;
	goto L182
L188:
	;
	if v511 != 0 {
		goto L192
	} else {
		goto L193
	}
L189:
	;
	goto L191
L191:
	;
	goto L188
L192:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v514 = m.ExcPending
	if v514 != 0 {
		goto L82
	} else {
		goto L195
	}
L193:
	;
	goto L194
L194:
	;
	v516 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v411, int32(352), 4)))))
	if base.Ui32(int32(1)) < base.Ui32(v516) {
		goto L157
	} else {
		goto L196
	}
L195:
	;
	goto L194
L196:
	;
	goto L158
L197:
	;
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v11+int32(656), v11, int32(1))
	mBase = m.M
	v544 = m.ExcPending
	if v544 != 0 {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	goto L201
L199:
	;
	goto L82
L200:
	;
	goto L198
L201:
	;
	v547 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v11, int32(1), int32(15))
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	if v547 != 0 {
		goto L205
	} else {
		goto L206
	}
L203:
	;
	goto L82
L204:
	;
	goto L202
L205:
	;
	v550 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v547, int32(352), 4)))))
	if base.Ui32(int32(2)) <= base.Ui32(v550) {
		goto L208
	} else {
		goto L209
	}
L206:
	;
	goto L207
L207:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 680, 4))) = int32(8812197)
	goto L251
L208:
	;
	goto L211
L209:
	;
	goto L210
L210:
	;
	v665 = base.AtomicRmwSub32(m, v547, int32(352), int32(1))
	goto L207
L211:
	;
	goto L213
L212:
	;
	goto L210
L213:
	;
	v561 = int32(18739648)
	goto L217
L214:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 696, 8))) = int64(50000000)
	goto L229
L216:
	;
	goto L214
L217:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v573 = int32(1)
	v577 = v572 & int32(2147483647)
	if v577 != v573 {
		goto L219
	} else {
		goto L220
	}
L218:
	;
	if v584 != 0 {
		goto L226
	} else {
		goto L227
	}
L219:
	;
	v580 = v572 - v573
	goto L221
L220:
	;
	v580 = int32(0)
	goto L221
L221:
	;
	if v577 != int32(2147483647) {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v584 = v580
	goto L224
L223:
	;
	v584 = int32(0)
	goto L224
L224:
	;
	v586 = base.AtomicRmwCmpxchg32(m, v561, int32(0), v572, v584)
	if v586 != v572 {
		goto L217
	} else {
		goto L225
	}
L225:
	;
	goto L218
L226:
	;
	goto L216
L227:
	;
	v588 = int32(0)
	if base.B2i32(v571 == v588)&base.B2i32(v588 <= v572) != 0 {
		goto L226
	} else {
		goto L228
	}
L228:
	;
	F___wasilibc_futex_wake_wasix(m, v561, v577)
	mBase = m.M
	goto L226
L229:
	;
	v602 = m.G0
	v604 = v602 - int32(16)
	m.G0 = v604
	v606 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(696))), 0, 8)))
	if v606 <= int64(0) {
		goto L233
	} else {
		goto L234
	}
L230:
	;
	v643 = int32(0)
	v647 = base.AtomicRmwCmpxchg32(m, int32(18739648), v643, v643, int32(2147483647))
	goto L243
L232:
	;
	goto L230
L233:
	;
	m.G0 = v604 + int32(16)
	goto L232
L234:
	;
	v610 = base.I64_div_u_s(v606, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 8))) = v610
	v614 = v610*int64(3294967296) + v606
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 8, 4))) = uint32(v614)
	v616 = m.G1
	goto L235
L235:
	;
	v622 = F_clock_nanosleep(m, v604)
	mBase = m.M
	if v622 != 0 {
		goto L237
	} else {
		goto L238
	}
L236:
	;
	goto L233
L237:
	;
	v623 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 4))) = v622
	v627 = int32(-1)
	goto L239
L238:
	;
	v627 = int32(0)
	goto L239
L239:
	;
	if v627 != int32(-1) {
		goto L233
	} else {
		goto L240
	}
L240:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 0, 4)))
	if v630 == int32(27) {
		goto L235
	} else {
		goto L241
	}
L241:
	;
	goto L236
L242:
	;
	if v647 != 0 {
		goto L246
	} else {
		goto L247
	}
L243:
	;
	goto L245
L245:
	;
	goto L242
L246:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v650 = m.ExcPending
	if v650 != 0 {
		goto L82
	} else {
		goto L249
	}
L247:
	;
	goto L248
L248:
	;
	v652 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v547, int32(352), 4)))))
	if base.Ui32(int32(1)) < base.Ui32(v652) {
		goto L211
	} else {
		goto L250
	}
L249:
	;
	goto L248
L250:
	;
	goto L212
L251:
	;
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v11+int32(656), v11, int32(1))
	mBase = m.M
	v680 = m.ExcPending
	if v680 != 0 {
		goto L253
	} else {
		goto L254
	}
L252:
	;
	goto L255
L253:
	;
	goto L82
L254:
	;
	goto L252
L255:
	;
	v683 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v11, int32(1), int32(15))
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L257
	} else {
		goto L258
	}
L256:
	;
	if v683 != 0 {
		goto L259
	} else {
		goto L260
	}
L257:
	;
	goto L82
L258:
	;
	goto L256
L259:
	;
	v686 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v683, int32(352), 4)))))
	if base.Ui32(int32(2)) <= base.Ui32(v686) {
		goto L262
	} else {
		goto L263
	}
L260:
	;
	goto L261
L261:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 680, 4))) = int32(8811505)
	goto L305
L262:
	;
	goto L265
L263:
	;
	goto L264
L264:
	;
	v801 = base.AtomicRmwSub32(m, v683, int32(352), int32(1))
	goto L261
L265:
	;
	goto L267
L266:
	;
	goto L264
L267:
	;
	v697 = int32(18739648)
	goto L271
L268:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 696, 8))) = int64(50000000)
	goto L283
L270:
	;
	goto L268
L271:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v709 = int32(1)
	v713 = v708 & int32(2147483647)
	if v713 != v709 {
		goto L273
	} else {
		goto L274
	}
L272:
	;
	if v720 != 0 {
		goto L280
	} else {
		goto L281
	}
L273:
	;
	v716 = v708 - v709
	goto L275
L274:
	;
	v716 = int32(0)
	goto L275
L275:
	;
	if v713 != int32(2147483647) {
		goto L276
	} else {
		goto L277
	}
L276:
	;
	v720 = v716
	goto L278
L277:
	;
	v720 = int32(0)
	goto L278
L278:
	;
	v722 = base.AtomicRmwCmpxchg32(m, v697, int32(0), v708, v720)
	if v722 != v708 {
		goto L271
	} else {
		goto L279
	}
L279:
	;
	goto L272
L280:
	;
	goto L270
L281:
	;
	v724 = int32(0)
	if base.B2i32(v707 == v724)&base.B2i32(v724 <= v708) != 0 {
		goto L280
	} else {
		goto L282
	}
L282:
	;
	F___wasilibc_futex_wake_wasix(m, v697, v713)
	mBase = m.M
	goto L280
L283:
	;
	v738 = m.G0
	v740 = v738 - int32(16)
	m.G0 = v740
	v742 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(696))), 0, 8)))
	if v742 <= int64(0) {
		goto L287
	} else {
		goto L288
	}
L284:
	;
	v779 = int32(0)
	v783 = base.AtomicRmwCmpxchg32(m, int32(18739648), v779, v779, int32(2147483647))
	goto L297
L286:
	;
	goto L284
L287:
	;
	m.G0 = v740 + int32(16)
	goto L286
L288:
	;
	v746 = base.I64_div_u_s(v742, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 0, 8))) = v746
	v750 = v746*int64(3294967296) + v742
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 8, 4))) = uint32(v750)
	v752 = m.G1
	goto L289
L289:
	;
	v758 = F_clock_nanosleep(m, v740)
	mBase = m.M
	if v758 != 0 {
		goto L291
	} else {
		goto L292
	}
L290:
	;
	goto L287
L291:
	;
	v759 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 0, 4))) = v758
	v763 = int32(-1)
	goto L293
L292:
	;
	v763 = int32(0)
	goto L293
L293:
	;
	if v763 != int32(-1) {
		goto L287
	} else {
		goto L294
	}
L294:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 0, 4)))
	if v766 == int32(27) {
		goto L289
	} else {
		goto L295
	}
L295:
	;
	goto L290
L296:
	;
	if v783 != 0 {
		goto L300
	} else {
		goto L301
	}
L297:
	;
	goto L299
L299:
	;
	goto L296
L300:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v786 = m.ExcPending
	if v786 != 0 {
		goto L82
	} else {
		goto L303
	}
L301:
	;
	goto L302
L302:
	;
	v788 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v683, int32(352), 4)))))
	if base.Ui32(int32(1)) < base.Ui32(v788) {
		goto L265
	} else {
		goto L304
	}
L303:
	;
	goto L302
L304:
	;
	goto L266
L305:
	;
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v11+int32(656), v11, int32(1))
	mBase = m.M
	v816 = m.ExcPending
	if v816 != 0 {
		goto L307
	} else {
		goto L308
	}
L306:
	;
	goto L309
L307:
	;
	goto L82
L308:
	;
	goto L306
L309:
	;
	v819 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v11, int32(1), int32(15))
	mBase = m.M
	v820 = m.ExcPending
	if v820 != 0 {
		goto L311
	} else {
		goto L312
	}
L310:
	;
	if v819 != 0 {
		goto L313
	} else {
		goto L314
	}
L311:
	;
	goto L82
L312:
	;
	goto L310
L313:
	;
	v822 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v819, int32(352), 4)))))
	if base.Ui32(int32(2)) <= base.Ui32(v822) {
		goto L316
	} else {
		goto L317
	}
L314:
	;
	goto L315
L315:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 680, 4))) = int32(8809207)
	goto L359
L316:
	;
	goto L319
L317:
	;
	goto L318
L318:
	;
	v937 = base.AtomicRmwSub32(m, v819, int32(352), int32(1))
	goto L315
L319:
	;
	goto L321
L320:
	;
	goto L318
L321:
	;
	v833 = int32(18739648)
	goto L325
L322:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 696, 8))) = int64(50000000)
	goto L337
L324:
	;
	goto L322
L325:
	;
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v845 = int32(1)
	v849 = v844 & int32(2147483647)
	if v849 != v845 {
		goto L327
	} else {
		goto L328
	}
L326:
	;
	if v856 != 0 {
		goto L334
	} else {
		goto L335
	}
L327:
	;
	v852 = v844 - v845
	goto L329
L328:
	;
	v852 = int32(0)
	goto L329
L329:
	;
	if v849 != int32(2147483647) {
		goto L330
	} else {
		goto L331
	}
L330:
	;
	v856 = v852
	goto L332
L331:
	;
	v856 = int32(0)
	goto L332
L332:
	;
	v858 = base.AtomicRmwCmpxchg32(m, v833, int32(0), v844, v856)
	if v858 != v844 {
		goto L325
	} else {
		goto L333
	}
L333:
	;
	goto L326
L334:
	;
	goto L324
L335:
	;
	v860 = int32(0)
	if base.B2i32(v843 == v860)&base.B2i32(v860 <= v844) != 0 {
		goto L334
	} else {
		goto L336
	}
L336:
	;
	F___wasilibc_futex_wake_wasix(m, v833, v849)
	mBase = m.M
	goto L334
L337:
	;
	v874 = m.G0
	v876 = v874 - int32(16)
	m.G0 = v876
	v878 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(696))), 0, 8)))
	if v878 <= int64(0) {
		goto L341
	} else {
		goto L342
	}
L338:
	;
	v915 = int32(0)
	v919 = base.AtomicRmwCmpxchg32(m, int32(18739648), v915, v915, int32(2147483647))
	goto L351
L340:
	;
	goto L338
L341:
	;
	m.G0 = v876 + int32(16)
	goto L340
L342:
	;
	v882 = base.I64_div_u_s(v878, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 0, 8))) = v882
	v886 = v882*int64(3294967296) + v878
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v876)), 8, 4))) = uint32(v886)
	v888 = m.G1
	goto L343
L343:
	;
	v894 = F_clock_nanosleep(m, v876)
	mBase = m.M
	if v894 != 0 {
		goto L345
	} else {
		goto L346
	}
L344:
	;
	goto L341
L345:
	;
	v895 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895)), 0, 4))) = v894
	v899 = int32(-1)
	goto L347
L346:
	;
	v899 = int32(0)
	goto L347
L347:
	;
	if v899 != int32(-1) {
		goto L341
	} else {
		goto L348
	}
L348:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v888)), 0, 4)))
	if v902 == int32(27) {
		goto L343
	} else {
		goto L349
	}
L349:
	;
	goto L344
L350:
	;
	if v919 != 0 {
		goto L354
	} else {
		goto L355
	}
L351:
	;
	goto L353
L353:
	;
	goto L350
L354:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v922 = m.ExcPending
	if v922 != 0 {
		goto L82
	} else {
		goto L357
	}
L355:
	;
	goto L356
L356:
	;
	v924 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v819, int32(352), 4)))))
	if base.Ui32(int32(1)) < base.Ui32(v924) {
		goto L319
	} else {
		goto L358
	}
L357:
	;
	goto L356
L358:
	;
	goto L320
L359:
	;
	F__Z18fts_get_table_namePK11fts_table_tPcb(m, v11+int32(656), v11, int32(1))
	mBase = m.M
	v952 = m.ExcPending
	if v952 != 0 {
		goto L361
	} else {
		goto L362
	}
L360:
	;
	goto L363
L361:
	;
	goto L82
L362:
	;
	goto L360
L363:
	;
	v955 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v11, int32(1), int32(15))
	mBase = m.M
	v956 = m.ExcPending
	if v956 != 0 {
		goto L365
	} else {
		goto L366
	}
L364:
	;
	if v955 != 0 {
		goto L367
	} else {
		goto L368
	}
L365:
	;
	goto L82
L366:
	;
	goto L364
L367:
	;
	v958 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v955, int32(352), 4)))))
	if base.Ui32(int32(2)) <= base.Ui32(v958) {
		goto L370
	} else {
		goto L371
	}
L368:
	;
	goto L369
L369:
	;
	v1083 = v249 + int32(1)
	v1084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	if base.Ui32(v1083) < base.Ui32(v1084) {
		v249 = v1083
		goto L87
	} else {
		goto L413
	}
L370:
	;
	goto L373
L371:
	;
	goto L372
L372:
	;
	v1073 = base.AtomicRmwSub32(m, v955, int32(352), int32(1))
	goto L369
L373:
	;
	goto L375
L374:
	;
	goto L372
L375:
	;
	v969 = int32(18739648)
	goto L379
L376:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 696, 8))) = int64(50000000)
	goto L391
L378:
	;
	goto L376
L379:
	;
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v980 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v981 = int32(1)
	v985 = v980 & int32(2147483647)
	if v985 != v981 {
		goto L381
	} else {
		goto L382
	}
L380:
	;
	if v992 != 0 {
		goto L388
	} else {
		goto L389
	}
L381:
	;
	v988 = v980 - v981
	goto L383
L382:
	;
	v988 = int32(0)
	goto L383
L383:
	;
	if v985 != int32(2147483647) {
		goto L384
	} else {
		goto L385
	}
L384:
	;
	v992 = v988
	goto L386
L385:
	;
	v992 = int32(0)
	goto L386
L386:
	;
	v994 = base.AtomicRmwCmpxchg32(m, v969, int32(0), v980, v992)
	if v994 != v980 {
		goto L379
	} else {
		goto L387
	}
L387:
	;
	goto L380
L388:
	;
	goto L378
L389:
	;
	v996 = int32(0)
	if base.B2i32(v979 == v996)&base.B2i32(v996 <= v980) != 0 {
		goto L388
	} else {
		goto L390
	}
L390:
	;
	F___wasilibc_futex_wake_wasix(m, v969, v985)
	mBase = m.M
	goto L388
L391:
	;
	v1010 = m.G0
	v1012 = v1010 - int32(16)
	m.G0 = v1012
	v1014 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(696))), 0, 8)))
	if v1014 <= int64(0) {
		goto L395
	} else {
		goto L396
	}
L392:
	;
	v1051 = int32(0)
	v1055 = base.AtomicRmwCmpxchg32(m, int32(18739648), v1051, v1051, int32(2147483647))
	goto L405
L394:
	;
	goto L392
L395:
	;
	m.G0 = v1012 + int32(16)
	goto L394
L396:
	;
	v1018 = base.I64_div_u_s(v1014, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 0, 8))) = v1018
	v1022 = v1018*int64(3294967296) + v1014
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1012)), 8, 4))) = uint32(v1022)
	v1024 = m.G1
	goto L397
L397:
	;
	v1030 = F_clock_nanosleep(m, v1012)
	mBase = m.M
	if v1030 != 0 {
		goto L399
	} else {
		goto L400
	}
L398:
	;
	goto L395
L399:
	;
	v1031 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1031)), 0, 4))) = v1030
	v1035 = int32(-1)
	goto L401
L400:
	;
	v1035 = int32(0)
	goto L401
L401:
	;
	if v1035 != int32(-1) {
		goto L395
	} else {
		goto L402
	}
L402:
	;
	v1038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1024)), 0, 4)))
	if v1038 == int32(27) {
		goto L397
	} else {
		goto L403
	}
L403:
	;
	goto L398
L404:
	;
	if v1055 != 0 {
		goto L408
	} else {
		goto L409
	}
L405:
	;
	goto L407
L407:
	;
	goto L404
L408:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v1058 = m.ExcPending
	if v1058 != 0 {
		goto L82
	} else {
		goto L411
	}
L409:
	;
	goto L410
L410:
	;
	v1060 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v955, int32(352), 4)))))
	if base.Ui32(int32(1)) < base.Ui32(v1060) {
		goto L373
	} else {
		goto L412
	}
L411:
	;
	goto L410
L412:
	;
	goto L374
L413:
	;
	goto L88
L414:
	;
	v1094 = int32(18739648)
	goto L418
L415:
	;
	goto L81
L417:
	;
	goto L415
L418:
	;
	v1104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v1105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v1106 = int32(1)
	v1110 = v1105 & int32(2147483647)
	if v1110 != v1106 {
		goto L420
	} else {
		goto L421
	}
L419:
	;
	if v1117 != 0 {
		goto L427
	} else {
		goto L428
	}
L420:
	;
	v1113 = v1105 - v1106
	goto L422
L421:
	;
	v1113 = int32(0)
	goto L422
L422:
	;
	if v1110 != int32(2147483647) {
		goto L423
	} else {
		goto L424
	}
L423:
	;
	v1117 = v1113
	goto L425
L424:
	;
	v1117 = int32(0)
	goto L425
L425:
	;
	v1119 = base.AtomicRmwCmpxchg32(m, v1094, int32(0), v1105, v1117)
	if v1119 != v1105 {
		goto L418
	} else {
		goto L426
	}
L426:
	;
	goto L419
L427:
	;
	goto L417
L428:
	;
	v1121 = int32(0)
	if base.B2i32(v1104 == v1121)&base.B2i32(v1121 <= v1105) != 0 {
		goto L427
	} else {
		goto L429
	}
L429:
	;
	F___wasilibc_futex_wake_wasix(m, v1094, v1110)
	mBase = m.M
	goto L427
L430:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L431:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
