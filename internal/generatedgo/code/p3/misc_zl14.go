package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL14btr_latch_prev14rw_lock_type_t9page_id_tP7dberr_tP5mtr_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int64
	_ = v52
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v116 int32
	_ = v116
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v187 int32
	_ = v187
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v270 int64
	_ = v270
	var v273 int64
	_ = v273
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v283 int64
	_ = v283
	var v284 int32
	_ = v284
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v313 int32
	_ = v313
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
	var v356 int32
	_ = v356
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v384 int32
	_ = v384
	var v390 int32
	_ = v390
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v420 int32
	_ = v420
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v498 int64
	_ = v498
	var v501 int64
	_ = v501
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v511 int64
	_ = v511
	var v512 int32
	_ = v512
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v568 int32
	_ = v568
	var v576 int64
	_ = v576
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v613 int64
	_ = v613
	var v614 int64
	_ = v614
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v632 int32
	_ = v632
	v18 = m.G0
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v24 = int32(8)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v20<<(uint(int32(3))%32)-v24)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	v29 = int32(16)
	v44 = l0 & int32(-17)
	v46 = l0 & v29
	v48 = v26 + int32(32)
	v52 = base.I64_extend_i32_u(int32(base.Ui32((v28^base.I32_rotr(v28, v29))&int32(-16711936))>>(uint(v24)%32))^base.I32_rotr(v28, v24)) | l1&int64(-4294967296)
	goto L2
L1:
	;
	return v632
L2:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v70 = F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m, v52, l2, v68, int32(1))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L11
	} else {
		goto L12
	}
L3:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 168, 4)))
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 12, 4)))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 4, 4)))
	if v607 != v608 {
		goto L154
	} else {
		goto L155
	}
L4:
	;
	goto L3
L5:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if base.Ui32(v542) <= base.Ui32(v541) {
		goto L143
	} else {
		goto L144
	}
L6:
	;
	v448 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v445, int32(164), 4)))))
	if v444 == v448 {
		goto L111
	} else {
		goto L112
	}
L7:
	;
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v436 = v433 + v420<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 4, 4))) = v427
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v436)), 0, 4))) = v70
	v439 = int32(1)
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = v440 + v439
	v594 = v70
	v596 = v439
	goto L4
L8:
	;
	v356 = int32(0)
	goto L92
L9:
	;
	if l0 == int32(1) {
		goto L53
	} else {
		goto L54
	}
L10:
	;
	if l0 == int32(1) {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	return int32(0)
L12:
	;
	switch v70 + int32(1) {
	case 0:
		goto L10
	case 1:
		v632 = v70
		goto L1
	default:
		goto L9
	}
L13:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v105 = F__ZN10buf_pool_t8page_fixE9page_id_tP7dberr_tP5trx_tNS_18page_fix_conflictsE(m, v52, l2, v103, int32(0))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L11
	} else {
		goto L22
	}
L14:
	;
	v80 = base.AtomicRmwSub32(m, v26, int32(156), int32(1))
	if v80 != int32(-2147483647) {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 160, 4)))
	v87 = v85 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 160, 4))) = v87
	if v87 != 0 {
		goto L13
	} else {
		goto L19
	}
L17:
	;
	F__ZN14ssux_lock_implILb1EE4wakeEv(m, v48)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L11
	} else {
		goto L18
	}
L18:
	;
	goto L13
L19:
	;
	v89 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v26, int32(164), 4))), uint32(v89))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v26, int32(156), 4))), uint32(v89))
	v95 = int32(3)
	v97 = base.AtomicRmwSub32(m, v26, int32(32), v95)
	if v97 == v95 {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v48)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L11
	} else {
		goto L21
	}
L21:
	;
	goto L13
L22:
	;
	if v105 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	if l0 == int32(1) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	goto L25
L25:
	;
	if l0 == int32(1) {
		v339 = v105
		goto L8
	} else {
		goto L49
	}
L26:
	;
	v116 = int32(0)
	goto L29
L27:
	;
	goto L28
L28:
	;
	v144 = m.G1
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(4))), 0, 4)))
	goto L37
L29:
	;
	v132 = base.AtomicRmwCmpxchg32(m, v26, int32(156), v116, v116+int32(1))
	v133 = base.B2i32(v132 == v116)
	if v133 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v132 == v116 {
		v632 = int32(0)
		goto L1
	} else {
		goto L35
	}
