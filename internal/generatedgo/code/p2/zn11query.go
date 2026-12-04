package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int64
	_ = v14
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27407504, 0, 4)))
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return
L2:
	;
	if l2 != 0 {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v58 = l1
	goto L27
L4:
	;
	if l1 == int32(0) {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if l1 == int32(0) {
		goto L1
	} else {
		goto L26
	}
L7:
	;
	v14 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	if v14&int64(1572864) == int64(0) {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v20 = l1
	goto L9
L9:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 180, 4)))
	if v24 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L1
L11:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v54 != 0 {
		v20 = v54
		goto L9
	} else {
		goto L25
	}
L12:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 148, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 520, 4)))
	v29 = m.T0[v28].(func(*base.Module, int32) int32)(m, v26)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return
L14:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 148, 4)))
	if v29 != int32(4) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if v31 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	F__ZN3THD17add_changed_tableEP5TABLE(m, l0, v31)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L13
	} else {
		goto L24
	}
L18:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 336, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 340, 4)))
	F__ZN11Query_cache16invalidate_tableEP3THDPhm(m, l0, v35, v36)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L13
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(12))), 0, 4))) = v20 + int32(785)
	v44 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 776, 2))))
	goto L22
L21:
	;
	goto L11
L22:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	F__ZN11Query_cache16invalidate_tableEP3THDPhm(m, l0, v47, v44-int32(1))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L13
	} else {
		goto L23
	}
L23:
	;
	goto L11
L24:
	;
	goto L11
L25:
	;
	goto L10
L26:
	;
	goto L3
L27:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 180, 4)))
	if v62 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L1
L29:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v81 != 0 {
		v58 = v81
		goto L27
	} else {
		goto L37
	}
L30:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 148, 4)))
	if v63 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 336, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 340, 4)))
	F__ZN11Query_cache16invalidate_tableEP3THDPhm(m, l0, v65, v66)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L13
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(12))), 0, 4))) = v58 + int32(785)
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 776, 2))))
	goto L35
L34:
	;
	goto L29
L35:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
	F__ZN11Query_cache16invalidate_tableEP3THDPhm(m, l0, v77, v74-int32(1))
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L13
	} else {
		goto L36
	}
L36:
	;
	goto L29
L37:
	;
	goto L28
}
func F__ZN11Query_cache14allocate_blockEmcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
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
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v175 int32
	_ = v175
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v207 int32
	_ = v207
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v292 int32
	_ = v292
	var v309 int32
	_ = v309
	var v323 int32
	_ = v323
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v497 int32
	_ = v497
	var v503 int32
	_ = v503
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v534 int32
	_ = v534
	var v543 int32
	_ = v543
	var v548 int32
	_ = v548
	var v566 int32
	_ = v566
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v606 int32
	_ = v606
	var v613 int32
	_ = v613
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v651 int32
	_ = v651
	var v668 int32
	_ = v668
	var v675 int32
	_ = v675
	var v680 int32
	_ = v680
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v695 int32
	_ = v695
	var v699 int32
	_ = v699
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v720 int32
	_ = v720
	var v721 int32
	_ = v721
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v742 int32
	_ = v742
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v765 int32
	_ = v765
	var v769 int32
	_ = v769
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v779 int32
	_ = v779
	var v785 int32
	_ = v785
	var v790 int32
	_ = v790
	var v802 int32
	_ = v802
	var v803 int32
	_ = v803
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v810 int32
	_ = v810
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v821 int32
	_ = v821
	var v826 int32
	_ = v826
	var v833 int32
	_ = v833
	var v834 int32
	_ = v834
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v864 int32
	_ = v864
	var v868 int32
	_ = v868
	var v873 int32
	_ = v873
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v881 int32
	_ = v881
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v891 int32
	_ = v891
	var v897 int32
	_ = v897
	var v898 int32
	_ = v898
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v924 int32
	_ = v924
	var v929 int32
	_ = v929
	var v933 int32
	_ = v933
	var v934 int32
	_ = v934
	var v937 int32
	_ = v937
	var v940 int32
	_ = v940
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v10) < base.Ui32(v11) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = v10
	goto L3
L2:
	;
	v13 = v11
	goto L3
L3:
	;
	if base.Ui32(v13) <= base.Ui32(l1) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	goto L6
L6:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	v31 = int32(0)
	v32 = v25
	goto L8
