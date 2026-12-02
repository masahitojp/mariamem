package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z13fts_word_freeP10fts_word_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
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
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
	if v6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = v6
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v5, v7)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	if v10 != 0 {
		v7 = v10
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
}
func F__Z13get_key_cachePK25st_mysql_const_lex_string(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	v2 = int32(0)
	if l0 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v18 = int32(27473024)
	goto L7
L2:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v7 != 0 {
		v12 = l0
		v13 = v7
		goto L1
	} else {
		goto L5
	}
L3:
	;
	goto L4
L4:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18584140, 0, 4)))
	v12 = int32(18584136)
	v13 = v10
	goto L1
L5:
	;
	goto L4
L6:
	;
	return v42
L7:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v22 == int32(27473028) {
		v42 = v2
		goto L6
	} else {
		goto L9
	}
L8:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	v42 = v40
	goto L6
L9:
	;
	if v22 == int32(0) {
		v42 = v2
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 108, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v30, v31, v32, v14, v13, int32(0))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	if v36 != 0 {
		v18 = v22 + int32(8)
		goto L7
	} else {
		goto L13
	}
L13:
	;
	goto L8
}
func F__Z13ib_wqueue_addP11ib_wqueue_tPvP16mem_block_info_tb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	if l3 == int32(0) {
		v7 = F___pthread_mutex_lock(m, l0)
		mBase = m.M
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		F__Z16ib_list_add_lastP9ib_list_tPvP16mem_block_info_t(m, v8, l1, l2)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v11 + int32(1)
			v15 = F___pthread_mutex_unlock(m, l0)
			mBase = m.M
			return
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		F__Z16ib_list_add_lastP9ib_list_tPvP16mem_block_info_t(m, v16, l1, l2)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v19 + int32(1)
			return
		}
	}
}
func F__Z13merge_buffersP10Sort_paramP11st_io_cacheS2_20Bounds_checked_arrayIhEP11Merge_chunkS6_S6_i(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v168 int64
	_ = v168
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int64
	_ = v232
	var v234 int64
	_ = v234
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v284 int64
	_ = v284
	var v285 int64
	_ = v285
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v339 int64
	_ = v339
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v382 int64
	_ = v382
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v498 int64
	_ = v498
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int64
	_ = v505
	var v507 int32
	_ = v507
	var v510 int64
	_ = v510
	var v512 int64
	_ = v512
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v568 int64
	_ = v568
	var v569 int64
	_ = v569
	var v578 int32
	_ = v578
	var v587 int32
	_ = v587
	var v592 int32
	_ = v592
	var v593 int64
	_ = v593
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v623 int64
	_ = v623
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v642 int64
	_ = v642
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v653 int32
	_ = v653
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v659 int64
	_ = v659
	var v664 int64
	_ = v664
	var v679 int64
	_ = v679
	var v703 int64
	_ = v703
	var v708 int64
	_ = v708
	var v711 int32
	_ = v711
	var v719 int32
	_ = v719
	var v724 int32
	_ = v724
	var v737 int64
	_ = v737
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v755 int32
	_ = v755
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v769 int32
	_ = v769
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v787 int32
	_ = v787
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v808 int64
	_ = v808
	var v809 int32
	_ = v809
	var v812 int64
	_ = v812
	var v853 int64
	_ = v853
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v862 int32
	_ = v862
	var v946 int32
	_ = v946
	var v950 int64
	_ = v950
	var v974 int64
	_ = v974
	var v979 int64
	_ = v979
	var v981 int64
	_ = v981
	var v991 int32
	_ = v991
	var v1022 int32
	_ = v1022
	var v1031 int32
	_ = v1031
	v37 = m.G0
	v39 = v37 - int32(48)
	m.G0 = v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4))) = v41
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
	v44 = m.G1
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44+int32(372))), 0, 4)))
	goto L1
L1:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3652, 4)))
	v49 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 3652, 4))) = v48 + v49
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 10224, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 10224, 4))) = v52 + v49
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 44, 4))) = v56
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v63 = base.I32_div_s(l6-l5, int32(48))
	v65 = v63 + v49
	v66 = base.I32_div_u_s(v60, v65)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 4)))
	if v71 == int32(2) {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	v74 = int32(40)
	goto L4
L3:
	;
	v74 = int32(16)
	goto L4
L4:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v74)), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 130, 1))))
	if v41 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v97 = int32(0)
	v101 = F_init_queue(m, v39+int32(8), v65, v97, v97, v93, v94, v97, v97)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L14
	} else {
		goto L15
	}
L6:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v93 = v82
	v94 = l0 + int32(112)
	goto L5
L7:
	;
	goto L8
