package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12ha_myisammrg11index_firstEPh(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1240, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v10 = F__myrg_init_queue(m, v7, v8, int32(1))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v71
L2:
	;
	return int32(0)
L3:
	;
	if v10 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v14 = m.G1
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(368))), 0, 4)))
	goto L7
L5:
	;
	goto L6
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	if v19 != v20 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v71 = v18
	goto L1
L8:
	;
	v71 = v62
	goto L1
L9:
	;
	v24 = v19
	goto L12
L10:
	;
	v42 = v19
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v42
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 92, 4)))
	if v50 == int32(0) {
		v71 = int32(137)
		goto L1
	} else {
		goto L21
	}
L12:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v32 = F_mi_rfirst(m, v30, int32(0), v8)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L2
	} else {
		goto L14
	}
L13:
	;
	v42 = v39
	goto L11
L14:
	;
	if v32 != int32(137) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if v32 != 0 {
		v62 = v32
		goto L8
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v39 = v24 + int32(16)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	if v39 != v40 {
		v24 = v39
		goto L12
	} else {
		goto L20
	}
L18:
	;
	F_queue_insert(m, v7+int32(84), v24)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L2
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	goto L13
L21:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 84, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v54
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v57 = F__myrg_mi_read_record(m, v56, l1)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	v62 = v57
	goto L8
}
func F__ZN12ha_myisammrg13set_lock_typeE13thr_lock_type(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 552, 4))) = l1
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	if v6 == int32(0) {
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 148, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 552, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 556, 4))) = l1
		v13 = v6 + int32(4)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
		if v13 == v14 {
		} else {
			v18 = v13
			for {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 148, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 552, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 556, 4))) = l1
				v24 = v19 + int32(4)
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1300, 4)))
				if v24 != v25 {
					v18 = v24
					continue
				} else {
					break
				}
				break
			}
		}
	}
	return
}
func F__ZN12ha_myisammrg6createEPKcP5TABLEP14HA_CREATE_INFO(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v23 int32
	_ = v23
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
	v6 = m.G0
	v8 = v6 - int32(528)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 648, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 644, 4)))
	if base.Ui32(v12) < base.Ui32(v11) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(8739535)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8783080)
		F_my_error(m, int32(1478), int32(0), v8)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v36 = int32(138)
			m.G0 = v8 + int32(528)
			return v36
		}
	} else {
		v30 = F_fn_format(m, v8+int32(16), l1, int32(8953159), int32(8766466), int32(260))
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			v34 = F__ZN12ha_myisammrg10create_mrgEPKcP14HA_CREATE_INFO(m, l0, v8+int32(16), l3)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v36 = v34
				m.G0 = v8 + int32(528)
				return v36
			}
		}
	}
}
func F__ZN12ha_partition11index_firstEPh(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 32, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3500, 4)))
	v7 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3500, 4))) = v6 - v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = int32(0)
	v14 = F__ZN12ha_partition17common_first_lastEPh(m, l0, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		return v14
	}
}
func F__ZN12ha_partition13external_lockEP3THDi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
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
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int64
	_ = v34
	var v43 int32
	_ = v43
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
	var v114 int64
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v154 int32
	_ = v154
	var v163 int32
	_ = v163
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v193 int64
	_ = v193
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v214 int64
	_ = v214
	var v218 int64
	_ = v218
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v233 int64
	_ = v233
	var v258 int32
	_ = v258
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v283 int32
	_ = v283
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v357, v357__h uint64
	_, _ = v357, v357__h
	var v359, v359__h uint64
	_, _ = v359, v359__h
	var v360, v360__h uint64
	_, _ = v360, v360__h
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v392 int64
	_ = v392
	var v393 int64
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v411 int64
	_ = v411
	var v412 int64
	_ = v412
	var v415 int32
	_ = v415
	var v418 int64
	_ = v418
	var v423 int64
	_ = v423
	var v431 int32
	_ = v431
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v460 int64
	_ = v460
	var v464 int64
	_ = v464
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v478 int32
	_ = v478
	var v479 int64
	_ = v479
	var v504 int32
	_ = v504
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v526 int32
	_ = v526
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v621 int64
	_ = v621
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v643 int64
	_ = v643
	var v652 int32
	_ = v652
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v669 int32
	_ = v669
	var v676 int32
	_ = v676
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v684 int32
	_ = v684
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v701 int32
	_ = v701
	var v702 int64
	_ = v702
	var v706 int64
	_ = v706
	var v709 int32
	_ = v709
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v720 int32
	_ = v720
	var v721 int64
	_ = v721
	var v746 int32
	_ = v746
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v766 int32
	_ = v766
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v16 = l0 + int32(1552)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v19 = v17 + int32(192)
	v21 = base.B2i32(l2 == int32(2))
	if l2 == int32(2) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v766
L2:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1312, 4)))
	if v583 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L3:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1568, 4)))
	v532 = int32(base.Ui32(v526+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v532 != 0 {
		goto L113
	} else {
		goto L114
	}
L4:
	;
	v431 = v54
	goto L96
L5:
	;
	v22 = v16
	goto L7
L6:
	;
	v22 = v19
	goto L7
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if base.Ui32(v26) <= base.Ui32(v27) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v54) < base.Ui32(v55) {
		goto L18
	} else {
		goto L19
	}
L9:
	;
	v30 = int32(0)
	v31 = v26
	goto L12
L10:
	;
	goto L11
L11:
	;
	v54 = int32(-1)
	goto L8
L12:
	;
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
	if v34 != int64(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	v54 = base.I32_wrap_i64(base.I64_ctz(v34)) + v30
	goto L8
L15:
	;
	goto L16
L16:
	;
	v43 = v31 + int32(8)
	if base.Ui32(v43) <= base.Ui32(v27) {
		v30 = v30 - int32(-64)
		v31 = v43
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	if l2 == int32(2) {
		goto L4
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	if l2 == int32(2) {
		goto L3
	} else {
		goto L64
	}
L21:
	;
	v60 = v54
	goto L22
L22:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67+v60<<(uint(int32(2))%32))), 0, 4)))
	v72 = F__ZN7handler16ha_external_lockEP3THDi(m, v71, l1, l2)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L20
L24:
	;
	return int32(0)
L25:
	;
	if v72 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	if base.Ui32(v54) < base.Ui32(v60) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1552, 4)))
	v192 = v187 + int32(base.Ui32(v60)>>(uint(int32(3))%32))&int32(536870904)
	v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 8))) = v193 | int64(1)<<(uint(base.I64_extend_i32_u(v60))%64)
	v203 = int32(-1)
	v205 = v60 + int32(1)
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	if base.Ui32(v206) <= base.Ui32(v205) {
		v258 = v203
		goto L51
	} else {
		goto L52
	}
L29:
	;
	v81 = v54
	goto L32
L30:
	;
	goto L31
L31:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1568, 4)))
	v181 = int32(base.Ui32(v175+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v181 == int32(0) {
		v766 = v72
		goto L1
	} else {
		goto L49
	}
L32:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v88 = int32(2)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v81<<(uint(v88)%32))), 0, 4)))
	v93 = F__ZN7handler16ha_external_lockEP3THDi(m, v91, l1, v88)
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L24
	} else {
		goto L34
	}
L33:
	;
	goto L31
L34:
	;
	v99 = int32(-1)
	v101 = v81 + int32(1)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if base.Ui32(v102) <= base.Ui32(v101) {
		v154 = v99
		goto L36
	} else {
		goto L37
	}
L35:
	;
	if base.Ui32(v163) < base.Ui32(v60) {
		v81 = v163
		goto L32
	} else {
		goto L48
	}
L36:
	;
	v163 = v154
	goto L35
L37:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v109 = v104 + int32(base.Ui32(v101)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v110 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 8)))
	v114 = v110 & (int64(-1) << (uint(base.I64_extend_i32_u(v101)) % 64))
	if v114 == int64(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v120 = v109 + int32(8)
	v121 = v101
	goto L41
L39:
	;
	goto L40
L40:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v114)>>(uint(base.I64_extend_i32_u(v101&int32(63)))%64)))&int32(1) != 0 {
		goto L45
	} else {
		goto L46
	}
L41:
	;
	if base.Ui32(v117) < base.Ui32(v120) {
		v154 = v99
		goto L36
	} else {
		goto L43
	}
L42:
	;
	v163 = base.I32_wrap_i64(base.I64_ctz(v129)) | v128&int32(-64)
	goto L35
L43:
	;
	v128 = v121 - int32(-64)
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 8)))
	if v129 == int64(0) {
		v120 = v120 + int32(8)
		v121 = v128
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	v163 = v101
	goto L35
L46:
	;
	goto L47
L47:
	;
	v154 = base.I32_wrap_i64(base.I64_ctz(v114)) | v101&int32(-64)
	goto L36
L48:
	;
	goto L33
L49:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1552, 4)))
	base.MemoryFill(m, v184, int32(0), v181)
	v766 = v72
	goto L1
L50:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v267) < base.Ui32(v268) {
		v60 = v267
		goto L22
	} else {
		goto L63
	}
L51:
	;
	v267 = v258
	goto L50
L52:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v213 = v208 + int32(base.Ui32(v205)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 8)))
	v218 = v214 & (int64(-1) << (uint(base.I64_extend_i32_u(v205)) % 64))
	if v218 == int64(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v224 = v213 + int32(8)
	v225 = v205
	goto L56
L54:
	;
	goto L55
L55:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v218)>>(uint(base.I64_extend_i32_u(v205&int32(63)))%64)))&int32(1) != 0 {
		goto L60
	} else {
		goto L61
	}
L56:
	;
	if base.Ui32(v221) < base.Ui32(v224) {
		v258 = v203
		goto L51
	} else {
		goto L58
	}
