package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN10dict_sys_t15evict_table_LRUEb(m *base.Module, l0 int32) int32 {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	v2 = int32(0)
	v10 = m.G0
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749720, 0, 4)))
	goto L1
L1:
	;
	v15 = int32(0)
	v19 = base.AtomicRmwCmpxchg32(m, int32(18739648), v15, v15, int32(2147483647))
	goto L5
L2:
	;
	goto L9
L4:
	;
	goto L2
L5:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	goto L52
L9:
	;
	if v19 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	m.ExcPending = 0
	m.G0 = v10
	F__ZSt9terminatev(m)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L50
	} else {
		goto L51
	}
L12:
	;
	F_tpool_wait_begin(m)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739724, 0, 4)))
	if base.Ui32(v31) < base.Ui32(v12) {
		v145 = v2
		goto L8
	} else {
		goto L18
	}
L15:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L11
	} else {
		goto L16
	}
L16:
	;
	F_tpool_wait_end(m)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	goto L14
L18:
	;
	if l0 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v36 = int32(base.Ui32(v31) >> (uint(int32(1)) % 32))
	goto L21
L20:
	;
	v36 = int32(0)
	goto L21
L21:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739732, 0, 4)))
	v41 = v31
	v44 = v2
	v46 = v38
	goto L22
L22:
	;
	if v46 == int32(0) {
		v145 = v44
		goto L8
	} else {
		goto L24
	}
L24:
	;
	if base.Ui32(v41) <= base.Ui32(v36) {
		v145 = v44
		goto L8
	} else {
		goto L25
	}
L25:
	;
	if base.Ui32(v31-v44) <= base.Ui32(v12) {
		v145 = v44
		goto L8
	} else {
		goto L26
	}
L26:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 49, 1))))
	if v53&int32(4) == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8673766), int32(8702390), int32(1213))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L11
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 188, 4)))
	if v63 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L31:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8892362), int32(8702390), int32(1214))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L11
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 200, 4)))
	if v69 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L35:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8892389), int32(8702390), int32(1215))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L11
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 152, 4)))
	v77 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v46, int32(352), 4)))))
	if v77 != 0 {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L39:
	;
	F__ZN10dict_sys_t6removeEP12dict_table_tbb(m, v46, int32(1), int32(0))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L11
	} else {
		goto L49
	}
L40:
	;
	v41 = v41 - int32(1)
	v46 = v75
	goto L22
L41:
	;
	v78 = F__Z20lock_table_has_locksP12dict_table_t(m, v46)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L11
	} else {
		goto L42
	}
L42:
	;
	if v78 != 0 {
		goto L40
	} else {
		goto L43
	}
L43:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 92, 4)))
	if v80 == int32(0) {
		goto L39
	} else {
		goto L44
	}
L44:
	;
	v83 = v80
	goto L45
L45:
	;
	__spinGuard++
	if __spinGuard&16383 == 0 {
		base.SpinRelax()
	}
	v93 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v83, int32(76), 4)))))
	if v93 != 0 {
		goto L40
	} else {
		goto L47
	}
L46:
	;
	goto L39
