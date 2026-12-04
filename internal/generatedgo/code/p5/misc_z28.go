package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z28dict_index_get_nth_field_posPK12dict_index_tS1_m(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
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
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v116 int32
	_ = v116
	var v125 int32
	_ = v125
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v10 = v7 + l2*int32(12)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(32))), 0, 4)))
	v15 = v13 & int32(1023)
	if l2 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	return v125
L2:
	;
	v125 = int32(-1)
	goto L1
L3:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 25, 1))))
	if v65&int32(16) != 0 {
		goto L18
	} else {
		goto L19
	}
L4:
	;
	if v15 == int32(0) {
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if v15 == int32(0) {
		goto L2
	} else {
		goto L17
	}
L7:
	;
	v21 = v10 + int32(8)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	if v23&int32(4096) == int32(0) {
		v63 = v21
		v64 = v22
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v30 = int32(0)
	v32 = v22
	goto L9
L9:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v28 == v36 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L2
L11:
	;
	v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(8))), 0, 2))))
	v42 = v40 & int32(4095)
	if v42 == int32(0) {
		v125 = v30
		goto L1
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v55 = v30 + int32(1)
	if v15 != v55 {
		v30 = v55
		v32 = v32 + int32(12)
		goto L9
	} else {
		goto L16
	}
L14:
	;
	v45 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 2))))
	if base.Ui32(v45&int32(4095)-int32(1)) < base.Ui32(v42) {
		v125 = v30
		goto L1
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	goto L10
L17:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v63 = v10 + int32(8)
	v64 = v61
	goto L3
L18:
	;
	if v15 == int32(1) {
		goto L2
	} else {
		goto L23
	}
L19:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	if v68 != v69 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v71 = int32(0)
	v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 8, 2))))
	v74 = v72 & int32(4095)
	if v74 == v71 {
		v125 = v71
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 2))))
	if base.Ui32(v77&int32(4095)-int32(1)) < base.Ui32(v74) {
		v125 = v71
		goto L1
	} else {
		goto L22
	}
L22:
	;
	goto L18
L23:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v91 = int32(1)
	v93 = v64 + int32(20)
	goto L24
L24:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93-int32(8))), 0, 4)))
	if v89 == v99 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L2
L26:
	;
	v101 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 2))))
	v103 = v101 & int32(4095)
	if v103 == int32(0) {
		v125 = v91
		goto L1
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v116 = v91 + int32(1)
	if v15 != v116 {
		v91 = v116
		v93 = v93 + int32(12)
		goto L24
	} else {
		goto L31
	}
L29:
	;
	v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 2))))
	if base.Ui32(v106&int32(4095)-int32(1)) < base.Ui32(v103) {
		v125 = v91
		goto L1
	} else {
		goto L30
	}
L30:
	;
	goto L28
L31:
	;
	goto L25
}
func F__Z28dict_stats_update_persistentP5trx_tP12dict_table_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int64
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int64
	_ = v104
	var v106 int32
	_ = v106
	var v110 int64
	_ = v110
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v143 int32
	_ = v143
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int64
	_ = v156
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v236 int64
	_ = v236
	var v241 int64
	_ = v241
	var v246 int64
	_ = v246
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int64
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v310 int64
	_ = v310
	var v312 int32
	_ = v312
	var v318 int64
	_ = v318
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v326 int64
	_ = v326
	var v328 int32
	_ = v328
	var v332 int64
	_ = v332
	var v334 int32
	_ = v334
	var v338 int64
	_ = v338
	var v340 int32
	_ = v340
	var v344 int64
	_ = v344
	var v351 int32
	_ = v351
	var v361 int32
	_ = v361
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v375 int64
	_ = v375
	var v377 int32
	_ = v377
	var v379 int64
	_ = v379
	var v381 int32
	_ = v381
	var v383 int64
	_ = v383
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v407 int64
	_ = v407
	var v409 int32
	_ = v409
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v458 int64
	_ = v458
	var v460 int32
	_ = v460
	var v464 int64
	_ = v464
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v487 int32
	_ = v487
	var v497 int32
	_ = v497
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v510 int64
	_ = v510
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v551 int32
	_ = v551
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v599 int64
	_ = v599
	var v602 int32
	_ = v602
	var v603 int64
	_ = v603
	var v605 int64
	_ = v605
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v645 int32
	_ = v645
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v670 int32
	_ = v670
	var v673 int64
	_ = v673
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v679 int64
	_ = v679
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v686 int32
	_ = v686
	var v692 int32
	_ = v692
	var v700 int32
	_ = v700
	var v711 int64
	_ = v711
	var v716 int64
	_ = v716
	var v721 int64
	_ = v721
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v757 int64
	_ = v757
	var v759 int32
	_ = v759
	var v765 int64
	_ = v765
	var v767 int32
	_ = v767
	var v771 int32
	_ = v771
	var v773 int64
	_ = v773
	var v775 int32
	_ = v775
	var v779 int64
	_ = v779
	var v781 int32
	_ = v781
	var v785 int64
	_ = v785
	var v787 int32
	_ = v787
	var v791 int64
	_ = v791
	var v798 int32
	_ = v798
	var v808 int32
	_ = v808
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v821 int32
	_ = v821
	var v822 int64
	_ = v822
	var v824 int32
	_ = v824
	var v826 int64
	_ = v826
	var v828 int32
	_ = v828
	var v830 int64
	_ = v830
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v877 int32
	_ = v877
	var v880 int32
	_ = v880
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v888 int32
	_ = v888
	var v898 int32
	_ = v898
	var v919 int32
	_ = v919
	var v924 int32
	_ = v924
	var v928 int32
	_ = v928
	var v936 int32
	_ = v936
	var v940 int32
	_ = v940
	var v944 int32
	_ = v944
	var v947 int64
	_ = v947
	var v952 int32
	_ = v952
	v14 = m.G0
	v16 = v14 - int32(48)
	m.G0 = v16
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621372, 0, 4)))
	goto L3
L1:
	;
	m.G0 = v16 + int32(48)
	return v952
L2:
	;
	if v928 == int32(0) {
		v952 = v924
		goto L1
	} else {
		goto L202
	}
