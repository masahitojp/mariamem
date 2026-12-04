package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL28buf_flush_list_holding_mutexmy(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int64
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int64
	_ = v107
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v145 int64
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v164 int64
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v284 int32
	_ = v284
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v346 int64
	_ = v346
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v376 int32
	_ = v376
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v425 int32
	_ = v425
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v462 int64
	_ = v462
	var v464 int32
	_ = v464
	var v466 int64
	_ = v466
	var v471 int64
	_ = v471
	var v475 int32
	_ = v475
	var v477 int64
	_ = v477
	var v478 int64
	_ = v478
	var v481 int64
	_ = v481
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v500 int32
	_ = v500
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v553 int64
	_ = v553
	var v555 int32
	_ = v555
	var v557 int64
	_ = v557
	var v562 int64
	_ = v562
	var v566 int32
	_ = v566
	var v568 int64
	_ = v568
	var v569 int64
	_ = v569
	var v572 int64
	_ = v572
	var v577 int32
	_ = v577
	var v602 int32
	_ = v602
	var v609 int32
	_ = v609
	v3 = int32(0)
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	goto L2
L1:
	;
	m.G0 = v20 + int32(16)
	return v609
L2:
	;
	v23 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742588, 0, 4)))
	if v25&int32(1) != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v609 = v3
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v602 = m.ExcPending
	if v602 != 0 {
		goto L140
	} else {
		goto L141
	}
L5:
	;
	v577 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	goto L3
L6:
	;
	v29 = F__ZN10buf_pool_t23get_oldest_modificationEy(m, int64(0))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	if v29 == int64(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v33 = int32(18742696)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742696, 0, 4)))
	if v35 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	goto L10
L10:
	;
	v59 = int32(18742588)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742588, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742588, 0, 4))) = v61 + int32(1)
	if l0 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L11:
	;
	goto L5
L12:
	;
	v39 = F___private_cond_signal(m, v33, int32(-1))
	mBase = m.M
	goto L11
L13:
	;
	goto L14
L14:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742696, 12, 4)))
	if v40 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v42 = int32(18742704)
	goto L18
L16:
	;
	goto L17
L17:
	;
	goto L11
L18:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742704, 0, 4)))
	v49 = base.AtomicRmwCmpxchg32(m, v42, int32(0), v45, v45+int32(1))
	if v45 != v49 {
		goto L18
	} else {
		goto L20
	}
L19:
	;
	F___wasilibc_futex_wake_wasix(m, v42, int32(2147483647))
	mBase = m.M
	goto L17
L20:
	;
	goto L19
L21:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L22:
	;
	v511 = int32(18742588)
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742588, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742588, 0, 4))) = v513 - int32(1)
	v517 = int32(18742696)
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742696, 0, 4)))
	if v519 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L23:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742304, 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	if base.Ui32(int32(512)) <= base.Ui32(v82) {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4))) = int32(0)
	v500 = v3
	goto L22
L25:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4)))
	if v68 == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4)))
	if v72 != 0 {
		goto L23
	} else {
		goto L27
	}
L27:
	;
	goto L24
L28:
	;
	v85 = v79
	goto L30
L29:
	;
	v85 = int32(0)
	goto L30
L30:
	;
	v87 = int32(18742272)
	v92 = v68
	v94 = v3
	v95 = v3
	v98 = v3
	v101 = int32(-1)
	v102 = v72
	goto L31
L31:
	;
	v107 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v92, int32(16), 8)))))
	if base.Ui64(l1) <= base.Ui64(v107) {
		v434 = v94
		v435 = v95
		v438 = v98
		goto L33
	} else {
		goto L34
	}
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4))) = int32(0)
	if v434 != 0 {
		goto L112
	} else {
		goto L113
	}
L33:
	;
	goto L32
L34:
	;
	v110 = base.AtomicLoad32_16u(m, v92, int32(178))
	v111 = int32(48)
	if v110&v111 == v111 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v115 = int32(18742080)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742080, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742080, 0, 4))) = v117 + int32(1)
	F__ZN10buf_page_t10make_youngEv(m, v92)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L4
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 184, 4)))
	goto L40
L38:
	;
	goto L37
L39:
	;
	v421 = v98 + int32(1)
	if v419 == int32(0) {
		v434 = v407
		v435 = v408
		v438 = v421
		goto L33
	} else {
		goto L109
	}
L40:
	;
	if v107 == int64(1) {
		goto L45
	} else {
		goto L46
	}
L41:
	;
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4)))
	v407 = v363
	v408 = v364
	v414 = v370
	v419 = v401
	goto L39
L42:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L4
	} else {
		goto L108
	}
L43:
	;
	v376 = F___pthread_mutex_lock(m, int32(18742528))
	mBase = m.M
	goto L41
L44:
	;
	if v98&int32(31) != 0 {
		v407 = v94
		v408 = v95
		v414 = v101
		v419 = v123
		goto L39
	} else {
		goto L107
	}
L45:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4)))
	if v289 == v92 {
		goto L86
	} else {
		goto L87
	}
L46:
	;
	v126 = m.G1
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126+int32(4))), 0, 4)))
	goto L47
L47:
	;
	v131 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v92, int32(164), 4)))))
	if v129 == v131 {
		goto L44
	} else {
		goto L48
	}
L48:
	;
	v134 = v92 + int32(32)
	v135 = int32(0)
	v138 = base.AtomicRmwCmpxchg32(m, v134, v135, v135, int32(3))
	if v138 != 0 {
		goto L44
	} else {
		goto L49
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 160, 4))) = int32(65536)
	v141 = int32(-1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v92, int32(164), 4))), uint32(v141))
	v145 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v92, int32(16), 8)))))
	if v145 == int64(1) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 160, 4)))
	v150 = v148 - int32(65536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 160, 4))) = v150
	if v150 != 0 {
		goto L45
	} else {
		goto L53
	}
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4))) = v123
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 8)))
	v167 = base.I32_wrap_i64(int64(base.Ui64(v164) >> (uint(int64(32)) % 64)))
	if v94 != 0 {
		goto L59
	} else {
		goto L60
	}
L53:
	;
	v152 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v92, int32(164), 4))), uint32(v152))
	v155 = int32(3)
	v157 = base.AtomicRmwSub32(m, v92, int32(32), v155)
	if v157 == v155 {
		goto L45
	} else {
		goto L54
	}
L54:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v134)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L42
	} else {
		goto L55
	}
L55:
	;
	goto L45
L56:
	;
	v214 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	if v85 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L57:
	;
	F__ZL22buf_flush_discard_pageP10buf_page_t(m, v92)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L42
	} else {
		goto L72
	}
L58:
	;
	v196 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v94, int32(92), 4)))))
	if v196&int32(1073741824) == int32(0) {
		v210 = v94
		v212 = v101
		goto L56
	} else {
		goto L71
	}
L59:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 32, 4)))
	if v168 == v167 {
		goto L58
	} else {
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	if v167 != v101 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	goto L61
L63:
	;
	v171 = int32(18742528)
	v172 = F___pthread_mutex_unlock(m, v171)
	mBase = m.M
	v173 = F___pthread_mutex_unlock(m, v87)
	mBase = m.M
	if v94 != 0 {
		goto L66
	} else {
		goto L67
	}
L64:
	;
	v190 = v94
	v192 = v101
	goto L65
L65:
	;
	if v190 == int32(0) {
		v206 = v192
		goto L57
	} else {
		goto L70
	}
L66:
	;
	v176 = base.AtomicRmwSub32(m, v94, int32(92), int32(1))
	goto L68
L67:
	;
	goto L68
L68:
	;
	F__ZL15buf_flush_spacej(m, v20+int32(8), v167)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L42
	} else {
		goto L69
	}
L69:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v182 = F___pthread_mutex_lock(m, v87)
	mBase = m.M
	v183 = int32(18742060)
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742060, 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742060, 0, 4))) = v185 + v186
	v189 = F___pthread_mutex_lock(m, v171)
	mBase = m.M
	v190 = v181
	v192 = v167
	goto L65
L70:
	;
	v210 = v190
	v212 = v192
	goto L56
L71:
	;
	v203 = base.AtomicRmwSub32(m, v94, int32(92), int32(1))
	v206 = v101
	goto L57
L72:
	;
	v363 = int32(0)
	v364 = v95
	v370 = v206
	goto L43
