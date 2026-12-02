package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_CheckCertCRL(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 892, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 932, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 936, 4)))
	v11 = F_CheckCertCRL_ex(m, l0, l1+int32(84), l1+int32(860), v7, int32(0), v9, v10, l1)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		return v11
	}
}
func F_ParseCertRelative(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v175 int64
	_ = v175
	var v176 int64
	_ = v176
	var v177 int32
	_ = v177
	var v189 int32
	_ = v189
	var v192 int64
	_ = v192
	var v195 int64
	_ = v195
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v278 int64
	_ = v278
	var v279 int64
	_ = v279
	var v280 int32
	_ = v280
	var v292 int32
	_ = v292
	var v295 int64
	_ = v295
	var v298 int64
	_ = v298
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v337 int64
	_ = v337
	var v338 int64
	_ = v338
	var v341 int64
	_ = v341
	var v342 int64
	_ = v342
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v393 int64
	_ = v393
	var v394 int64
	_ = v394
	var v397 int64
	_ = v397
	var v398 int64
	_ = v398
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v492 int32
	_ = v492
	var v497 int32
	_ = v497
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v552 int32
	_ = v552
	var v556, v556__h uint64
	_, _ = v556, v556__h
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v609 int32
	_ = v609
	var v623 int32
	_ = v623
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v644 int32
	_ = v644
	var v656 int32
	_ = v656
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v664, v664__h uint64
	_, _ = v664, v664__h
	var v666 int32
	_ = v666
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v678, v678__h uint64
	_, _ = v678, v678__h
	var v679 int32
	_ = v679
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v693 int32
	_ = v693
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v708 int32
	_ = v708
	var v709 int32
	_ = v709
	var v718 int32
	_ = v718
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v725 int32
	_ = v725
	var v727 int32
	_ = v727
	var v732 int32
	_ = v732
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v764 int32
	_ = v764
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v799 int32
	_ = v799
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v841 int32
	_ = v841
	var v847 int32
	_ = v847
	var v860 int32
	_ = v860
	var v869 int32
	_ = v869
	var v872 int32
	_ = v872
	var v875 int32
	_ = v875
	var v878 int32
	_ = v878
	var v881 int32
	_ = v881
	var v893 int32
	_ = v893
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v901, v901__h uint64
	_, _ = v901, v901__h
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v915, v915__h uint64
	_, _ = v915, v915__h
	var v916 int32
	_ = v916
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v930 int32
	_ = v930
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v955 int32
	_ = v955
	var v957 int32
	_ = v957
	var v959 int32
	_ = v959
	var v962 int32
	_ = v962
	var v964 int32
	_ = v964
	var v969 int32
	_ = v969
	var v989 int32
	_ = v989
	var v992 int32
	_ = v992
	var v1001 int32
	_ = v1001
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1012 int32
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1023 int32
	_ = v1023
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1036 int32
	_ = v1036
	var v1058 int32
	_ = v1058
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1066 int32
	_ = v1066
	var v1073 int32
	_ = v1073
	var v1083 int32
	_ = v1083
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1092 int32
	_ = v1092
	v6 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(32)
	m.G0 = v15
	if l0 == v6 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v15 + int32(32)
	return v1092
L2:
	;
	v1092 = int32(-173)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v20 = int32(0)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1280, 4)))
	if v21 == v20 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if l2 != int32(5) {
		goto L261
	} else {
		goto L262
	}
L6:
	;
	v26 = int32(0)
	v29 = F_DecodeCertInternal(m, l0, l2, l0+int32(1312), v26, v26, v26)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v484 = v20
	goto L8
L8:
	;
	if l2 == int32(0) {
		v1073 = v484
		goto L5
	} else {
		goto L127
	}
L9:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	if v45&int32(144) != int32(128) {
		goto L19
	} else {
		goto L20
	}
L10:
	;
	return int32(0)
L11:
	;
	if base.Ui32(v29+int32(151)) <= base.Ui32(int32(1)) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4))) = v29
	if l2 != int32(5) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	if v29 < int32(0) {
		v1092 = v29
		goto L1
	} else {
		goto L18
	}
L15:
	;
	v41 = v29
	goto L17
L16:
	;
	v41 = int32(0)
	goto L17
L17:
	;
	v44 = v41
	goto L9
L18:
	;
	v44 = v29
	goto L9
