package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___udivti3(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v28 int64
	_ = v28
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v39 int64
	_ = v39
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v46 int64
	_ = v46
	var v48 int64
	_ = v48
	var v52 int64
	_ = v52
	var v53 int64
	_ = v53
	var v70 int64
	_ = v70
	var v71 int64
	_ = v71
	var v75 int64
	_ = v75
	var v80 int64
	_ = v80
	var v81 int64
	_ = v81
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v105 int64
	_ = v105
	var v106 int64
	_ = v106
	var v110 int64
	_ = v110
	var v112 int64
	_ = v112
	var v115 int64
	_ = v115
	var v122 int64
	_ = v122
	var v123 int64
	_ = v123
	var v124 int64
	_ = v124
	var v125 int64
	_ = v125
	var v126 int64
	_ = v126
	var v129 int64
	_ = v129
	var v130 int64
	_ = v130
	var v133 int64
	_ = v133
	var v135 int64
	_ = v135
	var v139 int64
	_ = v139
	var v140 int64
	_ = v140
	var v157 int64
	_ = v157
	var v158 int64
	_ = v158
	var v162 int64
	_ = v162
	var v167 int64
	_ = v167
	var v168 int64
	_ = v168
	var v172 int64
	_ = v172
	var v174 int64
	_ = v174
	var v192 int64
	_ = v192
	var v193 int64
	_ = v193
	var v197 int64
	_ = v197
	var v201 int64
	_ = v201
	var v202 int64
	_ = v202
	var v207 int64
	_ = v207
	var v223 int64
	_ = v223
	var v227 int64
	_ = v227
	var v230 int32
	_ = v230
	var v233 int64
	_ = v233
	var v234 int64
	_ = v234
	v5 = int64(0)
	v14 = m.G0
	v15 = int32(16)
	v16 = v14 - v15
	m.G0 = v16
	v18 = m.G0
	v20 = v18 - v15
	m.G0 = v20
	if l2 == v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v26 = base.B2i32(base.Ui64(l3) <= base.Ui64(l1))
	goto L3
L2:
	;
	v26 = int32(1)
	goto L3
L3:
	;
	if v26 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	if base.Ui64(l2) < base.Ui64(l3) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v223 = v5
	v227 = v5
	goto L6
L6:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v227
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v223
	v230 = int32(16)
	m.G0 = v20 + v230
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8)))
	v234 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v234
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v233
	m.G0 = v16 + v230
	return
L7:
	;
	v223 = v207
	v227 = v201 + v202<<(uint(int64(32))%64)
	goto L6
L8:
	;
	v28 = base.I64_clz(l3)
	v35 = l2<<(uint(v28)%64) | int64(base.Ui64(int64(base.Ui64(l1)>>(uint(int64(1))%64)))>>(uint(v28^int64(-1))%64))
	v36 = l3 << (uint(v28) % 64)
	v37 = int64(32)
	v38 = int64(base.Ui64(v36) >> (uint(v37) % 64))
	v39 = base.I64_div_u_s(v35, v38)
	v42 = l1 << (uint(v28) % 64)
	v43 = int64(4294967295)
	v46 = int64(base.Ui64(v42) >> (uint(v37) % 64))
	v48 = v36 & v43
	v52 = v35 - v39*v38
	v53 = v39
	goto L11
L9:
	;
	goto L10
L10:
	;
	v112 = base.I64_div_u_s(l2, l3)
	v115 = base.I64_clz(l3)
	v122 = (l2-v112*l3)<<(uint(v115)%64) | int64(base.Ui64(int64(base.Ui64(l1)>>(uint(int64(1))%64)))>>(uint(v115^int64(-1))%64))
	v123 = l3 << (uint(v115) % 64)
	v124 = int64(32)
	v125 = int64(base.Ui64(v123) >> (uint(v124) % 64))
	v126 = base.I64_div_u_s(v122, v125)
	v129 = l1 << (uint(v115) % 64)
	v130 = int64(4294967295)
	v133 = int64(base.Ui64(v129) >> (uint(v124) % 64))
	v135 = v123 & v130
	v139 = v122 - v126*v125
	v140 = v126
	goto L27
L11:
	;
	if base.Ui64(v53) <= base.Ui64(int64(4294967295)) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v80 = v46 | v35<<(uint(int64(32))%64) - v75*v36
	v81 = base.I64_div_u_s(v80, v38)
	v85 = v80 - v81*v38
	v87 = v81
	goto L19
L13:
	;
	goto L12
