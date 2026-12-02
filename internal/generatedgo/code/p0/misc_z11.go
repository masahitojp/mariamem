package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z11copy_fieldsP15TMP_TABLE_PARAM(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v4 != v5 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = v4
	goto L4
L2:
	;
	goto L3
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v23 = v21
	goto L9
L4:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(68))), 0, 4)))
	m.T0[v12].(func(*base.Module, int32))(m, v8)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	v16 = v8 + int32(76)
	if v16 != v5 {
		v8 = v16
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
L9:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if v25 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	return
L11:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 856, 4)))
	m.T0[v27].(func(*base.Module, int32))(m, v25)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L6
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
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v23 = v30
	goto L9
}
func F__Z11load_db_optP3THDPKcP23Schema_specification_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v120 int32
	_ = v120
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v302 int32
	_ = v302
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v383 int32
	_ = v383
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v456 int32
	_ = v456
	var v462 int32
	_ = v462
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v546 int32
	_ = v546
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v583 int32
	_ = v583
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v596 int32
	_ = v596
	var v602 int32
	_ = v602
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v615 int32
	_ = v615
	v11 = m.G0
	v13 = v11 - int32(1536)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1888, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(0)
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v18 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if v606 == int32(0) {
		goto L183
	} else {
		goto L184
	}
L2:
	;
	v161 = int32(27471640)
	goto L61
L3:
	;
	v19 = F_strlen(m, l1)
	mBase = m.M
	v20 = int32(27471640)
	v23 = F___pthread_rwlock_tryrdlock(m, v20)
	mBase = m.M
	if v23 != int32(10) {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v155 = int32(0)
	goto L5
L5:
	;
	if v155 != 0 {
		goto L57
	} else {
		goto L58
	}
L6:
	;
	v92 = F_my_hash_search(m, int32(27471680), l1, v19)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L31
	} else {
		goto L32
	}
L7:
	;
	goto L6
L8:
	;
	v28 = int32(-100)
	goto L9
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471640, 0, 4)))
	if v30 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v43 = F___pthread_rwlock_tryrdlock(m, v20)
	mBase = m.M
	if v43 != int32(10) {
		goto L7
	} else {
		goto L17
	}
L11:
	;
	goto L10
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471640, 4, 4)))
	if v33 != 0 {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v34 = base.AtomicFence(m)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471640, 0, 4)))
	if v35 == int32(0) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471640, 4, 4)))
	if v38 != 0 {
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v39 = base.AtomicFence(m)
	v41 = v28 + int32(2)
	if v41 != 0 {
		v28 = v41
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
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471640, 0, 4)))
	v50 = int32(2147483647)
	if v49&v50 != v50 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L7
L20:
	;
	v85 = F___pthread_rwlock_tryrdlock(m, v20)
	mBase = m.M
	if v85 == int32(10) {
		goto L18
	} else {
		goto L30
	}
L21:
	;
	goto L22
L22:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471640, 4, 4)))
	v61 = base.AtomicRmwCmpxchg32(m, v20, int32(4), v57, v57+int32(1))
	if v57 != v61 {
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v63 = int32(-1)
	v65 = base.AtomicRmwCmpxchg32(m, v20, int32(0), v49, v63)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471640, 8, 4)))
	v68 = F___timedwait(m, v20, v63)
	mBase = m.M
	goto L25
L24:
	;
	goto L23
L25:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471640, 4, 4)))
	v76 = base.AtomicRmwCmpxchg32(m, v20, int32(4), v72, v72-int32(1))
	if v72 != v76 {
		goto L25
	} else {
		goto L27
	}
L26:
	;
	if v68 == int32(0) {
		goto L20
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	if v68 != int32(27) {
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
	return int32(0)
L32:
	;
	if v92 == int32(0) {
		goto L2
	} else {
		goto L33
	}
L33:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v98
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 16, 4)))
	if v100 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 12, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v105 = F_alloc_root(m, v102, v100+int32(9))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L31
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v120 = int32(27471640)
	goto L45
L37:
	;
	if v105 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v108 = v105 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4))) = v108
	if v100 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v105
	goto L36
L41:
	;
	base.MemoryCopy(m, v108, v101, v100)
	goto L43
L42:
	;
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 4, 4))) = v100
	v113 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v108)), 0, 1))) = uint8(v113)
	goto L40
L44:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v155 = v153
	goto L5
L45:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471640, 4, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471640, 0, 4)))
	v132 = int32(1)
	v136 = v131 & int32(2147483647)
	if v136 != v132 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v143 != 0 {
		goto L54
	} else {
		goto L55
	}
L47:
	;
	v139 = v131 - v132
	goto L49
L48:
	;
	v139 = int32(0)
	goto L49
L49:
	;
	if v136 != int32(2147483647) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v143 = v139
	goto L52
L51:
	;
	v143 = int32(0)
	goto L52
L52:
	;
	v145 = base.AtomicRmwCmpxchg32(m, v120, int32(0), v131, v143)
	if v145 != v131 {
		goto L45
	} else {
		goto L53
	}
L53:
	;
	goto L46
L54:
	;
	goto L44
L55:
	;
	v147 = int32(0)
	if base.B2i32(v130 == v147)&base.B2i32(v147 <= v131) != 0 {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	F___wasilibc_futex_wake_wasix(m, v120, v136)
	mBase = m.M
	goto L54
L57:
	;
	v160 = int32(0)
	goto L59
L58:
	;
	v160 = int32(-1)
	goto L59
L59:
	;
	v606 = v155
	v607 = v160
	goto L1
L60:
	;
	v197 = F_my_open(m, l1, int32(67108864), int32(0))
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L31
	} else {
		goto L74
	}
L61:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471640, 4, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27471640, 0, 4)))
	v173 = int32(1)
	v177 = v172 & int32(2147483647)
	if v177 != v173 {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	if v184 != 0 {
		goto L70
	} else {
		goto L71
	}
L63:
	;
	v180 = v172 - v173
	goto L65
L64:
	;
	v180 = int32(0)
	goto L65
L65:
	;
	if v177 != int32(2147483647) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v184 = v180
	goto L68
L67:
	;
	v184 = int32(0)
	goto L68
L68:
	;
	v186 = base.AtomicRmwCmpxchg32(m, v161, int32(0), v172, v184)
	if v186 != v172 {
		goto L61
	} else {
		goto L69
	}
L69:
	;
	goto L62
L70:
	;
	goto L60
L71:
	;
	v188 = int32(0)
	if base.B2i32(v171 == v188)&base.B2i32(v188 <= v172) != 0 {
		goto L70
	} else {
		goto L72
	}
L72:
	;
	F___wasilibc_futex_wake_wasix(m, v161, v177)
	mBase = m.M
	goto L70
L73:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v606 = v602
	v607 = v596
	goto L1
L74:
	;
	if v197 < int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v201 = F__ZL9put_dboptPKcP23Schema_specification_st(m, l1, l2)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L31
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v203 = int32(1)
	v209 = int32(0)
	v211 = F_init_io_cache_ext(m, v13+int32(96), v197, int32(4096), v203, int64(0), v209, v209)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L31
	} else {
		goto L79
	}
