package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_walk_and_match_1(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v22 int32
	_ = v22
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v115 int32
	_ = v115
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int64
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v172 int64
	_ = v172
	var v173 int32
	_ = v173
	var v174 int64
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v245 float64
	_ = v245
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v262 float64
	_ = v262
	var v264 int32
	_ = v264
	var v265 int64
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int64
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v368 int32
	_ = v368
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 float32
	_ = v379
	var v382 int64
	_ = v382
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v402 float64
	_ = v402
	var v403 int32
	_ = v403
	var v404 float64
	_ = v404
	var v406 float64
	_ = v406
	var v412 float64
	_ = v412
	var v414 float64
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int64
	_ = v417
	var v419 int32
	_ = v419
	var v420 int64
	_ = v420
	var v426 float64
	_ = v426
	var v427 float64
	_ = v427
	var v428 float64
	_ = v428
	var v431 float64
	_ = v431
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v504 int32
	_ = v504
	var v511 float64
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 float64
	_ = v527
	var v529 int32
	_ = v529
	var v530 int64
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v540 int32
	_ = v540
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v561 int32
	_ = v561
	var v567 int32
	_ = v567
	var v571 int32
	_ = v571
	var v574 int64
	_ = v574
	var v575 int32
	_ = v575
	var v576 int64
	_ = v576
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v630 float64
	_ = v630
	var v651 int32
	_ = v651
	v22 = m.G0
	v24 = v22 - int32(32)
	m.G0 = v24
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 576, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 420, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = base.F64_convert_i32_u(l1)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v36 = F__ft_make_key(m, v26, v34, v31, l0, int64(0))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v41 = v36 - int32(4)
	v44 = v29 + v30*int32(68)
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 644, 1))))
	if v45 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 792, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v50 = v46 + v47*int32(36)
	v53 = F___pthread_rwlock_tryrdlock(m, v50)
	mBase = m.M
	if v53 != int32(10) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	goto L5
L5:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 128, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+v124<<(uint(int32(3))%32))), 0, 8)))
	v129 = F__mi_search(m, v26, v44, v31, v41, int32(1), v128)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L1
	} else {
		goto L32
	}
L6:
	;
	goto L5
L7:
	;
	goto L6
L8:
	;
	v58 = int32(-100)
	goto L9
L9:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v60 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v73 = F___pthread_rwlock_tryrdlock(m, v50)
	mBase = m.M
	if v73 != int32(10) {
		goto L7
	} else {
		goto L17
	}
L11:
	;
	goto L10
L12:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	if v63 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v64 = base.AtomicFence(m)
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v65 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	if v68 != 0 {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v69 = base.AtomicFence(m)
	v71 = v58 + int32(2)
	if v71 != 0 {
		v58 = v71
		goto L9
	} else {
		goto L16
	}
L16:
	;
	goto L11
L17:
	;
	goto L18
L18:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v80 = int32(2147483647)
	if v79&v80 != v80 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L7
L20:
	;
	v115 = F___pthread_rwlock_tryrdlock(m, v50)
	mBase = m.M
	if v115 == int32(10) {
		goto L18
	} else {
		goto L30
	}
L21:
	;
	goto L22
L22:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	v91 = base.AtomicRmwCmpxchg32(m, v50, int32(4), v87, v87+int32(1))
	if v87 != v91 {
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v93 = int32(-1)
	v95 = base.AtomicRmwCmpxchg32(m, v50, int32(0), v79, v93)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 8, 4)))
	v98 = F___timedwait(m, v50, v93)
	mBase = m.M
	goto L25
L24:
	;
	goto L23
L25:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	v106 = base.AtomicRmwCmpxchg32(m, v50, int32(4), v102, v102-int32(1))
	if v102 != v106 {
		goto L25
	} else {
		goto L27
	}
