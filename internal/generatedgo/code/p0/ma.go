package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ma_block_get_status(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1472, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4))) = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 940, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4))) = v8
	if l1 == int32(0) {
		v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1120, 1))))
		if v12 != 0 {
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4))) = v6 + int32(6)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4))) = v8 | int32(1)
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4))) = v6 + int32(6)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4))) = v8 | int32(1)
	}
	return int32(0)
}
func F__ma_check_index(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	v5 = int32(124)
	if l1 < int32(0) {
		v61 = v5
		v63 = m.G1
		v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(368))), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v61
		v69 = int32(-1)
		return v69
	} else {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 288, 8)))
		if int64(base.Ui64(v9)>>(uint(base.I64_extend_i32_u(l1))%64))&int64(1) == int64(0) {
			v61 = v5
			v63 = m.G1
			v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v61
			v69 = int32(-1)
			return v69
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
			if l1 != v16 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4))) = l1
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1120, 4)))
				v20 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 1))) = uint8(v20)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v19 + l1*int32(116)
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v28&int32(1025) | int32(48)
			} else {
			}
			v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
			if v35&int32(16) != 0 {
				v41 = F_my_b_flush_io_cache(m, l0+int32(808), int32(1))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					if v41 != 0 {
						v54 = m.G1
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(368))), 0, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
						if v58 != 0 {
							v69 = int32(-1)
						} else {
							v61 = int32(122)
							v63 = m.G1
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(368))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v61
							v69 = int32(-1)
						}
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v46 = v45
						v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 336, 1))))
						if v47&int32(2) == int32(0) {
							v69 = l1
						} else {
							v61 = int32(126)
							v63 = m.G1
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(368))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v61
							v69 = int32(-1)
						}
					}
					return v69
				}
			} else {
				v46 = v8
				v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 336, 1))))
				if v47&int32(2) == int32(0) {
					v69 = l1
				} else {
					v61 = int32(126)
					v63 = m.G1
					v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = v61
					v69 = int32(-1)
				}
				return v69
			}
		}
	}
}
func F__ma_check_print_info(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = l2
	F__ZL19_ma_check_print_msgP22st_handler_check_paramPK25st_mysql_const_lex_stringPKcPv(m, l0, int32(16003896), l1, l2)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		m.G0 = v7 + int32(16)
		return
	}
}
func F__ma_cmp_static_unique(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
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
	v7 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 940, 4))) = v7
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 836, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 1316, 4)))
	v15 = m.T0[v14].(func(*base.Module, int32, int32, int32, int64, int32) int32)(m, l0, v10, v12, l3, int32(4))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 != 0 {
			v23 = v7
			return v23
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 616, 4)))
			v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
			v21 = F_mi_unique_comp(m, l1, l2, v19, v20)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return int32(0)
			} else {
				v23 = v21
				return v23
			}
		}
	}
}
func F__ma_copy_status(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l1 + int32(24)
	return
}
func F__ma_delete_block_record(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int64
	_ = v12
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v132 int64
	_ = v132
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int64
	_ = v143
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v159 int64
	_ = v159
	var v167 int32
	_ = v167
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int64
	_ = v178
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int64
	_ = v217
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v230 int64
	_ = v230
	var v234 int64
	_ = v234
	var v237 int64
	_ = v237
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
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
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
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
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v657 int32
	_ = v657
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v671 int64
	_ = v671
	var v676 int32
	_ = v676
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v691 int32
	_ = v691
	var v724 int32
	_ = v724
	var v729 int32
	_ = v729
	var v738 int64
	_ = v738
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v770 int32
	_ = v770
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v776 int32
	_ = v776
	var v780 int32
	_ = v780
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v792 int32
	_ = v792
	var v794 int64
	_ = v794
	var v799 int32
	_ = v799
	var v806 int32
	_ = v806
	var v809 int32
	_ = v809
	var v814 int32
	_ = v814
	var v847 int32
	_ = v847
	var v852 int32
	_ = v852
	var v874 int64
	_ = v874
	var v875 int32
	_ = v875
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v888 int32
	_ = v888
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v896 int32
	_ = v896
	var v899 int32
	_ = v899
	var v901 int32
	_ = v901
	var v902 int64
	_ = v902
	var v905 int32
	_ = v905
	var v908 int32
	_ = v908
	var v918 int32
	_ = v918
	v12 = int64(0)
	v20 = m.G0
	v22 = v20 - int32(48)
	m.G0 = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8))) = v12
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1543, 1))))
	if v35 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v132 = int64(base.Ui64(v27) >> (uint(int64(8)) % 64))
	v138 = F_delete_head_or_tail(m, l0, v132, base.I32_wrap_i64(v27)&int32(255), int32(1), int32(0))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L25
	} else {
		goto L26
	}
L2:
	;
	v37 = v34 + int32(1920)
	v38 = F___pthread_mutex_lock(m, v37)
	mBase = m.M
	goto L7
L3:
	;
	goto L4
L4:
	;
	goto L1
L5:
	;
	v123 = F___pthread_mutex_unlock(m, v37)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 4))) = v86
	goto L4
L7:
	;
	goto L8
L8:
	;
	v86 = int32(1)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1868, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1868, 4))) = v87 + v86
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1864, 4)))
	if v91 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	goto L20
L18:
	;
	v111 = v87
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1868, 4))) = v111
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1872, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1872, 4))) = v113 + int32(1)
	goto L5
L20:
	;
	v100 = F_pthread_cond_wait(m, v34+int32(1948), v37)
	mBase = m.M
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1864, 4)))
	if v101 != 0 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1868, 4)))
	v111 = v102 - int32(1)
	goto L19
L22:
	;
	goto L21
L23:
	;
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	if v882 != 0 {
		goto L159
	} else {
		goto L160
	}
L24:
	;
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v764 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 1543, 1))))
	if v764 != 0 {
		goto L137
	} else {
		goto L138
	}
L25:
	;
	return int32(0)
L26:
	;
	if v138 != 0 {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 8)))
	if v143 != int64(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v150 = v142 + int32(8)
	v151 = int32(0)
	v159 = v143
	goto L31
L29:
	;
	goto L30
L30:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	if v204 != 0 {
		goto L39
	} else {
		goto L40
	}
L31:
	;
	v167 = int32(1)
	v175 = F_delete_head_or_tail(m, l0, int64(base.Ui64(v159)>>(uint(int64(8))%64)), base.I32_wrap_i64(v159)&int32(255), int32(0), v167)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L25
	} else {
		goto L33
	}
L32:
	;
	if v177&int32(255) != 0 {
		goto L24
	} else {
		goto L38
	}
L33:
	;
	if v175 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v177 = v167
	goto L36
L35:
	;
	v177 = v151
	goto L36
L36:
	;
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 8)))
	if v178 != int64(0) {
		v150 = v150 + int32(8)
		v151 = v177
		v159 = v178
		goto L31
	} else {
		goto L37
	}
L37:
	;
	goto L32
L38:
	;
	goto L30
L39:
	;
	v207 = F_free_full_pages(m, l0, l0+int32(96))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L25
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1543, 1))))
	if v209 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	if v207 != 0 {
		goto L24
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 33, 2))) = uint16(v210)
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 4)))
	v214 = v212 - v213
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 31, 2))) = uint16(v214)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 88, 8)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 16, 4))) = v22 + int32(16)
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 20, 4))) = int32(19)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 25, 4))) = uint32(v132)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 30, 1))) = uint8(v27)
	v230 = int64(base.Ui64(v27) >> (uint(int64(40)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 29, 1))) = uint8(v230)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 19, 4))) = uint32(v217)
	v234 = int64(base.Ui64(v217) >> (uint(int64(48)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 18, 1))) = uint8(v234)
	v237 = int64(base.Ui64(v217) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 2))) = uint16(v237)
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1288, 4)))
	if v239 != 0 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L46
L46:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v641 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 1543, 1))))
	if v641 != 0 {
		goto L115
	} else {
		goto L116
	}
L47:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v242 = int32(0) - v241
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 35, 4))) = v242
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 20, 4))) = v245 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v242
	goto L49
L48:
	;
	goto L49
L49:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 24, 4))) = v253
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v258 = v256 * int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 28, 4))) = v258
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 32, 4))) = l1
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 912, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 36, 4))) = v264
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 40, 4))) = v266
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 904, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 44, 4))) = v268
	v270 = v264 + v268
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 872, 4)))
	if v271 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v272 = int32(2)
	v273 = v260 - v272
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 48, 4))) = v273
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 52, 4))) = v275 + v272
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 2))) = uint16(v279)
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 52, 4)))
	v288 = v281 + v270
	v289 = v262 + int32(56)
	goto L52
L51:
	;
	v288 = v270
	v289 = v262 + int32(48)
	goto L52
L52:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 900, 4)))
	if v290 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v292 = l0 + int32(1172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4))) = v292
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	if base.Ui32(v294) <= base.Ui32(int32(250)) {
		goto L57
	} else {
		goto L58
	}
L54:
	;
	v333 = v289
	v334 = v288
	goto L55
L55:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 1132, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 864, 4)))
	if v337 != 0 {
		goto L69
	} else {
		goto L70
	}
L56:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	v327 = v324 + v292 - v326
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 4, 4))) = v327
	v333 = v289 + int32(8)
	v334 = v327 + v288
	goto L55
L57:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))) = uint8(v294)
	v324 = int32(1)
	goto L56
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(v294) <= base.Ui32(int32(65535)) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	if base.Ui32(v294) <= base.Ui32(int32(255)) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L62
L62:
	;
	if base.Ui32(v294) <= base.Ui32(int32(16777215)) {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1173, 1))) = uint8(v294)
	v304 = int32(251)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1172, 1))) = uint8(v304)
	v324 = int32(2)
	goto L56
L64:
	;
	goto L65
L65:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1173, 2))) = uint16(v294)
	v308 = int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1172, 1))) = uint8(v308)
	v324 = int32(3)
	goto L56
L66:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1173, 2))) = uint16(v294)
	v314 = int32(253)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1172, 1))) = uint8(v314)
	v317 = int32(base.Ui32(v294) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1175, 1))) = uint8(v317)
	v324 = int32(4)
	goto L56
L67:
	;
	goto L68
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1173, 4))) = v294
	v321 = int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1172, 1))) = uint8(v321)
	v324 = int32(5)
	goto L56
L69:
	;
	v343 = v336
	v344 = v333
	v347 = v334
	goto L72
L70:
	;
	v380 = v336
	v381 = v333
	v384 = v334
	v397 = v336
	goto L71
L71:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 860, 4)))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 900, 4)))
	v405 = v397 + v398*int32(40) + v402*int32(-40)
	if base.Ui32(v380) < base.Ui32(v405) {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	v360 = int32(4)
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v360)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4))) = l1 + v362
	v367 = int32(8)
	v369 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343+v367)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344+v360)), 0, 4))) = v369
	v372 = v344 + v367
	v373 = v347 + v369
	v375 = v343 + int32(40)
	if base.Ui32(v375) < base.Ui32(v336+v337*int32(40)) {
		v343 = v375
		v344 = v372
		v347 = v373
		goto L72
	} else {
		goto L74
	}
L73:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 1132, 4)))
	v380 = v375
	v381 = v372
	v384 = v373
	v397 = v377
	goto L71
L74:
	;
	goto L73
L75:
	;
	v409 = v380
	v410 = v381
	v413 = v384
	v415 = v260
	goto L78
L76:
	;
	v494 = v380
	v495 = v381
	v497 = v402
	v498 = v384
	goto L77
L77:
	;
	v519 = v405 + v497*int32(40)
	if base.Ui32(v494) < base.Ui32(v519) {
		goto L97
	} else {
		goto L98
	}
L78:
	;
	v428 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+int32(18))), 0, 1))))
	v431 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+int32(14))), 0, 2))))
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v431)), 0, 1))))
	if v428&v433 != 0 {
		v482 = v410
		v484 = v413
		v485 = v415
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 900, 4)))
	v494 = v489
	v495 = v482
	v497 = v491
	v498 = v484
	goto L77
L80:
	;
	v489 = v409 + int32(40)
	if base.Ui32(v489) < base.Ui32(v405) {
		v409 = v489
		v410 = v482
		v413 = v484
		v415 = v485
		goto L78
	} else {
		goto L96
	}
L81:
	;
	v437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+int32(19))), 0, 1))))
	if v437 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v441 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+int32(16))), 0, 2))))
	v443 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438+v441)), 0, 1))))
	if v443&v437 != 0 {
		v482 = v410
		v484 = v413
		v485 = v415
		goto L80
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+int32(4))), 0, 4)))
	v448 = l1 + v447
	v451 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+int32(8))), 0, 2))))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 4)))
	switch v452 - int32(1) {
	case 0:
		goto L88
	default:
		v473 = v451
		v474 = v415
		v475 = v448
		goto L86
	case 7:
		goto L87
	}
L85:
	;
	goto L84
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v473
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = v475
	v482 = v410 + int32(8)
	v484 = v473 + v413
	v485 = v474
	goto L80
L87:
	;
	v465 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+int32(12))), 0, 2))))
	if v465 == int32(1) {
		goto L93
	} else {
		goto L94
	}
L88:
	;
	if base.Ui32(v451) <= base.Ui32(int32(255)) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v457 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 1))))
	v473 = v457
	v474 = v415 + int32(1)
	v475 = v448
	goto L86
L90:
	;
	goto L91
L91:
	;
	v460 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 2))))
	v473 = v460
	v474 = v415 + int32(2)
	v475 = v448
	goto L86
L92:
	;
	v473 = v470
	v474 = v415 + v465
	v475 = v448 + v465
	goto L86
L93:
	;
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 1))))
	v470 = v468
	goto L92
L94:
	;
	goto L95
L95:
	;
	v469 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 2))))
	v470 = v469
	goto L92
L96:
	;
	goto L79
L97:
	;
	v523 = v494
	v524 = v495
	v527 = v498
	goto L100
L98:
	;
	v583 = v495
	v586 = v498
	goto L99
L99:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 544, 4)))
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 20, 4)))
	v614 = F_translog_write_record(m, v22+int32(40), int32(19), v602, l0, v604+(v586+v258), (v583-(v262+int32(32)))>>(uint(int32(3))%32)+int32(4), v603, v22+int32(16)|int32(7), v22+int32(12))
	mBase = m.M
	v615 = m.ExcPending
	if v615 != 0 {
		goto L25
	} else {
		goto L112
	}
L100:
	;
	v540 = int32(8)
	v542 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523+v540)), 0, 2))))
	v544 = v542 - v540
	v546 = v523 + int32(4)
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 0, 4)))
	v548 = l1 + v547
	switch v544 - int32(1) {
	case 0:
		goto L107
	case 1:
		goto L106
	case 2:
		goto L105
	case 3:
		goto L104
	default:
		v562 = int32(0)
		goto L103
	}
L101:
	;
	v583 = v574
	v586 = v576
	goto L99
L102:
	;
	if v564 != 0 {
		goto L108
	} else {
		goto L109
	}
L103:
	;
	v564 = v562
	goto L102
L104:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 4)))
	v562 = v561
	goto L103
L105:
	;
	v554 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 2))))
	v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548+int32(2))), 0, 1))))
	v564 = v554 | v557<<(uint(int32(16))%32)
	goto L102
L106:
	;
	v553 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 2))))
	v564 = v553
	goto L102
L107:
	;
	v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 0, 1))))
	v564 = v552
	goto L102
L108:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 0, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v565+v544)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 4, 4))) = v564
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 0, 4))) = v568
	v574 = v524 + int32(8)
	v576 = v527 + v564
	goto L110
L109:
	;
	v574 = v524
	v576 = v527
	goto L110
L110:
	;
	v578 = v523 + int32(40)
	if base.Ui32(v578) < base.Ui32(v519) {
		v523 = v578
		v524 = v574
		v527 = v576
		goto L100
	} else {
		goto L111
	}
L111:
	;
	goto L101
L112:
	;
	if v614 != 0 {
		goto L24
	} else {
		goto L113
	}
L113:
	;
	goto L46
L114:
	;
	v738 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8)))
	v874 = v738
	v875 = int32(0)
	goto L23
L115:
	;
	v643 = v640 + int32(1920)
	v644 = F___pthread_mutex_lock(m, v643)
	mBase = m.M
	goto L119
L116:
	;
	goto L117
L117:
	;
	goto L114
L118:
	;
	v729 = F___pthread_mutex_unlock(m, v643)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 4))) = v724
	goto L117
