package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN7sp_head16execute_functionEP3THDPP4ItemjP5FieldPP11sp_rcontextP11Query_arena(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v279 int32
	_ = v279
	var v289 int32
	_ = v289
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v364, v364__h uint64
	_, _ = v364, v364__h
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v447 int32
	_ = v447
	var v455, v455__h uint64
	_, _ = v455, v455__h
	var v456 int32
	_ = v456
	var v462 int32
	_ = v462
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v558 int32
	_ = v558
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v572 int32
	_ = v572
	var v573 int64
	_ = v573
	var v579 int32
	_ = v579
	var v581 int64
	_ = v581
	var v586 int32
	_ = v586
	var v604 int64
	_ = v604
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v641 int32
	_ = v641
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v656 int32
	_ = v656
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v666 int32
	_ = v666
	var v674 int32
	_ = v674
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v694 int32
	_ = v694
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v704 int64
	_ = v704
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v749 int32
	_ = v749
	var v766 int32
	_ = v766
	var v767 int64
	_ = v767
	var v770 int32
	_ = v770
	var v773 int32
	_ = v773
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v792 int32
	_ = v792
	var v801 int32
	_ = v801
	var v809 int32
	_ = v809
	var v813 int32
	_ = v813
	var v817 int32
	_ = v817
	var v820 int64
	_ = v820
	var v838, v838__h uint64
	_, _ = v838, v838__h
	var v843 int32
	_ = v843
	var v845 int32
	_ = v845
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v857 int32
	_ = v857
	var v863 int32
	_ = v863
	var v869 int32
	_ = v869
	var v872 int32
	_ = v872
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v909 int32
	_ = v909
	var v916 int32
	_ = v916
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v929 int32
	_ = v929
	var v936 int32
	_ = v936
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v957 int32
	_ = v957
	var v959 int32
	_ = v959
	var v961 int32
	_ = v961
	var v963 int32
	_ = v963
	var v965 int32
	_ = v965
	var v994 int32
	_ = v994
	var v1009 int32
	_ = v1009
	var v1011 int32
	_ = v1011
	var v1017 int32
	_ = v1017
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1036 int32
	_ = v1036
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1044 int32
	_ = v1044
	var v1045 int32
	_ = v1045
	var v1048 int32
	_ = v1048
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1054 int32
	_ = v1054
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1069 int32
	_ = v1069
	var v1078 int32
	_ = v1078
	var v1080 int32
	_ = v1080
	var v1088 int32
	_ = v1088
	var v1097 int32
	_ = v1097
	var v1098 int64
	_ = v1098
	var v1101 int32
	_ = v1101
	var v1104 int32
	_ = v1104
	var v1106 int32
	_ = v1106
	var v1108 int32
	_ = v1108
	var v1116 int32
	_ = v1116
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1134 int32
	_ = v1134
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1141 int32
	_ = v1141
	var v1147 int32
	_ = v1147
	v8 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(720)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2328, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 64, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 64, 4)))
	if v26 == v8 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 600, 4))) = int32(18521900)
	v55 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 616, 4))) = v55
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 608, 8))) = int64(343597383760)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 620, 2))) = uint16(v55)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 604, 4))) = v19 + int32(624)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 580, 4))) = int32(16782440)
	goto L12
L2:
	;
	v51 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 60, 4)))
	v31 = v30
	v32 = v8
	v33 = v26
	goto L5
L5:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if v35 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v51 = v45
	goto L1
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
	v41 = v32 + base.B2i32(v38 != int32(0))
	v43 = v33 - int32(1)
	if v43 != 0 {
		v31 = v31 + int32(4)
		v32 = v41
		v33 = v43
		goto L5
	} else {
		goto L10
	}
L8:
	;
	v45 = v32
	goto L9
L9:
	;
	goto L6
L10:
	;
	v45 = v41
	goto L9
L11:
	;
	v1134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1125)), 620, 1))))
	if v1134 == int32(1) {
		goto L339
	} else {
		goto L340
	}
L12:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v66 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v1125 = v1066
	v1126 = v1067
	goto L11
L14:
	;
	v1097 = int32(m.ExcTag)
	v1098 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1088
	v1101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 620, 1))))
	if v1101 == int32(1) {
		goto L330
	} else {
		goto L331
	}
L15:
	;
	if base.B2i32(base.Ui32(l3) <= base.Ui32(v22))&base.B2i32(base.Ui32(v22-v51) <= base.Ui32(l3)) == int32(0) {
		goto L29
	} else {
		goto L30
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 4))) = v19 + int32(56)
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 2556, 1))))
	if v76 != 0 {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v77 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 2556, 1))) = uint8(v77)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v79 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v95 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 2556, 1))) = uint8(v95)
	v1125 = v19
	v1126 = int32(1)
	goto L11
L19:
	;
	if v79&int32(1) != 0 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4))) = int32(0)
	v91 = F__ZN7sp_head17execute_procedureEP3THDP4ListI4ItemE(m, v66, l1, v19+int32(56))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		v1088 = v19
		goto L14
	} else {
		goto L27
	}
L22:
	;
	v84 = int32(8533334)
	goto L24
L23:
	;
	v84 = int32(8550935)
	goto L24
L24:
	;
	v85 = F__ZN7sp_head26is_not_allowed_in_functionEPKc(m, v66, v84)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		v1088 = v19
		goto L14
	} else {
		goto L25
	}
L25:
	;
	if v85 != 0 {
		goto L18
	} else {
		goto L26
	}
L26:
	;
	goto L21
L27:
	;
	if v91 == int32(0) {
		goto L15
	} else {
		goto L28
	}
L28:
	;
	goto L18
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 4))) = int32(16437196)
	v107 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 1))) = uint8(v107)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 572, 4))) = l0 + int32(20)
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v112 != 0 {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	goto L31
L31:
	;
	goto L46
L32:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2328, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 8, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4))) = v132
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(8752381)
	F_my_error(m, int32(1318), int32(0), v19)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		v1088 = v19
		goto L14
	} else {
		goto L37
	}
L33:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 8))) = base.I64_rotl(v114, int64(32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = int32(46)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v112
	v123 = v19 + int32(60)
	v128 = F_my_snprintf(m, v123, int32(512), int32(8505069), v19+int32(16))
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		v1088 = v19
		goto L14
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v132 = v130
	goto L32
L36:
	;
	v132 = v123
	goto L32
L37:
	;
	v1125 = v19
	v1126 = int32(1)
	goto L11
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4))) = v52
	if v1069 == int32(0) {
		v1125 = v1066
		v1126 = v1067
		goto L11
	} else {
		goto L326
	}
