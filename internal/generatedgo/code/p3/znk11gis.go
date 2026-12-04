package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11Gis_polygon15interior_ring_nEjP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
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
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	v7 = int32(1)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = v8 + int32(4)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v11) < base.Ui32(v10) {
		v97 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v97
L2:
	;
	if l1 == int32(0) {
		v97 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if base.Ui32(v15) <= base.Ui32(l1) {
		v97 = v7
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v18 = l1
	v20 = v10
	v21 = v8
	goto L5
L5:
	;
	if base.Ui32(v11) < base.Ui32(v21+int32(8)) {
		v97 = v7
		goto L1
	} else {
		goto L7
	}
L6:
	;
	v35 = v29 + int32(8)
	if base.Ui32(v11) < base.Ui32(v35) {
		v97 = v7
		goto L1
	} else {
		goto L9
	}
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v27 = int32(4)
	v29 = v20 + v26<<(uint(v27)%32)
	v31 = v29 + v27
	v33 = v18 - int32(1)
	if v33 != 0 {
		v18 = v33
		v20 = v31
		v21 = v29
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L6
L9:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if base.Ui32(int32(base.Ui32(v11-v35)>>(uint(int32(4))%32))) < base.Ui32(v37) {
		v97 = v7
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v42 = int32(4)
	v45 = v37 << (uint(v42) % 32)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v47 = v45 + v46
	v50 = F__ZN13Binary_string11realloc_rawEm(m, l2+v42, v47+int32(10))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v50 != 0 {
		v97 = v7
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v54 = int32(0)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+(v47+int32(9)))), 0, 1))) = uint8(v54)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v62 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v61 + v62
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v65)), 0, 1))) = uint8(v62)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+v70)), 0, 4))) = int32(2)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v75 = int32(4)
	v76 = v74 + v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v76
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78+v76)), 0, 4))) = v37
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v83 = v81 + v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v83
	if v45 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if v45 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v89 = v83
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v89 + v45
	v97 = v54
	goto L1
L17:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	base.MemoryCopy(m, v85+v83, v35, v45)
	goto L19
L18:
	;
	goto L19
L19:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v89 = v88
	goto L16
}
func F__ZNK11Gis_polygon8is_validEPi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v76, v76__h uint64
	_, _ = v76, v76__h
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 float64
	_ = v100
	var v101 float64
	_ = v101
	var v102 float64
	_ = v102
	var v103 float64
	_ = v103
	var v105 float64
	_ = v105
	var v106 float64
	_ = v106
	var v107 float64
	_ = v107
	var v109 float64
	_ = v109
	var v110 float64
	_ = v110
	var v111 float64
	_ = v111
	var v113 float64
	_ = v113
	var v115 float64
	_ = v115
	var v123 float64
	_ = v123
	var v125 float64
	_ = v125
	var v132 float64
	_ = v132
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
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
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var __phi453 int32
	_ = __phi453
	var v454 int32
	_ = v454
	var __phi454 int32
	_ = __phi454
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v494 int32
	_ = v494
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var __phi504 int32
	_ = __phi504
	var v505 int32
	_ = v505
	var __phi505 int32
	_ = __phi505
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v545 int32
	_ = v545
	var v552 int32
	_ = v552
	var v556 int32
	_ = v556
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v588 int32
	_ = v588
	var v602 int32
	_ = v602
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v626 int32
	_ = v626
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v654 int32
	_ = v654
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v679 int32
	_ = v679
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v744 int32
	_ = v744
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v763 int32
	_ = v763
	var v767 int32
	_ = v767
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v826 int32
	_ = v826
	var v827 int32
	_ = v827
	var v830 int32
	_ = v830
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v838 int32
	_ = v838
	var v841 int32
	_ = v841
	var v845 int32
	_ = v845
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v859 int32
	_ = v859
	var v863 int32
	_ = v863
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v874 int32
	_ = v874
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v896 int32
	_ = v896
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v900 int32
	_ = v900
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v930 int32
	_ = v930
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v952 int32
	_ = v952
	var v959 int32
	_ = v959
	var v962 int32
	_ = v962
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v969 int32
	_ = v969
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v991 int32
	_ = v991
	var v992 int32
	_ = v992
	var v996 int32
	_ = v996
	var v1005 int32
	_ = v1005
	var v1013 int32
	_ = v1013
	var v1014 int64
	_ = v1014
	var v1018 int32
	_ = v1018
	var v1020 int32
	_ = v1020
	var v1021 int64
	_ = v1021
	var v1027 int32
	_ = v1027
	var v1033 int32
	_ = v1033
	var v1046 int32
	_ = v1046
	var v1048 int32
	_ = v1048
	v3 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(208)
	m.G0 = v19
	v22 = v19 + int32(144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4))) = v3
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = int32(104)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(8192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 60, 4))) = v19 + int32(200)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = v19 + int32(156)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = int32(78)
	goto L1
