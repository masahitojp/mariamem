package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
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
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v186 int32
	_ = v186
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	v4 = int32(0)
	v12 = l0 + int32(1168)
	v13 = F___pthread_mutex_lock(m, v12)
	mBase = m.M
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3544, 4)))
	v15 = int32(1)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2848, 4)))
	v18 = l0 + int32(2852)
	if v16 == v18 {
		v62 = v4
		v63 = v15
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 4)))
	if v67 != 0 {
		goto L14
	} else {
		goto L15
	}
L2:
	;
	if v16 == int32(0) {
		v62 = v4
		v63 = v15
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4)))
	v23 = base.B2i32(v22 == l1)
	if v23 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v29 = v16
	goto L7
L5:
	;
	v46 = v16
	goto L6
L6:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4))) = v53 - int32(1)
	v62 = v46
	v63 = v23
	goto L1
L7:
	;
	v36 = int32(0)
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4)))
	if v18 == v37 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v46 = v37
	goto L6
L9:
	;
	v62 = v4
	v63 = v36
	goto L1
L10:
	;
	goto L11
L11:
	;
	if v37 == int32(0) {
		v62 = v4
		v63 = v36
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
	if v41 != l1 {
		v29 = v37
		goto L7
	} else {
		goto L13
	}
L13:
	;
	goto L8
L14:
	;
	v69 = l0 + int32(1196)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	if v71 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L15:
	;
	goto L16
L16:
	;
	if l1 == v14 {
		goto L27
	} else {
		goto L28
	}
L17:
	;
	v95 = F___pthread_mutex_unlock(m, v12)
	mBase = m.M
	return
L18:
	;
	v75 = F___private_cond_signal(m, v69, int32(-1))
	mBase = m.M
	goto L17
L19:
	;
	goto L20
L20:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4)))
	if v76 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v78 = l0 + int32(1204)
	goto L24
L22:
	;
	goto L23
L23:
	;
	goto L17
L24:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	v85 = base.AtomicRmwCmpxchg32(m, v78, int32(0), v81, v81+int32(1))
	if v81 != v85 {
		goto L24
	} else {
		goto L26
	}
L25:
	;
	F___wasilibc_futex_wake_wasix(m, v78, int32(2147483647))
	mBase = m.M
	goto L23
L26:
	;
	goto L25
L27:
	;
	v97 = F___pthread_mutex_unlock(m, v12)
	mBase = m.M
	return
L28:
	;
	goto L29
L29:
	;
	if l2 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v100 = F___pthread_mutex_unlock(m, v12)
	mBase = m.M
	return
L31:
	;
	goto L32
L32:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 24, 4)))
	v102 = int32(0)
	if v63&base.B2i32(v101 == v102) == v102 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v107 = F___pthread_mutex_unlock(m, v12)
	mBase = m.M
	return
L34:
	;
	goto L35
L35:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	v109 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4))) = v108 + v109
	v112 = F___pthread_mutex_unlock(m, v12)
	mBase = m.M
	v114 = l0 + int32(12)
	v115 = F___pthread_mutex_lock(m, v114)
	mBase = m.M
	v116 = F___pthread_mutex_lock(m, v12)
	mBase = m.M
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4))) = v117 - v109
	v122 = l0 + int32(1196)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	if v124 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3544, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2848, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 20, 4)))
	if v148 == v150 {
		v186 = v149
		goto L46
	} else {
		goto L47
	}
L37:
	;
	v128 = F___private_cond_signal(m, v122, int32(-1))
	mBase = m.M
	goto L36
L38:
	;
	goto L39
L39:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 12, 4)))
	if v129 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v131 = l0 + int32(1204)
	goto L43
L41:
	;
	goto L42
L42:
	;
	goto L36
L43:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v138 = base.AtomicRmwCmpxchg32(m, v131, int32(0), v134, v134+int32(1))
	if v134 != v138 {
		goto L43
	} else {
		goto L45
	}
L44:
	;
	F___wasilibc_futex_wake_wasix(m, v131, int32(2147483647))
	mBase = m.M
	goto L42
L45:
	;
	goto L44
L46:
	;
	v193 = F___pthread_mutex_unlock(m, v12)
	mBase = m.M
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 12, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 16, 4)))
	F__ZN13MYSQL_BIN_LOG44write_binlog_checkpoint_event_already_lockedEPKcj(m, l0, v194, v195)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L60
	} else {
		goto L63
	}
L47:
	;
	v155 = v149
	goto L48
L48:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 24, 4)))
	if int32(0) < v162 {
		v186 = v155
		goto L46
	} else {
		goto L50
	}
L49:
	;
	v186 = v179
	goto L46
L50:
	;
	if v155 != v18 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 8, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4)))
	if v167 != 0 {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	v179 = v155
	goto L53
L53:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 20, 4)))
	if v181 != v148 {
		v155 = v179
		goto L48
	} else {
		goto L62
	}
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4))) = v166
	goto L56
L55:
	;
	goto L56
L56:
	;
	if v166 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4))) = v169
	goto L59
L58:
	;
	goto L59
L59:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 4, 8))) = int64(0)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 4, 4)))
	m.T0[v174].(func(*base.Module, int32))(m, v155)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	return
L61:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2848, 4)))
	v179 = v177
	goto L53
L62:
	;
	goto L49
L63:
	;
	v198 = F___pthread_mutex_unlock(m, v114)
	mBase = m.M
	return
}
func F__ZN13MYSQL_BIN_LOG20xid_count_per_binlogD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	v5 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16750416)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	F_my_free(m, v8)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v18 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v17
		} else {
		}
		if v17 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v20
		} else {
		}
		F_my_free(m, l0)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			m.ExcPending = 0
			m.G0 = v5
			F__ZSt9terminatev(m)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return
		}
	}
}
func F__ZN13MYSQL_BIN_LOG35write_transaction_with_group_commitEPNS_18group_commit_entryE(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v192 int32
	_ = v192
	var v205 int32
	_ = v205
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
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
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v333 int32
	_ = v333
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v536 int32
	_ = v536
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v627 int64
	_ = v627
	var v631 int32
	_ = v631
	var v637 int32
	_ = v637
	var v653 int32
	_ = v653
	var v655 int64
	_ = v655
	var v665 int32
	_ = v665
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v683 int32
	_ = v683
	var v684 int64
	_ = v684
	var v685 int64
	_ = v685
	var v692 int64
	_ = v692
	var v695 int64
	_ = v695
	var v698 int64
	_ = v698
	var v699 int64
	_ = v699
	var v700 int64
	_ = v700
	var v704 int64
	_ = v704
	var v707 int32
	_ = v707
	var v712 int32
	_ = v712
	var v722 int32
	_ = v722
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v728 int32
	_ = v728
	var v730 int32
	_ = v730
	var v736 int32
	_ = v736
	var v740 int32
	_ = v740
	var v748 int32
	_ = v748
	var v749 int32
	_ = v749
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v762 int32
	_ = v762
	var v771 int32
	_ = v771
	var v782 int32
	_ = v782
	var v789 int32
	_ = v789
	var v790 int64
	_ = v790
	var v794 int32
	_ = v794
	var v801 int32
	_ = v801
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v813 int32
	_ = v813
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v826 int32
	_ = v826
	var v838 int32
	_ = v838
	var v845 int32
	_ = v845
	var v857 int32
	_ = v857
	var v862 int32
	_ = v862
	var v868 int32
	_ = v868
	var v870 int32
	_ = v870
	var v875 int32
	_ = v875
	var v879 int32
	_ = v879
	var v883 int32
	_ = v883
	var v889 int32
	_ = v889
	var v892 int32
	_ = v892
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v905 int32
	_ = v905
	var v908 int32
	_ = v908
	var v911 int32
	_ = v911
	var v917 int32
	_ = v917
	var v929 int32
	_ = v929
	var v935 int32
	_ = v935
	var v942 int32
	_ = v942
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v950 int32
	_ = v950
	var v982 int32
	_ = v982
	var v983 int32
	_ = v983
	var v988 int32
	_ = v988
	var v991 int32
	_ = v991
	var __phi991 int32
	_ = __phi991
	var v992 int32
	_ = v992
	var __phi992 int32
	_ = __phi992
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1025 int32
	_ = v1025
	var v1027 int32
	_ = v1027
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1054 int32
	_ = v1054
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1073 int32
	_ = v1073
	var v1075 int64
	_ = v1075
	var v1079 int32
	_ = v1079
	var v1082 int32
	_ = v1082
	var v1083 int32
	_ = v1083
	var v1084 int32
	_ = v1084
	var v1087 int32
	_ = v1087
	var v1088 int32
	_ = v1088
	var v1090 int32
	_ = v1090
	var v1095 int32
	_ = v1095
	var v1107 int32
	_ = v1107
	var v1108 int32
	_ = v1108
	var v1110 int32
	_ = v1110
	var v1111 int32
	_ = v1111
	var v1126 int32
	_ = v1126
	var v1128 int32
	_ = v1128
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1136 int32
	_ = v1136
	var v1139 int32
	_ = v1139
	var v1142 int64
	_ = v1142
	var v1143 int64
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1150 int32
	_ = v1150
	var v1155 int32
	_ = v1155
	var v1158 int32
	_ = v1158
	var v1159 int64
	_ = v1159
	var v1160 int64
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1162 int32
	_ = v1162
	var v1167 int32
	_ = v1167
	var v1173 int32
	_ = v1173
	var v1174 int32
	_ = v1174
	var v1175 int32
	_ = v1175
	var v1176 int32
	_ = v1176
	var v1179 int32
	_ = v1179
	var v1180 int32
	_ = v1180
	var v1189 int64
	_ = v1189
	var v1192 int32
	_ = v1192
	var v1197 int32
	_ = v1197
	var v1200 int32
	_ = v1200
	var v1203 int32
	_ = v1203
	var v1207 int32
	_ = v1207
	var v1208 int32
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1212 int64
	_ = v1212
	var v1214 int64
	_ = v1214
	var v1215 int32
	_ = v1215
	var v1221 int32
	_ = v1221
	var v1225 int32
	_ = v1225
	var v1227 int32
	_ = v1227
	var v1229 int32
	_ = v1229
	var v1233 int32
	_ = v1233
	var v1234 int32
	_ = v1234
	var v1236 int32
	_ = v1236
	var v1239 int32
	_ = v1239
	var v1243 int32
	_ = v1243
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1259 int32
	_ = v1259
	var v1262 int32
	_ = v1262
	var v1265 int32
	_ = v1265
	var v1268 int32
	_ = v1268
	var v1269 int32
	_ = v1269
	var v1271 int32
	_ = v1271
	var v1274 int32
	_ = v1274
	var v1277 int32
	_ = v1277
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1282 int32
	_ = v1282
	var v1287 int32
	_ = v1287
	var v1288 int32
	_ = v1288
	var v1293 int32
	_ = v1293
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1307 int32
	_ = v1307
	var v1312 int32
	_ = v1312
	var v1313 int32
	_ = v1313
	var v1316 int32
	_ = v1316
	var v1317 int32
	_ = v1317
	var v1318 int32
	_ = v1318
	var v1320 int32
	_ = v1320
	var v1323 int32
	_ = v1323
	var v1324 int32
	_ = v1324
	var v1327 int32
	_ = v1327
	var v1329 int32
	_ = v1329
	var v1333 int32
	_ = v1333
	var v1345 int32
	_ = v1345
	var v1348 int32
	_ = v1348
	var v1351 int32
	_ = v1351
	var v1354 int32
	_ = v1354
	var v1358 int32
	_ = v1358
	var v1373 int32
	_ = v1373
	var v1377 int32
	_ = v1377
	var v1378 int32
	_ = v1378
	var v1381 int32
	_ = v1381
	var v1384 int32
	_ = v1384
	var v1387 int64
	_ = v1387
	var v1388 int64
	_ = v1388
	var v1389 int32
	_ = v1389
	var v1390 int32
	_ = v1390
	var v1395 int32
	_ = v1395
	var v1400 int32
	_ = v1400
	var v1403 int32
	_ = v1403
	var v1404 int64
	_ = v1404
	var v1405 int64
	_ = v1405
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1412 int32
	_ = v1412
	var v1418 int32
	_ = v1418
	var v1419 int32
	_ = v1419
	var v1420 int32
	_ = v1420
	var v1423 int32
	_ = v1423
	var v1427 int32
	_ = v1427
	var v1428 int32
	_ = v1428
	var v1429 int32
	_ = v1429
	var v1430 int32
	_ = v1430
	var v1433 int32
	_ = v1433
	var v1436 int32
	_ = v1436
	var v1439 int32
	_ = v1439
	var v1440 int32
	_ = v1440
	var v1443 int32
	_ = v1443
	var v1444 int32
	_ = v1444
	var v1446 int32
	_ = v1446
	var v1447 int32
	_ = v1447
	var v1450 int32
	_ = v1450
	var v1451 int32
	_ = v1451
	var v1452 int32
	_ = v1452
	var v1456 int32
	_ = v1456
	var v1457 int32
	_ = v1457
	var v1458 int32
	_ = v1458
	var v1462 int32
	_ = v1462
	var v1463 int32
	_ = v1463
	var v1467 int32
	_ = v1467
	var v1468 int32
	_ = v1468
	var v1469 int32
	_ = v1469
	var v1474 int32
	_ = v1474
	v2 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 10676, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))) = uint8(v2)
	if v20 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v17 + int32(16)
	if int32(0) <= v566 {
		goto L126
	} else {
		goto L127
	}
