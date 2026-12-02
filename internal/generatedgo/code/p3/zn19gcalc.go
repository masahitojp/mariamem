package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN19Gcalc_scan_iterator17intersection_info9do_calc_xEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int64
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v39 int64
	_ = v39
	var v41 int64
	_ = v41
	var v44 int64
	_ = v44
	var v46 int32
	_ = v46
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v93 int32
	_ = v93
	var v94 int64
	_ = v94
	var v95 int64
	_ = v95
	var v96 int64
	_ = v96
	var v98 int64
	_ = v98
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v103 int64
	_ = v103
	var v105 int64
	_ = v105
	var v110 int64
	_ = v110
	var v112 int64
	_ = v112
	var v115 int64
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v166 int32
	_ = v166
	var v168 int64
	_ = v168
	var v169 int64
	_ = v169
	var v170 int64
	_ = v170
	var v172 int64
	_ = v172
	var v173 int64
	_ = v173
	var v174 int64
	_ = v174
	var v177 int64
	_ = v177
	var v179 int64
	_ = v179
	var v182 int64
	_ = v182
	var v187 int64
	_ = v187
	var v189 int64
	_ = v189
	var v192 int64
	_ = v192
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v243 int64
	_ = v243
	var v244 int64
	_ = v244
	var v245 int64
	_ = v245
	var v247 int64
	_ = v247
	var v248 int64
	_ = v248
	var v249 int64
	_ = v249
	var v252 int64
	_ = v252
	var v254 int64
	_ = v254
	var v259 int64
	_ = v259
	var v261 int64
	_ = v261
	var v264 int64
	_ = v264
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v316, v316__h uint64
	_, _ = v316, v316__h
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v330 int64
	_ = v330
	var v332 int32
	_ = v332
	var v333 int64
	_ = v333
	var v334 int64
	_ = v334
	var v335 int64
	_ = v335
	var v336 int64
	_ = v336
	var v339 int64
	_ = v339
	var v341 int32
	_ = v341
	var v344 int64
	_ = v344
	var v348 int64
	_ = v348
	var v350 int64
	_ = v350
	var v353 int64
	_ = v353
	var v355 int32
	_ = v355
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v400 int64
	_ = v400
	var v401 int64
	_ = v401
	var v402 int64
	_ = v402
	var v404 int64
	_ = v404
	var v405 int64
	_ = v405
	var v406 int64
	_ = v406
	var v409 int64
	_ = v409
	var v411 int64
	_ = v411
	var v416 int64
	_ = v416
	var v418 int64
	_ = v418
	var v421 int64
	_ = v421
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v470 int64
	_ = v470
	var v471 int64
	_ = v471
	var v473 int32
	_ = v473
	var v474 int64
	_ = v474
	var v476 int64
	_ = v476
	var v477 int64
	_ = v477
	var v478 int64
	_ = v478
	var v481 int64
	_ = v481
	var v483 int64
	_ = v483
	var v486 int64
	_ = v486
	var v491 int64
	_ = v491
	var v493 int64
	_ = v493
	var v496 int64
	_ = v496
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v519 int32
	_ = v519
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v545 int64
	_ = v545
	var v546 int64
	_ = v546
	var v547 int32
	_ = v547
	var v550 int64
	_ = v550
	var v552 int64
	_ = v552
	var v553 int64
	_ = v553
	var v554 int64
	_ = v554
	var v557 int64
	_ = v557
	var v559 int64
	_ = v559
	var v564 int64
	_ = v564
	var v566 int64
	_ = v566
	var v569 int64
	_ = v569
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v594 int32
	_ = v594
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v621, v621__h uint64
	_, _ = v621, v621__h
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v669 int32
	_ = v669
	var v673 int32
	_ = v673
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v730 int32
	_ = v730
	var v740 int32
	_ = v740
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v757 int32
	_ = v757
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v793 int32
	_ = v793
	var v797 int32
	_ = v797
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v817 int32
	_ = v817
	var v823 int32
	_ = v823
	var v824 int32
	_ = v824
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v838 int32
	_ = v838
	var v839 int32
	_ = v839
	var v841 int32
	_ = v841
	var v843 int32
	_ = v843
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v883 int32
	_ = v883
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v912 int32
	_ = v912
	var v914 int32
	_ = v914
	var v917 int32
	_ = v917
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v927 int32
	_ = v927
	var v929 int32
	_ = v929
	v12, v12__h = 0x0, 0x0
	v14 = m.G0
	v16 = v14 + int32(-64)
	m.G0 = v16
	base.Simd_p_v128_store(m, v16, int32(32), v12, v12__h)
	v21 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	v24 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 4))))
	v25 = v21 * v24
	v26 = int64(1000000000)
	v27 = base.I64_div_u_s(v25, v26)
	v30 = v25 - v27*v26
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))) = uint32(v30)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 4)))
	v35 = base.I64_extend_i32_u(v32 & int32(2147483647))
	v39 = v21*v35 + v27&int64(4294967295)
	v41 = base.I64_div_u_s(v39, v26)
	v44 = v39 - v41*v26
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = uint32(v44)
	v46 = base.I32_wrap_i64(v41)
	if v46 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v94 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))))
	v95 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))))
	v96 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 4))))
	v98 = v94 + v95*v96
	v99 = int64(1000000000)
	v100 = base.I64_div_u_s(v98, v99)
	v103 = v98 - v100*v99
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = uint32(v103)
	v105 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))))
	v110 = v105 + (v95*v35 + v100&int64(4294967295))
	v112 = base.I64_div_u_s(v110, v99)
	v115 = v110 - v112*v99
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = uint32(v115)
	v117 = base.I32_wrap_i64(v112)
	if v117 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = v46
	if base.Ui32(v46) < base.Ui32(int32(1000000000)) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v58 = v14 + int32(-32) | int32(12)
	v60 = v46
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v60 - int32(1000000000)
	v73 = v58 - int32(4)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v76 = v74 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = v76
	if base.Ui32(int32(999999999)) < base.Ui32(v76) {
		v58 = v73
		v60 = v76
		goto L4
	} else {
		goto L6
	}
L5:
	;
	goto L1
L6:
	;
	goto L5
L7:
	;
	v166 = int32(2147483647)
	v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))))
	v169 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
	v170 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 4))))
	v172 = v168 + v169*v170
	v173 = int64(1000000000)
	v174 = base.I64_div_u_s(v172, v173)
	v177 = v172 - v174*v173
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = uint32(v177)
	v179 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))))
	v182 = base.I64_extend_i32_u(v32 & v166)
	v187 = v179 + (v169*v182 + v174&int64(4294967295))
	v189 = base.I64_div_u_s(v187, v173)
	v192 = v187 - v189*v173
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = uint32(v192)
	v194 = base.I32_wrap_i64(v189)
	if v194 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	v121 = v120 + v117
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v121
	if base.Ui32(v121) < base.Ui32(int32(1000000000)) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v131 = v14 + int32(-32) | int32(8)
	v133 = v121
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v133 - int32(1000000000)
	v146 = v131 - int32(4)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v149 = v147 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v149
	if base.Ui32(int32(999999999)) < base.Ui32(v149) {
		v131 = v146
		v133 = v149
		goto L10
	} else {
		goto L12
	}
L11:
	;
	goto L7
L12:
	;
	goto L11
L13:
	;
	v243 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))))
	v244 = base.I64_extend_i32_u(v93 & v166)
	v245 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 44, 4))))
	v247 = v243 + v244*v245
	v248 = int64(1000000000)
	v249 = base.I64_div_u_s(v247, v248)
	v252 = v247 - v249*v248
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = uint32(v252)
	v254 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))))
	v259 = v254 + (v244*v182 + v249&int64(4294967295))
	v261 = base.I64_div_u_s(v259, v248)
	v264 = v259 - v261*v248
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = uint32(v264)
	v266 = base.I32_wrap_i64(v261)
	if v266 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L14:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	v198 = v197 + v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v198
	if base.Ui32(v198) < base.Ui32(int32(1000000000)) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v206 = v14 + int32(-32)
	v208 = v198
	goto L16
L16:
	;
	v217 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v217)), 0, 4))) = v208 - int32(1000000000)
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	v224 = v222 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v224
	if base.Ui32(int32(999999999)) < base.Ui32(v224) {
		v206 = v206 - v217
		v208 = v224
		goto L16
	} else {
		goto L18
	}
L17:
	;
	goto L13
L18:
	;
	goto L17
L19:
	;
	v316, v316__h = base.Simd_p_v128_load(m, v16, int32(40))
	if base.Simd_p_v128_any_true(v316, v316__h) != 0 {
		goto L26
	} else {
		goto L27
	}
L20:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	v270 = v269 + v266
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v270
	if base.Ui32(v270) < base.Ui32(int32(1000000000)) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v278 = v14 + int32(-36)
	v280 = v270
	goto L22
L22:
	;
	v289 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+v289)), 0, 4))) = v280 - int32(1000000000)
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	v296 = v294 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4))) = v296
	if base.Ui32(int32(999999999)) < base.Ui32(v296) {
		v278 = v278 - v289
		v280 = v296
		goto L22
	} else {
		goto L24
	}
L23:
	;
	goto L19
L24:
	;
	goto L23