L73:
	;
	v284 = F___pthread_mutex_lock(m, v87)
	mBase = m.M
	v363 = v210
	v364 = v269 + v95
	v370 = v212
	goto L43
L74:
	;
	v263 = F__ZN10buf_page_t5flushEP11fil_space_t(m, v92, v210)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L42
	} else {
		goto L84
	}
L75:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 52, 4)))
	if v217 == int32(0) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v222 = v217
	goto L77
L77:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 12, 1))))
	if v237&int32(1) != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v243 = F__ZL23buf_flush_try_neighborsP11fil_space_t9page_id_tP10buf_page_tbmm(m, v210, v164, v92, base.B2i32(v85 == int32(1)), v95, l0)
	mBase = m.M
	v244 = m.ExcPending
	if v244 != 0 {
		goto L42
	} else {
		goto L83
	}
L79:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 32, 4)))
	if v240 != 0 {
		v222 = v240
		goto L77
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	goto L78
L82:
	;
	goto L74
L83:
	;
	v269 = v243
	goto L73
L84:
	;
	if v263 == int32(0) {
		v363 = v210
		v364 = v95
		v370 = v212
		goto L43
	} else {
		goto L85
	}
L85:
	;
	v269 = int32(1)
	goto L73
L86:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 184, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4))) = v292
	goto L88
L87:
	;
	goto L88
L88:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4)))
	if v295 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	goto L92
L90:
	;
	goto L91
L91:
	;
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742580, 0, 4)))
	v311 = v92 + v310
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 4, 4)))
	if v312 != 0 {
		goto L98
	} else {
		goto L99
	}
L92:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8824017), int32(8594867), int32(333))
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	m.ExcPending = 0
	m.G0 = v20
	F__ZSt9terminatev(m)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L42
	} else {
		goto L96
	}
L95:
	;
	goto L21
L96:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L97:
	;
	if v319 != 0 {
		goto L101
	} else {
		goto L102
	}
L98:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312+v310)), 0, 4))) = v314
	v319 = v314
	goto L97
L99:
	;
	goto L100
L100:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742576, 0, 4))) = v317
	v319 = v317
	goto L97
L101:
	;
	v321 = v319 + v310
	goto L103
L102:
	;
	v321 = int32(18742568)
	goto L103
L103:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4))) = v322
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 8))) = int64(0)
	v326 = int32(18742568)
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742568, 0, 4))) = v328 - int32(1)
	v333 = base.AtomicLoad32_16u(m, v92, int32(178))
	v334 = int32(18742564)
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742564, 0, 4)))
	v339 = v333 & int32(7)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if v339 != 0 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v343 = int32(512) << (uint(v339) % 32)
	goto L106
L105:
	;
	v343 = v342
	goto L106
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742564, 0, 4))) = v336 - v343
	v346 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v92, int32(16), 8))), uint64(v346))
	goto L44
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742560, 0, 4))) = v123
	v357 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	v363 = v94
	v364 = v95
	v370 = v101
	goto L43
L108:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L109:
	;
	v425 = v102 - int32(1)
	if v425 == int32(0) {
		v434 = v407
		v435 = v408
		v438 = v421
		goto L33
	} else {
		goto L110
	}
L110:
	;
	if base.Ui32(v408) < base.Ui32(l0) {
		v92 = v419
		v94 = v407
		v95 = v408
		v98 = v421
		v101 = v414
		v102 = v425
		goto L31
	} else {
		goto L111
	}
L111:
	;
	v434 = v407
	v435 = v408
	v438 = v421
	goto L33
L112:
	;
	v451 = base.AtomicRmwSub32(m, v434, int32(92), int32(1))
	goto L114
L113:
	;
	goto L114
L114:
	;
	if v438 == int32(0) {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	if v435 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L116:
	;
	v455 = int32(0)
	v456 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569460), int32(0), 4)))))
	if v456&int32(256) == v455 {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v462 = base.I64_extend_i32_u(v438)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554696, 0, 8))) = v462
	v464 = int32(27554600)
	v466 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554600, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554600, 0, 8))) = v466 + int64(1)
	v471 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554704, 0, 8)))
	if v471 < v462 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554704, 0, 8))) = v462
	goto L120
L119:
	;
	goto L120
L120:
	;
	v475 = int32(27554504)
	v477 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554504, 0, 8)))
	v478 = v477 + v462
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554504, 0, 8))) = v478
	v481 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554512, 0, 8)))
	if v478 <= v481 {
		goto L115
	} else {
		goto L121
	}
L121:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554512, 0, 8))) = v478
	goto L115
L122:
	;
	v500 = int32(0)
	goto L22
L123:
	;
	goto L124
L124:
	;
	v489 = int32(18742060)
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742060, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742060, 0, 4))) = v491 + v435
	v500 = v435
	goto L22
L125:
	;
	v544 = F___pthread_mutex_unlock(m, int32(18742528))
	mBase = m.M
	v546 = int32(0)
	v547 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569460), int32(0), 4)))))
	if v547&int32(2048) == v546 {
		v609 = v500
		goto L1
	} else {
		goto L135
	}
L126:
	;
	v523 = F___private_cond_signal(m, v517, int32(-1))
	mBase = m.M
	goto L125
L127:
	;
	goto L128
L128:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742696, 12, 4)))
	if v524 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v526 = int32(18742704)
	goto L132
L130:
	;
	goto L131
L131:
	;
	goto L125
L132:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742704, 0, 4)))
	v533 = base.AtomicRmwCmpxchg32(m, v526, int32(0), v529, v529+int32(1))
	if v529 != v533 {
		goto L132
	} else {
		goto L134
	}
L133:
	;
	F___wasilibc_futex_wake_wasix(m, v526, int32(2147483647))
	mBase = m.M
	goto L131
L134:
	;
	goto L133
L135:
	;
	v553 = base.I64_extend_i32_u(v500)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554984, 0, 8))) = v553
	v555 = int32(27554888)
	v557 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554888, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554888, 0, 8))) = v557 + int64(1)
	v562 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554992, 0, 8)))
	if v562 < v553 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554992, 0, 8))) = v553
	goto L138
L137:
	;
	goto L138
L138:
	;
	v566 = int32(27554792)
	v568 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554792, 0, 8)))
	v569 = v568 + v553
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554792, 0, 8))) = v569
	v572 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554800, 0, 8)))
	if v569 <= v572 {
		v609 = v500
		goto L1
	} else {
		goto L139
	}
L139:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27554800, 0, 8))) = v569
	v609 = v500
	goto L1
L140:
	;
	return int32(0)
L141:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL28get_check_constraints_recordP3THDP10TABLE_LISTP5TABLEbPK25st_mysql_const_lex_stringS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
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
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int64
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v168 int32
	_ = v168
	v7 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(800)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v15 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(800)
	return v168
L2:
	;
	v168 = l3
	goto L1
L3:
	;
	v16 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = v16
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 2))) = uint16(v16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 8))) = int64(3289944948736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v13 + int32(34)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v26
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 628, 4)))
	if v30 == v16 {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v38 = v28
	v40 = v7
	v41 = v7
	goto L5
L5:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 136, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+v40)), 0, 4)))
	goto L7
L6:
	;
	v141 = int32(1)
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 1))))
	if v142 == v141 {
		goto L35
	} else {
		goto L36
	}
L7:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 48, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32, int32, int32, int32) int32)(m, v47, int32(8609852), int32(3), v51)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	if v102 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L9:
	;
	v107 = int32(m.ExcTag)
	v108 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v13
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 1))))
	if v111 == int32(1) {
		goto L22
	} else {
		goto L23
	}
L10:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 16, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 48, 4)))
	v64 = m.T0[v63].(func(*base.Module, int32, int32, int32, int32) int32)(m, v57, v58, v59, v61)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
	v72 = base.B2i32(v70 == int32(3))
	if v70 == int32(3) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v73 = int32(8562615)
	goto L14
L13:
	;
	v73 = int32(8649084)
	goto L14
L14:
	;
	if v70 == int32(3) {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v76 = int32(6)
	goto L17
L16:
	;
	v76 = int32(5)
	goto L17
L17:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 48, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32, int32, int32, int32) int32)(m, v67, v73, v76, v78)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L9
	} else {
		goto L18
	}