L119:
	;
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 1872, 4)))
	v649 = v647 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 1872, 4))) = v649
	if v649 != 0 {
		v724 = int32(0)
		goto L118
	} else {
		goto L122
	}
L122:
	;
	v652 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 2056, 4)))
	if v652 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 2052, 4)))
	v657 = v652 << (uint(int32(4)) % 32)
	goto L126
L124:
	;
	goto L125
L125:
	;
	v683 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 2056, 4))) = v683
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 1876, 4)))
	if v686 == v683 {
		v724 = v683
		goto L118
	} else {
		goto L129
	}
L126:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 1196, 4)))
	v663 = v657 + v653
	v664 = int32(16)
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663-v664)), 0, 4)))
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663-int32(12))), 0, 4)))
	v671 = int64(0)
	F_pagecache_unlock_by_link(m, v662, v666, v669, int32(3), v671, v671, int32(0))
	mBase = m.M
	v676 = v657 - v664
	if v676 != 0 {
		v657 = v676
		goto L126
	} else {
		goto L128
	}
L127:
	;
	goto L125
L128:
	;
	goto L127
L129:
	;
	v691 = F_pthread_cond_broadcast(m, v640+int32(1948))
	mBase = m.M
	v724 = v683
	goto L118
L136:
	;
	v874 = v12
	v875 = int32(1)
	goto L23
L137:
	;
	v766 = v763 + int32(1920)
	v767 = F___pthread_mutex_lock(m, v766)
	mBase = m.M
	goto L141
L138:
	;
	goto L139
L139:
	;
	goto L136
L140:
	;
	v852 = F___pthread_mutex_unlock(m, v766)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 4))) = v847
	goto L139
L141:
	;
	v770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 1872, 4)))
	v772 = v770 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 1872, 4))) = v772
	if v772 != 0 {
		v847 = int32(0)
		goto L140
	} else {
		goto L144
	}
L144:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 2056, 4)))
	if v775 != 0 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v776 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 2052, 4)))
	v780 = v775 << (uint(int32(4)) % 32)
	goto L148
L146:
	;
	goto L147
L147:
	;
	v806 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 2056, 4))) = v806
	v809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 1876, 4)))
	if v809 == v806 {
		v847 = v806
		goto L140
	} else {
		goto L151
	}
L148:
	;
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v763)), 1196, 4)))
	v786 = v780 + v776
	v787 = int32(16)
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786-v787)), 0, 4)))
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v786-int32(12))), 0, 4)))
	v794 = int64(0)
	F_pagecache_unlock_by_link(m, v785, v789, v792, int32(3), v794, v794, int32(0))
	mBase = m.M
	v799 = v780 - v787
	if v799 != 0 {
		v780 = v799
		goto L148
	} else {
		goto L150
	}
L149:
	;
	goto L147
L150:
	;
	goto L149
L151:
	;
	v814 = F_pthread_cond_broadcast(m, v763+int32(1948))
	mBase = m.M
	v847 = v806
	goto L140
L158:
	;
	v918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v918)), 80, 8))) = int64(0)
	m.G0 = v22 + int32(48)
	return v875
L159:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v888 = v882 << (uint(int32(4)) % 32)
	goto L162
L160:
	;
	goto L161
L161:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
	goto L158
L162:
	;
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 1196, 4)))
	v893 = v888 + v883
	v894 = int32(16)
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893-v894)), 0, 4)))
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893-int32(12))), 0, 4)))
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v902 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 80, 8)))
	v905 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v893-int32(4))), 0, 1))))
	F_pagecache_unlock_by_link(m, v892, v896, v899, int32(3), v902, v874, v905)
	mBase = m.M
	v908 = v888 - v894
	if v908 != 0 {
		v888 = v908
		goto L162
	} else {
		goto L164
	}
L163:
	;
	goto L161
L164:
	;
	goto L163
}
func F__ma_get_last_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1380, 4)))
	v20 = v14 + (v15 + v18)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 42, 1))))
	if v23&int32(40) != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v75
L2:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v46 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))) = uint8(v46)
	if base.Ui32(l2) <= base.Ui32(v20) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	if v22&int32(2) != 0 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 50, 2))))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1372, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v29
	v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 50, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v31 - v29
	v37 = l2 - v28 - v14
	if base.Ui32(v37) < base.Ui32(v20) {
		v75 = v37
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 50, 2))))
	v40 = v14 + v39
	if v40 == int32(0) {
		v75 = v37
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	base.MemoryCopy(m, v43, v37, v40)
	v75 = v37
	goto L1
L7:
	;
	v75 = v20
	goto L1
L8:
	;
	goto L9
L9:
	;
	v52 = v20
	goto L10
L10:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 4)))
	v61 = m.T0[v60].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v22, v14, v12+int32(12))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	F__ma_set_fatal_error_with_share(m, v69, int32(126))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L13
	} else {
		goto L17
	}
L12:
	;
	goto L11
L13:
	;
	return int32(0)
L14:
	;
	if v61 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if base.Ui32(v67) < base.Ui32(l2) {
		v52 = v67
		goto L10
	} else {
		goto L16
	}
L16:
	;
	v75 = v52
	goto L1
L17:
	;
	v75 = int32(0)
	goto L1
}
func F__ma_keylength(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 42, 1))))
	if v7&int32(40) == int32(0) {
		v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 50, 2))))
		return v12
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 1))))
		if v15 == int32(0) {
			v70 = v14
			v71 = l1
		} else {
			v20 = v14
			v21 = l1
			for {
				v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(14))), 0, 2))))
				if v26&int32(16) == int32(0) {
					v36 = v21
					if v26&int32(41) != 0 {
						v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
						if v40 != int32(255) {
							v50 = v40
							v51 = int32(1)
						} else {
							v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
							v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
							v50 = v44 | v45<<(uint(int32(8))%32)
							v51 = int32(3)
						}
						v62 = v36 + v51 + v50
					} else {
						v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(16))), 0, 2))))
						v62 = v36 + v56
					}
				} else {
					v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
					v33 = v21 + int32(1)
					if v31 == int32(0) {
						v62 = v33
					} else {
						v36 = v33
						if v26&int32(41) != 0 {
							v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
							if v40 != int32(255) {
								v50 = v40
								v51 = int32(1)
							} else {
								v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2, 1))))
								v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1, 1))))
								v50 = v44 | v45<<(uint(int32(8))%32)
								v51 = int32(3)
							}
							v62 = v36 + v51 + v50
						} else {
							v56 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(16))), 0, 2))))
							v62 = v36 + v56
						}
					}
				}
				v64 = v20 + int32(24)
				v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(44))), 0, 1))))
				if v67 != 0 {
					v20 = v64
					v21 = v62
					continue
				} else {
					break
				}
				break
			}
			v70 = v64
			v71 = v62
		}
		v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 2))))
		return v74 + (v71 - l1)
	}
}
func F__ma_log_add(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	var v25 int64
	_ = v25
	var v28 int64
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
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
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	v14 = m.G0
	v16 = v14 - int32(112)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 71, 1))) = uint8(v21)
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v24 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1464, 4))))
	v25 = base.I64_div_u_s(v23, v24)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 66, 4))) = uint32(v25)
	v28 = int64(base.Ui64(v25) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 70, 1))) = uint8(v28)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1380, 4)))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+v30-int32(3))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 1))) = uint8(v34)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1468, 4)))
	v37 = l1 - v18
	if base.Ui32(v37+l2) <= base.Ui32(v36) {
		v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v53 = l2
		v54 = l3
		v55 = v16 - int32(-64) | int32(9)
		v56 = v44
	} else {
		v45 = int32(12)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 73, 1))) = uint8(v45)
		v53 = v36 - v37
		v54 = int32(0)
		v55 = v16 - int32(-64) | int32(10)
		v56 = v36
	}
	v57 = v56 + v54
	if base.Ui32(v36) < base.Ui32(v57) {
		v59 = int32(7)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))) = uint8(v59)
		v61 = v57 - v36
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 1, 2))) = uint16(v61)
		v66 = v55 + int32(3)
		v67 = v36 - v54
	} else {
		v66 = v55
		v67 = v56
	}
	if v67 == v37 {
		v69 = int32(6)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v69)
		v99 = v53
		v101 = v66
		v102 = v53 + v37
	} else {
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 1, 2))) = uint16(v37)
		v73 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v73)
		if v54 != 0 {
			v75 = int32(2)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 3, 1))) = uint8(v75)
			if base.Ui32(v67) < base.Ui32(v37-v54) {
				v80 = v37 - v67
			} else {
				v80 = v54
			}
			if v54 < int32(0) {
				v83 = v80
			} else {
				v83 = v54
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 2))) = uint16(v83)
			v91 = v83 + v67
			v92 = v66 + int32(6)
		} else {
			v91 = v67
			v92 = v66 + int32(3)
		}
		v93 = int32(3)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))) = uint8(v93)
		if base.Ui32(v91) < base.Ui32(v53+v37) {
			v98 = v91 - v37
		} else {
			v98 = v53
		}
		v99 = v98
		v101 = v92
		v102 = v91
	}
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 1, 2))) = uint16(v99)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = l1
	v107 = v101 + int32(3)
	v109 = v16 - int32(-64)
	v110 = v107 - v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v109
	v115 = int32(4)
	if v102 == v36 {
		v138 = v99
		v139 = v115
		v140 = v110
		v141 = v102
	} else {
		v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v117 == v102 {
			v138 = v99
			v139 = v115
			v140 = v110
			v141 = v102
		} else {
			v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v120 = int32(6)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 3, 1))) = uint8(v120)
			if base.Ui32(v117) < base.Ui32(v36) {
				v124 = v117
			} else {
				v124 = v36
			}
			v125 = v124 - v102
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 4, 2))) = uint16(v125)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 44, 4))) = v125
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 4))) = v102 + v119
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v107
			v131 = int32(3)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v131
			v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
			v138 = v99 + v125 + v131
			v139 = v120
			v140 = v136
			v141 = v124
		}
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v141
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	v152 = F_translog_write_record(m, v16+int32(104), int32(12), v147, v19, v138+v140, v139, v16, v16-int32(-64), int32(0))
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		return int32(0)
	} else {
		m.G0 = v16 + int32(112)
		if v152 != 0 {
			v161 = int32(-1)
		} else {
			v161 = int32(0)
		}
		return v161
	}
}
func F__ma_log_split(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	v7 = l6
	v9 = l8
	v10 = l9
	v17 = m.G0
	v19 = v17 - int32(112)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v23 = int32(10)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 71, 1))) = uint8(v23)
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v26 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1464, 4))))
	v27 = base.I64_div_u_s(v25, v26)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 66, 4))) = uint32(v27)
	v30 = int64(base.Ui64(v27) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 70, 1))) = uint8(v30)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 1380, 4)))
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v33-int32(3))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 1))) = uint8(v37)
	if l3 != 0 {
		v39 = l3 - v32
		if base.Ui32(v39) < base.Ui32(l2) {
			v54 = l2 - v39
			if base.Ui32(l2) < base.Ui32(l5+v39) {
				v58 = v54
			} else {
				v58 = l5
			}
			v60 = v58 + (l1 + v9)
			if v60 <= l2 {
				v74 = v19 - int32(-64) | int32(9)
			} else {
				v66 = int32(7)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 73, 1))) = uint8(v66)
				v68 = v60 - l2
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 74, 2))) = uint16(v68)
				v74 = v19 - int32(-64) | int32(12)
			}
			if base.Ui32(l4) < base.Ui32(v54) {
				v75 = l4
			} else {
				v75 = v54
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 1, 2))) = uint16(v39)
			v77 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 1))) = uint8(v77)
			if v58 != 0 {
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 2))) = uint16(v58)
				v82 = int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 3, 1))) = uint8(v82)
				v88 = v74 + int32(6)
			} else {
				v88 = v74 + int32(3)
			}
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 1, 2))) = uint16(v75)
			v90 = int32(3)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 1))) = uint8(v90)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4))) = v75
			if v7 == int32(4) {
				v96 = v9
			} else {
				v96 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4))) = l3 + v96
			v104 = int32(2)
			v106 = v75
			v107 = v19 + int32(16)
			v109 = v88 + int32(3)
		} else {
			v42 = int32(7)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 73, 1))) = uint8(v42)
			v44 = l1 - l2
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 74, 2))) = uint16(v44)
			v104 = int32(1)
			v106 = int32(0)
			v107 = v19 | int32(8)
			v109 = v19 - int32(-64) | int32(12)
		}
	} else {
		v42 = int32(7)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 73, 1))) = uint8(v42)
		v44 = l1 - l2
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 74, 2))) = uint16(v44)
		v104 = int32(1)
		v106 = int32(0)
		v107 = v19 | int32(8)
		v109 = v19 - int32(-64) | int32(12)
	}
	if v9 != 0 {
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 1, 2))) = uint16(v9)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 1))) = uint8(v7)
		if v7 != int32(4) {
			v119 = v9
			v120 = v109 + int32(3)
		} else {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 2))) = uint16(v10)
			v119 = v10
			v120 = v109 + int32(5)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 20, 4))) = v119
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 16, 4))) = l7
		v126 = v120
		v127 = v104 + int32(1)
		v129 = v119 + v106
	} else {
		v126 = v109
		v127 = v104
		v129 = v106
	}
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v130
	v133 = v19 - int32(-64)
	v134 = v126 - v133
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 20, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4))) = v133
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v149 = F_translog_write_record(m, v19+int32(104), int32(12), v142, v21, v134+v129, v127+int32(2), v19, v133, int32(0))
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		return int32(0)
	} else {
		m.G0 = v19 + int32(112)
		return v149
	}
}
func F__ma_mmap_pwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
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
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1539, 1))))
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v179
L2:
	;
	v10 = v7 + int32(2080)
	v13 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v13 != int32(10) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	v82 = v7
	goto L4
L4:
	;
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 1808, 8)))
	if base.Ui64(l3+base.I64_extend_i32_u(l2)) <= base.Ui64(v83) {
		goto L30
	} else {
		goto L31
	}
L5:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v82 = v81
	goto L4
L6:
	;
	goto L5
L7:
	;
	v18 = int32(-100)
	goto L8
L8:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v20 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v33 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v33 != int32(10) {
		goto L6
	} else {
		goto L16
	}
L10:
	;
	goto L9
L11:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v23 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v24 = base.AtomicFence(m)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v25 == int32(0) {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v28 != 0 {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v29 = base.AtomicFence(m)
	v31 = v18 + int32(2)
	if v31 != 0 {
		v18 = v31
		goto L8
	} else {
		goto L15
	}
L15:
	;
	goto L10
L16:
	;
	goto L17
L17:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v40 = int32(2147483647)
	if v39&v40 != v40 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L6
L19:
	;
	v75 = F___pthread_rwlock_tryrdlock(m, v10)
	mBase = m.M
	if v75 == int32(10) {
		goto L17
	} else {
		goto L29
	}
L20:
	;
	goto L21
L21:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v51 = base.AtomicRmwCmpxchg32(m, v10, int32(4), v47, v47+int32(1))
	if v47 != v51 {
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v53 = int32(-1)
	v55 = base.AtomicRmwCmpxchg32(m, v10, int32(0), v39, v53)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v58 = F___timedwait(m, v10, v53)
	mBase = m.M
	goto L24
L23:
	;
	goto L22
L24:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	v66 = base.AtomicRmwCmpxchg32(m, v10, int32(4), v62, v62-int32(1))
	if v62 != v66 {
		goto L24
	} else {
		goto L26
	}
L25:
	;
	if v58 == int32(0) {
		goto L19
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	if v58 != int32(27) {
		goto L6
	} else {
		goto L28
	}
L28:
	;
	goto L19
L29:
	;
	goto L18
L30:
	;
	if l2 != 0 {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	goto L32
L32:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 1816, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 1816, 4))) = v132 + int32(1)
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 1539, 1))))
	if v137 != 0 {
		goto L50
	} else {
		goto L51
	}
L33:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 1188, 4)))
	base.MemoryCopy(m, v87+base.I32_wrap_i64(l3), l1, l2)
	goto L35
L34:
	;
	goto L35
L35:
	;
	v91 = int32(0)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 1539, 1))))
	if v93 == v91 {
		v179 = v91
		goto L1
	} else {
		goto L36
	}
L36:
	;
	v97 = v92 + int32(2080)
	goto L38
L37:
	;
	return int32(0)