L14:
	;
	if base.Ui64(v53*v48) <= base.Ui64(v52<<(uint(int64(32))%64)|v46) {
		v75 = v53
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v70 = v53 - int64(1)
	v71 = v38 + v52
	if base.Ui64(v71) < base.Ui64(int64(4294967296)) {
		v52 = v71
		v53 = v70
		goto L11
	} else {
		goto L18
	}
L17:
	;
	goto L16
L18:
	;
	v75 = v70
	goto L13
L19:
	;
	if base.Ui64(v87) <= base.Ui64(int64(4294967295)) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v201 = v110
	v202 = v75
	v207 = int64(0)
	goto L7
L21:
	;
	goto L20
L22:
	;
	if base.Ui64(v87*v48) <= base.Ui64(v85<<(uint(int64(32))%64)|v42&v43) {
		v110 = v87
		goto L21
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v105 = v87 - int64(1)
	v106 = v85 + v38
	if base.Ui64(v106) < base.Ui64(int64(4294967296)) {
		v85 = v106
		v87 = v105
		goto L19
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	v110 = v105
	goto L21
L27:
	;
	if base.Ui64(v140) <= base.Ui64(int64(4294967295)) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v167 = v122<<(uint(int64(32))%64) | v133 - v162*v123
	v168 = base.I64_div_u_s(v167, v125)
	v172 = v167 - v168*v125
	v174 = v168
	goto L35
L29:
	;
	goto L28
L30:
	;
	if base.Ui64(v140*v135) <= base.Ui64(v139<<(uint(int64(32))%64)|v133) {
		v162 = v140
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v157 = v140 - int64(1)
	v158 = v125 + v139
	if base.Ui64(v158) < base.Ui64(int64(4294967296)) {
		v139 = v158
		v140 = v157
		goto L27
	} else {
		goto L34
	}
L33:
	;
	goto L32
L34:
	;
	v162 = v157
	goto L29
L35:
	;
	if base.Ui64(v174) <= base.Ui64(int64(4294967295)) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	v201 = v197
	v202 = v162
	v207 = v112
	goto L7
L37:
	;
	goto L36
L38:
	;
	if base.Ui64(v174*v135) <= base.Ui64(v172<<(uint(int64(32))%64)|v129&v130) {
		v197 = v174
		goto L37
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v192 = v174 - int64(1)
	v193 = v172 + v125
	if base.Ui64(v193) < base.Ui64(int64(4294967296)) {
		v172 = v193
		v174 = v192
		goto L35
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	v197 = v192
	goto L37
}
func F___unordtf2(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var v8 int64
	_ = v8
	var v9 int64
	_ = v9
	var v13 int32
	_ = v13
	var v17 int64
	_ = v17
	var v18 int64
	_ = v18
	var v22 int32
	_ = v22
	v8 = l1 & int64(9223372036854775807)
	v9 = int64(9223090561878065152)
	if v8 == v9 {
		v13 = base.B2i32(l0 != int64(0))
	} else {
		v13 = base.B2i32(base.Ui64(v9) < base.Ui64(v8))
	}
	v17 = l3 & int64(9223372036854775807)
	v18 = int64(9223090561878065152)
	if v17 == v18 {
		v22 = base.B2i32(l2 != int64(0))
	} else {
		v22 = base.B2i32(base.Ui64(v18) < base.Ui64(v17))
	}
	return v13 | v22
}
func F___uselocale(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if l0 != 0 {
		if l0 == int32(-1) {
			v9 = int32(18772168)
		} else {
			v9 = l0
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v9
	} else {
	}
	v11 = int32(-1)
	if v4 != 0 {
		v13 = v4
	} else {
		v13 = v11
	}
	if v13 == int32(18772168) {
		v16 = v11
	} else {
		v16 = v13
	}
	return v16
}
func F_underflow_1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v161 int32
	_ = v161
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v204 int32
	_ = v204
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v223 int64
	_ = v223
	var v230 int64
	_ = v230
	var v238 int64
	_ = v238
	var v244 int64
	_ = v244
	var v252 int64
	_ = v252
	var v262 int64
	_ = v262
	var v273 int64
	_ = v273
	var v289 int32
	_ = v289
	var v295 int32
	_ = v295
	var v303 int64
	_ = v303
	var v307 int64
	_ = v307
	var v310 int64
	_ = v310
	var v314 int64
	_ = v314
	var v318 int64
	_ = v318
	var v322 int64
	_ = v322
	var v325 int64
	_ = v325
	var v329 int64
	_ = v329
	var v333 int64
	_ = v333
	var v336 int64
	_ = v336
	var v340 int64
	_ = v340
	var v343 int64
	_ = v343
	var v346 int64
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v413 int32
	_ = v413
	var v420 int32
	_ = v420
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432, v432__h uint64
	_, _ = v432, v432__h
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v482 int32
	_ = v482
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v500 int32
	_ = v500
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v519 int32
	_ = v519
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v570 int32
	_ = v570
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v638 int32
	_ = v638
	var v645 int32
	_ = v645
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v657, v657__h uint64
	_, _ = v657, v657__h
	var v660 int32
	_ = v660
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v672 int32
	_ = v672
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v702 int32
	_ = v702
	var v707 int32
	_ = v707
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v723 int32
	_ = v723
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v735 int32
	_ = v735
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v744 int32
	_ = v744
	var v754 int32
	_ = v754
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v769 int32
	_ = v769
	var v775 int32
	_ = v775
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v787 int32
	_ = v787
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v817 int32
	_ = v817
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v853 int64
	_ = v853
	var v860 int64
	_ = v860
	var v868 int64
	_ = v868
	var v874 int64
	_ = v874
	var v882 int64
	_ = v882
	var v892 int64
	_ = v892
	var v903 int64
	_ = v903
	var v919 int32
	_ = v919
	var v925 int32
	_ = v925
	var v933 int64
	_ = v933
	var v937 int64
	_ = v937
	var v940 int64
	_ = v940
	var v944 int64
	_ = v944
	var v948 int64
	_ = v948
	var v952 int64
	_ = v952
	var v955 int64
	_ = v955
	var v959 int64
	_ = v959
	var v963 int64
	_ = v963
	var v966 int64
	_ = v966
	var v970 int64
	_ = v970
	var v973 int64
	_ = v973
	var v976 int64
	_ = v976
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v983 int32
	_ = v983
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v986 int32
	_ = v986
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v996 int32
	_ = v996
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1009 int32
	_ = v1009
	var v1010 int32
	_ = v1010
	var v1014 int32
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1018 int32
	_ = v1018
	var v1022 int32
	_ = v1022
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1032 int32
	_ = v1032
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1043 int32
	_ = v1043
	var v1048 int32
	_ = v1048
	var v1050 int32
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1056 int32
	_ = v1056
	var v1059 int32
	_ = v1059
	var v1064 int32
	_ = v1064
	var v1065 int32
	_ = v1065
	var v1068 int32
	_ = v1068
	var v1072 int32
	_ = v1072
	var v1075 int32
	_ = v1075
	var v1077 int32
	_ = v1077
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1095 int32
	_ = v1095
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1106 int32
	_ = v1106
	var v1111 int32
	_ = v1111
	var v1113 int32
	_ = v1113
	var v1115 int32
	_ = v1115
	var v1120 int32
	_ = v1120
	var v1121 int32
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1139 int32
	_ = v1139
	var v1146 int32
	_ = v1146
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1158, v1158__h uint64
	_, _ = v1158, v1158__h
	var v1161 int32
	_ = v1161
	var v1166 int32
	_ = v1166
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1173 int32
	_ = v1173
	var v1179 int32
	_ = v1179
	var v1182 int32
	_ = v1182
	var v1183 int32
	_ = v1183
	var v1185 int32
	_ = v1185
	var v1190 int32
	_ = v1190
	var v1191 int32
	_ = v1191
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1203 int32
	_ = v1203
	var v1208 int32
	_ = v1208
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1220 int32
	_ = v1220
	var v1224 int32
	_ = v1224
	var v1226 int32
	_ = v1226
	var v1230 int32
	_ = v1230
	var v1232 int32
	_ = v1232
	var v1236 int32
	_ = v1236
	var v1238 int32
	_ = v1238
	var v1240 int32
	_ = v1240
	var v1245 int32
	_ = v1245
	var v1255 int32
	_ = v1255
	var v1263 int32
	_ = v1263
	var v1265 int32
	_ = v1265
	var v1266 int32
	_ = v1266
	var v1270 int32
	_ = v1270
	var v1276 int32
	_ = v1276
	var v1283 int32
	_ = v1283
	var v1284 int32
	_ = v1284
	var v1285 int32
	_ = v1285
	var v1289 int32
	_ = v1289
	var v1296 int32
	_ = v1296
	var v1297 int32
	_ = v1297
	var v1298 int32
	_ = v1298
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1307 int32
	_ = v1307
	var v1309 int32
	_ = v1309
	var v1310 int32
	_ = v1310
	var v1312 int32
	_ = v1312
	var v1316 int32
	_ = v1316
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1320 int32
	_ = v1320
	var v1324 int32
	_ = v1324
	var v1331 int32
	_ = v1331
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1335 int32
	_ = v1335
	var v1357 int32
	_ = v1357
	v7 = int32(0)
	v25 = m.G0
	v27 = v25 - int32(2496)
	m.G0 = v27
	v29 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 549, 1))) = uint8(v29)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 60, 4))) = l5
	v32 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))))
	v33 = int32(8)
	v35 = int32(32512)
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1, 1))))
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v44 = v38 | v39<<(uint(v33)%32)&v35
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 300, 4)))
	if v32 < v7 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v50 = v46
	goto L3
