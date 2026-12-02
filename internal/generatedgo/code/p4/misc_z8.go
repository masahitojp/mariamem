package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z8closefrmP5TABLE(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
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
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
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
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v94 int64
	_ = v94
	var v101 int32
	_ = v101
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__Z8closefrmP5TABLE(m, v4)
	mBase = m.M
	v6 = m.ExcPending
	if v6 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 4)))
	if v7 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	return
L5:
	;
	goto L3
L6:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v9 = F__ZN7handler8ha_closeEv(m, v8)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 1))))
	if v15 == int32(1) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L8
L10:
	;
	v18 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 1))) = uint8(v18)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	F_my_free(m, v20)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L4
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v23, v23__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0+int32(168), int32(0), v23, v23__h)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 656, 4)))
	if v26 != 0 {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L12
L14:
	;
	F__ZN11Query_arena10free_itemsEv(m, v26)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v29 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L16
L18:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
	if v30 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v51 != 0 {
		goto L28
	} else {
		goto L29
	}
L21:
	;
	v34 = v30
	v35 = v29 + int32(4)
	goto L24
L22:
	;
	goto L23
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4))) = int32(0)
	goto L20
L24:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
	m.T0[v37].(func(*base.Module, int32))(m, v34)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L4
	} else {
		goto L26
	}
L25:
	;
	goto L23
L26:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	if v40 != 0 {
		v34 = v40
		v35 = v35 + int32(4)
		goto L24
	} else {
		goto L27
	}
L27:
	;
	goto L25
L28:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4)))
	m.T0[v53].(func(*base.Module, int32))(m, v51)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L4
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
	if v58 != 0 {
		goto L32
	} else {
		goto L33
	}
L31:
	;
	goto L30
L32:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 160, 4)))
	F__Z10free_itemsP4Item(m, v59)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L4
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 684, 4)))
	if v67 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
	v63 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 160, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4))) = v63
	goto L34
L36:
	;
	F_free_root(m, l0+int32(560), int32(0))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L4
	} else {
		goto L44
	}
L37:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v71 = int32(176)
	v73 = F___pthread_mutex_lock(m, v70+v71)
	mBase = m.M
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
	v76 = v74 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v76
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v81 = F___pthread_mutex_unlock(m, v78+v71)
	mBase = m.M
	if v76 != 0 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v82 = F__ZN19TABLE_STATISTICS_CBD2Ev(m, v67)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L4
	} else {
		goto L39
	}
L39:
	;
	if v82 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	goto L36
L41:
	;
	F_dlfree(m, v82)
	mBase = m.M
	goto L40
L42:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v87 == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v91 = F_malloc_usable_size(m, v82)
	mBase = m.M
	v94 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v91))
	goto L41
L44:
	;
	return
}
func F__Z8cmp_datammbPKhmS0_m(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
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
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v315 int32
	_ = v315
	var v343 int32
	_ = v343
	var v347 float64
	_ = v347
	var v348 float64
	_ = v348
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v356 float32
	_ = v356
	var v357 float32
	_ = v357
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v433 int32
	_ = v433
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v455 float64
	_ = v455
	var v456 float64
	_ = v456
	var v458 int32
	_ = v458
	var v461 float64
	_ = v461
	var v462 float64
	_ = v462
	var v466 float64
	_ = v466
	var v467 float64
	_ = v467
	var v471 float64
	_ = v471
	var v472 float64
	_ = v472
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v484 int32
	_ = v484
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v539 int32
	_ = v539
	var v544 int32
	_ = v544
	var v551 int32
	_ = v551
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v598 int32
	_ = v598
	v8 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(160)
	m.G0 = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 152, 4))) = l0
	v20 = int32(-1)
	if base.B2i32(l4 != v20)&base.B2i32(l6 != v20) == v8 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v16 + int32(160)
	return v598
L2:
	;
	if l2 == int32(0) {
		v598 = v581
		goto L1
	} else {
		goto L176
	}