L18:
	;
	v83 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v83
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
	F__ZN4Item19print_parenthesisedEP6String15enum_query_type10precedence(m, v85, v13+int32(12), int32(41625), v83)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L9
	} else {
		goto L19
	}
L19:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 20, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 48, 4)))
	v100 = m.T0[v99].(func(*base.Module, int32, int32, int32, int32) int32)(m, v93, v94, v95, v97)
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L9
	} else {
		goto L20
	}
L20:
	;
	v102 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, l2)
	mBase = m.M
	v103 = m.ExcPending
	if v103 != 0 {
		goto L9
	} else {
		goto L21
	}
L21:
	;
	goto L8
L22:
	;
	v114 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 1))) = uint8(v114)
	goto L25
L23:
	;
	goto L24
L24:
	;
	{
		m.ExcTag = uint32(v107)
		m.ExcVals[0] = uint64(v108)
		m.ExcPending = 1
	}
	goto L29
L25:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	F_my_free(m, v116)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L24
L27:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L26
L29:
	;
	return int32(0)
L30:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L31:
	;
	v133 = v41 + int32(1)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 628, 4)))
	if base.Ui32(v133) < base.Ui32(v136) {
		v38 = v134
		v40 = v40 + int32(4)
		v41 = v133
		goto L5
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	goto L6
L34:
	;
	goto L33
L35:
	;
	v145 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 1))) = uint8(v145)
	goto L38
L36:
	;
	goto L37
L37:
	;
	if v102 != 0 {
		v168 = v141
		goto L1
	} else {
		goto L43
	}
L38:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	F_my_free(m, v147)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L37
L40:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L29
	} else {
		goto L42
	}
L41:
	;
	goto L39
L42:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L43:
	;
	goto L2
}
func F__ZL28i_s_fts_deleted_generic_fillP3THDP10TABLE_LISTm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v65 int64
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int64
	_ = v103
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
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v150 int32
	_ = v150
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27746558, 0, 1))))
	if v16 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(48)
	return v150
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v19
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682909), v12)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v28 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v28
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27746600, 0, 8)))
	v36 = F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket(m, v31, v28, v28, l0, v12+int32(4))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L5
	} else {
		goto L7
	}
L5:
	;
	return int32(0)
L6:
	;
	v150 = v4
	goto L1
L7:
	;
	if v36 == int32(0) {
		v150 = v4
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(36))), 0, 4)))
	if v42&int32(8454144) != int32(65536) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v50 = base.AtomicRmwSub32(m, v36, int32(352), int32(1))
	F__Z11mdl_releaseP3THDP10MDL_ticket(m, l0, v47)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L5
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v53 = F__Z18fts_doc_ids_createv(m)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L5
	} else {
		goto L13
	}
L12:
	;
	v150 = v4
	goto L1
L13:
	;
	v55 = F__Z10trx_createv(m)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 1428, 4))) = int32(8782206)
	if l2 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v61 = int32(8790340)
	goto L17
L16:
	;
	v61 = int32(8790375)
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(1)
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = v36
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = v65
	v70 = F__Z23fts_table_fetch_doc_idsP5trx_tP11fts_table_tP13fts_doc_ids_t(m, v55, v12+int32(8), v53)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L5
	} else {
		goto L18
	}
L18:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
	v75 = base.AtomicRmwSub32(m, v36, int32(352), int32(1))
	F__Z11mdl_releaseP3THDP10MDL_ticket(m, l0, v72)
	mBase = m.M
	v77 = m.ExcPending
	if v77 != 0 {
		goto L5
	} else {
		goto L19
	}
L19:
	;
	F__ZN5trx_t4freeEv(m, v55)
	mBase = m.M
	v79 = m.ExcPending
	if v79 != 0 {
		goto L5
	} else {
		goto L20
	}
L20:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80+int32(8))), 0, 4)))
	if v83 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 8, 4)))
	if v131 == int32(0) {
		v150 = v124
		goto L1
	} else {
		goto L33
	}
L22:
	;
	v124 = int32(0)
	goto L21
L23:
	;
	goto L24
L24:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 116, 4)))
	v90 = v80
	v91 = int32(0)
	goto L26
L25:
	;
	v124 = int32(1)
	goto L21
L26:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16, 4)))
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v100*v91)), 0, 8)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 72, 4)))
	v107 = m.T0[v106].(func(*base.Module, int32, int64, int32) int32)(m, v98, v103, int32(1))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L5
	} else {
		goto L28
	}
L27:
	;
	v124 = int32(0)
	goto L21
L28:
	;
	if v107 != 0 {
		v124 = v107
		goto L21
	} else {
		goto L29
	}
L29:
	;
	v109 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v14)
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L5
	} else {
		goto L30
	}
L30:
	;
	if v109 != 0 {
		goto L25
	} else {
		goto L31
	}
L31:
	;
	v112 = v91 + int32(1)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113+int32(8))), 0, 4)))
	if base.Ui32(v112) < base.Ui32(v116) {
		v90 = v113
		v91 = v112
		goto L26
	} else {
		goto L32
	}
L32:
	;
	goto L27
L33:
	;
	v134 = v131
	goto L34
L34:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v130, v134)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L5
	} else {
		goto L36
	}
L35:
	;
	v150 = v124
	goto L1
L36:
	;
	if v143 != 0 {
		v134 = v143
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
}
func F__ZL28page_cur_directory_corruptedRK11buf_block_tRK12dict_index_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int64
	_ = v52
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	v5 = m.G0
	v7 = v5 - int32(144)
	m.G0 = v7
	base.MemoryFill(m, v7, int32(0), int32(140))
	v12 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v7)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 140, 4))) = int32(8922444)
		v18 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v12, v7+int32(140))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			v51 = int32(m.ExcTag)
			v52 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			F__ZN2ib5errorD2Ev(m, v12)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
			} else {
				{
					m.ExcTag = uint32(v51)
					m.ExcVals[0] = uint64(v52)
					m.ExcPending = 1
				}
			}
			return
		} else {
			v20 = F__ZN2ib6loggerlsI9page_id_tEERS0_RKT_(m, v18, l0)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				v51 = int32(m.ExcTag)
				v52 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v7
				F__ZN2ib5errorD2Ev(m, v12)
				mBase = m.M
				v56 = m.ExcPending
				if v56 != 0 {
				} else {
					{
						m.ExcTag = uint32(v51)
						m.ExcVals[0] = uint64(v52)
						m.ExcPending = 1
					}
				}
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 140, 4))) = int32(8917587)
				v26 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v20, v7+int32(140))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					v51 = int32(m.ExcTag)
					v52 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v7
					F__ZN2ib5errorD2Ev(m, v12)
					mBase = m.M
					v56 = m.ExcPending
					if v56 != 0 {
					} else {
						{
							m.ExcTag = uint32(v51)
							m.ExcVals[0] = uint64(v52)
							m.ExcPending = 1
						}
					}
					return
				} else {
					v30 = F__ZN2ib6loggerlsI9id_name_tEERS0_RKT_(m, v26, l1+int32(12))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						v51 = int32(m.ExcTag)
						v52 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v7
						F__ZN2ib5errorD2Ev(m, v12)
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
						} else {
							{
								m.ExcTag = uint32(v51)
								m.ExcVals[0] = uint64(v52)
								m.ExcPending = 1
							}
						}
						return
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 140, 4))) = int32(8924473)
						v36 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v30, v7+int32(140))
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							v51 = int32(m.ExcTag)
							v52 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v7
							F__ZN2ib5errorD2Ev(m, v12)
							mBase = m.M
							v56 = m.ExcPending
							if v56 != 0 {
							} else {
								{
									m.ExcTag = uint32(v51)
									m.ExcVals[0] = uint64(v52)
									m.ExcPending = 1
								}
							}
							return
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
							v41 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v36, v38+int32(12))
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								v51 = int32(m.ExcTag)
								v52 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v7
								F__ZN2ib5errorD2Ev(m, v12)
								mBase = m.M
								v56 = m.ExcPending
								if v56 != 0 {
								} else {
									{
										m.ExcTag = uint32(v51)
										m.ExcVals[0] = uint64(v52)
										m.ExcPending = 1
									}
								}
								return
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 140, 4))) = int32(8672508)
								v47 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v41, v7+int32(140))
								mBase = m.M
								v48 = m.ExcPending
								if v48 != 0 {
									v51 = int32(m.ExcTag)
									v52 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v7
									F__ZN2ib5errorD2Ev(m, v12)
									mBase = m.M
									v56 = m.ExcPending
									if v56 != 0 {
									} else {
										{
											m.ExcTag = uint32(v51)
											m.ExcVals[0] = uint64(v52)
											m.ExcPending = 1
										}
									}
									return
								} else {
									F__ZN2ib5errorD2Ev(m, v12)
									mBase = m.M
									v59 = m.ExcPending
									if v59 != 0 {
										return
									} else {
										m.G0 = v7 + int32(144)
										return
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL28prepare_inplace_drop_virtualP18Alter_inplace_infoPK5TABLE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v67 int32
	_ = v67
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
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
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v362 int32
	_ = v362
	var v392 int32
	_ = v392
	v3 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v3
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v27 = v21
	v28 = v3
	v29 = int32(4)
	v30 = v22
	goto L4
L2:
	;
	v67 = v3
	goto L3
L3:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+int32(24))), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77+int32(36))), 0, 4)))
	v84 = v83 + v67
	if base.Ui32(v80) < base.Ui32(v84) {
		goto L12
	} else {
		goto L13
	}
