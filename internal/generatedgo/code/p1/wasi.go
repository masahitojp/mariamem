package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F___wasi_fd_readdir(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	var v6 int32
	_ = v6
	v6 = m.Wasi_snapshot_preview1.Fd_readdir(m, l0, l1, l2, l3, l4)
	return v6 & int32(65535)
}
func F_wasi_thread_start(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v133 int32
	_ = v133
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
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
	var v166 int32
	_ = v166
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v309 int32
	_ = v309
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v376 int32
	_ = v376
	var v380 int32
	_ = v380
	var v388 int32
	_ = v388
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v504 int32
	_ = v504
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v570 int32
	_ = v570
	var v575 int32
	_ = v575
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v597 int32
	_ = v597
	var v599 int32
	_ = v599
	var v604 int32
	_ = v604
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v632 int32
	_ = v632
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v642 int32
	_ = v642
	var v646 int32
	_ = v646
	var v650 int32
	_ = v650
	var v653 int64
	_ = v653
	v1 = l0
	v3 = int32(0)
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	m.G1 = v11
	base.MemoryInit(m, 2, v11, v3, int32(489))
	goto L1
L1:
	;
	v16 = m.G1
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(4))), 0, 4))) = v19
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v19, int32(20), 4))), uint32(v1))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, v23)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	return
L3:
	;
	v27 = m.G1
	v29 = v27 + int32(4)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v31 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 36, 1))) = uint8(v31)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 60, 4))) = v25
	v34 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 37, 1))) = uint8(v34)
	goto L4
L4:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 4)))
	if v44 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v51 = m.G1
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(4))), 0, 4)))
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 38, 1))))
	if v55&int32(1) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 4))) = v45
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	m.T0[v48].(func(*base.Module, int32))(m, v47)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L2
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	goto L4
L10:
	;
	v329 = base.AtomicRmwCmpxchg32(m, v30, int32(28), int32(2), int32(1))
	v331 = v30 + int32(96)
	F___lock(m, v331)
	mBase = m.M
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 20, 4)))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890984, 0, 4)))
	if v334 != v336 {
		goto L101
	} else {
		goto L102
	}
L11:
	;
	v65 = v3
	goto L12
L12:
	;
	v68 = int32(18891504)
	v71 = F___pthread_rwlock_tryrdlock(m, v68)
	mBase = m.M
	if v71 != int32(10) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L10
L14:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 38, 1))))
	v141 = v139 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 38, 1))) = uint8(v141)
	v144 = int32(0)
	goto L39
L15:
	;
	goto L14
L16:
	;
	v76 = int32(-100)
	goto L17
L17:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 0, 4)))
	if v78 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v91 = F___pthread_rwlock_tryrdlock(m, v68)
	mBase = m.M
	if v91 != int32(10) {
		goto L15
	} else {
		goto L25
	}
L19:
	;
	goto L18
L20:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 4, 4)))
	if v81 != 0 {
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v82 = base.AtomicFence(m)
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 0, 4)))
	if v83 == int32(0) {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 4, 4)))
	if v86 != 0 {
		goto L19
	} else {
		goto L23
	}
L23:
	;
	v87 = base.AtomicFence(m)
	v89 = v76 + int32(2)
	if v89 != 0 {
		v76 = v89
		goto L17
	} else {
		goto L24
	}
L24:
	;
	goto L19
L25:
	;
	goto L26
L26:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 0, 4)))
	v98 = int32(2147483647)
	if v97&v98 != v98 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L15
L28:
	;
	v133 = F___pthread_rwlock_tryrdlock(m, v68)
	mBase = m.M
	if v133 == int32(10) {
		goto L26
	} else {
		goto L38
	}
L29:
	;
	goto L30
L30:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 4, 4)))
	v109 = base.AtomicRmwCmpxchg32(m, v68, int32(4), v105, v105+int32(1))
	if v105 != v109 {
		goto L30
	} else {
		goto L32
	}