L78:
	;
	v596 = int32(-1)
	goto L73
L79:
	;
	if v211 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v220 = F_my_b_gets(m, v13+int32(96), v13+int32(256), int32(1280))
	mBase = m.M
	v221 = m.ExcPending
	if v221 != 0 {
		goto L31
	} else {
		goto L83
	}
L81:
	;
	v583 = v203
	goto L82
L82:
	;
	v590 = F_my_close(m, v197, int32(0))
	mBase = m.M
	v591 = m.ExcPending
	if v591 != 0 {
		goto L31
	} else {
		goto L182
	}
L83:
	;
	if int32(0) < v220 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v227 = v15 << (uint(int32(7)) % 32) & int32(1024)
	v231 = v220
	goto L87
L85:
	;
	goto L86
L86:
	;
	v573 = F__ZL9put_dboptPKcP23Schema_specification_st(m, l1, l2)
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L31
	} else {
		goto L180
	}
L87:
	;
	v240 = v231 + v13 + int32(255)
	if v231 < int32(2) {
		v271 = v240
		goto L89
	} else {
		goto L90
	}
L88:
	;
	goto L86
L89:
	;
	v277 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))) = uint8(v277)
	v281 = int32(61)
	v282 = F___strchrnul(m, v13+int32(256), v281)
	mBase = m.M
	v284 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 1))))
	if v284 == v281 {
		goto L97
	} else {
		goto L98
	}
L90:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519876, 0, 4)))
	v251 = v240
	goto L91
L91:
	;
	v258 = v251 - int32(1)
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244+int32(1)+v259)), 0, 1))))
	if v261&int32(23) != 0 {
		v271 = v251
		goto L89
	} else {
		goto L93
	}
L92:
	;
	v271 = v258
	goto L89
L93:
	;
	if base.Ui32(v13+int32(256)) < base.Ui32(v258) {
		v251 = v258
		goto L91
	} else {
		goto L94
	}
L94:
	;
	goto L92
L95:
	;
	v559 = F_my_b_gets(m, v13+int32(96), v13+int32(256), int32(1280))
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L31
	} else {
		goto L178
	}
L96:
	;
	if v288 == int32(0) {
		goto L95
	} else {
		goto L100
	}
L97:
	;
	v288 = v282
	goto L99
L98:
	;
	v288 = v277
	goto L99
L99:
	;
	goto L96
L100:
	;
	v292 = v13 + int32(256)
	v293 = int32(8453314)
	v296 = v288 - v292
	if v296 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	if v345 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L102:
	;
	v345 = int32(0)
	goto L101
L103:
	;
	goto L104
L104:
	;
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 1))))
	if v302 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 1))))
	v345 = v336 - v338
	goto L101
L106:
	;
	v334 = v293
	v336 = int32(0)
	goto L105
L107:
	;
	goto L108
L108:
	;
	v310 = v13 + int32(257)
	v311 = v293
	v312 = v296 - int32(1)
	v313 = v302
	goto L110
L109:
	;
	v334 = v330
	v336 = v332
	goto L105
L110:
	;
	v315 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 1))))
	if v313 != v315 {
		v330 = v311
		v332 = v313
		goto L109
	} else {
		goto L112
	}
L111:
	;
	v330 = v324
	v332 = int32(0)
	goto L109
L112:
	;
	if v315 == int32(0) {
		v330 = v311
		v332 = v313
		goto L109
	} else {
		goto L113
	}
L113:
	;
	if v312 == int32(0) {
		v330 = v311
		v332 = v313
		goto L109
	} else {
		goto L114
	}
L114:
	;
	v321 = int32(1)
	v324 = v311 + v321
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 1))))
	if v325 != 0 {
		v310 = v310 + v321
		v311 = v324
		v312 = v312 - v321
		v313 = v325
		goto L110
	} else {
		goto L115
	}
L115:
	;
	goto L111
L116:
	;
	v349 = v288 + int32(1)
	v351 = F_get_charset_by_csname(m, v349, int32(32), v227)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L31
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v377 = int32(8556782)
	if v296 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v351
	if v351 != 0 {
		goto L95
	} else {
		goto L120
	}
L120:
	;
	v354 = F_get_charset_by_name(m, v349, v227)
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L31
	} else {
		goto L121
	}
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v354
	if v354 != 0 {
		goto L95
	} else {
		goto L122
	}
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = l1
	F__Z15sql_print_errorPKcz(m, int32(8807366), v13+int32(16))
	mBase = m.M
	v362 = m.ExcPending
	if v362 != 0 {
		goto L31
	} else {
		goto L123
	}
L123:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403956, 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 60, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 4, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 460, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v349
	F__Z15sql_print_errorPKcz(m, v368, v13)
	mBase = m.M
	v371 = m.ExcPending
	if v371 != 0 {
		goto L31
	} else {
		goto L124
	}
L124:
	;
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519684, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v373
	goto L95
L125:
	;
	if v426 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L126:
	;
	v426 = int32(0)
	goto L125
L127:
	;
	goto L128
L128:
	;
	v383 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(256))), 0, 1))))
	if v383 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	v419 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 1))))
	v426 = v417 - v419
	goto L125
L130:
	;
	v415 = v377
	v417 = int32(0)
	goto L129
L131:
	;
	goto L132
L132:
	;
	v391 = v13 + int32(257)
	v392 = v377
	v393 = v296 - int32(1)
	v394 = v383
	goto L134
L133:
	;
	v415 = v411
	v417 = v413
	goto L129
L134:
	;
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 1))))
	if v394 != v396 {
		v411 = v392
		v413 = v394
		goto L133
	} else {
		goto L136
	}
L135:
	;
	v411 = v405
	v413 = int32(0)
	goto L133
L136:
	;
	if v396 == int32(0) {
		v411 = v392
		v413 = v394
		goto L133
	} else {
		goto L137
	}
L137:
	;
	if v393 == int32(0) {
		v411 = v392
		v413 = v394
		goto L133
	} else {
		goto L138
	}
L138:
	;
	v402 = int32(1)
	v405 = v392 + v402
	v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 0, 1))))
	if v406 != 0 {
		v391 = v391 + v402
		v392 = v405
		v393 = v393 - v402
		v394 = v406
		goto L134
	} else {
		goto L139
	}
L139:
	;
	goto L135