L38:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v109 = int32(1)
	v113 = v108 & int32(2147483647)
	if v113 != v109 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if v120 != 0 {
		goto L47
	} else {
		goto L48
	}
L40:
	;
	v116 = v108 - v109
	goto L42
L41:
	;
	v116 = int32(0)
	goto L42
L42:
	;
	if v113 != int32(2147483647) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v120 = v116
	goto L45
L44:
	;
	v120 = int32(0)
	goto L45
L45:
	;
	v122 = base.AtomicRmwCmpxchg32(m, v97, int32(0), v108, v120)
	if v122 != v108 {
		goto L38
	} else {
		goto L46
	}
L46:
	;
	goto L39
L47:
	;
	goto L37
L48:
	;
	v124 = int32(0)
	if base.B2i32(v107 == v124)&base.B2i32(v124 <= v108) != 0 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	F___wasilibc_futex_wake_wasix(m, v97, v113)
	mBase = m.M
	goto L47
L50:
	;
	v139 = v136 + int32(2080)
	goto L54
L51:
	;
	goto L52
L52:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v173 = F_my_pwrite(m, v172, l1, l2, l3, l4)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L66
	} else {
		goto L67
	}
L53:
	;
	goto L52
L54:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 4, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	v151 = int32(1)
	v155 = v150 & int32(2147483647)
	if v155 != v151 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if v162 != 0 {
		goto L63
	} else {
		goto L64
	}
L56:
	;
	v158 = v150 - v151
	goto L58
L57:
	;
	v158 = int32(0)
	goto L58
L58:
	;
	if v155 != int32(2147483647) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v162 = v158
	goto L61
L60:
	;
	v162 = int32(0)
	goto L61
L61:
	;
	v164 = base.AtomicRmwCmpxchg32(m, v139, int32(0), v150, v162)
	if v164 != v150 {
		goto L54
	} else {
		goto L62
	}
L62:
	;
	goto L55
L63:
	;
	goto L53
L64:
	;
	v166 = int32(0)
	if base.B2i32(v149 == v166)&base.B2i32(v166 <= v150) != 0 {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	F___wasilibc_futex_wake_wasix(m, v139, v155)
	mBase = m.M
	goto L63
L66:
	;
	return int32(0)
L67:
	;
	v179 = v173
	goto L1
}
func F__ma_no_keypos_to_recpos(m *base.Module, l0 int32, l1 int64) int64 {
	return int64(0)
}
func F__ma_nommap_pread(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v7 = F_my_pread(m, v6, l1, l2, l3, l4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ma_nommap_pwrite(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v7 = F_my_pwrite(m, v6, l1, l2, l3, l4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ma_pack_get_block_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int64
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	v8 = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l5 < v8 {
		v31 = v8
		v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		if base.Ui32(v33) <= base.Ui32(int32(253)) {
			v53 = v33
			v54 = int32(1)
		} else {
			if v33 == int32(254) {
				v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 2))))
				v53 = v38
				v54 = int32(3)
			} else {
				v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1144, 1))))
				if v40 == int32(1) {
					v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 2))))
					v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(3))), 0, 1))))
					v53 = v43 | v46<<(uint(int32(16))%32)
					v54 = int32(4)
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 4)))
					v53 = v51
					v54 = int32(5)
				}
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v53
		v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 900, 4)))
		if v56 != 0 {
			v58 = l2 + v54
			v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
			if base.Ui32(v59) <= base.Ui32(int32(253)) {
				v79 = v59
				v80 = int32(1)
			} else {
				if v59 == int32(254) {
					v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 2))))
					v79 = v64
					v80 = int32(3)
				} else {
					v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1144, 1))))
					if v66 == int32(1) {
						v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 2))))
						v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(3))), 0, 1))))
						v79 = v69 | v72<<(uint(int32(16))%32)
						v80 = int32(4)
					} else {
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 4)))
						v79 = v77
						v80 = int32(5)
					}
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v79
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 952, 4)))
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1376, 4)))
			v88 = F__ma_alloc_buffer(m, l3, l4, v82+(v53+v79), v85|int32(16))
			mBase = m.M
			v89 = m.ExcPending
			if v89 != 0 {
				return int32(0)
			} else {
				if v88 != 0 {
					return int32(32)
				} else {
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
					v94 = v92 + v93
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v94
					v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v94 + v96
					v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v99
					v103 = v54 + v80
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 8))) = l6 + base.I64_extend_i32_u(v103)
					if l5 < int32(0) {
					} else {
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
						v112 = v31 - v103
						if base.Ui32(v111) < base.Ui32(v112) {
							v114 = v111
						} else {
							v114 = v112
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4))) = v114
						if v114 == int32(0) {
						} else {
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
							base.MemoryCopy(m, v118, l2+v103, v114)
						}
					}
					return int32(0)
				}
			}
		} else {
			v103 = v54
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 8))) = l6 + base.I64_extend_i32_u(v103)
			if l5 < int32(0) {
			} else {
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
				v112 = v31 - v103
				if base.Ui32(v111) < base.Ui32(v112) {
					v114 = v111
				} else {
					v114 = v112
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4))) = v114
				if v114 == int32(0) {
				} else {
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
					base.MemoryCopy(m, v118, l2+v103, v114)
				}
			}
			return int32(0)
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1140, 4)))
		v18 = int32(0)
		v20 = F_my_seek(m, l5, l6, v18, v18)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v25 = F_my_read(m, l5, l2, v17, int32(4))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				if v25 == int32(0) {
					v31 = v17
					v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
					if base.Ui32(v33) <= base.Ui32(int32(253)) {
						v53 = v33
						v54 = int32(1)
					} else {
						if v33 == int32(254) {
							v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 2))))
							v53 = v38
							v54 = int32(3)
						} else {
							v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1144, 1))))
							if v40 == int32(1) {
								v43 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 2))))
								v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(3))), 0, 1))))
								v53 = v43 | v46<<(uint(int32(16))%32)
								v54 = int32(4)
							} else {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 4)))
								v53 = v51
								v54 = int32(5)
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))) = v53
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 900, 4)))
					if v56 != 0 {
						v58 = l2 + v54
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
						if base.Ui32(v59) <= base.Ui32(int32(253)) {
							v79 = v59
							v80 = int32(1)
						} else {
							if v59 == int32(254) {
								v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 2))))
								v79 = v64
								v80 = int32(3)
							} else {
								v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1144, 1))))
								if v66 == int32(1) {
									v69 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 2))))
									v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(3))), 0, 1))))
									v79 = v69 | v72<<(uint(int32(16))%32)
									v80 = int32(4)
								} else {
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 1, 4)))
									v79 = v77
									v80 = int32(5)
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v79
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 952, 4)))
						v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1376, 4)))
						v88 = F__ma_alloc_buffer(m, l3, l4, v82+(v53+v79), v85|int32(16))
						mBase = m.M
						v89 = m.ExcPending
						if v89 != 0 {
							return int32(0)
						} else {
							if v88 != 0 {
								return int32(32)
							} else {
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
								v94 = v92 + v93
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v94
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v94 + v96
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4))) = v99
								v103 = v54 + v80
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 8))) = l6 + base.I64_extend_i32_u(v103)
								if l5 < int32(0) {
								} else {
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
									v112 = v31 - v103
									if base.Ui32(v111) < base.Ui32(v112) {
										v114 = v111
									} else {
										v114 = v112
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4))) = v114
									if v114 == int32(0) {
									} else {
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
										base.MemoryCopy(m, v118, l2+v103, v114)
									}
								}
								return int32(0)
							}
						}
					} else {
						v103 = v54
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 8))) = l6 + base.I64_extend_i32_u(v103)
						if l5 < int32(0) {
						} else {
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
							v112 = v31 - v103
							if base.Ui32(v111) < base.Ui32(v112) {
								v114 = v111
							} else {
								v114 = v112
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 4))) = v114
							if v114 == int32(0) {
							} else {
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
								base.MemoryCopy(m, v118, l2+v103, v114)
							}
						}
						return int32(0)
					}
				} else {
					return int32(32)
				}
			}
		}
	}
}
func F__ma_rec_pack(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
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
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v134 int32
	_ = v134
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v200 int32
	_ = v200
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v245 int32
	_ = v245
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v275 int32
	_ = v275
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v308 int32
	_ = v308
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 904, 4)))
	v18 = l1 + v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 452, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1132, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 912, 4)))
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v21 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v27 = l2
	v28 = v18
	v29 = v16
	goto L3
L3:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 860, 4)))
	if v31 == int32(0) {
		v308 = v28
		goto L7
	} else {
		goto L8
	}
L4:
	;
	base.MemoryCopy(m, v18, l2, v21)
	goto L6
L5:
	;
	goto L6
L6:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 912, 4)))
	v27 = l2 + v24
	v28 = v18 + v24
	v29 = v23
	goto L3
L7:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 1288, 4)))
	if v321 != 0 {
		goto L102
	} else {
		goto L103
	}
L8:
	;
	v36 = v27
	v37 = v28
	v41 = v31
	v43 = v19
	v44 = v20
	v47 = l1
	goto L9
L9:
	;
	v53 = v36
	v54 = v37
	v58 = v41
	v59 = int32(0)
	v60 = v43
	v61 = v44
	v62 = int32(1)
	goto L11
L10:
	;
	if v295 == int32(1) {
		v308 = v287
		goto L7
	} else {
		goto L101
	}
L11:
	;
	v67 = v58 - int32(1)
	v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 2))))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	switch v69 {
	case 0:
		goto L19
	default:
		goto L20
	case 3:
		goto L21
	case 4:
		goto L22
	}
L12:
	;
	goto L10
L13:
	;
	if v67 != 0 {
		v53 = v53 + v68
		v54 = v287
		v58 = v67
		v59 = v292
		v60 = v293
		v61 = v61 + int32(40)
		v62 = v295
		goto L11
	} else {
		goto L100
	}
L14:
	;
	v275 = v62 << (uint(int32(1)) % 32)
	if base.Ui32(v275) <= base.Ui32(int32(255)) {
		v287 = v262
		v292 = v267
		v293 = v268
		v295 = v275
		goto L13
	} else {
		goto L98
	}
L15:
	;
	v231 = v222 - v221
	v236 = base.B2i32(base.Ui32(int32(255)) < base.Ui32(v68)) & base.B2i32(base.Ui32(int32(127)) < base.Ui32(v231))
	if base.Ui32(v231+v236+int32(1)) < base.Ui32(v68) {
		goto L85
	} else {
		goto L86
	}
L16:
	;
	if v68 == int32(0) {
		v221 = v53
		v222 = v123
		goto L15
	} else {
		goto L80
	}
L17:
	;
	v287 = v54 + v68
	v292 = v59
	v293 = v60
	v295 = v62
	goto L13
L18:
	;
	base.MemoryCopy(m, v54, v53, v68)
	goto L17
L19:
	;
	if v68 == int32(0) {
		goto L17
	} else {
		goto L79
	}
L20:
	;
	if base.Ui32(v69) <= base.Ui32(int32(2)) {
		goto L47
	} else {
		goto L48
	}
L21:
	;
	v89 = int32(0)
	if v68 == v89 {
		v113 = v89
		goto L33
	} else {
		goto L34
	}
L22:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	if v70 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v262 = v54
	v267 = v59 | v62
	v268 = v60 + int32(12)
	goto L14
L24:
	;
	goto L25
L25:
	;
	v77 = v68 - int32(8)
	if v77 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	base.MemoryCopy(m, v54, v53, v77)
	goto L28
L27:
	;
	goto L28
L28:
	;
	v79 = v54 + v77
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	if v80 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v77)), 0, 4)))
	base.MemoryCopy(m, v79, v82, v80)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 4)))
	v262 = v79 + v84
	v267 = v59
	v268 = v60 + int32(12)
	goto L14
L32:
	;
	if v113 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L33:
	;
	goto L32
L34:
	;
	v94 = v53
	v95 = int32(27393856)
	v96 = v68
	goto L35
L35:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 1))))
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	if v100 == v101 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v113 = v100 - v101
	goto L33
L37:
	;
	v103 = int32(1)
	v108 = v96 - v103
	if v108 != 0 {
		v94 = v94 + v103
		v95 = v95 + v103
		v96 = v108
		goto L35
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	goto L36
L40:
	;
	v113 = v89
	goto L33
L41:
	;
	v262 = v54
	v267 = v59 | v62
	v268 = v60
	goto L14
L42:
	;
	goto L43
L43:
	;
	if v68 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	base.MemoryCopy(m, v54, v53, v68)
	goto L46
L45:
	;
	goto L46
L46:
	;
	v262 = v54 + v68
	v267 = v59
	v268 = v60
	goto L14
L47:
	;
	v123 = v53 + v68
	if v69 != int32(1) {
		goto L16
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	if v69 == int32(8) {
		goto L58
	} else {
		goto L59
	}
L50:
	;
	if v68 == int32(0) {
		v221 = v53
		v222 = v123
		goto L15
	} else {
		goto L51
	}
L51:
	;
	v134 = v123
	goto L52
L52:
	;
	v144 = v134 - int32(1)
	v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 1))))
	if v145 != int32(32) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v221 = v53
	v222 = v144
	goto L15
L54:
	;
	v221 = v53
	v222 = v134
	goto L15
L55:
	;
	goto L56
L56:
	;
	if base.Ui32(v53) < base.Ui32(v144) {
		v134 = v144
		goto L52
	} else {
		goto L57
	}
L57:
	;
	goto L53
L58:
	;
	if base.Ui32(v68) <= base.Ui32(int32(256)) {
		goto L64
	} else {
		goto L65
	}
L59:
	;
	goto L60
L60:
	;
	if v68 != 0 {
		goto L18
	} else {
		goto L78
	}
L61:
	;
	v171 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 2))))
	if base.Ui32(v171) < base.Ui32(v169) {
		goto L68
	} else {
		goto L69
	}
L62:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 2, 1))) = uint8(v154)
	v162 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v162)
	v165 = int32(base.Ui32(v154) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1, 1))) = uint8(v165)
	v169 = v154
	v170 = v54 + int32(3)
	goto L61
L63:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v157)
	v169 = v157
	v170 = v54 + int32(1)
	goto L61
L64:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	v157 = v153
	goto L63
L65:
	;
	goto L66
L66:
	;
	v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 2))))
	if base.Ui32(int32(254)) < base.Ui32(v154) {
		goto L62
	} else {
		goto L67
	}
L67:
	;
	v157 = v154
	goto L63
L68:
	;
	v173 = m.G1
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173+int32(368))), 0, 4)))
	goto L71
L69:
	;
	goto L70
L70:
	;
	if v169 != 0 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = int32(127)
	return int32(0)
L72:
	;
	if base.Ui32(v68) < base.Ui32(int32(257)) {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	goto L74
L74:
	;
	v287 = v170 + v169
	v292 = v59
	v293 = v60
	v295 = v62
	goto L13
L75:
	;
	v185 = int32(1)
	goto L77
L76:
	;
	v185 = int32(2)
	goto L77
L77:
	;
	base.MemoryCopy(m, v170, v53+v185, v169)
	goto L74
L78:
	;
	goto L17
L79:
	;
	goto L18
L80:
	;
	v200 = v53
	goto L81
L81:
	;
	v210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 1))))
	if v210 != int32(32) {
		v221 = v200
		v222 = v123
		goto L15
	} else {
		goto L83
	}
L82:
	;
	v221 = v214
	v222 = v123
	goto L15
L83:
	;
	v214 = v200 + int32(1)
	if base.Ui32(v214) < base.Ui32(v123) {
		v200 = v214
		goto L81
	} else {
		goto L84
	}
L84:
	;
	goto L82
L85:
	;
	if v236 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L86:
	;
	goto L87
L87:
	;
	if v68 != 0 {
		goto L95
	} else {
		goto L96
	}
L88:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))) = uint8(v250)
	v253 = v54 + v251
	if v231 != 0 {
		goto L92
	} else {
		goto L93
	}
L89:
	;
	v250 = v231
	v251 = int32(1)
	goto L88
L90:
	;
	goto L91
L91:
	;
	v245 = int32(base.Ui32(v231) >> (uint(int32(7)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 1, 1))) = uint8(v245)
	v250 = v231 | int32(-128)
	v251 = int32(2)
	goto L88
L92:
	;
	base.MemoryCopy(m, v253, v221, v231)
	goto L94
L93:
	;
	goto L94
L94:
	;
	v262 = v253 + v231
	v267 = v59 | v62
	v268 = v60
	goto L14