L57:
	;
	v267 = base.I32_wrap_i64(base.I64_ctz(v233)) | v232&int32(-64)
	goto L50
L58:
	;
	v232 = v225 - int32(-64)
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 8)))
	if v233 == int64(0) {
		v224 = v224 + int32(8)
		v225 = v232
		goto L56
	} else {
		goto L59
	}
L59:
	;
	goto L57
L60:
	;
	v267 = v205
	goto L50
L61:
	;
	goto L62
L62:
	;
	v258 = base.I32_wrap_i64(base.I64_ctz(v218)) | v205&int32(-64)
	goto L51
L63:
	;
	goto L23
L64:
	;
	v283 = l0 + int32(1600)
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 16, 4)))
	v295 = int32(63)
	v297 = int32(6)
	v298 = int32(base.Ui32(v294+v295) >> (uint(v297) % 32))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	v303 = int32(base.Ui32(v299+v295) >> (uint(v297) % 32))
	if base.Ui32(v298) < base.Ui32(v303) {
		goto L67
	} else {
		goto L68
	}
L65:
	;
	goto L2
L66:
	;
	v411 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 8)))
	v412 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 0, 8)))
	if base.Ui32(v294) < base.Ui32(v299) {
		goto L90
	} else {
		goto L91
	}
L67:
	;
	v305 = v298
	goto L69
L68:
	;
	v305 = v303
	goto L69
L69:
	;
	if base.Ui32(v305) < base.Ui32(int32(2)) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v401 = v293
	v402 = v292
	goto L66
L71:
	;
	goto L72
L72:
	;
	v309 = v292 ^ int32(-1)
	v312 = v292 + v305<<(uint(int32(3))%32)
	v313 = int32(8)
	v314 = v312 - v313
	v316 = v292 + v313
	if base.Ui32(v316) < base.Ui32(v314) {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	v382 = v372
	v383 = v373
	goto L87
L74:
	;
	v372 = v293
	v373 = v292
	goto L73
L75:
	;
	v318 = v314
	goto L77
L76:
	;
	v318 = v316
	goto L77
L77:
	;
	v319 = v309 + v318
	if base.Ui32(v319) < base.Ui32(int32(152)) {
		goto L74
	} else {
		goto L78
	}
L78:
	;
	v323 = v312 - int32(8)
	if base.Ui32(v316) < base.Ui32(v323) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v325 = v323
	goto L81
L80:
	;
	v325 = v316
	goto L81
L81:
	;
	v330 = (v325+v309)&int32(-8) + int32(8)
	if base.B2i32(base.Ui32(v292) < base.Ui32(v293+v330))&base.B2i32(base.Ui32(v293) < base.Ui32(v330+v292)) != 0 {
		goto L74
	} else {
		goto L82
	}
L82:
	;
	v336 = int32(3)
	v339 = int32(base.Ui32(v319)>>(uint(v336)%32)) + int32(1)
	v341 = v339 & int32(1073741822)
	v343 = v341 << (uint(v336) % 32)
	v344 = v293 + v343
	v345 = v343 + v292
	v348 = v292
	v349 = v293
	v350 = v341
	goto L83
L83:
	;
	v356 = int32(0)
	base.Simd_p_fx108(m, v348, v349)
	v363 = int32(16)
	v368 = v350 - int32(2)
	if v368 != 0 {
		v348 = v348 + v363
		v349 = v349 + v363
		v350 = v368
		goto L83
	} else {
		goto L85
	}
L84:
	;
	if v341 == v339 {
		v401 = v344
		v402 = v345
		goto L66
	} else {
		goto L86
	}
L85:
	;
	goto L84
L86:
	;
	v372 = v344
	v373 = v345
	goto L73
L87:
	;
	v392 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 8)))
	v393 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 8))) = v392 | v393
	v396 = int32(8)
	v397 = v382 + v396
	v399 = v383 + v396
	if base.Ui32(v399) < base.Ui32(v314) {
		v382 = v397
		v383 = v399
		goto L87
	} else {
		goto L89
	}
L88:
	;
	v401 = v397
	v402 = v399
	goto L66
L89:
	;
	goto L88
L90:
	;
	v415 = v294
	goto L92
L91:
	;
	v415 = v299
	goto L92
L92:
	;
	v418 = int64(-1)
	if v415&int32(63) != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v423 = int64(-1)<<(uint(base.I64_extend_i32_u(v415))%64) ^ v418
	goto L95
L94:
	;
	v423 = v418
	goto L95
L95:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 8))) = v411 | v412&v423
	goto L65
L96:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v438 = int32(2)
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437+v431<<(uint(v438)%32))), 0, 4)))
	v443 = F__ZN7handler16ha_external_lockEP3THDi(m, v441, l1, v438)
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L24
	} else {
		goto L98
	}
L97:
	;
	goto L3
L98:
	;
	v449 = int32(-1)
	v451 = v431 + int32(1)
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if base.Ui32(v452) <= base.Ui32(v451) {
		v504 = v449
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v513) < base.Ui32(v514) {
		v431 = v513
		goto L96
	} else {
		goto L112
	}
L100:
	;
	v513 = v504
	goto L99
L101:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v459 = v454 + int32(base.Ui32(v451)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v460 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 8)))
	v464 = v460 & (int64(-1) << (uint(base.I64_extend_i32_u(v451)) % 64))
	if v464 == int64(0) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v470 = v459 + int32(8)
	v471 = v451
	goto L105
L103:
	;
	goto L104
L104:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v464)>>(uint(base.I64_extend_i32_u(v451&int32(63)))%64)))&int32(1) != 0 {
		goto L109
	} else {
		goto L110
	}
L105:
	;
	if base.Ui32(v467) < base.Ui32(v470) {
		v504 = v449
		goto L100
	} else {
		goto L107
	}
L106:
	;
	v513 = base.I32_wrap_i64(base.I64_ctz(v479)) | v478&int32(-64)
	goto L99
L107:
	;
	v478 = v471 - int32(-64)
	v479 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 8)))
	if v479 == int64(0) {
		v470 = v470 + int32(8)
		v471 = v478
		goto L105
	} else {
		goto L108
	}
L108:
	;
	goto L106
L109:
	;
	v513 = v451
	goto L99
L110:
	;
	goto L111
L111:
	;
	v504 = base.I32_wrap_i64(base.I64_ctz(v464)) | v451&int32(-64)
	goto L100
L112:
	;
	goto L97
L113:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1552, 4)))
	base.MemoryFill(m, v533, int32(0), v532)
	goto L115
L114:
	;
	goto L115
L115:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	if v536 != int32(1) {
		goto L2
	} else {
		goto L116
	}
L116:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 316, 4)))
	if v540 != int32(4) {
		goto L2
	} else {
		goto L117
	}
L117:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 4, 4)))
	switch v546 - int32(4) {
	case 0, 36, 37, 67, 68:
		v565 = int32(1)
		goto L119
	case 1, 2:
		goto L122
	case 3:
		goto L123
	default:
		goto L120
	case 26:
		goto L121
	}
L118:
	;
	if v567 == int32(0) {
		goto L2
	} else {
		goto L124
	}
L119:
	;
	v567 = v565
	goto L118
L120:
	;
	v560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 110, 1))))
	v565 = int32(base.Ui32(v560&int32(64)) >> (uint(int32(6)) % 32))
	goto L119
L121:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 4080, 4)))
	v567 = base.B2i32(v557 == int32(1))
	goto L118
L122:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 4080, 4)))
	v567 = base.B2i32(v554 == int32(2))
	goto L118
L123:
	;
	v549 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 4692, 1))))
	v567 = base.B2i32(v549&int32(2) == int32(0))
	goto L118
L124:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	F__ZN14partition_info16vers_check_limitEP3THD(m, v570, l1)
	mBase = m.M
	v572 = m.ExcPending
	if v572 != 0 {
		goto L24
	} else {
		goto L125
	}
L125:
	;
	goto L2
L126:
	;
	v616 = int32(0)
	if l2 != int32(1) {
		v766 = v616
		goto L1
	} else {
		goto L133
	}
L127:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4)))
	if v586 == int32(0) {
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v594 = v586
	v595 = v583 + int32(4)
	goto L129
L129:
	;
	v601 = F__ZN7handler16ha_external_lockEP3THDi(m, v594, l1, l2)
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L24
	} else {
		goto L131
	}
L130:
	;
	goto L126
L131:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 4)))
	if v603 != 0 {
		v594 = v603
		v595 = v595 + int32(4)
		goto L129
	} else {
		goto L132
	}
L132:
	;
	goto L130
L133:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v619)), 152, 4)))
	if v620 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v621 = int64(4294967784)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v621
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 0, 4)))
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v621
	v629 = m.T0[v624].(func(*base.Module, int32, int32, int32, int32) int32)(m, v620, v13, int32(0), int32(1))
	mBase = m.M
	v630 = m.ExcPending
	if v630 != 0 {
		goto L24
	} else {
		goto L137
	}
L135:
	;
	goto L136
L136:
	;
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if base.Ui32(v635) <= base.Ui32(v636) {
		goto L139
	} else {
		goto L140
	}
L137:
	;
	goto L136
L138:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v664) <= base.Ui32(v663) {
		v766 = v616
		goto L1
	} else {
		goto L148
	}
L139:
	;
	v639 = int32(0)
	v640 = v635
	goto L142
L140:
	;
	goto L141
L141:
	;
	v663 = int32(-1)
	goto L138
