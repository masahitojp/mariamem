package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___lctrans_cur(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v3 != 0 {
		v8 = v3
	} else {
		v5 = int32(18772168)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v5
		v8 = v5
	}
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
	v10 = F___lctrans_impl(m, l0, v9)
	mBase = m.M
	return v10
}
func F___localtime_r(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v13 int32
	_ = v13
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v38 int32
	_ = v38
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v49 int64
	_ = v49
	var v50 int64
	_ = v50
	var v52 int64
	_ = v52
	var v53 int64
	_ = v53
	var v54 int64
	_ = v54
	var v57 int64
	_ = v57
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v111 int64
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v154 int32
	_ = v154
	var v156 int64
	_ = v156
	var v161 int32
	_ = v161
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v225 int32
	_ = v225
	var v233 int32
	_ = v233
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(int64(-135817173789408001)) <= base.Ui64(v4-int64(67908586878892801)) {
		v13 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(32))), 0, 4))) = v13
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v13
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(40))), 0, 4))) = int32(15921811)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(36))), 0, 4))) = v13
		v24 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))))
		v25 = v4 + v24
		v38 = int32(-1)
		if base.Ui64(v25-int64(67908586878892801)) < base.Ui64(int64(-135817173789408001)) {
			v225 = v38
		} else {
			v44 = v25 - int64(951868800)
			v45 = int64(86400)
			v46 = base.I64_div_s(v44, v45)
			v49 = v44 - v46*v45
			v50 = int64(63)
			v52 = v49>>(uint(v50)%64) + v46
			v53 = int64(146097)
			v54 = base.I64_div_s(v52, v53)
			v57 = v52 - v54*v53
			v65 = base.I32_wrap_i64(v57)
			if v57 < int64(0) {
				v70 = v65 + int32(146097)
			} else {
				v70 = v65
			}
			v71 = int32(36524)
			v72 = base.I32_div_u_s(v70, v71)
			if base.Ui32(v70-int32(146096)) < base.Ui32(v71) {
				v77 = int32(3)
			} else {
				v77 = v72
			}
			v80 = v77*int32(-36524) + v70
			v81 = int32(1461)
			v82 = base.I32_div_s(v80, v81)
			if base.Ui32(v80-int32(36525)) < base.Ui32(v81) {
				v87 = int32(24)
			} else {
				v87 = v82
			}
			v96 = v87*int32(-1461) + v80
			v97 = int32(365)
			v98 = base.I32_div_s(v96, v97)
			if base.Ui32(v96-int32(1460)) < base.Ui32(v97) {
				v103 = int32(3)
			} else {
				v103 = v98
			}
			v107 = int32(31)
			v111 = base.I64_rem_s(v52+int64(3), int64(7))
			v114 = v103*int32(-365) + v96
			v115 = int32(0)
			if v107 <= v114 {
				v120 = v115
				v121 = v114
				v125 = v107
				for {
					v135 = v120 + int32(1)
					v136 = v121 - v125
					v137 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(15921800))), 0, 1))))
					if v137 <= v136 {
						v120 = v135
						v121 = v136
						v125 = v137
						continue
					} else {
						break
					}
					break
				}
				v141 = v135
				v142 = v136
			} else {
				v141 = v115
				v142 = v114
			}
			v154 = base.B2i32(base.Ui32(int32(9)) < base.Ui32(v141))
			v156 = (v57>>(uint(v50)%64)+v54)*int64(400) + base.I64_extend_i32_s(v87<<(uint(int32(2))%32)+v77*int32(100)+v103) + base.I64_extend_i32_u(v154)
			if base.Ui64(v156-int64(2147483548)) < base.Ui64(int64(-4294967296)) {
				v225 = v38
			} else {
				v161 = int32(0)
				v172 = int32(306)
				if v114 < v172 {
					v176 = v114 + base.B2i32(v103 == v161)&(base.B2i32(v77 == v161)|base.B2i32(v87 != v161)) + int32(59)
				} else {
					v176 = v114 - v172
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v176
				v178 = base.I32_wrap_i64(v111)
				if v111 < int64(0) {
					v183 = v178 + int32(7)
				} else {
					v183 = v178
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v183
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v142 + int32(1)
				v188 = base.I32_wrap_i64(v49)
				if v49 < int64(0) {
					v193 = v188 + int32(86400)
				} else {
					v193 = v188
				}
				v195 = base.I32_div_u_s(v193, int32(3600))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v195
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = base.I32_wrap_i64(v156) + int32(100)
				v201 = int32(60)
				v202 = base.I32_div_u_s(v193, v201)
				v204 = base.I32_rem_u_s(v202, v201)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v204
				if base.Ui32(int32(9)) < base.Ui32(v141) {
					v208 = v141 - int32(12)
				} else {
					v208 = v141
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v208 + int32(2)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v193 - v202*int32(60)
				v225 = int32(0)
			}
		}
		if int32(0) <= v225 {
		} else {
			v233 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = int32(61)
		}
	} else {
		v233 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = int32(61)
	}
	return
}
func F___lookup_ipliteral(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int64
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v161 int32
	_ = v161
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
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
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v443 int32
	_ = v443
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v503 int32
	_ = v503
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v528 int32
	_ = v528
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v639 int32
	_ = v639
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v674 int32
	_ = v674
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v701 int32
	_ = v701
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v716 int32
	_ = v716
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v758 int32
	_ = v758
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v786 int32
	_ = v786
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v800 int32
	_ = v800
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
	var v826 int32
	_ = v826
	var v836 int32
	_ = v836
	var v840 int32
	_ = v840
	var v843 int64
	_ = v843
	var v851 int64
	_ = v851
	var v855 int32
	_ = v855
	var v865 int64
	_ = v865
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v874 int64
	_ = v874
	var v875 int32
	_ = v875
	var v878 int32
	_ = v878
	var v900 int64
	_ = v900
	var v908 int32
	_ = v908
	v14 = int64(0)
	v15 = m.G0
	v17 = v15 - int32(112)
	m.G0 = v17
	v20 = v17 + int32(108)
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	v28 = F_strtoul(m, l1, v23+int32(12), int32(0))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if l1 == v32 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v23 + int32(16)
	if int32(0) < v161 {
		goto L57
	} else {
		goto L58
	}
L4:
	;
	v161 = int32(0)
	goto L3
L5:
	;
	goto L6
L6:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v35 == int32(46) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v41 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v41-int32(48)) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	if v35 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v161 = int32(0)
	goto L3
