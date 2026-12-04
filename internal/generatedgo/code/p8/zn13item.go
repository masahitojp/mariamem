package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Item_cond_and11get_mm_treeEP15RANGE_OPT_PARAMPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	v4 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	if v7 == v4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v14 = v7
	v16 = v6
	v17 = v6 + int32(4)
	v18 = v4
	goto L4
L4:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 320, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32, int32, int32) int32)(m, v14, l1, v17)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	return v40
L6:
	;
	return int32(0)
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 10404, 4)))
	if v26 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	goto L10
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16248, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 556, 4)))
	if v30 == int32(5) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	goto L13
L13:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 328, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 2220, 4)))
	if base.Ui32(v36) < base.Ui32(v35) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(0)
L15:
	;
	goto L16
L16:
	;
	v40 = F__ZL8tree_andP15RANGE_OPT_PARAMP8SEL_TREES2_(m, l1, v18, v21)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L6
	} else {
		goto L18
	}
L17:
	;
	goto L5
L18:
	;
	if v40 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v42 == int32(0) {
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	if v48 != 0 {
		v14 = v48
		v16 = v45
		v17 = v45 + int32(4)
		v18 = v40
		goto L4
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	goto L17
}
func F__ZN13Item_func_abs10decimal_opEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	v4 = m.G0
	v6 = v4 + int32(-64)
	m.G0 = v6
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = F__ZN4VDecC2EP4Item(m, v4+int32(-60), v11)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v18 = base.B2i32(v16 == int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v18)
	if v16 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v6 - int32(-64)
	return v103
L4:
	;
	v103 = int32(0)
	goto L3
L5:
	;
	goto L6
L6:
	;
	if v16 != l1 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v24
	v26 = int32(0)
	base.Simd_p_fx0(m, v16, l1)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v32
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v34
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v36
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v38
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v40
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = v42
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v44
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))) = v46
	goto L9
L8:
	;
	goto L9
L9:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v52 == int32(0) {
		v103 = l1
		goto L3
	} else {
		goto L10
	}
L10:
	;
	v55 = int32(0)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v55 < v61 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v96 != 0 {
		goto L24
	} else {
		goto L25
	}
L12:
	;
	v64 = int32(8)
	goto L14
L13:
	;
	v64 = v55
	goto L14
L14:
	;
	v67 = base.I32_div_s(v64+v61, int32(9))
	v72 = int32(0)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v72 < v73 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v76 = int32(8)
	goto L17
L16:
	;
	v76 = v72
	goto L17
L17:
	;
	v79 = base.I32_div_s(v76+v73, int32(9))
	v84 = v58
	goto L18
L18:
	;
	if base.Ui32(v58+v67<<(uint(int32(2))%32)+v79<<(uint(int32(2))%32)) <= base.Ui32(v84) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v96 = int32(0)
	goto L11
L20:
	;
	v96 = int32(1)
	goto L11
L21:
	;
	goto L22
L22:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	if v88 == int32(0) {
		v84 = v84 + int32(4)
		goto L18
	} else {
		goto L23
	}
L23:
	;
	goto L19
L24:
	;
	v100 = v55
	goto L26
L25:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	v100 = v97 ^ int32(1)
	goto L26
L26:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v100)
	v103 = l1
	goto L3
}
func F__ZN13Item_func_elt7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	v3 = int64(0)
	v5 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v5)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int64)(m, v8)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int64(0)
	} else {
		v15 = base.I32_wrap_i64(v11)
		if v15 == int32(0) {
			v35 = v3
			return v35
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
			if base.Ui32(v18) <= base.Ui32(v15) {
				v35 = v3
				return v35
			} else {
				v21 = v15 << (uint(int32(2)) % 32)
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+v22)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 132, 4)))
				v27 = m.T0[v26].(func(*base.Module, int32) int64)(m, v24)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int64(0)
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v21)), 0, 4)))
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 74, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v32)
					v35 = v27
					return v35
				}
			}
		}
	}
}
func F__ZN13Item_func_mod10decimal_opEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v26 int32
	_ = v26
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v261 int32
	_ = v261
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v309 int32
	_ = v309
	var v316 int32
	_ = v316
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v389 int32
	_ = v389
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v423 int32
	_ = v423
	var v434 int32
	_ = v434
	var v439 int32
	_ = v439
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v475 int32
	_ = v475
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v571 int32
	_ = v571
	var v575 int32
	_ = v575
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v589 int32
	_ = v589
	var v597 int32
	_ = v597
	var v605 int32
	_ = v605
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v647 int32
	_ = v647
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v658 int32
	_ = v658
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v704 int32
	_ = v704
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v730 int32
	_ = v730
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v761 int64
	_ = v761
	var v764 int64
	_ = v764
	var v767 int64
	_ = v767
	var v770 int32
	_ = v770
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v788 int32
	_ = v788
	var v797 int32
	_ = v797
	var v801 int32
	_ = v801
	var v803 int32
	_ = v803
	var v818 int32
	_ = v818
	var v819 int32
	_ = v819
	var v824 int64
	_ = v824
	var v826 int64
	_ = v826
	var v828 int64
	_ = v828
	var v831 int64
	_ = v831
	var v833 int64
	_ = v833
	var v837 int64
	_ = v837
	var v838 int64
	_ = v838
	var v841 int64
	_ = v841
	var v844 int64
	_ = v844
	var v848 int64
	_ = v848
	var v858 int64
	_ = v858
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v895 int64
	_ = v895
	var v896 int64
	_ = v896
	var v897 int64
	_ = v897
	var v898 int64
	_ = v898
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v914 int32
	_ = v914
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v926 int32
	_ = v926
	var v934 int32
	_ = v934
	var v941 int32
	_ = v941
	var v943 int32
	_ = v943
	var v966 int32
	_ = v966
	var v967 int32
	_ = v967
	var v968 int32
	_ = v968
	var v969 int32
	_ = v969
	var v971 int32
	_ = v971
	var v975 int32
	_ = v975
	var v976 int32
	_ = v976
	var v999 int64
	_ = v999
	var v1018 int32
	_ = v1018
	var v1020 int32
	_ = v1020
	var v1022 int32
	_ = v1022
	var v1024 int32
	_ = v1024
	var v1026 int32
	_ = v1026
	var v1031 int32
	_ = v1031
	var v1059 int32
	_ = v1059
	var v1061 int32
	_ = v1061
	var v1063 int32
	_ = v1063
	var v1066 int32
	_ = v1066
	var v1069 int32
	_ = v1069
	var v1070 int32
	_ = v1070
	var v1073 int32
	_ = v1073
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1079 int32
	_ = v1079
	var v1080 int32
	_ = v1080
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1088 int32
	_ = v1088
	var v1097 int32
	_ = v1097
	var v1101 int32
	_ = v1101
	var v1108 int32
	_ = v1108
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1116 int32
	_ = v1116
	var v1120 int32
	_ = v1120
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1127 int32
	_ = v1127
	var v1129 int32
	_ = v1129
	var v1130 int32
	_ = v1130
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1138 int32
	_ = v1138
	var v1140 int32
	_ = v1140
	var v1141 int32
	_ = v1141
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1158 int32
	_ = v1158
	var v1160 int32
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1167 int32
	_ = v1167
	var v1170 int32
	_ = v1170
	var v1172 int32
	_ = v1172
	var v1174 int32
	_ = v1174
	var v1182 int32
	_ = v1182
	var v1184 int32
	_ = v1184
	var v1188 int32
	_ = v1188
	var v1207 int32
	_ = v1207
	var v1208, v1208__h uint64
	_, _ = v1208, v1208__h
	var v1211 int32
	_ = v1211
	var v1216 int32
	_ = v1216
	var v1224 int32
	_ = v1224
	var v1226 int32
	_ = v1226
	var v1254 int32
	_ = v1254
	var v1256 int32
	_ = v1256
	var v1278 int32
	_ = v1278
	var v1280 int32
	_ = v1280
	var v1283 int32
	_ = v1283
	var v1301 int32
	_ = v1301
	var v1345 int32
	_ = v1345
	var v1350 int32
	_ = v1350
	var v1351 int32
	_ = v1351
	var v1357 int32
	_ = v1357
	var v1358 int32
	_ = v1358
	var v1359 int32
	_ = v1359
	var v1369 int32
	_ = v1369
	var v1374 int32
	_ = v1374
	var v1375 int32
	_ = v1375
	var v1378 int32
	_ = v1378
	var v1385 int32
	_ = v1385
	var v1391 int32
	_ = v1391
	var v1397 int32
	_ = v1397
	var v1403 int32
	_ = v1403
	var v1405 int32
	_ = v1405
	var v1413 int32
	_ = v1413
	var v1415 int32
	_ = v1415
	var v1418, v1418__h uint64
	_, _ = v1418, v1418__h
	var v1424 int32
	_ = v1424
	var v1426 int32
	_ = v1426
	var v1430 int32
	_ = v1430
	var v1434 int32
	_ = v1434
	var v1438 int32
	_ = v1438
	var v1447 int32
	_ = v1447
	var v1552 int32
	_ = v1552
	var v1555 int32
	_ = v1555
	var v1556 int32
	_ = v1556
	var v1563 int32
	_ = v1563
	var v1564 int32
	_ = v1564
	var v1565 int32
	_ = v1565
	var v1567 int32
	_ = v1567
	var v1569 int32
	_ = v1569
	var v1575 int32
	_ = v1575
	v7 = m.G0
	v9 = v7 - int32(128)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v16 = F__ZN4VDecC2EP4Item(m, v9+int32(8), v15)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v20, v20__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(76), v20, v20__h)
	base.Simd_p_v128_store(m, v16, int32(60), v20, v20__h)
	v26 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4))) = v26
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 8))) = int64(0)
	base.Simd_p_v128_store(m, v16, int32(92), v20, v20__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = v16 + int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4))) = int32(9)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v38 == v26 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	m.G0 = v9 + int32(128)
	return v1575
