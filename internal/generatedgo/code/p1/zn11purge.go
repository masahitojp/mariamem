package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN11purge_sys_t15choose_next_logEP5trx_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v49 int64
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int64
	_ = v79
	var v80 int64
	_ = v80
	var v82 int32
	_ = v82
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v99 int32
	_ = v99
	var v102 int64
	_ = v102
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int64
	_ = v119
	var v120 int64
	_ = v120
	var v123 int32
	_ = v123
	var __phi123 int32
	_ = __phi123
	var v124 int32
	_ = v124
	var __phi124 int32
	_ = __phi124
	var v125 int32
	_ = v125
	var __phi125 int32
	_ = __phi125
	var v127 int64
	_ = v127
	var __phi127 int64
	_ = __phi127
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int64
	_ = v149
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int64
	_ = v207
	var v210 int32
	_ = v210
	var v218 int32
	_ = v218
	var v220 int64
	_ = v220
	var v222 int64
	_ = v222
	var v228 int32
	_ = v228
	var v231 int64
	_ = v231
	var v234 int32
	_ = v234
	var v235 int64
	_ = v235
	var v237 int64
	_ = v237
	var v239 int64
	_ = v239
	var v242 int32
	_ = v242
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int64
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v281 int64
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v305 int32
	_ = v305
	var v312 int32
	_ = v312
	var v316 int64
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int64
	_ = v332
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v346 int32
	_ = v346
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v432 int64
	_ = v432
	var v435 int32
	_ = v435
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int64
	_ = v448
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v473 int64
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v497 int32
	_ = v497
	var v504 int32
	_ = v504
	var v508 int64
	_ = v508
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v524 int64
	_ = v524
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v538 int32
	_ = v538
	var v554 int32
	_ = v554
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int64
	_ = v610
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v619 int32
	_ = v619
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v659 int32
	_ = v659
	var v665 int32
	_ = v665
	var v671 int32
	_ = v671
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v721 int32
	_ = v721
	var v727 int32
	_ = v727
	var v733 int32
	_ = v733
	var v739 int32
	_ = v739
	var v741 int32
	_ = v741
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v783 int32
	_ = v783
	var v788 int32
	_ = v788
	var v794 int32
	_ = v794
	var v800 int32
	_ = v800
	var v807 int64
	_ = v807
	var v820 int32
	_ = v820
	var v832 int32
	_ = v832
	var v839 int32
	_ = v839
	var v848 int32
	_ = v848
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	goto L5
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	m.G0 = v20 + int32(32)
	return v28
L3:
	;
	v848 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27587264, 0, 1))) = uint8(v848)
	goto L2
L4:
	;
	v832 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27587284, 0, 2))) = uint16(v832)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587240, 0, 8))) = int64(0)
	v839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587280, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587276, 0, 4))) = v839
	goto L3
L5:
	;
	v23 = F___pthread_mutex_lock(m, int32(27587300))
	mBase = m.M
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587288, 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587292, 0, 4)))
	v28 = base.B2i32(v25 != v27)
	if v28 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27587276, 0, 4))) = uint32(v610)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587240, 0, 8))) = v807
	goto L3
L7:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v820 = m.ExcPending
	if v820 != 0 {
		goto L215
	} else {
		goto L216
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587268, 0, 4))) = int32(0)
	v35 = F___pthread_mutex_unlock(m, int32(27587300))
	mBase = m.M
	goto L2
L9:
	;
	goto L10
L10:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587292, 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587288, 0, 4)))
	v42 = (v37 - v39) >> (uint(int32(3)) % 32)
	if v42 < int32(2) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v173 = int32(27587292)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587292, 0, 4)))
	v176 = v174 - int32(8)
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587292, 0, 4))) = v176
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587268, 0, 4))) = v177<<(uint(int32(7))%32) + int32(18656576)
	v187 = F___pthread_mutex_unlock(m, int32(27587300))
	mBase = m.M
	goto L39
L12:
	;
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
	v52 = v39
	v53 = int32(0)
	goto L13