L26:
	;
	if v98 == int32(0) {
		goto L20
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	if v98 != int32(27) {
		goto L7
	} else {
		goto L29
	}
L29:
	;
	goto L20
L30:
	;
	goto L19
L31:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 644, 1))))
	if v203 != 0 {
		goto L40
	} else {
		goto L41
	}
L32:
	;
	if v129 != 0 {
		v183 = int32(0)
		v195 = int32(0)
		goto L31
	} else {
		goto L33
	}
L33:
	;
	goto L34
L34:
	;
	v154 = int32(1)
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 316, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v156+(int32(-4)-v28))), 0, 4)))
	v165 = int32(8)
	v169 = int32(base.Ui32((v159^base.I32_rotr(v159, int32(16)))&int32(-16711936))>>(uint(v165)%32)) ^ base.I32_rotr(v159, v165)
	if v169 <= int32(0) {
		v183 = v169
		v195 = v154
		goto L31
	} else {
		goto L36
	}
L35:
	;
	v183 = v169
	v195 = int32(0)
	goto L31
L36:
	;
	v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 224, 8)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 40, 8)))
	if base.Ui64(v172) < base.Ui64(v174) {
		v183 = v169
		v195 = v154
		goto L31
	} else {
		goto L37
	}
L37:
	;
	v177 = F__mi_search_next(m, v26, v44, v155, v156, int32(8), v128)
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L1
	} else {
		goto L38
	}
L38:
	;
	if v177 == int32(0) {
		goto L34
	} else {
		goto L39
	}
L39:
	;
	goto L35
L40:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 792, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v208 = v204 + v205*int32(36)
	goto L44
L41:
	;
	goto L42
L42:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 308, 4))) = v241 | int32(2)
	v245 = float64(1)
	if v195 == int32(0) {
		v630 = v245
		goto L57
	} else {
		goto L58
	}
L43:
	;
	goto L42
L44:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 4, 4)))
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4)))
	v220 = int32(1)
	v224 = v219 & int32(2147483647)
	if v224 != v220 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	if v231 != 0 {
		goto L53
	} else {
		goto L54
	}
L46:
	;
	v227 = v219 - v220
	goto L48
L47:
	;
	v227 = int32(0)
	goto L48
L48:
	;
	if v224 != int32(2147483647) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v231 = v227
	goto L51
L50:
	;
	v231 = int32(0)
	goto L51
L51:
	;
	v233 = base.AtomicRmwCmpxchg32(m, v208, int32(0), v219, v231)
	if v233 != v219 {
		goto L44
	} else {
		goto L52
	}
L52:
	;
	goto L45
L53:
	;
	goto L43
L54:
	;
	v235 = int32(0)
	if base.B2i32(v218 == v235)&base.B2i32(v235 <= v219) != 0 {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	F___wasilibc_futex_wake_wasix(m, v208, v224)
	mBase = m.M
	goto L53
L56:
	;
	m.G0 = v24 + int32(32)
	return v651
L57:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v630
	v651 = int32(0)
	goto L56
L58:
	;
	v256 = v183
	v260 = int32(0)
	v262 = v245
	v264 = v44
	v265 = v128
	v266 = v31
	v267 = v41
	goto L59
L59:
	;
	if v267 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4)))
	v278 = int32(1)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 316, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 108, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 8, 4)))
	v288 = m.T0[v287].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v276, v277+v278, v280+(int32(-5)-v28), v266+v278, v267-v278)
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L1
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	if v256 < int32(0) {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	if v288 != 0 {
		v630 = v262
		goto L57
	} else {
		goto L65
	}
L65:
	;
	goto L63
L66:
	;
	v540 = v525
	goto L158
L67:
	;
	if v260 != 0 {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	goto L69
L69:
	;
	v379 = base.F32_reinterpret_i32(v256)
	if base.F32_eq(v379, float32(0)) != 0 {
		v651 = v260
		goto L56
	} else {
		goto L102
	}
L70:
	;
	v651 = int32(1)
	goto L56
L71:
	;
	goto L72
L72:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v296 = v294 + int32(352)
	v297 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 224, 8)))
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 644, 1))))
	if v298 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 792, 4)))
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v303 = v299 + v300*int32(36)
	v306 = F___pthread_rwlock_tryrdlock(m, v303)
	mBase = m.M
	if v306 != int32(10) {
		goto L77
	} else {
		goto L78
	}