L3:
	;
	v21 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(168), 8)))))
	if v21 == int64(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v924 = int32(9)
	v928 = v675
	goto L2
L5:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v919 = m.ExcPending
	if v919 != 0 {
		goto L200
	} else {
		goto L201
	}
L6:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	if v34 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	v25 = int32(0)
	v27 = F__ZN13rw_trx_hash_t4findEP5trx_tyb(m, int32(18672960), v25, v21, v25)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	if v27 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	F__Z22dict_stats_empty_tableP12dict_table_t(m, l1)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	v952 = int32(9)
	goto L1
L11:
	;
	goto L23
L12:
	;
	F__Z22dict_stats_empty_tableP12dict_table_t(m, l1)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L5
	} else {
		goto L22
	}
L13:
	;
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 37, 1))))
	if v37&int32(8) != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4)))
	if v40&int32(1024) != 0 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 16, 4)))
	if v43 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 49, 1))))
	if v44&int32(8) != 0 {
		goto L12
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	if v40&int32(15168) == int32(64) {
		goto L11
	} else {
		goto L21
	}
L19:
	;
	if v40&int32(15168) != int32(64) {
		goto L12
	} else {
		goto L20
	}
L20:
	;
	goto L11
L21:
	;
	goto L12
L22:
	;
	v952 = int32(37)
	goto L1
L23:
	;
	v61 = l1 + int32(280)
	v63 = int32(0)
	v67 = base.AtomicRmwCmpxchg32(m, v61, v63, v63, int32(2147483647))
	goto L27
L24:
	;
	if v67 != 0 {
		goto L30
	} else {
		goto L31
	}
L26:
	;
	goto L24
L27:
	;
	goto L29
L29:
	;
	goto L26
L30:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v61)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L5
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
	v76 = int32(base.Ui32(v74) >> (uint(int32(10)) % 32))
	v78 = v76 & int32(1023)
	if v78 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L32
L34:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 96, 8))) = int64(4294967297)
	goto L43
L35:
	;
	v81 = int32(0)
	if v78 != int32(1) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v89 = int32(8)
	v91 = v81
	goto L39
L37:
	;
	v143 = v81
	goto L38
L38:
	;
	v153 = v143 << (uint(int32(3)) % 32)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 84, 4)))
	v156 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153+v154)), 0, 8))) = v156
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 88, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158+v153)), 0, 8))) = int64(1)
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+v153)), 0, 8))) = v156
	goto L34
L39:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 84, 4)))
	v102 = int32(8)
	v104 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v89-v102)), 0, 8))) = v104
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 88, 4)))
	v110 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v89-v102)), 0, 8))) = v110
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112+v89-v102)), 0, 8))) = v104
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 84, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v89)), 0, 8))) = v104
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 88, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v89)), 0, 8))) = v110
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+v89)), 0, 8))) = v104
	v133 = v91 + int32(2)
	if v76&int32(1022) != v133 {
		v89 = v89 + int32(16)
		v91 = v133
		goto L39
	} else {
		goto L41
	}
L40:
	;
	if v74&int32(1024) == int32(0) {
		goto L34
	} else {
		goto L42
	}
L41:
	;
	goto L40
L42:
	;
	v143 = v133
	goto L38
L43:
	;
	goto L47
L44:
	;
	F__ZL24dict_stats_analyze_indexP5trx_tP12dict_index_tj(m, v16+int32(28), l0, v34, v19)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L5
	} else {
		goto L59
	}
L46:
	;
	goto L44
L47:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v192 = int32(1)
	v196 = v191 & int32(2147483647)
	if v196 != v192 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if v203 != 0 {
		goto L56
	} else {
		goto L57
	}
L49:
	;
	v199 = v191 - v192
	goto L51
L50:
	;
	v199 = int32(0)
	goto L51
L51:
	;
	if v196 != int32(2147483647) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v203 = v199
	goto L54
L53:
	;
	v203 = int32(0)
	goto L54
L54:
	;
	v205 = base.AtomicRmwCmpxchg32(m, v61, int32(0), v191, v203)
	if v205 != v191 {
		goto L47
	} else {
		goto L55
	}
L55:
	;
	goto L48
L56:
	;
	goto L46
L57:
	;
	v207 = int32(0)
	if base.B2i32(v190 == v207)&base.B2i32(v207 <= v191) != 0 {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	F___wasilibc_futex_wake_wasix(m, v61, v196)
	mBase = m.M
	goto L56
L59:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
	if v220 == v221 {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	if v257 != 0 {
		goto L78
	} else {
		goto L79
	}
L61:
	;
	F__Z22dict_stats_empty_tableP12dict_table_t(m, l1)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L5
	} else {
		goto L77
	}
L62:
	;
	v225 = v220
	goto L63
L63:
	;
	v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 8)))
	if v236 != int64(-1) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L70
L65:
	;
	goto L64
L66:
	;
	v241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(8))), 0, 8)))
	if v241 != int64(-1) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v246 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(16))), 0, 8)))
	if v246 != int64(-1) {
		goto L65
	} else {
		goto L68
	}
L68:
	;
	v250 = v225 + int32(24)
	if v221 != v250 {
		v225 = v250
		goto L63
	} else {
		goto L69
	}
L69:
	;
	goto L61
L70:
	;
	v253 = int32(0)
	v257 = base.AtomicRmwCmpxchg32(m, v61, v253, v253, int32(2147483647))
	goto L74
L73:
	;
	goto L60
L74:
	;
	goto L76
L76:
	;
	goto L73
L77:
	;
	v924 = int32(9)
	v928 = v220
	goto L2
L78:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v61)
	mBase = m.M
	v279 = m.ExcPending
	if v279 != 0 {
		goto L5
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v280 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 96, 8))) = v280
	v282 = v221 - v220
	v283 = int32(24)
	v284 = base.I32_div_s(v282, v283)
	v285 = int32(0)
	if v282 != v283 {
		goto L83
	} else {
		goto L84
	}
L81:
	;
	goto L80
L82:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 84, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 28, 4)))
	v407 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398+int32(base.Ui32(v399)>>(uint(int32(7))%32))&int32(8184)-int32(8))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 232, 8))) = v407
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 220, 4))) = v409
	v416 = v34
	v420 = v220
	goto L90
L83:
	;
	v295 = int32(8)
	v297 = v220
	v299 = v285
	goto L86
