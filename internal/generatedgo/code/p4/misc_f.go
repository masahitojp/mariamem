package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_FreeSignerTable(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v92 int32
	_ = v92
	var v105 int32
	_ = v105
	v4 = int32(0)
	if v4 < l1 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = v4
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v23 = l0 + v16<<(uint(int32(2))%32)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	if v24 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v28 = v24
	goto L9
L7:
	;
	goto L8
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(0)
	v105 = v16 + int32(1)
	if v105 != l1 {
		v16 = v105
		goto L4
	} else {
		goto L44
	}
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 120, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 24, 4)))
	if v35 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	F_wolfSSL_Free(m, v35)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 16, 4)))
	if v38 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	return
L15:
	;
	goto L13
L16:
	;
	F_wolfSSL_Free(m, v38)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L14
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 28, 4)))
	if v41 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L18
L20:
	;
	v44 = v41
	goto L23
L21:
	;
	goto L22
L22:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 32, 4)))
	if v66 != 0 {
		goto L31
	} else {
		goto L32
	}
L23:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	if v52 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L22
L25:
	;
	F_wolfSSL_Free(m, v52)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L14
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	F_wolfSSL_Free(m, v44)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L14
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	if v51 != 0 {
		v44 = v51
		goto L23
	} else {
		goto L30
	}
L30:
	;
	goto L24
L31:
	;
	v69 = v66
	goto L34
L32:
	;
	goto L33
L33:
	;
	F_wolfSSL_Free(m, v28)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L14
	} else {
		goto L42
	}
L34:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 4, 4)))
	if v77 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	goto L33
L36:
	;
	F_wolfSSL_Free(m, v77)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L14
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	F_wolfSSL_Free(m, v69)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L14
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	if v76 != 0 {
		v69 = v76
		goto L34
	} else {
		goto L41
	}
L41:
	;
	goto L35
L42:
	;
	if v34 != 0 {
		v28 = v34
		goto L9
	} else {
		goto L43
	}
L43:
	;
	goto L10
L44:
	;
	goto L5
}
func F___fwritex(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	v4 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v92
L2:
	;
	v34 = v8
	goto L4
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4))) = v10 - int32(1) | v10
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v15&int32(8) != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	if base.Ui32(v34-v35) < base.Ui32(l1) {
		goto L10
	} else {
		goto L11
	}
L5:
	;
	if v32 != 0 {
		v92 = v4
		goto L1
	} else {
		goto L9
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v15 | int32(32)
	v32 = int32(-1)
	goto L5
L7:
	;
	goto L8
L8:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 8))) = int64(0)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v24
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v24 + v27
	v32 = int32(0)
	goto L5
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v34 = v33
	goto L4
L10:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, l1)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 76, 4)))
	if v44 < int32(0) {
		v76 = l0
		v77 = l1
		v81 = v4
		v82 = v35
		goto L15
	} else {
		goto L16
	}
L13:
	;
	return int32(0)
L14:
	;
	return v39
L15:
	;
	if v77 != 0 {
		goto L25
	} else {
		goto L26
	}
L16:
	;
	if l1 == int32(0) {
		v76 = l0
		v77 = l1
		v81 = v4
		v82 = v35
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v54 = int32(0)
	goto L19
L18:
	;
	v67 = l1 + v54
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v69 = m.T0[v68].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, v67)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L13
	} else {
		goto L23
	}
L19:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+(l0+l1)-int32(1))), 0, 1))))
	if v61 == int32(10) {
		goto L18
	} else {
		goto L21
	}
L20:
	;
	v76 = l0
	v77 = l1
	v81 = v4
	v82 = v35
	goto L15
L21:
	;
	v65 = v54 - int32(1)
	if l1+v65 != 0 {
		v54 = v65
		goto L19
	} else {
		goto L22
	}
L22:
	;
	goto L20
L23:
	;
	if base.Ui32(v69) < base.Ui32(v67) {
		v92 = v69
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v76 = l0 + v67
	v77 = int32(0) - v54
	v81 = v67
	v82 = v75
	goto L15
L25:
	;
	base.MemoryCopy(m, v82, v76, v77)
	goto L27
L26:
	;
	goto L27
L27:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v84 + v77
	v92 = v77 + v81
	goto L1
}
func F__ffc_validate_public_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v195 int64
	_ = v195
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v228 int64
	_ = v228
	var v229 int64
	_ = v229
	var v231 int64
	_ = v231
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int64
	_ = v238
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v262 int32
	_ = v262
	var v269 int32
	_ = v269
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v326 int32
	_ = v326
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v395 int64
	_ = v395
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v428 int64
	_ = v428
	var v429 int64
	_ = v429
	var v431 int64
	_ = v431
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int64
	_ = v438
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v462 int32
	_ = v462
	var v469 int32
	_ = v469
	var v478 int32
	_ = v478
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v504 int32
	_ = v504
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v550 int32
	_ = v550
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v589 int32
	_ = v589
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v616 int32
	_ = v616
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v692 int32
	_ = v692
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v721 int32
	_ = v721
	var v722 int32
	_ = v722
	var v724 int32
	_ = v724
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v736 int32
	_ = v736
	var v740 int32
	_ = v740
	var v743 int32
	_ = v743
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v802 int32
	_ = v802
	var v804 int32
	_ = v804
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v825 int32
	_ = v825
	var v829 int32
	_ = v829
	var v833 int32
	_ = v833
	var v845 int32
	_ = v845
	var v847 int32
	_ = v847
	var v849 int32
	_ = v849
	var v867 int32
	_ = v867
	var v879 int32
	_ = v879
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v894 int32
	_ = v894
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v932 int32
	_ = v932
	var v937 int32
	_ = v937
	var v951 int32
	_ = v951
	var v959 int32
	_ = v959
	var v963 int32
	_ = v963
	var v974 int32
	_ = v974
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v984 int32
	_ = v984
	var v986 int32
	_ = v986
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1002 int32
	_ = v1002
	var v1003 int32
	_ = v1003
	var v1010 int32
	_ = v1010
	var v1019 int32
	_ = v1019
	var v1021 int32
	_ = v1021
	var v1024 int32
	_ = v1024
	var v1026 int32
	_ = v1026
	var v1030 int32
	_ = v1030
	var v1032 int32
	_ = v1032
	var v1036 int32
	_ = v1036
	var v1045 int32
	_ = v1045
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1050 int32
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1055 int32
	_ = v1055
	var v1058 int32
	_ = v1058
	var v1061 int32
	_ = v1061
	var v1071 int32
	_ = v1071
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1081 int32
	_ = v1081
	var v1082 int32
	_ = v1082
	var v1084 int32
	_ = v1084
	var v1086 int32
	_ = v1086
	var v1088 int32
	_ = v1088
	var v1092 int32
	_ = v1092
	var v1100 int32
	_ = v1100
	var v1108 int32
	_ = v1108
	var v1110 int32
	_ = v1110
	var v1114 int32
	_ = v1114
	var v1122 int32
	_ = v1122
	var v1130 int32
	_ = v1130
	var v1134 int32
	_ = v1134
	var v1142 int32
	_ = v1142
	var v1151 int32
	_ = v1151
	v9 = m.G0
	v11 = v9 - int32(6192)
	m.G0 = v11
	v13 = int32(-173)
	if l0 == int32(0) {
		v1151 = v13
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(6192)
	return v1151
L2:
	;
	if l1 == int32(0) {
		v1151 = v13
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v20 = v11 + int32(4128)
	v22 = v11 + int32(2064)
	if v20 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L23
L5:
	;
	v26 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))) = uint16(v26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v26
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 1))) = uint8(v26)
	v32 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 2))) = uint16(v32)
	goto L7