L3:
	;
	if l4 == l6 {
		v598 = int32(0)
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	goto L10
L6:
	;
	v29 = int32(-1)
	if l4 == v29 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v33 = v29
	goto L9
L8:
	;
	v33 = int32(1)
	goto L9
L9:
	;
	v581 = v33
	goto L2
L10:
	;
	switch l0 - int32(1) {
	case 0, 1:
		goto L15
	case 2, 3:
		goto L20
	case 4:
		goto L18
	case 5, 6, 7:
		goto L14
	case 8:
		goto L21
	case 9:
		goto L22
	case 10:
		goto L23
	case 11:
		goto L17
	case 12:
		goto L16
	case 13:
		goto L19
	default:
		goto L24
	}
L11:
	;
	F__ZN2ib5fatalD2Ev(m, v557)
	mBase = m.M
	v580 = m.ExcPending
	if v580 != 0 {
		goto L173
	} else {
		goto L175
	}
L12:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v578 = m.ExcPending
	if v578 != 0 {
		goto L173
	} else {
		goto L174
	}
L13:
	;
	v551 = v16 + int32(8)
	base.MemoryFill(m, v551, int32(0), int32(140))
	v557 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v551)
	mBase = m.M
	v558 = m.ExcPending
	if v558 != 0 {
		goto L12
	} else {
		goto L170
	}
L14:
	;
	if base.Ui32(l6) < base.Ui32(l4) {
		goto L154
	} else {
		goto L155
	}
L15:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519944, 0, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 8, 4)))
	v516 = m.T0[v515].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18519836), l3, l4, l5, l6)
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L12
	} else {
		goto L153
	}
L16:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(14))%32))&int32(131068))), 18917120, 4)))
	if v502 == int32(0) {
		goto L13
	} else {
		goto L148
	}
L17:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(l1)>>(uint(int32(14))%32))&int32(131068))), 18917120, 4)))
	if v491 == int32(0) {
		goto L13
	} else {
		goto L146
	}
L18:
	;
	if l1&int32(1024) != 0 {
		goto L14
	} else {
		goto L145
	}
L19:
	;
	if l1&int32(2048) == int32(0) {
		goto L14
	} else {
		goto L132
	}
L20:
	;
	if l1&int32(2147418112) == int32(4128768) {
		goto L14
	} else {
		goto L99
	}
L21:
	;
	v356 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v357 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.F32_gt(v356, v357) != 0 {
		goto L93
	} else {
		goto L94
	}
L22:
	;
	v347 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	v348 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	if base.F64_gt(v347, v348) != 0 {
		goto L87
	} else {
		goto L88
	}
L23:
	;
	if l4 != 0 {
		goto L31
	} else {
		goto L32
	}
L24:
	;
	v37 = v16 + int32(8)
	base.MemoryFill(m, v37, int32(0), int32(140))
	v43 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v37)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L12
	} else {
		goto L25
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 156, 4))) = int32(8918961)
	v49 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v43, v16+int32(156))
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L12
	} else {
		goto L26
	}
L26:
	;
	v53 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v49, v16+int32(152))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L12
	} else {
		goto L27
	}
L27:
	;
	F__ZN2ib5fatalD2Ev(m, v43)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L12
	} else {
		goto L28
	}
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L29:
	;
	v581 = v343
	goto L2
L30:
	;
	if l6 == int32(0) {
		v133 = l5
		v136 = v8
		goto L38
	} else {
		goto L39
	}
L31:
	;
	v61 = l3
	v62 = l4
	goto L34
L32:
	;
	v81 = l3
	goto L33
L33:
	;
	v95 = v81
	v96 = int32(0)
	goto L30
L34:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	if v71 != int32(32) {
		v95 = v61
		v96 = v62
		goto L30
	} else {
		goto L36
	}
L35:
	;
	v81 = l3 + l4
	goto L33
