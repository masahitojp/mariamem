package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL30innodb_trunc_temp_space_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	if v5 == int32(0) {
		return
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
		if v9 != 0 {
			return
		} else {
			v11 = F___pthread_mutex_unlock(m, int32(27404240))
			mBase = m.M
			F__Z21fsp_shrink_temp_spacev(m)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return
			} else {
				v15 = F___pthread_mutex_lock(m, int32(27404240))
				mBase = m.M
				return
			}
		}
	}
}
func F__ZL30lock_rec_rebuild_waiting_queueR11hash_cell_tP9ib_lock_tm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v33 int64
	_ = v33
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v118 int32
	_ = v118
	var v131 int32
	_ = v131
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = l1
	goto L4
L2:
	;
	goto L3
L3:
	;
	m.G0 = v14 + int32(16)
	return
L4:
	;
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 8)))
	v35 = v23
	goto L6
L5:
	;
	goto L3
L6:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
	if v45 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 57, 1))))
	if v55&int32(1) != 0 {
		goto L14
	} else {
		goto L15
	}
L8:
	;
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 8)))
	if v46 != v33 {
		v35 = v45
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
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 48, 4)))
	if base.Ui32(v48) <= base.Ui32(l2) {
		v35 = v45
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(base.Ui32(l2)>>(uint(int32(3))%32)))), 64, 1))))
	if int32(1)<<(uint(l2&int32(7))%32)&v51 == int32(0) {
		v35 = v45
		goto L6
	} else {
		goto L13
	}
L13:
	;
	goto L10
L14:
	;
	v59 = F___pthread_mutex_lock(m, int32(27585536))
	mBase = m.M
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	F__ZL29lock_rec_has_to_wait_in_queueRK11hash_cell_tPK9ib_lock_t(m, v14+int32(8), v62, v23)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	if v45 != 0 {
		v23 = v45
		goto L4
	} else {
		goto L33
	}
L17:
	;
	return
L18:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	if v65 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v131 = F___pthread_mutex_unlock(m, int32(27585536))
	mBase = m.M
	goto L16
L20:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 132, 4))) = v67
	goto L19
L21:
	;
	goto L22
L22:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v69 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v23 == v70 {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	F__ZL10lock_grantP9ib_lock_t(m, v23)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L17
	} else {
		goto L32
	}
L26:
	;
	v91 = v70
	v98 = l0
	goto L28
L27:
	;
	v76 = v70
	goto L29
L28:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16, 4))) = int32(0)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 4))) = v23
	goto L25
L29:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 16, 4)))
	if v83 != v23 {
		v76 = v83
		goto L29
	} else {
		goto L31
	}
L30:
	;
	v91 = v83
	v98 = v76 + int32(16)
	goto L28
L31:
	;
	goto L30
L32:
	;
	goto L19
L33:
	;
	goto L5
}
func F__ZL31create_json_schema_unique_itemsP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(168))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		m.ExcPending = 0
		m.G0 = v3
		F__ZSt9terminatev(m)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v6 != 0 {
			base.MemoryFill(m, v6, int32(0), int32(168))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16747928)
			v21 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v21)
		} else {
		}
		return v6
	}
}
func F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm(m *base.Module, l0 int32, l1 int64, l2 int32) {
	mBase := m.M
	_ = mBase
	var v23 int32
	_ = v23
	var v36 int64
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v207 int32
	_ = v207
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v269 int32
	_ = v269
	var v276 int32
	_ = v276
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v360 int32
	_ = v360
	var v366 int32
	_ = v366
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v408 int32
	_ = v408
	var v421 int32
	_ = v421
	var v428 int32
	_ = v428
	var v438 int32
	_ = v438
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v500 int32
	_ = v500
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v525 int32
	_ = v525
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v544 int32
	_ = v544
	var v549 int32
	_ = v549
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v578 int32
	_ = v578
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v607 int64
	_ = v607
	var v608 int32
	_ = v608
	var v621 int32
	_ = v621
	var v624 int64
	_ = v624
	var v626 int32
	_ = v626
	var v629 int32
	_ = v629
	if l0 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v23 = l0
	goto L3
L3:
	;
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 40, 8)))
	if v36 != l1 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v45 = int32(base.Ui32(l2) >> (uint(int32(3)) % 32))
	v48 = l2 & int32(7)
	v51 = int32(1) << (uint(v48) % 32)
	v52 = v23
	goto L11
L5:
	;
	goto L4
L6:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
	if v43 != 0 {
		v23 = v43
		goto L3
	} else {
		goto L10
	}
L7:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
	if base.Ui32(v38) <= base.Ui32(l2) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+int32(base.Ui32(l2)>>(uint(int32(3))%32)))), 64, 1))))
	if int32(1)<<(uint(l2&int32(7))%32)&v41 != 0 {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	goto L6
L10:
	;
	goto L1
L11:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 57, 1))))
	if v66&int32(1) != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v607 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 40, 8)))
	v608 = v52
	goto L188
L14:
	;
	if v220 != 0 {
		goto L129
	} else {
		goto L130
	}
L15:
	;
	v70 = F___pthread_mutex_lock(m, int32(27585536))
	mBase = m.M
	goto L18
L16:
	;
	goto L17
L17:
	;
	goto L68
L18:
	;
	v72 = v65 + int32(88)
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 1))))
	if v79&int32(15) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L14
L22:
	;
	v85 = int32(10)
	v87 = base.AtomicRmwCmpxchg32(m, v72, int32(4), int32(0), v85)
	v220 = v87 & v85
	goto L21
L23:
	;
	goto L24
L24:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 4, 4)))
	v93 = v91 & int32(1073741823)
	v94 = m.G1
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+int32(4))), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 20, 4)))
	if v93 != v98 {
		goto L29
	} else {
		goto L30
	}
L25:
	;
	v220 = v213
	goto L21
L26:
	;
	v213 = v207
	goto L25
L27:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 16, 4))) = v183
	v186 = v97 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 12, 4))) = v186
	v189 = v65 + int32(104)
	if v183 != v186 {
		goto L64
	} else {
		goto L65
	}
L28:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4)))
	if v170 == int32(0) {
		v180 = v167
		goto L27
	} else {
		goto L60
	}
L29:
	;
	v123 = int32(56)
	if v93 == int32(1073741822) {
		v207 = v123
		goto L26
	} else {
		goto L36
	}
L30:
	;
	if v90&int32(8) == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	if v90&int32(3) != int32(1) {
		goto L29
	} else {
		goto L34
	}
L32:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4)))
	if int32(0) <= v104 {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = int32(0)
	v167 = v91 & int32(1073741824)
	goto L28
L34:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v116) {
		v207 = int32(6)
		goto L26
	} else {
		goto L35
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = v116 + int32(1)
	v213 = int32(0)
	goto L25
L36:
	;
	if v93 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v90&int32(128) != 0 {
		goto L43
	} else {
		goto L44
	}
L38:
	;
	if v91 == int32(0) {
		goto L37
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v213 = int32(10)
	goto L25
L41:
	;
	if v90&int32(4) != 0 {
		goto L37
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 76, 4)))
	if v135 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	v148 = v98
	goto L45
L45:
	;
	v153 = base.AtomicRmwCmpxchg32(m, v72, int32(4), v91, v148|v91&int32(1073741824))
	if v91 != v153 {
		goto L52
	} else {
		goto L53
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 76, 4))) = int32(-12)
	goto L48
L47:
	;
	goto L48
L48:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 80, 4))) = v65 + int32(104)
	if v140 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v146 = v98 | int32(-2147483648)
	goto L51
L50:
	;
	v146 = v98
	goto L51
L51:
	;
	v148 = v146
	goto L45
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 80, 4))) = int32(0)
	v157 = int32(12)
	if v90&v157 == v157 {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	if v90&int32(8) == int32(0) {
		v180 = v91
		goto L27
	} else {
		goto L59
	}
L55:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 8, 4)))
	if v161 != 0 {
		v207 = v123
		goto L26
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v213 = int32(10)
	goto L25
L58:
	;
	goto L57
L59:
	;
	v167 = v91
	goto L28
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 80, 4))) = int32(0)
	if v90&int32(4) != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v179 = int32(56)
	goto L63
L62:
	;
	v179 = int32(10)
	goto L63
L63:
	;
	v213 = v179
	goto L25
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183-int32(4))), 0, 4))) = v189
	goto L66
L65:
	;
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 72, 4))) = v189
	v195 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 80, 4))) = v195
	if v180 == v195 {
		v207 = v195
		goto L26
	} else {
		goto L67
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4))) = int32(0)
	v207 = int32(62)
	goto L26
L68:
	;
	v225 = v65 + int32(88)
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 1))))
	if v232&int32(15) == int32(0) {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	if v373 != 0 {
		goto L118
	} else {
		goto L119
	}
L71:
	;
	goto L69
L72:
	;
	v238 = int32(10)
	v240 = base.AtomicRmwCmpxchg32(m, v225, int32(4), int32(0), v238)
	v373 = v240 & v238
	goto L71
L73:
	;
	goto L74
L74:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4)))
	v246 = v244 & int32(1073741823)
	v247 = m.G1
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+int32(4))), 0, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 20, 4)))
	if v246 != v251 {
		goto L79
	} else {
		goto L80
	}
L75:
	;
	v373 = v366
	goto L71
L76:
	;
	v366 = v360
	goto L75
L77:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 16, 4))) = v336
	v339 = v250 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 12, 4))) = v339
	v342 = v65 + int32(104)
	if v336 != v339 {
		goto L114
	} else {
		goto L115
	}
L78:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 8, 4)))
	if v323 == int32(0) {
		v333 = v320
		goto L77
	} else {
		goto L110
	}
L79:
	;
	v276 = int32(56)
	if v246 == int32(1073741822) {
		v360 = v276
		goto L76
	} else {
		goto L86
	}
L80:
	;
	if v243&int32(8) == int32(0) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	if v243&int32(3) != int32(1) {
		goto L79
	} else {
		goto L84
	}
L82:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 20, 4)))
	if int32(0) <= v257 {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 20, 4))) = int32(0)
	v320 = v244 & int32(1073741824)
	goto L78
L84:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v269) {
		v360 = int32(6)
		goto L76
	} else {
		goto L85
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 20, 4))) = v269 + int32(1)
	v366 = int32(0)
	goto L75
L86:
	;
	if v246 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	if v243&int32(128) != 0 {
		goto L93
	} else {
		goto L94
	}
L88:
	;
	if v244 == int32(0) {
		goto L87
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v366 = int32(10)
	goto L75
L91:
	;
	if v243&int32(4) != 0 {
		goto L87
	} else {
		goto L92
	}
L92:
	;
	goto L90
L93:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 76, 4)))
	if v288 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	v301 = v251
	goto L95
L95:
	;
	v306 = base.AtomicRmwCmpxchg32(m, v225, int32(4), v244, v301|v244&int32(1073741824))
	if v244 != v306 {
		goto L102
	} else {
		goto L103
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 76, 4))) = int32(-12)
	goto L98
L97:
	;
	goto L98
L98:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 80, 4))) = v65 + int32(104)
	if v293 != 0 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v299 = v251 | int32(-2147483648)
	goto L101
L100:
	;
	v299 = v251
	goto L101
L101:
	;
	v301 = v299
	goto L95
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 80, 4))) = int32(0)
	v310 = int32(12)
	if v243&v310 == v310 {
		goto L105
	} else {
		goto L106
	}
L103:
	;
	goto L104
L104:
	;
	if v243&int32(8) == int32(0) {
		v333 = v244
		goto L77
	} else {
		goto L109
	}
L105:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 8, 4)))
	if v314 != 0 {
		v360 = v276
		goto L76
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v366 = int32(10)
	goto L75
L108:
	;
	goto L107
L109:
	;
	v320 = v244
	goto L78
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 80, 4))) = int32(0)
	if v243&int32(4) != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v332 = int32(56)
	goto L113
L112:
	;
	v332 = int32(10)
	goto L113
L113:
	;
	v366 = v332
	goto L75
L114:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336-int32(4))), 0, 4))) = v342
	goto L116
L115:
	;
	goto L116
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 72, 4))) = v342
	v348 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 80, 4))) = v348
	if v333 == v348 {
		v360 = v348
		goto L76
	} else {
		goto L117
	}
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 20, 4))) = int32(0)
	v360 = int32(62)
	goto L76
L118:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v225)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L121
	} else {
		goto L122
	}
L119:
	;
	goto L120
L120:
	;
	v379 = v52 + v45
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 64, 1))))
	v381 = v380 & base.I32_rotl(int32(-2), v48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 64, 1))) = uint8(v381)
	if v380&v51 != 0 {
		goto L123
	} else {
		goto L124
	}
L121:
	;
	return
L122:
	;
	goto L120
L123:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 1328, 4))) = v385 - int32(1)
	goto L125
L124:
	;
	goto L125
L125:
	;
	goto L126
L126:
	;
	v390 = F___pthread_mutex_unlock(m, v225)
	mBase = m.M
	goto L13
L129:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v72)
	mBase = m.M
	v395 = m.ExcPending
	if v395 != 0 {
		goto L121
	} else {
		goto L132
	}
L130:
	;
	goto L131
L131:
	;
	v397 = v52 - int32(-64)
	v398 = int32(-1)
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(48))), 0, 4)))
	if v401 == int32(0) {
		v438 = v398
		goto L133
	} else {
		goto L134
	}
L132:
	;
	goto L131
L133:
	;
	v445 = v397 + int32(base.Ui32(v438)>>(uint(int32(3))%32))
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
	v449 = v438 & int32(7)
	v451 = v446 & base.I32_rotl(int32(-2), v449)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))) = uint8(v451)
	if int32(base.Ui32(v446)>>(uint(v449)%32))&int32(1) != 0 {
		goto L141
	} else {
		goto L142
	}
L134:
	;
	v408 = int32(0)
	goto L135
L135:
	;
	v421 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397+int32(base.Ui32(v408)>>(uint(int32(3))%32)))), 0, 1))))
	if int32(base.Ui32(v421)>>(uint(v408&int32(7))%32))&int32(1) != 0 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	v438 = v398
	goto L133
L137:
	;
	v438 = v408
	goto L133
L138:
	;
	goto L139
L139:
	;
	v428 = v408 + int32(1)
	if v401 != v428 {
		v408 = v428
		goto L135
	} else {
		goto L140
	}
L140:
	;
	goto L136
L141:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 1328, 4))) = v457 - int32(1)
	goto L143
L142:
	;
	goto L143
L143:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 132, 4)))
	if v469 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	v554 = base.AtomicLoad32_8u(m, v65, int32(192))
	if v554 == int32(1) {
		goto L172
	} else {
		goto L173
	}
L145:
	;
	v544 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v468, int32(128), 4))), uint32(v544))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 132, 4))) = v544
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 56, 4))) = v549 & int32(-257)
	goto L144
L146:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585604, 0, 4)))
	if v473 == int32(0) {
		goto L145
	} else {
		goto L147
	}
L147:
	;
	v478 = v473
	v479 = int32(27585604)
	goto L148
L148:
	;
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 16, 4)))
	v485 = base.B2i32(base.Ui32(v484) < base.Ui32(v469))
	if base.Ui32(v484) < base.Ui32(v469) {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	if v486 == int32(27585604) {
		goto L145
	} else {
		goto L157
	}
L150:
	;
	v486 = v479
	goto L152
L151:
	;
	v486 = v478
	goto L152
L152:
	;
	if base.Ui32(v484) < base.Ui32(v469) {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v489 = int32(4)
	goto L155
L154:
	;
	v489 = int32(0)
	goto L155
L155:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478+v489)), 0, 4)))
	if v491 != 0 {
		v478 = v491
		v479 = v486
		goto L148
	} else {
		goto L156
	}
L156:
	;
	goto L149
L157:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 16, 4)))
	if base.Ui32(v469) < base.Ui32(v494) {
		goto L145
	} else {
		goto L158
	}
L158:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 4, 4)))
	if v496 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585600, 0, 4)))
	if v486 == v525 {
		goto L169
	} else {
		goto L170
	}
L160:
	;
	v500 = v486
	goto L163
L161:
	;
	goto L162
L162:
	;
	v512 = v496
	goto L166
L163:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 8, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 4)))
	if v500 != v507 {
		v500 = v506
		goto L163
	} else {
		goto L165
	}
L164:
	;
	v518 = v506
	goto L159
L165:
	;
	goto L164
L166:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4)))
	if v516 != 0 {
		v512 = v516
		goto L166
	} else {
		goto L168
	}
L167:
	;
	v518 = v512
	goto L159
L168:
	;
	goto L167
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585600, 0, 4))) = v518
	goto L171
L170:
	;
	goto L171
L171:
	;
	v529 = int32(27585608)
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585608, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585608, 0, 4))) = v531 - int32(1)
	F__ZNSt3__213__tree_removeB8ne200100IPNS_16__tree_node_baseIPvEEEEvT_S5_(m, v473, v486)
	mBase = m.M
	F___wrap_free(m, v486)
	mBase = m.M
	goto L145
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1496, 4))) = int32(16)
	goto L174
L173:
	;
	goto L174
L174:
	;
	v559 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 196, 4))) = v559
	v562 = v65 + int32(136)
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4)))
	if v564 == v559 {
		goto L176
	} else {
		goto L177
	}
L175:
	;
	v589 = F___pthread_mutex_unlock(m, int32(27585536))
	mBase = m.M
	goto L185
L176:
	;
	v568 = F___private_cond_signal(m, v562, int32(1))
	mBase = m.M
	goto L175
L177:
	;
	goto L178
L178:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 12, 4)))
	if v569 != 0 {
		goto L179
	} else {
		goto L180
	}
L179:
	;
	v571 = v65 + int32(144)
	goto L182
L180:
	;
	goto L181
L181:
	;
	goto L175
L182:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v571)), 0, 4)))
	v578 = base.AtomicRmwCmpxchg32(m, v571, int32(0), v574, v574+int32(1))
	if v574 != v578 {
		goto L182
	} else {
		goto L184
	}
L183:
	;
	F___wasilibc_futex_wake_wasix(m, v571, int32(1))
	mBase = m.M
	goto L181
L184:
	;
	goto L183
L185:
	;
	v590 = F___pthread_mutex_unlock(m, v72)
	mBase = m.M
	goto L186
L186:
	;
	goto L13
L188:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 16, 4)))
	if v621 == int32(0) {
		goto L1
	} else {
		goto L190
	}
L189:
	;
	v52 = v621
	goto L11
L190:
	;
	v624 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 40, 8)))
	if v624 != v607 {
		v608 = v621
		goto L188
	} else {
		goto L191
	}
L191:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 48, 4)))
	if base.Ui32(v626) <= base.Ui32(l2) {
		v608 = v621
		goto L188
	} else {
		goto L192
	}
L192:
	;
	v629 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621+v45)), 64, 1))))
	if v51&v629 == int32(0) {
		v608 = v621
		goto L188
	} else {
		goto L193
	}