L6:
	;
	goto L7
L7:
	;
	if v22 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v34 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 2))) = uint16(v34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v34
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 1))) = uint8(v34)
	v40 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 2, 2))) = uint16(v40)
	goto L10
L9:
	;
	goto L10
L10:
	;
	if v11 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v42 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v42)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v42
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 1))) = uint8(v42)
	v48 = int32(513)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))) = uint16(v48)
	goto L13
L12:
	;
	goto L13
L13:
	;
	goto L15
L15:
	;
	goto L16
L16:
	;
	goto L18
L18:
	;
	goto L19
L19:
	;
	goto L21
L21:
	;
	goto L22
L22:
	;
	goto L4
L23:
	;
	v76 = v11 + int32(4128)
	v83 = m.G0
	v85 = v83 - int32(16)
	v86 = int32(-98)
	if v76 == int32(0) {
		v269 = v86
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if l3 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L25:
	;
	goto L24
L26:
	;
	if l2 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v90 = l1
	goto L29
L28:
	;
	v90 = int32(1)
	goto L29
L29:
	;
	if v90 == int32(0) {
		v269 = v86
		goto L25
	} else {
		goto L30
	}
L30:
	;
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 2, 2))))
	if base.Ui32(v93<<(uint(int32(2))%32)) < base.Ui32(l2) {
		v269 = v86
		goto L25
	} else {
		goto L31
	}
L31:
	;
	v98 = l2 + int32(3)
	v100 = int32(base.Ui32(v98) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 2))) = uint16(v100)
	v103 = l2 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l2) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v111 = v98
	v115 = v11 + int32(4136)
	goto L35
L33:
	;
	v145 = v103
	goto L34
L34:
	;
	v149 = int32(0)
	if v149 <= v145 {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v111-int32(7))), 0, 4)))
	v126 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4))) = int32(base.Ui32((v120^base.I32_rotr(v120, int32(16)))&int32(-16711936))>>(uint(v126)%32)) ^ base.I32_rotr(v120, v126)
	v132 = int32(4)
	v135 = v111 - v132
	if base.Ui32(int32(6)) < base.Ui32(v135) {
		v111 = v135
		v115 = v115 + v132
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v145 = v135 - int32(4)
	goto L34
L37:
	;
	goto L36
L38:
	;
	v153 = v11 + int32(4136)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+v100<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v145 - int32(1) {
	case 0:
		goto L42
	case 1:
		goto L43
	default:
		goto L41
	}
L39:
	;
	v178 = v100
	goto L40
L40:
	;
	v179 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 14, 2))) = uint16(v179)
	v182 = v178 & v179
	if v182 == int32(0) {
		v262 = v149
		goto L44
	} else {
		goto L45
	}
L41:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+v103)), 0, 1))) = uint8(v174)
	v176 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 2))))
	v178 = v176
	goto L40
L42:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v153-int32(2))), 0, 1))) = uint8(v171)
	goto L41
L43:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v153-int32(3))), 0, 1))) = uint8(v166)
	goto L42
L44:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 2))) = uint16(v262)
	v269 = int32(0)
	goto L25
L45:
	;
	if v178&int32(1) != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 14, 2))))
	v191 = v182 - int32(1)
	v195 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(4136)+v191<<(uint(int32(2))%32))), 0, 4))))
	v201 = v187 & base.I32_wrap_i64(int64(base.Ui64(v195-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 14, 2))) = uint16(v201)
	v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 14, 2))))
	v205 = v191
	v206 = v203 + v178
	goto L48
L47:
	;
	v205 = v182
	v206 = v178
	goto L48
L48:
	;
	if v178&int32(65535) == int32(1) {
		v262 = v206
		goto L44
	} else {
		goto L49
	}
L49:
	;
	v211 = int32(2)
	v219 = v76 + v205<<(uint(v211)%32)
	v221 = v205 + v211
	v223 = v206
	goto L50