L7:
	;
	if v309 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L8:
	;
	v38 = int32(1)
	v39 = int32(base.Ui32(v31+v32) >> (uint(v38) % 32))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+v39*int32(12))), 0, 4)))
	v46 = base.B2i32(base.Ui32(l1) < base.Ui32(v45))
	if base.Ui32(l1) < base.Ui32(v45) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v50 = int32(0)
	if v47 != 0 {
		goto L17
	} else {
		goto L18
	}
L10:
	;
	v47 = v39 + v38
	goto L12
L11:
	;
	v47 = v31
	goto L12
L12:
	;
	if base.Ui32(l1) < base.Ui32(v45) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v48 = v32
	goto L15
L14:
	;
	v48 = v39
	goto L15
L15:
	;
	if base.Ui32(v47) < base.Ui32(v48) {
		v31 = v47
		v32 = v48
		goto L8
	} else {
		goto L16
	}
L16:
	;
	goto L9
L17:
	;
	v54 = v24 + v47*int32(12)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 8, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	v59 = base.I32_div_u_s(l1-v56, v58)
	v62 = v55 - v59
	goto L19
L18:
	;
	v62 = v50
	goto L19
L19:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v66 = v63 + v62<<(uint(int32(3))%32)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	if v67 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	v309 = v292
	goto L7
L21:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 28, 4)))
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+v254<<(uint(int32(4))%32)+int32(32))), 0, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 16, 4)))
	if v247 == v261 {
		goto L78
	} else {
		goto L79
	}
L22:
	;
	if v62 == int32(0) {
		v189 = v111
		goto L50
	} else {
		goto L51
	}
L23:
	;
	v111 = v50
	v114 = int32(0)
	goto L22
L24:
	;
	goto L25
L25:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 20, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	if base.Ui32(v73) < base.Ui32(l1) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v111 = v50
	v114 = v72
	goto L22
L27:
	;
	goto L28
L28:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v75) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v247 = v71
	goto L21
L30:
	;
	goto L31
L31:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 16, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v78) {
		v247 = v77
		goto L21
	} else {
		goto L32
	}
L32:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 16, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v81) {
		v247 = v80
		goto L21
	} else {
		goto L33
	}
L33:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 16, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v84) {
		v247 = v83
		goto L21
	} else {
		goto L34
	}
L34:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 16, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v87) {
		v247 = v86
		goto L21
	} else {
		goto L35
	}
L35:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v90) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v247 = v89
	goto L21
L37:
	;
	goto L38
L38:
	;
	if base.Ui32(v73) <= base.Ui32(l1) {
		v107 = v72
		v108 = v73
		goto L39
	} else {
		goto L40
	}
L39:
	;
	if base.Ui32(l1) <= base.Ui32(v108) {
		goto L45
	} else {
		goto L46
	}
L40:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	if base.Ui32(v94) <= base.Ui32(l1) {
		v107 = v93
		v108 = v94
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 20, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	if base.Ui32(v97) <= base.Ui32(l1) {
		v107 = v96
		v108 = v97
		goto L39
	} else {
		goto L42
	}
L42:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 20, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	if base.Ui32(v100) <= base.Ui32(l1) {
		v107 = v99
		v108 = v100
		goto L39
	} else {
		goto L43
	}
L43:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 20, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	if base.Ui32(v103) <= base.Ui32(l1) {
		v107 = v102
		v108 = v103
		goto L39
	} else {
		goto L44
	}
L44:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 20, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v107 = v105
	v108 = v106
	goto L39
L45:
	;
	v247 = v107
	goto L21
L46:
	;
	goto L47
L47:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 16, 4)))
	v111 = v110
	v114 = v89
	goto L22
L48:
	;
	if v189 != 0 {
		v247 = v189
		goto L21
	} else {
		goto L75
	}
L49:
	;
	if v114 != 0 {
		goto L66
	} else {
		goto L67
	}
L50:
	;
	if l2 != 0 {
		goto L48
	} else {
		goto L64
	}
L51:
	;
	if v111 != 0 {
		v189 = v111
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v119 = v62 - int32(1)
	if v119 <= int32(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v175<<(uint(int32(3))%32))), 4, 4)))
	v189 = v184
	goto L50
L54:
	;
	v162 = v119 & (v119 >> (uint(int32(31)) % 32))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v162<<(uint(int32(3))%32))), 0, 4)))
	if v166 != 0 {
		v175 = v162
		goto L53
	} else {
		goto L62
	}
