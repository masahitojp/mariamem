package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN20fsp_binlog_page_fifo14flush_one_pageEyb(m *base.Module, l0 int32, l1 int64, l2 int32) {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int64
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int64
	_ = v74
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int64
	_ = v116
	var v125 int32
	_ = v125
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v161 int32
	_ = v161
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v210 int64
	_ = v210
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v262 int64
	_ = v262
	var v263 int32
	_ = v263
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v279 int64
	_ = v279
	var v280 int32
	_ = v280
	var v282 int64
	_ = v282
	var v289 int64
	_ = v289
	var v292 int64
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int64
	_ = v300
	var v306 int32
	_ = v306
	var v309 int64
	_ = v309
	var v312 int64
	_ = v312
	var v313 int64
	_ = v313
	var v317 int32
	_ = v317
	var v319 int64
	_ = v319
	var v320 int64
	_ = v320
	var v322 int64
	_ = v322
	var v327 int64
	_ = v327
	var v334 int64
	_ = v334
	var v335 int64
	_ = v335
	var v340 int64
	_ = v340
	var v347 int64
	_ = v347
	var v348 int64
	_ = v348
	var v353 int64
	_ = v353
	var v360 int64
	_ = v360
	var v361 int64
	_ = v361
	var v363 int32
	_ = v363
	var v367 int32
	_ = v367
	var v368 int64
	_ = v368
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v421 int32
	_ = v421
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v469 int32
	_ = v469
	var v474 int32
	_ = v474
	var v480 int32
	_ = v480
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v497 int32
	_ = v497
	var v498 int64
	_ = v498
	var v499 int32
	_ = v499
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v544 int32
	_ = v544
	var v549 int32
	_ = v549
	var v555 int32
	_ = v555
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v572 int32
	_ = v572
	var v573 int64
	_ = v573
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v585 int64
	_ = v585
	var v586 int32
	_ = v586
	var v588 int64
	_ = v588
	var v595 int64
	_ = v595
	var v598 int64
	_ = v598
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v606 int64
	_ = v606
	var v612 int32
	_ = v612
	var v615 int64
	_ = v615
	var v618 int64
	_ = v618
	var v619 int64
	_ = v619
	var v623 int32
	_ = v623
	var v625 int64
	_ = v625
	var v626 int64
	_ = v626
	var v628 int64
	_ = v628
	var v633 int64
	_ = v633
	var v640 int64
	_ = v640
	var v641 int64
	_ = v641
	var v646 int64
	_ = v646
	var v653 int64
	_ = v653
	var v654 int64
	_ = v654
	var v659 int64
	_ = v659
	var v666 int64
	_ = v666
	var v667 int64
	_ = v667
	var v669 int32
	_ = v669
	var v674 int64
	_ = v674
	var v683 int32
	_ = v683
	var v685 int64
	_ = v685
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v695 int32
	_ = v695
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v705 int32
	_ = v705
	var v708 int64
	_ = v708
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v725 int32
	_ = v725
	var v729 int32
	_ = v729
	var v756 int32
	_ = v756
	var v757 int64
	_ = v757
	var v759 int32
	_ = v759
	var v762 int64
	_ = v762
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v776 int32
	_ = v776
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v784 int32
	_ = v784
	var v789 int32
	_ = v789
	var v802 int64
	_ = v802
	var v805 int64
	_ = v805
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v826 int32
	_ = v826
	var v828 int32
	_ = v828
	var v832 int32
	_ = v832
	var v837 int64
	_ = v837
	var v838 int64
	_ = v838
	var v842 int32
	_ = v842
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v869 int32
	_ = v869
	var v872 int32
	_ = v872
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v879 int32
	_ = v879
	var v882 int32
	_ = v882
	var v886 int32
	_ = v886
	var v920 int32
	_ = v920
	v18 = m.G0
	v20 = v18 - int32(4016)
	m.G0 = v20
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	if base.Ui64(l1) < base.Ui64(v22) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8542852), int32(8704347), int32(182))
	mBase = m.M
	v920 = m.ExcPending
	if v920 != 0 {
		goto L54
	} else {
		goto L166
	}