L50:
	;
	v225 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 14, 2))))
	v228 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+int32(4))), 0, 4))))
	v229 = int64(1)
	v231 = int64(32)
	v234 = v225 & base.I32_wrap_i64(int64(base.Ui64(v228-v229)>>(uint(v231)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 14, 2))) = uint16(v234)
	v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 14, 2))))
	v237 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 14, 2))))
	v238 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4))))
	v244 = v237 & base.I32_wrap_i64(int64(base.Ui64(v238-v229)>>(uint(v231)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 14, 2))) = uint16(v244)
	v248 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 14, 2))))
	v250 = v248 + (v236 + v223)
	v251 = int32(2)
	v252 = v221 - v251
	if v251 < v252 {
		v219 = v219 - int32(8)
		v221 = v252
		v223 = v250
		goto L50
	} else {
		goto L52
	}
L51:
	;
	v262 = v250
	goto L44
L52:
	;
	goto L51
L53:
	;
	v1086 = v11 + int32(4128)
	if v1086 != 0 {
		goto L297
	} else {
		goto L298
	}
L54:
	;
	if v979|l5 != 0 {
		v1084 = v979
		goto L53
	} else {
		goto L242
	}
L55:
	;
	v531 = v11 + int32(4128)
	v532 = int32(2)
	v534 = int32(-1)
	if v531 == int32(0) {
		v557 = v534
		goto L117
	} else {
		goto L118
	}
L56:
	;
	v478 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
	if v478 != 0 {
		goto L89
	} else {
		goto L90
	}
L57:
	;
	if v269 != 0 {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v283 = m.G0
	v285 = v283 - int32(16)
	v286 = int32(-98)
	if v11 == int32(0) {
		v469 = v286
		goto L60
	} else {
		goto L61
	}
L59:
	;
	if v469 == int32(0) {
		goto L55
	} else {
		goto L88
	}
L60:
	;
	goto L59
L61:
	;
	if l4 != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v290 = l3
	goto L64
L63:
	;
	v290 = int32(1)
	goto L64
L64:
	;
	if v290 == int32(0) {
		v469 = v286
		goto L60
	} else {
		goto L65
	}
L65:
	;
	v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
	if base.Ui32(v293<<(uint(int32(2))%32)) < base.Ui32(l4) {
		v469 = v286
		goto L60
	} else {
		goto L66
	}
L66:
	;
	v298 = l4 + int32(3)
	v300 = int32(base.Ui32(v298) >> (uint(int32(2)) % 32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v300)
	v303 = l4 - int32(1)
	if base.Ui32(int32(4)) <= base.Ui32(l4) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v311 = v298
	v315 = v11 + int32(8)
	goto L70
L68:
	;
	v345 = v303
	goto L69
L69:
	;
	v349 = int32(0)
	if v349 <= v345 {
		goto L73
	} else {
		goto L74
	}
L70:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3+v311-int32(7))), 0, 4)))
	v326 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4))) = int32(base.Ui32((v320^base.I32_rotr(v320, int32(16)))&int32(-16711936))>>(uint(v326)%32)) ^ base.I32_rotr(v320, v326)
	v332 = int32(4)
	v335 = v311 - v332
	if base.Ui32(int32(6)) < base.Ui32(v335) {
		v311 = v335
		v315 = v315 + v332
		goto L70
	} else {
		goto L72
	}
L71:
	;
	v345 = v335 - int32(4)
	goto L69
L72:
	;
	goto L71
L73:
	;
	v353 = v11 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+v300<<(uint(int32(2))%32)-int32(4))), 0, 4))) = int32(0)
	switch v345 - int32(1) {
	case 0:
		goto L77
	case 1:
		goto L78
	default:
		goto L76
	}
L74:
	;
	v378 = v300
	goto L75
L75:
	;
	v379 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 14, 2))) = uint16(v379)
	v382 = v378 & v379
	if v382 == int32(0) {
		v462 = v349
		goto L79
	} else {
		goto L80
	}
L76:
	;
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+v303)), 0, 1))) = uint8(v374)
	v376 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
	v378 = v376
	goto L75
L77:
	;
	v371 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v353-int32(2))), 0, 1))) = uint8(v371)
	goto L76
L78:
	;
	v366 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+v353-int32(3))), 0, 1))) = uint8(v366)
	goto L77
L79:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v462)
	v469 = int32(0)
	goto L60
L80:
	;
	if v378&int32(1) != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v387 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 14, 2))))
	v391 = v382 - int32(1)
	v395 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8)+v391<<(uint(int32(2))%32))), 0, 4))))
	v401 = v387 & base.I32_wrap_i64(int64(base.Ui64(v395-int64(1))>>(uint(int64(32))%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 14, 2))) = uint16(v401)
	v403 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 14, 2))))
	v405 = v391
	v406 = v403 + v378
	goto L83
L82:
	;
	v405 = v382
	v406 = v378
	goto L83
L83:
	;
	if v378&int32(65535) == int32(1) {
		v462 = v406
		goto L79
	} else {
		goto L84
	}
L84:
	;
	v411 = int32(2)
	v419 = v11 + v405<<(uint(v411)%32)
	v421 = v405 + v411
	v423 = v406
	goto L85
L85:
	;
	v425 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 14, 2))))
	v428 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419+int32(4))), 0, 4))))
	v429 = int64(1)
	v431 = int64(32)
	v434 = v425 & base.I32_wrap_i64(int64(base.Ui64(v428-v429)>>(uint(v431)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 14, 2))) = uint16(v434)
	v436 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 14, 2))))
	v437 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 14, 2))))
	v438 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4))))
	v444 = v437 & base.I32_wrap_i64(int64(base.Ui64(v438-v429)>>(uint(v431)%64)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 14, 2))) = uint16(v444)
	v448 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 14, 2))))
	v450 = v448 + (v436 + v423)
	v451 = int32(2)
	v452 = v421 - v451
	if v451 < v452 {
		v419 = v419 - int32(8)
		v421 = v452
		v423 = v450
		goto L85
	} else {
		goto L87
	}
L86:
	;
	v462 = v450
	goto L79
L87:
	;
	goto L86
L88:
	;
	v1084 = int32(-111)
	goto L53