L31:
	;
	if int32(0) <= v132 {
		v116 = v132
		goto L29
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	goto L30
L34:
	;
	goto L33
L35:
	;
	F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m, v48)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L11
	} else {
		goto L36
	}
L36:
	;
	return int32(0)
L37:
	;
	v149 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v26, int32(164), 4)))))
	if v147 == v149 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 160, 4))) = v151 + int32(1)
	return int32(0)
L39:
	;
	goto L40
L40:
	;
	v157 = int32(0)
	v160 = base.AtomicRmwCmpxchg32(m, v48, v157, v157, int32(3))
	if v160 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v48)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L11
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v165 = base.AtomicRmwOr32(m, v26, int32(156), int32(-2147483648))
	if v165 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L43
L45:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v48, v165)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L11
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v26, int32(164), 4))), uint32(v147))
	return int32(0)
L48:
	;
	goto L47
L49:
	;
	v176 = m.G1
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+int32(4))), 0, 4)))
	goto L50
L50:
	;
	v444 = v179
	v445 = v105
	goto L6
L51:
	;
	v329 = base.AtomicRmwSub32(m, v26, int32(156), int32(1))
	if v329 != int32(-2147483647) {
		v339 = v70
		goto L8
	} else {
		goto L90
	}
L52:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, l3+int32(20), l3+int32(32), int32(8))
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L11
	} else {
		goto L89
	}
L53:
	;
	v187 = int32(0)
	goto L56
L54:
	;
	goto L55
L55:
	;
	v216 = m.G1
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216+int32(4))), 0, 4)))
	goto L65
L56:
	;
	v203 = base.AtomicRmwCmpxchg32(m, v70, int32(156), v187, v187+int32(1))
	v204 = base.B2i32(v203 == v187)
	if v204 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	if v204 == int32(0) {
		goto L51
	} else {
		goto L62
	}
L58:
	;
	if int32(0) <= v203 {
		v187 = v203
		goto L56
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	goto L57
L61:
	;
	goto L60
L62:
	;
	v212 = int32(1)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if base.Ui32(v214) <= base.Ui32(v213) {
		v313 = v212
		goto L52
	} else {
		goto L63
	}
L63:
	;
	v420 = v213
	v427 = v212
	goto L7
L64:
	;
	if v46 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L65:
	;
	v221 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v70, int32(164), 4)))))
	if v219 == v221 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 160, 4))) = v223 + int32(1)
	goto L64
L67:
	;
	goto L68
L68:
	;
	v228 = v70 + int32(32)
	v229 = int32(0)
	v232 = base.AtomicRmwCmpxchg32(m, v228, v229, v229, int32(3))
	if v232 != 0 {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v70, int32(164), 4))), uint32(v219))
	goto L64
L70:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 160, 4)))
	v248 = v246 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 160, 4))) = v248
	if v248 != 0 {
		v444 = v219
		v445 = v70
		goto L6
	} else {
		goto L75
	}
L71:
	;
	v233 = int32(0)
	v236 = base.AtomicRmwCmpxchg32(m, v70, int32(156), v233, int32(-2147483648))
	if v236 == v233 {
		goto L69
	} else {
		goto L72
	}
L72:
	;
	v239 = int32(3)
	v241 = base.AtomicRmwSub32(m, v228, int32(0), v239)
	if v241 == v239 {
		goto L70
	} else {
		goto L73
	}
L73:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v228)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L11
	} else {
		goto L74
	}
L74:
	;
	goto L70
L75:
	;
	v250 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v26, int32(164), 4))), uint32(v250))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v26, int32(156), 4))), uint32(v250))
	v256 = int32(3)
	v258 = base.AtomicRmwSub32(m, v26, int32(32), v256)
	if v258 == v256 {
		v444 = v219
		v445 = v70
		goto L6
	} else {
		goto L76
	}
L76:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v48)
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L11
	} else {
		goto L77
	}
L77:
	;
	v444 = v219
	v445 = v70
	goto L6
L78:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if base.Ui32(v299) < base.Ui32(v300) {
		v420 = v299
		v427 = v298
		goto L7
	} else {
		goto L88
	}
L79:
	;
	v298 = l0
	goto L78
L80:
	;
	v270 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v270) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v273 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v70, int32(16), 8))), uint64(v273))
	v298 = v44
	goto L78
L82:
	;
	goto L83
L83:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v278 = v276 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v278)
	if v276&int32(8) != 0 {
		goto L79
	} else {
		goto L84
	}