L1:
	;
	goto L3
L2:
	;
	F__ZN14Gcalc_dyn_listD2Ev(m, v42)
	mBase = m.M
	v1046 = m.ExcPending
	if v1046 != 0 {
		goto L314
	} else {
		goto L316
	}
L3:
	;
	v42 = v19 + int32(88)
	v43 = int32(64)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4))) = int32(8192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 4))) = v19 + int32(100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4))) = v43
	v57 = base.I32_div_u_s(int32(8184), v43)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4))) = v57
	goto L6
L4:
	;
	v1033 = v930
	goto L2
L5:
	;
	v1020 = int32(m.ExcTag)
	v1021 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1005
	F__ZN14Gcalc_dyn_listD2Ev(m, v22)
	mBase = m.M
	v1027 = m.ExcPending
	if v1027 != 0 {
		goto L314
	} else {
		goto L315
	}
L6:
	;
	v59 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 44, 4))) = v19 + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 68, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 76, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 52, 4))) = int32(16767692)
	v73, v73__h = 0xffefffffffffffff, 0xffefffffffffffff
	base.Simd_p_v128_store(m, v19, int32(32), v73, v73__h)
	v76, v76__h = 0x7fefffffffffffff, 0x7fefffffffffffff
	base.Simd_p_v128_store(m, v19, int32(16), v76, v76__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v59
	goto L7
L7:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 76, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32, int32) int32)(m, l0, v19+int32(12))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		v1005 = v19
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L4
L9:
	;
	v1013 = int32(m.ExcTag)
	v1014 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1005
	F__ZN14Gcalc_dyn_listD2Ev(m, v42)
	mBase = m.M
	v1018 = m.ExcPending
	if v1018 != 0 {
		goto L5
	} else {
		goto L313
	}
L10:
	;
	v87 = int32(1)
	if v85 != 0 {
		v1033 = v87
		goto L2
	} else {
		goto L11
	}
L11:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v88 + int32(1)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 40, 4)))
	v98 = m.T0[v97].(func(*base.Module, int32, int32, int32) int32)(m, l0, v19+int32(16), v19+int32(8))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		v1005 = v19
		goto L9
	} else {
		goto L12
	}
L12:
	;
	if v98 != 0 {
		v1033 = v87
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v100 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 8)))
	v101 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 8)))
	v102 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8)))
	v103 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 8)))
	v105 = float64(0.01)
	v106 = base.F64_abs(v100)
	v107 = base.F64_abs(v101)
	if base.F64_gt(v106, v107) != 0 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 116, 4)))
	v142 = m.T0[v141].(func(*base.Module, int32, int32) int32)(m, l0, v19+int32(52))
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		v1005 = v19
		goto L9
	} else {
		goto L30
	}
L15:
	;
	v109 = v106
	goto L17
L16:
	;
	v109 = v107
	goto L17
L17:
	;
	v110 = base.F64_abs(v102)
	v111 = base.F64_abs(v103)
	if base.F64_gt(v110, v111) != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v113 = v110
	goto L20
L19:
	;
	v113 = v111
	goto L20
L20:
	;
	if base.F64_gt(v109, v113) != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v115 = v109
	goto L23
L22:
	;
	v115 = v113
	goto L23
L23:
	;
	if base.F64_gt(v115, float64(0.01)) != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v123 = v105
	goto L27
L25:
	;
	v132 = v105
	goto L26
L26:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 32, 8))) = base.F64_div(base.F64_div(float64(1e+18), v132), float64(10))
	goto L14
L27:
	;
	v125 = base.F64_mul(v123, float64(10))
	if base.F64_lt(v125, v115) != 0 {
		v123 = v125
		goto L27
	} else {
		goto L29
	}
L28:
	;
	v132 = v125
	goto L26
L29:
	;
	goto L28
L30:
	;
	if v142 != 0 {
		v1033 = v87
		goto L2
	} else {
		goto L31
	}