L47:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 60, 4)))
	if v94 != 0 {
		v83 = v94
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	v119 = int32(1)
	v41 = v41 - v119
	v44 = v44 + v119
	v46 = v75
	goto L22
L50:
	;
	return int32(0)
L51:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L52:
	;
	v149 = int32(18739648)
	goto L56
L53:
	;
	return v145
L55:
	;
	goto L53
L56:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v161 = int32(1)
	v165 = v160 & int32(2147483647)
	if v165 != v161 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v172 != 0 {
		goto L65
	} else {
		goto L66
	}
L58:
	;
	v168 = v160 - v161
	goto L60
L59:
	;
	v168 = int32(0)
	goto L60
L60:
	;
	if v165 != int32(2147483647) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v172 = v168
	goto L63
L62:
	;
	v172 = int32(0)
	goto L63
L63:
	;
	v174 = base.AtomicRmwCmpxchg32(m, v149, int32(0), v160, v172)
	if v174 != v160 {
		goto L56
	} else {
		goto L64
	}
L64:
	;
	goto L57
L65:
	;
	goto L55
L66:
	;
	v176 = int32(0)
	if base.B2i32(v159 == v176)&base.B2i32(v176 <= v160) != 0 {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	F___wasilibc_futex_wake_wasix(m, v149, v165)
	mBase = m.M
	goto L65
}
func F__ZN10dict_sys_t6removeEP12dict_table_tbb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v128 int64
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int64
	_ = v145
	var v146 int32
	_ = v146
	var v148 int64
	_ = v148
	var v155 int64
	_ = v155
	var v158 int64
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int64
	_ = v166
	var v172 int32
	_ = v172
	var v175 int64
	_ = v175
	var v178 int64
	_ = v178
	var v179 int64
	_ = v179
	var v183 int32
	_ = v183
	var v185 int64
	_ = v185
	var v186 int64
	_ = v186
	var v188 int64
	_ = v188
	var v193 int64
	_ = v193
	var v200 int64
	_ = v200
	var v201 int64
	_ = v201
	var v206 int64
	_ = v206
	var v213 int64
	_ = v213
	var v214 int64
	_ = v214
	var v219 int64
	_ = v219
	var v226 int64
	_ = v226
	var v227 int64
	_ = v227
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v234 int64
	_ = v234
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v364 int64
	_ = v364
	var v365 int32
	_ = v365
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v438 int32
	_ = v438
	var v439 int64
	_ = v439
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v451 int64
	_ = v451
	var v452 int32
	_ = v452
	var v454 int64
	_ = v454
	var v461 int64
	_ = v461
	var v464 int64
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int64
	_ = v472
	var v478 int32
	_ = v478
	var v481 int64
	_ = v481
	var v484 int64
	_ = v484
	var v485 int64
	_ = v485
	var v489 int32
	_ = v489
	var v491 int64
	_ = v491
	var v492 int64
	_ = v492
	var v494 int64
	_ = v494
	var v499 int64
	_ = v499
	var v506 int64
	_ = v506
	var v507 int64
	_ = v507
	var v512 int64
	_ = v512
	var v519 int64
	_ = v519
	var v520 int64
	_ = v520
	var v525 int64
	_ = v525
	var v532 int64
	_ = v532
	var v533 int64
	_ = v533
	var v535 int32
	_ = v535
	var v540 int64
	_ = v540
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v566 int32
	_ = v566
	var v573 int32
	_ = v573
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int64
	_ = v592
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v610 int32
	_ = v610
	var v617 int32
	_ = v617
	var v624 int32
	_ = v624
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v636 int32
	_ = v636
	var v640 int32
	_ = v640
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v673 int32
	_ = v673
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v715 int32
	_ = v715
	var v719 int32
	_ = v719
	var v722 int64
	_ = v722
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v750 int32
	_ = v750
	var v754 int32
	_ = v754
	var v757 int64
	_ = v757
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v780 int32
	_ = v780
	var v784 int32
	_ = v784
	var v788 int32
	_ = v788
	var v791 int64
	_ = v791
	var v805 int32
	_ = v805
	var v808 int32
	_ = v808
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v816 int32
	_ = v816
	var v820 int32
	_ = v820
	var v823 int64
	_ = v823
	var v825 int32
	_ = v825
	var v828 int32
	_ = v828
	var v829 int32
	_ = v829
	var v833 int32
	_ = v833
	var v837 int32
	_ = v837
	var v840 int64
	_ = v840
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v852 int64
	_ = v852
	var v868 int32
	_ = v868
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v884 int32
	_ = v884
	var v891 int32
	_ = v891
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v916 int32
	_ = v916
	var v928 int32
	_ = v928
	var v935 int32
	_ = v935
	var v947 int32
	_ = v947
	var v952 int32
	_ = v952
	var v958 int32
	_ = v958
	var v960 int32
	_ = v960
	var v965 int32
	_ = v965
	var v969 int32
	_ = v969
	var v973 int32
	_ = v973
	var v979 int32
	_ = v979
	var v982 int32
	_ = v982
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v995 int32
	_ = v995
	var v998 int32
	_ = v998
	var v1001 int32
	_ = v1001
	var v1007 int32
	_ = v1007
	var v1019 int32
	_ = v1019
	var v1025 int32
	_ = v1025
	var v1032 int32
	_ = v1032
	var v1037 int32
	_ = v1037
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1049 int32
	_ = v1049
	var v1057 int32
	_ = v1057
	var v1073 int32
	_ = v1073
	v11 = m.G0
	goto L3
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	return
L3:
	;
	v13 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(352), 4)))))
	if v13 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L2