L89:
	;
	v480 = l0 + int32(4120)
	v481 = int32(0)
	v490 = base.B2i32(v480 == v481) | base.B2i32(v11 == v481)
	if v490 != 0 {
		goto L93
	} else {
		goto L94
	}
L90:
	;
	goto L91
L91:
	;
	if v269 != 0 {
		v979 = int32(-111)
		goto L54
	} else {
		goto L115
	}
L92:
	;
	if v518|v269 == int32(0) {
		goto L55
	} else {
		goto L108
	}
L93:
	;
	v491 = int32(-98)
	goto L95
L94:
	;
	v491 = v481
	goto L95
L95:
	;
	v493 = base.B2i32(v480 == v11)
	if v480 == v11 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v494 = v491
	goto L98
L97:
	;
	v494 = int32(-98)
	goto L98
L98:
	;
	if v480 == v11 {
		v518 = v494
		goto L99
	} else {
		goto L100
	}
L99:
	;
	goto L92
L100:
	;
	if v490 != 0 {
		v518 = v494
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v496 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 2))))
	v497 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2, 2))))
	if base.Ui32(v497) < base.Ui32(v496) {
		v518 = int32(-98)
		goto L99
	} else {
		goto L102
	}
L102:
	;
	if v496 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v513 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v513)
	v515 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 1))) = uint8(v515)
	v518 = int32(0)
	goto L99
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(0)
	goto L103
L105:
	;
	goto L106
L106:
	;
	v504 = v496 << (uint(int32(2)) % 32)
	if v504 == int32(0) {
		goto L103
	} else {
		goto L107
	}
L107:
	;
	base.MemoryCopy(m, v11+int32(8), l0+int32(4128), v504)
	goto L103
L108:
	;
	if v269 != 0 {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v526 = int32(-111)
	goto L111
L110:
	;
	v526 = int32(0)
	goto L111
L111:
	;
	if v518 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v527 = int32(-110)
	goto L114
L113:
	;
	v527 = v526
	goto L114
L114:
	;
	v979 = v527
	goto L54
L115:
	;
	goto L55
L116:
	;
	if v560 == int32(-1) {
		goto L133
	} else {
		goto L134
	}
L117:
	;
	v560 = v557
	goto L116
L118:
	;
	v537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 4, 1))))
	if v537 == int32(1) {
		v557 = v534
		goto L117
	} else {
		goto L119
	}
L119:
	;
	v540 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 2))))
	if base.Ui32(int32(1)) < base.Ui32(v540) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v560 = int32(1)
	goto L116
L121:
	;
	goto L122
L122:
	;
	if v540 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	goto L126
L124:
	;
	goto L125
L125:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 8, 4)))
	if base.Ui32(v532) < base.Ui32(v550) {
		v557 = int32(1)
		goto L117
	} else {
		goto L129
	}
L126:
	;
	goto L128
L128:
	;
	v560 = int32(-1)
	goto L116
L129:
	;
	if base.Ui32(v550) < base.Ui32(v532) {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v555 = int32(-1)
	goto L132
L131:
	;
	v555 = int32(0)
	goto L132
L132:
	;
	v557 = v555
	goto L117
L133:
	;
	v1084 = int32(-120)
	goto L53
L134:
	;
	goto L135
L135:
	;
	v565 = v11 + int32(2064)
	v566 = int32(0)
	v575 = base.B2i32(l0 == v566) | base.B2i32(v565 == v566)
	if v575 != 0 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	if v603 != 0 {
		goto L152
	} else {
		goto L153
	}
L137:
	;
	v576 = int32(-98)
	goto L139
L138:
	;
	v576 = v566
	goto L139
L139:
	;
	v578 = base.B2i32(l0 == v565)
	if l0 == v565 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v579 = v576
	goto L142
L141:
	;
	v579 = int32(-98)
	goto L142
L142:
	;
	if l0 == v565 {
		v603 = v579
		goto L143
	} else {
		goto L144
	}
L143:
	;
	goto L136
L144:
	;
	if v575 != 0 {
		v603 = v579
		goto L143
	} else {
		goto L145
	}
L145:
	;
	v581 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v582 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 2, 2))))
	if base.Ui32(v582) < base.Ui32(v581) {
		v603 = int32(-98)
		goto L143
	} else {
		goto L146
	}
L146:
	;
	if v581 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	v598 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 0, 2))) = uint16(v598)
	v600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 4, 1))) = uint8(v600)
	v603 = int32(0)
	goto L143
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 8, 4))) = int32(0)
	goto L147
L149:
	;
	goto L150
L150:
	;
	v589 = v581 << (uint(int32(2)) % 32)
	if v589 == int32(0) {
		goto L147
	} else {
		goto L151
	}
L151:
	;
	base.MemoryCopy(m, v11+int32(2072), l0+int32(8), v589)
	goto L147
L152:
	;
	v1084 = int32(-110)
	goto L53
L153:
	;
	goto L154
L154:
	;
	v607 = v11 + int32(2064)
	v608 = int32(2)
	v616 = int32(-98)
	if v607 == int32(0) {
		v867 = v616
		goto L156
	} else {
		goto L157
	}
L155:
	;
	if v879 != 0 {
		goto L210
	} else {
		goto L211
	}
L156:
	;
	v879 = v867
	goto L155
L157:
	;
	if v607 == int32(0) {
		v867 = v616
		goto L156
	} else {
		goto L158
	}
L158:
	;
	v621 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))))
	v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 4, 1))))
	switch v622 {
	case 0:
		goto L161
	case 1:
		goto L162
	default:
		goto L160
	}
L159:
	;
	v867 = int32(0)
	goto L156
L160:
	;
	if base.Ui32(v621&int32(65535)) <= base.Ui32(int32(1)) {
		goto L184
	} else {
		goto L185
	}
L161:
	;
	v724 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 2, 2))))
	if base.Ui32(v724) < base.Ui32(v621&int32(65535)) {
		v867 = v616
		goto L156
	} else {
		goto L182
	}