L142:
	;
	v643 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 0, 8)))
	if v643 != int64(0) {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	goto L141
L144:
	;
	v663 = base.I32_wrap_i64(base.I64_ctz(v643)) + v639
	goto L138
L145:
	;
	goto L146
L146:
	;
	v652 = v640 + int32(8)
	if base.Ui32(v652) <= base.Ui32(v636) {
		v639 = v639 - int32(-64)
		v640 = v652
		goto L142
	} else {
		goto L147
	}
L147:
	;
	goto L143
L148:
	;
	v669 = v663
	goto L149
L149:
	;
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676+v669<<(uint(int32(2))%32))), 0, 4)))
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 4)))
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 368, 4)))
	v683 = m.T0[v682].(func(*base.Module, int32) int32)(m, v680)
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L24
	} else {
		goto L151
	}
L150:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v759 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v758)), 4, 1))) = uint8(v759)
	v766 = v616
	goto L1
L151:
	;
	if v683 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v691 = int32(-1)
	v693 = v669 + int32(1)
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if base.Ui32(v694) <= base.Ui32(v693) {
		v746 = v691
		goto L156
	} else {
		goto L157
	}
L153:
	;
	goto L154
L154:
	;
	goto L150
L155:
	;
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v755) < base.Ui32(v756) {
		v669 = v755
		goto L149
	} else {
		goto L168
	}
L156:
	;
	v755 = v746
	goto L155
L157:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v701 = v696 + int32(base.Ui32(v693)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v702 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701)), 0, 8)))
	v706 = v702 & (int64(-1) << (uint(base.I64_extend_i32_u(v693)) % 64))
	if v706 == int64(0) {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	v712 = v701 + int32(8)
	v713 = v693
	goto L161
L159:
	;
	goto L160
L160:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v706)>>(uint(base.I64_extend_i32_u(v693&int32(63)))%64)))&int32(1) != 0 {
		goto L165
	} else {
		goto L166
	}
L161:
	;
	if base.Ui32(v709) < base.Ui32(v712) {
		v746 = v691
		goto L156
	} else {
		goto L163
	}
L162:
	;
	v755 = base.I32_wrap_i64(base.I64_ctz(v721)) | v720&int32(-64)
	goto L155
L163:
	;
	v720 = v713 - int32(-64)
	v721 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 0, 8)))
	if v721 == int64(0) {
		v712 = v712 + int32(8)
		v713 = v720
		goto L161
	} else {
		goto L164
	}
L164:
	;
	goto L162
L165:
	;
	v755 = v693
	goto L155
L166:
	;
	goto L167
L167:
	;
	v746 = base.I32_wrap_i64(base.I64_ctz(v706)) | v693&int32(-64)
	goto L156
L168:
	;
	v766 = v616
	goto L1
}
func F__ZN12ha_partition13idx_cond_pushEjP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v30 int32
	_ = v30
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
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
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int64
	_ = v87
	var v96 int32
	_ = v96
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v142 int64
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v182 int32
	_ = v182
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v211 int64
	_ = v211
	var v215 int64
	_ = v215
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v230 int64
	_ = v230
	var v255 int32
	_ = v255
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v275 int32
	_ = v275
	var v280 int32
	_ = v280
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v9 = v7 + int32(168)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	if base.Ui32(v13) <= base.Ui32(v14) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v280
L2:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v41) < base.Ui32(v42) {
		goto L12
	} else {
		goto L13
	}
L3:
	;
	v17 = int32(0)
	v18 = v13
	goto L6
L4:
	;
	goto L5
L5:
	;
	v41 = int32(-1)
	goto L2
L6:
	;
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 8)))
	if v21 != int64(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
L8:
	;
	v41 = base.I32_wrap_i64(base.I64_ctz(v21)) + v17
	goto L2
L9:
	;
	goto L10
L10:
	;
	v30 = v18 + int32(8)
	if base.Ui32(v30) <= base.Ui32(v14) {
		v17 = v17 - int32(-64)
		v18 = v30
		goto L6
	} else {
		goto L11
	}
L11:
	;
	goto L7
L12:
	;
	v48 = v41
	goto L15
L13:
	;
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1072, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4))) = l2
	v275 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 1))) = uint8(v275)
	v280 = int32(0)
	goto L1
L15:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v48<<(uint(int32(2))%32))), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 552, 4)))
	v57 = m.T0[v56].(func(*base.Module, int32, int32, int32) int32)(m, v54, l1, l2)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	return int32(0)
L18:
	;
	if v57 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	if l2 != v57 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v195 = v193 + int32(168)
	v200 = int32(-1)
	v202 = v48 + int32(1)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 16, 4)))
	if base.Ui32(v203) <= base.Ui32(v202) {
		v255 = v200
		goto L55
	} else {
		goto L56
	}
L22:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v48<<(uint(int32(2))%32))), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 556, 4)))
	m.T0[v68].(func(*base.Module, int32))(m, v66)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L17
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v75 = v73 + int32(168)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	if base.Ui32(v79) <= base.Ui32(v80) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L24
L26:
	;
	if base.Ui32(v48) <= base.Ui32(v107) {
		v280 = l2
		goto L1
	} else {
		goto L36
	}
L27:
	;
	v83 = int32(0)
	v84 = v79
	goto L30
L28:
	;
	goto L29
L29:
	;
	v107 = int32(-1)
	goto L26
L30:
	;
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 8)))
	if v87 != int64(0) {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L29
L32:
	;
	v107 = base.I32_wrap_i64(base.I64_ctz(v87)) + v83
	goto L26
L33:
	;
	goto L34
L34:
	;
	v96 = v84 + int32(8)
	if base.Ui32(v96) <= base.Ui32(v80) {
		v83 = v83 - int32(-64)
		v84 = v96
		goto L30
	} else {
		goto L35
	}
L35:
	;
	goto L31
L36:
	;
	v109 = v107
	goto L37
L37:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+v109<<(uint(int32(2))%32))), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 556, 4)))
	m.T0[v120].(func(*base.Module, int32))(m, v118)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L17
	} else {
		goto L39
	}
L38:
	;
	v280 = l2
	goto L1
L39:
	;
	v127 = int32(-1)
	v129 = v109 + int32(1)
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 16, 4)))
	if base.Ui32(v130) <= base.Ui32(v129) {
		v182 = v127
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if base.Ui32(v191) < base.Ui32(v48) {
		v109 = v191
		goto L37
	} else {
		goto L53
	}
L41:
	;
	v191 = v182
	goto L40
L42:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	v137 = v132 + int32(base.Ui32(v129)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 8)))
	v142 = v138 & (int64(-1) << (uint(base.I64_extend_i32_u(v129)) % 64))
	if v142 == int64(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
	v148 = v137 + int32(8)
	v149 = v129
	goto L46
L44:
	;
	goto L45
L45:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v142)>>(uint(base.I64_extend_i32_u(v129&int32(63)))%64)))&int32(1) != 0 {
		goto L50
	} else {
		goto L51
	}
L46:
	;
	if base.Ui32(v145) < base.Ui32(v148) {
		v182 = v127
		goto L41
	} else {
		goto L48
	}
L47:
	;
	v191 = base.I32_wrap_i64(base.I64_ctz(v157)) | v156&int32(-64)
	goto L40
L48:
	;
	v156 = v149 - int32(-64)
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 8)))
	if v157 == int64(0) {
		v148 = v148 + int32(8)
		v149 = v156
		goto L46
	} else {
		goto L49
	}
L49:
	;
	goto L47
L50:
	;
	v191 = v129
	goto L40
L51:
	;
	goto L52
L52:
	;
	v182 = base.I32_wrap_i64(base.I64_ctz(v142)) | v129&int32(-64)
	goto L41
L53:
	;
	goto L38
L54:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v264) < base.Ui32(v265) {
		v48 = v264
		goto L15
	} else {
		goto L67
	}
L55:
	;
	v264 = v255
	goto L54
L56:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
	v210 = v205 + int32(base.Ui32(v202)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 8)))
	v215 = v211 & (int64(-1) << (uint(base.I64_extend_i32_u(v202)) % 64))
	if v215 == int64(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 4)))
	v221 = v210 + int32(8)
	v222 = v202
	goto L60
L58:
	;
	goto L59
L59:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v215)>>(uint(base.I64_extend_i32_u(v202&int32(63)))%64)))&int32(1) != 0 {
		goto L64
	} else {
		goto L65
	}
L60:
	;
	if base.Ui32(v218) < base.Ui32(v221) {
		v255 = v200
		goto L55
	} else {
		goto L62
	}
L61:
	;
	v264 = base.I32_wrap_i64(base.I64_ctz(v230)) | v229&int32(-64)
	goto L54
L62:
	;
	v229 = v222 - int32(-64)
	v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 8)))
	if v230 == int64(0) {
		v221 = v221 + int32(8)
		v222 = v229
		goto L60
	} else {
		goto L63
	}
L63:
	;
	goto L61
L64:
	;
	v264 = v202
	goto L54
L65:
	;
	goto L66
L66:
	;
	v255 = base.I32_wrap_i64(base.I64_ctz(v215)) | v202&int32(-64)
	goto L55
L67:
	;
	goto L16
}
func F__ZN12ha_partition14index_read_mapEPhPKhj16ha_rkey_function(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	v6 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 32, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 3508, 4)))
	v10 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 3508, 4))) = v9 - v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1444, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1440, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4))) = l2
	v21 = F__ZN12ha_partition17common_index_readEPhb(m, l0, l1, v10)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		return int32(0)
	} else {
		return v21
	}
}
func F__ZN12ha_partition15bulk_update_rowEPKhS1_Py(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 64, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32, int32) int32)(m, v11, v9+int32(12), v9)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
			v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 240, 8))) = v20
			v30 = v15
			m.G0 = v9 + int32(16)
			return v30
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v23<<(uint(int32(2))%32))), 0, 4)))
			v28 = F__ZN7handler18ha_bulk_update_rowEPKhS1_Py(m, v27, l1, l2, l3)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				v30 = v28
				m.G0 = v9 + int32(16)
				return v30
			}
		}
	}
}
func F__ZN12ha_partition15vers_can_nativeEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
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
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	v3 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if v7 == v3 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v40
L2:
	;
	v40 = int32(1)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v14 = v3
	v15 = int32(1)
	goto L5
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v14)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32, int32) int32)(m, v20, l1)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v40 = v23
	goto L1