L140:
	;
	v430 = v288 + int32(1)
	v431 = F_get_charset_by_name(m, v430, v227)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L31
	} else {
		goto L143
	}
L141:
	;
	goto L142
L142:
	;
	v456 = int32(8447173)
	if v296 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v431
	if v431 != 0 {
		goto L95
	} else {
		goto L144
	}
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = l1
	F__Z15sql_print_errorPKcz(m, int32(8807366), v13+int32(48))
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L31
	} else {
		goto L145
	}
L145:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403956, 0, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 60, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 4, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 0, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 1092, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v430
	F__Z15sql_print_errorPKcz(m, v445, v13+int32(32))
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L31
	} else {
		goto L146
	}
L146:
	;
	v452 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519684, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v452
	goto L95
L147:
	;
	if v505 != 0 {
		goto L95
	} else {
		goto L162
	}
L148:
	;
	v505 = int32(0)
	goto L147
L149:
	;
	goto L150
L150:
	;
	v462 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(256))), 0, 1))))
	if v462 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	v498 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 1))))
	v505 = v496 - v498
	goto L147
L152:
	;
	v494 = v456
	v496 = int32(0)
	goto L151
L153:
	;
	goto L154
L154:
	;
	v470 = v13 + int32(257)
	v471 = v456
	v472 = v296 - int32(1)
	v473 = v462
	goto L156
L155:
	;
	v494 = v490
	v496 = v492
	goto L151
L156:
	;
	v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 0, 1))))
	if v473 != v475 {
		v490 = v471
		v492 = v473
		goto L155
	} else {
		goto L158
	}
L157:
	;
	v490 = v484
	v492 = int32(0)
	goto L155
L158:
	;
	if v475 == int32(0) {
		v490 = v471
		v492 = v473
		goto L155
	} else {
		goto L159
	}
L159:
	;
	if v472 == int32(0) {
		v490 = v471
		v492 = v473
		goto L155
	} else {
		goto L160
	}
L160:
	;
	v481 = int32(1)
	v484 = v471 + v481
	v485 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 1))))
	if v485 != 0 {
		v470 = v470 + v481
		v471 = v484
		v472 = v472 - v481
		v473 = v485
		goto L156
	} else {
		goto L161
	}
L161:
	;
	goto L157
L162:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v509 = v288 + int32(1)
	v510 = int32(1024)
	v511 = v271 - v509
	if base.Ui32(v510) <= base.Ui32(v511) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v514 = v510
	goto L165
L164:
	;
	v514 = v511
	goto L165
L165:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 104, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 92, 4)))
	v520 = m.T0[v519].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v507, v509, v509+v514, v514, v13+int32(84))
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L31
	} else {
		goto L166
	}
L166:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 84, 4)))
	v523 = v522 - v509
	if base.Ui32(v523) < base.Ui32(v511) {
		goto L167
	} else {
		goto L168
	}
L167:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 68, 4))) = int32(1024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 64, 4))) = l1
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(4160), int32(8675544), v13-int32(-64))
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L31
	} else {
		goto L170
	}
L168:
	;
	goto L169
L169:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v538 = F_alloc_root(m, v535, v523+int32(9))
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L31
	} else {
		goto L171
	}
L170:
	;
	goto L169
L171:
	;
	if v538 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v541 = v538 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 0, 4))) = v541
	if v523 != 0 {
		goto L175
	} else {
		goto L176
	}
L173:
	;
	goto L174
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v538
	goto L95
L175:
	;
	base.MemoryCopy(m, v541, v509, v523)
	goto L177
L176:
	;
	goto L177
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 4, 4))) = v523
	v546 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523+v541)), 0, 1))) = uint8(v546)
	goto L174
L178:
	;
	if int32(0) < v559 {
		v231 = v559
		goto L87
	} else {
		goto L179
	}
L179:
	;
	goto L88
L180:
	;
	v577 = F_end_io_cache(m, v13+int32(96))
	mBase = m.M
	v578 = m.ExcPending
	if v578 != 0 {
		goto L31
	} else {
		goto L181
	}
L181:
	;
	v583 = v573
	goto L82
L182:
	;
	v596 = v583
	goto L73
L183:
	;
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2492, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v615
	goto L185
L184:
	;
	goto L185
L185:
	;
	m.G0 = v13 + int32(1536)
	return v607
}
func F__Z11mysql_parseP3THDPcjP12Parser_state(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v160 int32
	_ = v160
	var v166 int64
	_ = v166
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v227 int32
	_ = v227
	F__Z9lex_startP3THD(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	F__ZN3THD22reset_for_next_commandEb(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v11 = F__ZN11Query_cache21send_result_to_clientEP3THDPcj(m, l0, l1, l2)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	if v11 <= int32(0) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18547440, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v166, int64(32))
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 248, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396232, 0, 4)))
	F__Z22sp_cache_enforce_limitP8sp_cachem(m, v170, v172)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L1
	} else {
		goto L65
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10180, 4))) = int32(0)
	F__ZN11Query_cache5abortEP3THDP15Query_cache_tls(m, l0, l0+int32(568))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L1
	} else {
		goto L64
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = l3
	v17 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 92, 4))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 184, 4))) = v17
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1881, 1))))
	if v21&int32(2) != 0 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	goto L9
L9:
	;
	v120 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10180, 4))) = v120
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2792, 4))) = v124 + int32(1)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	if v130 == int32(162) {
		goto L55
	} else {
		goto L56
	}
L10:
	;
	if v28 != 0 {
		goto L16
	} else {
		goto L17
	}
L11:
	;
	v24 = F__Z8ORAparseP3THD(m, l0)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L1
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	v26 = F__Z10MYSQLparseP3THD(m, l0)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L1
	} else {
		goto L15
	}
L14:
	;
	v28 = v24
	goto L10
L15:
	;
	v28 = v26
	goto L10
L16:
	;
	F__ZN3LEX29cleanup_lex_after_parse_errorEP3THD(m, l0)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L1
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 2320, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = int32(0)
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10448, 1))))
	if v41 != 0 {
		goto L6
	} else {
		goto L20
	}
L19:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 132, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 2320, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10560, 4))) = int32(0)
	goto L6
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10180, 4))) = int32(0)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 556, 4)))
	if v45 == int32(5) {
		goto L5
	} else {
		goto L21
	}
L21:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 80, 4)))
	if v48 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v49 != v48 {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	v75 = int32(0)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	switch v77 - int32(1) {
	case 0, 4, 5, 29, 39, 40:
		goto L32
	case 1, 2, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 33, 34, 35, 36, 37, 38, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69:
		v86 = v75
		goto L29
	case 3, 71:
		goto L31
	case 6, 70:
		goto L30
	case 31:
		goto L34
	default:
		goto L33
	}
L25:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2484, 4)))
	v53 = l0 + int32(5216)
	v54 = F___pthread_mutex_lock(m, v53)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v49 ^ int32(-1) + v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4))) = v49
	v61 = F___pthread_mutex_unlock(m, v53)
	mBase = m.M
	goto L27