L162:
	;
	v623 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 2, 2))))
	if base.Ui32(v623) <= base.Ui32(v621&int32(65535)) {
		v867 = v616
		goto L156
	} else {
		goto L163
	}
L163:
	;
	v627 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 4, 1))) = uint8(v627)
	v629 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))))
	if v629 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 8, 4))) = v608
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))) = uint16(int32(1))
	v879 = int32(0)
	goto L155
L165:
	;
	goto L166
L166:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))) = uint16(v629)
	v639 = v608 + v637
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 8, 4))) = v639
	if base.Ui32(v637) <= base.Ui32(v639) {
		v692 = int32(0)
		goto L167
	} else {
		goto L168
	}
L167:
	;
	if v607 == v607 {
		goto L159
	} else {
		goto L177
	}
L168:
	;
	v643 = int32(1)
	v644 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))))
	if base.Ui32(v644) < base.Ui32(int32(2)) {
		v671 = v643
		v673 = v644
		goto L169
	} else {
		goto L170
	}
L169:
	;
	if v671 != v673 {
		v692 = v671
		goto L167
	} else {
		goto L175
	}
L170:
	;
	v649 = int32(12)
	v651 = v643
	goto L171
L171:
	;
	v656 = v649 + v607
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 0, 4)))
	v660 = v658 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 0, 4))) = v660
	v662 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))))
	if v660 != 0 {
		v671 = v651
		v673 = v662
		goto L169
	} else {
		goto L173
	}
L172:
	;
	v671 = v666
	v673 = v662
	goto L169
L173:
	;
	v666 = v651 + int32(1)
	if base.Ui32(v666) < base.Ui32(v662) {
		v649 = v649 + int32(4)
		v651 = v666
		goto L171
	} else {
		goto L174
	}
L174:
	;
	goto L172
L175:
	;
	v677 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 2, 2))))
	if base.Ui32(v677) <= base.Ui32(v671) {
		v867 = v616
		goto L156
	} else {
		goto L176
	}
L176:
	;
	v679 = int32(1)
	v680 = v629 + v679
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))) = uint16(v680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(2072)+v671<<(uint(int32(2))%32))), 0, 4))) = v679
	v692 = v671
	goto L167
L177:
	;
	v699 = v692 + int32(1)
	v700 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))))
	if base.Ui32(v700) <= base.Ui32(v699) {
		goto L159
	} else {
		goto L178
	}
L178:
	;
	v707 = v699
	v710 = v692<<(uint(int32(2))%32) + int32(12)
	goto L179
L179:
	;
	v714 = v607 + v710
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 0, 4))) = v716
	v721 = v707 + int32(1)
	v722 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))))
	if base.Ui32(v721) < base.Ui32(v722) {
		v707 = v721
		v710 = v710 + int32(4)
		goto L179
	} else {
		goto L181
	}
L180:
	;
	goto L159
L181:
	;
	goto L180
L182:
	;
	goto L160
L183:
	;
	v847 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 4, 1))) = uint8(v847)
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 8, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))) = uint16(v847)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 8, 4))) = v608 - v849
	goto L159
L184:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 8, 4)))
	if base.Ui32(v732) < base.Ui32(v608) {
		goto L183
	} else {
		goto L187
	}
L185:
	;
	goto L186
L186:
	;
	v734 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 4, 1))) = uint8(v734)
	v736 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))) = uint16(v736)
	if v736 == v734 {
		goto L188
	} else {
		goto L189
	}
L187:
	;
	goto L186
L188:
	;
	v740 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 8, 4))) = v740
	v879 = v740
	goto L155
L189:
	;
	goto L190
L190:
	;
	v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 8, 4))) = v743 - v608
	if base.Ui32(v608) <= base.Ui32(v743) {
		v786 = int32(1)
		goto L191
	} else {
		goto L192
	}
L191:
	;
	if v607 == v607 {
		goto L199
	} else {
		goto L200
	}
L192:
	;
	v748 = int32(2)
	v749 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))))
	if base.Ui32(v749) < base.Ui32(v748) {
		v786 = v748
		goto L191
	} else {
		goto L193
	}
L193:
	;
	v755 = int32(12)
	v757 = int32(1)
	goto L194
L194:
	;
	v762 = v755 + v607
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v762)), 0, 4))) = v764 - int32(1)
	if v764 != 0 {
		v775 = v757
		goto L196
	} else {
		goto L197
	}
L195:
	;
	v786 = v775 + int32(1)
	goto L191
L196:
	;
	goto L195
L197:
	;
	v771 = v757 + int32(1)
	v772 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))))
	if base.Ui32(v771) < base.Ui32(v772) {
		v755 = v755 + int32(4)
		v757 = v771
		goto L194
	} else {
		goto L198
	}
L198:
	;
	v775 = v771
	goto L196
L199:
	;
	v825 = v736<<(uint(int32(2))%32) + v607 + int32(4)
	v829 = v736
	goto L206
L200:
	;
	v788 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))))
	if base.Ui32(v788) <= base.Ui32(v786) {
		goto L199
	} else {
		goto L201
	}
L201:
	;
	v795 = v786<<(uint(int32(2))%32) + int32(8)
	v797 = v786
	goto L202
L202:
	;
	v802 = v795 + v607
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802)), 0, 4))) = v804
	v809 = v797 + int32(1)
	v810 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))))
	if base.Ui32(v809) < base.Ui32(v810) {
		v795 = v795 + int32(4)
		v797 = v809
		goto L202
	} else {
		goto L204
	}
L203:
	;
	goto L199
L204:
	;
	goto L203
L205:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 0, 2))) = uint16(v845)
	goto L159
L206:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v825)), 0, 4)))
	if v833 != 0 {
		v845 = v829
		goto L205
	} else {
		goto L208
	}
L207:
	;
	v845 = int32(0)
	goto L205
L208:
	;
	if base.B2i32(v829 < int32(2)) == int32(0) {
		v825 = v825 - int32(4)
		v829 = v829 - int32(1)
		goto L206
	} else {
		goto L209
	}