L84:
	;
	v361 = v285
	goto L85
L85:
	;
	v369 = v361 << (uint(int32(3)) % 32)
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 84, 4)))
	v374 = v220 + v361*int32(24)
	v375 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369+v370)), 0, 8))) = v375
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 88, 4)))
	v379 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377+v369)), 0, 8))) = v379
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
	v383 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381+v369)), 0, 8))) = v383
	goto L82
L86:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 84, 4)))
	v308 = int32(8)
	v310 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v295-v308)), 0, 8))) = v310
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 88, 4)))
	v318 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+v308)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312+v295-v308)), 0, 8))) = v318
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
	v324 = int32(16)
	v326 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+v324)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+v295-v308)), 0, 8))) = v326
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 84, 4)))
	v332 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+int32(24))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328+v295)), 0, 8))) = v332
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 88, 4)))
	v338 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+int32(32))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334+v295)), 0, 8))) = v338
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
	v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297+int32(40))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340+v295)), 0, 8))) = v344
	v351 = v299 + int32(2)
	if v284&int32(-2) != v351 {
		v295 = v295 + v324
		v297 = v297 + int32(48)
		v299 = v351
		goto L86
	} else {
		goto L88
	}
L87:
	;
	if v284&int32(1) == int32(0) {
		goto L82
	} else {
		goto L89
	}
L88:
	;
	goto L87
L89:
	;
	v361 = v351
	goto L85
L90:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 60, 4)))
	if v426 != 0 {
		goto L93
	} else {
		goto L94
	}
L91:
	;
	goto L183
L92:
	;
	F__ZL24dict_stats_analyze_indexP5trx_tP12dict_index_tj(m, v16+int32(8), l0, v426, v19)
	mBase = m.M
	v661 = m.ExcPending
	if v661 != 0 {
		goto L5
	} else {
		goto L147
	}
L93:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 24, 4)))
	if v427&int32(7168) != 0 {
		v416 = v426
		goto L90
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v592 = m.G0
	v594 = v592 - int32(16)
	m.G0 = v594
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 8, 8))) = int64(0)
	v599 = int64(1000000000)
	v602 = F___wasi_clock_time_get(m, int32(0), v599, v594+int32(8))
	mBase = m.M
	v603 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 8, 8)))
	v605 = base.I64_div_u_s(v603, v599)
	goto L128
L96:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 28, 4)))
	v432 = int32(base.Ui32(v430) >> (uint(int32(10)) % 32))
	v434 = v432 & int32(1023)
	if v434 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v435 = int32(0)
	if v434 != int32(1) {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	v536 = v427
	goto L99
L99:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 96, 8))) = int64(4294967297)
	if v536&int32(7168) != 0 {
		v416 = v426
		goto L90
	} else {
		goto L108
	}
L100:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 24, 4)))
	v536 = v533
	goto L99
L101:
	;
	v443 = int32(8)
	v445 = v435
	goto L104
L102:
	;
	v497 = v435
	goto L103
L103:
	;
	v507 = v497 << (uint(int32(3)) % 32)
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 84, 4)))
	v510 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507+v508)), 0, 8))) = v510
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 88, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512+v507)), 0, 8))) = int64(1)
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 92, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516+v507)), 0, 8))) = v510
	goto L100
L104:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 84, 4)))
	v456 = int32(8)
	v458 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+v443-v456)), 0, 8))) = v458
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 88, 4)))
	v464 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460+v443-v456)), 0, 8))) = v464
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 92, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466+v443-v456)), 0, 8))) = v458
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 84, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+v443)), 0, 8))) = v458
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 88, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476+v443)), 0, 8))) = v464
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 92, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480+v443)), 0, 8))) = v458
	v487 = v445 + int32(2)
	if v432&int32(1022) != v487 {
		v443 = v443 + int32(16)
		v445 = v487
		goto L104
	} else {
		goto L106
	}
L105:
	;
	if v430&int32(1024) == int32(0) {
		goto L100
	} else {
		goto L107
	}
L106:
	;
	goto L105
L107:
	;
	v497 = v487
	goto L103
L108:
	;
	v551 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 37, 1))))
	if v551&int32(18) != 0 {
		v416 = v426
		goto L90
	} else {
		goto L109
	}
L109:
	;
	goto L110
L110:
	;
	goto L114
L113:
	;
	goto L92
L114:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v565 = int32(1)
	v569 = v564 & int32(2147483647)
	if v569 != v565 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	if v576 != 0 {
		goto L123
	} else {
		goto L124
	}
L116:
	;
	v572 = v564 - v565
	goto L118
L117:
	;
	v572 = int32(0)
	goto L118
L118:
	;
	if v569 != int32(2147483647) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v576 = v572
	goto L121
L120:
	;
	v576 = int32(0)
	goto L121
L121:
	;
	v578 = base.AtomicRmwCmpxchg32(m, v61, int32(0), v564, v576)
	if v578 != v564 {
		goto L114
	} else {
		goto L122
	}
L122:
	;
	goto L115
L123:
	;
	goto L113
L124:
	;
	v580 = int32(0)
	if base.B2i32(v563 == v580)&base.B2i32(v580 <= v564) != 0 {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	F___wasilibc_futex_wake_wasix(m, v61, v569)
	mBase = m.M
	goto L123
L126:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 240, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 208, 8))) = v605
	v613 = int32(216)
	v614 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(216), 4)))))
	v616 = v614 | int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(216), 4))), uint32(v616))
	goto L130
L128:
	;
	goto L129
L129:
	;
	m.G0 = v594 + int32(16)
	goto L126
L130:
	;
	goto L134
L131:
	;
	v655 = F__ZL15dict_stats_saveP12dict_table_tjy(m, l1, v19, int64(0))
	mBase = m.M
	v656 = m.ExcPending
	if v656 != 0 {
		goto L5
	} else {
		goto L146
	}
L133:
	;
	goto L131
L134:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v630 = int32(1)
	v634 = v629 & int32(2147483647)
	if v634 != v630 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	if v641 != 0 {
		goto L143
	} else {
		goto L144
	}
L136:
	;
	v637 = v629 - v630
	goto L138
L137:
	;
	v637 = int32(0)
	goto L138