L84:
	;
	v283 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v70, int32(16), 8)))))
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if base.Ui64(v283) < base.Ui64(int64(2)) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v291 = int32(8)
	goto L87
L86:
	;
	v291 = int32(0)
	goto L87
L87:
	;
	v292 = v284&int32(247) | v291
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v292)
	goto L79
L88:
	;
	v313 = v298
	goto L52
L89:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v420 = v326
	v427 = v313
	goto L7
L90:
	;
	F__ZN14ssux_lock_implILb1EE4wakeEv(m, v48)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L11
	} else {
		goto L91
	}
L91:
	;
	v339 = v70
	goto L8
L92:
	;
	v372 = base.AtomicRmwCmpxchg32(m, v339, int32(156), v356, v356+int32(1))
	v373 = base.B2i32(v372 == v356)
	if v373 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	if v373 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L94:
	;
	if int32(0) <= v372 {
		v356 = v372
		goto L92
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	goto L93
L97:
	;
	goto L96
L98:
	;
	F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m, v339+int32(32))
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L11
	} else {
		goto L101
	}
L99:
	;
	goto L100
L100:
	;
	v390 = int32(0)
	goto L102
L101:
	;
	goto L100
L102:
	;
	v406 = base.AtomicRmwCmpxchg32(m, v26, int32(156), v390, v390+int32(1))
	v407 = base.B2i32(v406 == v390)
	if v407 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v413 = int32(1)
	if v406 == v390 {
		v529 = v339
		v531 = v413
		goto L5
	} else {
		goto L108
	}
L104:
	;
	if int32(0) <= v406 {
		v390 = v406
		goto L102
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	goto L103
L107:
	;
	goto L106
L108:
	;
	F__ZN14ssux_lock_implILb1EE12rd_lock_spinEv(m, v48)
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L11
	} else {
		goto L109
	}
L109:
	;
	v529 = v339
	v531 = v413
	goto L5
L110:
	;
	v474 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v26, int32(164), 4)))))
	if v444 == v474 {
		goto L123
	} else {
		goto L124
	}
L111:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 160, 4))) = v450 + int32(1)
	goto L110
L112:
	;
	goto L113
L113:
	;
	v455 = v445 + int32(32)
	v456 = int32(0)
	v459 = base.AtomicRmwCmpxchg32(m, v455, v456, v456, int32(3))
	if v459 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v455)
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L11
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	v464 = base.AtomicRmwOr32(m, v445, int32(156), int32(-2147483648))
	if v464 != 0 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	goto L116
L118:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v455, v464)
	mBase = m.M
	v466 = m.ExcPending
	if v466 != 0 {
		goto L11
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v445, int32(164), 4))), uint32(v444))
	goto L110
L121:
	;
	goto L120
L122:
	;
	if v46 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L123:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 160, 4))) = v476 + int32(1)
	goto L122
L124:
	;
	goto L125
L125:
	;
	v480 = int32(0)
	v483 = base.AtomicRmwCmpxchg32(m, v48, v480, v480, int32(3))
	if v483 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v48)
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L11
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	v488 = base.AtomicRmwOr32(m, v26, int32(156), int32(-2147483648))
	if v488 != 0 {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	goto L128
L130:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v48, v488)
	mBase = m.M
	v490 = m.ExcPending
	if v490 != 0 {
		goto L11
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 160, 4))) = int32(1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v26, int32(164), 4))), uint32(v444))
	goto L122
L133:
	;
	goto L132
L134:
	;
	v529 = v445
	v531 = l0
	goto L5
L135:
	;
	v498 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v498) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v501 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v445, int32(16), 8))), uint64(v501))
	v529 = v445
	v531 = v44
	goto L5
L137:
	;
	goto L138
L138:
	;
	v504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	v506 = v504 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v506)
	if v504&int32(8) != 0 {
		goto L134
	} else {
		goto L139
	}
L139:
	;
	v511 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v445, int32(16), 8)))))
	v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))))
	if base.Ui64(v511) < base.Ui64(int64(2)) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v519 = int32(8)
	goto L142
L141:
	;
	v519 = int32(0)
	goto L142
L142:
	;
	v520 = v512&int32(247) | v519
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 6, 1))) = uint8(v520)
	goto L134
L143:
	;
	F__ZN17small_vector_base9grow_by_1EPvm(m, l3+int32(20), l3+int32(32), int32(8))
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L11
	} else {
		goto L146
	}
L144:
	;
	v550 = v541
	goto L145