L4:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 99, 1))))
	if v38&int32(4) == int32(0) {
		v53 = v27
		v54 = v28
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v67 = v54 << (uint(int32(5)) % 32)
	goto L3
L6:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v53)), 0, 4)))
	if v59 != 0 {
		v27 = v53
		v28 = v54
		v29 = v29 + int32(4)
		v30 = v59
		goto L4
	} else {
		goto L10
	}
L7:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 124, 4)))
	if v43 == int32(0) {
		v53 = v27
		v54 = v28
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
	if v46 == int32(1) {
		v53 = v27
		v54 = v28
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v50 = v28 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4))) = v50
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v53 = v52
	v54 = v50
	goto L6
L10:
	;
	goto L5
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4))) = v107
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 8, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(24))), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110+int32(36))), 0, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	v119 = v117 << (uint(int32(2)) % 32)
	v123 = (v119 + int32(4)) & int32(-8)
	v124 = v116 + v123
	if base.Ui32(v113) < base.Ui32(v124) {
		goto L19
	} else {
		goto L20
	}
L12:
	;
	v87 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v76, v67)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v97 = v77
	v98 = v84
	v99 = v83
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(36))), 0, 4))) = v98
	v107 = v97 + v99
	goto L11
L15:
	;
	return int32(0)
L16:
	;
	if v87 == int32(0) {
		v107 = int32(0)
		goto L11
	} else {
		goto L17
	}
L17:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+int32(36))), 0, 4)))
	v97 = v87
	v98 = v95 + v67
	v99 = v95
	goto L14
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v145
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4)))
	if v148 != 0 {
		goto L25
	} else {
		goto L26
	}
L19:
	;
	v127 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v109, v119)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L15
	} else {
		goto L22
	}
L20:
	;
	v135 = v110
	v136 = v124
	v137 = v116
	goto L21
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135+int32(36))), 0, 4))) = v136
	v145 = v135 + v137
	goto L18
L22:
	;
	if v127 == int32(0) {
		v145 = int32(0)
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127+int32(36))), 0, 4)))
	v135 = v127
	v136 = v133 + v123
	v137 = v133
	goto L21
L24:
	;
	m.G0 = v17 + int32(16)
	return v392
L25:
	;
	v149 = int32(0)
	v154 = v148
	v155 = int32(4)
	v156 = v147
	v157 = v149
	v160 = v149
	goto L28
L26:
	;
	goto L27
L27:
	;
	v392 = int32(0)
	goto L24
L28:
	;
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 99, 1))))
	if v166&int32(4) == int32(0) {
		v350 = v156
		v351 = v160
		goto L30
	} else {
		goto L31
	}
L29:
	;
	goto L27
L30:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+v155)), 0, 4)))
	if v362 != 0 {
		v154 = v362
		v155 = v155 + int32(4)
		v156 = v350
		v157 = v157 + int32(1)
		v160 = v351
		goto L28
	} else {
		goto L68
	}
L31:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 124, 4)))
	if v171 == int32(0) {
		v350 = v156
		v351 = v160
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	if v174 == int32(1) {
		v350 = v156
		v351 = v160
		goto L30
	} else {
		goto L33
	}
L33:
	;
	v179 = F__Z33get_innobase_type_from_mysql_typePjPK5Field(m, v17+int32(12), v154)
	mBase = m.M
	v180 = m.ExcPending
	if v180 != 0 {
		goto L15
	} else {
		goto L34
	}
L34:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 152, 4)))
	v183 = m.T0[v182].(func(*base.Module, int32) int32)(m, v154)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L15
	} else {
		goto L35
	}
L35:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 240, 4)))
	v187 = m.T0[v186].(func(*base.Module, int32) int32)(m, v154)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L15
	} else {
		goto L36
	}
L36:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 12, 4)))
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 8, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 208, 4)))
	v193 = m.T0[v192].(func(*base.Module, int32) int32)(m, v154)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L15
	} else {
		goto L37
	}
L37:
	;
	if base.Ui32(v179) < base.Ui32(int32(6)) {
		goto L39
	} else {
		goto L40
	}
L38:
	;
	v219 = v187 | v189
	if v190 != 0 {
		goto L45
	} else {
		goto L46
	}
L39:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 444, 4)))
	v204 = m.T0[v203].(func(*base.Module, int32) int32)(m, v154)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L15
	} else {
		goto L42
	}
L40:
	;
	if base.Ui32(v179-int32(12)) <= base.Ui32(int32(1)) {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v218 = int32(0)
	goto L38
L42:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	if base.Ui32(v206) < base.Ui32(int32(32768)) {
		v218 = v206
		goto L38
	} else {
		goto L43
	}
L43:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v209
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = int32(8797696)
	F_my_error(m, int32(1167), int32(0), v17)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L15
	} else {
		goto L44
	}
L44:
	;
	v392 = int32(1)
	goto L24
L45:
	;
	v222 = v219
	goto L47
L46:
	;
	v222 = v219 | int32(256)
	goto L47
L47:
	;
	if v193 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v225 = v222 | int32(1024)
	goto L50
L49:
	;
	v225 = v222
	goto L50
L50:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 240, 4)))
	v228 = m.T0[v227].(func(*base.Module, int32) int32)(m, v154)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L15
	} else {
		goto L51
	}
L51:
	;
	if v228 == int32(15) {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 148, 4)))
	if v234 == int32(2) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	v240 = v225
	v241 = v183
	goto L54
L54:
	;
	v243 = v160 << (uint(int32(5)) % 32)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243+v244)), 0, 4))) = v240 | v218<<(uint(int32(16))%32)
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v251 = v250 + v243
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 0, 4))) = v252 | int32(8192)
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256+v243)), 4, 1))) = uint8(v179)
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v260 = v259 + v243
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4))) = v261&int32(-16776961) | v241<<(uint(int32(8))%32)&int32(16776960)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v271 = v270 + v243
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 4)))
	v275 = int32(1023)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 8, 4))) = v272&int32(-1024) | v157&v275
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279+v160<<(uint(int32(2))%32))), 0, 4))) = v283
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	v286 = int32(0)
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 44, 4)))
	v294 = int32(base.Ui32(v290)>>(uint(int32(10))%32)) & v275
	if v294 == v286 {
		v318 = v286
		goto L59
	} else {
		goto L60
	}
L55:
	;
	v237 = v225 | int32(4096)
	goto L57
L56:
	;
	v237 = v225
	goto L57
L57:
	;
	v240 = v237
	v241 = v183 - v234
	goto L54
L58:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v336 = v335 + v243
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 24, 4)))
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 24, 4))) = v337&int32(-1047553) | v340&int32(1047552)
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v350 = v347
	v351 = v160 + int32(1)
	goto L30
L59:
	;
	if v318 != v294 {
		goto L65
	} else {
		goto L66
	}
L60:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 56, 4)))
	v302 = v286
	v303 = v297 + int32(8)
	goto L61
L61:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	if v157 == v306&int32(1023) {
		v318 = v302
		goto L59
	} else {
		goto L63
	}
L62:
	;
	v334 = int32(0)
	goto L58