L2:
	;
	v50 = v7
	goto L3
L3:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 420, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4)))
	if l1 == v51+v52*int32(68) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v57 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 548, 1))) = uint8(v57)
	goto L6
L5:
	;
	goto L6
L6:
	;
	v59 = v37 | v32<<(uint(v33)%32)&v35
	v61 = v50 + int32(2)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	v63 = l2 + v44
	if base.Ui32(l5) < base.Ui32(v63) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	m.G0 = v27 + int32(2496)
	return v1357
L8:
	;
	v839 = int32(-1)
	v844 = F__mi_get_last_key(m, l0, l1, l2, v27+int32(1280), l5, v27+int32(2492))
	mBase = m.M
	v845 = m.ExcPending
	if v845 != 0 {
		goto L32
	} else {
		goto L174
	}
L9:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v74&int32(32) != 0 {
		goto L16
	} else {
		goto L17
	}
L10:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v66&int32(1) != 0 {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v71 = l2 + v46 + int32(2)
	if l5 != v71 {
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
	v217 = int32(-1)
	v219 = v204 - v46
	switch v46 - int32(1) {
	case 0:
		goto L44
	case 1:
		goto L45
	case 2:
		goto L46
	case 3:
		goto L47
	case 4:
		goto L48
	case 5:
		goto L49
	case 6:
		goto L50
	default:
		v343 = int64(-1)
		goto L43
	}
L16:
	;
	v79 = int32(0)
	v80 = m.G0
	v82 = v80 - int32(16)
	m.G0 = v82
	v84 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	if v84 < v79 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v182 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 2))) = uint16(v182)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v187 = m.T0[v186].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v46, v27+int32(60), v62)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L32
	} else {
		goto L38
	}
L19:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 300, 4)))
	v89 = v88
	goto L21
L20:
	;
	v89 = v79
	goto L21
L21:
	;
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
	if v90&int32(40) == int32(0) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	m.G0 = v82 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 60, 4))) = v161
	if v161 != 0 {
		v204 = v161
		goto L15
	} else {
		goto L37
	}
L23:
	;
	v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))))
	v96 = v89 + v95
	if v96 != 0 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	v101 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v101)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4))) = l2 + v89 + int32(2)
	goto L29
L26:
	;
	base.MemoryCopy(m, v62, l5, v96)
	goto L28
L27:
	;
	goto L28
L28:
	;
	v98 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))))
	v161 = l5 + v98 + v89
	goto L22
L29:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 12, 4)))
	if base.Ui32(l5) < base.Ui32(v131) {
		v161 = v131
		goto L22
	} else {
		goto L31
	}
L30:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 464, 4)))
	F_mi_report_error(m, int32(126), v143)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L32
	} else {
		goto L35
	}
L31:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v136 = m.T0[v135].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v89, v82+int32(12), v62)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	return int32(0)
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(2492))), 0, 4))) = v136
	if v136 != 0 {
		goto L29
	} else {
		goto L34
	}
L34:
	;
	goto L30
L35:
	;
	v146 = m.G1
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+int32(368))), 0, 4)))
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4))) = int32(126)
	v161 = int32(0)
	goto L22
L37:
	;
	v1357 = int32(-1)
	goto L7
L38:
	;
	if v187 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v1357 = int32(-1)
	goto L7
L40:
	;
	goto L41
L41:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 60, 4)))
	v204 = v192
	goto L15
L42:
	;
	v348 = F__mi_fetch_keypage(m, l0, l1, v346, v62, int32(0))
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L32
	} else {
		goto L51
	}
L43:
	;
	v346 = v343
	goto L42
L44:
	;
	v340 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v343 = v340 << (uint(int64(10)) % 64)
	goto L43
L45:
	;
	v333 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v336 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 1, 1))))
	v346 = v333<<(uint(int64(18))%64) | v336<<(uint(int64(10))%64)
	goto L42
L46:
	;
	v322 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 1, 1))))
	v325 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 2, 1))))
	v329 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v346 = v322<<(uint(int64(18))%64) | v325<<(uint(int64(10))%64) | v329<<(uint(int64(26))%64)
	goto L42
L47:
	;
	v307 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 2, 1))))
	v310 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 3, 1))))
	v314 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 1, 1))))
	v318 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v346 = v307<<(uint(int64(18))%64) | v310<<(uint(int64(10))%64) | v314<<(uint(int64(26))%64) | v318<<(uint(int64(34))%64)
	goto L42
L48:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+int32(1))), 0, 4)))
	v295 = int32(8)
	v303 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 1))))
	v346 = base.I64_extend_i32_u(int32(base.Ui32((v289^base.I32_rotr(v289, int32(16)))&int32(-16711936))>>(uint(v295)%32))^base.I32_rotr(v289, v295))<<(uint(int64(10))%64) | v303<<(uint(int64(42))%64)
	goto L42
L49:
	;
	v252 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))))
	v262 = int64(8)
	v273 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+int32(4))), 0, 2))))
	v346 = (v252<<(uint(int64(40))%64)&int64(280375465082880) | v252<<(uint(int64(24))%64)&int64(1095216660480) | (v252<<(uint(v262)%64)&int64(4278190080) | int64(base.Ui64(v252)>>(uint(v262)%64))&int64(16711680) | (v273<<(uint(v262)%64)&int64(65280) | int64(base.Ui64(v273<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	goto L42
L50:
	;
	v223 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))))
	v230 = int64(16)
	v238 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 4, 2))))
	v244 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 6, 1))))
	v346 = (v223<<(uint(int64(48))%64) | (v223<<(uint(int64(32))%64)&int64(280375465082880) | v223<<(uint(v230)%64)&int64(1095216660480)) | (v223&int64(4278190080) | v238<<(uint(v230)%64)&int64(16711680) | (v244 | v238&int64(65280)))) << (uint(int64(10)) % 64)
	goto L42