L31:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 84, 4)))
	if v145 != 0 {
		v930 = int32(0)
		v934 = v19
		v935 = v3
		v937 = v3
		v938 = v3
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v945 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
	if v945 != 0 {
		goto L293
	} else {
		goto L294
	}
L33:
	;
	v146 = int32(0)
	v158 = m.G0
	v160 = v158 - int32(768)
	m.G0 = v160
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = v146
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 44, 4))) = v146
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4)))
	if v168 < int32(2) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4))) = v644
	if v644 != 0 {
		goto L207
	} else {
		goto L208
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4))) = v588
	if v588 != 0 {
		goto L188
	} else {
		goto L189
	}
L36:
	;
	v588 = v167
	goto L35
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 8, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4))) = v168
	v175 = v160
	v176 = v167
	v179 = v168
	goto L39
L39:
	;
	if int32(4) <= v179 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v190 = v175
	v194 = v179
	goto L44
L42:
	;
	v220 = v175
	v224 = v179
	goto L43
L43:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 48, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 48, 4)))
	if v234 != v235 {
		v251 = v235
		v252 = v234
		goto L51
	} else {
		goto L52
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+int32(20))), 0, 4))) = int32(0)
	v209 = int32(base.Ui32(v194) >> (uint(int32(1)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+int32(16))), 0, 4))) = v209
	v211 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+v211)), 0, 4))) = v194 - v209
	v216 = v190 + int32(12)
	if v211 <= v209 {
		v190 = v216
		v194 = v209
		goto L44
	} else {
		goto L46
	}
L45:
	;
	v220 = v216
	v224 = v209
	goto L43
L46:
	;
	goto L45
L47:
	;
	if v224 == int32(2) {
		goto L67
	} else {
		goto L68
	}
L48:
	;
	v268 = v232
	v269 = v176
	goto L47
L49:
	;
	v268 = v176
	v269 = v232
	goto L47
L50:
	;
	if int32(0) <= v241 {
		goto L48
	} else {
		goto L65
	}
L51:
	;
	if base.Ui32(v251) < base.Ui32(v252) {
		goto L60
	} else {
		goto L61
	}
L52:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 52, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 52, 4)))
	if v237 != v238 {
		v251 = v238
		v252 = v237
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 40, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 40, 4)))
	if v240 == v241 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 44, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 44, 4)))
	if v243 == v244 {
		goto L48
	} else {
		goto L57
	}
L55:
	;
	v246 = v241
	v247 = v240
	goto L56
L56:
	;
	if base.Ui32(v247) <= base.Ui32(v246) {
		goto L50
	} else {
		goto L58
	}
L57:
	;
	v246 = v244
	v247 = v243
	goto L56
L58:
	;
	if v240 < int32(0) {
		goto L48
	} else {
		goto L59
	}
L59:
	;
	goto L49
L60:
	;
	if v234 < int32(0) {
		goto L48
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	if v235 < int32(0) {
		goto L49
	} else {
		goto L64
	}
L63:
	;
	goto L49
L64:
	;
	goto L48
L65:
	;
	goto L49
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4))) = int32(0)
	v364 = v220
	v370 = v358
	goto L107
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4))) = v268
	v353 = v268
	v358 = v269
	v360 = v233
	goto L66
L68:
	;
	goto L69
L69:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 48, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 48, 4)))
	if v276 != v277 {
		v293 = v276
		v294 = v277
		goto L74
	} else {
		goto L75
	}
L70:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4))) = v344
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4))) = v343
	v353 = v343
	v358 = v348
	v360 = v350
	goto L66
L71:
	;
	v343 = v233
	v344 = v268
	v348 = v269
	goto L70
L72:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 48, 4)))
	if v306 != v277 {
		v322 = v306
		v323 = v277
		goto L92
	} else {
		goto L93
	}
L73:
	;
	if int32(0) <= v283 {
		goto L71
	} else {
		goto L88
	}
L74:
	;
	if base.Ui32(v294) < base.Ui32(v293) {
		goto L83
	} else {
		goto L84
	}
L75:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 52, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 52, 4)))
	if v279 != v280 {
		v293 = v279
		v294 = v280
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 40, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 40, 4)))
	if v282 == v283 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 44, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 44, 4)))
	if v285 == v286 {
		goto L71
	} else {
		goto L80
	}
L78:
	;
	v288 = v283
	v289 = v282
	goto L79
L79:
	;
	if base.Ui32(v289) <= base.Ui32(v288) {
		goto L73
	} else {
		goto L81
	}