L4:
	;
	v1575 = int32(0)
	goto L3
L5:
	;
	v41 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v41)
	goto L4
L6:
	;
	goto L7
L7:
	;
	F__ZN4VDec3setEP4Item(m, v16+int32(60), v12)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v48 = int32(0)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
	v53 = base.B2i32(v47 == v48) | base.B2i32(v50 == v48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v53)
	if v53 != 0 {
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v55 = int32(0)
	v82 = m.G0
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	if v55 < v85 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v1345&int32(26) != 0 {
		goto L210
	} else {
		goto L211
	}
L11:
	;
	v88 = int32(8)
	goto L13
L12:
	;
	v88 = v55
	goto L13
L13:
	;
	v89 = v88 + v85
	v91 = base.I32_rem_s(v89, int32(9))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v94 = int32(0)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	if v94 < v95 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v98 = int32(8)
	goto L16
L15:
	;
	v98 = v94
	goto L16
L16:
	;
	v100 = int32(9)
	v101 = base.I32_div_s(v98+v95, v100)
	v103 = v101 * v100
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v105 = v103 + v104
	v107 = v105 - int32(1)
	v109 = base.I32_rem_s(v107, v100)
	v110 = int32(4)
	if v105 <= int32(0) {
		v1301 = v110
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v1345 = v1301
	goto L10
L18:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	if v115 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if v105+(v109^int32(-1)) <= int32(0) {
		v1301 = v110
		goto L17
	} else {
		goto L22
	}
L20:
	;
	v178 = v105
	v179 = v107
	v180 = v114
	v183 = v115
	goto L21
L21:
	;
	v202 = v89 - v91
	v203 = v202 + v92
	v205 = base.I32_rem_u_s(v179, int32(9))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205<<(uint(int32(2))%32))), 16037152, 4)))
	if v183 < v208 {
		goto L29
	} else {
		goto L30
	}
L22:
	;
	v134 = v104 + v103 - v109 + int32(8)
	v137 = v114 + int32(4)
	goto L23
L23:
	;
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	if v159 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v178 = v134 - int32(9)
	v179 = v134 - int32(10)
	v180 = v137
	v183 = v159
	goto L21
L25:
	;
	v164 = int32(9)
	v165 = v134 - v164
	if v164 < v165 {
		v134 = v165
		v137 = v137 + int32(4)
		goto L23
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	v1301 = v110
	goto L17
L29:
	;
	v213 = base.I32_div_u_s(v179, int32(9))
	v224 = v179<<(uint(int32(2))%32) - v213*int32(36) + int32(16037148)
	v225 = v178
	goto L32
L30:
	;
	v261 = v178
	goto L31
L31:
	;
	v286 = v203 - int32(1)
	v288 = base.I32_rem_s(v286, int32(9))
	if v203 <= int32(0) {
		goto L37
	} else {
		goto L38
	}
L32:
	;
	v250 = v225 - int32(1)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4)))
	if v183 < v251 {
		v224 = v224 - int32(4)
		v225 = v250
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v261 = v250
	goto L31
L34:
	;
	goto L33
L35:
	;
	v415 = base.I32_rem_u_s(v389, int32(9))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415<<(uint(int32(2))%32))), 16037152, 4)))
	if v393 < v418 {
		goto L48
	} else {
		goto L49
	}
L36:
	;
	v389 = v309
	v393 = v334
	v394 = v309 + int32(1)
	v396 = v316
	goto L35
L37:
	;
	if l1 != 0 {
		goto L45
	} else {
		goto L46
	}
L38:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	if v291 != 0 {
		v389 = v286
		v393 = v291
		v394 = v203
		v396 = v113
		goto L35
	} else {
		goto L39
	}
L39:
	;
	if v203+(v288^int32(-1)) <= int32(0) {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	v309 = v92 + v89 - v91 - v288 - int32(2)
	v316 = v113 + int32(4)
	goto L41
L41:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4)))
	if v334 != 0 {
		goto L36
	} else {
		goto L43
	}
L42:
	;
	goto L37
L43:
	;
	v339 = int32(9)
	if v339 < v309+int32(1) {
		v309 = v309 - v339
		v316 = v316 + int32(4)
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	v373 = l1
	goto L47
L46:
	;
	v373 = v55
	goto L47
L47:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 16, 4)))
	v375 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4))) = v375
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 12, 1))) = uint8(v375)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 8))) = int64(1)
	v1345 = v375
	goto L10
L48:
	;
	v423 = base.I32_div_u_s(v389, int32(9))
	v434 = v389<<(uint(int32(2))%32) - v423*int32(36) + int32(16037148)
	v439 = v394
	goto L51
L49:
	;
	v475 = v394
	goto L50
L50:
	;
	v497 = v202 + v103
	v498 = v55 + v85 + v95 - v497
	v499 = int32(0)
	v501 = v475 - v202
	v505 = v501 + (v103 - v261) + base.B2i32(v183 <= v393)
	if v505 < v499 {
		goto L55
	} else {
		goto L56
	}
L51:
	;
	v460 = v439 - int32(1)
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 0, 4)))
	if v393 < v461 {
		v434 = v434 - int32(4)
		v439 = v460
		goto L51
	} else {
		goto L53
	}
L52:
	;
	v475 = v460
	goto L50
L53:
	;
	goto L52
L54:
	;
	if v499 < v498 {
		goto L61
	} else {
		goto L62
	}
L55:
	;
	v508 = int32(0)
	v512 = base.I32_div_u_s(v508-v505, int32(9))
	v521 = v508 - v512
	v522 = v508
	goto L54
L56:
	;
	goto L57
L57:
	;
	if v505 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v517 = int32(8)
	goto L60
L59:
	;
	v517 = int32(0)
	goto L60
L60:
	;
	v520 = base.I32_div_u_s(v517+v505, int32(9))
	v521 = v505
	v522 = v520
	goto L54
L61:
	;
	v524 = v498
	goto L63
L62:
	;
	v524 = int32(0)
	goto L63
L63:
	;
	if l1 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	v666 = int32(0)
	if v666 < v475 {
		goto L89
	} else {
		goto L90
	}
L65:
	;
	v525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v525)
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	if v528 < v527 {
		goto L68
	} else {
		goto L69
	}
L66:
	;
	goto L67
L67:
	;
	v538 = int32(0)
	v541 = v524 + v497
	if v538 < v541 {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	v530 = v527
	goto L70
L69:
	;
	v530 = v528
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v530
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v647 = v534
	v650 = v202
	v652 = v534 + v522<<(uint(int32(2))%32)
	v658 = l1 + int32(16)
	goto L64
L71:
	;
	v561 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 12, 1))))
	v562 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 1))))
	v563 = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 4, 4))) = v559 * v563
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 4))) = v558 * v563
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 0, 12, 1))) = uint8(base.B2i32(v562 != v561))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 16, 4)))
	if v558|v559 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L72:
	;
	v544 = int32(8)
	goto L74
L73:
	;
	v544 = v538
	goto L74
