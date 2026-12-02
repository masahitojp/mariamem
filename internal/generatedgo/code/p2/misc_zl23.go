package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL23buf_flush_try_neighborsP11fil_space_t9page_id_tP10buf_page_tbmm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int64
	_ = v23
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v28 int64
	_ = v28
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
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
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int64
	_ = v83
	var v85 int64
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int64
	_ = v96
	var v100 int64
	_ = v100
	var v102 int64
	_ = v102
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v125 int64
	_ = v125
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v157 int64
	_ = v157
	var v164 int32
	_ = v164
	var v175 int64
	_ = v175
	var v177 int32
	_ = v177
	var v179 int64
	_ = v179
	var v183 int32
	_ = v183
	var v211 int64
	_ = v211
	var v222 int64
	_ = v222
	var v227 int32
	_ = v227
	var v233 int64
	_ = v233
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v268 int32
	_ = v268
	var v279 int64
	_ = v279
	var v281 int32
	_ = v281
	var v283 int64
	_ = v283
	var v287 int32
	_ = v287
	var v291 int64
	_ = v291
	var v302 int64
	_ = v302
	var v311 int32
	_ = v311
	var v322 int64
	_ = v322
	var v324 int64
	_ = v324
	var v329 int32
	_ = v329
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v347 int64
	_ = v347
	var v350 int32
	_ = v350
	var v359 int32
	_ = v359
	var v364 int32
	_ = v364
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v385 int64
	_ = v385
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v397 int32
	_ = v397
	var v403 int32
	_ = v403
	var v412 int32
	_ = v412
	var v423 int64
	_ = v423
	var v425 int32
	_ = v425
	var v429 int64
	_ = v429
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v451 int64
	_ = v451
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v499 int32
	_ = v499
	var v501 int32
	_ = v501
	var v508 int32
	_ = v508
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v554 int32
	_ = v554
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v570 int64
	_ = v570
	var v572 int32
	_ = v572
	var v574 int64
	_ = v574
	var v579 int64
	_ = v579
	var v583 int32
	_ = v583
	var v585 int64
	_ = v585
	var v586 int64
	_ = v586
	var v589 int64
	_ = v589
	var v603 int32
	_ = v603
	v7 = int32(0)
	v18 = m.G0
	goto L3
L1:
	;
	return v603
L2:
	;
	if base.Ui32(v350) < base.Ui32(int32(2)) {
		v603 = v350
		goto L1
	} else {
		goto L103
	}
L3:
	;
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 172, 4)))
	if v20 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v554 = m.ExcPending
	if v554 != 0 {
		goto L101
	} else {
		goto L102
	}
L6:
	;
	v22 = v20
	goto L8
L7:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	v22 = v21
	goto L8
L8:
	;
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 8)))
	v24 = int64(56)
	v26 = int64(65280)
	v28 = int64(40)
	v31 = int64(16711680)
	v33 = int64(24)
	v35 = int64(4278190080)
	v37 = int64(8)
	if base.Ui64(v23<<(uint(v24)%64)|v23&v26<<(uint(v28)%64)|(v23&v31<<(uint(v33)%64)|v23&v35<<(uint(v37)%64))|(int64(base.Ui64(v23)>>(uint(v37)%64))&v35|int64(base.Ui64(v23)>>(uint(v33)%64))&v31|(int64(base.Ui64(v23)>>(uint(v28)%64))&v26|int64(base.Ui64(v23)>>(uint(v24)%64))))) < base.Ui64(v19) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v60 = F__ZN10buf_page_t5flushEP11fil_space_t(m, l2, l0)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L5
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v70 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739852, 0, 4)))
	v73 = base.I32_wrap_i64(l1)
	v76 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18739968), int32(0), 4)))))
	v78 = int32(base.Ui32(v72) >> (uint(int32(4)) % 32))
	if base.Ui32(v76) < base.Ui32(v78) {
		goto L17
	} else {
		goto L18
	}
L12:
	;
	if v60 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8878905), int32(8701699), int32(1090))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L5
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v68 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	v603 = v7
	goto L1
L16:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L17:
	;
	v80 = v76
	goto L19
L18:
	;
	v80 = v78
	goto L19
L19:
	;
	v81 = base.I32_rem_u_s(v73, v80)
	v83 = l1 - base.I64_extend_i32_u(v81)
	v85 = v83 + base.I64_extend_i32_u(v80)
	v89 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(88), 4)))))
	v91 = v89 - int32(1)
	v92 = base.I32_wrap_i64(v85)
	if base.Ui32(v91) < base.Ui32(v92) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v94 = v91
	goto L22
L21:
	;
	v94 = v92
	goto L22
L22:
	;
	v96 = v85&int64(-4294967296) | base.I64_extend_i32_u(v94)
	if l3 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	v339 = int32(18740096)
	v342 = l2
	v343 = base.I32_wrap_i64(v322) + base.I32_wrap_i64(int64(base.Ui64(v322)>>(uint(int64(32))%64)))*int32(1048577)
	v347 = v322
	v350 = v7
	goto L63