L2:
	;
	m.G0 = v20 + int32(4016)
	return
L3:
	;
	if base.Ui64(v22+int64(1)) < base.Ui64(l1) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v27 = int32(28)
	v28 = l0 + v27
	v31 = base.I32_wrap_i64(l1) & int32(1)
	v36 = l0 + v31*v27 + int32(88)
	if l2 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v138 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v138)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 5, 1))))
	if v141 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L6:
	;
	goto L9
L7:
	;
	goto L8
L8:
	;
	goto L19
L9:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
	if v56 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	if v59 == int32(0) {
		goto L2
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v73 = F___pthread_cond_timedwait(m, v28, l0, int32(0))
	mBase = m.M
	goto L16
L14:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v63<<(uint(int32(2))%32))), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	if v68 == int32(0) {
		v125 = v67
		goto L5
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	v74 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	if base.Ui64(l1) < base.Ui64(v74) {
		goto L2
	} else {
		goto L17
	}
L17:
	;
	if base.Ui64(l1) <= base.Ui64(v74+int64(1)) {
		goto L9
	} else {
		goto L18
	}
L18:
	;
	goto L2
L19:
	;
	v96 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
	if v96 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L2
L21:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	if v99 == int32(0) {
		goto L2
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v115 = F___pthread_cond_timedwait(m, v28, l0, int32(0))
	mBase = m.M
	goto L26
L24:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+v103<<(uint(int32(2))%32))), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v108 == int32(0) {
		v125 = v107
		goto L5
	} else {
		goto L25
	}
L25:
	;
	v111 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 7, 1))) = uint8(v111)
	goto L23
L26:
	;
	v116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	if base.Ui64(l1) < base.Ui64(v116) {
		goto L2
	} else {
		goto L27
	}
L27:
	;
	if base.Ui64(l1) <= base.Ui64(v116+int64(1)) {
		goto L19
	} else {
		goto L28
	}
L28:
	;
	goto L20
L29:
	;
	v869 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v869)
	v872 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v872 == v869 {
		goto L157
	} else {
		goto L158
	}
L30:
	;
	if l2 == int32(0) {
		goto L29
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	v148 = v125 + int32(8)
	v151 = l0 + v31*int32(28)
	v161 = v141
	goto L36
L33:
	;
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 6, 1))))
	if v146 != 0 {
		goto L29
	} else {
		goto L34
	}
L34:
	;
	goto L32
L35:
	;
	if l1 == v802 {
		goto L145
	} else {
		goto L146
	}
L36:
	;
	v171 = v161 & int32(1)
	if v171 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8612280), int32(8704347), int32(411))
	mBase = m.M
	v789 = m.ExcPending
	if v789 != 0 {
		goto L54
	} else {
		goto L144
	}
L38:
	;
	v174 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 6, 1))) = uint8(v174)
	goto L40
L39:
	;
	goto L40
L40:
	;
	v176 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 7, 1))) = uint8(v176)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v176
	v181 = F___pthread_mutex_unlock(m, l0)
	mBase = m.M
	if v178 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v187 = v178
	goto L44
L42:
	;
	goto L43
L43:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 112, 4)))
	if v229 == int32(-1) {
		goto L51
	} else {
		goto L52
	}
L44:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4)))
	if v187 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L43
L46:
	;
	if v199 != 0 {
		v187 = v199
		goto L44
	} else {
		goto L50
	}
L47:
	;
	F_dlfree(m, v187)
	mBase = m.M
	goto L46
L48:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v203 == int32(0) {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v207 = F_malloc_usable_size(m, v187)
	mBase = m.M
	v210 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v207))
	goto L47
L50:
	;
	goto L45
