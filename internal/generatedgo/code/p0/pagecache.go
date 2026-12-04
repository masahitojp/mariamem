package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_flush_pagecache_blocks_with_filter(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v230 int32
	_ = v230
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v360 int32
	_ = v360
	var v361 int64
	_ = v361
	var v362 int64
	_ = v362
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v411 int32
	_ = v411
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
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v533 int32
	_ = v533
	var v538 int32
	_ = v538
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v578 int32
	_ = v578
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v609 int32
	_ = v609
	var v615 int32
	_ = v615
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v642 int32
	_ = v642
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v692 int32
	_ = v692
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v711 int32
	_ = v711
	var v724 int32
	_ = v724
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
	var v762 int32
	_ = v762
	var v767 int32
	_ = v767
	var v770 int32
	_ = v770
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v791 int32
	_ = v791
	var v797 int32
	_ = v797
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v804 int32
	_ = v804
	var v807 int32
	_ = v807
	var v812 int32
	_ = v812
	var v816 int32
	_ = v816
	var v817 int32
	_ = v817
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v824 int32
	_ = v824
	var v828 int32
	_ = v828
	var v831 int32
	_ = v831
	var v835 int32
	_ = v835
	var v839 int32
	_ = v839
	var v842 int32
	_ = v842
	var v846 int32
	_ = v846
	var v848 int32
	_ = v848
	var v850 int32
	_ = v850
	var v852 int32
	_ = v852
	var v854 int32
	_ = v854
	var v856 int32
	_ = v856
	var v861 int32
	_ = v861
	var v864 int32
	_ = v864
	var v869 int32
	_ = v869
	var v874 int32
	_ = v874
	var v883 int32
	_ = v883
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v917 int32
	_ = v917
	var v922 int32
	_ = v922
	var v923 int32
	_ = v923
	var v925 int32
	_ = v925
	var v931 int32
	_ = v931
	var v932 int32
	_ = v932
	var v942 int32
	_ = v942
	var v947 int32
	_ = v947
	var v950 int32
	_ = v950
	var v961 int32
	_ = v961
	var v972 int32
	_ = v972
	var v974 int32
	_ = v974
	var v976 int32
	_ = v976
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v983 int32
	_ = v983
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v993 int32
	_ = v993
	var v997 int32
	_ = v997
	var v1008 int32
	_ = v1008
	v6 = int32(0)
	v21 = m.G0
	v23 = v21 - int32(8032)
	m.G0 = v23
	v26 = l0 + int32(108)
	v27 = F___pthread_mutex_lock(m, v26)
	mBase = m.M
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v28 + int32(1)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v32 <= v6 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	v972 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v974 = v972 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v974
	if v974 != 0 {
		goto L234
	} else {
		goto L235
	}
L3:
	;
	v961 = v6
	goto L2
L4:
	;
	goto L5
L5:
	;
	if l2&int32(-5) == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 19001236, 0, 1))))
	if v40 != 0 {
		v961 = v6
		goto L2
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v41 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4))) = v41
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 1))) = uint8(v41)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v41
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 12, 4))) = v49
	v52 = l0 + int32(244)
	v54 = l1 + int32(8)
	v56 = F_my_hash_search(m, v52, v54, int32(4))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L8
L10:
	;
	return int32(0)
L11:
	;
	if v56 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	if l2 == int32(4) {
		v961 = v6
		goto L2
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v148 = F_my_hash_insert(m, v52, v23+int32(12))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L10
	} else {
		goto L29
	}
L15:
	;
	v67 = v56
	goto L16
L16:
	;
	v83 = v67 + int32(4)
	v84 = m.G1
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+int32(368))), 0, 4)))
	goto L18
L17:
	;
	goto L14
L18:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4)))
	if v89 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L23
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 84, 4))) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v87
	goto L19
L21:
	;
	goto L22
L22:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 84, 4))) = v94
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 84, 4))) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = v87
	goto L19