L19:
	;
	if v45&int32(2) != 0 {
		v118 = v45
		v119 = v44
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1010, 1))))
	if v50&int32(4) == int32(0) {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v1092 = int32(-226)
	goto L1
L22:
	;
	if v118&int32(131072) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L23:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v58 == int32(0) {
		v118 = v45
		v119 = v44
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v61 == int32(0) {
		v118 = v45
		v119 = v44
		goto L22
	} else {
		goto L25
	}
L25:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v64 == int32(983531647) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if v115 != 0 {
		v1092 = v115
		goto L1
	} else {
		goto L44
	}
L27:
	;
	v68 = int32(65)
	v73 = int32(0)
	v75 = m.G0
	v77 = v75 - int32(112)
	m.G0 = v77
	v81 = F_wc_InitSha_ex(m, v77, v73, int32(-2))
	mBase = m.M
	if v81 == v73 {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	goto L29
L29:
	;
	v95 = int32(0)
	v97 = m.G0
	v99 = v97 - int32(112)
	m.G0 = v99
	v103 = F_wc_InitSha_ex(m, v99, v95, int32(-2))
	mBase = m.M
	if v103 == v95 {
		goto L38
	} else {
		goto L39
	}
L30:
	;
	v115 = v89
	goto L26
L31:
	;
	v84 = F_wc_ShaUpdate(m, v77, v58+v61-v68, v68)
	mBase = m.M
	if v84 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v89 = v81
	goto L33
L33:
	;
	m.G0 = v77 + int32(112)
	goto L30
L34:
	;
	v87 = F_wc_ShaFinal(m, v77, l0+int32(940))
	mBase = m.M
	v88 = v87
	goto L36
L35:
	;
	v88 = v84
	goto L36
L36:
	;
	v89 = v88
	goto L33
L37:
	;
	v115 = v111
	goto L26
L38:
	;
	v106 = F_wc_ShaUpdate(m, v99, v58, v61)
	mBase = m.M
	if v106 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	v111 = v103
	goto L40
L40:
	;
	m.G0 = v99 + int32(112)
	goto L37
L41:
	;
	v109 = F_wc_ShaFinal(m, v99, l0+int32(940))
	mBase = m.M
	v110 = v109
	goto L43
L42:
	;
	v110 = v106
	goto L43
L43:
	;
	v111 = v110
	goto L40
L44:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v118 = v116
	v119 = int32(0)
	goto L22
L45:
	;
	if v436&int32(32) != 0 {
		goto L112
	} else {
		goto L113
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = int32(0)
	if v118&int32(4) != 0 {
		goto L52
	} else {
		goto L53
	}
L47:
	;
	if l2 == int32(0) {
		v436 = v118
		goto L45
	} else {
		goto L48
	}
L48:
	;
	switch l1 - int32(6) {
	case 0, 11:
		v436 = v118
		goto L45
	default:
		goto L46
	}
L49:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v436 = v434
	goto L45
L50:
	;
	v350 = int32(0)
	v352 = l0 + int32(84)
	if l3 == v350 {
		v424 = v350
		goto L88
	} else {
		goto L89
	}
L51:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(100))), 0, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+int32(52))), 0, 4)))
	v337 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 8)))
	v338 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 36, 8)))
	v341 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 8)))
	v342 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 44, 8)))
	if base.I64_extend_i32_u(v331^v334)|(v337^v338)|(v341^v342) == int64(0) {
		goto L49
	} else {
		goto L86
	}
L52:
	;
	v135 = l0 + int32(964)
	v136 = int32(0)
	if l3 == v136 {
		v214 = v136
		goto L56
	} else {
		goto L57
	}
L53:
	;
	v230 = v118
	goto L54
L54:
	;
	if l2 == int32(3) {
		goto L50
	} else {
		goto L70
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = v214
	if v214 != 0 {
		v328 = v214
		goto L51
	} else {
		goto L68
	}
L56:
	;
	goto L55
L57:
	;
	if v135 == int32(0) {
		v214 = v136
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 3, 1))))
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 2, 1))))
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 1, 1))))
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	v153 = l3 + int32(92)
	v154 = F_wc_LockMutex(m, v153)
	mBase = m.M
	if v154 != 0 {
		v214 = v136
		goto L56
	} else {
		goto L59
	}