L51:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = l1
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612236, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v234
	v240 = F_snprintf(m, v20+int32(16), int32(4000), int32(8708570), v20)
	mBase = m.M
	v241 = m.ExcPending
	if v241 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	v249 = v229
	goto L53
L53:
	;
	if int32(0) <= v249 {
		goto L58
	} else {
		goto L59
	}
L54:
	;
	return
L55:
	;
	v242 = int32(16)
	v246 = F_my_open(m, v20+v242, int32(335544320), v242)
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 112, 4))) = v246
	v249 = v246
	goto L53
L57:
	;
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	if v702 == v688 {
		goto L111
	} else {
		goto L112
	}
L58:
	;
	goto L61
L59:
	;
	goto L60
L60:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8820979), int32(8704347), int32(409))
	mBase = m.M
	v700 = m.ExcPending
	if v700 != 0 {
		goto L54
	} else {
		goto L110
	}
L61:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	v256 = v254 - int32(4)
	v262 = base.I64_extend_i32_u(int32(-1))
	v263 = v148 + v256
	v267 = (v125 + int32(23)) & int32(-16)
	if base.Ui32(v263) < base.Ui32(v267) {
		goto L66
	} else {
		goto L67
	}
L63:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v695 = m.ExcPending
	if v695 != 0 {
		goto L54
	} else {
		goto L109
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v148)), 0, 4))) = base.I32_wrap_i64(v674) ^ int32(-1)
	v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
	v685 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4))))
	v688 = F_my_pwrite(m, v249, v148, v683, base.I64_extend_i32_u(v140)<<(uint(v685)%64), int32(16))
	mBase = m.M
	v689 = m.ExcPending
	if v689 != 0 {
		goto L63
	} else {
		goto L108
	}
L65:
	;
	v371 = v263 - v367
	if int32(16) <= v371 {
		goto L83
	} else {
		goto L84
	}
L66:
	;
	v367 = v148
	v368 = v262
	goto L65
L67:
	;
	goto L68
L68:
	;
	if v148 == v267 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v367 = v148
	v368 = v262
	goto L65
L70:
	;
	goto L71
L71:
	;
	v270 = int32(0)
	v273 = (v270 - v148) & int32(3)
	if v273 == v270 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v148-v267) {
		v367 = v267
		v368 = v300
		goto L65
	} else {
		goto L79
	}
L73:
	;
	v297 = v148
	v300 = v262
	goto L72
L74:
	;
	goto L75
L75:
	;
	v276 = v148
	v279 = v262
	v280 = v273
	goto L76
L76:
	;
	v282 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 1))))
	v289 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v282^v279&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v292 = v289 ^ int64(base.Ui64(v279)>>(uint(int64(8))%64))
	v293 = int32(1)
	v294 = v276 + v293
	v296 = v280 - v293
	if v296 != 0 {
		v276 = v294
		v279 = v292
		v280 = v296
		goto L76
	} else {
		goto L78
	}
L77:
	;
	v297 = v294
	v300 = v292
	goto L72
L78:
	;
	goto L77
L79:
	;
	v306 = v297
	v309 = v300
	goto L80
L80:
	;
	v312 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))))
	v313 = int64(255)
	v317 = int32(2)
	v319 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v312^v309&v313)<<(uint(v317)%32))), 16320896, 4))))
	v320 = int64(8)
	v322 = v319 ^ int64(base.Ui64(v309)>>(uint(v320)%64))
	v327 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+int32(1))), 0, 1))))
	v334 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v327^v322&v313)<<(uint(v317)%32))), 16320896, 4))))
	v335 = int64(base.Ui64(v322)>>(uint(v320)%64)) ^ v334
	v340 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+v317)), 0, 1))))
	v347 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v340^v335&v313)<<(uint(v317)%32))), 16320896, 4))))
	v348 = int64(base.Ui64(v335)>>(uint(v320)%64)) ^ v347
	v353 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306+int32(3))), 0, 1))))
	v360 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v353^v348&v313)<<(uint(v317)%32))), 16320896, 4))))
	v361 = int64(base.Ui64(v348)>>(uint(v320)%64)) ^ v360
	v363 = v306 + int32(4)
	if v363 != v267 {
		v306 = v363
		v309 = v361
		goto L80
	} else {
		goto L82
	}