L39:
	;
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	if v1036 == int32(2) {
		v1066 = v19
		v1067 = v1028
		v1069 = v1030
		goto L38
	} else {
		goto L320
	}
L40:
	;
	v1017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	if v1017 == int32(0) {
		v1066 = v19
		v1067 = v1009
		v1069 = v1011
		goto L38
	} else {
		goto L319
	}
L41:
	;
	v1009 = int32(1)
	v1011 = v994
	goto L40
L42:
	;
	v994 = int32(0)
	goto L41
L43:
	;
	v954 = v19 + int32(580)
	v955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4))) = v955
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v957
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 12, 4))) = v959
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v961
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v963
	v965 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v965
	goto L318
L44:
	;
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v892 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 6, 1))))
	if v892 != int32(1) {
		v1028 = int32(0)
		v1029 = v891
		v1030 = v605
		goto L39
	} else {
		goto L308
	}
L45:
	;
	v786 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10016, 1))) = uint8(v786)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10372, 4))) = v786
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10020, 4)))
	if v792 != 0 {
		goto L281
	} else {
		goto L282
	}
L46:
	;
	goto L49
L48:
	;
	v766 = int32(m.ExcTag)
	v767 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	v770 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 76, 1))))
	if v770 == int32(1) {
		goto L273
	} else {
		goto L274
	}
L49:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	if v145 == int32(0) {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v749 = m.ExcPending
	if v749 != 0 {
		goto L48
	} else {
		goto L272
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	goto L43
L53:
	;
	goto L56
L54:
	;
	goto L55
L55:
	;
	v279 = v19 + int32(604)
	v289 = int32(0)
	goto L95
L56:
	;
	v149 = v19 + int32(580)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 8, 4))) = v150
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4))) = v152
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 12, 4))) = v154
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v156
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v158
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v160
	goto L59
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 64, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 4))) = v19 + int32(56)
	goto L60
L59:
	;
	goto L57
L60:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2328, 4)))
	v172 = F__ZNK11sp_pcontext26retrieve_field_definitionsEP3THDP4ListI16Spvar_definitionE(m, v169, l1, v19+int32(56))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	if v172 != 0 {
		goto L52
	} else {
		goto L64
	}
L62:
	;
	v1088 = v19
	goto L14
L63:
	;
	goto L61
L64:
	;
	goto L65
L65:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(56))), 0, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4)))
	if v177 == int32(0) {
		v228 = v8
		goto L68
	} else {
		goto L69
	}
L66:
	;
	if v228 != 0 {
		goto L52
	} else {
		goto L77
	}
L67:
	;
	v1088 = v19
	goto L14
L68:
	;
	goto L66
L69:
	;
	if l3 == int32(0) {
		v228 = v8
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v191 = l2
	v192 = int32(1)
	v194 = v177
	v197 = v176
	goto L71
L71:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 180, 4)))
	v203 = m.T0[v202].(func(*base.Module, int32, int32, int32) int32)(m, v199, v194, v200)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L67
	} else {
		goto L73
	}
L72:
	;
	v228 = v203
	goto L68
L73:
	;
	if v203 != 0 {
		v228 = v203
		goto L68
	} else {
		goto L74
	}
L74:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4)))
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 4, 4)))
	if v206 == int32(0) {
		v228 = v203
		goto L68
	} else {
		goto L75
	}
L75:
	;
	if base.B2i32(base.Ui32(l3) <= base.Ui32(v192)) == int32(0) {
		v191 = v191 + int32(4)
		v192 = v192 + int32(1)
		v194 = v206
		v197 = v205
		goto L71
	} else {
		goto L76
	}
L76:
	;
	goto L72
L77:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
	if v232&int32(32) != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	goto L81
L79:
	;
	goto L80
L80:
	;
	goto L86
L81:
	;
	v237 = F__ZN19Row_definition_list17resolve_type_refsEP3THD(m, v19+int32(56), l1)
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	if v237 != 0 {
		goto L52
	} else {
		goto L85
	}
L83:
	;
	v1088 = v19
	goto L14
L84:
	;
	goto L82
L85:
	;
	goto L80
L86:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2328, 4)))
	v243 = F__ZN11sp_rcontext6createEP3THDP7sp_headPK11sp_pcontextP5FieldR19Row_definition_list(m, l1, l0, v240, l4, v19+int32(56))
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v243
	if v243 == int32(0) {
		goto L43
	} else {
		goto L90
	}
L88:
	;
	v1088 = v19
	goto L14
L89:
	;
	goto L87
L90:
	;
	goto L91
L91:
	;
	v249 = v19 + int32(580)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4))) = v250
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v252
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 12, 4))) = v254
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v256
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v258
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v260
	goto L94
L92:
	;
	goto L55
L94:
	;
	goto L92
L95:
	;
	if base.Ui32(v289) < base.Ui32(l3) {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 116, 4))) = v289
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v311 == int32(1) {
		goto L106
	} else {
		goto L107
	}
L97:
	;
	goto L100
L98:
	;
	goto L99
L99:
	;
	goto L96
L100:
	;
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v289<<(uint(int32(2))%32))), 0, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v304 = F__ZN7sp_head16bind_input_paramEP3THDP4ItemjP11sp_rcontextS5_b(m, l0, l1, v301, v289, v52, v302, int32(1))
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	if v304 != 0 {
		goto L42
	} else {
		goto L104
	}
L102:
	;
	v1088 = v19
	goto L14
L103:
	;
	goto L101
L104:
	;
	v289 = v289 + int32(1)
	goto L95
L105:
	;
	goto L218
L106:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4))) = v586
	v604 = int64(0)
	v605 = int32(0)
	goto L105
L107:
	;
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1906, 1))))
	if v314&int32(4) == int32(0) {
		goto L106
	} else {
		goto L108
	}
L108:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9620, 4)))
	if v319 == int32(2) {
		goto L106
	} else {
		goto L109
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 608, 4))) = int32(0)
	goto L110
L110:
	;
	v328 = F__ZN6String6appendEPKcm(m, v19+int32(600), int32(8927028), int32(7))
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	goto L114
L112:
	;
	v1088 = v19
	goto L14
L113:
	;
	goto L111
L114:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v334 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, v19+int32(600), v332, v333)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	v336 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 1))) = uint8(v336)
	goto L118
L116:
	;
	v1088 = v19
	goto L14
L117:
	;
	goto L115
L118:
	;
	v343 = F__ZN6String6appendEPKcm(m, v19+int32(600), v19+int32(56), int32(1))
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	goto L122
L120:
	;
	v1088 = v19
	goto L14
L121:
	;
	goto L119