L51:
	;
	if v348 == int32(0) {
		v1357 = v217
		goto L7
	} else {
		goto L52
	}
L52:
	;
	v353 = v62 + int32(2)
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 1))))
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	if v46 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 60, 4)))
	base.MemoryCopy(m, v356-v46, v353, v46)
	goto L55
L54:
	;
	goto L55
L55:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 60, 4)))
	v364 = F__mi_get_last_key(m, l0, l1, l2, v27+int32(1280), v361, v27+int32(2492))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L32
	} else {
		goto L56
	}
L56:
	;
	if v364 == int32(0) {
		v1357 = v217
		goto L7
	} else {
		goto L57
	}
L57:
	;
	v373 = F__mi_get_last_key(m, l0, l1, l4, v27-int32(-64), l4+v59, v27+int32(2492))
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L32
	} else {
		goto L58
	}
L58:
	;
	if v373 == int32(0) {
		v1357 = v217
		goto L7
	} else {
		goto L59
	}
L59:
	;
	v377 = v62 + v61
	if v59 != v61 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v382 = v27 - int32(-64)
	goto L62
L61:
	;
	v382 = int32(0)
	goto L62
L62:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v388 = m.T0[v387].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, v50, v377, v382, v382, v27+int32(1280), v27+int32(4))
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L32
	} else {
		goto L63
	}
L63:
	;
	v394 = v355<<(uint(int32(8))%32)&int32(32512) | v354
	v395 = v394 - v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2492, 4))) = v395
	v397 = v62 + v59
	v399 = v388 + (v397 + v395)
	v400 = v62 + v394
	if v395 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	if v59 != 0 {
		goto L88
	} else {
		goto L89
	}
L65:
	;
	goto L64
L66:
	;
	if base.Ui32(v395) < base.Ui32(int32(16)) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v453 = v447 & int32(3)
	if v453 != 0 {
		goto L78
	} else {
		goto L79
	}
L68:
	;
	v442 = v399
	v443 = v400
	v447 = v395
	goto L67
L69:
	;
	goto L70
L70:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v399-v400) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v442 = v399
	v443 = v400
	v447 = v395
	goto L67
L72:
	;
	goto L73
L73:
	;
	v413 = int32(16)
	v420 = v395 & int32(-16)
	v426 = v400 - v413
	v427 = v399 - v413
	v430 = v420
	goto L74
L74:
	;
	v431 = int32(0)
	base.Simd_p_fx0(m, v426, v427)
	v435 = int32(16)
	v440 = v430 - v435
	if v440 != 0 {
		v426 = v426 - v435
		v427 = v427 - v435
		v430 = v440
		goto L74
	} else {
		goto L76
	}
L75:
	;
	if v395 == v420 {
		goto L65
	} else {
		goto L77
	}
L76:
	;
	goto L75
L77:
	;
	v442 = v399 - v420
	v443 = v400 - v420
	v447 = v395 & int32(15)
	goto L67
L78:
	;
	v456 = v442
	v457 = v443
	v459 = v453
	goto L81
L79:
	;
	v472 = v442
	v473 = v443
	v477 = v447
	goto L80
L80:
	;
	if base.Ui32(v447-int32(1)) < base.Ui32(int32(3)) {
		goto L65
	} else {
		goto L84
	}
L81:
	;
	v464 = int32(1)
	v465 = v456 - v464
	v467 = v457 - v464
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 1))) = uint8(v468)
	v471 = v459 - v464
	if v471 != 0 {
		v456 = v465
		v457 = v467
		v459 = v471
		goto L81
	} else {
		goto L83
	}
L82:
	;
	v472 = v465
	v473 = v467
	v477 = v447 & int32(-4)
	goto L80
L83:
	;
	goto L82
L84:
	;
	v482 = int32(4)
	v489 = v472 - v482
	v490 = v473 - v482
	v491 = v477
	goto L85
L85:
	;
	v494 = int32(3)
	v498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490+v494)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489+v494)), 0, 1))) = uint8(v498)
	v500 = int32(2)
	v504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490+v500)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489+v500)), 0, 1))) = uint8(v504)
	v506 = int32(1)
	v510 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490+v506)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489+v506)), 0, 1))) = uint8(v510)
	v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 0, 1))) = uint8(v512)
	v514 = int32(4)
	v519 = v491 - v514
	if v519 != 0 {
		v489 = v489 - v514
		v490 = v490 - v514
		v491 = v519
		goto L85
	} else {
		goto L87
	}
L86:
	;
	goto L65
L87:
	;
	goto L86
L88:
	;
	base.MemoryCopy(m, v62, l4, v59)
	goto L90
L89:
	;
	goto L90
L90:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	m.T0[v531].(func(*base.Module, int32, int32, int32))(m, l1, v397, v27+int32(4))
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L32
	} else {
		goto L91
	}
L91:
	;
	v535 = v59 + v395 + v388
	if v50 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v538 = int32(32768)
	goto L94
L93:
	;
	v538 = int32(0)
	goto L94
L94:
	;
	v541 = int32(base.Ui32(v535+v538) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v541)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 1))) = uint8(v535)
	v547 = F_remove_key_1(m, l1, v46, l5, v27+int32(1280), v63, int32(0))
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L32
	} else {
		goto L95
	}
L95:
	;
	if v547 == int32(0) {
		v1357 = v217
		goto L7
	} else {
		goto L96
	}
L96:
	;
	v551 = v44 - v547
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v551)
	if v46 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v555 = int32(32768)
	goto L99
L98:
	;
	v555 = int32(0)
	goto L99
L99:
	;
	v558 = int32(base.Ui32(v551+v555) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v558)
	v560 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
	if base.Ui32(v535) <= base.Ui32(v560) {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	v832 = F__mi_write_keypage(m, l0, l1, l3, l4)
	mBase = m.M
	v833 = m.ExcPending
	if v833 != 0 {
		goto L32
	} else {
		goto L169
	}
L101:
	;
	if v535 != 0 {
		goto L104
	} else {
		goto L105
	}
L102:
	;
	goto L103
L103:
	;
	v570 = base.B2i32(l5 == l2+v46+int32(2))
	if v570 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L104:
	;
	base.MemoryCopy(m, l4, v62, v535)
	goto L106
L105:
	;
	goto L106
L106:
	;
	v563 = F__mi_dispose(m, l0, l1, v346)
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L32
	} else {
		goto L107
	}
L107:
	;
	if v563 == int32(0) {
		v830 = v551
		goto L100
	} else {
		goto L108
	}
L108:
	;
	v1357 = v217
	goto L7