L145:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v554 = v551 + v550<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 4, 4))) = v531
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 0, 4))) = v529
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v559 = v557 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4))) = v559
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 4)))
	v568 = int32(8)
	v576 = base.I64_extend_i32_u(int32(base.Ui32((v562^base.I32_rotr(v562, int32(16)))&int32(-16711936))>>(uint(v568)%32))^base.I32_rotr(v562, v568)) | v52&int64(-4294967296)
	if v576 == v52 {
		v594 = v529
		v596 = int32(-1)
		goto L4
	} else {
		goto L147
	}
L146:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v550 = v549
	goto L145
L147:
	;
	goto L148
L148:
	;
	F__ZN5mtr_t21rollback_to_savepointEmm(m, l3, v557, v559)
	mBase = m.M
	v579 = m.ExcPending
	if v579 != 0 {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	v586 = int32(-1)
	if v562 != v586 {
		v52 = v576
		goto L2
	} else {
		goto L153
	}
L150:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v585 = m.ExcPending
	if v585 != 0 {
		goto L11
	} else {
		goto L152
	}
L151:
	;
	goto L149
L152:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L153:
	;
	v632 = v586
	goto L1
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(37)
	return int32(0)
L155:
	;
	v610 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 24, 2))))
	v611 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 2))))
	if v610 != v611 {
		goto L154
	} else {
		goto L156
	}
L156:
	;
	v613 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 66, 8)))
	v614 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 66, 8)))
	if v613 != v614 {
		goto L154
	} else {
		goto L157
	}
L157:
	;
	v616 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 42, 1))))
	v617 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v606)), 42, 1))))
	if int32(0) <= base.I32_extend8_s(v616^v617) {
		v632 = v596
		goto L1
	} else {
		goto L158
	}
L158:
	;
	goto L154
}
func F__ZL14ib_heap_mallocP10ib_alloc_tm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(24))), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(36))), 0, 4)))
	v18 = (l1 + int32(7)) & int32(-8)
	v19 = v14 + v18
	if base.Ui32(v11) < base.Ui32(v19) {
		v21 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v7, l1)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v21 == int32(0) {
				return int32(0)
			} else {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(36))), 0, 4)))
				v33 = v21
				v34 = v31 + v18
				v35 = v31
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(36))), 0, 4))) = v34
				return v33 + v35
			}
		}
	} else {
		v33 = v8
		v34 = v19
		v35 = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(36))), 0, 4))) = v34
		return v33 + v35
	}
}
func F__ZL14ib_heap_resizeP10ib_alloc_tPvmm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	if base.Ui32(l2) <= base.Ui32(l3) {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(24))), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(36))), 0, 4)))
		v21 = (l3 + int32(7)) & int32(-8)
		v22 = v17 + v21
		if base.Ui32(v14) < base.Ui32(v22) {
			v25 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v10, l3)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				if v25 == int32(0) {
					v45 = int32(0)
				} else {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(36))), 0, 4)))
					v35 = v25
					v36 = v33 + v21
					v37 = v33
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(36))), 0, 4))) = v36
					v45 = v35 + v37
				}
				if l2 != 0 {
					base.MemoryCopy(m, v45, l1, l2)
				} else {
				}
				return v45
			}
		} else {
			v35 = v11
			v36 = v22
			v37 = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+int32(36))), 0, 4))) = v36
			v45 = v35 + v37
			if l2 != 0 {
				base.MemoryCopy(m, v45, l1, l2)
			} else {
			}
			return v45
		}
	} else {
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8612320), int32(8574850), int32(71))
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZL14mem_heap_allocP16mem_block_info_tm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(24))), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(36))), 0, 4)))
	v17 = (l1 + int32(7)) & int32(-8)
	v18 = v13 + v17
	if base.Ui32(v10) < base.Ui32(v18) {
		v20 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l0, l1)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			if v20 == int32(0) {
				return int32(0)
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(36))), 0, 4)))
				v32 = v20
				v33 = v30 + v17
				v34 = v30
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(36))), 0, 4))) = v33
				return v32 + v34
			}
		}
	} else {
		v32 = v7
		v33 = v18
		v34 = v13
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(36))), 0, 4))) = v33
		return v32 + v34
	}
}
func F__ZL14read_link_filePKc(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	v2 = int32(0)
	v6 = F_fopen(m, l0, int32(8708801))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v78
L2:
	;
	return int32(0)
L3:
	;
	if v6 == int32(0) {
		v78 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v13 = F___wrap_malloc(m, int32(4000))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	F__Z19os_file_read_stringP8_IO_FILEPcm(m, v6, v13, int32(4000))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L2
	} else {
		goto L6
	}
L6:
	;
	v18 = F_fclose(m, v6)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v20 = F_strlen(m, v13)
	mBase = m.M
	if v20 == int32(0) {
		v78 = v2
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v24 = v20 - int32(1)
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v24)), 0, 1))))
	if base.Ui32(int32(32)) < base.Ui32(v26) {
		v49 = v24
		goto L10
	} else {
		goto L11
	}