L5:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v1073 = m.ExcPending
	if v1073 != 0 {
		goto L255
	} else {
		goto L256
	}
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823877), int32(8702390), int32(1682))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v20 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(348), 4)))))
	if v20 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L1
L10:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8823284), int32(8702390), int32(1683))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L5
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v28 = l0 + int32(184)
	F__ZNSt3__28for_eachB8ne200100INS_21__tree_const_iteratorIP14dict_foreign_tPNS_11__tree_nodeIS3_PvEElEE27dict_foreign_remove_partialEET0_T_SB_SA_(m, v26, v28)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L5
	} else {
		goto L14
	}
L13:
	;
	goto L1
L14:
	;
	v32 = l0 + int32(180)
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	if v33 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = v28
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8))) = int64(0)
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v44 = l0 + int32(196)
	if v42 != v44 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v32, v34)
	mBase = m.M
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v32, v36)
	mBase = m.M
	F___wrap_free(m, v33)
	mBase = m.M
	goto L18
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	v49 = v42
	goto L22
L20:
	;
	goto L21
L21:
	;
	goto L35
L22:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
	v57 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 48, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 36, 4))) = v57
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	if v61 != 0 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L21
L24:
	;
	if v89 != v44 {
		v49 = v89
		goto L22
	} else {
		goto L34
	}
L25:
	;
	v66 = v61
	goto L28
L26:
	;
	goto L27
L27:
	;
	v76 = v49
	goto L31
L28:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	if v72 != 0 {
		v66 = v72
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v89 = v66
	goto L24
L31:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	if v76 != v84 {
		v76 = v83
		goto L31
	} else {
		goto L33
	}
L32:
	;
	v89 = v83
	goto L24
L33:
	;
	goto L32
L34:
	;
	goto L23
L35:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v117 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v122 = F_strlen(m, v121)
	mBase = m.M
	v128 = base.I64_extend_i32_u(int32(-1))
	v129 = v121 + v122
	v133 = (v121 + int32(15)) & int32(-16)
	if base.Ui32(v129) < base.Ui32(v133) {
		goto L43
	} else {
		goto L44
	}
L37:
	;
	F__ZL32dict_index_remove_from_cache_lowP12dict_table_tP12dict_index_tm(m, l0, v117, l1)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L5
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	goto L36
L40:
	;
	goto L35
L41:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739684, 0, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739680, 0, 4)))
	v550 = base.I32_rem_u_s(base.I32_wrap_i64(v540)^int32(-1), v549)
	v553 = v547 + v550<<(uint(int32(2))%32)
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 0, 4)))
	if l0 != v554 {
		goto L85
	} else {
		goto L86
	}
L42:
	;
	v237 = v129 - v233
	if int32(16) <= v237 {
		goto L60
	} else {
		goto L61
	}
L43:
	;
	v233 = v121
	v234 = v128
	goto L42
L44:
	;
	goto L45
L45:
	;
	if v121 == v133 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v233 = v121
	v234 = v128
	goto L42
L47:
	;
	goto L48
L48:
	;
	v136 = int32(0)
	v139 = (v136 - v121) & int32(3)
	if v139 == v136 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v121-v133) {
		v233 = v133
		v234 = v166
		goto L42
	} else {
		goto L56
	}
L50:
	;
	v163 = v121
	v166 = v128
	goto L49
L51:
	;
	goto L52
L52:
	;
	v142 = v121
	v145 = v128
	v146 = v139
	goto L53