L25:
	;
	v328 = int32(0)
	base.Simd_p_v128_store(m, v16, v328, v12, v12__h)
	v330 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))))
	v332 = v22 + int32(8)
	v333 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4))))
	v334 = v330 * v333
	v335 = int64(1000000000)
	v336 = base.I64_div_u_s(v334, v335)
	v339 = v334 - v336*v335
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = uint32(v339)
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v344 = base.I64_extend_i32_u(v341 & int32(2147483647))
	v348 = v330*v344 + v336&int64(4294967295)
	v350 = base.I64_div_u_s(v348, v335)
	v353 = v348 - v350*v335
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = uint32(v353)
	v355 = base.I32_wrap_i64(v350)
	if v355 == v328 {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v322 | (v32^v93)&int32(-2147483648)
	goto L25
L27:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	if v318 != 0 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	if v319 == int32(0) {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	goto L26
L30:
	;
	v400 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))))
	v401 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
	v402 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 0, 4))))
	v404 = v400 + v401*v402
	v405 = int64(1000000000)
	v406 = base.I64_div_u_s(v404, v405)
	v409 = v404 - v406*v405
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = uint32(v409)
	v411 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))))
	v416 = v411 + (v401*v344 + v406&int64(4294967295))
	v418 = base.I64_div_u_s(v416, v405)
	v421 = v416 - v418*v405
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = uint32(v421)
	v423 = base.I32_wrap_i64(v418)
	if v423 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v355
	if base.Ui32(v355) < base.Ui32(int32(1000000000)) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v365 = v16 | int32(12)
	v367 = v355
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4))) = v367 - int32(1000000000)
	v380 = v365 - int32(4)
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 4)))
	v383 = v381 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 4))) = v383
	if base.Ui32(int32(999999999)) < base.Ui32(v383) {
		v365 = v380
		v367 = v383
		goto L33
	} else {
		goto L35
	}
L34:
	;
	goto L30
L35:
	;
	goto L34
L36:
	;
	v470 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))))
	v471 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))))
	v473 = v22 + int32(8)
	v474 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 4))))
	v476 = v470 + v471*v474
	v477 = int64(1000000000)
	v478 = base.I64_div_u_s(v476, v477)
	v481 = v476 - v478*v477
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = uint32(v481)
	v483 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))))
	v486 = base.I64_extend_i32_u(v341 & int32(2147483647))
	v491 = v483 + (v471*v486 + v478&int64(4294967295))
	v493 = base.I64_div_u_s(v491, v477)
	v496 = v491 - v493*v477
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = uint32(v496)
	v498 = base.I32_wrap_i64(v493)
	if v498 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L37:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v427 = v426 + v423
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v427
	if base.Ui32(v427) < base.Ui32(int32(1000000000)) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v435 = v16 | int32(8)
	v437 = v427
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4))) = v437 - int32(1000000000)
	v450 = v435 - int32(4)
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4)))
	v453 = v451 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4))) = v453
	if base.Ui32(int32(999999999)) < base.Ui32(v453) {
		v435 = v450
		v437 = v453
		goto L39
	} else {
		goto L41
	}
L40:
	;
	goto L36
L41:
	;
	goto L40
L42:
	;
	v545 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))))
	v546 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 4))))
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v550 = base.I64_extend_i32_u(v547 & int32(2147483647))
	v552 = v545 + v546*v550
	v553 = int64(1000000000)
	v554 = base.I64_div_u_s(v552, v553)
	v557 = v552 - v554*v553
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = uint32(v557)
	v559 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))))
	v564 = v559 + (v550*v486 + v554&int64(4294967295))
	v566 = base.I64_div_u_s(v564, v553)
	v569 = v564 - v566*v553
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = uint32(v569)
	v571 = base.I32_wrap_i64(v566)
	if v571 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L43:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v502 = v501 + v498
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v502
	if base.Ui32(v502) < base.Ui32(int32(1000000000)) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v508 = v16
	v510 = v502
	goto L45
L45:
	;
	v519 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508+v519)), 0, 4))) = v510 - int32(1000000000)
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 4)))
	v526 = v524 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 4))) = v526
	if base.Ui32(int32(999999999)) < base.Ui32(v526) {
		v508 = v508 - v519
		v510 = v526
		goto L45
	} else {
		goto L47
	}
L46:
	;
	goto L42
L47:
	;
	goto L46
L48:
	;
	v621, v621__h = base.Simd_p_v128_load(m, v16, int32(8))
	if base.Simd_p_v128_any_true(v621, v621__h) != 0 {
		goto L55
	} else {
		goto L56
	}
L49:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v575 = v574 + v571
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v575
	if base.Ui32(v575) < base.Ui32(int32(1000000000)) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v583 = v16 - int32(4)
	v585 = v575
	goto L51
L51:
	;
	v594 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583+v594)), 0, 4))) = v585 - int32(1000000000)
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4)))
	v601 = v599 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4))) = v601
	if base.Ui32(int32(999999999)) < base.Ui32(v601) {
		v583 = v583 - v594
		v585 = v601
		goto L51
	} else {
		goto L53
	}
L52:
	;
	goto L48
L53:
	;
	goto L52
L54:
	;
	v634 = l0 + int32(48)
	v636 = v14 + int32(-32)
	v637 = int32(0)
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 0, 4)))
	if v637 <= v645^v646 {
		goto L60
	} else {
		goto L61
	}
L55:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v627 | (v547^v341)&int32(-2147483648)
	goto L54
L56:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v623 != 0 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v624 == int32(0) {
		goto L54
	} else {
		goto L58
	}
L58:
	;
	goto L55
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(1)
	m.G0 = v16 - int32(-64)
	return
L60:
	;
	v661 = v14 + int32(-16)
	v663 = v14 + int32(-48)
	v664 = l0 + int32(64)
	v665 = v637
	v666 = int32(4)
	v667 = int32(5)
	goto L63
L61:
	;
	goto L62
L62:
	;
	v727 = int32(2147483647)
	v728 = v646 & v727
	v730 = v645 & v727
	if v728 == v730 {
		goto L77
	} else {
		goto L78
	}
L63:
	;
	v669 = int32(4)
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663+v669)), 0, 4)))
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661+v669)), 0, 4)))
	v678 = v673 + (v676 + v665)
	v682 = base.B2i32(base.Ui32(int32(999999999)) < base.Ui32(v678))
	if base.Ui32(int32(999999999)) < base.Ui32(v678) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v706 = v702 << (uint(int32(2)) % 32)
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v706)), 0, 4)))
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636+v706)), 0, 4)))
	v713 = v709 + (v711 + v692)
	v717 = base.B2i32(base.Ui32(int32(999999999)) < base.Ui32(v713))
	if base.Ui32(int32(999999999)) < base.Ui32(v713) {
		goto L72
	} else {
		goto L73
	}
L65:
	;
	v683 = v678 - int32(1000000000)
	goto L67
L66:
	;
	v683 = v678
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664+v669)), 0, 4))) = v683
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 4)))
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661)), 0, 4)))
	v688 = v685 + (v686 + v682)
	v692 = base.B2i32(base.Ui32(int32(999999999)) < base.Ui32(v688))
	if base.Ui32(int32(999999999)) < base.Ui32(v688) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v693 = v688 - int32(1000000000)
	goto L70
L69:
	;
	v693 = v688
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 4))) = v693
	v695 = int32(8)
	v701 = int32(2)
	v702 = v667 - v701
	v704 = v666 - v701
	if v704 != 0 {
		v661 = v661 - v695
		v663 = v663 - v695
		v664 = v664 - v695
		v665 = v692
		v666 = v704
		v667 = v702
		goto L63
	} else {
		goto L71
	}
L71:
	;
	goto L64
L72:
	;
	v718 = v713 - int32(1000000000)
	goto L74
L73:
	;
	v718 = v713
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634+v706)), 0, 4))) = v718
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 0, 4)))
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 0, 4))) = v720 + v717 + v722&int32(2147483647)
	goto L59
L75:
	;
	v871 = v14 + int32(-48)
	v872 = int32(0)
	v873 = v14 + int32(-16)
	v874 = l0 + int32(64)
	v875 = int32(5)
	v877 = int32(4)
	goto L100
L76:
	;
	v785 = v14 + int32(-16)
	v786 = int32(0)
	v787 = v14 + int32(-48)
	v788 = l0 + int32(64)
	v789 = int32(5)
	v791 = int32(4)
	goto L88
L77:
	;
	v740 = v14 + int32(-28)
	v742 = v14 + int32(-60)
	v743 = int32(5)
	goto L80
L78:
	;
	goto L79
L79:
	;
	if base.Ui32(v730) < base.Ui32(v728) {
		goto L75
	} else {
		goto L87
	}
L80:
	;
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v740)), 0, 4)))
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 0, 4)))
	if v748 != v749 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	base.MemoryFill(m, v634, int32(0), int32(24))
	goto L59
L82:
	;
	if base.Ui32(v748) <= base.Ui32(v749) {
		goto L76
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v752 = int32(4)
	v757 = v743 - int32(1)
	if v757 != 0 {
		v740 = v740 + v752
		v742 = v742 + v752
		v743 = v757
		goto L80
	} else {
		goto L86
	}
L85:
	;
	goto L75
L86:
	;
	goto L81
L87:
	;
	goto L76
L88:
	;
	v793 = int32(4)
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787+v793)), 0, 4)))
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785+v793)), 0, 4)))
	v801 = v800 + v786
	v802 = v797 - v801
	v805 = base.B2i32(base.Ui32(v797) < base.Ui32(v801))
	if base.Ui32(v797) < base.Ui32(v801) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v828 = v824 << (uint(int32(2)) % 32)
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v828)), 0, 4)))
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636+v828)), 0, 4)))
	v834 = v833 + v814
	v835 = v831 - v834
	v838 = base.B2i32(base.Ui32(v831) < base.Ui32(v834))
	if base.Ui32(v831) < base.Ui32(v834) {
		goto L97
	} else {
		goto L98
	}
L90:
	;
	v806 = v802 + int32(1000000000)
	goto L92
L91:
	;
	v806 = v802
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788+v793)), 0, 4))) = v806
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 0, 4)))
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 4)))
	v810 = v809 + v805
	v811 = v808 - v810
	v814 = base.B2i32(base.Ui32(v808) < base.Ui32(v810))
	if base.Ui32(v808) < base.Ui32(v810) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v815 = v811 + int32(1000000000)
	goto L95