L9:
	;
	return int32(0)
L10:
	;
	if v49 == int32(0) {
		v78 = v2
		goto L1
	} else {
		goto L17
	}
L11:
	;
	if v24 == int32(0) {
		v78 = v2
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v33 = v20 - int32(2)
	goto L13
L13:
	;
	v37 = v33 + v13
	v40 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+int32(1))), 0, 1))) = uint8(v40)
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if base.Ui32(int32(33)) <= base.Ui32(v42) {
		v49 = v33
		goto L10
	} else {
		goto L15
	}
L14:
	;
	goto L9
L15:
	;
	v46 = v33 - int32(1)
	if v46 != int32(-1) {
		v33 = v46
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v56 = v49
	v57 = int32(0)
	goto L18
L18:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v13)), 0, 1))))
	if v61 != int32(47) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L9
L20:
	;
	v69 = v56 - int32(1)
	if v69 != 0 {
		v56 = v69
		v57 = v67
		goto L18
	} else {
		goto L25
	}
L21:
	;
	v67 = v57
	goto L20
L22:
	;
	goto L23
L23:
	;
	if v57 == int32(0) {
		v67 = int32(1)
		goto L20
	} else {
		goto L24
	}
L24:
	;
	v78 = v13
	goto L1
L25:
	;
	goto L19
}
func F__ZL14simplify_joinsP4JOINP4ListI10TABLE_LISTEP4Itembb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v29 int64
	_ = v29
	var v35 int32
	_ = v35
	var __phi35 int32
	_ = __phi35
	var v37 int32
	_ = v37
	var __phi37 int32
	_ = __phi37
	var v42 int32
	_ = v42
	var __phi42 int32
	_ = __phi42
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75, v75__h uint64
	_, _ = v75, v75__h
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int64
	_ = v89
	var v90 int64
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int64
	_ = v98
	var v100 int32
	_ = v100
	var v101 int64
	_ = v101
	var v102 int64
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int64
	_ = v109
	var v110 int32
	_ = v110
	var v114 int64
	_ = v114
	var v115 int64
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int64
	_ = v123
	var v127 int32
	_ = v127
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v160 int32
	_ = v160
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
	var v178 int64
	_ = v178
	var v180 int32
	_ = v180
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int64
	_ = v220
	var v221 int32
	_ = v221
	var v222 int64
	_ = v222
	var v223 int64
	_ = v223
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int64
	_ = v227
	var v232 int64
	_ = v232
	var v235 int32
	_ = v235
	var v237 int64
	_ = v237
	var v239 int32
	_ = v239
	var v240 int64
	_ = v240
	var v241 int64
	_ = v241
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v308 int64
	_ = v308
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v320 int64
	_ = v320
	var v321 int64
	_ = v321
	var v324 int32
	_ = v324
	var v325 int64
	_ = v325
	var v326 int32
	_ = v326
	var v328 int64
	_ = v328
	var v330 int32
	_ = v330
	var v331 int64
	_ = v331
	var v332 int64
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int64
	_ = v335
	var v336 int32
	_ = v336
	var v341 int64
	_ = v341
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v362 int64
	_ = v362
	var v369 int32
	_ = v369
	var v370 int64
	_ = v370
	var v371 int32
	_ = v371
	var v373 int64
	_ = v373
	var v375 int32
	_ = v375
	var v376 int64
	_ = v376
	var v377 int64
	_ = v377
	var v378 int64
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v401 int64
	_ = v401
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v455 int32
	_ = v455
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v552 int64
	_ = v552
	var v553 int64
	_ = v553
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v583 int32
	_ = v583
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v620 int32
	_ = v620
	var v626 int32
	_ = v626
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v665 int32
	_ = v665
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = l2
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if v24 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	m.G0 = v20 + int32(16)
	return v665
L2:
	;
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8)))
	v29 = v27 & int64(2)
	__phi35 = int32(0)
	__phi37 = v24
	__phi42 = v23
	v35 = __phi35
	v37 = __phi37
	v42 = __phi42
	goto L3