L95:
	;
	base.MemoryCopy(m, v54, v53, v68)
	goto L97
L96:
	;
	goto L97
L97:
	;
	v262 = v54 + v68
	v267 = v59
	v268 = v60
	goto L14
L98:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v267)
	if v67 != 0 {
		v36 = v53 + v68
		v37 = v262
		v41 = v67
		v43 = v268
		v44 = v61 + int32(40)
		v47 = v47 + int32(1)
		goto L9
	} else {
		goto L99
	}
L99:
	;
	v308 = v262
	goto L7
L100:
	;
	goto L12
L101:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))) = uint8(v292)
	v308 = v287
	goto L7
L102:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 1))) = uint8(v322)
	v326 = v308 + int32(1)
	goto L104
L103:
	;
	v326 = v308
	goto L104
L104:
	;
	return v326 - l1
}
func F__ma_rec_pos(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int64
	_ = v10
	var v11 int64
	_ = v11
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v18 int64
	_ = v18
	var v21 int64
	_ = v21
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v27 int64
	_ = v27
	var v49 int64
	_ = v49
	var v52 int64
	_ = v52
	var v56 int64
	_ = v56
	var v59 int64
	_ = v59
	var v66 int64
	_ = v66
	var v68 int64
	_ = v68
	var v69 int64
	_ = v69
	var v72 int64
	_ = v72
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v104 int64
	_ = v104
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v121 int64
	_ = v121
	var v126 int64
	_ = v126
	var v127 int64
	_ = v127
	var v131 int64
	_ = v131
	var v135 int64
	_ = v135
	var v138 int64
	_ = v138
	var v143 int64
	_ = v143
	var v144 int64
	_ = v144
	var v148 int64
	_ = v148
	var v151 int64
	_ = v151
	var v156 int64
	_ = v156
	var v157 int64
	_ = v157
	var v160 int64
	_ = v160
	var v168 int32
	_ = v168
	var v177 int64
	_ = v177
	var v196 int64
	_ = v196
	var v200 int32
	_ = v200
	var v201 int64
	_ = v201
	var v207 int64
	_ = v207
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1372, 4)))
	switch v7 - int32(2) {
	case 0:
		v156 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
		v157 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v160 = v156 | v157<<(uint(int64(8))%64)
		if v160 != int64(65535) {
			v196 = v160
			v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
			v201 = m.T0[v200].(func(*base.Module, int32, int64) int64)(m, l0, v196)
			mBase = m.M
			v207 = v201
			return v207
		} else {
			return int64(-1)
		}
	case 1:
		v143 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
		v144 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
		v148 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v151 = v143 | v144<<(uint(int64(8))%64) | v148<<(uint(int64(16))%64)
		if v151 != int64(16777215) {
			v196 = v151
			v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
			v201 = m.T0[v200].(func(*base.Module, int32, int64) int64)(m, l0, v196)
			mBase = m.M
			v207 = v201
			return v207
		} else {
			return int64(-1)
		}
	case 2:
		v126 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
		v127 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
		v131 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
		v135 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v138 = v126 | v127<<(uint(int64(8))%64) | v131<<(uint(int64(16))%64) | v135<<(uint(int64(24))%64)
		if v138 != int64(4294967295) {
			v196 = v138
			v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
			v201 = m.T0[v200].(func(*base.Module, int32, int64) int64)(m, l0, v196)
			mBase = m.M
			v207 = v201
			return v207
		} else {
			return int64(-1)
		}
	case 3:
		v104 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(1))), 0, 4)))
		v115 = int32(8)
		v121 = v104<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v109^base.I32_rotr(v109, int32(16)))&int32(-16711936))>>(uint(v115)%32))^base.I32_rotr(v109, v115))
		if v121 != int64(1099511627775) {
			v196 = v121
			v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
			v201 = m.T0[v200].(func(*base.Module, int32, int64) int64)(m, l0, v196)
			mBase = m.M
			v207 = v201
			return v207
		} else {
			return int64(-1)
		}
	case 4:
		v66 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 2))))
		v68 = v66 << (uint(int64(48)) % 64)
		v69 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
		v72 = v68 | v69<<(uint(int64(16))%64)
		if v72 != int64(-65536) {
			v79 = int64(4278190080)
			v81 = int64(8)
			v196 = v69<<(uint(int64(40))%64)&int64(280375465082880) | v72&v79<<(uint(v81)%64) | (v69<<(uint(v81)%64)&v79 | int64(base.Ui64(v69)>>(uint(v81)%64))&int64(16711680) | (v66<<(uint(v81)%64)&int64(65280) | int64(base.Ui64(v68)>>(uint(int64(56))%64))))
			v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
			v201 = m.T0[v200].(func(*base.Module, int32, int64) int64)(m, l0, v196)
			mBase = m.M
			v207 = v201
			return v207
		} else {
			return int64(-1)
		}
	case 5:
		v49 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
		v52 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))))
		v56 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
		v59 = v49<<(uint(int64(8))%64) | v52<<(uint(int64(56))%64) | v56<<(uint(int64(40))%64)
		if v59 != int64(-256) {
			v177 = int64(4278190080)
			v196 = v49<<(uint(int64(48))%64)&int64(71776119061217280) | (v49<<(uint(int64(32))%64)&int64(280375465082880) | v59&v177<<(uint(int64(8))%64)) | (v49&v177 | v56<<(uint(int64(16))%64)&int64(16711680) | (v56&int64(65280) | v52))
			v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
			v201 = m.T0[v200].(func(*base.Module, int32, int64) int64)(m, l0, v196)
			mBase = m.M
			v207 = v201
			return v207
		} else {
			return int64(-1)
		}
	case 6:
		v10 = int64(-1)
		v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		if v11 == v10 {
			v207 = v10
		} else {
			v14 = int64(56)
			v16 = int64(65280)
			v18 = int64(40)
			v21 = int64(16711680)
			v23 = int64(24)
			v25 = int64(4278190080)
			v27 = int64(8)
			v196 = v11<<(uint(v14)%64) | v11&v16<<(uint(v18)%64) | (v11&v21<<(uint(v23)%64) | v11&v25<<(uint(v27)%64)) | (int64(base.Ui64(v11)>>(uint(v27)%64))&v25 | int64(base.Ui64(v11)>>(uint(v23)%64))&v21 | (int64(base.Ui64(v11)>>(uint(v18)%64))&v16 | int64(base.Ui64(v11)>>(uint(v14)%64))))
			v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1304, 4)))
			v201 = m.T0[v200].(func(*base.Module, int32, int64) int64)(m, l0, v196)
			mBase = m.M
			v207 = v201
		}
		return v207
	default:
		F_abort(m)
		mBase = m.M
		v168 = m.ExcPending
		if v168 != 0 {
			return int64(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ma_reenable_logging_for_table(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v108 int64
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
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
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1543, 1))))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 992, 1))))
	if v8 != v9 {
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))))
		if v11 != 0 {
			v16 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v16)
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 992, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1543, 1))) = uint8(v18)
			if v18 == v16 {
				v202 = int32(0)
				return v202
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1484, 4))) = int32(2)
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 8))) = v26
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = v30
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				F__ma_reset_history(m, v32)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v37 = int32(80)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v7 + v37
					v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 72, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 128, 8))) = v40
					base.Simd_p_fx100(m, v7)
					if l1 != 0 {
						v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999194, 0, 1))))
						if v55 == int32(0) {
							v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1220, 2))))
							if v58 != 0 {
								v60 = v7 + int32(1672)
								v61 = F___pthread_mutex_lock(m, v60)
								mBase = m.M
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27393416, 0, 4)))
								v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1220, 2))))
								v68 = int32(0)
								atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v63+v64<<(uint(int32(2))%32), int32(0), 4))), uint32(v68))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 2120, 8))) = int64(0)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1220, 2))) = uint16(v68)
								v75 = F___pthread_mutex_unlock(m, v60)
								mBase = m.M
							} else {
							}
							v80 = int32(27392998)
							v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
							v85 = v81*int32(1048800) + int32(20051232)
							v86 = F___pthread_mutex_lock(m, v85)
							mBase = m.M
							v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
							if v88 != v81 {
								v91 = v85
								for {
									v93 = F___pthread_mutex_unlock(m, v91)
									mBase = m.M
									v94 = int32(27392998)
									v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
									v99 = v95*int32(1048800) + int32(20051232)
									v100 = F___pthread_mutex_lock(m, v99)
									mBase = m.M
									v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
									if v95 != v102 {
										v91 = v99
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
							v113 = F___pthread_mutex_unlock(m, v110+int32(1048704))
							mBase = m.M
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 352, 8))) = v108
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 344, 8))) = v108
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 360, 8))) = v108
						} else {
						}
						v119 = int32(1)
						v123 = F__ma_flush_table_files(m, l0, int32(3), v119, v119)
						mBase = m.M
						v124 = m.ExcPending
						if v124 != 0 {
							return int32(0)
						} else {
							if v123 != 0 {
								v202 = v119
								return v202
							} else {
								v126 = F__ma_state_info_write(m, v7, int32(5))
								mBase = m.M
								v127 = m.ExcPending
								if v127 != 0 {
									return int32(0)
								} else {
									if v126 != 0 {
										v202 = v119
										return v202
									} else {
										v128 = F__ma_sync_table_files(m, l0)
										mBase = m.M
										v129 = m.ExcPending
										if v129 != 0 {
											return int32(0)
										} else {
											if v128 != 0 {
												v202 = v119
												return v202
											} else {
												F__ma_set_data_pagecache_callbacks(m, l0+int32(768), v7)
												mBase = m.M
												v136 = m.ExcPending
												if v136 != 0 {
													return int32(0)
												} else {
													v138 = v7 + int32(1388)
													F_pagecache_file_set_null_hooks(m, v138)
													mBase = m.M
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 28, 4))) = int32(1212)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 32, 4))) = v7
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 24, 4))) = int32(1213)
													v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1529, 1))))
													if v145 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 20, 4))) = int32(1214)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 4))) = int32(1215)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 4))) = int32(1285)
														v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1356, 4)))
														if v154&int32(2048) != 0 {
															v157 = int32(1286)
														} else {
															v157 = int32(1261)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 20, 4))) = v157
														v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1543, 1))))
														if v159 == int32(0) {
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 28, 4))) = int32(1262)
														}
													}
													v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 956, 1))))
													if v164&int32(1) != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 24, 4))) = int32(1240)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 20, 4))) = int32(1244)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 4))) = int32(1245)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4))) = int32(1243)
													} else {
													}
													v176 = v7 + int32(1880)
													F_pagecache_file_set_null_hooks(m, v176)
													mBase = m.M
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 28, 4))) = int32(1212)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 32, 4))) = v7
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 24, 4))) = int32(1213)
													v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1529, 1))))
													if v183 != 0 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 20, 4))) = int32(1214)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 16, 4))) = int32(1215)
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 16, 4))) = int32(1216)
														v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1356, 4)))
														if v192&int32(2048) != 0 {
															v195 = int32(1217)
														} else {
															v195 = int32(1218)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 20, 4))) = v195
														v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1543, 1))))
														if v197 != 0 {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 28, 4))) = int32(1219)
														} else {
														}
													}
													v202 = int32(0)
													return v202
												}
											}
										}
									}
								}
							}
						}
					} else {
						F__ma_set_data_pagecache_callbacks(m, l0+int32(768), v7)
						mBase = m.M
						v136 = m.ExcPending
						if v136 != 0 {
							return int32(0)
						} else {
							v138 = v7 + int32(1388)
							F_pagecache_file_set_null_hooks(m, v138)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 28, 4))) = int32(1212)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 32, 4))) = v7
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 24, 4))) = int32(1213)
							v145 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1529, 1))))
							if v145 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 20, 4))) = int32(1214)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 4))) = int32(1215)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 4))) = int32(1285)
								v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1356, 4)))
								if v154&int32(2048) != 0 {
									v157 = int32(1286)
								} else {
									v157 = int32(1261)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 20, 4))) = v157
								v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1543, 1))))
								if v159 == int32(0) {
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 28, 4))) = int32(1262)
								}
							}
							v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 956, 1))))
							if v164&int32(1) != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 24, 4))) = int32(1240)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 20, 4))) = int32(1244)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 16, 4))) = int32(1245)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 12, 4))) = int32(1243)
							} else {
							}
							v176 = v7 + int32(1880)
							F_pagecache_file_set_null_hooks(m, v176)
							mBase = m.M
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 28, 4))) = int32(1212)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 32, 4))) = v7
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 24, 4))) = int32(1213)
							v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1529, 1))))
							if v183 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 20, 4))) = int32(1214)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 16, 4))) = int32(1215)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 16, 4))) = int32(1216)
								v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1356, 4)))
								if v192&int32(2048) != 0 {
									v195 = int32(1217)
								} else {
									v195 = int32(1218)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 20, 4))) = v195
								v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1543, 1))))
								if v197 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 28, 4))) = int32(1219)
								} else {
								}
							}
							v202 = int32(0)
							return v202
						}
					}
				}
			}
		} else {
			v12 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v12)
			return v12
		}
	} else {
		v12 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1119, 1))) = uint8(v12)
		return v12
	}
}
func F__ma_report_progress(m *base.Module, l0 int32, l1 int64, l2 int64) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v9 int64
	_ = v9
	var v12 int32
	_ = v12
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v5 != 0 {
		v6 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101552, 4))))
		v9 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101556, 4))))
		F_thd_progress_report(m, v5, l2*v6+l1, l2*v9)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			return
		}
	} else {
		return
	}
}
func F__ma_scan_restore_block_record(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int64
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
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
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8))) = l1
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	base.MemoryCopy(m, l0+int32(376), v10, int32(72))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4))) = v7
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1464, 4)))
	v17 = v15 << (uint(int32(1)) % 32)
	if v17 != 0 {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		base.MemoryCopy(m, v7, v18, v17)
	} else {
	}
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8)))
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 672, 8)))
	if v21 != v22 {
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1196, 4)))
		v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8)))
		v31 = int32(0)
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1484, 4)))
		v36 = F_pagecache_read(m, v25, l0+int32(768), int64(base.Ui64(v28)>>(uint(int64(8))%64)), v31, v32, v33, v31, v31)
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			return int32(0)
		} else {
			if v36 == int32(0) {
				v42 = m.G1
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(368))), 0, 4)))
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
				return v46
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
				v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 424, 4))) = v49
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 1464, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4))) = v48 + v52 - v49<<(uint(int32(2))%32) - int32(4)
				return int32(0)
			}
		}
	} else {
		return int32(0)
	}
}
func F__ma_set_fatal_error(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1036, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1036, 4))) = v14 + int32(1)
	v19 = v13 & int32(2048)
	if v19 == int32(0) {
		if v19 != 0 {
			v28 = int32(0)
		} else {
			v28 = int32(64)
		}
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1176, 4)))
		if v31 != 0 {
			v32 = int32(1172)
		} else {
			v32 = int32(1156)
		}
		v33 = v12 + v32
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
		if base.Ui32(int32(65)) <= base.Ui32(v35) {
			v47 = v34
			v48 = v34 - int32(1)
			for {
				v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
				if v50 != int32(47) {
				} else {
					v56 = v47
					v47 = v47 + int32(1)
					v48 = v56
					continue
				}
				if v50 != 0 {
					v56 = v48
					v47 = v47 + int32(1)
					v48 = v56
					continue
				} else {
					break
				}
				break
			}
			v55 = v48 - v34 + int32(1)
			if base.Ui32(int32(64)) < base.Ui32(v35-v55) {
				v63 = v34 + v35 + int32(-64)
			} else {
				v63 = v34 + v55
			}
			v65 = v63
		} else {
			v65 = v34
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v65
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l1
		F_my_printf_error(m, l1, int32(8904033), v28, v10)
		mBase = m.M
		v70 = m.ExcPending
		if v70 != 0 {
			return
		} else {
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4))) = v75 | int32(2)
			v79 = m.G1
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(368))), 0, 4)))
			v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1204, 4))) = v83
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4))) = v85 | int32(2048)
			v89 = m.G1
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = l1
			m.G0 = v10 + int32(16)
			return
		}
	} else {
		if v14 == int32(0) {
			if v19 != 0 {
				v28 = int32(0)
			} else {
				v28 = int32(64)
			}
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1176, 4)))
			if v31 != 0 {
				v32 = int32(1172)
			} else {
				v32 = int32(1156)
			}
			v33 = v12 + v32
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
			if base.Ui32(int32(65)) <= base.Ui32(v35) {
				v47 = v34
				v48 = v34 - int32(1)
				for {
					v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
					if v50 != int32(47) {
					} else {
						v56 = v47
						v47 = v47 + int32(1)
						v48 = v56
						continue
					}
					if v50 != 0 {
						v56 = v48
						v47 = v47 + int32(1)
						v48 = v56
						continue
					} else {
						break
					}
					break
				}
				v55 = v48 - v34 + int32(1)
				if base.Ui32(int32(64)) < base.Ui32(v35-v55) {
					v63 = v34 + v35 + int32(-64)
				} else {
					v63 = v34 + v55
				}
				v65 = v63
			} else {
				v65 = v34
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l1
			F_my_printf_error(m, l1, int32(8904033), v28, v10)
			mBase = m.M
			v70 = m.ExcPending
			if v70 != 0 {
				return
			} else {
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4))) = v75 | int32(2)
				v79 = m.G1
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(368))), 0, 4)))
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1204, 4))) = v83
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4))) = v85 | int32(2048)
				v89 = m.G1
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = l1
				m.G0 = v10 + int32(16)
				return
			}
		} else {
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27393531, 0, 1))))
			if v25 != 0 {
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4))) = v75 | int32(2)
				v79 = m.G1
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(368))), 0, 4)))
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1204, 4))) = v83
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4))) = v85 | int32(2048)
				v89 = m.G1
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(368))), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = l1
				m.G0 = v10 + int32(16)
				return
			} else {
				if v19 != 0 {
					v28 = int32(0)
				} else {
					v28 = int32(64)
				}
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1176, 4)))
				if v31 != 0 {
					v32 = int32(1172)
				} else {
					v32 = int32(1156)
				}
				v33 = v12 + v32
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4)))
				if base.Ui32(int32(65)) <= base.Ui32(v35) {
					v47 = v34
					v48 = v34 - int32(1)
					for {
						v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
						if v50 != int32(47) {
						} else {
							v56 = v47
							v47 = v47 + int32(1)
							v48 = v56
							continue
						}
						if v50 != 0 {
							v56 = v48
							v47 = v47 + int32(1)
							v48 = v56
							continue
						} else {
							break
						}
						break
					}
					v55 = v48 - v34 + int32(1)
					if base.Ui32(int32(64)) < base.Ui32(v35-v55) {
						v63 = v34 + v35 + int32(-64)
					} else {
						v63 = v34 + v55
					}
					v65 = v63
				} else {
					v65 = v34
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v65
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = l1
				F_my_printf_error(m, l1, int32(8904033), v28, v10)
				mBase = m.M
				v70 = m.ExcPending
				if v70 != 0 {
					return
				} else {
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4))) = v75 | int32(2)
					v79 = m.G1
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79+int32(368))), 0, 4)))
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1204, 4))) = v83
					v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 336, 4))) = v85 | int32(2048)
					v89 = m.G1
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = l1
					m.G0 = v10 + int32(16)
					return
				}
			}
		}
	}
}
func F__ma_setup_live_state(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v63 int64
	_ = v63
	var v65 int32
	_ = v65
	var v66 int64
	_ = v66
	var v68 int32
	_ = v68
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v72 int32
	_ = v72
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v76 int32
	_ = v76
	var v77, v77__h uint64
	_, _ = v77, v77__h
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v83, v83__h uint64
	_, _ = v83, v83__h
	var v85, v85__h uint64
	_, _ = v85, v85__h
	var v86 int64
	_ = v86
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394016, 0, 4)))
	v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v132