L63:
	;
	v313 = v302 + int32(1)
	if v294 != v313 {
		v302 = v313
		v303 = v303 + int32(32)
		goto L61
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 56, 4)))
	v327 = v323 + v318<<(uint(int32(5))%32)
	goto L67
L66:
	;
	v327 = v286
	goto L67
L67:
	;
	v334 = v327
	goto L58
L68:
	;
	goto L29
}
func F__ZL28table_after_join_selectivityP4JOINjP13st_join_tableyPd(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) float64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 float64
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 float64
	_ = v44
	var v46 int32
	_ = v46
	var v50 int64
	_ = v50
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int64
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 float64
	_ = v76
	var v77 int64
	_ = v77
	var v79 int64
	_ = v79
	var v82 float64
	_ = v82
	var v85 float64
	_ = v85
	var v88 float64
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v107 float64
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int64
	_ = v137
	var v138 int64
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int64
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int64
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int64
	_ = v177
	var v178 int32
	_ = v178
	var v179 int64
	_ = v179
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v226 float64
	_ = v226
	var v231 float64
	_ = v231
	var v237 float64
	_ = v237
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v273 float64
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v298 float64
	_ = v298
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 float64
	_ = v331
	var v353 int32
	_ = v353
	var v359 int64
	_ = v359
	var v366 int32
	_ = v366
	var v375 int32
	_ = v375
	var v400 int32
	_ = v400
	var v402 int64
	_ = v402
	var v406 float64
	_ = v406
	var v411 float64
	_ = v411
	var v417 int32
	_ = v417
	var v427 float64
	_ = v427
	var v451 int32
	_ = v451
	var v460 float64
	_ = v460
	var v482 float64
	_ = v482
	var v483 float64
	_ = v483
	var v484 float64
	_ = v484
	var v486 float64
	_ = v486
	var v496 int32
	_ = v496
	var v501 int32
	_ = v501
	var v507 float64
	_ = v507
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v531 int64
	_ = v531
	var v535 int32
	_ = v535
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v563 float64
	_ = v563
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int64
	_ = v572
	var v573 int32
	_ = v573
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int64
	_ = v627
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int64
	_ = v668
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v700 int32
	_ = v700
	var v713 int32
	_ = v713
	var v716 int32
	_ = v716
	var v717 int32
	_ = v717
	var v722 int32
	_ = v722
	var v724 int32
	_ = v724
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v769 int32
	_ = v769
	var v776 int32
	_ = v776
	var v783 int32
	_ = v783
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v842 int32
	_ = v842
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v846 int32
	_ = v846
	var v847 int32
	_ = v847
	var v848 int32
	_ = v848
	var v851 int32
	_ = v851
	var v852 int32
	_ = v852
	var v853 int32
	_ = v853
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v856 int32
	_ = v856
	var v857 int32
	_ = v857
	var v860 int32
	_ = v860
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v877 int32
	_ = v877
	var v897 int32
	_ = v897
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v912 int32
	_ = v912
	var v913 int32
	_ = v913
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v937 int32
	_ = v937
	var v959 int32
	_ = v959
	var v960 int32
	_ = v960
	var v995 int32
	_ = v995
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1000 int32
	_ = v1000
	var v1001 int32
	_ = v1001
	var v1010 int32
	_ = v1010
	var v1011 int32
	_ = v1011
	var v1013 float64
	_ = v1013
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1041 int64
	_ = v1041
	var v1045 int32
	_ = v1045
	var v1046 int32
	_ = v1046
	var v1047 int32
	_ = v1047
	var v1050 int64
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1055 int64
	_ = v1055
	var v1057 int64
	_ = v1057
	var v1062 float64
	_ = v1062
	var v1063 int32
	_ = v1063
	var v1064 int64
	_ = v1064
	var v1066 float64
	_ = v1066
	var v1068 float64
	_ = v1068
	var v1071 float64
	_ = v1071
	var v1074 float64
	_ = v1074
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1102 float64
	_ = v1102
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1116 int32
	_ = v1116
	var v1126 int32
	_ = v1126
	var v1130 int32
	_ = v1130
	var v1132 float64
	_ = v1132
	var v1143 float64
	_ = v1143
	var v1146 float64
	_ = v1146
	var v1147 float64
	_ = v1147
	var v1154 int32
	_ = v1154
	var v1164 int32
	_ = v1164
	var v1168 int32
	_ = v1168
	var v1170 float64
	_ = v1170
	var v1180 float64
	_ = v1180
	var v1184 int32
	_ = v1184
	v6 = int32(0)
	v31 = m.G0
	v33 = v31 + int32(-64)
	m.G0 = v33
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v38 = v35 + l1*int32(296)
	v39 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 8)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 80, 4)))
	if v40 == v6 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1154)), 0, 8))) = v1170
	if v1164 != v1168 {
		goto L188
	} else {
		goto L189
	}
L2:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
	if v517 == int32(0) {
		v1116 = l4
		v1126 = v501
		v1130 = v33
		v1132 = v507
		goto L88
	} else {
		goto L89
	}
L3:
	;
	v496 = v6
	v501 = v33
	v507 = v39
	goto L2
L4:
	;
	goto L5
L5:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v44 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 424, 8)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
	if v46 == int32(64) {
		v88 = v44
		v89 = int32(0)
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 336, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	if v91 != v43 {
		v298 = v88
		v299 = v6
		v304 = v33
		goto L16
	} else {
		goto L17
	}
L7:
	;
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 400, 8)))
	if int64(base.Ui64(v50)>>(uint(base.I64_extend_i32_u(v46))%64))&int64(1) == int64(0) {
		v88 = v44
		v89 = int32(0)
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 408, 4)))
	v58 = int32(7)
	v60 = v57 + v46<<(uint(v58)%32)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 532, 4)))
	if v61 == v58 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v76 = float64(1)
	v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 8)))
	v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 392, 8)))
	v82 = base.F64_div(v44, base.F64_div(base.F64_convert_i64_u(v77), base.F64_convert_i64_u(v79)))
	if base.F64_gt(v82, v76) != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 8, 8)))
	if v65 == int64(0) {
		v88 = v44
		v89 = int32(0)
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 412, 4)))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v46<<(uint(int32(2))%32))), 0, 1))))
	if v72&int32(1) != 0 {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v88 = v44
	v89 = int32(0)
	goto L6
L13:
	;
	v85 = v76
	goto L15
L14:
	;
	v85 = v82
	goto L15
L15:
	;
	v88 = v85
	v89 = int32(1)
	goto L6
L16:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 116, 4)))
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 4)))
	if v321 != 0 {
		goto L67
	} else {
		goto L68
	}
L17:
	;
	v95 = base.B2i32(v46 != int32(64))
	v104 = int32(0)
	v107 = v88
	v108 = v6
	v113 = v33
	v121 = int32(32)
	v124 = v40
	v125 = v6
	goto L18
L18:
	;
	v129 = v104 + v40
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129+int32(16))), 0, 4)))
	if v132 != v46 {
		v298 = v107
		v299 = v108
		v304 = v113
		goto L16
	} else {
		goto L20
	}
L19:
	;
	v298 = v273
	v299 = v274
	v304 = v277
	goto L16
L20:
	;
	v134 = v104 + v40
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(8))), 0, 8)))
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 440, 8)))
	if v137&(v138|l3) != int64(0) {
		v273 = v107
		v274 = v108
		v277 = v113
		v281 = v121
		v282 = v124
		v283 = v125
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v284 = int32(56)
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+v284)), 0, 4)))
	if v288 == v43 {
		v104 = v104 + v284
		v107 = v273
		v108 = v274
		v113 = v277
		v121 = v281
		v124 = v282
		v125 = v283
		goto L18
	} else {
		goto L66
	}
L22:
	;
	v144 = v134 + int32(4)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 236, 4)))
	v148 = m.T0[v147].(func(*base.Module, int32) int64)(m, v145)
	mBase = m.M
	v151 = m.ExcPending
	if v151 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	return float64(0)
