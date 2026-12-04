package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL27innodb_log_file_size_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int64
	_ = v42
	var v46 int32
	_ = v46
	var v49 int64
	_ = v49
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int64
	_ = v64
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v176 int32
	_ = v176
	var v177 int64
	_ = v177
	var v180 int64
	_ = v180
	var v183 int64
	_ = v183
	var v185 int32
	_ = v185
	var v187 int64
	_ = v187
	var v190 int32
	_ = v190
	var v193 int64
	_ = v193
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v206 int64
	_ = v206
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v225 int64
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v239 int32
	_ = v239
	var v243 int64
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v262 int64
	_ = v262
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v281 int32
	_ = v281
	var v285 int64
	_ = v285
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v303 int64
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v328 int32
	_ = v328
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v389 int64
	_ = v389
	var v392 int32
	_ = v392
	var v406 int32
	_ = v406
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v448 int64
	_ = v448
	var v453 int32
	_ = v453
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v466 int64
	_ = v466
	var v467 int64
	_ = v467
	var v474 int64
	_ = v474
	var v479 int64
	_ = v479
	var v480 int64
	_ = v480
	var v481 int64
	_ = v481
	var v485 int64
	_ = v485
	var v488 int32
	_ = v488
	var v491 int64
	_ = v491
	var v501 int32
	_ = v501
	var v503 int64
	_ = v503
	var v507 int32
	_ = v507
	var v509 int64
	_ = v509
	var v513 int32
	_ = v513
	var v518 int32
	_ = v518
	var v521 int64
	_ = v521
	var v522 int64
	_ = v522
	var v524 int32
	_ = v524
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v534 int32
	_ = v534
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v560 int32
	_ = v560
	var v566 int32
	_ = v566
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v581 int32
	_ = v581
	var v585 int32
	_ = v585
	var v594 int32
	_ = v594
	var v604 int32
	_ = v604
	var v605 int64
	_ = v605
	var v608 int64
	_ = v608
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v645 int32
	_ = v645
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v675 int64
	_ = v675
	var v676 int64
	_ = v676
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v679 int64
	_ = v679
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v689 int64
	_ = v689
	var v692 int64
	_ = v692
	var v705 int32
	_ = v705
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v721 int32
	_ = v721
	var v724 int32
	_ = v724
	var v728 int32
	_ = v728
	var v730 int32
	_ = v730
	var v732 int32
	_ = v732
	var v751 int32
	_ = v751
	var v769 int32
	_ = v769
	v1 = l0
	v9 = m.G0
	v11 = v9 - int32(752)
	m.G0 = v11
	v14 = F___pthread_mutex_unlock(m, int32(27406416))
	mBase = m.M
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27621234, 0, 1))))
	if v16 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v769 = F___pthread_mutex_lock(m, int32(27406416))
	mBase = m.M
	m.G0 = v11 + int32(752)
	return
L2:
	;
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v1, int32(2), int32(1836), int32(0))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746200, 0, 4)))
	if base.Ui64(v24) < base.Ui64(base.I64_extend_i32_u(v26)) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	return
L6:
	;
	goto L1
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v26
	F_my_printf_error(m, int32(1210), int32(8428879), int32(0), v11)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v35 = m.G0
	v37 = v35 - int32(32)
	m.G0 = v37
	F__ZL18log_resize_acquirev(m)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L5
	} else {
		goto L11
	}
L10:
	;
	goto L1
L11:
	;
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746208, 0, 8)))
	if v42 == v24 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	m.G0 = v37 + int32(32)
	switch v308 - int32(1) {
	case 0:
		goto L102
	case 1:
		goto L100
	case 2:
		goto L101
	default:
		goto L1
	}
L13:
	;
	F__Z18log_resize_releasev(m)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L5
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v49 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746384), int32(0), 8)))))
	if v49 != int64(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v308 = int32(0)
	goto L12
L17:
	;
	F__Z18log_resize_releasev(m)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L5
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	goto L23
L20:
	;
	v308 = int32(1)
	goto L12
L21:
	;
	v281 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746444), int32(0), 4))), uint32(v281))
	v285 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746384), int32(0), 8))), uint64(v285))
	v288 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 27, 1))))
	if v288 < v281 {
		goto L92
	} else {
		goto L93
	}
L22:
	;
	if v161 != 0 {
		goto L85
	} else {
		goto L86
	}
L23:
	;
	F__Z17get_log_file_pathPKc(m, v37+int32(16), int32(8819868))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if base.Ui64(v206) < base.Ui64(v225) {
		goto L74
	} else {
		goto L75
	}