L193:
	;
	goto L189
}
func F__ZL32best_extension_by_limited_searchP4JOINyjddjjPy(m *base.Module, l0 int32, l1 int64, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int64
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v100 int32
	_ = v100
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v188 int32
	_ = v188
	var v203 int32
	_ = v203
	var v233 int64
	_ = v233
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v257 int32
	_ = v257
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v300 int32
	_ = v300
	var v389 int32
	_ = v389
	var v390 int64
	_ = v390
	var v391 int64
	_ = v391
	var v393 int32
	_ = v393
	var v398 int32
	_ = v398
	var v399 int64
	_ = v399
	var v400 int64
	_ = v400
	var v419 int64
	_ = v419
	var v431 int64
	_ = v431
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v460 int32
	_ = v460
	var v467 int32
	_ = v467
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v540 int32
	_ = v540
	var v543 int64
	_ = v543
	var v544 int64
	_ = v544
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int64
	_ = v558
	var v559 int64
	_ = v559
	var v562 int64
	_ = v562
	var v564 int64
	_ = v564
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v585 int64
	_ = v585
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v595 int32
	_ = v595
	var v601 int32
	_ = v601
	var v602 int64
	_ = v602
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v617 int32
	_ = v617
	var v618 int64
	_ = v618
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v646 int32
	_ = v646
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v665 float64
	_ = v665
	var v688 int32
	_ = v688
	var v694 float64
	_ = v694
	var v699 float64
	_ = v699
	var v703 float64
	_ = v703
	var v704 float64
	_ = v704
	var v705 float64
	_ = v705
	var v711 float64
	_ = v711
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v721 int64
	_ = v721
	var v722 int64
	_ = v722
	var v726 int32
	_ = v726
	var v727 int64
	_ = v727
	var v728 int64
	_ = v728
	var v734 int32
	_ = v734
	var v735 int32
	_ = v735
	var v744 int32
	_ = v744
	var v779 int32
	_ = v779
	var v781 int32
	_ = v781
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v793 int64
	_ = v793
	var v794 int64
	_ = v794
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v803 int64
	_ = v803
	var v804 int64
	_ = v804
	var v811 int32
	_ = v811
	var v815 int32
	_ = v815
	var v816 int64
	_ = v816
	var v834 int64
	_ = v834
	var v860 int32
	_ = v860
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v865 int32
	_ = v865
	var v871 int32
	_ = v871
	var v875 int32
	_ = v875
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v887 int32
	_ = v887
	var v889 int32
	_ = v889
	var v893 int32
	_ = v893
	var v897 int32
	_ = v897
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v904 int64
	_ = v904
	var v906 int64
	_ = v906
	var v908 int64
	_ = v908
	var v910 int32
	_ = v910
	var v911, v911__h uint64
	_, _ = v911, v911__h
	var v914 int64
	_ = v914
	var v916 int32
	_ = v916
	var v917, v917__h uint64
	_, _ = v917, v917__h
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v923, v923__h uint64
	_, _ = v923, v923__h
	var v926 int64
	_ = v926
	var v928 int32
	_ = v928
	var v929, v929__h uint64
	_, _ = v929, v929__h
	var v932 int32
	_ = v932
	var v934 int32
	_ = v934
	var v935 float64
	_ = v935
	var v937 float64
	_ = v937
	var v941 float64
	_ = v941
	var v943 float64
	_ = v943
	var v945 float64
	_ = v945
	var v949 float64
	_ = v949
	var v951 int32
	_ = v951
	var v955 int32
	_ = v955
	var v956 int32
	_ = v956
	var v958 float64
	_ = v958
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v961 float64
	_ = v961
	var v962 float64
	_ = v962
	var v968 int32
	_ = v968
	var v970 int32
	_ = v970
	var v971 int32
	_ = v971
	var v974 float64
	_ = v974
	var v975 float64
	_ = v975
	var v978 float64
	_ = v978
	var v981 int32
	_ = v981
	var v987 float64
	_ = v987
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v991 float64
	_ = v991
	var v992 int32
	_ = v992
	var v993 int32
	_ = v993
	var v994 float64
	_ = v994
	var v996 float64
	_ = v996
	var v999 float64
	_ = v999
	var v1003 float64
	_ = v1003
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1009 float64
	_ = v1009
	var v1010 float64
	_ = v1010
	var v1014 int32
	_ = v1014
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1023 int32
	_ = v1023
	var v1024 int32
	_ = v1024
	var v1027 float64
	_ = v1027
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1031 int32
	_ = v1031
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1037 float64
	_ = v1037
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1041 int32
	_ = v1041
	var v1043 int32
	_ = v1043
	var v1046 int32
	_ = v1046
	var v1049 int32
	_ = v1049
	var v1050 int32
	_ = v1050
	var v1053 int32
	_ = v1053
	var v1062 int32
	_ = v1062
	var v1097 int32
	_ = v1097
	var v1099 int32
	_ = v1099
	var v1102 int32
	_ = v1102
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1105 int64
	_ = v1105
	var v1106 int64
	_ = v1106
	var v1109 int32
	_ = v1109
	var v1111 int32
	_ = v1111
	var v1115 int64
	_ = v1115
	var v1116 int64
	_ = v1116
	var v1126 int32
	_ = v1126
	var v1173 int32
	_ = v1173
	var v1176 int32
	_ = v1176
	var v1177 int64
	_ = v1177
	var v1178 int64
	_ = v1178
	var v1183 int32
	_ = v1183
	var v1184 int32
	_ = v1184
	var v1185 int64
	_ = v1185
	var v1186 int64
	_ = v1186
	var v1189 int64
	_ = v1189
	var v1192 int64
	_ = v1192
	var v1197 int64
	_ = v1197
	var v1208 int32
	_ = v1208
	var v1209 int32
	_ = v1209
	var v1210 int32
	_ = v1210
	var v1214 int64
	_ = v1214
	var v1218 float64
	_ = v1218
	var v1222 float64
	_ = v1222
	var v1223 int32
	_ = v1223
	var v1224 float64
	_ = v1224
	var v1225 float64
	_ = v1225
	var v1230 int32
	_ = v1230
	var v1232 int32
	_ = v1232
	var v1233 float64
	_ = v1233
	var v1234 float64
	_ = v1234
	var v1235 float64
	_ = v1235
	var v1236 float64
	_ = v1236
	var v1237 float64
	_ = v1237
	var v1240 int32
	_ = v1240
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1251 int64
	_ = v1251
	var v1252 int64
	_ = v1252
	var v1256 float64
	_ = v1256
	var v1261 int32
	_ = v1261
	var v1263 int32
	_ = v1263
	var v1264 int32
	_ = v1264
	var v1265 int32
	_ = v1265
	var v1268 int32
	_ = v1268
	var v1269 int32
	_ = v1269
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1276 int32
	_ = v1276
	var v1285 int32
	_ = v1285
	var v1320 int32
	_ = v1320
	var v1322 int32
	_ = v1322
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1327 int32
	_ = v1327
	var v1328 int64
	_ = v1328
	var v1329 int64
	_ = v1329
	var v1332 int32
	_ = v1332
	var v1334 int32
	_ = v1334
	var v1338 int64
	_ = v1338
	var v1339 int64
	_ = v1339
	var v1349 int32
	_ = v1349
	var v1396 int32
	_ = v1396
	var v1399 int32
	_ = v1399
	var v1400 int64
	_ = v1400
	var v1401 int64
	_ = v1401
	var v1406 int32
	_ = v1406
	var v1407 int32
	_ = v1407
	var v1408 int64
	_ = v1408
	var v1409 int64
	_ = v1409
	var v1412 int64
	_ = v1412
	var v1415 int64
	_ = v1415
	var v1420 int64
	_ = v1420
	var v1431 float64
	_ = v1431
	var v1432 float64
	_ = v1432
	var v1434 int32
	_ = v1434
	var v1440 int32
	_ = v1440
	var v1448 int32
	_ = v1448
	var v1457 float64
	_ = v1457
	var v1459 float64
	_ = v1459
	var v1460 float64
	_ = v1460
	var v1461 float64
	_ = v1461
	var v1462 float64
	_ = v1462
	var v1463 float64
	_ = v1463
	var v1464 float64
	_ = v1464
	var v1465 int32
	_ = v1465
	var v1469 float64
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1471 int32
	_ = v1471
	var v1472 int32
	_ = v1472
	var v1474 int32
	_ = v1474
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1479 int32
	_ = v1479
	var v1481 int32
	_ = v1481
	var v1483 int32
	_ = v1483
	var v1484 int32
	_ = v1484
	var v1487 int32
	_ = v1487
	var v1488 int32
	_ = v1488
	var v1491 int32
	_ = v1491
	var v1500 int32
	_ = v1500
	var v1535 int32
	_ = v1535
	var v1537 int32
	_ = v1537
	var v1540 int32
	_ = v1540
	var v1541 int32
	_ = v1541
	var v1542 int32
	_ = v1542
	var v1543 int64
	_ = v1543
	var v1544 int64
	_ = v1544
	var v1547 int32
	_ = v1547
	var v1549 int32
	_ = v1549
	var v1553 int64
	_ = v1553
	var v1554 int64
	_ = v1554
	var v1564 int32
	_ = v1564
	var v1611 int32
	_ = v1611
	var v1614 int32
	_ = v1614
	var v1615 int64
	_ = v1615
	var v1616 int64
	_ = v1616
	var v1621 int32
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1623 int64
	_ = v1623
	var v1624 int64
	_ = v1624
	var v1627 int64
	_ = v1627
	var v1630 int64
	_ = v1630
	var v1635 int64
	_ = v1635
	var v1651 int32
	_ = v1651
	var v1652 int32
	_ = v1652
	var v1653 float64
	_ = v1653
	var v1655 float64
	_ = v1655
	var v1658 float64
	_ = v1658
	var v1662 float64
	_ = v1662
	var v1663 int32
	_ = v1663
	var v1664 int32
	_ = v1664
	var v1666 float64
	_ = v1666
	var v1667 int32
	_ = v1667
	var v1668 int32
	_ = v1668
	var v1670 float64
	_ = v1670
	var v1673 int32
	_ = v1673
	var v1676 int32
	_ = v1676
	var v1678 float64
	_ = v1678
	var v1679 float64
	_ = v1679
	var v1681 int32
	_ = v1681
	var v1684 int32
	_ = v1684
	var v1689 float64
	_ = v1689
	var v1696 int32
	_ = v1696
	var v1697 int32
	_ = v1697
	var v1699 int32
	_ = v1699
	var v1700 int32
	_ = v1700
	var v1705 int64
	_ = v1705
	var v1709 int32
	_ = v1709
	var v1710 int32
	_ = v1710
	var v1713 int32
	_ = v1713
	var v1720 int32
	_ = v1720
	var v1724 int32
	_ = v1724
	var v1731 int32
	_ = v1731
	var v1732 int32
	_ = v1732
	var v1734 int32
	_ = v1734
	var v1736 int32
	_ = v1736
	var v1738 int32
	_ = v1738
	var v1739 int32
	_ = v1739
	var v1740 int32
	_ = v1740
	var v1741 int32
	_ = v1741
	var v1742 int32
	_ = v1742
	var v1743 int32
	_ = v1743
	var v1745 int32
	_ = v1745
	var v1747 float64
	_ = v1747
	var v1750 int32
	_ = v1750
	var v1751 int32
	_ = v1751
	var v1752 int32
	_ = v1752
	var v1753 int64
	_ = v1753
	var v1758 int32
	_ = v1758
	var v1759 int32
	_ = v1759
	var v1762 int32
	_ = v1762
	var v1763 int32
	_ = v1763
	var v1766 int32
	_ = v1766
	var v1770 int32
	_ = v1770
	var v1771 int32
	_ = v1771
	var v1773 float64
	_ = v1773
	var v1776 float64
	_ = v1776
	var v1781 float64
	_ = v1781
	var v1783 float64
	_ = v1783
	var v1785 float64
	_ = v1785
	var v1787 float64
	_ = v1787
	var v1790 float64
	_ = v1790
	var v1793 float64
	_ = v1793
	var v1794 int32
	_ = v1794
	var v1796 int32
	_ = v1796
	var v1797 int32
	_ = v1797
	var v1798 int32
	_ = v1798
	var v1800 int32
	_ = v1800
	var v1801 float64
	_ = v1801
	var v1803 float64
	_ = v1803
	var v1807 float64
	_ = v1807
	var v1809 int32
	_ = v1809
	var v1810 int32
	_ = v1810
	var v1813 float64
	_ = v1813
	var v1814 float64
	_ = v1814
	var v1816 int32
	_ = v1816
	var v1819 float64
	_ = v1819
	var v1821 int32
	_ = v1821
	var v1822 int32
	_ = v1822
	var v1823 int32
	_ = v1823
	var v1824 int32
	_ = v1824
	var v1827 float64
	_ = v1827
	var v1834 int32
	_ = v1834
	var v1842 int32
	_ = v1842
	var v1843 int32
	_ = v1843
	var v1844 int32
	_ = v1844
	var v1845 int32
	_ = v1845
	var v1846 int32
	_ = v1846
	var v1848 int32
	_ = v1848
	var v1852 int32
	_ = v1852
	var v1855 int32
	_ = v1855
	var v1856 int32
	_ = v1856
	var v1857 int32
	_ = v1857
	var v1860 float64
	_ = v1860
	var v1867 int32
	_ = v1867
	var v1876 int32
	_ = v1876
	var v1880 int32
	_ = v1880
	var v1884 int32
	_ = v1884
	var v1892 int32
	_ = v1892
	var v1900 int32
	_ = v1900
	var v1901 int32
	_ = v1901
	var v1904 int32
	_ = v1904
	var v1905 int32
	_ = v1905
	var v1908 int32
	_ = v1908
	var v1917 int32
	_ = v1917
	var v1952 int32
	_ = v1952
	var v1954 int32
	_ = v1954
	var v1957 int32
	_ = v1957
	var v1958 int32
	_ = v1958
	var v1959 int32
	_ = v1959
	var v1960 int64
	_ = v1960
	var v1961 int64
	_ = v1961
	var v1964 int32
	_ = v1964
	var v1966 int32
	_ = v1966
	var v1970 int64
	_ = v1970
	var v1971 int64
	_ = v1971
	var v1981 int32
	_ = v1981
	var v2028 int32
	_ = v2028
	var v2031 int32
	_ = v2031
	var v2032 int64
	_ = v2032
	var v2033 int64
	_ = v2033
	var v2038 int32
	_ = v2038
	var v2039 int32
	_ = v2039
	var v2040 int64
	_ = v2040
	var v2041 int64
	_ = v2041
	var v2044 int64
	_ = v2044
	var v2047 int64
	_ = v2047
	var v2052 int64
	_ = v2052
	var v2065 int32
	_ = v2065
	var v2069 int32
	_ = v2069
	var v2073 int32
	_ = v2073
	var v2074 int32
	_ = v2074
	var v2075 int32
	_ = v2075
	var v2078 int32
	_ = v2078
	var v2122 int32
	_ = v2122
	var v2123 int64
	_ = v2123
	var v2128 int32
	_ = v2128
	var v2129 int32
	_ = v2129
	var v2139 int32
	_ = v2139
	var v2176 int32
	_ = v2176
	var v2179 int32
	_ = v2179
	var v2183 int32
	_ = v2183
	var v2205 float64
	_ = v2205
	var v2210 float64
	_ = v2210
	var v2214 float64
	_ = v2214
	var v2215 float64
	_ = v2215
	var v2216 float64
	_ = v2216
	var v2222 float64
	_ = v2222
	var v2229 int32
	_ = v2229
	var v2232 int32
	_ = v2232
	var v2236 int32
	_ = v2236
	var v2285 int32
	_ = v2285
	var v2307 float64
	_ = v2307
	var v2312 float64
	_ = v2312
	var v2316 float64
	_ = v2316
	var v2317 float64
	_ = v2317
	var v2318 float64
	_ = v2318
	var v2324 float64
	_ = v2324
	var v2339 int32
	_ = v2339
	var v2374 int32
	_ = v2374
	var v2384 int64
	_ = v2384
	var v2385 int64
	_ = v2385
	var v2388 int64
	_ = v2388
	var v2398 int32
	_ = v2398
	v44 = m.G0
	v46 = v44 + int32(-64)
	m.G0 = v46
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 56, 8))) = int64(0)
	v59 = v46 - ((v49-l2)<<(uint(int32(3))%32)+int32(15))&int32(-16)
	m.G0 = v59
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10404, 4)))
	if v61 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v46 - int32(-64)
	return v2398
L2:
	;
	if v526 != 0 {
		goto L94
	} else {
		goto L95
	}
L3:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10632, 4)))
	if v64 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	F__ZN3THD17send_kill_messageEv(m, v48)
	mBase = m.M
	v627 = m.ExcPending
	if v627 != 0 {
		goto L9
	} else {
		goto L93
	}
L6:
	;
	F__ZN10Apc_target20process_apc_requestsEb(m, v48+int32(10624), int32(0))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 3672, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 3672, 4))) = v72 + int32(1)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	if v76 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	return int32(0)
L10:
	;
	goto L8
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 52, 4))) = v59
	goto L41
L12:
	;
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 72, 8)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if base.Ui32(l2) <= base.Ui32(v78) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	goto L14
L14:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if base.Ui32(l2) <= base.Ui32(v235) {
		goto L28
	} else {
		goto L29
	}
L15:
	;
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 72, 8)))
	v419 = v233 & l1
	v431 = l1 & v77
	goto L11
L16:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 600, 4)))
	v203 = v188
	goto L15
L17:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v81 = int32(296)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+l2*v81-v81)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 144, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 604, 4)))
	if v89 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v100 = v89
	goto L19
L19:
	;
	if v100 == v76 {
		goto L16
	} else {
		goto L21
	}
L20:
	;
	goto L16
L21:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 68, 4)))
	if v136 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 600, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 40, 4)))
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 36, 4)))
	if v140 != v141 {
		v203 = v139
		goto L15
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 604, 4)))
	if v144 != 0 {
		v100 = v144
		goto L19
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	goto L20
L27:
	;
	v390 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 8)))
	v391 = v390 & l1
	if l2 == v235 {
		goto L37
	} else {
		goto L38
	}
L28:
	;
	v389 = l0 + int32(168)
	goto L27
L29:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v238 = int32(296)
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237+l2*v238-v238)), 0, 4)))
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 144, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 604, 4)))
	if v246 == int32(0) {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v257 = v246
	goto L31
L31:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 68, 4)))
	if v292 != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	goto L28
L33:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 604, 4)))
	if v300 != 0 {
		v257 = v300
		goto L31
	} else {
		goto L36
	}
L34:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 600, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 40, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 36, 4)))
	if v294 == v295 {
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v389 = v293 + int32(72)
	goto L27
L36:
	;
	goto L32
L37:
	;
	v393 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 45, 1))))
	if v393&int32(1) == int32(0) {
		v419 = v391
		v431 = l1
		goto L11
	} else {
		goto L40
	}
L38:
	;
	v400 = v391
	goto L39
L39:
	;
	v419 = v400
	v431 = l1
	goto L11