L74:
	;
	v547 = base.I32_div_s(v544+v541, int32(9))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 8, 4)))
	if v549 < v522+v547 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	if v549 < v522 {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	v556 = v547
	v557 = v538
	goto L77
L77:
	;
	v558 = v522
	v559 = v556
	v560 = v557
	goto L71
L78:
	;
	v558 = v549
	v559 = int32(0)
	v560 = int32(2)
	goto L71
L79:
	;
	goto L80
L80:
	;
	v556 = v549 - v522
	v557 = int32(1)
	goto L77
L81:
	;
	v575 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 0, 4))) = v575
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 0, 12, 1))) = uint8(v575)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 0, 0, 8))) = int64(1)
	v1345 = v575
	goto L10
L82:
	;
	goto L83
L83:
	;
	v582 = int32(16)
	v584 = int32(2)
	v589 = v571 + v558<<(uint(v584)%32) + v559<<(uint(v584)%32)
	if int32(0) <= v521 {
		v647 = v571
		v650 = v560
		v652 = v589
		v658 = v582
		goto L64
	} else {
		goto L84
	}
L84:
	;
	v597 = v521
	v605 = v571
	goto L85
L85:
	;
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 16, 4)))
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 0, 8, 4)))
	if base.Ui32(v622+v623<<(uint(int32(2))%32)) <= base.Ui32(v605) {
		v647 = v605
		v650 = v560
		v652 = v589
		v658 = v582
		goto L64
	} else {
		goto L87
	}
L86:
	;
	v647 = v631
	v650 = v560
	v652 = v589
	v658 = v582
	goto L64
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 0, 4))) = int32(0)
	v631 = v605 + int32(4)
	v633 = v597 + int32(1)
	if v633 != 0 {
		v597 = v633
		v605 = v631
		goto L85
	} else {
		goto L88
	}
L88:
	;
	goto L86
L89:
	;
	v669 = int32(8)
	goto L91
L90:
	;
	v669 = v666
	goto L91
L91:
	;
	v672 = base.I32_div_s(v669+v475, int32(9))
	v675 = v524 + v101*int32(18)
	v677 = int32(0)
	if v677 <= v675 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v680 = int32(8)
	goto L94
L93:
	;
	v680 = v677
	goto L94
L94:
	;
	v685 = base.I32_div_s(v675+v680+int32(1), int32(9))
	v686 = v672 + v685
	if v686 <= int32(2) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v689 = int32(2)
	goto L97
L96:
	;
	v689 = v686
	goto L97
L97:
	;
	v691 = v689 + int32(1)
	v692 = int32(2)
	v698 = v82 - (v691<<(uint(v692)%32)+int32(15))&int32(-16)
	v700 = v672 << (uint(v692) % 32)
	if v700 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	base.MemoryCopy(m, v698, v396, v700)
	goto L100
L99:
	;
	goto L100
L100:
	;
	v704 = (v691 - v672) << (uint(int32(2)) % 32)
	if v704 != 0 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	base.MemoryFill(m, v700+v698, int32(0), v704)
	goto L103
L102:
	;
	goto L103
L103:
	;
	v709 = int32(0)
	if v709 < v261 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v712 = int32(8)
	goto L106
L105:
	;
	v712 = v709
	goto L106
L106:
	;
	v715 = base.I32_div_s(v712+v261, int32(9))
	v730 = v715 << (uint(int32(2)) % 32)
	goto L107
L107:
	;
	v749 = v730 - int32(4)
	v750 = v749 + v180
	v751 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 0, 4)))
	if v751 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v759 = base.I32_div_s(int32(1000000000), v756+int32(1))
	v760 = v759 * v756
	v761 = base.I64_extend_i32_s(v759)
	if int32(0) < v749 {
		goto L113
	} else {
		goto L114
	}
L109:
	;
	if base.Ui32(v180) <= base.Ui32(v750) {
		v730 = v749
		goto L107
	} else {
		goto L112
	}
L110:
	;
	goto L111
L111:
	;
	goto L108
L112:
	;
	goto L111
L113:
	;
	v764 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4))))
	v767 = base.I64_div_s(v764*v761, int64(1000000000))
	v770 = v760 + base.I32_wrap_i64(v767)
	goto L115
L114:
	;
	v770 = v760
	goto L115
L115:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 4)))
	v773 = base.B2i32(v771 < v756)
	if v771 < v756 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v774 = v771
	goto L118
L117:
	;
	v774 = int32(0)
	goto L118
L118:
	;
	if v771 < v756 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v777 = int32(4)
	goto L121
L120:
	;
	v777 = int32(0)
	goto L121
L121:
	;
	v778 = v698 + v777
	if base.Ui32(v652) <= base.Ui32(v647) {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	if l1 == int32(0) {
		v1301 = v650
		goto L17
	} else {
		goto L162
	}
L123:
	;
	v1026 = v774
	v1031 = v778
	goto L122
L124:
	;
	goto L125
L125:
	;
	v788 = v774
	v797 = v778
	v801 = v647
	v803 = v777 + v698 + v749
	goto L126
L126:
	;
	v818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 0, 4)))
	if v788 != 0 {
		goto L129
	} else {
		goto L130
	}
L127:
	;
	v1026 = v1020
	v1031 = v1022
	goto L122
L128:
	;
	if l1 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L129:
	;
	v824 = int64(1000000000)
	v826 = base.I64_extend_i32_s(v818) + base.I64_extend_i32_s(v788)*v824
	v828 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 4, 4))))
	v831 = base.I64_div_s(v828*v761, v824)
	v833 = base.I64_div_s(v826*v761+v831, base.I64_extend_i32_s(v770))
	if v824 <= v833 {
		goto L132
	} else {
		goto L133
	}
L130:
	;
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	if v819 <= v818 {
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v999 = int64(0)
	goto L128
L132:
	;
	v837 = int64(999999999)
	goto L134
L133:
	;
	v837 = v833
	goto L134
L134:
	;
	if v749 <= int32(0) {
		v858 = v837
		goto L135
	} else {
		goto L136
	}
L135:
	;
	if base.B2i32(base.Ui32(v750+int32(4)) <= base.Ui32(v180)) == int32(0) {
		goto L138
	} else {
		goto L139
	}
L136:
	;
	v838 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4))))
	v841 = int64(1000000000)
	v844 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4))))
	v848 = v837 - base.I64_extend_i32_u(base.B2i32((v826-v837*v838)*v841+v828 < v837*v844))
	if v848*v844 <= (v826-v848*v838)*v841+v828 {
		v858 = v848
		goto L135
	} else {
		goto L137
	}
L137:
	;
	v858 = v848 - int64(1)
	goto L135
L138:
	;
	v869 = v749
	v870 = int32(0)
	goto L141
L139:
	;
	goto L140
L140:
	;
	if int32(0) <= v788 {
		v999 = v858
		goto L128
	} else {
		goto L157
	}
L141:
	;
	v895 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v869+v180)), 0, 4))))
	v896 = v858 * v895
	v897 = int64(1000000000)
	v898 = base.I64_div_s(v896, v897)
	v903 = v869 + v797
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 0, 4)))
	v906 = base.I32_wrap_i64(v898*v897-v896) + (v904 - v870)
	v908 = int32(base.Ui32(v906) >> (uint(int32(31)) % 32))
	if v906 < int32(0) {
		goto L143
	} else {
		goto L144
	}
L142:
	;
	if v924 <= v788 {
		v999 = v858
		goto L128
	} else {
		goto L150
	}
L143:
	;
	v914 = v906 + int32(1000000000)
	goto L145
L144:
	;
	v914 = v906
	goto L145
L145:
	;
	if v914 < int32(0) {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v921 = v908 + int32(1)
	v922 = v914 + int32(1000000000)
	goto L148
L147:
	;
	v921 = v908
	v922 = v914
	goto L148
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 0, 4))) = v922
	v924 = v921 + base.I32_wrap_i64(v898)
	v925 = int32(4)
	v926 = v869 - v925
	if base.Ui32(v180) < base.Ui32(v180+v926+v925) {
		v869 = v926
		v870 = v924
		goto L141
	} else {
		goto L149
	}
L149:
	;
	goto L142
L150:
	;
	v934 = int32(0)
	v941 = v934
	v943 = v934
	goto L151
L151:
	;
	v966 = v941 + v803
	v967 = v750 + v941
	v968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v967)), 0, 4)))
	v969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 0, 4)))
	v971 = v968 + (v969 + v943)
	v975 = base.B2i32(int32(999999999) < v971)
	if int32(999999999) < v971 {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	v999 = v858 - int64(1)
	goto L128
L153:
	;
	v976 = v971 - int32(1000000000)
	goto L155
L154:
	;
	v976 = v971
	goto L155
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v966)), 0, 4))) = v976
	if base.Ui32(v180) < base.Ui32(v967) {
		v941 = v941 - int32(4)
		v943 = v975
		goto L151
	} else {
		goto L156
	}