L25:
	;
	m.ExcPending = 0
	m.G0 = v37
	F__ZSt9terminatev(m)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L5
	} else {
		goto L73
	}
L26:
	;
	v61 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746444), int32(0), 4))), uint32(v1))
	v64 = int64(1)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746384), int32(0), 8))), uint64(v64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746368, 0, 8))) = int64(0)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	v74 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 27, 1))))
	if v74 < v61 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v77 = v71
	goto L29
L28:
	;
	v77 = v37 + int32(16)
	goto L29
L29:
	;
	v78 = int32(0)
	v83 = F__Z19os_file_create_funcPKc16os_file_create_tmbPb(m, v77, v78, int32(101), v78, v37+int32(15))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746360, 0, 4))) = v83
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 15, 1))))
	if v86 != int32(1) {
		goto L21
	} else {
		goto L31
	}
L31:
	;
	F__Z18log_resize_releasev(m)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L25
	} else {
		goto L32
	}
L32:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	v94 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 27, 1))))
	if v94 < int32(0) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v97 = v91
	goto L35
L34:
	;
	v97 = v37 + int32(16)
	goto L35
L35:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746360, 0, 4)))
	v101 = F__Z16os_file_set_sizePKciyb(m, v97, v99, v24, int32(0))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L25
	} else {
		goto L36
	}
L36:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 15, 1))) = uint8(v101)
	v104 = int32(0)
	if v101 == v104 {
		v144 = v104
		v145 = int32(0)
		goto L37
	} else {
		goto L38
	}
L37:
	;
	F__ZL18log_resize_acquirev(m)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L25
	} else {
		goto L48
	}
L38:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746200, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4))) = v108
	v113 = F_my_large_malloc(m, v37+int32(28), int32(0))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L25
	} else {
		goto L39
	}
L39:
	;
	if v113 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v115 = int32(0)
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4)))
	v118 = base.AtomicRmwAdd32(m, v115, int32(27549892), v116)
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746200, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4))) = v120
	v125 = F_my_large_malloc(m, v37+int32(28), v115)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L25
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v140 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 15, 1))) = uint8(v140)
	v144 = v140
	v145 = v140
	goto L37
L43:
	;
	if v125 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 28, 4)))
	v130 = base.AtomicRmwAdd32(m, int32(0), int32(27549892), v128)
	v144 = v113
	v145 = v125
	goto L37
L45:
	;
	goto L46
L46:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746200, 0, 4)))
	v135 = base.AtomicRmwSub32(m, int32(0), int32(27549892), v133)
	F_my_large_free(m, v113, v133)
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L25
	} else {
		goto L47
	}
L47:
	;
	goto L42
L48:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 15, 1))))
	if v149 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	goto L52
L50:
	;
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746380, 0, 4))) = v145
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746376, 0, 4))) = v144
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746368, 0, 8))) = v24
	v176 = int32(0)
	v177 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8)))))
	v180 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746176), int32(0), 8)))))
	v183 = v177 + v180&int64(8589934591)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746328, 0, 4)))
	if v185 != 0 {
		goto L62
	} else {
		goto L63
	}
L52:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746360, 0, 4)))
	if v153 == int32(-1) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	m.ExcPending = 0
	m.G0 = v37
	F__ZSt9terminatev(m)
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L25
	} else {
		goto L60
	}
L55:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8895363), int32(8704678), int32(121))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L54
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	v161 = F__Z18os_file_close_funci(m, v153)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L54
	} else {
		goto L59
	}
L58:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L59:
	;
	goto L22
L60:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L61:
	;
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746384), int32(0), 8))), uint64(v206))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746352, 0, 4))) = int32(12556)
	goto L67
L62:
	;
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746392, 0, 8)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746400, 0, 4)))
	v193 = base.I64_extend_i32_u(v190 - int32(1))
	v206 = (v183-v187+v193)&(v193^int64(-1)) + v187
	goto L61
L63:
	;
	goto L64
L64:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746356, 0, 4)))
	if v200 != int32(-1) {
		v206 = v183
		goto L61
	} else {
		goto L65
	}
L65:
	;
	F__ZN10log_file_t5closeEv(m, int32(27746360))
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L25
	} else {
		goto L66
	}
L66:
	;
	v206 = v183
	goto L61
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618984, 0, 4))) = int32(12524)
	goto L70