L31:
	;
	v111 = int32(-1)
	v113 = base.AtomicRmwCmpxchg32(m, v68, int32(0), v97, v111)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 8, 4)))
	v116 = F___timedwait(m, v68, v111)
	mBase = m.M
	goto L33
L32:
	;
	goto L31
L33:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 4, 4)))
	v124 = base.AtomicRmwCmpxchg32(m, v68, int32(4), v120, v120-int32(1))
	if v120 != v124 {
		goto L33
	} else {
		goto L35
	}
L34:
	;
	if v116 == int32(0) {
		goto L28
	} else {
		goto L36
	}
L35:
	;
	goto L34
L36:
	;
	if v116 != int32(27) {
		goto L15
	} else {
		goto L37
	}
L37:
	;
	goto L28
L38:
	;
	goto L27
L39:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144+int32(18891552))), 0, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 68, 4)))
	v156 = v155 + v144
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v158 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4))) = v158
	if v157 == v158 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v276 = int32(18891504)
	goto L86
L41:
	;
	v273 = v144 + int32(4)
	if v273 != int32(512) {
		v144 = v273
		goto L39
	} else {
		goto L84
	}
L42:
	;
	if v154 == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	if v154 == int32(94) {
		goto L41
	} else {
		goto L44
	}
L44:
	;
	v166 = int32(18891504)
	goto L46
L45:
	;
	m.T0[v154].(func(*base.Module, int32))(m, v157)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L2
	} else {
		goto L58
	}
L46:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 4, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 0, 4)))
	v178 = int32(1)
	v182 = v177 & int32(2147483647)
	if v182 != v178 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	if v189 != 0 {
		goto L55
	} else {
		goto L56
	}
L48:
	;
	v185 = v177 - v178
	goto L50
L49:
	;
	v185 = int32(0)
	goto L50
L50:
	;
	if v182 != int32(2147483647) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v189 = v185
	goto L53
L52:
	;
	v189 = int32(0)
	goto L53
L53:
	;
	v191 = base.AtomicRmwCmpxchg32(m, v166, int32(0), v177, v189)
	if v191 != v177 {
		goto L46
	} else {
		goto L54
	}
L54:
	;
	goto L47
L55:
	;
	goto L45
L56:
	;
	v193 = int32(0)
	if base.B2i32(v176 == v193)&base.B2i32(v193 <= v177) != 0 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	F___wasilibc_futex_wake_wasix(m, v166, v182)
	mBase = m.M
	goto L55
L58:
	;
	v201 = int32(18891504)
	v204 = F___pthread_rwlock_tryrdlock(m, v201)
	mBase = m.M
	if v204 != int32(10) {
		goto L60
	} else {
		goto L61
	}
L59:
	;
	goto L41
L60:
	;
	goto L59
L61:
	;
	v209 = int32(-100)
	goto L62
L62:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 0, 4)))
	if v211 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v224 = F___pthread_rwlock_tryrdlock(m, v201)
	mBase = m.M
	if v224 != int32(10) {
		goto L60
	} else {
		goto L70
	}
L64:
	;
	goto L63
L65:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 4, 4)))
	if v214 != 0 {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	v215 = base.AtomicFence(m)
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 0, 4)))
	if v216 == int32(0) {
		goto L64
	} else {
		goto L67
	}
L67:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 4, 4)))
	if v219 != 0 {
		goto L64
	} else {
		goto L68
	}
L68:
	;
	v220 = base.AtomicFence(m)
	v222 = v209 + int32(2)
	if v222 != 0 {
		v209 = v222
		goto L62
	} else {
		goto L69
	}
L69:
	;
	goto L64
L70:
	;
	goto L71
L71:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 0, 4)))
	v231 = int32(2147483647)
	if v230&v231 != v231 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	goto L60
L73:
	;
	v266 = F___pthread_rwlock_tryrdlock(m, v201)
	mBase = m.M
	if v266 == int32(10) {
		goto L71
	} else {
		goto L83
	}
L74:
	;
	goto L75
L75:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 4, 4)))
	v242 = base.AtomicRmwCmpxchg32(m, v201, int32(4), v238, v238+int32(1))
	if v238 != v242 {
		goto L75
	} else {
		goto L77
	}