L156:
	;
	goto L152
L157:
	;
	v999 = v858 - int64(1)
	goto L128
L158:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v801)), 0, 4))) = uint32(v999)
	goto L160
L159:
	;
	goto L160
L160:
	;
	v1018 = int32(4)
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 0, 4)))
	v1022 = v797 + v1018
	v1024 = v801 + v1018
	if base.Ui32(v1024) < base.Ui32(v652) {
		v788 = v1020
		v797 = v1022
		v801 = v1024
		v803 = v803 + v1018
		goto L126
	} else {
		goto L161
	}
L161:
	;
	goto L127
L162:
	;
	if v1026 != 0 {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v1059 = v1031 - int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1059)), 0, 4))) = v1026
	v1061 = v1059
	goto L165
L164:
	;
	v1061 = v1031
	goto L165
L165:
	;
	v1063 = int32(0)
	if v1063 < v501 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v1066 = int32(8)
	goto L168
L167:
	;
	v1066 = v1063
	goto L168
L168:
	;
	v1069 = base.I32_div_s(v1066+v501, int32(9))
	v1070 = v1061 - v698
	v1073 = v1069 - v1070>>(uint(int32(2))%32)
	v1075 = int32(0)
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v1075 < v1076 {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v1079 = int32(8)
	goto L171
L170:
	;
	v1079 = v1075
	goto L171
L171:
	;
	v1080 = v1079 + v1076
	v1082 = base.I32_div_s(v1080, int32(9))
	v1083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 0, 4)))
	if base.Ui32(int32(16)) < base.Ui32(v1080+int32(8)) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	if v1073 <= int32(0) {
		goto L176
	} else {
		goto L177
	}
L173:
	;
	if v1073 != 0 {
		goto L172
	} else {
		goto L174
	}
L174:
	;
	v1088 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 0, 4))) = v1088
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v1088)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	v1345 = v1088
	goto L10
L175:
	;
	v1133 = int32(2)
	v1138 = v1061 + v1082<<(uint(v1133)%32) + v1073<<(uint(v1133)%32)
	v1140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v1141 = v1130 + v1132
	if v1140 < v1141 {
		goto L192
	} else {
		goto L193
	}
L176:
	;
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v1097 <= int32(0)-v1073 {
		goto L179
	} else {
		goto L180
	}
L177:
	;
	goto L178
L178:
	;
	v1120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v1120 < v1073 {
		goto L186
	} else {
		goto L187
	}
L179:
	;
	v1101 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 0, 4))) = v1101
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v1101)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	v1345 = int32(1)
	goto L10
L180:
	;
	goto L181
L181:
	;
	v1108 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1108
	v1110 = v1073 + v1082
	v1111 = int32(1)
	if v1108 <= v1073 {
		v1129 = v1083
		v1130 = v1110
		v1132 = v1111
		goto L175
	} else {
		goto L182
	}
L182:
	;
	v1116 = v1070 - v1069<<(uint(int32(2))%32)
	if v1116 != 0 {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	base.MemoryFill(m, v1083, int32(0), v1116)
	goto L185
L184:
	;
	goto L185
L185:
	;
	v1129 = v1083 + v1116
	v1130 = v1110
	v1132 = v1111
	goto L175
L186:
	;
	v1345 = int32(2)
	goto L10
L187:
	;
	goto L188
L188:
	;
	v1124 = v1073 * int32(9)
	v1125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v1124 < v1125 {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	v1127 = v1124
	goto L191
L190:
	;
	v1127 = v1125
	goto L191
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1127
	v1129 = v1083
	v1130 = v1082
	v1132 = v1073
	goto L175
L192:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = (v1140 - v1132) * int32(9)
	v1152 = v1138 + (v1140-v1141)<<(uint(int32(2))%32)
	v1153 = int32(1)
	goto L194
L193:
	;
	v1152 = v1138
	v1153 = int32(0)
	goto L194
L194:
	;
	if base.Ui32(v1152) <= base.Ui32(v1061) {
		v1301 = v1153
		goto L17
	} else {
		goto L195
	}
L195:
	;
	v1158 = v1061 + int32(4)
	if base.Ui32(v1158) < base.Ui32(v1152) {
		goto L198
	} else {
		goto L199
	}
L196:
	;
	v1254 = v1224
	v1256 = v1226
	goto L207
L197:
	;
	v1224 = v1061
	v1226 = v1129
	goto L196
L198:
	;
	v1160 = v1152
	goto L200
L199:
	;
	v1160 = v1158
	goto L200
L200:
	;
	v1161 = v1061 ^ int32(-1) + v1160
	if base.Ui32(v1161) < base.Ui32(int32(28)) {
		goto L197
	} else {
		goto L201
	}
L201:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v1061-v1129) {
		goto L197
	} else {
		goto L202
	}
L202:
	;
	v1167 = int32(2)
	v1170 = int32(base.Ui32(v1161)>>(uint(v1167)%32)) + int32(1)
	v1172 = v1170 & int32(2147483644)
	v1174 = v1172 << (uint(v1167) % 32)
	v1182 = v1061
	v1184 = v1129
	v1188 = v1172
	goto L203
L203:
	;
	v1207 = int32(0)
	base.Simd_p_fx0(m, v1182, v1184)
	v1211 = int32(16)
	v1216 = v1188 - int32(4)
	if v1216 != 0 {
		v1182 = v1182 + v1211
		v1184 = v1184 + v1211
		v1188 = v1216
		goto L203
	} else {
		goto L205
	}
L204:
	;
	if v1172 == v1170 {
		v1301 = v1153
		goto L17
	} else {
		goto L206
	}
L205:
	;
	goto L204
L206:
	;
	v1224 = v1061 + v1174
	v1226 = v1129 + v1174
	goto L196
L207:
	;
	v1278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 0, 4))) = v1278
	v1280 = int32(4)
	v1283 = v1254 + v1280
	if base.Ui32(v1283) < base.Ui32(v1152) {
		v1254 = v1283
		v1256 = v1256 + v1280
		goto L207
	} else {
		goto L209
	}
L208:
	;
	v1301 = v1153
	goto L17
L209:
	;
	goto L208
L210:
	;
	v1350 = F__Z25decimal_operation_resultsiPKcS0_(m, v1345, int32(8953159), int32(8763149))
	mBase = m.M
	v1351 = m.ExcPending
	if v1351 != 0 {
		goto L1
	} else {
		goto L213
	}
L211:
	;
	goto L212
L212:
	;
	if v1345&int32(2) != 0 {
		goto L214
	} else {
		goto L215
	}
L213:
	;
	goto L212
L214:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
	v1357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	v1358 = int32(65)
	v1359 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v1359)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v1358
	v1369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	goto L220
L215:
	;
	goto L216
L216:
	;
	switch v1345 {
	case 0, 1:
		v1575 = l1
		goto L3
	default:
		goto L257
	case 4:
		goto L258
	}
L217:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v1357 != int32(0)))
	goto L216
L218:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v1359
	goto L239
L220:
	;
	goto L221
L221:
	;
	v1374 = int32(9)
	v1375 = base.I32_div_u_s(v1358, v1374)
	v1378 = v1358 - v1375*v1374
	if v1378&int32(65535) != 0 {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1378&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1369)), 0, 4))) = v1385 - int32(1)
	v1391 = v1369 + int32(4)
	goto L224
L223:
	;
	v1391 = v1369
	goto L224
L224:
	;
	goto L226
L226:
	;
	goto L227
L227:
	;
	v1397 = v1375 - int32(1)
	if base.Ui32(v1397) < base.Ui32(int32(3)) {
		goto L229
	} else {
		goto L230
	}
L228:
	;
	v1434 = v1426
	v1438 = v1430
	goto L236
L229:
	;
	v1426 = v1391
	v1430 = v1375
	goto L228
L230:
	;
	goto L231
L231:
	;
	v1403 = v1397&int32(65535) + int32(1)
	v1405 = v1403 & int32(131068)
	v1413 = v1391
	v1415 = v1405
	goto L232
L232:
	;
	v1418, v1418__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
	base.Simd_p_v128_store(m, v1413, int32(0), v1418, v1418__h)
	v1424 = v1415 - int32(4)
	if v1424 != 0 {
		v1413 = v1413 + int32(16)
		v1415 = v1424
		goto L232
	} else {
		goto L234
	}
L233:
	;
	if v1405 == v1403 {
		goto L218
	} else {
		goto L235
	}