L24:
	;
	v100 = l1 + int64(1)
	if base.Ui64(v96) < base.Ui64(v100) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	goto L30
L27:
	;
	v102 = v100
	goto L29
L28:
	;
	v102 = v96
	goto L29
L29:
	;
	v322 = v83
	v324 = v102
	v329 = base.I32_wrap_i64(int64(base.Ui64(l1)>>(uint(int64(32))%64)))*int32(1048577) + v73
	goto L23
L30:
	;
	v110 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v116 = base.I32_wrap_i64(int64(base.Ui64(l1)>>(uint(int64(32))%64)))*int32(1048577) + v73
	if base.Ui64(v83) < base.Ui64(l1) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	v322 = v211
	v324 = v302
	v329 = v116
	goto L23
L33:
	;
	v222 = l1 + int64(1)
	if base.Ui64(v96) <= base.Ui64(v222) {
		v302 = v222
		goto L49
	} else {
		goto L50
	}
L34:
	;
	v121 = v116
	v125 = l1
	goto L37
L35:
	;
	goto L36
L36:
	;
	v211 = v83
	goto L33
L37:
	;
	__spinGuard++
	if __spinGuard&4095 == 0 {
		base.SpinRelax()
	}
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740136, 0, 4)))
	v138 = v121 - int32(1)
	v140 = int32(0)
	v141 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18740132), int32(0), 4)))))
	v142 = base.I32_rem_u_s(v138, v141)
	v143 = int32(2)
	v147 = base.I32_div_u_s(v142, int32(15))
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v142<<(uint(v143)%32)+v147<<(uint(v143)%32)+int32(4))), 0, 4)))
	if v153 == v140 {
		v211 = v125
		goto L33
	} else {
		goto L39
	}
L38:
	;
	goto L36
L39:
	;
	v157 = v125 - int64(1)
	v164 = v153
	goto L40
L40:
	;
	v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 8)))
	if v157 != v175 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v179 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v164, int32(16), 8)))))
	if base.Ui64(v179) < base.Ui64(int64(2)) {
		v211 = v125
		goto L33
	} else {
		goto L46
	}
L42:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 8, 4)))
	if v177 != 0 {
		v164 = v177
		goto L40
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	goto L41
L45:
	;
	v211 = v125
	goto L33
L46:
	;
	v183 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v164, int32(180), 4)))))
	if v183 < int32(0) {
		v211 = v125
		goto L33
	} else {
		goto L47
	}
L47:
	;
	if v157 != v83 {
		v121 = v138
		v125 = v157
		goto L37
	} else {
		goto L48
	}
L48:
	;
	goto L38
L49:
	;
	v311 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	goto L31
L50:
	;
	v227 = v116
	v233 = v222
	goto L51
L51:
	;
	__spinGuard++
	if __spinGuard&4095 == 0 {
		base.SpinRelax()
	}
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740136, 0, 4)))
	v244 = v227 + int32(1)
	v246 = int32(0)
	v247 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18740132), int32(0), 4)))))
	v248 = base.I32_rem_u_s(v244, v247)
	v249 = int32(2)
	v253 = base.I32_div_u_s(v248, int32(15))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242+v248<<(uint(v249)%32)+v253<<(uint(v249)%32)+int32(4))), 0, 4)))
	if v259 == v246 {
		v302 = v233
		goto L49
	} else {
		goto L53
	}
L52:
	;
	v302 = v291
	goto L49
L53:
	;
	v268 = v259
	goto L54
L54:
	;
	v279 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 8)))
	if v233 != v279 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v283 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v268, int32(16), 8)))))
	if base.Ui64(v283) < base.Ui64(int64(2)) {
		v302 = v233
		goto L49
	} else {
		goto L60
	}
L56:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 8, 4)))
	if v281 != 0 {
		v268 = v281
		goto L54
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	goto L55
L59:
	;
	v302 = v233
	goto L49
L60:
	;
	v287 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v268, int32(180), 4)))))
	if v287 < int32(0) {
		v302 = v233
		goto L49
	} else {
		goto L61
	}
L61:
	;
	v291 = v233 + int64(1)
	if base.Ui64(v291) < base.Ui64(v96) {
		v227 = v244
		v233 = v291
		goto L51
	} else {
		goto L62
	}
L62:
	;
	goto L52
L63:
	;
	if base.Ui64(v324) <= base.Ui64(v347) {
		goto L2
	} else {
		goto L65
	}
L65:
	;
	v359 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(92), 4)))))
	if v359&int32(1073741824) != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	if v342 == int32(0) {
		goto L2
	} else {
		goto L69
	}
L67:
	;
	goto L68
