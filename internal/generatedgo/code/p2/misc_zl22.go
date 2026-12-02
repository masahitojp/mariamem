package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL22adjust_optimizer_costsPK25st_mysql_const_lex_stringP15OPTIMIZER_COSTSP5TABLE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 float64
	_ = v5
	var v11 float64
	_ = v11
	var v17 float64
	_ = v17
	var v23 float64
	_ = v23
	var v29 float64
	_ = v29
	var v35 float64
	_ = v35
	var v41 float64
	_ = v41
	var v47 float64
	_ = v47
	var v53 float64
	_ = v53
	var v59 float64
	_ = v59
	var v65 float64
	_ = v65
	v5 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	if base.F64_gt(v5, float64(0)) != 0 {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = base.F64_div(v5, float64(1000))
	} else {
	}
	v11 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	if base.F64_gt(v11, float64(0)) != 0 {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = base.F64_div(v11, float64(1000))
	} else {
	}
	v17 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	if base.F64_gt(v17, float64(0)) != 0 {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = base.F64_div(v17, float64(1000))
	} else {
	}
	v23 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
	if base.F64_gt(v23, float64(0)) != 0 {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = base.F64_div(v23, float64(1000))
	} else {
	}
	v29 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	if base.F64_gt(v29, float64(0)) != 0 {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = base.F64_div(v29, float64(1000))
	} else {
	}
	v35 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
	if base.F64_gt(v35, float64(0)) != 0 {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = base.F64_div(v35, float64(1000))
	} else {
	}
	v41 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8)))
	if base.F64_gt(v41, float64(0)) != 0 {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = base.F64_div(v41, float64(1000))
	} else {
	}
	v47 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8)))
	if base.F64_gt(v47, float64(0)) != 0 {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = base.F64_div(v47, float64(1000))
	} else {
	}
	v53 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8)))
	if base.F64_gt(v53, float64(0)) != 0 {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = base.F64_div(v53, float64(1000))
	} else {
	}
	v59 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 8)))
	if base.F64_gt(v59, float64(0)) != 0 {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 8))) = base.F64_div(v59, float64(1000))
	} else {
	}
	v65 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8)))
	if base.F64_gt(v65, float64(0)) != 0 {
		*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = base.F64_div(v65, float64(1000))
	} else {
	}
	return int32(0)
}
func F__ZL22buf_page_init_for_read9page_id_tmRN10buf_pool_t10hash_chainERP11buf_block_t(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v37 int64
	_ = v37
	var v39 int32
	_ = v39
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v201 int32
	_ = v201
	var v213 int32
	_ = v213
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v248 int32
	_ = v248
	var v253 int64
	_ = v253
	var v255 int32
	_ = v255
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int64
	_ = v277
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v343 int32
	_ = v343
	var v347 int32
	_ = v347
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v359 int32
	_ = v359
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v383 int32
	_ = v383
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v424 int32
	_ = v424
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v443 int32
	_ = v443
	var v449 int64
	_ = v449
	var v451 int32
	_ = v451
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v471 int64
	_ = v471
	var v474 int32
	_ = v474
	var v481 int32
	_ = v481
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v500 int32
	_ = v500
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v538 int32
	_ = v538
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v552 int32
	_ = v552
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v565 int32
	_ = v565
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v17 = l2 & int32(-64)
	v21 = base.AtomicRmwCmpxchg32(m, v17, v5, v5, int32(-2147483648))
	if v21 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__ZN15page_hash_latch15write_lock_waitEv(m, v17)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	goto L7
L4:
	;
	return int32(0)
L5:
	;
	goto L3
L6:
	;
	m.G0 = v13 + int32(16)
	return v586
L7:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v26 != 0 {
		goto L15
	} else {
		goto L16
	}
L9:
	;
	m.ExcPending = 0
	m.G0 = v13
	F__ZSt9terminatev(m)
	mBase = m.M
	v581 = m.ExcPending
	if v581 != 0 {
		goto L4
	} else {
		goto L149
	}
L10:
	;
	v558 = int32(18739880)
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739880, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739880, 0, 4))) = v560 + int32(1)
	v565 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	v586 = v552
	goto L6
L11:
	;
	v396 = int32(0)
	v397 = base.AtomicRmwSub32(m, v17, v396, int32(-2147483648))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))) = uint8(v396)
	if base.Ui32(int32(1025)) <= base.Ui32(v51) {
		goto L115
	} else {
		goto L116
	}
L12:
	;
	v343 = l2
	goto L102
L13:
	;
	v322 = v271 + int32(32)
	v323 = int32(0)
	v326 = base.AtomicRmwCmpxchg32(m, v322, v323, v323, int32(3))
	if v326 != 0 {
		goto L93
	} else {
		goto L94
	}
L14:
	;
	v313 = int32(1)
	v315 = base.AtomicRmwAdd32(m, v308, int32(180), v313)
	v318 = base.AtomicRmwSub32(m, v17, int32(0), int32(-2147483648))
	v586 = v308 | v313
	goto L6
L15:
	;
	v32 = v26
	goto L18
L16:
	;
	goto L17
L17:
	;
	v51 = l1 & int32(-2)
	if v51 != 0 {
		goto L22
	} else {
		goto L23
	}
L18:
	;
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
	if v37 == l0 {
		v308 = v32
		goto L14
	} else {
		goto L20
	}
L19:
	;
	goto L17
L20:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	if v39 != 0 {
		v32 = v39
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v58 = int32(1)
	goto L25
L23:
	;
	v74 = v5
	goto L24
L24:
	;
	v78 = int32(18740096)
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18740096, 0, 1))))
	if v85&int32(15) == int32(0) {
		goto L31
	} else {
		goto L32
	}
L25:
	;
	if base.Ui32(int32(512)<<(uint(v58)%32)) < base.Ui32(v51) {
		v58 = v58 + int32(1)
		goto L25
	} else {
		goto L27
	}
L26:
	;
	v74 = v58
	goto L24
L27:
	;
	goto L26
L28:
	;
	v302 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	v308 = v248
	goto L14
L29:
	;
	if l1 != 0 {
		goto L87
	} else {
		goto L88
	}
L30:
	;
	if v226 == int32(0) {
		goto L29
	} else {
		goto L77
	}
L31:
	;
	v91 = int32(10)
	v93 = base.AtomicRmwCmpxchg32(m, v78, int32(4), int32(0), v91)
	v226 = v93 & v91
	goto L30
L32:
	;
	goto L33