L26:
	;
	goto L27
L27:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4058, 4))) = v64 & int32(-2049)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v68 | int32(8)
	goto L24
L28:
	;
	v118 = F__Z21mysql_execute_commandP3THDb(m, l0)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L1
	} else {
		goto L53
	}
L29:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4080, 4)))
	switch v87 - int32(1) {
	case 0:
		goto L37
	case 1:
		goto L38
	default:
		v94 = v86
		goto L36
	}
L30:
	;
	v86 = int32(4)
	goto L29
L31:
	;
	v86 = int32(2)
	goto L29
L32:
	;
	v86 = int32(1)
	goto L29
L33:
	;
	if v77 != int32(147) {
		v86 = v75
		goto L29
	} else {
		goto L35
	}
L34:
	;
	v86 = int32(7)
	goto L29
L35:
	;
	goto L32
L36:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4732, 4)))
	if v95 == int32(0) {
		v104 = v94
		goto L39
	} else {
		goto L40
	}
L37:
	;
	v94 = v86 | int32(4)
	goto L36
L38:
	;
	v94 = v86 | int32(2)
	goto L36
L39:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 132, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 324, 4)))
	if v106 != 0 {
		goto L44
	} else {
		goto L45
	}
L40:
	;
	switch v77 - int32(4) {
	case 0, 3:
		goto L41
	case 1, 2:
		v104 = v94
		goto L39
	default:
		goto L42
	}
L41:
	;
	v104 = v94 | int32(1)
	goto L39
L42:
	;
	if v77 != int32(40) {
		v104 = v94
		goto L39
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v107 = v106
	goto L47
L45:
	;
	goto L46
L46:
	;
	goto L28
L47:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 556, 4)))
	if int32(7) <= v110 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L46
L49:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 732, 1))) = uint8(v104)
	goto L51
L50:
	;
	goto L51
L51:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v114 != 0 {
		v107 = v114
		goto L47
	} else {
		goto L52
	}
L52:
	;
	goto L48
L53:
	;
	goto L5
L54:
	;
	return
L55:
	;
	goto L54
L56:
	;
	if v130 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10504, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10504, 4))) = v135 + int32(1)
	goto L54
L58:
	;
	goto L59
L59:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130<<(uint(int32(2))%32))), 27473744, 1))))
	if v141&int32(4) != 0 {
		goto L55
	} else {
		goto L60
	}
L60:
	;
	v144 = F__Z15is_update_query16enum_sql_command(m, v130)
	mBase = m.M
	if v144 != 0 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10508, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10508, 4))) = v145 + int32(1)
	goto L54
L62:
	;
	goto L63
L63:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10512, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10512, 4))) = v149 + int32(1)
	goto L55
L64:
	;
	goto L5
L65:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 252, 4)))
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396232, 0, 4)))
	F__Z22sp_cache_enforce_limitP8sp_cachem(m, v175, v177)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L1
	} else {
		goto L66
	}
L66:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396232, 0, 4)))
	F__Z22sp_cache_enforce_limitP8sp_cachem(m, v180, v182)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L1
	} else {
		goto L67
	}
L67:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396232, 0, 4)))
	F__Z22sp_cache_enforce_limitP8sp_cachem(m, v185, v187)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L1
	} else {
		goto L68
	}
L68:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	F__Z7lex_endP3LEX(m, v190)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L1
	} else {
		goto L69
	}
L69:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 2392, 4)))
	if v194 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4)))
	m.T0[v196].(func(*base.Module, int32))(m, v194)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L1
	} else {
		goto L73
	}
L71:
	;
	v200 = v193
	goto L72
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 2392, 4))) = int32(0)
	v204 = l0 + int32(184)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4)))
	v209 = l0 + int32(188)
	if v207 == v209 {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v200 = v199
	goto L72
L74:
	;
	F__ZN3THD19cleanup_after_queryEv(m, l0)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L1
	} else {
		goto L82
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = v209
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 4))) = v204
	goto L74
L76:
	;
	if v207 == int32(0) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	v214 = v207
	goto L78
L78:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 4))) = v217
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
	if v219 == v209 {
		goto L75
	} else {
		goto L80
	}
L79:
	;
	goto L75
L80:
	;
	if v219 != 0 {
		v214 = v219
		goto L78
	} else {
		goto L81
	}
L81:
	;
	goto L79