L122:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v349 = F__Z17append_identifierP3THDP6StringPKcm(m, l1, v19+int32(600), v347, v348)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	v351 = int32(40)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 1))) = uint8(v351)
	goto L126
L124:
	;
	v1088 = v19
	goto L14
L125:
	;
	goto L123
L126:
	;
	v358 = F__ZN6String6appendEPKcm(m, v19+int32(600), v19+int32(56), int32(1))
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	if l3 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	v1088 = v19
	goto L14
L129:
	;
	goto L127
L130:
	;
	v558 = int32(41)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 1))) = uint8(v558)
	goto L210
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 4))) = int32(18521900)
	v364, v364__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v19, int32(60), v364, v364__h)
	v367 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 76, 2))) = uint16(v367)
	goto L132
L132:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 24, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 92, 4)))
	v374 = m.T0[v373].(func(*base.Module, int32) int32)(m, v371)
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	goto L136
L134:
	;
	goto L48
L135:
	;
	goto L133
L136:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 488, 4)))
	v380 = m.T0[v379].(func(*base.Module, int32, int32, int32, int32) int32)(m, v374, l1, v371, v19+int32(56))
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	if v380 != 0 {
		goto L141
	} else {
		goto L142
	}
L138:
	;
	goto L48
L139:
	;
	goto L137
L140:
	;
	v426 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 76, 1))))
	if v426 == int32(1) {
		goto L163
	} else {
		goto L164
	}
L141:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 8, 4)))
	if v382 == int32(0) {
		goto L140
	} else {
		goto L144
	}
L142:
	;
	goto L143
L143:
	;
	goto L159
L144:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 4, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 608, 4)))
	v387 = v386 + v382
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 612, 4)))
	if base.Ui32(v388) <= base.Ui32(v387) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 616, 4)))
	if base.Ui32(v390) <= base.Ui32(int32(4095)) {
		goto L148
	} else {
		goto L149
	}
L146:
	;
	goto L147
L147:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 604, 4)))
	v405 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403+v387)), 0, 1))) = uint8(v405)
	if v382 != 0 {
		goto L156
	} else {
		goto L157
	}
L148:
	;
	v396 = v390<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 616, 4))) = v396
	v398 = v396
	goto L150
L149:
	;
	v398 = v390
	goto L150
L150:
	;
	goto L151
L151:
	;
	v400 = F__ZN13Binary_string11realloc_rawEm(m, v279, v387+v398)
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	if v400 != 0 {
		goto L140
	} else {
		goto L155
	}
L153:
	;
	goto L48
L154:
	;
	goto L152
L155:
	;
	goto L147
L156:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 604, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 608, 4)))
	base.MemoryCopy(m, v407+v408, v385, v382)
	goto L158
L157:
	;
	goto L158
L158:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 608, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 608, 4))) = v411 + v382
	goto L140
L159:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16786552, 0, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16786556, 0, 4)))
	v420 = F__ZN6String6appendEPKcm(m, v19+int32(600), v417, v419)
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	goto L140
L161:
	;
	goto L48
L162:
	;
	goto L160
L163:
	;
	v429 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 76, 1))) = uint8(v429)
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 4)))
	F_my_free(m, v431)
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L51
	} else {
		goto L166
	}
L164:
	;
	goto L165
L165:
	;
	if l3 == int32(1) {
		goto L130
	} else {
		goto L167
	}
L166:
	;
	goto L165
L167:
	;
	v437 = v19 + int32(60)
	v447 = int32(1)
	goto L168
L168:
	;
	v455, v455__h = 0x0, 0x0
	v456 = int32(0)
	base.Simd_p_v128_store(m, v437, v456, v455, v455__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 16, 2))) = uint16(v456)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 4))) = int32(18521900)
	v462 = int32(44)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 719, 1))) = uint8(v462)
	goto L170
L169:
	;
	goto L130
L170:
	;
	v469 = F__ZN6String6appendEPKcm(m, v19+int32(600), v19+int32(719), int32(1))
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L172
	} else {
		goto L173
	}
L171:
	;
	goto L174
L172:
	;
	goto L48
L173:
	;
	goto L171
L174:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 24, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+v447<<(uint(int32(2))%32))), 0, 4)))
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 92, 4)))
	v479 = m.T0[v478].(func(*base.Module, int32) int32)(m, v476)
	mBase = m.M
	v480 = m.ExcPending
	if v480 != 0 {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	goto L178
L176:
	;
	goto L48
L177:
	;
	goto L175
L178:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 488, 4)))
	v485 = m.T0[v484].(func(*base.Module, int32, int32, int32, int32) int32)(m, v479, l1, v476, v19+int32(56))
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	if v485 != 0 {
		goto L183
	} else {
		goto L184
	}
L180:
	;
	goto L48
L181:
	;
	goto L179
L182:
	;
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 76, 1))))
	if v531 == int32(1) {
		goto L205
	} else {
		goto L206
	}
L183:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 8, 4)))
	if v487 == int32(0) {
		goto L182
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	goto L201
L186:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v485)), 4, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 608, 4)))
	v492 = v491 + v487
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 612, 4)))
	if base.Ui32(v493) <= base.Ui32(v492) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 616, 4)))
	if base.Ui32(v495) <= base.Ui32(int32(4095)) {
		goto L190
	} else {
		goto L191
	}
L188:
	;
	goto L189
L189:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 604, 4)))
	v510 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508+v492)), 0, 1))) = uint8(v510)
	if v487 != 0 {
		goto L198
	} else {
		goto L199
	}
L190:
	;
	v501 = v495<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 616, 4))) = v501
	v503 = v501
	goto L192
L191:
	;
	v503 = v495
	goto L192
L192:
	;
	goto L193
L193:
	;
	v505 = F__ZN13Binary_string11realloc_rawEm(m, v279, v492+v503)
	mBase = m.M
	v506 = m.ExcPending
	if v506 != 0 {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	if v505 != 0 {
		goto L182
	} else {
		goto L197
	}
L195:
	;
	goto L48
L196:
	;
	goto L194
L197:
	;
	goto L189
L198:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 604, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 608, 4)))
	base.MemoryCopy(m, v512+v513, v490, v487)
	goto L200
L199:
	;
	goto L200
L200:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 608, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 608, 4))) = v516 + v487
	goto L182
L201:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16786552, 0, 4)))
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16786556, 0, 4)))
	v525 = F__ZN6String6appendEPKcm(m, v19+int32(600), v522, v524)
	mBase = m.M
	v526 = m.ExcPending
	if v526 != 0 {
		goto L203
	} else {
		goto L204
	}
L202:
	;
	goto L182
L203:
	;
	goto L48