L138:
	;
	if v634 != int32(2147483647) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v641 = v637
	goto L141
L140:
	;
	v641 = int32(0)
	goto L141
L141:
	;
	v643 = base.AtomicRmwCmpxchg32(m, v61, int32(0), v629, v641)
	if v643 != v629 {
		goto L134
	} else {
		goto L142
	}
L142:
	;
	goto L135
L143:
	;
	goto L133
L144:
	;
	v645 = int32(0)
	if base.B2i32(v628 == v645)&base.B2i32(v645 <= v629) != 0 {
		goto L143
	} else {
		goto L145
	}
L145:
	;
	F___wasilibc_futex_wake_wasix(m, v61, v634)
	mBase = m.M
	goto L143
L146:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	v924 = v655
	v928 = v657
	goto L2
L147:
	;
	if v420 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	if v420 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L149:
	;
	goto L150
L150:
	;
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v675
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v677
	v679 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 8)))
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	goto L155
L151:
	;
	goto L150
L152:
	;
	F_dlfree(m, v420)
	mBase = m.M
	goto L151
L153:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v666 == int32(0) {
		goto L152
	} else {
		goto L154
	}
L154:
	;
	v670 = F_malloc_usable_size(m, v420)
	mBase = m.M
	v673 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v670))
	goto L152
L155:
	;
	v682 = int32(0)
	v686 = base.AtomicRmwCmpxchg32(m, v61, v682, v682, int32(2147483647))
	goto L159
L156:
	;
	if v686 != 0 {
		goto L162
	} else {
		goto L163
	}
L158:
	;
	goto L156
L159:
	;
	goto L161
L161:
	;
	goto L158
L162:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v61)
	mBase = m.M
	v692 = m.ExcPending
	if v692 != 0 {
		goto L5
	} else {
		goto L165
	}
L163:
	;
	goto L164
L164:
	;
	if v680 == v675 {
		goto L166
	} else {
		goto L167
	}
L165:
	;
	goto L164
L166:
	;
	goto L91
L167:
	;
	v700 = v675
	goto L168
L168:
	;
	v711 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 0, 8)))
	if v711 != int64(-1) {
		goto L170
	} else {
		goto L171
	}
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 100, 4))) = base.I32_wrap_i64(int64(base.Ui64(v679) >> (uint(int64(32)) % 64)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 96, 4))) = base.I32_wrap_i64(v679)
	v729 = v680 - v675
	v730 = int32(24)
	v731 = base.I32_div_s(v729, v730)
	v732 = int32(0)
	if v729 != v730 {
		goto L176
	} else {
		goto L177
	}
L170:
	;
	goto L169
L171:
	;
	v716 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700+int32(8))), 0, 8)))
	if v716 != int64(-1) {
		goto L170
	} else {
		goto L172
	}
L172:
	;
	v721 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700+int32(16))), 0, 8)))
	if v721 != int64(-1) {
		goto L170
	} else {
		goto L173
	}
L173:
	;
	v725 = v700 + int32(24)
	if v680 != v725 {
		v700 = v725
		goto L168
	} else {
		goto L174
	}
L174:
	;
	goto L166
L175:
	;
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4)))
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 224, 4))) = v845 + v846
	v416 = v426
	v420 = v675
	goto L90
L176:
	;
	v742 = int32(8)
	v744 = v675
	v746 = v732
	goto L179
L177:
	;
	v808 = v732
	goto L178
L178:
	;
	v816 = v808 << (uint(int32(3)) % 32)
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 84, 4)))
	v821 = v675 + v808*int32(24)
	v822 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816+v817)), 0, 8))) = v822
	v824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 88, 4)))
	v826 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824+v816)), 0, 8))) = v826
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 92, 4)))
	v830 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v828+v816)), 0, 8))) = v830
	goto L175
L179:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 84, 4)))
	v755 = int32(8)
	v757 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753+v742-v755)), 0, 8))) = v757
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 88, 4)))
	v765 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744+v755)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759+v742-v755)), 0, 8))) = v765
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 92, 4)))
	v771 = int32(16)
	v773 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744+v771)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v767+v742-v755)), 0, 8))) = v773
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 84, 4)))
	v779 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744+int32(24))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775+v742)), 0, 8))) = v779
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 88, 4)))
	v785 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744+int32(32))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v781+v742)), 0, 8))) = v785
	v787 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 92, 4)))
	v791 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744+int32(40))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787+v742)), 0, 8))) = v791
	v798 = v746 + int32(2)
	if v731&int32(-2) != v798 {
		v742 = v742 + v771
		v744 = v744 + int32(48)
		v746 = v798
		goto L179
	} else {
		goto L181
	}
L180:
	;
	if v731&int32(1) == int32(0) {
		goto L175
	} else {
		goto L182
	}
L181:
	;
	goto L180
L182:
	;
	v808 = v798
	goto L178
L183:
	;
	goto L187
L184:
	;
	F__Z22dict_stats_empty_tableP12dict_table_t(m, l1)
	mBase = m.M
	v898 = m.ExcPending
	if v898 != 0 {
		goto L5
	} else {
		goto L199
	}
L186:
	;
	goto L184
L187:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 4, 4)))
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4)))
	v873 = int32(1)
	v877 = v872 & int32(2147483647)
	if v877 != v873 {
		goto L189
	} else {
		goto L190
	}
L188:
	;
	if v884 != 0 {
		goto L196
	} else {
		goto L197
	}
L189:
	;
	v880 = v872 - v873
	goto L191
L190:
	;
	v880 = int32(0)
	goto L191
L191:
	;
	if v877 != int32(2147483647) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v884 = v880
	goto L194
L193:
	;
	v884 = int32(0)
	goto L194
L194:
	;
	v886 = base.AtomicRmwCmpxchg32(m, v61, int32(0), v872, v884)
	if v886 != v872 {
		goto L187
	} else {
		goto L195
	}
L195:
	;
	goto L188
L196:
	;
	goto L186
L197:
	;
	v888 = int32(0)
	if base.B2i32(v871 == v888)&base.B2i32(v888 <= v872) != 0 {
		goto L196
	} else {
		goto L198
	}
L198:
	;
	F___wasilibc_futex_wake_wasix(m, v61, v877)
	mBase = m.M
	goto L196