L59:
	;
	v165 = base.I32_rem_u_s(v150<<(uint(int32(16))%32)|v151<<(uint(int32(24))%32)|v149<<(uint(int32(8))%32)|v148, int32(11))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v165<<(uint(int32(2))%32))), 0, 4)))
	if v169 == int32(0) {
		v203 = v136
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v211 = F_wc_UnLockMutex(m, v153)
	mBase = m.M
	v214 = v203
	goto L56
L61:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(980))), 0, 4)))
	v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 8)))
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 8, 8)))
	v177 = v169
	goto L62
L62:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+int32(92))), 0, 4)))
	v192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 76, 8)))
	v195 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 84, 8)))
	if base.I64_extend_i32_u(v174^v189)|(v175^v192)|(v176^v195) == int64(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v203 = v136
	goto L60
L64:
	;
	v203 = v177
	goto L60
L65:
	;
	goto L66
L66:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 120, 4)))
	if v200 != 0 {
		v177 = v200
		goto L62
	} else {
		goto L67
	}
L67:
	;
	goto L63
L68:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 988, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 992, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 996, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1000, 4)))
	v227 = F_GetCAByAKID(m, l3, v223, v224, v225, v226)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = v227
	if v227 != 0 {
		v328 = v227
		goto L51
	} else {
		goto L69
	}
L69:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v230 = v229
	goto L54
L70:
	;
	if v230&int32(2) == int32(0) {
		goto L50
	} else {
		goto L71
	}
L71:
	;
	v238 = l0 + int32(940)
	v239 = int32(0)
	if l3 == v239 {
		v317 = v239
		goto L73
	} else {
		goto L74
	}
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = v317
	if v317 == int32(0) {
		goto L50
	} else {
		goto L85
	}
L73:
	;
	goto L72
L74:
	;
	if v238 == int32(0) {
		v317 = v239
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 3, 1))))
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 2, 1))))
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 1, 1))))
	v254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))))
	v256 = l3 + int32(92)
	v257 = F_wc_LockMutex(m, v256)
	mBase = m.M
	if v257 != 0 {
		v317 = v239
		goto L73
	} else {
		goto L76
	}
L76:
	;
	v268 = base.I32_rem_u_s(v253<<(uint(int32(16))%32)|v254<<(uint(int32(24))%32)|v252<<(uint(int32(8))%32)|v251, int32(11))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v268<<(uint(int32(2))%32))), 0, 4)))
	if v272 == int32(0) {
		v306 = v239
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v314 = F_wc_UnLockMutex(m, v256)
	mBase = m.M
	v317 = v306
	goto L73
L78:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(956))), 0, 4)))
	v278 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 8)))
	v279 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 8, 8)))
	v280 = v272
	goto L79
L79:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+int32(92))), 0, 4)))
	v295 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 76, 8)))
	v298 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 84, 8)))
	if base.I64_extend_i32_u(v277^v292)|(v278^v295)|(v279^v298) == int64(0) {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v306 = v239
	goto L77
L81:
	;
	v306 = v280
	goto L77
L82:
	;
	goto L83
L83:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 120, 4)))
	if v303 != 0 {
		v280 = v303
		goto L79
	} else {
		goto L84
	}
L84:
	;
	goto L80
L85:
	;
	v328 = v317
	goto L51
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = int32(0)
	goto L50
L87:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	if v428&int32(4) != 0 {
		goto L106
	} else {
		goto L107
	}
L88:
	;
	goto L87
L89:
	;
	v361 = l3 + int32(92)
	v362 = F_wc_LockMutex(m, v361)
	mBase = m.M
	if v362 != 0 {
		v424 = v350
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v369 = v350
	goto L91
L91:
	;
	v372 = int32(0)
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v369<<(uint(int32(2))%32))), 0, 4)))
	if v376 == v372 {
		v408 = v372
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v420 = F_wc_UnLockMutex(m, v361)
	mBase = m.M
	v424 = v408
	goto L88
L93:
	;
	if v408 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L94:
	;
	v381 = v376
	goto L95
L95:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(100))), 0, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381+int32(52))), 0, 4)))
	v393 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 8)))
	v394 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 36, 8)))
	v397 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 8, 8)))
	v398 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 44, 8)))
	if base.I64_extend_i32_u(v387^v390)|(v393^v394)|(v397^v398) == int64(0) {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v408 = v403
	goto L93
L97:
	;
	v403 = v381
	goto L99
L98:
	;
	v403 = int32(0)
	goto L99
L99:
	;
	if v403 != 0 {
		v408 = v403
		goto L93
	} else {
		goto L100
	}
L100:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 120, 4)))
	if v404 != 0 {
		v381 = v404
		goto L95
	} else {
		goto L101
	}