L94:
	;
	v815 = v811
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 0, 4))) = v815
	v817 = int32(8)
	v823 = int32(2)
	v824 = v789 - v823
	v826 = v791 - v823
	if v826 != 0 {
		v785 = v785 - v817
		v786 = v814
		v787 = v787 - v817
		v788 = v788 - v817
		v789 = v824
		v791 = v826
		goto L88
	} else {
		goto L96
	}
L96:
	;
	goto L89
L97:
	;
	v839 = v835 + int32(1000000000)
	goto L99
L98:
	;
	v839 = v835
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634+v828)), 0, 4))) = v839
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 0, 4))) = v841 - v838 - v843&int32(2147483647)
	goto L59
L100:
	;
	v879 = int32(4)
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873+v879)), 0, 4)))
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871+v879)), 0, 4)))
	v887 = v886 + v872
	v888 = v883 - v887
	v891 = base.B2i32(base.Ui32(v883) < base.Ui32(v887))
	if base.Ui32(v883) < base.Ui32(v887) {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v914 = v910 << (uint(int32(2)) % 32)
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636+v914)), 0, 4)))
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v914)), 0, 4)))
	v920 = v919 + v900
	v921 = v917 - v920
	v924 = base.B2i32(base.Ui32(v917) < base.Ui32(v920))
	if base.Ui32(v917) < base.Ui32(v920) {
		goto L109
	} else {
		goto L110
	}
L102:
	;
	v892 = v888 + int32(1000000000)
	goto L104
L103:
	;
	v892 = v888
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874+v879)), 0, 4))) = v892
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v873)), 0, 4)))
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 0, 4)))
	v896 = v895 + v891
	v897 = v894 - v896
	v900 = base.B2i32(base.Ui32(v894) < base.Ui32(v896))
	if base.Ui32(v894) < base.Ui32(v896) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v901 = v897 + int32(1000000000)
	goto L107
L106:
	;
	v901 = v897
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v874)), 0, 4))) = v901
	v903 = int32(8)
	v909 = int32(2)
	v910 = v875 - v909
	v912 = v877 - v909
	if v912 != 0 {
		v871 = v871 - v903
		v872 = v900
		v873 = v873 - v903
		v874 = v874 - v903
		v875 = v910
		v877 = v912
		goto L100
	} else {
		goto L108
	}
L108:
	;
	goto L101
L109:
	;
	v925 = v921 + int32(1000000000)
	goto L111
L110:
	;
	v925 = v921
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634+v914)), 0, 4))) = v925
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 0, 4)))
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v634)), 0, 4))) = v927 - v924 - v929&int32(2147483647)
	goto L59
}
func F__ZN19Gcalc_scan_iterator17intersection_info9do_calc_yEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int64
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v39 int64
	_ = v39
	var v41 int64
	_ = v41
	var v44 int64
	_ = v44
	var v46 int32
	_ = v46
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v93 int32
	_ = v93
	var v94 int64
	_ = v94
	var v95 int64
	_ = v95
	var v96 int64
	_ = v96
	var v98 int64
	_ = v98
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v103 int64
	_ = v103
	var v105 int64
	_ = v105
	var v110 int64
	_ = v110
	var v112 int64
	_ = v112
	var v115 int64
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v166 int32
	_ = v166
	var v168 int64
	_ = v168
	var v169 int64
	_ = v169
	var v170 int64
	_ = v170
	var v172 int64
	_ = v172
	var v173 int64
	_ = v173
	var v174 int64
	_ = v174
	var v177 int64
	_ = v177
	var v179 int64
	_ = v179
	var v182 int64
	_ = v182
	var v187 int64
	_ = v187
	var v189 int64
	_ = v189
	var v192 int64
	_ = v192
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v243 int64
	_ = v243
	var v244 int64
	_ = v244
	var v245 int64
	_ = v245
	var v247 int64
	_ = v247
	var v248 int64
	_ = v248
	var v249 int64
	_ = v249
	var v252 int64
	_ = v252
	var v254 int64
	_ = v254
	var v259 int64
	_ = v259
	var v261 int64
	_ = v261
	var v264 int64
	_ = v264
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v316, v316__h uint64
	_, _ = v316, v316__h
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v330 int64
	_ = v330
	var v331 int64
	_ = v331
	var v332 int64
	_ = v332
	var v333 int64
	_ = v333
	var v334 int64
	_ = v334
	var v337 int64
	_ = v337
	var v339 int32
	_ = v339
	var v342 int64
	_ = v342
	var v346 int64
	_ = v346
	var v348 int64
	_ = v348
	var v351 int64
	_ = v351
	var v353 int32
	_ = v353
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v398 int64
	_ = v398
	var v399 int64
	_ = v399
	var v400 int64
	_ = v400
	var v402 int64
	_ = v402
	var v403 int64
	_ = v403
	var v404 int64
	_ = v404
	var v407 int64
	_ = v407
	var v409 int64
	_ = v409
	var v414 int64
	_ = v414
	var v416 int64
	_ = v416
	var v419 int64
	_ = v419
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v468 int64
	_ = v468
	var v469 int64
	_ = v469
	var v470 int64
	_ = v470
	var v472 int64
	_ = v472
	var v473 int64
	_ = v473
	var v474 int64
	_ = v474
	var v477 int64
	_ = v477
	var v479 int64
	_ = v479
	var v482 int64
	_ = v482
	var v487 int64
	_ = v487
	var v489 int64
	_ = v489
	var v492 int64
	_ = v492
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v541 int64
	_ = v541
	var v542 int64
	_ = v542
	var v543 int32
	_ = v543
	var v546 int64
	_ = v546
	var v548 int64
	_ = v548
	var v549 int64
	_ = v549
	var v550 int64
	_ = v550
	var v553 int64
	_ = v553
	var v555 int64
	_ = v555
	var v560 int64
	_ = v560
	var v562 int64
	_ = v562
	var v565 int64
	_ = v565
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v590 int32
	_ = v590
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v617, v617__h uint64
	_, _ = v617, v617__h
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v718 int32
	_ = v718
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v726 int32
	_ = v726
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v753 int32
	_ = v753
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v793 int32
	_ = v793
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v822 int32
	_ = v822
	var v824 int32
	_ = v824
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v837 int32
	_ = v837
	var v839 int32
	_ = v839
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v875 int32
	_ = v875
	var v879 int32
	_ = v879
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v884 int32
	_ = v884
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v910 int32
	_ = v910
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v923 int32
	_ = v923
	var v925 int32
	_ = v925
	v12, v12__h = 0x0, 0x0
	v14 = m.G0
	v16 = v14 + int32(-64)
	m.G0 = v16
	base.Simd_p_v128_store(m, v16, int32(32), v12, v12__h)
	v21 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	v24 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4))))
	v25 = v21 * v24
	v26 = int64(1000000000)
	v27 = base.I64_div_u_s(v25, v26)
	v30 = v25 - v27*v26
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))) = uint32(v30)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
	v35 = base.I64_extend_i32_u(v32 & int32(2147483647))
	v39 = v21*v35 + v27&int64(4294967295)
	v41 = base.I64_div_u_s(v39, v26)
	v44 = v39 - v41*v26
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = uint32(v44)
	v46 = base.I32_wrap_i64(v41)
	if v46 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v94 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))))
	v95 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))))
	v96 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4))))
	v98 = v94 + v95*v96
	v99 = int64(1000000000)
	v100 = base.I64_div_u_s(v98, v99)
	v103 = v98 - v100*v99
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = uint32(v103)
	v105 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))))
	v110 = v105 + (v95*v35 + v100&int64(4294967295))
	v112 = base.I64_div_u_s(v110, v99)
	v115 = v110 - v112*v99
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = uint32(v115)
	v117 = base.I32_wrap_i64(v112)
	if v117 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = v46
	if base.Ui32(v46) < base.Ui32(int32(1000000000)) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v58 = v14 + int32(-32) | int32(12)
	v60 = v46
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4))) = v60 - int32(1000000000)
	v73 = v58 - int32(4)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v76 = v74 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4))) = v76
	if base.Ui32(int32(999999999)) < base.Ui32(v76) {
		v58 = v73
		v60 = v76
		goto L4
	} else {
		goto L6
	}
L5:
	;
	goto L1
L6:
	;
	goto L5
L7:
	;
	v166 = int32(2147483647)
	v168 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))))
	v169 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
	v170 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4))))
	v172 = v168 + v169*v170
	v173 = int64(1000000000)
	v174 = base.I64_div_u_s(v172, v173)
	v177 = v172 - v174*v173
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = uint32(v177)
	v179 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))))
	v182 = base.I64_extend_i32_u(v32 & v166)
	v187 = v179 + (v169*v182 + v174&int64(4294967295))
	v189 = base.I64_div_u_s(v187, v173)
	v192 = v187 - v189*v173
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = uint32(v192)
	v194 = base.I32_wrap_i64(v189)
	if v194 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	v121 = v120 + v117
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v121
	if base.Ui32(v121) < base.Ui32(int32(1000000000)) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v131 = v14 + int32(-32) | int32(8)
	v133 = v121
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = v133 - int32(1000000000)
	v146 = v131 - int32(4)
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v149 = v147 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v149
	if base.Ui32(int32(999999999)) < base.Ui32(v149) {
		v131 = v146
		v133 = v149
		goto L10
	} else {
		goto L12
	}
L11:
	;
	goto L7
L12:
	;
	goto L11
L13:
	;
	v243 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))))
	v244 = base.I64_extend_i32_u(v93 & v166)
	v245 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 52, 4))))
	v247 = v243 + v244*v245
	v248 = int64(1000000000)
	v249 = base.I64_div_u_s(v247, v248)
	v252 = v247 - v249*v248
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = uint32(v252)
	v254 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))))
	v259 = v254 + (v244*v182 + v249&int64(4294967295))
	v261 = base.I64_div_u_s(v259, v248)
	v264 = v259 - v261*v248
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = uint32(v264)
	v266 = base.I32_wrap_i64(v261)
	if v266 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L14:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	v198 = v197 + v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v198
	if base.Ui32(v198) < base.Ui32(int32(1000000000)) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v206 = v14 + int32(-32)
	v208 = v198
	goto L16