L199:
	;
	goto L4
L200:
	;
	return int32(0)
L201:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L202:
	;
	v936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	if v928 == int32(0) {
		goto L204
	} else {
		goto L205
	}
L203:
	;
	v952 = v924
	goto L1
L204:
	;
	F_dlfree(m, v928)
	mBase = m.M
	goto L203
L205:
	;
	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v940 == int32(0) {
		goto L204
	} else {
		goto L206
	}
L206:
	;
	v944 = F_malloc_usable_size(m, v928)
	mBase = m.M
	v947 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v944))
	goto L204
}
func F__Z28fill_show_explain_or_analyzeP3THDP10TABLE_LISTP4Itembb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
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
	var v21 int64
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v91 int32
	_ = v91
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v117 int64
	_ = v117
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v196, v196__h uint64
	_, _ = v196, v196__h
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int64
	_ = v270
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v290 int64
	_ = v290
	var v294 int64
	_ = v294
	var v298 int64
	_ = v298
	var v302 int64
	_ = v302
	var v306 int64
	_ = v306
	var v310 int64
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int64
	_ = v340
	var v341 int64
	_ = v341
	var v348 int64
	_ = v348
	var v353 int64
	_ = v353
	var v354 int64
	_ = v354
	var v355 int64
	_ = v355
	var v359 int64
	_ = v359
	var v361 int32
	_ = v361
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v494 int32
	_ = v494
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v635 int32
	_ = v635
	var v647 int32
	_ = v647
	var v648 int64
	_ = v648
	var v653 int32
	_ = v653
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v666 int32
	_ = v666
	var v672 int32
	_ = v672
	var v689 int32
	_ = v689
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	v3 = l2
	v4 = l3
	v5 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(112)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2668, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 132, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32) int64)(m, v18)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v14 + int32(112)
	return v708
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = int32(16837460)
	v692 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 1))))
	if v692 != int32(1) {
		v708 = v689
		goto L1
	} else {
		goto L182
	}
L3:
	;
	return int32(0)
L4:
	;
	v26 = int32(27402808)
	v29 = F___pthread_rwlock_tryrdlock(m, v26)
	mBase = m.M
	if v29 != int32(10) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v104 = int32(27402792)
	goto L31
L6:
	;
	goto L5
L7:
	;
	v34 = int32(-100)
	goto L8
L8:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	if v36 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v49 = F___pthread_rwlock_tryrdlock(m, v26)
	mBase = m.M
	if v49 != int32(10) {
		goto L6
	} else {
		goto L16
	}
L10:
	;
	goto L9
L11:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	if v39 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v40 = base.AtomicFence(m)
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	if v41 == int32(0) {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	if v44 != 0 {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	v45 = base.AtomicFence(m)
	v47 = v34 + int32(2)
	if v47 != 0 {
		v34 = v47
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
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	v56 = int32(2147483647)
	if v55&v56 != v56 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L6
L19:
	;
	v91 = F___pthread_rwlock_tryrdlock(m, v26)
	mBase = m.M
	if v91 == int32(10) {
		goto L17
	} else {
		goto L29
	}
L20:
	;
	goto L21
L21:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	v67 = base.AtomicRmwCmpxchg32(m, v26, int32(4), v63, v63+int32(1))
	if v63 != v67 {
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v69 = int32(-1)
	v71 = base.AtomicRmwCmpxchg32(m, v26, int32(0), v55, v69)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 8, 4)))
	v74 = F___timedwait(m, v26, v69)
	mBase = m.M
	goto L24
L23:
	;
	goto L22
L24:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	v82 = base.AtomicRmwCmpxchg32(m, v26, int32(4), v78, v78-int32(1))
	if v78 != v82 {
		goto L24
	} else {
		goto L26
	}
L25:
	;
	if v74 == int32(0) {
		goto L19
	} else {
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	if v74 != int32(27) {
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
	v124 = int32(27402808)
	goto L37
L31:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	if v108 == int32(27402796) {
		v122 = v5
		goto L30
	} else {
		goto L33
	}
L32:
	;
	v121 = F___pthread_mutex_lock(m, v108+int32(5244))
	mBase = m.M
	v122 = v108
	goto L30
L33:
	;
	if v108 == int32(0) {
		v122 = v5
		goto L30
	} else {
		goto L34
	}
L34:
	;
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108+int32(10312))), 0, 8)))
	if v21 != v117 {
		v104 = v108 + int32(8)
		goto L31
	} else {
		goto L35
	}
L35:
	;
	goto L32
L36:
	;
	if v122 != 0 {
		goto L51
	} else {
		goto L52
	}
L37:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	v136 = int32(1)
	v140 = v135 & int32(2147483647)
	if v140 != v136 {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	if v147 != 0 {
		goto L46
	} else {
		goto L47
	}
L39:
	;
	v143 = v135 - v136
	goto L41
L40:
	;
	v143 = int32(0)
	goto L41
L41:
	;
	if v140 != int32(2147483647) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v147 = v143
	goto L44
L43:
	;
	v147 = int32(0)
	goto L44
L44:
	;
	v149 = base.AtomicRmwCmpxchg32(m, v124, int32(0), v135, v147)
	if v149 != v135 {
		goto L37
	} else {
		goto L45
	}
L45:
	;
	goto L38
L46:
	;
	goto L36
L47:
	;
	v151 = int32(0)
	if base.B2i32(v134 == v151)&base.B2i32(v151 <= v135) != 0 {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	F___wasilibc_futex_wake_wasix(m, v124, v140)
	mBase = m.M
	goto L46
L49:
	;
	v689 = v507 & int32(1)
	goto L2
L50:
	;
	v708 = int32(1)
	goto L1
L51:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 1697, 1))))
	if v158&int32(1) != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	goto L53
L53:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = uint32(v21)
	F_my_error(m, int32(1094), int32(0), v14)
	mBase = m.M
	v672 = m.ExcPending
	if v672 != 0 {
		goto L3
	} else {
		goto L181
	}
L54:
	;
	if l0 == v122 {
		goto L65
	} else {
		goto L66
	}
L55:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 10348, 4)))
	if v162&int32(16) != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v165 = int32(0)
	goto L58
L57:
	;
	v165 = v162
	goto L58
