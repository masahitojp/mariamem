package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z21buf_page_is_corruptedbPKhj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v83 int64
	_ = v83
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int64
	_ = v100
	var v101 int32
	_ = v101
	var v103 int64
	_ = v103
	var v110 int64
	_ = v110
	var v113 int64
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int64
	_ = v121
	var v127 int32
	_ = v127
	var v130 int64
	_ = v130
	var v133 int64
	_ = v133
	var v134 int64
	_ = v134
	var v138 int32
	_ = v138
	var v140 int64
	_ = v140
	var v141 int64
	_ = v141
	var v143 int64
	_ = v143
	var v148 int64
	_ = v148
	var v155 int64
	_ = v155
	var v156 int64
	_ = v156
	var v161 int64
	_ = v161
	var v168 int64
	_ = v168
	var v169 int64
	_ = v169
	var v174 int64
	_ = v174
	var v181 int64
	_ = v181
	var v182 int64
	_ = v182
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v189 int64
	_ = v189
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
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
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v319 int64
	_ = v319
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v376 int32
	_ = v376
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v393 int32
	_ = v393
	var v394 int64
	_ = v394
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v406 int64
	_ = v406
	var v407 int32
	_ = v407
	var v409 int64
	_ = v409
	var v416 int64
	_ = v416
	var v419 int64
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v427 int64
	_ = v427
	var v433 int32
	_ = v433
	var v436 int64
	_ = v436
	var v439 int64
	_ = v439
	var v440 int64
	_ = v440
	var v444 int32
	_ = v444
	var v446 int64
	_ = v446
	var v447 int64
	_ = v447
	var v449 int64
	_ = v449
	var v454 int64
	_ = v454
	var v461 int64
	_ = v461
	var v462 int64
	_ = v462
	var v467 int64
	_ = v467
	var v474 int64
	_ = v474
	var v475 int64
	_ = v475
	var v480 int64
	_ = v480
	var v487 int64
	_ = v487
	var v488 int64
	_ = v488
	var v490 int32
	_ = v490
	var v495 int64
	_ = v495
	var v506 int32
	_ = v506
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v527 int64
	_ = v527
	var v532 int32
	_ = v532
	var v536 int64
	_ = v536
	var v537 int64
	_ = v537
	var v539 int64
	_ = v539
	var v541 int64
	_ = v541
	var v544 int64
	_ = v544
	var v546 int64
	_ = v546
	var v548 int64
	_ = v548
	var v550 int64
	_ = v550
	var v571 int64
	_ = v571
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v580 int32
	_ = v580
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v617 int32
	_ = v617
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v632 int32
	_ = v632
	var v641 int32
	_ = v641
	var v647 int32
	_ = v647
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v682 int32
	_ = v682
	var v686 int32
	_ = v686
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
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
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v735 int32
	_ = v735
	var v743 int32
	_ = v743
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v750 int32
	_ = v750
	var v765 int32
	_ = v765
	var v770 int32
	_ = v770
	var v782 int32
	_ = v782
	var v784 int32
	_ = v784
	var v787 int32
	_ = v787
	var v802 int32
	_ = v802
	var v805 int32
	_ = v805
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v814 int32
	_ = v814
	var v831 int32
	_ = v831
	var v833 int32
	_ = v833
	var v836 int32
	_ = v836
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v843 int32
	_ = v843
	var v845 int32
	_ = v845
	var v848 int32
	_ = v848
	var v857 int32
	_ = v857
	var v860 int32
	_ = v860
	var v869 int32
	_ = v869
	var v872 int32
	_ = v872
	var v881 int32
	_ = v881
	var v884 int32
	_ = v884
	var v893 int32
	_ = v893
	var v896 int32
	_ = v896
	var v905 int32
	_ = v905
	var v908 int32
	_ = v908
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v929 int32
	_ = v929
	var v931 int32
	_ = v931
	var v942 int32
	_ = v942
	var v954 int32
	_ = v954
	var v955 int32
	_ = v955
	var v957 int32
	_ = v957
	var v969 int32
	_ = v969
	var v970 int32
	_ = v970
	var v972 int32
	_ = v972
	var v984 int32
	_ = v984
	var v985 int32
	_ = v985
	var v987 int32
	_ = v987
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1014 int32
	_ = v1014
	var v1015 int32
	_ = v1015
	var v1017 int32
	_ = v1017
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1043 int32
	_ = v1043
	var v1057 int32
	_ = v1057
	var v1061 int32
	_ = v1061
	var v1064 int32
	_ = v1064
	var v1066 int32
	_ = v1066
	var v1068 int32
	_ = v1068
	var v1069 int32
	_ = v1069
	var v1071 int32
	_ = v1071
	var v1102 int64
	_ = v1102
	var v1107 int32
	_ = v1107
	var v1111 int64
	_ = v1111
	var v1112 int64
	_ = v1112
	var v1114 int64
	_ = v1114
	var v1116 int64
	_ = v1116
	var v1119 int64
	_ = v1119
	var v1121 int64
	_ = v1121
	var v1123 int64
	_ = v1123
	var v1125 int64
	_ = v1125
	var v1146 int64
	_ = v1146
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1155 int32
	_ = v1155
	var v1158 int32
	_ = v1158
	var v1160 int32
	_ = v1160
	var v1181 int32
	_ = v1181
	var v1184 int32
	_ = v1184
	var v1186 int32
	_ = v1186
	var v1190 int32
	_ = v1190
	var v1197 int32
	_ = v1197
	var v1202 int32
	_ = v1202
	v13 = m.G0
	v15 = v13 - int32(96)
	m.G0 = v15
	goto L8