L53:
	;
	v148 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	v155 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v148^v145&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v158 = v155 ^ int64(base.Ui64(v145)>>(uint(int64(8))%64))
	v159 = int32(1)
	v160 = v142 + v159
	v162 = v146 - v159
	if v162 != 0 {
		v142 = v160
		v145 = v158
		v146 = v162
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v163 = v160
	v166 = v158
	goto L49
L55:
	;
	goto L54
L56:
	;
	v172 = v163
	v175 = v166
	goto L57
L57:
	;
	v178 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 1))))
	v179 = int64(255)
	v183 = int32(2)
	v185 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v178^v175&v179)<<(uint(v183)%32))), 16320896, 4))))
	v186 = int64(8)
	v188 = v185 ^ int64(base.Ui64(v175)>>(uint(v186)%64))
	v193 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+int32(1))), 0, 1))))
	v200 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v193^v188&v179)<<(uint(v183)%32))), 16320896, 4))))
	v201 = int64(base.Ui64(v188)>>(uint(v186)%64)) ^ v200
	v206 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+v183)), 0, 1))))
	v213 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v206^v201&v179)<<(uint(v183)%32))), 16320896, 4))))
	v214 = int64(base.Ui64(v201)>>(uint(v186)%64)) ^ v213
	v219 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172+int32(3))), 0, 1))))
	v226 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v219^v214&v179)<<(uint(v183)%32))), 16320896, 4))))
	v227 = int64(base.Ui64(v214)>>(uint(v186)%64)) ^ v226
	v229 = v172 + int32(4)
	if v229 != v133 {
		v172 = v229
		v175 = v227
		goto L57
	} else {
		goto L59
	}
L58:
	;
	v233 = v133
	v234 = v227
	goto L42
L59:
	;
	goto L58
L60:
	;
	v242 = base.I32_wrap_i64(v234)
	v244 = v233
	v246 = v129 - v233
	goto L63
L61:
	;
	v363 = v233
	v364 = v234
	v365 = v237
	goto L62
L62:
	;
	if int32(8) <= v365 {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+int32(12))), 0, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+int32(8))), 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+int32(4))), 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4)))
	v258 = v257 ^ v242
	v259 = int32(6)
	v261 = int32(1020)
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v258)>>(uint(v259)%32))&v261)), 16322944, 4)))
	v264 = int32(255)
	v266 = int32(2)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258&v264<<(uint(v266)%32))), 16321920, 4)))
	v270 = int32(14)
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v258)>>(uint(v270)%32))&v261)), 16323968, 4)))
	v276 = int32(22)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v258)>>(uint(v276)%32))&v261)), 16320896, 4)))
	v282 = v256 ^ (v263 ^ v268 ^ v274 ^ v280)
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v282)>>(uint(v259)%32))&v261)), 16322944, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282&v264<<(uint(v266)%32))), 16321920, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v282)>>(uint(v270)%32))&v261)), 16323968, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v282)>>(uint(v276)%32))&v261)), 16320896, 4)))
	v306 = v253 ^ (v287 ^ v292 ^ v298 ^ v304)
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v306)>>(uint(v259)%32))&v261)), 16322944, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306&v264<<(uint(v266)%32))), 16321920, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v306)>>(uint(v270)%32))&v261)), 16323968, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v306)>>(uint(v276)%32))&v261)), 16320896, 4)))
	v330 = v250 ^ (v311 ^ v316 ^ v322 ^ v328)
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v330)>>(uint(v259)%32))&v261)), 16322944, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330&v264<<(uint(v266)%32))), 16321920, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v330)>>(uint(v270)%32))&v261)), 16323968, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v330)>>(uint(v276)%32))&v261)), 16320896, 4)))
	v353 = v335 ^ v340 ^ v346 ^ v352
	v354 = int32(16)
	v355 = v244 + v354
	v357 = v246 - v354
	if int32(15) < v357 {
		v242 = v353
		v244 = v355
		v246 = v357
		goto L63
	} else {
		goto L65
	}
L64:
	;
	v363 = v355
	v364 = base.I64_extend_i32_u(v353)
	v365 = v357
	goto L62
L65:
	;
	goto L64
L66:
	;
	v371 = base.I32_wrap_i64(v364)
	v373 = v363
	v375 = v129 - v363
	goto L69
L67:
	;
	v438 = v363
	v439 = v364
	goto L68
L68:
	;
	if v438 == v129 {
		v540 = v439
		goto L72
	} else {
		goto L73
	}