L2:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 524, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2128, 4)))
	v563 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v19+int32(296), v560, base.F64_convert_i32_u(v561))
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L18
	} else {
		goto L125
	}
L3:
	;
	v541 = int32(-1)
	if v536 == int32(0) {
		v566 = v541
		goto L1
	} else {
		goto L124
	}
L4:
	;
	v523 = int32(0)
	F_my_error(m, int32(1964), v523, v523)
	mBase = m.M
	v526 = m.ExcPending
	if v526 != 0 {
		goto L18
	} else {
		goto L123
	}
L5:
	;
	v24 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v20, int32(88), 4)))))
	if v24 != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v333 = v2
	v338 = v19
	goto L7
L7:
	;
	v339 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 16275, 1))) = uint8(v339)
	v342 = F___pthread_mutex_lock(m, int32(27468596))
	mBase = m.M
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467244, 0, 4)))
	v347 = l0
	v348 = v20
	v352 = l0
	goto L78
L8:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 96, 4)))
	if v322 != 0 {
		goto L4
	} else {
		goto L77
	}
L9:
	;
	v25 = F___pthread_mutex_lock(m, v20)
	mBase = m.M
	v27 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v20, int32(88), 4)))))
	if v27 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))))
	if v307 != 0 {
		v566 = int32(0)
		goto L1
	} else {
		goto L76
	}
L12:
	;
	v301 = F___pthread_mutex_unlock(m, v20)
	mBase = m.M
	v302 = int32(0)
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))))
	if v303 == v302 {
		v317 = v2
		goto L8
	} else {
		goto L75
	}
L13:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 101, 1))))
	if v30 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 524, 4)))
	if v31 == int32(0) {
		v48 = v2
		goto L15
	} else {
		goto L16
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4))) = l0
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v52 = v20 + int32(28)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 16, 4)))
	m.T0[v60].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, v50, v52, v20, int32(18548040), v17+int32(4), int32(8800430), int32(8704568), int32(10312))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L18
	} else {
		goto L20
	}
L16:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4)))
	if v34 == int32(0) {
		v48 = v2
		goto L15
	} else {
		goto L17
	}
L17:
	;
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v19+int32(296), v34)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return int32(0)
L19:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 524, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4))) = int32(0)
	v48 = int32(1)
	goto L15
L20:
	;
	v64 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v20, int32(88), 4)))))
	if v64 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 80, 4)))
	if v185 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L22:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 20, 4)))
	m.T0[v178].(func(*base.Module, int32, int32, int32, int32, int32))(m, v171, v17+int32(4), int32(8800430), int32(8704568), int32(10357))
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L18
	} else {
		goto L44
	}
L23:
	;
	v129 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4))) = v129
	v131 = F___pthread_mutex_lock(m, v121)
	mBase = m.M
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 100, 1))))
	if v132 == v129 {
		goto L36
	} else {
		goto L37
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 92, 4))) = int32(0)
	goto L22
L25:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 10404, 4)))
	if v68 != 0 {
		v121 = v64
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v70 = v67
	goto L27
L27:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 10632, 4)))
	if v83 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v121 = v92
	goto L23
L29:
	;
	F__ZN10Apc_target20process_apc_requestsEb(m, v70+int32(10624), int32(0))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L18
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v90 = F___pthread_cond_timedwait(m, v52, v20, int32(0))
	mBase = m.M
	goto L33
L32:
	;
	goto L31
L33:
	;
	v92 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v20, int32(88), 4)))))
	if v92 == int32(0) {
		goto L24
	} else {
		goto L34
	}
L34:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 10404, 4)))
	if v96 == int32(0) {
		v70 = v95
		goto L27
	} else {
		goto L35
	}
L35:
	;
	goto L28
L36:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))))
	if v135 != int32(1) {
		goto L21
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v138 = F___pthread_mutex_unlock(m, v121)
	mBase = m.M
	goto L40
L39:
	;
	goto L38
L40:
	;
	v154 = F___pthread_cond_timedwait(m, v52, v20, int32(0))
	mBase = m.M
	goto L42
L41:
	;
	goto L22
L42:
	;
	v156 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v20, int32(88), 4)))))
	if v156 != 0 {
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v181 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))))
	if v181 == int32(0) {
		v317 = v48
		goto L8
	} else {
		goto L45
	}
L45:
	;
	v184 = int32(0)
	if v48 != 0 {
		v545 = v184
		goto L2
	} else {
		goto L46
	}
L46:
	;
	v566 = v184
	goto L1
L47:
	;
	v242 = int32(0)
	v243 = int32(88)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v20, int32(88), 4))), uint32(v242))
	v245 = F___pthread_mutex_unlock(m, v121)
	mBase = m.M
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v20, int32(88), 4))), uint32(v242))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 20, 4)))
	m.T0[v256].(func(*base.Module, int32, int32, int32, int32, int32))(m, v249, v17+int32(4), int32(8800430), int32(8704568), int32(10345))
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L18
	} else {
		goto L56
	}
L48:
	;
	if v185 == v20 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v225 = v121 + int32(80)
	goto L51
L50:
	;
	v192 = v185
	goto L52
L51:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = v226
	goto L47
L52:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 84, 4)))
	if v205 == int32(0) {
		goto L47
	} else {
		goto L54
	}
L53:
	;
	v225 = v192 + int32(84)
	goto L51
L54:
	;
	if v205 != v20 {
		v192 = v205
		goto L52
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 10408, 4)))
	if v261 != 0 {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v278 != 0 {
		goto L71
	} else {
		goto L72
	}
L58:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 4)))
	v278 = v262
	goto L57
L59:
	;
	goto L60
L60:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 10404, 4)))
	switch v264 - int32(4) {
	case 0, 1:
		goto L67
	default:
		goto L62
	case 4, 5:
		goto L66
	case 6:
		goto L64
	case 8, 9, 10, 11:
		v276 = int32(1927)
		goto L61
	case 12, 13:
		goto L65
	case 14, 15:
		goto L63
	}
L61:
	;
	v278 = v276
	goto L57
L62:
	;
	v276 = int32(0)
	goto L61
L63:
	;
	v278 = int32(1159)
	goto L57
L64:
	;
	v278 = int32(4052)
	goto L57
L65:
	;
	v278 = int32(1053)
	goto L57
L66:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 10446, 1))))
	if v270 != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v278 = int32(1317)
	goto L57
L68:
	;
	v271 = int32(4192)
	goto L70
L69:
	;
	v271 = int32(1969)
	goto L70
L70:
	;
	v278 = v271
	goto L57
L71:
	;
	v280 = v278
	goto L73
L72:
	;
	v280 = int32(1317)
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 96, 4))) = v280
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 2516, 4)))
	v284 = int32(1000)
	v287 = base.I32_div_s(v280-v284, v284)
	v288 = int32(2)
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283+v287<<(uint(v288)%32))), 0, 4)))
	v293 = base.I32_rem_s(v280, v284)
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291+v293<<(uint(v288)%32))), 0, 4)))
	F_my_message(m, v280, v297, int32(0))
	mBase = m.M
	v300 = m.ExcPending
	if v300 != 0 {
		goto L18
	} else {
		goto L74
	}
L74:
	;
	v536 = v48
	goto L3
L75:
	;
	v566 = v302
	goto L1
L76:
	;
	v317 = v2
	goto L8
L77:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v333 = v317
	v338 = v323
	goto L7
L78:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 8, 4)))
	v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 1214, 1))))
	if v360 != int32(1) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396236, 0, 4)))
	if v485 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L80:
	;
	if v348 == int32(0) {
		v460 = v347
		goto L93
	} else {
		goto L94
	}
L81:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 4, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 9936, 4)))
	v367 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 36, 1))))
	if v367 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v368 = int32(8)
	goto L84
L83:
	;
	v368 = int32(24)
	goto L84
L84:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+v368)), 0, 4)))
	if v370 == int32(0) {
		goto L80
	} else {
		goto L85
	}
L85:
	;
	v374 = v370
	goto L86
L86:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 4, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 72, 4)))
	if v388 != 0 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	goto L80
L88:
	;
	m.T0[v388].(func(*base.Module, int32, int32))(m, v363, v367)
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L18
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 4)))
	if v391 != 0 {
		v374 = v391
		goto L86
	} else {
		goto L92
	}
L91:
	;
	goto L90
L92:
	;
	goto L87
L93:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 4, 4)))
	v473 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 10466, 1))) = uint8(v473)
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4)))
	v476 = int32(27467244)
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467244, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = v477
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467244, 0, 4))) = v352
	if v460 != v352 {
		goto L106
	} else {
		goto L107
	}
L94:
	;
	v408 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 101, 1))) = uint8(v408)
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 80, 4)))
	if v410 == int32(0) {
		v460 = v347
		goto L93
	} else {
		goto L95
	}
L95:
	;
	v413 = F___pthread_mutex_lock(m, v348)
	mBase = m.M
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 80, 4)))
	if v414 != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v419 = v347
	v421 = v414
	v428 = v348 + int32(80)
	goto L99
L97:
	;
	v445 = v347
	goto L98
L98:
	;
	v457 = F___pthread_mutex_unlock(m, v348)
	mBase = m.M
	v460 = v445
	goto L93
L99:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 84, 4)))
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 92, 4)))
	if v432 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L100:
	;
	v445 = v441
	goto L98
L101:
	;
	if v431 != 0 {
		v419 = v441
		v421 = v431
		v428 = v442
		goto L99
	} else {
		goto L105
	}
L102:
	;
	v441 = v419
	v442 = v421 + int32(84)
	goto L101
L103:
	;
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 4))) = v431
	v438 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 39, 1))) = uint8(v438)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 4))) = v432
	v441 = v432
	v442 = v428
	goto L101