L68:
	;
	F__Z18log_resize_releasev(m)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L25
	} else {
		goto L71
	}
L70:
	;
	goto L68
L71:
	;
	v223 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	v225 = F__ZN10buf_pool_t23get_oldest_modificationEy(m, int64(0))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L25
	} else {
		goto L72
	}
L72:
	;
	v228 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	goto L24
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	v243 = v225 + int64(1)
	goto L76
L75:
	;
	v243 = v206
	goto L76
L76:
	;
	F__Z15buf_flush_aheadyb(m, v243, int32(0))
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L5
	} else {
		goto L77
	}
L77:
	;
	v247 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 27, 1))))
	if v247 < int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	if v251 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	goto L80
L80:
	;
	v308 = int32(2)
	goto L12
L81:
	;
	goto L80
L82:
	;
	F_dlfree(m, v251)
	mBase = m.M
	goto L81
L83:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v255 == int32(0) {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	v259 = F_malloc_usable_size(m, v251)
	mBase = m.M
	v262 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v259))
	goto L82
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746360, 0, 4))) = int32(-1)
	goto L87
L86:
	;
	goto L87
L87:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	v271 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 27, 1))))
	if v271 < int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v274 = v268
	goto L90
L89:
	;
	v274 = v37 + int32(16)
	goto L90
L90:
	;
	v275 = F_unlink(m, v274)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L5
	} else {
		goto L91
	}
L91:
	;
	goto L21
L92:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	if v292 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L93:
	;
	goto L94
L94:
	;
	F__Z18log_resize_releasev(m)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L5
	} else {
		goto L99
	}
L95:
	;
	goto L94
L96:
	;
	F_dlfree(m, v292)
	mBase = m.M
	goto L95
L97:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v296 == int32(0) {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v300 = F_malloc_usable_size(m, v292)
	mBase = m.M
	v303 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v300))
	goto L96
L99:
	;
	v308 = int32(3)
	goto L12
L100:
	;
	goto L106
L101:
	;
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, v1, int32(2), int32(1501), int32(0))
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L5
	} else {
		goto L104
	}
L102:
	;
	v320 = int32(0)
	F_my_printf_error(m, int32(1221), int32(8465213), v320, v320)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L5
	} else {
		goto L103
	}
L103:
	;
	goto L1
L104:
	;
	goto L1
L105:
	;
	goto L1
L106:
	;
	goto L109
L108:
	;
	m.ExcPending = 0
	m.G0 = v11
	F__ZSt9terminatev(m)
	mBase = m.M
	v751 = m.ExcPending
	if v751 != 0 {
		goto L5
	} else {
		goto L235
	}
L109:
	;
	goto L111
L111:
	;
	v337 = F_thd_kill_level(m, v1)
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	if v337 != 0 {
		goto L115
	} else {
		goto L116
	}
L113:
	;
	goto L108
L114:
	;
	goto L112
L115:
	;
	v339 = m.G0
	v341 = v339 - int32(16)
	m.G0 = v341
	F__ZL18log_resize_acquirev(m)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L108
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	goto L150
L118:
	;
	v347 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746444), int32(0), 4)))))
	if v1 != v347 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	F__Z18log_resize_releasev(m)
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L108
	} else {
		goto L149
	}
L120:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746376, 0, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746200, 0, 4)))
	v355 = base.AtomicRmwSub32(m, int32(0), int32(27549892), v353)
	goto L121
L121:
	;
	F_my_large_free(m, v350, v353)
	mBase = m.M
	v357 = m.ExcPending
	if v357 != 0 {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 4, 4)))
	v418 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 15, 1))))
	if v418 < int32(0) {
		goto L136
	} else {
		goto L137
	}
L123:
	;
	m.ExcPending = 0
	m.G0 = v341
	F__ZSt9terminatev(m)
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L108
	} else {
		goto L135
	}
L124:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746380, 0, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746200, 0, 4)))
	v364 = base.AtomicRmwSub32(m, int32(0), int32(27549892), v362)
	F_my_large_free(m, v359, v362)
	mBase = m.M
	v366 = m.ExcPending
	if v366 != 0 {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746380, 0, 4))) = int32(0)
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746360, 0, 4)))
	if v371 == int32(-1) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v389 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746368, 0, 8))) = v389
	v392 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746376, 0, 4))) = v392
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746384), int32(0), 8))), uint64(v389))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746444), int32(0), 4))), uint32(v392))
	F__Z17get_log_file_pathPKc(m, v341+int32(4), int32(8819868))
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L123
	} else {
		goto L134
	}