L55:
	;
	v131 = v62
	v132 = v62<<(uint(int32(3))%32) + v63 - int32(8)
	goto L56
L56:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	if v138 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v175 = v131 - int32(1)
	goto L53
L58:
	;
	v144 = v131 - int32(1)
	if int32(2) <= v144 {
		v131 = v144
		v132 = v132 - int32(8)
		goto L56
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	goto L57
L61:
	;
	goto L54
L62:
	;
	if l2 == int32(0) {
		goto L49
	} else {
		goto L63
	}
L63:
	;
	v309 = int32(0)
	goto L7
L64:
	;
	if v189 != 0 {
		goto L48
	} else {
		goto L65
	}
L65:
	;
	goto L49
L66:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	if base.Ui32(l3) < base.Ui32(v207) {
		v247 = v114
		goto L21
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	v220 = v62<<(uint(int32(3))%32) + v63 + int32(4)
	v221 = v62
	goto L70
L69:
	;
	goto L68
L70:
	;
	v227 = v221 + int32(1)
	v231 = v220 + int32(8)
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+int32(4))), 0, 4)))
	if v232 == int32(0) {
		v220 = v231
		v221 = v227
		goto L70
	} else {
		goto L72
	}
L71:
	;
	v235 = int32(0)
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
	if base.Ui32(v236) <= base.Ui32(v227) {
		v292 = v235
		goto L20
	} else {
		goto L73
	}
L72:
	;
	goto L71
L73:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 20, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	if base.Ui32(v240) < base.Ui32(l3) {
		v292 = v235
		goto L20
	} else {
		goto L74
	}
L74:
	;
	v247 = v239
	goto L21
L75:
	;
	v309 = int32(0)
	goto L7
L76:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	v276 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4))) = v275 - v276
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v279 - v280
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v283 - v276
	v292 = v247
	goto L20
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4))) = v270
	goto L76
L78:
	;
	v270 = int32(0)
	goto L77
L79:
	;
	goto L80
L80:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 20, 4))) = v264
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 16, 4))) = v266
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4)))
	if v247 != v268 {
		goto L76
	} else {
		goto L81
	}
L81:
	;
	v270 = v266
	goto L77
L82:
	;
	goto L85
L83:
	;
	v675 = v309
	goto L84
L84:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 0, 4)))
	v684 = (l1 + int32(7)) & int32(-8)
	v685 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	if base.Ui32(v684+v685) <= base.Ui32(v680) {
		goto L181
	} else {
		goto L182
	}
L85:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v323 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v675 = v668
	goto L84
L87:
	;
	return int32(0)
L88:
	;
	goto L89
L89:
	;
	v332 = v323
	v334 = v323
	goto L91
L90:
	;
	v366 = F_my_hash_delete(m, l0+int32(160), v332)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L102
	} else {
		goto L103
	}
L91:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 28, 4)))
	v340 = v332 + v337<<(uint(int32(4))%32)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340+int32(76))), 0, 4)))
	if v343 == int32(0) {
		v361 = v334
		goto L93
	} else {
		goto L94
	}
L92:
	;
	return int32(0)
L93:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 16, 4)))
	if v362 != v361 {
		v332 = v362
		v334 = v361
		goto L91
	} else {
		goto L101
	}
L94:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 24, 4)))
	if v346 != int32(2) {
		v361 = v334
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v352 = int32(0)
	v356 = base.AtomicRmwCmpxchg32(m, v340+int32(40), v352, v352, int32(2147483647))
	if v356 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	if v357 == int32(0) {
		goto L90
	} else {
		goto L100
	}
L97:
	;
	v357 = int32(10)
	goto L99
L98:
	;
	v357 = v352
	goto L99
L99:
	;
	goto L96
L100:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v361 = v360
	goto L93
L101:
	;
	goto L92
L102:
	;
	return int32(0)
L103:
	;
	F__ZN11Query_cache19free_query_internalEP17Query_cache_block(m, l0, v332)
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v372 + int32(1)
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	v390 = int32(0)
	v391 = v384
	goto L106
L105:
	;
	if v668 == int32(0) {
		goto L85
	} else {
		goto L180
	}
L106:
	;
	v397 = int32(1)
	v398 = int32(base.Ui32(v390+v391) >> (uint(v397) % 32))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383+v398*int32(12))), 0, 4)))
	v405 = base.B2i32(base.Ui32(l1) < base.Ui32(v404))
	if base.Ui32(l1) < base.Ui32(v404) {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v409 = int32(0)
	if v406 != 0 {
		goto L115
	} else {
		goto L116
	}
L108:
	;
	v406 = v398 + v397
	goto L110
L109:
	;
	v406 = v390
	goto L110
L110:
	;
	if base.Ui32(l1) < base.Ui32(v404) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v407 = v391
	goto L113
L112:
	;
	v407 = v398
	goto L113
L113:
	;
	if base.Ui32(v406) < base.Ui32(v407) {
		v390 = v406
		v391 = v407
		goto L106
	} else {
		goto L114
	}
L114:
	;
	goto L107
L115:
	;
	v413 = v383 + v406*int32(12)
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 8, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 4, 4)))
	v418 = base.I32_div_u_s(l1-v415, v417)
	v421 = v414 - v418
	goto L117