L36:
	;
	v74 = int32(1)
	v77 = v62 - v74
	if v77 != 0 {
		v61 = v61 + v74
		v62 = v77
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))))
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 1))))
	if v142 == int32(45) {
		goto L49
	} else {
		goto L50
	}
L39:
	;
	v113 = l5
	v114 = l6
	goto L40
L40:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 1))))
	if v121 != int32(32) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v133 = l5 + l6
	v136 = v8
	goto L38
L42:
	;
	v133 = v113
	v136 = v114
	goto L38
L43:
	;
	goto L44
L44:
	;
	v124 = int32(1)
	v127 = v114 - v124
	if v127 != 0 {
		v113 = v113 + v124
		v114 = v127
		goto L40
	} else {
		goto L45
	}
L45:
	;
	goto L41
L46:
	;
	v343 = int32(0)
	goto L29
L47:
	;
	v343 = v315
	goto L29
L48:
	;
	if v166 != 0 {
		goto L55
	} else {
		goto L56
	}
L49:
	;
	if v141&int32(255) != int32(45) {
		v315 = int32(-1)
		goto L47
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v159 = int32(1)
	if v141&int32(255) == int32(45) {
		v315 = v159
		goto L47
	} else {
		goto L53
	}
L52:
	;
	v151 = int32(1)
	v164 = int32(-1)
	v165 = v95 + v151
	v166 = v96 - v151
	v167 = v133 + v151
	v168 = v136 - v151
	goto L48
L53:
	;
	v164 = v159
	v165 = v95
	v166 = v96
	v167 = v133
	v168 = v136
	goto L48
L54:
	;
	if v168 != 0 {
		goto L63
	} else {
		goto L64
	}
L55:
	;
	v173 = v165
	v174 = v166
	goto L58
L56:
	;
	v196 = v165
	goto L57
L57:
	;
	v210 = v196
	v211 = int32(0)
	goto L54
L58:
	;
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 1))))
	if base.B2i32(v183 != int32(48))&base.B2i32(v183 != int32(43)) != 0 {
		v210 = v173
		v211 = v174
		goto L54
	} else {
		goto L60
	}
L59:
	;
	v196 = v165 + v166
	goto L57
L60:
	;
	v189 = int32(1)
	v192 = v174 - v189
	if v192 != 0 {
		v173 = v173 + v189
		v174 = v192
		goto L58
	} else {
		goto L61
	}
L61:
	;
	goto L59
L62:
	;
	if v211 == v266 {
		goto L71
	} else {
		goto L72
	}
L63:
	;
	v226 = v167
	v229 = v168
	goto L66
L64:
	;
	v249 = v167
	goto L65
L65:
	;
	v263 = v249
	v266 = int32(0)
	goto L62
L66:
	;
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 0, 1))))
	if base.B2i32(v234 != int32(48))&base.B2i32(v234 != int32(43)) != 0 {
		v263 = v226
		v266 = v229
		goto L62
	} else {
		goto L68
	}
L67:
	;
	v249 = v167 + v168
	goto L65
L68:
	;
	v240 = int32(1)
	v243 = v229 - v240
	if v243 != 0 {
		v226 = v226 + v240
		v229 = v243
		goto L66
	} else {
		goto L69
	}
L69:
	;
	goto L67
L70:
	;
	v279 = v210
	v280 = v211
	v281 = v263
	goto L78
L71:
	;
	if v211 != 0 {
		goto L70
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	if base.Ui32(v211) < base.Ui32(v266) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L46
L75:
	;
	v275 = int32(0) - v164
	goto L77
L76:
	;
	v275 = v164
	goto L77
L77:
	;
	v343 = v275
	goto L29
L78:
	;
	v289 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 1))))
	v290 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 1))))
	if v289 == v290 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	if base.Ui32(v290) < base.Ui32(v289) {
		goto L84
	} else {
		goto L85
	}