L40:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v399 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 440, 8)))
	v400 = v399
	goto L39
L41:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10300, 4)))
	if v446 != 0 {
		goto L50
	} else {
		goto L51
	}
L43:
	;
	v617 = int32(m.ExcTag)
	v618 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v59
	v623 = F__ZN18Json_writer_objectD2Ev(m, v44+int32(-28))
	mBase = m.M
	v624 = m.ExcPending
	if v624 != 0 {
		goto L9
	} else {
		goto L92
	}
L44:
	;
	goto L73
L45:
	;
	v511 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 1))) = uint8(v511)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4))) = int32(16762568)
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 28, 4))) = v515
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4))) = v515
	if v515 == v511 {
		goto L68
	} else {
		goto L69
	}
L46:
	;
	v504 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 1))) = uint8(v504)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4))) = int32(16762568)
	v526 = v504
	v527 = v502
	v528 = v503
	goto L44
L47:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 36, 4)))
	if v487 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L48:
	;
	v477 = l0 + int32(4)
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v481 = v478 + l2<<(uint(int32(2))%32)
	if v474 == int32(0) {
		v502 = v481
		v503 = v477
		goto L46
	} else {
		goto L61
	}
L49:
	;
	v456 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 48, 1))) = uint8(v456)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4))) = int32(16257352)
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4))) = v460
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4))) = v460
	if v460 == v456 {
		goto L54
	} else {
		goto L55
	}
L50:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 36, 4)))
	if v447 == int32(0) {
		goto L49
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	v450 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 48, 1))) = uint8(v450)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4))) = int32(16257352)
	v474 = v446
	goto L48
L53:
	;
	goto L52
L54:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v484 = v446
	v485 = v467 + l2<<(uint(int32(2))%32)
	v486 = l0 + int32(4)
	goto L47
L55:
	;
	goto L56
L56:
	;
	goto L57
L57:
	;
	F__ZN11Json_writer12start_objectEv(m, v460)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10300, 4)))
	v474 = v473
	goto L48
L59:
	;
	goto L43
L60:
	;
	goto L58
L61:
	;
	v484 = v474
	v485 = v481
	v486 = v477
	goto L47
L62:
	;
	F__Z17trace_plan_prefixP18Json_writer_objectP4JOINjy(m, v44+int32(-28), l0, l2, l1)
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L43
	} else {
		goto L65
	}
L63:
	;
	v497 = v484
	goto L64
L64:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 36, 4)))
	if v498 == int32(0) {
		goto L45
	} else {
		goto L67
	}
L65:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10300, 4)))
	if v494 == int32(0) {
		v502 = v485
		v503 = v486
		goto L46
	} else {
		goto L66
	}
L66:
	;
	v497 = v494
	goto L64
L67:
	;
	v502 = v485
	v503 = v486
	goto L46
L68:
	;
	v526 = int32(0)
	v527 = v485
	v528 = v486
	goto L44
L69:
	;
	goto L70
L70:
	;
	v522 = F__ZN11Json_writer10add_memberEPKc(m, v515, int32(8490745))
	mBase = m.M
	v523 = m.ExcPending
	if v523 != 0 {
		goto L43
	} else {
		goto L71
	}
L71:
	;
	F__ZN11Json_writer11start_arrayEv(m, v515)
	mBase = m.M
	v525 = m.ExcPending
	if v525 != 0 {
		goto L43
	} else {
		goto L72
	}
L72:
	;
	v526 = v515
	v527 = v485
	v528 = v486
	goto L44
L73:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if base.Ui32(l2) <= base.Ui32(v529) {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	v601 = int32(m.ExcTag)
	v602 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v59
	v607 = F__ZN17Json_writer_arrayD2Ev(m, v44+int32(-44))
	mBase = m.M
	v608 = m.ExcPending
	if v608 != 0 {
		goto L43
	} else {
		goto L91
	}
L76:
	;
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 52, 4)))
	v587 = v586 - v59
	v589 = v587 >> (uint(int32(3)) % 32)
	if base.Ui32(v589) < base.Ui32(int32(2)) {
		goto L2
	} else {
		goto L89
	}
L77:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8))) = v419
	v581 = F__ZL20get_costs_for_tablesP4JOINyjdP18Json_writer_objectPP13st_join_tablePP13SORT_POSITIONPyb(m, l0, l1, l2, l3, v527, v44+int32(-12), v44+int32(-56), int32(0))
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		goto L75
	} else {
		goto L88
	}
L78:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	if base.Ui32(v531) < base.Ui32(int32(2)) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534+l2*int32(296)-int32(20))), 0, 4)))
	if v540 != int32(3) {
		goto L77
	} else {
		goto L80
	}
L80:
	;
	v543 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
	v544 = v543 & v419
	if v544 == int64(0) {
		goto L77
	} else {
		goto L81
	}
L81:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8))) = v544
	v553 = F__ZL20get_costs_for_tablesP4JOINyjdP18Json_writer_objectPP13st_join_tablePP13SORT_POSITIONPyb(m, l0, l1, l2, l3, v527, v44+int32(-12), v44+int32(-56), int32(1))
	mBase = m.M
	v554 = m.ExcPending
	if v554 != 0 {
		goto L75
	} else {
		goto L82
	}
L82:
	;
	if v553 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4)))
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 4)))
	v558 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 440, 8)))
	v585 = v558
	goto L76
L84:
	;
	goto L85
L85:
	;
	v559 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8)))
	v562 = v419 & (v559 ^ int64(-1))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8))) = v562
	v564 = int64(0)
	if v562 == v564 {
		v585 = v564
		goto L76
	} else {
		goto L86
	}
L86:
	;
	v572 = F__ZL20get_costs_for_tablesP4JOINyjdP18Json_writer_objectPP13st_join_tablePP13SORT_POSITIONPyb(m, l0, l1, l2, l3, v527, v44+int32(-12), v44+int32(-56), int32(0))
	mBase = m.M
	v573 = m.ExcPending
	if v573 != 0 {
		goto L75
	} else {
		goto L87
	}
L87:
	;
	v585 = v564
	goto L76
L88:
	;
	v585 = int64(0)
	goto L76
L89:
	;
	F_my_qsort(m, v59, v589, int32(8), int32(11423))
	mBase = m.M
	v595 = m.ExcPending
	if v595 != 0 {
		goto L75
	} else {
		goto L90
	}
L90:
	;
	goto L2
L91:
	;
	{
		m.ExcTag = uint32(v601)
		m.ExcVals[0] = uint64(v602)
		m.ExcPending = 1
	}
	goto L43
L92:
	;
	{
		m.ExcTag = uint32(v617)
		m.ExcVals[0] = uint64(v618)
		m.ExcPending = 1
	}
	goto L9
L93:
	;
	v2398 = int32(-2)
	goto L1
L94:
	;
	goto L97
L95:
	;
	goto L96
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4))) = int32(16257352)
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4)))
	if v639 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L97:
	;
	F__ZN11Json_writer9end_arrayEv(m, v526)
	mBase = m.M
	v630 = m.ExcPending
	if v630 != 0 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	goto L96
L99:
	;
	m.ExcPending = 0
	m.G0 = v59
	F__ZSt9terminatev(m)
	mBase = m.M
	v636 = m.ExcPending
	if v636 != 0 {
		goto L9
	} else {
		goto L101
	}
L100:
	;
	goto L98
L101:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L102:
	;
	v653 = int32(1)
	v657 = int32(296)
	v658 = l2 * v657
	v660 = v658 + v657
	v662 = v44 + int32(-40)
	v664 = v44 + int32(-24)
	v665 = float64(1.7976931348623157e+308)
	v688 = v59
	v694 = v665
	v699 = v665
	v703 = v665
	v704 = v665
	v705 = v665
	v711 = v665
	goto L110
L103:
	;
	v642 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 48, 1))))
	if v642&int32(1) != 0 {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	goto L105
L105:
	;
	F__ZN11Json_writer10end_objectEv(m, v639)
	mBase = m.M
	v646 = m.ExcPending
	if v646 != 0 {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	goto L102
L107:
	;
	m.ExcPending = 0
	m.G0 = v59
	F__ZSt9terminatev(m)
	mBase = m.M
	v652 = m.ExcPending
	if v652 != 0 {
		goto L9
	} else {
		goto L109
	}
L108:
	;
	goto L106
L109:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L110:
	;
	if base.Ui32(v586) <= base.Ui32(v688) {
		goto L113
	} else {
		goto L114
	}
L111:
	;
	v2374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4))) = v2374 + int32(base.Ui32(v587)>>(uint(int32(2))%32))*int32(-296)
	if v585 == int64(0) {
		goto L426
	} else {
		goto L427
	}
L112:
	;
	goto L111
L113:
	;
	v2339 = int32(0)
	goto L112
L114:
	;
	goto L115
L115:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 4)))
	v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
	v721 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 440, 8)))
	v722 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 56, 8)))
	if v721&v722 != int64(0) {
		v2307 = v694
		v2312 = v699
		v2316 = v703
		v2317 = v704
		v2318 = v705
		v2324 = v711
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v688 = v688 + int32(8)
	v694 = v2307
	v699 = v2312
	v703 = v2316
	v704 = v2317
	v705 = v2318
	v711 = v2324
	goto L110
L117:
	;
	v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 664, 4)))
	v727 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 272, 8)))
	v728 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 728, 8)))
	if v727&(v728^int64(-1)) != int64(0) {
		v2307 = v694
		v2312 = v699
		v2316 = v703
		v2317 = v704
		v2318 = v705
		v2324 = v711
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v734 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v720)), 144, 4)))
	v735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v734)), 604, 4)))
	if v735 != 0 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v744 = v735
	goto L122
L120:
	;
	v834 = v721
	goto L121
L121:
	;
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	goto L135
L122:
	;
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 260, 4)))
	if v744 == v779 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
	v816 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 440, 8)))
	v834 = v816
	goto L121
L124:
	;
	goto L123
L125:
	;
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 68, 4)))
	if v781 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v784 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 600, 4)))
	v785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 36, 4)))
	v786 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v784)), 36, 4))) = v785 + v786
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 600, 4)))
	v790 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 36, 4)))
	if v790 == v786 {
		goto L129
	} else {
		goto L130
	}
L127:
	;
	goto L128
L128:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 604, 4)))
	if v811 != 0 {
		v744 = v811
		goto L122
	} else {
		goto L133
	}
L129:
	;
	v793 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 272, 8)))
	v794 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 272, 8))) = v793 | v794
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 600, 4)))
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v797)), 36, 4)))
	v799 = v797
	v800 = v798
	goto L131
L130:
	;
	v799 = v789
	v800 = v790
	goto L131
L131:
	;
	v801 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v799)), 40, 4)))
	if v800 != v801 {
		goto L124
	} else {
		goto L132
	}
L132:
	;
	v803 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 272, 8)))
	v804 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v799)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v726)), 272, 8))) = v803 & (v804 ^ int64(-1))
	goto L128
L133:
	;
	goto L124
L134:
	;
	v2307 = v2205
	v2312 = v2210
	v2316 = v2214
	v2317 = v2215
	v2318 = v2216
	v2324 = v2222
	goto L116
L135:
	;
	goto L140
L136:
	;
	goto L134
L137:
	;
	m.ExcPending = 0
	m.G0 = v59
	F__ZSt9terminatev(m)
	mBase = m.M
	v2285 = m.ExcPending
	if v2285 != 0 {
		goto L9
	} else {
		goto L425
	}
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4))) = int32(16257352)
	v2229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4)))
	if v2229 == int32(0) {
		goto L134
	} else {
		goto L422
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4))) = int32(16257352)
	v2176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4)))
	if v2176 == int32(0) {
		v2339 = v2139
		goto L112
	} else {
		goto L419
	}
L140:
	;
	v861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10300, 4)))
	if v861 != 0 {
		goto L147
	} else {
		goto L148
	}
L141:
	;
	v2139 = v2065
	goto L139
L142:
	;
	v2122 = int32(m.ExcTag)
	v2123 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v59
	v2128 = F__ZN18Json_writer_objectD2Ev(m, v44+int32(-28))
	mBase = m.M
	v2129 = m.ExcPending
	if v2129 != 0 {
		goto L137
	} else {
		goto L415
	}
L143:
	;
	v900 = v860 + v658
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 4, 4)))
	base.MemoryCopy(m, v900, v901, int32(152))
	v904 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 162, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 162, 8))) = v904
	v906 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 156, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 156, 8))) = v906
	v908 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 193, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 193, 8))) = v908
	v910 = int32(180)
	base.Simd_p_fx161(m, v901, v900)
	v914 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 225, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 225, 8))) = v914
	v916 = int32(212)
	base.Simd_p_fx162(m, v901, v900)
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 260, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 260, 4))) = v920
	v922 = int32(244)
	base.Simd_p_fx163(m, v901, v900)
	v926 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 264, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 264, 8))) = v926
	v928 = int32(272)
	base.Simd_p_fx164(m, v901, v900)
	v932 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 288, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 288, 2))) = uint16(v932)
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 4, 4)))
	v935 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 24, 8)))
	v937 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_div(v937, v935), l3) != 0 {
		goto L160
	} else {
		goto L161
	}
L144:
	;
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 36, 4)))
	if v889 != 0 {
		goto L143
	} else {
		goto L157
	}
L145:
	;
	if v883 == int32(0) {
		goto L143
	} else {
		goto L156
	}
L146:
	;
	v871 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 48, 1))) = uint8(v871)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4))) = int32(16257352)
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4))) = v875
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4))) = v875
	if v875 == v871 {
		v887 = v861
		goto L144
	} else {
		goto L151
	}
L147:
	;
	v862 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 36, 4)))
	if v862 == int32(0) {
		goto L146
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	v865 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 8, 1))) = uint8(v865)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 4))) = int32(16257352)
	v883 = v861
	goto L145
L150:
	;
	goto L149
L151:
	;
	goto L152
L152:
	;
	F__ZN11Json_writer12start_objectEv(m, v875)
	mBase = m.M
	v881 = m.ExcPending
	if v881 != 0 {
		goto L154
	} else {
		goto L155
	}
L153:
	;
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10300, 4)))
	v883 = v882
	goto L145
L154:
	;
	goto L142
L155:
	;
	goto L153
L156:
	;
	v887 = v883
	goto L144
L157:
	;
	F__Z17trace_plan_prefixP18Json_writer_objectP4JOINjy(m, v44+int32(-28), l0, l2, l1)
	mBase = m.M
	v893 = m.ExcPending
	if v893 != 0 {
		goto L142
	} else {
		goto L158
	}
L158:
	;
	F__ZN18Json_writer_object14add_table_nameEPK13st_join_table(m, v44+int32(-28), v719)
	mBase = m.M
	v897 = m.ExcPending
	if v897 != 0 {
		goto L142
	} else {
		goto L159
	}
L159:
	;
	goto L143
L160:
	;
	v941 = base.F64_mul(l3, v935)
	goto L162
L161:
	;
	v941 = v937
	goto L162
L162:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8))) = v941
	v943 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 48, 8)))
	v945 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v945, v943), l4) != 0 {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v949 = base.F64_add(l4, v943)
	goto L165
L164:
	;
	v949 = v945
	goto L165
L165:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8))) = v949
	v951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4)))
	if v951 != 0 {
		goto L166
	} else {
		goto L167
	}
L166:
	;
	v955 = F__ZN18Json_writer_object3addEPKcd(m, v44+int32(-28), int32(8569405), v941)
	mBase = m.M
	v956 = m.ExcPending
	if v956 != 0 {
		goto L142
	} else {
		goto L169
	}
L167:
	;
	v962 = v941
	goto L168
L168:
	;
	F__Z19optimize_semi_joinsP4JOINyjPdS1_P8POSITION(m, l0, l1, l2, v44+int32(-56), v46, v934+int32(296))
	mBase = m.M
	v968 = m.ExcPending
	if v968 != 0 {
		goto L142
	} else {
		goto L171
	}
L169:
	;
	v958 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8)))
	v959 = F__ZN18Json_writer_object3addEPKcd(m, v955, int32(8569388), v958)
	mBase = m.M
	v960 = m.ExcPending
	if v960 != 0 {
		goto L142
	} else {
		goto L170
	}
L170:
	;
	v961 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8)))
	v962 = v961
	goto L168
L171:
	;
	v970 = v900 + int32(24)
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 272, 4)))
	if v971 == int32(0) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v1009 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 8)))
	v1010 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8)))
	if base.F64_le(v1009, base.F64_add(v1010, float64(1e-07))) != 0 {
		goto L184
	} else {
		goto L185
	}
L173:
	;
	v974 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8)))
	v975 = base.F64_div(v974, v962)
	if base.F64_lt(v975, float64(1)) != 0 {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v978 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 8))) = base.F64_mul(v975, v978)
	goto L176
L175:
	;
	goto L176
L176:
	;
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4)))
	if v981 == int32(0) {
		goto L172
	} else {
		goto L177
	}
L177:
	;
	v987 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 8)))
	v988 = F__ZN18Json_writer_object3addEPKcd(m, v44+int32(-28), int32(8434366), v987)
	mBase = m.M
	v989 = m.ExcPending
	if v989 != 0 {
		goto L142
	} else {
		goto L178
	}
L178:
	;
	v991 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8)))
	v992 = F__ZN18Json_writer_object3addEPKcd(m, v988, int32(8569402), v991)
	mBase = m.M
	v993 = m.ExcPending
	if v993 != 0 {
		goto L142
	} else {
		goto L179
	}
L179:
	;
	v994 = float64(0)
	v996 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 8, 8)))
	if base.F64_ne(v996, v994) != 0 {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v999 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 8)))
	v1003 = base.F64_mul(base.F64_div(v999, v996), float64(100))
	goto L182
L181:
	;
	v1003 = v994
	goto L182
L182:
	;
	v1004 = F__ZN18Json_writer_object3addEPKcd(m, v992, int32(8680626), v1003)
	mBase = m.M
	v1005 = m.ExcPending
	if v1005 != 0 {
		goto L142
	} else {
		goto L183
	}
L183:
	;
	goto L172
L184:
	;
	v1014 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4)))
	if v1014 == int32(0) {
		goto L187
	} else {
		goto L188
	}
L185:
	;
	goto L186
L186:
	;
	v1208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	if v1208 != 0 {
		goto L220
	} else {
		goto L221
	}
L187:
	;
	v1046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
	v1049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046+int32(144))), 0, 4)))
	v1050 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1049)), 604, 4)))
	if v1050 == int32(0) {
		goto L197
	} else {
		goto L198
	}
L188:
	;
	v1018 = F__ZN11Json_writer10add_memberEPKc(m, v1014, int32(8435305))
	mBase = m.M
	v1019 = m.ExcPending
	if v1019 != 0 {
		goto L142
	} else {
		goto L189
	}
L189:
	;
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4)))
	F__ZN11Json_writer8add_boolEb(m, v1020, int32(1))
	mBase = m.M
	v1023 = m.ExcPending
	if v1023 != 0 {
		goto L142
	} else {
		goto L190
	}