L80:
	;
	v288 = v286
	v289 = v285
	goto L79
L81:
	;
	if v282 < int32(0) {
		goto L71
	} else {
		goto L82
	}
L82:
	;
	goto L72
L83:
	;
	if v276 < int32(0) {
		goto L71
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	if v277 < int32(0) {
		goto L72
	} else {
		goto L87
	}
L86:
	;
	goto L72
L87:
	;
	goto L71
L88:
	;
	goto L72
L89:
	;
	v343 = v268
	v344 = v233
	v348 = v269
	goto L70
L90:
	;
	v343 = v268
	v344 = v269
	v348 = v233
	goto L70
L91:
	;
	if int32(0) <= v312 {
		goto L89
	} else {
		goto L106
	}
L92:
	;
	if base.Ui32(v323) < base.Ui32(v322) {
		goto L101
	} else {
		goto L102
	}
L93:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 52, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 52, 4)))
	if v308 != v309 {
		v322 = v308
		v323 = v309
		goto L92
	} else {
		goto L94
	}
L94:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 40, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 40, 4)))
	if v312 == v311 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 44, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 44, 4)))
	if v314 == v315 {
		goto L89
	} else {
		goto L98
	}
L96:
	;
	v317 = v311
	v318 = v312
	goto L97
L97:
	;
	if base.Ui32(v317) <= base.Ui32(v318) {
		goto L91
	} else {
		goto L99
	}
L98:
	;
	v317 = v314
	v318 = v315
	goto L97
L99:
	;
	if v311 < int32(0) {
		goto L89
	} else {
		goto L100
	}
L100:
	;
	goto L90
L101:
	;
	if v306 < int32(0) {
		goto L89
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	if v277 < int32(0) {
		goto L90
	} else {
		goto L105
	}
L104:
	;
	goto L90
L105:
	;
	goto L89
L106:
	;
	goto L90
L107:
	;
	v377 = v364 - int32(12)
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 8, 4)))
	if v378 != int32(1) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	if v378 != 0 {
		v588 = v370
		goto L35
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 48, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 48, 4)))
	if v389 != v390 {
		v409 = v389
		v410 = v390
		goto L115
	} else {
		goto L116
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 4))) = v370
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 8, 4))) = int32(1)
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364-int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 4, 4))) = v386
	v175 = v364
	v176 = v360
	v179 = v386
	goto L39
L113:
	;
	v432 = base.B2i32(v430 <= int32(0))
	if v430 <= int32(0) {
		goto L130
	} else {
		goto L131
	}
L114:
	;
	if int32(0) <= v396 {
		goto L127
	} else {
		goto L128
	}
L115:
	;
	if base.Ui32(v410) < base.Ui32(v409) {
		v430 = v389>>(uint(int32(31))%32) | int32(1)
		goto L113
	} else {
		goto L123
	}
L116:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 52, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 52, 4)))
	if v392 != v393 {
		v409 = v392
		v410 = v393
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 40, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 40, 4)))
	if v396 == v395 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 44, 4)))
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 44, 4)))
	if v399 == v400 {
		v430 = int32(0)
		goto L113
	} else {
		goto L121
	}
L119:
	;
	v402 = v395
	v403 = v396
	goto L120
L120:
	;
	if base.Ui32(v402) <= base.Ui32(v403) {
		goto L114
	} else {
		goto L122
	}
L121:
	;
	v402 = v399
	v403 = v400
	goto L120
L122:
	;
	v430 = v395>>(uint(int32(31))%32) | int32(1)
	goto L113
L123:
	;
	if int32(0) <= v390 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v420 = int32(-1)
	goto L126
L125:
	;
	v420 = int32(1)
	goto L126
L126:
	;
	v430 = v420
	goto L113
L127:
	;
	v425 = int32(-1)
	goto L129
L128:
	;
	v425 = int32(1)
	goto L129
L129:
	;
	v430 = v425
	goto L113
L130:
	;
	v433 = v370
	goto L132
L131:
	;
	v433 = v388
	goto L132
L132:
	;
	if v430 <= int32(0) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v434 = v388
	goto L135
L134:
	;
	v434 = v370
	goto L135
L135:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4)))
	if v435 == int32(0) {
		v568 = v434
		v570 = v433
		goto L136
	} else {
		goto L137
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 0, 4))) = v570
	v364 = v377
	v370 = v434
	goto L107