L1:
	;
	m.G0 = v15 + int32(96)
	return v1202
L2:
	;
	v1202 = int32(-1)
	goto L1
L3:
	;
	v1102 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744016), int32(0), 8)))))
	if v1102 == int64(12288) {
		goto L167
	} else {
		goto L168
	}
L4:
	;
	if l0 != 0 {
		goto L3
	} else {
		goto L166
	}
L5:
	;
	if l0&v750 != 0 {
		goto L3
	} else {
		goto L165
	}
L6:
	;
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619124, 0, 4)))
	switch v802 - int32(1) {
	case 0, 2:
		goto L131
	default:
		goto L132
	}
L7:
	;
	v770 = int32(0)
	goto L124
L8:
	;
	if l2&int32(16) != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v765 = m.ExcPending
	if v765 != 0 {
		goto L122
	} else {
		goto L123
	}
L11:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))))
	v22 = int32(8)
	v27 = base.I32_extend16_s(v21<<(uint(v22)%32) | int32(base.Ui32(v21)>>(uint(v22)%32)))
	if v27 < int32(0) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v625 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))))
	v626 = int32(8)
	v632 = (v625<<(uint(v626)%32) | int32(base.Ui32(v625)>>(uint(v626)%32))) & int32(65535)
	if l2&int32(65536) != 0 {
		goto L102
	} else {
		goto L103
	}
L14:
	;
	v33 = v27 & int32(32767) << (uint(int32(8)) % 32)
	if base.Ui32(v20) <= base.Ui32(v33) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v38 = v20
	goto L16
L16:
	;
	v40 = v38 - int32(4)
	v41 = l1 + v40
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v42 != 0 {
		goto L23
	} else {
		goto L24
	}
L17:
	;
	v1202 = int32(1)
	goto L1
L18:
	;
	goto L19
L19:
	;
	if base.Ui32(v33) < base.Ui32(v20) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v37 = v33
	goto L22
L21:
	;
	v37 = v20
	goto L22
L22:
	;
	v38 = v37
	goto L16
L23:
	v495 = int64(^base.CRC32C(m, l1, v40))
	goto L36

L24:
	;
	if v38 != v20 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v44 = int32(0)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617392, 0, 4)))
	if v20 == v44 {
		v71 = v44
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if v71 == int32(0) {
		v1202 = v44
		goto L1
	} else {
		goto L35
	}
L27:
	;
	goto L26
L28:
	;
	v52 = l1
	v53 = v46
	v54 = v20
	goto L29
L29:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	if v58 == v59 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v71 = v58 - v59
	goto L27
L31:
	;
	v61 = int32(1)
	v66 = v54 - v61
	if v66 != 0 {
		v52 = v52 + v61
		v53 = v53 + v61
		v54 = v66
		goto L29
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	goto L30
L34:
	;
	v71 = v44
	goto L27
L35:
	;
	goto L23
L36:
	;
	v506 = int32(8)
	if base.I32_wrap_i64(v495)^int32(-1) != int32(base.Ui32((v42^base.I32_rotr(v42, int32(16)))&int32(-16711936))>>(uint(v506)%32))^base.I32_rotr(v42, v506) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v1202 = int32(1)
	goto L1
L81:
	;
	goto L82
L82:
	;
	v513 = int32(0)
	if v27 < v513 {
		v522 = v513
		goto L83
	} else {
		goto L84
	}
L83:
	;
	if l0 == int32(0) {
		v1202 = v522
		goto L1
	} else {
		goto L87
	}
L84:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v516 != 0 {
		v522 = v513
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41-int32(4))), 0, 4)))
	v521 = base.B2i32(v517 != v520)
	if v517 != v520 {
		v1202 = v521
		goto L1
	} else {
		goto L86
	}
L86:
	;
	v522 = v521
	goto L83