L190:
	;
	v1024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4)))
	if v1024 == int32(0) {
		goto L187
	} else {
		goto L191
	}
L191:
	;
	v1027 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8)))
	v1029 = F__ZN11Json_writer10add_memberEPKc(m, v1024, int32(8435376))
	mBase = m.M
	v1030 = m.ExcPending
	if v1030 != 0 {
		goto L142
	} else {
		goto L192
	}
L192:
	;
	v1031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v1031, v1027)
	mBase = m.M
	v1033 = m.ExcPending
	if v1033 != 0 {
		goto L142
	} else {
		goto L193
	}
L193:
	;
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4)))
	if v1034 == int32(0) {
		goto L187
	} else {
		goto L194
	}
L194:
	;
	v1037 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 8)))
	v1039 = F__ZN11Json_writer10add_memberEPKc(m, v1034, int32(8435352))
	mBase = m.M
	v1040 = m.ExcPending
	if v1040 != 0 {
		goto L142
	} else {
		goto L195
	}
L195:
	;
	v1041 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v1041, v1037)
	mBase = m.M
	v1043 = m.ExcPending
	if v1043 != 0 {
		goto L142
	} else {
		goto L196
	}
L196:
	;
	goto L187
L197:
	;
	v1173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 668, 4)))
	if v1173 == int32(0) {
		goto L211
	} else {
		goto L212
	}
L198:
	;
	v1053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 664, 4)))
	v1062 = v1050
	goto L199
L199:
	;
	v1097 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 260, 4)))
	if v1062 == v1097 {
		goto L197
	} else {
		goto L201
	}
L200:
	;
	goto L197
L201:
	;
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 68, 4)))
	if v1099 == int32(0) {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	v1102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 600, 4)))
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102)), 36, 4)))
	v1104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102)), 40, 4)))
	v1105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 272, 8)))
	v1106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 272, 8))) = v1105 | v1106
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102)), 36, 4)))
	v1111 = v1109 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102)), 36, 4))) = v1111
	if v1111 == int32(0) {
		goto L205
	} else {
		goto L206
	}
L203:
	;
	goto L204
L204:
	;
	v1126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 604, 4)))
	if v1126 != 0 {
		v1062 = v1126
		goto L199
	} else {
		goto L209
	}
L205:
	;
	v1115 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 272, 8)))
	v1116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1102)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 272, 8))) = v1115 & (v1116 ^ int64(-1))
	goto L207
L206:
	;
	goto L207
L207:
	;
	if v1103 != v1104 {
		goto L197
	} else {
		goto L208
	}
L208:
	;
	goto L204
L209:
	;
	goto L200
L210:
	;
	v2205 = v694
	v2210 = v699
	v2214 = v703
	v2215 = v704
	v2216 = v705
	v2222 = v711
	goto L138
L211:
	;
	goto L210
L212:
	;
	v1176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 664, 4)))
	v1177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 104, 8)))
	v1178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1176)), 104, 8))) = v1177 & (v1178 ^ int64(-1))
	v1183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 664, 4)))
	v1184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 260, 4)))
	if v1184 != 0 {
		goto L211
	} else {
		goto L213
	}
L213:
	;
	v1185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1173)), 72, 8)))
	v1186 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 88, 8)))
	v1189 = v1185 & (v1186 ^ int64(-1))
	if l1&v1189 == v1189 {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v1192 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 280, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 280, 8))) = v1192 & (v1185 ^ int64(-1))
	goto L210
L215:
	;
	goto L216
L216:
	;
	v1197 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 280, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1183)), 280, 8))) = v1197 | v1185
	goto L211
L217:
	;
	v1673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1673+v658)), 40, 8))) = v1670
	v1676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v1678 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 8)))
	v1679 = base.F64_mul(l3, v1678)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1676+v658)), 88, 8))) = v1679
	v1681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10300, 4)))
	if v1681 == int32(0) {
		goto L318
	} else {
		goto L319
	}
L218:
	;
	if base.F64_eq(v1469, float64(1)) != 0 {
		v1670 = v1464
		goto L217
	} else {
		goto L311
	}
L219:
	;
	v1472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4)))
	if v1472 != 0 {
		goto L280
	} else {
		goto L281
	}
L220:
	;
	v1209 = int32(0)
	v1210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 1))))
	if v1210 != int32(1) {
		goto L224
	} else {
		goto L225
	}
L221:
	;
	v1457 = v694
	v1459 = v699
	v1460 = v703
	v1461 = v704
	v1462 = v705
	v1463 = v711
	goto L222
L222:
	;
	v1464 = float64(1)
	if base.Ui32(l6) < base.Ui32(int32(2)) {
		v1670 = v1464
		goto L217
	} else {
		goto L276
	}
L223:
	;
	v1237 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8)))
	if base.F64_gt(v699, v1237) != 0 {
		goto L240
	} else {
		goto L241
	}
L224:
	;
	v1230 = int32(0)
	v1232 = v1209
	v1233 = v703
	v1234 = v704
	v1235 = v705
	v1236 = v711
	goto L223
L225:
	;
	goto L226
L226:
	;
	v1214 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 128, 8)))
	if v1214&v431 == int64(0) {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v1222 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8)))
	v1223 = base.F64_lt(v1222, v703)
	if v1223 != 0 {
		goto L230
	} else {
		goto L231
	}
L228:
	;
	v1218 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 16, 8)))
	if base.F64_lt(v1218, float64(2)) != 0 {
		goto L227
	} else {
		goto L229
	}
L229:
	;
	v1230 = int32(0)
	v1232 = v1209
	v1233 = v703
	v1234 = v704
	v1235 = v705
	v1236 = v711
	goto L223
L230:
	;
	v1224 = v1010
	goto L232
L231:
	;
	v1224 = v705
	goto L232
L232:
	;
	if v1223 != 0 {
		goto L233
	} else {
		goto L234
	}
L233:
	;
	v1225 = v1222
	goto L235
L234:
	;
	v1225 = v703
	goto L235
L235:
	;
	if base.F64_lt(v1010, v704) == int32(0) {
		v1230 = v1223
		v1232 = v1209
		v1233 = v1225
		v1234 = v704
		v1235 = v1224
		v1236 = v711
		goto L223
	} else {
		goto L236
	}
L236:
	;
	v1230 = v1223
	v1232 = int32(1)
	v1233 = v1225
	v1234 = v1010
	v1235 = v1224
	v1236 = v1222
	goto L223
L237:
	;
	v1434 = int32(0)
	v1440 = base.B2i32(base.F64_ge(v1010, v1235) == v1434) | (v1230 | base.B2i32(base.F64_ge(v1237, v1233) == v1434))
	v1448 = base.B2i32(base.F64_ge(v1010, v1234) == v1434) | (v1232 | base.B2i32(base.F64_ge(v1237, v1236) == v1434))
	if v1448 != int32(1) {
		goto L219
	} else {
		goto L274
	}
L238:
	;
	v1431 = v699
	v1432 = v694
	goto L237
L239:
	;
	v1261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4)))
	if v1261 != 0 {
		goto L249
	} else {
		goto L250
	}
L240:
	;
	if base.F64_le(v1237, v699) == int32(0) {
		goto L238
	} else {
		goto L245
	}
L241:
	;
	if base.F64_lt(v1010, v694) != 0 {
		goto L240
	} else {
		goto L242
	}
L242:
	;
	v1240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if l2 != v1240 {
		goto L239
	} else {
		goto L243
	}
L243:
	;
	v1242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
	v1243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v1242 != v1243 {
		goto L239
	} else {
		goto L244
	}
L244:
	;
	goto L240
L245:
	;
	if base.F64_le(v1010, v694) == int32(0) {
		goto L238
	} else {
		goto L246
	}
L246:
	;
	v1251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
	v1252 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 128, 8)))
	if v1251&v1252 == int64(0) {
		v1431 = v1237
		v1432 = v1010
		goto L237
	} else {
		goto L247
	}
L247:
	;
	v1256 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 16, 8)))
	if base.F64_lt(v1256, float64(2)) == int32(0) {
		v1431 = v699
		v1432 = v694
		goto L237
	} else {
		goto L248
	}
L248:
	;
	v1431 = v1237
	v1432 = v1010
	goto L237
L249:
	;
	v1263 = F__ZN11Json_writer10add_memberEPKc(m, v1261, int32(8699195))
	mBase = m.M
	v1264 = m.ExcPending
	if v1264 != 0 {
		goto L142
	} else {
		goto L252
	}
L250:
	;
	goto L251
L251:
	;
	v1269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
	v1272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1269+int32(144))), 0, 4)))
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1272)), 604, 4)))
	if v1273 == int32(0) {
		goto L254
	} else {
		goto L255
	}
L252:
	;
	v1265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4)))
	F__ZN11Json_writer8add_boolEb(m, v1265, int32(1))
	mBase = m.M
	v1268 = m.ExcPending
	if v1268 != 0 {
		goto L142
	} else {
		goto L253
	}
L253:
	;
	goto L251
L254:
	;
	v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 668, 4)))
	if v1396 == int32(0) {
		goto L268
	} else {
		goto L269
	}
L255:
	;
	v1276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 664, 4)))
	v1285 = v1273
	goto L256
L256:
	;
	v1320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1276)), 260, 4)))
	if v1285 == v1320 {
		goto L254
	} else {
		goto L258
	}
L257:
	;
	goto L254
L258:
	;
	v1322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 68, 4)))
	if v1322 == int32(0) {
		goto L259
	} else {
		goto L260
	}
L259:
	;
	v1325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 600, 4)))
	v1326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 36, 4)))
	v1327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 40, 4)))
	v1328 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1276)), 272, 8)))
	v1329 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1276)), 272, 8))) = v1328 | v1329
	v1332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 36, 4)))
	v1334 = v1332 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 36, 4))) = v1334
	if v1334 == int32(0) {
		goto L262
	} else {
		goto L263
	}
L260:
	;
	goto L261
L261:
	;
	v1349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1285)), 604, 4)))
	if v1349 != 0 {
		v1285 = v1349
		goto L256
	} else {
		goto L266
	}
L262:
	;
	v1338 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1276)), 272, 8)))
	v1339 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1276)), 272, 8))) = v1338 & (v1339 ^ int64(-1))
	goto L264
L263:
	;
	goto L264
L264:
	;
	if v1326 != v1327 {
		goto L254
	} else {
		goto L265
	}
L265:
	;
	goto L261
L266:
	;
	goto L257
L267:
	;
	v2205 = v694
	v2210 = v699
	v2214 = v1233
	v2215 = v1234
	v2216 = v1235
	v2222 = v1236
	goto L138
L268:
	;
	goto L267
L269:
	;
	v1399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 664, 4)))
	v1400 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1399)), 104, 8)))
	v1401 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1396)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1399)), 104, 8))) = v1400 & (v1401 ^ int64(-1))
	v1406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 664, 4)))
	v1407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1406)), 260, 4)))
	if v1407 != 0 {
		goto L268
	} else {
		goto L270
	}
L270:
	;
	v1408 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1396)), 72, 8)))
	v1409 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1406)), 88, 8)))
	v1412 = v1408 & (v1409 ^ int64(-1))
	if l1&v1412 == v1412 {
		goto L271
	} else {
		goto L272
	}
L271:
	;
	v1415 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1406)), 280, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1406)), 280, 8))) = v1415 & (v1408 ^ int64(-1))
	goto L267
L272:
	;
	goto L273
L273:
	;
	v1420 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1406)), 280, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1406)), 280, 8))) = v1420 | v1408
	goto L268
L274:
	;
	if v1440 == int32(0) {
		goto L219
	} else {
		goto L275
	}
L275:
	;
	v1457 = v1432
	v1459 = v1431
	v1460 = v1233
	v1461 = v1234
	v1462 = v1235
	v1463 = v1236
	goto L222
L276:
	;
	v1465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 272, 4)))
	if v1465 != 0 {
		v1670 = v1464
		goto L217
	} else {
		goto L277
	}
L277:
	;
	v1469 = F__ZL28table_after_join_selectivityP4JOINjP13st_join_tableyPd(m, l0, l2, v719, l1&(v834^int64(-1)), v970)
	mBase = m.M
	v1470 = m.ExcPending
	if v1470 != 0 {
		goto L142
	} else {
		goto L278
	}
L278:
	;
	v1471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4)))
	if v1471 != 0 {
		goto L218
	} else {
		goto L279
	}
L279:
	;
	v1670 = v1469
	goto L217
L280:
	;
	v1474 = F__ZN11Json_writer10add_memberEPKc(m, v1472, int32(8699195))
	mBase = m.M
	v1475 = m.ExcPending
	if v1475 != 0 {
		goto L142
	} else {
		goto L283
	}
L281:
	;
	goto L282
L282:
	;
	v1484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
	v1487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1484+int32(144))), 0, 4)))
	v1488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1487)), 604, 4)))
	if v1488 == int32(0) {
		goto L291
	} else {
		goto L292
	}
L283:
	;
	v1476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4)))
	if v1440 != 0 {
		goto L284
	} else {
		goto L285
	}
L284:
	;
	v1479 = int32(0)
	goto L286
L285:
	;
	v1479 = int32(8444404)
	goto L286
L286:
	;
	if v1448 != 0 {
		goto L287
	} else {
		goto L288
	}
L287:
	;
	v1481 = v1479
	goto L289
L288:
	;
	v1481 = int32(8635287)
	goto L289
L289:
	;
	F__ZN11Json_writer7add_strEPKc(m, v1476, v1481)
	mBase = m.M
	v1483 = m.ExcPending
	if v1483 != 0 {
		goto L142
	} else {
		goto L290
	}
L290:
	;
	goto L282
L291:
	;
	v1611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 668, 4)))
	if v1611 == int32(0) {
		goto L305
	} else {
		goto L306
	}
L292:
	;
	v1491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 664, 4)))
	v1500 = v1488
	goto L293
L293:
	;
	v1535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1491)), 260, 4)))
	if v1500 == v1535 {
		goto L291
	} else {
		goto L295
	}
L294:
	;
	goto L291
L295:
	;
	v1537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1500)), 68, 4)))
	if v1537 == int32(0) {
		goto L296
	} else {
		goto L297
	}
L296:
	;
	v1540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1500)), 600, 4)))
	v1541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 36, 4)))
	v1542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 40, 4)))
	v1543 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1491)), 272, 8)))
	v1544 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1491)), 272, 8))) = v1543 | v1544
	v1547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 36, 4)))
	v1549 = v1547 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 36, 4))) = v1549
	if v1549 == int32(0) {
		goto L299
	} else {
		goto L300
	}
L297:
	;
	goto L298
L298:
	;
	v1564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1500)), 604, 4)))
	if v1564 != 0 {
		v1500 = v1564
		goto L293
	} else {
		goto L303
	}
L299:
	;
	v1553 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1491)), 272, 8)))
	v1554 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1540)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1491)), 272, 8))) = v1553 & (v1554 ^ int64(-1))
	goto L301
L300:
	;
	goto L301
L301:
	;
	if v1541 != v1542 {
		goto L291
	} else {
		goto L302
	}
L302:
	;
	goto L298
L303:
	;
	goto L294
L304:
	;
	v2205 = v1432
	v2210 = v1431
	v2214 = v1233
	v2215 = v1234
	v2216 = v1235
	v2222 = v1236
	goto L138
L305:
	;
	goto L304
L306:
	;
	v1614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 664, 4)))
	v1615 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 104, 8)))
	v1616 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1614)), 104, 8))) = v1615 & (v1616 ^ int64(-1))
	v1621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 664, 4)))
	v1622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1621)), 260, 4)))
	if v1622 != 0 {
		goto L305
	} else {
		goto L307
	}
L307:
	;
	v1623 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1611)), 72, 8)))
	v1624 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1621)), 88, 8)))
	v1627 = v1623 & (v1624 ^ int64(-1))
	if l1&v1627 == v1627 {
		goto L308
	} else {
		goto L309
	}
L308:
	;
	v1630 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1621)), 280, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1621)), 280, 8))) = v1630 & (v1623 ^ int64(-1))
	goto L304
L309:
	;
	goto L310
L310:
	;
	v1635 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1621)), 280, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1621)), 280, 8))) = v1635 | v1623
	goto L305
L311:
	;
	v1651 = F__ZN18Json_writer_object3addEPKcd(m, v44+int32(-28), int32(8408068), v1469)
	mBase = m.M
	v1652 = m.ExcPending
	if v1652 != 0 {
		goto L142
	} else {
		goto L312
	}
L312:
	;
	v1653 = float64(0)
	v1655 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 8, 8)))
	if base.F64_ne(v1655, v1653) != 0 {
		goto L313
	} else {
		goto L314
	}
L313:
	;
	v1658 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 8)))
	v1662 = base.F64_mul(base.F64_div(v1658, v1655), float64(100))
	goto L315
L314:
	;
	v1662 = v1653
	goto L315
L315:
	;
	v1663 = F__ZN18Json_writer_object3addEPKcd(m, v1651, int32(8680629), v1662)
	mBase = m.M
	v1664 = m.ExcPending
	if v1664 != 0 {
		goto L142
	} else {
		goto L316
	}
L316:
	;
	v1666 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v970)), 0, 8)))
	v1667 = F__ZN18Json_writer_object3addEPKcd(m, v1663, int32(8434369), v1666)
	mBase = m.M
	v1668 = m.ExcPending
	if v1668 != 0 {
		goto L142
	} else {
		goto L317
	}
L317:
	;
	v1670 = v1469
	goto L217
L318:
	;
	if base.Ui32(l5) < base.Ui32(int32(2)) {
		goto L327
	} else {
		goto L328
	}
L319:
	;
	v1684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1681)), 36, 4)))
	if v1684 != 0 {
		goto L318
	} else {
		goto L320
	}
L320:
	;
	if base.F64_lt(v1670, float64(1)) == int32(0) {
		goto L318
	} else {
		goto L321
	}
L321:
	;
	v1689 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8)))
	if base.F64_lt(v1679, v1689) == int32(0) {
		goto L318
	} else {
		goto L322
	}
L322:
	;
	v1696 = F__ZN18Json_writer_object3addEPKcd(m, v44+int32(-28), int32(8408197), v1670)
	mBase = m.M
	v1697 = m.ExcPending
	if v1697 != 0 {
		goto L142
	} else {
		goto L323
	}
L323:
	;
	v1699 = F__ZN18Json_writer_object3addEPKcd(m, v1696, int32(8408848), v1679)
	mBase = m.M
	v1700 = m.ExcPending
	if v1700 != 0 {
		goto L142
	} else {
		goto L324
	}
L324:
	;
	goto L318
L325:
	;
	v1901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4)))
	v1904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1901+int32(144))), 0, 4)))
	v1905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1904)), 604, 4)))
	if v1905 == int32(0) {
		goto L390
	} else {
		goto L391
	}
L326:
	;
	v1842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4)))
	v1843 = v1842 + v1738
	v1844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1843)), 0, 4)))
	v1845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	v1846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1845)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1843)), 0, 4))) = v1846
	v1848 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1848)), 0, 4))) = v1844
	goto L370