L68:
	;
	if base.Ui32(l5) <= base.Ui32(l4+v350) {
		goto L73
	} else {
		goto L74
	}
L69:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 160, 4)))
	v366 = v364 - int32(65536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 160, 4))) = v366
	if v366 != 0 {
		goto L2
	} else {
		goto L70
	}
L70:
	;
	v368 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v342, int32(164), 4))), uint32(v368))
	v371 = int32(3)
	v373 = base.AtomicRmwSub32(m, v342, int32(32), v371)
	if v373 == v371 {
		goto L2
	} else {
		goto L71
	}
L71:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v342+int32(32))
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L5
	} else {
		goto L72
	}
L72:
	;
	goto L2
L73:
	;
	if base.Ui64(l1) < base.Ui64(v347) {
		goto L2
	} else {
		goto L76
	}
L74:
	;
	v383 = v343
	v385 = v347
	goto L75
L75:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740136, 0, 4)))
	v389 = int32(0)
	v390 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(18740132), int32(0), 4)))))
	v391 = F___pthread_mutex_lock(m, v339)
	mBase = m.M
	v392 = base.I32_rem_u_s(v383, v390)
	v393 = int32(2)
	v397 = base.I32_div_u_s(v392, int32(15))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387+v392<<(uint(v393)%32)+v397<<(uint(v393)%32)+int32(4))), 0, 4)))
	if v403 == v389 {
		goto L79
	} else {
		goto L80
	}
L76:
	;
	v383 = v329
	v385 = l1
	goto L75
L77:
	;
	v342 = v517
	v343 = v383 + int32(1)
	v347 = v385 + int64(1)
	v350 = v519
	goto L63
L78:
	;
	v508 = F___pthread_mutex_unlock(m, v339)
	mBase = m.M
	v517 = v499
	v519 = v501
	goto L77
L79:
	;
	v499 = v342
	v501 = v350
	goto L78
L80:
	;
	v412 = v403
	goto L81
L81:
	;
	v423 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 8)))
	if v385 != v423 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	if l1 != v385 {
		goto L88
	} else {
		goto L89
	}
L83:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 8, 4)))
	if v425 != 0 {
		v412 = v425
		goto L81
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	goto L82
L86:
	;
	goto L79
L87:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 160, 4)))
	v462 = v460 - int32(65536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 160, 4))) = v462
	if v462 != 0 {
		goto L79
	} else {
		goto L98
	}
L88:
	;
	v429 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v412, int32(16), 8)))))
	if base.Ui64(v429) < base.Ui64(int64(2)) {
		goto L79
	} else {
		goto L91
	}
L89:
	;
	v454 = int32(0)
	goto L90
L90:
	;
	v455 = F__ZN10buf_page_t5flushEP11fil_space_t(m, v412, l0)
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L5
	} else {
		goto L96
	}
L91:
	;
	v432 = m.G1
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432+int32(4))), 0, 4)))
	goto L92
L92:
	;
	v437 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v412, int32(164), 4)))))
	if v435 == v437 {
		goto L79
	} else {
		goto L93
	}
L93:
	;
	v440 = v412 + int32(32)
	v441 = int32(0)
	v444 = base.AtomicRmwCmpxchg32(m, v440, v441, v441, int32(3))
	if v444 != 0 {
		goto L79
	} else {
		goto L94
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 160, 4))) = int32(65536)
	v447 = int32(-1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v412, int32(164), 4))), uint32(v447))
	v451 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v412, int32(16), 8)))))
	if base.Ui64(v451) <= base.Ui64(int64(1)) {
		goto L87
	} else {
		goto L95
	}
L95:
	;
	v454 = v342
	goto L90
L96:
	;
	v457 = v350 + v455
	if v455 == int32(0) {
		v499 = v454
		v501 = v457
		goto L78
	} else {
		goto L97
	}
L97:
	;
	v517 = v454
	v519 = v457
	goto L77
L98:
	;
	v464 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v412, int32(164), 4))), uint32(v464))
	v467 = int32(3)
	v469 = base.AtomicRmwSub32(m, v412, int32(32), v467)
	if v469 == v467 {
		goto L79
	} else {
		goto L99
	}
L99:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v440)
	mBase = m.M
	v473 = m.ExcPending
	if v473 != 0 {
		goto L5
	} else {
		goto L100
	}
L100:
	;
	goto L79
L101:
	;
	return int32(0)
L102:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L103:
	;
	v561 = int32(0)
	v562 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567284), int32(0), 4)))))
	if v562&int32(16384) == v561 {
		v603 = v350
		goto L1
	} else {
		goto L104
	}
L104:
	;
	v570 = base.I64_extend_i32_u(v350 - int32(1))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553096, 0, 8))) = v570
	v572 = int32(27553000)
	v574 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553000, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553000, 0, 8))) = v574 + int64(1)
	v579 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553104, 0, 8)))
	if v579 < v570 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27553104, 0, 8))) = v570
	goto L107