L76:
	;
	v244 = int32(-1)
	v246 = base.AtomicRmwCmpxchg32(m, v201, int32(0), v230, v244)
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 8, 4)))
	v249 = F___timedwait(m, v201, v244)
	mBase = m.M
	goto L78
L77:
	;
	goto L76
L78:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 4, 4)))
	v257 = base.AtomicRmwCmpxchg32(m, v201, int32(4), v253, v253-int32(1))
	if v253 != v257 {
		goto L78
	} else {
		goto L80
	}
L79:
	;
	if v249 == int32(0) {
		goto L73
	} else {
		goto L81
	}
L80:
	;
	goto L79
L81:
	;
	if v249 != int32(27) {
		goto L60
	} else {
		goto L82
	}
L82:
	;
	goto L73
L83:
	;
	goto L72
L84:
	;
	goto L40
L85:
	;
	v309 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 38, 1))))
	if v309&int32(1) == int32(0) {
		goto L10
	} else {
		goto L98
	}
L86:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 4, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18891504, 0, 4)))
	v288 = int32(1)
	v292 = v287 & int32(2147483647)
	if v292 != v288 {
		goto L88
	} else {
		goto L89
	}
L87:
	;
	if v299 != 0 {
		goto L95
	} else {
		goto L96
	}
L88:
	;
	v295 = v287 - v288
	goto L90
L89:
	;
	v295 = int32(0)
	goto L90
L90:
	;
	if v292 != int32(2147483647) {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v299 = v295
	goto L93
L92:
	;
	v299 = int32(0)
	goto L93
L93:
	;
	v301 = base.AtomicRmwCmpxchg32(m, v276, int32(0), v287, v299)
	if v301 != v287 {
		goto L86
	} else {
		goto L94
	}
L94:
	;
	goto L87
L95:
	;
	goto L85
L96:
	;
	v303 = int32(0)
	if base.B2i32(v286 == v303)&base.B2i32(v303 <= v287) != 0 {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	F___wasilibc_futex_wake_wasix(m, v276, v292)
	mBase = m.M
	goto L95
L98:
	;
	if base.Ui32(v65) < base.Ui32(int32(3)) {
		v65 = v65 + int32(1)
		goto L12
	} else {
		goto L99
	}
L99:
	;
	goto L13
L100:
	;
	v435 = v30 + int32(28)
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	if v30 != v436 {
		goto L140
	} else {
		goto L141
	}
L101:
	;
	v338 = int32(0)
	v341 = base.AtomicRmwCmpxchg32(m, v338, int32(18890984), v338, v334)
	if v341 == v338 {
		goto L100
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v420 = int32(18892096)
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892096, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892096, 0, 4))) = v422 + int32(1)
	goto L100
L104:
	;
	v344 = v341
	goto L105
L105:
	;
	v352 = int32(18890984)
	v353 = int32(18892100)
	v359 = int32(-100)
	goto L111
L106:
	;
	goto L100
L107:
	;
	v416 = int32(0)
	v419 = base.AtomicRmwCmpxchg32(m, v416, int32(18890984), v416, v334)
	if v419 != 0 {
		v344 = v419
		goto L105
	} else {
		goto L138
	}
L108:
	;
	goto L107
L109:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890984, 0, 4)))
	if v344 == v388 {
		goto L128
	} else {
		goto L129
	}
L110:
	;
	goto L125
L111:
	;
	goto L113
L112:
	;
	goto L110
L113:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892100, 0, 4)))
	if v360 != 0 {
		goto L110
	} else {
		goto L116
	}
L115:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890984, 0, 4)))
	if v361 != v344 {
		goto L108
	} else {
		goto L117
	}
L116:
	;
	goto L115
L117:
	;
	v363 = base.AtomicFence(m)
	goto L118
L118:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892100, 0, 4)))
	if v364 != 0 {
		goto L110
	} else {
		goto L121
	}
L120:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890984, 0, 4)))
	if v365 != v344 {
		goto L108
	} else {
		goto L122
	}