L69:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373+int32(4))), 0, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	v381 = v380 ^ v371
	v382 = int32(6)
	v384 = int32(1020)
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v381)>>(uint(v382)%32))&v384)), 16322944, 4)))
	v387 = int32(255)
	v389 = int32(2)
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381&v387<<(uint(v389)%32))), 16321920, 4)))
	v393 = int32(14)
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v381)>>(uint(v393)%32))&v384)), 16323968, 4)))
	v399 = int32(22)
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v381)>>(uint(v399)%32))&v384)), 16320896, 4)))
	v405 = v379 ^ (v386 ^ v391 ^ v397 ^ v403)
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v405)>>(uint(v382)%32))&v384)), 16322944, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405&v387<<(uint(v389)%32))), 16321920, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v405)>>(uint(v393)%32))&v384)), 16323968, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v405)>>(uint(v399)%32))&v384)), 16320896, 4)))
	v428 = v410 ^ v415 ^ v421 ^ v427
	v429 = int32(8)
	v430 = v373 + v429
	v432 = v375 - v429
	if int32(7) < v432 {
		v371 = v428
		v373 = v430
		v375 = v432
		goto L69
	} else {
		goto L71
	}
L70:
	;
	v438 = v430
	v439 = base.I64_extend_i32_u(v428)
	goto L68
L71:
	;
	goto L70
L72:
	;
	goto L41
L73:
	;
	v445 = (v129 - v438) & int32(3)
	if v445 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v438-v129) {
		v540 = v472
		goto L72
	} else {
		goto L81
	}
L75:
	;
	v469 = v438
	v472 = v439
	goto L74
L76:
	;
	goto L77
L77:
	;
	v448 = v438
	v451 = v439
	v452 = v445
	goto L78
L78:
	;
	v454 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 1))))
	v461 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v454^v451&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v464 = v461 ^ int64(base.Ui64(v451)>>(uint(int64(8))%64))
	v465 = int32(1)
	v466 = v448 + v465
	v468 = v452 - v465
	if v468 != 0 {
		v448 = v466
		v451 = v464
		v452 = v468
		goto L78
	} else {
		goto L80
	}
L79:
	;
	v469 = v466
	v472 = v464
	goto L74
L80:
	;
	goto L79
L81:
	;
	v478 = v469
	v481 = v472
	goto L82
L82:
	;
	v484 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 0, 1))))
	v485 = int64(255)
	v489 = int32(2)
	v491 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v484^v481&v485)<<(uint(v489)%32))), 16320896, 4))))
	v492 = int64(8)
	v494 = v491 ^ int64(base.Ui64(v481)>>(uint(v492)%64))
	v499 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478+int32(1))), 0, 1))))
	v506 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v499^v494&v485)<<(uint(v489)%32))), 16320896, 4))))
	v507 = int64(base.Ui64(v494)>>(uint(v492)%64)) ^ v506
	v512 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478+v489)), 0, 1))))
	v519 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v512^v507&v485)<<(uint(v489)%32))), 16320896, 4))))
	v520 = int64(base.Ui64(v507)>>(uint(v492)%64)) ^ v519
	v525 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478+int32(3))), 0, 1))))
	v532 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v525^v520&v485)<<(uint(v489)%32))), 16320896, 4))))
	v533 = int64(base.Ui64(v520)>>(uint(v492)%64)) ^ v532
	v535 = v478 + int32(4)
	if v535 != v129 {
		v478 = v535
		v481 = v533
		goto L82
	} else {
		goto L84
	}
L83:
	;
	v540 = v533
	goto L72
L84:
	;
	goto L83
L85:
	;
	v559 = v554
	goto L88
L86:
	;
	v573 = v554
	v580 = v553
	goto L87
L87:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 0, 4))) = v581
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 16, 4))) = int32(0)
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 37, 1))))
	if v587&int32(64) != 0 {
		goto L91
	} else {
		goto L92
	}
L88:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 16, 4)))
	if v566 != l0 {
		v559 = v566
		goto L88
	} else {
		goto L90
	}
L89:
	;
	v573 = v566
	v580 = v559 + int32(16)
	goto L87
L90:
	;
	goto L89
L91:
	;
	v590 = int32(18739768)
	goto L93
L92:
	;
	v590 = int32(18739688)
	goto L93
L93:
	;
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 4, 4)))
	v592 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 4)))
	v601 = base.I32_rem_u_s(base.I32_wrap_i64(v592)*int32(31)+base.I32_wrap_i64(int64(base.Ui64(v592)>>(uint(int64(32))%64))), v600)
	v604 = v591 + v601<<(uint(int32(2))%32)
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4)))
	if l0 != v605 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v610 = v605
	goto L97
L95:
	;
	v624 = v605
	v631 = v604
	goto L96