L13:
	;
	v67 = int32(1)
	v68 = v53 << (uint(v67) % 32)
	v70 = v68 | v67
	v73 = v52 + v53<<(uint(int32(3))%32)
	v75 = v73 + int32(8)
	v77 = v68 + int32(2)
	if v42 <= v77 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	v99 = v37 - int32(8)
	if v99 == v89 {
		goto L29
	} else {
		goto L30
	}
L15:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 8))) = v91
	if v90 <= int32(base.Ui32(v42-int32(2))>>(uint(int32(1))%32)) {
		v52 = v89
		v53 = v90
		goto L13
	} else {
		goto L28
	}
L16:
	;
	v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8)))
	v89 = v75
	v90 = v70
	v91 = v79
	goto L15
L17:
	;
	goto L18
L18:
	;
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 8)))
	v82 = v73 + int32(16)
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 8)))
	if base.Ui64(v80) < base.Ui64(v83) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v85 = v80
	goto L21
L20:
	;
	v85 = v83
	goto L21
L21:
	;
	v86 = base.B2i32(base.Ui64(v83) < base.Ui64(v80))
	if base.Ui64(v83) < base.Ui64(v80) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v87 = v77
	goto L24
L23:
	;
	v87 = v70
	goto L24
L24:
	;
	if base.Ui64(v83) < base.Ui64(v80) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v88 = v82
	goto L27
L26:
	;
	v88 = v75
	goto L27
L27:
	;
	v89 = v88
	v90 = v87
	v91 = v85
	goto L15
L28:
	;
	goto L14
L29:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = v49
	goto L11
L30:
	;
	goto L31
L31:
	;
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = v102
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8))) = v49
	v109 = (v89 - v39 + int32(8)) >> (uint(int32(3)) % 32)
	if v109 < int32(2) {
		goto L11
	} else {
		goto L32
	}
L32:
	;
	v115 = int32(base.Ui32(v109-int32(2)) >> (uint(int32(1)) % 32))
	v118 = v39 + v115<<(uint(int32(3))%32)
	v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 8)))
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8)))
	if base.Ui64(v119) <= base.Ui64(v120) {
		goto L11
	} else {
		goto L33
	}
L33:
	;
	__phi123 = v89
	__phi124 = v118
	__phi125 = v115
	__phi127 = v119
	v123 = __phi123
	v124 = __phi124
	v125 = __phi125
	v127 = __phi127
	goto L34
L34:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 8))) = v127
	if v125 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8))) = v120
	goto L11
L36:
	;
	goto L35
L37:
	;
	v142 = int32(1)
	v145 = int32(base.Ui32(v125-v142) >> (uint(v142) % 32))
	v148 = v39 + v145<<(uint(int32(3))%32)
	v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 8)))
	if base.Ui64(v120) < base.Ui64(v149) {
		__phi123 = v124
		__phi124 = v148
		__phi125 = v145
		__phi127 = v149
		v123 = __phi123
		v124 = __phi124
		v125 = __phi125
		v127 = __phi127
		goto L34
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587268, 0, 4)))
	v191 = v189 + int32(4)
	v193 = int32(0)
	v197 = base.AtomicRmwCmpxchg32(m, v191, v193, v193, int32(2147483647))
	goto L43
L40:
	;
	if v197 != 0 {
		goto L46
	} else {
		goto L47
	}
L42:
	;
	goto L40
L43:
	;
	goto L45
L45:
	;
	goto L42
L46:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v191)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L7
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587268, 0, 4)))
	v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 104, 8)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27587286, 0, 2))) = uint16(v207)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587280, 0, 4))) = v210
	if v210 == int32(-1) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	goto L48
L50:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759412), int32(8705287), int32(887))
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L7
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v220 = int64(base.Ui64(v207) >> (uint(int64(16)) % 64))
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587232, 0, 8)))
	if base.Ui64(v220) < base.Ui64(v222) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	goto L1