L327:
	;
	v1762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v1763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v1763 == int32(0) {
		v1810 = v1762
		goto L344
	} else {
		goto L345
	}
L328:
	;
	v1705 = l1 & (v834 ^ int64(-1))
	if v1705&v431 == int64(0) {
		goto L327
	} else {
		goto L329
	}
L329:
	;
	v1709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 10300, 4)))
	if v1709 != 0 {
		goto L332
	} else {
		goto L333
	}
L330:
	;
	v1738 = l2 << (uint(int32(2)) % 32)
	v1739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v1740 = v1738 + v1739
	v1741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1740)), 0, 4)))
	v1742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	v1743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1742)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1740)), 0, 4))) = v1743
	v1745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1745)), 0, 4))) = v1741
	goto L339
L331:
	;
	v1720 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 1))) = uint8(v1720)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4))) = int32(16762568)
	v1724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1709)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 28, 4))) = v1724
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 24, 4))) = v1724
	if v1724 == v1720 {
		v1736 = v1720
		goto L330
	} else {
		goto L336
	}
L332:
	;
	v1710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1709)), 36, 4)))
	if v1710 == int32(0) {
		goto L331
	} else {
		goto L335
	}
L333:
	;
	goto L334
L334:
	;
	v1713 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 8, 1))) = uint8(v1713)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 20, 4))) = int32(16762568)
	v1736 = v1713
	goto L330
L335:
	;
	goto L334
L336:
	;
	v1731 = F__ZN11Json_writer10add_memberEPKc(m, v1724, int32(8569419))
	mBase = m.M
	v1732 = m.ExcPending
	if v1732 != 0 {
		goto L142
	} else {
		goto L337
	}
L337:
	;
	F__ZN11Json_writer11start_arrayEv(m, v1724)
	mBase = m.M
	v1734 = m.ExcPending
	if v1734 != 0 {
		goto L142
	} else {
		goto L338
	}
L338:
	;
	v1736 = v1724
	goto L330
L339:
	;
	v1747 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8)))
	v1750 = F__ZL32best_extension_by_limited_searchP4JOINyjddjjPy(m, l0, v1705, l2+v653, v1679, v1747, l5-v653, l6, v44+int32(-8))
	mBase = m.M
	v1751 = m.ExcPending
	if v1751 != 0 {
		goto L341
	} else {
		goto L342
	}
L341:
	;
	v1752 = int32(m.ExcTag)
	v1753 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v59
	v1758 = F__ZN17Json_writer_arrayD2Ev(m, v44+int32(-44))
	mBase = m.M
	v1759 = m.ExcPending
	if v1759 != 0 {
		goto L142
	} else {
		goto L343
	}
L342:
	;
	goto L326
L343:
	;
	{
		m.ExcTag = uint32(v1752)
		m.ExcVals[0] = uint64(v1753)
		m.ExcPending = 1
	}
	goto L142
L344:
	;
	v1813 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8)))
	v1814 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 8)))
	if base.F64_lt(v1813, v1814) != 0 {
		goto L359
	} else {
		goto L360
	}
L345:
	;
	v1766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v1770 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762+v1766*int32(296))), 0, 4)))
	v1771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1770)), 0, 4)))
	if v1763 == v1771 {
		v1810 = v1762
		goto L344
	} else {
		goto L346
	}
L346:
	;
	v1773 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8)))
	v1776 = base.F64_convert_i64_u(base.I64_trunc_sat_f64_u(v1773))
	v1781 = F_log2(m, base.F64_add(v1776, float64(1)))
	mBase = m.M
	goto L347
L347:
	;
	v1783 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 8)))
	v1785 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27473312, 0, 8)))
	v1787 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27473344, 0, 8)))
	v1790 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27473336, 0, 8)))
	v1793 = base.F64_add(base.F64_mul(v1783, base.F64_add(base.F64_add(v1785, v1787), v1790)), base.F64_mul(base.F64_mul(v1776, float64(2.7046e-06)), v1781))
	v1794 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4)))
	if v1794 != 0 {
		goto L348
	} else {
		goto L349
	}
L348:
	;
	v1796 = F__ZN11Json_writer10add_memberEPKc(m, v1794, int32(8600911))
	mBase = m.M
	v1797 = m.ExcPending
	if v1797 != 0 {
		goto L142
	} else {
		goto L351
	}
L349:
	;
	goto L350
L350:
	;
	v1801 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8)))
	v1803 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v1803, v1793), v1801) != 0 {
		goto L353
	} else {
		goto L354
	}
L351:
	;
	v1798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v1798, v1793)
	mBase = m.M
	v1800 = m.ExcPending
	if v1800 != 0 {
		goto L142
	} else {
		goto L352
	}
L352:
	;
	goto L350
L353:
	;
	v1807 = base.F64_add(v1793, v1801)
	goto L355
L354:
	;
	v1807 = v1803
	goto L355
L355:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8))) = v1807
	v1809 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v1810 = v1809
	goto L344
L356:
	;
	v1900 = int32(0)
	goto L325
L357:
	;
	if base.F64_ge(v1670, float64(0.999)) == int32(0) {
		goto L356
	} else {
		goto L368
	}
L358:
	;
	v1827 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1823)), 8, 8)))
	if base.F64_ne(v1827, float64(1)) != 0 {
		goto L356
	} else {
		goto L365
	}
L359:
	;
	if v660 != 0 {
		goto L362
	} else {
		goto L363
	}
L360:
	;
	v1822 = v1810
	goto L361
L361:
	;
	v1823 = v1822 + v658
	v1824 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1823)), 276, 4)))
	switch v1824 - int32(3) {
	case 0:
		goto L357
	case 1:
		goto L358
	default:
		goto L356
	}
L362:
	;
	v1816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	base.MemoryCopy(m, v1816, v1810, v660)
	goto L364
L363:
	;
	goto L364
L364:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 8))) = v1679
	v1819 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 8))) = v1819
	v1821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v1822 = v1821
	goto L361
L365:
	;
	if base.F64_ge(v1670, float64(0.999)) == int32(0) {
		goto L356
	} else {
		goto L366
	}
L366:
	;
	v1834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1823)), 112, 4)))
	if v1834 != 0 {
		goto L356
	} else {
		goto L367
	}
L367:
	;
	v1900 = int32(1)
	goto L325
L368:
	;
	v1900 = int32(1)
	goto L325
L369:
	;
	v1900 = v1876
	goto L325
L370:
	;
	if int32(0) <= v1750 {
		goto L373
	} else {
		goto L374
	}
L372:
	;
	m.ExcPending = 0
	m.G0 = v59
	F__ZSt9terminatev(m)
	mBase = m.M
	v1892 = m.ExcPending
	if v1892 != 0 {
		goto L142
	} else {
		goto L389
	}
L373:
	;
	v1852 = int32(0)
	if v1750 != int32(1) {
		v1876 = v1852
		goto L376
	} else {
		goto L377
	}
L374:
	;
	goto L375
L375:
	;
	if v1736 == int32(0) {
		v2139 = v1750
		goto L139
	} else {
		goto L387
	}
L376:
	;
	if v1736 == int32(0) {
		goto L369
	} else {
		goto L385
	}
L377:
	;
	v1855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v1856 = v1855 + v658
	v1857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1856)), 276, 4)))
	switch v1857 - int32(3) {
	case 0:
		goto L379
	case 1:
		goto L380
	default:
		v1876 = v1852
		goto L376
	}
L378:
	;
	v1876 = int32(1)
	goto L376
L379:
	;
	if base.F64_ge(v1670, float64(0.999)) == int32(0) {
		v1876 = v1852
		goto L376
	} else {
		goto L384
	}
L380:
	;
	v1860 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1856)), 8, 8)))
	if base.F64_ne(v1860, float64(1)) != 0 {
		v1876 = v1852
		goto L376
	} else {
		goto L381
	}
L381:
	;
	if base.F64_ge(v1670, float64(0.999)) == int32(0) {
		v1876 = v1852
		goto L376
	} else {
		goto L382
	}
L382:
	;
	v1867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1856)), 112, 4)))
	if v1867 == int32(0) {
		goto L378
	} else {
		goto L383
	}
L383:
	;
	v1876 = v1852
	goto L376
L384:
	;
	goto L378
L385:
	;
	F__ZN11Json_writer9end_arrayEv(m, v1736)
	mBase = m.M
	v1880 = m.ExcPending
	if v1880 != 0 {
		goto L372
	} else {
		goto L386
	}
L386:
	;
	goto L369
L387:
	;
	F__ZN11Json_writer9end_arrayEv(m, v1736)
	mBase = m.M
	v1884 = m.ExcPending
	if v1884 != 0 {
		goto L372
	} else {
		goto L388
	}
L388:
	;
	v2139 = v1750
	goto L139
L389:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L390:
	;
	v2028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 668, 4)))
	if v2028 == int32(0) {
		goto L404
	} else {
		goto L405
	}
L391:
	;
	v1908 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 664, 4)))
	v1917 = v1905
	goto L392
L392:
	;
	v1952 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908)), 260, 4)))
	if v1917 == v1952 {
		goto L390
	} else {
		goto L394
	}
L393:
	;
	goto L390
L394:
	;
	v1954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1917)), 68, 4)))
	if v1954 == int32(0) {
		goto L395
	} else {
		goto L396
	}
L395:
	;
	v1957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1917)), 600, 4)))
	v1958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 36, 4)))
	v1959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 40, 4)))
	v1960 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908)), 272, 8)))
	v1961 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908)), 272, 8))) = v1960 | v1961
	v1964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 36, 4)))
	v1966 = v1964 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 36, 4))) = v1966
	if v1966 == int32(0) {
		goto L398
	} else {
		goto L399
	}
L396:
	;
	goto L397
L397:
	;
	v1981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1917)), 604, 4)))
	if v1981 != 0 {
		v1917 = v1981
		goto L392
	} else {
		goto L402
	}
L398:
	;
	v1970 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908)), 272, 8)))
	v1971 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1957)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908)), 272, 8))) = v1970 & (v1971 ^ int64(-1))
	goto L400
L399:
	;
	goto L400
L400:
	;
	if v1958 != v1959 {
		goto L390
	} else {
		goto L401
	}
L401:
	;
	goto L397
L402:
	;
	goto L393
L403:
	;
	if v1900 == int32(0) {
		v2205 = v1457
		v2210 = v1459
		v2214 = v1460
		v2215 = v1461
		v2216 = v1462
		v2222 = v1463
		goto L138
	} else {
		goto L410
	}
L404:
	;
	goto L403
L405:
	;
	v2031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 664, 4)))
	v2032 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2031)), 104, 8)))
	v2033 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2028)), 72, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2031)), 104, 8))) = v2032 & (v2033 ^ int64(-1))
	v2038 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 664, 4)))
	v2039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2038)), 260, 4)))
	if v2039 != 0 {
		goto L404
	} else {
		goto L406
	}
L406:
	;
	v2040 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2028)), 72, 8)))
	v2041 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2038)), 88, 8)))
	v2044 = v2040 & (v2041 ^ int64(-1))
	if l1&v2044 == v2044 {
		goto L407
	} else {
		goto L408
	}
L407:
	;
	v2047 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2038)), 280, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2038)), 280, 8))) = v2047 & (v2040 ^ int64(-1))
	goto L403
L408:
	;
	goto L409
L409:
	;
	v2052 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2038)), 280, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2038)), 280, 8))) = v2052 | v2040
	goto L404
L410:
	;
	v2065 = int32(1)
	if base.Ui32(v586) <= base.Ui32(v688+int32(8)) {
		v2139 = v2065
		goto L139
	} else {
		goto L411
	}
L411:
	;
	v2069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4)))
	if v2069 == int32(0) {
		v2139 = v2065
		goto L139
	} else {
		goto L412
	}
L412:
	;
	v2073 = F__ZN11Json_writer10add_memberEPKc(m, v2069, int32(8609991))
	mBase = m.M
	v2074 = m.ExcPending
	if v2074 != 0 {
		goto L142
	} else {
		goto L413
	}
L413:
	;
	v2075 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 44, 4)))
	F__ZN11Json_writer8add_boolEb(m, v2075, int32(1))
	mBase = m.M
	v2078 = m.ExcPending
	if v2078 != 0 {
		goto L142
	} else {
		goto L414
	}
L414:
	;
	goto L141
L415:
	;
	goto L416
L416:
	;
	{
		m.ExcTag = uint32(v2122)
		m.ExcVals[0] = uint64(v2123)
		m.ExcPending = 1
	}
	goto L418
L418:
	;
	goto L137
L419:
	;
	v2179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 48, 1))))
	if v2179&int32(1) != 0 {
		v2339 = v2139
		goto L112
	} else {
		goto L420
	}
L420:
	;
	F__ZN11Json_writer10end_objectEv(m, v2176)
	mBase = m.M
	v2183 = m.ExcPending
	if v2183 != 0 {
		goto L137
	} else {
		goto L421
	}
L421:
	;
	v2339 = v2139
	goto L112
L422:
	;
	v2232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 48, 1))))
	if v2232&int32(1) != 0 {
		goto L134
	} else {
		goto L423
	}
L423:
	;
	F__ZN11Json_writer10end_objectEv(m, v2229)
	mBase = m.M
	v2236 = m.ExcPending
	if v2236 != 0 {
		goto L137
	} else {
		goto L424
	}
L424:
	;
	goto L136
L425:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L426:
	;
	v2388 = int64(0)
	goto L428
L427:
	;
	v2384 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 56, 8)))
	v2385 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8)))
	v2388 = v2384 | v2385 | v585
	goto L428
L428:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 8))) = v2388
	v2398 = v2339
	goto L1
}
func F__ZL32fil_crypt_get_latest_key_versionP17fil_space_crypt_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	v6 = int32(-1)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v7 == v6 {
		v102 = v6
		return v102
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749904, 0, 4)))
		v13 = m.T0[v12].(func(*base.Module, int32) int32)(m, v10)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			v19 = base.AtomicLoad32_8u(m, int32(27586864), int32(0))
			if v19 != 0 {
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586860, 0, 4)))
				if base.Ui32(v13) <= base.Ui32(v21) {
				} else {
					v24 = int32(1)
					base.AtomicStore32_8(m, int32(27586864), int32(0), v24)
				}
			}
			v30 = base.AtomicRmwAdd32(m, int32(27709440), int32(0), int32(1))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v13
			v32 = int32(-1)
			if v13 == v32 {
				v102 = v32
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				if v35 == int32(-1) {
					v102 = v13
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586860, 0, 4)))
					if v35 != 0 {
						v41 = int32(0)
					} else {
						v41 = v13
					}
					if v41 != 0 {
						v59 = int32(0)
						v60 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
						if v60 == v59 {
						} else {
							v64 = F___pthread_mutex_lock(m, int32(27586872))
							mBase = m.M
							v67 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
							if v67 != 0 {
								v68 = int32(27586900)
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
								if v70 == int32(0) {
									v74 = F___private_cond_signal(m, v68, int32(1))
									mBase = m.M
								} else {
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 12, 4)))
									if v75 != 0 {
										v77 = int32(27586908)
										for {
											v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586908, 0, 4)))
											v84 = base.AtomicRmwCmpxchg32(m, v77, int32(0), v80, v80+int32(1))
											if v80 != v84 {
												continue
											} else {
												break
											}
											break
										}
										F___wasilibc_futex_wake_wasix(m, v77, int32(1))
										mBase = m.M
									} else {
									}
								}
							} else {
							}
							v95 = F___pthread_mutex_unlock(m, int32(27586872))
							mBase = m.M
						}
						v102 = v13
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
						if v35 != 0 {
							v44 = v13
						} else {
							v44 = int32(1)
						}
						if v44 != 0 {
							if v42 != 0 {
								if v39 == int32(0) {
								} else {
									if base.Ui32(v35+v39) < base.Ui32(v13) {
										v59 = int32(0)
										v60 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
										if v60 == v59 {
										} else {
											v64 = F___pthread_mutex_lock(m, int32(27586872))
											mBase = m.M
											v67 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
											if v67 != 0 {
												v68 = int32(27586900)
												v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
												if v70 == int32(0) {
													v74 = F___private_cond_signal(m, v68, int32(1))
													mBase = m.M
												} else {
													v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 12, 4)))
													if v75 != 0 {
														v77 = int32(27586908)
														for {
															v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586908, 0, 4)))
															v84 = base.AtomicRmwCmpxchg32(m, v77, int32(0), v80, v80+int32(1))
															if v80 != v84 {
																continue
															} else {
																break
															}
															break
														}
														F___wasilibc_futex_wake_wasix(m, v77, int32(1))
														mBase = m.M
													} else {
													}
												}
											} else {
											}
											v95 = F___pthread_mutex_unlock(m, int32(27586872))
											mBase = m.M
										}
									} else {
									}
								}
							} else {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								if v45 != int32(1) {
									if v39 == int32(0) {
									} else {
										if base.Ui32(v35+v39) < base.Ui32(v13) {
											v59 = int32(0)
											v60 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
											if v60 == v59 {
											} else {
												v64 = F___pthread_mutex_lock(m, int32(27586872))
												mBase = m.M
												v67 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
												if v67 != 0 {
													v68 = int32(27586900)
													v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
													if v70 == int32(0) {
														v74 = F___private_cond_signal(m, v68, int32(1))
														mBase = m.M
													} else {
														v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 12, 4)))
														if v75 != 0 {
															v77 = int32(27586908)
															for {
																v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586908, 0, 4)))
																v84 = base.AtomicRmwCmpxchg32(m, v77, int32(0), v80, v80+int32(1))
																if v80 != v84 {
																	continue
																} else {
																	break
																}
																break
															}
															F___wasilibc_futex_wake_wasix(m, v77, int32(1))
															mBase = m.M
														} else {
														}
													}
												} else {
												}
												v95 = F___pthread_mutex_unlock(m, int32(27586872))
												mBase = m.M
											}
										} else {
										}
									}
								} else {
									v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586848, 0, 4)))
									if v49 == int32(0) {
										v59 = int32(0)
										v60 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
										if v60 == v59 {
										} else {
											v64 = F___pthread_mutex_lock(m, int32(27586872))
											mBase = m.M
											v67 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
											if v67 != 0 {
												v68 = int32(27586900)
												v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
												if v70 == int32(0) {
													v74 = F___private_cond_signal(m, v68, int32(1))
													mBase = m.M
												} else {
													v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 12, 4)))
													if v75 != 0 {
														v77 = int32(27586908)
														for {
															v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586908, 0, 4)))
															v84 = base.AtomicRmwCmpxchg32(m, v77, int32(0), v80, v80+int32(1))
															if v80 != v84 {
																continue
															} else {
																break
															}
															break
														}
														F___wasilibc_futex_wake_wasix(m, v77, int32(1))
														mBase = m.M
													} else {
													}
												}
											} else {
											}
											v95 = F___pthread_mutex_unlock(m, int32(27586872))
											mBase = m.M
										}
									} else {
										if v39 == int32(0) {
										} else {
											if base.Ui32(v35+v39) < base.Ui32(v13) {
												v59 = int32(0)
												v60 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
												if v60 == v59 {
												} else {
													v64 = F___pthread_mutex_lock(m, int32(27586872))
													mBase = m.M
													v67 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
													if v67 != 0 {
														v68 = int32(27586900)
														v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
														if v70 == int32(0) {
															v74 = F___private_cond_signal(m, v68, int32(1))
															mBase = m.M
														} else {
															v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 12, 4)))
															if v75 != 0 {
																v77 = int32(27586908)
																for {
																	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586908, 0, 4)))
																	v84 = base.AtomicRmwCmpxchg32(m, v77, int32(0), v80, v80+int32(1))
																	if v80 != v84 {
																		continue
																	} else {
																		break
																	}
																	break
																}
																F___wasilibc_futex_wake_wasix(m, v77, int32(1))
																mBase = m.M
															} else {
															}
														}
													} else {
													}
													v95 = F___pthread_mutex_unlock(m, int32(27586872))
													mBase = m.M
												}
											} else {
											}
										}
									}
								}
							}
							v102 = v13
						} else {
							if v42 != 0 {
								v102 = int32(0)
							} else {
								v59 = int32(0)
								v60 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
								if v60 == v59 {
								} else {
									v64 = F___pthread_mutex_lock(m, int32(27586872))
									mBase = m.M
									v67 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27586856), int32(0), 4)))))
									if v67 != 0 {
										v68 = int32(27586900)
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
										if v70 == int32(0) {
											v74 = F___private_cond_signal(m, v68, int32(1))
											mBase = m.M
										} else {
											v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 12, 4)))
											if v75 != 0 {
												v77 = int32(27586908)
												for {
													v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586908, 0, 4)))
													v84 = base.AtomicRmwCmpxchg32(m, v77, int32(0), v80, v80+int32(1))
													if v80 != v84 {
														continue
													} else {
														break
													}
													break
												}
												F___wasilibc_futex_wake_wasix(m, v77, int32(1))
												mBase = m.M
											} else {
											}
										}
									} else {
									}
									v95 = F___pthread_mutex_unlock(m, int32(27586872))
									mBase = m.M
								}
								v102 = v13
							}
						}
					}
				}
			}
			return v102
		}
	}
}
func F__ZL32innodb_encryption_threads_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	v6 = F___pthread_mutex_unlock(m, int32(27404240))
	mBase = m.M
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	F__Z24fil_crypt_set_thread_cntj(m, v7)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v11 = F___pthread_mutex_lock(m, int32(27404240))
		mBase = m.M
		return
	}
}
func F__ZL33dict_stats_fetch_index_stats_stepPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int64
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	var v32 int64
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v120 int64
	_ = v120
	var v121 int64
	_ = v121
	var v123 int64
	_ = v123
	var v125 int64
	_ = v125
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v132 int64
	_ = v132
	var v134 int64
	_ = v134
	var v158 int32
	_ = v158
	var v167 int32
	_ = v167
	var v178 int64
	_ = v178
	var v179 int64
	_ = v179
	var v181 int64
	_ = v181
	var v183 int64
	_ = v183
	var v186 int64
	_ = v186
	var v188 int64
	_ = v188
	var v190 int64
	_ = v190
	var v192 int64
	_ = v192
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int64
	_ = v221
	var v224 int64
	_ = v224
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v439 int32
	_ = v439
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
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v488 int32
	_ = v488
	var v495 int32
	_ = v495
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v543 int32
	_ = v543
	var v549 int32
	_ = v549
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v564 int32
	_ = v564
	var v569 int32
	_ = v569
	var v574 int32
	_ = v574
	var v579 int32
	_ = v579
	var v584 int32
	_ = v584
	var v589 int32
	_ = v589
	var v594 int32
	_ = v594
	var v599 int32
	_ = v599
	var v604 int32
	_ = v604
	var v609 int32
	_ = v609
	var v627 int32
	_ = v627
	var v632 int32
	_ = v632
	var v637 int32
	_ = v637
	var v642 int32
	_ = v642
	var v650 int32
	_ = v650
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v669 int32
	_ = v669
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v714 int32
	_ = v714
	var v721 int32
	_ = v721
	var v732 int32
	_ = v732
	var v734 int32
	_ = v734
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v769 int32
	_ = v769
	var v771 int64
	_ = v771
	var v774 int64
	_ = v774
	var v778 int64
	_ = v778
	var v780 int32
	_ = v780
	v3 = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v14 == v3 {
		goto L9
	} else {
		goto L10
	}