L204:
	;
	goto L202
L205:
	;
	v534 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 76, 1))) = uint8(v534)
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 4)))
	F_my_free(m, v536)
	mBase = m.M
	v538 = m.ExcPending
	if v538 != 0 {
		goto L51
	} else {
		goto L208
	}
L206:
	;
	goto L207
L207:
	;
	v540 = v447 + int32(1)
	if v540 != l3 {
		v447 = v540
		goto L168
	} else {
		goto L209
	}
L208:
	;
	goto L207
L209:
	;
	goto L169
L210:
	;
	v565 = F__ZN6String6appendEPKcm(m, v19+int32(600), v19+int32(56), int32(1))
	mBase = m.M
	v566 = m.ExcPending
	if v566 != 0 {
		goto L212
	} else {
		goto L213
	}
L211:
	;
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10372, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4))) = v567
	goto L214
L212:
	;
	v1088 = v19
	goto L14
L213:
	;
	goto L211
L214:
	;
	v572 = int32(0)
	v573 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27398144), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10552, 8))) = v573 + int64(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10546, 1))) = uint8(v572)
	v579 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10544, 2))) = uint16(v579)
	goto L217
L215:
	;
	v581 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8))) = v581 & int64(-262145)
	v604 = v581
	v605 = int32(1)
	goto L105
L217:
	;
	goto L215
L218:
	;
	F__Z47opt_trace_disable_if_no_stored_proc_func_accessP3THDP7sp_head(m, l1, l0)
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		goto L220
	} else {
		goto L221
	}
L219:
	;
	goto L222
L220:
	;
	v1088 = v19
	goto L14
L221:
	;
	goto L219
L222:
	;
	v609 = v19 + int32(580)
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 8, 4))) = v610
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 4, 4))) = v612
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 12, 4))) = v614
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v616
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v618
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v620
	goto L225
L223:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9968, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9968, 4))) = int32(0)
	goto L226
L225:
	;
	goto L223
L226:
	;
	v626 = F__ZN7sp_head7executeEP3THDb(m, l0, l1, int32(1))
	mBase = m.M
	v627 = m.ExcPending
	if v627 != 0 {
		goto L228
	} else {
		goto L229
	}
L227:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9968, 4))) = v622
	goto L230
L228:
	;
	v1088 = v19
	goto L14
L229:
	;
	goto L227
L230:
	;
	v630 = v19 + int32(580)
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4))) = v631
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4))) = v633
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 12, 4))) = v635
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v637
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v639
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v630)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v641
	goto L233
L231:
	;
	if v605 == int32(0) {
		goto L234
	} else {
		goto L235
	}
L233:
	;
	goto L231
L234:
	;
	if v626 != 0 {
		v994 = v605
		goto L41
	} else {
		goto L271
	}
L235:
	;
	goto L236
L236:
	;
	v645 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10544, 1))) = uint8(v645)
	goto L239
L237:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8))) = v604
	v648 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10545, 1))))
	if v648 != int32(1) {
		goto L234
	} else {
		goto L240
	}
L239:
	;
	goto L237
L240:
	;
	goto L241
L241:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	v652 = int32(0)
	if base.B2i32(v651 == v652) == v652 {
		goto L247
	} else {
		goto L248
	}
L242:
	;
	goto L256
L244:
	;
	goto L242
L245:
	;
	v680 = v677
	goto L244
L246:
	;
	v675 = F__ZN3THD12killed_errnoEv(m, l1)
	mBase = m.M
	v677 = v675
	goto L245
L247:
	;
	v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10404, 4)))
	if v656&int32(-2) != int32(2) {
		goto L246
	} else {
		goto L250
	}
L248:
	;
	goto L249
L249:
	;
	v661 = int32(0)
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 556, 4)))
	if v663 != int32(5) {
		v677 = v661
		goto L245
	} else {
		goto L251
	}
L250:
	;
	goto L249
L251:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 8, 4)))
	if v666 == int32(0) {
		v677 = v661
		goto L245
	} else {
		goto L252
	}
L252:
	;
	__sv1, __sv1__h = base.Simd_p_fx133(m, v666, 0x5250000041d, 0x787000004a0)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v674 = int32(0)
	goto L255
L254:
	;
	v674 = v666
	goto L255
L255:
	;
	v680 = v674
	goto L244
L256:
	;
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 604, 4)))
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 608, 4)))
	v685 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10546, 1))))
	v686 = int32(0)
	v688 = F__ZN15Query_log_eventC2EP3THDPKcmbbbi(m, v19+int32(56), l1, v683, v684, v685, v686, v686, v680)
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L258
	} else {
		goto L259
	}
L257:
	;
	goto L260
L258:
	;
	v1088 = v19
	goto L14
L259:
	;
	goto L257
L260:
	;
	v690 = F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc(m, v688)
	mBase = m.M
	v691 = m.ExcPending
	if v691 != 0 {
		goto L262
	} else {
		goto L263
	}
L262:
	;
	v703 = int32(m.ExcTag)
	v704 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v19
	v707 = F__ZN15Query_log_eventD2Ev(m, v688)
	mBase = m.M
	v708 = m.ExcPending
	if v708 != 0 {
		goto L51
	} else {
		goto L267
	}
L263:
	;
	if v690 == int32(0) {
		v785 = v626
		goto L45
	} else {
		goto L264
	}
L264:
	;
	v694 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10546, 1))))
	if v694 != int32(1) {
		v785 = v626
		goto L45
	} else {
		goto L265
	}
L265:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l1, int32(1), int32(1105), int32(8597401))
	mBase = m.M
	v701 = m.ExcPending
	if v701 != 0 {
		goto L262
	} else {
		goto L266
	}
L266:
	;
	v785 = int32(1)
	goto L45
L267:
	;
	goto L268
L268:
	;
	{
		m.ExcTag = uint32(v703)
		m.ExcVals[0] = uint64(v704)
		m.ExcPending = 1
	}
	goto L270
L270:
	;
	v1088 = v19
	goto L14
L271:
	;
	goto L44
L272:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L273:
	;
	v773 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 76, 1))) = uint8(v773)
	goto L276
L274:
	;
	goto L275
L275:
	;
	{
		m.ExcTag = uint32(v766)
		m.ExcVals[0] = uint64(v767)
		m.ExcPending = 1
	}
	v1088 = v19
	goto L14
L276:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 60, 4)))
	F_my_free(m, v775)
	mBase = m.M
	v777 = m.ExcPending
	if v777 != 0 {
		goto L278
	} else {
		goto L279
	}
L277:
	;
	goto L275