L137:
	;
	v439 = v434
	v440 = v435
	v441 = v433
	goto L138
L138:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 48, 4)))
	__phi453 = v439
	__phi454 = v440
	v453 = __phi453
	v454 = __phi454
	goto L140
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 4))) = v454
	v364 = v377
	v370 = v434
	goto L107
L140:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 48, 4)))
	if v465 == v451 {
		goto L145
	} else {
		goto L146
	}
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 4))) = v441
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4)))
	if v500 != 0 {
		goto L164
	} else {
		goto L165
	}
L142:
	;
	goto L141
L143:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	if v494 != 0 {
		__phi453 = v454
		__phi454 = v494
		v453 = __phi453
		v454 = __phi454
		goto L140
	} else {
		goto L163
	}
L144:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 40, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 40, 4)))
	if v477 == v478 {
		goto L154
	} else {
		goto L155
	}
L145:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 52, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 52, 4)))
	if v467 == v468 {
		goto L144
	} else {
		goto L148
	}
L146:
	;
	v470 = v451
	v471 = v465
	goto L147
L147:
	;
	if base.Ui32(v471) < base.Ui32(v470) {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	v470 = v467
	v471 = v468
	goto L147
L149:
	;
	if int32(0) <= v451 {
		goto L143
	} else {
		goto L152
	}
L150:
	;
	goto L151
L151:
	;
	if v465 < int32(0) {
		goto L143
	} else {
		goto L153
	}
L152:
	;
	goto L142
L153:
	;
	goto L142
L154:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 44, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 44, 4)))
	if v480 == v481 {
		goto L142
	} else {
		goto L157
	}
L155:
	;
	v483 = v477
	v484 = v478
	goto L156
L156:
	;
	if base.Ui32(v484) < base.Ui32(v483) {
		goto L158
	} else {
		goto L159
	}
L157:
	;
	v483 = v480
	v484 = v481
	goto L156
L158:
	;
	if int32(0) <= v477 {
		goto L143
	} else {
		goto L161
	}
L159:
	;
	goto L160
L160:
	;
	if int32(0) <= v478 {
		goto L142
	} else {
		goto L162
	}
L161:
	;
	goto L142
L162:
	;
	goto L143
L163:
	;
	v568 = v454
	v570 = v441
	goto L136
L164:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 48, 4)))
	__phi504 = v500
	__phi505 = v441
	v504 = __phi504
	v505 = __phi505
	goto L167
L165:
	;
	v556 = v441
	goto L166
L166:
	;
	goto L139
L167:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 48, 4)))
	if v515 != v501 {
		v531 = v501
		v532 = v515
		goto L173
	} else {
		goto L174
	}
L168:
	;
	v556 = v504
	goto L166
L169:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 0, 4)))
	if v552 != 0 {
		__phi504 = v552
		__phi505 = v504
		v504 = __phi504
		v505 = __phi505
		goto L167
	} else {
		goto L187
	}
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 4))) = v454
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 0, 4)))
	if v545 == int32(0) {
		v568 = v454
		v570 = v504
		goto L136
	} else {
		goto L186
	}
L171:
	;
	if v515 < int32(0) {
		goto L169
	} else {
		goto L185
	}
L172:
	;
	if int32(0) <= v521 {
		goto L170
	} else {
		goto L184
	}
L173:
	;
	if base.Ui32(v531) <= base.Ui32(v532) {
		goto L171
	} else {
		goto L182
	}
L174:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 52, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 52, 4)))
	if v517 != v518 {
		v531 = v517
		v532 = v518
		goto L173
	} else {
		goto L175
	}
L175:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 40, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 40, 4)))
	if v520 == v521 {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454)), 44, 4)))
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 44, 4)))
	if v523 == v524 {
		goto L170
	} else {
		goto L179
	}
L177:
	;
	v526 = v520
	v527 = v521
	goto L178
L178:
	;
	if base.Ui32(v526) <= base.Ui32(v527) {
		goto L172
	} else {
		goto L180
	}
L179:
	;
	v526 = v523
	v527 = v524
	goto L178
L180:
	;
	if int32(0) <= v520 {
		goto L169
	} else {
		goto L181
	}
L181:
	;
	goto L170
L182:
	;
	if int32(0) <= v501 {
		goto L169
	} else {
		goto L183
	}
L183:
	;
	goto L170
L184:
	;
	goto L169
L185:
	;
	goto L170
L186:
	;
	v439 = v454
	v440 = v545
	v441 = v504
	goto L138