L82:
	;
	return
}
func F__Z11open_binlogP11st_io_cachePKcPS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	v9 = m.G0
	v11 = v9 - int32(48)
	m.G0 = v11
	v15 = F_my_open(m, l1, int32(67108864), int32(16))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if int32(0) <= v15 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395888, 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405116, 0, 4)))
			v29 = F_init_io_cache_ext(m, l0, v15, v22, int32(1), int64(0), int32(0), int32(144))
			mBase = m.M
			v30 = m.ExcPending
			if v30 != 0 {
				return int32(0)
			} else {
				if v29 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = l1
					F__Z15sql_print_errorPKcz(m, int32(8894426), v11+int32(32))
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(8640125)
						v92 = F_my_close(m, v15, int32(0))
						mBase = m.M
						v93 = m.ExcPending
						if v93 != 0 {
							return int32(0)
						} else {
							v94 = F_end_io_cache(m, l0)
							mBase = m.M
							v95 = m.ExcPending
							if v95 != 0 {
								return int32(0)
							} else {
								v102 = int32(-1)
								m.G0 = v11 + int32(48)
								return v102
							}
						}
					}
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v41 = v39 + int32(4)
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if base.Ui32(v41) <= base.Ui32(v42) {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v41
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = v44
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
						if v84 == int32(1852400382) {
							v102 = v15
							m.G0 = v11 + int32(48)
							return v102
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(8797284)
							v92 = F_my_close(m, v15, int32(0))
							mBase = m.M
							v93 = m.ExcPending
							if v93 != 0 {
								return int32(0)
							} else {
								v94 = F_end_io_cache(m, l0)
								mBase = m.M
								v95 = m.ExcPending
								if v95 != 0 {
									return int32(0)
								} else {
									v102 = int32(-1)
									m.G0 = v11 + int32(48)
									return v102
								}
							}
						}
					} else {
						v50 = F__my_b_read(m, l0, v11+int32(44), int32(4))
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							if v50 == int32(0) {
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4)))
								if v84 == int32(1852400382) {
									v102 = v15
									m.G0 = v11 + int32(48)
									return v102
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(8797284)
									v92 = F_my_close(m, v15, int32(0))
									mBase = m.M
									v93 = m.ExcPending
									if v93 != 0 {
										return int32(0)
									} else {
										v94 = F_end_io_cache(m, l0)
										mBase = m.M
										v95 = m.ExcPending
										if v95 != 0 {
											return int32(0)
										} else {
											v102 = int32(-1)
											m.G0 = v11 + int32(48)
											return v102
										}
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(8597487)
								v56 = m.G1
								v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+int32(368))), 0, 4)))
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v61
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v60
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = int32(8597487)
								F__Z15sql_print_errorPKcz(m, int32(8695809), v11+int32(16))
								mBase = m.M
								v70 = m.ExcPending
								if v70 != 0 {
									return int32(0)
								} else {
									v92 = F_my_close(m, v15, int32(0))
									mBase = m.M
									v93 = m.ExcPending
									if v93 != 0 {
										return int32(0)
									} else {
										v94 = F_end_io_cache(m, l0)
										mBase = m.M
										v95 = m.ExcPending
										if v95 != 0 {
											return int32(0)
										} else {
											v102 = int32(-1)
											m.G0 = v11 + int32(48)
											return v102
										}
									}
								}
							}
						}
					}
				}
			}
		} else {
			v71 = m.G1
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(368))), 0, 4)))
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v75
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l1
			F__Z15sql_print_errorPKcz(m, int32(8881644), v11)
			mBase = m.M
			v80 = m.ExcPending
			if v80 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(8640125)
				v102 = int32(-1)
				m.G0 = v11 + int32(48)
				return v102
			}
		}
	}
}
func F__Z11plugin_lockP3THDP13st_plugin_int(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	if l0 != 0 {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		v10 = v8
	} else {
		v10 = int32(0)
	}
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v11 == int32(0) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v14 + int32(1)
		v52 = l1
		m.G0 = v6 + int32(16)
		return v52
	} else {
		v19 = F___pthread_mutex_lock(m, int32(27476036))
		mBase = m.M
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v20 + int32(1)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))))
		if v24&int32(14) == int32(0) {
			v49 = int32(0)
			v51 = F___pthread_mutex_unlock(m, int32(27476036))
			mBase = m.M
			v52 = v49
			m.G0 = v6 + int32(16)
			return v52
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
			if v30 == int32(0) {
				v49 = l1
				v51 = F___pthread_mutex_unlock(m, int32(27476036))
				mBase = m.M
				v52 = v49
				m.G0 = v6 + int32(16)
				return v52
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v33 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = l1
				if v10 == int32(0) {
					v49 = l1
					v51 = F___pthread_mutex_unlock(m, int32(27476036))
					mBase = m.M
					v52 = v49
					m.G0 = v6 + int32(16)
					return v52
				} else {
					v44 = F_insert_dynamic(m, v10+int32(2428), v6+int32(12))
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
						v49 = v48
						v51 = F___pthread_mutex_unlock(m, int32(27476036))
						mBase = m.M
						v52 = v49
						m.G0 = v6 + int32(16)
						return v52
					}
				}
			}
		}
	}
}
func F__Z11setup_condsP3THDP10TABLE_LISTR4ListIS1_EPP4ItemPS3_IS6_E(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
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
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 2320, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 132, 4)))
	if v12 == v13 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	switch v17 - int32(4) {
	case 0, 1, 2, 3, 26, 36, 37, 67, 68:
		v21 = int32(1)
		goto L5
	default:
		goto L6
	}
L2:
	;
	v22 = int32(0)
	goto L3
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1412, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 496, 4))) = v25 & int32(-2)
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 1))))
	v30 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 1))) = uint8(v30)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 524, 4))) = v30
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 516, 8))) = int64(0)
	if l1 == v30 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	v22 = v21
	goto L3
L5:
	;
	goto L4
L6:
	;
	v21 = int32(0)
	goto L5
L7:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 496, 4)))
	v160 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 496, 4))) = v157&int32(-2) | v25&v160
	return v160
L8:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v86 != 0 {
		goto L25
	} else {
		goto L26
	}
L9:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 132, 4)))
	if v12 != v41 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v47 = l1
	goto L11
L11:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 132, 4)))
	if v12 != v54 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	goto L8
L13:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	if v75 != 0 {
		v47 = v75
		goto L11
	} else {
		goto L24
	}
L14:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 497, 1))))
	if v56&int32(64) == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 664, 1))))
	if v61 != int32(1) {
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 244, 4)))
	if v64 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 481, 1))))
	if v65&int32(4) == int32(0) {
		goto L13
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v71 = F__ZN10TABLE_LIST10prep_whereEP3THDPP4Itemb(m, v47, l0, l2, int32(0))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L19
L21:
	;
	return int32(0)
L22:
	;
	if v71 != 0 {
		goto L7
	} else {
		goto L23
	}
L23:
	;
	goto L13
L24:
	;
	goto L12
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7180, 4))) = int32(9)
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 112, 4)))
	v92 = m.T0[v91].(func(*base.Module, int32) int32)(m, v89)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L21
	} else {
		goto L29
	}
L26:
	;
	goto L27
L27:
	;
	v124 = F__Z13setup_on_exprP3THDP10TABLE_LISTb(m, l0, l1, v22)
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L21
	} else {
		goto L43
	}
L28:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 828, 4)))
	m.T0[v99].(func(*base.Module, int32, int32))(m, v96, int32(1))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L21
	} else {
		goto L33
	}
L29:
	;
	if v92 != 0 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	if v24 != 0 {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	F__Z10wrap_identP3THDPP4Item(m, l0, l2)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L21
	} else {
		goto L32
	}
L32:
	;
	goto L28
L33:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 68, 1))))
	if v103&int32(4) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 44, 4)))
	v110 = m.T0[v109].(func(*base.Module, int32, int32, int32) int32)(m, v102, l0, l2)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L21
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 696, 4)))
	v115 = m.T0[v114].(func(*base.Module, int32, int32) int32)(m, v102, int32(1))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L21
	} else {
		goto L39
	}
L37:
	;
	if v110 != 0 {
		goto L7
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	if v115 != 0 {
		goto L7
	} else {
		goto L40
	}
L40:
	;
	v121 = F__Z17setup_oracle_joinP3THDPP4ItemP10TABLE_LISTR10SQL_I_ListIS4_EP4ListIS4_EPS9_IS1_E(m, l0, l2, l1, v12+int32(320), v12+int32(232), l3)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L21
	} else {
		goto L41
	}
L41:
	;
	if v121 != 0 {
		goto L7
	} else {
		goto L42
	}
L42:
	;
	goto L27
L43:
	;
	if v124 != 0 {
		goto L7
	} else {
		goto L44
	}
L44:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 12, 4)))
	if v127 != int32(3) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 104, 4))) = v130
	goto L47
L46:
	;
	goto L47