L33:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740096, 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740096, 4, 4)))
	v99 = v97 & int32(1073741823)
	v100 = m.G1
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+int32(4))), 0, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 20, 4)))
	if v99 != v104 {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	v226 = v219
	goto L30
L35:
	;
	v219 = v213
	goto L34
L36:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740096, 16, 4))) = v189
	v192 = v103 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740096, 12, 4))) = v192
	v195 = int32(18740112)
	if v189 != v192 {
		goto L73
	} else {
		goto L74
	}
L37:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740096, 8, 4)))
	if v176 == int32(0) {
		v186 = v173
		goto L36
	} else {
		goto L69
	}
L38:
	;
	v129 = int32(56)
	if v99 == int32(1073741822) {
		v213 = v129
		goto L35
	} else {
		goto L45
	}
L39:
	;
	if v96&int32(8) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	if v96&int32(3) != int32(1) {
		goto L38
	} else {
		goto L43
	}
L41:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740096, 20, 4)))
	if int32(0) <= v110 {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740096, 20, 4))) = int32(0)
	v173 = v97 & int32(1073741824)
	goto L37
L43:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740096, 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v122) {
		v213 = int32(6)
		goto L35
	} else {
		goto L44
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740096, 20, 4))) = v122 + int32(1)
	v219 = int32(0)
	goto L34
L45:
	;
	if v99 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v96&int32(128) != 0 {
		goto L52
	} else {
		goto L53
	}
L47:
	;
	if v97 == int32(0) {
		goto L46
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v219 = int32(10)
	goto L34
L50:
	;
	if v96&int32(4) != 0 {
		goto L46
	} else {
		goto L51
	}
L51:
	;
	goto L49
L52:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 76, 4)))
	if v141 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	v154 = v104
	goto L54
L54:
	;
	v159 = base.AtomicRmwCmpxchg32(m, v78, int32(4), v97, v154|v97&int32(1073741824))
	if v97 != v159 {
		goto L61
	} else {
		goto L62
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 76, 4))) = int32(-12)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740096, 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 80, 4))) = int32(18740112)
	if v146 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v152 = v104 | int32(-2147483648)
	goto L60
L59:
	;
	v152 = v104
	goto L60
L60:
	;
	v154 = v152
	goto L54
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 80, 4))) = int32(0)
	v163 = int32(12)
	if v96&v163 == v163 {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	if v96&int32(8) == int32(0) {
		v186 = v97
		goto L36
	} else {
		goto L68
	}
L64:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740096, 8, 4)))
	if v167 != 0 {
		v213 = v129
		goto L35
	} else {
		goto L67
	}
L65:
	;
	goto L66
L66:
	;
	v219 = int32(10)
	goto L34
L67:
	;
	goto L66
L68:
	;
	v173 = v97
	goto L37
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 80, 4))) = int32(0)
	if v96&int32(4) != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v185 = int32(56)
	goto L72
L71:
	;
	v185 = int32(10)
	goto L72
L72:
	;
	v219 = v185
	goto L34
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189-int32(4))), 0, 4))) = v195
	goto L75
L74:
	;
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 72, 4))) = v195
	v201 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 80, 4))) = v201
	if v186 == v201 {
		v213 = v201
		goto L35
	} else {
		goto L76
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740096, 20, 4))) = int32(0)
	v213 = int32(62)
	goto L35
L77:
	;
	v229 = int32(-2147483648)
	v230 = int32(0)
	v231 = base.AtomicRmwSub32(m, v17, v230, v229)
	v233 = F___pthread_mutex_lock(m, int32(18740096))
	mBase = m.M
	v237 = base.AtomicRmwCmpxchg32(m, v17, v230, v230, v229)
	if v237 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	F__ZN15page_hash_latch15write_lock_waitEv(m, v17)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L9
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v240 == int32(0) {
		goto L29
	} else {
		goto L82
	}
L81:
	;
	goto L80
L82:
	;
	v248 = v240
	goto L83
L83:
	;
	v253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 8)))
	if v253 == l0 {
		goto L28
	} else {
		goto L85
	}
L84:
	;
	goto L29
L85:
	;
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 8, 4)))
	if v255 != 0 {
		v248 = v255
		goto L83
	} else {
		goto L86
	}
L86:
	;
	goto L84
L87:
	;
	v271 = (int32(0) - l1&int32(1)) & v15
	goto L89
L88:
	;
	v271 = v15
	goto L89
L89:
	;
	if v271 == int32(0) {
		goto L11
	} else {
		goto L90
	}
L90:
	;
	v274 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v274
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = l0
	v277 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v15, int32(16), 8))), uint64(v277))
	base.AtomicStore32_16(m, v15, int32(30), v274)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 2))) = uint16(v274)
	base.AtomicStore32_16(m, v15, int32(178), v74)
	v287 = int32(-2147483647)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v15, int32(180), 4))), uint32(v287))
	v290 = m.G1
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+int32(4))), 0, 4)))
	goto L91
L91:
	;
	v295 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v271, int32(164), 4)))))
	if v293 != v295 {
		goto L13
	} else {
		goto L92
	}
L92:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 160, 4))) = v297 + int32(1)
	goto L12
L93:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v322)
	mBase = m.M
	v328 = m.ExcPending
	if v328 != 0 {
		goto L9
	} else {
		goto L96
	}
L94:
	;
	goto L95
L95:
	;
	v331 = base.AtomicRmwOr32(m, v271, int32(156), int32(-2147483648))
	if v331 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	goto L95
L97:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v322, v331)
	mBase = m.M
	v333 = m.ExcPending
	if v333 != 0 {
		goto L9
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 160, 4))) = int32(1)
	v336 = int32(-1)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v271, int32(164), 4))), uint32(v336))
	goto L12
L100:
	;
	goto L99
L101:
	;
	v353 = base.AtomicRmwSub32(m, v17, int32(0), int32(-2147483648))
	F__Z17buf_LRU_add_blockP10buf_page_tb(m, v15, int32(1))
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L9
	} else {
		goto L105
	}
L102:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
	if v347 != 0 {
		v343 = v347 + int32(8)
		goto L102
	} else {
		goto L104
	}
L103:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4))) = v15
	goto L101
L104:
	;
	goto L103
L105:
	;
	if v51 == int32(0) {
		v552 = v15
		goto L10
	} else {
		goto L106
	}
L106:
	;
	v359 = int32(0)
	if base.Ui32(int32(1025)) <= base.Ui32(v51) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v368 = v359
	v369 = int32(1024)
	goto L110
L108:
	;
	v383 = v359
	goto L109
L109:
	;
	v389 = F__Z19buf_buddy_alloc_lowmPb(m, v383, int32(0))
	mBase = m.M
	v390 = m.ExcPending
	if v390 != 0 {
		goto L9
	} else {
		goto L113
	}