L16:
	;
	v217 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v217)), 0, 4))) = v208 - int32(1000000000)
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	v224 = v222 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = v224
	if base.Ui32(int32(999999999)) < base.Ui32(v224) {
		v206 = v206 - v217
		v208 = v224
		goto L16
	} else {
		goto L18
	}
L17:
	;
	goto L13
L18:
	;
	goto L17
L19:
	;
	v316, v316__h = base.Simd_p_v128_load(m, v16, int32(40))
	if base.Simd_p_v128_any_true(v316, v316__h) != 0 {
		goto L26
	} else {
		goto L27
	}
L20:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	v270 = v269 + v266
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v270
	if base.Ui32(v270) < base.Ui32(int32(1000000000)) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v278 = v14 + int32(-36)
	v280 = v270
	goto L22
L22:
	;
	v289 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278+v289)), 0, 4))) = v280 - int32(1000000000)
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4)))
	v296 = v294 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4))) = v296
	if base.Ui32(int32(999999999)) < base.Ui32(v296) {
		v278 = v278 - v289
		v280 = v296
		goto L22
	} else {
		goto L24
	}
L23:
	;
	goto L19
L24:
	;
	goto L23
L25:
	;
	v328 = int32(0)
	base.Simd_p_v128_store(m, v16, v328, v12, v12__h)
	v330 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))))
	v331 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))))
	v332 = v330 * v331
	v333 = int64(1000000000)
	v334 = base.I64_div_u_s(v332, v333)
	v337 = v332 - v334*v333
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = uint32(v337)
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v342 = base.I64_extend_i32_u(v339 & int32(2147483647))
	v346 = v330*v342 + v334&int64(4294967295)
	v348 = base.I64_div_u_s(v346, v333)
	v351 = v346 - v348*v333
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = uint32(v351)
	v353 = base.I32_wrap_i64(v348)
	if v353 == v328 {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v322 | (v32^v93)&int32(-2147483648)
	goto L25
L27:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	if v318 != 0 {
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	if v319 == int32(0) {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	goto L26
L30:
	;
	v398 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))))
	v399 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
	v400 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))))
	v402 = v398 + v399*v400
	v403 = int64(1000000000)
	v404 = base.I64_div_u_s(v402, v403)
	v407 = v402 - v404*v403
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = uint32(v407)
	v409 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))))
	v414 = v409 + (v399*v342 + v404&int64(4294967295))
	v416 = base.I64_div_u_s(v414, v403)
	v419 = v414 - v416*v403
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = uint32(v419)
	v421 = base.I32_wrap_i64(v416)
	if v421 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v353
	if base.Ui32(v353) < base.Ui32(int32(1000000000)) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v363 = v16 | int32(12)
	v365 = v353
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 4))) = v365 - int32(1000000000)
	v378 = v363 - int32(4)
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4)))
	v381 = v379 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4))) = v381
	if base.Ui32(int32(999999999)) < base.Ui32(v381) {
		v363 = v378
		v365 = v381
		goto L33
	} else {
		goto L35
	}
L34:
	;
	goto L30
L35:
	;
	goto L34
L36:
	;
	v468 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))))
	v469 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))))
	v470 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))))
	v472 = v468 + v469*v470
	v473 = int64(1000000000)
	v474 = base.I64_div_u_s(v472, v473)
	v477 = v472 - v474*v473
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = uint32(v477)
	v479 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))))
	v482 = base.I64_extend_i32_u(v339 & int32(2147483647))
	v487 = v479 + (v469*v482 + v474&int64(4294967295))
	v489 = base.I64_div_u_s(v487, v473)
	v492 = v487 - v489*v473
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = uint32(v492)
	v494 = base.I32_wrap_i64(v489)
	if v494 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L37:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v425 = v424 + v421
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v425
	if base.Ui32(v425) < base.Ui32(int32(1000000000)) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v433 = v16 | int32(8)
	v435 = v425
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4))) = v435 - int32(1000000000)
	v448 = v433 - int32(4)
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4)))
	v451 = v449 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4))) = v451
	if base.Ui32(int32(999999999)) < base.Ui32(v451) {
		v433 = v448
		v435 = v451
		goto L39
	} else {
		goto L41
	}
L40:
	;
	goto L36
L41:
	;
	goto L40
L42:
	;
	v541 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))))
	v542 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v546 = base.I64_extend_i32_u(v543 & int32(2147483647))
	v548 = v541 + v542*v546
	v549 = int64(1000000000)
	v550 = base.I64_div_u_s(v548, v549)
	v553 = v548 - v550*v549
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = uint32(v553)
	v555 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))))
	v560 = v555 + (v546*v482 + v550&int64(4294967295))
	v562 = base.I64_div_u_s(v560, v549)
	v565 = v560 - v562*v549
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = uint32(v565)
	v567 = base.I32_wrap_i64(v562)
	if v567 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L43:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v498 = v497 + v494
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v498
	if base.Ui32(v498) < base.Ui32(int32(1000000000)) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v504 = v16
	v506 = v498
	goto L45
L45:
	;
	v515 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504+v515)), 0, 4))) = v506 - int32(1000000000)
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4)))
	v522 = v520 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4))) = v522
	if base.Ui32(int32(999999999)) < base.Ui32(v522) {
		v504 = v504 - v515
		v506 = v522
		goto L45
	} else {
		goto L47
	}
L46:
	;
	goto L42
L47:
	;
	goto L46
L48:
	;
	v617, v617__h = base.Simd_p_v128_load(m, v16, int32(8))
	if base.Simd_p_v128_any_true(v617, v617__h) != 0 {
		goto L55
	} else {
		goto L56
	}
L49:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v571 = v570 + v567
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v571
	if base.Ui32(v571) < base.Ui32(int32(1000000000)) {
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v579 = v16 - int32(4)
	v581 = v571
	goto L51
L51:
	;
	v590 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579+v590)), 0, 4))) = v581 - int32(1000000000)
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 0, 4)))
	v597 = v595 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 0, 4))) = v597
	if base.Ui32(int32(999999999)) < base.Ui32(v597) {
		v579 = v579 - v590
		v581 = v597
		goto L51
	} else {
		goto L53
	}
L52:
	;
	goto L48
L53:
	;
	goto L52
L54:
	;
	v630 = l0 + int32(76)
	v632 = v14 + int32(-32)
	v633 = int32(0)
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 4)))
	if v633 <= v641^v642 {
		goto L60
	} else {
		goto L61
	}
L55:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v623 | (v543^v339)&int32(-2147483648)
	goto L54
L56:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if v619 != 0 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v620 == int32(0) {
		goto L54
	} else {
		goto L58
	}
L58:
	;
	goto L55
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = int32(1)
	m.G0 = v16 - int32(-64)
	return
L60:
	;
	v657 = v14 + int32(-16)
	v659 = v14 + int32(-48)
	v660 = l0 + int32(92)
	v661 = v633
	v662 = int32(4)
	v663 = int32(5)
	goto L63
L61:
	;
	goto L62
L62:
	;
	v723 = int32(2147483647)
	v724 = v642 & v723
	v726 = v641 & v723
	if v724 == v726 {
		goto L77
	} else {
		goto L78
	}
L63:
	;
	v665 = int32(4)
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659+v665)), 0, 4)))
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657+v665)), 0, 4)))
	v674 = v669 + (v672 + v661)
	v678 = base.B2i32(base.Ui32(int32(999999999)) < base.Ui32(v674))
	if base.Ui32(int32(999999999)) < base.Ui32(v674) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v702 = v698 << (uint(int32(2)) % 32)
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v702)), 0, 4)))
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632+v702)), 0, 4)))
	v709 = v705 + (v707 + v688)
	v713 = base.B2i32(base.Ui32(int32(999999999)) < base.Ui32(v709))
	if base.Ui32(int32(999999999)) < base.Ui32(v709) {
		goto L72
	} else {
		goto L73
	}
L65:
	;
	v679 = v674 - int32(1000000000)
	goto L67
L66:
	;
	v679 = v674
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660+v665)), 0, 4))) = v679
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v659)), 0, 4)))
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 4)))
	v684 = v681 + (v682 + v678)
	v688 = base.B2i32(base.Ui32(int32(999999999)) < base.Ui32(v684))
	if base.Ui32(int32(999999999)) < base.Ui32(v684) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v689 = v684 - int32(1000000000)
	goto L70
L69:
	;
	v689 = v684
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 0, 4))) = v689
	v691 = int32(8)
	v697 = int32(2)
	v698 = v663 - v697
	v700 = v662 - v697
	if v700 != 0 {
		v657 = v657 - v691
		v659 = v659 - v691
		v660 = v660 - v691
		v661 = v688
		v662 = v700
		v663 = v698
		goto L63
	} else {
		goto L71
	}
L71:
	;
	goto L64
L72:
	;
	v714 = v709 - int32(1000000000)
	goto L74
L73:
	;
	v714 = v709
	goto L74
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630+v702)), 0, 4))) = v714
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 4)))
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 4))) = v716 + v713 + v718&int32(2147483647)
	goto L59
L75:
	;
	v867 = v14 + int32(-48)
	v868 = int32(0)
	v869 = v14 + int32(-16)
	v870 = l0 + int32(92)
	v871 = int32(5)
	v873 = int32(4)
	goto L100
L76:
	;
	v781 = v14 + int32(-16)
	v782 = int32(0)
	v783 = v14 + int32(-48)
	v784 = l0 + int32(92)
	v785 = int32(5)
	v787 = int32(4)
	goto L88