L74:
	;
	goto L75
L75:
	;
	v376 = F__mi_search_first(m, v26, v296, v297)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L1
	} else {
		goto L101
	}
L76:
	;
	goto L75
L77:
	;
	goto L76
L78:
	;
	v311 = int32(-100)
	goto L79
L79:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	if v313 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v326 = F___pthread_rwlock_tryrdlock(m, v303)
	mBase = m.M
	if v326 != int32(10) {
		goto L77
	} else {
		goto L87
	}
L81:
	;
	goto L80
L82:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4)))
	if v316 != 0 {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v317 = base.AtomicFence(m)
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	if v318 == int32(0) {
		goto L81
	} else {
		goto L84
	}
L84:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4)))
	if v321 != 0 {
		goto L81
	} else {
		goto L85
	}
L85:
	;
	v322 = base.AtomicFence(m)
	v324 = v311 + int32(2)
	if v324 != 0 {
		v311 = v324
		goto L79
	} else {
		goto L86
	}
L86:
	;
	goto L81
L87:
	;
	goto L88
L88:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	v333 = int32(2147483647)
	if v332&v333 != v333 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	goto L77
L90:
	;
	v368 = F___pthread_rwlock_tryrdlock(m, v303)
	mBase = m.M
	if v368 == int32(10) {
		goto L88
	} else {
		goto L100
	}
L91:
	;
	goto L92
L92:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4)))
	v344 = base.AtomicRmwCmpxchg32(m, v303, int32(4), v340, v340+int32(1))
	if v340 != v344 {
		goto L92
	} else {
		goto L94
	}
L93:
	;
	v346 = int32(-1)
	v348 = base.AtomicRmwCmpxchg32(m, v303, int32(0), v332, v346)
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 8, 4)))
	v351 = F___timedwait(m, v303, v346)
	mBase = m.M
	goto L95
L94:
	;
	goto L93
L95:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 4, 4)))
	v359 = base.AtomicRmwCmpxchg32(m, v303, int32(4), v355, v355-int32(1))
	if v355 != v359 {
		goto L95
	} else {
		goto L97
	}
L96:
	;
	if v351 == int32(0) {
		goto L90
	} else {
		goto L98
	}
L97:
	;
	goto L96
L98:
	;
	if v351 != int32(27) {
		goto L77
	} else {
		goto L99
	}
L99:
	;
	goto L90
L100:
	;
	goto L89
L101:
	;
	v525 = v376
	v526 = int32(0)
	v527 = v262
	v529 = v296
	v530 = v297
	v531 = v266 + v267
	v532 = int32(0)
	goto L66
L102:
	;
	v382 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 224, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8))) = v382
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 300, 4)))
	v386 = F_tree_insert(m, l2+int32(16), v24, int32(0), v385)
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L1
	} else {
		goto L103
	}
L103:
	;
	if v386 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v651 = int32(1)
	goto L56
L105:
	;
	goto L106
L106:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 276, 4)))
	if v391 != 0 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 8, 4)))
	if v395&int32(2147483647) == int32(1) {
		goto L112
	} else {
		goto L113
	}
L108:
	;
	v394 = v391 + v386
	goto L107
L109:
	;
	goto L110
L110:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 12, 4)))
	v394 = v393
	goto L107
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 16, 4))) = l0
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 24, 8))) = base.F64_promote_f32(v379)
	v412 = float64(0)
	v414 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 4, 4)))
	v417 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v416)), 0, 8)))
	v419 = v260 + int32(1)
	v420 = base.I64_extend_i32_u(v419)
	if base.Ui64(v420) < base.Ui64(v417) {
		goto L115
	} else {
		goto L116
	}