L10:
	;
	v161 = int32(0)
	goto L3
L11:
	;
	goto L12
L12:
	;
	if v35 != 0 {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	if base.Ui32(int32(255)) < base.Ui32(v143) {
		goto L45
	} else {
		goto L46
	}
L14:
	;
	v138 = v126
	v139 = int32(base.Ui32(v132) >> (uint(int32(8)) % 32))
	v140 = v132 & int32(255)
	v143 = v131
	goto L13
L15:
	;
	v126 = int32(base.Ui32(v115) >> (uint(int32(16)) % 32))
	v131 = v120
	v132 = v115 & int32(65535)
	goto L14
L16:
	;
	v47 = int32(0)
	v49 = v32 + int32(1)
	v53 = F_strtoul(m, v49, v23+int32(12), v47)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L1
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v115 = v28 & int32(16777215)
	v120 = int32(base.Ui32(v28) >> (uint(int32(24)) % 32))
	goto L15
L19:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if v55 == v49 {
		v161 = v47
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	if v57 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v61 = base.B2i32(v57 != int32(46))
	goto L23
L22:
	;
	v61 = int32(0)
	goto L23
L23:
	;
	if v61 != 0 {
		v161 = v47
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v62 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v62-int32(48)) {
		v161 = v47
		goto L3
	} else {
		goto L25
	}
L25:
	;
	if v57 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v115 = v53
	v120 = v28
	goto L15
L27:
	;
	goto L28
L28:
	;
	v70 = v55 + int32(1)
	v74 = F_strtoul(m, v70, v23+int32(12), int32(0))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if v76 == v70 {
		v161 = v47
		goto L3
	} else {
		goto L30
	}
L30:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 1))))
	if v78 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v82 = base.B2i32(v78 != int32(46))
	goto L33
L32:
	;
	v82 = int32(0)
	goto L33
L33:
	;
	if v82 != 0 {
		v161 = v47
		goto L3
	} else {
		goto L34
	}
L34:
	;
	v83 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v83-int32(48)) {
		v161 = v47
		goto L3
	} else {
		goto L35
	}
L35:
	;
	if v78 == int32(0) {
		v126 = v53
		v131 = v28
		v132 = v74
		goto L14
	} else {
		goto L36
	}
L36:
	;
	v91 = v76 + int32(1)
	v95 = F_strtoul(m, v91, v23+int32(12), int32(0))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4)))
	if v97 == v91 {
		v161 = v47
		goto L3
	} else {
		goto L38
	}
L38:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 1))))
	if v99 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v103 = base.B2i32(v99 != int32(46))
	goto L41
L40:
	;
	v103 = int32(0)
	goto L41
L41:
	;
	if v103 != 0 {
		v161 = v47
		goto L3
	} else {
		goto L42
	}
L42:
	;
	v104 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v104-int32(48)) {
		v161 = v47
		goto L3
	} else {
		goto L43
	}
L43:
	;
	if v99 == int32(0) {
		v138 = v53
		v139 = v74
		v140 = v95
		v143 = v28
		goto L13
	} else {
		goto L44
	}
L44:
	;
	v161 = v47
	goto L3
L45:
	;
	v161 = int32(0)
	goto L3
L46:
	;
	goto L47
L47:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v143)
	if base.Ui32(int32(255)) < base.Ui32(v138) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v161 = int32(0)
	goto L3
L49:
	;
	goto L50
L50:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))) = uint8(v138)
	if base.Ui32(int32(255)) < base.Ui32(v139) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v161 = int32(0)
	goto L3
L52:
	;
	goto L53
L53:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))) = uint8(v139)
	if base.Ui32(int32(255)) < base.Ui32(v140) {
		v161 = int32(0)
		goto L3
	} else {
		goto L54
	}
L54:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))) = uint8(v140)
	v161 = int32(1)
	goto L3
L55:
	;
	m.G0 = v17 + int32(112)
	return v908
L56:
	;
	v908 = int32(1)
	goto L55
L57:
	;
	if l2 == int32(2) {
		v908 = int32(-2)
		goto L55
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v180 = int32(37)
	v181 = F___strchrnul(m, l1, v180)
	mBase = m.M
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))))
	if v183 == v180 {
		goto L63
	} else {
		goto L64
	}
L60:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v176
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(1)
	goto L56
L61:
	;
	v207 = v17 + int32(92)
	v208 = int32(0)
	v213 = m.G0
	v215 = v213 - int32(16)
	switch int32(1) {
	case 0:
		goto L75
	case 1:
		goto L73
	default:
		goto L74
	}
L62:
	;
	if v187 == int32(0) {
		v203 = l1
		goto L61
	} else {
		goto L66
	}
L63:
	;
	v187 = v181
	goto L65