L110:
	;
	v373 = int32(1)
	v374 = v368 + v373
	v376 = v369 << (uint(v373) % 32)
	if base.Ui32(v376) < base.Ui32(v51) {
		v368 = v374
		v369 = v376
		goto L110
	} else {
		goto L112
	}
L111:
	;
	v383 = v374
	goto L109
L112:
	;
	goto L111
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 172, 4))) = v389
	F__Z23buf_unzip_LRU_add_blockP11buf_block_tm(m, v15, int32(1))
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L9
	} else {
		goto L114
	}
L114:
	;
	v552 = v15
	goto L10
L115:
	;
	v408 = int32(1024)
	v409 = v396
	goto L118
L116:
	;
	v424 = v396
	goto L117
L117:
	;
	v431 = F__Z19buf_buddy_alloc_lowmPb(m, v424, v13+int32(15))
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L9
	} else {
		goto L121
	}
L118:
	;
	v414 = int32(1)
	v415 = v409 + v414
	v417 = v408 << (uint(v414) % 32)
	if base.Ui32(v417) < base.Ui32(v51) {
		v408 = v417
		v409 = v415
		goto L118
	} else {
		goto L120
	}
L119:
	;
	v424 = v415
	goto L117
L120:
	;
	goto L119
L121:
	;
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 15, 1))))
	if v433 != int32(1) {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v512 = base.AtomicRmwAdd32(m, v443, int32(180), int32(1))
	v513 = int32(0)
	if base.Ui32(int32(1025)) <= base.Ui32(v51) {
		goto L142
	} else {
		goto L143
	}
L123:
	;
	v464 = F___wrap_calloc(m, int32(1), int32(200))
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L9
	} else {
		goto L130
	}
L124:
	;
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v436 == int32(0) {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v443 = v436
	goto L126
L126:
	;
	v449 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 8)))
	if v449 == l0 {
		goto L122
	} else {
		goto L128
	}
L127:
	;
	goto L123
L128:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 8, 4)))
	if v451 != 0 {
		v443 = v451
		goto L126
	} else {
		goto L129
	}
L129:
	;
	goto L127
L130:
	;
	v467 = v464 + int32(32)
	F__ZN8sux_lockI14ssux_lock_implILb1EEE4initEv(m, v467)
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L9
	} else {
		goto L131
	}
L131:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 8))) = l0
	v471 = int64(0)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v464, int32(16), 8))), uint64(v471))
	v474 = int32(0)
	base.AtomicStore32_16(m, v464, int32(30), v474)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 176, 2))) = uint16(v474)
	base.AtomicStore32_16(m, v464, int32(178), v74)
	v481 = int32(-2147483647)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v464, int32(180), 4))), uint32(v481))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 172, 4))) = v431
	F__ZN8sux_lockI14ssux_lock_implILb1EEE6x_lockEb(m, v467, int32(1))
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		goto L9
	} else {
		goto L132
	}
L132:
	;
	v488 = int32(0)
	v491 = base.AtomicRmwCmpxchg32(m, v17, v488, v488, int32(-2147483648))
	if v491 != 0 {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	F__ZN15page_hash_latch15write_lock_waitEv(m, v17)
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L9
	} else {
		goto L136
	}
L134:
	;
	goto L135
L135:
	;
	v496 = l2
	goto L138
L136:
	;
	goto L135
L137:
	;
	v506 = base.AtomicRmwSub32(m, v17, int32(0), int32(-2147483648))
	F__Z17buf_LRU_add_blockP10buf_page_tb(m, v464, int32(1))
	mBase = m.M
	v509 = m.ExcPending
	if v509 != 0 {
		goto L9
	} else {
		goto L141
	}
L138:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 4)))
	if v500 != 0 {
		v496 = v500 + int32(8)
		goto L138
	} else {
		goto L140
	}
L139:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 4))) = v464
	goto L137
L140:
	;
	goto L139
L141:
	;
	v552 = v464
	goto L10
L142:
	;
	v519 = int32(1024)
	v523 = v513
	goto L145
L143:
	;
	v538 = v513
	goto L144
L144:
	;
	F__Z18buf_buddy_free_lowPvm(m, v431, v538)
	mBase = m.M
	v543 = m.ExcPending
	if v543 != 0 {
		goto L9
	} else {
		goto L148
	}
L145:
	;
	v527 = int32(1)
	v528 = v523 + v527
	v530 = v519 << (uint(v527) % 32)
	if base.Ui32(v530) < base.Ui32(v51) {
		v519 = v530
		v523 = v528
		goto L145
	} else {
		goto L147
	}
L146:
	;
	v538 = v528
	goto L144
L147:
	;
	goto L146
L148:
	;
	v545 = F___pthread_mutex_unlock(m, int32(18740096))
	mBase = m.M
	v586 = v443 | int32(1)
	goto L6
L149:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL22check_skip_replicationP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7536, 4)))
	if v4 != 0 {
		v13 = int32(1930)
		v14 = int32(0)
		F_my_error(m, v13, v14, v14)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v21 = int32(1)
			return v21
		}
	} else {
		v6 = int32(0)
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10340, 4)))
		if v7&int32(1) == v6 {
			v21 = v6
			return v21
		} else {
			v13 = int32(1929)
			v14 = int32(0)
			F_my_error(m, v13, v14, v14)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				v21 = int32(1)
				return v21
			}
		}
	}
}
func F__ZL22create_json_schema_notP3THD(m *base.Module, l0 int32) int32 {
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
	var v24 int32
	_ = v24
	v3 = m.G0
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v6 = F_alloc_root(m, v4, int32(72))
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
			v16 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 44, 4))) = v16
			v18 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 1))) = uint8(v18)
			v20 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8))) = v20
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 4, 8))) = v20
			v24 = int32(18584248)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4))) = v24
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 48, 8))) = v20
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 24, 4))) = v18
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 64, 4))) = v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4))) = int32(16746728)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 56, 4))) = v24
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = int32(16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 40, 4))) = v6 + int32(36)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 60, 4))) = v6 + int32(56)
		} else {
		}
		return v6
	}
}
func F__ZL22get_schema_stat_recordP3THDP10TABLE_LISTP5TABLEbPK25st_mysql_const_lex_stringS7_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
	var v64 int64
	_ = v64
	var v67 int64
	_ = v67
	var v69 int64
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v162 int32
	_ = v162
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v191 int64
	_ = v191
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v224 int64
	_ = v224
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v354 int64
	_ = v354
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v366 int64
	_ = v366
	var v370 int32
	_ = v370
	var v377 int32
	_ = v377
	var v380 float64
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int64
	_ = v385
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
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
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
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
	var v486 int32
	_ = v486
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int64
	_ = v506
	var v508 int64
	_ = v508
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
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
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v570 int64
	_ = v570
	var v573 int32
	_ = v573
	var v582 int32
	_ = v582
	var v595 int64
	_ = v595
	var v596 int64
	_ = v596
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 244, 4)))
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return l3
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 260, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v25 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	F__Z26read_statistics_for_tablesP3THDP10TABLE_LISTb(m, l0, l1, int32(0))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v175 = v23
	goto L5