L7:
	;
	return int32(0)
L8:
	;
	if v23 == int32(0) {
		v40 = v23
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v15) < base.Ui32(v31) {
		v14 = v14 + int32(4)
		v15 = v15 + int32(1)
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
}
func F__ZN12ha_partition16read_range_firstEPK12st_key_rangeS2_bb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v62 int32
	_ = v62
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v115 int64
	_ = v115
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178, v178__h uint64
	_, _ = v178, v178__h
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	v4 = l3
	v5 = l4
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 366, 1))) = uint8(v4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1468, 1))) = uint8(v5)
	v8 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = v8
	if l2 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v41 = v39 + int32(168)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if base.Ui32(v45) <= base.Ui32(v46) {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v12 = int32(336)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4))) = l0 + v12
	v15 = int32(0)
	base.Simd_p_fx109(m, l2, l0)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	if v22 == int32(3) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	goto L1
L5:
	;
	v25 = int32(-1)
	goto L7
L6:
	;
	v25 = v15
	goto L7
L7:
	;
	if v22 == int32(4) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v28 = int32(1)
	goto L10
L9:
	;
	v28 = v25
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4))) = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 112, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v32*int32(120))), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v36
	goto L4
L11:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v73) < base.Ui32(v74) {
		goto L21
	} else {
		goto L22
	}
L12:
	;
	v49 = int32(0)
	v50 = v45
	goto L15
L13:
	;
	goto L14
L14:
	;
	v73 = int32(-1)
	goto L11
L15:
	;
	v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 8)))
	if v53 != int64(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v73 = base.I32_wrap_i64(base.I64_ctz(v53)) + v49
	goto L11
L18:
	;
	goto L19
L19:
	;
	v62 = v50 + int32(8)
	if base.Ui32(v62) <= base.Ui32(v46) {
		v49 = v49 - int32(-64)
		v50 = v62
		goto L15
	} else {
		goto L20
	}
L20:
	;
	goto L16
L21:
	;
	v79 = v73
	goto L24
L22:
	;
	goto L23
L23:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1336, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v173
	v176 = l0 + int32(1432)
	if l1 != 0 {
		goto L43
	} else {
		goto L44
	}
L24:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v79<<(uint(int32(2))%32))), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 260, 4)))
	m.T0[v88].(func(*base.Module, int32, int32, int32))(m, v85, l2, int32(0))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	return int32(0)
L27:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v95 = v93 + int32(168)
	v100 = int32(-1)
	v102 = v79 + int32(1)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 4)))
	if base.Ui32(v103) <= base.Ui32(v102) {
		v155 = v100
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v164) < base.Ui32(v165) {
		v79 = v164
		goto L24
	} else {
		goto L41
	}
L29:
	;
	v164 = v155
	goto L28
L30:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	v110 = v105 + int32(base.Ui32(v102)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 8)))
	v115 = v111 & (int64(-1) << (uint(base.I64_extend_i32_u(v102)) % 64))
	if v115 == int64(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 4)))
	v121 = v110 + int32(8)
	v122 = v102
	goto L34
L32:
	;
	goto L33
L33:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v115)>>(uint(base.I64_extend_i32_u(v102&int32(63)))%64)))&int32(1) != 0 {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	if base.Ui32(v118) < base.Ui32(v121) {
		v155 = v100
		goto L29
	} else {
		goto L36
	}
L35:
	;
	v164 = base.I32_wrap_i64(base.I64_ctz(v130)) | v129&int32(-64)
	goto L28
L36:
	;
	v129 = v122 - int32(-64)
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 8)))
	if v130 == int64(0) {
		v121 = v121 + int32(8)
		v122 = v129
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v164 = v102
	goto L28
L39:
	;
	goto L40
L40:
	;
	v155 = base.I32_wrap_i64(base.I64_ctz(v115)) | v102&int32(-64)
	goto L29
L41:
	;
	goto L25
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1456, 4))) = int32(5)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 36, 4)))
	v189 = F__ZN12ha_partition17common_index_readEPhb(m, l0, v186, base.B2i32(l1 != int32(0)))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L26
	} else {
		goto L46
	}
L43:
	;
	v177 = int32(0)
	base.Simd_p_fx0(m, l1, v176)
	goto L42
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = int32(0)
	goto L42
L46:
	;
	return v189
}
func F__ZN12ha_partition16set_ha_share_refEPP13Handler_share(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int64
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int64
	_ = v61
	var v65 int64
	_ = v65
	var v69 int64
	_ = v69
	var v77 int32
	_ = v77
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	v3 = int32(0)
	v7 = int32(1)
	if l1 == v3 {
		v138 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v138
L2:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4)))
	if v10 != 0 {
		v138 = v7
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4))) = l1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 552, 4)))
	if v14 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	goto L8
L5:
	;
	v19 = F___pthread_mutex_lock(m, v13+int32(148))
	mBase = m.M
	goto L7
L6:
	;
	goto L7
L7:
	;
	goto L4
L8:
	;
	if v21 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v25 = F__Znwm(m, int32(136))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v98 = v21
	goto L11
L11:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 552, 4)))
	if v102 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L12:
	;
	return int32(0)
L13:
	;
	v29 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 1))) = uint8(v29)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))) = uint8(v29)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = int32(16071772)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 32, 4))) = v29
	v39, v39__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v25, int32(116), v39, v39__h)
	goto L14
L14:
	;
	v48 = m.G0
	v50 = v48 - int32(32)
	v51 = int32(16)
	v52 = v50 + v51
	v53 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8))) = v53
	v55 = int32(24)
	v56 = v50 + v55
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8))) = v53
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 8))) = v53
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(8))), 0, 8))) = v61
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v51)), 0, 8))) = v65
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v55)), 0, 8))) = v69
	goto L19
L15:
	;
	v77 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 48, 1))) = uint8(v77)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 1))) = uint8(v77)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 8))) = int64(0)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 120, 4))) = v83
	v87 = v83 << (uint(int32(2)) % 32)
	if base.Ui32(int32(1073741823)) < base.Ui32(v83) {
		goto L21
	} else {
		goto L22
	}
L17:
	;
	goto L15
L19:
	;
	goto L20
L20:
	;
	goto L17
L21:
	;
	v90 = int32(-1)
	goto L23
L22:
	;
	v90 = v87
	goto L23
L23:
	;
	v91 = F__Znwm(m, v90)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L12
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 124, 4))) = v91
	if v87 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	base.MemoryFill(m, v91, int32(0), v87)
	goto L27
L26:
	;
	goto L27
L27:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1216, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = v25
	goto L28
L28:
	;
	v98 = v25
	goto L11
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4))) = v98
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if v109 == int32(0) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	v107 = F___pthread_mutex_unlock(m, v101+int32(148))
	mBase = m.M
	goto L32
L31:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	return int32(0)
L34:
	;
	goto L35
L35:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 124, 4)))
	v117 = int32(0)
	v121 = v3
	goto L36
L36:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v117)), 0, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 808, 4)))
	v128 = m.T0[v127].(func(*base.Module, int32, int32) int32)(m, v124, v117+v114)
	mBase = m.M
	v129 = m.ExcPending
	if v129 != 0 {
		goto L12
	} else {
		goto L38
	}
L37:
	;
	v138 = v128
	goto L1
L38:
	;
	if v128 != 0 {
		v138 = v128
		goto L1
	} else {
		goto L39
	}
L39:
	;
	v133 = v121 + int32(1)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v133) < base.Ui32(v134) {
		v117 = v117 + int32(4)
		v121 = v133
		goto L36
	} else {
		goto L40
	}
L40:
	;
	goto L37
}
func F__ZN12ha_partition17get_error_messageEiP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+v6<<(uint(int32(2))%32))), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32, int32, int32) int32)(m, v10, l1, l2)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			return v13
		}
	} else {
		return int32(0)
	}
}
func F__ZN12ha_partition19get_def_part_engineEPKc(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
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
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	v12 = m.G0
	v14 = v12 - int32(672)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v16 != 0 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v14 + int32(672)
	return v174
L2:
	;
	F_my_free(m, v155)
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L8
	} else {
		goto L54
	}
L3:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v145 != 0 {
		goto L49
	} else {
		goto L50
	}
L4:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 772, 4)))
	if v17 == int32(0) {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v26 = F_fn_format(m, v14+int32(160), l1, int32(8953159), int32(27401568), int32(256))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 4)))
	v174 = v20
	goto L1
L8:
	;
	return int32(0)
L9:
	;
	v30 = int32(0)
	v35 = F_my_open(m, v14+int32(160), int32(67108864), v30)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	if v35 < int32(0) {
		v174 = v30
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v39 = int32(0)
	v42 = F_fstat(m, v35, v14+int32(16))
	mBase = m.M
	if v42 != 0 {
		v155 = v39
		v158 = v30
		goto L2
	} else {
		goto L12
	}
L12:
	;
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 8)))
	if base.Ui64(v43-int64(4294967295)) < base.Ui64(int64(-4294967230)) {
		v155 = v39
		v158 = v30
		goto L2
	} else {
		goto L13
	}
L13:
	;
	v50 = F_my_malloc(m, base.I32_wrap_i64(v43), int32(16))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L8
	} else {
		goto L14
	}
L14:
	;
	if v50 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v155 = int32(0)
	v158 = v30
	goto L2
L16:
	;
	goto L17