L8:
	;
	if v68&int32(1) != 0 {
		v93 = int32(3014)
		v94 = l0
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
	if v91 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v92 = l0
	goto L12
L11:
	;
	v92 = v39 + int32(44)
	goto L12
L12:
	;
	v93 = int32(909)
	v94 = v92
	goto L5
L13:
	;
	m.G0 = v39 + int32(48)
	return v1031
L14:
	;
	return int32(0)
L15:
	;
	if v101 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v1031 = int32(1)
	goto L13
L17:
	;
	goto L18
L18:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v107 = base.I32_div_u_s(v106, v65)
	if base.Ui32(l5) <= base.Ui32(l6) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	F_delete_queue(m, v39+int32(8))
	mBase = m.M
	v1022 = m.ExcPending
	if v1022 != 0 {
		goto L14
	} else {
		goto L231
	}
L20:
	;
	if base.Ui32(v60) < base.Ui32(v65) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	v214 = v58 - int32(4)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	if v215 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L23:
	;
	v111 = int32(1)
	goto L25
L24:
	;
	v111 = v66
	goto L25
L25:
	;
	v118 = l5
	v121 = v79
	goto L26
L26:
	;
	v150 = v118 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 8))) = base.I64_extend_i32_u(v111)
	v154 = v121 + v107
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(20))), 0, 4))) = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(16))), 0, 4))) = v121
	v159 = int32(1)
	v162 = F__Z14read_to_bufferP11st_io_cacheP11Merge_chunkP10Sort_paramb(m, l1, v118, l0, v81&v159)
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L14
	} else {
		goto L28
	}
L27:
	;
	goto L22
L28:
	;
	if v162 == int32(-1) {
		v991 = v159
		goto L19
	} else {
		goto L29
	}
L29:
	;
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+int32(32))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 8))) = v168
	F_queue_insert(m, v39+int32(8), v118)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L14
	} else {
		goto L30
	}
L30:
	;
	v175 = v118 + int32(48)
	if base.Ui32(v175) <= base.Ui32(l6) {
		v118 = v175
		v121 = v154
		goto L26
	} else {
		goto L31
	}
L31:
	;
	goto L27
L32:
	;
	v307 = int32(0)
	v312 = base.B2i32(l7 != v307) & base.B2i32(v67 != v307)
	if v312 != 0 {
		goto L61
	} else {
		goto L62
	}
L33:
	;
	v218 = int32(0)
	v301 = v218
	v303 = v218
	goto L32
L34:
	;
	goto L35
L35:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
	if v58 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
	base.MemoryCopy(m, v215, v222, v58)
	goto L38
L37:
	;
	goto L38
L38:
	;
	if v67 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224+v214)), 0, 4)))
	v228 = v226
	goto L41
L40:
	;
	v228 = int32(0)
	goto L41
L41:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v229 + v58
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 32, 8)))
	v234 = v232 - int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 32, 8))) = v234
	if v234 != int64(0) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	F__downheap(m, v39+int32(8), int32(1))
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L14
	} else {
		goto L60
	}
L43:
	;
	v238 = int32(1)
	v241 = F__Z14read_to_bufferP11st_io_cacheP11Merge_chunkP10Sort_paramb(m, l1, v221, l0, v81&v238)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L14
	} else {
		goto L45
	}
L44:
	;
	v248 = F_queue_remove(m, v39+int32(8), int32(1))
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L14
	} else {
		goto L46
	}
L45:
	;
	switch v241 + int32(1) {
	case 0:
		v991 = v238
		goto L19
	case 1:
		goto L44
	default:
		goto L42
	}
L46:
	;
	v251 = v39 + int32(8)
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 8, 4)))
	if v256 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L42
L48:
	;
	goto L47
L49:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 16, 4)))
	v264 = v259 + int32(4)
	v268 = int32(1)
	goto L51
L50:
	;
	v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 40, 8)))
	v285 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 40, 8))) = v284 + v285
	goto L48
L51:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 20, 4)))
	if v262 == v271 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 16, 4))) = v262
	goto L50
L53:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 20, 4))) = v273
	goto L50
L54:
	;
	goto L55
L55:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 16, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 20, 4)))
	if v275 != v276 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v281 = v268 + int32(1)
	if base.Ui32(v256) < base.Ui32(v281) {
		goto L48
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	goto L52
L59:
	;
	v264 = v264 + int32(4)
	v268 = v281
	goto L51
L60:
	;
	v301 = v228
	v303 = v93
	goto L32
L61:
	;
	v313 = int32(-4)
	goto L63
L62:
	;
	v313 = v307
	goto L63
L63:
	;
	v314 = v58 - v59 + v313
	if l7 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v316 = v314
	goto L66
L65:
	;
	v316 = int32(0)
	goto L66
L66:
	;
	v319 = base.B2i32(l7 == int32(1)) & v68
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
	if base.Ui32(v320) < base.Ui32(int32(2)) {
		goto L72
	} else {
		goto L73
	}
L67:
	;
	v974 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 8))) = v78 + base.I64_extend_i32_s(v76-v77)
	v979 = v80 - v950
	if base.Ui64(v979) < base.Ui64(v974) {
		goto L228
	} else {
		goto L229
	}
L68:
	;
	v946 = int32(0)
	v950 = int64(0)
	goto L67
L69:
	;
	v991 = int32(1)
	goto L19
L70:
	;
	F__ZN3THD17send_kill_messageEv(m, v47)
	mBase = m.M
	v862 = m.ExcPending
	if v862 != 0 {
		goto L14
	} else {
		goto L227
	}