L2:
	;
	return int32(0)
L3:
	;
	if v14 != 0 {
		v132 = v11
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v22 = v18 + int32(36)
	goto L6
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4))) = v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v99 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v99 - int32(-64)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 120, 4)))
	v115 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 120, 4))) = v114 + v115
	v118 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 60, 1))))
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 1))))
	v126 = v118 | (v119^int32(-1))<<(uint(v115)%32)&int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 60, 1))) = uint8(v126)
	v132 = int32(0)
	goto L1
L6:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if v30 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v35 = F_my_malloc(m, int32(128), int32(48))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L2
	} else {
		goto L12
	}
L8:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	if v31 != v10 {
		v22 = v30
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	v99 = v30
	goto L5
L12:
	;
	if v35 == int32(0) {
		v132 = v11
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v10
	v44 = v10 + int32(1672)
	v45 = F___pthread_mutex_lock(m, v44)
	mBase = m.M
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1448, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1448, 4))) = v46 + int32(1)
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 8)))
	v55 = v10 + int32(1000)
	goto L14
L14:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 8, 8)))
	if base.Ui64(v52) <= base.Ui64(v63) {
		v55 = v62
		goto L14
	} else {
		goto L16
	}
L15:
	;
	v65 = F___pthread_mutex_unlock(m, v44)
	mBase = m.M
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 56, 8))) = v66
	v68 = int32(48)
	v72 = int32(32)
	v76 = int32(16)
	v81, v81__h, v83, v83__h, v85, v85__h = base.Simd_p_fx94(m, v62, v35)
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 64, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 112, 8))) = v86
	base.Simd_p_v128_store(m, v35, int32(96), v85, v85__h)
	base.Simd_p_v128_store(m, v35, int32(80), v83, v83__h)
	base.Simd_p_v128_store(m, v35, int32(64), v81, v81__h)
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 1))))
	v96 = v94 & int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 60, 1))) = uint8(v96)
	v99 = v35
	goto L5
L16:
	;
	goto L15
}
func F__ma_test_if_changed(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	return base.B2i32(v2&int32(142) != int32(2))
}
func F__ma_update_block_record(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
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
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v146 int64
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int64
	_ = v241
	var v247 int64
	_ = v247
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v273 int32
	_ = v273
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int64
	_ = v284
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v332 int64
	_ = v332
	var v338 int64
	_ = v338
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v364 int32
	_ = v364
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int64
	_ = v375
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v435 int64
	_ = v435
	var v436 int64
	_ = v436
	var v437 int64
	_ = v437
	var v438 int64
	_ = v438
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v467 int32
	_ = v467
	var v468 int64
	_ = v468
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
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
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v531 int32
	_ = v531
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v566 int32
	_ = v566
	var v576 int32
	_ = v576
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v633 int64
	_ = v633
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v657 int32
	_ = v657
	var v659 int32
	_ = v659
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v675 int32
	_ = v675
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v702 int32
	_ = v702
	var v712 int32
	_ = v712
	var v733 int32
	_ = v733
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v767 int32
	_ = v767
	var v768 int64
	_ = v768
	var v769 int32
	_ = v769
	var v770 int32
	_ = v770
	var v786 int32
	_ = v786
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v827 int32
	_ = v827
	var v831 int32
	_ = v831
	var v832 int32
	_ = v832
	var v836 int32
	_ = v836
	var v837 int32
	_ = v837
	var v842 int64
	_ = v842
	var v845 int64
	_ = v845
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v854 int32
	_ = v854
	var v857 int32
	_ = v857
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v867 int32
	_ = v867
	var v874 int32
	_ = v874
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v880 int32
	_ = v880
	var v882 int32
	_ = v882
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v891 int32
	_ = v891
	var v897 int32
	_ = v897
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v903 int32
	_ = v903
	var v909 int32
	_ = v909
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v933 int32
	_ = v933
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v940 int32
	_ = v940
	var v947 int32
	_ = v947
	var v950 int32
	_ = v950
	var v951 int32
	_ = v951
	var v952 int32
	_ = v952
	var v953 int32
	_ = v953
	var v955 int32
	_ = v955
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v964 int32
	_ = v964
	var v970 int32
	_ = v970
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v981 int32
	_ = v981
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v994 int32
	_ = v994
	var v1006 int32
	_ = v1006
	var v1023 int32
	_ = v1023
	var v1034 int32
	_ = v1034
	var v1042 int32
	_ = v1042
	var v1043 int32
	_ = v1043
	var v1048 int32
	_ = v1048
	var v1055 int32
	_ = v1055
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1063 int32
	_ = v1063
	var v1070 int32
	_ = v1070
	var v1072 int32
	_ = v1072
	var v1073 int32
	_ = v1073
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1079 int64
	_ = v1079
	var v1082 int64
	_ = v1082
	var v1087 int32
	_ = v1087
	var v1088 int32
	_ = v1088
	var v1091 int32
	_ = v1091
	var v1094 int32
	_ = v1094
	var v1096 int32
	_ = v1096
	var v1097 int32
	_ = v1097
	var v1099 int32
	_ = v1099
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1109 int32
	_ = v1109
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1128 int32
	_ = v1128
	var v1131 int32
	_ = v1131
	var v1139 int32
	_ = v1139
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1155 int32
	_ = v1155
	var v1158 int32
	_ = v1158
	var v1161 int32
	_ = v1161
	var v1166 int32
	_ = v1166
	var v1168 int32
	_ = v1168
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1183 int32
	_ = v1183
	var v1186 int32
	_ = v1186
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1197 int32
	_ = v1197
	var v1199 int32
	_ = v1199
	var v1200 int32
	_ = v1200
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1206 int32
	_ = v1206
	var v1207 int32
	_ = v1207
	var v1210 int32
	_ = v1210
	var v1212 int32
	_ = v1212
	var v1219 int32
	_ = v1219
	var v1220 int32
	_ = v1220
	var v1221 int32
	_ = v1221
	var v1235 int32
	_ = v1235
	var v1241 int32
	_ = v1241
	var v1248 int32
	_ = v1248
	var v1263 int32
	_ = v1263
	var v1270 int32
	_ = v1270
	var v1275 int32
	_ = v1275
	var v1277 int32
	_ = v1277
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1311 int32
	_ = v1311
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1348 int32
	_ = v1348
	var v1354 int32
	_ = v1354
	var v1355 int32
	_ = v1355
	var v1357 int32
	_ = v1357
	var v1358 int32
	_ = v1358
	var v1361 int32
	_ = v1361
	var v1363 int32
	_ = v1363
	var v1366 int32
	_ = v1366
	var v1367 int32
	_ = v1367
	var v1371 int32
	_ = v1371
	var v1376 int32
	_ = v1376
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1380 int32
	_ = v1380
	var v1383 int32
	_ = v1383
	var v1385 int64
	_ = v1385
	var v1390 int32
	_ = v1390
	var v1397 int32
	_ = v1397
	var v1400 int32
	_ = v1400
	var v1405 int32
	_ = v1405
	var v1438 int32
	_ = v1438
	var v1443 int32
	_ = v1443
	var v1455 int32
	_ = v1455
	var v1456 int32
	_ = v1456
	var v1461 int32
	_ = v1461
	var v1464 int32
	_ = v1464
	var v1465 int32
	_ = v1465
	var v1466 int32
	_ = v1466
	var v1467 int32
	_ = v1467
	var v1469 int32
	_ = v1469
	var v1472 int32
	_ = v1472
	var v1474 int32
	_ = v1474
	var v1475 int64
	_ = v1475
	var v1478 int32
	_ = v1478
	var v1481 int32
	_ = v1481
	var v1491 int32
	_ = v1491
	var v1500 int32
	_ = v1500
	v5 = int32(0)
	v28 = m.G0
	v30 = v28 - int32(80)
	m.G0 = v30
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1464, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = v35
	v38 = l0 + int32(224)
	F_calc_record_size(m, l0, l3, v38)
	mBase = m.M
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1543, 1))))
	if v46 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1196, 4)))
	v146 = int64(base.Ui64(l1) >> (uint(int64(8)) % 64))
	v147 = int32(0)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1484, 4)))
	v153 = F_pagecache_read(m, v142, l0+int32(768), v146, v147, v147, v149, int32(4), v30-int32(-64))
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L23
	} else {
		goto L24
	}
L2:
	;
	v48 = v45 + int32(1920)
	v49 = F___pthread_mutex_lock(m, v48)
	mBase = m.M
	goto L7
L3:
	;
	goto L4
L4:
	;
	goto L1
L5:
	;
	v134 = F___pthread_mutex_unlock(m, v48)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 4))) = v97
	goto L4
L7:
	;
	goto L8
L8:
	;
	v97 = int32(1)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1868, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1868, 4))) = v98 + v97
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1864, 4)))
	if v102 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	goto L20
L18:
	;
	v122 = v98
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1868, 4))) = v122
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1872, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1872, 4))) = v124 + int32(1)
	goto L5
L20:
	;
	v111 = F_pthread_cond_wait(m, v45+int32(1948), v48)
	mBase = m.M
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1864, 4)))
	if v112 != 0 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 1868, 4)))
	v122 = v113 - int32(1)
	goto L19
L22:
	;
	goto L21
L23:
	;
	return int32(0)
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 68, 4))) = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 76, 1))) = uint8(base.B2i32(v153 != int32(0)))
	v166 = F_insert_dynamic(m, l0+int32(512), v30-int32(-64))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	if v153 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L26:
	;
	m.G0 = v30 + int32(80)
	return v1500
L27:
	;
	v1348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 4)))
	if v1348 != 0 {
		goto L232
	} else {
		goto L233
	}
L28:
	;
	v170 = m.G1
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(368))), 0, 4)))
	goto L31
L29:
	;
	goto L30
L30:
	;
	v178 = l0 + int32(96)
	v179 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 10, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 60, 4))) = v179
	v184 = base.I32_wrap_i64(l1) & int32(255)
	v187 = v33 + v153 - v184<<(uint(int32(2))%32)
	v189 = v187 - int32(8)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v192 = v187 - int32(6)
	v193 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 2))))
	if base.Ui32(v190) <= base.Ui32(v179+v193) {
		goto L33
	} else {
		goto L34
	}
L31:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	F__ma_set_fatal_error(m, l0, v174)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L23
	} else {
		goto L32
	}
L32:
	;
	goto L27
L33:
	;
	v197 = v32 + int32(1824)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 188, 4)))
	if base.Ui32(v179) < base.Ui32(v198) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	goto L35
L35:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v332 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 8)))
	if v332 != int64(0) {
		goto L65
	} else {
		goto L66
	}
L36:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 21, 1))) = uint8(v209)
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	v219 = F_extend_area_on_page(m, l0, v153, v189, v184, v211, v30+int32(60), v30+int32(32), v30+int32(28), int32(1))
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L23
	} else {
		goto L46
	}
L37:
	;
	v209 = int32(4)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 184, 4)))
	if base.Ui32(v179) < base.Ui32(v201) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v209 = int32(3)
	goto L36
L41:
	;
	goto L42
L42:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 180, 4)))
	if base.Ui32(v179) < base.Ui32(v204) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v209 = int32(2)
	goto L36
L44:
	;
	goto L45
L45:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 176, 4)))
	v209 = base.B2i32(base.Ui32(v179) < base.Ui32(v207))
	goto L36
L46:
	;
	if v219 != 0 {
		goto L27
	} else {
		goto L47
	}
L47:
	;
	v221 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v221
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v30
	v224 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 1))) = uint8(v224)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 16, 4))) = v221
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8))) = v146
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4))) = v229
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 52, 4))) = v184
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 56, 4))) = v229
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 4))) = v189
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 48, 4))) = v234
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 36, 4))) = v153
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 4))) = v153 + v237
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 8)))
	if v241 != int64(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v247 = v241
	v251 = v240 + int32(8)
	v254 = v5
	goto L51
L49:
	;
	goto L50
L50:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	if v318 != 0 {
		goto L59
	} else {
		goto L60
	}
L51:
	;
	v273 = int32(1)
	v281 = F_delete_head_or_tail(m, l0, int64(base.Ui64(v247)>>(uint(int64(8))%64)), base.I32_wrap_i64(v247)&int32(255), int32(0), v273)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L23
	} else {
		goto L53
	}
L52:
	;
	if v283&int32(255) != 0 {
		goto L27
	} else {
		goto L58
	}
L53:
	;
	if v281 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v283 = v273
	goto L56
L55:
	;
	v283 = v254
	goto L56
L56:
	;
	v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 8)))
	if v284 != int64(0) {
		v247 = v284
		v251 = v251 + int32(8)
		v254 = v283
		goto L51
	} else {
		goto L57
	}
L57:
	;
	goto L52
L58:
	;
	goto L50
L59:
	;
	v319 = F_free_full_pages(m, l0, v178)
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L23
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v325 = F_write_block_record(m, l0, l2, l3, v38, v178, int32(1), v30+int32(36), int64(1), v34)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L23
	} else {
		goto L64
	}