L17:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
	v57 = F_my_read(m, v35, v50, v55, int32(4))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L8
	} else {
		goto L18
	}
L18:
	;
	if v57 != 0 {
		v155 = v50
		v158 = v30
		goto L2
	} else {
		goto L19
	}
L19:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 64, 1))))
	if v59 == int32(47) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	F_my_free(m, v50)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L8
	} else {
		goto L45
	}
L21:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
	v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 2))))
	if v62 < v63-int32(-64) {
		v155 = v50
		v158 = v30
		goto L2
	} else {
		goto L22
	}
L22:
	;
	if base.Ui32(v63) < base.Ui32(int32(4)) {
		goto L20
	} else {
		goto L23
	}
L23:
	;
	v70 = v50 - int32(-64)
	v71 = v70 + v63
	v75 = v70
	goto L24
L24:
	;
	v84 = v75 + int32(2)
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 1))))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 1, 1))))
	if v86 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L20
L26:
	;
	if v85 == int32(1) {
		goto L33
	} else {
		goto L34
	}
L27:
	;
	v95 = v84
	v96 = v86
	goto L26
L28:
	;
	goto L29
L29:
	;
	v88 = v75 + int32(4)
	if base.Ui32(v71) <= base.Ui32(v88) {
		v155 = v50
		v158 = v30
		goto L2
	} else {
		goto L30
	}
L30:
	;
	v90 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 2))))
	if base.Ui32(v90) < base.Ui32(int32(256)) {
		v155 = v50
		v158 = v30
		goto L2
	} else {
		goto L31
	}
L31:
	;
	if base.Ui32(v71) < base.Ui32(v88+v90) {
		v155 = v50
		v158 = v30
		goto L2
	} else {
		goto L32
	}
L32:
	;
	v95 = v88
	v96 = v90
	goto L26
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v95
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v101 != 0 {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	goto L35
L35:
	;
	v114 = v95 + v96
	if base.Ui32(v114+int32(3)) < base.Ui32(v71) {
		v75 = v114
		goto L24
	} else {
		goto L44
	}
L36:
	;
	v109 = F__Z18ha_resolve_by_nameP3THDPK25st_mysql_const_lex_stringb(m, v105, v14+int32(8), int32(0))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L8
	} else {
		goto L42
	}
L37:
	;
	goto L36
L38:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 32, 4)))
	if v102 != 0 {
		v105 = v102
		goto L37
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v104 = F__current_thd(m)
	mBase = m.M
	v105 = v104
	goto L37
L41:
	;
	goto L40
L42:
	;
	if v109 == int32(0) {
		v155 = v50
		v158 = v30
		goto L2
	} else {
		goto L43
	}
L43:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 36, 4)))
	v155 = v50
	v158 = v113
	goto L2
L44:
	;
	goto L25
L45:
	;
	v132 = F_my_close(m, v35, int32(0))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L8
	} else {
		goto L46
	}
L46:
	;
	goto L3
L47:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1248, 4)))
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 12, 1))))
	v152 = F__Z25ha_resolve_by_legacy_typeP3THD14legacy_db_type(m, v149, v151)
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L8
	} else {
		goto L53
	}
L48:
	;
	goto L47
L49:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 32, 4)))
	if v146 != 0 {
		v149 = v146
		goto L48
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v148 = F__current_thd(m)
	mBase = m.M
	v149 = v148
	goto L48
L52:
	;
	goto L51
L53:
	;
	v174 = v152
	goto L1
L54:
	;
	v168 = F_my_close(m, v35, int32(0))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L8
	} else {
		goto L55
	}
L55:
	;
	v174 = v158
	goto L1
}
func F__ZN12ha_partition19inplace_alter_tableEP5TABLEP18Alter_inplace_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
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
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	v4 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 112, 4)))
	if v9 != int32(32) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if v13 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v85 = v4
	goto L3
L3:
	;
	return v85
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v12
	v85 = v77
	goto L3
L5:
	;
	v77 = v4
	goto L4
L6:
	;
	goto L7
L7:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 596, 4)))
	v23 = m.T0[v22].(func(*base.Module, int32, int32, int32) int32)(m, v20, l1, l2)
	mBase = m.M
	v26 = m.ExcPending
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
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v28
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v30) < base.Ui32(int32(2)) {
		v77 = v23
		goto L4
	} else {
		goto L10
	}
L10:
	;
	if v23 != 0 {
		v77 = v23
		goto L4
	} else {
		goto L11
	}
L11:
	;
	v39 = int32(4)
	v41 = int32(2)
	goto L12
L12:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+v39)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v44
	if v44 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v77 = v60
	goto L4
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+v39-int32(4))), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
	m.T0[v52].(func(*base.Module, int32, int32))(m, v44, v50)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L8
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v39)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 596, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32, int32, int32) int32)(m, v57, l1, l2)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L8
	} else {
		goto L18
	}
L17:
	;
	goto L16
L18:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v39)), 0, 4))) = v64
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v66) <= base.Ui32(v41) {
		v77 = v60
		goto L4
	} else {
		goto L19
	}
L19:
	;
	if v60 == int32(0) {
		v39 = v39 + int32(4)
		v41 = v41 + int32(1)
		goto L12
	} else {
		goto L20
	}
L20:
	;
	goto L13
}
func F__ZN12ha_partition20reset_auto_incrementEy(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))))
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v17 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 1))) = uint8(v17)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 8))) = int64(0)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v27 = v24
	v28 = v6 + int32(4)
	goto L4
L2:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4)))
	if v9 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v13 = F___pthread_mutex_lock(m, v10+int32(8))
	mBase = m.M
	v14 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))) = uint8(v14)
	goto L1
L4:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 369, 1))))
	if v30 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))))
	if v83 != int32(1) {
		goto L29
	} else {
		goto L30
	}
L6:
	;
	v33 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 369, 1))) = uint8(v33)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	if v38 != 0 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	goto L8
L8:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 752, 4)))
	v72 = m.T0[v71].(func(*base.Module, int32, int64) int32)(m, v27, l1)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L23
	} else {
		goto L24
	}
L9:
	;
	goto L8
L10:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 112, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v47 = v42 + v44<<(uint(int32(5))%32)
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 7560, 4)))
	if v48 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
	if v39 != 0 {
		v42 = v39
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v41 = F__current_thd(m)
	mBase = m.M
	v42 = v41
	goto L10
L14:
	;
	goto L13
L15:
	;
	goto L9
L16:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	if v51 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 10, 1))))
	if v59&int32(1) == int32(0) {
		goto L15
	} else {
		goto L22
	}
L18:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 552, 4)))
	if v52 != 0 {
		v58 = v43
		goto L17
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 7564, 1))))
	v55 = v53 | int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 7564, 1))) = uint8(v55)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 112, 4)))
	v58 = v57
	goto L17
L21:
	;
	goto L20
L22:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 7564, 1))))
	v66 = v64 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 7564, 1))) = uint8(v66)
	goto L15
L23:
	;
	return int32(0)
L24:
	;
	if v72 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v78 != 0 {
		v27 = v78
		v28 = v28 + int32(4)
		goto L4
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	goto L5
L28:
	;
	goto L27
L29:
	;
	return v72
L30:
	;
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))))
	if v86&int32(1) != 0 {
		goto L29
	} else {
		goto L31
	}
L31:
	;
	v89 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))) = uint8(v89)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v94 = F___pthread_mutex_unlock(m, v91+int32(8))
	mBase = m.M
	goto L29
}
func F__ZN12ha_partition22pre_calculate_checksumEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v37 int32
	_ = v37
	var v48 int32
	_ = v48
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
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v82 int32
	_ = v82
	v2 = int32(0)
	v4 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v4)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1396, 4)))
	if base.Ui32(v6-int32(3)) < base.Ui32(int32(-2)) {
		v82 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v82
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1212, 4)))
	if v11 != int32(2) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v16 = v14 + int32(192)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4)))
	if base.Ui32(v20) <= base.Ui32(v21) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v53 = v2
	goto L5
L5:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v53<<(uint(int32(2))%32))), 0, 4)))
	v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 19, 2))))
	if v59&int32(16385) != 0 {
		goto L19
	} else {
		goto L20
	}
L6:
	;
	if v48 != int32(-1) {
		goto L16
	} else {
		goto L17
	}
L7:
	;
	v24 = int32(0)
	v25 = v20
	goto L10
L8:
	;
	goto L9
L9:
	;
	v48 = int32(-1)
	goto L6
L10:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8)))
	if v28 != int64(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L9
L12:
	;
	v48 = base.I32_wrap_i64(base.I64_ctz(v28)) + v24
	goto L6
L13:
	;
	goto L14
L14:
	;
	v37 = v25 + int32(8)
	if base.Ui32(v37) <= base.Ui32(v21) {
		v24 = v24 - int32(-64)
		v25 = v37
		goto L10
	} else {
		goto L15
	}
L15:
	;
	goto L11
L16:
	;
	v52 = v48
	goto L18
L17:
	;
	v52 = int32(0)
	goto L18
L18:
	;
	v53 = v52
	goto L5
L19:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v65 = v54 + int32(4)
	v66 = v64
	goto L22
L20:
	;
	goto L21
L21:
	;
	v82 = int32(0)
	goto L1
L22:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 496, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32) int32)(m, v66)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L21
L24:
	;
	return int32(0)
L25:
	;
	if v70 != 0 {
		v82 = v70
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	if v74 != 0 {
		v65 = v65 + int32(4)
		v66 = v74
		goto L22
	} else {
		goto L27
	}
L27:
	;
	goto L23
}
func F__ZN12ha_partition22update_optimizer_costsEP15OPTIMIZER_COSTS(m *base.Module, l0 int32, l1 int32) {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v27 int32
	_ = v27
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v6 = v4 + int32(168)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 4)))
	if base.Ui32(v10) <= base.Ui32(v11) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v38<<(uint(int32(2))%32))), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 72, 4)))
	m.T0[v45].(func(*base.Module, int32, int32))(m, v43, l1)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v14 = int32(0)
	v15 = v10
	goto L5