L209:
	;
	goto L207
L210:
	;
	v1084 = int32(-114)
	goto L53
L211:
	;
	goto L212
L212:
	;
	v884 = v11 + int32(4128)
	v886 = v11 + int32(2064)
	if v884 == v886 {
		goto L214
	} else {
		goto L215
	}
L213:
	;
	if v974 == int32(1) {
		goto L239
	} else {
		goto L240
	}
L214:
	;
	v974 = int32(0)
	goto L213
L215:
	;
	goto L216
L216:
	;
	v894 = int32(-1)
	if v884 == int32(0) {
		v963 = v894
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v974 = v963
	goto L213
L218:
	;
	if v886 == int32(0) {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	v974 = int32(1)
	goto L213
L220:
	;
	goto L221
L221:
	;
	v900 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 4, 1))))
	v901 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886)), 4, 1))))
	if base.Ui32(v901) < base.Ui32(v900) {
		v963 = v894
		goto L217
	} else {
		goto L222
	}
L222:
	;
	v903 = int32(1)
	if base.Ui32(v900) < base.Ui32(v901) {
		v963 = v903
		goto L217
	} else {
		goto L223
	}
L223:
	;
	v905 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 0, 2))))
	v906 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886)), 0, 2))))
	if base.Ui32(v906) < base.Ui32(v905) {
		v951 = v903
		goto L224
	} else {
		goto L225
	}
L224:
	;
	if v900 == int32(1) {
		goto L236
	} else {
		goto L237
	}
L225:
	;
	if base.Ui32(v905) < base.Ui32(v906) {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v951 = int32(-1)
	goto L224
L227:
	;
	v909 = int32(0)
	if v905 == v909 {
		v951 = v909
		goto L224
	} else {
		goto L228
	}
L228:
	;
	v917 = v905<<(uint(int32(2))%32) + int32(4)
	v920 = v884 + v917
	v921 = v886 + v917
	v926 = v905 + int32(1)
	goto L229
L229:
	;
	v927 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v920)), 0, 4)))
	v928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921)), 0, 4)))
	if base.Ui32(v928) < base.Ui32(v927) {
		goto L231
	} else {
		goto L232
	}
L230:
	;
	v951 = v909
	goto L224
L231:
	;
	v951 = int32(1)
	goto L224
L232:
	;
	goto L233
L233:
	;
	if base.Ui32(v927) < base.Ui32(v928) {
		goto L226
	} else {
		goto L234
	}
L234:
	;
	v932 = int32(4)
	v937 = v926 - int32(1)
	if int32(2) <= v937 {
		v920 = v920 - v932
		v921 = v921 - v932
		v926 = v937
		goto L229
	} else {
		goto L235
	}
L235:
	;
	goto L230
L236:
	;
	v959 = int32(0) - v951
	goto L238
L237:
	;
	v959 = v951
	goto L238
L238:
	;
	v963 = v959
	goto L217
L239:
	;
	v977 = int32(-120)
	goto L241
L240:
	;
	v977 = int32(0)
	goto L241
L241:
	;
	v979 = v977
	goto L54
L242:
	;
	if l3 != 0 {
		goto L243
	} else {
		goto L244
	}
L243:
	;
	v984 = int32(0)
	v986 = v11 + int32(2064)
	v996 = base.B2i32(l0 == v984) | base.B2i32(v986 == v984)
	if v996 != 0 {
		goto L247
	} else {
		goto L248
	}
L244:
	;
	v981 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4120, 2))))
	if v981 != 0 {
		goto L243
	} else {
		goto L245
	}
L245:
	;
	v1084 = int32(0)
	goto L53
L246:
	;
	if v1024 != 0 {
		goto L262
	} else {
		goto L263
	}
L247:
	;
	v997 = int32(-98)
	goto L249
L248:
	;
	v997 = v984
	goto L249
L249:
	;
	v999 = base.B2i32(l0 == v986)
	if l0 == v986 {
		goto L250
	} else {
		goto L251
	}
L250:
	;
	v1000 = v997
	goto L252
L251:
	;
	v1000 = int32(-98)
	goto L252
L252:
	;
	if l0 == v986 {
		v1024 = v1000
		goto L253
	} else {
		goto L254
	}
L253:
	;
	goto L246
L254:
	;
	if v996 != 0 {
		v1024 = v1000
		goto L253
	} else {
		goto L255
	}
L255:
	;
	v1002 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	v1003 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 2, 2))))
	if base.Ui32(v1003) < base.Ui32(v1002) {
		v1024 = int32(-98)
		goto L253
	} else {
		goto L256
	}
L256:
	;
	if v1002 == int32(0) {
		goto L258
	} else {
		goto L259
	}
L257:
	;
	v1019 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 0, 2))) = uint16(v1019)
	v1021 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 4, 1))) = uint8(v1021)
	v1024 = int32(0)
	goto L253
L258:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v986)), 8, 4))) = int32(0)
	goto L257
L259:
	;
	goto L260
L260:
	;
	v1010 = v1002 << (uint(int32(2)) % 32)
	if v1010 == int32(0) {
		goto L257
	} else {
		goto L261
	}
L261:
	;
	base.MemoryCopy(m, v11+int32(2072), l0+int32(8), v1010)
	goto L257
L262:
	;
	v1026 = int32(-110)
	goto L264
L263:
	;
	v1026 = v984
	goto L264
L264:
	;
	if l3 == int32(0) {
		v1084 = v1026
		goto L53
	} else {
		goto L265
	}
L265:
	;
	if v1024 != 0 {
		v1084 = v1026
		goto L53
	} else {
		goto L266
	}
L266:
	;
	v1030 = v11 + int32(4128)
	v1032 = v11 + int32(2064)
	v1036 = int32(-98)
	if v1030 == int32(0) {
		v1047 = v1036
		goto L268
	} else {
		goto L269
	}