L127:
	;
	goto L128
L128:
	;
	v374 = F__Z18os_file_close_funci(m, v371)
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	if v374 == int32(0) {
		goto L126
	} else {
		goto L133
	}
L130:
	;
	m.ExcPending = 0
	m.G0 = v341
	F__ZSt9terminatev(m)
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L123
	} else {
		goto L132
	}
L131:
	;
	goto L129
L132:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L133:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746360, 0, 4))) = int32(-1)
	goto L126
L134:
	;
	goto L122
L135:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L136:
	;
	v421 = v415
	goto L138
L137:
	;
	v421 = v341 + int32(4)
	goto L138
L138:
	;
	v422 = F_unlink(m, v421)
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L108
	} else {
		goto L139
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746352, 0, 4))) = int32(12555)
	goto L140
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27618984, 0, 4))) = int32(12524)
	goto L143
L141:
	;
	v433 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 15, 1))))
	if int32(0) <= v433 {
		goto L119
	} else {
		goto L144
	}
L143:
	;
	goto L141
L144:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 12, 4)))
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 4, 4)))
	if v437 == int32(0) {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	goto L119
L146:
	;
	F_dlfree(m, v437)
	mBase = m.M
	goto L145
L147:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v441 == int32(0) {
		goto L146
	} else {
		goto L148
	}
L148:
	;
	v445 = F_malloc_usable_size(m, v437)
	mBase = m.M
	v448 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v445))
	goto L146
L149:
	;
	m.G0 = v341 + int32(16)
	goto L105
L150:
	;
	v460 = m.G0
	v461 = int32(16)
	v462 = v460 - v461
	m.G0 = v462
	v465 = F___clock_gettime(m, int32(0), v462)
	mBase = m.M
	v466 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 8)))
	v467 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 8, 4))))
	m.G0 = v462 + v461
	v474 = base.I64_div_u_s(v467, int64(1000))
	goto L153
L151:
	;
	v491 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746384), int32(0), 8)))))
	goto L155
L153:
	;
	v479 = (v466*int64(1000000)+v474)*int64(1000) + int64(5000000000)
	v480 = int64(1000000000)
	v481 = base.I64_div_u_s(v479, v480)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 736, 8))) = v481
	v485 = v479 - v481*v480
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 744, 4))) = uint32(v485)
	v488 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	goto L151
L154:
	;
	if base.Ui64(v509) < base.Ui64(v491) {
		goto L162
	} else {
		goto L163
	}
L155:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4)))
	if v501 != 0 {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	v509 = int64(0)
	goto L154
L157:
	;
	v503 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v501, int32(16), 8)))))
	if v503 != int64(1) {
		v509 = v503
		goto L154
	} else {
		goto L160
	}
L158:
	;
	goto L159
L159:
	;
	goto L156
L160:
	;
	F__ZN10buf_pool_t22delete_from_flush_listEP10buf_page_t(m, v501)
	mBase = m.M
	v507 = m.ExcPending
	if v507 != 0 {
		goto L108
	} else {
		goto L161
	}
L161:
	;
	goto L155
L162:
	;
	F__ZN10buf_pool_t19page_cleaner_wakeupEb(m, int32(1))
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L108
	} else {
		goto L165
	}
L163:
	;
	v522 = v491
	goto L164
L164:
	;
	goto L169
L165:
	;
	goto L166
L166:
	;
	v518 = F___pthread_cond_timedwait(m, int32(18742696), int32(18742528), v11+int32(736))
	mBase = m.M
	goto L167
L167:
	;
	v521 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746384), int32(0), 8)))))
	v522 = v521
	goto L164
L169:
	;
	v524 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	goto L170
L170:
	;
	if v522 == int64(0) {
		goto L105
	} else {
		goto L172
	}
L172:
	;
	v529 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746444), int32(0), 4)))))
	if v1 != v529 {
		goto L105
	} else {
		goto L173
	}
L173:
	;
	goto L174
L174:
	;
	v531 = int32(27746216)
	v534 = F___pthread_rwlock_trywrlock(m, v531)
	mBase = m.M
	if v534 != int32(10) {
		goto L178
	} else {
		goto L179
	}
L175:
	;
	v604 = int32(0)
	v605 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8)))))
	v608 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746176), int32(0), 8)))))
	if base.Ui64(v605+v608&int64(8589934591)) < base.Ui64(v522) {
		goto L202
	} else {
		goto L203
	}