L5:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 648, 4)))
	if v176 == int32(0) {
		goto L1
	} else {
		goto L45
	}
L6:
	;
	return int32(0)
L7:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 320, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32, int32) int32)(m, v31, int32(30))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 284, 4)))
	if v46 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v175 = v174
	goto L5
L10:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 40, 4)))
	v49 = v47
	goto L12
L11:
	;
	v49 = int32(0)
	goto L12
L12:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2232, 4)))
	switch v50 - int32(2) {
	case 0, 2:
		goto L16
	default:
		goto L15
	}
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 392, 8))) = v69
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 660, 4)))
	if v71 != 0 {
		goto L23
	} else {
		goto L24
	}
L14:
	;
	v63 = int64(1)
	v64 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 8)))
	if base.Ui64(v64) <= base.Ui64(v63) {
		goto L20
	} else {
		goto L21
	}
L15:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v62 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 192, 8)))
	v69 = v62
	goto L13
L16:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 530, 1))))
	if v53 != int32(1) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	if v49 == int32(0) {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))))
	if v58 == int32(0) {
		goto L14
	} else {
		goto L19
	}
L19:
	;
	goto L15
L20:
	;
	v67 = v63
	goto L22
L21:
	;
	v67 = v64
	goto L22
L22:
	;
	v69 = v67
	goto L13
L23:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 192, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 392, 8))) = v73
	goto L25
L24:
	;
	goto L25
L25:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 644, 4)))
	if v75 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 112, 4)))
	v83 = v76
	goto L29
L27:
	;
	goto L28
L28:
	;
	goto L9
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 116, 4))) = int32(0)
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2232, 4)))
	switch v92 - int32(2) {
	case 0, 2:
		goto L33
	default:
		goto L32
	}
L30:
	;
	goto L28
L31:
	;
	v162 = v83 + int32(120)
	if base.Ui32(v162) < base.Ui32(v76+v75*int32(120)) {
		v83 = v162
		goto L29
	} else {
		goto L44
	}
L32:
	;
	v149 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 32, 1))) = uint8(v149)
	goto L31
L33:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 530, 1))))
	if v95 != int32(1) {
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 88, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	if v99 == int32(0) {
		goto L32
	} else {
		goto L35
	}
L35:
	;
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 32, 1))) = uint8(v102)
	if v102 != int32(1) {
		goto L31
	} else {
		goto L36
	}
L36:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 20, 4)))
	if v106 == int32(0) {
		goto L31
	} else {
		goto L37
	}
L37:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 72, 4)))
	v110 = int32(0)
	v114 = v109
	v116 = v110
	v117 = v110
	goto L38
L38:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 116, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 100, 2))))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v124<<(uint(int32(2))%32))), 0, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 116, 4)))
	if v129 == int32(0) {
		v142 = v117
		goto L40
	} else {
		goto L41
	}
L39:
	;
	goto L31
L40:
	;
	v146 = v116 + int32(1)
	if base.Ui32(v146) < base.Ui32(v106) {
		v114 = v114 + int32(28)
		v116 = v146
		v117 = v142
		goto L38
	} else {
		goto L43
	}
L41:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
	if base.F64_ne(base.F64_div(base.F64_convert_i32_u(v132), float64(100000)), float64(1)) != 0 {
		v142 = v117
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v140 = v117 | int32(1)<<(uint(v116)%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 116, 4))) = v140
	v142 = v140
	goto L40
L43:
	;
	goto L39
L44:
	;
	goto L30
L45:
	;
	v187 = v175
	v188 = v24
	v191 = int64(0)
	goto L46
L46:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 2, 1))))
	if v197&int32(8) != 0 {
		v582 = v187
		goto L48
	} else {
		goto L49
	}
L47:
	;
	goto L1
L48:
	;
	v595 = v191 + int64(1)
	v596 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 648, 4))))
	if base.Ui64(v595) < base.Ui64(v596) {
		v187 = v582
		v188 = v188 + int32(120)
		v191 = v595
		goto L46
	} else {
		goto L134
	}
L49:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 16, 4)))
	if v200 == int32(0) {
		v582 = v187
		goto L48
	} else {
		goto L50
	}
L50:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 72, 4)))
	v208 = base.I32_wrap_i64(v191)
	v212 = int32(0)
	v217 = v200
	v219 = v205
	v224 = int64(0)
	goto L51
L51:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v230 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 89, 1))))
	if base.Ui32(v230) <= base.Ui32(int32(1)) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v582 = v573
	goto L48
L53:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 424, 4)))
	if v234 != 0 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v562 = v217
	goto L55
L55:
	;
	v570 = v224 + int64(1)
	if base.Ui64(v570) < base.Ui64(base.I64_extend_i32_u(v562)) {
		v212 = v212 + int32(1)
		v217 = v562
		v219 = v219 + int32(28)
		v224 = v570
		goto L51
	} else {
		goto L133
	}
L56:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 288, 4)))
	base.MemoryCopy(m, v235, v236, v234)
	goto L58
L57:
	;
	goto L58
L58:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 48, 4)))
	v244 = m.T0[v243].(func(*base.Module, int32, int32, int32, int32) int32)(m, v239, int32(8609833), int32(3), v21)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L6
	} else {
		goto L59
	}
L59:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 4, 4)))
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 48, 4)))
	v252 = m.T0[v251].(func(*base.Module, int32, int32, int32, int32) int32)(m, v247, v248, v249, v21)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L6
	} else {
		goto L60
	}
L60:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 48, 4)))
	v260 = m.T0[v259].(func(*base.Module, int32, int32, int32, int32) int32)(m, v255, v256, v257, v21)
	mBase = m.M
	v261 = m.ExcPending
	if v261 != 0 {
		goto L6
	} else {
		goto L61
	}
L61:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 12, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
	v267 = int32(1)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 72, 4)))
	v273 = m.T0[v272].(func(*base.Module, int32, int64, int32) int32)(m, v263, base.I64_extend_i32_u((v264^int32(-1))&v267), v267)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L6
	} else {
		goto L62
	}
L62:
	;
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 16, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 48, 4)))
	v281 = m.T0[v280].(func(*base.Module, int32, int32, int32, int32) int32)(m, v276, v277, v278, v21)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L6
	} else {
		goto L63
	}