L87:
	;
	v527 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27744016), int32(0), 8)))))
	if v527 == int64(12288) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if v532 == int32(6) {
		v1202 = int32(0)
		goto L1
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v536 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v537 = int64(56)
	v539 = int64(65280)
	v541 = int64(40)
	v544 = int64(16711680)
	v546 = int64(24)
	v548 = int64(4278190080)
	v550 = int64(8)
	v571 = v536<<(uint(v537)%64) | v536&v539<<(uint(v541)%64) | (v536&v544<<(uint(v546)%64) | v536&v548<<(uint(v550)%64)) | (int64(base.Ui64(v536)>>(uint(v550)%64))&v548 | int64(base.Ui64(v536)>>(uint(v546)%64))&v544 | (int64(base.Ui64(v536)>>(uint(v541)%64))&v539 | int64(base.Ui64(v536)>>(uint(v537)%64))))
	if base.Ui64(v571) <= base.Ui64(v527) {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	goto L90
L92:
	;
	v1202 = int32(0)
	goto L1
L93:
	;
	goto L94
L94:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 34, 4)))
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(80))), 0, 8))) = v527
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 72, 8))) = v571
	v580 = int32(16)
	v583 = int32(-16711936)
	v585 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 68, 4))) = int32(base.Ui32((v575^base.I32_rotr(v575, v580))&v583)>>(uint(v585)%32)) ^ base.I32_rotr(v575, v585)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4))) = int32(base.Ui32((v574^base.I32_rotr(v574, v580))&v583)>>(uint(v585)%32)) ^ base.I32_rotr(v574, v585)
	goto L95
L95:
	;
	F__Z15sql_print_errorPKcz(m, int32(8828642), v15-int32(-64))
	mBase = m.M
	v606 = m.ExcPending
	if v606 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v624 = m.ExcPending
	if v624 != 0 {
		goto L10
	} else {
		goto L101
	}
L98:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if v609 != 0 {
		v1202 = int32(0)
		goto L1
	} else {
		goto L99
	}
L99:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18754356, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v611
	F__Z15sql_print_errorPKcz(m, int32(8518132), v15+int32(48))
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L97
	} else {
		goto L100
	}
L100:
	;
	goto L2
L101:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L102:
	;
	v641 = base.B2i32(v632 != int32(37401)) & base.B2i32(v632 != int32(34354))
	goto L104
L103:
	;
	v641 = int32(1)
	goto L104
L104:
	;
	if v641 == int32(0) {
		goto L4
	} else {
		goto L105
	}
L105:
	;
	v647 = int32(base.Ui32(l2)>>(uint(int32(1))%32)) & int32(7)
	if v647 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v654 = l1 + v653
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654-int32(4))), 0, 4)))
	if v651 != v657 {
		v1202 = int32(1)
		goto L1
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	v686 = int32(512) << (uint(v647) % 32)
	v693 = m.G0
	v695 = v693 - int32(16)
	m.G0 = v695
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 12, 4))) = v686
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 8, 4))) = l1
	v701 = F__Z13buf_is_zeroesN3st_4spanIKhEE(m, v695+int32(8))
	mBase = m.M
	if v701 != 0 {
		goto L114
	} else {
		goto L115
	}
L109:
	;
	v659 = int32(8)
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654-v659)), 0, 4)))
	v662 = int32(16)
	v665 = int32(-16711936)
	v671 = int32(base.Ui32((v661^base.I32_rotr(v661, v662))&v665)>>(uint(v659)%32)) ^ base.I32_rotr(v661, v659)
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v682 = int32(base.Ui32((v672^base.I32_rotr(v672, v662))&v665)>>(uint(v659)%32)) ^ base.I32_rotr(v672, v659)
	if v671|v682 != 0 {
		goto L6
	} else {
		goto L110
	}
L110:
	;
	if v653 != 0 {
		goto L7
	} else {
		goto L111
	}
L111:
	;
	v1202 = int32(0)
	goto L1
L112:
	;
	goto L5
L113:
	;
	m.G0 = v695 + int32(16)
	goto L112
L114:
	;
	v750 = int32(1)
	goto L113
L115:
	;
	goto L116
L116:
	;
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v709 = int32(8)
	v713 = int32(base.Ui32((v703^base.I32_rotr(v703, int32(16)))&int32(-16711936))>>(uint(v709)%32)) ^ base.I32_rotr(v703, v709)
	v714 = int32(0)
	v716 = l1 + int32(4)
	v718 = F_my_crc32c(m, v714, v716, int32(12))
	mBase = m.M
	v721 = l1 + int32(24)
	v723 = F_my_crc32c(m, v714, v721, int32(2))
	mBase = m.M
	v726 = int32(34)
	v727 = l1 + v726
	v729 = v686 - v726
	v730 = F_my_crc32c(m, v714, v727, v729)
	mBase = m.M
	if v713 == v718^v723^v730 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v750 = int32(1)
	goto L113
L118:
	;
	goto L119
L119:
	;
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619124, 0, 4)))
	switch v735 - int32(1) {
	case 0, 2:
		v750 = int32(0)
		goto L113
	default:
		goto L120
	}
L120:
	;
	if v703 == int32(-272716322) {
		v750 = int32(1)
		goto L113
	} else {
		goto L121
	}
L121:
	;
	v743 = F_adler32(m, int32(0), v716, int32(12))
	mBase = m.M
	v745 = F_adler32(m, v743, v721, int32(2))
	mBase = m.M
	v746 = F_adler32(m, v745, v727, v729)
	mBase = m.M
	v750 = base.B2i32(v746 == v713)
	goto L113
L122:
	;
	return int32(0)
L123:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L124:
	;
	if v770 == int32(26) {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	v1202 = int32(0)
	goto L1
L126:
	;
	v782 = int32(34)
	goto L128
L127:
	;
	v782 = v770
	goto L128
L128:
	;
	v784 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v782)), 0, 1))))
	if v784 != 0 {
		goto L6
	} else {
		goto L129
	}