L278:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v783 = m.ExcPending
	if v783 != 0 {
		v1088 = v19
		goto L14
	} else {
		goto L280
	}
L279:
	;
	goto L277
L280:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L281:
	;
	v801 = v792
	goto L284
L282:
	;
	goto L283
L283:
	;
	v838, v838__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l1+int32(10020), int32(0), v838, v838__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4))) = int32(16754308)
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 72, 4)))
	if v843 != 0 {
		goto L291
	} else {
		goto L292
	}
L284:
	;
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 24, 4)))
	if v801 == int32(0) {
		goto L287
	} else {
		goto L288
	}
L285:
	;
	goto L283
L286:
	;
	if v809 != 0 {
		v801 = v809
		goto L284
	} else {
		goto L290
	}
L287:
	;
	F_dlfree(m, v801)
	mBase = m.M
	goto L286
L288:
	;
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v813 == int32(0) {
		goto L287
	} else {
		goto L289
	}
L289:
	;
	v817 = F_malloc_usable_size(m, v801)
	mBase = m.M
	v820 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v817))
	goto L287
L290:
	;
	goto L285
L291:
	;
	goto L294
L292:
	;
	goto L293
L293:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4))) = int32(16752116)
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 16, 4)))
	if v854 == int32(0) {
		goto L299
	} else {
		goto L300
	}
L294:
	;
	F_my_free(m, v843)
	mBase = m.M
	v845 = m.ExcPending
	if v845 != 0 {
		goto L296
	} else {
		goto L297
	}
L295:
	;
	goto L293
L296:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v851 = m.ExcPending
	if v851 != 0 {
		v1088 = v19
		goto L14
	} else {
		goto L298
	}
L297:
	;
	goto L295
L298:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L299:
	;
	if v785 == int32(0) {
		goto L44
	} else {
		goto L307
	}
L300:
	;
	v857 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 42, 1))))
	if v857&int32(1) == int32(0) {
		goto L299
	} else {
		goto L301
	}
L301:
	;
	goto L302
L302:
	;
	F_my_free(m, v854)
	mBase = m.M
	v863 = m.ExcPending
	if v863 != 0 {
		goto L304
	} else {
		goto L305
	}
L303:
	;
	goto L299
L304:
	;
	m.ExcPending = 0
	m.G0 = v19
	F__ZSt9terminatev(m)
	mBase = m.M
	v869 = m.ExcPending
	if v869 != 0 {
		v1088 = v19
		goto L14
	} else {
		goto L306
	}
L305:
	;
	goto L303
L306:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L307:
	;
	v872 = int32(1)
	v1009 = v872
	v1011 = v872
	goto L40
L308:
	;
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v896 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v895)), 36, 1))))
	if v896 == int32(1) {
		goto L309
	} else {
		goto L310
	}
L309:
	;
	v909 = int32(0)
	goto L312
L310:
	;
	goto L311
L311:
	;
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 4))) = v929
	F_my_error(m, int32(1321), int32(0), v19+int32(48))
	mBase = m.M
	v936 = m.ExcPending
	if v936 != 0 {
		v1088 = v19
		goto L14
	} else {
		goto L317
	}
L312:
	;
	v916 = base.B2i32(base.Ui32(v909) < base.Ui32(l3))
	if base.Ui32(l3) <= base.Ui32(v909) {
		v1009 = v916
		v1011 = v605
		goto L40
	} else {
		goto L314
	}
L313:
	;
	v1009 = v916
	v1011 = v605
	goto L40
L314:
	;
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v909<<(uint(int32(2))%32))), 0, 4)))
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v923 = F__ZN7sp_head17bind_output_paramEP3THDP4ItemjP11sp_rcontextS5_(m, l0, l1, v921, v909, v52, v922)
	mBase = m.M
	v924 = m.ExcPending
	if v924 != 0 {
		v1088 = v19
		goto L14
	} else {
		goto L315
	}
L315:
	;
	if v923 == int32(0) {
		v909 = v909 + int32(1)
		goto L312
	} else {
		goto L316
	}
L316:
	;
	goto L313
L317:
	;
	v994 = v605
	goto L41
L318:
	;
	goto L42
L319:
	;
	v1028 = v1009
	v1029 = v1017
	v1030 = v1011
	goto L39
L320:
	;
	v1039 = int32(0)
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 16, 4)))
	v1041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 228, 4)))
	if v1041 == v1039 {
		v1054 = v1039
		goto L321
	} else {
		goto L322
	}
L321:
	;
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 28, 4)))
	F__ZN11sp_rcontext18expr_event_handlerEP3THD12expr_event_tjj(m, v1029, l1, v1054, v1056)
	mBase = m.M
	v1058 = m.ExcPending
	if v1058 != 0 {
		v1088 = v19
		goto L14
	} else {
		goto L325
	}
L322:
	;
	v1044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 224, 4)))
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1044)), 0, 4)))
	if v1045 == int32(0) {
		v1054 = v1039
		goto L321
	} else {
		goto L323
	}
L323:
	;
	v1048 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 252, 4)))
	if v1048 != int32(2) {
		v1054 = v1039
		goto L321
	} else {
		goto L324
	}
L324:
	;
	v1051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 64, 4)))
	v1052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 44, 4)))
	v1054 = v1051 + v1052
	goto L321
L325:
	;
	v1066 = v19
	v1067 = v1028
	v1069 = v1030
	goto L38
L326:
	;
	if v52 != 0 {
		v1125 = v1066
		v1126 = v1067
		goto L11
	} else {
		goto L327
	}
L327:
	;
	v1078 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10544, 1))))
	if v1078 != 0 {
		v1125 = v1066
		v1126 = v1067
		goto L11
	} else {
		goto L328
	}
L328:
	;
	F__ZN3THD21issue_unsafe_warningsEv(m, l1)
	mBase = m.M
	v1080 = m.ExcPending
	if v1080 != 0 {
		v1088 = v1066
		goto L14
	} else {
		goto L329
	}
L329:
	;
	goto L13
L330:
	;
	v1104 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 620, 1))) = uint8(v1104)
	goto L333
L331:
	;
	goto L332
L332:
	;
	{
		m.ExcTag = uint32(v1097)
		m.ExcVals[0] = uint64(v1098)
		m.ExcPending = 1
	}
	goto L337
L333:
	;
	v1106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 604, 4)))
	F_my_free(m, v1106)
	mBase = m.M
	v1108 = m.ExcPending
	if v1108 != 0 {
		goto L335
	} else {
		goto L336
	}
L334:
	;
	goto L332
L335:
	;
	m.ExcPending = 0
	m.G0 = v1088
	F__ZSt9terminatev(m)
	mBase = m.M
	v1116 = m.ExcPending
	if v1116 != 0 {
		goto L337
	} else {
		goto L338
	}