L1:
	;
	v747 = (v721-int32(48))&int32(255) + (v714*int32(10)+int32(32))&int32(254)
	if v747 != 0 {
		goto L209
	} else {
		goto L210
	}
L2:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(12))), 0, 4)))
	F__ZL32dict_stats_report_bad_index_statPK12dict_table_tPK12dict_index_tPKcm(m, v732, v214, v217, v220)
	mBase = m.M
	v734 = m.ExcPending
	if v734 != 0 {
		goto L51
	} else {
		goto L207
	}
L3:
	;
	v714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 10, 1))))
	if base.Ui32((v714-int32(58))&int32(255)) < base.Ui32(int32(246)) {
		goto L2
	} else {
		goto L205
	}
L4:
	;
	return int32(1)
L5:
	;
	goto L189
L6:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8792711), int32(8702602), int32(3348))
	mBase = m.M
	v642 = m.ExcPending
	if v642 != 0 {
		goto L51
	} else {
		goto L186
	}
L7:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8792601), int32(8702602), int32(3347))
	mBase = m.M
	v637 = m.ExcPending
	if v637 != 0 {
		goto L51
	} else {
		goto L185
	}
L8:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760448), int32(8702602), int32(3346))
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L51
	} else {
		goto L184
	}
L9:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8813447), int32(8702602), int32(3343))
	mBase = m.M
	v627 = m.ExcPending
	if v627 != 0 {
		goto L51
	} else {
		goto L183
	}
L10:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v20 = int64(-1)
	v22 = int32(0)
	v25 = v3
	v27 = v14
	v28 = int32(-1)
	v29 = v20
	v31 = v3
	v32 = v20
	goto L24
L11:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702602), int32(3335))
	mBase = m.M
	v609 = m.ExcPending
	if v609 != 0 {
		goto L51
	} else {
		goto L182
	}
L12:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8792711), int32(8702602), int32(3318))
	mBase = m.M
	v604 = m.ExcPending
	if v604 != 0 {
		goto L51
	} else {
		goto L181
	}
L13:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8792601), int32(8702602), int32(3317))
	mBase = m.M
	v599 = m.ExcPending
	if v599 != 0 {
		goto L51
	} else {
		goto L180
	}
L14:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760448), int32(8702602), int32(3316))
	mBase = m.M
	v594 = m.ExcPending
	if v594 != 0 {
		goto L51
	} else {
		goto L179
	}
L15:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760157), int32(8702602), int32(3315))
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L51
	} else {
		goto L178
	}
L16:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8725476), int32(8702602), int32(3312))
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L51
	} else {
		goto L177
	}
L17:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8792601), int32(8702602), int32(3304))
	mBase = m.M
	v579 = m.ExcPending
	if v579 != 0 {
		goto L51
	} else {
		goto L176
	}
L18:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760448), int32(8702602), int32(3303))
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L51
	} else {
		goto L175
	}
L19:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760157), int32(8702602), int32(3302))
	mBase = m.M
	v569 = m.ExcPending
	if v569 != 0 {
		goto L51
	} else {
		goto L174
	}
L20:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8808739), int32(8702602), int32(3300))
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L51
	} else {
		goto L173
	}
L21:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8725476), int32(8702602), int32(3299))
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L51
	} else {
		goto L172
	}
L22:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8758453), int32(8702602), int32(3288))
	mBase = m.M
	v554 = m.ExcPending
	if v554 != 0 {
		goto L51
	} else {
		goto L171
	}
L23:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8758453), int32(8702602), int32(3255))
	mBase = m.M
	v549 = m.ExcPending
	if v549 != 0 {
		goto L51
	} else {
		goto L170
	}
L24:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	switch v31 {
	case 0:
		goto L30
	case 1:
		goto L29
	case 2:
		goto L28
	case 3:
		goto L27
	default:
		goto L11
	}
L25:
	;
	if v228 != int32(4) {
		goto L9
	} else {
		goto L68
	}
L26:
	;
	v228 = v31 + int32(1)
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(8))), 0, 4)))
	if v231 != 0 {
		v22 = v214
		v25 = v217
		v27 = v231
		v28 = v220
		v29 = v221
		v31 = v228
		v32 = v224
		goto L24
	} else {
		goto L67
	}
L27:
	;
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(28))), 0, 1))))
	if v158 != int32(6) {
		goto L16
	} else {
		goto L58
	}
L28:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(28))), 0, 1))))
	if v109 != int32(6) {
		goto L21
	} else {
		goto L53
	}
L29:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(28))), 0, 1))))
	if v97 != int32(12) {
		goto L22
	} else {
		goto L49
	}
L30:
	;
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(28))), 0, 1))))
	if v39 != int32(12) {
		goto L23
	} else {
		goto L31
	}
L31:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 92, 4)))
	if v42 == int32(0) {
		goto L4
	} else {
		goto L32
	}
L32:
	;
	v45 = v42
	goto L33
L33:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 37, 1))))
	if v58&int32(16) != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	goto L4
L35:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 60, 4)))
	if v94 != 0 {
		v45 = v94
		goto L33
	} else {
		goto L48
	}
L36:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
	v62 = F_strlen(m, v61)
	mBase = m.M
	if v62 != v36 {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	v64 = int32(0)
	if v36 == v64 {
		v88 = v64
		goto L39
	} else {
		goto L40
	}
L38:
	;
	if v88 == int32(0) {
		v214 = v45
		v217 = v25
		v220 = v28
		v221 = v29
		v224 = v32
		goto L26
	} else {
		goto L47
	}
L39:
	;
	goto L38
L40:
	;
	v69 = v61
	v70 = v35
	v71 = v36
	goto L41
L41:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 1))))
	if v75 == v76 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v88 = v75 - v76
	goto L39
L43:
	;
	v78 = int32(1)
	v83 = v71 - v78
	if v83 != 0 {
		v69 = v69 + v78
		v70 = v70 + v78
		v71 = v83
		goto L41
	} else {
		goto L46
	}
L44:
	;
	goto L45
L45:
	;
	goto L42
L46:
	;
	v88 = v64
	goto L39
L47:
	;
	goto L35
L48:
	;
	goto L34
L49:
	;
	if v22 != 0 {
		v214 = v22
		v217 = v35
		v220 = v36
		v221 = v29
		v224 = v32
		goto L26
	} else {
		goto L50
	}
L50:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8760157), int32(8702602), int32(3290))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	return int32(0)
L52:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L53:
	;
	if v36 != int32(8) {
		goto L20
	} else {
		goto L54
	}
L54:
	;
	if v22 == int32(0) {
		goto L19
	} else {
		goto L55
	}
L55:
	;
	if v25 == int32(0) {
		goto L18
	} else {
		goto L56
	}
L56:
	;
	if v28 == int32(-1) {
		goto L17
	} else {
		goto L57
	}
L57:
	;
	v120 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8)))
	v121 = int64(56)
	v123 = int64(65280)
	v125 = int64(40)
	v128 = int64(16711680)
	v130 = int64(24)
	v132 = int64(4278190080)
	v134 = int64(8)
	v214 = v22
	v217 = v25
	v220 = v28
	v221 = v120<<(uint(v121)%64) | v120&v123<<(uint(v125)%64) | (v120&v128<<(uint(v130)%64) | v120&v132<<(uint(v134)%64)) | (int64(base.Ui64(v120)>>(uint(v134)%64))&v132 | int64(base.Ui64(v120)>>(uint(v130)%64))&v128 | (int64(base.Ui64(v120)>>(uint(v125)%64))&v123 | int64(base.Ui64(v120)>>(uint(v121)%64))))
	v224 = v32
	goto L26
L58:
	;
	switch v36 + int32(1) {
	case 0, 9:
		goto L59
	default:
		goto L60
	}
L59:
	;
	if v22 == int32(0) {
		goto L15
	} else {
		goto L62
	}
L60:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8759032), int32(8702602), int32(3313))
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L51
	} else {
		goto L61
	}
L61:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L62:
	;
	if v25 == int32(0) {
		goto L14
	} else {
		goto L63
	}
L63:
	;
	if v28 == int32(-1) {
		goto L13
	} else {
		goto L64
	}
L64:
	;
	if v29 == int64(-1) {
		goto L12
	} else {
		goto L65
	}
L65:
	;
	if v36 == int32(-1) {
		v214 = v22
		v217 = v25
		v220 = v28
		v221 = v29
		v224 = v32
		goto L26
	} else {
		goto L66
	}
L66:
	;
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 8)))
	v179 = int64(56)
	v181 = int64(65280)
	v183 = int64(40)
	v186 = int64(16711680)
	v188 = int64(24)
	v190 = int64(4278190080)
	v192 = int64(8)
	v214 = v22
	v217 = v25
	v220 = v28
	v221 = v29
	v224 = v178<<(uint(v179)%64) | v178&v181<<(uint(v183)%64) | (v178&v186<<(uint(v188)%64) | v178&v190<<(uint(v192)%64)) | (int64(base.Ui64(v178)>>(uint(v192)%64))&v190 | int64(base.Ui64(v178)>>(uint(v188)%64))&v186 | (int64(base.Ui64(v178)>>(uint(v183)%64))&v181 | int64(base.Ui64(v178)>>(uint(v179)%64))))
	goto L26
L67:
	;
	goto L25
L68:
	;
	if v217 == int32(0) {
		goto L8
	} else {
		goto L69
	}
L69:
	;
	if v220 == int32(-1) {
		goto L7
	} else {
		goto L70
	}
L70:
	;
	if v221 == int64(-1) {
		goto L6
	} else {
		goto L71
	}
L71:
	;
	switch v220 - int32(4) {
	case 0:
		goto L74
	default:
		goto L72
	case 8:
		goto L73
	}
L72:
	;
	if base.Ui32(v220) < base.Ui32(int32(11)) {
		goto L4
	} else {
		goto L117
	}
L73:
	;
	goto L98
L74:
	;
	goto L77
L75:
	;
	if v286-v288 != 0 {
		goto L4
	} else {
		goto L92
	}
L77:
	;
	goto L78
L78:
	;
	v249 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8613192, 0, 1))))
	if v249 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v286 = F_tolower(m, v284)
	mBase = m.M
	v287 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 1))))
	v288 = F_tolower(m, v287)
	mBase = m.M
	goto L75
L80:
	;
	v254 = int32(8613193)
	v255 = v217
	v256 = int32(3)
	v257 = v249
	goto L83
L81:
	;
	v276 = v217
	goto L82
L82:
	;
	v282 = v276
	v284 = int32(0)
	goto L79
L83:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
	if v259 == int32(0) {
		v282 = v255
		v284 = v257
		goto L79
	} else {
		goto L85
	}
L84:
	;
	v276 = v271
	goto L82
L85:
	;
	if v256 == int32(0) {
		v282 = v255
		v284 = v257
		goto L79
	} else {
		goto L86
	}
L86:
	;
	if v257 != v259 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v265 = F_tolower(m, v257)
	mBase = m.M
	v266 = F_tolower(m, v259)
	mBase = m.M
	if v265 != v266 {
		v282 = v255
		v284 = v257
		goto L79
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v268 = int32(1)
	v271 = v255 + v268
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 1))))
	if v272 != 0 {
		v254 = v254 + v268
		v255 = v271
		v256 = v256 - v268
		v257 = v272
		goto L83
	} else {
		goto L91
	}
L90:
	;
	goto L89
L91:
	;
	goto L84
L92:
	;
	v296 = int32(1)
	v297 = base.I32_wrap_i64(v221)
	if base.Ui32(v297) <= base.Ui32(v296) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v300 = v296
	goto L95
L94:
	;
	v300 = v297
	goto L95
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 96, 4))) = v300
	v302 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v302)
	return v302
L96:
	;
	if v350-v352 != 0 {
		goto L5
	} else {
		goto L113
	}
L98:
	;
	goto L99
L99:
	;
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8496840, 0, 1))))
	if v313 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	v350 = F_tolower(m, v348)
	mBase = m.M
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 0, 1))))
	v352 = F_tolower(m, v351)
	mBase = m.M
	goto L96
L101:
	;
	v318 = int32(8496841)
	v319 = v217
	v320 = int32(11)
	v321 = v313
	goto L104
L102:
	;
	v340 = v217
	goto L103
L103:
	;
	v346 = v340
	v348 = int32(0)
	goto L100
L104:
	;
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 1))))
	if v323 == int32(0) {
		v346 = v319
		v348 = v321
		goto L100
	} else {
		goto L106
	}
L105:
	;
	v340 = v335
	goto L103
L106:
	;
	if v320 == int32(0) {
		v346 = v319
		v348 = v321
		goto L100
	} else {
		goto L107
	}
L107:
	;
	if v321 != v323 {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v329 = F_tolower(m, v321)
	mBase = m.M
	v330 = F_tolower(m, v323)
	mBase = m.M
	if v329 != v330 {
		v346 = v319
		v348 = v321
		goto L100
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	v332 = int32(1)
	v335 = v319 + v332
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 1))))
	if v336 != 0 {
		v318 = v318 + v332
		v319 = v335
		v320 = v320 - v332
		v321 = v336
		goto L104
	} else {
		goto L112
	}
L111:
	;
	goto L110
L112:
	;
	goto L105
L113:
	;
	v360 = int32(1)
	v361 = base.I32_wrap_i64(v221)
	if base.Ui32(v361) <= base.Ui32(v360) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v364 = v360
	goto L116
L115:
	;
	v364 = v361
	goto L116
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 100, 4))) = v364
	v366 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v366)
	return v366
L117:
	;
	goto L120
L118:
	;
	if v416-v418 == int32(0) {
		goto L135
	} else {
		goto L136
	}
L120:
	;
	goto L121
L121:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8419219, 0, 1))))
	if v379 != 0 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v416 = F_tolower(m, v414)
	mBase = m.M
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 1))))
	v418 = F_tolower(m, v417)
	mBase = m.M
	goto L118
L123:
	;
	v384 = int32(8419220)
	v385 = v217
	v386 = int32(9)
	v387 = v379
	goto L126
L124:
	;
	v406 = v217
	goto L125
L125:
	;
	v412 = v406
	v414 = int32(0)
	goto L122
L126:
	;
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 1))))
	if v389 == int32(0) {
		v412 = v385
		v414 = v387
		goto L122
	} else {
		goto L128
	}
L127:
	;
	v406 = v401
	goto L125
L128:
	;
	if v386 == int32(0) {
		v412 = v385
		v414 = v387
		goto L122
	} else {
		goto L129
	}