L77:
	;
	v736 = v14 + int32(-28)
	v738 = v14 + int32(-60)
	v739 = int32(5)
	goto L80
L78:
	;
	goto L79
L79:
	;
	if base.Ui32(v726) < base.Ui32(v724) {
		goto L75
	} else {
		goto L87
	}
L80:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 0, 4)))
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 4)))
	if v744 != v745 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	base.MemoryFill(m, v630, int32(0), int32(24))
	goto L59
L82:
	;
	if base.Ui32(v744) <= base.Ui32(v745) {
		goto L76
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v748 = int32(4)
	v753 = v739 - int32(1)
	if v753 != 0 {
		v736 = v736 + v748
		v738 = v738 + v748
		v739 = v753
		goto L80
	} else {
		goto L86
	}
L85:
	;
	goto L75
L86:
	;
	goto L81
L87:
	;
	goto L76
L88:
	;
	v789 = int32(4)
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783+v789)), 0, 4)))
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781+v789)), 0, 4)))
	v797 = v796 + v782
	v798 = v793 - v797
	v801 = base.B2i32(base.Ui32(v793) < base.Ui32(v797))
	if base.Ui32(v793) < base.Ui32(v797) {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	v824 = v820 << (uint(int32(2)) % 32)
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v824)), 0, 4)))
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632+v824)), 0, 4)))
	v830 = v829 + v810
	v831 = v827 - v830
	v834 = base.B2i32(base.Ui32(v827) < base.Ui32(v830))
	if base.Ui32(v827) < base.Ui32(v830) {
		goto L97
	} else {
		goto L98
	}
L90:
	;
	v802 = v798 + int32(1000000000)
	goto L92
L91:
	;
	v802 = v798
	goto L92
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784+v789)), 0, 4))) = v802
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 0, 4)))
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781)), 0, 4)))
	v806 = v805 + v801
	v807 = v804 - v806
	v810 = base.B2i32(base.Ui32(v804) < base.Ui32(v806))
	if base.Ui32(v804) < base.Ui32(v806) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v811 = v807 + int32(1000000000)
	goto L95
L94:
	;
	v811 = v807
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 0, 4))) = v811
	v813 = int32(8)
	v819 = int32(2)
	v820 = v785 - v819
	v822 = v787 - v819
	if v822 != 0 {
		v781 = v781 - v813
		v782 = v810
		v783 = v783 - v813
		v784 = v784 - v813
		v785 = v820
		v787 = v822
		goto L88
	} else {
		goto L96
	}
L96:
	;
	goto L89
L97:
	;
	v835 = v831 + int32(1000000000)
	goto L99
L98:
	;
	v835 = v831
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630+v824)), 0, 4))) = v835
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 4))) = v837 - v834 - v839&int32(2147483647)
	goto L59
L100:
	;
	v875 = int32(4)
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869+v875)), 0, 4)))
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867+v875)), 0, 4)))
	v883 = v882 + v868
	v884 = v879 - v883
	v887 = base.B2i32(base.Ui32(v879) < base.Ui32(v883))
	if base.Ui32(v879) < base.Ui32(v883) {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v910 = v906 << (uint(int32(2)) % 32)
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632+v910)), 0, 4)))
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+v910)), 0, 4)))
	v916 = v915 + v896
	v917 = v913 - v916
	v920 = base.B2i32(base.Ui32(v913) < base.Ui32(v916))
	if base.Ui32(v913) < base.Ui32(v916) {
		goto L109
	} else {
		goto L110
	}
L102:
	;
	v888 = v884 + int32(1000000000)
	goto L104
L103:
	;
	v888 = v884
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870+v875)), 0, 4))) = v888
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869)), 0, 4)))
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 0, 4)))
	v892 = v891 + v887
	v893 = v890 - v892
	v896 = base.B2i32(base.Ui32(v890) < base.Ui32(v892))
	if base.Ui32(v890) < base.Ui32(v892) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v897 = v893 + int32(1000000000)
	goto L107
L106:
	;
	v897 = v893
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870)), 0, 4))) = v897
	v899 = int32(8)
	v905 = int32(2)
	v906 = v871 - v905
	v908 = v873 - v905
	if v908 != 0 {
		v867 = v867 - v899
		v868 = v896
		v869 = v869 - v899
		v870 = v870 - v899
		v871 = v906
		v873 = v908
		goto L100
	} else {
		goto L108
	}
L108:
	;
	goto L101
L109:
	;
	v921 = v917 + int32(1000000000)
	goto L111
L110:
	;
	v921 = v917
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630+v910)), 0, 4))) = v921
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632)), 0, 4)))
	v925 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 0, 4))) = v923 - v920 - v925&int32(2147483647)
	goto L59
}
func F__ZN19Gcalc_scan_iterator5point9cmp_dx_dyEPKN10Gcalc_heap4InfoES4_S4_S4_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v620 int32
	_ = v620
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v862 int32
	_ = v862
	var v863 int32
	_ = v863
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v911 int32
	_ = v911
	var v912 int32
	_ = v912
	var v997 int32
	_ = v997
	var v999 int32
	_ = v999
	var v1001 int32
	_ = v1001
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1020 int32
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1046 int32
	_ = v1046
	var v1048 int32
	_ = v1048
	var v1049 int32
	_ = v1049
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1058 int32
	_ = v1058
	var v1063 int32
	_ = v1063
	var v1163 int32
	_ = v1163
	var v1165 int32
	_ = v1165
	var v1166 int32
	_ = v1166
	var v1167 int32
	_ = v1167
	var v1170 int32
	_ = v1170
	var v1171 int32
	_ = v1171
	var v1185 int32
	_ = v1185
	var v1187 int32
	_ = v1187
	var v1298 int32
	_ = v1298
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1302 int32
	_ = v1302
	var v1305 int32
	_ = v1305
	var v1306 int32
	_ = v1306
	var v1320 int32
	_ = v1320
	var v1322 int32
	_ = v1322
	var v1340 int32
	_ = v1340
	var v1341 int32
	_ = v1341
	var v1343 int32
	_ = v1343
	var v1344 int32
	_ = v1344
	var v1352 int32
	_ = v1352
	var v1353 int32
	_ = v1353
	var v1438 int32
	_ = v1438
	var v1440 int32
	_ = v1440
	var v1442 int32
	_ = v1442
	var v1446 int32
	_ = v1446
	var v1447 int32
	_ = v1447
	var v1461 int32
	_ = v1461
	var v1463 int32
	_ = v1463
	var v1468 int32
	_ = v1468
	var v1469 int32
	_ = v1469
	var v1471 int32
	_ = v1471
	var v1487 int32
	_ = v1487
	var v1489 int32
	_ = v1489
	var v1490 int32
	_ = v1490
	var v1495 int32
	_ = v1495
	var v1496 int32
	_ = v1496
	var v1499 int32
	_ = v1499
	var v1504 int32
	_ = v1504
	var v1604 int32
	_ = v1604
	var v1606 int32
	_ = v1606
	var v1607 int32
	_ = v1607
	var v1608 int32
	_ = v1608
	var v1611 int32
	_ = v1611
	var v1612 int32
	_ = v1612
	var v1626 int32
	_ = v1626
	var v1628 int32
	_ = v1628
	var v1739 int32
	_ = v1739
	var v1741 int32
	_ = v1741
	var v1742 int32
	_ = v1742
	var v1743 int32
	_ = v1743
	var v1746 int32
	_ = v1746
	var v1747 int32
	_ = v1747
	var v1761 int32
	_ = v1761
	var v1763 int32
	_ = v1763
	var v1781 int32
	_ = v1781
	var v1783 int32
	_ = v1783
	var v1784 int32
	_ = v1784
	var v1789, v1789__h uint64
	_, _ = v1789, v1789__h
	var v1794 int64
	_ = v1794
	var v1795 int64
	_ = v1795
	var v1796 int64
	_ = v1796
	var v1797 int64
	_ = v1797
	var v1798 int64
	_ = v1798
	var v1801 int64
	_ = v1801
	var v1804 int32
	_ = v1804
	var v1805 int64
	_ = v1805
	var v1811 int64
	_ = v1811
	var v1813 int64
	_ = v1813
	var v1816 int64
	_ = v1816
	var v1818 int32
	_ = v1818
	var v1829 int32
	_ = v1829
	var v1831 int32
	_ = v1831
	var v1834 int32
	_ = v1834
	var v1839 int32
	_ = v1839
	var v1841 int32
	_ = v1841
	var v1855 int64
	_ = v1855
	var v1856 int64
	_ = v1856
	var v1857 int64
	_ = v1857
	var v1858 int64
	_ = v1858
	var v1859 int64
	_ = v1859
	var v1861 int64
	_ = v1861
	var v1862 int64
	_ = v1862
	var v1863 int64
	_ = v1863
	var v1866 int64
	_ = v1866
	var v1869 int32
	_ = v1869
	var v1870 int64
	_ = v1870
	var v1871 int64
	_ = v1871
	var v1878 int64
	_ = v1878
	var v1880 int64
	_ = v1880
	var v1883 int64
	_ = v1883
	var v1885 int32
	_ = v1885
	var v1888 int32
	_ = v1888
	var v1889 int32
	_ = v1889
	var v1898 int32
	_ = v1898
	var v1900 int32
	_ = v1900
	var v1903 int32
	_ = v1903
	var v1908 int32
	_ = v1908
	var v1910 int32
	_ = v1910
	var v1924 int32
	_ = v1924
	var v1927 int32
	_ = v1927
	var v1930 int32
	_ = v1930
	var v1931 int32
	_ = v1931
	var v1934 int32
	_ = v1934
	var v1935 int32
	_ = v1935
	var v1936 int32
	_ = v1936
	var v1943 int32
	_ = v1943
	var v1945 int32
	_ = v1945
	var v1947 int32
	_ = v1947
	var v1948 int32
	_ = v1948
	var v1953, v1953__h uint64
	_, _ = v1953, v1953__h
	var v1958 int64
	_ = v1958
	var v1959 int64
	_ = v1959
	var v1960 int64
	_ = v1960
	var v1961 int64
	_ = v1961
	var v1962 int64
	_ = v1962
	var v1965 int64
	_ = v1965
	var v1968 int32
	_ = v1968
	var v1969 int64
	_ = v1969
	var v1975 int64
	_ = v1975
	var v1977 int64
	_ = v1977
	var v1980 int64
	_ = v1980
	var v1982 int32
	_ = v1982
	var v1993 int32
	_ = v1993
	var v1995 int32
	_ = v1995
	var v1998 int32
	_ = v1998
	var v2003 int32
	_ = v2003
	var v2005 int32
	_ = v2005
	var v2019 int64
	_ = v2019
	var v2020 int64
	_ = v2020
	var v2021 int64
	_ = v2021
	var v2022 int64
	_ = v2022
	var v2023 int64
	_ = v2023
	var v2025 int64
	_ = v2025
	var v2026 int64
	_ = v2026
	var v2027 int64
	_ = v2027
	var v2030 int64
	_ = v2030
	var v2033 int32
	_ = v2033
	var v2034 int64
	_ = v2034
	var v2035 int64
	_ = v2035
	var v2042 int64
	_ = v2042
	var v2044 int64
	_ = v2044
	var v2047 int64
	_ = v2047
	var v2049 int32
	_ = v2049
	var v2052 int32
	_ = v2052
	var v2053 int32
	_ = v2053
	var v2062 int32
	_ = v2062
	var v2064 int32
	_ = v2064
	var v2067 int32
	_ = v2067
	var v2072 int32
	_ = v2072
	var v2074 int32
	_ = v2074
	var v2088 int32
	_ = v2088
	var v2091 int32
	_ = v2091
	var v2094 int32
	_ = v2094
	var v2095 int32
	_ = v2095
	var v2098 int32
	_ = v2098
	var v2099 int32
	_ = v2099
	var v2100 int32
	_ = v2100
	var v2106 int32
	_ = v2106
	var v2107 int32
	_ = v2107
	var v2109 int32
	_ = v2109
	var v2110 int32
	_ = v2110
	var v2112 int32
	_ = v2112
	var v2113 int32
	_ = v2113
	var v2116 int32
	_ = v2116
	var v2117 int32
	_ = v2117
	var v2119 int32
	_ = v2119
	var v2120 int32
	_ = v2120
	var v2130 int32
	_ = v2130
	var v2133 int32
	_ = v2133
	var v2140 int32
	_ = v2140
	var v2143 int32
	_ = v2143
	var v2145 int32
	_ = v2145
	var v2151 int32
	_ = v2151
	var v2161 int32
	_ = v2161
	var v2164 int32
	_ = v2164
	var v2167 int32
	_ = v2167
	var v2170 int32
	_ = v2170
	var v2179 int32
	_ = v2179
	var v2182 int32
	_ = v2182
	var v2185 int32
	_ = v2185
	var v2188 int32
	_ = v2188
	var v2191 int32
	_ = v2191
	var v2194 int32
	_ = v2194
	var v2197 int32
	_ = v2197
	var v2200 int32
	_ = v2200
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	v11 = v6 + int32(-40)
	v13 = int32(40)
	v14 = l1 + v13
	v16 = l0 + v13
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v25^v26 < v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v454 = v6 + int32(-48)
	v456 = int32(48)
	v457 = l1 + v456
	v459 = l0 + v456
	v460 = int32(0)
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4)))
	if v468^v469 < v460 {
		goto L75
	} else {
		goto L76
	}