L24:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 4)))
	if v152 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 664, 4)))
	v154 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 88, 8)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 668, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 600, 4)))
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 16, 8)))
	if (v154|v157^int64(-1))&v148&int64(-4611686018427387905) != int64(0) {
		v273 = v107
		v274 = v108
		v277 = v113
		v281 = v121
		v282 = v124
		v283 = v125
		goto L21
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v167 = v134 + int32(20)
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	if v95 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L27
L29:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	if base.Ui32(v194) <= base.Ui32(v197) {
		v273 = v107
		v274 = v194
		v277 = v113
		v281 = v121
		v282 = v124
		v283 = v196
		goto L21
	} else {
		goto L37
	}
L30:
	;
	v194 = v108 + base.B2i32(v108 == v168)
	v196 = v125
	goto L29
L31:
	;
	goto L32
L32:
	;
	if v108 != v168 {
		v194 = v108
		v196 = v125
		goto L29
	} else {
		goto L33
	}
L33:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 236, 4)))
	v177 = m.T0[v176].(func(*base.Module, int32) int64)(m, v174)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L23
	} else {
		goto L34
	}
L34:
	;
	v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 120, 8)))
	if v177&(v179^int64(-1)) != int64(0) {
		v194 = v108
		v196 = v125
		goto L29
	} else {
		goto L35
	}
L35:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134+int32(24))), 0, 4)))
	if v187&v125 != 0 {
		v194 = v108
		v196 = v125
		goto L29
	} else {
		goto L36
	}
L36:
	;
	v194 = v108 + int32(1)
	v196 = v187&int32(-5) | v125
	goto L29
L37:
	;
	if v89 != 0 {
		v237 = v107
		goto L38
	} else {
		goto L39
	}
L38:
	;
	if base.Ui32(v194) < base.Ui32(int32(2)) {
		goto L48
	} else {
		goto L49
	}
L39:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 0, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 284, 4)))
	v202 = m.T0[v201].(func(*base.Module, int32) int32)(m, v199)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L23
	} else {
		goto L40
	}
L40:
	;
	if v202 == int32(0) {
		v237 = v107
		goto L38
	} else {
		goto L41
	}
L41:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 116, 4)))
	if v95 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v221<<(uint(int32(2))%32))), 0, 4)))
	v226 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 104, 8)))
	if base.F64_gt(v226, float64(0)) == int32(0) {
		v237 = v107
		goto L38
	} else {
		goto L46
	}
L43:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 4)))
	v221 = v209
	goto L42
L44:
	;
	goto L45
L45:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 112, 4)))
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210+v46*int32(120))), 72, 4)))
	v218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212+v194*int32(28)-int32(6))), 0, 2))))
	v221 = v218 - int32(1)
	goto L42
L46:
	;
	v231 = base.F64_div(v107, v226)
	if base.F64_gt(v231, float64(1)) == int32(0) {
		v237 = v231
		goto L38
	} else {
		goto L47
	}
L47:
	;
	v237 = float64(1)
	goto L38
L48:
	;
	v273 = v237
	v274 = int32(1)
	v277 = v113
	v281 = v121
	v282 = v124
	v283 = v196
	goto L21
L49:
	;
	goto L50
L50:
	;
	v244 = v194 - int32(2)
	if base.Ui32(v121) <= base.Ui32(v244) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v248 = v121 << (uint(int32(1)) % 32)
	if base.Ui32(v194) < base.Ui32(v248) {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	v262 = v113
	v265 = v121
	goto L53
L53:
	;
	v271 = base.I32_div_s(v134-v124, int32(56))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+v244<<(uint(int32(1))%32))), 0, 2))) = uint16(v271)
	v273 = v237
	v274 = v194
	v277 = v262
	v281 = v265
	v282 = v129
	v283 = v196
	goto L21
L54:
	;
	v250 = v248
	goto L56
L55:
	;
	v250 = v194
	goto L56
L56:
	;
	v254 = F_my_malloc(m, v250<<(uint(int32(1))%32), int32(0))
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L23
	} else {
		goto L57
	}
L57:
	;
	if v254 == int32(0) {
		v1154 = l4
		v1164 = v113
		v1168 = v33
		v1170 = v39
		v1180 = float64(1)
		goto L1
	} else {
		goto L58
	}
L58:
	;
	if v248 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	base.MemoryCopy(m, v254, v113, v248)
	goto L61
L60:
	;
	goto L61
L61:
	;
	if v113 != v33 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	F_my_free(m, v113)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L23
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v262 = v254
	v265 = v250
	goto L53
L65:
	;
	goto L64
L66:
	;
	goto L19
L67:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v328 = v320
	v329 = v321
	v331 = v298
	goto L70
L68:
	;
	v460 = v298
	goto L69
L69:
	;
	v482 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 8)))
	v483 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 8)))
	v484 = base.F64_mul(v460, v483)
	if base.F64_gt(v484, v482) != 0 {
		goto L85
	} else {
		goto L86
	}
L70:
	;
	v353 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 100, 2))))
	v359 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322+int32(base.Ui32(v353)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if int64(base.Ui64(v359)>>(uint(base.I64_extend_i32_u(v353))%64))&int64(1) == int64(0) {
		v427 = v331
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v460 = v427
	goto L69
L72:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 4, 4)))
	if v451 != 0 {
		v328 = v328 + int32(4)
		v329 = v451
		v331 = v427
		goto L70
	} else {
		goto L84
	}
L73:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 112, 4)))
	if v366 == int32(0) {
		v427 = v331
		goto L72
	} else {
		goto L74
	}
L74:
	;
	if v366 == v329 {
		v427 = v331
		goto L72
	} else {
		goto L75
	}
L75:
	;
	v375 = v366
	goto L76
L76:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 12, 4)))
	if v400 == v43 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	v427 = v331
	goto L72
L78:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 112, 4)))
	if v417 != v329 {
		v375 = v417
		goto L76
	} else {
		goto L83
	}
L79:
	;
	v402 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 440, 8)))
	if v402&l3 != int64(0) {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	v406 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 104, 8)))
	if base.F64_gt(v406, float64(0)) == int32(0) {
		v427 = v331
		goto L72
	} else {
		goto L81
	}
L81:
	;
	v411 = base.F64_div(v331, v406)
	if base.F64_gt(v411, float64(1)) == int32(0) {
		v427 = v411
		goto L72
	} else {
		goto L82
	}
L82:
	;
	v427 = float64(1)
	goto L72
L83:
	;
	goto L77
L84:
	;
	goto L71
L85:
	;
	v486 = v482
	goto L87
L86:
	;
	v486 = v484
	goto L87
L87:
	;
	v496 = v299
	v501 = v304
	v507 = v486
	goto L2
L88:
	;
	v1143 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 8)))
	if base.F64_eq(v1143, float64(0)) != 0 {
		v1154 = v1116
		v1164 = v1126
		v1168 = v1130
		v1170 = v1132
		v1180 = float64(1)
		goto L1
	} else {
		goto L186
	}
L89:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 16, 4)))
	if v520 == int32(0) {
		v1116 = l4
		v1126 = v501
		v1130 = v33
		v1132 = v507
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if v523 == int32(0) {
		v1116 = l4
		v1126 = v501
		v1130 = v33
		v1132 = v507
		goto L88
	} else {
		goto L91
	}
L91:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 8, 4)))
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 4, 4)))
	if v527 == int32(0) {
		v1116 = l4
		v1126 = v501
		v1130 = v33
		v1132 = v507
		goto L88
	} else {
		goto L92
	}
L92:
	;
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v531 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 440, 8)))
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v552 = v527
	v555 = v526
	v563 = float64(1)
	goto L93
L93:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 4)))
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 236, 4)))
	v572 = m.T0[v571].(func(*base.Module, int32) int64)(m, v552)
	mBase = m.M
	v573 = m.ExcPending
	if v573 != 0 {
		goto L23
	} else {
		goto L96
	}
L94:
	;
	v1116 = l4
	v1126 = v501
	v1130 = v33
	v1132 = base.F64_mul(v507, v1102)
	goto L88
L95:
	;
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v555)), 0, 4)))
	v1110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1109)), 4, 4)))
	if v1110 != 0 {
		v552 = v1110
		v555 = v1109
		v563 = v1102
		goto L93
	} else {
		goto L185
	}
L96:
	;
	if v572&v531 == int64(0) {
		v1102 = v563
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v578 = v552 + int32(132)
	v579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 144, 1))))
	if v579 == int32(1) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4)))
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 4, 4)))
	if v583 != 0 {
		v1102 = v563
		goto L95
	} else {
		goto L101
	}
L99:
	;
	v584 = v578
	goto L100