L109:
	;
	v577 = F__mi_get_last_key(m, l0, l1, l2, v27+int32(1280), l5, v27+int32(2492))
	mBase = m.M
	v578 = m.ExcPending
	if v578 != 0 {
		goto L32
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v587 = F__mi_find_half_pos(m, v50, l1, v62, v27-int32(-64), v27+int32(2488), v27+int32(52))
	mBase = m.M
	v588 = m.ExcPending
	if v588 != 0 {
		goto L32
	} else {
		goto L114
	}
L112:
	;
	if v577 == int32(0) {
		v1357 = v217
		goto L7
	} else {
		goto L113
	}
L113:
	;
	goto L111
L114:
	;
	if v587 == int32(0) {
		v1357 = v217
		goto L7
	} else {
		goto L115
	}
L115:
	;
	v591 = l2 + v551
	v592 = v587 - v62
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2492, 4))) = v592
	if v592 != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	base.MemoryCopy(m, l4, v62, v592)
	goto L118
L117:
	;
	goto L118
L118:
	;
	v597 = int32(base.Ui32(v592+v538) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v597)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1, 1))) = uint8(v592)
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 4))) = v600
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2488, 4)))
	F__mi_kpointer(m, l0, v602+(v27-int32(-64)), v346)
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		goto L32
	} else {
		goto L119
	}
L119:
	;
	if l5 != v591 {
		goto L121
	} else {
		goto L122
	}
L120:
	;
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	m.T0[v762].(func(*base.Module, int32, int32, int32))(m, l1, l5, v27+int32(4))
	mBase = m.M
	v764 = m.ExcPending
	if v764 != 0 {
		goto L32
	} else {
		goto L156
	}
L121:
	;
	v610 = l5
	goto L123
L122:
	;
	v610 = int32(0)
	goto L123
L123:
	;
	if l5 == l2+v46+int32(2) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v614 = int32(0)
	goto L126
L125:
	;
	v614 = v27 + int32(1280)
	goto L126
L126:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v620 = m.T0[v619].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, v46, v610, v614, v614, v27-int32(-64), v27+int32(4))
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L32
	} else {
		goto L127
	}
L127:
	;
	if int32(0) <= v620 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v624 = v591 + v620
	v625 = v591 - l5
	if v625 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L129:
	;
	goto L130
L130:
	;
	v754 = v591 - l5 + v620
	if v754 == int32(0) {
		goto L120
	} else {
		goto L155
	}
L131:
	;
	goto L120
L132:
	;
	goto L131
L133:
	;
	if base.Ui32(v625) < base.Ui32(int32(16)) {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	v678 = v672 & int32(3)
	if v678 != 0 {
		goto L145
	} else {
		goto L146
	}
L135:
	;
	v667 = v624
	v668 = v591
	v672 = v625
	goto L134
L136:
	;
	goto L137
L137:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v624-v591) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v667 = v624
	v668 = v591
	v672 = v625
	goto L134
L139:
	;
	goto L140
L140:
	;
	v638 = int32(16)
	v645 = v625 & int32(-16)
	v651 = v591 - v638
	v652 = v624 - v638
	v655 = v645
	goto L141
L141:
	;
	v656 = int32(0)
	base.Simd_p_fx0(m, v651, v652)
	v660 = int32(16)
	v665 = v655 - v660
	if v665 != 0 {
		v651 = v651 - v660
		v652 = v652 - v660
		v655 = v665
		goto L141
	} else {
		goto L143
	}
L142:
	;
	if v625 == v645 {
		goto L132
	} else {
		goto L144
	}
L143:
	;
	goto L142
L144:
	;
	v667 = v624 - v645
	v668 = v591 - v645
	v672 = v625 & int32(15)
	goto L134
L145:
	;
	v681 = v667
	v682 = v668
	v684 = v678
	goto L148
L146:
	;
	v697 = v667
	v698 = v668
	v702 = v672
	goto L147
L147:
	;
	if base.Ui32(v672-int32(1)) < base.Ui32(int32(3)) {
		goto L132
	} else {
		goto L151
	}
L148:
	;
	v689 = int32(1)
	v690 = v681 - v689
	v692 = v682 - v689
	v693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 1))) = uint8(v693)
	v696 = v684 - v689
	if v696 != 0 {
		v681 = v690
		v682 = v692
		v684 = v696
		goto L148
	} else {
		goto L150
	}
L149:
	;
	v697 = v690
	v698 = v692
	v702 = v672 & int32(-4)
	goto L147
L150:
	;
	goto L149
L151:
	;
	v707 = int32(4)
	v714 = v697 - v707
	v715 = v698 - v707
	v716 = v702
	goto L152
L152:
	;
	v719 = int32(3)
	v723 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v719)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714+v719)), 0, 1))) = uint8(v723)
	v725 = int32(2)
	v729 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v725)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714+v725)), 0, 1))) = uint8(v729)
	v731 = int32(1)
	v735 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v731)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714+v731)), 0, 1))) = uint8(v735)
	v737 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 0, 1))) = uint8(v737)
	v739 = int32(4)
	v744 = v716 - v739
	if v744 != 0 {
		v714 = v714 - v739
		v715 = v715 - v739
		v716 = v744
		goto L152
	} else {
		goto L154
	}
L153:
	;
	goto L132
L154:
	;
	goto L153
L155:
	;
	base.MemoryCopy(m, l5, l5-v620, v754)
	goto L120
L156:
	;
	v765 = v620 + v551
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v765)
	v769 = int32(base.Ui32(v765+v555) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v769)
	if v50 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v783 = m.T0[v782].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v50, v27+int32(56), v27-int32(-64))
	mBase = m.M
	v784 = m.ExcPending
	if v784 != 0 {
		goto L32
	} else {
		goto L160
	}
L158:
	;
	if v50 == int32(0) {
		goto L157
	} else {
		goto L159
	}
L159:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 4)))
	base.MemoryCopy(m, v353, v775-v50, v50)
	goto L157
L160:
	;
	if v783 == int32(0) {
		v1357 = v217
		goto L7
	} else {
		goto L161
	}
L161:
	;
	v787 = int32(0)
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v795 = m.T0[v794].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, v50, v787, v787, v787, v27-int32(-64), v27+int32(4))
	mBase = m.M
	v796 = m.ExcPending
	if v796 != 0 {
		goto L32
	} else {
		goto L162
	}