L3:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 600, 4)))
	if v50 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 4, 4)))
	if v424 == int32(0) {
		goto L1
	} else {
		goto L117
	}
L5:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 604, 4)))
	if v116 != 0 {
		goto L34
	} else {
		goto L35
	}
L6:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4)))
	if v51 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 4)))
	if v91 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L9:
	;
	v75, v75__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v50, int32(16), v75, v75__h)
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	if l3 != 0 {
		goto L21
	} else {
		goto L22
	}
L10:
	;
	if l3 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v58 = int32(1)
	goto L13
L12:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 4)))
	v58 = base.B2i32(v55 != int32(0))
	goto L13
L13:
	;
	v59 = F__ZL14simplify_joinsP4JOINP4ListI10TABLE_LISTEP4Itembb(m, l0, v50, v51, v58)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(0)
L15:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 4)))
	if v63 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4)))
	if v59 == v64 {
		goto L9
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4))) = v59
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 392, 4)))
	v70 = m.T0[v69].(func(*base.Module, int32, int32) int32)(m, v59, v67)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L14
	} else {
		goto L20
	}
L19:
	;
	goto L18
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 4))) = v70
	goto L9
L21:
	;
	v83 = int32(1)
	goto L23
L22:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 4)))
	v83 = base.B2i32(v80 != int32(0))
	goto L23
L23:
	;
	v84 = F__ZL14simplify_joinsP4JOINP4ListI10TABLE_LISTEP4Itembb(m, l0, v50, v78, v83)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L14
	} else {
		goto L24
	}
L24:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 40, 4))) = v86
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v84
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 16, 8)))
	v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 24, 8)))
	v114 = v89
	v115 = v90
	goto L5
L25:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 4))) = v94
	goto L27
L26:
	;
	goto L27
L27:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4)))
	if v96 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	if v104 == int32(0) {
		v114 = v102
		v115 = int64(0)
		goto L5
	} else {
		goto L32
	}
L29:
	;
	v98 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 100, 4))))
	v102 = int64(1) << (uint(v98) % 64)
	goto L28
L30:
	;
	goto L31
L31:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 148, 4)))
	v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 440, 8)))
	v102 = v101
	goto L28
L32:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 244, 4)))
	v109 = m.T0[v108].(func(*base.Module, int32) int64)(m, v104)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L14
	} else {
		goto L33
	}
L33:
	;
	v114 = v102
	v115 = v109
	goto L5
L34:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 600, 4)))
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 8))) = v118 | v114
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 604, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 600, 4)))
	v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 24, 8))) = v123 | v115
	goto L36
L35:
	;
	goto L36
L36:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 568, 4)))
	if v115&v114 == int64(0) {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	if v35 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L38:
	;
	v277 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 112, 4))) = v277
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4))) = v277
	goto L37
L39:
	;
	if v207 != 0 {
		goto L78
	} else {
		goto L79
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v198
	goto L38
L41:
	;
	v134 = v127 & int32(3)
	goto L43
L42:
	;
	v134 = int32(0)
	goto L43
L43:
	;
	if v134 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	if v127 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	goto L46
L46:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4)))
	if v215 == int32(0) {
		goto L37
	} else {
		goto L69
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 568, 4))) = int32(0)
	if v29 != int64(0) {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 604, 4)))
	if v139 != 0 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 148, 4)))
	if v140 == int32(0) {
		goto L47
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 484, 4))) = int32(0)
	goto L47
L51:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4)))
	if v198 == int32(0) {
		goto L37
	} else {
		goto L62
	}
L52:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 577, 1))))
	if v150 != 0 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 584, 8))) = int64(0)
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 604, 4)))
	if v153 == int32(0) {
		goto L51
	} else {
		goto L54
	}
L54:
	;
	v160 = v153
	goto L55
L55:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 600, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 568, 4)))
	if v176 != 0 {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L51
L57:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 84, 4)))
	if v177 != 0 {
		goto L51
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 604, 4)))
	if v180 != 0 {
		v160 = v180
		goto L55
	} else {
		goto L61
	}
L60:
	;
	v178 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 584, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 584, 8))) = v178
	goto L51
L61:
	;
	goto L56
L62:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	if v201 == int32(0) {
		goto L40
	} else {
		goto L63
	}
L63:
	;
	goto L64
L64:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 20, 4)))
	v207 = F_alloc_root(m, v205, int32(176))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L14
	} else {
		goto L68
	}