L106:
	;
	goto L107
L107:
	;
	v583 = int32(27552904)
	v585 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552904, 0, 8)))
	v586 = v585 + v570
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552904, 0, 8))) = v586
	v589 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552912, 0, 8)))
	if v586 <= v589 {
		v603 = v350
		goto L1
	} else {
		goto L108
	}
L108:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27552912, 0, 8))) = v586
	v603 = v350
	goto L1
}
func F__ZL23create_json_schema_enumP3THD(m *base.Module, l0 int32) int32 {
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
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int64
	_ = v20
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(240))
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
			v16 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v16)
			v18 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = v18
			v20 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 8))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 96, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16745708)
		} else {
		}
		return v6
	}
}
func F__ZL23handle_alter_part_errorP18st_lock_param_typebbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v249 int32
	_ = v249
	var v252 int32
	_ = v252
	var v256 int32
	_ = v256
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v285 int64
	_ = v285
	var v297, v297__h uint64
	_, _ = v297, v297__h
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v326 int64
	_ = v326
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int64
	_ = v367
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	v12 = m.G0
	v14 = v12 - int32(704)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	v28 = F__ZN11MDL_context13is_lock_ownerEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type(m, v20+int32(296), int32(2), v25, v26, int32(9))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if l4 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L2:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE(m, v20, v54, int32(2), int32(0))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L3
	} else {
		goto L12
	}
L3:
	;
	return
L4:
	;
	if v28 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v31 = F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m, v20, v16, int32(21))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L6
	}
L6:
	;
	if v31 == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 232, 4)))
	switch v36 - int32(1) {
	case 0, 2:
		goto L9
	default:
		goto L8
	}
L8:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 224, 4)))
	v45 = F__Z17mysql_lock_removeP3THDP13st_mysql_lockP5TABLE(m, v20, v44, v16)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L3
	} else {
		goto L10
	}
L9:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 148, 4)))
	v40 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 148, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 148, 4))) = v40
	goto L8
L10:
	;
	F__Z18close_thread_tableP3THDPP5TABLE(m, v20, v20+int32(208))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L3
	} else {
		goto L11
	}
L11:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 148, 4))) = int32(0)
	goto L1
L12:
	;
	goto L1
L13:
	;
	m.G0 = v14 + int32(704)
	return
L14:
	;
	if v19 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 232, 4)))
	if v268 == int32(0) {
		goto L13
	} else {
		goto L94
	}
L16:
	;
	if v18 != 0 {
		goto L78
	} else {
		goto L79
	}
L17:
	;
	v65 = F___pthread_mutex_lock(m, int32(27498744))
	mBase = m.M
	goto L16
L18:
	;
	goto L19
L19:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v67 = F__Z21ddl_log_execute_entryP3THDj(m, v20, v66)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	if v67 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v18
	v71 = F___pthread_mutex_lock(m, int32(27498744))
	mBase = m.M
	F__Z29ddl_log_disable_execute_entryPP23st_ddl_log_memory_entry(m, v14+int32(8))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L3
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	v171 = F___pthread_mutex_lock(m, int32(27498744))
	mBase = m.M
	v177 = v19
	goto L67
L24:
	;
	v81 = v19
	goto L25
L25:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4)))
	v91 = int32(27498776)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 4))) = v92
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v81
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 4)))
	if v96 != 0 {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	if v18 != 0 {
		goto L36
	} else {
		goto L37
	}
L27:
	;
	if v87 != 0 {
		v81 = v87
		goto L25
	} else {
		goto L35
	}
L28:
	;
	if v90 != 0 {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4))) = v90
	goto L28
L30:
	;
	goto L31
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v90
	goto L28
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4))) = v96
	goto L34
L33:
	;
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 12, 4))) = int32(1)
	goto L27
L35:
	;
	goto L26
L36:
	;
	v110 = v18
	goto L39
L37:
	;
	goto L38
L38:
	;
	v142 = F___pthread_mutex_unlock(m, int32(27498744))
	mBase = m.M
	if l1 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L39:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4)))
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4)))
	v118 = int32(27498776)
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4))) = v119
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v110
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 8, 4)))
	if v123 != 0 {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	goto L38
L41:
	;
	if v114 != 0 {
		v110 = v114
		goto L39
	} else {
		goto L49
	}
L42:
	;
	if v117 != 0 {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 4, 4))) = v117
	goto L42
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v117
	goto L42
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4))) = v123
	goto L48
L47:
	;
	goto L48
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 12, 4))) = int32(1)
	goto L41
L49:
	;
	goto L40
L50:
	;
	if l2 != 0 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	if l3 != 0 {
		goto L58
	} else {
		goto L59
	}
L53:
	;
	v145 = int32(1)
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v20, v145, v145, int32(8663327))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L3
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v150 = int32(1)
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v20, v150, v150, int32(8499349))
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L3
	} else {
		goto L57
	}