L54:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8542732), int32(8705287), int32(888))
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L7
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587232, 0, 8))) = v220
	v231 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 48, 8)))
	if v231 == int64(0) {
		goto L4
	} else {
		goto L58
	}
L57:
	;
	goto L1
L58:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	v235 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 32, 4))))
	v237 = v235 << (uint(int64(32)) % 64)
	v239 = v237 | base.I64_extend_i32_u(v210)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8))) = v239
	v242 = v20 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4))) = v242
	F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE25__emplace_unique_key_argsIS2_JRKNS_21piecewise_construct_tENS_5tupleIJRS3_EEENSM_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS6_PvEEEEbEERKT_DpOT0_(m, v20+int32(24), v242, v20+int32(20))
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L7
	} else {
		goto L59
	}
L59:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 16, 4)))
	if v253 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v256 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 8)))
	v257 = int32(0)
	v259 = F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m, v256, v257, l0, v257)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L7
	} else {
		goto L63
	}
L61:
	;
	v361 = v253
	goto L62
L62:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587280, 0, 4)))
	v365 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27587286, 0, 2))))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4)))
	if v366 != v363 {
		goto L106
	} else {
		goto L107
	}
L63:
	;
	if v259 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v271 = m.G0
	v273 = v271 - int32(16)
	m.G0 = v273
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587212, 0, 4)))
	if v276 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L65:
	;
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 16, 4))) = v259
	v361 = v259
	goto L62
L67:
	;
	goto L4
L68:
	;
	m.G0 = v273 + int32(16)
	goto L67
L69:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587208, 0, 4)))
	v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(8))), 0, 8)))
	v282 = base.I32_wrap_i64(v281)
	v283 = int32(1)
	v286 = base.I32_popcnt(v276)
	if base.Ui32(v286) <= base.Ui32(v283) {
		v291 = v282 & (v276 - v283)
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+v291<<(uint(int32(2))%32))), 0, 4)))
	if v295 == int32(0) {
		goto L68
	} else {
		goto L73
	}
L71:
	;
	if base.Ui32(v282) < base.Ui32(v276) {
		v291 = v282
		goto L70
	} else {
		goto L72
	}
L72:
	;
	v290 = base.I32_rem_u_s(v282, v276)
	v291 = v290
	goto L70
L73:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 4)))
	if v298 == int32(0) {
		goto L68
	} else {
		goto L74
	}
L74:
	;
	if base.Ui32(v286) < base.Ui32(int32(2)) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE6removeENS_21__hash_const_iteratorIPNS_11__hash_nodeIS6_PvEEEE(m, v273+int32(4), int32(27587208), v335)
	mBase = m.M
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 4, 4))) = int32(0)
	if v346 != 0 {
		goto L100
	} else {
		goto L101
	}
L76:
	;
	v305 = v298
	goto L79
L77:
	;
	goto L78
L78:
	;
	v319 = v298
	goto L88
L79:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 4, 4)))
	if v282 != v312 {
		goto L82
	} else {
		goto L83
	}
L80:
	;
	goto L68
L81:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4)))
	if v318 != 0 {
		v305 = v318
		goto L79
	} else {
		goto L87
	}
L82:
	;
	if (v276-int32(1))&v312 == v291 {
		goto L81
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v316 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 8, 8)))
	if v316 == v281 {
		v335 = v305
		goto L75
	} else {
		goto L86
	}
L85:
	;
	goto L68
L86:
	;
	goto L81
L87:
	;
	goto L80
L88:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 4, 4)))
	if v282 != v326 {
		goto L91
	} else {
		goto L92
	}
L89:
	;
	goto L68
L90:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4)))
	if v334 != 0 {
		v319 = v334
		goto L88
	} else {
		goto L99
	}
L91:
	;
	if base.Ui32(v276) <= base.Ui32(v326) {
		goto L94
	} else {
		goto L95
	}
L92:
	;
	goto L93
L93:
	;
	v332 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 8, 8)))
	if v332 == v281 {
		v335 = v319
		goto L75
	} else {
		goto L98
	}