L64:
	;
	v187 = int32(0)
	goto L65
L65:
	;
	goto L62
L66:
	;
	v190 = v187 - l1
	if int32(63) < v190 {
		v203 = l1
		goto L61
	} else {
		goto L67
	}
L67:
	;
	if v190 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	base.MemoryCopy(m, v17+int32(16), l1, v190)
	goto L70
L69:
	;
	goto L70
L70:
	;
	v197 = v17 + int32(16)
	v199 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v190)), 0, 1))) = uint8(v199)
	v203 = v197
	goto L61
L71:
	;
	if v836 <= int32(0) {
		goto L237
	} else {
		goto L238
	}
L72:
	;
	v836 = v826
	goto L71
L73:
	;
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))))
	if v388 == int32(58) {
		goto L127
	} else {
		goto L128
	}
L74:
	;
	v384 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4))) = int32(5)
	v836 = int32(-1)
	goto L71
L75:
	;
	v218 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))))
	v220 = v218 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v220) {
		v826 = v208
		goto L72
	} else {
		goto L76
	}
L76:
	;
	v223 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 1, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v223-int32(48)) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v250 = v220
	v252 = int32(1)
	goto L79
L78:
	;
	if v218 == int32(48) {
		v826 = v208
		goto L72
	} else {
		goto L80
	}
L79:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))) = uint8(v250)
	v254 = v203 + v252
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
	if v255 != int32(46) {
		v826 = v208
		goto L72
	} else {
		goto L88
	}
L80:
	;
	v231 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 2, 1))))
	v232 = int32(48)
	v233 = v231 - v232
	v234 = int32(10)
	v238 = v220*v234 + v223 - v232
	v243 = base.B2i32(base.Ui32(v233) < base.Ui32(v234))
	if base.Ui32(v233) < base.Ui32(v234) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v244 = v233 + v238*v234
	goto L83
L82:
	;
	v244 = v238
	goto L83
L83:
	;
	if base.Ui32(int32(255)) < base.Ui32(v244) {
		v826 = v208
		goto L72
	} else {
		goto L84
	}
L84:
	;
	if base.Ui32(v233) < base.Ui32(v234) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v249 = int32(3)
	goto L87
L86:
	;
	v249 = int32(2)
	goto L87
L87:
	;
	v250 = v244
	v252 = v249
	goto L79
L88:
	;
	v259 = v254 + int32(1)
	v260 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))))
	v262 = v260 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v262) {
		v826 = v208
		goto L72
	} else {
		goto L89
	}
L89:
	;
	v265 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 2, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v265-int32(48)) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v293 = v262
	v294 = int32(1)
	goto L92
L91:
	;
	if v260 == int32(48) {
		v826 = v208
		goto L72
	} else {
		goto L93
	}
L92:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 1, 1))) = uint8(v293)
	v296 = v294 + v259
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 1))))
	if v297 != int32(46) {
		v826 = v208
		goto L72
	} else {
		goto L101
	}
L93:
	;
	v273 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 3, 1))))
	v274 = int32(48)
	v275 = v273 - v274
	v276 = int32(10)
	v280 = v262*v276 + v265 - v274
	v285 = base.B2i32(base.Ui32(v275) < base.Ui32(v276))
	if base.Ui32(v275) < base.Ui32(v276) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v286 = v275 + v280*v276
	goto L96
L95:
	;
	v286 = v280
	goto L96
L96:
	;
	if base.Ui32(int32(255)) < base.Ui32(v286) {
		v826 = v208
		goto L72
	} else {
		goto L97
	}
L97:
	;
	if base.Ui32(v275) < base.Ui32(v276) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v291 = int32(3)
	goto L100
L99:
	;
	v291 = int32(2)
	goto L100
L100:
	;
	v293 = v286
	v294 = v291
	goto L92
L101:
	;
	v301 = v296 + int32(1)
	v302 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))))
	v304 = v302 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v304) {
		v826 = v208
		goto L72
	} else {
		goto L102
	}
L102:
	;
	v307 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 2, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v307-int32(48)) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v335 = v304
	v336 = int32(1)
	goto L105
L104:
	;
	if v302 == int32(48) {
		v826 = v208
		goto L72
	} else {
		goto L106
	}
L105:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 2, 1))) = uint8(v335)
	v338 = v336 + v301
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))))
	if v339 != int32(46) {
		v826 = v208
		goto L72
	} else {
		goto L114
	}
L106:
	;
	v315 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 3, 1))))
	v316 = int32(48)
	v317 = v315 - v316
	v318 = int32(10)
	v322 = v304*v318 + v307 - v316
	v327 = base.B2i32(base.Ui32(v317) < base.Ui32(v318))
	if base.Ui32(v317) < base.Ui32(v318) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v328 = v317 + v322*v318
	goto L109
L108:
	;
	v328 = v322
	goto L109
L109:
	;
	if base.Ui32(int32(255)) < base.Ui32(v328) {
		v826 = v208
		goto L72
	} else {
		goto L110
	}
L110:
	;
	if base.Ui32(v317) < base.Ui32(v318) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v333 = int32(3)
	goto L113
L112:
	;
	v333 = int32(2)
	goto L113
L113:
	;
	v335 = v328
	v336 = v333
	goto L105
L114:
	;
	v343 = v338 + int32(1)
	v344 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))))
	v346 = v344 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v346) {
		v826 = v208
		goto L72
	} else {
		goto L115
	}
L115:
	;
	v350 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 2, 1))))
	if base.Ui32(v350-int32(48)) <= base.Ui32(int32(9)) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	if v344 == int32(48) {
		v826 = v208
		goto L72
	} else {
		goto L119
	}