L3:
	;
	goto L4
L4:
	;
	v38 = int32(-1)
	goto L1
L5:
	;
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
	if v18 != int64(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v38 = base.I32_wrap_i64(base.I64_ctz(v18)) + v14
	goto L1
L8:
	;
	goto L9
L9:
	;
	v27 = v15 + int32(8)
	if base.Ui32(v27) <= base.Ui32(v11) {
		v14 = v14 - int32(-64)
		v15 = v27
		goto L5
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	return
L12:
	;
	return
}
func F__ZN12ha_partition23direct_delete_rows_initEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int64
	_ = v15
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int64
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v47 int32
	_ = v47
	var v49 int64
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	v2 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v2
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v12 = int32(1)
	v13 = v11 - v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4))) = v13
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1540, 8))) = v15
	v18 = base.I32_wrap_i64(v15)
	if base.Ui32(v18) <= base.Ui32(v13) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v110
L2:
	;
	v27 = v18
	v28 = v18 << (uint(int32(2)) % 32)
	v30 = v2
	v31 = base.I32_wrap_i64(int64(base.Ui64(v15) >> (uint(int64(32)) % 64)))
	goto L5
L3:
	;
	v83 = v12
	goto L4
L4:
	;
	v88 = int32(0)
	if v83 == v88 {
		v110 = v88
		goto L1
	} else {
		goto L17
	}
L5:
	;
	v35 = int64(1) << (uint(base.I64_extend_i32_u(v27)) % 64)
	v39 = int32(base.Ui32(v27)>>(uint(int32(6))%32)) << (uint(int32(3)) % 32)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 168, 4)))
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+v41)), 0, 8)))
	if v35&v43 == int64(0) {
		v71 = v30
		v72 = v31
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v83 = base.B2i32(v71 != int32(1))
	goto L4
L7:
	;
	v76 = v27 + int32(1)
	if base.Ui32(v76) <= base.Ui32(v72) {
		v27 = v76
		v28 = v28 + int32(4)
		v30 = v71
		v31 = v72
		goto L5
	} else {
		goto L16
	}
L8:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 192, 4)))
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+v39)), 0, 8)))
	if v49&v35 == int64(0) {
		v71 = v30
		v72 = v31
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v28)), 0, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v59 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v60 = int32(684)
	goto L12
L11:
	;
	v60 = int32(680)
	goto L12
L12:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v60)), 0, 4)))
	v63 = m.T0[v62].(func(*base.Module, int32) int32)(m, v55)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	return int32(0)
L14:
	;
	if v63 != 0 {
		v110 = v63
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	v71 = v30 + int32(1)
	v72 = v69
	goto L7
L16:
	;
	goto L6
L17:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 144, 4)))
	if v92 == int32(0) {
		v110 = v88
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v97 = v92
	goto L19
L19:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 304, 4)))
	if v103 != 0 {
		v97 = v103
		goto L19
	} else {
		goto L21
	}
L20:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 240, 4)))
	if v104 != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L20
L22:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 432, 1))))
	if v106 != 0 {
		v110 = int32(131)
		goto L1
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v110 = int32(0)
	goto L1
L25:
	;
	goto L24
}
func F__ZN12ha_partition24keys_to_use_for_scanningEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1680, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 92, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, v2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZN12ha_partition27pre_direct_update_rows_initEP4ListI4ItemE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	v5 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v5)
	v7 = F__ZN12ha_partition23direct_update_rows_initEP4ListI4ItemE(m, l0, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))) = uint8(v4)
		return v7
	}
}
func F__ZN12ha_partition28set_auto_increment_if_higherEP5Field(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int64
	_ = v36
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v90 int64
	_ = v90
	var v94 int64
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v134 int32
	_ = v134
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int64
	_ = v172
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 139, 1))))
	if v6 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 1))))
	if v20 == int32(1) {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 116, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int64)(m, l1)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L4
	} else {
		goto L7
	}
L3:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 116, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int64)(m, l1)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	if int64(0) < v9 {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v18 = int64(0)
	goto L1
L7:
	;
	v18 = v16
	goto L1
L8:
	;
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))))
	if v162 != 0 {
		goto L44
	} else {
		goto L45
	}
L9:
	;
	v24 = l0 + int32(1552)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	if base.Ui32(v28) <= base.Ui32(v29) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L11
L11:
	;
	v155 = F__ZN12ha_partition4infoEj(m, l0, int32(64))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L4
	} else {
		goto L43
	}
L12:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v57) <= base.Ui32(v56) {
		goto L8
	} else {
		goto L22
	}
L13:
	;
	v32 = int32(0)
	v33 = v28
	goto L16
L14:
	;
	goto L15
L15:
	;
	v56 = int32(-1)
	goto L12
L16:
	;
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 8)))
	if v36 != int64(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L15
L18:
	;
	v56 = base.I32_wrap_i64(base.I64_ctz(v36)) + v32
	goto L12
L19:
	;
	goto L20
L20:
	;
	v45 = v33 + int32(8)
	if base.Ui32(v45) <= base.Ui32(v29) {
		v32 = v32 - int32(-64)
		v33 = v45
		goto L16
	} else {
		goto L21
	}
L21:
	;
	goto L17
L22:
	;
	v60 = v56
	goto L23
L23:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+v60<<(uint(int32(2))%32))), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 368, 4)))
	v71 = m.T0[v70].(func(*base.Module, int32) int32)(m, v68)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L4
	} else {
		goto L25
	}
L24:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v147 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 1))) = uint8(v147)
	goto L11
L25:
	;
	if v71 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v79 = int32(-1)
	v81 = v60 + int32(1)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	if base.Ui32(v82) <= base.Ui32(v81) {
		v134 = v79
		goto L30
	} else {
		goto L31
	}
L27:
	;
	goto L28
L28:
	;
	goto L24
L29:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v143) < base.Ui32(v144) {
		v60 = v143
		goto L23
	} else {
		goto L42
	}
L30:
	;
	v143 = v134
	goto L29
L31:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v89 = v84 + int32(base.Ui32(v81)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8)))
	v94 = v90 & (int64(-1) << (uint(base.I64_extend_i32_u(v81)) % 64))
	if v94 == int64(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v100 = v89 + int32(8)
	v101 = v81
	goto L35
L33:
	;
	goto L34
L34:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v94)>>(uint(base.I64_extend_i32_u(v81&int32(63)))%64)))&int32(1) != 0 {
		goto L39
	} else {
		goto L40
	}
L35:
	;
	if base.Ui32(v97) < base.Ui32(v100) {
		v134 = v79
		goto L30
	} else {
		goto L37
	}
L36:
	;
	v143 = base.I32_wrap_i64(base.I64_ctz(v109)) | v108&int32(-64)
	goto L29
L37:
	;
	v108 = v101 - int32(-64)
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 8)))
	if v109 == int64(0) {
		v100 = v100 + int32(8)
		v101 = v108
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v143 = v81
	goto L29
L40:
	;
	goto L41
L41:
	;
	v134 = base.I32_wrap_i64(base.I64_ctz(v94)) | v81&int32(-64)
	goto L30
L42:
	;
	goto L8
L43:
	;
	goto L8
L44:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 40, 8)))
	if base.Ui64(v172) <= base.Ui64(v18) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 552, 4)))
	if v164 != 0 {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v168 = F___pthread_mutex_lock(m, v165+int32(8))
	mBase = m.M
	v169 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))) = uint8(v169)
	goto L44
L47:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 40, 8))) = v18 + int64(1)
	goto L49
L48:
	;
	goto L49
L49:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))))
	if v177 != int32(1) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	return
L51:
	;
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1501, 1))))
	if v180&int32(1) != 0 {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v183 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1500, 1))) = uint8(v183)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1576, 4)))
	v188 = F___pthread_mutex_unlock(m, v185+int32(8))
	mBase = m.M
	goto L50
}
func F__ZN12ha_partition32check_if_supported_inplace_alterEP5TABLEP18Alter_inplace_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int64
	_ = v90
	var v92 int64
	_ = v92
	var v94 int32
	_ = v94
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
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v199 int32
	_ = v199
	var v211 int64
	_ = v211
	var v217 int32
	_ = v217
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v244 int32
	_ = v244
	v4 = int32(0)
	v17 = m.G0
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v18 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 112, 4)))
	if v24 == int32(32) {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	goto L1
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4)))
	if v19 != 0 {
		v22 = v19
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v21 = F__current_thd(m)
	mBase = m.M
	v22 = v21
	goto L2
L6:
	;
	goto L5
L7:
	;
	return int32(9)
L8:
	;
	goto L9
L9:
	;
	goto L10
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	v31 = F_alloc_root(m, v29, int32(12))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if v31 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L11
L14:
	;
	return int32(0)
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	return int32(0)
L17:
	;
	goto L18
L18:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4))) = v45
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(16071844)
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	v57 = F_alloc_root(m, v51, v52<<(uint(int32(2))%32)+int32(4))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4))) = v57
	if v57 == int32(0) {
		v244 = v4
		goto L20
	} else {
		goto L21
	}
L20:
	;
	return v244
L21:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 176, 4)))
	v71 = v4
	goto L22
L22:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+v71<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	v87 = v71 + int32(1)
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v87) <= base.Ui32(v88) {
		v71 = v87
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 176, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v31
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4))) = v232
	v244 = v217
	goto L20
L24:
	;
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8)))
	v92 = v90 | int64(576460752303423488)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8))) = v92
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if v94 == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	v217 = int32(9)
	goto L25