L23:
	;
	v121 = F___pthread_cond_timedwait(m, v87+int32(4), v26, int32(0))
	mBase = m.M
	goto L25
L24:
	;
	v124 = F_my_hash_search(m, v52, v54, int32(4))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L10
	} else {
		goto L27
	}
L25:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 84, 4)))
	if v122 != 0 {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	if v124 != 0 {
		v67 = v124
		goto L16
	} else {
		goto L28
	}
L28:
	;
	goto L17
L29:
	;
	if v148 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	goto L33
L31:
	;
	goto L32
L32:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v218 = v23 + int32(32)
	if l2 == int32(2) {
		goto L43
	} else {
		goto L44
	}
L33:
	;
	v170 = F___pthread_mutex_unlock(m, v26)
	mBase = m.M
	v171 = m.G1
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171+int32(368))), 0, 4)))
	goto L35
L34:
	;
	goto L32
L35:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 136, 4)))
	if v175 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v961 = int32(1)
	goto L2
L37:
	;
	goto L38
L38:
	;
	v179 = m.G0
	v180 = int32(16)
	v181 = v179 - v180
	m.G0 = v181
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 8, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 8))) = base.I64_extend_i32_u(int32(10))
	v187 = F_clock_nanosleep(m, v181)
	mBase = m.M
	m.G0 = v181 + v180
	goto L39
L39:
	;
	v191 = F___pthread_mutex_lock(m, v26)
	mBase = m.M
	v194 = F_my_hash_insert(m, v52, v23+int32(12))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L10
	} else {
		goto L40
	}
L40:
	;
	if v194 != 0 {
		goto L33
	} else {
		goto L41
	}
L41:
	;
	goto L34
L42:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295+(v296-int32(1))&v282<<(uint(int32(2))%32))), 0, 4)))
	if v303 == int32(0) {
		v598 = v6
		v600 = v6
		goto L60
	} else {
		goto L61
	}
L43:
	;
	v280 = int32(0)
	v282 = v216
	v285 = v218
	goto L42
L44:
	;
	goto L45
L45:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+(v223-int32(1))&v216<<(uint(int32(2))%32))), 0, 4)))
	if v230 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v280 = int32(1)
	v282 = v216
	v285 = v218
	goto L42
L47:
	;
	goto L48
L48:
	;
	v240 = v230
	v243 = int32(0)
	goto L49
L49:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 20, 4)))
	v258 = v243 + base.B2i32(v256 == v216)
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 8, 4)))
	if v259 != 0 {
		v240 = v259
		v243 = v258
		goto L49
	} else {
		goto L51
	}
L50:
	;
	v261 = v258 + int32(1)
	if base.Ui32(v261) < base.Ui32(int32(2001)) {
		v280 = v261
		v282 = v216
		v285 = v218
		goto L42
	} else {
		goto L52
	}
L51:
	;
	goto L50
L52:
	;
	v268 = F_my_malloc(m, v261<<(uint(int32(2))%32), int32(0))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L10
	} else {
		goto L53
	}
L53:
	;
	if v268 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v270 = v261
	goto L56
L55:
	;
	v270 = int32(2000)
	goto L56
L56:
	;
	if v268 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v273 = v268
	goto L59
L58:
	;
	v273 = v23 + int32(32)
	goto L59
L59:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v280 = v270
	v282 = v274
	v285 = v273
	goto L42
L60:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
	if v609 != 0 {
		goto L145
	} else {
		goto L146
	}
L61:
	;
	v306 = int32(2)
	v308 = v285 + v280<<(uint(v306)%32)
	v319 = v303
	v320 = v6
	v322 = v6
	goto L62
L62:
	;
	v339 = v319
	v345 = v285
	goto L64
L63:
	;
	if v285 == v578 {
		v598 = v320
		v600 = v322
		goto L60
	} else {
		goto L140
	}
L64:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 8, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 16, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 20, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	if v353 != v354 {
		v574 = v345
		goto L67
	} else {
		goto L68
	}
L65:
	;
	goto L63
L66:
	;
	goto L65