L81:
	;
	v367 = v267
	v368 = v361
	goto L65
L82:
	;
	goto L81
L83:
	;
	v376 = base.I32_wrap_i64(v368)
	v378 = v367
	v380 = v263 - v367
	goto L86
L84:
	;
	v497 = v367
	v498 = v368
	v499 = v371
	goto L85
L85:
	;
	if int32(8) <= v499 {
		goto L89
	} else {
		goto L90
	}
L86:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378+int32(12))), 0, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378+int32(8))), 0, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378+int32(4))), 0, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4)))
	v392 = v391 ^ v376
	v393 = int32(6)
	v395 = int32(1020)
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v392)>>(uint(v393)%32))&v395)), 16322944, 4)))
	v398 = int32(255)
	v400 = int32(2)
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392&v398<<(uint(v400)%32))), 16321920, 4)))
	v404 = int32(14)
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v392)>>(uint(v404)%32))&v395)), 16323968, 4)))
	v410 = int32(22)
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v392)>>(uint(v410)%32))&v395)), 16320896, 4)))
	v416 = v390 ^ (v397 ^ v402 ^ v408 ^ v414)
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v416)>>(uint(v393)%32))&v395)), 16322944, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416&v398<<(uint(v400)%32))), 16321920, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v416)>>(uint(v404)%32))&v395)), 16323968, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v416)>>(uint(v410)%32))&v395)), 16320896, 4)))
	v440 = v387 ^ (v421 ^ v426 ^ v432 ^ v438)
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v440)>>(uint(v393)%32))&v395)), 16322944, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440&v398<<(uint(v400)%32))), 16321920, 4)))
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v440)>>(uint(v404)%32))&v395)), 16323968, 4)))
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v440)>>(uint(v410)%32))&v395)), 16320896, 4)))
	v464 = v384 ^ (v445 ^ v450 ^ v456 ^ v462)
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v464)>>(uint(v393)%32))&v395)), 16322944, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464&v398<<(uint(v400)%32))), 16321920, 4)))
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v464)>>(uint(v404)%32))&v395)), 16323968, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v464)>>(uint(v410)%32))&v395)), 16320896, 4)))
	v487 = v469 ^ v474 ^ v480 ^ v486
	v488 = int32(16)
	v489 = v378 + v488
	v491 = v380 - v488
	if int32(15) < v491 {
		v376 = v487
		v378 = v489
		v380 = v491
		goto L86
	} else {
		goto L88
	}
L87:
	;
	v497 = v489
	v498 = base.I64_extend_i32_u(v487)
	v499 = v491
	goto L85
L88:
	;
	goto L87
L89:
	;
	v505 = base.I32_wrap_i64(v498)
	v507 = v497
	v509 = v263 - v497
	goto L92
L90:
	;
	v572 = v497
	v573 = v498
	goto L91
L91:
	;
	if v572 == v263 {
		v674 = v573
		goto L95
	} else {
		goto L96
	}
L92:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507+int32(4))), 0, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4)))
	v515 = v514 ^ v505
	v516 = int32(6)
	v518 = int32(1020)
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v515)>>(uint(v516)%32))&v518)), 16322944, 4)))
	v521 = int32(255)
	v523 = int32(2)
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515&v521<<(uint(v523)%32))), 16321920, 4)))
	v527 = int32(14)
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v515)>>(uint(v527)%32))&v518)), 16323968, 4)))
	v533 = int32(22)
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v515)>>(uint(v533)%32))&v518)), 16320896, 4)))
	v539 = v513 ^ (v520 ^ v525 ^ v531 ^ v537)
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v539)>>(uint(v516)%32))&v518)), 16322944, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539&v521<<(uint(v523)%32))), 16321920, 4)))
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v539)>>(uint(v527)%32))&v518)), 16323968, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v539)>>(uint(v533)%32))&v518)), 16320896, 4)))
	v562 = v544 ^ v549 ^ v555 ^ v561
	v563 = int32(8)
	v564 = v507 + v563
	v566 = v509 - v563
	if int32(7) < v566 {
		v505 = v562
		v507 = v564
		v509 = v566
		goto L92
	} else {
		goto L94
	}