L71:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 4, 4)))
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 16, 4))) = v619
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 20, 4))) = v619 + v106
	v623 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 40, 8))) = v623
	if v303 == int32(0) {
		v664 = v593
		goto L157
	} else {
		goto L158
	}
L72:
	;
	v587 = v301
	v592 = v58
	v593 = v80
	goto L71
L73:
	;
	goto L74
L74:
	;
	v333 = v301
	v338 = v58
	v339 = v80
	goto L75
L75:
	;
	if v43&int32(1) != 0 {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v587 = v501
	v592 = v504
	v593 = v505
	goto L71
L77:
	;
	v376 = v333
	v381 = v338
	v382 = v339
	goto L82
L78:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 10404, 4)))
	if v363 != 0 {
		goto L70
	} else {
		goto L79
	}
L79:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 10632, 4)))
	if v364 == int32(0) {
		goto L77
	} else {
		goto L80
	}
L80:
	;
	F__ZN10Apc_target20process_apc_requestsEb(m, v47+int32(10624), int32(0))
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L14
	} else {
		goto L81
	}
L81:
	;
	goto L77
L82:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4)))
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v406)), 4, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4)))
	if v303 != 0 {
		goto L85
	} else {
		goto L86
	}
L83:
	;
	v532 = F_queue_remove(m, v39+int32(8), int32(1))
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L14
	} else {
		goto L142
	}
L84:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4))) = v507 + v504
	v510 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 32, 8)))
	v512 = v510 - int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 32, 8))) = v512
	if v512 != int64(0) {
		goto L138
	} else {
		goto L139
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v408
	v412 = m.T0[v303].(func(*base.Module, int32, int32, int32) int32)(m, v94, v39+int32(4), v39)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L14
	} else {
		goto L88
	}
L86:
	;
	v427 = v408
	v428 = v408
	goto L87
L87:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 130, 1))))
	if v429 == int32(1) {
		goto L98
	} else {
		goto L99
	}
L88:
	;
	if v412 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	if v67 == int32(0) {
		v501 = v376
		v504 = v381
		v505 = v382
		goto L84
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	if v67 != 0 {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418+v214)), 0, 4)))
	v501 = v420 + v376
	v504 = v381
	v505 = v382
	goto L84
L93:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422+v214)), 0, 4))) = v376
	goto L95
L94:
	;
	goto L95
L95:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v427 = v425
	v428 = v426
	goto L87
L96:
	;
	if v312&base.B2i32(base.Ui32(v376) < base.Ui32(v67)) != 0 {
		goto L113
	} else {
		goto L114
	}
L97:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v463 = v462
	v464 = v461
	goto L96
L98:
	;
	v432 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
	if v432 == int32(1) {
		goto L102
	} else {
		goto L103
	}
L99:
	;
	goto L100
L100:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v461 = v458
	goto L97
L101:
	;
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))))
	if v445 == int32(1) {
		goto L109
	} else {
		goto L110
	}
L102:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v438 != 0 {
		goto L105
	} else {
		goto L106
	}
L103:
	;
	goto L104
L104:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v444 = v443
	goto L101
L105:
	;
	v439 = int32(0)
	goto L107
L106:
	;
	v439 = v437
	goto L107
L107:
	;
	v444 = v435 + v439 + int32(4)
	goto L101
L108:
	;
	v454 = v444 + v453
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v455 == int32(0) {
		v461 = v454
		goto L97
	} else {
		goto L112
	}
L109:
	;
	v449 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427+v444)), 0, 2))))
	v453 = v449 + int32(2)
	goto L108
L110:
	;
	goto L111
L111:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v453 = v452
	goto L108
L112:
	;
	v463 = v453
	v464 = v454
	goto L96
L113:
	;
	if v303 == int32(0) {
		v496 = v376
		goto L130
	} else {
		goto L131
	}
L114:
	;
	if v319 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v468 = v464 - v463
	goto L117
L116:
	;
	v468 = v316
	goto L117
L117:
	;
	v469 = v428 + v468
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	if l7 != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v472 = v463
	goto L120
L119:
	;
	v472 = v464
	goto L120
L120:
	;
	if base.Ui32(v471+v472) <= base.Ui32(v470) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	if v472 == int32(0) {
		goto L113
	} else {
		goto L124
	}
L122:
	;
	goto L123
L123:
	;
	v481 = F__my_b_write(m, l2, v469, v472)
	mBase = m.M
	v482 = m.ExcPending
	if v482 != 0 {
		goto L14
	} else {
		goto L128
	}
L124:
	;
	if v472 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	base.MemoryCopy(m, v471, v469, v472)
	goto L127
L126:
	;
	goto L127
L127:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v478 + v472
	goto L113
L128:
	;
	if v481 != 0 {
		goto L69
	} else {
		goto L129
	}
L129:
	;
	goto L113
L130:
	;
	v498 = v382 - int64(1)
	if v498 == int64(0) {
		goto L68
	} else {
		goto L136
	}
L131:
	;
	if v464 != 0 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4)))
	base.MemoryCopy(m, v488, v489, v464)
	goto L134
L133:
	;
	goto L134
L134:
	;
	if v67 == int32(0) {
		v496 = v376
		goto L130
	} else {
		goto L135
	}