L105:
	;
	goto L100
L106:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 4, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 10676, 4)))
	v347 = v460
	v348 = v483
	v352 = v475
	goto L78
L107:
	;
	goto L108
L108:
	;
	goto L79
L109:
	;
	v516 = int32(0)
	v517 = base.B2i32(v344 == v516)
	v519 = F___pthread_mutex_unlock(m, int32(27468596))
	mBase = m.M
	if v333 == v516 {
		v566 = v517
		goto L1
	} else {
		goto L122
	}
L110:
	;
	if v344 == int32(0) {
		goto L109
	} else {
		goto L111
	}
L111:
	;
	v490 = int32(27468624)
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468624, 0, 4)))
	if v492 == int32(0) {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	goto L109
L113:
	;
	v496 = F___private_cond_signal(m, v490, int32(1))
	mBase = m.M
	goto L112
L114:
	;
	goto L115
L115:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468624, 12, 4)))
	if v497 != 0 {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v499 = int32(27468632)
	goto L119
L117:
	;
	goto L118
L118:
	;
	goto L112
L119:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468632, 0, 4)))
	v506 = base.AtomicRmwCmpxchg32(m, v499, int32(0), v502, v502+int32(1))
	if v502 != v506 {
		goto L119
	} else {
		goto L121
	}
L120:
	;
	F___wasilibc_futex_wake_wasix(m, v499, int32(1))
	mBase = m.M
	goto L118
L121:
	;
	goto L120
L122:
	;
	v545 = v517
	goto L2
L123:
	;
	v536 = v317
	goto L3
L124:
	;
	v545 = v541
	goto L2
L125:
	;
	v566 = v545
	goto L1
L126:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v566 != 0 {
		goto L131
	} else {
		goto L132
	}
L127:
	;
	goto L128
L128:
	;
	return int32(1)
L129:
	;
	v1373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1226, 1))))
	if v1373 != int32(1) {
		goto L317
	} else {
		goto L318
	}
L130:
	;
	v1073 = int32(27467304)
	v1075 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27467304, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27467304, 0, 8))) = v1075 + int64(1)
	v1079 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1214, 1))))
	if v1079 != int32(1) {
		goto L236
	} else {
		goto L237
	}
L131:
	;
	v586 = F___pthread_mutex_lock(m, int32(27464524))
	mBase = m.M
	v588 = F___pthread_mutex_lock(m, int32(27468596))
	mBase = m.M
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396236, 0, 4)))
	if v590 != 0 {
		goto L134
	} else {
		goto L135
	}
L132:
	;
	goto L133
L133:
	;
	v1030 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 39, 1))))
	if v1030 == int32(0) {
		goto L225
	} else {
		goto L226
	}
L134:
	;
	v591 = int32(0)
	v592 = m.G0
	v594 = v592 - int32(16)
	m.G0 = v594
	v597 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467244, 0, 4)))
	if v597 == v591 {
		v665 = v591
		goto L138
	} else {
		goto L139
	}
L135:
	;
	goto L136
L136:
	;
	v982 = int32(27467244)
	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467244, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467244, 0, 4))) = int32(0)
	v988 = F___pthread_mutex_unlock(m, int32(27468596))
	mBase = m.M
	if v983 != 0 {
		goto L217
	} else {
		goto L218
	}
L137:
	;
	m.G0 = v594 + int32(16)
	goto L136
L138:
	;
	v674 = F___pthread_mutex_unlock(m, int32(27464524))
	mBase = m.M
	v678 = m.G0
	v679 = int32(16)
	v680 = v678 - v679
	m.G0 = v680
	v683 = F___clock_gettime(m, int32(0), v680)
	mBase = m.M
	v684 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 0, 8)))
	v685 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 8, 4))))
	m.G0 = v680 + v679
	v692 = base.I64_div_u_s(v685, int64(1000))
	goto L152
L139:
	;
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396236, 0, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v601) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v609 = v597
	v613 = v591
	goto L143
L141:
	;
	goto L142
L142:
	;
	v653 = int32(27467320)
	v655 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27467320, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27467320, 0, 8))) = v655 + int64(1)
	goto L137
L143:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 4, 4)))
	v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 10467, 1))))
	if v622 == int32(1) {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	goto L142
L145:
	;
	v625 = int32(27467336)
	v627 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27467336, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27467336, 0, 8))) = v627 + int64(1)
	goto L137
L146:
	;
	goto L147
L147:
	;
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 0, 4)))
	if v631 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v665 = v613 + int32(1)
	goto L138
L149:
	;
	goto L150
L150:
	;
	v637 = v613 + int32(1)
	if v601-base.B2i32(v601 != int32(0)) != v637 {
		v609 = v631
		v613 = v637
		goto L143
	} else {
		goto L151
	}
L151:
	;
	goto L144
L152:
	;
	v695 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27396240, 0, 4))))
	v698 = (v684*int64(1000000) + v692 + v695) * int64(1000)
	v699 = int64(1000000000)
	v700 = base.I64_div_u_s(v698, v699)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 8))) = v700
	v704 = v698 - v700*v699
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 8, 4))) = uint32(v704)
	v707 = v597
	v712 = v665
	goto L154
L153:
	;
	v789 = v782 + int32(27464512)
	v790 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 0, 8))) = v790 + int64(1)
	v794 = int32(27464524)
	v801 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27464524, 0, 1))))
	if v801&int32(15) == int32(0) {
		goto L170
	} else {
		goto L171
	}
L154:
	;
	v722 = F___pthread_cond_timedwait(m, int32(27468624), int32(27468596), v594)
	mBase = m.M
	if v722 == int32(73) {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	v782 = int32(2808)
	goto L153
L156:
	;
	v782 = int32(2816)
	goto L153
L157:
	;
	goto L158
L158:
	;
	v726 = int32(2824)
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 4, 4)))
	v728 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727)), 10467, 1))))
	if v728 != 0 {
		v782 = v726
		goto L153
	} else {
		goto L159
	}
L159:
	;
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467244, 0, 4)))
	if v730 == int32(0) {
		v762 = v712
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396236, 0, 4)))
	if base.Ui32(v762) < base.Ui32(v771) {
		v707 = v730
		v712 = v762
		goto L154
	} else {
		goto L168
	}
L161:
	;
	if v730 == v707 {
		v762 = v712
		goto L160
	} else {
		goto L162
	}
L162:
	;
	v736 = v730
	v740 = v712
	goto L163
L163:
	;
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 4, 4)))
	v749 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v748)), 10467, 1))))
	if v749 != 0 {
		v782 = v726
		goto L153
	} else {
		goto L165
	}
L164:
	;
	v762 = v751
	goto L160
L165:
	;
	v751 = v740 + int32(1)
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 0, 4)))
	if v752 == int32(0) {
		v762 = v751
		goto L160
	} else {
		goto L166
	}
L166:
	;
	if v752 != v707 {
		v736 = v752
		v740 = v751
		goto L163
	} else {
		goto L167
	}
L167:
	;
	goto L164
L168:
	;
	goto L155
L169:
	;
	if v942 == int32(0) {
		goto L137
	} else {
		goto L216
	}
L170:
	;
	v807 = int32(10)
	v809 = base.AtomicRmwCmpxchg32(m, v794, int32(4), int32(0), v807)
	v942 = v809 & v807
	goto L169
L171:
	;
	goto L172
L172:
	;
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464524, 0, 4)))
	v813 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464524, 4, 4)))
	v815 = v813 & int32(1073741823)
	v816 = m.G1
	v819 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v816+int32(4))), 0, 4)))
	v820 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 20, 4)))
	if v815 != v820 {
		goto L177
	} else {
		goto L178
	}
L173:
	;
	v942 = v935
	goto L169
L174:
	;
	v935 = v929
	goto L173
L175:
	;
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464524, 16, 4))) = v905
	v908 = v819 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464524, 12, 4))) = v908
	v911 = int32(27464540)
	if v905 != v908 {
		goto L212
	} else {
		goto L213
	}
L176:
	;
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464524, 8, 4)))
	if v892 == int32(0) {
		v902 = v889
		goto L175
	} else {
		goto L208
	}
L177:
	;
	v845 = int32(56)
	if v815 == int32(1073741822) {
		v929 = v845
		goto L174
	} else {
		goto L184
	}
L178:
	;
	if v812&int32(8) == int32(0) {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	if v812&int32(3) != int32(1) {
		goto L177
	} else {
		goto L182
	}
L180:
	;
	v826 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464524, 20, 4)))
	if int32(0) <= v826 {
		goto L179
	} else {
		goto L181
	}
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464524, 20, 4))) = int32(0)
	v889 = v813 & int32(1073741824)
	goto L176
L182:
	;
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464524, 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v838) {
		v929 = int32(6)
		goto L174
	} else {
		goto L183
	}
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464524, 20, 4))) = v838 + int32(1)
	v935 = int32(0)
	goto L173
L184:
	;
	if v815 == int32(0) {
		goto L186
	} else {
		goto L187
	}
L185:
	;
	if v812&int32(128) != 0 {
		goto L191
	} else {
		goto L192
	}
L186:
	;
	if v813 == int32(0) {
		goto L185
	} else {
		goto L189
	}
L187:
	;
	goto L188
L188:
	;
	v935 = int32(10)
	goto L173
L189:
	;
	if v812&int32(4) != 0 {
		goto L185
	} else {
		goto L190
	}
L190:
	;
	goto L188
L191:
	;
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 76, 4)))
	if v857 == int32(0) {
		goto L194
	} else {
		goto L195
	}
L192:
	;
	v870 = v820
	goto L193
L193:
	;
	v875 = base.AtomicRmwCmpxchg32(m, v794, int32(4), v813, v870|v813&int32(1073741824))
	if v813 != v875 {
		goto L200
	} else {
		goto L201
	}
L194:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 76, 4))) = int32(-12)
	goto L196
L195:
	;
	goto L196
L196:
	;
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464524, 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 80, 4))) = int32(27464540)
	if v862 != 0 {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v868 = v820 | int32(-2147483648)
	goto L199
L198:
	;
	v868 = v820
	goto L199
L199:
	;
	v870 = v868
	goto L193
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 80, 4))) = int32(0)
	v879 = int32(12)
	if v812&v879 == v879 {
		goto L203
	} else {
		goto L204
	}
L201:
	;
	goto L202
L202:
	;
	if v812&int32(8) == int32(0) {
		v902 = v813
		goto L175
	} else {
		goto L207
	}
L203:
	;
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464524, 8, 4)))
	if v883 != 0 {
		v929 = v845
		goto L174
	} else {
		goto L206
	}
L204:
	;
	goto L205
L205:
	;
	v935 = int32(10)
	goto L173
L206:
	;
	goto L205
L207:
	;
	v889 = v813
	goto L176
L208:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 80, 4))) = int32(0)
	if v812&int32(4) != 0 {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v901 = int32(56)
	goto L211
L210:
	;
	v901 = int32(10)
	goto L211
L211:
	;
	v935 = v901
	goto L173
L212:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905-int32(4))), 0, 4))) = v911
	goto L214
L213:
	;
	goto L214
L214:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 72, 4))) = v911
	v917 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v819)), 80, 4))) = v917
	if v902 == v917 {
		v929 = v917
		goto L174
	} else {
		goto L215
	}
L215:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464524, 20, 4))) = int32(0)
	v929 = int32(62)
	goto L174