L162:
	;
	v797 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 1))))
	v798 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 4)))
	v806 = v797 + (v62 + v798<<(uint(int32(8))%32)&int32(32512)) - v805
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2492, 4))) = v806
	if v806 != 0 {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	base.MemoryCopy(m, v795+v377, v805, v806)
	goto L165
L164:
	;
	goto L165
L165:
	;
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	m.T0[v812].(func(*base.Module, int32, int32, int32))(m, l1, v377, v27+int32(4))
	mBase = m.M
	v814 = m.ExcPending
	if v814 != 0 {
		goto L32
	} else {
		goto L166
	}
L166:
	;
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2492, 4)))
	v817 = v815 + (v795 + v61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 1))) = uint8(v817)
	v821 = int32(base.Ui32(v817+v538) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v821)
	v823 = F__mi_write_keypage(m, l0, l1, v346, v62)
	mBase = m.M
	v824 = m.ExcPending
	if v824 != 0 {
		goto L32
	} else {
		goto L167
	}
L167:
	;
	if v823 != 0 {
		v1357 = v217
		goto L7
	} else {
		goto L168
	}
L168:
	;
	v830 = v765
	goto L100
L169:
	;
	if v832 != 0 {
		v1357 = v217
		goto L7
	} else {
		goto L170
	}
L170:
	;
	v834 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 547, 1))))
	if v834 != 0 {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v837 = int32(20)
	goto L173
L172:
	;
	v836 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 2))))
	v837 = v836
	goto L173
L173:
	;
	v1357 = base.B2i32(base.Ui32(v830) <= base.Ui32(v837))
	goto L7
L174:
	;
	if v844 == int32(0) {
		v1357 = v839
		goto L7
	} else {
		goto L175
	}
L175:
	;
	v849 = v844 - v46
	switch v46 - int32(1) {
	case 0:
		goto L178
	case 1:
		goto L179
	case 2:
		goto L180
	case 3:
		goto L181
	case 4:
		goto L182
	case 5:
		goto L183
	case 6:
		goto L184
	default:
		v973 = int64(-1)
		goto L177
	}
L176:
	;
	v978 = F__mi_fetch_keypage(m, l0, l1, v976, v62, int32(0))
	mBase = m.M
	v979 = m.ExcPending
	if v979 != 0 {
		goto L32
	} else {
		goto L185
	}
L177:
	;
	v976 = v973
	goto L176
L178:
	;
	v970 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 0, 1))))
	v973 = v970 << (uint(int64(10)) % 64)
	goto L177
L179:
	;
	v963 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 0, 1))))
	v966 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 1, 1))))
	v976 = v963<<(uint(int64(18))%64) | v966<<(uint(int64(10))%64)
	goto L176
L180:
	;
	v952 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 1, 1))))
	v955 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 2, 1))))
	v959 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 0, 1))))
	v976 = v952<<(uint(int64(18))%64) | v955<<(uint(int64(10))%64) | v959<<(uint(int64(26))%64)
	goto L176
L181:
	;
	v937 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 2, 1))))
	v940 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 3, 1))))
	v944 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 1, 1))))
	v948 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 0, 1))))
	v976 = v937<<(uint(int64(18))%64) | v940<<(uint(int64(10))%64) | v944<<(uint(int64(26))%64) | v948<<(uint(int64(34))%64)
	goto L176
L182:
	;
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849+int32(1))), 0, 4)))
	v925 = int32(8)
	v933 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 0, 1))))
	v976 = base.I64_extend_i32_u(int32(base.Ui32((v919^base.I32_rotr(v919, int32(16)))&int32(-16711936))>>(uint(v925)%32))^base.I32_rotr(v919, v925))<<(uint(int64(10))%64) | v933<<(uint(int64(42))%64)
	goto L176
L183:
	;
	v882 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 0, 4))))
	v892 = int64(8)
	v903 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849+int32(4))), 0, 2))))
	v976 = (v882<<(uint(int64(40))%64)&int64(280375465082880) | v882<<(uint(int64(24))%64)&int64(1095216660480) | (v882<<(uint(v892)%64)&int64(4278190080) | int64(base.Ui64(v882)>>(uint(v892)%64))&int64(16711680) | (v903<<(uint(v892)%64)&int64(65280) | int64(base.Ui64(v903<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
	goto L176
L184:
	;
	v853 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 0, 4))))
	v860 = int64(16)
	v868 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 4, 2))))
	v874 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 6, 1))))
	v976 = (v853<<(uint(int64(48))%64) | (v853<<(uint(int64(32))%64)&int64(280375465082880) | v853<<(uint(v860)%64)&int64(1095216660480)) | (v853&int64(4278190080) | v868<<(uint(v860)%64)&int64(16711680) | (v874 | v868&int64(65280)))) << (uint(int64(10)) % 64)
	goto L176
L185:
	;
	if v978 == int32(0) {
		v1357 = v839
		goto L7
	} else {
		goto L186
	}
L186:
	;
	v983 = l4 + int32(2)
	v984 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 1))))
	v985 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	if v46 != 0 {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v986 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 60, 4)))
	base.MemoryCopy(m, v986-v46, v983, v46)
	goto L189
L188:
	;
	goto L189
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 60, 4))) = v844
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v995 = m.T0[v994].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v46, v27+int32(60), v27+int32(1280))
	mBase = m.M
	v996 = m.ExcPending
	if v996 != 0 {
		goto L32
	} else {
		goto L190
	}
L190:
	;
	if v995 == int32(0) {
		v1357 = v839
		goto L7
	} else {
		goto L191
	}
L191:
	;
	v1005 = v985<<(uint(int32(8))%32)&int32(32512) | v984
	v1006 = v62 + v1005
	v1009 = F__mi_get_last_key(m, l0, l1, v62, v27-int32(-64), v1006, v27+int32(2492))
	mBase = m.M
	v1010 = m.ExcPending
	if v1010 != 0 {
		goto L32
	} else {
		goto L192
	}
L192:
	;
	if v1009 == int32(0) {
		v1357 = v839
		goto L7
	} else {
		goto L193
	}
L193:
	;
	v1014 = int32(-2) - v50
	v1016 = l4 + v61
	v1017 = base.B2i32(v59 == v61)
	if v59 == v61 {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	m.T0[v1048].(func(*base.Module, int32, int32, int32))(m, l1, v1006, v27+int32(4))
	mBase = m.M
	v1050 = m.ExcPending
	if v1050 != 0 {
		goto L32
	} else {
		goto L209
	}
L195:
	;
	v1018 = int32(0)
	goto L197
L196:
	;
	v1018 = v1016
	goto L197
L197:
	;
	if v59 == v61 {
		goto L198
	} else {
		goto L199
	}
L198:
	;
	v1022 = int32(0)
	goto L200
L199:
	;
	v1022 = v27 - int32(-64)
	goto L200
L200:
	;
	v1027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v1028 = m.T0[v1027].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, v50, v1018, v1022, v1022, v27+int32(1280), v27+int32(4))
	mBase = m.M
	v1029 = m.ExcPending
	if v1029 != 0 {
		goto L32
	} else {
		goto L201
	}