L62:
	;
	if v319 != 0 {
		goto L27
	} else {
		goto L63
	}
L63:
	;
	goto L61
L64:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v327 & int32(-3)
	v1500 = v325
	goto L26
L65:
	;
	v338 = v332
	v342 = v331 + int32(8)
	v345 = v5
	goto L68
L66:
	;
	goto L67
L67:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	if v409 != 0 {
		goto L76
	} else {
		goto L77
	}
L68:
	;
	v364 = int32(1)
	v372 = F_delete_head_or_tail(m, l0, int64(base.Ui64(v338)>>(uint(int64(8))%64)), base.I32_wrap_i64(v338)&int32(255), int32(0), v364)
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L23
	} else {
		goto L70
	}
L69:
	;
	if v374&int32(255) != 0 {
		goto L27
	} else {
		goto L75
	}
L70:
	;
	if v372 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v374 = v364
	goto L73
L72:
	;
	v374 = v345
	goto L73
L73:
	;
	v375 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 8)))
	if v375 != int64(0) {
		v338 = v375
		v342 = v342 + int32(8)
		v345 = v374
		goto L68
	} else {
		goto L74
	}
L74:
	;
	goto L69
L75:
	;
	goto L67
L76:
	;
	v410 = F_free_full_pages(m, l0, v178)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L23
	} else {
		goto L79
	}
L77:
	;
	goto L78
L78:
	;
	v412 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 2))))
	v413 = v412 + v179
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v415 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = v415
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 8, 2))) = uint16(v415)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 112, 4))) = v415
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = int32(4)
	v424 = v414 + int32(1920)
	v425 = F___pthread_mutex_lock(m, v424)
	mBase = m.M
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 88, 4)))
	if v426 == v415 {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	if v410 != 0 {
		goto L27
	} else {
		goto L80
	}
L80:
	;
	goto L78
L81:
	;
	if v761 != 0 {
		goto L27
	} else {
		goto L110
	}
L82:
	;
	v435 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 2048, 4))))
	v436 = base.I64_rem_u_s(v146, v435)
	v437 = v146 - v436
	v438 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 1832, 8)))
	if v437 == v438 {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	v429 = F_allocate_blobs(m, l0, v38)
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L23
	} else {
		goto L84
	}
L84:
	;
	if v429 == int32(0) {
		goto L82
	} else {
		goto L85
	}
L85:
	;
	v433 = F___pthread_mutex_unlock(m, v424)
	mBase = m.M
	v761 = int32(1)
	goto L81
L86:
	;
	v448 = int32(3)
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 100, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 112, 4)))
	v453 = v449 + v450*int32(7)
	v455 = v453 + v448
	if base.Ui32(v455) <= base.Ui32(v413) {
		goto L92
	} else {
		goto L93
	}
L87:
	;
	v442 = F__ma_change_bitmap_page(m, l0, v414+int32(1824), v437)
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L23
	} else {
		goto L88
	}
L88:
	;
	if v442 == int32(0) {
		goto L86
	} else {
		goto L89
	}
L89:
	;
	v446 = F___pthread_mutex_unlock(m, v424)
	mBase = m.M
	v761 = int32(1)
	goto L81
L90:
	;
	v733 = F___pthread_mutex_unlock(m, v424)
	mBase = m.M
	v761 = v712
	goto L81
L91:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(484))), 0, 4)))
	v697 = v694 + v675*int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4))) = v697
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697)), 16, 4))) = int32(4) - v675
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 4, 4))) = v702 - v675
	v712 = int32(0)
	goto L90
L92:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(484))), 0, 4)))
	v461 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 92, 1))) = uint8(v461)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 84, 4))) = v455
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 80, 4))) = int32(32769)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 72, 8))) = v146
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1828, 4)))
	v468 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1832, 8)))
	v473 = int32(3)
	v474 = base.I32_wrap_i64(v146+(v468^int64(-1))) * v473
	v477 = v467 + int32(base.Ui32(v474)>>(uint(v473)%32))
	v478 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 2))))
	v479 = int32(7)
	v480 = v474 & v479
	v483 = int32(base.Ui32(v478)>>(uint(v480)%32)) & v479
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 93, 1))) = uint8(v483)
	v492 = v478&(v479<<(uint(v480)%32)^int32(-1)) | v461<<(uint(v480)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 2))) = uint16(v492)
	v494 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 1848, 1))) = uint8(v494)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 124, 4))) = v455
	v675 = v448
	goto L91
L93:
	;
	goto L94
L94:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 72, 4)))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 64, 4)))
	v502 = v450 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498-int32(12))), 0, 4))) = v502 * int32(7)
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 64, 4)))
	v507 = int32(8)
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 868, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506-v507)), 0, 4))) = v509
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 64, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511-int32(4))), 0, 4))) = v514
	if base.Ui32(v502) < base.Ui32(int32(255)) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v522 = v507
	goto L97
L96:
	;
	v522 = int32(10)
	goto L97
L97:
	;
	v523 = v497 + v522
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 860, 4)))
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 900, 4)))
	v528 = (v524 - v525) << (uint(int32(2)) % 32)
	if v528 < int32(-11) {
		v576 = v523
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(484))), 0, 4)))
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v599 = v453 + int32(31) - v576
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 1464, 4)))
	if base.Ui32(int32(base.Ui32(v600*int32(3))>>(uint(int32(2))%32))) < base.Ui32(v599) {
		goto L105
	} else {
		goto L106
	}
L99:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 64, 4)))
	v543 = v523
	v545 = v531 - int32(12)
	goto L100
L100:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4)))
	v563 = v562 + v543
	if base.Ui32(v413) < base.Ui32(v563) {
		v576 = v543
		goto L98
	} else {
		goto L102
	}
L101:
	;
	v576 = v563
	goto L98
L102:
	;
	v566 = v545 + int32(4)
	if base.Ui32(v566) < base.Ui32(v531+v528) {
		v543 = v563
		v545 = v566
		goto L100
	} else {
		goto L103
	}
L103:
	;
	goto L101
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597+v621)), 0, 4))) = int32(32769)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597+v620)), 0, 4))) = v576
	v629 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597+v619)), 0, 1))) = uint8(v629)
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 1828, 4)))
	v633 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 1832, 8)))
	v638 = int32(3)
	v639 = base.I32_wrap_i64(v146+(v633^int64(-1))) * v638
	v642 = v632 + int32(base.Ui32(v639)>>(uint(v638)%32))
	v643 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 0, 2))))
	v644 = int32(7)
	v645 = v639 & v644
	v648 = int32(base.Ui32(v643)>>(uint(v645)%32)) & v644
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622+v597)), 0, 1))) = uint8(v648)
	v657 = v643&(v644<<(uint(v645)%32)^int32(-1)) | v629<<(uint(v645)%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v642)), 0, 2))) = uint16(v657)
	v659 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598)), 1848, 1))) = uint8(v659)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 124, 4))) = v576
	v663 = F_write_rest_of_head(m, l0, v618, v599)
	mBase = m.M
	v664 = m.ExcPending
	if v664 != 0 {
		goto L23
	} else {
		goto L108
	}
L105:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 0, 8))) = v146
	v618 = int32(0)
	v619 = int32(20)
	v620 = int32(12)
	v621 = int32(8)
	v622 = int32(21)
	goto L104
L106:
	;
	goto L107
L107:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v597)), 48, 8))) = v146
	v618 = int32(2)
	v619 = int32(68)
	v620 = int32(60)
	v621 = int32(56)
	v622 = int32(69)
	goto L104
L108:
	;
	if v663 != 0 {
		v712 = v659
		goto L90
	} else {
		goto L109
	}
L109:
	;
	v675 = v618
	goto L91
L110:
	;
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
	if base.Ui32(v762) <= base.Ui32(v412) {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 52, 4))) = v184
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 48, 4))) = v1303
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 56, 4))) = v1303 + v1304
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 36, 4))) = v153
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 44, 4))) = v189
	v1311 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 4))) = v153 + v1311
	v1318 = F_write_block_record(m, l0, l2, l3, v38, v178, int32(1), v30+int32(36), int64(1), v34)
	mBase = m.M
	v1319 = m.ExcPending
	if v1319 != 0 {
		goto L23
	} else {
		goto L230
	}
L112:
	;
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4)))
	if base.Ui32(v412) < base.Ui32(v764) {
		v1303 = v412
		v1304 = v179
		goto L111
	} else {
		goto L115
	}
L113:
	;
	goto L114
L114:
	;
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v768 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767)), 64, 8)))
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 852, 4)))
	v770 = int32(0)
	v786 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1464, 4)))
	v787 = v153 + v786
	v789 = v184 << (uint(int32(2)) % 32)
	v790 = v787 - v789
	v791 = int32(8)
	v792 = v790 - v791
	v794 = v787 - v791
	v795 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 8, 1))))
	v797 = v770 - v789
	if v770 < v797 {
		v1023 = v794
		goto L117
	} else {
		goto L118
	}
L115:
	;
	goto L114
L116:
	;
	v1301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 0, 2))))
	v1303 = v1301
	v1304 = int32(0)
	goto L111
L117:
	;
	v1034 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 0, 2))))
	if v795-int32(1) != v184 {
		goto L169
	} else {
		goto L170
	}
L118:
	;
	v800 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2128, 4)))
	v802 = v800 + int32(12)
	if v768 != int64(0) {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	if v990 == v991 {
		v1023 = v994
		goto L117
	} else {
		goto L167
	}
L120:
	;
	v811 = v802
	v812 = v802
	v813 = v802
	v815 = v770
	v816 = v794
	goto L123
L121:
	;
	goto L122
L122:
	;
	v917 = v802
	v918 = v802
	v919 = v802
	v921 = v770
	v922 = v794
	goto L148
L123:
	;
	v827 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 2))))
	if v827 == int32(0) {
		v899 = v811
		v900 = v812
		v901 = v813
		v903 = v815
		goto L125
	} else {
		goto L126
	}
L124:
	;
	v989 = v899
	v990 = v900
	v991 = v901
	v994 = v909
	goto L119
L125:
	;
	v909 = v816 - int32(4)
	if base.Ui32(v792) <= base.Ui32(v909) {
		v811 = v899
		v812 = v900
		v813 = v901
		v815 = v903
		v816 = v909
		goto L123
	} else {
		goto L147
	}
L126:
	;
	v831 = v816 + int32(2)
	v832 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 0, 2))))
	if v832 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	if v861 != v811 {
		goto L133
	} else {
		goto L134
	}
L128:
	;
	v861 = v827
	v862 = int32(0)
	goto L127
L129:
	;
	goto L130
L130:
	;
	v836 = v827 + v153
	v837 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 0, 1))))
	if v837&int32(1) == int32(0) {
		v861 = v827
		v862 = v832
		goto L127
	} else {
		goto L131
	}
L131:
	;
	v842 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836)), 1, 4))))
	v845 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v836+int32(5))), 0, 2))))
	if base.Ui64(v768) <= base.Ui64(v842|v845<<(uint(int64(32))%64)) {
		v861 = v827
		v862 = v832
		goto L127
	} else {
		goto L132
	}
L132:
	;
	v850 = int32(6)
	v851 = v827 + v850
	v854 = v837 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+v851)), 0, 1))) = uint8(v854)
	v857 = v832 - v850
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 0, 2))) = uint16(v857)
	v861 = v851
	v862 = v857
	goto L127
L133:
	;
	v867 = v811 - v813
	if v812 == v813 {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	v877 = v812
	v878 = v813
	v879 = v815
	goto L135
L135:
	;
	v880 = v861 - v879
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 2))) = uint16(v880)
	v882 = v861 + v862
	if base.Ui32(v769) <= base.Ui32(v862) {
		v899 = v882
		v900 = v877
		v901 = v878
		v903 = v879
		goto L125
	} else {
		goto L139
	}
L136:
	;
	v874 = v867 + v812
	v877 = v874
	v878 = v861
	v879 = v861 - v874
	goto L135
L137:
	;
	if v867 == int32(0) {
		goto L136
	} else {
		goto L138
	}
L138:
	;
	base.MemoryCopy(m, v153+v812, v153+v813, v867)
	goto L136
L139:
	;
	if v862 == int32(0) {
		v899 = v882
		v900 = v877
		v901 = v878
		v903 = v879
		goto L125
	} else {
		goto L140
	}
L140:
	;
	v886 = v153 + v877
	v887 = v882 - v878
	if v887 != 0 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	base.MemoryCopy(m, v886, v153+v878, v887)
	goto L143
L142:
	;
	goto L143
L143:
	;
	v891 = v769 - v862
	if v891 != 0 {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	base.MemoryFill(m, v887+v886, int32(0), v891)
	goto L146
L145:
	;
	goto L146
L146:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v831)), 0, 2))) = uint16(v769)
	v897 = v769 + v877
	v899 = v897
	v900 = v897
	v901 = v897
	v903 = int32(0)
	goto L125
L147:
	;
	goto L124
L148:
	;
	v933 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v922)), 0, 2))))
	if v933 == int32(0) {
		v972 = v917
		v973 = v918
		v974 = v919
		v976 = v921
		goto L150
	} else {
		goto L151
	}
L149:
	;
	v989 = v972
	v990 = v973
	v991 = v974
	v994 = v981
	goto L119
L150:
	;
	v981 = v922 - int32(4)
	if base.Ui32(v792) <= base.Ui32(v981) {
		v917 = v972
		v918 = v973
		v919 = v974
		v921 = v976
		v922 = v981
		goto L148
	} else {
		goto L166
	}
L151:
	;
	v937 = v922 + int32(2)
	v938 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 0, 2))))
	if v933 != v917 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v940 = v917 - v919
	if v918 == v919 {
		goto L155
	} else {
		goto L156
	}
L153:
	;
	v950 = v918
	v951 = v919
	v952 = v921
	goto L154
L154:
	;
	v953 = v933 - v952
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v922)), 0, 2))) = uint16(v953)
	v955 = v933 + v938
	if base.Ui32(v769) <= base.Ui32(v938) {
		v972 = v955
		v973 = v950
		v974 = v951
		v976 = v952
		goto L150
	} else {
		goto L158
	}
L155:
	;
	v947 = v940 + v918
	v950 = v947
	v951 = v933
	v952 = v933 - v947
	goto L154
L156:
	;
	if v940 == int32(0) {
		goto L155
	} else {
		goto L157
	}
L157:
	;
	base.MemoryCopy(m, v153+v918, v153+v919, v940)
	goto L155
L158:
	;
	if v938 == int32(0) {
		v972 = v955
		v973 = v950
		v974 = v951
		v976 = v952
		goto L150
	} else {
		goto L159
	}
L159:
	;
	v959 = v153 + v950
	v960 = v955 - v951
	if v960 != 0 {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	base.MemoryCopy(m, v959, v153+v951, v960)
	goto L162
L161:
	;
	goto L162
L162:
	;
	v964 = v769 - v938
	if v964 != 0 {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	base.MemoryFill(m, v960+v959, int32(0), v964)
	goto L165
L164:
	;
	goto L165
L165:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 0, 2))) = uint16(v769)
	v970 = v769 + v950
	v972 = v970
	v973 = v970
	v974 = v970
	v976 = int32(0)
	goto L150
L166:
	;
	goto L149
L167:
	;
	v1006 = v989 - v991
	if v1006 == int32(0) {
		v1023 = v994
		goto L117
	} else {
		goto L168
	}
L168:
	;
	base.MemoryCopy(m, v153+v990, v153+v991, v1006)
	v1023 = v994
	goto L117
L169:
	;
	v1042 = v786 - v795<<(uint(int32(2))%32) - int32(4)
	v1043 = v153 + v1042
	if base.Ui32(v1023) < base.Ui32(v1043) {
		v1241 = v1043
		v1248 = v1042
		goto L172
	} else {
		goto L173
	}
L170:
	;
	goto L171
L171:
	;
	goto L227
L172:
	;
	v1263 = v1248 - v1034
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1241)), 2, 2))) = uint16(v1263)
	goto L116
L173:
	;
	if v768 != int64(0) {
		goto L175
	} else {
		goto L176
	}
L174:
	;
	if v1219 == v1220 {
		goto L220
	} else {
		goto L221
	}
L175:
	;
	v1048 = v1043
	v1055 = v1042
	v1056 = v1042
	v1057 = v1042
	v1063 = int32(0)
	goto L178
L176:
	;
	goto L177