L234:
	;
	goto L233
L235:
	;
	v1426 = v1391 + v1405<<(uint(int32(2))%32)
	v1430 = v1375 - v1405
	goto L228
L236:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1434)), 0, 4))) = int32(999999999)
	v1447 = v1438 - int32(1)
	if v1447&int32(65535) != 0 {
		v1434 = v1434 + int32(4)
		v1438 = v1447
		goto L236
	} else {
		goto L238
	}
L237:
	;
	goto L218
L238:
	;
	goto L237
L239:
	;
	goto L217
L257:
	;
	v1569 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v1569)
	goto L4
L258:
	;
	v1552 = m.G1
	v1555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1552+int32(372))), 0, 4)))
	goto L259
L259:
	;
	v1556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1555)), 1883, 1))))
	if v1556&int32(4) == int32(0) {
		goto L257
	} else {
		goto L260
	}
L260:
	;
	v1563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1555)), 2516, 4)))
	v1564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1563)), 0, 4)))
	v1565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1564)), 1460, 4)))
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v1555, int32(1), int32(1365), v1565)
	mBase = m.M
	v1567 = m.ExcPending
	if v1567 != 0 {
		goto L1
	} else {
		goto L261
	}
L261:
	;
	goto L257
}
func F__ZN13Item_func_mul10decimal_opEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v25 int32
	_ = v25
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v186 int32
	_ = v186
	var v194 int32
	_ = v194
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v314 int64
	_ = v314
	var v315 int64
	_ = v315
	var v316 int64
	_ = v316
	var v317 int64
	_ = v317
	var v318 int64
	_ = v318
	var v326 int32
	_ = v326
	var v327 int64
	_ = v327
	var v330 int64
	_ = v330
	var v334 int32
	_ = v334
	var v335 int64
	_ = v335
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int64
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int64
	_ = v363
	var v365 int64
	_ = v365
	var v366 int64
	_ = v366
	var v369 int32
	_ = v369
	var v370 int64
	_ = v370
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v489 int32
	_ = v489
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v646 int32
	_ = v646
	var v647, v647__h uint64
	_, _ = v647, v647__h
	var v650 int32
	_ = v650
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v664 int32
	_ = v664
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v685 int32
	_ = v685
	var v687 int32
	_ = v687
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v720 int32
	_ = v720
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v743 int32
	_ = v743
	var v757 int32
	_ = v757
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v793 int32
	_ = v793
	var v795 int32
	_ = v795
	var v799 int32
	_ = v799
	var v801 int32
	_ = v801
	var v806 int32
	_ = v806
	var v832 int32
	_ = v832
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v872 int32
	_ = v872
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v881 int32
	_ = v881
	var v888 int32
	_ = v888
	var v894 int32
	_ = v894
	var v900 int32
	_ = v900
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v921, v921__h uint64
	_, _ = v921, v921__h
	var v927 int32
	_ = v927
	var v929 int32
	_ = v929
	var v933 int32
	_ = v933
	var v937 int32
	_ = v937
	var v941 int32
	_ = v941
	var v950 int32
	_ = v950
	var v1059 int32
	_ = v1059
	var v1060 int32
	_ = v1060
	var v1063 int32
	_ = v1063
	var v1067 int32
	_ = v1067
	var v1072 int32
	_ = v1072
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 - int32(128)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v16 = F__ZN4VDecC2EP4Item(m, v9+int32(8), v15)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v20, v20__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(76), v20, v20__h)
	base.Simd_p_v128_store(m, v16, int32(60), v6, v6__h)
	v25 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 116, 4))) = v25
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 108, 8))) = int64(0)
	base.Simd_p_v128_store(m, v16, int32(92), v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = v16 + int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4))) = int32(9)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v36 == v25 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	m.G0 = v9 + int32(128)
	return v1072
L4:
	;
	v1072 = int32(0)
	goto L3
L5:
	;
	v1067 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v1067)
	goto L4
L6:
	;
	F__ZN4VDec3setEP4Item(m, v16+int32(60), v12)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v43 == int32(0) {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
	if v46 == int32(0) {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v49 = int32(0)
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v49 < v69 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v832&int32(28) != 0 {
		goto L144
	} else {
		goto L145
	}
L11:
	;
	v72 = int32(8)
	goto L13
L12:
	;
	v72 = v49
	goto L13
L13:
	;
	v75 = base.I32_div_s(v72+v69, int32(9))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 16, 4)))
	v80 = int32(0)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	if v80 < v81 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v84 = int32(8)
	goto L16
L15:
	;
	v84 = v80
	goto L16
L16:
	;
	v87 = base.I32_div_s(v84+v81, int32(9))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
	v92 = int32(0)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if v92 < v93 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v96 = int32(8)
	goto L19
L18:
	;
	v96 = v92
	goto L19
L19:
	;
	v99 = base.I32_div_s(v96+v93, int32(9))
	v101 = int32(0)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	if v101 < v102 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v105 = int32(8)
	goto L22
L21:
	;
	v105 = v101
	goto L22
L22:
	;
	v108 = base.I32_div_s(v105+v102, int32(9))
	v109 = v99 + v108
	v111 = int32(0)
	v112 = v69 + v81
	if v111 < v112 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v115 = int32(8)
	goto L25
L24:
	;
	v115 = v111
	goto L25
L25:
	;
	v118 = base.I32_div_s(v115+v112, int32(9))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v122 = base.B2i32(v118+v109 <= v120)
	if v118+v109 <= v120 {
		v128 = v118
		v129 = v109
		v130 = int32(0)
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v131 = v75<<(uint(int32(2))%32) + v78
	v132 = v87<<(uint(int32(2))%32) + v90
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 1))))
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v133 != v134))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v128 * int32(9)
	v142 = v138 + v137
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v142
	if v118+v109 <= v120 {
		v217 = v108
		v219 = v87
		v224 = v99
		v228 = v75
		goto L31
	} else {
		goto L32
	}
L27:
	;
	if v120 < v118 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v128 = v120
	v129 = int32(0)
	v130 = int32(2)
	goto L26
L29:
	;
	goto L30
L30:
	;
	v128 = v118
	v129 = v120 - v118
	v130 = int32(1)
	goto L26
L31:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v236 = (v128 + v129) << (uint(int32(2)) % 32)
	if v236 != 0 {
		goto L54
	} else {
		goto L55
	}
L32:
	;
	v145 = v129 * int32(9)
	if v145 < v142 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v145
	goto L35
L34:
	;
	goto L35
L35:
	;
	if v128 < v118 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v149 = v118 - v128
	v152 = int32(base.Ui32(v149) >> (uint(int32(1)) % 32))
	v155 = int32(0)
	v217 = v155
	v219 = v87 - v152
	v224 = v155
	v228 = v75 - v149 + v152
	goto L31
L37:
	;
	goto L38
L38:
	;
	if v109 <= v129 {
		v217 = v108
		v219 = v87
		v224 = v99
		v228 = v75
		goto L31
	} else {
		goto L39
	}
L39:
	;
	v158 = int32(4)
	v167 = v108
	v168 = v109
	v174 = v99
	goto L40
L40:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132-v158+v167<<(uint(int32(2))%32))), 0, 4)))
	if v186 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v217 = v207
	v219 = v87
	v224 = v208
	v228 = v75
	goto L31
L42:
	;
	v210 = v168 - int32(1)
	if v129 < v210 {
		v167 = v207
		v168 = v210
		v174 = v208
		goto L40
	} else {
		goto L53
	}
L43:
	;
	v207 = v167 - int32(1)
	v208 = v174
	goto L42
L44:
	;
	goto L45
L45:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131-v158+v174<<(uint(int32(2))%32))), 0, 4)))
	if v194 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v207 = v167
	v208 = v174 - int32(1)
	goto L42
L47:
	;
	if v174 < v167 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v207 = v167 - int32(1)
	v208 = v174
	goto L42
L49:
	;
	goto L50
L50:
	;
	if v167 < v174 {
		goto L46
	} else {
		goto L51
	}
L51:
	;
	if v194 <= v186 {
		goto L46
	} else {
		goto L52
	}
L52:
	;
	v207 = v167 - int32(1)
	v208 = v174
	goto L42
L53:
	;
	goto L41
L54:
	;
	base.MemoryFill(m, v233, int32(0), v236)
	goto L56
L55:
	;
	goto L56
L56:
	;
	v239 = int32(2)
	v243 = v132 + v217<<(uint(v239)%32) - int32(4)
	v246 = v132 - v219<<(uint(v239)%32)
	if base.Ui32(v246) <= base.Ui32(v243) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	goto L10