L94:
	;
	v329 = base.I32_rem_u_s(v326, v276)
	v330 = v329
	goto L96
L95:
	;
	v330 = v326
	goto L96
L96:
	;
	if v330 == v291 {
		goto L90
	} else {
		goto L97
	}
L97:
	;
	goto L68
L98:
	;
	goto L90
L99:
	;
	goto L89
L100:
	;
	F___wrap_free(m, v346)
	mBase = m.M
	goto L102
L101:
	;
	goto L102
L102:
	;
	goto L68
L103:
	;
	if v406 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L104:
	;
	v399 = int32(65535)
	v400 = v396 & v399
	if base.Ui32(v400) < base.Ui32(v398&v399) {
		goto L110
	} else {
		goto L111
	}
L105:
	;
	v389 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 42, 2))))
	v390 = int32(8)
	v395 = v386
	v396 = v387
	v398 = v389<<(uint(v390)%32) | int32(base.Ui32(v389)>>(uint(v390)%32))
	goto L104
L106:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 168, 4)))
	v386 = v368
	v387 = int32(56)
	goto L105
L107:
	;
	goto L108
L108:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 168, 4)))
	v371 = v370 + v365
	v372 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 18, 2))))
	v373 = int32(8)
	v377 = v372<<(uint(v373)%32) | int32(base.Ui32(v372)>>(uint(v373)%32))
	v378 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 30, 2))))
	if v378 == int32(0) {
		v386 = v370
		v387 = v377
		goto L105
	} else {
		goto L109
	}
L109:
	;
	v381 = int32(8)
	v395 = v370
	v396 = v377
	v398 = v378<<(uint(v381)%32) | int32(base.Ui32(v378)>>(uint(v381)%32))
	goto L104
L110:
	;
	v406 = v395 + v400
	goto L112
L111:
	;
	v406 = int32(0)
	goto L112
L112:
	;
	goto L103
L113:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 168, 4)))
	v411 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27587286, 0, 2))))
	v413 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409+v411)), 30, 2))))
	if v413 != 0 {
		goto L4
	} else {
		goto L116
	}
L114:
	;
	v608 = v406
	v609 = v361
	v610 = v239
	goto L115
L115:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 168, 4)))
	v614 = v608 - v613
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27587284, 0, 2))) = uint16(v614)
	v619 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 3, 1))))
	if v619 != int32(255) {
		goto L174
	} else {
		goto L175
	}
L116:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 50, 4)))
	if v414 == int32(-1) {
		goto L4
	} else {
		goto L117
	}
L117:
	;
	v417 = m.G0
	v419 = v417 - int32(32)
	m.G0 = v419
	v426 = int32(8)
	v432 = v237 | base.I64_extend_i32_u(int32(base.Ui32((v414^base.I32_rotr(v414, int32(16)))&int32(-16711936))>>(uint(v426)%32))^base.I32_rotr(v414, v426))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 8, 8))) = v432
	v435 = v419 + v426
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 20, 4))) = v435
	F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE25__emplace_unique_key_argsIS2_JRKNS_21piecewise_construct_tENS_5tupleIJRS3_EEENSM_IJEEEEEENS_4pairINS_15__hash_iteratorIPNS_11__hash_nodeIS6_PvEEEEbEERKT_DpOT0_(m, v419+int32(24), v435, v419+int32(20))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L7
	} else {
		goto L118
	}
L118:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 24, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 16, 4)))
	if v446 != 0 {
		v554 = v446
		goto L119
	} else {
		goto L120
	}
L119:
	;
	m.G0 = v419 + int32(32)
	if v554 == int32(0) {
		goto L4
	} else {
		goto L161
	}
L120:
	;
	v447 = int32(0)
	v448 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 8, 8)))
	v451 = F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m, v448, v447, l0, v447)
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L7
	} else {
		goto L121
	}
L121:
	;
	if v451 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v463 = m.G0
	v465 = v463 - int32(16)
	m.G0 = v465
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587212, 0, 4)))
	if v468 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L123:
	;
	goto L124
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 16, 4))) = v451
	v554 = v451
	goto L119