L100:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584)), 0, 4)))
	v586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 4, 4)))
	if v586 == int32(0) {
		v1102 = v563
		goto L95
	} else {
		goto L102
	}
L101:
	;
	v584 = v582
	goto L100
L102:
	;
	if v496 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	v995 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 144, 1))))
	if v995 == int32(1) {
		goto L161
	} else {
		goto L162
	}
L104:
	;
	v593 = v585
	v596 = v586
	goto L107
L105:
	;
	goto L106
L106:
	;
	v633 = v585
	v636 = v586
	goto L112
L107:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 4)))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 396, 4)))
	v623 = m.T0[v622].(func(*base.Module, int32) int32)(m, v596)
	mBase = m.M
	v624 = m.ExcPending
	if v624 != 0 {
		goto L23
	} else {
		goto L109
	}
L109:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 152, 4)))
	v626 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 12, 4)))
	v627 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v626)), 440, 8)))
	if v627 == v531 {
		goto L103
	} else {
		goto L110
	}
L110:
	;
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v593)), 0, 4)))
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629)), 4, 4)))
	if v630 != 0 {
		v593 = v629
		v596 = v630
		goto L107
	} else {
		goto L111
	}
L111:
	;
	v1102 = v563
	goto L95
L112:
	;
	v661 = int32(0)
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 0, 4)))
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 396, 4)))
	v664 = m.T0[v663].(func(*base.Module, int32) int32)(m, v636)
	mBase = m.M
	v665 = m.ExcPending
	if v665 != 0 {
		goto L23
	} else {
		goto L115
	}
L113:
	;
	if v937 == int32(0) {
		v1102 = v563
		goto L95
	} else {
		goto L160
	}
L114:
	;
	if v937 == int32(0) {
		goto L156
	} else {
		goto L157
	}
L115:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v664)), 152, 4)))
	v667 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 12, 4)))
	v668 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 440, 8)))
	if v668 != v531 {
		v937 = v661
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535+l1*int32(296))), 80, 4)))
	if v670 == int32(0) {
		goto L103
	} else {
		goto L117
	}
L117:
	;
	v673 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 100, 2))))
	v674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 16, 4)))
	if v674 == int32(64) {
		goto L120
	} else {
		goto L121
	}
L118:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 4, 4)))
	v841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4)))
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v841)), 396, 4)))
	v843 = m.T0[v842].(func(*base.Module, int32) int32)(m, v840)
	mBase = m.M
	v844 = m.ExcPending
	if v844 != 0 {
		goto L23
	} else {
		goto L136
	}
L119:
	;
	if v783 != v496 {
		v937 = v661
		goto L114
	} else {
		goto L135
	}
L120:
	;
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670)), 20, 4)))
	v678 = base.B2i32(v677 != v673)
	if v496 == int32(1) {
		v783 = v678
		goto L119
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 112, 4)))
	v728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724+v674*int32(120))), 72, 4)))
	v729 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v728)), 22, 2))))
	v730 = int32(1)
	v731 = v729 - v730
	v732 = base.B2i32(v731 != v673)
	if v496 == v730 {
		v783 = v732
		goto L119
	} else {
		goto L129
	}
L123:
	;
	if v677 == v673 {
		v783 = v678
		goto L119
	} else {
		goto L124
	}
L124:
	;
	v688 = int32(1)
	v689 = v501
	v700 = v670
	goto L125
L125:
	;
	v713 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 2))))
	v716 = v700 + v713*int32(56)
	v717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716)), 20, 4)))
	if v717 == v673 {
		v783 = v688
		goto L119
	} else {
		goto L127
	}
L126:
	;
	goto L118
L127:
	;
	v722 = v688 + int32(1)
	if v496 != v722 {
		v688 = v722
		v689 = v689 + int32(2)
		v700 = v716
		goto L125
	} else {
		goto L128
	}
L128:
	;
	goto L126
L129:
	;
	if v731 == v673 {
		v783 = v732
		goto L119
	} else {
		goto L130
	}
L130:
	;
	v744 = int32(1)
	v745 = v728 + int32(50)
	goto L131
L131:
	;
	v769 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 0, 2))))
	if v769-int32(1) == v673 {
		v783 = v744
		goto L119
	} else {
		goto L133
	}
L132:
	;
	goto L118
L133:
	;
	v776 = v744 + int32(1)
	if v496 != v776 {
		v744 = v776
		v745 = v745 + int32(28)
		goto L131
	} else {
		goto L134
	}
L134:
	;
	goto L132
L135:
	;
	goto L118
L136:
	;
	v845 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 0, 4)))
	v846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v845)), 112, 4)))
	v847 = m.T0[v846].(func(*base.Module, int32) int32)(m, v843)
	mBase = m.M
	v848 = m.ExcPending
	if v848 != 0 {
		goto L23
	} else {
		goto L137
	}
L137:
	;
	if v847 == int32(0) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4)))
	v852 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v851)), 396, 4)))
	v853 = m.T0[v852].(func(*base.Module, int32) int32)(m, v840)
	mBase = m.M
	v854 = m.ExcPending
	if v854 != 0 {
		goto L23
	} else {
		goto L141
	}
L139:
	;
	v860 = int32(1)
	goto L140
L140:
	;
	if base.Ui32(v496) < base.Ui32(int32(2)) {
		v937 = v860
		goto L114
	} else {
		goto L143
	}
L141:
	;
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 152, 4)))
	v856 = F__ZN10Item_equal8containsEP5Field(m, v552, v855)
	mBase = m.M
	v857 = m.ExcPending
	if v857 != 0 {
		goto L23
	} else {
		goto L142
	}
L142:
	;
	v860 = v856 ^ int32(1)
	goto L140
L143:
	;
	if v860 == int32(0) {
		v937 = v860
		goto L114
	} else {
		goto L144
	}
L144:
	;
	v871 = int32(2)
	v872 = v501
	v877 = v670
	goto L145
L145:
	;
	v897 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v872)), 0, 2))))
	v900 = v877 + v897*int32(56)
	v901 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 4, 4)))
	v902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 0, 4)))
	v903 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v902)), 396, 4)))
	v904 = m.T0[v903].(func(*base.Module, int32) int32)(m, v901)
	mBase = m.M
	v905 = m.ExcPending
	if v905 != 0 {
		goto L23
	} else {
		goto L147
	}
L146:
	;
	v937 = v921
	goto L114
L147:
	;
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v904)), 0, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906)), 112, 4)))
	v908 = m.T0[v907].(func(*base.Module, int32) int32)(m, v904)
	mBase = m.M
	v909 = m.ExcPending
	if v909 != 0 {
		goto L23
	} else {
		goto L148
	}
L148:
	;
	if v908 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v901)), 0, 4)))
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v912)), 396, 4)))
	v914 = m.T0[v913].(func(*base.Module, int32) int32)(m, v901)
	mBase = m.M
	v915 = m.ExcPending
	if v915 != 0 {
		goto L23
	} else {
		goto L152
	}
L150:
	;
	v921 = int32(1)
	goto L151
L151:
	;
	if base.Ui32(v496) <= base.Ui32(v871) {
		v937 = v921
		goto L114
	} else {
		goto L154
	}
L152:
	;
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v914)), 152, 4)))
	v917 = F__ZN10Item_equal8containsEP5Field(m, v552, v916)
	mBase = m.M
	v918 = m.ExcPending
	if v918 != 0 {
		goto L23
	} else {
		goto L153
	}
L153:
	;
	v921 = v917 ^ int32(1)
	goto L151
L154:
	;
	if v921 != 0 {
		v871 = v871 + int32(1)
		v872 = v872 + int32(2)
		v877 = v900
		goto L145
	} else {
		goto L155
	}
L155:
	;
	goto L146
L156:
	;
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 0, 4)))
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v959)), 4, 4)))
	if v960 != 0 {
		v633 = v959
		v636 = v960
		goto L112
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	goto L113
L159:
	;
	goto L158
L160:
	;
	goto L103
L161:
	;
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 0, 4)))
	v999 = v998
	goto L163
L162:
	;
	v999 = v578
	goto L163
L163:
	;
	v1000 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v999)), 0, 4)))
	v1001 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1000)), 4, 4)))
	if v1001 == int32(0) {
		v1102 = v563
		goto L95
	} else {
		goto L164
	}