L67:
	;
	if v351 != 0 {
		v339 = v351
		v345 = v574
		goto L64
	} else {
		goto L139
	}
L68:
	;
	if l3 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v372 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 72, 2))))
	if v372&int32(4) == int32(0) {
		goto L77
	} else {
		goto L78
	}
L70:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 80, 4)))
	v361 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 56, 8)))
	v362 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 88, 8)))
	v363 = m.T0[l3].(func(*base.Module, int32, int64, int64, int32) int32)(m, v360, v361, v362, l4)
	mBase = m.M
	if v363 == int32(2) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v366 = int32(26)
	goto L73
L72:
	;
	v366 = int32(0)
	goto L73
L73:
	;
	if v363 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v368 = v366
	goto L76
L75:
	;
	v368 = int32(28)
	goto L76
L76:
	;
	switch v368 - int32(1) {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26:
		goto L1
	case 25:
		v578 = v345
		goto L66
	case 27:
		v574 = v345
		goto L67
	default:
		goto L69
	}
L77:
	;
	v378 = v372 | int32(16)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 72, 2))) = uint16(v378)
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 52, 4)))
	if v380 != 0 {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	goto L79
L79:
	;
	if l2 == int32(4) {
		v574 = v345
		goto L67
	} else {
		goto L132
	}
L80:
	;
	v403 = v380
	goto L82
L81:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	if v339 == v381 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 52, 4))) = v403 + int32(1)
	if base.B2i32(l2 == v306) == int32(0) {
		goto L91
	} else {
		goto L92
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4))) = int32(0)
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 52, 4)))
	v403 = v400
	goto L82
L84:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L83
L85:
	;
	goto L86
L86:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 4, 4))) = v385
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 4))) = v387
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v339 == v389 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v391
	goto L89
L88:
	;
	goto L89
L89:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v393 != v339 {
		goto L83
	} else {
		goto L90
	}
L90:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v395
	goto L83
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v345)), 0, 4))) = v339
	v411 = v345 + int32(4)
	if v411 != v308 {
		v574 = v411
		goto L67
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v431 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = v430 - v431
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = v434 - v431
	v442 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 72, 2))))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 16, 4)))
	if v443 != 0 {
		goto L103
	} else {
		goto L104
	}
L94:
	;
	v415 = F_flush_cached_blocks_2(m, l0, l1, v285, v308, l2, v23+int32(28))
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L10
	} else {
		goto L95
	}
L95:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	v418 = v415 | v320
	if v418 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v419 = v417
	goto L98
L97:
	;
	v419 = v322
	goto L98
L98:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420+v421&(v422-int32(1))<<(uint(int32(2))%32))), 0, 4)))
	if v429 != 0 {
		v319 = v429
		v320 = v418
		v322 = v419
		goto L62
	} else {
		goto L99
	}
L99:
	;
	v598 = v418
	v600 = v419
	goto L60
L100:
	;
	v574 = v345
	goto L67
L101:
	;
	goto L100
L102:
	;
	F_wqueue_release_queue(m, v339+int32(44))
	mBase = m.M
	goto L101
L103:
	;
	v445 = v442 | int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 72, 2))) = uint16(v445)
	v447 = F__my_thread_var(m)
	mBase = m.M
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 16, 4)))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 64, 4)))
	if v449 != 0 {
		goto L106
	} else {
		goto L107
	}
L104:
	;
	goto L105
L105:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 12, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 8, 4)))
	if v481 != 0 {
		goto L113
	} else {
		goto L114
	}
L106:
	;
	v451 = v447 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 20, 4))) = v451
	v455 = F_pthread_cond_wait(m, v451, l0+int32(108))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 20, 4))) = int32(0)
	goto L108
L107:
	;
	goto L108
L108:
	;
	goto L109
L109:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 16, 4)))
	F_unlink_hash_2(m, l0, v476)
	mBase = m.M
	goto L105
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 12, 4))) = v480
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 8, 4)))
	v484 = v483
	goto L115