L187:
	;
	goto L168
L188:
	;
	v602 = v588
	goto L191
L189:
	;
	goto L190
L190:
	;
	m.G0 = v160 + int32(768)
	goto L34
L191:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 12, 4)))
	if v608 != 0 {
		goto L193
	} else {
		goto L194
	}
L192:
	;
	goto L190
L193:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 56, 4))) = int32(0)
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 12, 4)))
	if v602 == v611 {
		goto L196
	} else {
		goto L197
	}
L194:
	;
	goto L195
L195:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 16, 4)))
	if v617 != 0 {
		goto L199
	} else {
		goto L200
	}
L196:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 12, 4))) = v613
	goto L198
L197:
	;
	goto L198
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 16, 4))) = int32(0)
	goto L195
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 56, 4))) = int32(0)
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 12, 4)))
	if v602 == v620 {
		goto L202
	} else {
		goto L203
	}
L200:
	;
	goto L201
L201:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 0, 4)))
	if v626 != 0 {
		v602 = v626
		goto L191
	} else {
		goto L205
	}
L202:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 12, 4))) = v622
	goto L204
L203:
	;
	goto L204
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 16, 4))) = int32(0)
	goto L201
L205:
	;
	goto L192
L206:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if base.Ui32(v654) <= base.Ui32(int32(4096)) {
		goto L211
	} else {
		goto L212
	}
L207:
	;
	v646 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4))) = v646
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 28, 4))) = v646
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4))) = v19 + int32(184)
	goto L209
L208:
	;
	goto L209
L209:
	;
	goto L206
L210:
	;
	if v667 != 0 {
		goto L215
	} else {
		goto L216
	}
L211:
	;
	v661 = v19 - (v654+int32(15))&int32(-16)
	m.G0 = v661
	v667 = v654
	v668 = v661
	v669 = v661
	goto L210
L212:
	;
	goto L213
L213:
	;
	v664 = F_my_malloc(m, v654, int32(65552))
	mBase = m.M
	v665 = m.ExcPending
	if v665 != 0 {
		v1005 = v19
		goto L9
	} else {
		goto L214
	}
L214:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v667 = v666
	v668 = v19
	v669 = v664
	goto L210
L215:
	;
	base.MemoryFill(m, v669, int32(0), v667)
	goto L217
L216:
	;
	goto L217
L217:
	;
	v672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if base.Ui32(v672) <= base.Ui32(int32(4096)) {
		goto L221
	} else {
		goto L222
	}
L218:
	;
	goto L228
L219:
	;
	v697 = F_my_malloc(m, v684, int32(65552))
	mBase = m.M
	v698 = m.ExcPending
	if v698 != 0 {
		v1005 = v668
		goto L9
	} else {
		goto L226
	}
L220:
	;
	v694 = v688 - (v687+int32(15))&int32(-16)
	m.G0 = v694
	v700 = v694
	v701 = v694
	v702 = v689
	goto L218
L221:
	;
	v679 = v668 - (v672+int32(15))&int32(-16)
	m.G0 = v679
	v687 = v672
	v688 = v679
	v689 = v679
	goto L220
L222:
	;
	goto L223
L223:
	;
	v682 = F_my_malloc(m, v672, int32(65552))
	mBase = m.M
	v683 = m.ExcPending
	if v683 != 0 {
		v1005 = v668
		goto L9
	} else {
		goto L224
	}
L224:
	;
	v684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if base.Ui32(int32(4096)) < base.Ui32(v684) {
		goto L219
	} else {
		goto L225
	}
L225:
	;
	v687 = v684
	v688 = v668
	v689 = v682
	goto L220
L226:
	;
	v700 = v668
	v701 = v697
	v702 = v682
	goto L218
L227:
	;
	v930 = int32(0)
	v934 = v700
	v935 = v701
	v937 = v702
	v938 = v669
	goto L32
L228:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 36, 4)))
	if v719 != 0 {
		goto L230
	} else {
		goto L231
	}
L229:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
	goto L227
L230:
	;
	v720 = F__ZN19Gcalc_scan_iterator4stepEv(m, v22)
	mBase = m.M
	v721 = m.ExcPending
	if v721 != 0 {
		v1005 = v700
		goto L9
	} else {
		goto L233
	}
L231:
	;
	goto L232
L232:
	;
	goto L229