L216:
	;
	v945 = int32(27468596)
	v946 = F___pthread_mutex_unlock(m, v945)
	mBase = m.M
	v948 = F___pthread_mutex_lock(m, int32(27464524))
	mBase = m.M
	v950 = F___pthread_mutex_lock(m, v945)
	mBase = m.M
	goto L137
L217:
	;
	__phi991 = v983
	__phi992 = int32(0)
	v991 = __phi991
	v992 = __phi992
	goto L220
L218:
	;
	goto L219
L219:
	;
	F__ZN13MYSQL_BIN_LOG29trx_group_commit_with_enginesEPNS_18group_commit_entryES1_b(m, l0, v983, int32(0))
	mBase = m.M
	v1025 = m.ExcPending
	if v1025 != 0 {
		goto L18
	} else {
		goto L223
	}
L220:
	;
	v1004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 0, 4)))
	v1005 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 4, 4)))
	v1006 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1005)), 10466, 1))) = uint8(v1006)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 0, 4))) = v992
	if v1004 != 0 {
		__phi991 = v1004
		__phi992 = v991
		v991 = __phi991
		v992 = __phi992
		goto L220
	} else {
		goto L222
	}
L221:
	;
	goto L219
L222:
	;
	goto L221
L223:
	;
	v1027 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18558296, 0, 1))))
	if v1027 == int32(0) {
		goto L130
	} else {
		goto L224
	}
L224:
	;
	goto L129
L225:
	;
	v1033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1037 = v1033 + int32(16276)
	v1038 = F___pthread_mutex_lock(m, v1037)
	mBase = m.M
	v1039 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 16275, 1))))
	if v1039 == int32(0) {
		goto L229
	} else {
		goto L230
	}
L226:
	;
	goto L227
L227:
	;
	v1056 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18558296, 0, 1))))
	if v1056 != 0 {
		goto L129
	} else {
		goto L235
	}
L228:
	;
	goto L227
L229:
	;
	goto L232
L230:
	;
	goto L231
L231:
	;
	v1054 = F___pthread_mutex_unlock(m, v1037)
	mBase = m.M
	goto L228
L232:
	;
	v1047 = F_pthread_cond_wait(m, v1033+int32(16304), v1037)
	mBase = m.M
	v1048 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 16275, 1))))
	if v1048 != int32(1) {
		goto L232
	} else {
		goto L234
	}
L233:
	;
	goto L231
L234:
	;
	goto L233
L235:
	;
	v1058 = F___pthread_mutex_lock(m, int32(27468704))
	mBase = m.M
	goto L130
L236:
	;
	v1126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1225, 1))))
	if v1126 != 0 {
		goto L250
	} else {
		goto L251
	}
L237:
	;
	v1082 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v1082 != 0 {
		goto L236
	} else {
		goto L238
	}
L238:
	;
	v1083 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 9936, 4)))
	v1087 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))))
	if v1087 != 0 {
		goto L239
	} else {
		goto L240
	}
L239:
	;
	v1088 = int32(8)
	goto L241
L240:
	;
	v1088 = int32(24)
	goto L241
L241:
	;
	v1090 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1084+v1088)), 0, 4)))
	if v1090 == int32(0) {
		goto L236
	} else {
		goto L242
	}
L242:
	;
	v1095 = v1090
	goto L243
L243:
	;
	v1107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1095)), 4, 4)))
	v1108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1107)), 68, 4)))
	if v1108 != 0 {
		goto L245
	} else {
		goto L246
	}
L244:
	;
	goto L236
L245:
	;
	m.T0[v1108].(func(*base.Module, int32, int32))(m, v1083, v1087)
	mBase = m.M
	v1110 = m.ExcPending
	if v1110 != 0 {
		goto L18
	} else {
		goto L248
	}
L246:
	;
	goto L247
L247:
	;
	v1111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1095)), 0, 4)))
	if v1111 != 0 {
		v1095 = v1111
		goto L243
	} else {
		goto L249
	}
L248:
	;
	goto L247
L249:
	;
	goto L244
L250:
	;
	v1221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v1221 == int32(0) {
		goto L277
	} else {
		goto L278
	}
L251:
	;
	v1128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v1128 == int32(0) {
		goto L250
	} else {
		goto L252
	}
L252:
	;
	v1132 = int32(8)
	v1133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1213, 1))))
	if v1133 != int32(1) {
		v1173 = v1132
		goto L256
	} else {
		goto L257
	}
L253:
	;
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v1200 != 0 {
		goto L250
	} else {
		goto L274
	}
L254:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 208, 1))) = uint8(v1197)
	goto L253
L255:
	;
	v1175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 184, 4)))
	if v1175 != 0 {
		goto L270
	} else {
		goto L271
	}
L256:
	;
	v1174 = v584 + v1173
	goto L255
L257:
	;
	v1136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1212, 1))))
	if v1136 != int32(1) {
		goto L258
	} else {
		goto L259
	}
L258:
	;
	v1173 = int32(272)
	goto L256
L259:
	;
	v1139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 232, 4)))
	if v1139 == int32(0) {
		goto L261
	} else {
		goto L262
	}
L260:
	;
	v1159 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 528, 4))))
	v1160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 272, 8)))
	v1161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 312, 4)))
	v1162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 304, 4)))
	if v1159 == v1160+base.I64_extend_i32_s(v1161-v1162) {
		v1173 = v1132
		goto L256
	} else {
		goto L268
	}
L261:
	;
	v1142 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 264, 4))))
	v1143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 8, 8)))
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 48, 4)))
	v1145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 40, 4)))
	if v1142 == v1143+base.I64_extend_i32_s(v1144-v1145) {
		goto L258
	} else {
		goto L264
	}
L262:
	;
	goto L263
L263:
	;
	v1158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 496, 4)))
	if v1158 != 0 {
		goto L258
	} else {
		goto L267
	}
L264:
	;
	v1150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 236, 1))))
	if v1150&int32(10) == int32(0) {
		goto L258
	} else {
		goto L265
	}
L265:
	;
	v1155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 496, 4)))
	if v1155 == int32(0) {
		goto L260
	} else {
		goto L266
	}
L266:
	;
	goto L258
L267:
	;
	goto L260
L268:
	;
	v1167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 500, 1))))
	if v1167&int32(10) == int32(0) {
		v1173 = v1132
		goto L256
	} else {
		goto L269
	}
L269:
	;
	goto L258
L270:
	;
	v1176 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1227, 1))) = uint8(v1176)
	v1197 = int32(0)
	goto L254
L271:
	;
	goto L272
L272:
	;
	v1179 = int32(1)
	v1180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1227, 1))))
	if v1180 != v1179 {
		goto L253
	} else {
		goto L273
	}
L273:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 548, 8))) = int64(7235411361152596301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 544, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 536, 8))) = int64(85899345921)
	v1189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1216, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 560, 8))) = v1189
	v1192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395832, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 556, 4))) = v1192
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 184, 4))) = v584 + int32(536)
	v1197 = v1179
	goto L254
L274:
	;
	v1203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v1208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1207)), 176, 4)))
	v1209 = m.T0[v1208].(func(*base.Module, int32, int32, int32) int32)(m, v1174, v1174+int32(160), v1203+int32(16360))
	mBase = m.M
	v1210 = m.ExcPending
	if v1210 != 0 {
		goto L18
	} else {
		goto L275
	}
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1209
	if v1209 != 0 {
		goto L250
	} else {
		goto L276
	}
L276:
	;
	v1212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 160, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 680, 8))) = v1212
	v1214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1174)), 168, 8)))
	v1215 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1226, 1))) = uint8(v1215)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1192, 8))) = v1214
	goto L250
L277:
	;
	v1225 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27467248, 0, 1))) = uint8(v1225)
	v1227 = int32(27467252)
	v1229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467252, 0, 4)))
	if v1229 == v1225 {
		goto L281
	} else {
		goto L282
	}
L278:
	;
	goto L279
L279:
	;
	v1254 = F___pthread_mutex_unlock(m, int32(27468704))
	mBase = m.M
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 10676, 4)))
	if v1256 == int32(0) {
		goto L290
	} else {
		goto L291
	}
L280:
	;
	goto L279
L281:
	;
	v1233 = F___private_cond_signal(m, v1227, int32(1))
	mBase = m.M
	goto L280
L282:
	;
	goto L283
L283:
	;
	v1234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467252, 12, 4)))
	if v1234 != 0 {
		goto L284
	} else {
		goto L285
	}
L284:
	;
	v1236 = int32(27467260)
	goto L287
L285:
	;
	goto L286
L286:
	;
	goto L280
L287:
	;
	v1239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467260, 0, 4)))
	v1243 = base.AtomicRmwCmpxchg32(m, v1236, int32(0), v1239, v1239+int32(1))
	if v1239 != v1243 {
		goto L287
	} else {
		goto L289
	}
L288:
	;
	F___wasilibc_futex_wake_wasix(m, v1236, int32(1))
	mBase = m.M
	goto L286
L289:
	;
	goto L288
L290:
	;
	if v1221 != 0 {
		goto L303
	} else {
		goto L304
	}
L291:
	;
	v1259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 80, 4)))
	if v1259 == int32(0) {
		goto L290
	} else {
		goto L292
	}
L292:
	;
	v1262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 102, 1))))
	if v1265 == int32(0) {
		goto L294
	} else {
		goto L295
	}
L293:
	;
	goto L290
L294:
	;
	v1268 = F___pthread_mutex_lock(m, v1256)
	mBase = m.M
	v1269 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 100, 1))) = uint8(v1269)
	v1271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 80, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 80, 4))) = int32(0)
	v1274 = F___pthread_mutex_unlock(m, v1256)
	mBase = m.M
	if v1271 != 0 {
		goto L297
	} else {
		goto L298
	}
L295:
	;
	goto L296
L296:
	;
	goto L293
L297:
	;
	v1277 = v1271
	goto L300
L298:
	;
	goto L299
L299:
	;
	v1293 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1256)), 100, 1))) = uint8(v1293)
	goto L296
L300:
	;
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1277)), 84, 4)))
	v1280 = F___pthread_mutex_lock(m, v1277)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1277)), 96, 4))) = v1262
	v1282 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1277, int32(88), 4))), uint32(v1282))
	v1287 = F_pthread_cond_signal(m, v1277+int32(28))
	mBase = m.M
	v1288 = F___pthread_mutex_unlock(m, v1277)
	mBase = m.M
	if v1279 != 0 {
		v1277 = v1279
		goto L300
	} else {
		goto L302
	}
L301:
	;
	goto L299
L302:
	;
	goto L301
L303:
	;
	v1299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 4, 4)))
	v1300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1221)), 39, 1))))
	if v1300 == int32(1) {
		goto L306
	} else {
		goto L307
	}
L304:
	;
	goto L305
L305:
	;
	v1324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 38, 1))))
	if v1324 != int32(1) {
		goto L129
	} else {
		goto L311
	}
L306:
	;
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 10676, 4)))
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v1305 = F___pthread_mutex_lock(m, v1303)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1303)), 96, 4))) = v1304
	v1307 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1303, int32(88), 4))), uint32(v1307))
	v1312 = F_pthread_cond_signal(m, v1303+int32(28))
	mBase = m.M
	v1313 = F___pthread_mutex_unlock(m, v1303)
	mBase = m.M
	goto L309
L307:
	;
	goto L308
L308:
	;
	v1316 = v1299 + int32(16276)
	v1317 = F___pthread_mutex_lock(m, v1316)
	mBase = m.M
	v1318 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 16275, 1))) = uint8(v1318)
	v1320 = F___pthread_mutex_unlock(m, v1316)
	mBase = m.M
	v1323 = F_pthread_cond_signal(m, v1299+int32(16304))
	mBase = m.M
	goto L310