L96:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 0, 4))) = v632
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 8, 4))) = int32(0)
	v636 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 49, 1))))
	if v636&int32(4) != 0 {
		goto L101
	} else {
		goto L102
	}
L97:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 8, 4)))
	if v617 != l0 {
		v610 = v617
		goto L97
	} else {
		goto L99
	}
L98:
	;
	v624 = v617
	v631 = v610 + int32(8)
	goto L96
L99:
	;
	goto L98
L100:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	if v708 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L101:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739724, 0, 4)))
	if v640 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	goto L103
L103:
	;
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739740, 0, 4)))
	if v673 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L104:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		goto L5
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739736, 0, 4)))
	v650 = l0 + v649
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 4, 4)))
	if v651 != 0 {
		goto L109
	} else {
		goto L110
	}
L107:
	;
	goto L1
L108:
	;
	if v658 != 0 {
		goto L112
	} else {
		goto L113
	}
L109:
	;
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651+v649)), 0, 4))) = v653
	v658 = v653
	goto L108
L110:
	;
	goto L111
L111:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739732, 0, 4))) = v656
	v658 = v656
	goto L108
L112:
	;
	v661 = v658 + v649
	goto L114
L113:
	;
	v661 = int32(18739724)
	goto L114
L114:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 4, 4))) = v662
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 8))) = int64(0)
	v666 = int32(18739724)
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739724, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739724, 0, 4))) = v668 - int32(1)
	goto L100
L115:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822287), int32(8594848), int32(333))
	mBase = m.M
	v680 = m.ExcPending
	if v680 != 0 {
		goto L5
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739752, 0, 4)))
	v683 = l0 + v682
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 4, 4)))
	if v684 != 0 {
		goto L120
	} else {
		goto L121
	}
L118:
	;
	goto L1
L119:
	;
	if v691 != 0 {
		goto L123
	} else {
		goto L124
	}
L120:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684+v682)), 0, 4))) = v686
	v691 = v686
	goto L119
L121:
	;
	goto L122
L122:
	;
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739748, 0, 4))) = v689
	v691 = v689
	goto L119
L123:
	;
	v694 = v691 + v682
	goto L125
L124:
	;
	v694 = int32(18739740)
	goto L125
L125:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 4, 4))) = v695
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 8))) = int64(0)
	v699 = int32(18739740)
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739740, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739740, 0, 4))) = v701 - int32(1)
	goto L100
L126:
	;
	if l2 != 0 {
		goto L174
	} else {
		goto L175
	}
L127:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 40, 4)))
	if v711 != 0 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	if v711 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L129:
	;
	goto L130
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 40, 4))) = int32(0)
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 8, 4)))
	if v726 != 0 {
		goto L135
	} else {
		goto L136
	}
L131:
	;
	goto L130
L132:
	;
	F_dlfree(m, v711)
	mBase = m.M
	goto L131
L133:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v715 == int32(0) {
		goto L132
	} else {
		goto L134
	}
L134:
	;
	v719 = F_malloc_usable_size(m, v711)
	mBase = m.M
	v722 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v719))
	goto L132
L135:
	;
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 4, 4)))
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 4)))
	if v727 != int32(0)-v729 {
		goto L138
	} else {
		goto L139
	}
L136:
	;
	goto L137
L137:
	;
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	if v805 == int32(0) {
		goto L126
	} else {
		goto L155
	}
L138:
	;
	v732 = int32(0)
	v735 = v732
	v737 = v732
	v739 = v727
	v741 = v729
	goto L141
L139:
	;
	v780 = v726
	goto L140
L140:
	;
	if v780 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L141:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 8, 4)))
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744+v737)), 0, 4)))
	if v746 != 0 {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 8, 4)))
	v780 = v769
	goto L140
L143:
	;
	if v746 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L144:
	;
	v761 = v739
	v762 = v741
	goto L145
L145:
	;
	v766 = v735 + int32(1)
	if base.Ui32(v766) < base.Ui32(v761+v762) {
		v735 = v766
		v737 = v737 + int32(4)
		v739 = v761
		v741 = v762
		goto L141
	} else {
		goto L150
	}
L146:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 4, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 4)))
	v761 = v759
	v762 = v760
	goto L145
L147:
	;
	F_dlfree(m, v746)
	mBase = m.M
	goto L146
L148:
	;
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v750 == int32(0) {
		goto L147
	} else {
		goto L149
	}