L135:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493+v214)), 0, 4)))
	v496 = v495
	goto L130
L136:
	;
	v501 = v496
	v504 = v464
	v505 = v498
	goto L84
L137:
	;
	goto L83
L138:
	;
	F__downheap(m, v39+int32(8), int32(1))
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L14
	} else {
		goto L141
	}
L139:
	;
	v516 = int32(1)
	v519 = F__Z14read_to_bufferP11st_io_cacheP11Merge_chunkP10Sort_paramb(m, l1, v407, l0, v81&v516)
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		goto L14
	} else {
		goto L140
	}
L140:
	;
	switch v519 + int32(1) {
	case 0:
		v991 = v516
		goto L19
	case 1:
		goto L137
	default:
		goto L138
	}
L141:
	;
	v376 = v501
	v381 = v504
	v382 = v505
	goto L82
L142:
	;
	v535 = v39 + int32(8)
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 8, 4)))
	if v540 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 16, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v578) {
		v333 = v501
		v338 = v504
		v339 = v505
		goto L75
	} else {
		goto L156
	}
L144:
	;
	goto L143
L145:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 16, 4)))
	v548 = v543 + int32(4)
	v552 = int32(1)
	goto L147
L146:
	;
	v568 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 40, 8)))
	v569 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 40, 8))) = v568 + v569
	goto L144
L147:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 4)))
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 20, 4)))
	if v546 == v555 {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 16, 4))) = v546
	goto L146
L149:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 20, 4))) = v557
	goto L146
L150:
	;
	goto L151
L151:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 16, 4)))
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 20, 4)))
	if v559 != v560 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v565 = v552 + int32(1)
	if base.Ui32(v540) < base.Ui32(v565) {
		goto L144
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	goto L148
L155:
	;
	v548 = v548 + int32(4)
	v552 = v565
	goto L147
L156:
	;
	goto L76
L157:
	;
	v679 = v664
	goto L176
L158:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v627
	v631 = m.T0[v303].(func(*base.Module, int32, int32, int32) int32)(m, v94, v39+int32(4), v39)
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L14
	} else {
		goto L159
	}
L159:
	;
	if v631 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4)))
	if v67 != 0 {
		goto L163
	} else {
		goto L164
	}
L161:
	;
	v647 = v587
	goto L162
L162:
	;
	if v67 != 0 {
		goto L166
	} else {
		goto L167
	}
L163:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635+v214)), 0, 4)))
	v639 = v637 + v587
	goto L165
L164:
	;
	v639 = v587
	goto L165
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4))) = v635 + v592
	v642 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 32, 8))) = v642 - int64(1)
	v647 = v639
	goto L162
L166:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v648+v214)), 0, 4))) = v647
	goto L168
L167:
	;
	goto L168
L168:
	;
	if v312&base.B2i32(base.Ui32(v647) < base.Ui32(v67)) != 0 {
		v664 = v593
		goto L157
	} else {
		goto L169
	}
L169:
	;
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
	if l7 != 0 {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v655 = v59
	goto L172
L171:
	;
	v655 = v58
	goto L172
L172:
	;
	v656 = F__ZL10my_b_writeP11st_io_cachePKhm(m, l2, v653+v316, v655)
	mBase = m.M
	v657 = m.ExcPending
	if v657 != 0 {
		goto L14
	} else {
		goto L173
	}
L173:
	;
	if v656 != 0 {
		goto L69
	} else {
		goto L174
	}
L174:
	;
	v659 = v593 - int64(1)
	if v659 == int64(0) {
		goto L68
	} else {
		goto L175
	}
L175:
	;
	v664 = v659
	goto L157
L176:
	;
	v703 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 32, 8)))
	if base.Ui64(v679) < base.Ui64(v703) {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	v946 = v857
	v950 = v853
	goto L67
L178:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 24, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 32, 8))) = v679
	v708 = v679
	goto L180
L179:
	;
	v708 = v703
	goto L180
L180:
	;
	if v708 != int64(0) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4)))
	v719 = v711
	v724 = int32(1)
	v737 = v708
	goto L184
L182:
	;
	goto L183
L183:
	;
	v853 = v679 - v708
	v854 = F__Z14read_to_bufferP11st_io_cacheP11Merge_chunkP10Sort_paramb(m, l1, v618, l0, v81&int32(1))
	mBase = m.M
	v855 = m.ExcPending
	if v855 != 0 {
		goto L14
	} else {
		goto L225
	}
L184:
	;
	v749 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 130, 1))))
	if v749 == int32(1) {
		goto L188
	} else {
		goto L189
	}
L185:
	;
	goto L183
L186:
	;
	if v312 != 0 {
		goto L204
	} else {
		goto L205
	}
L187:
	;
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v783 = v781
	v784 = v782
	goto L186
L188:
	;
	v752 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 129, 1))))
	if v752 == int32(1) {
		goto L192
	} else {
		goto L193
	}
L189:
	;
	goto L190
L190:
	;
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v781 = v778
	goto L187
L191:
	;
	v765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 1))))
	if v765 == int32(1) {
		goto L199
	} else {
		goto L200
	}