L125:
	;
	v554 = v447
	goto L119
L126:
	;
	m.G0 = v465 + int32(16)
	goto L125
L127:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587208, 0, 4)))
	v473 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419+int32(8))), 0, 8)))
	v474 = base.I32_wrap_i64(v473)
	v475 = int32(1)
	v478 = base.I32_popcnt(v468)
	if base.Ui32(v478) <= base.Ui32(v475) {
		v483 = v474 & (v468 - v475)
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472+v483<<(uint(int32(2))%32))), 0, 4)))
	if v487 == int32(0) {
		goto L126
	} else {
		goto L131
	}
L129:
	;
	if base.Ui32(v474) < base.Ui32(v468) {
		v483 = v474
		goto L128
	} else {
		goto L130
	}
L130:
	;
	v482 = base.I32_rem_u_s(v474, v468)
	v483 = v482
	goto L128
L131:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
	if v490 == int32(0) {
		goto L126
	} else {
		goto L132
	}
L132:
	;
	if base.Ui32(v478) < base.Ui32(int32(2)) {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	F__ZNSt3__212__hash_tableINS_17__hash_value_typeIK9page_id_tP11buf_block_tEENS_22__unordered_map_hasherIS3_S6_N11purge_sys_t6hasherENS_8equal_toIS2_EELb1EEENS_21__unordered_map_equalIS3_S6_SB_S9_Lb1EEE12ut_allocatorIS6_Lb1EEE6removeENS_21__hash_const_iteratorIPNS_11__hash_nodeIS6_PvEEEE(m, v465+int32(4), int32(27587208), v527)
	mBase = m.M
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 4, 4))) = int32(0)
	if v538 != 0 {
		goto L158
	} else {
		goto L159
	}
L134:
	;
	v497 = v490
	goto L137
L135:
	;
	goto L136
L136:
	;
	v511 = v490
	goto L146
L137:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 4, 4)))
	if v474 != v504 {
		goto L140
	} else {
		goto L141
	}
L138:
	;
	goto L126
L139:
	;
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4)))
	if v510 != 0 {
		v497 = v510
		goto L137
	} else {
		goto L145
	}
L140:
	;
	if (v468-int32(1))&v504 == v483 {
		goto L139
	} else {
		goto L143
	}
L141:
	;
	goto L142
L142:
	;
	v508 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 8, 8)))
	if v508 == v473 {
		v527 = v497
		goto L133
	} else {
		goto L144
	}
L143:
	;
	goto L126
L144:
	;
	goto L139
L145:
	;
	goto L138
L146:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 4, 4)))
	if v474 != v518 {
		goto L149
	} else {
		goto L150
	}
L147:
	;
	goto L126
L148:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4)))
	if v526 != 0 {
		v511 = v526
		goto L146
	} else {
		goto L157
	}
L149:
	;
	if base.Ui32(v468) <= base.Ui32(v518) {
		goto L152
	} else {
		goto L153
	}
L150:
	;
	goto L151
L151:
	;
	v524 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 8, 8)))
	if v524 == v473 {
		v527 = v511
		goto L133
	} else {
		goto L156
	}
L152:
	;
	v521 = base.I32_rem_u_s(v518, v468)
	v522 = v521
	goto L154
L153:
	;
	v522 = v518
	goto L154
L154:
	;
	if v522 == v483 {
		goto L148
	} else {
		goto L155
	}
L155:
	;
	goto L126
L156:
	;
	goto L148
L157:
	;
	goto L147
L158:
	;
	F___wrap_free(m, v538)
	mBase = m.M
	goto L160
L159:
	;
	goto L160
L160:
	;
	goto L126
L161:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587280, 0, 4)))
	v563 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27587286, 0, 2))))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 0, 4)))
	if v564 != v561 {
		goto L165
	} else {
		goto L166
	}
L162:
	;
	if v604 == int32(0) {
		goto L4
	} else {
		goto L172
	}