L101:
	;
	goto L96
L102:
	;
	if base.Ui32(v369) < base.Ui32(int32(10)) {
		v369 = v369 + int32(1)
		goto L91
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	goto L92
L105:
	;
	goto L104
L106:
	;
	v431 = v350
	goto L108
L107:
	;
	v431 = v424
	goto L108
L108:
	;
	if v424 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v432 = v431
	goto L111
L110:
	;
	v432 = v424
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4))) = v432
	v436 = v428
	goto L45
L112:
	;
	v439 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1006, 2))) = uint16(v439)
	goto L114
L113:
	;
	goto L114
L114:
	;
	if l1 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v484 = v119
	goto L8
L116:
	;
	if v436&int32(131216) != int32(144) {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1010, 1))))
	if v447&int32(4) == int32(0) {
		goto L115
	} else {
		goto L118
	}
L118:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4)))
	if v452 == int32(0) {
		goto L115
	} else {
		goto L119
	}
L119:
	;
	v455 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 12, 2))))
	if v455 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v458 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1006, 2))) = uint16(v458)
	if l2 == v458 {
		v1073 = v119
		goto L5
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	v466 = v455 - int32(1)
	v467 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1006, 2))))
	if base.Ui32(v467) <= base.Ui32(v466) {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	v1092 = int32(-238)
	goto L1
L124:
	;
	v469 = int32(-1)
	goto L126
L125:
	;
	v469 = int32(0)
	goto L126
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v469
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	v479 = (v467&v471 | v466&(v473^int32(-1))) & int32(255)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1006, 2))) = uint16(v479)
	goto L115
L127:
	;
	switch l1 - int32(6) {
	case 0, 11:
		v1073 = v484
		goto L5
	default:
		goto L128
	}
L128:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4)))
	if v492 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v1092 = int32(-188)
	goto L1
L130:
	;
	goto L131
L131:
	;
	v497 = base.B2i32(base.Ui32(int32(5)) < base.Ui32(l2))
	if base.Ui32(int32(5)) < base.Ui32(l2) {
		v524 = v484
		goto L132
	} else {
		goto L133
	}
L132:
	;
	if base.Ui32(int32(5)) < base.Ui32(l2) {
		v1073 = v524
		goto L5
	} else {
		goto L137
	}
L133:
	;
	if int32(1)<<(uint(l2)%32)&int32(42) == int32(0) {
		v524 = v484
		goto L132
	} else {
		goto L134
	}
L134:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 16, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 4, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v520 = F_ConfirmSignature(m, l0+int32(1252), v506+v507, v509-v507, v511, v512, v513, v514, v515, v516, v506+v517, v519, l0)
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L10
	} else {
		goto L135
	}
L135:
	;
	if v520 != 0 {
		v1092 = v520
		goto L1
	} else {
		goto L136
	}
L136:
	;
	v524 = int32(0)
	goto L132
L137:
	;
	if int32(1)<<(uint(l2)%32)&int32(58) == int32(0) {
		v1073 = v524
		goto L5
	} else {
		goto L138
	}
L138:
	;
	v532 = int32(-198)
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4)))
	if v533 == int32(0) {
		v1092 = v532
		goto L1
	} else {
		goto L139
	}
L139:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 32, 4)))
	if v536 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 28, 4)))
	if v539 == int32(0) {
		v1073 = v524
		goto L5
	} else {
		goto L143
	}
L141:
	;
	goto L142
L142:
	;
	v552 = v6
	goto L144
L143:
	;
	goto L142
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = int32(0)
	v556, v556__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(8), v556, v556__h)
	v561 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552+int32(15940752))), 0, 1))))
	switch v561 - int32(1) {
	case 0:
		goto L150
	case 1, 6:
		goto L151
	default:
		v1092 = v532
		goto L1
	case 3:
		goto L149
	case 5:
		goto L148
	}
L145:
	;
	v1073 = v524
	goto L5
L146:
	;
	if v593 != 0 {
		goto L154
	} else {
		goto L155
	}
L147:
	;
	v591 = int32(0)
	v593 = v588
	v594 = v591
	v596 = v591
	goto L146