L233:
	;
	if v720 != 0 {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	v930 = int32(1)
	v934 = v700
	v935 = v701
	v937 = v702
	v938 = v669
	goto L32
L235:
	;
	goto L236
L236:
	;
	v723 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 4)))
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 4)))
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4)))
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4)))
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 0, 4)))
	v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if v728 != 0 {
		goto L237
	} else {
		goto L238
	}
L237:
	;
	base.MemoryFill(m, v701, int32(0), v728)
	goto L239
L238:
	;
	goto L239
L239:
	;
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4)))
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731)), 0, 4)))
	if v732 != v723 {
		goto L240
	} else {
		goto L241
	}
L240:
	;
	v744 = v723
	goto L243
L241:
	;
	goto L242
L242:
	;
	if v727 == v725 {
		goto L258
	} else {
		goto L259
	}
L243:
	;
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 20, 4)))
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 8, 4)))
	v752 = v701 + v751
	v753 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 0, 1))))
	v755 = v753 ^ int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 0, 1))) = uint8(v755)
	if v751 == int32(0) {
		goto L245
	} else {
		goto L246
	}
L244:
	;
	goto L242
L245:
	;
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 4)))
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 44, 4)))
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4)))
	if v805 != v807 {
		v744 = v805
		goto L243
	} else {
		goto L256
	}
L246:
	;
	v759 = int32(0)
	v760 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701)), 0, 1))))
	if v760 == v759 {
		v930 = v759
		v934 = v700
		v935 = v701
		v937 = v702
		v938 = v669
		goto L32
	} else {
		goto L247
	}
L247:
	;
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if base.Ui32(v763) < base.Ui32(int32(2)) {
		goto L245
	} else {
		goto L248
	}
L248:
	;
	v767 = int32(1)
	goto L249
L249:
	;
	if v767 != v751 {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	goto L245
L251:
	;
	v785 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767+v701)), 0, 1))))
	if v785 != 0 {
		v930 = v759
		v934 = v700
		v935 = v701
		v937 = v702
		v938 = v669
		goto L32
	} else {
		goto L254
	}
L252:
	;
	goto L253
L253:
	;
	v787 = v767 + int32(1)
	if v763 != v787 {
		v767 = v787
		goto L249
	} else {
		goto L255
	}
L254:
	;
	goto L253
L255:
	;
	goto L250
L256:
	;
	goto L244
L257:
	;
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if v838 != 0 {
		goto L267
	} else {
		goto L268
	}
L258:
	;
	v826 = v724
	goto L260
L259:
	;
	v826 = v727
	goto L260
L260:
	;
	v827 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 40, 4)))
	if v827 == int32(0) {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	v830 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 44, 1))))
	if v830&int32(17) != 0 {
		goto L228
	} else {
		goto L264
	}
L262:
	;
	goto L263
L263:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v827)), 40, 4)))
	if v833 != 0 {
		goto L257
	} else {
		goto L265
	}
L264:
	;
	goto L257
L265:
	;
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v826)), 44, 4)))
	if v834 == int32(32) {
		goto L228
	} else {
		goto L266
	}
L266:
	;
	goto L257
L267:
	;
	base.MemoryFill(m, v702, int32(0), v838)
	goto L269
L268:
	;
	goto L269
L269:
	;
	v841 = v826
	v845 = int32(0)
	goto L270
L270:
	;
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 20, 4)))
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 8, 4)))
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 44, 4)))
	if base.I32_popcnt(v859) != int32(1) {
		goto L272
	} else {
		goto L273
	}
L271:
	;
	goto L228
L272:
	;
	v871 = v858 + v702
	v872 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 0, 1))))
	v874 = v872 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v871)), 0, 1))) = uint8(v874)
	v876 = base.I32_extend8_s(v874)
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 44, 4)))
	if base.B2i32(v877 != int32(32))&base.B2i32(v877 != int32(4)) == int32(0) {
		goto L277
	} else {
		goto L278
	}
L273:
	;
	v863 = base.I32_ctz(v859)
	if base.Ui32(int32(6)) < base.Ui32(v863) {
		goto L272
	} else {
		goto L274
	}
L274:
	;
	if int32(1)<<(uint(v863)%32)&int32(90) != 0 {
		goto L227
	} else {
		goto L275
	}
L275:
	;
	goto L272
L276:
	;
	if v858 == int32(0) {
		goto L283
	} else {
		goto L284
	}
L277:
	;
	if v876 <= int32(2) {
		goto L276
	} else {
		goto L280
	}