L336:
	;
	goto L334
L337:
	;
	return int32(0)
L338:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L339:
	;
	v1137 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1125)), 620, 1))) = uint8(v1137)
	goto L342
L340:
	;
	goto L341
L341:
	;
	m.G0 = v1125 + int32(720)
	return v1126
L342:
	;
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1125)), 604, 4)))
	F_my_free(m, v1139)
	mBase = m.M
	v1141 = m.ExcPending
	if v1141 != 0 {
		goto L344
	} else {
		goto L345
	}
L343:
	;
	goto L341
L344:
	;
	m.ExcPending = 0
	m.G0 = v1125
	F__ZSt9terminatev(m)
	mBase = m.M
	v1147 = m.ExcPending
	if v1147 != 0 {
		goto L337
	} else {
		goto L346
	}
L345:
	;
	goto L343
L346:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN7sp_head17execute_procedureEP3THDP4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v107 int32
	_ = v107
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v444 int64
	_ = v444
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int64
	_ = v472
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v539 int32
	_ = v539
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v576 int32
	_ = v576
	var v580 int32
	_ = v580
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v605 int32
	_ = v605
	v4 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(576)
	m.G0 = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2328, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4)))
	if v25 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7456, 8)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v50 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 60, 4)))
	v30 = v29
	v31 = v4
	v32 = v25
	goto L5
L5:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v34 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v50 = v44
	goto L1
L7:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	v40 = v31 + base.B2i32(v37 != int32(0))
	v42 = v32 - int32(1)
	if v42 != 0 {
		v30 = v30 + int32(4)
		v31 = v40
		v32 = v42
		goto L5
	} else {
		goto L10
	}
L8:
	;
	v44 = v31
	goto L9
L9:
	;
	goto L6
L10:
	;
	v44 = v40
	goto L9
L11:
	;
	return int32(0)
L12:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v58 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	m.G0 = v18 + int32(576)
	return v605
L14:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.B2i32(base.Ui32(v21-v50) <= base.Ui32(v91))&base.B2i32(base.Ui32(v91) <= base.Ui32(v21)) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4))) = v18 + int32(44)
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 2556, 1))))
	if v68 != 0 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v69 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 2556, 1))) = uint8(v69)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v71 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v87 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 2556, 1))) = uint8(v87)
	v605 = int32(1)
	goto L13
L18:
	;
	if v71&int32(1) != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4))) = int32(0)
	v83 = F__ZN7sp_head17execute_procedureEP3THDP4ListI4ItemE(m, v58, l1, v18+int32(44))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L11
	} else {
		goto L26
	}
L21:
	;
	v76 = int32(8533334)
	goto L23
L22:
	;
	v76 = int32(8550935)
	goto L23
L23:
	;
	v77 = F__ZN7sp_head26is_not_allowed_in_functionEPKc(m, v58, v76)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L11
	} else {
		goto L24
	}
L24:
	;
	if v77 != 0 {
		goto L17
	} else {
		goto L25
	}
L25:
	;
	goto L20
L26:
	;
	if v83 == int32(0) {
		goto L14
	} else {
		goto L27
	}
L27:
	;
	goto L17
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = int32(16437196)
	v100 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 1))) = uint8(v100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 560, 4))) = l0 + int32(20)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v105 != 0 {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	goto L30
L30:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	if v138 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v126
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = int32(8775622)
	F_my_error(m, int32(1318), int32(0), v18)
	mBase = m.M
	v136 = m.ExcPending
	if v136 != 0 {
		goto L11
	} else {
		goto L36
	}
L32:
	;
	v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 8)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4))) = v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4))) = int32(46)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v105
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 8))) = base.I64_rotl(v106, int64(32))
	v116 = v18 + int32(48)
	v121 = F_my_snprintf(m, v116, int32(512), int32(8505069), v18+int32(16))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L11
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v125 = v124
	v126 = v91
	goto L31
L35:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v125 = v116
	v126 = v123
	goto L31
L36:
	;
	v605 = int32(1)
	goto L13
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4))) = int32(0)
	v146 = v18 + int32(44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4))) = v146
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2328, 4)))
	v151 = F__ZNK11sp_pcontext26retrieve_field_definitionsEP3THDP4ListI16Spvar_definitionE(m, v148, l1, v146)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L11
	} else {
		goto L42
	}
L38:
	;
	v182 = v138
	goto L39
L39:
	;
	if v54 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L40:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2328, 4)))
	v173 = F__ZN11sp_rcontext6createEP3THDP7sp_headPK11sp_pcontextP5FieldR19Row_definition_list(m, l1, l0, v169, int32(0), v18+int32(44))
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L11
	} else {
		goto L49
	}
L41:
	;
	v605 = int32(1)
	goto L13
L42:
	;
	if v151 != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v155 = F__ZN19Row_definition_list37adjust_formal_params_to_actual_paramsEP3THDP4ListI4ItemE(m, v18+int32(44), l2)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L11
	} else {
		goto L44
	}
L44:
	;
	if v155 != 0 {
		goto L41
	} else {
		goto L45
	}
L45:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
	if v157&int32(32) == int32(0) {
		goto L40
	} else {
		goto L46
	}
L46:
	;
	v164 = F__ZN19Row_definition_list17resolve_type_refsEP3THD(m, v18+int32(44), l1)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L11
	} else {
		goto L47
	}
L47:
	;
	if v164 == int32(0) {
		goto L40
	} else {
		goto L48
	}
L48:
	;
	goto L41
L49:
	;
	if v173 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v605 = int32(1)
	goto L13
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4))) = v173
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4))) = l1 + int32(12)
	v182 = v173
	goto L39
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4))) = v138
	v605 = int32(1)
	goto L13
L54:
	;
	if v21 != 0 {
		goto L84
	} else {
		goto L85
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4))) = int32(0)
	v190 = v18 + int32(44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4))) = v190
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2328, 4)))
	v195 = F__ZNK11sp_pcontext26retrieve_field_definitionsEP3THDP4ListI16Spvar_definitionE(m, v192, l1, v190)
	mBase = m.M
	v196 = m.ExcPending
	if v196 != 0 {
		goto L11
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2548, 4)))
	if v214 != 0 {
		v295 = v214
		goto L54
	} else {
		goto L69
	}
L58:
	;
	if v195 != 0 {
		goto L53
	} else {
		goto L59
	}
L59:
	;
	v199 = F__ZN19Row_definition_list37adjust_formal_params_to_actual_paramsEP3THDP4ListI4ItemE(m, v18+int32(44), l2)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L11
	} else {
		goto L60
	}