L163:
	;
	v597 = int32(65535)
	v598 = v594 & v597
	if base.Ui32(v598) < base.Ui32(v596&v597) {
		goto L169
	} else {
		goto L170
	}
L164:
	;
	v587 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 42, 2))))
	v588 = int32(8)
	v593 = v584
	v594 = v585
	v596 = v587<<(uint(v588)%32) | int32(base.Ui32(v587)>>(uint(v588)%32))
	goto L163
L165:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 168, 4)))
	v584 = v566
	v585 = int32(56)
	goto L164
L166:
	;
	goto L167
L167:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 168, 4)))
	v569 = v568 + v563
	v570 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 18, 2))))
	v571 = int32(8)
	v575 = v570<<(uint(v571)%32) | int32(base.Ui32(v570)>>(uint(v571)%32))
	v576 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 30, 2))))
	if v576 == int32(0) {
		v584 = v568
		v585 = v575
		goto L164
	} else {
		goto L168
	}
L168:
	;
	v579 = int32(8)
	v593 = v568
	v594 = v575
	v596 = v576<<(uint(v579)%32) | int32(base.Ui32(v576)>>(uint(v579)%32))
	goto L163
L169:
	;
	v604 = v593 + v598
	goto L171
L170:
	;
	v604 = int32(0)
	goto L171
L171:
	;
	goto L162
L172:
	;
	v608 = v604
	v609 = v554
	v610 = v432
	goto L115
L173:
	;
	goto L6
L174:
	;
	if base.I32_extend8_s(v619) < int32(0) {
		goto L177
	} else {
		goto L178
	}
L175:
	;
	goto L176
L176:
	;
	v680 = v608 + int32(4)
	v681 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 4, 1))))
	if int32(0) <= v681 {
		goto L190
	} else {
		goto L191
	}
L177:
	;
	if base.Ui32(v619) <= base.Ui32(int32(191)) {
		goto L180
	} else {
		goto L181
	}
L178:
	;
	v677 = v619
	goto L179
L179:
	;
	v807 = base.I64_extend_i32_u(v677)
	goto L173
L180:
	;
	v627 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 3, 2))))
	v628 = int32(8)
	v807 = base.I64_extend_i32_u((v627<<(uint(v628)%32) | int32(base.Ui32(v627)>>(uint(v628)%32))) & int32(16383))
	goto L173
L181:
	;
	goto L182
L182:
	;
	if base.Ui32(v619) <= base.Ui32(int32(223)) {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v640 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608+int32(5))), 0, 1))))
	v641 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 3, 2))))
	v807 = base.I64_extend_i32_u(v640 | (v641<<(uint(int32(16))%32)|v641)&int32(2096896))
	goto L173
L184:
	;
	goto L185
L185:
	;
	if base.Ui32(v619) <= base.Ui32(int32(239)) {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 3, 4)))
	v653 = v651 & int32(-241)
	v659 = int32(8)
	v807 = base.I64_extend_i32_u(int32(base.Ui32((v651^base.I32_rotr(v653, int32(16)))&int32(-16711936))>>(uint(v659)%32)) ^ base.I32_rotr(v653, v659))
	goto L173
L187:
	;
	goto L188
L188:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 4, 4)))
	v671 = int32(8)
	v677 = int32(base.Ui32((v665^base.I32_rotr(v665, int32(16)))&int32(-16711936))>>(uint(v671)%32)) ^ base.I32_rotr(v665, v671)
	goto L179
L189:
	;
	v745 = v741 + v680
	v746 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 0, 1))))
	if int32(0) <= v746 {
		goto L203
	} else {
		goto L204
	}
L190:
	;
	v739 = v681 & int32(255)
	v741 = int32(1)
	goto L189
L191:
	;
	goto L192
L192:
	;
	if base.Ui32(v681) <= base.Ui32(int32(-65)) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	v689 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 2))))
	v690 = int32(8)
	v739 = (v689<<(uint(v690)%32) | int32(base.Ui32(v689)>>(uint(v690)%32))) & int32(16383)
	v741 = int32(2)
	goto L189