L58:
	;
	if v165 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 7160, 4)))
	v169 = F__ZNK16Security_context17priv_user_matchesEPKS_(m, v168, v157)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L3
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = int32(8733181)
	F_my_error(m, int32(1227), int32(0), v14+int32(16))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L3
	} else {
		goto L64
	}
L62:
	;
	if v169 != 0 {
		goto L54
	} else {
		goto L63
	}
L63:
	;
	goto L61
L64:
	;
	v181 = F___pthread_mutex_unlock(m, v122+int32(5244))
	mBase = m.M
	goto L50
L65:
	;
	v186 = F___pthread_mutex_unlock(m, v122+int32(5244))
	mBase = m.M
	v188 = int32(0)
	F_my_error(m, int32(1933), v188, v188)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L3
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = int32(16837460)
	v196, v196__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v14, int32(52), v196, v196__h)
	v199 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 2))) = uint16(v199)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 1))) = uint8(v3)
	goto L69
L68:
	;
	goto L50
L69:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v204 = F_alloc_root(m, v202, int32(12))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	if v204 == int32(0) {
		v689 = int32(1)
		goto L2
	} else {
		goto L74
	}
L71:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L3
	} else {
		goto L73
	}
L72:
	;
	goto L70
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 4))) = v215
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = int32(16837336)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 4))) = v204
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 41, 1))) = uint8(v4)
	v223 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 42, 1))) = uint8(v223)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4))) = v122
	goto L75
L75:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414888, 0, 4)))
	v230 = int32(0)
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v227, v14+int32(76), v230, int32(8000), v230)
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v647 = int32(m.ExcTag)
	v648 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4))) = int32(16837460)
	v653 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 1))))
	if v653 == int32(1) {
		goto L173
	} else {
		goto L174
	}
L78:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v14 + int32(76)
	v241 = m.G0
	v243 = v241 - int32(112)
	m.G0 = v243
	v246 = v14 + int32(75)
	v247 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))) = uint8(v247)
	v250 = v122 + int32(10624)
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 4, 4)))
	if v251 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	m.G0 = v243 + int32(112)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v235
	v506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 42, 1))))
	v507 = v494 | v506
	if v507&int32(1) != 0 {
		goto L123
	} else {
		goto L124
	}
L80:
	;
	v252 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 96, 4))) = v252
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 44, 1))) = uint8(v252)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 40, 4))) = v14 + int32(28)
	v257 = int32(48)
	v258 = v243 + v257
	v265 = m.G0
	v267 = v265 - v257
	v269 = v267 + int32(8)
	v270 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 8))) = v270
	v273 = v267 + int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 8))) = v270
	v277 = v267 + int32(24)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 8))) = v270
	v281 = v267 + int32(32)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 8))) = v270
	v285 = v267 + int32(40)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 8))) = v270
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 8))) = v270
	v290 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 8))) = v290
	v294 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+int32(56))), 0, 8))) = v294
	v298 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+int32(64))), 0, 8))) = v298
	v302 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+int32(72))), 0, 8))) = v302
	v306 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+int32(80))), 0, 8))) = v306
	v310 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+int32(88))), 0, 8))) = v310
	goto L83
L81:
	;
	goto L82
L82:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v489 = F___pthread_mutex_unlock(m, v488)
	mBase = m.M
	v494 = int32(1)
	goto L79
L83:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4)))
	if v313 != 0 {
		goto L85
	} else {
		goto L86
	}
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 104, 4))) = v324
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 60, 4))) = v243 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 108, 4))) = int32(8575826)
	v334 = m.G0
	v335 = int32(16)
	v336 = v334 - v335
	m.G0 = v336
	v339 = F___clock_gettime(m, int32(0), v336)
	mBase = m.M
	v340 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 8)))
	v341 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 8, 4))))
	m.G0 = v336 + v335
	v348 = base.I64_div_u_s(v341, int64(1000))
	goto L88
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 100, 4))) = v313
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 64, 4))) = v243 + int32(40)
	v324 = v315
	goto L84
L86:
	;
	goto L87
L87:
	;
	v320 = v243 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4))) = v320
	v324 = v320
	goto L84
L88:
	;
	v353 = (v340*int64(1000000)+v348)*int64(1000) + int64(30000000000)
	v354 = int64(1000000000)
	v355 = base.I64_div_u_s(v353, v354)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 24, 8))) = v355
	v359 = v353 - v355*v354
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 32, 4))) = uint32(v359)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 16, 4)))
	m.T0[v369].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l0, v258, v361, int32(18549928), v243+int32(12), int32(8800898), int32(8705882), int32(150))
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L77
	} else {
		goto L89
	}
L89:
	;
	v376 = int32(0)
	goto L93
L90:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 20, 4)))
	m.T0[v436].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, v243+int32(12), int32(8800898), int32(8705882), int32(182))
	mBase = m.M
	v438 = m.ExcPending
	if v438 != 0 {
		goto L77
	} else {
		goto L106
	}
L91:
	;
	v406 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 44, 1))) = uint8(v406)
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4)))
	if v409 == v243+int32(40) {
		goto L100
	} else {
		goto L101
	}
L92:
	;
	if v384&int32(1) == int32(0) {
		goto L91
	} else {
		goto L99
	}
L93:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 44, 1))))
	if v376 == int32(73) {
		goto L92
	} else {
		goto L95
	}
L94:
	;
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 44, 1))))
	if v396 == int32(0) {
		goto L91
	} else {
		goto L98
	}
L95:
	;
	if v384&int32(1) != 0 {
		goto L92
	} else {
		goto L96
	}
L96:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 4)))
	v392 = F___pthread_cond_timedwait(m, v258, v389, v243+int32(24))
	mBase = m.M
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v393 == int32(0) {
		v376 = v392
		goto L93
	} else {
		goto L97
	}
L97:
	;
	goto L94
L98:
	;
	v428 = int32(0)
	goto L90
L99:
	;
	v428 = int32(0)
	goto L90
L100:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 60, 4)))
	if v413 != v243+int32(40) {
		goto L103
	} else {
		goto L104
	}
L101:
	;
	goto L102
L102:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 104, 4)))
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 60, 4))) = v422
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 64, 4))) = v424
	v426 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 1))) = uint8(v426)
	v428 = v406
	goto L90