L129:
	;
	v787 = v782 + int32(1)
	if base.Ui32(v787) < base.Ui32(v653) {
		v770 = v787
		goto L124
	} else {
		goto L130
	}
L130:
	;
	goto L125
L131:
	;
	v1068 = F__Z19buf_calc_page_crc32PKh(m, l1)
	mBase = m.M
	v1069 = m.ExcPending
	if v1069 != 0 {
		goto L122
	} else {
		goto L162
	}
L132:
	;
	v805 = int32(-272716322)
	if base.B2i32(v672 == v805)&base.B2i32(v661 == v805) != 0 {
		goto L4
	} else {
		goto L133
	}
L133:
	;
	v810 = F__Z19buf_calc_page_crc32PKh(m, l1)
	mBase = m.M
	v811 = m.ExcPending
	if v811 != 0 {
		goto L122
	} else {
		goto L134
	}
L134:
	;
	if v661 == int32(-272716322) {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	if v682 == int32(-559038737) {
		goto L4
	} else {
		goto L156
	}
L136:
	;
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v661 == v814 {
		goto L135
	} else {
		goto L137
	}
L137:
	;
	if base.B2i32(v810 == v682)&base.B2i32(v810 == v671) != 0 {
		goto L135
	} else {
		goto L138
	}
L138:
	;
	goto L142
L139:
	;
	if v1043 != v671 {
		v1202 = int32(1)
		goto L1
	} else {
		goto L155
	}
L140:
	;
	switch int32(1) {
	case 0:
		v1029 = v931
		v1030 = v929
		goto L148
	case 1:
		v1014 = v931
		v1015 = v929
		goto L149
	case 2:
		v999 = v931
		v1000 = v929
		goto L150
	case 3:
		v984 = v931
		v985 = v929
		goto L151
	case 4:
		v969 = v931
		v970 = v929
		goto L152
	case 5:
		v954 = v931
		v955 = v929
		goto L153
	case 6:
		goto L154
	default:
		v1043 = v929
		goto L147
	}
L142:
	;
	goto L143
L143:
	;
	v831 = l1
	v833 = int32(0)
	goto L144
L144:
	;
	v836 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 0, 1))))
	v838 = int32(8)
	v840 = int32(-1804972288)
	v843 = int32(1463735687)
	v845 = (v833^v836)<<(uint(v838)%32) ^ v840 + v833 ^ v843 + v836
	v848 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831+int32(1))), 0, 1))))
	v857 = (v845^v848)<<(uint(v838)%32) ^ v840 + v845 ^ v843 + v848
	v860 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831+int32(2))), 0, 1))))
	v869 = (v857^v860)<<(uint(v838)%32) ^ v840 + v857 ^ v843 + v860
	v872 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831+int32(3))), 0, 1))))
	v881 = (v869^v872)<<(uint(v838)%32) ^ v840 + v869 ^ v843 + v872
	v884 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831+int32(4))), 0, 1))))
	v893 = (v881^v884)<<(uint(v838)%32) ^ v840 + v881 ^ v843 + v884
	v896 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831+int32(5))), 0, 1))))
	v905 = (v893^v896)<<(uint(v838)%32) ^ v840 + v893 ^ v843 + v896
	v908 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831+int32(6))), 0, 1))))
	v917 = (v905^v908)<<(uint(v838)%32) ^ v840 + v905 ^ v843 + v908
	v920 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831+int32(7))), 0, 1))))
	v929 = (v917^v920)<<(uint(v838)%32) ^ v840 + v917 ^ v843 + v920
	v931 = v831 + v838
	if base.Ui32(v931) < base.Ui32(l1+int32(24)) {
		v831 = v931
		v833 = v929
		goto L144
	} else {
		goto L146
	}
L145:
	;
	goto L140
L146:
	;
	goto L145
L147:
	;
	goto L139
L148:
	;
	v1032 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 0, 1))))
	v1043 = (v1030^v1032)<<(uint(int32(8))%32) ^ int32(-1804972288) + v1030 ^ int32(1463735687) + v1032
	goto L147
L149:
	;
	v1017 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1014)), 0, 1))))
	v1029 = v1014 + int32(1)
	v1030 = (v1015^v1017)<<(uint(int32(8))%32) ^ int32(-1804972288) + v1015 ^ int32(1463735687) + v1017
	goto L148
L150:
	;
	v1002 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v999)), 0, 1))))
	v1014 = v999 + int32(1)
	v1015 = (v1000^v1002)<<(uint(int32(8))%32) ^ int32(-1804972288) + v1000 ^ int32(1463735687) + v1002
	goto L149
L151:
	;
	v987 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v984)), 0, 1))))
	v999 = v984 + int32(1)
	v1000 = (v985^v987)<<(uint(int32(8))%32) ^ int32(-1804972288) + v985 ^ int32(1463735687) + v987
	goto L150