L114:
	;
	v484 = int32(0)
	goto L115
L115:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v480)), 0, 4))) = v484
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 88, 8))) = int64(72057594037927935)
	v488 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 72, 2))) = uint16(v488)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 16, 4))) = v488
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 76, 4)))
	if v492 == int32(1) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v495 - int32(1)
	goto L118
L117:
	;
	goto L118
L118:
	;
	v499 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 76, 4))) = v499
	F_unreg_request_2(m, l0, v339, v499)
	mBase = m.M
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 52, 4)))
	if v503 == v499 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 44, 4)))
	if v538 == int32(0) {
		goto L101
	} else {
		goto L131
	}
L120:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	if v339 == v506 {
		goto L124
	} else {
		goto L125
	}
L121:
	;
	goto L122
L122:
	;
	v533 = v442 & int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 72, 2))) = uint16(v533)
	goto L119
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4))) = int32(0)
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4))) = v525
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v339
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v528 + int32(1)
	goto L119
L124:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L123
L125:
	;
	goto L126
L126:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 4, 4))) = v510
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4))) = v512
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v339 == v514 {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v516
	goto L129
L128:
	;
	goto L129
L129:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v518 != v339 {
		goto L123
	} else {
		goto L130
	}
L130:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v520
	goto L123
L131:
	;
	goto L102
L132:
	;
	v556 = v339 + int32(8)
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 12, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 8, 4)))
	if v558 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558)), 12, 4))) = v557
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 4)))
	v562 = v560
	goto L135
L134:
	;
	v562 = int32(0)
	goto L135
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 4))) = v562
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 8, 4))) = v564
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 12, 4))) = v23 + int32(24)
	if v564 != 0 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 12, 4))) = v556
	goto L138
L137:
	;
	goto L138
L138:
	;
	v570 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 1))) = uint8(v570)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4))) = v339
	v574 = v345
	goto L67
L139:
	;
	v578 = v574
	goto L66
L140:
	;
	v584 = F_flush_cached_blocks_2(m, l0, l1, v285, v578, l2, v23+int32(28))
	mBase = m.M
	v585 = m.ExcPending
	if v585 != 0 {
		goto L10
	} else {
		goto L141
	}
L141:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
	v587 = v584 | v320
	if v587 != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v588 = v586
	goto L144
L143:
	;
	v588 = v322
	goto L144
L144:
	;
	v598 = v587
	v600 = v588
	goto L60
L145:
	;
	v615 = v609
	goto L148
L146:
	;
	goto L147
L147:
	;
	v692 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 1))) = uint8(v692)
	if int32(1)<<(uint(l2)%32)&int32(25) != 0 {
		goto L161
	} else {
		goto L162
	}
L148:
	;
	v631 = v615 + int32(44)
	v632 = m.G1
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v632+int32(368))), 0, 4)))
	goto L150
L149:
	;
	goto L147
L150:
	;
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 0, 4)))
	if v637 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	goto L155
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 84, 4))) = v635
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 0, 4))) = v635
	goto L151
L153:
	;
	goto L154
L154:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 84, 4))) = v642
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v637)), 84, 4))) = v635
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v631)), 0, 4))) = v635
	goto L151
L155:
	;
	v669 = F___pthread_cond_timedwait(m, v635+int32(4), v26, int32(0))
	mBase = m.M
	goto L157
L156:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
	if v671 != 0 {
		v615 = v671
		goto L148
	} else {
		goto L159
	}
L157:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v635)), 84, 4)))
	if v670 != 0 {
		goto L155
	} else {
		goto L158
	}
L158:
	;
	goto L156
L159:
	;
	goto L149
L160:
	;
	v913 = F_my_hash_delete(m, v52, v23+int32(12))
	mBase = m.M
	v914 = m.ExcPending
	if v914 != 0 {
		goto L10
	} else {
		goto L219
	}
L161:
	;
	v701 = base.B2i32(base.Ui32(l2) <= base.Ui32(int32(4)))
	goto L163
L162:
	;
	v701 = v692
	goto L163