L116:
	;
	v421 = v409
	goto L117
L117:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v425 = v422 + v421<<(uint(int32(3))%32)
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 0, 4)))
	if v426 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L118:
	;
	v668 = v651
	goto L105
L119:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 28, 4)))
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606+v613<<(uint(int32(4))%32)+int32(32))), 0, 4)))
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 16, 4)))
	if v606 == v620 {
		goto L176
	} else {
		goto L177
	}
L120:
	;
	if v421 == int32(0) {
		v548 = v470
		goto L148
	} else {
		goto L149
	}
L121:
	;
	v470 = v409
	v473 = int32(0)
	goto L120
L122:
	;
	goto L123
L123:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 4, 4)))
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 20, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 4)))
	if base.Ui32(v432) < base.Ui32(l1) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v470 = v409
	v473 = v431
	goto L120
L125:
	;
	goto L126
L126:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v434) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v606 = v430
	goto L119
L128:
	;
	goto L129
L129:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 16, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v437) {
		v606 = v436
		goto L119
	} else {
		goto L130
	}
L130:
	;
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 16, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v440) {
		v606 = v439
		goto L119
	} else {
		goto L131
	}
L131:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 16, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v443) {
		v606 = v442
		goto L119
	} else {
		goto L132
	}
L132:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 16, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v446) {
		v606 = v445
		goto L119
	} else {
		goto L133
	}
L133:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 16, 4)))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4)))
	if base.Ui32(l1) <= base.Ui32(v449) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v606 = v448
	goto L119
L135:
	;
	goto L136
L136:
	;
	if base.Ui32(v432) <= base.Ui32(l1) {
		v466 = v431
		v467 = v432
		goto L137
	} else {
		goto L138
	}
L137:
	;
	if base.Ui32(l1) <= base.Ui32(v467) {
		goto L143
	} else {
		goto L144
	}
L138:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 20, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 0, 4)))
	if base.Ui32(v453) <= base.Ui32(l1) {
		v466 = v452
		v467 = v453
		goto L137
	} else {
		goto L139
	}
L139:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v452)), 20, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 4)))
	if base.Ui32(v456) <= base.Ui32(l1) {
		v466 = v455
		v467 = v456
		goto L137
	} else {
		goto L140
	}
L140:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 20, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4)))
	if base.Ui32(v459) <= base.Ui32(l1) {
		v466 = v458
		v467 = v459
		goto L137
	} else {
		goto L141
	}
L141:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 20, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4)))
	if base.Ui32(v462) <= base.Ui32(l1) {
		v466 = v461
		v467 = v462
		goto L137
	} else {
		goto L142
	}
L142:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 20, 4)))
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 4)))
	v466 = v464
	v467 = v465
	goto L137
L143:
	;
	v606 = v466
	goto L119
L144:
	;
	goto L145
L145:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 16, 4)))
	v470 = v469
	v473 = v448
	goto L120
L146:
	;
	if v548 != 0 {
		v606 = v548
		goto L119
	} else {
		goto L173
	}
L147:
	;
	if v473 != 0 {
		goto L164
	} else {
		goto L165
	}
L148:
	;
	if l2 != 0 {
		goto L146
	} else {
		goto L162
	}
L149:
	;
	if v470 != 0 {
		v548 = v470
		goto L148
	} else {
		goto L150
	}
L150:
	;
	v478 = v421 - int32(1)
	if v478 <= int32(0) {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v534<<(uint(int32(3))%32))), 4, 4)))
	v548 = v543
	goto L148