L309:
	;
	goto L129
L310:
	;
	goto L129
L311:
	;
	v1327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v1329 = F___pthread_mutex_lock(m, int32(27465680))
	mBase = m.M
	v1333 = int32(27467360)
	goto L312
L312:
	;
	v1345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 4)))
	v1348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1345)), 20, 4)))
	if v1348 != v1327 {
		v1333 = v1345 + int32(8)
		goto L312
	} else {
		goto L314
	}
L313:
	;
	v1351 = F___pthread_mutex_unlock(m, int32(27465680))
	mBase = m.M
	F__Z28ha_commit_checkpoint_requestPvPFvS_E(m, v1345, int32(9371))
	mBase = m.M
	v1354 = m.ExcPending
	if v1354 != 0 {
		goto L18
	} else {
		goto L315
	}
L314:
	;
	goto L313
L315:
	;
	F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m, int32(27464512), v1327, int32(1))
	mBase = m.M
	v1358 = m.ExcPending
	if v1358 != 0 {
		goto L18
	} else {
		goto L316
	}
L316:
	;
	goto L129
L317:
	;
	v1433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 41, 1))))
	if v1433 == int32(1) {
		goto L336
	} else {
		goto L337
	}
L318:
	;
	v1377 = int32(8)
	v1378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1213, 1))))
	if v1378 != int32(1) {
		v1418 = v1377
		goto L320
	} else {
		goto L321
	}
L319:
	;
	v1420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v1420 != 0 {
		goto L317
	} else {
		goto L334
	}
L320:
	;
	v1419 = v584 + v1418
	goto L319
L321:
	;
	v1381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1212, 1))))
	if v1381 != int32(1) {
		goto L322
	} else {
		goto L323
	}
L322:
	;
	v1418 = int32(272)
	goto L320
L323:
	;
	v1384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 232, 4)))
	if v1384 == int32(0) {
		goto L325
	} else {
		goto L326
	}
L324:
	;
	v1404 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 528, 4))))
	v1405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 272, 8)))
	v1406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 312, 4)))
	v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 304, 4)))
	if v1404 == v1405+base.I64_extend_i32_s(v1406-v1407) {
		v1418 = v1377
		goto L320
	} else {
		goto L332
	}
L325:
	;
	v1387 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 264, 4))))
	v1388 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 8, 8)))
	v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 48, 4)))
	v1390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 40, 4)))
	if v1387 == v1388+base.I64_extend_i32_s(v1389-v1390) {
		goto L322
	} else {
		goto L328
	}
L326:
	;
	goto L327
L327:
	;
	v1403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 496, 4)))
	if v1403 != 0 {
		goto L322
	} else {
		goto L331
	}
L328:
	;
	v1395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 236, 1))))
	if v1395&int32(10) == int32(0) {
		goto L322
	} else {
		goto L329
	}
L329:
	;
	v1400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 496, 4)))
	if v1400 == int32(0) {
		goto L324
	} else {
		goto L330
	}
L330:
	;
	goto L322
L331:
	;
	goto L324
L332:
	;
	v1412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 500, 1))))
	if v1412&int32(10) == int32(0) {
		v1418 = v1377
		goto L320
	} else {
		goto L333
	}
L333:
	;
	goto L322
L334:
	;
	v1423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v1428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1427)), 180, 4)))
	v1429 = m.T0[v1428].(func(*base.Module, int32, int32, int32) int32)(m, v1419, v1419+int32(160), v1423+int32(16360))
	mBase = m.M
	v1430 = m.ExcPending
	if v1430 != 0 {
		goto L18
	} else {
		goto L335
	}
L335:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v1429
	goto L317
L336:
	;
	v1436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 1213, 1))))
	if v1439 != 0 {
		goto L339
	} else {
		goto L340
	}
L337:
	;
	goto L338
L338:
	;
	v1447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v1447 == int32(0) {
		goto L343
	} else {
		goto L344
	}
L339:
	;
	v1440 = int32(432)
	goto L341
L340:
	;
	v1440 = int32(168)
	goto L341
L341:
	;
	v1443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v1444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1443)), 184, 4)))
	m.T0[v1444].(func(*base.Module, int32, int32))(m, v1436, v584+v1440)
	mBase = m.M
	v1446 = m.ExcPending
	if v1446 != 0 {
		goto L18
	} else {
		goto L342
	}
L342:
	;
	goto L338
L343:
	;
	v1450 = int32(0)
	v1451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1451)), 10676, 4)))
	if v1452 == v1450 {
		v1469 = v1450
		goto L346
	} else {
		goto L347
	}
L344:
	;
	goto L345
L345:
	;
	F__ZN13MYSQL_BIN_LOG30write_transaction_handle_errorEPNS_18group_commit_entryE(m, l0)
	mBase = m.M
	v1474 = m.ExcPending
	if v1474 != 0 {
		goto L18
	} else {
		goto L354
	}
L346:
	;
	return base.B2i32(v1469 != int32(0))
L347:
	;
	v1456 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v1452, int32(88), 4)))))
	if v1456 != 0 {
		goto L348
	} else {
		goto L349
	}
L348:
	;
	v1457 = F__ZN15wait_for_commit22wait_for_prior_commit2EP3THDb(m, v1452, v1451)
	mBase = m.M
	v1458 = m.ExcPending
	if v1458 != 0 {
		goto L18
	} else {
		goto L351
	}
L349:
	;
	goto L350
L350:
	;
	v1462 = int32(0)
	v1463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 96, 4)))
	if v1463 == v1462 {
		v1469 = v1462
		goto L346
	} else {
		goto L352
	}
L351:
	;
	return base.B2i32(v1457 != int32(0))
L352:
	;
	F__ZN15wait_for_commit18prior_commit_errorEP3THD(m, v1451)
	mBase = m.M
	v1467 = m.ExcPending
	if v1467 != 0 {
		goto L18
	} else {
		goto L353
	}
L353:
	;
	v1468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1452)), 96, 4)))
	v1469 = v1468
	goto L346
L354:
	;
	goto L128
}
func F__ZN13MYSQL_BIN_LOG5writeEP9Log_eventPc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v41 int32
	_ = v41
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
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int64
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int64
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int64
	_ = v177
	var v178 int64
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v232 int64
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v241 int64
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v266 int64
	_ = v266
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int64
	_ = v294
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int64
	_ = v312
	var v314 int64
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v339 int64
	_ = v339
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int64
	_ = v367
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v381 int32
	_ = v381
	var v386 int64
	_ = v386
	var v387 int64
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v412 int64
	_ = v412
	var v417 int32
	_ = v417
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int64
	_ = v439
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v472 int32
	_ = v472
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int64
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v538 int64
	_ = v538
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550, v550__h uint64
	_, _ = v550, v550__h
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int64
	_ = v579
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v596 int32
	_ = v596
	var v602 int32
	_ = v602
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v632 int32
	_ = v632
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v665 int32
	_ = v665
	var v672 int32
	_ = v672
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v683 int64
	_ = v683
	var v684 int32
	_ = v684
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v692 int64
	_ = v692
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v710 int64
	_ = v710
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v722 int32
	_ = v722
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v734 int32
	_ = v734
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
	var v751 int32
	_ = v751
	var v754 int32
	_ = v754
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v765 int32
	_ = v765
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v789 int32
	_ = v789
	var v791 int32
	_ = v791
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v795 int32
	_ = v795
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int64
	_ = v800
	var v802 int64
	_ = v802
	var v805 int32
	_ = v805
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v808 int32
	_ = v808
	var v809 int64
	_ = v809
	var v814 int32
	_ = v814
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v825 int32
	_ = v825
	var v830 int32
	_ = v830
	var v831 int32
	_ = v831
	var v838 int64
	_ = v838
	var v841 int32
	_ = v841
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v850 int64
	_ = v850
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v860 int32
	_ = v860
	var v867 int32
	_ = v867
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v873 int32
	_ = v873
	var v874 int32
	_ = v874
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v879 int32
	_ = v879
	var v881 int32
	_ = v881
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v892 int32
	_ = v892
	var v894 int32
	_ = v894
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v901 int32
	_ = v901
	var v904 int32
	_ = v904
	var v908 int32
	_ = v908
	var v919 int32
	_ = v919
	var v920 int32
	_ = v920
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v929 int32
	_ = v929
	var v930 int32
	_ = v930
	var v932 int32
	_ = v932
	var v935 int32
	_ = v935
	var v938 int64
	_ = v938
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v945 int32
	_ = v945
	var v946 int32
	_ = v946
	var v947 int32
	_ = v947
	var v949 int32
	_ = v949
	var v953 int32
	_ = v953
	var v957 int32
	_ = v957
	var v991 int32
	_ = v991
	var v993 int32
	_ = v993
	var v1003 int32
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1012 int32
	_ = v1012
	var v1013 int32
	_ = v1013
	var v1030 int32
	_ = v1030
	var v1033 int64
	_ = v1033
	var v1034 int64
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1041 int32
	_ = v1041
	var v1047 int32
	_ = v1047
	var v1051 int32
	_ = v1051
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1058 int32
	_ = v1058
	var v1062 int32
	_ = v1062
	v2 = int32(0)
	v22 = m.G0
	v24 = v22 - int32(448)
	m.G0 = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1906, 4)))
	if v27&int32(134218240) == v2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10544, 1))))
	if v43 == int32(1) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v41 = base.B2i32(v32 == int32(3))
	v42 = base.B2i32(v32 == int32(2))
	goto L1
L3:
	;
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(2)
	v41 = v2
	v42 = int32(1)
	goto L1
L5:
	;
	m.G0 = v24 + int32(448)
	return v1062
L6:
	;
	F__ZN9Event_log15set_write_errorEP3THDb(m, int32(27464520), v26, v993)
	mBase = m.M
	v1003 = m.ExcPending
	if v1003 != 0 {
		goto L16
	} else {
		goto L272
	}
L7:
	;
	v1062 = int32(0)
	goto L5
L8:
	;
	v46 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10545, 1))) = uint8(v46)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10546, 1))))
	v49 = v48 | v42
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10546, 1))) = uint8(v49)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7536, 4)))
	if v51 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v68 = F__ZN3THD31binlog_flush_pending_rows_eventEbb(m, v26, v67, v42)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v59 = int32(0)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 232, 4)))
	if v60 == v59 {
		v67 = v59
		goto L11
	} else {
		goto L15
	}
L13:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 4, 4)))
	if v55 != int32(55) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v67 = int32(1)
	goto L11
L15:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 16, 4)))
	v67 = base.B2i32(v64 != int32(0))
	goto L11
L16:
	;
	return int32(0)
L17:
	;
	if v68 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v1062 = int32(1)
	goto L5
L19:
	;
	goto L20
L20:
	;
	v73 = int32(1)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465452, 0, 4)))
	if v75 == v73 {
		v1062 = v73
		goto L5
	} else {
		goto L21
	}
L21:
	;
	if v41 != 0 {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	if v665 != 0 {
		v991 = v234
		v993 = v231
		goto L6
	} else {
		goto L271
	}
L23:
	;
	v689 = int32(0)
	v691 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v691 != 0 {
		goto L188
	} else {
		goto L189
	}
L24:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 9620, 4)))
	if v235 == int32(2) {
		goto L73
	} else {
		goto L74
	}
L25:
	;
	v226 = v221
	v228 = v224
	v230 = v222
	v231 = v223
	v232 = int64(0)
	v233 = v2
	v234 = v221
	goto L24
L26:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v79 != 0 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	v160 = F__ZN3THD21binlog_setup_trx_dataEv(m, v26)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L16
	} else {
		goto L54
	}