L63:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 20, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 56, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 60, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 48, 4)))
	v289 = m.T0[v288].(func(*base.Module, int32, int32, int32, int32) int32)(m, v284, v285, v286, v21)
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L6
	} else {
		goto L64
	}
L64:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 24, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 72, 4)))
	v298 = m.T0[v297].(func(*base.Module, int32, int64, int32) int32)(m, v292, v224+int64(1), int32(1))
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L6
	} else {
		goto L65
	}
L65:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 28, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	if v302 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v306 = v302 + int32(24)
	goto L68
L67:
	;
	v306 = int32(16835784)
	goto L68
L68:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 4, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 48, 4)))
	v311 = m.T0[v310].(func(*base.Module, int32, int32, int32, int32) int32)(m, v301, v307, v308, v21)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L6
	} else {
		goto L69
	}
L69:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v313 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 64, 4)))
	if v430 == int32(4) {
		goto L98
	} else {
		goto L99
	}
L71:
	;
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 468, 4)))
	v319 = m.T0[v318].(func(*base.Module, int32, int32, int32, int32) int32)(m, v313, v208, v212, int32(0))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L6
	} else {
		goto L73
	}
L72:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v354 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 644, 4))))
	if base.Ui64(v191) < base.Ui64(v354) {
		goto L80
	} else {
		goto L81
	}
L73:
	;
	if v319&int32(4) == int32(0) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 32, 4)))
	v331 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+int32(24))), 0, 2))))
	if v331&int32(128) != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v334 = int32(8794861)
	goto L77
L76:
	;
	v334 = int32(8799980)
	goto L77
L77:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 48, 4)))
	v338 = m.T0[v337].(func(*base.Module, int32, int32, int32, int32) int32)(m, v326, v334, int32(1), v21)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L6
	} else {
		goto L78
	}
L78:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 32, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 8, 4)))
	if v342 == int32(0) {
		goto L72
	} else {
		goto L79
	}
L79:
	;
	v345 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 1))))
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 102, 1))))
	v349 = v345 & (v346 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 1))) = uint8(v349)
	goto L72
L80:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 112, 4)))
	v357 = v356 + v208*int32(120)
	v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 32, 1))))
	if v358 == int32(1) {
		goto L85
	} else {
		goto L86
	}
L81:
	;
	goto L82
L82:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 52, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 4)))
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v423)), 48, 4)))
	v425 = m.T0[v424].(func(*base.Module, int32, int32, int32, int32) int32)(m, v420, int32(8739310), int32(6), v21)
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L6
	} else {
		goto L96
	}
L83:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 4)))
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 116, 4)))
	v410 = m.T0[v409].(func(*base.Module, int32, int32) int32)(m, v407, v208)
	mBase = m.M
	v411 = m.ExcPending
	if v411 != 0 {
		goto L6
	} else {
		goto L94
	}
L84:
	;
	if base.F64_eq(v380, float64(0)) != 0 {
		goto L83
	} else {
		goto L91
	}
L85:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 88, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4)))
	v366 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+v212<<(uint(int32(3))%32))), 0, 8)))
	v380 = base.F64_div(base.F64_convert_i64_u(v366), float64(100000))
	goto L84
L86:
	;
	goto L87
L87:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 80, 4)))
	if v370 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v380 = float64(0)
	goto L84
L89:
	;
	goto L90
L90:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370+v212<<(uint(int32(2))%32))), 0, 4)))
	v380 = base.F64_convert_i32_u(v377)
	goto L84
L91:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 36, 4)))
	v385 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 392, 8)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 72, 4)))
	v392 = m.T0[v391].(func(*base.Module, int32, int64, int32) int32)(m, v384, base.I64_trunc_sat_f64_u(base.F64_div(base.F64_convert_i64_u(v385), v380)), int32(1))
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L6
	} else {
		goto L92
	}
L92:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 36, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 8, 4)))
	if v396 == int32(0) {
		goto L83
	} else {
		goto L93
	}
L93:
	;
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 1))))
	v400 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 102, 1))))
	v403 = v399 & (v400 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 1))) = uint8(v403)
	goto L83
L94:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 52, 4)))
	v414 = F_strlen(m, v410)
	mBase = m.M
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 48, 4)))
	v417 = m.T0[v416].(func(*base.Module, int32, int32, int32, int32) int32)(m, v413, v410, v414, v21)
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L6
	} else {
		goto L95
	}
L95:
	;
	goto L70
L96:
	;
	goto L70
L97:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 48, 4)))
	v500 = F_strlen(m, v497)
	mBase = m.M
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 48, 4)))
	v503 = m.T0[v502].(func(*base.Module, int32, int32, int32, int32) int32)(m, v499, v497, v500, v21)
	mBase = m.M
	v504 = m.ExcPending
	if v504 != 0 {
		goto L6
	} else {
		goto L110
	}
L98:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	if v486 == int32(0) {
		v497 = int32(8736195)
		goto L97
	} else {
		goto L106
	}
L99:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	if v434 == int32(0) {
		v497 = int32(8736195)
		goto L97
	} else {
		goto L100
	}
L100:
	;
	v438 = v219 + int32(12)
	v439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4)))
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440)), 252, 4)))
	v444 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+int32(22))), 0, 2))))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441+v444<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4)))
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 228, 4)))
	v453 = m.T0[v452].(func(*base.Module, int32) int32)(m, v450)
	mBase = m.M
	v454 = m.ExcPending
	if v454 != 0 {
		goto L6
	} else {
		goto L101
	}
L101:
	;
	if v439 == v453 {
		goto L98
	} else {
		goto L102
	}
L102:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 40, 4)))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 0, 4)))
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 0, 4)))
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 444, 4)))
	v462 = m.T0[v461].(func(*base.Module, int32) int32)(m, v459)
	mBase = m.M
	v463 = m.ExcPending
	if v463 != 0 {
		goto L6
	} else {
		goto L103
	}
L103:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 88, 4)))
	v465 = base.I32_div_u_s(v458, v464)
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 4)))
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v468)), 72, 4)))
	v470 = m.T0[v469].(func(*base.Module, int32, int64, int32) int32)(m, v457, base.I64_extend_i32_u(v465), int32(1))
	mBase = m.M
	v471 = m.ExcPending
	if v471 != 0 {
		goto L6
	} else {
		goto L104
	}
L104:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 40, 4)))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 8, 4)))
	if v474 == int32(0) {
		goto L98
	} else {
		goto L105
	}
L105:
	;
	v477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 1))))
	v478 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v473)), 102, 1))))
	v481 = v477 & (v478 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 1))) = uint8(v481)
	goto L98