L152:
	;
	v972 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 0, 1))))
	v984 = v969 + int32(1)
	v985 = (v970^v972)<<(uint(int32(8))%32) ^ int32(-1804972288) + v970 ^ int32(1463735687) + v972
	goto L151
L153:
	;
	v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v954)), 0, 1))))
	v969 = v954 + int32(1)
	v970 = (v955^v957)<<(uint(int32(8))%32) ^ int32(-1804972288) + v955 ^ int32(1463735687) + v957
	goto L152
L154:
	;
	v942 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v931)), 0, 1))))
	v954 = v831 + int32(9)
	v955 = (v929^v942)<<(uint(int32(8))%32) ^ int32(-1804972288) + v929 ^ int32(1463735687) + v942
	goto L153
L155:
	;
	goto L135
L156:
	;
	if v682 == int32(0) {
		goto L4
	} else {
		goto L157
	}
L157:
	;
	if base.B2i32(v810 == v682)&base.B2i32(v810 == v671) != 0 {
		goto L4
	} else {
		goto L158
	}
L158:
	;
	v1057 = F__Z14ut_fold_binaryPKhm(m, l1+int32(4), int32(22))
	mBase = m.M
	v1061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v1064 = F__Z14ut_fold_binaryPKhm(m, l1+int32(38), v1061-int32(46))
	mBase = m.M
	goto L159
L159:
	;
	v1066 = base.B2i32(v1057+v1064 != v682)
	if v1057+v1064 != v682 {
		v1202 = v1066
		goto L1
	} else {
		goto L160
	}
L160:
	;
	if l0 != 0 {
		goto L3
	} else {
		goto L161
	}
L161:
	;
	v1202 = v1066
	goto L1
L162:
	;
	v1071 = base.B2i32(v661 != v672) | base.B2i32(v1068 != v682)
	if v1071 != 0 {
		v1202 = v1071
		goto L1
	} else {
		goto L163
	}
L163:
	;
	if l0 != 0 {
		goto L3
	} else {
		goto L164
	}
L164:
	;
	v1202 = v1071
	goto L1
L165:
	;
	v1202 = v750 ^ int32(1)
	goto L1
L166:
	;
	v1202 = int32(0)
	goto L1
L167:
	;
	v1107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if v1107 == int32(6) {
		v1202 = int32(0)
		goto L1
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	v1111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	v1112 = int64(56)
	v1114 = int64(65280)
	v1116 = int64(40)
	v1119 = int64(16711680)
	v1121 = int64(24)
	v1123 = int64(4278190080)
	v1125 = int64(8)
	v1146 = v1111<<(uint(v1112)%64) | v1111&v1114<<(uint(v1116)%64) | (v1111&v1119<<(uint(v1121)%64) | v1111&v1123<<(uint(v1125)%64)) | (int64(base.Ui64(v1111)>>(uint(v1125)%64))&v1123 | int64(base.Ui64(v1111)>>(uint(v1121)%64))&v1119 | (int64(base.Ui64(v1111)>>(uint(v1116)%64))&v1114 | int64(base.Ui64(v1111)>>(uint(v1112)%64))))
	if base.Ui64(v1146) <= base.Ui64(v1102) {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	goto L169
L171:
	;
	v1202 = int32(0)
	goto L1
L172:
	;
	goto L173
L173:
	;
	v1149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 34, 4)))
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(32))), 0, 8))) = v1102
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8))) = v1146
	v1155 = int32(16)
	v1158 = int32(-16711936)
	v1160 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = int32(base.Ui32((v1150^base.I32_rotr(v1150, v1155))&v1158)>>(uint(v1160)%32)) ^ base.I32_rotr(v1150, v1160)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = int32(base.Ui32((v1149^base.I32_rotr(v1149, v1155))&v1158)>>(uint(v1160)%32)) ^ base.I32_rotr(v1149, v1160)
	goto L174
L174:
	;
	F__Z15sql_print_errorPKcz(m, int32(8828642), v15+int32(16))
	mBase = m.M
	v1181 = m.ExcPending
	if v1181 != 0 {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	v1202 = int32(-1)
	goto L1
L176:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v1197 = m.ExcPending
	if v1197 != 0 {
		goto L122
	} else {
		goto L180
	}
L177:
	;
	v1184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742728, 0, 4)))
	if v1184 != 0 {
		v1202 = int32(0)
		goto L1
	} else {
		goto L178
	}
L178:
	;
	v1186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18754356, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v1186
	F__Z15sql_print_errorPKcz(m, int32(8518132), v15)
	mBase = m.M
	v1190 = m.ExcPending
	if v1190 != 0 {
		goto L176
	} else {
		goto L179
	}
L179:
	;
	goto L175
L180:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z21compare_nested_objectP16st_json_engine_tS0_P11st_mem_rootS0_P25st_mem_root_dynamic_array(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v18 = F_json_skip_to_level(m, l1, v17)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v23 = F_json_skip_to_level(m, l0, v22)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 100, 4))) = v27
	v34 = F_init_dynamic_string(m, v13+int32(16), int32(0), int32(4096), int32(1024))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L1
	} else {
		goto L5
	}