L29:
	;
	v80 = F__ZN3THD21binlog_setup_trx_dataEv(m, v26)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L16
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v89 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = int32(-1)
	v96 = int32(8951523)
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v24+int32(24), v89, v96, v96, int32(13), int32(2), int32(8704568), int32(8840))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L16
	} else {
		goto L34
	}
L32:
	;
	if v80 == int32(0) {
		v1062 = v73
		goto L5
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(1)
	v221 = v80 + int32(8)
	v222 = v80
	v223 = v2
	v224 = int32(0)
	goto L25
L34:
	;
	v105 = v26 + int32(296)
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2128, 4)))
	v110 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v105, v24+int32(24), base.F64_convert_i32_u(v108))
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L16
	} else {
		goto L35
	}
L35:
	;
	if v110 != 0 {
		v1062 = v73
		goto L5
	} else {
		goto L36
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 524, 4))) = v24 + int32(24)
	v115 = F__ZN3THD21wait_for_prior_commitEb(m, v26)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L16
	} else {
		goto L37
	}
L37:
	;
	if v115 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4)))
	if v117 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L40
L40:
	;
	v122 = int32(27465288)
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465392, 0, 4)))
	if v126 == int32(2) {
		goto L45
	} else {
		goto L46
	}
L41:
	;
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v105, v117)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L16
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 524, 4))) = int32(0)
	v1062 = v73
	goto L5
L44:
	;
	goto L43
L45:
	;
	v129 = int32(40)
	goto L47
L46:
	;
	v129 = int32(16)
	goto L47
L47:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v129)), 0, 4)))
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 8)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465316, 0, 4)))
	v137 = F___pthread_mutex_lock(m, int32(27464524))
	mBase = m.M
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468056, 0, 4)))
	v142 = int32(0)
	v148 = F__ZN13MYSQL_BIN_LOG16write_gtid_eventEP3THDP17binlog_cache_databbybbb(m, v26, v142, int32(1), v42, int64(0), v142, v142, v142)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L16
	} else {
		goto L48
	}
L48:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4)))
	if v150 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v105, v150)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L16
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v153 = v133 + base.I64_extend_i32_s(v131-v135)
	v154 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 524, 4))) = v154
	v156 = int32(1)
	if v148 == v154 {
		v226 = v122
		v228 = v156
		v230 = v2
		v231 = v2
		v232 = v153
		v233 = v141
		v234 = v154
		goto L24
	} else {
		goto L53
	}
L52:
	;
	goto L51
L53:
	;
	v672 = v122
	v675 = v156
	v677 = v2
	v679 = v2
	v681 = v2
	v683 = v153
	v684 = v141
	goto L23
L54:
	;
	if v160 == int32(0) {
		v991 = v2
		v993 = v2
		goto L6
	} else {
		goto L55
	}
L55:
	;
	v164 = int32(272)
	v165 = int32(1)
	if v42 != 0 {
		v196 = v164
		v198 = v165
		goto L57
	} else {
		goto L58
	}
L56:
	;
	F__ZN3THD27binlog_start_trans_and_stmtEv(m, v26)
	mBase = m.M
	v218 = m.ExcPending
	if v218 != 0 {
		goto L16
	} else {
		goto L71
	}
L57:
	;
	v199 = v196 + v160
	if v198 == int32(0) {
		v215 = v199
		v216 = v198
		goto L56
	} else {
		goto L69
	}
L58:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468872, 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v167<<(uint(int32(5))%32))), 7552, 4)))
	goto L59
L59:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 9620, 4)))
	if v172 == int32(2) {
		goto L61
	} else {
		goto L62
	}
L60:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 500, 4)))
	v192 = v190 & int32(10)
	if v192 != 0 {
		goto L66
	} else {
		goto L67
	}
L61:
	;
	v215 = v160 + int32(8)
	v216 = int32(0)
	goto L56
L62:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2455, 1))))
	if v175 != 0 {
		goto L61
	} else {
		goto L63
	}
L63:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 496, 4)))
	if v176 != 0 {
		v196 = v164
		v198 = v165
		goto L57
	} else {
		goto L64
	}
L64:
	;
	v177 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 528, 4))))
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 272, 8)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 312, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 304, 4)))
	if v177 != v178+base.I64_extend_i32_s(v179-v180) {
		goto L60
	} else {
		goto L65
	}
L65:
	;
	goto L61
L66:
	;
	v193 = int32(272)
	goto L68
L67:
	;
	v193 = int32(8)
	goto L68
L68:
	;
	v196 = v193
	v198 = base.B2i32(v192 != int32(0))
	goto L57
L69:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 48, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 112, 4)))
	if v203&int32(136) == int32(0) {
		v215 = v199
		v216 = v198
		goto L56
	} else {
		goto L70
	}
L70:
	;
	v208 = int32(1)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 9936, 4)))
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 32, 4))) = v210 | v208
	v215 = v199
	v216 = v208
	goto L56
L71:
	;
	v221 = v215
	v222 = v160
	v223 = v216
	v224 = int32(0)
	goto L25
L72:
	;
	if v41 == int32(0) {
		goto L22
	} else {
		goto L187
	}
L73:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v632 == int32(3) {
		goto L182
	} else {
		goto L183
	}
L74:
	;
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10016, 1))))
	if v238 != int32(1) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10032, 4)))
	if v308 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L76:
	;
	v241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10000, 8)))
	v243 = v24 + int32(24)
	v244 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 52, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 48, 4))) = v244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 28, 4))) = v244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 16, 4))) = v244
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = int32(16749940)
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 36, 4))) = v256
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 20, 4))) = v258
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7420, 4)))
	if v42 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v273 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 64, 1))) = uint8(v273)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 56, 8))) = v241
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = int32(16753028)
	goto L81
L78:
	;
	v263 = int32(2)
	goto L80
L79:
	;
	v263 = int32(1)
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 44, 4))) = v263
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 24, 4))) = v260
	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1904, 8)))
	v271 = base.I32_wrap_i64(int64(base.Ui64(v266)>>(uint(int64(22))%64))) & int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 40, 2))) = uint16(v271)
	goto L77
L81:
	;
	if v228 != 0 {
		goto L87
	} else {
		goto L88
	}
L82:
	;
	v300 = F__ZN9Log_eventD2Ev(m, v243)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L16
	} else {
		goto L94
	}
L83:
	;
	v293 = int32(m.ExcTag)
	v294 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v297 = F__ZN9Log_eventD2Ev(m, v243)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L16
	} else {
		goto L93
	}
L84:
	;
	v291 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, int32(27464520), v243, v290, v234, v226)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L83
	} else {
		goto L92
	}
L85:
	;
	v286 = int32(0)
	if v234 == v286 {
		v290 = v286
		goto L84
	} else {
		goto L91
	}
L86:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
	v290 = v285
	goto L84
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 44, 4))) = int32(3)
	goto L86
L88:
	;
	goto L89
L89:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 44, 4)))
	if v281 != int32(3) {
		goto L85
	} else {
		goto L90
	}
L90:
	;
	goto L86
L91:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 232, 4)))
	v290 = v289
	goto L84
L92:
	;
	goto L82
L93:
	;
	{
		m.ExcTag = uint32(v293)
		m.ExcVals[0] = uint64(v294)
		m.ExcPending = 1
	}
	goto L16
L94:
	;
	if v291 == int32(0) {
		goto L75
	} else {
		goto L95
	}
L95:
	;
	v665 = int32(1)
	goto L72
L96:
	;
	v381 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 180, 1))))
	if v381&int32(1) == int32(0) {
		goto L120
	} else {
		goto L121
	}
L97:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10020, 4)))
	if v311 != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v312 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 8)))
	v314 = v312
	goto L100
L99:
	;
	v314 = int64(0)
	goto L100
L100:
	;
	v316 = v24 + int32(24)
	v317 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 52, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 48, 4))) = v317
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 28, 4))) = v317
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 16, 4))) = v317
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4))) = int32(16749940)
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 36, 4))) = v329
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 20, 4))) = v331
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7420, 4)))
	if v42 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v346 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 64, 1))) = uint8(v346)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 56, 8))) = v314
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 4))) = int32(16753028)
	goto L105
L102:
	;
	v336 = int32(2)
	goto L104
L103:
	;
	v336 = int32(1)
	goto L104
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 44, 4))) = v336
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 24, 4))) = v333
	v339 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1904, 8)))
	v344 = base.I32_wrap_i64(int64(base.Ui64(v339)>>(uint(int64(22))%64))) & int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 40, 2))) = uint16(v344)
	goto L101
L105:
	;
	if v228 != 0 {
		goto L111
	} else {
		goto L112
	}
L106:
	;
	v373 = F__ZN9Log_eventD2Ev(m, v316)
	mBase = m.M
	v374 = m.ExcPending
	if v374 != 0 {
		goto L16
	} else {
		goto L118
	}
L107:
	;
	v366 = int32(m.ExcTag)
	v367 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v370 = F__ZN9Log_eventD2Ev(m, v316)
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L16
	} else {
		goto L117
	}
L108:
	;
	v364 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, int32(27464520), v316, v363, v234, v226)
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L107
	} else {
		goto L116
	}
L109:
	;
	v359 = int32(0)
	if v234 == v359 {
		v363 = v359
		goto L108
	} else {
		goto L115
	}
L110:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
	v363 = v358
	goto L108
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 44, 4))) = int32(3)
	goto L110
L112:
	;
	goto L113
L113:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 44, 4)))
	if v354 != int32(3) {
		goto L109
	} else {
		goto L114
	}
L114:
	;
	goto L110
L115:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 232, 4)))
	v363 = v362
	goto L108
L116:
	;
	goto L106
L117:
	;
	{
		m.ExcTag = uint32(v366)
		m.ExcVals[0] = uint64(v367)
		m.ExcPending = 1
	}
	goto L16
L118:
	;
	if v364 == int32(0) {
		goto L96
	} else {
		goto L119
	}
L119:
	;
	v665 = int32(1)
	goto L72
L120:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10372, 4)))
	if v454 == int32(0) {
		goto L73
	} else {
		goto L141
	}
L121:
	;
	v386 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10212, 4))))
	v387 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10216, 4))))
	v389 = v24 + int32(24)
	v390 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 52, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 48, 4))) = v390
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 28, 4))) = v390
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 16, 4))) = v390
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4))) = int32(16749940)
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 36, 4))) = v402
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 20, 4))) = v404
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7420, 4)))
	if v42 != 0 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 64, 8))) = v387
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 56, 8))) = v386
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4))) = int32(16753112)
	goto L126
L123:
	;
	v409 = int32(2)
	goto L125
L124:
	;
	v409 = int32(1)
	goto L125
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 44, 4))) = v409
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 24, 4))) = v406
	v412 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1904, 8)))
	v417 = base.I32_wrap_i64(int64(base.Ui64(v412)>>(uint(int64(22))%64))) & int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 40, 2))) = uint16(v417)
	goto L122
L126:
	;
	if v228 != 0 {
		goto L132
	} else {
		goto L133
	}
L127:
	;
	v445 = F__ZN9Log_eventD2Ev(m, v389)
	mBase = m.M
	v446 = m.ExcPending
	if v446 != 0 {
		goto L16
	} else {
		goto L139
	}
L128:
	;
	v438 = int32(m.ExcTag)
	v439 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v442 = F__ZN9Log_eventD2Ev(m, v389)
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L16
	} else {
		goto L138
	}
L129:
	;
	v436 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, int32(27464520), v389, v435, v234, v226)
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L128
	} else {
		goto L137
	}