L47:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 2320, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 496, 4))) = v134&int32(-2) | v25&int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 1))) = uint8(v29)
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 556, 4)))
	return base.B2i32(v143 == int32(5))
}
func F__Z11setup_groupP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTR4ListIS2_ES9_P8st_orderPbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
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
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v99 int32
	_ = v99
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int64
	_ = v140
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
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
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int64
	_ = v297
	var v298 int32
	_ = v298
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v358 int32
	_ = v358
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v426 int32
	_ = v426
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	v9 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(48)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2320, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 568, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))) = uint8(v9)
	if l5 == v9 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v17 + int32(48)
	return v455
L2:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 0, 4)))
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 204, 4)))
	m.T0[v442].(func(*base.Module, int32, int32))(m, v17+int32(40), v426)
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L17
	} else {
		goto L88
	}
L3:
	;
	v455 = int32(0)
	goto L1
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7180, 4))) = int32(18)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if l7 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L5:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1880, 1))))
	if v224&int32(32) == int32(0) {
		goto L50
	} else {
		goto L51
	}
L6:
	;
	v205 = int32(0)
	F_my_error(m, int32(4016), v205, v205)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L17
	} else {
		goto L49
	}
L7:
	;
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v148 = l5
	goto L38
L8:
	;
	v135 = int32(0)
	F_my_error(m, int32(4015), v135, v135)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L17
	} else {
		goto L37
	}
L9:
	;
	if v21 == int32(5) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	if v21 != int32(5) {
		goto L7
	} else {
		goto L29
	}
L12:
	;
	v41 = l5
	goto L15
L13:
	;
	goto L14
L14:
	;
	v71 = l5
	goto L23
L15:
	;
	v48 = int32(1)
	v52 = F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m, l0, v29, l2, v41, l3, l4, v48, v48, int32(0))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L5
L17:
	;
	return int32(0)
L18:
	;
	if v52 != 0 {
		v455 = v48
		goto L1
	} else {
		goto L19
	}
L19:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
	v58 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 70, 2))))
	if v58&int32(8) != 0 {
		v426 = v57
		goto L2
	} else {
		goto L20
	}
L20:
	;
	if v58&int32(2) != 0 {
		goto L8
	} else {
		goto L21
	}
L21:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
	if v63 != 0 {
		v41 = v63
		goto L15
	} else {
		goto L22
	}
L22:
	;
	goto L16
L23:
	;
	v78 = int32(1)
	v82 = F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m, l0, v29, l2, v71, l3, l4, v78, v78, int32(0))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L17
	} else {
		goto L25
	}
L24:
	;
	goto L5
L25:
	;
	if v82 != 0 {
		v455 = v78
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 4, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 70, 1))))
	if v86&int32(2) != 0 {
		goto L6
	} else {
		goto L27
	}
L27:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4)))
	if v89 != 0 {
		v71 = v89
		goto L23
	} else {
		goto L28
	}
L28:
	;
	goto L24
L29:
	;
	v99 = l5
	goto L30
L30:
	;
	v106 = int32(1)
	v110 = F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m, l0, v29, l2, v99, l3, l4, v106, v106, v106)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L17
	} else {
		goto L32
	}
L31:
	;
	goto L5
L32:
	;
	if v110 != 0 {
		v455 = v106
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 4, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v114 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 70, 2))))
	if v114&int32(8) != 0 {
		v426 = v113
		goto L2
	} else {
		goto L34
	}
L34:
	;
	if v114&int32(2) != 0 {
		goto L8
	} else {
		goto L35
	}
L35:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	if v119 != 0 {
		v99 = v119
		goto L30
	} else {
		goto L36
	}
L36:
	;
	goto L31
L37:
	;
	v455 = int32(1)
	goto L1
L38:
	;
	v155 = int32(1)
	v159 = F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m, l0, v29, l2, v148, l3, l4, v155, v155, v155)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L17
	} else {
		goto L40
	}
L39:
	;
	goto L5
L40:
	;
	if v159 != 0 {
		v455 = v155
		goto L1
	} else {
		goto L41
	}
L41:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v163 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 70, 2))))
	if v163&int32(2) != 0 {
		goto L6
	} else {
		goto L42
	}
L42:
	;
	if v163&int32(8) == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	if v189 != 0 {
		v148 = v189
		goto L38
	} else {
		goto L48
	}
L44:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 112, 4)))
	v172 = m.T0[v171].(func(*base.Module, int32) int32)(m, v162)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L17
	} else {
		goto L45
	}
L45:
	;
	if v172 == int32(2) {
		goto L43
	} else {
		goto L46
	}
L46:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 8))) = v140
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4)))
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 328, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = v140
	m.T0[v180].(func(*base.Module, int32, int32, int32, int32, int32))(m, v178, l0, v17+int32(24), l4, int32(2))
	mBase = m.M
	v186 = m.ExcPending
	if v186 != 0 {
		goto L17
	} else {
		goto L47
	}
L47:
	;
	goto L43
L48:
	;
	goto L39
L49:
	;
	v455 = int32(1)
	goto L1
L50:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
	if v26 == v406 {
		goto L3
	} else {
		goto L87
	}
L51:
	;
	if v21 != int32(5) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 2320, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 144, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 8, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 4, 4)))
	if v235 == int32(0) {
		goto L50
	} else {
		goto L53
	}
L53:
	;
	v241 = int32(0)
	v242 = l3
	v246 = v235
	v248 = v234
	goto L54
L54:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 4, 4)))
	if v254 == int32(0) {
		goto L50
	} else {
		goto L56
	}
L55:
	;
	goto L50
L56:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 112, 4)))
	v259 = m.T0[v258].(func(*base.Module, int32) int32)(m, v254)
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L17
	} else {
		goto L58
	}
L57:
	;
	if v383 != 0 {
		v241 = v241 + int32(1)
		v242 = v253
		v246 = v383
		v248 = v385
		goto L54
	} else {
		goto L86
	}
L58:
	;
	if v259 == int32(2) {
		v383 = v246
		v385 = v248
		goto L57
	} else {
		goto L59
	}
L59:
	;
	v263 = l5
	goto L60
L60:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4)))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	if v278 == v254 {
		v383 = v246
		v385 = v248
		goto L57
	} else {
		goto L62
	}
L61:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 284, 4)))
	v283 = m.T0[v282].(func(*base.Module, int32) int32)(m, v254)
	mBase = m.M
	v284 = m.ExcPending
	if v284 != 0 {
		goto L17
	} else {
		goto L64
	}
L62:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 4)))
	if v280 != 0 {
		v263 = v280
		goto L60
	} else {
		goto L63
	}
L63:
	;
	goto L61
L64:
	;
	if v283 != 0 {
		v383 = v246
		v385 = v248
		goto L57
	} else {
		goto L65
	}