L117:
	;
	v377 = v346
	v378 = int32(1)
	goto L118
L118:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 3, 1))) = uint8(v377)
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v378)), 0, 1))))
	v836 = base.B2i32(v381 == int32(0))
	goto L71
L119:
	;
	v357 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 3, 1))))
	v358 = int32(48)
	v359 = v357 - v358
	v360 = int32(10)
	v364 = v346*v360 + v350 - v358
	v369 = base.B2i32(base.Ui32(v359) < base.Ui32(v360))
	if base.Ui32(v359) < base.Ui32(v360) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v370 = v359 + v364*v360
	goto L122
L121:
	;
	v370 = v364
	goto L122
L122:
	;
	if base.Ui32(int32(255)) < base.Ui32(v370) {
		v826 = v208
		goto L72
	} else {
		goto L123
	}
L123:
	;
	if base.Ui32(v359) < base.Ui32(v360) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v375 = int32(3)
	goto L126
L125:
	;
	v375 = int32(2)
	goto L126
L126:
	;
	v377 = v370
	v378 = v375
	goto L118
L127:
	;
	v391 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 1, 1))))
	if v391 != int32(58) {
		goto L130
	} else {
		goto L131
	}
L128:
	;
	v397 = v203
	goto L129
L129:
	;
	v400 = int32(0)
	v401 = v397
	v403 = v388
	v407 = int32(-1)
	goto L133
L130:
	;
	v836 = int32(0)
	goto L71
L131:
	;
	goto L132
L132:
	;
	v397 = v203 + int32(1)
	goto L129
L133:
	;
	v412 = int32(0)
	if base.B2i32(v403&int32(255) == int32(58))&base.B2i32(v407 < v412) == v412 {
		goto L143
	} else {
		goto L144
	}
L134:
	;
	v653 = int32(0)
	v654 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 1))))
	v656 = v654 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v656) {
		v826 = v653
		goto L72
	} else {
		goto L186
	}
L135:
	;
	goto L134
L136:
	;
	v400 = v400 + int32(1)
	v401 = v648
	v403 = v647
	v407 = v650
	goto L133
L137:
	;
	v646 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 1, 1))))
	v647 = v646
	v648 = v518 + int32(1)
	v650 = v407
	goto L136
L138:
	;
	if v547 < int32(0) {
		goto L175
	} else {
		goto L176
	}
L139:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215|v400&int32(7)<<(uint(int32(1))%32))), 0, 2))) = uint16(v508)
	v518 = v401 + v511
	v519 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 1))))
	if v519 == int32(0) {
		goto L166
	} else {
		goto L167
	}
L140:
	;
	v466 = int32(4)
	v468 = v465 + v430<<(uint(v466)%32)
	v471 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 2, 1))))
	v473 = v471 - int32(48)
	if base.Ui32(int32(10)) <= base.Ui32(v473) {
		goto L158
	} else {
		goto L159
	}
L141:
	;
	v465 = v437 - int32(87)
	goto L140
L142:
	;
	v836 = int32(0)
	goto L71
L143:
	;
	v417 = base.I32_extend8_s(v403)
	v419 = v417 - int32(48)
	if base.Ui32(int32(10)) <= base.Ui32(v419) {
		goto L146
	} else {
		goto L147
	}
L144:
	;
	goto L145
L145:
	;
	v443 = int32(1)
	v449 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215|v400&int32(7)<<(uint(v443)%32))), 0, 2))) = uint16(v449)
	v452 = v401 + v443
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 1, 1))))
	if v453 == v449 {
		goto L152
	} else {
		goto L153
	}
L146:
	;
	v423 = v417 | int32(32)
	if base.Ui32(int32(5)) < base.Ui32(v423-int32(97)) {
		goto L142
	} else {
		goto L149
	}
L147:
	;
	v430 = v419
	goto L148
L148:
	;
	v431 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 1, 1))))
	v433 = v431 - int32(48)
	if base.Ui32(v433) < base.Ui32(int32(10)) {
		v465 = v433
		goto L140
	} else {
		goto L150
	}
L149:
	;
	v430 = v423 - int32(87)
	goto L148
L150:
	;
	v437 = v431 | int32(32)
	if base.Ui32(v437-int32(97)) <= base.Ui32(int32(5)) {
		goto L141
	} else {
		goto L151
	}
L151:
	;
	v508 = v430
	v511 = int32(1)
	goto L139
L152:
	;
	v542 = v400
	v543 = v452
	v546 = v443
	v547 = v400
	goto L138
L153:
	;
	goto L154
L154:
	;
	if v400 != int32(7) {
		v647 = v453
		v648 = v452
		v650 = v400
		goto L136
	} else {
		goto L155
	}
L155:
	;
	goto L142
L156:
	;
	v508 = v486
	v511 = int32(3)
	goto L139
L157:
	;
	v508 = v468
	v511 = int32(2)
	goto L139
L158:
	;
	v477 = v471 | int32(32)
	if base.Ui32(int32(5)) < base.Ui32(v477-int32(97)) {
		goto L157
	} else {
		goto L161
	}
L159:
	;
	v485 = v473
	goto L160
L160:
	;
	v486 = v468<<(uint(v466)%32) + v485
	v489 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 3, 1))))
	v491 = v489 - int32(48)
	if base.Ui32(int32(10)) <= base.Ui32(v491) {
		goto L162
	} else {
		goto L163
	}
L161:
	;
	v485 = v477 - int32(87)
	goto L160
L162:
	;
	v495 = v489 | int32(32)
	if base.Ui32(int32(5)) < base.Ui32(v495-int32(97)) {
		goto L156
	} else {
		goto L165
	}