L58:
	;
	v248 = int32(2)
	v249 = v228 << (uint(v248) % 32)
	v252 = v129 << (uint(v248) % 32)
	v254 = v128 << (uint(v248) % 32)
	v262 = v224 << (uint(v248) % 32)
	v265 = v131 + v262 - int32(4)
	v276 = v252 + (v233 + v254)
	v278 = v243
	v282 = v254 + v252 + v233 - int32(16)
	goto L61
L59:
	;
	goto L60
L60:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v480 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	if v480 == int32(0) {
		v525 = v479
		goto L103
	} else {
		goto L104
	}
L61:
	;
	if v262 <= int32(0)-v249 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L60
L63:
	;
	v451 = int32(4)
	v456 = v278 - v451
	if base.Ui32(v246) <= base.Ui32(v456) {
		v276 = v276 - v451
		v278 = v456
		v282 = v282 - v451
		goto L61
	} else {
		goto L102
	}
L64:
	;
	v290 = int32(0)
	v292 = v290
	v295 = v290
	v296 = v282
	goto L65
L65:
	;
	v314 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292+v265)), 0, 4))))
	v315 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 0, 4))))
	v316 = v314 * v315
	v317 = int64(1000000000)
	v318 = base.I64_div_s(v316, v317)
	v326 = v292 + v276 - int32(4)
	v327 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4))))
	v330 = base.I64_extend32_s(v318*int64(3294967296)+v316) + (v327 + base.I64_extend_i32_s(v295))
	v334 = base.B2i32(int64(999999999) < v330)
	if int64(999999999) < v330 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	if v350 == int32(0) {
		goto L63
	} else {
		goto L77
	}
L67:
	;
	v335 = v330 - v317
	goto L69
L68:
	;
	v335 = v330
	goto L69
L69:
	;
	if int64(1000000000) <= v335 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	if int64(999999999) < v330 {
		goto L73
	} else {
		goto L74
	}
L71:
	;
	v345 = v334
	v346 = v335
	goto L72
L72:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4))) = uint32(v346)
	v348 = int32(4)
	v350 = v345 + base.I32_wrap_i64(v318)
	v352 = v292 - v348
	if base.Ui32(v131-v249) <= base.Ui32(v265+v352) {
		v292 = v352
		v295 = v350
		v296 = v296 - v348
		goto L65
	} else {
		goto L76
	}
L73:
	;
	v344 = int32(2)
	goto L75
L74:
	;
	v344 = int32(1)
	goto L75
L75:
	;
	v345 = v344
	v346 = v335 - int64(1000000000)
	goto L72
L76:
	;
	goto L66
L77:
	;
	v357 = int32(2)
	v358 = v352 + v276
	v360 = v358 - int32(4)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v360) < base.Ui32(v361) {
		v832 = v357
		goto L57
	} else {
		goto L78
	}
L78:
	;
	v363 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 4))))
	v365 = v363 + base.I64_extend_i32_s(v350)
	v366 = int64(1000000000)
	v369 = base.B2i32(v365 < v366)
	if v365 < v366 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v384 = v358 - int32(8)
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v384) < base.Ui32(v385) {
		v832 = v357
		goto L57
	} else {
		goto L90
	}
L80:
	;
	v370 = v365
	goto L82
L81:
	;
	v370 = v365 - v366
	goto L82
L82:
	;
	if int64(1000000000) <= v370 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 4))) = base.I32_wrap_i64(v370) - int32(1000000000)
	if v365 < v366 {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	goto L85
L85:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 4))) = uint32(v370)
	if v365 < v366 {
		goto L63
	} else {
		goto L89
	}
L86:
	;
	v379 = int32(1)
	goto L88
L87:
	;
	v379 = int32(2)
	goto L88
L88:
	;
	v382 = v379
	goto L79
L89:
	;
	v382 = int32(1)
	goto L79
L90:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	v388 = v387 + v382
	if int32(999999999) < v388 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v393 = v388 - int32(1000000000)
	goto L93
L92:
	;
	v393 = v388
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4))) = v393
	if v388 < int32(1000000000) {
		goto L63
	} else {
		goto L94
	}
L94:
	;
	v398 = v296
	goto L95
L95:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v398) < base.Ui32(v418) {
		v832 = v357
		goto L57
	} else {
		goto L97
	}
L96:
	;
	goto L63
L97:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4)))
	v424 = base.B2i32(int32(999999998) < v420)
	if int32(999999998) < v420 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v425 = int32(-999999999)
	goto L100
L99:
	;
	v425 = int32(1)
	goto L100
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4))) = v420 + v425
	if int32(999999998) < v420 {
		v398 = v398 - int32(4)
		goto L95
	} else {
		goto L101
	}
L101:
	;
	goto L96
L102:
	;
	goto L62
L103:
	;
	v544 = int32(0)
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v544 < v545 {
		goto L109
	} else {
		goto L110
	}
L104:
	;
	v483 = int32(2)
	v489 = int32(0)
	goto L105
L105:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489+v479)), 0, 4)))
	if v511 != 0 {
		v525 = v479
		goto L103
	} else {
		goto L107
	}
L106:
	;
	v515 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4))) = v515
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v515)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v525 = v521
	goto L103
L107:
	;
	v513 = v489 + int32(4)
	if v128<<(uint(v483)%32)+v129<<(uint(v483)%32) != v513 {
		v489 = v513
		goto L105
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	v548 = int32(8)
	goto L111
L110:
	;
	v548 = v544
	goto L111
L111:
	;
	v551 = base.I32_div_s(v548+v545, int32(9))
	v552 = v551 + v128
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 0, 4)))
	if v553 != 0 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	if base.Ui32(v592) <= base.Ui32(v525) {
		goto L123
	} else {
		goto L124
	}
L113:
	;
	v592 = v525
	v594 = v552
	goto L112
L114:
	;
	goto L115
L115:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v554 < int32(10) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v592 = v525
	v594 = v552
	goto L112
L117:
	;
	goto L118
L118:
	;
	v557 = v554
	v561 = v525
	v563 = v552
	goto L119
L119:
	;
	v579 = v557 - int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v579
	v582 = v563 - int32(1)
	v584 = v561 + int32(4)
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 0, 4)))
	if v585 != 0 {
		v592 = v584
		v594 = v582
		goto L112
	} else {
		goto L121
	}
L120:
	;
	v592 = v584
	v594 = v582
	goto L112
L121:
	;
	if int32(18) < v557 {
		v557 = v579
		v561 = v584
		v563 = v582
		goto L119
	} else {
		goto L122
	}
L122:
	;
	goto L120
L123:
	;
	v832 = v130
	goto L57
L124:
	;
	if v594 == int32(0) {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	if base.Ui32(v594) < base.Ui32(int32(4)) {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	v681 = v664 & int32(7)
	if v681 != 0 {
		goto L134
	} else {
		goto L135
	}
L127:
	;
	v657 = v525
	v658 = v592
	v664 = v594
	goto L126
L128:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v592-v525) {
		goto L127
	} else {
		goto L129
	}
L129:
	;
	v620 = v594 & int32(-4)
	v622 = v620 << (uint(int32(2)) % 32)
	v628 = v525
	v629 = v592
	v630 = v620
	goto L130
L130:
	;
	v646 = int32(0)
	base.Simd_p_fx0(m, v629, v628)
	v650 = int32(16)
	v655 = v630 - int32(4)
	if v655 != 0 {
		v628 = v628 + v650
		v629 = v629 + v650
		v630 = v655
		goto L130
	} else {
		goto L132
	}
L131:
	;
	if v594 == v620 {
		goto L123
	} else {
		goto L133
	}
L132:
	;
	goto L131
L133:
	;
	v657 = v622 + v525
	v658 = v592 + v622
	v664 = v594 & int32(3)
	goto L126
L134:
	;
	v684 = v657
	v685 = v658
	v687 = v681
	goto L137
L135:
	;
	v713 = v657
	v714 = v658
	v720 = v664
	goto L136
L136:
	;
	if base.Ui32(v664-int32(1)) < base.Ui32(int32(7)) {
		goto L123
	} else {
		goto L140
	}
L137:
	;
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v685)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 0, 4))) = v705
	v707 = int32(4)
	v708 = v685 + v707
	v710 = v684 + v707
	v712 = v687 - int32(1)
	if v712 != 0 {
		v684 = v710
		v685 = v708
		v687 = v712
		goto L137
	} else {
		goto L139
	}
L138:
	;
	v713 = v710
	v714 = v708
	v720 = v664 & int32(-8)
	goto L136