L148:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v586 = int32(0)
	v593 = v585
	v594 = v586
	v596 = v586
	goto L146
L149:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
	if v576 == int32(0) {
		v588 = v575
		goto L147
	} else {
		goto L153
	}
L150:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1072, 4)))
	if v566 == int32(0) {
		v588 = v565
		goto L147
	} else {
		goto L152
	}
L151:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v588 = v564
	goto L147
L152:
	;
	v569 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v569
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v566
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v572
	v593 = v565
	v594 = v572
	v596 = v569
	goto L146
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v576
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v582
	v593 = v575
	v594 = v582
	v596 = int32(1)
	goto L146
L154:
	;
	v598 = v593
	goto L157
L155:
	;
	goto L156
L156:
	;
	v841 = int32(0)
	if v596^int32(1)|base.B2i32(v594 <= v841) == v841 {
		goto L210
	} else {
		goto L211
	}
L157:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 4, 4)))
	if v561 == v609 {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	goto L156
L159:
	;
	if v536 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L160:
	;
	goto L161
L161:
	;
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 0, 4)))
	if v826 != 0 {
		v598 = v826
		goto L157
	} else {
		goto L209
	}
L162:
	;
	if v821 != 0 {
		v1092 = v532
		goto L1
	} else {
		goto L207
	}
L163:
	;
	v821 = int32(0)
	goto L162
L164:
	;
	switch v561 - int32(6) {
	case 0:
		goto L166
	case 1:
		goto L167
	default:
		goto L165
	}
L165:
	;
	v777 = v536
	goto L200
L166:
	;
	v755 = v536
	goto L194
L167:
	;
	v623 = v536
	goto L168
L168:
	;
	v632 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 12, 1))))
	if v632 != int32(7) {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	v821 = int32(0)
	goto L162
L170:
	;
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 4)))
	if v752 != 0 {
		v623 = v752
		goto L168
	} else {
		goto L193
	}
L171:
	;
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 8, 4)))
	if v635 <= int32(0) {
		goto L170
	} else {
		goto L172
	}
L172:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 8, 4)))
	if v638 <= int32(0) {
		goto L170
	} else {
		goto L173
	}
L173:
	;
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 12, 4)))
	if v641 == int32(0) {
		goto L170
	} else {
		goto L174
	}
L174:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 4, 4)))
	if v644 == int32(0) {
		goto L170
	} else {
		goto L175
	}
L175:
	;
	if v635 != v638<<(uint(int32(1))%32) {
		goto L170
	} else {
		goto L176
	}
L176:
	;
	if base.Ui32(v638) < base.Ui32(int32(4)) {
		goto L179
	} else {
		goto L180
	}
L177:
	;
	if v732 == int32(0) {
		goto L170
	} else {
		goto L192
	}
L178:
	;
	v708 = v697
	v709 = v698
	goto L186
L179:
	;
	v697 = int32(0)
	v698 = int32(1)
	goto L178
L180:
	;
	goto L181
L181:
	;
	v656 = v638 & int32(2147483644)
	v660 = v644
	v662 = v641
	v664, v664__h = 0x0, 0x0
	v666 = v656
	goto L182
L182:
	;
	v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660+v638)), 0, 4)))
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 0, 4)))
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 0, 4)))
	v678, v678__h = base.Simd_p_fx43(m, v668&(v669^v670), v664, v664__h, 0x0, 0x0)
	v679 = int32(4)
	v684 = v666 - v679
	if v684 != 0 {
		v660 = v660 + v679
		v662 = v662 + v679
		v664, v664__h = v678, v678__h
		v666 = v684
		goto L182
	} else {
		goto L184
	}
L183:
	;
	v685 = int32(31)
	__sv1, __sv1__h = base.Simd_p_fx44(m, v678, v678__h)
	v693 = (base.Simd_p_v128_any_true(__sv1, __sv1__h) ^ int32(-1)) & int32(1)
	if v656 == v638 {
		v732 = v693
		goto L177
	} else {
		goto L185
	}
L184:
	;
	goto L183
L185:
	;
	v697 = v656
	v698 = v693
	goto L178
L186:
	;
	v718 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+(v638+v644))), 0, 1))))
	v720 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v644)), 0, 1))))
	v722 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708+v641)), 0, 1))))
	if v718&(v720^v722) != 0 {
		goto L188
	} else {
		goto L189
	}