L103:
	;
	v418 = v413
	goto L105
L104:
	;
	v418 = int32(0)
	goto L105
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 4))) = v418
	goto L102
L106:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4)))
	if v441 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v494 = v428
	goto L79
L108:
	;
	goto L107
L109:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 12, 4)))
	if v444 == int32(0) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v448 = v243 + int32(60)
	goto L111
L111:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4)))
	v456 = base.AtomicRmwCmpxchg32(m, v448, int32(0), v452, v452|int32(-2147483648))
	if v452 != v456 {
		goto L111
	} else {
		goto L113
	}
L112:
	;
	v459 = v243 + int32(56)
	goto L114
L113:
	;
	goto L112
L114:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	v467 = base.AtomicRmwCmpxchg32(m, v459, int32(0), v463, v463+int32(1))
	if v463 != v467 {
		goto L114
	} else {
		goto L116
	}
L115:
	;
	v469 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v459, v469)
	mBase = m.M
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4)))
	if v471&v469 == int32(0) {
		goto L108
	} else {
		goto L117
	}
L116:
	;
	goto L115
L117:
	;
	v477 = v471
	goto L118
L118:
	;
	F___wait(m, v448, int32(0), v477)
	mBase = m.M
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 4)))
	if v481&int32(2147483647) != 0 {
		v477 = v481
		goto L118
	} else {
		goto L120
	}
L119:
	;
	goto L108
L120:
	;
	goto L119
L121:
	;
	F_free_root(m, v14+int32(76), int32(0))
	mBase = m.M
	v635 = m.ExcPending
	if v635 != 0 {
		goto L77
	} else {
		goto L172
	}
L122:
	;
	v622 = int32(0)
	F_my_error(m, int32(1933), v622, v622)
	mBase = m.M
	v625 = m.ExcPending
	if v625 != 0 {
		goto L77
	} else {
		goto L171
	}
L123:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v510 != 0 {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	goto L125
L125:
	;
	v566 = v14 + int32(52)
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4)))
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4)))
	v569 = int32(16)
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568+v569)), 0, 4)))
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406128, 0, 4)))
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573+v569)), 0, 4)))
	if v571 != v576 {
		goto L155
	} else {
		goto L156
	}
L126:
	;
	v512 = l0 + int32(5244)
	v513 = F___pthread_mutex_lock(m, v512)
	mBase = m.M
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v515 != 0 {
		goto L130
	} else {
		goto L131
	}
L127:
	;
	goto L128
L128:
	;
	v557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 75, 1))))
	if v557 != int32(1) {
		goto L122
	} else {
		goto L151
	}
L129:
	;
	if v532 != 0 {
		goto L143
	} else {
		goto L144
	}
L130:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 4)))
	v532 = v516
	goto L129
L131:
	;
	goto L132
L132:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	switch v518 - int32(4) {
	case 0, 1:
		goto L139
	default:
		goto L134
	case 4, 5:
		goto L138
	case 6:
		goto L136
	case 8, 9, 10, 11:
		v530 = int32(1927)
		goto L133
	case 12, 13:
		goto L137
	case 14, 15:
		goto L135
	}
L133:
	;
	v532 = v530
	goto L129
L134:
	;
	v530 = int32(0)
	goto L133
L135:
	;
	v532 = int32(1159)
	goto L129
L136:
	;
	v532 = int32(4052)
	goto L129
L137:
	;
	v532 = int32(1053)
	goto L129
L138:
	;
	v524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v524 != 0 {
		goto L140
	} else {
		goto L141
	}
L139:
	;
	v532 = int32(1317)
	goto L129
L140:
	;
	v525 = int32(4192)
	goto L142
L141:
	;
	v525 = int32(1969)
	goto L142
L142:
	;
	v532 = v525
	goto L129
L143:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v533 != 0 {
		goto L147
	} else {
		goto L148
	}
L144:
	;
	goto L145
L145:
	;
	v556 = F___pthread_mutex_unlock(m, v512)
	mBase = m.M
	goto L121
L146:
	;
	F_my_message(m, v532, v551, int32(0))
	mBase = m.M
	v554 = m.ExcPending
	if v554 != 0 {
		goto L77
	} else {
		goto L150
	}
L147:
	;
	v551 = v533 + int32(4)
	goto L146
L148:
	;
	goto L149
L149:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v537 = int32(1000)
	v540 = base.I32_div_s(v532-v537, v537)
	v541 = int32(2)
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536+v540<<(uint(v541)%32))), 0, 4)))
	v546 = base.I32_rem_s(v532, v537)
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544+v546<<(uint(v541)%32))), 0, 4)))
	v551 = v550
	goto L146
L150:
	;
	goto L145
L151:
	;
	v561 = int32(0)
	F_my_error(m, int32(1205), v561, v561)
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L77
	} else {
		goto L152
	}
L152:
	;
	goto L121
L153:
	;
	v689 = int32(1)
	goto L2
L154:
	;
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, l0, int32(0), int32(1003), v614)
	mBase = m.M
	v619 = m.ExcPending
	if v619 != 0 {
		goto L77
	} else {
		goto L170
	}
L155:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 88, 4)))
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 84, 4)))
	v581 = base.I32_div_u_s(v567*v578, v580)
	v584 = F_alloc_root(m, v235, v581+int32(2))
	mBase = m.M
	v585 = m.ExcPending
	if v585 != 0 {
		goto L77
	} else {
		goto L158
	}
L156:
	;
	goto L157
L157:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	if v600 != 0 {
		goto L164
	} else {
		goto L165
	}
L158:
	;
	if v584 == int32(0) {
		goto L153
	} else {
		goto L159
	}
L159:
	;
	v590 = F__ZN13Binary_string5c_ptrEv(m, v566)
	mBase = m.M
	v591 = m.ExcPending
	if v591 != 0 {
		goto L77
	} else {
		goto L160
	}
L160:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4)))
	v595 = F_my_convert(m, v584, v581+int32(1), v573, v590, v592, v568, v14+int32(24))
	mBase = m.M
	v596 = m.ExcPending
	if v596 != 0 {
		goto L77
	} else {
		goto L161
	}