L152:
	;
	v521 = v478 & (v478 >> (uint(int32(31)) % 32))
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v521<<(uint(int32(3))%32))), 0, 4)))
	if v525 != 0 {
		v534 = v521
		goto L151
	} else {
		goto L160
	}
L153:
	;
	v490 = v421
	v491 = v421<<(uint(int32(3))%32) + v422 - int32(8)
	goto L154
L154:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 0, 4)))
	if v497 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	v534 = v490 - int32(1)
	goto L151
L156:
	;
	v503 = v490 - int32(1)
	if int32(2) <= v503 {
		v490 = v503
		v491 = v491 - int32(8)
		goto L154
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	goto L155
L159:
	;
	goto L152
L160:
	;
	if l2 == int32(0) {
		goto L147
	} else {
		goto L161
	}
L161:
	;
	v668 = int32(0)
	goto L105
L162:
	;
	if v548 != 0 {
		goto L146
	} else {
		goto L163
	}
L163:
	;
	goto L147
L164:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 0, 4)))
	if base.Ui32(l3) < base.Ui32(v566) {
		v606 = v473
		goto L119
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	v579 = v421<<(uint(int32(3))%32) + v422 + int32(4)
	v580 = v421
	goto L168
L167:
	;
	goto L166
L168:
	;
	v586 = v580 + int32(1)
	v590 = v579 + int32(8)
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579+int32(4))), 0, 4)))
	if v591 == int32(0) {
		v579 = v590
		v580 = v586
		goto L168
	} else {
		goto L170
	}
L169:
	;
	v594 = int32(0)
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 304, 4)))
	if base.Ui32(v595) <= base.Ui32(v586) {
		v651 = v594
		goto L118
	} else {
		goto L171
	}
L170:
	;
	goto L169
L171:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v590)), 0, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 20, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 0, 4)))
	if base.Ui32(v599) < base.Ui32(l3) {
		v651 = v594
		goto L118
	} else {
		goto L172
	}
L172:
	;
	v606 = v598
	goto L119
L173:
	;
	v668 = int32(0)
	goto L105
L174:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 0, 4)))
	v635 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 0, 4))) = v634 - v635
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v638 - v639
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v642 - v635
	v651 = v606
	goto L118
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 4, 4))) = v629
	goto L174
L176:
	;
	v629 = int32(0)
	goto L175
L177:
	;
	goto L178
L178:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 20, 4))) = v623
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 16, 4))) = v625
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 4, 4)))
	if v606 != v627 {
		goto L174
	} else {
		goto L179
	}
L179:
	;
	v629 = v625
	goto L175
L180:
	;
	goto L86
L181:
	;
	v688 = v675 + v684
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 24, 8))) = int64(0)
	v691 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 4, 4))) = v691
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4))) = v680 - v684
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v695 + int32(1)
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 8, 4))) = v699
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 8, 4))) = v688
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 0, 4))) = v684
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 12, 4))) = v675
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v704)), 12, 4))) = v688
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 24, 4)))
	if v706 == v691 {
		goto L184
	} else {
		goto L185
	}
L182:
	;
	goto L183
L183:
	;
	return v675
L184:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	v720 = int32(0)
	v721 = v716
	goto L188
L185:
	;
	goto L186
L186:
	;
	v826 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 24, 4))) = v826
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 4, 4))) = v826
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 8, 4)))
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v833 == v834 {
		goto L214
	} else {
		goto L215
	}
L187:
	;
	return v675
L188:
	;
	v727 = int32(1)
	v728 = int32(base.Ui32(v720+v721) >> (uint(v727) % 32))
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715+v728*int32(12))), 0, 4)))
	v735 = base.B2i32(base.Ui32(v717) < base.Ui32(v734))
	if base.Ui32(v717) < base.Ui32(v734) {
		goto L190
	} else {
		goto L191
	}
L189:
	;
	if v736 != 0 {
		goto L197
	} else {
		goto L198
	}
L190:
	;
	v736 = v728 + v727
	goto L192
L191:
	;
	v736 = v720
	goto L192
L192:
	;
	if base.Ui32(v717) < base.Ui32(v734) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v737 = v721
	goto L195
L194:
	;
	v737 = v728
	goto L195
L195:
	;
	if base.Ui32(v736) < base.Ui32(v737) {
		v720 = v736
		v721 = v737
		goto L188
	} else {
		goto L196
	}
L196:
	;
	goto L189
L197:
	;
	v742 = v715 + v736*int32(12)
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 8, 4)))
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 0, 4)))
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v742)), 4, 4)))
	v747 = base.I32_div_u_s(v717-v744, v746)
	v750 = v743 - v747
	goto L199