L139:
	;
	goto L138
L140:
	;
	v736 = v713
	v737 = v714
	v743 = v720
	goto L141
L141:
	;
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 0, 4))) = v757
	v759 = int32(4)
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737+v759)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736+v759)), 0, 4))) = v763
	v765 = int32(8)
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737+v765)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736+v765)), 0, 4))) = v769
	v771 = int32(12)
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737+v771)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736+v771)), 0, 4))) = v775
	v777 = int32(16)
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737+v777)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736+v777)), 0, 4))) = v781
	v783 = int32(20)
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737+v783)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736+v783)), 0, 4))) = v787
	v789 = int32(24)
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737+v789)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736+v789)), 0, 4))) = v793
	v795 = int32(28)
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737+v795)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736+v795)), 0, 4))) = v799
	v801 = int32(32)
	v806 = v743 - v765
	if v806 != 0 {
		v736 = v736 + v801
		v737 = v737 + v801
		v743 = v806
		goto L141
	} else {
		goto L143
	}
L142:
	;
	goto L123
L143:
	;
	goto L142
L144:
	;
	v853 = F__Z25decimal_operation_resultsiPKcS0_(m, v832, int32(8953159), int32(8763149))
	mBase = m.M
	v854 = m.ExcPending
	if v854 != 0 {
		goto L1
	} else {
		goto L147
	}
L145:
	;
	goto L146
L146:
	;
	if v832&int32(2) != 0 {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	goto L146
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
	v860 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	v861 = int32(65)
	v862 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v862)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v861
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	goto L154
L149:
	;
	goto L150
L150:
	;
	if v832 == int32(2) {
		goto L191
	} else {
		goto L192
	}
L151:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v860 != int32(0)))
	goto L150
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v862
	goto L173
L154:
	;
	goto L155
L155:
	;
	v877 = int32(9)
	v878 = base.I32_div_u_s(v861, v877)
	v881 = v861 - v878*v877
	if v881&int32(65535) != 0 {
		goto L156
	} else {
		goto L157
	}
L156:
	;
	v888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v881&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 0, 4))) = v888 - int32(1)
	v894 = v872 + int32(4)
	goto L158
L157:
	;
	v894 = v872
	goto L158
L158:
	;
	goto L160
L160:
	;
	goto L161
L161:
	;
	v900 = v878 - int32(1)
	if base.Ui32(v900) < base.Ui32(int32(3)) {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	v937 = v929
	v941 = v933
	goto L170
L163:
	;
	v929 = v894
	v933 = v878
	goto L162
L164:
	;
	goto L165
L165:
	;
	v906 = v900&int32(65535) + int32(1)
	v908 = v906 & int32(131068)
	v916 = v894
	v918 = v908
	goto L166
L166:
	;
	v921, v921__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
	base.Simd_p_v128_store(m, v916, int32(0), v921, v921__h)
	v927 = v918 - int32(4)
	if v927 != 0 {
		v916 = v916 + int32(16)
		v918 = v927
		goto L166
	} else {
		goto L168
	}
L167:
	;
	if v908 == v906 {
		goto L152
	} else {
		goto L169
	}
L168:
	;
	goto L167
L169:
	;
	v929 = v894 + v908<<(uint(int32(2))%32)
	v933 = v878 - v908
	goto L162
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 0, 4))) = int32(999999999)
	v950 = v941 - int32(1)
	if v950&int32(65535) != 0 {
		v937 = v937 + int32(4)
		v941 = v950
		goto L170
	} else {
		goto L172
	}
L171:
	;
	goto L152
L172:
	;
	goto L171
L173:
	;
	goto L151
L191:
	;
	F__ZN9Item_func22raise_numeric_overflowEPKc(m, l0, int32(8763149))
	mBase = m.M
	v1059 = m.ExcPending
	if v1059 != 0 {
		goto L1
	} else {
		goto L194
	}
L192:
	;
	goto L193
L193:
	;
	v1063 = base.B2i32(int32(3) < v832)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v1063)
	if int32(3) < v832 {
		goto L4
	} else {
		goto L195
	}
L194:
	;
	v1060 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v1060)
	v1072 = l1
	goto L3