L177:
	;
	goto L175
L178:
	;
	goto L177
L179:
	;
	v539 = int32(-100)
	goto L180
L180:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v541 == int32(0) {
		goto L182
	} else {
		goto L183
	}
L181:
	;
	v554 = F___pthread_rwlock_trywrlock(m, v531)
	mBase = m.M
	if v554 != int32(10) {
		goto L178
	} else {
		goto L188
	}
L182:
	;
	goto L181
L183:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v544 != 0 {
		goto L182
	} else {
		goto L184
	}
L184:
	;
	v545 = base.AtomicFence(m)
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v546 == int32(0) {
		goto L182
	} else {
		goto L185
	}
L185:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	if v549 != 0 {
		goto L182
	} else {
		goto L186
	}
L186:
	;
	v550 = base.AtomicFence(m)
	v552 = v539 + int32(2)
	if v552 != 0 {
		v539 = v552
		goto L180
	} else {
		goto L187
	}
L187:
	;
	goto L182
L188:
	;
	goto L189
L189:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	if v560 == int32(0) {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	goto L178
L191:
	;
	v594 = F___pthread_rwlock_trywrlock(m, v531)
	mBase = m.M
	if v594 == int32(10) {
		goto L189
	} else {
		goto L201
	}
L192:
	;
	goto L193
L193:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v570 = base.AtomicRmwCmpxchg32(m, v531, int32(4), v566, v566+int32(1))
	if v566 != v570 {
		goto L193
	} else {
		goto L195
	}
L194:
	;
	v573 = v560 | int32(-2147483648)
	v575 = base.AtomicRmwCmpxchg32(m, v531, int32(0), v560, v573)
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 8, 4)))
	v577 = F___timedwait(m, v531, v573)
	mBase = m.M
	goto L196
L195:
	;
	goto L194
L196:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v585 = base.AtomicRmwCmpxchg32(m, v531, int32(4), v581, v581-int32(1))
	if v581 != v585 {
		goto L196
	} else {
		goto L198
	}
L197:
	;
	if v577 == int32(0) {
		goto L191
	} else {
		goto L199
	}
L198:
	;
	goto L197
L199:
	;
	if v577 != int32(27) {
		goto L178
	} else {
		goto L200
	}
L200:
	;
	goto L191
L201:
	;
	goto L190
L202:
	;
	goto L205
L203:
	;
	goto L204
L204:
	;
	v705 = int32(27746216)
	goto L223
L205:
	;
	goto L207
L206:
	;
	goto L204
L207:
	;
	goto L210
L208:
	;
	F__ZN5mtr_tD2Ev(m, v622)
	mBase = m.M
	v686 = m.ExcPending
	if v686 != 0 {
		goto L108
	} else {
		goto L220
	}
L209:
	;
	v678 = int32(m.ExcTag)
	v679 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	F__ZN5mtr_tD2Ev(m, v622)
	mBase = m.M
	v683 = m.ExcPending
	if v683 != 0 {
		goto L108
	} else {
		goto L216
	}
L210:
	;
	v622 = v11 + int32(16)
	v623 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 688, 4))) = v623
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 160, 4))) = v623
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 12, 4))) = v623
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 20, 4))) = v11 + int32(48)
	v638 = v11 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 176, 4))) = v638
	v641 = v11 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 168, 4))) = v641
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 164, 4))) = v641
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 172, 4))) = v638
	goto L213
L211:
	;
	v645 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 688, 4))) = v645
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 160, 4))) = v645
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 4, 2))) = uint16(v645)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 4))) = v645
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 16, 4))) = v645
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 712, 4))) = v645
	v662 = v11 + int32(180)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 176, 4))) = v662
	v665 = v11 + int32(188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 168, 4))) = v665
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 164, 4))) = v665
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 172, 4))) = v662
	v669 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 6, 1))))
	v671 = v669 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 6, 1))) = uint8(v671)
	goto L214
L213:
	;
	goto L211
L214:
	;
	v675 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746344), int32(0), 8)))))
	v676 = F__ZN5mtr_t12commit_filesEy(m, v622, v675)
	mBase = m.M
	v677 = m.ExcPending
	if v677 != 0 {
		goto L209
	} else {
		goto L215
	}
L215:
	;
	goto L208
L216:
	;
	goto L217
L217:
	;
	{
		m.ExcTag = uint32(v678)
		m.ExcVals[0] = uint64(v679)
		m.ExcPending = 1
	}
	goto L219