L163:
	;
	v503 = v491
	goto L164
L164:
	;
	v508 = v486<<(uint(int32(4))%32) + v503
	v511 = int32(4)
	goto L139
L165:
	;
	v503 = v495 - int32(87)
	goto L164
L166:
	;
	v522 = int32(1)
	if int32(0) <= v407 {
		v542 = v400
		v543 = v401
		v546 = v522
		v547 = v407
		goto L138
	} else {
		goto L169
	}
L167:
	;
	goto L168
L168:
	;
	v528 = int32(0)
	if v400 == int32(7) {
		v826 = v528
		goto L72
	} else {
		goto L171
	}
L169:
	;
	if v400 == int32(7) {
		v542 = v400
		v543 = v401
		v546 = v522
		v547 = v407
		goto L138
	} else {
		goto L170
	}
L170:
	;
	v836 = int32(0)
	goto L71
L171:
	;
	if v519 == int32(58) {
		goto L137
	} else {
		goto L172
	}
L172:
	;
	if v519 != int32(46) {
		v826 = v528
		goto L72
	} else {
		goto L173
	}
L173:
	;
	if base.B2i32(v407 < int32(0))&base.B2i32(base.Ui32(v400) <= base.Ui32(int32(5))) != 0 {
		v826 = v528
		goto L72
	} else {
		goto L174
	}
L174:
	;
	v542 = v400 + int32(1)
	v543 = v401
	v546 = v528
	v547 = v407
	goto L138
L175:
	;
	v585 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 2))))
	v586 = int32(8)
	v590 = v585<<(uint(v586)%32) | int32(base.Ui32(v585)>>(uint(v586)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 2))) = uint16(v590)
	v592 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 2, 2))))
	v597 = v592<<(uint(v586)%32) | int32(base.Ui32(v592)>>(uint(v586)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 2, 2))) = uint16(v597)
	v599 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 4, 2))))
	v604 = v599<<(uint(v586)%32) | int32(base.Ui32(v599)>>(uint(v586)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 4, 2))) = uint16(v604)
	v606 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 6, 2))))
	v611 = v606<<(uint(v586)%32) | int32(base.Ui32(v606)>>(uint(v586)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 6, 2))) = uint16(v611)
	v613 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 2))))
	v618 = v613<<(uint(v586)%32) | int32(base.Ui32(v613)>>(uint(v586)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 8, 2))) = uint16(v618)
	v620 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 10, 2))))
	v625 = v620<<(uint(v586)%32) | int32(base.Ui32(v620)>>(uint(v586)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 10, 2))) = uint16(v625)
	v627 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 12, 2))))
	v632 = v627<<(uint(v586)%32) | int32(base.Ui32(v627)>>(uint(v586)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 12, 2))) = uint16(v632)
	v634 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 14, 2))))
	v639 = v634<<(uint(v586)%32) | int32(base.Ui32(v634)>>(uint(v586)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 14, 2))) = uint16(v639)
	if v546 == int32(0) {
		goto L135
	} else {
		goto L185
	}
L176:
	;
	v554 = (v542-v547)<<(uint(int32(1))%32) + int32(2)
	if v554 != 0 {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v555 = int32(1)
	v557 = v215 + v547<<(uint(v555)%32)
	base.MemoryCopy(m, v557-v542<<(uint(v555)%32)+int32(14), v557, v554)
	goto L179
L178:
	;
	goto L179
L179:
	;
	if int32(6) < v542 {
		goto L175
	} else {
		goto L180
	}
L180:
	;
	v567 = int32(1)
	v569 = int32(7) - v542
	if v569 <= v567 {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v572 = v567
	goto L183
L182:
	;
	v572 = v569
	goto L183
L183:
	;
	v574 = v572 << (uint(int32(1)) % 32)
	if v574 == int32(0) {
		goto L175
	} else {
		goto L184
	}
L184:
	;
	base.MemoryFill(m, v215+v547<<(uint(int32(1))%32), int32(0), v574)
	goto L175
L185:
	;
	v836 = int32(1)
	goto L71
L186:
	;
	v659 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 1, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v659-int32(48)) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v686 = v656
	v688 = int32(1)
	goto L189
L188:
	;
	if v654 == int32(48) {
		v826 = v653
		goto L72
	} else {
		goto L190
	}
L189:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 12, 1))) = uint8(v686)
	v690 = v543 + v688
	v691 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 0, 1))))
	if v691 != int32(46) {
		v826 = v653
		goto L72
	} else {
		goto L198
	}
L190:
	;
	v667 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 2, 1))))
	v668 = int32(48)
	v669 = v667 - v668
	v670 = int32(10)
	v674 = v656*v670 + v659 - v668
	v679 = base.B2i32(base.Ui32(v669) < base.Ui32(v670))
	if base.Ui32(v669) < base.Ui32(v670) {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v680 = v669 + v674*v670
	goto L193
L192:
	;
	v680 = v674
	goto L193
L193:
	;
	if base.Ui32(int32(255)) < base.Ui32(v680) {
		v826 = v653
		goto L72
	} else {
		goto L194
	}
L194:
	;
	if base.Ui32(v669) < base.Ui32(v670) {
		goto L195
	} else {
		goto L196
	}
L195:
	;
	v685 = int32(3)
	goto L197
L196:
	;
	v685 = int32(2)
	goto L197
L197:
	;
	v686 = v680
	v688 = v685
	goto L189
L198:
	;
	v695 = v690 + int32(1)
	v696 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v695)), 0, 1))))
	v698 = v696 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v698) {
		v826 = v653
		goto L72
	} else {
		goto L199
	}