L149:
	;
	v754 = F_malloc_usable_size(m, v746)
	mBase = m.M
	v757 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v754))
	goto L147
L150:
	;
	goto L142
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 8, 4))) = int32(0)
	goto L137
L152:
	;
	F_dlfree(m, v780)
	mBase = m.M
	goto L151
L153:
	;
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v784 == int32(0) {
		goto L152
	} else {
		goto L154
	}
L154:
	;
	v788 = F_malloc_usable_size(m, v780)
	mBase = m.M
	v791 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v788))
	goto L152
L155:
	;
	v808 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 35, 1))))
	if v808 < int32(0) {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 32, 4)))
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 24, 4)))
	if v812 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L157:
	;
	goto L158
L158:
	;
	v825 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 23, 1))))
	if v825 < int32(0) {
		goto L163
	} else {
		goto L164
	}
L159:
	;
	goto L158
L160:
	;
	F_dlfree(m, v812)
	mBase = m.M
	goto L159
L161:
	;
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v816 == int32(0) {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	v820 = F_malloc_usable_size(m, v812)
	mBase = m.M
	v823 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v820))
	goto L160
L163:
	;
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 20, 4)))
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 12, 4)))
	if v829 == int32(0) {
		goto L167
	} else {
		goto L168
	}
L164:
	;
	goto L165
L165:
	;
	if v805 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L166:
	;
	goto L165
L167:
	;
	F_dlfree(m, v829)
	mBase = m.M
	goto L166
L168:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v833 == int32(0) {
		goto L167
	} else {
		goto L169
	}
L169:
	;
	v837 = F_malloc_usable_size(m, v829)
	mBase = m.M
	v840 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v837))
	goto L167
L170:
	;
	goto L126
L171:
	;
	F_dlfree(m, v805)
	mBase = m.M
	goto L170
L172:
	;
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v845 == int32(0) {
		goto L171
	} else {
		goto L173
	}
L173:
	;
	v849 = F_malloc_usable_size(m, v805)
	mBase = m.M
	v852 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v849))
	goto L171
L174:
	;
	goto L177
L175:
	;
	goto L176
L176:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	if v875 != 0 {
		goto L184
	} else {
		goto L185
	}
L177:
	;
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(256))), 0, 4)))
	goto L181
L180:
	;
	goto L2
L181:
	;
	goto L183
L183:
	;
	goto L180
L184:
	;
	F__Z25fts_optimize_remove_tableP12dict_table_t(m, l0)
	mBase = m.M
	v877 = m.ExcPending
	if v877 != 0 {
		goto L5
	} else {
		goto L187
	}
L185:
	;
	goto L186
L186:
	;
	goto L189
L187:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	F__ZN5fts_tD2Ev(m, v878)
	mBase = m.M
	v880 = m.ExcPending
	if v880 != 0 {
		goto L5
	} else {
		goto L188
	}
L188:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4))) = int32(0)
	goto L186
L189:
	;
	v884 = l0 + int32(256)
	v891 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 0, 1))))
	if v891&int32(15) == int32(0) {
		goto L193
	} else {
		goto L194
	}
L190:
	;
	if v1032 != 0 {
		goto L239
	} else {
		goto L240
	}
L192:
	;
	goto L190
L193:
	;
	v897 = int32(10)
	v899 = base.AtomicRmwCmpxchg32(m, v884, int32(4), int32(0), v897)
	v1032 = v899 & v897
	goto L192
L194:
	;
	goto L195
L195:
	;
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 0, 4)))
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 4, 4)))
	v905 = v903 & int32(1073741823)
	v906 = m.G1
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906+int32(4))), 0, 4)))
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 20, 4)))
	if v905 != v910 {
		goto L200
	} else {
		goto L201
	}
L196:
	;
	v1032 = v1025
	goto L192
L197:
	;
	v1025 = v1019
	goto L196
L198:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 16, 4))) = v995
	v998 = v909 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 12, 4))) = v998
	v1001 = l0 + int32(272)
	if v995 != v998 {
		goto L235
	} else {
		goto L236
	}
L199:
	;
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 8, 4)))
	if v982 == int32(0) {
		v992 = v979
		goto L198
	} else {
		goto L231
	}