L80:
	;
	v292 = int32(1)
	v297 = v280 - v292
	if v297 != 0 {
		v279 = v279 + v292
		v280 = v297
		v281 = v281 + v292
		goto L78
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	goto L79
L83:
	;
	goto L46
L84:
	;
	v301 = v164
	goto L86
L85:
	;
	v301 = int32(0) - v164
	goto L86
L86:
	;
	v315 = v301
	goto L47
L87:
	;
	v350 = int32(-1)
	goto L89
L88:
	;
	v350 = int32(0)
	goto L89
L89:
	;
	if base.F64_lt(v347, v348) != 0 {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	v352 = int32(1)
	goto L92
L91:
	;
	v352 = v350
	goto L92
L92:
	;
	v581 = v352
	goto L2
L93:
	;
	v359 = int32(-1)
	goto L95
L94:
	;
	v359 = int32(0)
	goto L95
L95:
	;
	if base.F32_lt(v356, v357) != 0 {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v361 = int32(1)
	goto L98
L97:
	;
	v361 = v359
	goto L98
L98:
	;
	v581 = v361
	goto L2
L99:
	;
	if base.Ui32(l6) < base.Ui32(l4) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v367 = l6
	goto L102
L101:
	;
	v367 = l4
	goto L102
L102:
	;
	if v367 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v368 = int32(0)
	if v367 == v368 {
		v392 = v368
		goto L107
	} else {
		goto L108
	}
L104:
	;
	v400 = l3
	v401 = l4
	v402 = l5
	v403 = l6
	goto L105
L105:
	;
	if v401 != 0 {
		goto L116
	} else {
		goto L117
	}
L106:
	;
	if v392 != 0 {
		v581 = v392
		goto L2
	} else {
		goto L115
	}
L107:
	;
	goto L106
L108:
	;
	v373 = l3
	v374 = l5
	v375 = v367
	goto L109
L109:
	;
	v379 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 1))))
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v374)), 0, 1))))
	if v379 == v380 {
		goto L111
	} else {
		goto L112
	}
L110:
	;
	v392 = v379 - v380
	goto L107
L111:
	;
	v382 = int32(1)
	v387 = v375 - v382
	if v387 != 0 {
		v373 = v373 + v382
		v374 = v374 + v382
		v375 = v387
		goto L109
	} else {
		goto L114
	}
L112:
	;
	goto L113
L113:
	;
	goto L110
L114:
	;
	v392 = v368
	goto L107
L115:
	;
	v400 = v367 + l3
	v401 = l4 - v367
	v402 = v367 + l5
	v403 = l6 - v367
	goto L105
L116:
	;
	v408 = v400
	goto L119
L117:
	;
	goto L118
L118:
	;
	if v403 == int32(0) {
		goto L123
	} else {
		goto L124
	}
L119:
	;
	v418 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))))
	v420 = v418 - int32(32)
	if v420 != 0 {
		v581 = v420
		goto L2
	} else {
		goto L121
	}
L120:
	;
	v581 = v420
	goto L2
L121:
	;
	v422 = v408 + int32(1)
	if base.Ui32(v422) < base.Ui32(v400+v401) {
		v408 = v422
		goto L119
	} else {
		goto L122
	}
L122:
	;
	goto L120
L123:
	;
	v581 = int32(0)
	goto L2
L124:
	;
	goto L125
L125:
	;
	v433 = v402
	goto L126
L126:
	;
	v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 1))))
	if v441 == int32(32) {
		goto L128
	} else {
		goto L129
	}
L127:
	;
	v581 = int32(32) - v441
	goto L2
L128:
	;
	v445 = v433 + int32(1)
	if base.Ui32(v445) < base.Ui32(v402+v403) {
		v433 = v445
		goto L126
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	goto L127
L131:
	;
	goto L130
L132:
	;
	v455 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
	v456 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	if base.F64_gt(v455, v456) != 0 {
		v484 = int32(1)
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v581 = v484
	goto L2
L134:
	;
	v458 = int32(-1)
	if base.F64_lt(v455, v456) != 0 {
		v478 = v458
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v484 = v478
	goto L133
L136:
	;
	v461 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v462 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 8)))
	if base.F64_gt(v461, v462) != 0 {
		v484 = int32(1)
		goto L133
	} else {
		goto L137
	}