L129:
	;
	if v387 != v389 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v395 = F_tolower(m, v387)
	mBase = m.M
	v396 = F_tolower(m, v389)
	mBase = m.M
	if v395 != v396 {
		v412 = v385
		v414 = v387
		goto L122
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	v398 = int32(1)
	v401 = v385 + v398
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 1))))
	if v402 != 0 {
		v384 = v384 + v398
		v385 = v401
		v386 = v386 - v398
		v387 = v402
		goto L126
	} else {
		goto L134
	}
L133:
	;
	goto L132
L134:
	;
	goto L127
L135:
	;
	if v220 != int32(12) {
		goto L2
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	if base.Ui32(v220) < base.Ui32(int32(14)) {
		goto L4
	} else {
		goto L139
	}
L138:
	;
	goto L3
L139:
	;
	goto L142
L140:
	;
	if v476-v478 != 0 {
		goto L4
	} else {
		goto L157
	}
L142:
	;
	goto L143
L143:
	;
	v439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8664983, 0, 1))))
	if v439 != 0 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	v476 = F_tolower(m, v474)
	mBase = m.M
	v477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 0, 1))))
	v478 = F_tolower(m, v477)
	mBase = m.M
	goto L140
L145:
	;
	v444 = int32(8664984)
	v445 = v217
	v446 = int32(12)
	v447 = v439
	goto L148
L146:
	;
	v466 = v217
	goto L147
L147:
	;
	v472 = v466
	v474 = int32(0)
	goto L144
L148:
	;
	v449 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
	if v449 == int32(0) {
		v472 = v445
		v474 = v447
		goto L144
	} else {
		goto L150
	}
L149:
	;
	v466 = v461
	goto L147
L150:
	;
	if v446 == int32(0) {
		v472 = v445
		v474 = v447
		goto L144
	} else {
		goto L151
	}
L151:
	;
	if v447 != v449 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v455 = F_tolower(m, v447)
	mBase = m.M
	v456 = F_tolower(m, v449)
	mBase = m.M
	if v455 != v456 {
		v472 = v445
		v474 = v447
		goto L144
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	v458 = int32(1)
	v461 = v445 + v458
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 1))))
	if v462 != 0 {
		v444 = v444 + v458
		v445 = v461
		v446 = v446 - v458
		v447 = v462
		goto L148
	} else {
		goto L156
	}
L155:
	;
	goto L154
L156:
	;
	goto L149
L157:
	;
	if v220 != int32(15) {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	v521 = (v495-int32(48))&int32(255) + (v488*int32(10)+int32(32))&int32(254)
	if v521 != 0 {
		goto L165
	} else {
		goto L166
	}
L159:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(12))), 0, 4)))
	F__ZL32dict_stats_report_bad_index_statPK12dict_table_tPK12dict_index_tPKcm(m, v506, v214, v217, v220)
	mBase = m.M
	v508 = m.ExcPending
	if v508 != 0 {
		goto L51
	} else {
		goto L163
	}
L160:
	;
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 13, 1))))
	if base.Ui32((v488-int32(58))&int32(255)) < base.Ui32(int32(246)) {
		goto L159
	} else {
		goto L161
	}
L161:
	;
	v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 14, 1))))
	if base.Ui32(int32(245)) < base.Ui32((v495-int32(58))&int32(255)) {
		goto L158
	} else {
		goto L162
	}
L162:
	;
	goto L159
L163:
	;
	return int32(1)
L164:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 92, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536+v521<<(uint(int32(3))%32)-int32(8))), 0, 8))) = v221
	v543 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v543)
	goto L4
L165:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 28, 4)))
	if base.Ui32(v521) <= base.Ui32(int32(base.Ui32(v522)>>(uint(int32(10))%32))&int32(1023)) {
		goto L164
	} else {
		goto L168
	}
L166:
	;
	goto L167
L167:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(12))), 0, 4)))
	F__ZL32dict_stats_report_bad_index_statPK12dict_table_tPK12dict_index_tPKcm(m, v530, v214, v217, int32(15))
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L51
	} else {
		goto L169
	}
L168:
	;
	goto L167
L169:
	;
	return int32(1)
L170:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L171:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L172:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L173:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L174:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L175:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L176:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L177:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L178:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L179:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L180:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L181:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L182:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L183:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L184:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L185:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L186:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L187:
	;
	if v687-v689 == int32(0) {
		goto L3
	} else {
		goto L204
	}
L189:
	;
	goto L190
L190:
	;
	v650 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8419219, 0, 1))))
	if v650 != 0 {
		goto L192
	} else {
		goto L193
	}
L191:
	;
	v687 = F_tolower(m, v685)
	mBase = m.M
	v688 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v683)), 0, 1))))
	v689 = F_tolower(m, v688)
	mBase = m.M
	goto L187
L192:
	;
	v655 = int32(8419220)
	v656 = v217
	v657 = int32(9)
	v658 = v650
	goto L195
L193:
	;
	v677 = v217
	goto L194
L194:
	;
	v683 = v677
	v685 = int32(0)
	goto L191
L195:
	;
	v660 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v656)), 0, 1))))
	if v660 == int32(0) {
		v683 = v656
		v685 = v658
		goto L191
	} else {
		goto L197
	}
L196:
	;
	v677 = v672
	goto L194
L197:
	;
	if v657 == int32(0) {
		v683 = v656
		v685 = v658
		goto L191
	} else {
		goto L198
	}
L198:
	;
	if v658 != v660 {
		goto L199
	} else {
		goto L200
	}
L199:
	;
	v666 = F_tolower(m, v658)
	mBase = m.M
	v667 = F_tolower(m, v660)
	mBase = m.M
	if v666 != v667 {
		v683 = v656
		v685 = v658
		goto L191
	} else {
		goto L202
	}
L200:
	;
	goto L201
L201:
	;
	v669 = int32(1)
	v672 = v656 + v669
	v673 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v655)), 0, 1))))
	if v673 != 0 {
		v655 = v655 + v669
		v656 = v672
		v657 = v657 - v669
		v658 = v673
		goto L195
	} else {
		goto L203
	}
L202:
	;
	goto L201
L203:
	;
	goto L196
L204:
	;
	goto L4
L205:
	;
	v721 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 11, 1))))
	if base.Ui32(int32(245)) < base.Ui32((v721-int32(58))&int32(255)) {
		goto L1
	} else {
		goto L206
	}
L206:
	;
	goto L2
L207:
	;
	return int32(1)
L208:
	;
	v765 = v747<<(uint(int32(3))%32) - int32(8)
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 84, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v765+v766)), 0, 8))) = v221
	v769 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 88, 4)))
	v771 = int64(1)
	if base.Ui64(v224) <= base.Ui64(v771) {
		goto L214
	} else {
		goto L215
	}
L209:
	;
	v748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 28, 4)))
	if base.Ui32(v747) <= base.Ui32(int32(base.Ui32(v748)>>(uint(int32(10))%32))&int32(1023)) {
		goto L208
	} else {
		goto L212
	}
L210:
	;
	goto L211
L211:
	;
	v754 = int32(12)
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v754)), 0, 4)))
	F__ZL32dict_stats_report_bad_index_statPK12dict_table_tPK12dict_index_tPKcm(m, v756, v214, v217, v754)
	mBase = m.M
	v759 = m.ExcPending
	if v759 != 0 {
		goto L51
	} else {
		goto L213
	}
L212:
	;
	goto L211
L213:
	;
	return int32(1)
L214:
	;
	v774 = v771
	goto L216
L215:
	;
	v774 = v224
	goto L216
L216:
	;
	if v224 != int64(-1) {
		goto L217
	} else {
		goto L218
	}
L217:
	;
	v778 = v774
	goto L219
L218:
	;
	v778 = int64(0)
	goto L219
L219:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v769+v765)), 0, 8))) = v778
	v780 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v780)
	return v780
}
func F__ZL33my_xpath_parse_MultiplicativeExprP11my_xpath_st(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int64
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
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
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int64
	_ = v97
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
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
	var v125 int32
	_ = v125
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v142 int64
	_ = v142
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v194 int64
	_ = v194
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v215 int32
	_ = v215
	var v218 int64
	_ = v218
	var v222 int64
	_ = v222
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v267 int32
	_ = v267
	v16 = m.G0
	v17 = F__ZL24my_xpath_parse_UnaryExprP11my_xpath_st(m, l0)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v267
L2:
	;
	v267 = int32(0)
	goto L1
L3:
	;
	return int32(0)
L4:
	;
	if v17 == int32(0) {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v24 = l0 + int32(32)
	v26 = l0 + int32(20)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v28 = int32(1)
	v29 = int32(16360184)
	goto L6
L6:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	switch v49 - int32(42) {
	case 0:
		goto L11
	default:
		v267 = v28
		goto L1
	case 27:
		goto L10
	case 28:
		goto L9
	}
L8:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4))) = v59
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8))) = v61
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	F__ZL17my_xpath_lex_scanP11my_xpath_stP15my_xpath_lex_stPKcS4_(m, l0, v26, v63, v64)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L3
	} else {
		goto L15
	}
L9:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v58 != 0 {
		v267 = v28
		goto L1
	} else {
		goto L14
	}
L10:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v55 == int32(0) {
		goto L8
	} else {
		goto L13
	}
L11:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v52 == int32(0) {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	v267 = v28
	goto L1
L13:
	;
	v267 = v28
	goto L1
L14:
	;
	goto L8
L15:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v69 = F__ZL24my_xpath_parse_UnaryExprP11my_xpath_st(m, l0)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L3
	} else {
		goto L16
	}
L16:
	;
	if v69 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(1)
	goto L2
L18:
	;
	goto L19
L19:
	;
	switch v68 - int32(42) {
	case 0:
		goto L24
	default:
		goto L6
	case 27:
		goto L22
	case 28:
		goto L23
	}
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 132, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(16370676)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v90
	goto L6
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v230
	goto L6
L22:
	;
	goto L45
L23:
	;
	goto L35
L24:
	;
	goto L25
L25:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	v79 = F_alloc_root(m, v77, int32(144))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	if v79 == int32(0) {
		v230 = v79
		goto L21
	} else {
		goto L30
	}
L27:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L3
	} else {
		goto L29
	}
L28:
	;
	goto L26
L29:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L30:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v90 = F__ZN4ItemC2EP3THD(m, v79, v27)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 80, 4))) = int32(0)
	v95 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 112, 1))) = uint8(v95)
	v97 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 104, 8))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 92, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 88, 4))) = v67
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 120, 8))) = v97
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 84, 4))) = v90 + int32(88)
	v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 68, 2))))
	v109 = v107 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 68, 2))) = uint16(v109)
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 70, 2))))
	v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
	v113 = v111 | v112
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 70, 2))) = uint16(v113)
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(128))), 0, 4))) = int32(18767672)
	goto L34
L34:
	;
	goto L20
L35:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	v124 = F_alloc_root(m, v122, int32(144))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v124 == int32(0) {
		v230 = v124
		goto L21
	} else {
		goto L40
	}
L37:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L3
	} else {
		goto L39
	}
L38:
	;
	goto L36
L39:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L40:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v135 = F__ZN4ItemC2EP3THD(m, v124, v27)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 80, 4))) = int32(0)
	v140 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 112, 1))) = uint8(v140)
	v142 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 104, 8))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 92, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 88, 4))) = v67
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 120, 8))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 84, 4))) = v135 + int32(88)
	v152 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 68, 2))))
	v154 = v152 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 68, 2))) = uint16(v154)
	v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 70, 2))))
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
	v158 = v156 | v157
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 70, 2))) = uint16(v158)
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(128))), 0, 4))) = int32(18767672)
	goto L44
L42:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 132, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4))) = int32(16373500)
	v230 = v135
	goto L21
L44:
	;
	goto L42
L45:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 20, 4)))
	v176 = F_alloc_root(m, v174, int32(128))
	mBase = m.M
	v177 = m.ExcPending
	if v177 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v176 == int32(0) {
		v230 = v176
		goto L21
	} else {
		goto L50
	}
L47:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v183 = m.ExcPending
	if v183 != 0 {
		goto L3
	} else {
		goto L49
	}
L48:
	;
	goto L46
L49:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L50:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v187 = F__ZN4ItemC2EP3THD(m, v176, v27)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 96, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 80, 4))) = int32(0)
	v192 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 112, 1))) = uint8(v192)
	v194 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 104, 8))) = v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 92, 4))) = v186
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 88, 4))) = v67
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 120, 8))) = v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 84, 4))) = v187 + int32(88)
	v204 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 68, 2))))
	v206 = v204 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 68, 2))) = uint16(v206)
	v208 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 70, 2))))
	v209 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = int32(16361128)
	v215 = v208 | v209
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 70, 2))) = uint16(v215)
	v218 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 4))) = int32(16372580)
	v222 = v218 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v222)>>(uint(int64(32))%64))) != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v227 = int32(-1)
	goto L53
L52:
	;
	v227 = base.I32_wrap_i64(v222)
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 4, 4))) = v227
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v187
	goto L6
}
func F__ZL33update_log_slow_always_query_timeP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 float64
	_ = v6
	var v15 float64
	_ = v15
	if l2 == int32(1) {
		v6 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2072, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1848, 8))) = base.I64_trunc_sat_f64_u(base.F64_mul(v6, float64(1e+06)))
		return int32(0)
	} else {
		v15 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, 27400952, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27400728, 0, 8))) = base.I64_trunc_sat_f64_u(base.F64_mul(v15, float64(1e+06)))
		return int32(0)
	}
}
func F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v92 int64
	_ = v92
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v381 int32
	_ = v381
	var v388 int32
	_ = v388
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v433 int64
	_ = v433
	var v450 int32
	_ = v450
	var v455 int32
	_ = v455
	var v460 int32
	_ = v460
	var v465 int32
	_ = v465
	var v470 int32
	_ = v470
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if l1 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8876899), int32(8702681), int32(513))
	mBase = m.M
	v470 = m.ExcPending
	if v470 != 0 {
		goto L17
	} else {
		goto L89
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8876899), int32(8702681), int32(507))
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L17
	} else {
		goto L88
	}
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8595571), int32(8702681), int32(491))
	mBase = m.M
	v460 = m.ExcPending
	if v460 != 0 {
		goto L17
	} else {
		goto L87
	}
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8795159), int32(8702681), int32(474))
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L17
	} else {
		goto L86
	}
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	switch v13 - int32(16) {
	case 0:
		goto L9
	default:
		goto L10
	case 2:
		goto L11
	}
L6:
	;
	goto L7
L7:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8655895), int32(8702681), int32(562))
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L17
	} else {
		goto L85
	}
L8:
	;
	m.G0 = v11 + int32(16)
	return
L9:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	if v324 != 0 {
		goto L8
	} else {
		goto L50
	}
L10:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8758642), int32(8702681), int32(580))
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L17
	} else {
		goto L49
	}
L11:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	if v16 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v20 = v16
	goto L15
L13:
	;
	v43 = int32(0)
	goto L14
L14:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	switch v44 - int32(263) {
	case 0, 1, 2, 3, 4, 5, 51:
		goto L28
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 57, 58, 59, 60, 61, 62, 63, 64, 65:
		goto L21
	case 21:
		goto L26
	case 52:
		goto L25
	case 53, 54:
		goto L23
	case 55, 56:
		goto L24
	case 66, 67, 68, 69:
		goto L22
	default:
		goto L29
	}
L15:
	;
	F__ZL36pars_resolve_exp_variables_and_typesP10sel_node_tPv(m, l0, v20)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v30 != int32(18) {
		goto L4
	} else {
		goto L20
	}
L17:
	;
	return
L18:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(8))), 0, 4)))
	if v29 != 0 {
		v20 = v29
		goto L15
	} else {
		goto L19
	}
L19:
	;
	goto L16
L20:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	v43 = v33
	goto L14
L21:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8702681), int32(540))
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L17
	} else {
		goto L48
	}
L22:
	;
	v281 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v281
	v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))))
	v286 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v283<<(uint(int32(24))%32) | v286
	F__Z15dtype_get_mblenmmPjS_(m, v286, v281, v11+int32(12), v11+int32(8))
	mBase = m.M
	v296 = m.ExcPending
	if v296 != 0 {
		goto L17
	} else {
		goto L47
	}
L23:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 28, 1))))
	if base.Ui32((v242-int32(5))&int32(255)) <= base.Ui32(int32(251)) {
		goto L1
	} else {
		goto L45
	}
L24:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 28, 1))))
	if base.Ui32((v203-int32(5))&int32(255)) <= base.Ui32(int32(251)) {
		goto L2
	} else {
		goto L43
	}
L25:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))))
	v139 = v137 << (uint(int32(24)) % 32)
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(28))), 0, 1))))
	if v142 == int32(6) {
		goto L38
	} else {
		goto L39
	}
L26:
	;
	if v43 == int32(0) {
		goto L3
	} else {
		goto L36
	}
L27:
	;
	v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v92
	if v92&int64(1095216660480) == int64(25769803776) {
		goto L8
	} else {
		goto L34
	}
L28:
	;
	v60 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v60
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v62<<(uint(int32(24))%32) | int32(1030)
	F__Z15dtype_get_mblenmmPjS_(m, int32(6), v60, v11+int32(12), v11+int32(8))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L17
	} else {
		goto L33
	}
L29:
	;
	v48 = v44 - int32(42)
	if base.Ui32(int32(20)) < base.Ui32(v48) {
		goto L21
	} else {
		goto L30
	}
L30:
	;
	v52 = int32(1) << (uint(v48) % 32)
	if v52&int32(43) != 0 {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	if v52&int32(1835008) == int32(0) {
		goto L21
	} else {
		goto L32
	}
L32:
	;
	goto L28
L33:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v76<<(uint(int32(27))%32)&int32(939524096) | (v81&int32(-1056964609) | v84<<(uint(int32(24))%32)&int32(117440512))
	goto L8
L34:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8725510), int32(8702681), int32(487))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L17
	} else {
		goto L35
	}
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L36:
	;
	v105 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v105
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v107<<(uint(int32(24))%32) | int32(1030)
	F__Z15dtype_get_mblenmmPjS_(m, int32(6), v105, v11+int32(12), v11+int32(8))
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L17
	} else {
		goto L37
	}
L37:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v121<<(uint(int32(27))%32)&int32(939524096) | (v126&int32(-1056964609) | v129<<(uint(int32(24))%32)&int32(117440512))
	goto L8
L38:
	;
	v145 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v145
	v147 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v139 | v147
	F__Z15dtype_get_mblenmmPjS_(m, v147, v145, v11+int32(12), v11+int32(8))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L17
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v174 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v174
	v176 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v139 | v176
	F__Z15dtype_get_mblenmmPjS_(m, v176, v174, v11+int32(12), v11+int32(8))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L17
	} else {
		goto L42
	}
L41:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v158<<(uint(int32(27))%32)&int32(939524096) | (v163&int32(-1056964609) | v166<<(uint(int32(24))%32)&int32(117440512))
	goto L8
L42:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v187<<(uint(int32(27))%32)&int32(939524096) | (v192&int32(-1056964609) | v195<<(uint(int32(24))%32)&int32(117440512))
	goto L8
L43:
	;
	v210 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v210
	v212 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v212<<(uint(int32(24))%32) | int32(1030)
	F__Z15dtype_get_mblenmmPjS_(m, int32(6), v210, v11+int32(12), v11+int32(8))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L17
	} else {
		goto L44
	}