L200:
	;
	v935 = int32(56)
	if v905 == int32(1073741822) {
		v1019 = v935
		goto L197
	} else {
		goto L207
	}
L201:
	;
	if v902&int32(8) == int32(0) {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	if v902&int32(3) != int32(1) {
		goto L200
	} else {
		goto L205
	}
L203:
	;
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 20, 4)))
	if int32(0) <= v916 {
		goto L202
	} else {
		goto L204
	}
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 20, 4))) = int32(0)
	v979 = v903 & int32(1073741824)
	goto L199
L205:
	;
	v928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v928) {
		v1019 = int32(6)
		goto L197
	} else {
		goto L206
	}
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 20, 4))) = v928 + int32(1)
	v1025 = int32(0)
	goto L196
L207:
	;
	if v905 == int32(0) {
		goto L209
	} else {
		goto L210
	}
L208:
	;
	if v902&int32(128) != 0 {
		goto L214
	} else {
		goto L215
	}
L209:
	;
	if v903 == int32(0) {
		goto L208
	} else {
		goto L212
	}
L210:
	;
	goto L211
L211:
	;
	v1025 = int32(10)
	goto L196
L212:
	;
	if v902&int32(4) != 0 {
		goto L208
	} else {
		goto L213
	}
L213:
	;
	goto L211
L214:
	;
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 76, 4)))
	if v947 == int32(0) {
		goto L217
	} else {
		goto L218
	}
L215:
	;
	v960 = v910
	goto L216
L216:
	;
	v965 = base.AtomicRmwCmpxchg32(m, v884, int32(4), v903, v960|v903&int32(1073741824))
	if v903 != v965 {
		goto L223
	} else {
		goto L224
	}
L217:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 76, 4))) = int32(-12)
	goto L219
L218:
	;
	goto L219
L219:
	;
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 80, 4))) = l0 + int32(272)
	if v952 != 0 {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	v958 = v910 | int32(-2147483648)
	goto L222
L221:
	;
	v958 = v910
	goto L222
L222:
	;
	v960 = v958
	goto L216
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 80, 4))) = int32(0)
	v969 = int32(12)
	if v902&v969 == v969 {
		goto L226
	} else {
		goto L227
	}
L224:
	;
	goto L225
L225:
	;
	if v902&int32(8) == int32(0) {
		v992 = v903
		goto L198
	} else {
		goto L230
	}
L226:
	;
	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 8, 4)))
	if v973 != 0 {
		v1019 = v935
		goto L197
	} else {
		goto L229
	}
L227:
	;
	goto L228
L228:
	;
	v1025 = int32(10)
	goto L196
L229:
	;
	goto L228
L230:
	;
	v979 = v903
	goto L199
L231:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 80, 4))) = int32(0)
	if v902&int32(4) != 0 {
		goto L232
	} else {
		goto L233
	}
L232:
	;
	v991 = int32(56)
	goto L234
L233:
	;
	v991 = int32(10)
	goto L234
L234:
	;
	v1025 = v991
	goto L196
L235:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v995-int32(4))), 0, 4))) = v1001
	goto L237
L236:
	;
	goto L237
L237:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 72, 4))) = v1001
	v1007 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 80, 4))) = v1007
	if v992 == v1007 {
		v1019 = v1007
		goto L197
	} else {
		goto L238
	}
L238:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 20, 4))) = int32(0)
	v1019 = int32(62)
	goto L197
L239:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v884)
	mBase = m.M
	v1037 = m.ExcPending
	if v1037 != 0 {
		goto L5
	} else {
		goto L242
	}
L240:
	;
	goto L241
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	v1042 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	goto L243
L242:
	;
	goto L241
L243:
	;
	v1043 = F___pthread_mutex_unlock(m, v884)
	mBase = m.M
	goto L244
L244:
	;
	if v1042 != 0 {
		goto L2
	} else {
		goto L246
	}
L246:
	;
	goto L247
L247:
	;
	v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 0, 4)))
	goto L251
L248:
	;
	F__Z19dict_mem_table_freeP12dict_table_t(m, l0)
	mBase = m.M
	v1057 = m.ExcPending
	if v1057 != 0 {
		goto L5
	} else {
		goto L254
	}
L250:
	;
	goto L248
L251:
	;
	goto L253
L253:
	;
	goto L250
L254:
	;
	goto L4
L255:
	;
	return
L256:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