L199:
	;
	v701 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 2, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v701-int32(48)) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v729 = v698
	v730 = int32(1)
	goto L202
L201:
	;
	if v696 == int32(48) {
		v826 = v653
		goto L72
	} else {
		goto L203
	}
L202:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 13, 1))) = uint8(v729)
	v732 = v730 + v695
	v733 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 0, 1))))
	if v733 != int32(46) {
		v826 = v653
		goto L72
	} else {
		goto L211
	}
L203:
	;
	v709 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v690)), 3, 1))))
	v710 = int32(48)
	v711 = v709 - v710
	v712 = int32(10)
	v716 = v698*v712 + v701 - v710
	v721 = base.B2i32(base.Ui32(v711) < base.Ui32(v712))
	if base.Ui32(v711) < base.Ui32(v712) {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v722 = v711 + v716*v712
	goto L206
L205:
	;
	v722 = v716
	goto L206
L206:
	;
	if base.Ui32(int32(255)) < base.Ui32(v722) {
		v826 = v653
		goto L72
	} else {
		goto L207
	}
L207:
	;
	if base.Ui32(v711) < base.Ui32(v712) {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v727 = int32(3)
	goto L210
L209:
	;
	v727 = int32(2)
	goto L210
L210:
	;
	v729 = v722
	v730 = v727
	goto L202
L211:
	;
	v737 = v732 + int32(1)
	v738 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 0, 1))))
	v740 = v738 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v740) {
		v826 = v653
		goto L72
	} else {
		goto L212
	}
L212:
	;
	v743 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 2, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v743-int32(48)) {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v771 = v740
	v772 = int32(1)
	goto L215
L214:
	;
	if v738 == int32(48) {
		v826 = v653
		goto L72
	} else {
		goto L216
	}
L215:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 14, 1))) = uint8(v771)
	v774 = v772 + v737
	v775 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 1))))
	if v775 != int32(46) {
		v826 = v653
		goto L72
	} else {
		goto L224
	}
L216:
	;
	v751 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 3, 1))))
	v752 = int32(48)
	v753 = v751 - v752
	v754 = int32(10)
	v758 = v740*v754 + v743 - v752
	v763 = base.B2i32(base.Ui32(v753) < base.Ui32(v754))
	if base.Ui32(v753) < base.Ui32(v754) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v764 = v753 + v758*v754
	goto L219
L218:
	;
	v764 = v758
	goto L219
L219:
	;
	if base.Ui32(int32(255)) < base.Ui32(v764) {
		v826 = v653
		goto L72
	} else {
		goto L220
	}
L220:
	;
	if base.Ui32(v753) < base.Ui32(v754) {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	v769 = int32(3)
	goto L223
L222:
	;
	v769 = int32(2)
	goto L223
L223:
	;
	v771 = v764
	v772 = v769
	goto L215
L224:
	;
	v779 = v774 + int32(1)
	v780 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 0, 1))))
	v782 = v780 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v782) {
		v826 = v653
		goto L72
	} else {
		goto L225
	}
L225:
	;
	v786 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 2, 1))))
	if base.Ui32(v786-int32(48)) <= base.Ui32(int32(9)) {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	if v780 == int32(48) {
		v826 = v653
		goto L72
	} else {
		goto L229
	}
L227:
	;
	v813 = v782
	v814 = int32(1)
	goto L228
L228:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 15, 1))) = uint8(v813)
	v817 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779+v814)), 0, 1))))
	v826 = base.B2i32(v817 == int32(0))
	goto L72
L229:
	;
	v793 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 3, 1))))
	v794 = int32(48)
	v795 = v793 - v794
	v796 = int32(10)
	v800 = v782*v796 + v786 - v794
	v805 = base.B2i32(base.Ui32(v795) < base.Ui32(v796))
	if base.Ui32(v795) < base.Ui32(v796) {
		goto L230
	} else {
		goto L231
	}
L230:
	;
	v806 = v795 + v800*v796
	goto L232
L231:
	;
	v806 = v800
	goto L232
L232:
	;
	if base.Ui32(int32(255)) < base.Ui32(v806) {
		v826 = v653
		goto L72
	} else {
		goto L233
	}
L233:
	;
	if base.Ui32(v795) < base.Ui32(v796) {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	v811 = int32(3)
	goto L236
L235:
	;
	v811 = int32(2)
	goto L236
L236:
	;
	v813 = v806
	v814 = v811
	goto L228
L237:
	;
	v908 = int32(0)
	goto L55
L238:
	;
	goto L239
L239:
	;
	v840 = int32(-2)
	if l2 == int32(1) {
		v908 = v840
		goto L55
	} else {
		goto L240
	}
L240:
	;
	v843 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v843
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
	v851 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(100))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 8))) = v851
	if v187 == int32(0) {
		v900 = v14
		goto L241
	} else {
		goto L242
	}
L241:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = uint32(v900)
	goto L56
L242:
	;
	v855 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 1, 1))))
	if base.Ui32(v855-int32(48)) <= base.Ui32(int32(9)) {
		goto L244
	} else {
		goto L245
	}
L243:
	;
	v875 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 1))))
	v878 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 93, 1))))
	if base.B2i32(v875 == int32(254))&base.B2i32(v878 < int32(-64)) == int32(0) {
		goto L251
	} else {
		goto L252
	}
L244:
	;
	v865 = F_strtoull(m, v187+int32(1), v17+int32(12), int32(10))
	mBase = m.M
	v866 = m.ExcPending
	if v866 != 0 {
		goto L1
	} else {
		goto L247
	}