L137:
	;
	if base.F64_lt(v461, v462) != 0 {
		v478 = v458
		goto L135
	} else {
		goto L138
	}
L138:
	;
	v466 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 8)))
	v467 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 8)))
	if base.F64_gt(v466, v467) != 0 {
		v484 = int32(1)
		goto L133
	} else {
		goto L139
	}
L139:
	;
	if base.F64_lt(v466, v467) != 0 {
		v478 = v458
		goto L135
	} else {
		goto L140
	}
L140:
	;
	v471 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 8)))
	v472 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 8)))
	if base.F64_gt(v471, v472) != 0 {
		v478 = int32(1)
		goto L135
	} else {
		goto L141
	}
L141:
	;
	if base.F64_lt(v471, v472) != 0 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v477 = int32(-1)
	goto L144
L143:
	;
	v477 = int32(0)
	goto L144
L144:
	;
	v478 = v477
	goto L135
L145:
	;
	goto L17
L146:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 108, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 8, 4)))
	v496 = m.T0[v495].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v491, l3, l4, l5, l6)
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L12
	} else {
		goto L147
	}
L147:
	;
	v581 = v496
	goto L2
L148:
	;
	if base.Ui32(l6) < base.Ui32(l4) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v506 = l4
	goto L151
L150:
	;
	v506 = l6
	goto L151
L151:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 108, 4)))
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 12, 4)))
	v510 = m.T0[v509].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v502, l3, l4, l5, l6, v506, int32(1))
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L12
	} else {
		goto L152
	}
L152:
	;
	v581 = v510
	goto L2
L153:
	;
	v581 = v516
	goto L2
L154:
	;
	v519 = l6
	goto L156
L155:
	;
	v519 = l4
	goto L156
L156:
	;
	if v519 != 0 {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v520 = int32(0)
	if v519 == v520 {
		v544 = v520
		goto L161
	} else {
		goto L162
	}
L158:
	;
	goto L159
L159:
	;
	v581 = l4 - l6
	goto L2
L160:
	;
	if v544 != 0 {
		v581 = v544
		goto L2
	} else {
		goto L169
	}
L161:
	;
	goto L160
L162:
	;
	v525 = l3
	v526 = l5
	v527 = v519
	goto L163
L163:
	;
	v531 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 0, 1))))
	v532 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 1))))
	if v531 == v532 {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	v544 = v531 - v532
	goto L161
L165:
	;
	v534 = int32(1)
	v539 = v527 - v534
	if v539 != 0 {
		v525 = v525 + v534
		v526 = v526 + v534
		v527 = v539
		goto L163
	} else {
		goto L168
	}
L166:
	;
	goto L167
L167:
	;
	goto L164
L168:
	;
	v544 = v520
	goto L161
L169:
	;
	goto L159
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 156, 4))) = int32(8918692)
	v563 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v557, v16+int32(156))
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L12
	} else {
		goto L171
	}
L171:
	;
	v567 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v563, v16+int32(148))
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L12
	} else {
		goto L172
	}
L172:
	;
	goto L11