L93:
	;
	v572 = v564
	v573 = base.I64_extend_i32_u(v562)
	goto L91
L94:
	;
	goto L93
L95:
	;
	goto L64
L96:
	;
	v579 = (v263 - v572) & int32(3)
	if v579 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	if base.Ui32(int32(-4)) < base.Ui32(v572-v263) {
		v674 = v606
		goto L95
	} else {
		goto L104
	}
L98:
	;
	v603 = v572
	v606 = v573
	goto L97
L99:
	;
	goto L100
L100:
	;
	v582 = v572
	v585 = v573
	v586 = v579
	goto L101
L101:
	;
	v588 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 0, 1))))
	v595 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v588^v585&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
	v598 = v595 ^ int64(base.Ui64(v585)>>(uint(int64(8))%64))
	v599 = int32(1)
	v600 = v582 + v599
	v602 = v586 - v599
	if v602 != 0 {
		v582 = v600
		v585 = v598
		v586 = v602
		goto L101
	} else {
		goto L103
	}
L102:
	;
	v603 = v600
	v606 = v598
	goto L97
L103:
	;
	goto L102
L104:
	;
	v612 = v603
	v615 = v606
	goto L105
L105:
	;
	v618 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 0, 1))))
	v619 = int64(255)
	v623 = int32(2)
	v625 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v618^v615&v619)<<(uint(v623)%32))), 16320896, 4))))
	v626 = int64(8)
	v628 = v625 ^ int64(base.Ui64(v615)>>(uint(v626)%64))
	v633 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612+int32(1))), 0, 1))))
	v640 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v633^v628&v619)<<(uint(v623)%32))), 16320896, 4))))
	v641 = int64(base.Ui64(v628)>>(uint(v626)%64)) ^ v640
	v646 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612+v623)), 0, 1))))
	v653 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v646^v641&v619)<<(uint(v623)%32))), 16320896, 4))))
	v654 = int64(base.Ui64(v641)>>(uint(v626)%64)) ^ v653
	v659 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612+int32(3))), 0, 1))))
	v666 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v659^v654&v619)<<(uint(v623)%32))), 16320896, 4))))
	v667 = int64(base.Ui64(v654)>>(uint(v626)%64)) ^ v666
	v669 = v612 + int32(4)
	if v669 != v263 {
		v612 = v669
		v615 = v667
		goto L105
	} else {
		goto L107
	}
L106:
	;
	v674 = v667
	goto L95
L107:
	;
	goto L106
L108:
	;
	goto L57
L109:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L110:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L111:
	;
	v704 = F___pthread_mutex_lock(m, l0)
	mBase = m.M
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	if v705 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	goto L113
L113:
	;
	goto L37
L114:
	;
	if v171 != 0 {
		goto L117
	} else {
		goto L118
	}
L115:
	;
	goto L116
L116:
	;
	v712 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v712)
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	if v715 == v712 {
		goto L122
	} else {
		goto L123
	}
L117:
	;
	v708 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	v802 = v708
	v805 = v708 + int64(1)
	goto L35
L118:
	;
	goto L119
L119:
	;
	v711 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 6, 1))))
	if v711 != 0 {
		goto L29
	} else {
		goto L120
	}
L120:
	;
	goto L116
L121:
	;
	goto L131
L122:
	;
	v719 = F___private_cond_signal(m, v28, int32(-1))
	mBase = m.M
	goto L121