L65:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 396, 4)))
	v287 = m.T0[v286].(func(*base.Module, int32) int32)(m, v254)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L17
	} else {
		goto L66
	}
L66:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 112, 4)))
	v291 = m.T0[v290].(func(*base.Module, int32) int32)(m, v287)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L17
	} else {
		goto L67
	}
L67:
	;
	if v291 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 236, 4)))
	v297 = m.T0[v296].(func(*base.Module, int32) int64)(m, v254)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L17
	} else {
		goto L71
	}
L69:
	;
	goto L70
L70:
	;
	v310 = v246
	v312 = v248
	goto L73
L71:
	;
	if v297&int64(4611686018427387904) != int64(0) {
		v383 = v246
		v385 = v248
		goto L57
	} else {
		goto L72
	}
L72:
	;
	goto L70
L73:
	;
	v317 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 72, 2))))
	if v317 < v241 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L50
L75:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 4, 4)))
	if v375 != 0 {
		v310 = v375
		v312 = v374
		goto L73
	} else {
		goto L85
	}
L76:
	;
	if v241 < v317 {
		v383 = v310
		v385 = v312
		goto L57
	} else {
		goto L77
	}
L77:
	;
	v321 = l5
	goto L78
L78:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 4, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	v336 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 42, 1))) = uint8(v336)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 2))) = uint16(v336)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 88, 4)))
	v344 = m.T0[v343].(func(*base.Module, int32, int32, int32) int32)(m, v335, v310, v17+int32(40))
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L17
	} else {
		goto L80
	}
L79:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 204, 4)))
	m.T0[v350].(func(*base.Module, int32, int32))(m, v17+int32(40), v310)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L17
	} else {
		goto L83
	}
L80:
	;
	if v344 != 0 {
		goto L75
	} else {
		goto L81
	}
L81:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 4)))
	if v346 != 0 {
		v321 = v346
		goto L78
	} else {
		goto L82
	}
L82:
	;
	goto L79
L83:
	;
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v353
	F_my_error(m, int32(1055), int32(0), v17)
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L17
	} else {
		goto L84
	}
L84:
	;
	v455 = int32(1)
	goto L1
L85:
	;
	goto L74
L86:
	;
	goto L55
L87:
	;
	v408 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 1))) = uint8(v408)
	goto L3
L88:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v445
	F_my_error(m, int32(1056), int32(0), v17+int32(16))
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L17
	} else {
		goto L89
	}
L89:
	;
	v455 = int32(1)
	goto L1
}
func F__Z11setup_orderP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTR4ListIS2_ES9_P8st_orderb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int64
	_ = v41
	var v42 int32
	_ = v42
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v110 int32
	_ = v110
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v195 int32
	_ = v195
	var v202 int32
	_ = v202
	var v211 int32
	_ = v211
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v309 int32
	_ = v309
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v362 int32
	_ = v362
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
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v401 int32
	_ = v401
	v15 = m.G0
	v17 = v15 - int32(48)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 2320, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 568, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7180, 4))) = int32(16)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v26 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if l5 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1432, 4)))
	v37 = base.B2i32(v20 != v35)
	goto L1
L3:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 24, 4)))
	if base.Ui32(v27-int32(1)) < base.Ui32(int32(3)) {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 152, 4)))
	if v33 != 0 {
		goto L2
	} else {
		goto L7
	}
L6:
	;
	v37 = int32(1)
	goto L1
L7:
	;
	v37 = int32(1)
	goto L1
L8:
	;
	m.G0 = v17 + int32(48)
	return v401
L9:
	;
	v401 = int32(0)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if l6 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L12:
	;
	v351 = int32(1)
	v352 = int32(0)
	v355 = F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m, l0, v42, l2, l5, l3, l4, v352, v351, v352)
	mBase = m.M
	v356 = m.ExcPending
	if v356 != 0 {
		goto L27
	} else {
		goto L106
	}
L13:
	;
	v346 = int32(0)
	F_my_error(m, int32(4016), v346, v346)
	mBase = m.M
	v349 = m.ExcPending
	if v349 != 0 {
		goto L27
	} else {
		goto L105
	}
L14:
	;
	v309 = l5
	goto L99
L15:
	;
	v249 = int32(1)
	v253 = F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m, l0, v42, l2, l5, l3, l4, int32(0), v249, v249)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L27
	} else {
		goto L81
	}
L16:
	;
	v202 = l5
	goto L67
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4))) = v181
	F_my_error(m, int32(3028), int32(0), v17+int32(16))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L27
	} else {
		goto L66
	}
L18:
	;
	if v21 == int32(6) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	if v21 == int32(6) {
		goto L44
	} else {
		goto L45
	}
L21:
	;
	if v37 != 0 {
		goto L12
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if v37 != 0 {
		goto L14
	} else {
		goto L34
	}
L24:
	;
	v53 = l5
	v54 = int32(1)
	goto L25
L25:
	;
	v62 = int32(0)
	v65 = F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m, l0, v42, l2, v53, l3, l4, v62, int32(1), v62)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v401 = int32(0)
	goto L8
L27:
	;
	return int32(0)
L28:
	;
	if v65 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v401 = int32(1)
	goto L8
L30:
	;
	goto L31
L31:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 70, 1))))
	if v72&int32(10) != 0 {
		v181 = v54
		goto L17
	} else {
		goto L32
	}
L32:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	if v78 != 0 {
		v53 = v78
		v54 = v54 + int32(1)
		goto L25
	} else {
		goto L33
	}
L33:
	;
	goto L26
L34:
	;
	v85 = l5
	v86 = int32(1)
	goto L35
L35:
	;
	v94 = int32(0)
	v97 = F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m, l0, v42, l2, v85, l3, l4, v94, int32(1), v94)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L27
	} else {
		goto L37
	}
L36:
	;
	v401 = int32(0)
	goto L8
L37:
	;
	if v97 != 0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v401 = int32(1)
	goto L8
L39:
	;
	goto L40
L40:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100)), 0, 4)))
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 70, 2))))
	if v102&int32(2) != 0 {
		goto L13
	} else {
		goto L41
	}
L41:
	;
	if v102&int32(8) != 0 {
		v181 = v86
		goto L17
	} else {
		goto L42
	}
L42:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	if v110 != 0 {
		v85 = v110
		v86 = v86 + int32(1)
		goto L35
	} else {
		goto L43
	}
L43:
	;
	goto L36
L44:
	;
	if v37 != 0 {
		goto L15
	} else {
		goto L47
	}
L45:
	;
	goto L46
L46:
	;
	if v37 != 0 {
		goto L16
	} else {
		goto L56
	}
L47:
	;
	v119 = l5
	v120 = int32(1)
	goto L48