L112:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 8))) = int64(0)
	goto L111
L113:
	;
	goto L114
L114:
	;
	v402 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 24, 8)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 16, 4)))
	v404 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 8, 8)))
	v406 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 8))) = base.F64_add(base.F64_mul(v402, v404), v406)
	goto L111
L115:
	;
	v426 = F_log(m, base.F64_div(base.F64_convert_i64_u(v417-v420), base.F64_convert_i32_u(v419)))
	mBase = m.M
	v427 = v426
	goto L117
L116:
	;
	v427 = v412
	goto L117
L117:
	;
	v428 = base.F64_mul(v414, v427)
	if base.F64_lt(v428, float64(0)) != 0 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v431 = v412
	goto L120
L119:
	;
	v431 = v428
	goto L120
L120:
	;
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 644, 1))))
	if v434 != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 792, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v439 = v435 + v436*int32(36)
	v442 = F___pthread_rwlock_tryrdlock(m, v439)
	mBase = m.M
	if v442 != int32(10) {
		goto L125
	} else {
		goto L126
	}
L122:
	;
	goto L123
L123:
	;
	if base.Ui32(int32(2000000)) < base.Ui32(v419) {
		goto L149
	} else {
		goto L150
	}
L124:
	;
	goto L123
L125:
	;
	goto L124
L126:
	;
	v447 = int32(-100)
	goto L127
L127:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4)))
	if v449 == int32(0) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	v462 = F___pthread_rwlock_tryrdlock(m, v439)
	mBase = m.M
	if v462 != int32(10) {
		goto L125
	} else {
		goto L135
	}
L129:
	;
	goto L128
L130:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 4, 4)))
	if v452 != 0 {
		goto L129
	} else {
		goto L131
	}
L131:
	;
	v453 = base.AtomicFence(m)
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4)))
	if v454 == int32(0) {
		goto L129
	} else {
		goto L132
	}
L132:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 4, 4)))
	if v457 != 0 {
		goto L129
	} else {
		goto L133
	}
L133:
	;
	v458 = base.AtomicFence(m)
	v460 = v447 + int32(2)
	if v460 != 0 {
		v447 = v460
		goto L127
	} else {
		goto L134
	}
L134:
	;
	goto L129
L135:
	;
	goto L136
L136:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4)))
	v469 = int32(2147483647)
	if v468&v469 != v469 {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	goto L125
L138:
	;
	v504 = F___pthread_rwlock_tryrdlock(m, v439)
	mBase = m.M
	if v504 == int32(10) {
		goto L136
	} else {
		goto L148
	}
L139:
	;
	goto L140
L140:
	;
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 4, 4)))
	v480 = base.AtomicRmwCmpxchg32(m, v439, int32(4), v476, v476+int32(1))
	if v476 != v480 {
		goto L140
	} else {
		goto L142
	}
L141:
	;
	v482 = int32(-1)
	v484 = base.AtomicRmwCmpxchg32(m, v439, int32(0), v468, v482)
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 8, 4)))
	v487 = F___timedwait(m, v439, v482)
	mBase = m.M
	goto L143
L142:
	;
	goto L141
L143:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 4, 4)))
	v495 = base.AtomicRmwCmpxchg32(m, v439, int32(4), v491, v491-int32(1))
	if v491 != v495 {
		goto L143
	} else {
		goto L145
	}
L144:
	;
	if v487 == int32(0) {
		goto L138
	} else {
		goto L146
	}
L145:
	;
	goto L144
L146:
	;
	if v487 != int32(27) {
		goto L125
	} else {
		goto L147
	}
L147:
	;
	goto L138
L148:
	;
	goto L137
L149:
	;
	v511 = float64(0)
	goto L151