L60:
	;
	if v199 != 0 {
		goto L53
	} else {
		goto L61
	}
L61:
	;
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
	if v201&int32(32) != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v206 = F__ZN19Row_definition_list17resolve_type_refsEP3THD(m, v18+int32(44), l1)
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L11
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2328, 4)))
	v212 = F__ZN11sp_rcontext6createEP3THDP7sp_headPK11sp_pcontextP5FieldR19Row_definition_list(m, l1, l0, v208, int32(0), v18+int32(44))
	mBase = m.M
	v213 = m.ExcPending
	if v213 != 0 {
		goto L11
	} else {
		goto L67
	}
L65:
	;
	if v206 != 0 {
		goto L53
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	if v212 != 0 {
		v295 = v212
		goto L54
	} else {
		goto L68
	}
L68:
	;
	goto L53
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4))) = int32(16782440)
	v218 = v18 + int32(44)
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 8, 4))) = v219
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = v221
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 12, 4))) = v223
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v225
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v227
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v229
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 564, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 572, 4))) = int32(0)
	v236 = v18 + int32(564)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 568, 4))) = v236
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2328, 4)))
	v241 = F__ZNK11sp_pcontext26retrieve_field_definitionsEP3THDP4ListI16Spvar_definitionE(m, v238, l1, v236)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L11
	} else {
		goto L73
	}
L71:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2328, 4)))
	v276 = F__ZN11sp_rcontext6createEP3THDP7sp_headPK11sp_pcontextP5FieldR19Row_definition_list(m, l1, v54, v272, int32(0), v18+int32(564))
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L11
	} else {
		goto L81
	}
L72:
	;
	v259 = v18 + int32(44)
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v260
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v262
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v264
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v266
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v268
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v270
	goto L80
L73:
	;
	if v241 != 0 {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v245 = F__ZN19Row_definition_list37adjust_formal_params_to_actual_paramsEP3THDP4ListI4ItemE(m, v18+int32(564), l2)
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L11
	} else {
		goto L75
	}
L75:
	;
	if v245 != 0 {
		goto L72
	} else {
		goto L76
	}
L76:
	;
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 81, 1))))
	if v247&int32(32) == int32(0) {
		goto L71
	} else {
		goto L77
	}
L77:
	;
	v254 = F__ZN19Row_definition_list17resolve_type_refsEP3THD(m, v18+int32(564), l1)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L11
	} else {
		goto L78
	}
L78:
	;
	if v254 == int32(0) {
		goto L71
	} else {
		goto L79
	}
L79:
	;
	goto L72
L80:
	;
	goto L53
L81:
	;
	v279 = v18 + int32(44)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v280
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v282
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v284
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v286
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v288
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v290
	goto L82
L82:
	;
	if v276 == int32(0) {
		goto L53
	} else {
		goto L83
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2548, 4))) = v276
	v295 = v276
	goto L54
L84:
	;
	v301 = int32(0)
	v303 = l2
	goto L87
L85:
	;
	v428 = v4
	goto L86
L86:
	;
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10459, 1))))
	if v430 != int32(1) {
		goto L133
	} else {
		goto L134
	}
L87:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 4, 4)))
	if v313 == int32(0) {
		v324 = v4
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 116, 4))) = v325
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v330 = F__ZN18st_select_lex_unit7cleanupEv(m, v327+int32(120))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L11
	} else {
		goto L96
	}
L89:
	;
	goto L88
L90:
	;
	v317 = F__ZN7sp_head16bind_input_paramEP3THDP4ItemjP11sp_rcontextS5_b(m, l0, l1, v313, v301, v182, v295, int32(0))
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L11
	} else {
		goto L91
	}
L91:
	;
	if v317 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v324 = int32(1)
	goto L89
L93:
	;
	goto L94
L94:
	;
	v321 = v301 + int32(1)
	if v21 != v321 {
		v301 = v321
		v303 = v312
		goto L87
	} else {
		goto L95
	}
L95:
	;
	v324 = v4
	goto L89
L96:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v332 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v336 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 17, 1))) = uint8(v336)
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 556, 4)))
	if v339 == int32(5) {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	goto L99
L99:
	;
	v349 = F__Z19close_thread_tablesP3THD(m, l1)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L11
	} else {
		goto L106
	}
L100:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16248, 4)))
	v347 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 17, 1))) = uint8(v347)
	goto L99
L101:
	;
	v342 = F__Z19trans_rollback_stmtP3THD(m, l1)
	mBase = m.M
	v343 = m.ExcPending
	if v343 != 0 {
		goto L11
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v344 = F__Z17trans_commit_stmtP3THD(m, l1)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L11
	} else {
		goto L105
	}
L104:
	;
	goto L100
L105:
	;
	goto L100
L106:
	;
	v351 = int32(0)
	if l1 == v351 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v363 != 0 {
		goto L111
	} else {
		goto L112
	}
L108:
	;
	v357 = F__current_thd(m)
	mBase = m.M
	v358 = v357
	goto L110
L109:
	;
	v358 = l1
	goto L110
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 7168, 4))) = int32(0)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 7164, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 7164, 4))) = v351
	goto L107
L111:
	;
	v393 = l1 + int32(184)
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4)))
	v398 = l1 + int32(188)
	if v396 == v398 {
		goto L126
	} else {
		goto L127
	}
L112:
	;
	v364 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10449, 1))))
	if v364 == int32(1) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v367 = F__Z23trans_rollback_implicitP3THD(m, l1)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L11
	} else {
		goto L116
	}
L114:
	;
	goto L115
L115:
	;
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1906, 1))))
	if v376&int32(24) == int32(0) {
		goto L119
	} else {
		goto L120
	}
L116:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
	if v369&int32(1) != 0 {
		goto L111
	} else {
		goto L117
	}
L117:
	;
	F__ZN11MDL_context27release_transactional_locksEP3THD(m, l1+int32(296))
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L11
	} else {
		goto L118
	}
L118:
	;
	goto L111
L119:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
	if v381&int32(1) != 0 {
		goto L111
	} else {
		goto L122
	}
L120:
	;
	goto L121
L121:
	;
	F__ZN11MDL_context23release_statement_locksEv(m, l1+int32(296))
	mBase = m.M
	v391 = m.ExcPending
	if v391 != 0 {
		goto L11
	} else {
		goto L124
	}
L122:
	;
	F__ZN11MDL_context27release_transactional_locksEP3THD(m, l1+int32(296))
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L11
	} else {
		goto L123
	}
L123:
	;
	goto L111
L124:
	;
	goto L111