L56:
	;
	goto L15
L57:
	;
	goto L15
L58:
	;
	v155 = int32(1)
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v20, v155, v155, int32(8853157))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L3
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	if l2 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L15
L62:
	;
	v160 = int32(1)
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v20, v160, v160, int32(8679902))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L3
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v165 = int32(1)
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v20, v165, v165, int32(8451851))
	mBase = m.M
	v169 = m.ExcPending
	if v169 != 0 {
		goto L3
	} else {
		goto L66
	}
L65:
	;
	goto L15
L66:
	;
	goto L15
L67:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4)))
	v187 = int32(27498776)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4))) = v188
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v177
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 8, 4)))
	if v192 != 0 {
		goto L71
	} else {
		goto L72
	}
L68:
	;
	goto L16
L69:
	;
	if v183 != 0 {
		v177 = v183
		goto L67
	} else {
		goto L77
	}
L70:
	;
	if v186 != 0 {
		goto L74
	} else {
		goto L75
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 4, 4))) = v186
	goto L70
L72:
	;
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v186
	goto L70
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 8, 4))) = v192
	goto L76
L75:
	;
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 12, 4))) = int32(1)
	goto L69
L77:
	;
	goto L68
L78:
	;
	v217 = v18
	goto L81
L79:
	;
	goto L80
L80:
	;
	v249 = F___pthread_mutex_unlock(m, int32(27498744))
	mBase = m.M
	if l1 == int32(0) {
		goto L15
	} else {
		goto L92
	}
L81:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 12, 4)))
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 4)))
	v225 = int32(27498776)
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 4, 4))) = v226
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498776, 0, 4))) = v217
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 8, 4)))
	if v230 != 0 {
		goto L85
	} else {
		goto L86
	}
L82:
	;
	goto L80
L83:
	;
	if v221 != 0 {
		v217 = v221
		goto L81
	} else {
		goto L91
	}
L84:
	;
	if v224 != 0 {
		goto L88
	} else {
		goto L89
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 4, 4))) = v224
	goto L84
L86:
	;
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498780, 0, 4))) = v224
	goto L84
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 8, 4))) = v230
	goto L90
L89:
	;
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 12, 4))) = int32(1)
	goto L83
L91:
	;
	goto L82
L92:
	;
	v252 = int32(1)
	F__Z12push_warningP3THDN21Sql_state_errno_level18enum_warning_levelEjPKc(m, v20, v252, v252, int32(8555772))
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L3
	} else {
		goto L93
	}
L93:
	;
	goto L15
L94:
	;
	v272 = v14 + int32(8)
	v273 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 4, 2))) = uint16(v273)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 0, 4))) = v273
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 672, 4))) = v273
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 632, 4))) = v273
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 564, 1))) = uint8(v273)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 560, 4))) = v273
	v285 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 8, 8))) = v285
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 640, 8))) = v285
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 647, 8))) = v285
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 664, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 612, 4))) = v273
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 604, 4))) = v273
	v297, v297__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v272, int32(616), v297, v297__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 668, 4))) = v14 + int32(672)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 608, 4))) = v14 + int32(620)
	v308 = v14 + int32(576)
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v273, v308, int32(2048), int32(1024), int32(65536))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L3
	} else {
		goto L95
	}
L95:
	;
	v314 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 653, 1))) = uint8(v314)
	v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 564, 1))))
	v317 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 688, 4))) = v308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 656, 4))) = v317
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 680, 4))) = v314
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 17, 2))) = uint16(v317)
	v326 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 544, 8))) = v326
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 8, 8))) = v326
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 684, 4))) = v14 + int32(664)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 660, 4))) = v14 + int32(696)
	if v316 == v317 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 556, 4))) = v342
	v344 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 16, 1))) = uint8(v344)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 648, 4))) = v344
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16248, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 556, 4)))
	if v350 == int32(5) {
		goto L100
	} else {
		goto L101
	}
L97:
	;
	v336 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 552, 4))) = v336
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 536, 8))) = int64(0)
	v342 = v336
	goto L96
L98:
	;
	goto L99
L99:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272)), 560, 4)))
	v342 = v341
	goto L96
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16248, 4))) = v272
	v354 = v349
	goto L102
L101:
	;
	v354 = v344
	goto L102
L102:
	;
	goto L104
L103:
	;
	if v354 != 0 {
		goto L111
	} else {
		goto L112
	}
L104:
	;
	v358 = F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m, v20+int32(10564), v20, int32(0))
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	goto L103
L106:
	;
	v366 = int32(m.ExcTag)
	v367 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	F__ZN12Warning_infoD2Ev(m, v14+int32(576))
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L3
	} else {
		goto L110
	}
L107:
	;
	if v358 == int32(0) {
		goto L103
	} else {
		goto L108
	}