L278:
	;
	goto L279
L279:
	;
	if int32(1) < v876 {
		goto L227
	} else {
		goto L281
	}
L280:
	;
	goto L227
L281:
	;
	goto L276
L282:
	;
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 40, 4)))
	if v906 != 0 {
		v841 = v906
		v845 = v905
		goto L270
	} else {
		goto L291
	}
L283:
	;
	v905 = int32(1)
	goto L282
L284:
	;
	goto L285
L285:
	;
	if v845 == int32(0) {
		goto L286
	} else {
		goto L287
	}
L286:
	;
	v894 = int32(0)
	v895 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701)), 0, 1))))
	if v895 != 0 {
		v905 = v894
		goto L282
	} else {
		goto L289
	}
L287:
	;
	goto L288
L288:
	;
	v896 = int32(1)
	v897 = v858 + v669
	v898 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 0, 1))))
	v900 = v898 + v896
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 0, 1))) = uint8(v900)
	if v896 < v898 {
		goto L227
	} else {
		goto L290
	}
L289:
	;
	v930 = v894
	v934 = v700
	v935 = v701
	v937 = v702
	v938 = v669
	goto L32
L290:
	;
	v905 = v896
	goto L282
L291:
	;
	goto L271
L292:
	;
	F__ZN19Gcalc_scan_iterator5resetEv(m, v22)
	mBase = m.M
	v981 = m.ExcPending
	if v981 != 0 {
		v1005 = v934
		goto L9
	} else {
		goto L306
	}
L293:
	;
	v946 = m.G0
	v948 = v946 - int32(16)
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 44, 4)))
	if v949 != 0 {
		goto L296
	} else {
		goto L297
	}
L294:
	;
	goto L295
L295:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 44, 4))) = v19 + int32(128)
	goto L292
L296:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v949)), 0, 4))) = int32(0)
	goto L298
L297:
	;
	goto L298
L298:
	;
	v952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v948)), 12, 4))) = v952
	if v952 == int32(0) {
		goto L300
	} else {
		goto L301
	}
L299:
	;
	v967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 0, 4))) = v967
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v948)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 20, 4))) = v969
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 48, 4))) = int32(0)
	goto L295
L300:
	;
	v966 = v948 + int32(12)
	goto L299
L301:
	;
	goto L302
L302:
	;
	v959 = v952
	goto L303
L303:
	;
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 0, 4)))
	if v962 != 0 {
		v959 = v962
		goto L303
	} else {
		goto L305
	}
L304:
	;
	v966 = v959
	goto L299
L305:
	;
	goto L304
L306:
	;
	v982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if base.Ui32(v982) < base.Ui32(int32(4097)) {
		v1033 = v930
		goto L2
	} else {
		goto L307
	}
L307:
	;
	F_my_free(m, v938)
	mBase = m.M
	v986 = m.ExcPending
	if v986 != 0 {
		v1005 = v934
		goto L9
	} else {
		goto L308
	}
L308:
	;
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if base.Ui32(v987) < base.Ui32(int32(4097)) {
		v1033 = v930
		goto L2
	} else {
		goto L309
	}
L309:
	;
	F_my_free(m, v937)
	mBase = m.M
	v991 = m.ExcPending
	if v991 != 0 {
		v1005 = v934
		goto L9
	} else {
		goto L310
	}
L310:
	;
	v992 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if base.Ui32(v992) < base.Ui32(int32(4097)) {
		v1033 = v930
		goto L2
	} else {
		goto L311
	}
L311:
	;
	F_my_free(m, v935)
	mBase = m.M
	v996 = m.ExcPending
	if v996 != 0 {
		v1005 = v934
		goto L9
	} else {
		goto L312
	}
L312:
	;
	goto L8
L313:
	;
	{
		m.ExcTag = uint32(v1013)
		m.ExcVals[0] = uint64(v1014)
		m.ExcPending = 1
	}
	goto L5
L314:
	;
	return int32(0)
L315:
	;
	{
		m.ExcTag = uint32(v1020)
		m.ExcVals[0] = uint64(v1021)
		m.ExcPending = 1
	}
	goto L314
L316:
	;
	F__ZN14Gcalc_dyn_listD2Ev(m, v22)
	mBase = m.M
	v1048 = m.ExcPending
	if v1048 != 0 {
		goto L314
	} else {
		goto L317
	}
L317:
	;
	m.G0 = v19 + int32(208)
	return v1033
}