L4:
	;
	F_dynstr_free(m, v13+int32(16))
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L1
	} else {
		goto L25
	}
L5:
	;
	if v34 != 0 {
		v93 = v5
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v39 = F_init_dynamic_string(m, v13, int32(0), int32(4096), int32(1024))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	if v39 != 0 {
		v93 = v5
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v44 = v15 - int32(1)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v47 = F_json_normalize(m, v13+int32(16), v44, v25-v44, v46, l2, l3)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	if v47 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v49
	v93 = v5
	goto L4
L11:
	;
	goto L12
L12:
	;
	v52 = v16 - int32(1)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v55 = F_json_normalize(m, v13, v52, v26-v52, v54, l2, l3)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	if v55 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v57
	v93 = v5
	goto L4
L15:
	;
	goto L16
L16:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	if v64 == int32(0) {
		v87 = v63
		v88 = v64
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v93 = base.B2i32(v88-v87 == int32(0))
	goto L4
L18:
	;
	goto L17
L19:
	;
	if v63 != v64 {
		v87 = v63
		v88 = v64
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v68 = int32(1)
	v72 = v59 + v68
	v73 = v60 + v68
	goto L21
L21:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	if v77 == int32(0) {
		v87 = v76
		v88 = v77
		goto L18
	} else {
		goto L23
	}
L22:
	;
	v87 = v76
	v88 = v77
	goto L18
L23:
	;
	v80 = int32(1)
	if v76 == v77 {
		v72 = v72 + v80
		v73 = v73 + v80
		goto L21
	} else {
		goto L24
	}
L24:
	;
	goto L22
L25:
	;
	F_dynstr_free(m, v13)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L1
	} else {
		goto L26
	}
L26:
	;
	m.G0 = v13 + int32(32)
	return v93
}
func F__Z21fill_key_cache_tablesP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v6 = F__Z18process_key_cachesPFiPKcP12st_key_cachePvES3_(m, int32(11506), v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F__Z21instantiate_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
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
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 727, 1))))
	if v8 != 0 {
		v17 = int32(1)
	} else {
		v9 = int32(0)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 432, 4)))
		if v10 == v9 {
			v17 = v9
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(36))), 0, 4)))
			v17 = v15
		}
	}
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394480, 0, 4)))
	if v17 == v19 {
		v22 = F__Z25create_internal_tmp_tableP5TABLEP6st_keyP18st_maria_columndefPS4_y(m, l0, l1, l2, l3)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			if v22 != 0 {
				v47 = int32(1)
				return v47
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 424, 4)))
				if v27 != 0 {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 288, 4)))
					base.MemoryCopy(m, v28, v29, v27)
				} else {
				}
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 576, 4)))
				if v32 == int32(0) {
				} else {
					if v32 == int32(0) {
					} else {
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
						base.MemoryFill(m, v37, int32(255), v32)
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 472, 4))) = int32(3)
				v44 = F__Z14open_tmp_tableP5TABLE(m, l0)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					return int32(0)
				} else {
					v47 = v44
					return v47
				}
			}
		}
	} else {
		v44 = F__Z14open_tmp_tableP5TABLE(m, l0)
		mBase = m.M
		v45 = m.ExcPending
		if v45 != 0 {
			return int32(0)
		} else {
			v47 = v44
			return v47
		}
	}
}
func F__Z21open_tables_for_queryP3THDP10TABLE_LISTPjjP23DML_prelocking_strategy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int64
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l1
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 8))) = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	if v21 != 0 {
		v22 = int32(0)
	} else {
		v22 = int32(512)
	}
	v23 = F__Z11open_tablesP3THDRK14DDL_options_stPP10TABLE_LISTPjjP19Prelocking_strategy(m, l0, v13+int32(3528), v8+int32(12), l2, v22, l3)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		if v23 != 0 {
			v27 = F__Z19close_thread_tablesP3THD(m, l0)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, l0+int32(296), v8+int32(4))
				mBase = m.M
				v34 = m.ExcPending
				if v34 != 0 {
					return int32(0)
				} else {
					m.G0 = v8 + int32(16)
					return v23
				}
			}
		} else {
			m.G0 = v8 + int32(16)
			return v23
		}
	}
}
func F__Z21unique_table_callbackP3THDP10TABLE_LISTS2_jP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v69 int64
	_ = v69
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v153 int32
	_ = v153
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v305 int32
	_ = v305
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int64
	_ = v328
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v353 int32
	_ = v353
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v418 int32
	_ = v418
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	if v15 == int32(0) {
		v54 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l2 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L2:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
	switch v19 - int32(4) {
	case 0, 3:
		v54 = l1
		goto L1
	case 1, 2:
		goto L3
	default:
		goto L4
	}
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v27 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	if base.Ui32(v19-int32(71)) < base.Ui32(int32(2)) {
		v54 = l1
		goto L1
	} else {
		goto L5
	}
L5:
	;
	goto L3
L6:
	;
	v54 = v53
	goto L1
L7:
	;
	if v27 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 132, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 324, 4)))
	if v37 != 0 {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	v31 = int32(0)
	goto L12
L11:
	;
	v31 = l1
	goto L12
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	if v33 == v15 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v35 = v31
	goto L15
L14:
	;
	v35 = int32(0)
	goto L15
L15:
	;
	v53 = v35
	goto L6
L16:
	;
	v53 = v49
	goto L6
L17:
	;
	v38 = v37
	goto L20
L18:
	;
	goto L19
L19:
	;
	v49 = int32(0)
	goto L16
L20:
	;
	v41 = F__ZN10TABLE_LIST21find_underlying_tableEP5TABLE(m, v38, v15)
	mBase = m.M
	if v41 != 0 {
		v49 = v41
		goto L16
	} else {
		goto L22
	}
L21:
	;
	goto L19
L22:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	if v42 != 0 {
		v38 = v42
		goto L20
	} else {
		goto L23
	}
L23:
	;
	goto L21
L24:
	;
	return int32(0)
L25:
	;
	goto L26
L26:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 28, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 20, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 32, 4)))
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 44, 8)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 24, 4)))
	v77 = l2
	goto L29