L130:
	;
	v431 = int32(0)
	if v234 == v431 {
		v435 = v431
		goto L129
	} else {
		goto L136
	}
L131:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
	v435 = v430
	goto L129
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 44, 4))) = int32(3)
	goto L131
L133:
	;
	goto L134
L134:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 44, 4)))
	if v426 != int32(3) {
		goto L130
	} else {
		goto L135
	}
L135:
	;
	goto L131
L136:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 232, 4)))
	v435 = v434
	goto L129
L137:
	;
	goto L127
L138:
	;
	{
		m.ExcTag = uint32(v438)
		m.ExcVals[0] = uint64(v439)
		m.ExcPending = 1
	}
	goto L16
L139:
	;
	if v436 == int32(0) {
		goto L120
	} else {
		goto L140
	}
L140:
	;
	v665 = int32(1)
	goto L72
L141:
	;
	v458 = v26 + int32(10368)
	v460 = v24 + int32(80)
	v472 = v2
	goto L142
L142:
	;
	v483 = v24 + int32(20)
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 4, 4)))
	if base.Ui32(v485) <= base.Ui32(v472) {
		goto L146
	} else {
		goto L147
	}
L143:
	;
	v665 = int32(1)
	goto L72
L144:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 4)))
	v505 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504)), 8, 8)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 4, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 8, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 12, 4)))
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 16, 4)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 296, 4)))
	m.T0[v511].(func(*base.Module, int32, int32, int32))(m, v24, v508, v509)
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L16
	} else {
		goto L151
	}
L145:
	;
	goto L144
L146:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 16, 4)))
	if v487 == int32(0) {
		goto L145
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 16, 4)))
	if v492 == int32(0) {
		goto L145
	} else {
		goto L150
	}
L149:
	;
	base.MemoryFill(m, v483, int32(0), v487)
	goto L144
L150:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 4)))
	base.MemoryCopy(m, v483, v495+v472*v492, v492)
	goto L145
L151:
	;
	v515 = v24 + int32(24)
	v516 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 52, 4))) = v26
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 48, 4))) = v516
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 28, 4))) = v516
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 16, 4))) = v516
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 8, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 4))) = int32(16749940)
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2352, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 36, 4))) = v528
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 20, 4))) = v530
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7420, 4)))
	if v42 != 0 {
		goto L153
	} else {
		goto L154
	}
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 4))) = int32(16753400)
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 16, 4))) = v547
	v549 = int32(0)
	base.Simd_p_fx0(m, v24, v460)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 117, 1))) = uint8(v549)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 112, 4))) = v507
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 108, 4))) = v506
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 100, 8))) = v505
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 116, 1))) = uint8(base.B2i32(v506 == v549))
	goto L156
L153:
	;
	v535 = int32(2)
	goto L155
L154:
	;
	v535 = int32(1)
	goto L155
L155:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 44, 4))) = v535
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 24, 4))) = v532
	v538 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1904, 8)))
	v543 = base.I32_wrap_i64(int64(base.Ui64(v538)>>(uint(int64(22))%64))) & int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 40, 2))) = uint16(v543)
	goto L152
L156:
	;
	if v228 != 0 {
		goto L160
	} else {
		goto L161
	}
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 4))) = int32(16749940)
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4)))
	if v587 == int32(0) {
		goto L169
	} else {
		goto L170
	}
L158:
	;
	v578 = int32(m.ExcTag)
	v579 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v24
	v582 = F__ZN9Log_eventD2Ev(m, v515)
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L16
	} else {
		goto L168
	}
L159:
	;
	v576 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, int32(27464520), v515, v575, v234, v226)
	mBase = m.M
	v577 = m.ExcPending
	if v577 != 0 {
		goto L158
	} else {
		goto L167
	}
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 4))) = int32(3)
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
	v575 = v565
	goto L159
L161:
	;
	goto L162
L162:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 4)))
	if v566 == int32(3) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
	v575 = v570
	goto L159
L164:
	;
	goto L165
L165:
	;
	v571 = int32(0)
	if v234 == v571 {
		v575 = v571
		goto L159
	} else {
		goto L166
	}
L166:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 232, 4)))
	v575 = v574
	goto L159
L167:
	;
	goto L157
L168:
	;
	{
		m.ExcTag = uint32(v578)
		m.ExcVals[0] = uint64(v579)
		m.ExcPending = 1
	}
	goto L16
L169:
	;
	if v576 == int32(0) {
		goto L177
	} else {
		goto L178
	}
L170:
	;
	v590 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 66, 1))))
	if v590&int32(1) == int32(0) {
		goto L169
	} else {
		goto L171
	}
L171:
	;
	goto L172
L172:
	;
	F_my_free(m, v587)
	mBase = m.M
	v596 = m.ExcPending
	if v596 != 0 {
		goto L174
	} else {
		goto L175
	}
L173:
	;
	goto L169
L174:
	;
	m.ExcPending = 0
	m.G0 = v24
	F__ZSt9terminatev(m)
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L16
	} else {
		goto L176
	}
L175:
	;
	goto L173
L176:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L177:
	;
	v606 = v472 + int32(1)
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10372, 4)))
	if base.Ui32(v607) <= base.Ui32(v606) {
		goto L73
	} else {
		goto L180
	}
L178:
	;
	goto L179
L179:
	;
	goto L143
L180:
	;
	v472 = v606
	goto L142
L181:
	;
	v642 = F__ZN9Event_log11write_eventEP9Log_event24enum_binlog_checksum_algP17binlog_cache_dataP11st_io_cache(m, int32(27464520), l0, v641, v234, v226)
	mBase = m.M
	v643 = m.ExcPending
	if v643 != 0 {
		goto L16
	} else {
		goto L186
	}
L182:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468592, 0, 4)))
	v641 = v636
	goto L181
L183:
	;
	goto L184
L184:
	;
	v637 = int32(0)
	if v234 == v637 {
		v641 = v637
		goto L181
	} else {
		goto L185
	}
L185:
	;
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 232, 4)))
	v641 = v640
	goto L181
L186:
	;
	v665 = v642
	goto L72
L187:
	;
	v672 = v226
	v675 = v665
	v677 = v230
	v679 = v234
	v681 = v231
	v683 = v232
	v684 = v233
	goto L23
L188:
	;
	v692 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 8)))
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 104, 4)))
	if v695 == int32(2) {
		goto L191
	} else {
		goto L192
	}
L189:
	;
	goto L190
L190:
	;
	v838 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 8)))
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 104, 4)))
	if v841 == int32(2) {
		goto L237
	} else {
		goto L238
	}
L191:
	;
	v698 = int32(40)
	goto L193
L192:
	;
	v698 = int32(16)
	goto L193
L193:
	;
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672+v698)), 0, 4)))
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 28, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 200, 8))) = v692 + base.I64_extend_i32_s(v700-v701)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = int32(-1)
	v710 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 192, 8)))
	if v710 == int64(0) {
		goto L195
	} else {
		goto L196
	}
L194:
	;
	v821 = v677 + int32(8)
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	if v823 != 0 {
		goto L231
	} else {
		goto L232
	}
L195:
	;
	v722 = int32(8951523)
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v24+int32(24), int32(0), v722, v722, int32(13), int32(2), int32(8704568), int32(8984))
	mBase = m.M
	v729 = m.ExcPending
	if v729 != 0 {
		goto L16
	} else {
		goto L199
	}
L196:
	;
	v714 = F_my_b_flush_io_cache(m, v672, int32(0))
	mBase = m.M
	v715 = m.ExcPending
	if v715 != 0 {
		goto L16
	} else {
		goto L197
	}
L197:
	;
	if v714 == int32(0) {
		goto L195
	} else {
		goto L198
	}
L198:
	;
	v814 = int32(1)
	goto L194
L199:
	;
	v731 = v26 + int32(296)
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 2128, 4)))
	v736 = F__ZN11MDL_context12acquire_lockEP11MDL_requestd(m, v731, v24+int32(24), base.F64_convert_i32_u(v734))
	mBase = m.M
	v737 = m.ExcPending
	if v737 != 0 {
		goto L16
	} else {
		goto L200
	}
L200:
	;
	if v736 != 0 {
		goto L201
	} else {
		goto L202
	}
L201:
	;
	v814 = int32(1)
	goto L194
L202:
	;
	goto L203
L203:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 524, 4))) = v24 + int32(24)
	v742 = F__ZN3THD21wait_for_prior_commitEb(m, v26)
	mBase = m.M
	v743 = m.ExcPending
	if v743 != 0 {
		goto L16
	} else {
		goto L204
	}
L204:
	;
	if v742 != 0 {
		goto L205
	} else {
		goto L206
	}
L205:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4)))
	if v744 != 0 {
		goto L208
	} else {
		goto L209
	}
L206:
	;
	goto L207
L207:
	;
	v751 = F___pthread_mutex_lock(m, int32(27464524))
	mBase = m.M
	v754 = int32(0)
	v757 = F__ZN13MYSQL_BIN_LOG16write_gtid_eventEP3THDP17binlog_cache_databbybbb(m, v26, v679, int32(1), v42, int64(0), v754, v754, v754)
	mBase = m.M
	v758 = m.ExcPending
	if v758 != 0 {
		goto L16
	} else {
		goto L212
	}
L208:
	;
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v731, v744)
	mBase = m.M
	v746 = m.ExcPending
	if v746 != 0 {
		goto L16
	} else {
		goto L211
	}
L209:
	;
	goto L210
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 524, 4))) = int32(0)
	v814 = int32(1)
	goto L194
L211:
	;
	goto L210
L212:
	;
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 40, 4)))
	if v759 != 0 {
		goto L213
	} else {
		goto L214
	}
L213:
	;
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v731, v759)
	mBase = m.M
	v761 = m.ExcPending
	if v761 != 0 {
		goto L16
	} else {
		goto L216
	}
L214:
	;
	goto L215
L215:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 524, 4))) = int32(0)
	if v757 != 0 {
		goto L217
	} else {
		goto L218
	}
L216:
	;
	goto L215
L217:
	;
	v765 = F___pthread_mutex_unlock(m, int32(27464524))
	mBase = m.M
	v814 = int32(1)
	goto L194
L218:
	;
	goto L219
L219:
	;
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 104, 4)))
	v771 = base.B2i32(v769 == int32(2))
	if v769 == int32(2) {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	v772 = int32(40)
	goto L222
L221:
	;
	v772 = int32(16)
	goto L222
L222:
	;
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672+v772)), 0, 4)))
	if v769 == int32(2) {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v777 = int32(44)
	goto L225
L224:
	;
	v777 = int32(20)
	goto L225
L225:
	;
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672+v777)), 0, 4)))
	v780 = int32(27468676)
	v781 = F___pthread_mutex_lock(m, v780)
	mBase = m.M
	v783 = F___pthread_mutex_unlock(m, int32(27464524))
	mBase = m.M
	v785 = F___pthread_mutex_lock(m, int32(27468704))
	mBase = m.M
	v787 = F___pthread_mutex_unlock(m, v780)
	mBase = m.M
	v789 = v679 + int32(160)
	v791 = v26 + int32(16360)
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 176, 4)))
	v795 = m.T0[v794].(func(*base.Module, int32, int32, int32) int32)(m, v672, v789, v791)
	mBase = m.M
	v796 = m.ExcPending
	if v796 != 0 {
		goto L16
	} else {
		goto L226
	}
L226:
	;
	v798 = F___pthread_mutex_unlock(m, int32(27468704))
	mBase = m.M
	v799 = int32(1)
	if v795 != 0 {
		v814 = v799
		goto L194
	} else {
		goto L227
	}