L123:
	;
	goto L124
L124:
	;
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	if v720 != 0 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v722 = l0 + int32(36)
	goto L128
L126:
	;
	goto L127
L127:
	;
	goto L121
L128:
	;
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 4)))
	v729 = base.AtomicRmwCmpxchg32(m, v722, int32(0), v725, v725+int32(1))
	if v725 != v729 {
		goto L128
	} else {
		goto L130
	}
L129:
	;
	F___wasilibc_futex_wake_wasix(m, v722, int32(2147483647))
	mBase = m.M
	goto L127
L130:
	;
	goto L129
L131:
	;
	v756 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
	if v756 != 0 {
		goto L134
	} else {
		goto L135
	}
L132:
	;
	v782 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v782)
	if v171 != 0 {
		v802 = v757
		v805 = v762
		goto L35
	} else {
		goto L143
	}
L133:
	;
	goto L132
L134:
	;
	v781 = F___pthread_cond_timedwait(m, v28, l0, int32(0))
	mBase = m.M
	goto L142
L135:
	;
	v757 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	if base.Ui64(l1) < base.Ui64(v757) {
		goto L2
	} else {
		goto L136
	}
L136:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
	if v759 != v140 {
		goto L2
	} else {
		goto L137
	}
L137:
	;
	v762 = v757 + int64(1)
	if base.Ui64(v762) < base.Ui64(l1) {
		goto L2
	} else {
		goto L138
	}
L138:
	;
	v764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764+v765<<(uint(int32(2))%32))), 0, 4)))
	if v769 != v125 {
		goto L2
	} else {
		goto L139
	}
L139:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	if v771 == int32(0) {
		goto L133
	} else {
		goto L140
	}
L140:
	;
	if l2 == int32(0) {
		goto L134
	} else {
		goto L141
	}
L141:
	;
	v776 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 7, 1))) = uint8(v776)
	goto L134
L142:
	;
	goto L131
L143:
	;
	v784 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 5, 1))))
	v161 = v784
	goto L36
L144:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L145:
	;
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
	if v140 != v814 {
		goto L1
	} else {
		goto L149
	}
L146:
	;
	if l1 == v805 {
		goto L145
	} else {
		goto L147
	}
L147:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8819449), int32(8704347), int32(180))
	mBase = m.M
	v813 = m.ExcPending
	if v813 != 0 {
		goto L54
	} else {
		goto L148
	}
L148:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L149:
	;
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816+v817<<(uint(int32(2))%32))), 0, 4)))
	v822 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4))) = v140 + v822
	v826 = v817 + v822
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = v826
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 8, 4))) = v828 - v822
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	if v832 == v826 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4))) = int32(0)
	goto L152
L151:
	;
	goto L152
L152:
	;
	v837 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27612232, 0, 4))))
	v838 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))))
	if base.Ui64(v838<<(uint(int64(2))%64)) <= base.Ui64(v837) {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 0, 4))) = v842
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v821
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v845 + int32(1)
	goto L29
L154:
	;
	goto L155
L155:
	;
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v821)), 0, 4))) = v849
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4))) = v821
	goto L29
L156:
	;
	goto L2
L157:
	;
	v876 = F___private_cond_signal(m, v28, int32(-1))
	mBase = m.M
	goto L156
L158:
	;
	goto L159
L159:
	;
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 12, 4)))
	if v877 != 0 {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v879 = l0 + int32(36)
	goto L163
L161:
	;
	goto L162
L162:
	;
	goto L156
L163:
	;
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v879)), 0, 4)))
	v886 = base.AtomicRmwCmpxchg32(m, v879, int32(0), v882, v882+int32(1))
	if v882 != v886 {
		goto L163
	} else {
		goto L165
	}
L164:
	;
	F___wasilibc_futex_wake_wasix(m, v879, int32(2147483647))
	mBase = m.M
	goto L162
L165:
	;
	goto L164
L166:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