L108:
	;
	F__Z17sql_print_warningPKcz(m, int32(8781632), int32(0))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L106
	} else {
		goto L109
	}
L109:
	;
	goto L105
L110:
	;
	{
		m.ExcTag = uint32(v366)
		m.ExcVals[0] = uint64(v367)
		m.ExcPending = 1
	}
	goto L3
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16248, 4))) = v354
	goto L113
L112:
	;
	goto L113
L113:
	;
	F__ZN12Warning_infoD2Ev(m, v14+int32(576))
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L3
	} else {
		goto L114
	}
L114:
	;
	goto L13
}
func F__ZL23init_fts_doc_id_for_refP12dict_table_tPm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = v7 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v9
	if base.Ui32(int32(15)) < base.Ui32(v9) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
	v15 = l0 + int32(196)
	if v13 == v15 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = v13
	goto L4
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 28, 4)))
	if v25 == int32(0) {
		v34 = v24
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L1
L6:
	;
	if l0 == v34 {
		goto L11
	} else {
		goto L12
	}
L7:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 340, 4)))
	if v28 == int32(0) {
		v34 = v24
		goto L6
	} else {
		goto L8
	}
L8:
	;
	F__Z15fts_init_doc_idPK12dict_table_t(m, v24)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	return
L10:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v34 = v33
	goto L6
L11:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v41 != 0 {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 200, 4)))
	if v36 == int32(0) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	F__ZL23init_fts_doc_id_for_refP12dict_table_tPm(m, v34, l1)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	if v60 != v15 {
		v19 = v60
		goto L4
	} else {
		goto L25
	}
L16:
	;
	v45 = v41
	goto L19
L17:
	;
	goto L18
L18:
	;
	v51 = v19
	goto L22
L19:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if v48 != 0 {
		v45 = v48
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v60 = v45
	goto L15
L22:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	if v51 != v56 {
		v51 = v55
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v60 = v55
	goto L15
L24:
	;
	goto L23
L25:
	;
	goto L5
}
func F__ZL23innodb_monitor_validateP3THDP16st_mysql_sys_varPvP14st_mysql_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v9
	v11 = int32(1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32, int32, int32) int32)(m, l3, v9, v7+int32(12))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int32(0)
	} else {
		if v16 == int32(0) {
			v26 = v11
			m.G0 = v7 + int32(16)
			return v26
		} else {
			v22 = F__ZL27innodb_monitor_valid_bynamePKc(m, v16)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				if v22 != 0 {
					v26 = v11
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v16
					v26 = int32(0)
				}
				m.G0 = v7 + int32(16)
				return v26
			}
		}
	}
}
func F__ZL23lock_rec_inherit_to_gapILb1EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v21 int32
	_ = v21
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int64
	_ = v86
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v100 int64
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	if l2 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v21 = l2
	goto L3
L3:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 8)))
	if v29 != l3 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v45 = v21
	goto L11
L5:
	;
	goto L4
L6:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4)))
	if v36 != 0 {
		v21 = v36
		goto L3
	} else {
		goto L10
	}
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4)))
	if base.Ui32(v31) <= base.Ui32(l5) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(base.Ui32(l5)>>(uint(int32(3))%32)))), 64, 1))))
	if int32(1)<<(uint(l5&int32(7))%32)&v34 != 0 {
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
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v55 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v53, int32(64), 4)))))
	if v55 < int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 8)))
	v89 = v45
	goto L27
L14:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 56, 4)))
	if v58&int32(2048) != 0 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1432, 1))))
	if v61&int32(2) != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 12, 4)))
	F__ZL21lock_rec_add_to_queueRK21conflicting_lock_infojRK11hash_cell_t9page_id_tPKhmP12dict_index_tP5trx_tbb(m, int32(16872520), v75|int32(512), v79, l1, l4, int32(1), v81, v53, int32(0))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L25
	} else {
		goto L26
	}
L17:
	;
	v75 = v58 & int32(7)
	goto L16
L18:
	;
	goto L19
L19:
	;
	if v58&int32(1024) != 0 {
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v69 = v58 & int32(7)
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1437, 1))))
	if v72 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v73 = int32(2)
	goto L23
L22:
	;
	v73 = int32(3)
	goto L23
L23:
	;
	if v69 == v73 {
		goto L13
	} else {
		goto L24
	}
L24:
	;
	v75 = v69
	goto L16
L25:
	;
	return
L26:
	;
	goto L13
L27:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 16, 4)))
	if v97 == int32(0) {
		goto L1
	} else {
		goto L29
	}
L28:
	;
	v45 = v97
	goto L11
L29:
	;
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 40, 8)))
	if v100 != v86 {
		v89 = v97
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 48, 4)))
	if base.Ui32(v102) <= base.Ui32(l5) {
		v89 = v97
		goto L27
	} else {
		goto L31
	}