L173:
	;
	return int32(0)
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
	v598 = int32(0) - v581
	goto L1
}
func F__Z8eval_cmpP11func_node_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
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
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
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
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(8))), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	if base.B2i32(base.Ui32(int32(3)) <= base.Ui32(v15-int32(266)))&base.B2i32(base.Ui32(int32(2)) < base.Ui32(v15-int32(60))) == int32(0) {
		v27 = int32(0)
		v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
		v35 = F__Z8cmp_datammbPKhmS0_m(m, v28, v29, v27, v31, v32, v33, v34)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return int32(0)
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
			switch v39 - int32(60) {
			case 0:
				v116 = int32(base.Ui32(v35) >> (uint(int32(31)) % 32))
			case 1:
				v116 = base.B2i32(v35 == int32(0))
			case 2:
				v116 = base.B2i32(int32(0) < v35)
			default:
				switch v39 - int32(266) {
				case 0:
					v116 = int32(base.Ui32(v35^int32(-1)) >> (uint(int32(31)) % 32))
				case 1:
					v116 = base.B2i32(v35 <= int32(0))
				case 2:
					v116 = base.B2i32(v35 != int32(0))
				default:
					v116 = v27
				}
			}
			v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			if v119 == int32(0) {
				v123 = F___wrap_malloc(m, int32(1))
				mBase = m.M
				v124 = m.ExcPending
				if v124 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123
					v126 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v126
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v126
					v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
					v132 = v130 & int32(254)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v132)
					v134 = v123
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))) = uint8(v116)
					m.G0 = v9 + int32(16)
					return v116
				}
			} else {
				v134 = v119
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))) = uint8(v116)
				m.G0 = v9 + int32(16)
				return v116
			}
		}
	} else {
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(112))), 0, 4)))
		if v60 == int32(0) {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8813539), int32(8704180), int32(137))
			mBase = m.M
			v144 = m.ExcPending
			if v144 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 12, 4)))
			v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4)))
			v70 = int32(8)
			switch int32(base.Ui32((v64^base.I32_rotr(v64, int32(16)))&int32(-16711936))>>(uint(v70)%32)) ^ base.I32_rotr(v64, v70) {
			case 0:
				v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 1))))
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4)))
				v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
				v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
				v108 = F__Z8cmp_datammbPKhmS0_m(m, v101, v102, int32(0), v104, v105, v106, v107)
				mBase = m.M
				v109 = m.ExcPending
				if v109 != 0 {
					return int32(0)
				} else {
					v112 = v108
					v116 = base.B2i32(v112 == int32(0))
					v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					if v119 == int32(0) {
						v123 = F___wrap_malloc(m, int32(1))
						mBase = m.M
						v124 = m.ExcPending
						if v124 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123
							v126 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v126
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v126
							v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
							v132 = v130 & int32(254)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v132)
							v134 = v123
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))) = uint8(v116)
							m.G0 = v9 + int32(16)
							return v116
						}
					} else {
						v134 = v119
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))) = uint8(v116)
						m.G0 = v9 + int32(16)
						return v116
					}
				}
			case 1:
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(8))), 0, 4)))
				v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 26, 2))))
				v82 = F_get_charset(m, v78&int32(32767), int32(16))
				mBase = m.M
				v83 = m.ExcPending
				if v83 != 0 {
					return int32(0)
				} else {
					if v82 == int32(0) {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8502167), int32(8594943), int32(262))
						mBase = m.M
						v149 = m.ExcPending
						if v149 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 20, 4)))
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 108, 4)))
						v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
						v94 = m.T0[v93].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v82, v86, v87, v88, v89, v9+int32(15))
						mBase = m.M
						v95 = m.ExcPending
						if v95 != 0 {
							return int32(0)
						} else {
							v112 = v94
							v116 = base.B2i32(v112 == int32(0))
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
							if v119 == int32(0) {
								v123 = F___wrap_malloc(m, int32(1))
								mBase = m.M
								v124 = m.ExcPending
								if v124 != 0 {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v123
									v126 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v126
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v126
									v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))))
									v132 = v130 & int32(254)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 1))) = uint8(v132)
									v134 = v123
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))) = uint8(v116)
									m.G0 = v9 + int32(16)
									return v116
								}
							} else {
								v134 = v119
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))) = uint8(v116)
								m.G0 = v9 + int32(16)
								return v116
							}
						}
					}
				}
			default:
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8704180), int32(155))
				mBase = m.M
				v100 = m.ExcPending
				if v100 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