L198:
	;
	v750 = int32(0)
	goto L199
L199:
	;
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v752 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 4, 4))) = v752
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 24, 8))) = int64(0)
	v758 = v751 + v750<<(uint(int32(3))%32)
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 4, 4)))
	if v759 == v752 {
		goto L201
	} else {
		goto L202
	}
L200:
	;
	v802 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v803 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v802 + v803
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v807 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v806 + v807
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 28, 4)))
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v819 = v816 + v750<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688+v810<<(uint(int32(4))%32)+int32(32))), 0, 4))) = v819
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 0, 4))) = v821 + v807
	goto L187
L201:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 16, 4))) = v688
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 20, 4))) = v688
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 4, 4))) = v688
	goto L200
L202:
	;
	goto L203
L203:
	;
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 0, 4)))
	if base.Ui32(v765) < base.Ui32(v717) {
		goto L205
	} else {
		goto L206
	}
L204:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 20, 4))) = v785
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 16, 4))) = v790
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790)), 20, 4))) = v688
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 16, 4))) = v688
	goto L200
L205:
	;
	v769 = v759
	goto L208
L206:
	;
	goto L207
L207:
	;
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 4, 4))) = v688
	v785 = v779
	goto L204
L208:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769)), 16, 4)))
	if v775 == v759 {
		v785 = v769
		goto L204
	} else {
		goto L210
	}
L209:
	;
	v785 = v769
	goto L204
L210:
	;
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775)), 0, 4)))
	if base.Ui32(v777) < base.Ui32(v717) {
		v769 = v775
		goto L208
	} else {
		goto L211
	}
L211:
	;
	goto L209
L212:
	;
	goto L183
L213:
	;
	if v688 == v886 {
		v940 = v688
		goto L224
	} else {
		goto L225
	}
L214:
	;
	v886 = v833
	goto L213
L215:
	;
	goto L216
L216:
	;
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 24, 4)))
	if v836 != 0 {
		v886 = v834
		goto L213
	} else {
		goto L217
	}
L217:
	;
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 28, 4)))
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833+v837<<(uint(int32(4))%32)+int32(32))), 0, 4)))
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 16, 4)))
	if v833 == v844 {
		goto L220
	} else {
		goto L221
	}
L218:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 0, 4)))
	v857 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 0, 4))) = v856 - v857
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v860 - v861
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v864 - v857
	v868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 24, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 4, 4))) = int32(0)
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v873 - v857
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4))) = v877 + v878
	v881 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 8, 4))) = v881
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881)), 12, 4))) = v688
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v886 = v884
	goto L213
L219:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 4, 4))) = v853
	goto L218
L220:
	;
	v853 = int32(0)
	goto L219
L221:
	;
	goto L222
L222:
	;
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 20, 4))) = v847
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v847)), 16, 4))) = v849
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 4, 4)))
	if v833 != v851 {
		goto L218
	} else {
		goto L223
	}
L223:
	;
	v853 = v849
	goto L219
L224:
	;
	F__ZN11Query_cache28insert_into_free_memory_listEP17Query_cache_block(m, l0, v940)
	mBase = m.M
	goto L212
L225:
	;
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 12, 4)))
	v890 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 24, 4)))
	if v890 != 0 {
		v940 = v688
		goto L224
	} else {
		goto L226
	}
L226:
	;
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 28, 4)))
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889+v891<<(uint(int32(4))%32)+int32(32))), 0, 4)))
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 16, 4)))
	if v889 == v898 {
		goto L229
	} else {
		goto L230
	}
L227:
	;
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 0, 4)))
	v913 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 0, 4))) = v912 - v913
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v916 - v917
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v920 - v913
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 24, 4))) = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 4, 4))) = int32(0)
	v929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v929 - v913
	v933 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 0, 4)))
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 0, 4))) = v933 + v934
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v924)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 8, 4))) = v937
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 12, 4))) = v889
	v940 = v889
	goto L224
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 4, 4))) = v907
	goto L227
L229:
	;
	v907 = int32(0)
	goto L228
L230:
	;
	goto L231
L231:
	;
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 20, 4))) = v901
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v889)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 16, 4))) = v903
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v897)), 4, 4)))
	if v889 != v905 {
		goto L227
	} else {
		goto L232
	}
L232:
	;
	v907 = v903
	goto L228
}