L161:
	;
	v598 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595+v584)), 0, 1))) = uint8(v598)
	v614 = v584
	goto L154
L162:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	v614 = v613
	goto L154
L163:
	;
	v610 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608+v567)), 0, 1))) = uint8(v610)
	goto L162
L164:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
	if base.Ui32(v567) < base.Ui32(v601) {
		v608 = v600
		goto L163
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	v605 = F__ZN13Binary_string11realloc_rawEm(m, v566, v567+int32(1))
	mBase = m.M
	v606 = m.ExcPending
	if v606 != 0 {
		goto L77
	} else {
		goto L168
	}
L167:
	;
	goto L166
L168:
	;
	if v605 != 0 {
		goto L162
	} else {
		goto L169
	}
L169:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	v608 = v607
	goto L163
L170:
	;
	goto L121
L171:
	;
	goto L121
L172:
	;
	goto L49
L173:
	;
	v656 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 1))) = uint8(v656)
	goto L176
L174:
	;
	goto L175
L175:
	;
	{
		m.ExcTag = uint32(v647)
		m.ExcVals[0] = uint64(v648)
		m.ExcPending = 1
	}
	goto L3
L176:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	F_my_free(m, v658)
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L178
	} else {
		goto L179
	}
L177:
	;
	goto L175
L178:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L3
	} else {
		goto L180
	}
L179:
	;
	goto L177
L180:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L181:
	;
	goto L50
L182:
	;
	v695 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 68, 1))) = uint8(v695)
	goto L183
L183:
	;
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
	F_my_free(m, v697)
	mBase = m.M
	v699 = m.ExcPending
	if v699 != 0 {
		goto L185
	} else {
		goto L186
	}
L184:
	;
	v708 = v689
	goto L1
L185:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v705 = m.ExcPending
	if v705 != 0 {
		goto L3
	} else {
		goto L187
	}
L186:
	;
	goto L184
L187:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z28make_truncated_value_warningP3THDN21Sql_state_errno_level18enum_warning_levelEPK7ErrConv25enum_mysql_timestamp_typePKcS8_S8_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	m.T0[v12].(func(*base.Module, int32, int32))(m, v7+int32(8), l1)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return
	} else {
		if l2 == int32(2) {
			v21 = int32(8635969)
		} else {
			v21 = int32(8634795)
		}
		if l2 != 0 {
			v23 = v21
		} else {
			v23 = int32(8623537)
		}
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
		v25 = int32(0)
		F__ZN3THD37push_warning_wrong_or_truncated_valueEN21Sql_state_errno_level18enum_warning_levelEbPKcS3_S3_S3_S3_(m, l0, int32(base.Ui32(l2)>>(uint(int32(31))%32)), v23, v24, v25, v25, v25)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return
		} else {
			m.G0 = v7 + int32(16)
			return
		}
	}
}
func F__Z28my_datetime_packed_to_binaryxPhj(m *base.Module, l0 int64, l1 int32, l2 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h uint64
	_, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int64
	_ = v7
	var v13 int32
	_ = v13
	var v34 int32
	_ = v34
	var v48 int64
	_ = v48
	var v50 int64
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v62 int64
	_ = v62
	var v65 int32
	_ = v65
	var v68 int64
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	v5 = int32(0)
	v7 = l0 >> (uint(int64(24)) % 64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v7)
	v13 = base.I32_wrap_i64(v7)
	__sv5, __sv5__h = base.Simd_p_i8x16_splat(base.I32_wrap_i64(int64(base.Ui64(v7) >> (uint(int64(32)) % 64))))
	__sv4, __sv4__h = base.Simd_p_i8x16_replace_lane(__sv5, __sv5__h, int32(1), int32(base.Ui32(v13)>>(uint(int32(24))%32)))
	__sv3, __sv3__h = base.Simd_p_i8x16_replace_lane(__sv4, __sv4__h, int32(2), int32(base.Ui32(v13)>>(uint(int32(16))%32)))
	__sv2, __sv2__h = base.Simd_p_i8x16_replace_lane(__sv3, __sv3__h, int32(3), int32(base.Ui32(v13)>>(uint(int32(8))%32)))
	__sv1, __sv1__h = base.Simd_p_v128_xor(__sv2, __sv2__h, 0x80, 0x0)
	base.Simd_p_v128_store32_lane(m, l1, v5, v5, __sv1, __sv1__h)
	if base.Ui32(int32(6)) < base.Ui32(l2) {
		return
	} else {
		v34 = int32(1) << (uint(l2) % 32)
		if v34&int32(6) == int32(0) {
			if v34&int32(24) != 0 {
				v68 = base.I64_rem_s(l0, int64(16777216))
				v71 = base.I32_div_s(base.I32_wrap_i64(v68), int32(100))
				v72 = int32(8)
				v78 = v71<<(uint(v72)%32) | int32(base.Ui32(v71&int32(65280))>>(uint(v72)%32))
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 2))) = uint16(v78)
				return
			} else {
				if int32(1)<<(uint(l2)%32)&int32(96) == int32(0) {
					return
				} else {
					v48 = base.I64_rem_s(l0, int64(16777216))
					v50 = int64(base.Ui64(v48) >> (uint(int64(16)) % 64))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))) = uint8(v50)
					v52 = base.I32_wrap_i64(v48)
					v53 = int32(8)
					v59 = v52<<(uint(v53)%32) | int32(base.Ui32(v52&int32(65280))>>(uint(v53)%32))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 2))) = uint16(v59)
					return
				}
			}
		} else {
			v62 = base.I64_rem_s(l0, int64(16777216))
			v65 = base.I32_div_s(base.I32_wrap_i64(v62), int32(10000))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))) = uint8(v65)
			return
		}
	}
}
func F__Z28row_mysql_store_true_var_lenPhmm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v17 int32
	_ = v17
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	v2 = l1
	switch l2 - int32(1) {
	case 0:
		if base.Ui32(int32(256)) <= base.Ui32(v2) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8812468), int32(8704083), int32(128))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v2)
			return l0 + l2
		}
	case 1:
		if base.Ui32(int32(65536)) <= base.Ui32(v2) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8812497), int32(8704083), int32(120))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))) = uint16(v2)
			return l0 + l2
		}
	default:
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8820553), int32(8704083), int32(127))
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