L201:
	;
	if int32(0) <= v1028 {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v1032 = v59 - v61
	if v1032 != 0 {
		goto L205
	} else {
		goto L206
	}
L203:
	;
	goto L204
L204:
	;
	v1036 = v59 + v1014
	v1037 = v1036 + v1028
	if v1037 == int32(0) {
		v1043 = v1036
		goto L194
	} else {
		goto L208
	}
L205:
	;
	base.MemoryCopy(m, v1028+v1006, v1016, v1032)
	goto L207
L206:
	;
	goto L207
L207:
	;
	v1043 = v59 + v1014
	goto L194
L208:
	;
	base.MemoryCopy(m, v1006, l4+(v61-v1028), v1037)
	v1043 = v1036
	goto L194
L209:
	;
	v1052 = v1043 + v1005 + v1028
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 1))) = uint8(v1052)
	if v50 != 0 {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v1056 = int32(32768)
	goto L212
L211:
	;
	v1056 = int32(0)
	goto L212
L212:
	;
	v1059 = int32(base.Ui32(v1052+v1056) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v1059)
	v1064 = F_remove_key_1(m, l1, v46, v844, v27+int32(1280), v63, int32(0))
	mBase = m.M
	v1065 = m.ExcPending
	if v1065 != 0 {
		goto L32
	} else {
		goto L213
	}
L213:
	;
	if v1064 == int32(0) {
		v1357 = v839
		goto L7
	} else {
		goto L214
	}
L214:
	;
	v1068 = v44 - v1064
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v1068)
	if v46 != 0 {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	v1072 = int32(32768)
	goto L217
L216:
	;
	v1072 = int32(0)
	goto L217
L217:
	;
	v1075 = int32(base.Ui32(v1068+v1072) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v1075)
	v1077 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
	if base.Ui32(v1052) <= base.Ui32(v1077) {
		goto L219
	} else {
		goto L220
	}
L218:
	;
	v1333 = F__mi_write_keypage(m, l0, l1, v976, v62)
	mBase = m.M
	v1334 = m.ExcPending
	if v1334 != 0 {
		goto L32
	} else {
		goto L278
	}
L219:
	;
	v1079 = F__mi_dispose(m, l0, l1, l3)
	mBase = m.M
	v1080 = m.ExcPending
	if v1080 != 0 {
		goto L32
	} else {
		goto L222
	}
L220:
	;
	goto L221
L221:
	;
	if v844 == v71 {
		goto L224
	} else {
		goto L225
	}
L222:
	;
	if v1079 == int32(0) {
		v1331 = v1068
		goto L218
	} else {
		goto L223
	}
L223:
	;
	v1357 = v839
	goto L7
L224:
	;
	v1095 = int32(0)
	goto L226
L225:
	;
	v1089 = F__mi_get_last_key(m, l0, l1, l2, v27+int32(1280), v844, v27+int32(2492))
	mBase = m.M
	v1090 = m.ExcPending
	if v1090 != 0 {
		goto L32
	} else {
		goto L227
	}
L226:
	;
	v1102 = F__mi_find_half_pos(m, v50, l1, v62, v27-int32(-64), v27+int32(2488), v27+int32(56))
	mBase = m.M
	v1103 = m.ExcPending
	if v1103 != 0 {
		goto L32
	} else {
		goto L229
	}
L227:
	;
	if v1089 == int32(0) {
		v1357 = v839
		goto L7
	} else {
		goto L228
	}
L228:
	;
	v1095 = v27 + int32(1280)
	goto L226
L229:
	;
	if v1102 == int32(0) {
		v1357 = v839
		goto L7
	} else {
		goto L230
	}
L230:
	;
	v1106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2488, 4)))
	F__mi_kpointer(m, l0, v1106+(v27-int32(-64)), l3)
	mBase = m.M
	v1111 = m.ExcPending
	if v1111 != 0 {
		goto L32
	} else {
		goto L231
	}
L231:
	;
	v1113 = l2 + v1068
	if v844 != v1113 {
		goto L233
	} else {
		goto L234
	}
L232:
	;
	v1263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	m.T0[v1263].(func(*base.Module, int32, int32, int32))(m, l1, v844, v27+int32(4))
	mBase = m.M
	v1265 = m.ExcPending
	if v1265 != 0 {
		goto L32
	} else {
		goto L265
	}
L233:
	;
	v1115 = v844
	goto L235
L234:
	;
	v1115 = int32(0)
	goto L235
L235:
	;
	v1120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v1121 = m.T0[v1120].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, v46, v1115, v1095, v1095, v27-int32(-64), v27+int32(4))
	mBase = m.M
	v1122 = m.ExcPending
	if v1122 != 0 {
		goto L32
	} else {
		goto L236
	}
L236:
	;
	if int32(0) < v1121 {
		goto L237
	} else {
		goto L238
	}
L237:
	;
	v1125 = v1113 + v1121
	v1126 = v1113 - v844
	if v1126 == int32(0) {
		goto L241
	} else {
		goto L242
	}
L238:
	;
	goto L239
L239:
	;
	v1255 = v1113 - v844 + v1121
	if v1255 == int32(0) {
		goto L232
	} else {
		goto L264
	}
L240:
	;
	goto L232
L241:
	;
	goto L240
L242:
	;
	if base.Ui32(v1126) < base.Ui32(int32(16)) {
		goto L244
	} else {
		goto L245
	}
L243:
	;
	v1179 = v1173 & int32(3)
	if v1179 != 0 {
		goto L254
	} else {
		goto L255
	}
L244:
	;
	v1168 = v1125
	v1169 = v1113
	v1173 = v1126
	goto L243
L245:
	;
	goto L246
L246:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v1125-v1113) {
		goto L247
	} else {
		goto L248
	}
L247:
	;
	v1168 = v1125
	v1169 = v1113
	v1173 = v1126
	goto L243
L248:
	;
	goto L249
L249:
	;
	v1139 = int32(16)
	v1146 = v1126 & int32(-16)
	v1152 = v1113 - v1139
	v1153 = v1125 - v1139
	v1156 = v1146
	goto L250
L250:
	;
	v1157 = int32(0)
	base.Simd_p_fx0(m, v1152, v1153)
	v1161 = int32(16)
	v1166 = v1156 - v1161
	if v1166 != 0 {
		v1152 = v1152 - v1161
		v1153 = v1153 - v1161
		v1156 = v1166
		goto L250
	} else {
		goto L252
	}
L251:
	;
	if v1126 == v1146 {
		goto L241
	} else {
		goto L253
	}
L252:
	;
	goto L251
L253:
	;
	v1168 = v1125 - v1146
	v1169 = v1113 - v1146
	v1173 = v1126 & int32(15)
	goto L243