L150:
	;
	v511 = v431
	goto L151
L151:
	;
	v512 = F__mi_test_if_changed(m, v26)
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L1
	} else {
		goto L152
	}
L152:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 316, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4)))
	if v512 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v519 = F__mi_search_next(m, v26, v264, v515, v514, int32(8), v265)
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		goto L1
	} else {
		goto L156
	}
L154:
	;
	goto L155
L155:
	;
	v522 = F__mi_search(m, v26, v264, v515, v514, int32(8), v265)
	mBase = m.M
	v523 = m.ExcPending
	if v523 != 0 {
		goto L1
	} else {
		goto L157
	}
L156:
	;
	v525 = v519
	v526 = v419
	v527 = v511
	v529 = v264
	v530 = v265
	v531 = v266
	v532 = v267
	goto L66
L157:
	;
	v525 = v522
	v526 = v419
	v527 = v511
	v529 = v264
	v530 = v265
	v531 = v266
	v532 = v267
	goto L66
L158:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 168, 4)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 316, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557+v558+(int32(-4)-v28))), 0, 4)))
	v567 = int32(8)
	v571 = int32(base.Ui32((v561^base.I32_rotr(v561, int32(16)))&int32(-16711936))>>(uint(v567)%32)) ^ base.I32_rotr(v561, v567)
	if v571 <= int32(0) {
		v579 = v540
		goto L161
	} else {
		goto L162
	}
L160:
	;
	v621 = F__mi_search_next(m, v26, v529, v557, v558, int32(8), v530)
	mBase = m.M
	v622 = m.ExcPending
	if v622 != 0 {
		goto L1
	} else {
		goto L183
	}
L161:
	;
	v580 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 644, 1))))
	if v580 != 0 {
		goto L165
	} else {
		goto L166
	}
L162:
	;
	if v540 != 0 {
		v579 = v540
		goto L161
	} else {
		goto L163
	}
L163:
	;
	v574 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 224, 8)))
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v576 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 40, 8)))
	if base.Ui64(v576) <= base.Ui64(v574) {
		goto L160
	} else {
		goto L164
	}
L164:
	;
	v579 = int32(0)
	goto L161
L165:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 792, 4)))
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v585 = v581 + v582*int32(36)
	goto L169
L166:
	;
	goto L167
L167:
	;
	if v579 != 0 {
		v630 = v527
		goto L57
	} else {
		goto L181
	}
L168:
	;
	goto L167
L169:
	;
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 4, 4)))
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 0, 4)))
	v597 = int32(1)
	v601 = v596 & int32(2147483647)
	if v601 != v597 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	if v608 != 0 {
		goto L178
	} else {
		goto L179
	}
L171:
	;
	v604 = v596 - v597
	goto L173
L172:
	;
	v604 = int32(0)
	goto L173
L173:
	;
	if v601 != int32(2147483647) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v608 = v604
	goto L176
L175:
	;
	v608 = int32(0)
	goto L176
L176:
	;
	v610 = base.AtomicRmwCmpxchg32(m, v585, int32(0), v596, v608)
	if v610 != v596 {
		goto L169
	} else {
		goto L177
	}
L177:
	;
	goto L170
L178:
	;
	goto L168
L179:
	;
	v612 = int32(0)
	if base.B2i32(v595 == v612)&base.B2i32(v612 <= v596) != 0 {
		goto L178
	} else {
		goto L180
	}
L180:
	;
	F___wasilibc_futex_wake_wasix(m, v585, v601)
	mBase = m.M
	goto L178
L181:
	;
	if base.F64_ne(v527, float64(0)) != 0 {
		v256 = v571
		v260 = v526
		v262 = v527
		v264 = v529
		v265 = v530
		v266 = v531
		v267 = v532
		goto L59
	} else {
		goto L182
	}
L182:
	;
	v630 = v527
	goto L57
L183:
	;
	v540 = v621
	goto L158
}