L192:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v758 != 0 {
		goto L195
	} else {
		goto L196
	}
L193:
	;
	goto L194
L194:
	;
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v764 = v763
	goto L191
L195:
	;
	v759 = int32(0)
	goto L197
L196:
	;
	v759 = v757
	goto L197
L197:
	;
	v764 = v755 + v759 + int32(4)
	goto L191
L198:
	;
	v774 = v764 + v773
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v775 == int32(0) {
		v781 = v774
		goto L187
	} else {
		goto L202
	}
L199:
	;
	v769 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764+v719)), 0, 2))))
	v773 = v769 + int32(2)
	goto L198
L200:
	;
	goto L201
L201:
	;
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v773 = v772
	goto L198
L202:
	;
	v783 = v774
	v784 = v773
	goto L186
L203:
	;
	if base.Ui64(base.I64_extend_i32_u(v724)) < base.Ui64(v812) {
		v719 = v809
		v724 = v724 + int32(1)
		v737 = v812
		goto L184
	} else {
		goto L224
	}
L204:
	;
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719+v314+v214)), 0, 4)))
	if base.Ui32(v787) < base.Ui32(v67) {
		v809 = v719
		v812 = v737
		goto L203
	} else {
		goto L207
	}
L205:
	;
	goto L206
L206:
	;
	if v319 != 0 {
		goto L208
	} else {
		goto L209
	}
L207:
	;
	goto L206
L208:
	;
	v790 = v783 - v784
	goto L210
L209:
	;
	v790 = v316
	goto L210
L210:
	;
	v791 = v719 + v790
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	if l7 != 0 {
		goto L212
	} else {
		goto L213
	}
L211:
	;
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4)))
	v806 = v805 + v783
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4))) = v806
	v808 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 32, 8)))
	v809 = v806
	v812 = v808
	goto L203
L212:
	;
	v794 = v784
	goto L214
L213:
	;
	v794 = v783
	goto L214
L214:
	;
	if base.Ui32(v793+v794) <= base.Ui32(v792) {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	if v794 == int32(0) {
		goto L211
	} else {
		goto L218
	}
L216:
	;
	goto L217
L217:
	;
	v803 = F__my_b_write(m, l2, v791, v794)
	mBase = m.M
	v804 = m.ExcPending
	if v804 != 0 {
		goto L14
	} else {
		goto L222
	}
L218:
	;
	if v794 != 0 {
		goto L219
	} else {
		goto L220
	}
L219:
	;
	base.MemoryCopy(m, v793, v791, v794)
	goto L221
L220:
	;
	goto L221
L221:
	;
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v800 + v794
	goto L211
L222:
	;
	if v803 != 0 {
		goto L69
	} else {
		goto L223
	}
L223:
	;
	goto L211
L224:
	;
	goto L185
L225:
	;
	v857 = base.B2i32(v854 == int32(-1))
	if v857^base.B2i32(v854 != int32(0)) != 0 {
		v679 = v853
		goto L176
	} else {
		goto L226
	}
L226:
	;
	goto L177
L227:
	;
	goto L69
L228:
	;
	v981 = v979
	goto L230
L229:
	;
	v981 = v974
	goto L230
L230:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 8))) = v981
	v991 = v946
	goto L19
L231:
	;
	v1031 = v991
	goto L13
}
func F__Z13rec_print_oldP8_IO_FILEPKh(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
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
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v318 int32
	_ = v318
	v12 = m.G0
	v14 = v12 - int32(144)
	m.G0 = v14
	v17 = l1 - int32(4)
	v18 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(6))), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 136, 4))) = v21 & int32(240)
	if v18&int32(256) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v29 = int32(1)
	goto L3
L2:
	;
	v29 = int32(2)
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 132, 4))) = v29
	v31 = int32(8)
	v39 = int32(base.Ui32((v18<<(uint(v31)%32)|int32(base.Ui32(v18)>>(uint(v31)%32)))&int32(2046)) >> (uint(int32(1)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 128, 4))) = v39
	v44 = F_fprintf(m, l0, int32(8931325), v14+int32(128))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	v47 = v18 & int32(65031)
	if v47 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8883106), int32(8705966), int32(1070))
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L4
	} else {
		goto L64
	}
L7:
	;
	v298 = F__ZL16rec_validate_oldPKh(m, l1)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L4
	} else {
		goto L63
	}
L8:
	;
	v50 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if v50&int32(65031) == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v56 = l1 - int32(3)
	if v50&int32(256) != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	F_fputc(m, int32(59), l0)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L4
	} else {
		goto L31
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 112, 4))) = int32(0)
	v104 = F_fprintf(m, l0, int32(8806545), v14+int32(112))
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L4
	} else {
		goto L25
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 80, 4))) = int32(0)
	v83 = F_fprintf(m, l0, int32(8806545), v14+int32(80))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L4
	} else {
		goto L18
	}
L13:
	;
	v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(7))), 0, 1))))
	if int32(0) <= v61 {
		v77 = v61
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v64 = int32(8)
	v66 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-v64)), 0, 2))))
	v72 = base.I32_extend16_s(v66<<(uint(v64)%32) | int32(base.Ui32(v66)>>(uint(v64)%32)))
	if v72 < int32(0) {
		goto L11
	} else {
		goto L17
	}