L2:
	;
	goto L7
L3:
	;
	goto L4
L4:
	;
	v141 = int32(2147483647)
	v142 = v26 & v141
	v144 = v25 & v141
	if v142 == v144 {
		goto L25
	} else {
		goto L26
	}
L5:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v134 + v119 + v136&int32(2147483647)
	goto L1
L7:
	;
	goto L8
L8:
	;
	v2161 = int32(44)
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v2161)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v2161)), 0, 4)))
	v115 = v111 + (v113 + v5)
	v119 = base.B2i32(base.Ui32(int32(999999999)) < base.Ui32(v115))
	if base.Ui32(int32(999999999)) < base.Ui32(v115) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v120 = v115 - int32(1000000000)
	goto L21
L20:
	;
	v120 = v115
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-36))), 0, 4))) = v120
	goto L5
L22:
	;
	goto L59
L23:
	;
	goto L1
L24:
	;
	goto L42
L25:
	;
	v2140 = int32(44)
	goto L28
L26:
	;
	goto L27
L27:
	;
	if base.Ui32(v144) < base.Ui32(v142) {
		goto L22
	} else {
		goto L39
	}
L28:
	;
	goto L30
L30:
	;
	v160 = l1 + v2140
	v162 = int32(1)
	v163 = l0 + v2140
	goto L31
L31:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	if v168 != v169 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L38
L33:
	;
	if base.Ui32(v168) <= base.Ui32(v169) {
		goto L24
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v172 = int32(4)
	v177 = v162 - int32(1)
	if v177 != 0 {
		v160 = v160 + v172
		v162 = v177
		v163 = v163 + v172
		goto L31
	} else {
		goto L37
	}
L36:
	;
	goto L22
L37:
	;
	goto L32
L38:
	;
	base.MemoryFill(m, v11, int32(0), int32(8))
	goto L1
L39:
	;
	goto L24
L40:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v299 - v284 - v301&int32(2147483647) ^ int32(-2147483648)
	goto L23
L42:
	;
	goto L43
L43:
	;
	v2179 = int32(44)
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v2179)), 0, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v2179)), 0, 4)))
	v280 = v279 + int32(0)
	v281 = v277 - v280
	v284 = base.B2i32(base.Ui32(v277) < base.Ui32(v280))
	if base.Ui32(v277) < base.Ui32(v280) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v285 = v281 + int32(1000000000)
	goto L56
L55:
	;
	v285 = v281
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-36))), 0, 4))) = v285
	goto L40
L57:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v434 - v419 - v436&int32(2147483647)
	goto L1
L59:
	;
	goto L60
L60:
	;
	v2182 = int32(44)
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v2182)), 0, 4)))
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v2182)), 0, 4)))
	v415 = v414 + int32(0)
	v416 = v412 - v415
	v419 = base.B2i32(base.Ui32(v412) < base.Ui32(v415))
	if base.Ui32(v412) < base.Ui32(v415) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v420 = v416 + int32(1000000000)
	goto L73
L72:
	;
	v420 = v416
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-36))), 0, 4))) = v420
	goto L57
L74:
	;
	v897 = v6 + int32(-56)
	v899 = int32(40)
	v900 = l3 + v899
	v902 = l2 + v899
	v903 = int32(0)
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 0, 4)))
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 0, 4)))
	if v911^v912 < v903 {
		goto L148
	} else {
		goto L149
	}
L75:
	;
	goto L80
L76:
	;
	goto L77
L77:
	;
	v584 = int32(2147483647)
	v585 = v469 & v584
	v587 = v468 & v584
	if v585 == v587 {
		goto L98
	} else {
		goto L99
	}
L78:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4)))
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4))) = v577 + v562 + v579&int32(2147483647)
	goto L74
L80:
	;
	goto L81
L81:
	;
	v2164 = int32(52)
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v2164)), 0, 4)))
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v2164)), 0, 4)))
	v558 = v554 + (v556 + v460)
	v562 = base.B2i32(base.Ui32(int32(999999999)) < base.Ui32(v558))
	if base.Ui32(int32(999999999)) < base.Ui32(v558) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v563 = v558 - int32(1000000000)
	goto L94
L93:
	;
	v563 = v558
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-44))), 0, 4))) = v563
	goto L78
L95:
	;
	goto L132
L96:
	;
	goto L74
L97:
	;
	goto L115
L98:
	;
	v2143 = int32(52)
	goto L101
L99:
	;
	goto L100
L100:
	;
	if base.Ui32(v587) < base.Ui32(v585) {
		goto L95
	} else {
		goto L112
	}
L101:
	;
	goto L103
L103:
	;
	v603 = l1 + v2143
	v605 = int32(1)
	v606 = l0 + v2143
	goto L104
L104:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 0, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 4)))
	if v611 != v612 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	goto L111
L106:
	;
	if base.Ui32(v611) <= base.Ui32(v612) {
		goto L97
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	v615 = int32(4)
	v620 = v605 - int32(1)
	if v620 != 0 {
		v603 = v603 + v615
		v605 = v620
		v606 = v606 + v615
		goto L104
	} else {
		goto L110
	}
L109:
	;
	goto L95
L110:
	;
	goto L105
L111:
	;
	base.MemoryFill(m, v454, int32(0), int32(8))
	goto L74
L112:
	;
	goto L97
L113:
	;
	v742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4))) = v742 - v727 - v744&int32(2147483647) ^ int32(-2147483648)
	goto L96
L115:
	;
	goto L116
L116:
	;
	v2185 = int32(52)
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v2185)), 0, 4)))
	v722 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v2185)), 0, 4)))
	v723 = v722 + int32(0)
	v724 = v720 - v723
	v727 = base.B2i32(base.Ui32(v720) < base.Ui32(v723))
	if base.Ui32(v720) < base.Ui32(v723) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v728 = v724 + int32(1000000000)
	goto L129
L128:
	;
	v728 = v724
	goto L129
L129:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-44))), 0, 4))) = v728
	goto L113
L130:
	;
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4)))
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4))) = v877 - v862 - v879&int32(2147483647)
	goto L74
L132:
	;
	goto L133