L44:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v226<<(uint(int32(27))%32)&int32(939524096) | (v231&int32(-1056964609) | v234<<(uint(int32(24))%32)&int32(117440512))
	goto L8
L45:
	;
	v249 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v249
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))))
	v254 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v251<<(uint(int32(24))%32) | v254
	F__Z15dtype_get_mblenmmPjS_(m, v254, v249, v11+int32(12), v11+int32(8))
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L17
	} else {
		goto L46
	}
L46:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v265<<(uint(int32(27))%32)&int32(939524096) | (v270&int32(-1056964609) | v273<<(uint(int32(24))%32)&int32(117440512))
	goto L8
L47:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v297<<(uint(int32(27))%32)&int32(939524096) | (v302&int32(-1056964609) | v305<<(uint(int32(24))%32)&int32(117440512))
	goto L8
L48:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L49:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L50:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27584724, 0, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 24, 4)))
	if v327 != 0 {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v331
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = int64(395136991233)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v331
	if l0 != 0 {
		goto L76
	} else {
		goto L77
	}
L52:
	;
	v331 = v327
	goto L55
L53:
	;
	goto L54
L54:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v397
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
	v402 = F_fprintf(m, v400, int32(8933580), v11)
	mBase = m.M
	v403 = m.ExcPending
	if v403 != 0 {
		goto L17
	} else {
		goto L74
	}
L55:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 64, 4)))
	if v336 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L54
L57:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 108, 4)))
	if v388 != 0 {
		v331 = v388
		goto L55
	} else {
		goto L73
	}
L58:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 68, 4)))
	v341 = v339 - int32(91)
	if base.Ui32(int32(9)) < base.Ui32(v341) {
		goto L57
	} else {
		goto L59
	}
L59:
	;
	if int32(1)<<(uint(v341)%32)&int32(577) == int32(0) {
		goto L57
	} else {
		goto L60
	}
L60:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 72, 4)))
	if v350 == int32(0) {
		goto L57
	} else {
		goto L61
	}
L61:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 76, 4)))
	if v353 != v354 {
		goto L57
	} else {
		goto L62
	}
L62:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	v357 = int32(0)
	if v353 == v357 {
		v381 = v357
		goto L64
	} else {
		goto L65
	}
L63:
	;
	if v381 == int32(0) {
		goto L51
	} else {
		goto L72
	}
L64:
	;
	goto L63
L65:
	;
	v362 = v356
	v363 = v350
	v364 = v353
	goto L66
L66:
	;
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 1))))
	v369 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 0, 1))))
	if v368 == v369 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v381 = v368 - v369
	goto L64
L68:
	;
	v371 = int32(1)
	v376 = v364 - v371
	if v376 != 0 {
		v362 = v362 + v371
		v363 = v363 + v371
		v364 = v376
		goto L66
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	goto L67
L71:
	;
	v381 = v357
	goto L64
L72:
	;
	goto L57
L73:
	;
	goto L56
L74:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8655956), int32(8702681), int32(617))
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L17
	} else {
		goto L75
	}
L75:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L76:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v414 = l1 + v413
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 4, 4))) = int32(0)
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4))) = v417
	if v417 != 0 {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L78
L78:
	;
	v433 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v433
	goto L8
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+v413)), 4, 4))) = l1
	goto L81
L80:
	;
	goto L81
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = l1
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v422 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = l1
	goto L84
L83:
	;
	goto L84
L84:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4))) = v426 + int32(1)
	goto L78
L85:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L86:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L87:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L88:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L89:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL36subquery_types_allow_materializationP3THDP17Item_in_subselect(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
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
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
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
	var v154 int32
	_ = v154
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
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v277 int32
	_ = v277
	var v278 int64
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v298 int32
	_ = v298
	var v299 int64
	_ = v299
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	v3 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(32)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 368, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 277, 2))) = uint16(v3)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 264, 4)))
	goto L2
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16257352)
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v319 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L2:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v25 != 0 {
		goto L11
	} else {
		goto L12
	}
L3:
	;
	v310 = v249
	goto L1
L4:
	;
	v298 = int32(m.ExcTag)
	v299 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v304 = F__ZN18Json_writer_objectD2Ev(m, v17+int32(16))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L90
	} else {
		goto L91
	}
L5:
	;
	goto L25
L6:
	;
	v67 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))) = uint8(v67)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16257352)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4))) = v71
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v71
	if v71 == v67 {
		v84 = v54
		goto L5
	} else {
		goto L22
	}
L7:
	;
	v61 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))) = uint8(v61)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(16257352)
	v84 = v60
	goto L5
L8:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 36, 4)))
	if v55 == int32(0) {
		goto L6
	} else {
		goto L21
	}
L9:
	;
	if v47 == int32(0) {
		v60 = v49
		goto L7
	} else {
		goto L20
	}
L10:
	;
	v35 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 1))) = uint8(v35)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(16257352)
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 4))) = v39
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v39
	if v39 == v35 {
		v52 = v25
		v54 = v3
		goto L8
	} else {
		goto L15
	}
L11:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 36, 4)))
	if v26 == int32(0) {
		goto L10
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v29 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 28, 1))) = uint8(v29)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(16257352)
	v47 = v25
	v49 = v3
	goto L9
L14:
	;
	goto L13
L15:
	;
	goto L16
L16:
	;
	F__ZN11Json_writer12start_objectEv(m, v39)
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	v47 = v46
	v49 = v39
	goto L9
L18:
	;
	goto L4
L19:
	;
	goto L17
L20:
	;
	v52 = v47
	v54 = v49
	goto L8
L21:
	;
	v60 = v54
	goto L7
L22:
	;
	v77 = F__ZN11Json_writer10add_memberEPKc(m, v71, int32(8556188))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	F__ZN11Json_writer12start_objectEv(m, v79)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L4
	} else {
		goto L24
	}
L24:
	;
	v84 = v54
	goto L5
L25:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 12, 4)))
	goto L28
L26:
	;
	goto L3
L27:
	;
	v277 = int32(m.ExcTag)
	v278 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v17
	v281 = F__ZN18Json_writer_objectD2Ev(m, v17)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L4
	} else {
		goto L89
	}
L28:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v87 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 316, 1))))
	v128 = int32(1)
	v132 = int32(0)
	v138 = v128
	v140 = v3
	v144 = v20 + int32(360)
	goto L45
L30:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 588, 4)))
	v92 = F__ZN11Json_writer10add_memberEPKc(m, v87, int32(8666938))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L27
	} else {
		goto L31
	}
L31:
	;
	if v90 == int32(-1) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v104 == int32(0) {
		goto L29
	} else {
		goto L38
	}
L33:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v96, int32(8649255))
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L27
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	F__ZN11Json_writer6add_llEx(m, v100, base.I64_extend_i32_u(v90))
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L27
	} else {
		goto L37
	}
L36:
	;
	goto L32
L37:
	;
	goto L32
L38:
	;
	v108 = F__ZN11Json_writer10add_memberEPKc(m, v104, int32(8571347))
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L27
	} else {
		goto L39
	}
L39:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v110, int32(8883998))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L27
	} else {
		goto L40
	}
L40:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v114 == int32(0) {
		goto L29
	} else {
		goto L41
	}
L41:
	;
	v118 = F__ZN11Json_writer10add_memberEPKc(m, v114, int32(8542029))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L27
	} else {
		goto L42
	}
L42:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v120, int32(8554518))
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L27
	} else {
		goto L43
	}
L43:
	;
	goto L29
L44:
	;
	if v140 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L45:
	;
	if base.Ui32(v21) <= base.Ui32(v132) {
		goto L44
	} else {
		goto L47
	}
L46:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v189 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L47:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 688, 4)))
	v149 = m.T0[v148].(func(*base.Module, int32, int32) int32)(m, v24, v132)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L27
	} else {
		goto L48
	}
L48:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4)))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 396, 4)))
	v155 = m.T0[v154].(func(*base.Module, int32) int32)(m, v149)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L27
	} else {
		goto L49
	}
L49:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 112, 4)))
	v159 = m.T0[v158].(func(*base.Module, int32) int32)(m, v155)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L27
	} else {
		goto L50
	}
L50:
	;
	v161 = int32(0)
	if v159 == v161 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 396, 4)))
	v166 = m.T0[v165].(func(*base.Module, int32) int32)(m, v152)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L27
	} else {
		goto L54
	}
L52:
	;
	v176 = v161
	goto L53
L53:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 92, 4)))
	v180 = m.T0[v179].(func(*base.Module, int32) int32)(m, v152)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L27
	} else {
		goto L56
	}
L54:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4)))
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 112, 4)))
	v170 = m.T0[v169].(func(*base.Module, int32) int32)(m, v166)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L27
	} else {
		goto L55
	}
L55:
	;
	v176 = v138 & base.B2i32(v170 == int32(0))
	goto L53
L56:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 496, 4)))
	v184 = m.T0[v183].(func(*base.Module, int32, int32, int32, int32) int32)(m, v180, v152, v149, v127&v128)
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L27
	} else {
		goto L57
	}
L57:
	;
	if v184 != 0 {
		v132 = v132 + int32(1)
		v138 = v176
		v140 = v177 + v140
		v144 = v151
		goto L45
	} else {
		goto L58
	}
L58:
	;
	goto L46
L59:
	;
	v310 = int32(0)
	goto L1
L60:
	;
	goto L61
L61:
	;
	v193 = int32(0)
	v196 = F__ZN18Json_writer_object3addEPKcb(m, v17, int32(8642536), v193)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L27
	} else {
		goto L62
	}
L62:
	;
	v200 = F__ZN18Json_writer_object3addEPKcS1_(m, v196, int32(8624829), int32(8592900))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L27
	} else {
		goto L63
	}
L63:
	;
	v310 = v193
	goto L1
L64:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v242 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L65:
	;
	v241 = int32(8646286)
	goto L64
L66:
	;
	goto L67
L67:
	;
	v206 = int32(2300)
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18543072, 0, 4)))
	v212 = base.I32_div_u_s(v208-int32(21), int32(3))
	v214 = v212 - int32(125)
	if base.Ui32(v206) <= base.Ui32(v214) {
		goto L69
	} else {
		goto L70
	}
L68:
	;
	if base.Ui32(v217) < base.Ui32(v140) {
		goto L72
	} else {
		goto L73
	}
L69:
	;
	v217 = v206
	goto L71
L70:
	;
	v217 = v214
	goto L71
L71:
	;
	goto L68
L72:
	;
	v241 = int32(8492975)
	goto L64
L73:
	;
	goto L74
L74:
	;
	if base.Ui32(int32(32)) < base.Ui32(v21) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v241 = int32(8492910)
	goto L64
L76:
	;
	goto L77
L77:
	;
	v223 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 277, 1))) = uint8(v223)
	v227 = v138 & v223
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 278, 1))) = uint8(v227)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v229 == int32(0) {
		v310 = v223
		goto L1
	} else {
		goto L78
	}
L78:
	;
	v235 = F__ZN18Json_writer_object3addEPKcb(m, v17, int32(8668225), v138&int32(1))
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L27
	} else {
		goto L79
	}
L79:
	;
	v239 = F__ZN18Json_writer_object3addEPKcb(m, v235, int32(8642536), int32(1))
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L27
	} else {
		goto L80
	}
L80:
	;
	v310 = v223
	goto L1
L81:
	;
	v310 = int32(0)
	goto L1
L82:
	;
	goto L83
L83:
	;
	v247 = F__ZN11Json_writer10add_memberEPKc(m, v242, int32(8642536))
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L27
	} else {
		goto L84
	}
L84:
	;
	v249 = int32(0)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	F__ZN11Json_writer8add_boolEb(m, v250, v249)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L27
	} else {
		goto L85
	}
L85:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if v254 == int32(0) {
		v310 = v249
		goto L1
	} else {
		goto L86
	}
L86:
	;
	v258 = F__ZN11Json_writer10add_memberEPKc(m, v254, int32(8624829))
	mBase = m.M
	v259 = m.ExcPending
	if v259 != 0 {
		goto L27
	} else {
		goto L87
	}
L87:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v260, v241)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L27
	} else {
		goto L88
	}
L88:
	;
	goto L26
L89:
	;
	{
		m.ExcTag = uint32(v277)
		m.ExcVals[0] = uint64(v278)
		m.ExcPending = 1
	}
	goto L4
L90:
	;
	return int32(0)
L91:
	;
	{
		m.ExcTag = uint32(v298)
		m.ExcVals[0] = uint64(v299)
		m.ExcPending = 1
	}
	goto L90
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = int32(16257352)
	if v84 != 0 {
		goto L100
	} else {
		goto L101
	}
L93:
	;
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 1))))
	if v322&int32(1) != 0 {
		goto L92
	} else {
		goto L94
	}
L94:
	;
	goto L95
L95:
	;
	F__ZN11Json_writer10end_objectEv(m, v319)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	goto L92
L97:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L90
	} else {
		goto L99
	}
L98:
	;
	goto L96
L99:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L100:
	;
	goto L103
L101:
	;
	goto L102
L102:
	;
	m.G0 = v17 + int32(32)
	return v310
L103:
	;
	F__ZN11Json_writer10end_objectEv(m, v84)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	goto L102
L105:
	;
	m.ExcPending = 0
	m.G0 = v17
	F__ZSt9terminatev(m)
	mBase = m.M
	v342 = m.ExcPending
	if v342 != 0 {
		goto L90
	} else {
		goto L107
	}
L106:
	;
	goto L104
L107:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL37innodb_data_file_write_through_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	v6 = F___pthread_mutex_unlock(m, int32(27404240))
	mBase = m.M
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v8 = int32(0)
	v9 = base.B2i32(v7 != v8)
	v11 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18739440, 0, 1))))
	if base.B2i32(v13 != v8) != v9 {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18739440, 0, 1))) = uint8(v9)
		F__ZN11fil_space_t10reopen_allEv(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586844, 0, 4)))
			v28 = (v9 ^ int32(-1)) & base.B2i32(base.Ui32(v25) < base.Ui32(int32(2)))
			base.AtomicStore32_8(m, int32(18739442), int32(0), v28)
			v32 = F___pthread_mutex_unlock(m, int32(18739396))
			mBase = m.M
			v34 = F___pthread_mutex_lock(m, int32(27404240))
			mBase = m.M
			return
		}
	} else {
		v32 = F___pthread_mutex_unlock(m, int32(18739396))
		mBase = m.M
		v34 = F___pthread_mutex_lock(m, int32(27404240))
		mBase = m.M
		return
	}
}
func F__ZL37row_merge_fts_doc_add_word_for_parserP23st_mysql_ftparser_paramPKciP30st_mysql_ftparser_boolean_info(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v8 = F__Z18fts_get_token_sizePK15charset_info_stPKcm(m, v7, l1, l2)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v14 = F___wrap_malloc(m, l2+int32(24))
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v8
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = l2
			v19 = v14 + int32(24)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v14 + int32(12)
			if l2 != 0 {
				base.MemoryCopy(m, v19, l1, l2)
			} else {
			}
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 112, 4)))
			v26 = v14 + v25
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = int32(0)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 108, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v29
			if v29 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v25)), 4, 4))) = v14
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 108, 4))) = v14
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 4)))
			if v34 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 104, 4))) = v14
			} else {
			}
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 100, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 100, 4))) = v38 + int32(1)
			return int32(0)
		}
	}
}
func F__ZL38partition_multi_range_key_get_key_infoPvPjS0_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1760, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v8
	return
}
func F__ZL39innodb_encryption_rotate_key_age_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	v6 = F___pthread_mutex_unlock(m, int32(27404240))
	mBase = m.M
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v9 = F___pthread_mutex_lock(m, int32(27586872))
	mBase = m.M
	v11 = F___pthread_mutex_lock(m, int32(18739396))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586860, 0, 4))) = v7
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v92 = F___pthread_mutex_unlock(m, int32(18739396))
	mBase = m.M
	v93 = int32(27587124)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587124, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27587124, 0, 4))) = v95 + int32(1)
	v99 = int32(27586900)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 0, 4)))
	if v101 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L2:
	;
	v14 = int32(18739480)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739480, 0, 4)))
	if v15 == v14 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v20 = v15
	goto L4
L4:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 121, 1))))
	if v22 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v84 != int32(18739480) {
		v20 = v84
		goto L4
	} else {
		goto L30
	}
L7:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	if v23 == int32(-2) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 122, 1))))
	if v26 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v30 = int32(0)
	goto L10
L10:
	;
	v37 = base.AtomicRmwCmpxchg32(m, v20, int32(76), v30, v30+int32(1))
	if v30 != v37 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	if base.Ui32(int32(536870912)) <= base.Ui32(v30) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	if base.Ui32(v37) < base.Ui32(int32(1073741824)) {
		v30 = v37
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	goto L11
L15:
	;
	goto L6
L16:
	;
	v43 = F__ZN11fil_space_t16prepare_acquiredEv(m, v20-int32(16))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 116, 4)))
	if v47 != 0 {
		goto L24
	} else {
		goto L25
	}
L19:
	;
	return
L20:
	;
	if v43 == int32(0) {
		goto L6
	} else {
		goto L21
	}
L21:
	;
	goto L18
L22:
	;
	v79 = base.AtomicRmwSub32(m, v20, int32(76), int32(1))
	goto L6
L23:
	;
	v61 = int32(18739500)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739500, 0, 4)))
	v64 = v20 - int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739500, 0, 4))) = v64
	v68 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 121, 1))) = uint8(v68)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4))) = int32(18739496)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20-int32(4))), 0, 4))) = v62
	goto L22
L24:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 96, 4)))
	if v48 != 0 {
		goto L22
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586848, 0, 4)))
	if v58 == int32(0) {
		goto L22
	} else {
		goto L29
	}
L27:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586848, 0, 4)))
	v51 = int32(0)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 4)))
	if base.B2i32(v50 == v51) == base.B2i32(v53 == v51) {
		goto L22
	} else {
		goto L28
	}
L28:
	;
	goto L23
L29:
	;
	goto L23
L30:
	;
	goto L5
L31:
	;
	v126 = F___pthread_mutex_unlock(m, int32(27586872))
	mBase = m.M
	v128 = F___pthread_mutex_lock(m, int32(27404240))
	mBase = m.M
	return
L32:
	;
	v105 = F___private_cond_signal(m, v99, int32(-1))
	mBase = m.M
	goto L31
L33:
	;
	goto L34
L34:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586900, 12, 4)))
	if v106 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v108 = int32(27586908)
	goto L38
L36:
	;
	goto L37
L37:
	;
	goto L31
L38:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27586908, 0, 4)))
	v115 = base.AtomicRmwCmpxchg32(m, v108, int32(0), v111, v111+int32(1))
	if v111 != v115 {
		goto L38
	} else {
		goto L40
	}
L39:
	;
	F___wasilibc_futex_wake_wasix(m, v108, int32(2147483647))
	mBase = m.M
	goto L37
L40:
	;
	goto L39
}