L106:
	;
	v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v486)), 96, 1))))
	if v491&int32(1) != 0 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v494 = int32(8951523)
	goto L109
L108:
	;
	v494 = int32(8736195)
	goto L109
L109:
	;
	v497 = v494
	goto L97
L110:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v506 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 644, 4))))
	if base.Ui64(v506) <= base.Ui64(v191) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v521 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 1, 1))))
	if v521&int32(16) != 0 {
		goto L115
	} else {
		goto L116
	}
L112:
	;
	v508 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 376, 8)))
	if v508&(int64(1)<<(uint(v191)%64)) != int64(0) {
		goto L111
	} else {
		goto L113
	}
L113:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 56, 4)))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 48, 4)))
	v518 = m.T0[v517].(func(*base.Module, int32, int32, int32, int32) int32)(m, v513, int32(8686470), int32(8), v21)
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L6
	} else {
		goto L114
	}
L114:
	;
	goto L111
L115:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 60, 4)))
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 100, 4)))
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 104, 4)))
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 0, 4)))
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 48, 4)))
	v530 = m.T0[v529].(func(*base.Module, int32, int32, int32, int32) int32)(m, v525, v526, v527, v21)
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L6
	} else {
		goto L118
	}
L116:
	;
	goto L117
L117:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v533)), 64, 4)))
	v537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 34, 1))))
	if v537 != 0 {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	goto L117
L119:
	;
	v538 = int32(8736195)
	goto L121
L120:
	;
	v538 = int32(8748855)
	goto L121
L121:
	;
	if v537 != 0 {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v541 = int32(3)
	goto L124
L123:
	;
	v541 = int32(2)
	goto L124
L124:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v534)), 0, 4)))
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 48, 4)))
	v546 = m.T0[v545].(func(*base.Module, int32, int32, int32, int32) int32)(m, v534, v538, v541, v543)
	mBase = m.M
	v547 = m.ExcPending
	if v547 != 0 {
		goto L6
	} else {
		goto L125
	}
L125:
	;
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 116, 4)))
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 64, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 8, 4)))
	if v550 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v551 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 1))))
	v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 102, 1))))
	v555 = v551 & (v552 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 1))) = uint8(v555)
	goto L128
L127:
	;
	goto L128
L128:
	;
	v557 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, l2)
	mBase = m.M
	v558 = m.ExcPending
	if v558 != 0 {
		goto L6
	} else {
		goto L129
	}
L129:
	;
	if v557 != 0 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	return int32(1)
L131:
	;
	goto L132
L132:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 16, 4)))
	v562 = v561
	goto L55
L133:
	;
	goto L52
L134:
	;
	goto L47
}
func F__ZL22join_hlindex_read_nextP11READ_RECORD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = F__Z15mhnsw_read_nextP5TABLE(m, v3)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 == int32(0) {
			return int32(0)
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v13 = F__Z12report_errorP5TABLEi(m, v12, v4)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				return v13
			}
		}
	}
}
func F__ZL22my_malloc_size_cb_funcxc(m *base.Module, l0 int64, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int64
	_ = v18
	var v21 int64
	_ = v21
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v189 int64
	_ = v189
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int64
	_ = v264
	var v269 int32
	_ = v269
	var v271 int64
	_ = v271
	v6 = m.G0
	v8 = v6 - int32(352)
	m.G0 = v8
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	if l1 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v8 + int32(352)
	return
L2:
	;
	if v13 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L3:
	;
	if v13 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3920, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3920, 8))) = v18 + l0
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3904, 8)))
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3920, 8)))
	if v21 < v22 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3920, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3904, 8))) = v24
	goto L7
L6:
	;
	goto L7
L7:
	;
	if l0 <= int64(0) {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1992, 8)))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3920, 8)))
	if v29 <= v28 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10404, 4)))
	if v31 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16248, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 556, 4)))
	if v33 != 0 {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v35 = v13 + int32(5244)
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	if v42&int32(15) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v183 != 0 {
		goto L1
	} else {
		goto L59
	}
L13:
	;
	v48 = int32(10)
	v50 = base.AtomicRmwCmpxchg32(m, v35, int32(4), int32(0), v48)
	v183 = v50 & v48
	goto L12
L14:
	;
	goto L15
L15:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v56 = v54 & int32(1073741823)
	v57 = m.G1
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(4))), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 20, 4)))
	if v56 != v61 {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v183 = v176
	goto L12
L17:
	;
	v176 = v170
	goto L16
L18:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4))) = v146
	v149 = v60 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v149
	v152 = v13 + int32(5260)
	if v146 != v149 {
		goto L55
	} else {
		goto L56
	}
L19:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	if v133 == int32(0) {
		v143 = v130
		goto L18
	} else {
		goto L51
	}
L20:
	;
	v86 = int32(56)
	if v56 == int32(1073741822) {
		v170 = v86
		goto L17
	} else {
		goto L27
	}
L21:
	;
	if v53&int32(8) == int32(0) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	if v53&int32(3) != int32(1) {
		goto L20
	} else {
		goto L25
	}
L23:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
	if int32(0) <= v67 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4))) = int32(0)
	v130 = v54 & int32(1073741824)
	goto L19
L25:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v79) {
		v170 = int32(6)
		goto L17
	} else {
		goto L26
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4))) = v79 + int32(1)
	v176 = int32(0)
	goto L16
L27:
	;
	if v56 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v53&int32(128) != 0 {
		goto L34
	} else {
		goto L35
	}
L29:
	;
	if v54 == int32(0) {
		goto L28
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v176 = int32(10)
	goto L16
L32:
	;
	if v53&int32(4) != 0 {
		goto L28
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 76, 4)))
	if v98 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v111 = v61
	goto L36
L36:
	;
	v116 = base.AtomicRmwCmpxchg32(m, v35, int32(4), v54, v111|v54&int32(1073741824))
	if v54 != v116 {
		goto L43
	} else {
		goto L44
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 76, 4))) = int32(-12)
	goto L39
L38:
	;
	goto L39
L39:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 80, 4))) = v13 + int32(5260)
	if v103 != 0 {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v109 = v61 | int32(-2147483648)
	goto L42
L41:
	;
	v109 = v61
	goto L42
L42:
	;
	v111 = v109
	goto L36
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 80, 4))) = int32(0)
	v120 = int32(12)
	if v53&v120 == v120 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	if v53&int32(8) == int32(0) {
		v143 = v54
		goto L18
	} else {
		goto L50
	}
L46:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	if v124 != 0 {
		v170 = v86
		goto L17
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v176 = int32(10)
	goto L16
L49:
	;
	goto L48
L50:
	;
	v130 = v54
	goto L19
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 80, 4))) = int32(0)
	if v53&int32(4) != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v142 = int32(56)
	goto L54