L195:
	;
	v1072 = l1
	goto L3
}
func F__ZN13Item_func_neg18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 100, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v7)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 696, 4)))
			v17 = m.T0[v16].(func(*base.Module, int32, int32) int32)(m, v13, l0)
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				return v17
			}
		}
	}
}
func F__ZN13Item_proc_int11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v61 int64
	_ = v61
	var v66 int32
	_ = v66
	var v70 int64
	_ = v70
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int64
	_ = v93
	var v96 int64
	_ = v96
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v111 int64
	_ = v111
	var v112 int32
	_ = v112
	var v116 int64
	_ = v116
	var v118 int64
	_ = v118
	var v119 int64
	_ = v119
	var v121 int64
	_ = v121
	var v127 int64
	_ = v127
	var v132 int32
	_ = v132
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v167 int64
	_ = v167
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v206 int32
	_ = v206
	var v209 int64
	_ = v209
	var v210 int32
	_ = v210
	var v215 int64
	_ = v215
	var v216 int64
	_ = v216
	var v219 int64
	_ = v219
	var v220 int64
	_ = v220
	var v226 int64
	_ = v226
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v238 int64
	_ = v238
	var v244 int32
	_ = v244
	var v245 int64
	_ = v245
	var v252 int64
	_ = v252
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v261 int64
	_ = v261
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v283 int32
	_ = v283
	var v285 int64
	_ = v285
	var v292 int32
	_ = v292
	var v296 int64
	_ = v296
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v319 int64
	_ = v319
	var v322 int64
	_ = v322
	var v326 int32
	_ = v326
	var v327 int64
	_ = v327
	var v328 int32
	_ = v328
	var v335 int32
	_ = v335
	var v338 int64
	_ = v338
	var v339 int32
	_ = v339
	var v344 int64
	_ = v344
	var v346 int64
	_ = v346
	var v347 int64
	_ = v347
	var v349 int64
	_ = v349
	var v355 int64
	_ = v355
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v370 int64
	_ = v370
	var v377 int64
	_ = v377
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v386 int64
	_ = v386
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v408 int32
	_ = v408
	var v410 int64
	_ = v410
	var v417 int32
	_ = v417
	var v421 int64
	_ = v421
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v444 int32
	_ = v444
	var v446 int64
	_ = v446
	var v449 int64
	_ = v449
	var v453 int32
	_ = v453
	var v454 int64
	_ = v454
	var v455 int32
	_ = v455
	var v462 int32
	_ = v462
	var v464 int64
	_ = v464
	var v466 int32
	_ = v466
	var v471 int64
	_ = v471
	var v473 int64
	_ = v473
	var v474 int64
	_ = v474
	var v476 int64
	_ = v476
	var v482 int64
	_ = v482
	var v487 int32
	_ = v487
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v508 int32
	_ = v508
	var v511 int64
	_ = v511
	var v519 int64
	_ = v519
	var v522 int64
	_ = v522
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v5 != 0 {
		v546 = int32(0)
		return v546
	} else {
		v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
		if v7 != 0 {
			v8 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v8)
			if v6 != int64(0) {
				v18 = int32(1)
				if base.Ui64(int64(1000000000)) <= base.Ui64(v6) {
					v24 = v18
					v25 = v6
					for {
						v30 = base.I64_div_u_s(v25, int64(1000000000))
						v32 = v24 + int32(1)
						if base.Ui64(int64(999999999999999999)) < base.Ui64(v25) {
							v24 = v32
							v25 = v30
							continue
						} else {
							break
						}
						break
					}
					v38 = v32
					v39 = v30
				} else {
					v38 = v18
					v39 = v6
				}
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				if v43 < v38 {
					v46 = v43
					v47 = int32(2)
				} else {
					v46 = v38
					v47 = v8
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
				v50 = int32(9)
				v53 = v46*v50 - v50
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v53
				if v39 != int64(0) {
					v59 = v53
					v61 = v39
					for {
						v66 = v59 + int32(1)
						v70 = base.I64_div_u_s(v61, int64(10))
						if base.Ui64(int64(9)) < base.Ui64(v61) {
							v59 = v66
							v61 = v70
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v66
				} else {
				}
				if v46 == int32(0) {
				} else {
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v85 = v82 + v46<<(uint(int32(2))%32)
					if v46&int32(1) == int32(0) {
						v100 = v85
						v101 = v6
						v102 = v46
					} else {
						v91 = v85 - int32(4)
						v93 = base.I64_div_u_s(v6, int64(1000000000))
						v96 = v93*int64(3294967296) + v6
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = uint32(v96)
						v100 = v91
						v101 = v93
						v102 = v46 - int32(1)
					}
					if v46 == int32(1) {
					} else {
						v109 = v100 - int32(8)
						v111 = v101
						v112 = v102
						for {
							v116 = base.I64_div_u_s(v111, int64(1000000000))
							v118 = base.I64_div_u_s(v111, int64(1000000000000000000))
							v119 = int64(3294967296)
							v121 = v116 + v118*v119
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = uint32(v121)
							v127 = v116*v119 + v111
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(4))), 0, 4))) = uint32(v127)
							v132 = v112 - int32(2)
							if v132 != 0 {
								v109 = v109 - int32(8)
								v111 = v118
								v112 = v132
								continue
							} else {
								break
							}
							break
						}
					}
				}
				v157 = v47
			} else {
				v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
				v142 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4))) = v142
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v142)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
				v157 = v142
			}
			v535 = v157
		} else {
			v158 = int32(0)
			v167 = int64(base.Ui64(v6) >> (uint(int64(63)) % 64))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v167)
			if v6 < int64(0) {
				if v6 == int64(-9223372036854775807-1) {
					v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if v174 <= int32(2) {
						v178 = v174
						v179 = int32(2)
					} else {
						v178 = int32(3)
						v179 = v158
					}
					v180 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v180
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v178*int32(9) - int32(8)
					if v178 == v180 {
						v495 = v179
						v534 = v495
					} else {
						v190 = v178 << (uint(int32(2)) % 32)
						v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						if v178 == int32(1) {
							v508 = v191 + v190
							v511 = int64(-9223372036854775807 - 1)
							v519 = base.I64_div_u_s(v511, int64(1000000000))
							v522 = v519*int64(3294967296) + v511
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508-int32(4))), 0, 4))) = uint32(v522)
							v534 = v179
						} else {
							v206 = v191 + v190 - int32(8)
							v209 = int64(-9223372036854775807 - 1)
							v210 = v178 & int32(-2)
							for {
								v215 = base.I64_div_u_s(v209, int64(1000000000000000000))
								v216 = int64(3294967296)
								v219 = base.I64_div_u_s(v209, int64(1000000000))
								v220 = v215*v216 + v219
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4))) = uint32(v220)
								v226 = v209 + v219*v216
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+int32(4))), 0, 4))) = uint32(v226)
								v229 = v206 - int32(8)
								v231 = v210 - int32(2)
								if v231 != 0 {
									v206 = v229
									v209 = v215
									v210 = v231
									continue
								} else {
									break
								}
								break
							}
							if v178&int32(1) == int32(0) {
								v495 = v179
								v534 = v495
							} else {
								v508 = v229 + int32(8)
								v511 = v215
								v519 = base.I64_div_u_s(v511, int64(1000000000))
								v522 = v519*int64(3294967296) + v511
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508-int32(4))), 0, 4))) = uint32(v522)
								v534 = v179
							}
						}
					}
				} else {
					v236 = int32(1)
					v238 = int64(0) - v6
					if base.Ui64(int64(1000000000)) <= base.Ui64(v238) {
						v244 = v236
						v245 = v238
						for {
							v252 = base.I64_div_u_s(v245, int64(1000000000))
							v254 = v244 + int32(1)
							if base.Ui64(int64(999999999999999999)) < base.Ui64(v245) {
								v244 = v254
								v245 = v252
								continue
							} else {
								break
							}
							break
						}
						v260 = v254
						v261 = v252
					} else {
						v260 = v236
						v261 = v238
					}
					v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if v267 < v260 {
						v270 = v267
						v271 = int32(2)
					} else {
						v270 = v260
						v271 = v158
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
					v274 = int32(9)
					v277 = v270*v274 - v274
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v277
					if v261 != int64(0) {
						v283 = v277
						v285 = v261
						for {
							v292 = v283 + int32(1)
							v296 = base.I64_div_u_s(v285, int64(10))
							if base.Ui64(int64(9)) < base.Ui64(v285) {
								v283 = v292
								v285 = v296
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v292
					} else {
					}
					if v270 == int32(0) {
						v495 = v271
					} else {
						v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v313 = v310 + v270<<(uint(int32(2))%32)
						if v270&int32(1) != 0 {
							v317 = v313 - int32(4)
							v319 = base.I64_div_u_s(v238, int64(1000000000))
							v322 = v319*int64(3294967296) - v6
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4))) = uint32(v322)
							v326 = v317
							v327 = v319
							v328 = v270 - int32(1)
						} else {
							v326 = v313
							v327 = v238
							v328 = v270
						}
						if v270 == int32(1) {
							v495 = v271
						} else {
							v335 = v326 - int32(8)
							v338 = v327
							v339 = v328
							for {
								v344 = base.I64_div_u_s(v338, int64(1000000000))
								v346 = base.I64_div_u_s(v338, int64(1000000000000000000))
								v347 = int64(3294967296)
								v349 = v344 + v346*v347
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = uint32(v349)
								v355 = v344*v347 + v338
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335+int32(4))), 0, 4))) = uint32(v355)
								v360 = v339 - int32(2)
								if v360 != 0 {
									v335 = v335 - int32(8)
									v338 = v346
									v339 = v360
									continue
								} else {
									break
								}
								break
							}
							v495 = v271
						}
					}
					v534 = v495
				}
			} else {
				if v6 == int64(0) {
					v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
					v499 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 4))) = v499
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v499)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(1)
					v534 = v499
				} else {
					v363 = int32(1)
					if base.Ui64(int64(1000000000)) <= base.Ui64(v6) {
						v369 = v363
						v370 = v6
						for {
							v377 = base.I64_div_u_s(v370, int64(1000000000))
							v379 = v369 + int32(1)
							if base.Ui64(int64(999999999999999999)) < base.Ui64(v370) {
								v369 = v379
								v370 = v377
								continue
							} else {
								break
							}
							break
						}
						v385 = v379
						v386 = v377
					} else {
						v385 = v363
						v386 = v6
					}
					v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
					if v392 < v385 {
						v395 = v392
						v396 = int32(2)
					} else {
						v395 = v385
						v396 = v158
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = int32(0)
					v399 = int32(9)
					v402 = v395*v399 - v399
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v402
					if v386 != int64(0) {
						v408 = v402
						v410 = v386
						for {
							v417 = v408 + int32(1)
							v421 = base.I64_div_u_s(v410, int64(10))
							if base.Ui64(int64(9)) < base.Ui64(v410) {
								v408 = v417
								v410 = v421
								continue
							} else {
								break
							}
							break
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v417
					} else {
					}
					if v395 == int32(0) {
						v495 = v396
					} else {
						v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
						v438 = v435 + v395<<(uint(int32(2))%32)
						if v395&int32(1) == int32(0) {
							v453 = v438
							v454 = v6
							v455 = v395
						} else {
							v444 = v438 - int32(4)
							v446 = base.I64_div_u_s(v6, int64(1000000000))
							v449 = v446*int64(3294967296) + v6
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4))) = uint32(v449)
							v453 = v444
							v454 = v446
							v455 = v395 - int32(1)
						}
						if v395 == int32(1) {
							v495 = v396
						} else {
							v462 = v453 - int32(8)
							v464 = v454
							v466 = v455
							for {
								v471 = base.I64_div_u_s(v464, int64(1000000000))
								v473 = base.I64_div_u_s(v464, int64(1000000000000000000))
								v474 = int64(3294967296)
								v476 = v471 + v473*v474
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4))) = uint32(v476)
								v482 = v471*v474 + v464
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462+int32(4))), 0, 4))) = uint32(v482)
								v487 = v466 - int32(2)
								if v487 != 0 {
									v462 = v462 - int32(8)
									v464 = v473
									v466 = v487
									continue
								} else {
									break
								}
								break
							}
							v495 = v396
						}
					}
					v534 = v495
				}
			}
			v535 = v534
		}
		if v535&int32(30) != 0 {
			v540 = F__Z25decimal_operation_resultsiPKcS0_(m, v535, int32(8953159), int32(8763149))
			mBase = m.M
			v543 = m.ExcPending
			if v543 != 0 {
				return int32(0)
			} else {
				v546 = l1
				return v546
			}
		} else {
			v546 = l1
			return v546
		}
	}
}
func F__ZN13Item_proc_int3setEPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32, int32, int32, int32, int32, int32) int64)(m, l3, l1, l2, int32(10), int32(0), v8+int32(12))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8))) = v16
		m.G0 = v8 + int32(16)
		return
	}
}