L267:
	;
	if v1047 != 0 {
		goto L273
	} else {
		goto L274
	}
L268:
	;
	goto L267
L269:
	;
	if v11 == int32(0) {
		v1047 = v1036
		goto L268
	} else {
		goto L270
	}
L270:
	;
	if v1032 == int32(0) {
		v1047 = v1036
		goto L268
	} else {
		goto L271
	}
L271:
	;
	if v1030 == int32(0) {
		v1047 = v1036
		goto L268
	} else {
		goto L272
	}
L272:
	;
	v1045 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
	v1046 = F_sp_exptmod_ex(m, v1030, v11, v1045, v1032, v1030)
	mBase = m.M
	v1047 = v1046
	goto L268
L273:
	;
	v1084 = int32(-112)
	goto L53
L274:
	;
	goto L275
L275:
	;
	v1050 = int32(0)
	v1052 = v11 + int32(4128)
	v1053 = int32(1)
	v1055 = int32(-1)
	if v1052 == v1050 {
		v1078 = v1055
		goto L277
	} else {
		goto L278
	}
L276:
	;
	if v1081 != 0 {
		goto L293
	} else {
		goto L294
	}
L277:
	;
	v1081 = v1078
	goto L276
L278:
	;
	v1058 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 4, 1))))
	if v1058 == int32(1) {
		v1078 = v1055
		goto L277
	} else {
		goto L279
	}
L279:
	;
	v1061 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 0, 2))))
	if base.Ui32(int32(1)) < base.Ui32(v1061) {
		goto L280
	} else {
		goto L281
	}
L280:
	;
	v1081 = int32(1)
	goto L276
L281:
	;
	goto L282
L282:
	;
	if v1061 == int32(0) {
		goto L283
	} else {
		goto L284
	}
L283:
	;
	goto L286
L284:
	;
	goto L285
L285:
	;
	v1071 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 8, 4)))
	if base.Ui32(v1053) < base.Ui32(v1071) {
		v1078 = int32(1)
		goto L277
	} else {
		goto L289
	}
L286:
	;
	goto L288
L288:
	;
	v1081 = int32(-1)
	goto L276
L289:
	;
	if base.Ui32(v1071) < base.Ui32(v1053) {
		goto L290
	} else {
		goto L291
	}
L290:
	;
	v1076 = int32(-1)
	goto L292
L291:
	;
	v1076 = int32(0)
	goto L292
L292:
	;
	v1078 = v1076
	goto L277
L293:
	;
	v1082 = int32(-120)
	goto L295
L294:
	;
	v1082 = v1050
	goto L295
L295:
	;
	v1084 = v1082
	goto L53
L296:
	;
	v1108 = v11 + int32(2064)
	if v1108 != 0 {
		goto L304
	} else {
		goto L305
	}
L297:
	;
	v1088 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1086)), 0, 2))))
	if v1088 == int32(0) {
		goto L300
	} else {
		goto L301
	}
L298:
	;
	goto L299
L299:
	;
	goto L296
L300:
	;
	v1100 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1086)), 0, 2))) = uint16(v1100)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1086)), 8, 4))) = v1100
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1086)), 4, 1))) = uint8(v1100)
	goto L299
L301:
	;
	v1092 = v1088 << (uint(int32(2)) % 32)
	if v1092 == int32(0) {
		goto L300
	} else {
		goto L302
	}
L302:
	;
	base.MemoryFill(m, v11+int32(4136), int32(0), v1092)
	goto L300
L303:
	;
	if v11 != 0 {
		goto L311
	} else {
		goto L312
	}
L304:
	;
	v1110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1108)), 0, 2))))
	if v1110 == int32(0) {
		goto L307
	} else {
		goto L308
	}
L305:
	;
	goto L306
L306:
	;
	goto L303
L307:
	;
	v1122 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1108)), 0, 2))) = uint16(v1122)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1108)), 8, 4))) = v1122
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1108)), 4, 1))) = uint8(v1122)
	goto L306
L308:
	;
	v1114 = v1110 << (uint(int32(2)) % 32)
	if v1114 == int32(0) {
		goto L307
	} else {
		goto L309
	}
L309:
	;
	base.MemoryFill(m, v11+int32(2072), int32(0), v1114)
	goto L307
L310:
	;
	v1151 = v1084
	goto L1
L311:
	;
	v1130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))))
	if v1130 == int32(0) {
		goto L314
	} else {
		goto L315
	}
L312:
	;
	goto L313
L313:
	;
	goto L310
L314:
	;
	v1142 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 2))) = uint16(v1142)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v1142
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 1))) = uint8(v1142)
	goto L313
L315:
	;
	v1134 = v1130 << (uint(int32(2)) % 32)
	if v1134 == int32(0) {
		goto L314
	} else {
		goto L316
	}