L187:
	;
	v732 = v725
	goto L177
L188:
	;
	v725 = int32(0)
	goto L190
L189:
	;
	v725 = v709
	goto L190
L190:
	;
	v727 = v708 + int32(1)
	if v638 != v727 {
		v708 = v727
		v709 = v725
		goto L186
	} else {
		goto L191
	}
L191:
	;
	goto L187
L192:
	;
	v821 = int32(1)
	goto L162
L193:
	;
	goto L169
L194:
	;
	v764 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 12, 1))))
	if v764 != int32(6) {
		goto L196
	} else {
		goto L197
	}
L195:
	;
	goto L163
L196:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 0, 4)))
	if v775 != 0 {
		v755 = v775
		goto L194
	} else {
		goto L199
	}
L197:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 12, 4)))
	v768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 8, 4)))
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 4, 4)))
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v755)), 8, 4)))
	v771 = F_MatchUriNameConstraint(m, v767, v768, v769, v770)
	mBase = m.M
	if v771 == int32(0) {
		goto L196
	} else {
		goto L198
	}
L198:
	;
	v821 = int32(1)
	goto L162
L199:
	;
	goto L195
L200:
	;
	v786 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 12, 1))))
	if v786 != v561 {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	goto L163
L202:
	;
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4)))
	if v799 != 0 {
		v777 = v799
		goto L200
	} else {
		goto L206
	}
L203:
	;
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 8, 4)))
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 8, 4)))
	if v788 < v789 {
		goto L202
	} else {
		goto L204
	}
L204:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 12, 4)))
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 4, 4)))
	v793 = F_wolfssl_local_MatchBaseName(m, v561, v791, v788, v792, v789)
	mBase = m.M
	if v793 == int32(0) {
		goto L202
	} else {
		goto L205
	}
L205:
	;
	v821 = int32(1)
	goto L162
L206:
	;
	goto L201
L207:
	;
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 28, 4)))
	v823 = F_PermittedListOk(m, v598, v822, v561)
	mBase = m.M
	if v823 == int32(0) {
		v1092 = v532
		goto L1
	} else {
		goto L208
	}
L208:
	;
	goto L161
L209:
	;
	goto L158
L210:
	;
	v847 = v15 + int32(8)
	if v536 == int32(0) {
		goto L214
	} else {
		goto L215
	}
L211:
	;
	goto L212
L212:
	;
	v1066 = v552 + int32(1)
	if v1066 != int32(5) {
		v552 = v1066
		goto L144
	} else {
		goto L260
	}
L213:
	;
	if v1058 != 0 {
		v1092 = v532
		goto L1
	} else {
		goto L258
	}
L214:
	;
	v1058 = int32(0)
	goto L213
L215:
	;
	switch v561 - int32(6) {
	case 0:
		goto L217
	case 1:
		goto L218
	default:
		goto L216
	}
L216:
	;
	v1014 = v536
	goto L251
L217:
	;
	v992 = v536
	goto L245
L218:
	;
	v860 = v536
	goto L219
L219:
	;
	v869 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860)), 12, 1))))
	if v869 != int32(7) {
		goto L221
	} else {
		goto L222
	}
L220:
	;
	v1058 = int32(0)
	goto L213
L221:
	;
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860)), 0, 4)))
	if v989 != 0 {
		v860 = v989
		goto L219
	} else {
		goto L244
	}
L222:
	;
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860)), 8, 4)))
	if v872 <= int32(0) {
		goto L221
	} else {
		goto L223
	}
L223:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 8, 4)))
	if v875 <= int32(0) {
		goto L221
	} else {
		goto L224
	}
L224:
	;
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 12, 4)))
	if v878 == int32(0) {
		goto L221
	} else {
		goto L225
	}
L225:
	;
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v860)), 4, 4)))
	if v881 == int32(0) {
		goto L221
	} else {
		goto L226
	}
L226:
	;
	if v872 != v875<<(uint(int32(1))%32) {
		goto L221
	} else {
		goto L227
	}
L227:
	;
	if base.Ui32(v875) < base.Ui32(int32(4)) {
		goto L230
	} else {
		goto L231
	}
L228:
	;
	if v969 == int32(0) {
		goto L221
	} else {
		goto L243
	}
L229:
	;
	v945 = v934
	v946 = v935
	goto L237
L230:
	;
	v934 = int32(0)
	v935 = int32(1)
	goto L229