L53:
	;
	v142 = int32(10)
	goto L54
L54:
	;
	v176 = v142
	goto L16
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146-int32(4))), 0, 4))) = v152
	goto L57
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 72, 4))) = v152
	v158 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 80, 4))) = v158
	if v143 == v158 {
		v170 = v158
		goto L17
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4))) = int32(0)
	v170 = int32(62)
	goto L17
L59:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10404, 4)))
	if base.Ui32(v184) <= base.Ui32(int32(4)) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10404, 4))) = int32(4)
	goto L62
L61:
	;
	goto L62
L62:
	;
	v189 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1992, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = v189
	v197 = F_my_snprintf(m, v8+int32(288), int32(50), int32(8425255), v8+int32(16))
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	return
L64:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2516, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 1160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v8 + int32(288)
	v208 = F_my_snprintf(m, v8+int32(32), int32(256), v201, v8)
	mBase = m.M
	v209 = m.ExcPending
	if v209 != 0 {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10404, 4)))
	if base.Ui32(int32(4)) < base.Ui32(v210) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v260 = F___pthread_mutex_unlock(m, v35)
	mBase = m.M
	goto L1
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10404, 4))) = int32(4)
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10408, 4)))
	if v215 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v220 = F_my_malloc(m, int32(260), int32(16))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L63
	} else {
		goto L71
	}
L69:
	;
	v225 = v215
	goto L70
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = int32(1290)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10408, 4)))
	goto L75
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10408, 4))) = v220
	if v220 == int32(0) {
		goto L66
	} else {
		goto L72
	}
L72:
	;
	v225 = v220
	goto L70
L73:
	;
	goto L66
L74:
	;
	goto L73
L75:
	;
	v235 = v228 + int32(4)
	v236 = v8 + int32(32)
	v237 = int32(255)
	goto L78
L77:
	;
	v253 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 1))) = uint8(v253)
	goto L74
L78:
	;
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 1))) = uint8(v239)
	if v239 == int32(0) {
		goto L74
	} else {
		goto L80
	}
L79:
	;
	goto L77
L80:
	;
	v243 = int32(1)
	v244 = v235 + v243
	v248 = v237 - v243
	if v248 != 0 {
		v235 = v244
		v236 = v236 + v243
		v237 = v248
		goto L78
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4))) = int32(27403792)
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 4)))
	v271 = base.AtomicRmwAdd64(m, v269, int32(0), l0)
	goto L1