L245:
	;
	goto L246
L246:
	;
	v871 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	if v871 == int32(0) {
		v900 = v14
		goto L241
	} else {
		goto L250
	}
L247:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v868 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 0, 1))))
	if v868 != 0 {
		v874 = v865
		goto L243
	} else {
		goto L248
	}
L248:
	;
	if base.Ui64(v865) <= base.Ui64(int64(4294967295)) {
		v900 = v865
		goto L241
	} else {
		goto L249
	}
L249:
	;
	v908 = v840
	goto L55
L250:
	;
	v874 = v14
	goto L243
L251:
	;
	if v875 != int32(255) {
		v908 = v840
		goto L55
	} else {
		goto L254
	}
L252:
	;
	goto L253
L253:
	;
	if base.Ui64(v874-int64(4294967296)) < base.Ui64(int64(-4294967295)) {
		v908 = v840
		goto L55
	} else {
		goto L257
	}
L254:
	;
	if v878&int32(15) != int32(2) {
		v908 = v840
		goto L55
	} else {
		goto L255
	}
L255:
	;
	if base.Ui64(int64(-4294967295)) <= base.Ui64(v874-int64(4294967296)) {
		v900 = v874
		goto L241
	} else {
		goto L256
	}
L256:
	;
	v908 = v840
	goto L55