L254:
	;
	v1182 = v1168
	v1183 = v1169
	v1185 = v1179
	goto L257
L255:
	;
	v1198 = v1168
	v1199 = v1169
	v1203 = v1173
	goto L256
L256:
	;
	if base.Ui32(v1173-int32(1)) < base.Ui32(int32(3)) {
		goto L241
	} else {
		goto L260
	}
L257:
	;
	v1190 = int32(1)
	v1191 = v1182 - v1190
	v1193 = v1183 - v1190
	v1194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1193)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1191)), 0, 1))) = uint8(v1194)
	v1197 = v1185 - v1190
	if v1197 != 0 {
		v1182 = v1191
		v1183 = v1193
		v1185 = v1197
		goto L257
	} else {
		goto L259
	}
L258:
	;
	v1198 = v1191
	v1199 = v1193
	v1203 = v1173 & int32(-4)
	goto L256
L259:
	;
	goto L258
L260:
	;
	v1208 = int32(4)
	v1215 = v1198 - v1208
	v1216 = v1199 - v1208
	v1217 = v1203
	goto L261
L261:
	;
	v1220 = int32(3)
	v1224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216+v1220)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1215+v1220)), 0, 1))) = uint8(v1224)
	v1226 = int32(2)
	v1230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216+v1226)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1215+v1226)), 0, 1))) = uint8(v1230)
	v1232 = int32(1)
	v1236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216+v1232)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1215+v1232)), 0, 1))) = uint8(v1236)
	v1238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1216)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1215)), 0, 1))) = uint8(v1238)
	v1240 = int32(4)
	v1245 = v1217 - v1240
	if v1245 != 0 {
		v1215 = v1215 - v1240
		v1216 = v1216 - v1240
		v1217 = v1245
		goto L261
	} else {
		goto L263
	}
L262:
	;
	goto L241
L263:
	;
	goto L262
L264:
	;
	base.MemoryCopy(m, v844, v844-v1121, v1255)
	goto L232
L265:
	;
	v1266 = v1121 + v1068
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v1266)
	v1270 = int32(base.Ui32(v1266+v1072) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v1270)
	if v50 == int32(0) {
		goto L266
	} else {
		goto L267
	}
L266:
	;
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v1284 = m.T0[v1283].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, v50, v27+int32(56), v27-int32(-64))
	mBase = m.M
	v1285 = m.ExcPending
	if v1285 != 0 {
		goto L32
	} else {
		goto L269
	}
L267:
	;
	if v50 == int32(0) {
		goto L266
	} else {
		goto L268
	}
L268:
	;
	v1276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 4)))
	base.MemoryCopy(m, v983, v1276-v50, v50)
	goto L266
L269:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2492, 4))) = v1284
	if v1284 == int32(0) {
		v1357 = v839
		goto L7
	} else {
		goto L270
	}
L270:
	;
	v1289 = int32(0)
	v1296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4)))
	v1297 = m.T0[v1296].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, v50, v1289, v1289, v1289, v27-int32(-64), v27+int32(4))
	mBase = m.M
	v1298 = m.ExcPending
	if v1298 != 0 {
		goto L32
	} else {
		goto L271
	}
L271:
	;
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 4)))
	v1301 = v62 + v1052 - v1300
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2492, 4))) = v1301
	if v1301 != 0 {
		goto L272
	} else {
		goto L273
	}
L272:
	;
	base.MemoryCopy(m, v1297+v1016, v1300, v1301)
	goto L274
L273:
	;
	goto L274
L274:
	;
	v1307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	m.T0[v1307].(func(*base.Module, int32, int32, int32))(m, l1, v1016, v27+int32(4))
	mBase = m.M
	v1309 = m.ExcPending
	if v1309 != 0 {
		goto L32
	} else {
		goto L275
	}
L275:
	;
	v1310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 2492, 4)))
	v1312 = v1310 + (v1297 + v61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 1, 1))) = uint8(v1312)
	v1316 = int32(base.Ui32(v1312+v1056) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 1))) = uint8(v1316)
	v1318 = F__mi_write_keypage(m, l0, l1, l3, l4)
	mBase = m.M
	v1319 = m.ExcPending
	if v1319 != 0 {
		goto L32
	} else {
		goto L276
	}
L276:
	;
	if v1318 != 0 {
		v1357 = v839
		goto L7
	} else {
		goto L277
	}
L277:
	;
	v1320 = v1102 - v62
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 1))) = uint8(v1320)
	v1324 = int32(base.Ui32(v1320+v1056) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))) = uint8(v1324)
	v1331 = v1266
	goto L218
L278:
	;
	if v1333 != 0 {
		v1357 = v839
		goto L7
	} else {
		goto L279
	}
L279:
	;
	v1335 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
	v1357 = base.B2i32(base.Ui32(v1331) <= base.Ui32(int32(base.Ui32(v1335)>>(uint(int32(1))%32))))
	goto L7
}
func F_unlink_hash_2(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v30 int64
	_ = v30
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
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
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v9
	if v9 != 0 {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v11
	} else {
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v15 != 0 {
		v17 = l0 + int32(140)
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 84, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 100, 4)))
		v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 8))) = v20
		base.Simd_p_fx93(m, v19, l1)
		v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v30
		v35 = v18
		for {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 84, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 100, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			if v41 != v42 {
			} else {
				v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 40, 8)))
				v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
				if v44 != v45 {
				} else {
					v48 = v35 + int32(4)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
					if v50 == int32(0) {
						v54 = F___private_cond_signal(m, v48, int32(1))
						mBase = m.M
					} else {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
						if v55 != 0 {
							v57 = v35 + int32(12)
							for {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
								v64 = base.AtomicRmwCmpxchg32(m, v57, int32(0), v60, v60+int32(1))
								if v60 != v64 {
									continue
								} else {
									break
								}
								break
							}
							F___wasilibc_futex_wake_wasix(m, v57, int32(1))
							mBase = m.M
						} else {
						}
					}
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 84, 4)))
					if v35 == v75 {
						v88 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v88
					} else {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 88, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 88, 4))) = v78
						v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 84, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = v80
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
						if v82 != v35 {
						} else {
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 88, 4)))
							v88 = v84 - int32(84)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v88
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 84, 4))) = int32(0)
				}
			}
			if v35 != v15 {
				v35 = v39
				continue
			} else {
				break
			}
			break
		}
		v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
		v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
		v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
		v104 = v94 + (v95-int32(1))&(v98+v99)<<(uint(int32(2))%32)
		v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
		if v105 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4))) = l1
			v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
			v109 = v107
		} else {
			v109 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v104
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v109
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4))) = l1
		return
	} else {
		v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v113
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = l1
		return
	}
}