L316:
	;
	base.MemoryFill(m, v11+int32(8), int32(0), v1134)
	goto L314
}
func F_first_significant_code(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	if l1 == int32(0) {
		v5 = l0
	wl1:
		for {
			v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))))
			switch v7 - int32(119) {
			case 0, 28, 29, 30, 31, 32, 33:
				v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16073104, 1))))
				v5 = v5 + v42
				continue
			case 1:
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 6, 1))))
				v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5, 1))))
				v5 = v36 + (v5 + v37<<(uint(int32(8))%32))
				continue
			default:
				v96 = v5
				break wl1
			case 22, 27:
				v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3, 1))))
				if v14 != int32(151) {
					v96 = v5
					break wl1
				} else {
					v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 2, 1))))
					v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1, 1))))
					v22 = v17 + (v5 + v18<<(uint(int32(8))%32))
					v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
					if v23 != int32(122) {
						v96 = v5
						break wl1
					} else {
						v5 = v22 + int32(3)
						continue
					}
					break wl1
				}
				break wl1
			case 37, 39, 41, 43, 45:
				v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16073104, 1))))
				v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1, 1))))
				v5 = v10 + (v5 + v11)
				continue
			case 50:
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3, 1))))
				v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 2, 1))))
				v5 = v28 + (v5 + v29<<(uint(int32(8))%32)) + int32(4)
				continue
			}
			break
		}
	} else {
		v44 = l0
	wl2:
		for {
			v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))))
			switch v46 - int32(4) {
			case 0, 1, 115, 143, 144, 145, 146, 147, 148, 167, 168:
				v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16073104, 1))))
				v44 = v44 + v62
				continue
			default:
				v96 = v44
				break wl2
			case 116:
				v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 6, 1))))
				v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 5, 1))))
				v44 = v64 + (v44 + v65<<(uint(int32(8))%32))
				continue
			case 125, 126, 127, 129:
				v49 = v44
				for {
					v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 2, 1))))
					v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1, 1))))
					v56 = v51 + (v49 + v52<<(uint(int32(8))%32))
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
					if v57 == int32(121) {
						v49 = v56
						continue
					} else {
						break
					}
					break
				}
				v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 16073104, 1))))
				v44 = v56 + v60
				continue
			case 137, 142:
				v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 3, 1))))
				if v78 != int32(151) {
					v96 = v44
					break wl2
				} else {
					v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2, 1))))
					v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1, 1))))
					v86 = v81 + (v44 + v82<<(uint(int32(8))%32))
					v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 1))))
					if v87 != int32(122) {
						v96 = v44
						break wl2
					} else {
						v44 = v86 + int32(3)
						continue
					}
					break wl2
				}
				break wl2
			case 152, 154, 156, 158, 160:
				v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16073104, 1))))
				v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1, 1))))
				v44 = v92 + (v44 + v93)
				continue
			case 165:
				v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 3, 1))))
				v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2, 1))))
				v44 = v70 + (v44 + v71<<(uint(int32(8))%32)) + int32(4)
				continue
			}
			break
		}
	}
	return v96
}
func F_free_old_query(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4)))
	if v2 != 0 {
		F_free_root(m, l0+int32(660), int32(0))
		mBase = m.M
		v7 = m.ExcPending
		if v7 != 0 {
			return
		} else {
			v8 = int32(0)
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 855, 1))))
			if v15 != 0 {
				v16 = int32(65536)
			} else {
				v16 = v8
			}
			F_init_alloc_root(m, v8, l0+int32(660), int32(8192), v8, v16)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return
			} else {
				v19 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v19
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v19
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v19
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v19
				return
			}
		}
	} else {
		v8 = int32(0)
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 855, 1))))
		if v15 != 0 {
			v16 = int32(65536)
		} else {
			v16 = v8
		}
		F_init_alloc_root(m, v8, l0+int32(660), int32(8192), v8, v16)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v19 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 932, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 648, 4))) = v19
			return
		}
	}
}
func F_free_root(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int64
	_ = v64
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v107 int64
	_ = v107
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v125 int64
	_ = v125
	var v128 int32
	_ = v128
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v153 int32
	_ = v153
	if l1&int32(2) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v153 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 2))) = uint16(v153)
	return
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v8 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	if l1&int32(1) == int32(0) {
		goto L17
	} else {
		goto L18
	}
L5:
	;
	v10 = v8
	goto L8
L6:
	;
	v21 = l0
	goto L7
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v24
	if v24 != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v14 - int32(16)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v18 != 0 {
		v10 = v18
		goto L8
	} else {
		goto L10
	}
L9:
	;
	v21 = v10
	goto L7
L10:
	;
	goto L9
L11:
	;
	v27 = v24
	goto L14
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	goto L1
L14:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4))) = v31 - int32(16)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	if v35 != 0 {
		v27 = v35
		goto L14
	} else {
		goto L16
	}
L15:
	;
	goto L13
L16:
	;
	goto L15
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(0)
	goto L19
L18:
	;
	goto L19
L19:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v49 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v53 = v49
	goto L23
L21:
	;
	goto L22
L22:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v92 != 0 {
		goto L38
	} else {
		goto L39
	}
L23:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v53 == v58 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L22
L25:
	;
	if v57 != 0 {
		v53 = v57
		goto L23
	} else {
		goto L37
	}
L26:
	;
	v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(26))), 0, 2))))
	if v60&int32(2) != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v64 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4))))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519720, 0, 4)))
	m.T0[v69].(func(*base.Module, int64, int32))(m, int64(0)-v64, v60&int32(1))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	F_my_free(m, v53)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L30
	} else {
		goto L36
	}
L30:
	;
	return
L31:
	;
	if v53 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L25
L33:
	;
	F_dlfree(m, v53)
	mBase = m.M
	goto L32
L34:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v75 == int32(0) {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v79 = F_malloc_usable_size(m, v53)
	mBase = m.M
	v82 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v79))
	goto L33
L36:
	;
	goto L25
L37:
	;
	goto L24
L38:
	;
	v96 = v92
	goto L41
L39:
	;
	goto L40
L40:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = int64(0)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v137 != 0 {
		goto L55
	} else {
		goto L56
	}
L41:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v96 == v101 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L40
L43:
	;
	if v100 != 0 {
		v96 = v100
		goto L41
	} else {
		goto L54
	}
L44:
	;
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(26))), 0, 2))))
	if v103&int32(2) != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v107 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4))))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519720, 0, 4)))
	m.T0[v112].(func(*base.Module, int64, int32))(m, int64(0)-v107, v103&int32(1))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L30
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	F_my_free(m, v96)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L30
	} else {
		goto L53
	}
L48:
	;
	if v96 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L43
L50:
	;
	F_dlfree(m, v96)
	mBase = m.M
	goto L49
L51:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v118 == int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v122 = F_malloc_usable_size(m, v96)
	mBase = m.M
	v125 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v122))
	goto L50
L53:
	;
	goto L43
L54:
	;
	goto L42
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v137
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 4, 4))) = v139 - int32(16)
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 0, 4))) = int32(0)
	goto L57
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(4)
	goto L1
}