L164:
	;
	v1010 = v1001
	v1011 = v1000
	v1013 = float64(1)
	goto L165
L165:
	;
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1010)), 0, 4)))
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1035)), 396, 4)))
	v1037 = m.T0[v1036].(func(*base.Module, int32) int32)(m, v1010)
	mBase = m.M
	v1038 = m.ExcPending
	if v1038 != 0 {
		goto L23
	} else {
		goto L167
	}
L166:
	;
	v1102 = base.F64_mul(v563, v1074)
	goto L95
L167:
	;
	v1039 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1037)), 152, 4)))
	v1040 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1039)), 12, 4)))
	v1041 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 440, 8)))
	if v1041&(v531|l3^int64(-1)) != int64(0) {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	v1045 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1039)), 12, 4)))
	v1046 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 0, 4)))
	v1047 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046)), 252, 4)))
	if v1047 == int32(0) {
		goto L172
	} else {
		goto L173
	}
L169:
	;
	v1074 = v1013
	goto L170
L170:
	;
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1011)), 0, 4)))
	v1077 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1076)), 4, 4)))
	if v1077 != 0 {
		v1010 = v1077
		v1011 = v1076
		v1013 = v1074
		goto L165
	} else {
		goto L184
	}
L171:
	;
	v1063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1039)), 12, 4)))
	v1064 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1063)), 392, 8)))
	v1066 = base.F64_div(v1062, base.F64_convert_i64_u(v1064))
	if base.F64_lt(v1013, v1066) != 0 {
		goto L178
	} else {
		goto L179
	}
L172:
	;
	v1050 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 392, 8)))
	v1062 = base.F64_convert_i64_u(v1050)
	goto L171
L173:
	;
	goto L174
L174:
	;
	v1052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1039)), 116, 4)))
	if v1052 == int32(0) {
		goto L175
	} else {
		goto L176
	}
L175:
	;
	v1055 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1045)), 392, 8)))
	v1062 = base.F64_convert_i64_u(v1055)
	goto L171
L176:
	;
	goto L177
L177:
	;
	v1057 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1052)), 24, 8)))
	v1062 = base.F64_div(base.F64_convert_i64_u(v1057), float64(100000))
	goto L171
L178:
	;
	v1068 = v1066
	goto L180
L179:
	;
	v1068 = v1013
	goto L180
L180:
	;
	if base.F64_lt(v1066, float64(1)) != 0 {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v1071 = v1068
	goto L183
L182:
	;
	v1071 = v1013
	goto L183
L183:
	;
	v1074 = v1071
	goto L170
L184:
	;
	goto L166
L185:
	;
	goto L94
L186:
	;
	v1146 = float64(1)
	v1147 = base.F64_div(v1132, v1143)
	if base.F64_gt(v1147, v1146) != 0 {
		v1154 = v1116
		v1164 = v1126
		v1168 = v1130
		v1170 = v1132
		v1180 = v1146
		goto L1
	} else {
		goto L187
	}
L187:
	;
	v1154 = v1116
	v1164 = v1126
	v1168 = v1130
	v1170 = v1132
	v1180 = v1147
	goto L1
L188:
	;
	F_my_free(m, v1164)
	mBase = m.M
	v1184 = m.ExcPending
	if v1184 != 0 {
		goto L23
	} else {
		goto L191
	}
L189:
	;
	goto L190
L190:
	;
	m.G0 = v1168 - int32(-64)
	return v1180
L191:
	;
	goto L190
}
func F__ZL28xarecover_complete_and_countPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int64
	_ = v95
	var v97 int32
	_ = v97
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int64
	_ = v117
	var v118 int64
	_ = v118
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int64
	_ = v149
	var v153 int32
	_ = v153
	var v159 int32
	_ = v159
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v200 int64
	_ = v200
	var v204 int32
	_ = v204
	v12 = m.G0
	v14 = v12 - int32(448)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l0
	v23 = int32(0)
	v25 = int32(-256)
	goto L1
L1:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(27460512))), 0, 4)))
	if v31 == int32(0) {
		v170 = v23
		goto L4
	} else {
		goto L5
	}
L2:
	;
	F__Z18plugin_unlock_listP3THDPP13st_plugin_intm(m, v14+int32(48), v179)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L33
	} else {
		goto L42
	}
L3:
	;
	goto L2
L4:
	;
	v176 = v25 + int32(4)
	if v176 != 0 {
		v23 = v170
		v25 = v176
		goto L1
	} else {
		goto L41
	}
L5:
	;
	v43 = m.G0
	v45 = v43 - int32(16)
	m.G0 = v45
	v48 = F___pthread_mutex_lock(m, int32(27478212))
	mBase = m.M
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4))) = v49 + int32(1)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 24, 4)))
	if v53&int32(8) != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(48)+v23<<(uint(int32(2))%32))), 0, 4))) = v66
	if v66 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(47))), 0, 1))) = uint8(v67)
	v70 = F___pthread_mutex_unlock(m, int32(27478212))
	mBase = m.M
	m.G0 = v45 + int32(16)
	goto L6
L8:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	if v56 != 0 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	goto L10
L10:
	;
	v66 = int32(0)
	v67 = base.B2i32(v53 == int32(8))
	goto L7
L11:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 28, 4))) = v57 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4))) = v31
	goto L13
L12:
	;
	goto L13
L13:
	;
	v66 = v31
	v67 = int32(0)
	goto L7
L14:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 47, 1))))
	if v77 == int32(0) {
		v170 = v23
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(36))), 0, 4)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 44, 4)))
	if v83 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v179 = v23
	goto L3
L18:
	;
	v170 = v23 + int32(1)
	goto L4
L19:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v90 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 444, 4))) = v90
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 32, 4)))
	if v92 == v90 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v109 = int32(48)
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 1))))
	if v110 != 0 {
		v124 = v109
		goto L25
	} else {
		goto L26
	}
L21:
	;
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 328, 8))) = v95
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 324, 4))) = v97
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 316, 8))) = int64(7235411361152596301)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 312, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 304, 8))) = int64(85899345921)
	goto L20
L22:
	;
	goto L23
L23:
	;
	base.MemoryCopy(m, v14+int32(304), v92, int32(140))
	goto L20
L24:
	;
	v134 = m.T0[v129].(func(*base.Module, int32) int32)(m, v14+int32(304))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L33
	} else {
		goto L34
	}
L25:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124+v82)), 0, 4)))
	v129 = v128
	goto L24
L26:
	;
	if v88 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 56, 4)))
	if v122 != 0 {
		v129 = v122
		goto L24
	} else {
		goto L32
	}
L28:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4)))
	if base.Ui32(v113) < base.Ui32(v114) {
		v124 = v109
		goto L25
	} else {
		goto L29
	}
L29:
	;
	if base.Ui32(v114) < base.Ui32(v113) {
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 24, 8)))
	v118 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 8)))
	if base.Ui64(v117) < base.Ui64(v118) {
		v124 = v109
		goto L25
	} else {
		goto L31
	}
L31:
	;
	goto L27
L32:
	;
	v124 = int32(52)
	goto L25
L33:
	;
	return int32(0)
L34:
	;
	if v134&int32(255) != 0 {
		goto L18
	} else {
		goto L35
	}
L35:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 8, 4))) = v140 - int32(1)
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403360, 0, 4)))
	if base.Ui32(v145) < base.Ui32(int32(3)) {
		goto L18
	} else {
		goto L36
	}
L36:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 12, 1))))
	v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8))) = v149
	if v148 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v153 = int32(8670082)
	goto L39
L38:
	;
	v153 = int32(8583292)
	goto L39
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v153
	F__Z21sql_print_informationPKcz(m, int32(8426288), v14+int32(16))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L33
	} else {
		goto L40
	}
L40:
	;
	goto L18
L41:
	;
	v179 = v170
	goto L3
L42:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v189 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	m.G0 = v14 + int32(448)
	return int32(0)
L44:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v192 + int32(1)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403360, 0, 4)))
	if base.Ui32(v197) < base.Ui32(int32(3)) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v200 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 8))) = v200
	F__Z17sql_print_warningPKcz(m, int32(8426317), v14)
	mBase = m.M
	v204 = m.ExcPending
	if v204 != 0 {
		goto L33
	} else {
		goto L46
	}
L46:
	;
	goto L43
}