L194:
	;
	goto L195
L195:
	;
	if base.Ui32(v681) <= base.Ui32(int32(-33)) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v702 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608+int32(6))), 0, 1))))
	v703 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 4, 2))))
	v739 = v702 | (v703<<(uint(int32(16))%32)|v703)&int32(2096896)
	v741 = int32(3)
	goto L189
L197:
	;
	goto L198
L198:
	;
	if base.Ui32(v681) <= base.Ui32(int32(-17)) {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 4)))
	v715 = v713 & int32(-241)
	v721 = int32(8)
	v739 = int32(base.Ui32((v713^base.I32_rotr(v715, int32(16)))&int32(-16711936))>>(uint(v721)%32)) ^ base.I32_rotr(v715, v721)
	v741 = int32(4)
	goto L189
L200:
	;
	goto L201
L201:
	;
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 5, 4)))
	v733 = int32(8)
	v739 = int32(base.Ui32((v727^base.I32_rotr(v727, int32(16)))&int32(-16711936))>>(uint(v733)%32)) ^ base.I32_rotr(v727, v733)
	v741 = int32(5)
	goto L189
L202:
	;
	v807 = base.I64_extend_i32_u(v739)<<(uint(int64(32))%64) | base.I64_extend_i32_u(v800)
	goto L173
L203:
	;
	v800 = v746 & int32(255)
	goto L202
L204:
	;
	goto L205
L205:
	;
	if base.Ui32(v746) <= base.Ui32(int32(-65)) {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v753 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 0, 2))))
	v754 = int32(8)
	v800 = (v753<<(uint(v754)%32) | int32(base.Ui32(v753)>>(uint(v754)%32))) & int32(16383)
	goto L202
L207:
	;
	goto L208
L208:
	;
	if base.Ui32(v746) <= base.Ui32(int32(-33)) {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745+int32(2))), 0, 1))))
	v766 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 0, 2))))
	v800 = v765 | (v766<<(uint(int32(16))%32)|v766)&int32(2096896)
	goto L202
L210:
	;
	goto L211
L211:
	;
	if base.Ui32(v746) <= base.Ui32(int32(-17)) {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 0, 4)))
	v777 = v775 & int32(-241)
	v783 = int32(8)
	v800 = int32(base.Ui32((v775^base.I32_rotr(v777, int32(16)))&int32(-16711936))>>(uint(v783)%32)) ^ base.I32_rotr(v777, v783)
	goto L202
L213:
	;
	goto L214
L214:
	;
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 1, 4)))
	v794 = int32(8)
	v800 = int32(base.Ui32((v788^base.I32_rotr(v788, int32(16)))&int32(-16711936))>>(uint(v794)%32)) ^ base.I32_rotr(v788, v794)
	goto L202
L215:
	;
	return int32(0)
L216:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN11purge_sys_t18wake_if_not_activeEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	v4 = base.AtomicLoad32_8u(m, int32(27587081), int32(0))
	if v4 != int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587084), int32(0), 4)))))
	if v9 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v12 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27745864), int32(0), 4)))))
	if v12 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621220, 0, 1))))
	if v14 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v20 = int32(0)
	goto L9
L6:
	;
	goto L7
L7:
	;
	v41 = base.AtomicRmwAdd32(m, int32(0), int32(27745864), int32(1))
	if v41 != 0 {
		goto L1
	} else {
		goto L16
	}
L8:
	;
	if base.B2i32(v25 != int32(0)) == int32(0) {
		goto L1
	} else {
		goto L15
	}
L9:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(18656616))), 0, 4)))
	if v25 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L8
L11:
	;
	if v20 != int32(16256) {
		v20 = v20 + int32(128)
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	goto L10
L14:
	;
	goto L13
L15:
	;
	goto L7
L16:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621292, 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	m.T0[v46].(func(*base.Module, int32, int32))(m, v43, int32(27745528))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	return
L18:
	;
	goto L1
}