L27:
	;
	return v418
L28:
	;
	v418 = v305
	goto L27
L29:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 240, 4)))
	if v89 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 272, 4)))
	if v367 == int32(0) {
		goto L28
	} else {
		goto L127
	}
L31:
	;
	goto L30
L32:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 4, 4)))
	if v366 != 0 {
		v77 = v366
		goto L29
	} else {
		goto L126
	}
L33:
	;
	if v74 != 0 {
		goto L39
	} else {
		goto L40
	}
L34:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
	if v92 == int32(0) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 1472, 1))))
	if v95&int32(8) != 0 {
		v353 = v77
		goto L32
	} else {
		goto L36
	}
L36:
	;
	goto L33
L37:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 148, 4)))
	if v317 == int32(0) {
		goto L111
	} else {
		goto L112
	}
L38:
	;
	v226 = v77
	goto L85
L39:
	;
	if v62 != 0 {
		goto L38
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	if v62 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L42:
	;
	v101 = v77
	goto L43
L43:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 24, 4)))
	if v113 != v74 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	return int32(0)
L45:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 4)))
	if v146 != 0 {
		v101 = v146
		goto L43
	} else {
		goto L58
	}
L46:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 20, 4)))
	v116 = int32(0)
	if v74 == v116 {
		v140 = v116
		goto L48
	} else {
		goto L49
	}
L47:
	;
	if v140 != 0 {
		goto L45
	} else {
		goto L56
	}
L48:
	;
	goto L47
L49:
	;
	v121 = v115
	v122 = v61
	v123 = v74
	goto L50
L50:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 1))))
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	if v127 == v128 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v140 = v127 - v128
	goto L48
L52:
	;
	v130 = int32(1)
	v135 = v123 - v130
	if v135 != 0 {
		v121 = v121 + v130
		v122 = v122 + v130
		v123 = v135
		goto L50
	} else {
		goto L55
	}
L53:
	;
	goto L54
L54:
	;
	goto L51
L55:
	;
	v140 = v116
	goto L48
L56:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 4)))
	if v143 == int32(0) {
		v305 = v101
		goto L37
	} else {
		goto L57
	}
L57:
	;
	goto L45
L58:
	;
	goto L44
L59:
	;
	v153 = v77
	goto L62
L60:
	;
	goto L61
L61:
	;
	v176 = v77
	goto L69
L62:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 24, 4)))
	if v165 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	return int32(0)
L64:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 32, 4)))
	if v168 == int32(0) {
		v305 = v153
		goto L37
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
	if v171 != 0 {
		v153 = v171
		goto L62
	} else {
		goto L68
	}
L67:
	;
	goto L66
L68:
	;
	goto L63
L69:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 24, 4)))
	if v188 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	return int32(0)
L71:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 4, 4)))
	if v221 != 0 {
		v176 = v221
		goto L69
	} else {
		goto L84
	}
L72:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 32, 4)))
	if v189 != v62 {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 28, 4)))
	v192 = int32(0)
	if v62 == v192 {
		v216 = v192
		goto L75
	} else {
		goto L76
	}
L74:
	;
	if v216 == int32(0) {
		v305 = v176
		goto L37
	} else {
		goto L83
	}
L75:
	;
	goto L74
L76:
	;
	v197 = v191
	v198 = v60
	v199 = v62
	goto L77
L77:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))))
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))))
	if v203 == v204 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v216 = v203 - v204
	goto L75
L79:
	;
	v206 = int32(1)
	v211 = v199 - v206
	if v211 != 0 {
		v197 = v197 + v206
		v198 = v198 + v206
		v199 = v211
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
	v216 = v192
	goto L75
L83:
	;
	goto L71
L84:
	;
	goto L70
L85:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 24, 4)))
	if v238 != v74 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	return int32(0)
L87:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 4, 4)))
	if v300 != 0 {
		v226 = v300
		goto L85
	} else {
		goto L110
	}
L88:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 20, 4)))
	v241 = int32(0)
	if v74 == v241 {
		v265 = v241
		goto L90
	} else {
		goto L91
	}