L163:
	;
	if v701 != 0 {
		goto L160
	} else {
		goto L164
	}
L164:
	;
	v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v702+v703&(v704-int32(1))<<(uint(int32(2))%32))), 0, 4)))
	if v711 == int32(0) {
		goto L160
	} else {
		goto L165
	}
L165:
	;
	v724 = v711
	goto L166
L166:
	;
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 8, 4)))
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 16, 4)))
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v737)), 20, 4)))
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	if v738 != v739 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	goto L160
L168:
	;
	if v736 != 0 {
		v724 = v736
		goto L166
	} else {
		goto L218
	}
L169:
	;
	v741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 56, 4)))
	if v741 != 0 {
		goto L168
	} else {
		goto L170
	}
L170:
	;
	if base.B2i32(l2 == int32(2)) == int32(0) {
		goto L171
	} else {
		goto L172
	}
L171:
	;
	v744 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 72, 2))))
	if v744&int32(32) != 0 {
		goto L168
	} else {
		goto L174
	}
L172:
	;
	goto L173
L173:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 52, 4)))
	if v747 != 0 {
		goto L175
	} else {
		goto L176
	}
L174:
	;
	goto L173
L175:
	;
	v770 = v747
	goto L177
L176:
	;
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4)))
	if v724 == v748 {
		goto L179
	} else {
		goto L180
	}
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 52, 4))) = v770 + int32(1)
	v778 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 72, 2))))
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 16, 4)))
	if v779 != 0 {
		goto L189
	} else {
		goto L190
	}
L178:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4))) = int32(0)
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 52, 4)))
	v770 = v767
	goto L177
L179:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L178
L180:
	;
	goto L181
L181:
	;
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 4, 4))) = v752
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 0, 4))) = v754
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v724 == v756 {
		goto L182
	} else {
		goto L183
	}
L182:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v758
	goto L184
L183:
	;
	goto L184
L184:
	;
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v760 != v724 {
		goto L178
	} else {
		goto L185
	}
L185:
	;
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v762
	goto L178
L186:
	;
	goto L168
L187:
	;
	goto L186
L188:
	;
	F_wqueue_release_queue(m, v883)
	mBase = m.M
	goto L187
L189:
	;
	v781 = v778 | int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 72, 2))) = uint16(v781)
	v783 = F__my_thread_var(m)
	mBase = m.M
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 16, 4)))
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 64, 4)))
	if v785 != 0 {
		goto L192
	} else {
		goto L193
	}
L190:
	;
	goto L191
L191:
	;
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 12, 4)))
	v817 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 8, 4)))
	if v817 != 0 {
		goto L199
	} else {
		goto L200
	}
L192:
	;
	v787 = v783 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 20, 4))) = v787
	v791 = F_pthread_cond_wait(m, v787, l0+int32(108))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 20, 4))) = int32(0)
	goto L194
L193:
	;
	goto L194
L194:
	;
	goto L196
L195:
	;
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 16, 4)))
	F_unlink_hash_2(m, l0, v812)
	mBase = m.M
	goto L191
L196:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 56, 4)))
	if v797 == int32(0) {
		goto L195
	} else {
		goto L197
	}
L197:
	;
	v800 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 72, 2))))
	v802 = v800 & int32(65527)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 72, 2))) = uint16(v802)
	v804 = int32(0)
	F_unreg_request_2(m, l0, v724, v804)
	mBase = m.M
	v807 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 44, 4)))
	if v807 == v804 {
		goto L187
	} else {
		goto L198
	}
L198:
	;
	v883 = v724 + int32(44)
	goto L188
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v817)), 12, 4))) = v816
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 8, 4)))
	v820 = v819
	goto L201
L200:
	;
	v820 = int32(0)
	goto L201