L177:
	;
	v1161 = v1043
	v1166 = int32(0)
	v1168 = v1042
	v1169 = v1042
	v1170 = v1042
	goto L208
L178:
	;
	v1070 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1048)), 0, 2))))
	if v1070 != 0 {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	v1212 = v1158
	v1219 = v1148
	v1220 = v1149
	v1221 = v1150
	goto L174
L180:
	;
	v1072 = v1048 + int32(2)
	v1073 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 0, 2))))
	v1074 = v1073 + v1070
	v1075 = v153 + v1070
	v1076 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075)), 0, 1))))
	if v1076&int32(1) != 0 {
		goto L183
	} else {
		goto L184
	}
L181:
	;
	v1148 = v1055
	v1149 = v1056
	v1150 = v1057
	v1155 = v1063
	goto L182
L182:
	;
	v1158 = v1048 + int32(4)
	if base.Ui32(v1158) <= base.Ui32(v1023) {
		v1048 = v1158
		v1055 = v1148
		v1056 = v1149
		v1057 = v1150
		v1063 = v1155
		goto L178
	} else {
		goto L207
	}
L183:
	;
	v1079 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075)), 1, 4))))
	v1082 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075+int32(5))), 0, 2))))
	if base.Ui64(v1079|v1082<<(uint(int64(32))%64)) < base.Ui64(v768) {
		goto L186
	} else {
		goto L187
	}
L184:
	;
	v1124 = v1070
	v1125 = v1057
	v1128 = v1074
	goto L185
L185:
	;
	if v1125 != v1128 {
		goto L201
	} else {
		goto L202
	}
L186:
	;
	v1087 = int32(6)
	v1088 = v1070 + v1087
	v1091 = v1076 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+v1088)), 0, 1))) = uint8(v1091)
	v1094 = v1073 - v1087
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 0, 2))) = uint16(v1094)
	v1096 = v1088
	v1097 = v1094
	goto L188
L187:
	;
	v1096 = v1070
	v1097 = v1073
	goto L188
L188:
	;
	if base.Ui32(v1097) < base.Ui32(v769) {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	v1099 = v769 - v1097
	if base.Ui32(v1057) < base.Ui32(v1099+v1074) {
		goto L192
	} else {
		goto L193
	}
L190:
	;
	v1118 = v1096
	v1119 = v1057
	goto L191
L191:
	;
	v1124 = v1118
	v1125 = v1119
	v1128 = v1118 + v1097
	goto L185
L192:
	;
	v1103 = v1099 + (v1074 - v1057)
	if v1097 != 0 {
		goto L195
	} else {
		goto L196
	}
L193:
	;
	v1109 = v1096
	goto L194
L194:
	;
	if v1099 != 0 {
		goto L198
	} else {
		goto L199
	}
L195:
	;
	v1104 = v153 + v1096
	base.MemoryCopy(m, v1104-v1103, v1104, v1097)
	goto L197
L196:
	;
	goto L197
L197:
	;
	v1109 = v1096 - v1103
	goto L194
L198:
	;
	base.MemoryFill(m, v153+v1057-v1099, int32(0), v1099)
	goto L200
L199:
	;
	goto L200
L200:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1072)), 0, 2))) = uint16(v769)
	v1118 = v1109
	v1119 = v1057 - v1099
	goto L191
L201:
	;
	v1131 = v1056 - v1125
	if v1055 == v1056 {
		goto L204
	} else {
		goto L205
	}
L202:
	;
	v1141 = v1055
	v1142 = v1056
	v1144 = v1063
	goto L203
L203:
	;
	v1145 = v1124 + v1144
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1048)), 0, 2))) = uint16(v1145)
	v1148 = v1141
	v1149 = v1142
	v1150 = v1124
	v1155 = v1144
	goto L182
L204:
	;
	v1139 = v1055 - v1131
	v1141 = v1139
	v1142 = v1128
	v1144 = v1139 - v1128
	goto L203
L205:
	;
	if v1131 == int32(0) {
		goto L204
	} else {
		goto L206
	}
L206:
	;
	base.MemoryCopy(m, v153+v1055-v1131, v153+v1125, v1131)
	goto L204
L207:
	;
	goto L179
L208:
	;
	v1183 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1161)), 0, 2))))
	if v1183 != 0 {
		goto L210
	} else {
		goto L211
	}
L209:
	;
	v1212 = v1210
	v1219 = v1205
	v1220 = v1206
	v1221 = v1207
	goto L174
L210:
	;
	v1186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1161+int32(2))), 0, 2))))
	v1187 = v1186 + v1183
	if v1170 != v1187 {
		goto L213
	} else {
		goto L214
	}
L211:
	;
	v1204 = v1166
	v1205 = v1168
	v1206 = v1169
	v1207 = v1170
	goto L212
L212:
	;
	v1210 = v1161 + int32(4)
	if base.Ui32(v1210) <= base.Ui32(v1023) {
		v1161 = v1210
		v1166 = v1204
		v1168 = v1205
		v1169 = v1206
		v1170 = v1207
		goto L208
	} else {
		goto L219
	}
L213:
	;
	v1189 = v1169 - v1170
	if v1168 == v1169 {
		goto L216
	} else {
		goto L217
	}
L214:
	;
	v1199 = v1166
	v1200 = v1168
	v1201 = v1169
	goto L215
L215:
	;
	v1202 = v1199 + v1183
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1161)), 0, 2))) = uint16(v1202)
	v1204 = v1199
	v1205 = v1200
	v1206 = v1201
	v1207 = v1183
	goto L212
L216:
	;
	v1197 = v1168 - v1189
	v1199 = v1197 - v1187
	v1200 = v1197
	v1201 = v1187
	goto L215
L217:
	;
	if v1189 == int32(0) {
		goto L216
	} else {
		goto L218
	}
L218:
	;
	base.MemoryCopy(m, v153+v1168-v1189, v153+v1170, v1189)
	goto L216
L219:
	;
	goto L209
L220:
	;
	v1241 = v1212
	v1248 = v1221
	goto L172
L221:
	;
	goto L222
L222:
	;
	v1235 = v1220 - v1221
	if v1235 != 0 {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	base.MemoryCopy(m, v153+v1219-v1235, v153+v1221, v1235)
	goto L225
L224:
	;
	goto L225
L225:
	;
	v1241 = v1212
	v1248 = v1219 - v1235
	goto L172
L226:
	;
	v1275 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 7, 1))))
	v1277 = v1275 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 7, 1))) = uint8(v1277)
	goto L116
L227:
	;
	v1270 = v786 + v797 - v1034 - int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v790-int32(6))), 0, 2))) = uint16(v1270)
	goto L226
L230:
	;
	if v1318 != 0 {
		goto L27
	} else {
		goto L231
	}
L231:
	;
	v1500 = int32(0)
	goto L26
L232:
	;
	v1354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1354)), 1543, 1))))
	if v1355 != 0 {
		goto L236
	} else {
		goto L237
	}
L233:
	;
	goto L234
L234:
	;
	v1455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	if v1455 != 0 {
		goto L258
	} else {
		goto L259
	}
L235:
	;
	goto L234
L236:
	;
	v1357 = v1354 + int32(1920)
	v1358 = F___pthread_mutex_lock(m, v1357)
	mBase = m.M
	goto L240
L237:
	;
	goto L238
L238:
	;
	goto L235
L239:
	;
	v1443 = F___pthread_mutex_unlock(m, v1357)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 4))) = v1438
	goto L238
L240:
	;
	v1361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1354)), 1872, 4)))
	v1363 = v1361 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1354)), 1872, 4))) = v1363
	if v1363 != 0 {
		v1438 = int32(0)
		goto L239
	} else {
		goto L243
	}
L243:
	;
	v1366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1354)), 2056, 4)))
	if v1366 != 0 {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	v1367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1354)), 2052, 4)))
	v1371 = v1366 << (uint(int32(4)) % 32)
	goto L247
L245:
	;
	goto L246
L246:
	;
	v1397 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1354)), 2056, 4))) = v1397
	v1400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1354)), 1876, 4)))
	if v1400 == v1397 {
		v1438 = v1397
		goto L239
	} else {
		goto L250
	}
L247:
	;
	v1376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1354)), 1196, 4)))
	v1377 = v1371 + v1367
	v1378 = int32(16)
	v1380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377-v1378)), 0, 4)))
	v1383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1377-int32(12))), 0, 4)))
	v1385 = int64(0)
	F_pagecache_unlock_by_link(m, v1376, v1380, v1383, int32(3), v1385, v1385, int32(0))
	mBase = m.M
	v1390 = v1371 - v1378
	if v1390 != 0 {
		v1371 = v1390
		goto L247
	} else {
		goto L249
	}
L248:
	;
	goto L246
L249:
	;
	goto L248
L250:
	;
	v1405 = F_pthread_cond_broadcast(m, v1354+int32(1948))
	mBase = m.M
	v1438 = v1397
	goto L239
L257:
	;
	v1491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1491)), 80, 8))) = int64(0)
	v1500 = int32(1)
	goto L26
L258:
	;
	v1456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v1461 = v1455 << (uint(int32(4)) % 32)
	goto L261
L259:
	;
	goto L260
L260:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
	goto L257
L261:
	;
	v1464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1464)), 1196, 4)))
	v1466 = v1461 + v1456
	v1467 = int32(16)
	v1469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466-v1467)), 0, 4)))
	v1472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466-int32(12))), 0, 4)))
	v1474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1475 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1474)), 80, 8)))
	v1478 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1466-int32(4))), 0, 1))))
	F_pagecache_unlock_by_link(m, v1465, v1469, v1472, int32(3), v1475, int64(0), v1478)
	mBase = m.M
	v1481 = v1461 - v1467
	if v1481 != 0 {
		v1461 = v1481
		goto L261
	} else {
		goto L263
	}
L262:
	;
	goto L260
L263:
	;
	goto L262
}
func F__ma_write_abort_block_record(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v68 int32
	_ = v68
	var v81 int64
	_ = v81
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v128 int64
	_ = v128
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v141 int64
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int64
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v250 int64
	_ = v250
	var v255 int32
	_ = v255
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v322 int32
	_ = v322
	var v324 int64
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int64
	_ = v338
	var v340 int32
	_ = v340
	var v341 int64
	_ = v341
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int64
	_ = v365
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v381 int32
	_ = v381
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = int64(0)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1543, 1))))
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v22 = v19 + int32(1920)
	v23 = F___pthread_mutex_lock(m, v22)
	mBase = m.M
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1864, 4)))
	v25 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1864, 4))) = v24 + v25
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1876, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1876, 4))) = v28 + v25
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1872, 4)))
	if v32 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v89 = F_delete_head_or_tail(m, l0, int64(base.Ui64(v81)>>(uint(int64(8))%64)), base.I32_wrap_i64(v81)&int32(255), int32(1), int32(0))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	goto L7
L5:
	;
	v54 = v28
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1872, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1876, 4))) = v54
	v68 = F___pthread_mutex_unlock(m, v22)
	mBase = m.M
	goto L3
L7:
	;
	v48 = F___pthread_cond_timedwait(m, v19+int32(1948), v22, int32(0))
	mBase = m.M
	goto L9
L8:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1876, 4)))
	v54 = v50 - int32(1)
	goto L6
L9:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1872, 4)))
	if v49 != 0 {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	return int32(0)
L12:
	;
	v94 = base.B2i32(v89 != int32(0))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v95) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v99 = int32(24)
	v110 = v98 + v99
	v111 = v94
	goto L16
L14:
	;
	v210 = v94
	goto L15
L15:
	;
	v217 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1543, 1))))
	if v217 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L16:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(20))), 0, 1))))
	if v120&int32(1) == int32(0) {
		v197 = v111
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v210 = v197
	goto L15
L18:
	;
	v203 = v110 + int32(24)
	if base.Ui32(v203) < base.Ui32(v98+v95*v99) {
		v110 = v203
		v111 = v197
		goto L16
	} else {
		goto L42
	}
L19:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(8))), 0, 4)))
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 8)))
	if v120&int32(4) != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v134 = int32(0)
	v136 = F_delete_head_or_tail(m, l0, v128, v127&int32(-32769), v134, v134)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L11
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 64, 8)))
	v141 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 1464, 4))))
	v146 = v127 - base.B2i32(v140 == v141*(v128+base.I64_extend_i32_u(v127)))
	if v146 != 0 {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	if v136 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v138 = int32(1)
	goto L26
L25:
	;
	v138 = v111
	goto L26
L26:
	;
	v197 = v138
	goto L18
L27:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 1196, 4)))
	v148 = F_pagecache_delete_pages(m, v147, l0+int32(768), v128, v146)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L11
	} else {
		goto L30
	}
L28:
	;
	v153 = int32(0)
	goto L29
L29:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 1543, 1))))
	if v154 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v153 = base.B2i32(v148 != int32(0))
	goto L29
L31:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 54, 2))) = uint16(v127)
	v156 = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4))) = v156
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 49, 4))) = uint32(v128)
	v160 = int64(base.Ui64(v128) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 53, 1))) = uint8(v160)
	v163 = v13 + int32(-19)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v163
	v165 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 47, 2))) = uint16(v165)
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v179 = F_translog_write_record(m, v13+int32(-8), int32(8), v171, l0, v156, int32(3), v13+int32(-48), v163, int32(0))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L11
	} else {
		goto L34
	}
L32:
	;
	v182 = v153
	goto L33
L33:
	;
	v184 = v139 + int32(1920)
	v185 = F___pthread_mutex_lock(m, v184)
	mBase = m.M
	v188 = F__ma_bitmap_reset_full_page_bits(m, l0, v139+int32(1824), v128, v127)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L11
	} else {
		goto L38
	}
L34:
	;
	if v179 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v181 = v165
	goto L37
L36:
	;
	v181 = v153
	goto L37
L37:
	;
	v182 = v181
	goto L33
L38:
	;
	v190 = F___pthread_mutex_unlock(m, v184)
	mBase = m.M
	if (v188|v182)&int32(255) != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v195 = int32(1)
	goto L41
L40:
	;
	v195 = v111
	goto L41
L41:
	;
	v197 = v195
	goto L18
L42:
	;
	goto L17
L43:
	;
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1543, 1))))
	if v322 != 0 {
		goto L65
	} else {
		goto L66
	}
L44:
	;
	v221 = v19 + int32(1920)
	v222 = F___pthread_mutex_lock(m, v221)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1872, 4))) = int32(0)
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2056, 4)))
	if v225 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2052, 4)))
	v230 = v225 << (uint(int32(4)) % 32)
	goto L48
L46:
	;
	goto L47
L47:
	;
	v268 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2056, 4))) = v268
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1864, 4)))
	v272 = v270 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1864, 4))) = v272
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1876, 4)))
	if v272 == v268 {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1196, 4)))
	v242 = v230 + v226
	v243 = int32(16)
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242-v243)), 0, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242-int32(12))), 0, 4)))
	v250 = int64(0)
	F_pagecache_unlock_by_link(m, v241, v245, v248, int32(3), v250, v250, int32(0))
	mBase = m.M
	v255 = v230 - v243
	if v255 != 0 {
		v230 = v255
		goto L48
	} else {
		goto L50
	}
L49:
	;
	goto L47
L50:
	;
	goto L49
L51:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1868, 4)))
	v279 = v277 | v274
	goto L53
L52:
	;
	v279 = v274
	goto L53
L53:
	;
	v280 = F___pthread_mutex_unlock(m, v221)
	mBase = m.M
	if v279 == int32(0) {
		goto L43
	} else {
		goto L54
	}
L54:
	;
	v284 = v19 + int32(1948)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	if v286 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L43
L56:
	;
	v290 = F___private_cond_signal(m, v284, int32(-1))
	mBase = m.M
	goto L55
L57:
	;
	goto L58
L58:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 12, 4)))
	if v291 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v293 = v19 + int32(1956)
	goto L62
L60:
	;
	goto L61
L61:
	;
	goto L55
L62:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	v300 = base.AtomicRmwCmpxchg32(m, v293, int32(0), v296, v296+int32(1))
	if v296 != v300 {
		goto L62
	} else {
		goto L64
	}
L63:
	;
	F___wasilibc_futex_wake_wasix(m, v293, int32(2147483647))
	mBase = m.M
	goto L61
L64:
	;
	goto L63
L65:
	;
	v324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 1288, 4)))
	v327 = int32(0)
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v335 = F__ma_write_clr(m, l0, v324, int32(18), base.B2i32(v326 != v327), v327-v330, v13+int32(-56), v327)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L11
	} else {
		goto L68
	}