L31:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(base.Ui32(l5)>>(uint(int32(3))%32)))), 64, 1))))
	if int32(1)<<(uint(l5&int32(7))%32)&v105 == int32(0) {
		v89 = v97
		goto L27
	} else {
		goto L32
	}
L32:
	;
	goto L28
}
func F__ZL23row_sel_store_mysql_recPhP14row_prebuilt_tPKhPK8dtuple_tbPK12dict_index_tPKt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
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
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v328 int32
	_ = v328
	var v337 int32
	_ = v337
	var v346 int32
	_ = v346
	var v348 int64
	_ = v348
	var v349 int64
	_ = v349
	var v351 int64
	_ = v351
	var v353 int64
	_ = v353
	var v356 int64
	_ = v356
	var v358 int64
	_ = v358
	var v360 int64
	_ = v360
	var v362 int64
	_ = v362
	var v391 int32
	_ = v391
	v8 = int32(0)
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 1))))
	if v13&int32(64) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 180, 4)))
	if v35 != 0 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 252, 4)))
	if v16 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 608, 4)))
	if v20 == int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v27 = int32(base.Ui32(v23)>>(uint(int32(17))%32)) & int32(1023)
	if v27 == int32(0) {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if v27 == int32(0) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	base.MemoryCopy(m, l0, v32, v27)
	goto L1
L7:
	;
	F__Z33row_mysql_prebuilt_free_blob_heapP14row_prebuilt_t(m, l1)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if v40&int32(130944) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	return int32(0)
L11:
	;
	goto L9
L12:
	;
	return v391
L13:
	;
	v264 = int32(1)
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v268 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265+int32(38))), 0, 1))))
	if v268&v264 == int32(0) {
		v391 = v264
		goto L12
	} else {
		goto L52
	}
L14:
	;
	if l4 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v47 = int32(16)
	goto L17
L16:
	;
	v47 = int32(4)
	goto L17
L17:
	;
	if l4 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v391 = int32(0)
	goto L12
L19:
	;
	v55 = int32(0)
	v60 = v8
	goto L22
L20:
	;
	goto L21
L21:
	;
	v111 = int32(0)
	v116 = v8
	v117 = v40
	goto L32
L22:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v64 = v63 + v55
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(68))), 0, 4)))
	if v67 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L13
L24:
	;
	v99 = v60 + int32(1)
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v99) < base.Ui32(int32(base.Ui32(v100)>>(uint(int32(7))%32))&int32(1023)) {
		v55 = v55 + int32(72)
		v60 = v99
		goto L22
	} else {
		goto L31
	}
L25:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+v47+v55)), 0, 4)))
	v90 = F__ZL25row_sel_store_mysql_fieldPhP14row_prebuilt_tPKhPK12dict_index_tPKtmPK17mysql_row_templ_t(m, l0, l1, l2, l5, l6, v89, v64)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L10
	} else {
		goto L29
	}
L26:
	;
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 1))))
	if v70&int32(64) == int32(0) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(36))), 0, 4)))
	if v77 == int32(0) {
		goto L24
	} else {
		goto L28
	}
L28:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(32))), 0, 4)))
	v83 = l0 + v82
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	v85 = v84 | v77
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))) = uint8(v85)
	goto L24
L29:
	;
	if v90 == int32(0) {
		goto L18
	} else {
		goto L30
	}
L30:
	;
	goto L24
L31:
	;
	goto L23
L32:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v120 = v119 + v111
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(68))), 0, 4)))
	if v123 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	goto L13
L34:
	;
	v232 = v116 + int32(1)
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v232) < base.Ui32(int32(base.Ui32(v233)>>(uint(int32(7))%32))&int32(1023)) {
		v111 = v111 + int32(72)
		v116 = v232
		v117 = v233
		goto L32
	} else {
		goto L51
	}
L35:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+v47+v111)), 0, 4)))
	v222 = F__ZL25row_sel_store_mysql_fieldPhP14row_prebuilt_tPKhPK12dict_index_tPKtmPK17mysql_row_templ_t(m, l0, l1, l2, l5, l6, v221, v120)
	mBase = m.M
	v223 = m.ExcPending
	if v223 != 0 {
		goto L10
	} else {
		goto L49
	}
L36:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 1))))
	if v126&int32(64) == int32(0) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	if v117&int32(8) == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(36))), 0, 4)))
	if v209 == int32(0) {
		goto L34
	} else {
		goto L48
	}
L39:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 24, 4)))
	if v136&int32(8192) == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 56, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(16))), 0, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+v146<<(uint(int32(5))%32))), 24, 4)))
	v157 = v141 + int32(base.Ui32(v150)>>(uint(int32(10))%32))&int32(1023)*int32(20)
	v158 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 16, 1))))
	if v158 == int32(0) {
		goto L34
	} else {
		goto L41
	}