L67:
	;
	goto L39
L68:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L69:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 236, 4)))
	v220 = m.T0[v219].(func(*base.Module, int32) int64)(m, v215)
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L14
	} else {
		goto L70
	}
L70:
	;
	v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 584, 8)))
	v223 = v220 | v222
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 584, 8))) = v223
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 604, 4)))
	if v225 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 600, 4)))
	v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 584, 8))) = v223 & (v227 ^ int64(-1))
	v232 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 592, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 592, 8))) = v232 | v220
	goto L37
L72:
	;
	goto L73
L73:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 4)))
	if v235 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 584, 8))) = v223 & (v241 ^ int64(-1))
	goto L37
L75:
	;
	v237 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 100, 4))))
	v241 = int64(1) << (uint(v237) % 64)
	goto L74
L76:
	;
	goto L77
L77:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 148, 4)))
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 440, 8)))
	v241 = v240
	goto L74
L78:
	;
	v247 = F__ZN9Item_condC2EP3THDP4ItemS3_(m, v207, v204, v201, v198)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L14
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = v207
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 108, 4)))
	m.T0[v263].(func(*base.Module, int32))(m, v207)
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L14
	} else {
		goto L82
	}
L81:
	;
	v249 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 168, 4))) = v249
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 128, 4))) = int32(16252508)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4))) = int32(16251608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 160, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 156, 4))) = v249
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 164, 4))) = v247 + int32(160)
	goto L80
L82:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 44, 4)))
	v272 = m.T0[v271].(func(*base.Module, int32, int32, int32) int32)(m, v266, v267, v20+int32(12))
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L14
	} else {
		goto L83
	}
L83:
	;
	goto L38
L84:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 4, 4)))
	if v422 != 0 {
		__phi35 = v37
		__phi37 = v422
		__phi42 = v421
		v35 = __phi35
		v37 = __phi37
		v42 = __phi42
		goto L3
	} else {
		goto L116
	}
L85:
	;
	v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 577, 1))))
	v301 = int32(0)
	if base.B2i32(v300 == v301)&base.B2i32(v29 == int64(0)) == v301 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v308 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 584, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 584, 8))) = v308 | v114
	goto L88
L87:
	;
	goto L88
L88:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 56, 4)))
	if v311 == int32(0) {
		goto L84
	} else {
		goto L89
	}
L89:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 1868, 1))))
	if v315&int32(128) == int32(0) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 584, 8)))
	v321 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 592, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 584, 8))) = v320 | v321
	goto L92
L91:
	;
	goto L92
L92:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 600, 4)))
	if v324 != 0 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 236, 4)))
	v335 = m.T0[v334].(func(*base.Module, int32) int64)(m, v311)
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L14
	} else {
		goto L101
	}
L94:
	;
	v325 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 16, 8)))
	v332 = v325
	goto L93
L95:
	;
	goto L96
L96:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 96, 4)))
	if v326 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v328 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 100, 4))))
	v332 = int64(1) << (uint(v328) % 64)
	goto L93
L98:
	;
	goto L99
L99:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 148, 4)))
	v331 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 440, 8)))
	v332 = v331
	goto L93
L100:
	;
	v401 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 584, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 584, 8))) = v401 | v114
	goto L84
L101:
	;
	v341 = v335 & (v332 ^ int64(-1)) & int64(4611686018427387903)
	if v341 == int64(0) {
		goto L100
	} else {
		goto L102
	}
L102:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 604, 4)))
	if v344 == int32(0) {
		goto L84
	} else {
		goto L103
	}
L103:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 4, 4)))
	if v348 == int32(0) {
		goto L100
	} else {
		goto L104
	}
L104:
	;
	v356 = v348
	v357 = v347
	v362 = int64(0)
	goto L105
L105:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 600, 4)))
	if v369 != 0 {
		goto L108
	} else {
		goto L109
	}
L106:
	;
	if v378&v341 != int64(0) {
		goto L84
	} else {
		goto L115
	}
L107:
	;
	v378 = v377 | v362
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 4, 4)))
	if v380 != 0 {
		v356 = v380
		v357 = v379
		v362 = v378
		goto L105
	} else {
		goto L114
	}
L108:
	;
	v370 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 16, 8)))
	v377 = v370
	goto L107
L109:
	;
	goto L110
L110:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 96, 4)))
	if v371 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v373 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 100, 4))))
	v377 = int64(1) << (uint(v373) % 64)
	goto L107