L257:
	;
	v900 = v874
	goto L241
}
func F_list_length(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v2 = int32(0)
	if l0 == v2 {
		return int32(0)
	} else {
		v7 = l0
		v8 = v2
		for {
			v10 = v8 + int32(1)
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
			if v11 != 0 {
				v7 = v11
				v8 = v10
				continue
			} else {
				break
			}
			break
		}
		return v10
	}
}
func F_ll2str(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v24 int32
	_ = v24
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v40 int64
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	var v66 int64
	_ = v66
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v83 int32
	_ = v83
	var v87 int64
	_ = v87
	var v89 int32
	_ = v89
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v154 int32
	_ = v154
	v11 = m.G0
	v13 = v11 - int32(80)
	if l2 < int32(0) {
		if base.Ui32(l2+int32(1)) < base.Ui32(int32(-61)) {
			return int32(0)
		} else {
			if l0 < int64(0) {
				v24 = int32(45)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v24)
				v30 = int64(0) - l0
				v31 = l1 + int32(1)
			} else {
				v30 = l0
				v31 = l1
			}
			v40 = v30
			v41 = v31
			v42 = int32(0) - l2
			if v40 == int64(0) {
				v45 = int32(48)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))) = uint16(v45)
				return v41 + int32(1)
			} else {
				if l3 != 0 {
					v53 = int32(9692512)
				} else {
					v53 = int32(9692560)
				}
				if base.Ui32(l2-int32(37)) < base.Ui32(int32(-73)) {
					v58 = int32(9692448)
				} else {
					v58 = v53
				}
				v59 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 1))) = uint8(v59)
				v62 = v13 - int32(-64)
				if base.Ui64(int64(2147483648)) <= base.Ui64(v40) {
					v65 = base.I64_extend_i32_u(v42)
					v66 = v40
					v68 = v62
					for {
						v77 = v68 - int32(1)
						v78 = base.I64_div_u_s(v66, v65)
						v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+base.I32_wrap_i64(v66-v78*v65))), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v83)
						if base.Ui64(int64(2147483647)) < base.Ui64(v78) {
							v66 = v78
							v68 = v77
							continue
						} else {
							break
						}
						break
					}
					v87 = v78
					v89 = v77
				} else {
					v87 = v40
					v89 = v62
				}
				v102 = base.I32_wrap_i64(v87)
				v104 = v89 + int32(1)
				for {
					v112 = base.I32_div_u_s(v102, v42)
					v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+(v102-v112*v42)&int32(255))), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104-int32(2))), 0, 1))) = uint8(v118)
					v121 = v104 - int32(1)
					if base.Ui32(v42) <= base.Ui32(v102) {
						v102 = v112
						v104 = v121
						continue
					} else {
						break
					}
					break
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v118)
				if v118 != 0 {
					v127 = int32(0)
					for {
						v136 = int32(1)
						v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+v121)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v127+v136)), 0, 1))) = uint8(v139)
						v142 = v127 + v136
						if v139 != 0 {
							v127 = v142
							continue
						} else {
							break
						}
						break
					}
					v154 = v41 + v142
				} else {
					v154 = v41
				}
				return v154
			}
		}
	} else {
		if base.Ui32(int32(-61)) <= base.Ui32(l2-int32(63)) {
			v40 = l0
			v41 = l1
			v42 = l2
			if v40 == int64(0) {
				v45 = int32(48)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 2))) = uint16(v45)
				return v41 + int32(1)
			} else {
				if l3 != 0 {
					v53 = int32(9692512)
				} else {
					v53 = int32(9692560)
				}
				if base.Ui32(l2-int32(37)) < base.Ui32(int32(-73)) {
					v58 = int32(9692448)
				} else {
					v58 = v53
				}
				v59 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 1))) = uint8(v59)
				v62 = v13 - int32(-64)
				if base.Ui64(int64(2147483648)) <= base.Ui64(v40) {
					v65 = base.I64_extend_i32_u(v42)
					v66 = v40
					v68 = v62
					for {
						v77 = v68 - int32(1)
						v78 = base.I64_div_u_s(v66, v65)
						v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+base.I32_wrap_i64(v66-v78*v65))), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))) = uint8(v83)
						if base.Ui64(int64(2147483647)) < base.Ui64(v78) {
							v66 = v78
							v68 = v77
							continue
						} else {
							break
						}
						break
					}
					v87 = v78
					v89 = v77
				} else {
					v87 = v40
					v89 = v62
				}
				v102 = base.I32_wrap_i64(v87)
				v104 = v89 + int32(1)
				for {
					v112 = base.I32_div_u_s(v102, v42)
					v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+(v102-v112*v42)&int32(255))), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104-int32(2))), 0, 1))) = uint8(v118)
					v121 = v104 - int32(1)
					if base.Ui32(v42) <= base.Ui32(v102) {
						v102 = v112
						v104 = v121
						continue
					} else {
						break
					}
					break
				}
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v118)
				if v118 != 0 {
					v127 = int32(0)
					for {
						v136 = int32(1)
						v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+v121)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v127+v136)), 0, 1))) = uint8(v139)
						v142 = v127 + v136
						if v139 != 0 {
							v127 = v142
							continue
						} else {
							break
						}
						break
					}
					v154 = v41 + v142
				} else {
					v154 = v41
				}
				return v154
			}
		} else {
			return int32(0)
		}
	}
}
func F_llstr(m *base.Module, l0 int64, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v23 int32
	_ = v23
	var v27 int64
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int64
	_ = v45
	var v50 int32
	_ = v50
	var v56 int64
	_ = v56
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	v8 = m.G0
	v10 = v8 - int32(80)
	if int64(0) <= l0 {
		if l0 != int64(0) {
			v27 = l0
			v28 = l1
			v29 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 1))) = uint8(v29)
			v32 = v10 - int32(-64)
			if base.Ui64(int64(2147483648)) <= base.Ui64(v27) {
				v35 = v27
				v38 = v32
				for {
					v43 = v38 - int32(1)
					v45 = base.I64_div_u_s(v35, int64(10))
					v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v35+v45*int64(4294967286)))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v50)
					if base.Ui64(int64(21474836479)) < base.Ui64(v35) {
						v35 = v45
						v38 = v43
						continue
					} else {
						break
					}
					break
				}
				if base.Ui64(v35) < base.Ui64(int64(10)) {
					v87 = v43
				} else {
					v56 = v45
					v59 = v43
					v66 = base.I32_wrap_i64(v56)
					v67 = v59
					for {
						v72 = v67 - int32(1)
						v74 = base.I32_div_u_s(v66, int32(10))
						v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74*int32(246)+v66)&int32(255))), 9692512, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
						if base.Ui32(int32(9)) < base.Ui32(v66) {
							v66 = v74
							v67 = v72
							continue
						} else {
							break
						}
						break
					}
					v87 = v72
				}
			} else {
				v56 = v27
				v59 = v32
				v66 = base.I32_wrap_i64(v56)
				v67 = v59
				for {
					v72 = v67 - int32(1)
					v74 = base.I32_div_u_s(v66, int32(10))
					v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74*int32(246)+v66)&int32(255))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
					if base.Ui32(int32(9)) < base.Ui32(v66) {
						v66 = v74
						v67 = v72
						continue
					} else {
						break
					}
					break
				}
				v87 = v72
			}
			v95 = v28 - int32(1)
			v96 = v87
			for {
				v100 = int32(1)
				v101 = v95 + v100
				v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))) = uint8(v102)
				if v102 != 0 {
					v95 = v101
					v96 = v96 + v100
					continue
				} else {
					break
				}
				break
			}
		} else {
			v23 = int32(48)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v23)
		}
	} else {
		v15 = int32(45)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v15)
		v27 = int64(0) - l0
		v28 = l1 + int32(1)
		v29 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 1))) = uint8(v29)
		v32 = v10 - int32(-64)
		if base.Ui64(int64(2147483648)) <= base.Ui64(v27) {
			v35 = v27
			v38 = v32
			for {
				v43 = v38 - int32(1)
				v45 = base.I64_div_u_s(v35, int64(10))
				v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v35+v45*int64(4294967286)))), 9692512, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v50)
				if base.Ui64(int64(21474836479)) < base.Ui64(v35) {
					v35 = v45
					v38 = v43
					continue
				} else {
					break
				}
				break
			}
			if base.Ui64(v35) < base.Ui64(int64(10)) {
				v87 = v43
			} else {
				v56 = v45
				v59 = v43
				v66 = base.I32_wrap_i64(v56)
				v67 = v59
				for {
					v72 = v67 - int32(1)
					v74 = base.I32_div_u_s(v66, int32(10))
					v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74*int32(246)+v66)&int32(255))), 9692512, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
					if base.Ui32(int32(9)) < base.Ui32(v66) {
						v66 = v74
						v67 = v72
						continue
					} else {
						break
					}
					break
				}
				v87 = v72
			}
		} else {
			v56 = v27
			v59 = v32
			v66 = base.I32_wrap_i64(v56)
			v67 = v59
			for {
				v72 = v67 - int32(1)
				v74 = base.I32_div_u_s(v66, int32(10))
				v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v74*int32(246)+v66)&int32(255))), 9692512, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))) = uint8(v80)
				if base.Ui32(int32(9)) < base.Ui32(v66) {
					v66 = v74
					v67 = v72
					continue
				} else {
					break
				}
				break
			}
			v87 = v72
		}
		v95 = v28 - int32(1)
		v96 = v87
		for {
			v100 = int32(1)
			v101 = v95 + v100
			v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))) = uint8(v102)
			if v102 != 0 {
				v95 = v101
				v96 = v96 + v100
				continue
			} else {
				break
			}
			break
		}
	}
	return l1
}
func F_lock_control_file(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545152, 0, 4)))
	m.G0 = v8 + int32(16)
	return int32(0)
}