L89:
	;
	if v265 != 0 {
		goto L87
	} else {
		goto L98
	}
L90:
	;
	goto L89
L91:
	;
	v246 = v240
	v247 = v61
	v248 = v74
	goto L92
L92:
	;
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))))
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))))
	if v252 == v253 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v265 = v252 - v253
	goto L90
L94:
	;
	v255 = int32(1)
	v260 = v248 - v255
	if v260 != 0 {
		v246 = v246 + v255
		v247 = v247 + v255
		v248 = v260
		goto L92
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	goto L93
L97:
	;
	v265 = v241
	goto L90
L98:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 32, 4)))
	if v268 != v62 {
		goto L87
	} else {
		goto L99
	}
L99:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 28, 4)))
	v271 = int32(0)
	if v62 == v271 {
		v295 = v271
		goto L101
	} else {
		goto L102
	}
L100:
	;
	if v295 == int32(0) {
		v305 = v226
		goto L37
	} else {
		goto L109
	}
L101:
	;
	goto L100
L102:
	;
	v276 = v270
	v277 = v60
	v278 = v62
	goto L103
L103:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))))
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))))
	if v282 == v283 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	v295 = v282 - v283
	goto L101
L105:
	;
	v285 = int32(1)
	v290 = v278 - v285
	if v290 != 0 {
		v276 = v276 + v285
		v277 = v277 + v285
		v278 = v290
		goto L103
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	goto L104
L108:
	;
	v295 = v271
	goto L101
L109:
	;
	goto L87
L110:
	;
	goto L86
L111:
	;
	if l3&int32(2) != 0 {
		goto L28
	} else {
		goto L116
	}
L112:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 148, 4)))
	if v317 == v320 {
		v353 = v305
		goto L32
	} else {
		goto L113
	}
L113:
	;
	if l3&int32(4) == int32(0) {
		goto L111
	} else {
		goto L114
	}
L114:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 552, 4)))
	if v325 != 0 {
		v353 = v305
		goto L32
	} else {
		goto L115
	}
L115:
	;
	goto L111
L116:
	;
	if l3&int32(1) != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v328 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 44, 8)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 108, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 4, 4)))
	v336 = m.T0[v335].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v327, base.I32_wrap_i64(v69), base.I32_wrap_i64(int64(base.Ui64(v69)>>(uint(int64(32))%64))), base.I32_wrap_i64(v328), base.I32_wrap_i64(int64(base.Ui64(v328)>>(uint(int64(32))%64))), int32(0))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L120
	} else {
		goto L121
	}
L118:
	;
	goto L119
L119:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 240, 4)))
	if v342 == int32(0) {
		v353 = v305
		goto L32
	} else {
		goto L123
	}
L120:
	;
	return int32(0)
L121:
	;
	if v336 != 0 {
		v353 = v305
		goto L32
	} else {
		goto L122
	}
L122:
	;
	goto L119
L123:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 498, 1))))
	if v345&int32(4) != 0 {
		v353 = v305
		goto L32
	} else {
		goto L124
	}
L124:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 652, 4)))
	if v348 == int32(0) {
		goto L31
	} else {
		goto L125
	}
L125:
	;
	v353 = v305
	goto L32
L126:
	;
	v418 = int32(0)
	goto L27
L127:
	;
	v370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 481, 1))))
	if v370&int32(4) == int32(0) {
		goto L28
	} else {
		goto L128
	}
L128:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 180, 4)))
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 4, 4)))
	if v376 == int32(0) {
		goto L28
	} else {
		goto L129
	}
L129:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 4, 4)))
	switch v380 - int32(4) {
	case 0:
		goto L131
	default:
		v418 = v305
		goto L27
	case 3:
		goto L130
	}
L130:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 4072, 4)))
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 49, 1))))
	if v399 != 0 {
		goto L28
	} else {
		goto L141
	}
L131:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 4072, 4)))
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 57, 1))))
	if v384 != 0 {
		goto L28
	} else {
		goto L132
	}
L132:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 8, 4)))
	if v385 != 0 {
		goto L28
	} else {
		goto L133
	}
L133:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 132, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 396, 4)))
	if v389 != 0 {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	if v395 != 0 {
		goto L28
	} else {
		goto L140
	}
L135:
	;
	goto L134
L136:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 436, 4)))
	if v391 != 0 {
		v395 = int32(1)
		goto L135
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 4732, 4)))
	v395 = base.B2i32(v392 != int32(0))
	goto L135
L139:
	;
	goto L138
L140:
	;
	v396 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 57, 1))) = uint8(v396)
	goto L28
L141:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 8, 4)))
	if v400 != 0 {
		goto L28
	} else {
		goto L142
	}
L142:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 4644, 1))))
	if v402 != 0 {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	if v407 != 0 {
		goto L28
	} else {
		goto L147
	}
L144:
	;
	v407 = int32(1)
	goto L146
L145:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 4732, 4)))
	v407 = base.B2i32(v404 != int32(0))
	goto L146
L146:
	;
	goto L143
L147:
	;
	v408 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 49, 1))) = uint8(v408)
	goto L28
}