L201:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816)), 0, 4))) = v820
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 88, 8))) = int64(72057594037927935)
	v824 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 72, 2))) = uint16(v824)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 16, 4))) = v824
	v828 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 76, 4)))
	if v828 == int32(1) {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v831 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v831 - int32(1)
	goto L204
L203:
	;
	goto L204
L204:
	;
	v835 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 76, 4))) = v835
	F_unreg_request_2(m, l0, v724, v835)
	mBase = m.M
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 52, 4)))
	if v839 == v835 {
		goto L206
	} else {
		goto L207
	}
L205:
	;
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 44, 4)))
	if v874 == int32(0) {
		goto L187
	} else {
		goto L217
	}
L206:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4)))
	if v724 == v842 {
		goto L210
	} else {
		goto L211
	}
L207:
	;
	goto L208
L208:
	;
	v869 = v778 & int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 72, 2))) = uint16(v869)
	goto L205
L209:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4))) = int32(0)
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4))) = v861
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v724
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v864 + int32(1)
	goto L205
L210:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 8))) = int64(0)
	goto L209
L211:
	;
	goto L212
L212:
	;
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842)), 4, 4))) = v846
	v848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 0, 4))) = v848
	v850 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v724 == v850 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v852
	goto L215
L214:
	;
	goto L215
L215:
	;
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v854 != v724 {
		goto L209
	} else {
		goto L216
	}
L216:
	;
	v856 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = v856
	goto L209
L217:
	;
	v883 = v724 + int32(44)
	goto L188
L218:
	;
	goto L167
L219:
	;
	v915 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	if v915 != 0 {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	v917 = v23 + int32(16)
	v922 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 0, 4)))
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v922)), 84, 4)))
	v925 = v923
	goto L224
L221:
	;
	goto L222
L222:
	;
	if v23+int32(32) != v285 {
		goto L227
	} else {
		goto L228
	}
L223:
	;
	goto L222
L224:
	;
	v931 = F_pthread_cond_signal(m, v925+int32(4))
	mBase = m.M
	v932 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925)), 84, 4))) = int32(0)
	if v925 != v922 {
		v925 = v932
		goto L224
	} else {
		goto L226
	}
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v917)), 0, 4))) = int32(0)
	goto L223
L226:
	;
	goto L225
L227:
	;
	F_my_free(m, v285)
	mBase = m.M
	v942 = m.ExcPending
	if v942 != 0 {
		goto L10
	} else {
		goto L230
	}
L228:
	;
	goto L229
L229:
	;
	if v598 == int32(0) {
		v961 = v598
		goto L2
	} else {
		goto L231
	}
L230:
	;
	goto L229
L231:
	;
	if v600 == int32(0) {
		v961 = v598
		goto L2
	} else {
		goto L232
	}
L232:
	;
	v947 = m.G1
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v947+int32(368))), 0, 4)))
	goto L233
L233:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v950)), 0, 4))) = v600
	v961 = v598
	goto L2
L234:
	;
	v1008 = F___pthread_mutex_unlock(m, v26)
	mBase = m.M
	m.G0 = v23 + int32(8032)
	return v961
L235:
	;
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v976 == int32(0) {
		goto L234
	} else {
		goto L236
	}
L236:
	;
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v976)), 84, 4)))
	v981 = v979 + int32(4)
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v981)), 0, 4)))
	if v983 == int32(0) {
		goto L238
	} else {
		goto L239
	}
L237:
	;
	goto L234
L238:
	;
	v987 = F___private_cond_signal(m, v981, int32(1))
	mBase = m.M
	goto L237
L239:
	;
	goto L240
L240:
	;
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v981)), 12, 4)))
	if v988 != 0 {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	v990 = v979 + int32(12)
	goto L244
L242:
	;
	goto L243
L243:
	;
	goto L237
L244:
	;
	v993 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990)), 0, 4)))
	v997 = base.AtomicRmwCmpxchg32(m, v990, int32(0), v993, v993+int32(1))
	if v993 != v997 {
		goto L244
	} else {
		goto L246
	}
L245:
	;
	F___wasilibc_futex_wake_wasix(m, v990, int32(1))
	mBase = m.M
	goto L243
L246:
	;
	goto L245
}