L125:
	;
	v428 = v324
	goto L86
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4))) = v398
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 8, 4))) = v393
	goto L125
L127:
	;
	if v396 == int32(0) {
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v403 = v396
	goto L129
L129:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 12, 4)))
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 4))) = v406
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 8, 4)))
	if v408 == v398 {
		goto L126
	} else {
		goto L131
	}
L130:
	;
	goto L126
L131:
	;
	if v408 != 0 {
		v403 = v408
		goto L129
	} else {
		goto L132
	}
L132:
	;
	goto L130
L133:
	;
	v443 = int32(0)
	v444 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
	if v444&int64(1024) != int64(0) {
		v461 = v443
		goto L137
	} else {
		goto L138
	}
L134:
	;
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
	if v433&int32(1) != 0 {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	v436 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1936, 1))))
	if v436&int32(8) == int32(0) {
		goto L133
	} else {
		goto L136
	}
L136:
	;
	v441 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10459, 1))) = uint8(v441)
	goto L133
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4))) = v295
	F__Z47opt_trace_disable_if_no_stored_proc_func_accessP3THDP7sp_head(m, l1, l0)
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L11
	} else {
		goto L141
	}
L138:
	;
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 81, 1))))
	if v449&int32(2) != 0 {
		v461 = v443
		goto L137
	} else {
		goto L139
	}
L139:
	;
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1944, 1))))
	if v452&int32(2) == int32(0) {
		v461 = v443
		goto L137
	} else {
		goto L140
	}
L140:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8))) = v444 | int64(1024)
	v461 = int32(1)
	goto L137
L141:
	;
	if v428 == int32(0) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v469 = F__ZN7sp_head7executeEP3THDb(m, l0, l1, int32(1))
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L11
	} else {
		goto L145
	}
L143:
	;
	v471 = int32(1)
	goto L144
L144:
	;
	if v461 != 0 {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	v471 = v469
	goto L144
L146:
	;
	v472 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8))) = v472 & int64(-1025)
	goto L148
L147:
	;
	goto L148
L148:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10459, 1))) = uint8(v430)
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4))) = v478
	if base.B2i32(v21 == int32(0))|v471 != 0 {
		v539 = v471
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4)))
	if v550 != 0 {
		goto L164
	} else {
		goto L165
	}
L150:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 4, 4)))
	if v484 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v539 = int32(0)
	goto L149
L152:
	;
	goto L153
L153:
	;
	v488 = int32(0)
	v490 = F__ZN7sp_head17bind_output_paramEP3THDP4ItemjP11sp_rcontextS5_(m, l0, l1, v484, v488, v182, v295)
	mBase = m.M
	v491 = m.ExcPending
	if v491 != 0 {
		goto L11
	} else {
		goto L155
	}
L154:
	;
	v539 = int32(1)
	goto L149
L155:
	;
	if v490 != 0 {
		goto L154
	} else {
		goto L156
	}
L156:
	;
	if v21 == int32(1) {
		v539 = v488
		goto L149
	} else {
		goto L157
	}
L157:
	;
	v497 = int32(1)
	v501 = v483
	goto L158
L158:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 4, 4)))
	if v511 == int32(0) {
		v539 = v488
		goto L149
	} else {
		goto L160
	}
L159:
	;
	v539 = v488
	goto L149
L160:
	;
	v514 = F__ZN7sp_head17bind_output_paramEP3THDP4ItemjP11sp_rcontextS5_(m, l0, l1, v511, v497, v182, v295)
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L11
	} else {
		goto L161
	}
L161:
	;
	if v514 != 0 {
		goto L154
	} else {
		goto L162
	}
L162:
	;
	v517 = v497 + int32(1)
	if v517 != v21 {
		v497 = v517
		v501 = v510
		goto L158
	} else {
		goto L163
	}
L163:
	;
	goto L159
L164:
	;
	v551 = int32(0)
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 16, 4)))
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 228, 4)))
	if v553 == v551 {
		v567 = v551
		goto L167
	} else {
		goto L168
	}
L165:
	;
	goto L166
L166:
	;
	if v138 == int32(0) {
		goto L172
	} else {
		goto L173
	}
L167:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 28, 4)))
	F__ZN11sp_rcontext18expr_event_handlerEP3THD12expr_event_tjj(m, v550, l1, v567, v568)
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L11
	} else {
		goto L171
	}
L168:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 224, 4)))
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 4)))
	if v557 == int32(0) {
		v567 = v551
		goto L167
	} else {
		goto L169
	}
L169:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 252, 4)))
	if v560 != int32(2) {
		v567 = v551
		goto L167
	} else {
		goto L170
	}
L170:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 64, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 44, 4)))
	v567 = v563 + v564
	goto L167
L171:
	;
	goto L166
L172:
	;
	F__ZN11sp_rcontextD2Ev(m, v182)
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L11
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	if v54 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	goto L174
L176:
	;
	F__ZN11sp_rcontextD2Ev(m, v295)
	mBase = m.M
	v580 = m.ExcPending
	if v580 != 0 {
		goto L11
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7456, 8))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10476, 4))) = v138
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v584 == int32(1) {
		v605 = v539
		goto L13
	} else {
		goto L180
	}
L179:
	;
	goto L178
L180:
	;
	v587 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1906, 1))))
	if v587&int32(4) == int32(0) {
		v605 = v539
		goto L13
	} else {
		goto L181
	}
L181:
	;
	if v138 != 0 {
		v605 = v539
		goto L13
	} else {
		goto L182
	}
L182:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9620, 4)))
	if v592 == int32(2) {
		v605 = v539
		goto L13
	} else {
		goto L183
	}
L183:
	;
	v595 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10544, 1))))
	if v595 != 0 {
		v605 = v539
		goto L13
	} else {
		goto L184
	}
L184:
	;
	F__ZN3THD21issue_unsafe_warningsEv(m, l1)
	mBase = m.M
	v597 = m.ExcPending
	if v597 != 0 {
		goto L11
	} else {
		goto L185
	}
L185:
	;
	v605 = v539
	goto L13
}
func F__ZN7sp_head9reset_lexEP3THDP12sp_lex_local(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = l2
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10560, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 176, 8))) = int64(12884901889)
	v12 = m.G1
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(372))), 0, 4)))
	v17 = F_thd_alloc(m, v15, int32(8))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v26 = m.ExcPending
		if v26 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v17 != 0 {
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2336, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v7
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v27
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4)))
			if v30 == l0+int32(2336) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2340, 4))) = v17
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2336, 4))) = v17
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2344, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2344, 4))) = v36 + int32(1)
		} else {
		}
		return base.B2i32(v17 == int32(0))
	}
}