L227:
	;
	v800 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 160, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 680, 8))) = v800
	v802 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 168, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 1192, 8))) = v802
	v805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395624, 0, 4)))
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v805)), 180, 4)))
	v807 = m.T0[v806].(func(*base.Module, int32, int32, int32) int32)(m, v672, v789, v791)
	mBase = m.M
	v808 = m.ExcPending
	if v808 != 0 {
		goto L16
	} else {
		goto L228
	}
L228:
	;
	if v807 != 0 {
		v814 = v799
		goto L194
	} else {
		goto L229
	}
L229:
	;
	v809 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 3824, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 3824, 8))) = v809 + base.I64_extend_i32_u(v779-v774)
	v814 = v675
	goto L194
L230:
	;
	v831 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 1225, 2))) = uint16(v831)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 1212, 1))) = uint8(v831)
	if v814 == v831 {
		v1062 = v831
		goto L5
	} else {
		goto L236
	}
L231:
	;
	F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v821)
	mBase = m.M
	v825 = m.ExcPending
	if v825 != 0 {
		goto L16
	} else {
		goto L234
	}
L232:
	;
	goto L233
L233:
	;
	F__ZN17binlog_cache_data5resetEv(m, v821)
	mBase = m.M
	v830 = m.ExcPending
	if v830 != 0 {
		goto L16
	} else {
		goto L235
	}
L234:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 108, 4))) = int32(9368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 44, 4))) = v677
	goto L230
L235:
	;
	goto L230
L236:
	;
	v991 = v679
	v993 = v681
	goto L6
L237:
	;
	v844 = int32(40)
	goto L239
L238:
	;
	v844 = int32(16)
	goto L239
L239:
	;
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672+v844)), 0, 4)))
	v847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 28, 4)))
	v850 = v838 + base.I64_extend_i32_s(v846-v847)
	v851 = int32(1)
	if v675 != 0 {
		v932 = v689
		v935 = v851
		goto L240
	} else {
		goto L241
	}
L240:
	;
	v938 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 3824, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 3824, 8))) = v938 + (v850 - v683)
	v942 = int32(27468676)
	v943 = F___pthread_mutex_lock(m, v942)
	mBase = m.M
	v945 = F___pthread_mutex_unlock(m, int32(27464524))
	mBase = m.M
	v946 = int32(27468704)
	v947 = F___pthread_mutex_lock(m, v946)
	mBase = m.M
	v949 = F___pthread_mutex_unlock(m, v942)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468048, 0, 8))) = v850
	v953 = F___pthread_mutex_unlock(m, v946)
	mBase = m.M
	if v932&int32(1) != 0 {
		goto L266
	} else {
		goto L267
	}
L241:
	;
	v852 = base.I32_wrap_i64(v850)
	v855 = m.G0
	v857 = v855 - int32(16)
	m.G0 = v857
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467344, 0, 4)))
	if v860 == int32(0) {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	m.G0 = v857 + int32(16)
	v886 = F__ZN13MYSQL_BIN_LOG14flush_and_syncEPb(m, v24)
	mBase = m.M
	v887 = m.ExcPending
	if v887 != 0 {
		goto L16
	} else {
		goto L250
	}
L243:
	;
	v867 = F__ZN17Gtid_index_writer24process_gtid_check_batchEjPK8rpl_gtidPPS0_Pj(m, v860, v852, v26+int32(16360), v857+int32(12), v857+int32(8))
	mBase = m.M
	v868 = m.ExcPending
	if v868 != 0 {
		goto L16
	} else {
		goto L244
	}
L244:
	;
	if v867 != 0 {
		goto L242
	} else {
		goto L245
	}
L245:
	;
	v869 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 12, 4)))
	if v869 == int32(0) {
		goto L242
	} else {
		goto L246
	}
L246:
	;
	v873 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467344, 0, 4)))
	v874 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 8, 4)))
	v875 = F__ZL41queue_binlog_background_gtid_index_updateP17Gtid_index_writerjP8rpl_gtidj(m, v873, v852, v869, v874)
	mBase = m.M
	v876 = m.ExcPending
	if v876 != 0 {
		goto L16
	} else {
		goto L247
	}
L247:
	;
	if v875 == int32(0) {
		goto L242
	} else {
		goto L248
	}
L248:
	;
	v879 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 12, 4)))
	F_my_free(m, v879)
	mBase = m.M
	v881 = m.ExcPending
	if v881 != 0 {
		goto L16
	} else {
		goto L249
	}
L249:
	;
	goto L242
L250:
	;
	if v886 != 0 {
		v932 = v689
		v935 = v851
		goto L240
	} else {
		goto L251
	}
L251:
	;
	v889 = F___pthread_mutex_lock(m, int32(27465520))
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27468072, 0, 8))) = v850
	v892 = int32(27465812)
	v894 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 0, 4)))
	if v894 == int32(0) {
		goto L253
	} else {
		goto L254
	}
L252:
	;
	v919 = F___pthread_mutex_unlock(m, int32(27465520))
	mBase = m.M
	v920 = int32(0)
	v924 = F__ZN13MYSQL_BIN_LOG6rotateEbPbb(m, v920, v24+int32(24), v920)
	mBase = m.M
	v925 = m.ExcPending
	if v925 != 0 {
		goto L16
	} else {
		goto L262
	}
L253:
	;
	v898 = F___private_cond_signal(m, v892, int32(-1))
	mBase = m.M
	goto L252
L254:
	;
	goto L255
L255:
	;
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465812, 12, 4)))
	if v899 != 0 {
		goto L256
	} else {
		goto L257
	}
L256:
	;
	v901 = int32(27465820)
	goto L259
L257:
	;
	goto L258
L258:
	;
	goto L252
L259:
	;
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465820, 0, 4)))
	v908 = base.AtomicRmwCmpxchg32(m, v901, int32(0), v904, v904+int32(1))
	if v904 != v908 {
		goto L259
	} else {
		goto L261
	}
L260:
	;
	F___wasilibc_futex_wake_wasix(m, v901, int32(2147483647))
	mBase = m.M
	goto L258
L261:
	;
	goto L260
L262:
	;
	if v924 == int32(0) {
		goto L263
	} else {
		goto L264
	}
L263:
	;
	v929 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 1))))
	v932 = v929
	v935 = int32(0)
	goto L240
L264:
	;
	goto L265
L265:
	;
	v930 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 1))) = uint8(v930)
	v932 = v689
	v935 = v851
	goto L240
L266:
	;
	F__ZN13MYSQL_BIN_LOG20checkpoint_and_purgeEm(m, v684)
	mBase = m.M
	v957 = m.ExcPending
	if v957 != 0 {
		goto L16
	} else {
		goto L269
	}
L267:
	;
	goto L268
L268:
	;
	if v935 != 0 {
		v991 = v679
		v993 = v681
		goto L6
	} else {
		goto L270
	}
L269:
	;
	goto L268
L270:
	;
	goto L7
L271:
	;
	goto L7
L272:
	;
	v1004 = int32(1)
	v1005 = int32(0)
	if v991 == v1005 {
		v1051 = v1005
		goto L274
	} else {
		goto L275
	}
L273:
	;
	if v1051 == int32(0) {
		v1062 = v1004
		goto L5
	} else {
		goto L293
	}
L274:
	;
	goto L273
L275:
	;
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16248, 4)))
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1008)), 556, 4)))
	if v1009 != int32(5) {
		goto L276
	} else {
		goto L277
	}
L276:
	;
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 224, 4)))
	if v1030 == int32(0) {
		goto L287
	} else {
		goto L288
	}
L277:
	;
	v1012 = int32(1)
	v1013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1008)), 8, 4)))
	if v1013 <= int32(1196) {
		goto L278
	} else {
		goto L279
	}
L278:
	;
	if base.Ui32(v1013-int32(41)) < base.Ui32(int32(2)) {
		v1051 = v1012
		goto L274
	} else {
		goto L281
	}
L279:
	;
	goto L280
L280:
	;
	if v1013 == int32(1197) {
		v1051 = v1012
		goto L274
	} else {
		goto L283
	}
L281:
	;
	if v1013 != int32(1026) {
		goto L276
	} else {
		goto L282
	}
L282:
	;
	v1051 = v1012
	goto L274
L283:
	;
	if v1013 == int32(1598) {
		v1051 = v1012
		goto L274
	} else {
		goto L284
	}
L284:
	;
	if v1013 == int32(1705) {
		v1051 = v1012
		goto L274
	} else {
		goto L285
	}
L285:
	;
	goto L276
L286:
	;
	v1051 = int32(0)
	goto L274
L287:
	;
	v1033 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 256, 4))))
	v1034 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 0, 8)))
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 40, 4)))
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 32, 4)))
	if v1033 == v1034+base.I64_extend_i32_s(v1035-v1036) {
		goto L286
	} else {
		goto L290
	}
L288:
	;
	goto L289
L289:
	;
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 136, 4)))
	if v1047 != 0 {
		v1051 = int32(1)
		goto L274
	} else {
		goto L292
	}
L290:
	;
	v1041 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 228, 1))))
	if v1041&int32(10) == int32(0) {
		goto L286
	} else {
		goto L291
	}
L291:
	;
	goto L289
L292:
	;
	goto L286
L293:
	;
	v1054 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 9936, 4)))
	v1055 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1054)), 28, 1))))
	if v1055 != int32(1) {
		v1062 = v1004
		goto L5
	} else {
		goto L294
	}
L294:
	;
	v1058 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v991)), 237, 1))) = uint8(v1058)
	v1062 = v1004
	goto L5
}
func F__ZN13MYSQL_BIN_LOG6rotateEbPbb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	v4 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v4)
	if l0 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return int32(0)
L2:
	;
	v11 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27467224, 0, 4))))
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 8)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465392, 0, 4)))
	if v17 == int32(2) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27468056, 0, 4)))
	v31 = F___pthread_mutex_lock(m, int32(27465680))
	mBase = m.M
	v33 = int32(27467360)
	goto L10
L5:
	;
	v20 = int32(27465328)
	goto L7
L6:
	;
	v20 = int32(27465304)
	goto L7
L7:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465316, 0, 4)))
	if base.Ui64(v13+base.I64_extend_i32_s(v21-v23)) < base.Ui64(v11) {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L4
L9:
	;
	v53 = F___pthread_mutex_unlock(m, int32(27465680))
	mBase = m.M
	v54 = F__ZN13MYSQL_BIN_LOG13new_file_implEb(m, l2)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
	if v38 == int32(27467364) {
		goto L9
	} else {
		goto L12
	}
L11:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4))) = v47 + int32(1)
	goto L9
L12:
	;
	if v38 == int32(0) {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	if v45 != v29 {
		v33 = v38 + int32(8)
		goto L10
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	return int32(0)
L16:
	;
	if v54 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v58 = m.G1
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(372))), 0, 4)))
	goto L20
L18:
	;
	goto L19
L19:
	;
	v74 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v74)
	goto L1
L20:
	;
	v62 = F__ZN13MYSQL_BIN_LOG29write_incident_already_lockedEP3THD(m, v61)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	if v62 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v67 = F__ZN13MYSQL_BIN_LOG14flush_and_syncEPb(m, int32(0))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L15
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	F__ZN13MYSQL_BIN_LOG13mark_xid_doneEmb(m, int32(27464512), v29, int32(0))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L15
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	return v54
}
func F__ZN13MYSQL_BIN_LOGD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2860, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2856, 4)))
	if v5 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = v4
	} else {
	}
	if v4 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2856, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v7
	} else {
	}
	return l0
}