L231:
	;
	goto L232
L232:
	;
	v893 = v875 & int32(2147483644)
	v897 = v881
	v899 = v878
	v901, v901__h = 0x0, 0x0
	v903 = v893
	goto L233
L233:
	;
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897+v875)), 0, 4)))
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 0, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 0, 4)))
	v915, v915__h = base.Simd_p_fx43(m, v905&(v906^v907), v901, v901__h, 0x0, 0x0)
	v916 = int32(4)
	v921 = v903 - v916
	if v921 != 0 {
		v897 = v897 + v916
		v899 = v899 + v916
		v901, v901__h = v915, v915__h
		v903 = v921
		goto L233
	} else {
		goto L235
	}
L234:
	;
	v922 = int32(31)
	__sv2, __sv2__h = base.Simd_p_fx44(m, v915, v915__h)
	v930 = (base.Simd_p_v128_any_true(__sv2, __sv2__h) ^ int32(-1)) & int32(1)
	if v893 == v875 {
		v969 = v930
		goto L228
	} else {
		goto L236
	}
L235:
	;
	goto L234
L236:
	;
	v934 = v893
	v935 = v930
	goto L229
L237:
	;
	v955 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945+(v875+v881))), 0, 1))))
	v957 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945+v881)), 0, 1))))
	v959 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v945+v878)), 0, 1))))
	if v955&(v957^v959) != 0 {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	v969 = v962
	goto L228
L239:
	;
	v962 = int32(0)
	goto L241
L240:
	;
	v962 = v946
	goto L241
L241:
	;
	v964 = v945 + int32(1)
	if v875 != v964 {
		v945 = v964
		v946 = v962
		goto L237
	} else {
		goto L242
	}
L242:
	;
	goto L238
L243:
	;
	v1058 = int32(1)
	goto L213
L244:
	;
	goto L220
L245:
	;
	v1001 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 12, 1))))
	if v1001 != int32(6) {
		goto L247
	} else {
		goto L248
	}
L246:
	;
	goto L214
L247:
	;
	v1012 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 0, 4)))
	if v1012 != 0 {
		v992 = v1012
		goto L245
	} else {
		goto L250
	}
L248:
	;
	v1004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 12, 4)))
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 8, 4)))
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 4, 4)))
	v1007 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v992)), 8, 4)))
	v1008 = F_MatchUriNameConstraint(m, v1004, v1005, v1006, v1007)
	mBase = m.M
	if v1008 == int32(0) {
		goto L247
	} else {
		goto L249
	}
L249:
	;
	v1058 = int32(1)
	goto L213
L250:
	;
	goto L246
L251:
	;
	v1023 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1014)), 12, 1))))
	if v1023 != v561 {
		goto L253
	} else {
		goto L254
	}
L252:
	;
	goto L214
L253:
	;
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1014)), 0, 4)))
	if v1036 != 0 {
		v1014 = v1036
		goto L251
	} else {
		goto L257
	}
L254:
	;
	v1025 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 8, 4)))
	v1026 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1014)), 8, 4)))
	if v1025 < v1026 {
		goto L253
	} else {
		goto L255
	}
L255:
	;
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 12, 4)))
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1014)), 4, 4)))
	v1030 = F_wolfssl_local_MatchBaseName(m, v561, v1028, v1025, v1029, v1026)
	mBase = m.M
	if v1030 == int32(0) {
		goto L253
	} else {
		goto L256
	}
L256:
	;
	v1058 = int32(1)
	goto L213
L257:
	;
	goto L252
L258:
	;
	v1061 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 28, 4)))
	v1062 = F_PermittedListOk(m, v15+int32(8), v1061, v561)
	mBase = m.M
	if v1062 == int32(0) {
		v1092 = v532
		goto L1
	} else {
		goto L259
	}
L259:
	;
	goto L212
L260:
	;
	goto L145
L261:
	;
	v1083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1308, 4)))
	if v1083 != 0 {
		v1092 = v1083
		goto L1
	} else {
		goto L264
	}
L262:
	;
	goto L263
L263:
	;
	v1085 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 4)))
	if v1085 != 0 {
		goto L265
	} else {
		goto L266
	}
L264:
	;
	goto L263
L265:
	;
	v1086 = v1085
	goto L267
L266:
	;
	v1086 = v1073
	goto L267
L267:
	;
	v1092 = v1086
	goto L1
}