L27:
	;
	goto L28
L28:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 660, 4)))
	v100 = v98 + int32(16)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18551408, 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 4, 4)))
	if v104 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v112 = v100
	v113 = v103
	v114 = v104
	goto L31
L30:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	if v108 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 176, 4))) = v115
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 588, 4)))
	v121 = m.T0[v120].(func(*base.Module, int32, int32, int32) int32)(m, v118, l1, l2)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L14
	} else {
		goto L35
	}
L32:
	;
	v109 = v108
	goto L34
L33:
	;
	v109 = v106
	goto L34
L34:
	;
	v112 = v105
	v113 = v107
	v114 = v109
	goto L31
L35:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4))) = v124
	v126 = int32(0)
	if v121 == v126 {
		v199 = v126
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8)))
	if v92 != v211 {
		v71 = v126
		goto L22
	} else {
		goto L59
	}
L37:
	;
	v130 = int32(9)
	if v130 <= v121 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v133 = v130
	goto L40
L39:
	;
	v133 = v121
	goto L40
L40:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v134) < base.Ui32(int32(2)) {
		v199 = v133
		goto L36
	} else {
		goto L41
	}
L41:
	;
	v142 = int32(4)
	v143 = v133
	v147 = v112
	v148 = v113
	v151 = int32(1)
	goto L42
L42:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 4, 4)))
	if v157 != 0 {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v199 = int32(0)
	goto L36
L44:
	;
	v164 = v147
	v165 = v156
	v167 = v157
	goto L46
L45:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 4, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4)))
	if v161 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 176, 4))) = v168
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+v142)), 0, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 588, 4)))
	v175 = m.T0[v174].(func(*base.Module, int32, int32, int32) int32)(m, v172, l1, l2)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L14
	} else {
		goto L50
	}
L47:
	;
	v162 = v161
	goto L49
L48:
	;
	v162 = v159
	goto L49
L49:
	;
	v164 = v158
	v165 = v160
	v167 = v162
	goto L46
L50:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 4, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+v142)), 0, 4))) = v179
	v181 = int32(0)
	if base.B2i32(v179 == v181) == base.B2i32(v124 != v181) {
		v244 = v4
		goto L20
	} else {
		goto L51
	}
L51:
	;
	if v175 < v143 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v187 = v175
	goto L54
L53:
	;
	v187 = v143
	goto L54
L54:
	;
	if v187 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v191 = v151 + int32(1)
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v192) <= base.Ui32(v191) {
		v199 = v187
		goto L36
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	goto L43
L58:
	;
	v142 = v142 + int32(4)
	v143 = v187
	v147 = v164
	v148 = v165
	v151 = v191
	goto L42
L59:
	;
	v217 = v199
	goto L25
}
func F__ZN12ha_partition37register_query_cache_dependant_tablesEP3THDP11Query_cachePP23Query_cache_block_tablePj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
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
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v367 int32
	_ = v367
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v424 int64
	_ = v424
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v487 int64
	_ = v487
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v519 int32
	_ = v519
	var v559 int32
	_ = v559
	v6 = int32(0)
	v25 = m.G0
	v27 = v25 - int32(1040)
	m.G0 = v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 332, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 328, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 520, 4)))
	v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v33)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v27 + int32(1040)
	return v559
L2:
	;
	return int32(0)
L3:
	;
	if v36 == int32(2) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 372, 4)))
	if v43 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v559 = int32(0)
	goto L1
L7:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 368, 4)))
	base.MemoryCopy(m, v27+int32(512), v46, v43)
	goto L9
L8:
	;
	goto L9
L9:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 340, 4)))
	if v48 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 336, 4)))
	base.MemoryCopy(m, v27, v49, v48)
	goto L12
L11:
	;
	goto L12
L12:
	;
	v51 = v27 + v48
	v52 = int32(9040)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))) = uint16(v52)
	v56 = v27 + int32(512) + v43
	v57 = int32(35)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 2, 1))) = uint8(v57)
	v59 = int32(20515)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 2))) = uint16(v59)
	v61 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51-v61)), 0, 1))) = uint8(v57)
	if base.Ui32(v31) <= base.Ui32(v61) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v68 = v61
	goto L15
L14:
	;
	v68 = v31
	goto L15
L15:
	;
	v69 = int32(1)
	if base.Ui32(v30) <= base.Ui32(v69) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v72 = v69
	goto L18
L17:
	;
	v72 = v30
	goto L18
L18:
	;
	v73 = int32(2)
	v78 = v56 + int32(3)
	v81 = v48 + (v43 ^ int32(-1))
	v83 = v51 + v73
	v99 = v6
	v100 = v6
	v101 = v29 + int32(16)
	goto L19
L19:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 56, 4)))
	if (v78^v110)&int32(3) != 0 {
		goto L24
	} else {
		goto L25
	}
L20:
	;
	goto L6
L21:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1470, 1))))
	if v224 == int32(1) {
		goto L55
	} else {
		goto L56
	}
L22:
	;
	v223 = v218
	goto L21
L23:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 1))) = uint8(v196)
	if v196&int32(255) == int32(0) {
		goto L48
	} else {
		goto L49
	}
L24:
	;
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
	v194 = v78
	v195 = v110
	v196 = v116
	goto L23
L25:
	;
	goto L26
L26:
	;
	if v110&int32(3) == int32(0) {
		v165 = v78
		v166 = v110
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v173 = int32(-2139062144)
	if (int32(16843008)-v170|v170)&v173 != v173 {
		v194 = v165
		v195 = v166
		v196 = v170
		goto L23
	} else {
		goto L44
	}
L28:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v121)
	if v121 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v223 = v78
	goto L21
L30:
	;
	goto L31
L31:
	;
	v126 = v56 + int32(4)
	v128 = v110 + int32(1)
	if v128&int32(3) == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v165 = v126
	v166 = v128
	goto L27
L33:
	;
	goto L34
L34:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))) = uint8(v133)
	if v133 == int32(0) {
		v218 = v126
		goto L22
	} else {
		goto L35
	}
L35:
	;
	v138 = v56 + int32(5)
	v140 = v110 + int32(2)
	if v140&int32(3) == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v165 = v138
	v166 = v140
	goto L27
L37:
	;
	goto L38
L38:
	;
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 1))) = uint8(v145)
	if v145 == int32(0) {
		v218 = v138
		goto L22
	} else {
		goto L39
	}
L39:
	;
	v149 = int32(3)
	v150 = v56 + int32(6)
	v152 = v110 + v149
	if v152&v149 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v165 = v150
	v166 = v152
	goto L27
L41:
	;
	goto L42
L42:
	;
	v157 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))) = uint8(v157)
	if v157 == int32(0) {
		v218 = v150
		goto L22
	} else {
		goto L43
	}
L43:
	;
	v165 = v56 + int32(7)
	v166 = v110 + int32(4)
	goto L27
L44:
	;
	v177 = v165
	v178 = v166
	v179 = v170
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))) = v179
	v182 = int32(4)
	v183 = v177 + v182
	v186 = v178 + v182
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v190 = int32(-2139062144)
	if (int32(16843008)-v187|v187)&v190 == v190 {
		v177 = v183
		v178 = v186
		v179 = v187
		goto L45
	} else {
		goto L47
	}
L46:
	;
	v194 = v183
	v195 = v186
	v196 = v187
	goto L23
L47:
	;
	goto L46
L48:
	;
	v223 = v194
	goto L21
L49:
	;
	goto L50
L50:
	;
	v207 = v195 + int32(1)
	v208 = v194
	goto L51
L51:
	;
	v209 = int32(1)
	v210 = v208 + v209
	v211 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v211)
	if v211 != 0 {
		v207 = v207 + v209
		v208 = v210
		goto L51
	} else {
		goto L53
	}
L52:
	;
	v218 = v210
	goto L22
L53:
	;
	goto L52
L54:
	;
	v519 = v100 + int32(1)
	if v519 != v68 {
		v99 = v99 + v30<<(uint(v73)%32)
		v100 = v519
		v101 = v108
		goto L19
	} else {
		goto L114
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))) = int32(592466723)
	v229 = int32(4)
	v230 = v223 + v229
	v239 = v109 + v229
	v240 = v99
	v243 = v72
	goto L58
L56:
	;
	goto L57
L57:
	;
	v435 = v223 + int32(1)
	v436 = v435 - v78
	if v436 != 0 {
		goto L104
	} else {
		goto L105
	}
L58:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 4, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 56, 4)))
	if (v230^v259)&int32(3) != 0 {
		goto L63
	} else {
		goto L64
	}
L59:
	;
	goto L54
L60:
	;
	v374 = v372 + int32(1)
	v375 = v374 - v78
	if v375 != 0 {
		goto L93
	} else {
		goto L94
	}
L61:
	;
	v372 = v367
	goto L60
L62:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 1))) = uint8(v345)
	if v345&int32(255) == int32(0) {
		goto L87
	} else {
		goto L88
	}
L63:
	;
	v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))))
	v343 = v230
	v344 = v259
	v345 = v265
	goto L62
L64:
	;
	goto L65
L65:
	;
	if v259&int32(3) == int32(0) {
		v314 = v230
		v315 = v259
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 4)))
	v322 = int32(-2139062144)
	if (int32(16843008)-v319|v319)&v322 != v322 {
		v343 = v314
		v344 = v315
		v345 = v319
		goto L62
	} else {
		goto L83
	}
L67:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))) = uint8(v270)
	if v270 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v372 = v230
	goto L60
L69:
	;
	goto L70
L70:
	;
	v275 = v223 + int32(5)
	v277 = v259 + int32(1)
	if v277&int32(3) == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v314 = v275
	v315 = v277
	goto L66