L16:
	;
	goto L11
L17:
	;
	v77 = v72 & int32(16383)
	goto L12
L18:
	;
	if base.Ui32(int32(31)) <= base.Ui32(v77) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, l0, l1, int32(30))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L4
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, l0, l1, v77)
	mBase = m.M
	v97 = m.ExcPending
	if v97 != 0 {
		goto L4
	} else {
		goto L24
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = v77
	v94 = F_fprintf(m, l0, int32(8870638), v14-int32(-64))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	goto L10
L24:
	;
	goto L10
L25:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	if v106&int32(1) != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 4))) = v125
	v130 = F_fprintf(m, l0, int32(8916128), v14+int32(96))
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L4
	} else {
		goto L30
	}
L27:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-int32(7))), 0, 1))))
	v125 = v111 & int32(127)
	goto L26
L28:
	;
	goto L29
L29:
	;
	v114 = int32(8)
	v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1-v114)), 0, 2))))
	v125 = (v116<<(uint(v114)%32) | int32(base.Ui32(v116)>>(uint(v114)%32))) & int32(16383)
	goto L26
L30:
	;
	goto L10
L31:
	;
	F_fputc(m, int32(10), l0)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L4
	} else {
		goto L32
	}
L32:
	;
	if v47 == int32(512) {
		goto L7
	} else {
		goto L33
	}
L33:
	;
	v149 = l1 - int32(8)
	v152 = int32(1)
	v153 = l1 - int32(10)
	goto L34
L34:
	;
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	v158 = int32(8)
	if base.Ui32(int32(base.Ui32((v157<<(uint(v158)%32)|int32(base.Ui32(v157)>>(uint(v158)%32)))&int32(2046))>>(uint(int32(1))%32))) <= base.Ui32(v152) {
		goto L6
	} else {
		goto L36
	}
L35:
	;
	goto L7
L36:
	;
	if v157&int32(256) != 0 {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	F_fputc(m, int32(59), l0)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L4
	} else {
		goto L60
	}
L38:
	;
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	if v235&int32(1) != 0 {
		goto L56
	} else {
		goto L57
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = v152
	v231 = F_fprintf(m, l0, int32(8806545), v14+int32(48))
	mBase = m.M
	v232 = m.ExcPending
	if v232 != 0 {
		goto L4
	} else {
		goto L54
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v152
	v206 = F_fprintf(m, l0, int32(8806545), v14+int32(32))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L4
	} else {
		goto L46
	}
L41:
	;
	v170 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	if v170 < int32(0) {
		goto L39
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v178 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 2))))
	v179 = int32(8)
	v184 = base.I32_extend16_s(v178<<(uint(v179)%32) | int32(base.Ui32(v178)>>(uint(v179)%32)))
	if v184 < int32(0) {
		goto L39
	} else {
		goto L45
	}
L44:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(1))), 0, 1))))
	v200 = v170
	v201 = v175 & int32(127)
	goto L40
L45:
	;
	v187 = int32(16383)
	v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(2))), 0, 2))))
	v192 = int32(8)
	v200 = v184 & v187
	v201 = (v191<<(uint(v192)%32) | int32(base.Ui32(v191)>>(uint(v192)%32))) & v187
	goto L40
L46:
	;
	v208 = v200 - v201
	if v208 == int32(-1) {
		goto L38
	} else {
		goto L47
	}
L47:
	;
	v211 = l1 + v201
	if base.Ui32(v208) <= base.Ui32(int32(30)) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, l0, v211, v208)
	mBase = m.M
	v215 = m.ExcPending
	if v215 != 0 {
		goto L4
	} else {
		goto L51
	}
L49:
	;
	goto L50
L50:
	;
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, l0, v211, int32(30))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L4
	} else {
		goto L52
	}
L51:
	;
	goto L37
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v208
	v223 = F_fprintf(m, l0, int32(8870638), v14+int32(16))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L4
	} else {
		goto L53
	}
L53:
	;
	goto L37
L54:
	;
	goto L38
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v266 - v265
	v270 = F_fprintf(m, l0, int32(8916128), v14)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L4
	} else {
		goto L59
	}
L56:
	;
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149+int32(1))), 0, 1))))
	v241 = int32(127)
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	v265 = v240 & v241
	v266 = v243 & v241
	goto L55
L57:
	;
	goto L58
L58:
	;
	v248 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+int32(2))), 0, 2))))
	v249 = int32(8)
	v254 = int32(16383)
	v256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 2))))
	v265 = (v248<<(uint(v249)%32) | int32(base.Ui32(v248)>>(uint(v249)%32))) & v254
	v266 = (v256<<(uint(v249)%32) | int32(base.Ui32(v256)>>(uint(v249)%32))) & v254
	goto L55
L59:
	;
	goto L37
L60:
	;
	F_fputc(m, int32(10), l0)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L4
	} else {
		goto L61
	}