L66:
	;
	v340 = v210
	v341 = int64(0)
	goto L67
L67:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	if v345 != 0 {
		goto L73
	} else {
		goto L74
	}
L68:
	;
	if v335 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v337 = int32(1)
	goto L71
L70:
	;
	v337 = v210
	goto L71
L71:
	;
	v338 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8)))
	v340 = v337
	v341 = v338
	goto L67
L72:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 80, 8))) = int64(0)
	m.G0 = v15 - int32(-64)
	return base.I32_extend8_s(v340)
L73:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v351 = v345 << (uint(int32(4)) % 32)
	goto L76
L74:
	;
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
	goto L72
L76:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 1196, 4)))
	v356 = v351 + v346
	v357 = int32(16)
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356-v357)), 0, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356-int32(12))), 0, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v365 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 80, 8)))
	v368 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356-int32(4))), 0, 1))))
	F_pagecache_unlock_by_link(m, v355, v359, v362, int32(3), v365, v341, v368)
	mBase = m.M
	v371 = v351 - v357
	if v371 != 0 {
		v351 = v371
		goto L76
	} else {
		goto L78
	}
L77:
	;
	goto L75
L78:
	;
	goto L77
}
func F__ma_write_init_block_record(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v277 int32
	_ = v277
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v301 int32
	_ = v301
	var v312 int32
	_ = v312
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int64
	_ = v340
	var v341 int32
	_ = v341
	var v342 int64
	_ = v342
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v410 int64
	_ = v410
	var v415 int32
	_ = v415
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v463 int32
	_ = v463
	var v468 int32
	_ = v468
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v500 int64
	_ = v500
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v525 int64
	_ = v525
	var v529 int64
	_ = v529
	v15 = m.G0
	v17 = v15 - int32(32)
	m.G0 = v17
	v20 = l0 + int32(96)
	F_calc_record_size(m, l0, l1, v20)
	mBase = m.M
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1543, 1))))
	if v28 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v125 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v125
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 2))) = uint16(v125)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 4))) = v125
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = int32(4)
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 2128, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1464, 4)))
	v136 = v124 + int32(1920)
	v137 = F___pthread_mutex_lock(m, v136)
	mBase = m.M
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4)))
	v141 = v134 - v133 - int32(20)
	if base.Ui32(v138) <= base.Ui32(v141) {
		goto L31
	} else {
		goto L32
	}
L2:
	;
	v30 = v27 + int32(1920)
	v31 = F___pthread_mutex_lock(m, v30)
	mBase = m.M
	goto L7
L3:
	;
	goto L4
L4:
	;
	goto L1
L5:
	;
	v116 = F___pthread_mutex_unlock(m, v30)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 4))) = v79
	goto L4
L7:
	;
	goto L8
L8:
	;
	v79 = int32(1)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1868, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1868, 4))) = v80 + v79
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1864, 4)))
	if v84 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	goto L20
L18:
	;
	v104 = v80
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1868, 4))) = v104
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1872, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1872, 4))) = v106 + int32(1)
	goto L5
L20:
	;
	v93 = F_pthread_cond_wait(m, v27+int32(1948), v30)
	mBase = m.M
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1864, 4)))
	if v94 != 0 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 1868, 4)))
	v104 = v95 - int32(1)
	goto L19
L22:
	;
	goto L21
L23:
	;
	m.G0 = v17 + int32(32)
	return v529
L24:
	;
	v525 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v529 = v525
	goto L23
L25:
	;
	v368 = m.G1
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368+int32(368))), 0, 4)))
	goto L74
L26:
	;
	if v327 != 0 {
		goto L25
	} else {
		goto L62
	}
L27:
	;
	v312 = F___pthread_mutex_unlock(m, v136)
	mBase = m.M
	v327 = v301
	goto L26
L28:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4)))
	v289 = v286 + v277*int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v289
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 16, 4))) = int32(4) - v277
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v294 - v277
	v301 = int32(0)
	goto L27
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 124, 4))) = v267
	v277 = int32(3)
	goto L28
L30:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4)))
	v267 = v266
	goto L29
L31:
	;
	v144 = F_find_head(m, l0, v138, int32(3))
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 88, 4)))
	if v152 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L34:
	;
	return int64(0)
L35:
	;
	if v144 == int32(0) {
		goto L30
	} else {
		goto L36
	}
L36:
	;
	v150 = F___pthread_mutex_unlock(m, v136)
	mBase = m.M
	v327 = int32(1)
	goto L26
L37:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 100, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 4)))
	v165 = v161 + v162*int32(7)
	v167 = v165 + int32(3)
	if base.Ui32(v167) <= base.Ui32(v141) {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	v155 = F_allocate_blobs(m, l0, v20)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L34
	} else {
		goto L39
	}
L39:
	;
	if v155 == int32(0) {
		goto L37
	} else {
		goto L40
	}
L40:
	;
	v159 = F___pthread_mutex_unlock(m, v136)
	mBase = m.M
	v327 = int32(1)
	goto L26
L41:
	;
	v170 = F_find_head(m, l0, v167, int32(3))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L34
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 72, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4)))
	v181 = v162 + int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177-int32(12))), 0, 4))) = v181 * int32(7)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4)))
	v186 = int32(8)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 868, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185-v186)), 0, 4))) = v188
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4)))
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190-int32(4))), 0, 4))) = v193
	if base.Ui32(v181) < base.Ui32(int32(255)) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	if v170 == int32(0) {
		v267 = v167
		goto L29
	} else {
		goto L45
	}
L45:
	;
	v174 = F___pthread_mutex_unlock(m, v136)
	mBase = m.M
	v327 = int32(1)
	goto L26
L46:
	;
	v201 = v186
	goto L48
L47:
	;
	v201 = int32(10)
	goto L48
L48:
	;
	v202 = v176 + v201
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 860, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 900, 4)))
	v207 = (v203 - v204) << (uint(int32(2)) % 32)
	if v207 < int32(-11) {
		v238 = v202
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v248 = int32(1)
	v249 = int32(2)
	v251 = v165 + int32(31) - v238
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 1464, 4)))
	if base.Ui32(v251) <= base.Ui32(int32(base.Ui32(v252*int32(3))>>(uint(v249)%32))) {
		goto L55
	} else {
		goto L56
	}
L50:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 64, 4)))
	v217 = v210 - int32(12)
	v218 = v202
	goto L51
L51:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v229 = v228 + v218
	if base.Ui32(v141) < base.Ui32(v229) {
		v238 = v218
		goto L49
	} else {
		goto L53
	}
L52:
	;
	v238 = v229
	goto L49
L53:
	;
	v232 = v217 + int32(4)
	if base.Ui32(v232) < base.Ui32(v210+v207) {
		v217 = v232
		v218 = v229
		goto L51
	} else {
		goto L54
	}
L54:
	;
	goto L52
L55:
	;
	v258 = v249
	goto L57
L56:
	;
	v258 = int32(0)
	goto L57
L57:
	;
	v259 = F_find_head(m, l0, v238, v258)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L34
	} else {
		goto L58
	}
L58:
	;
	if v259 != 0 {
		v301 = v248
		goto L27
	} else {
		goto L59
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 124, 4))) = v238
	v262 = F_write_rest_of_head(m, l0, v258, v251)
	mBase = m.M
	v263 = m.ExcPending
	if v263 != 0 {
		goto L34
	} else {
		goto L60
	}
L60:
	;
	if v262 == int32(0) {
		v277 = v258
		goto L28
	} else {
		goto L61
	}
L61:
	;
	v301 = v248
	goto L27
L62:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 852, 4)))
	if base.Ui32(v332) < base.Ui32(v330) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v334 = v330
	goto L65
L64:
	;
	v334 = v332
	goto L65
L65:
	;
	v338 = F_get_head_or_tail_page(m, l0, v328, v329, v334, int32(1), v17+int32(8))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L34
	} else {
		goto L66
	}
L66:
	;
	if v338 != 0 {
		goto L25
	} else {
		goto L67
	}
L67:
	;
	v340 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v342 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v340 | v342<<(uint(int64(8))%64)
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 1288, 4)))
	if v349 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v350 = m.T0[v349].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L34
	} else {
		goto L71
	}
L69:
	;
	v354 = v341
	goto L70
L70:
	;
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 21, 1))))
	v356 = int32(0)
	v362 = F_write_block_record(m, l0, int32(0), l1, v20, v20, base.B2i32(v355 != v356), v17+int32(8), int64(1), v356)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L34
	} else {
		goto L72
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v350
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v354 = v353
	goto L70
L72:
	;
	if v362 == int32(0) {
		goto L24
	} else {
		goto L73
	}
L73:
	;
	goto L25
L74:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 4)))
	if v373 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 1543, 1))))
	if v380 != 0 {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	goto L77
L77:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	if v480 != 0 {
		goto L101
	} else {
		goto L102
	}
L78:
	;
	goto L77
L79:
	;
	v382 = v379 + int32(1920)
	v383 = F___pthread_mutex_lock(m, v382)
	mBase = m.M
	goto L83
L80:
	;
	goto L81
L81:
	;
	goto L78
L82:
	;
	v468 = F___pthread_mutex_unlock(m, v382)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1056, 4))) = v463
	goto L81
L83:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 1872, 4)))
	v388 = v386 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 1872, 4))) = v388
	if v388 != 0 {
		v463 = int32(0)
		goto L82
	} else {
		goto L86
	}
L86:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 2056, 4)))
	if v391 != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 2052, 4)))
	v396 = v391 << (uint(int32(4)) % 32)
	goto L90
L88:
	;
	goto L89
L89:
	;
	v422 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 2056, 4))) = v422
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 1876, 4)))
	if v425 == v422 {
		v463 = v422
		goto L82
	} else {
		goto L93
	}
L90:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 1196, 4)))
	v402 = v396 + v392
	v403 = int32(16)
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402-v403)), 0, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402-int32(12))), 0, 4)))
	v410 = int64(0)
	F_pagecache_unlock_by_link(m, v401, v405, v408, int32(3), v410, v410, int32(0))
	mBase = m.M
	v415 = v396 - v403
	if v415 != 0 {
		v396 = v415
		goto L90
	} else {
		goto L92
	}
L91:
	;
	goto L89
L92:
	;
	goto L91
L93:
	;
	v430 = F_pthread_cond_broadcast(m, v379+int32(1948))
	mBase = m.M
	v463 = v422
	goto L82
L100:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 80, 8))) = int64(0)
	v519 = m.G1
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519+int32(368))), 0, 4)))
	goto L107
L101:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v486 = v480 << (uint(int32(4)) % 32)
	goto L104
L102:
	;
	goto L103
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4))) = int32(0)
	goto L100
L104:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 1196, 4)))
	v491 = v486 + v481
	v492 = int32(16)
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491-v492)), 0, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491-int32(12))), 0, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v500 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 80, 8)))
	v503 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491-int32(4))), 0, 1))))
	F_pagecache_unlock_by_link(m, v490, v494, v497, int32(3), v500, int64(0), v503)
	mBase = m.M
	v506 = v486 - v492
	if v506 != 0 {
		v486 = v506
		goto L104
	} else {
		goto L106
	}
L105:
	;
	goto L103
L106:
	;
	goto L105
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 0, 4))) = v372
	v529 = int64(-1)
	goto L23
}
func F__ma_writeinfo(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1460, 4)))
	if v4 != 0 {
		if l1 != 0 {
			v33 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1534, 1))) = uint8(v33)
		} else {
		}
		return int32(0)
	} else {
		v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 992, 1))))
		if v5 != 0 {
			if l1 != 0 {
				v33 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1534, 1))) = uint8(v33)
			} else {
			}
			return int32(0)
		} else {
			if l1 == int32(0) {
				return int32(0)
			} else {
				v10 = m.G1
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(368))), 0, 4)))
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 1396, 4)))
				v17 = F__ma_state_info_write_sub(m, v15, v3, int32(1))
				mBase = m.M
				v20 = m.ExcPending
				if v20 != 0 {
					return int32(0)
				} else {
					if v17 != 0 {
						v21 = m.G1
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(368))), 0, 4)))
						v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
						v26 = v25
					} else {
						v26 = v14
					}
					v27 = m.G1
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4))) = v26
					return v17
				}
			}
		}
	}
}
func F_ma_commit(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int64
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int64
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	v3 = m.G0
	v5 = v3 - int32(32)
	m.G0 = v5
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	if v7 == int64(0) {
		v11 = F_trnman_end_trn(m, l0, int32(0))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			v33 = v11
			m.G0 = v5 + int32(32)
			return v33
		}
	} else {
		v18 = int32(0)
		v23 = F_translog_write_record(m, v5+int32(24), int32(27), l0, v18, v18, int32(2), v5, v18, v18)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 8)))
			v26 = F_translog_flush(m, v25)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				v30 = F_trnman_end_trn(m, l0, int32(1))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					v33 = v23 | v26 | v30
					m.G0 = v5 + int32(32)
					return v33
				}
			}
		}
	}
}
func F_ma_crypt_index_pre_write_hook(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v15 int32
	_ = v15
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
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int64
	_ = v49
	var v53 int64
	_ = v53
	var v59 int32
	_ = v59
	var v61 int64
	_ = v61
	var v65 int64
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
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
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int64
	_ = v112
	var v113 int32
	_ = v113
	var v114 int64
	_ = v114
	var v115 int64
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v161 int32
	_ = v161
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1380, 4)))
	v22 = v19 + v21
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22-int32(2))), 0, 1))))
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22-int32(1))), 0, 1))))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1464, 4)))
	v31 = F_my_malloc(m, v29, int32(0))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		return int32(0)
	} else {
		if v31 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
			v161 = int32(1)
			m.G0 = v17 + int32(16)
			return v161
		} else {
			v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 992, 1))))
			if v42 == int32(0) {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v47 = int32(18999064)
				v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999064, 0, 8)))
				v53 = v49*int64(6364136223846793005) + int64(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999064, 0, 8))) = v53
				v59 = int32(18999064)
				v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999064, 0, 8)))
				v65 = v61*int64(6364136223846793005) + int64(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18999064, 0, 8))) = v65
				v69 = base.I32_wrap_i64(int64(base.Ui64(v65) >> (uint(int64(33)) % 64)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 3, 4))) = v69
				v73 = base.I32_wrap_i64(int64(base.Ui64(v53)>>(uint(int64(33))%64))) + v69>>(uint(int32(31))%32)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 2))) = uint16(v73)
				v76 = int32(base.Ui32(v73) >> (uint(int32(16)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 2, 1))) = uint8(v76)
			} else {
			}
			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1380, 4)))
			v88 = v85 + v87
			v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88-int32(2))), 0, 1))))
			v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88-int32(1))), 0, 1))))
			v98 = F_crc32_z(m, v84, v85, v91<<(uint(int32(8))%32)|v96)
			mBase = m.M
			v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 1464, 4)))
			v103 = int32(-3)
			if base.Ui32(v103) <= base.Ui32(v98) {
				v106 = v103
			} else {
				v106 = v98
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v99-int32(4))), 0, 4))) = v106
			v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v112 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(2))), 0, 1))))
			v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v114 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 3, 4))))
			v115 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 2))))
			v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1380, 4)))
			if v116 != 0 {
				base.MemoryCopy(m, v31, v109, v116)
			} else {
			}
			v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2132, 4)))
			v130 = F_ma_encrypt(m, v20, v118, v109+v116, v116+v31, v28|v25<<(uint(int32(8))%32)-v116, v113, v112<<(uint(int64(48))%64)|v115<<(uint(int64(32))%64)|v114, v17+int32(12))
			mBase = m.M
			v131 = m.ExcPending
			if v131 != 0 {
				return int32(0)
			} else {
				if v130 != 0 {
					F_my_free(m, v31)
					mBase = m.M
					v133 = m.ExcPending
					if v133 != 0 {
						return int32(0)
					} else {
						v161 = int32(1)
						m.G0 = v17 + int32(16)
						return v161
					}
				} else {
					v136 = int32(4)
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v29-v136)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v29-v136)), 0, 4))) = v141
					v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1380, 4)))
					v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v143-int32(8))), 0, 4))) = v147
					v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v149
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v31
					v161 = int32(0)
					m.G0 = v17 + int32(16)
					return v161
				}
			}
		}
	}
}
func F_ma_set_index_cond_func(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1192, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1188, 4))) = int32(929)
	v6 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1121, 1))) = uint8(v6)
	return
}