L72:
	;
	goto L73
L73:
	;
	v282 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 1))) = uint8(v282)
	if v282 == int32(0) {
		v367 = v275
		goto L61
	} else {
		goto L74
	}
L74:
	;
	v287 = v223 + int32(6)
	v289 = v259 + int32(2)
	if v289&int32(3) == int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v314 = v287
	v315 = v289
	goto L66
L76:
	;
	goto L77
L77:
	;
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 1))) = uint8(v294)
	if v294 == int32(0) {
		v367 = v287
		goto L61
	} else {
		goto L78
	}
L78:
	;
	v298 = int32(3)
	v299 = v223 + int32(7)
	v301 = v259 + v298
	if v301&v298 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v314 = v299
	v315 = v301
	goto L66
L80:
	;
	goto L81
L81:
	;
	v306 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 1))) = uint8(v306)
	if v306 == int32(0) {
		v367 = v299
		goto L61
	} else {
		goto L82
	}
L82:
	;
	v314 = v223 + int32(8)
	v315 = v259 + int32(4)
	goto L66
L83:
	;
	v326 = v314
	v327 = v315
	v328 = v319
	goto L84
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4))) = v328
	v331 = int32(4)
	v332 = v326 + v331
	v335 = v327 + v331
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v339 = int32(-2139062144)
	if (int32(16843008)-v336|v336)&v339 == v339 {
		v326 = v332
		v327 = v335
		v328 = v336
		goto L84
	} else {
		goto L86
	}
L85:
	;
	v343 = v332
	v344 = v335
	v345 = v336
	goto L62
L86:
	;
	goto L85
L87:
	;
	v372 = v343
	goto L60
L88:
	;
	goto L89
L89:
	;
	v356 = v344 + int32(1)
	v357 = v343
	goto L90
L90:
	;
	v358 = int32(1)
	v359 = v357 + v358
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 1))) = uint8(v360)
	if v360 != 0 {
		v356 = v356 + v358
		v357 = v359
		goto L90
	} else {
		goto L92
	}
L91:
	;
	v367 = v359
	goto L61
L92:
	;
	goto L91
L93:
	;
	base.MemoryCopy(m, v83, v78, v375)
	goto L95
L94:
	;
	goto L95
L95:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377+v240)), 0, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 520, 4)))
	v382 = m.T0[v381].(func(*base.Module, int32) int32)(m, v379)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L2
	} else {
		goto L96
	}
L96:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+v240)), 0, 4)))
	v388 = v27 + int32(512)
	v391 = v374 - v388
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 524, 4)))
	v398 = m.T0[v397].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v386, l1, v388, v391, v27+int32(1036), v27+int32(1024))
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L2
	} else {
		goto L97
	}
L97:
	;
	if v398 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v402 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 1))) = uint8(v402)
	v559 = int32(1)
	goto L1
L99:
	;
	goto L100
L100:
	;
	v405 = int32(1)
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v408 = v406 + v405
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v408
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v410 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 16, 4))) = v408
	v415 = v391 + v81
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 348, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 340, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1036, 4)))
	v424 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1024, 8)))
	v426 = F__ZN11Query_cache12insert_tableEP3THDmPKcP23Query_cache_block_tablemhhPFcS1_S3_jPyEyc(m, l2, v415, v27, v416, v418, (v415-v419)&int32(255), v382, v423, v424, int32(0))
	mBase = m.M
	v427 = m.ExcPending
	if v427 != 0 {
		goto L2
	} else {
		goto L101
	}
L101:
	;
	if v426 == int32(0) {
		v559 = v405
		goto L1
	} else {
		goto L102
	}
L102:
	;
	v433 = v243 - int32(1)
	if v433 != 0 {
		v239 = v257
		v240 = v240 + int32(4)
		v243 = v433
		goto L58
	} else {
		goto L103
	}
L103:
	;
	goto L59
L104:
	;
	base.MemoryCopy(m, v83, v78, v436)
	goto L106
L105:
	;
	goto L106
L106:
	;
	v439 = v100 << (uint(int32(2)) % 32)
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439+v440)), 0, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 520, 4)))
	v445 = m.T0[v444].(func(*base.Module, int32) int32)(m, v442)
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L2
	} else {
		goto L107
	}
L107:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447+v439)), 0, 4)))
	v451 = v27 + int32(512)
	v454 = v435 - v451
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 524, 4)))
	v461 = m.T0[v460].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v449, l1, v451, v454, v27+int32(1036), v27+int32(1024))
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		goto L2
	} else {
		goto L108
	}
L108:
	;
	if v461 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L109:
	;
	v465 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 1))) = uint8(v465)
	v559 = int32(1)
	goto L1
L110:
	;
	goto L111
L111:
	;
	v468 = int32(1)
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v471 = v469 + v468
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v471
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v473 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 16, 4))) = v471
	v478 = v454 + v81
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 348, 4)))
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 340, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1036, 4)))
	v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1024, 8)))
	v489 = F__ZN11Query_cache12insert_tableEP3THDmPKcP23Query_cache_block_tablemhhPFcS1_S3_jPyEyc(m, l2, v478, v27, v479, v481, (v478-v482)&int32(255), v445, v486, v487, int32(0))
	mBase = m.M
	v490 = m.ExcPending
	if v490 != 0 {
		goto L2
	} else {
		goto L112
	}
L112:
	;
	if v489 == int32(0) {
		v559 = v468
		goto L1
	} else {
		goto L113
	}
L113:
	;
	goto L54
L114:
	;
	goto L20
}
func F__ZN12ha_partition8rnd_nextEPh(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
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
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v96 int64
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v111 int64
	_ = v111
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v199 int32
	_ = v199
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 3532, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 3532, 4))) = v10 - int32(1)
	if v7 == int32(-1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v199
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = int32(-1)
	v199 = int32(137)
	goto L1
L3:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 1))))
	if v16 == int32(1) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v19 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1472, 1))) = uint8(v19)
	v21 = F__ZN12ha_partition21check_parallel_searchEv(m, l0)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v7<<(uint(int32(2))%32))), 0, 4)))
	v38 = v35
	v39 = v7
	goto L12
L7:
	;
	return int32(0)
L8:
	;
	v25 = F__ZN12ha_partition15handle_pre_scanEbb(m, l0, v21)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if v25 != 0 {
		v199 = v25
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1548, 1))))
	if v27&int32(1) != 0 {
		v199 = v25
		goto L1
	} else {
		goto L11
	}
L11:
	;
	goto L6
L12:
	;
	v42 = F__ZN7handler11ha_rnd_nextEPh(m, v38, l1)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L7
	} else {
		goto L14
	}
L14:
	;
	if v42 != int32(137) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	if v42 != 0 {
		v199 = v42
		goto L1
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1487, 1))))
	if v53 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v39
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v49 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 472, 4))) = v49
	return v49
L19:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1316, 4)))
	v76 = v74 + int32(168)
	v81 = int32(-1)
	v83 = v39 + int32(1)
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 4)))
	if base.Ui32(v84) <= base.Ui32(v83) {
		v136 = v81
		goto L26
	} else {
		goto L27
	}
L20:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v56&int32(1) == int32(0) {
		goto L19
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v39<<(uint(int32(2))%32))), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 340, 4)))
	v69 = m.T0[v68].(func(*base.Module, int32, int32) int32)(m, v65, int32(4))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L7
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = int32(-1)
	goto L19
L25:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1404, 4)))
	if base.Ui32(v146) <= base.Ui32(v145) {
		goto L2
	} else {
		goto L38
	}
L26:
	;
	v145 = v136
	goto L25
L27:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v91 = v86 + int32(base.Ui32(v83)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 8)))
	v96 = v92 & (int64(-1) << (uint(base.I64_extend_i32_u(v83)) % 64))
	if v96 == int64(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	v102 = v91 + int32(8)
	v103 = v83
	goto L31
L29:
	;
	goto L30
L30:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v96)>>(uint(base.I64_extend_i32_u(v83&int32(63)))%64)))&int32(1) != 0 {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	if base.Ui32(v99) < base.Ui32(v102) {
		v136 = v81
		goto L26
	} else {
		goto L33
	}
L32:
	;
	v145 = base.I32_wrap_i64(base.I64_ctz(v111)) | v110&int32(-64)
	goto L25
L33:
	;
	v110 = v103 - int32(-64)
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 8)))
	if v111 == int64(0) {
		v102 = v102 + int32(8)
		v103 = v110
		goto L31
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	v145 = v83
	goto L25
L36:
	;
	goto L37
L37:
	;
	v136 = base.I32_wrap_i64(base.I64_ctz(v96)) | v83&int32(-64)
	goto L26
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1416, 4))) = v145
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1412, 4))) = v145
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1296, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+v145<<(uint(int32(2))%32))), 0, 4)))
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1487, 1))))
	if v155 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v158&int32(1) == int32(0) {
		v38 = v154
		v39 = v145
		goto L12
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	if v155 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	goto L41
L43:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1492, 1))))
	if v179 == int32(1) {
		goto L50
	} else {
		goto L51
	}
L44:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1488, 4)))
	if v166 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 340, 4)))
	v171 = m.T0[v170].(func(*base.Module, int32, int32) int32)(m, v154, int32(3))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L7
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 344, 4)))
	v175 = m.T0[v174].(func(*base.Module, int32, int32, int32) int32)(m, v154, int32(3), v166)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L7
	} else {
		goto L49
	}
L48:
	;
	goto L43
L49:
	;
	goto L43
L50:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 340, 4)))
	v185 = m.T0[v184].(func(*base.Module, int32, int32) int32)(m, v154, int32(28))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L7
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1496, 4))) = v145
	v38 = v154
	v39 = v145
	goto L12
L53:
	;
	goto L52
}