L61:
	;
	v280 = int32(1)
	v285 = v152 + v280
	if v39 != v285 {
		v149 = v149 - v280
		v152 = v285
		v153 = v153 - int32(2)
		goto L34
	} else {
		goto L62
	}
L62:
	;
	goto L35
L63:
	;
	m.G0 = v14 + int32(144)
	return
L64:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z13write_bin_logP3THDbPKcmb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v13 != int32(1) {
		if l0 == int32(0) {
			v22 = F__current_thd(m)
			mBase = m.M
			v23 = v22
		} else {
			v23 = l0
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 7168, 4))) = int32(0)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 7164, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 7164, 4))) = int32(8595979)
		if l1 != 0 {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401184, 0, 4)))
			if base.Ui32(v29) < base.Ui32(int32(3)) {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 556, 4)))
				if v48 == int32(5) {
					v51 = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 544, 8))) = v51
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 8))) = v51
					v55 = int32(0)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 17, 2))) = uint16(v55)
					v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 564, 1))))
					if v57 == v55 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 552, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 536, 8))) = int64(0)
					} else {
					}
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 688, 4)))
					v65 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v65
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 1))) = uint8(v65)
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 560, 4)))
					v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 564, 1))))
					if v71 != 0 {
						v72 = v69
					} else {
						v72 = v65
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 556, 4))) = v72
				} else {
				}
				v74 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v74)
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
				if v77 == int32(2) {
					F__ZN3THD12reset_killedEv(m, l0)
					mBase = m.M
					v81 = m.ExcPending
					if v81 != 0 {
						return int32(0)
					} else {
						v82 = m.G1
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(368))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = int32(0)
						v116 = v74
						v119 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, int32(1), l2, l3, l4, int32(0), v116)
						mBase = m.M
						v120 = m.ExcPending
						if v120 != 0 {
							return int32(0)
						} else {
							v121 = int32(0)
							if l0 == v121 {
								v127 = F__current_thd(m)
								mBase = m.M
								v128 = v127
							} else {
								v128 = l0
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7168, 4))) = int32(0)
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4))) = v121
							v135 = base.B2i32(int32(0) < v119)
							m.G0 = v10 + int32(16)
							return v135
						}
					}
				} else {
					v82 = m.G1
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = int32(0)
					v116 = v74
					v119 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, int32(1), l2, l3, l4, int32(0), v116)
					mBase = m.M
					v120 = m.ExcPending
					if v120 != 0 {
						return int32(0)
					} else {
						v121 = int32(0)
						if l0 == v121 {
							v127 = F__current_thd(m)
							mBase = m.M
							v128 = v127
						} else {
							v128 = l0
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7168, 4))) = int32(0)
						v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4))) = v121
						v135 = base.B2i32(int32(0) < v119)
						m.G0 = v10 + int32(16)
						return v135
					}
				}
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 556, 4)))
				if v33 != int32(5) {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 556, 4)))
					if v48 == int32(5) {
						v51 = int64(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 544, 8))) = v51
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 8))) = v51
						v55 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 17, 2))) = uint16(v55)
						v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 564, 1))))
						if v57 == v55 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 552, 4))) = int32(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 536, 8))) = int64(0)
						} else {
						}
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 688, 4)))
						v65 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v65
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 1))) = uint8(v65)
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 560, 4)))
						v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 564, 1))))
						if v71 != 0 {
							v72 = v69
						} else {
							v72 = v65
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 556, 4))) = v72
					} else {
					}
					v74 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v74)
					v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
					if v77 == int32(2) {
						F__ZN3THD12reset_killedEv(m, l0)
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							return int32(0)
						} else {
							v82 = m.G1
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(368))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = int32(0)
							v116 = v74
							v119 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, int32(1), l2, l3, l4, int32(0), v116)
							mBase = m.M
							v120 = m.ExcPending
							if v120 != 0 {
								return int32(0)
							} else {
								v121 = int32(0)
								if l0 == v121 {
									v127 = F__current_thd(m)
									mBase = m.M
									v128 = v127
								} else {
									v128 = l0
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7168, 4))) = int32(0)
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4))) = v121
								v135 = base.B2i32(int32(0) < v119)
								m.G0 = v10 + int32(16)
								return v135
							}
						}
					} else {
						v82 = m.G1
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(368))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = int32(0)
						v116 = v74
						v119 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, int32(1), l2, l3, l4, int32(0), v116)
						mBase = m.M
						v120 = m.ExcPending
						if v120 != 0 {
							return int32(0)
						} else {
							v121 = int32(0)
							if l0 == v121 {
								v127 = F__current_thd(m)
								mBase = m.M
								v128 = v127
							} else {
								v128 = l0
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7168, 4))) = int32(0)
							v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4))) = v121
							v135 = base.B2i32(int32(0) < v119)
							m.G0 = v10 + int32(16)
							return v135
						}
					}
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
					if v36 == int32(0) {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 556, 4)))
						if v48 == int32(5) {
							v51 = int64(0)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 544, 8))) = v51
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 8))) = v51
							v55 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 17, 2))) = uint16(v55)
							v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 564, 1))))
							if v57 == v55 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 552, 4))) = int32(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 536, 8))) = int64(0)
							} else {
							}
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 688, 4)))
							v65 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v65
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 1))) = uint8(v65)
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 560, 4)))
							v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 564, 1))))
							if v71 != 0 {
								v72 = v69
							} else {
								v72 = v65
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 556, 4))) = v72
						} else {
						}
						v74 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v74)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
						if v77 == int32(2) {
							F__ZN3THD12reset_killedEv(m, l0)
							mBase = m.M
							v81 = m.ExcPending
							if v81 != 0 {
								return int32(0)
							} else {
								v82 = m.G1
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(368))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = int32(0)
								v116 = v74
								v119 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, int32(1), l2, l3, l4, int32(0), v116)
								mBase = m.M
								v120 = m.ExcPending
								if v120 != 0 {
									return int32(0)
								} else {
									v121 = int32(0)
									if l0 == v121 {
										v127 = F__current_thd(m)
										mBase = m.M
										v128 = v127
									} else {
										v128 = l0
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7168, 4))) = int32(0)
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4))) = v121
									v135 = base.B2i32(int32(0) < v119)
									m.G0 = v10 + int32(16)
									return v135
								}
							}
						} else {
							v82 = m.G1
							v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(368))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = int32(0)
							v116 = v74
							v119 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, int32(1), l2, l3, l4, int32(0), v116)
							mBase = m.M
							v120 = m.ExcPending
							if v120 != 0 {
								return int32(0)
							} else {
								v121 = int32(0)
								if l0 == v121 {
									v127 = F__current_thd(m)
									mBase = m.M
									v128 = v127
								} else {
									v128 = l0
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7168, 4))) = int32(0)
								v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4))) = v121
								v135 = base.B2i32(int32(0) < v119)
								m.G0 = v10 + int32(16)
								return v135
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = l2
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v36
						F__Z17sql_print_warningPKcz(m, int32(8844224), v10)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							return int32(0)
						} else {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 556, 4)))
							if v48 == int32(5) {
								v51 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 544, 8))) = v51
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 8))) = v51
								v55 = int32(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 17, 2))) = uint16(v55)
								v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 564, 1))))
								if v57 == v55 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 552, 4))) = int32(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 536, 8))) = int64(0)
								} else {
								}
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 688, 4)))
								v65 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 80, 4))) = v65
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 1))) = uint8(v65)
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 560, 4)))
								v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 564, 1))))
								if v71 != 0 {
									v72 = v69
								} else {
									v72 = v65
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 556, 4))) = v72
							} else {
							}
							v74 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10464, 1))) = uint8(v74)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
							if v77 == int32(2) {
								F__ZN3THD12reset_killedEv(m, l0)
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									return int32(0)
								} else {
									v82 = m.G1
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(368))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = int32(0)
									v116 = v74
									v119 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, int32(1), l2, l3, l4, int32(0), v116)
									mBase = m.M
									v120 = m.ExcPending
									if v120 != 0 {
										return int32(0)
									} else {
										v121 = int32(0)
										if l0 == v121 {
											v127 = F__current_thd(m)
											mBase = m.M
											v128 = v127
										} else {
											v128 = l0
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7168, 4))) = int32(0)
										v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4))) = v121
										v135 = base.B2i32(int32(0) < v119)
										m.G0 = v10 + int32(16)
										return v135
									}
								}
							} else {
								v82 = m.G1
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(368))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))) = int32(0)
								v116 = v74
								v119 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, int32(1), l2, l3, l4, int32(0), v116)
								mBase = m.M
								v120 = m.ExcPending
								if v120 != 0 {
									return int32(0)
								} else {
									v121 = int32(0)
									if l0 == v121 {
										v127 = F__current_thd(m)
										mBase = m.M
										v128 = v127
									} else {
										v128 = l0
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7168, 4))) = int32(0)
									v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4))) = v121
									v135 = base.B2i32(int32(0) < v119)
									m.G0 = v10 + int32(16)
									return v135
								}
							}
						}
					}
				}
			}
		} else {
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
			v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 556, 4)))
			if v98 != int32(5) {
				v115 = int32(0)
			} else {
				v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 4)))
				if v101 == int32(0) {
					v115 = int32(0)
				} else {
					__sv1, __sv1__h = base.Simd_p_fx133(m, v101, 0x5250000041d, 0x787000004a0)
					if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
						v109 = int32(0)
					} else {
						v109 = v101
					}
					v115 = v109
				}
			}
			v116 = v115
			v119 = F__ZN3THD12binlog_queryENS_22enum_binlog_query_typeEPKcmbbbi(m, l0, int32(1), l2, l3, l4, int32(0), v116)
			mBase = m.M
			v120 = m.ExcPending
			if v120 != 0 {
				return int32(0)
			} else {
				v121 = int32(0)
				if l0 == v121 {
					v127 = F__current_thd(m)
					mBase = m.M
					v128 = v127
				} else {
					v128 = l0
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7168, 4))) = int32(0)
				v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 7164, 4))) = v121
				v135 = base.B2i32(int32(0) < v119)
				m.G0 = v10 + int32(16)
				return v135
			}
		}
	} else {
		v135 = int32(0)
		m.G0 = v10 + int32(16)
		return v135
	}
}