L41:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 8, 4)))
	if v161 != int32(-1) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(24))), 0, 4)))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	F__Z40row_sel_field_store_in_mysql_format_funcPhPK17mysql_row_templ_tPKhm(m, l0+v166, v120, v168, v161)
	mBase = m.M
	v170 = m.ExcPending
	if v170 != 0 {
		goto L10
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(32))), 0, 4)))
	v188 = l0 + v187
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 1))))
	v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(36))), 0, 1))))
	v193 = v189 | v192
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 1))) = uint8(v193)
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(28))), 0, 4)))
	if v197 == int32(0) {
		goto L34
	} else {
		goto L47
	}
L45:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(36))), 0, 4)))
	if v173 == int32(0) {
		goto L34
	} else {
		goto L46
	}
L46:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(32))), 0, 4)))
	v179 = l0 + v178
	v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))))
	v183 = v180 & (v173 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 1))) = uint8(v183)
	goto L34
L47:
	;
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(24))), 0, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	base.MemoryCopy(m, l0+v202, v204+v202, v197)
	goto L34
L48:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+int32(32))), 0, 4)))
	v215 = l0 + v214
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))))
	v217 = v216 | v209
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))) = uint8(v217)
	goto L34
L49:
	;
	if v222 == int32(0) {
		goto L18
	} else {
		goto L50
	}
L50:
	;
	goto L34
L51:
	;
	goto L33
L52:
	;
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 1))))
	if v273&int32(64) == int32(0) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 189, 1))))
	if v278 != int32(1) {
		v391 = v264
		goto L12
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 28, 4)))
	v288 = int32(base.Ui32(v284)>>(uint(int32(20))%32)) & int32(1023)
	if v288 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L56:
	;
	goto L55
L57:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v348<<(uint(v349)%64) | v348&v351<<(uint(v353)%64) | (v348&v356<<(uint(v358)%64) | v348&v360<<(uint(v362)%64)) | (int64(base.Ui64(v348)>>(uint(v362)%64))&v360 | int64(base.Ui64(v348)>>(uint(v358)%64))&v356 | (int64(base.Ui64(v348)>>(uint(v353)%64))&v351 | int64(base.Ui64(v348)>>(uint(v349)%64))))
	return int32(1)
L58:
	;
	v348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v346)), 0, 8)))
	v349 = int64(56)
	v351 = int64(65280)
	v353 = int64(40)
	v356 = int64(16711680)
	v358 = int64(24)
	v360 = int64(4278190080)
	v362 = int64(8)
	goto L57
L59:
	;
	v337 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+v328<<(uint(int32(1))%32))), 4, 2))))
	v346 = v337 & int32(16383)
	goto L58
L60:
	;
	v328 = int32(-1)
	goto L59
L61:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 52, 4)))
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 340, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 12, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 40, 4)))
	v300 = int32(0)
	v301 = v298
	goto L62
L62:
	;
	v308 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301+int32(8))), 0, 2))))
	if v308&int32(4095) == int32(0) {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	if v300 != 0 {
		v328 = v300
		goto L59
	} else {
		goto L70
	}
L64:
	;
	goto L63
L65:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 4)))
	if v313 == v292+v294*int32(20) {
		goto L64
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v318 = v300 + int32(1)
	if v318 != v288 {
		v300 = v318
		v301 = v301 + int32(12)
		goto L62
	} else {
		goto L69
	}
L68:
	;
	goto L67
L69:
	;
	goto L60
L70:
	;
	v346 = int32(0)
	goto L58
}
func F__ZL23scheduler_wait_lock_endv(m *base.Module) {
	var v3 int32
	_ = v3
	F_thd_wait_end(m, int32(0))
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
func F__ZL23show_binlog_space_totalP3THDP17st_mysql_show_varPvP17system_status_var13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v12 int32
	_ = v12
	var v16 int64
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int64
	_ = v38
	var v40 int32
	_ = v40
	var v47 int64
	_ = v47
	v6 = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(4)
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395614, 0, 1))))
	if v12 == int32(0) {
		v47 = v6
	} else {
		v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396224, 0, 8)))
		if v16 == int64(0) {
			v47 = v6
		} else {
			v20 = F___pthread_mutex_lock(m, int32(27464524))
			mBase = m.M
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465392, 0, 4)))
			if v24 == int32(2) {
				v27 = int32(27465328)
			} else {
				v27 = int32(27465304)
			}
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
			v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465288, 0, 8)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27465316, 0, 4)))
			v33 = int32(27465652)
			v34 = F___pthread_mutex_lock(m, v33)
			mBase = m.M
			v36 = F___pthread_mutex_unlock(m, int32(27464524))
			mBase = m.M
			v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27465872, 0, 8)))
			v40 = F___pthread_mutex_unlock(m, v33)
			mBase = m.M
			v47 = v38 + (v30 + base.I64_extend_i32_s(v28-v32))
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v47
	return int32(0)
}