L133:
	;
	v2188 = int32(52)
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v2188)), 0, 4)))
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v2188)), 0, 4)))
	v858 = v857 + int32(0)
	v859 = v855 - v858
	v862 = base.B2i32(base.Ui32(v855) < base.Ui32(v858))
	if base.Ui32(v855) < base.Ui32(v858) {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v863 = v859 + int32(1000000000)
	goto L146
L145:
	;
	v863 = v859
	goto L146
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-44))), 0, 4))) = v863
	goto L130
L147:
	;
	v1340 = int32(48)
	v1341 = l3 + v1340
	v1343 = l2 + v1340
	v1344 = int32(0)
	v1352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1343)), 0, 4)))
	v1353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 0, 4)))
	if v1352^v1353 < v1344 {
		goto L221
	} else {
		goto L222
	}
L148:
	;
	goto L153
L149:
	;
	goto L150
L150:
	;
	v1027 = int32(2147483647)
	v1028 = v912 & v1027
	v1030 = v911 & v1027
	if v1028 == v1030 {
		goto L171
	} else {
		goto L172
	}
L151:
	;
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 0, 4)))
	v1022 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 0, 4))) = v1020 + v1005 + v1022&int32(2147483647)
	goto L147
L153:
	;
	goto L154
L154:
	;
	v2167 = int32(44)
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v2167)), 0, 4)))
	v999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v2167)), 0, 4)))
	v1001 = v997 + (v999 + v903)
	v1005 = base.B2i32(base.Ui32(int32(999999999)) < base.Ui32(v1001))
	if base.Ui32(int32(999999999)) < base.Ui32(v1001) {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v1006 = v1001 - int32(1000000000)
	goto L167
L166:
	;
	v1006 = v1001
	goto L167
L167:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-52))), 0, 4))) = v1006
	goto L151
L168:
	;
	goto L205
L169:
	;
	goto L147
L170:
	;
	goto L188
L171:
	;
	v2145 = int32(44)
	goto L174
L172:
	;
	goto L173
L173:
	;
	if base.Ui32(v1030) < base.Ui32(v1028) {
		goto L168
	} else {
		goto L185
	}
L174:
	;
	goto L176
L176:
	;
	v1046 = l3 + v2145
	v1048 = int32(1)
	v1049 = l2 + v2145
	goto L177
L177:
	;
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046)), 0, 4)))
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 0, 4)))
	if v1054 != v1055 {
		goto L179
	} else {
		goto L180
	}
L178:
	;
	goto L184
L179:
	;
	if base.Ui32(v1054) <= base.Ui32(v1055) {
		goto L170
	} else {
		goto L182
	}
L180:
	;
	goto L181
L181:
	;
	v1058 = int32(4)
	v1063 = v1048 - int32(1)
	if v1063 != 0 {
		v1046 = v1046 + v1058
		v1048 = v1063
		v1049 = v1049 + v1058
		goto L177
	} else {
		goto L183
	}
L182:
	;
	goto L168
L183:
	;
	goto L178
L184:
	;
	base.MemoryFill(m, v897, int32(0), int32(8))
	goto L147
L185:
	;
	goto L170
L186:
	;
	v1185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 0, 4)))
	v1187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 0, 4))) = v1185 - v1170 - v1187&int32(2147483647) ^ int32(-2147483648)
	goto L169
L188:
	;
	goto L189
L189:
	;
	v2191 = int32(44)
	v1163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v2191)), 0, 4)))
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v2191)), 0, 4)))
	v1166 = v1165 + int32(0)
	v1167 = v1163 - v1166
	v1170 = base.B2i32(base.Ui32(v1163) < base.Ui32(v1166))
	if base.Ui32(v1163) < base.Ui32(v1166) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v1171 = v1167 + int32(1000000000)
	goto L202
L201:
	;
	v1171 = v1167
	goto L202
L202:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-52))), 0, 4))) = v1171
	goto L186
L203:
	;
	v1320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 0, 4)))
	v1322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 0, 4))) = v1320 - v1305 - v1322&int32(2147483647)
	goto L147
L205:
	;
	goto L206
L206:
	;
	v2194 = int32(44)
	v1298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v2194)), 0, 4)))
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v2194)), 0, 4)))
	v1301 = v1300 + int32(0)
	v1302 = v1298 - v1301
	v1305 = base.B2i32(base.Ui32(v1298) < base.Ui32(v1301))
	if base.Ui32(v1298) < base.Ui32(v1301) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v1306 = v1302 + int32(1000000000)
	goto L219
L218:
	;
	v1306 = v1302
	goto L219
L219:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-52))), 0, 4))) = v1306
	goto L203
L220:
	;
	v1781 = v6 + int32(-16)
	v1783 = v6 + int32(-40)
	v1784 = int32(0)
	v1789, v1789__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1781, v1784, v1789, v1789__h)
	v1794 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1783)), 4, 4))))
	v1795 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))))
	v1796 = v1794 * v1795
	v1797 = int64(1000000000)
	v1798 = base.I64_div_u_s(v1796, v1797)
	v1801 = v1796 - v1798*v1797
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-4))), 0, 4))) = uint32(v1801)
	v1804 = v6 + int32(-8)
	v1805 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))))
	v1811 = v1794*(v1805&int64(2147483647)) + v1798&int64(4294967295)
	v1813 = base.I64_div_u_s(v1811, v1797)
	v1816 = v1811 - v1813*v1797
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1804)), 0, 4))) = uint32(v1816)
	v1818 = base.I32_wrap_i64(v1813)
	if v1818 == v1784 {
		goto L294
	} else {
		goto L295
	}
L221:
	;
	goto L226
L222:
	;
	goto L223
L223:
	;
	v1468 = int32(2147483647)
	v1469 = v1353 & v1468
	v1471 = v1352 & v1468
	if v1469 == v1471 {
		goto L244
	} else {
		goto L245
	}
L224:
	;
	v1461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 0, 4)))
	v1463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1343)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v1461 + v1446 + v1463&int32(2147483647)
	goto L220
L226:
	;
	goto L227
L227:
	;
	v2170 = int32(52)
	v1438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v2170)), 0, 4)))
	v1440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v2170)), 0, 4)))
	v1442 = v1438 + (v1440 + v1344)
	v1446 = base.B2i32(base.Ui32(int32(999999999)) < base.Ui32(v1442))
	if base.Ui32(int32(999999999)) < base.Ui32(v1442) {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	v1447 = v1442 - int32(1000000000)
	goto L240
L239:
	;
	v1447 = v1442
	goto L240
L240:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-60))), 0, 4))) = v1447
	goto L224
L241:
	;
	goto L278
L242:
	;
	goto L220
L243:
	;
	goto L261
L244:
	;
	v2151 = int32(52)
	goto L247
L245:
	;
	goto L246
L246:
	;
	if base.Ui32(v1471) < base.Ui32(v1469) {
		goto L241
	} else {
		goto L258
	}
L247:
	;
	goto L249
L249:
	;
	v1487 = l3 + v2151
	v1489 = int32(1)
	v1490 = l2 + v2151
	goto L250
L250:
	;
	v1495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1487)), 0, 4)))
	v1496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1490)), 0, 4)))
	if v1495 != v1496 {
		goto L252
	} else {
		goto L253
	}
L251:
	;
	goto L257
L252:
	;
	if base.Ui32(v1495) <= base.Ui32(v1496) {
		goto L243
	} else {
		goto L255
	}
L253:
	;
	goto L254
L254:
	;
	v1499 = int32(4)
	v1504 = v1489 - int32(1)
	if v1504 != 0 {
		v1487 = v1487 + v1499
		v1489 = v1504
		v1490 = v1490 + v1499
		goto L250
	} else {
		goto L256
	}
L255:
	;
	goto L241
L256:
	;
	goto L251
L257:
	;
	base.MemoryFill(m, v8, int32(0), int32(8))
	goto L220
L258:
	;
	goto L243
L259:
	;
	v1626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1343)), 0, 4)))
	v1628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v1626 - v1611 - v1628&int32(2147483647) ^ int32(-2147483648)
	goto L242
L261:
	;
	goto L262
L262:
	;
	v2197 = int32(52)
	v1604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v2197)), 0, 4)))
	v1606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v2197)), 0, 4)))
	v1607 = v1606 + int32(0)
	v1608 = v1604 - v1607
	v1611 = base.B2i32(base.Ui32(v1604) < base.Ui32(v1607))
	if base.Ui32(v1604) < base.Ui32(v1607) {
		goto L273
	} else {
		goto L274
	}
L273:
	;
	v1612 = v1608 + int32(1000000000)
	goto L275
L274:
	;
	v1612 = v1608
	goto L275
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-60))), 0, 4))) = v1612
	goto L259
L276:
	;
	v1761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1341)), 0, 4)))
	v1763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1343)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v1761 - v1746 - v1763&int32(2147483647)
	goto L220
L278:
	;
	goto L279
L279:
	;
	v2200 = int32(52)
	v1739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v2200)), 0, 4)))
	v1741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v2200)), 0, 4)))
	v1742 = v1741 + int32(0)
	v1743 = v1739 - v1742
	v1746 = base.B2i32(base.Ui32(v1739) < base.Ui32(v1742))
	if base.Ui32(v1739) < base.Ui32(v1742) {
		goto L290
	} else {
		goto L291
	}
L290:
	;
	v1747 = v1743 + int32(1000000000)
	goto L292
L291:
	;
	v1747 = v1743
	goto L292
L292:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-60))), 0, 4))) = v1747
	goto L276