L83:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 7189, 1))))
	if v263 != 0 {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	v264 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3928, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3928, 8))) = v264 + l0
	goto L1
}
func F__ZL22send_read_only_warningP3THDPK25st_mysql_const_lex_stringS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	v6 = m.G0
	v8 = v6 - int32(528)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l3
	v14 = F_my_snprintf(m, v8+int32(16), int32(512), l1, v8)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2488, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4)))
		v24 = m.T0[v23].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v16, v17, v19, v21)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2488, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 84, 4)))
			v34 = m.T0[v33].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, v8+int32(16), v14, v29, v31)
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				m.G0 = v8 + int32(528)
				return
			}
		}
	}
}
func F__ZL22show_table_definitionsP3THDP17st_mysql_show_varPvP17system_status_var13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(3)
	v10 = int32(0)
	v11 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27749888), int32(0), 4)))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v11
	return v10
}
func F__ZL22tc_collect_used_sharesPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	v3 = int32(0)
	v8 = l0 + int32(400)
	v9 = F___pthread_mutex_lock(m, v8)
	mBase = m.M
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	if v10 == v3 {
		v36 = v3
		v37 = F___pthread_mutex_unlock(m, v8)
		mBase = m.M
		return v36
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 727, 1))))
		if v14 != 0 {
			v36 = v3
			v37 = F___pthread_mutex_unlock(m, v8)
			mBase = m.M
			return v36
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
			switch v15 {
			case 0:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = v10 + int32(1)
				v29 = F_insert_dynamic(m, l1, l0+int32(396))
				mBase = m.M
				v32 = m.ExcPending
				if v32 != 0 {
					return int32(0)
				} else {
					v36 = base.B2i32(v29 != int32(0))
					v37 = F___pthread_mutex_unlock(m, v8)
					mBase = m.M
					return v36
				}
			case 1:
				v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 724, 1))))
				if v16 != 0 {
					v36 = v3
					v37 = F___pthread_mutex_unlock(m, v8)
					mBase = m.M
					return v36
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					if v17 == int32(2) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = v10 + int32(1)
						v29 = F_insert_dynamic(m, l1, l0+int32(396))
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							v36 = base.B2i32(v29 != int32(0))
							v37 = F___pthread_mutex_unlock(m, v8)
							mBase = m.M
							return v36
						}
					} else {
						v36 = v3
						v37 = F___pthread_mutex_unlock(m, v8)
						mBase = m.M
						return v36
					}
				}
			case 2:
				v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 724, 1))))
				if v20 != 0 {
					v36 = v3
					v37 = F___pthread_mutex_unlock(m, v8)
					mBase = m.M
					return v36
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
					if v21 == int32(2) {
						v36 = v3
						v37 = F___pthread_mutex_unlock(m, v8)
						mBase = m.M
						return v36
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = v10 + int32(1)
						v29 = F_insert_dynamic(m, l1, l0+int32(396))
						mBase = m.M
						v32 = m.ExcPending
						if v32 != 0 {
							return int32(0)
						} else {
							v36 = base.B2i32(v29 != int32(0))
							v37 = F___pthread_mutex_unlock(m, v8)
							mBase = m.M
							return v36
						}
					}
				}
			default:
				v36 = v3
				v37 = F___pthread_mutex_unlock(m, v8)
				mBase = m.M
				return v36
			}
		}
	}
}
func F__ZL22temp_file_size_cb_funcP17tmp_file_trackingi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int64
	_ = v8
	var v9 int64
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v30 int64
	_ = v30
	var v34 int64
	_ = v34
	var v36 int64
	_ = v36
	var v42 int64
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v51 int64
	_ = v51
	var v52 int64
	_ = v52
	var v53 int64
	_ = v53
	var v59 int64
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v69 int64
	_ = v69
	var v73 int64
	_ = v73
	var v77 int64
	_ = v77
	var v80 int64
	_ = v80
	var v83 int64
	_ = v83
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v10 = m.G1
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(372))), 0, 4)))
	if v13 == int32(0) {
		return int32(0)
	} else {
		v18 = v9 - v8
		v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 7189, 1))))
		if v19 == int32(1) {
			v24 = F___pthread_mutex_lock(m, v13+int32(5216))
			mBase = m.M
		} else {
		}
		v27 = base.AtomicRmwAdd64(m, int32(0), int32(27395872), v18)
		if v18 <= int64(0) {
			v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3912, 8)))
			v73 = v30 + v18
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3912, 8))) = v73
			v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8)))
			if base.Ui64(v77) < base.Ui64(v73) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8))) = v73
			} else {
			}
			v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8)))
			if base.Ui64(v80) < base.Ui64(v73) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8))) = v73
			} else {
			}
			v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v83
			v89 = int32(0)
		} else {
			v34 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27395872), int32(0), 8)))))
			if l1 != 0 {
				v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3912, 8)))
				v52 = v51 + v18
				if l1 != 0 {
					v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8)))
					if base.Ui64(v34) <= base.Ui64(v69) {
						v73 = v52
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8))) = v34
						v73 = v52
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3912, 8))) = v73
					v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8)))
					if base.Ui64(v77) < base.Ui64(v73) {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8))) = v73
					} else {
					}
					v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8)))
					if base.Ui64(v80) < base.Ui64(v73) {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8))) = v73
					} else {
					}
					v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v83
					v89 = int32(0)
				} else {
					v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2032, 8)))
					if base.Ui64(v52) <= base.Ui64(v53) {
						v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8)))
						if base.Ui64(v34) <= base.Ui64(v69) {
							v73 = v52
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8))) = v34
							v73 = v52
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3912, 8))) = v73
						v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8)))
						if base.Ui64(v77) < base.Ui64(v73) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8))) = v73
						} else {
						}
						v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8)))
						if base.Ui64(v80) < base.Ui64(v73) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8))) = v73
						} else {
						}
						v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v83
						v89 = int32(0)
					} else {
						if v53 == int64(0) {
							v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8)))
							if base.Ui64(v34) <= base.Ui64(v69) {
								v73 = v52
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8))) = v34
								v73 = v52
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3912, 8))) = v73
							v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8)))
							if base.Ui64(v77) < base.Ui64(v73) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8))) = v73
							} else {
							}
							v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8)))
							if base.Ui64(v80) < base.Ui64(v73) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8))) = v73
							} else {
							}
							v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v83
							v89 = int32(0)
						} else {
							v59 = base.AtomicRmwSub64(m, int32(0), int32(27395872), v18)
							v60 = m.G1
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(368))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(51)
							v89 = int32(41)
						}
					}
				}
			} else {
				v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395864, 0, 8)))
				if base.Ui64(v34) <= base.Ui64(v36) {
					v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3912, 8)))
					v52 = v51 + v18
					if l1 != 0 {
						v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8)))
						if base.Ui64(v34) <= base.Ui64(v69) {
							v73 = v52
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8))) = v34
							v73 = v52
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3912, 8))) = v73
						v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8)))
						if base.Ui64(v77) < base.Ui64(v73) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8))) = v73
						} else {
						}
						v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8)))
						if base.Ui64(v80) < base.Ui64(v73) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8))) = v73
						} else {
						}
						v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v83
						v89 = int32(0)
					} else {
						v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2032, 8)))
						if base.Ui64(v52) <= base.Ui64(v53) {
							v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8)))
							if base.Ui64(v34) <= base.Ui64(v69) {
								v73 = v52
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8))) = v34
								v73 = v52
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3912, 8))) = v73
							v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8)))
							if base.Ui64(v77) < base.Ui64(v73) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8))) = v73
							} else {
							}
							v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8)))
							if base.Ui64(v80) < base.Ui64(v73) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8))) = v73
							} else {
							}
							v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v83
							v89 = int32(0)
						} else {
							if v53 == int64(0) {
								v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8)))
								if base.Ui64(v34) <= base.Ui64(v69) {
									v73 = v52
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8))) = v34
									v73 = v52
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3912, 8))) = v73
								v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8)))
								if base.Ui64(v77) < base.Ui64(v73) {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8))) = v73
								} else {
								}
								v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8)))
								if base.Ui64(v80) < base.Ui64(v73) {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8))) = v73
								} else {
								}
								v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v83
								v89 = int32(0)
							} else {
								v59 = base.AtomicRmwSub64(m, int32(0), int32(27395872), v18)
								v60 = m.G1
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(368))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(51)
								v89 = int32(41)
							}
						}
					}
				} else {
					if v36 == int64(0) {
						v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3912, 8)))
						v52 = v51 + v18
						if l1 != 0 {
							v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8)))
							if base.Ui64(v34) <= base.Ui64(v69) {
								v73 = v52
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8))) = v34
								v73 = v52
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3912, 8))) = v73
							v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8)))
							if base.Ui64(v77) < base.Ui64(v73) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8))) = v73
							} else {
							}
							v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8)))
							if base.Ui64(v80) < base.Ui64(v73) {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8))) = v73
							} else {
							}
							v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v83
							v89 = int32(0)
						} else {
							v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2032, 8)))
							if base.Ui64(v52) <= base.Ui64(v53) {
								v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8)))
								if base.Ui64(v34) <= base.Ui64(v69) {
									v73 = v52
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8))) = v34
									v73 = v52
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3912, 8))) = v73
								v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8)))
								if base.Ui64(v77) < base.Ui64(v73) {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8))) = v73
								} else {
								}
								v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8)))
								if base.Ui64(v80) < base.Ui64(v73) {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8))) = v73
								} else {
								}
								v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v83
								v89 = int32(0)
							} else {
								if v53 == int64(0) {
									v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8)))
									if base.Ui64(v34) <= base.Ui64(v69) {
										v73 = v52
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27403760, 0, 8))) = v34
										v73 = v52
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3912, 8))) = v73
									v77 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8)))
									if base.Ui64(v77) < base.Ui64(v73) {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 3896, 8))) = v73
									} else {
									}
									v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8)))
									if base.Ui64(v80) < base.Ui64(v73) {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10264, 8))) = v73
									} else {
									}
									v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v83
									v89 = int32(0)
								} else {
									v59 = base.AtomicRmwSub64(m, int32(0), int32(27395872), v18)
									v60 = m.G1
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(368))), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(51)
									v89 = int32(41)
								}
							}
						}
					} else {
						v42 = base.AtomicRmwSub64(m, int32(0), int32(27395872), v18)
						v43 = m.G1
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(368))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(51)
						v89 = int32(42)
					}
				}
			}
		}
		v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 7189, 1))))
		if v90 == int32(1) {
			v95 = F___pthread_mutex_unlock(m, v13+int32(5216))
			mBase = m.M
		} else {
		}
		return v89
	}
}