L121:
	;
	goto L120
L122:
	;
	v367 = base.AtomicFence(m)
	v369 = v359 + int32(2)
	if v369 != 0 {
		v359 = v369
		goto L111
	} else {
		goto L123
	}
L123:
	;
	goto L112
L125:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892100, 0, 4)))
	v380 = base.AtomicRmwCmpxchg32(m, v353, int32(0), v376, v376+int32(1))
	if v376 != v380 {
		goto L125
	} else {
		goto L127
	}
L126:
	;
	goto L109
L127:
	;
	goto L126
L128:
	;
	goto L131
L129:
	;
	goto L130
L130:
	;
	goto L134
L131:
	;
	v395 = F___wasilibc_futex_wait_wasix(m, v352, v344, int64(-1))
	mBase = m.M
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890984, 0, 4)))
	if v396 == v344 {
		goto L131
	} else {
		goto L133
	}
L132:
	;
	goto L130
L133:
	;
	goto L132
L134:
	;
	goto L135
L135:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892100, 0, 4)))
	v410 = base.AtomicRmwCmpxchg32(m, v353, int32(0), v406, v406-int32(1))
	if v406 != v410 {
		goto L135
	} else {
		goto L137
	}
L136:
	;
	goto L108
L137:
	;
	goto L136
L138:
	;
	goto L106
L139:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892096, 0, 4)))
	if v627 != 0 {
		goto L199
	} else {
		goto L200
	}
L140:
	;
	v438 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 20, 4))) = v438
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	if v438 <= v441 {
		goto L144
	} else {
		goto L145
	}
L141:
	;
	goto L142
L142:
	;
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892096, 0, 4)))
	if v588 != 0 {
		goto L184
	} else {
		goto L185
	}
L143:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 72, 4)))
	if v458 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L144:
	;
	goto L143
L145:
	;
	goto L146
L146:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	v450 = base.AtomicRmwCmpxchg32(m, v331, int32(0), v446, v446+int32(2147483647))
	if v446 != v450 {
		goto L146
	} else {
		goto L148
	}
L147:
	;
	if v446 == int32(-2147483647) {
		goto L144
	} else {
		goto L149
	}
L148:
	;
	goto L147
L149:
	;
	F___wasilibc_futex_wake_wasix(m, v331, int32(1))
	mBase = m.M
	goto L144
L150:
	;
	v516 = m.G1
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516+int32(4))), 0, 4)))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 104, 4)))
	if v520 != 0 {
		goto L163
	} else {
		goto L164
	}
L151:
	;
	v462 = v30 + int32(72)
	if v458 == v462 {
		goto L150
	} else {
		goto L152
	}
L152:
	;
	v464 = v458
	goto L153
L153:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464-int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 80, 4))) = v464
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 72, 4))) = v476
	v479 = v464 - int32(12)
	goto L155
L154:
	;
	goto L150
L155:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4)))
	v491 = base.AtomicRmwCmpxchg32(m, v479, int32(0), v488, int32(1073741824))
	if v488 != v491 {
		goto L155
	} else {
		goto L157
	}
L156:
	;
	v493 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 80, 4))) = v493
	if base.B2i32(v474 == v493)&base.B2i32(v493 <= v488) == v493 {
		goto L158
	} else {
		goto L159
	}
L157:
	;
	goto L156
L158:
	;
	F___wasilibc_futex_wake_wasix(m, v479, int32(1))
	mBase = m.M
	goto L160
L159:
	;
	goto L160
L160:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4)))
	if v504 == int32(0) {
		goto L150
	} else {
		goto L161
	}
L161:
	;
	if v504 != v462 {
		v464 = v504
		goto L153
	} else {
		goto L162
	}
L162:
	;
	goto L154
L163:
	;
	v521 = v520
	goto L166
L164:
	;
	goto L165
L165:
	;
	v542 = int32(18772164)
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772164, 0, 4)))
	v546 = v544 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772164, 0, 4))) = v546
	if v546 == int32(0) {
		goto L169
	} else {
		goto L170
	}