L293:
	;
	v1943 = v6 + int32(-32)
	v1945 = v6 + int32(-48)
	v1947 = v6 + int32(-56)
	v1948 = int32(0)
	v1953, v1953__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1943, v1948, v1953, v1953__h)
	v1958 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1945)), 4, 4))))
	v1959 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1947)), 4, 4))))
	v1960 = v1958 * v1959
	v1961 = int64(1000000000)
	v1962 = base.I64_div_u_s(v1960, v1961)
	v1965 = v1960 - v1962*v1961
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-20))), 0, 4))) = uint32(v1965)
	v1968 = v6 + int32(-24)
	v1969 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1947)), 0, 4))))
	v1975 = v1958*(v1969&int64(2147483647)) + v1962&int64(4294967295)
	v1977 = base.I64_div_u_s(v1975, v1961)
	v1980 = v1975 - v1977*v1961
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1968)), 0, 4))) = uint32(v1980)
	v1982 = base.I32_wrap_i64(v1977)
	if v1982 == v1948 {
		goto L313
	} else {
		goto L314
	}
L294:
	;
	v1855 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1804)), 0, 4))))
	v1856 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1783)), 0, 4))))
	v1857 = int64(2147483647)
	v1858 = v1856 & v1857
	v1859 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))))
	v1861 = v1855 + v1858*v1859
	v1862 = int64(1000000000)
	v1863 = base.I64_div_u_s(v1861, v1862)
	v1866 = v1861 - v1863*v1862
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1804)), 0, 4))) = uint32(v1866)
	v1869 = v6 + int32(-12)
	v1870 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1869)), 0, 4))))
	v1871 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))))
	v1878 = v1870 + (v1871&v1857*v1858 + v1863&int64(4294967295))
	v1880 = base.I64_div_u_s(v1878, v1862)
	v1883 = v1878 - v1880*v1862
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1869)), 0, 4))) = uint32(v1883)
	v1885 = base.I32_wrap_i64(v1880)
	if v1885 == int32(0) {
		goto L300
	} else {
		goto L301
	}
L295:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-12))), 0, 4))) = v1818
	if base.Ui32(v1818) < base.Ui32(int32(1000000000)) {
		goto L294
	} else {
		goto L296
	}
L296:
	;
	v1829 = v1781
	v1831 = v1818
	goto L297
L297:
	;
	v1834 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1829+v1834)), 0, 4))) = v1831 - int32(1000000000)
	v1839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1829)), 0, 4)))
	v1841 = v1839 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1829)), 0, 4))) = v1841
	if base.Ui32(int32(999999999)) < base.Ui32(v1841) {
		v1829 = v1829 - v1834
		v1831 = v1841
		goto L297
	} else {
		goto L299
	}
L298:
	;
	goto L294
L299:
	;
	goto L298
L300:
	;
	v1924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1781)), 12, 4)))
	if v1924 != 0 {
		goto L307
	} else {
		goto L308
	}
L301:
	;
	v1888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1781)), 0, 4)))
	v1889 = v1888 + v1885
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1781)), 0, 4))) = v1889
	if base.Ui32(v1889) < base.Ui32(int32(1000000000)) {
		goto L300
	} else {
		goto L302
	}
L302:
	;
	v1898 = v1781 - int32(4)
	v1900 = v1889
	goto L303
L303:
	;
	v1903 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1898+v1903)), 0, 4))) = v1900 - int32(1000000000)
	v1908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1898)), 0, 4)))
	v1910 = v1908 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1898)), 0, 4))) = v1910
	if base.Ui32(int32(999999999)) < base.Ui32(v1910) {
		v1898 = v1898 - v1903
		v1900 = v1910
		goto L303
	} else {
		goto L305
	}
L304:
	;
	goto L300
L305:
	;
	goto L304
L306:
	;
	goto L293
L307:
	;
	v1934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1781)), 0, 4)))
	v1935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v1936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1783)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1781)), 0, 4))) = v1934 | (v1935^v1936)&int32(-2147483648)
	goto L306
L308:
	;
	v1927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-8))), 0, 4)))
	if v1927 != 0 {
		goto L307
	} else {
		goto L309
	}
L309:
	;
	v1930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-12))), 0, 4)))
	if v1930 != 0 {
		goto L307
	} else {
		goto L310
	}
L310:
	;
	v1931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1781)), 0, 4)))
	if v1931 == int32(0) {
		goto L306
	} else {
		goto L311
	}
L311:
	;
	goto L307
L312:
	;
	v2106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4)))
	v2107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4)))
	if v2106 != v2107 {
		v2119 = v2106
		v2120 = v2107
		goto L332
	} else {
		goto L333
	}
L313:
	;
	v2019 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1968)), 0, 4))))
	v2020 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1945)), 0, 4))))
	v2021 = int64(2147483647)
	v2022 = v2020 & v2021
	v2023 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1947)), 4, 4))))
	v2025 = v2019 + v2022*v2023
	v2026 = int64(1000000000)
	v2027 = base.I64_div_u_s(v2025, v2026)
	v2030 = v2025 - v2027*v2026
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1968)), 0, 4))) = uint32(v2030)
	v2033 = v6 + int32(-28)
	v2034 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2033)), 0, 4))))
	v2035 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1947)), 0, 4))))
	v2042 = v2034 + (v2035&v2021*v2022 + v2027&int64(4294967295))
	v2044 = base.I64_div_u_s(v2042, v2026)
	v2047 = v2042 - v2044*v2026
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2033)), 0, 4))) = uint32(v2047)
	v2049 = base.I32_wrap_i64(v2044)
	if v2049 == int32(0) {
		goto L319
	} else {
		goto L320
	}
L314:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-28))), 0, 4))) = v1982
	if base.Ui32(v1982) < base.Ui32(int32(1000000000)) {
		goto L313
	} else {
		goto L315
	}
L315:
	;
	v1993 = v1943
	v1995 = v1982
	goto L316
L316:
	;
	v1998 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993+v1998)), 0, 4))) = v1995 - int32(1000000000)
	v2003 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993)), 0, 4)))
	v2005 = v2003 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1993)), 0, 4))) = v2005
	if base.Ui32(int32(999999999)) < base.Ui32(v2005) {
		v1993 = v1993 - v1998
		v1995 = v2005
		goto L316
	} else {
		goto L318
	}
L317:
	;
	goto L313
L318:
	;
	goto L317
L319:
	;
	v2088 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1943)), 12, 4)))
	if v2088 != 0 {
		goto L326
	} else {
		goto L327
	}
L320:
	;
	v2052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1943)), 0, 4)))
	v2053 = v2052 + v2049
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1943)), 0, 4))) = v2053
	if base.Ui32(v2053) < base.Ui32(int32(1000000000)) {
		goto L319
	} else {
		goto L321
	}
L321:
	;
	v2062 = v1943 - int32(4)
	v2064 = v2053
	goto L322
L322:
	;
	v2067 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2062+v2067)), 0, 4))) = v2064 - int32(1000000000)
	v2072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2062)), 0, 4)))
	v2074 = v2072 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2062)), 0, 4))) = v2074
	if base.Ui32(int32(999999999)) < base.Ui32(v2074) {
		v2062 = v2062 - v2067
		v2064 = v2074
		goto L322
	} else {
		goto L324
	}
L323:
	;
	goto L319
L324:
	;
	goto L323
L325:
	;
	goto L312
L326:
	;
	v2098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1943)), 0, 4)))
	v2099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1947)), 0, 4)))
	v2100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1945)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1943)), 0, 4))) = v2098 | (v2099^v2100)&int32(-2147483648)
	goto L325
L327:
	;
	v2091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-24))), 0, 4)))
	if v2091 != 0 {
		goto L326
	} else {
		goto L328
	}
L328:
	;
	v2094 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(-28))), 0, 4)))
	if v2094 != 0 {
		goto L326
	} else {
		goto L329
	}
L329:
	;
	v2095 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1943)), 0, 4)))
	if v2095 == int32(0) {
		goto L325
	} else {
		goto L330
	}
L330:
	;
	goto L326
L331:
	;
	m.G0 = v8 - int32(-64)
	return v2133
L332:
	;
	if base.Ui32(v2120) < base.Ui32(v2119) {
		v2133 = v2106>>(uint(int32(31))%32) | int32(1)
		goto L331
	} else {
		goto L337
	}
L333:
	;
	v2109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4)))
	v2110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 4)))
	if v2109 != v2110 {
		v2119 = v2109
		v2120 = v2110
		goto L332
	} else {
		goto L334
	}
L334:
	;
	v2112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 4)))
	v2113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4)))
	if v2112 != v2113 {
		v2119 = v2112
		v2120 = v2113
		goto L332
	} else {
		goto L335
	}
L335:
	;
	v2116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 60, 4)))
	v2117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 4)))
	if v2116 == v2117 {
		v2133 = int32(0)
		goto L331
	} else {
		goto L336
	}
L336:
	;
	v2119 = v2116
	v2120 = v2117
	goto L332
L337:
	;
	if int32(0) <= v2107 {
		goto L338
	} else {
		goto L339
	}
L338:
	;
	v2130 = int32(-1)
	goto L340
L339:
	;
	v2130 = int32(1)
	goto L340
L340:
	;
	v2133 = v2130
	goto L331
}
func F__ZN19Gcalc_scan_iterator5resetEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = l0 + int32(56)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v2
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v17 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v20 = v17
	goto L7
L5:
	;
	v28 = v16
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v28
	v36 = v28 + int32(8)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v45 = v36
	goto L12
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	F_my_free(m, v20)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v28 = v26
	goto L6
L9:
	;
	return
L10:
	;
	if v23 != 0 {
		v20 = v23
		goto L7
	} else {
		goto L11
	}
L11:
	;
	goto L8
L12:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v49 = v45 + v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v49
	if base.Ui32(v49) < base.Ui32(v36+v37*(v38-int32(1))) {
		v45 = v49
		goto L12
	} else {
		goto L14
	}
L13:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4))) = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v36
	goto L3
L14:
	;
	goto L13
}
func F__ZN19Gcalc_scan_iteratorC2Em(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(104)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(8192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = l0 + int32(56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l0 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(78)
	return l0
}