L48:
	;
	v129 = int32(1)
	v131 = F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m, l0, v42, l2, v119, l3, l4, int32(0), v129, v129)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L27
	} else {
		goto L50
	}
L49:
	;
	v401 = int32(0)
	goto L8
L50:
	;
	if v131 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v401 = int32(1)
	goto L8
L52:
	;
	goto L53
L53:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 70, 1))))
	if v136&int32(10) != 0 {
		v181 = v120
		goto L17
	} else {
		goto L54
	}
L54:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	if v142 != 0 {
		v119 = v142
		v120 = v120 + int32(1)
		goto L48
	} else {
		goto L55
	}
L55:
	;
	goto L49
L56:
	;
	v149 = l5
	v150 = int32(1)
	goto L57
L57:
	;
	v159 = int32(1)
	v161 = F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m, l0, v42, l2, v149, l3, l4, int32(0), v159, v159)
	mBase = m.M
	v162 = m.ExcPending
	if v162 != 0 {
		goto L27
	} else {
		goto L59
	}
L58:
	;
	v401 = int32(0)
	goto L8
L59:
	;
	if v161 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v401 = int32(1)
	goto L8
L61:
	;
	goto L62
L62:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 4, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4)))
	v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 70, 2))))
	if v166&int32(2) != 0 {
		goto L13
	} else {
		goto L63
	}
L63:
	;
	if v166&int32(8) != 0 {
		v181 = v150
		goto L17
	} else {
		goto L64
	}
L64:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	if v174 != 0 {
		v149 = v174
		v150 = v150 + int32(1)
		goto L57
	} else {
		goto L65
	}
L65:
	;
	goto L58
L66:
	;
	v401 = int32(1)
	goto L8
L67:
	;
	v211 = int32(1)
	v215 = F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m, l0, v42, l2, v202, l3, l4, int32(0), v211, v211)
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L27
	} else {
		goto L69
	}
L68:
	;
	v401 = int32(0)
	goto L8
L69:
	;
	if v215 != 0 {
		v401 = v211
		goto L8
	} else {
		goto L70
	}
L70:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 0, 4)))
	v219 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 70, 2))))
	if v219&int32(2) != 0 {
		goto L13
	} else {
		goto L71
	}
L71:
	;
	if v219&int32(8) == int32(0) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	if v248 != 0 {
		v202 = v248
		goto L67
	} else {
		goto L80
	}
L73:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 112, 4)))
	v228 = m.T0[v227].(func(*base.Module, int32) int32)(m, v218)
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L27
	} else {
		goto L74
	}
L74:
	;
	if v228 == int32(2) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 70, 1))))
	if v232&int32(2) == int32(0) {
		goto L72
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8))) = v41
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 328, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8))) = v41
	m.T0[v239].(func(*base.Module, int32, int32, int32, int32, int32))(m, v218, l0, v17+int32(24), l4, int32(2))
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L27
	} else {
		goto L79
	}
L78:
	;
	goto L77
L79:
	;
	goto L72
L80:
	;
	goto L68
L81:
	;
	if v253 != 0 {
		v401 = v249
		goto L8
	} else {
		goto L82
	}
L82:
	;
	v260 = l5
	goto L83
L83:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
	v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 70, 2))))
	if v271&int32(8) != 0 {
		goto L87
	} else {
		goto L88
	}
L84:
	;
	v401 = int32(0)
	goto L8
L85:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	if v296 != 0 {
		goto L94
	} else {
		goto L95
	}
L86:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8))) = v41
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 328, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = v41
	m.T0[v288].(func(*base.Module, int32, int32, int32, int32, int32))(m, v270, l0, v17+int32(8), l4, int32(2))
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L27
	} else {
		goto L93
	}
L87:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 112, 4)))
	v276 = m.T0[v275].(func(*base.Module, int32) int32)(m, v270)
	mBase = m.M
	v277 = m.ExcPending
	if v277 != 0 {
		goto L27
	} else {
		goto L90
	}
L88:
	;
	v281 = v271
	goto L89
L89:
	;
	if v281&int32(2) == int32(0) {
		goto L85
	} else {
		goto L92
	}
L90:
	;
	if v276 != int32(2) {
		goto L86
	} else {
		goto L91
	}
L91:
	;
	v280 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 70, 2))))
	v281 = v280
	goto L89
L92:
	;
	goto L86
L93:
	;
	goto L85
L94:
	;
	v297 = int32(1)
	v301 = F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m, l0, v42, l2, v296, l3, l4, int32(0), v297, v297)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L27
	} else {
		goto L97
	}
L95:
	;
	goto L96
L96:
	;
	goto L84
L97:
	;
	if v301 != 0 {
		v401 = v297
		goto L8
	} else {
		goto L98
	}
L98:
	;
	v260 = v296
	goto L83
L99:
	;
	v318 = int32(1)
	v319 = int32(0)
	v322 = F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m, l0, v42, l2, v309, l3, l4, v319, v318, v319)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L27
	} else {
		goto L101
	}
L100:
	;
	v401 = int32(0)
	goto L8
L101:
	;
	if v322 != 0 {
		v401 = v318
		goto L8
	} else {
		goto L102
	}
L102:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 4, 4)))
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4)))
	v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 70, 1))))
	if v326&int32(2) != 0 {
		goto L13
	} else {
		goto L103
	}
L103:
	;
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 0, 4)))
	if v330 != 0 {
		v309 = v330
		goto L99
	} else {
		goto L104
	}
L104:
	;
	goto L100
L105:
	;
	v401 = int32(1)
	goto L8
L106:
	;
	if v355 != 0 {
		v401 = v351
		goto L8
	} else {
		goto L107
	}
L107:
	;
	v362 = l5
	goto L108
L108:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 4, 4)))
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 4)))
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 70, 1))))
	if v373&int32(2) != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v401 = int32(0)
	goto L8
L110:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 40, 8))) = v41
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 328, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 8))) = v41
	m.T0[v378].(func(*base.Module, int32, int32, int32, int32, int32))(m, v372, l0, v17+int32(32), l4, int32(2))
	mBase = m.M
	v384 = m.ExcPending
	if v384 != 0 {
		goto L27
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 0, 4)))
	if v386 != 0 {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	goto L112
L114:
	;
	v387 = int32(1)
	v388 = int32(0)
	v391 = F__ZL18find_order_in_listP3THD20Bounds_checked_arrayIP4ItemEP10TABLE_LISTP8st_orderR4ListIS2_ESB_bbb(m, l0, v42, l2, v386, l3, l4, v388, v387, v388)
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L27
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	goto L109
L117:
	;
	if v391 != 0 {
		v401 = v387
		goto L8
	} else {
		goto L118
	}
L118:
	;
	v362 = v386
	goto L108
}