L112:
	;
	goto L113
L113:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 148, 4)))
	v376 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 440, 8)))
	v377 = v376
	goto L107
L114:
	;
	goto L106
L115:
	;
	goto L100
L116:
	;
	goto L4
L117:
	;
	v434 = v424
	v437 = v423
	v438 = v423 + int32(4)
	goto L118
L118:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 600, 4)))
	if l3 != 0 {
		goto L122
	} else {
		goto L123
	}
L119:
	;
	goto L1
L120:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 4, 4)))
	if v647 != 0 {
		v434 = v647
		v437 = v644
		v438 = v644 + int32(4)
		goto L118
	} else {
		goto L170
	}
L121:
	;
	if v476 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L122:
	;
	if v446 == int32(0) {
		goto L120
	} else {
		goto L137
	}
L123:
	;
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 68, 4)))
	if v447 == int32(0) {
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v455 = v450 + int32(244)
	goto L125
L125:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 4)))
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 4, 4)))
	if v471 != 0 {
		goto L127
	} else {
		goto L128
	}
L126:
	;
	if v471 != 0 {
		goto L120
	} else {
		goto L131
	}
L127:
	;
	if v471 != v434 {
		v455 = v470
		goto L125
	} else {
		goto L130
	}
L128:
	;
	goto L129
L129:
	;
	goto L126
L130:
	;
	goto L129
L131:
	;
	goto L132
L132:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 20, 4)))
	v476 = F_alloc_root(m, v474, int32(8))
	mBase = m.M
	v477 = m.ExcPending
	if v477 != 0 {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v483 = m.ExcPending
	if v483 != 0 {
		goto L14
	} else {
		goto L136
	}
L135:
	;
	goto L121
L136:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L137:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 56, 4)))
	if v486 != 0 {
		goto L120
	} else {
		goto L138
	}
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(18586424)
	v489 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v489
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v20
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 4, 4)))
	if v493 == v489 {
		goto L120
	} else {
		goto L139
	}
L139:
	;
	v498 = v493
	v503 = v492
	goto L140
L140:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 604, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 604, 4))) = v513
	if v513 != 0 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v558 == int32(18586424) {
		goto L120
	} else {
		goto L156
	}
L142:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 608, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 608, 4))) = v522
	goto L146
L143:
	;
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 56, 4)))
	if v515 != 0 {
		goto L142
	} else {
		goto L144
	}
L144:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 148, 4)))
	if v516 == int32(0) {
		goto L142
	} else {
		goto L145
	}
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 484, 4))) = int32(0)
	goto L142
L146:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 20, 4)))
	v527 = F_alloc_root(m, v525, int32(8))
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	if v527 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L148:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L14
	} else {
		goto L150
	}
L149:
	;
	goto L147
L150:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L151:
	;
	v552 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 584, 8)))
	v553 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 584, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 584, 8))) = v552 | v553
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503)), 0, 4)))
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 4, 4)))
	if v557 != 0 {
		v498 = v557
		v503 = v556
		goto L140
	} else {
		goto L155
	}
L152:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 4))) = int32(0)
	goto L151
L153:
	;
	goto L154
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 4, 4))) = v498
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(18586424)
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 0, 4))) = v527
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v546
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v548 + int32(1)
	goto L151
L155:
	;
	goto L141
L156:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v561)), 0, 4))) = v562
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4))) = v565
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4))) = v567
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v570 != v437 {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v569 + v576 - int32(1)
	goto L120
L158:
	;
	if base.Ui32(v569) < base.Ui32(int32(2)) {
		goto L157
	} else {
		goto L159
	}
L159:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v574
	goto L157
L160:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	v601 = v598
	goto L164
L161:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v583)), 0, 4))) = int32(0)
	goto L160
L162:
	;
	goto L163
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 4, 4))) = v434
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v476)), 0, 4))) = int32(18586424)
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v589)), 0, 4))) = v476
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 248, 4)))
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 248, 4))) = v592
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 252, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 252, 4))) = v594 + int32(1)
	goto L160
L164:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 4, 4)))
	if v616 == int32(0) {
		goto L120
	} else {
		goto L166
	}
L166:
	;
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 56, 4)))
	if v619 != 0 {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 0, 4)))
	v601 = v626
	goto L164
L168:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 148, 4)))
	if v620 == int32(0) {
		goto L167
	} else {
		goto L169
	}
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620)), 484, 4))) = int32(0)
	goto L167
L170:
	;
	goto L119
}