L166:
	;
	v529 = base.AtomicFence(m)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 72, 4))) = int32(1073741824)
	v532 = base.AtomicFence(m)
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 124, 4)))
	if v533 != 0 {
		v521 = v533
		goto L166
	} else {
		goto L168
	}
L167:
	;
	goto L165
L168:
	;
	goto L167
L169:
	;
	v551 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18772161, 0, 1))) = uint8(v551)
	goto L171
L170:
	;
	goto L171
L171:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v553)), 8, 4))) = v554
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v554)), 4, 4))) = v553
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4))) = v30
	if v329 == int32(3) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 4)))
	if v561 != 0 {
		goto L139
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	v562 = base.AtomicFence(m)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4))) = int32(0)
	v565 = base.AtomicFence(m)
	F___wasilibc_futex_wake_wasix(m, v435, int32(1))
	mBase = m.M
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892096, 0, 4)))
	if v570 != 0 {
		goto L177
	} else {
		goto L178
	}
L175:
	;
	goto L174
L176:
	;
	F___wasi_thread_exit(m)
	mBase = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892096, 0, 4))) = v570 - int32(1)
	goto L176
L178:
	;
	goto L179
L179:
	;
	v575 = base.AtomicFence(m)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890984, 0, 4))) = int32(0)
	v579 = base.AtomicFence(m)
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892100, 0, 4)))
	if v581 != 0 {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	F___wasilibc_futex_wake_wasix(m, int32(18890984), int32(1))
	mBase = m.M
	goto L182
L181:
	;
	goto L182
L182:
	;
	goto L176
L183:
	;
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	if int32(0) <= v604 {
		goto L191
	} else {
		goto L192
	}
L184:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892096, 0, 4))) = v588 - int32(1)
	goto L183
L185:
	;
	goto L186
L186:
	;
	v593 = base.AtomicFence(m)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890984, 0, 4))) = int32(0)
	v597 = base.AtomicFence(m)
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892100, 0, 4)))
	if v599 != 0 {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	F___wasilibc_futex_wake_wasix(m, int32(18890984), int32(1))
	mBase = m.M
	goto L189
L188:
	;
	goto L189
L189:
	;
	goto L183
L190:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 4))) = v329
	F_exit(m, int32(0))
	mBase = m.M
	v624 = m.ExcPending
	if v624 != 0 {
		goto L2
	} else {
		goto L197
	}
L191:
	;
	goto L190
L192:
	;
	goto L193
L193:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 4)))
	v613 = base.AtomicRmwCmpxchg32(m, v331, int32(0), v609, v609+int32(2147483647))
	if v609 != v613 {
		goto L193
	} else {
		goto L195
	}
L194:
	;
	if v609 == int32(-2147483647) {
		goto L191
	} else {
		goto L196
	}
L195:
	;
	goto L194
L196:
	;
	F___wasilibc_futex_wake_wasix(m, v331, int32(1))
	mBase = m.M
	goto L191
L197:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L198:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 40, 4)))
	if v642 == int32(0) {
		goto L206
	} else {
		goto L207
	}
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892096, 0, 4))) = v627 - int32(1)
	goto L198
L200:
	;
	goto L201
L201:
	;
	v632 = base.AtomicFence(m)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890984, 0, 4))) = int32(0)
	v636 = base.AtomicFence(m)
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892100, 0, 4)))
	if v638 != 0 {
		goto L202
	} else {
		goto L203
	}
L202:
	;
	F___wasilibc_futex_wake_wasix(m, int32(18890984), int32(1))
	mBase = m.M
	goto L204
L203:
	;
	goto L204
L204:
	;
	goto L198
L205:
	;
	F___wasi_thread_exit(m)
	mBase = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L206:
	;
	F_dlfree(m, v642)
	mBase = m.M
	goto L205
L207:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v646 == int32(0) {
		goto L206
	} else {
		goto L208
	}
L208:
	;
	v650 = F_malloc_usable_size(m, v642)
	mBase = m.M
	v653 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v650))
	goto L206
}