L219:
	;
	goto L108
L220:
	;
	v688 = int32(0)
	v689 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746184), int32(0), 8)))))
	v692 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27746176), int32(0), 8)))))
	if base.Ui64(v689+v692&int64(8589934591)) < base.Ui64(v522) {
		goto L205
	} else {
		goto L221
	}
L221:
	;
	goto L206
L222:
	;
	goto L109
L223:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 4, 4)))
	v716 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746216, 0, 4)))
	v717 = int32(1)
	v721 = v716 & int32(2147483647)
	if v721 != v717 {
		goto L225
	} else {
		goto L226
	}
L224:
	;
	if v728 != 0 {
		goto L232
	} else {
		goto L233
	}
L225:
	;
	v724 = v716 - v717
	goto L227
L226:
	;
	v724 = int32(0)
	goto L227
L227:
	;
	if v721 != int32(2147483647) {
		goto L228
	} else {
		goto L229
	}
L228:
	;
	v728 = v724
	goto L230
L229:
	;
	v728 = int32(0)
	goto L230
L230:
	;
	v730 = base.AtomicRmwCmpxchg32(m, v705, int32(0), v716, v728)
	if v730 != v716 {
		goto L223
	} else {
		goto L231
	}
L231:
	;
	goto L224
L232:
	;
	goto L222
L233:
	;
	v732 = int32(0)
	if base.B2i32(v715 == v732)&base.B2i32(v732 <= v716) != 0 {
		goto L232
	} else {
		goto L234
	}
L234:
	;
	F___wasilibc_futex_wake_wasix(m, v705, v721)
	mBase = m.M
	goto L232
L235:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL27innodb_monitor_valid_bynamePKc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	v2 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = F_strlen(m, l0)
	mBase = m.M
	v12 = int32(37)
	v13 = F___strchrnul(m, l0, v12)
	mBase = m.M
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	if v15 == v12 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v99
L2:
	;
	v81 = int32(0)
	goto L32
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8765939), int32(8706166), int32(18461))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L13
	} else {
		goto L31
	}
L4:
	;
	if v19 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v19 = v13
	goto L7
L6:
	;
	v19 = v2
	goto L7
L7:
	;
	goto L4
L8:
	;
	v24 = v2
	goto L11
L9:
	;
	goto L10
L10:
	;
	goto L2
L11:
	;
	v29 = F__Z16srv_mon_get_name12monitor_id_t(m, v24)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v24 == int32(198) {
		v99 = int32(1)
		goto L1
	} else {
		goto L23
	}
L13:
	;
	return int32(0)
L14:
	;
	if v29 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v33 = F_strlen(m, v29)
	mBase = m.M
	v34 = v33
	goto L17
L16:
	;
	v34 = int32(0)
	goto L17
L17:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), l0, v11, v29, v34, int32(0))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L13
	} else {
		goto L18
	}
L18:
	;
	if v40 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v42 = int32(1)
	v44 = v24 + v42
	if v44 != int32(196) {
		v24 = v44
		goto L11
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	goto L12
L22:
	;
	v99 = v42
	goto L1
L23:
	;
	if base.Ui32(v24) <= base.Ui32(int32(195)) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v53 = F__Z16srv_mon_get_info12monitor_id_t(m, v24)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L13
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	if v24 != int32(197) {
		goto L3
	} else {
		goto L30
	}
L27:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 4)))
	if v55&int32(17) != int32(16) {
		v99 = int32(0)
		goto L1
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l0
	F__Z17sql_print_warningPKcz(m, int32(8949062), v9)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L13
	} else {
		goto L29
	}
L29:
	;
	v99 = int32(1)
	goto L1
L30:
	;
	goto L10
L31:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L32:
	;
	v85 = F__Z16srv_mon_get_name12monitor_id_t(m, v81)
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L13
	} else {
		goto L35
	}
L33:
	;
	v99 = int32(0)
	goto L1
L34:
	;
	goto L33
L35:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v89 = F__Z17wild_case_comparePK15charset_info_stPKcS3_(m, v88, v85, l0)
	mBase = m.M
	if v89 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v92 = int32(1)
	v94 = v81 + v92
	if v94 != int32(196) {
		v81 = v94
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v99 = v92
	goto L1
}
func F__ZL27innodb_reset_monitor_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var v7 int32
	_ = v7
	F__ZL21innodb_monitor_updateP3THDPvPKv12mon_option_t(m, l0, l2, l3, int32(3))
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		return
	}
}
