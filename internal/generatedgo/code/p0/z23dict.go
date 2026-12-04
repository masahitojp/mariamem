package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z23dict_acquire_mdl_sharedILb1EEP12dict_table_tS1_P3THDPP10MDL_ticket15dict_table_op_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v170 int64
	_ = v170
	var v177 int32
	_ = v177
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v277 int32
	_ = v277
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v303 int64
	_ = v303
	var v305 int32
	_ = v305
	var v315 int32
	_ = v315
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v410 int32
	_ = v410
	var v415 int32
	_ = v415
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v446 int32
	_ = v446
	var v449 int32
	_ = v449
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v487 int32
	_ = v487
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v504 int32
	_ = v504
	var v510 int32
	_ = v510
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v555 int32
	_ = v555
	var v559 int32
	_ = v559
	var v565 int32
	_ = v565
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v606 int32
	_ = v606
	var v613 int32
	_ = v613
	var v617 int32
	_ = v617
	var v628 int32
	_ = v628
	var v633 int32
	_ = v633
	var v642 int32
	_ = v642
	var v645 int32
	_ = v645
	var v656 int32
	_ = v656
	if l0 == int32(0) {
		v656 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v656
L2:
	;
	if l2 == int32(0) {
		v656 = l0
		goto L1
	} else {
		goto L3
	}
L3:
	;
	goto L4
L4:
	;
	v14 = int32(18741824)
	v17 = F___pthread_rwlock_tryrdlock(m, v14)
	mBase = m.M
	if v17 != int32(10) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v89 = int32(47)
	v90 = F___strchrnul(m, v88, v89)
	mBase = m.M
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 1))))
	if v92 == v89 {
		goto L33
	} else {
		goto L34
	}
L7:
	;
	goto L5
L8:
	;
	goto L7
L9:
	;
	v22 = int32(-100)
	goto L10
L10:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v24 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v37 = F___pthread_rwlock_tryrdlock(m, v14)
	mBase = m.M
	if v37 != int32(10) {
		goto L8
	} else {
		goto L18
	}
L12:
	;
	goto L11
L13:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v27 != 0 {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v28 = base.AtomicFence(m)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v29 == int32(0) {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v32 != 0 {
		goto L12
	} else {
		goto L16
	}
L16:
	;
	v33 = base.AtomicFence(m)
	v35 = v22 + int32(2)
	if v35 != 0 {
		v22 = v35
		goto L10
	} else {
		goto L17
	}
L17:
	;
	goto L12
L18:
	;
	goto L19
L19:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v44 = int32(2147483647)
	if v43&v44 != v44 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L8
L21:
	;
	v79 = F___pthread_rwlock_tryrdlock(m, v14)
	mBase = m.M
	if v79 == int32(10) {
		goto L19
	} else {
		goto L31
	}
L22:
	;
	goto L23
L23:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v55 = base.AtomicRmwCmpxchg32(m, v14, int32(4), v51, v51+int32(1))
	if v51 != v55 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v57 = int32(-1)
	v59 = base.AtomicRmwCmpxchg32(m, v14, int32(0), v43, v57)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 8, 4)))
	v62 = F___timedwait(m, v14, v57)
	mBase = m.M
	goto L26
L25:
	;
	goto L24
L26:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v70 = base.AtomicRmwCmpxchg32(m, v14, int32(4), v66, v66-int32(1))
	if v66 != v70 {
		goto L26
	} else {
		goto L28
	}
L27:
	;
	if v62 == int32(0) {
		goto L21
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	if v62 != int32(27) {
		goto L8
	} else {
		goto L30
	}
L30:
	;
	goto L21
L31:
	;
	goto L20
L32:
	;
	goto L36
L33:
	;
	v96 = v90
	goto L35
L34:
	;
	v96 = int32(0)
	goto L35
L35:
	;
	goto L32
L36:
	;
	v97 = int32(18741824)
	goto L40
L37:
	;
	if v96 == int32(0) {
		v656 = l0
		goto L1
	} else {
		goto L52
	}
L39:
	;
	goto L37
L40:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v109 = int32(1)
	v113 = v108 & int32(2147483647)
	if v113 != v109 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v120 != 0 {
		goto L49
	} else {
		goto L50
	}
L42:
	;
	v116 = v108 - v109
	goto L44
L43:
	;
	v116 = int32(0)
	goto L44
L44:
	;
	if v113 != int32(2147483647) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v120 = v116
	goto L47
L46:
	;
	v120 = int32(0)
	goto L47
L47:
	;
	v122 = base.AtomicRmwCmpxchg32(m, v97, int32(0), v108, v120)
	if v122 != v108 {
		goto L40
	} else {
		goto L48
	}
L48:
	;
	goto L41
L49:
	;
	goto L39
L50:
	;
	v124 = int32(0)
	if base.B2i32(v107 == v124)&base.B2i32(v124 <= v108) != 0 {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	F___wasilibc_futex_wake_wasix(m, v97, v113)
	mBase = m.M
	goto L49
L52:
	;
	if v96 == v88 {
		v656 = l0
		goto L1
	} else {
		goto L53
	}
L53:
	;
	v137 = l1 + int32(296)
	v138 = m.G0
	v140 = v138 - int32(1280)
	m.G0 = v140
	v150 = F__ZNK12dict_table_t10parse_nameILb0EEEbRA193_cS2_PmS3_(m, l0, v140+int32(1072), v140+int32(656), v140+int32(444), v140+int32(440))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	m.G0 = v140 + int32(1280)
	v656 = v645
	goto L1
L55:
	;
	return int32(0)
L56:
	;
	if v150 == int32(0) {
		v645 = l0
		goto L54
	} else {
		goto L57
	}
L57:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 38, 1))))
	if v156&int32(128) != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v642 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v642
	v645 = v642
	goto L54
L59:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v628 == int32(0) {
		goto L234
	} else {
		goto L235
	}
L60:
	;
	v159 = l0
	goto L61
L61:
	;
	v167 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 49, 1))))
	if v167&int32(8) != 0 {
		goto L59
	} else {
		goto L63
	}
L62:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v613 == int32(0) {
		goto L230
	} else {
		goto L231
	}
L63:
	;
	v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 32, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16, 4))) = int32(-1)
	v177 = int32(2)
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, v140+int32(16), v177, v140+int32(1072), v140+int32(656), int32(1), v177, int32(8702545), int32(660))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L55
	} else {
		goto L64
	}
L64:
	;
	v190 = F__ZN11MDL_context16try_acquire_lockEP11MDL_request(m, v137, v140+int32(16))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L55
	} else {
		goto L65
	}
L65:
	;
	if v190 != 0 {
		goto L58
	} else {
		goto L66
	}
L66:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v192
	if v192 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v645 = int32(0)
	goto L54
L68:
	;
	goto L69
L69:
	;
	goto L70
L70:
	;
	goto L72
L71:
	;
	goto L62
L72:
	;
	v212 = int32(18741824)
	v215 = F___pthread_rwlock_tryrdlock(m, v212)
	mBase = m.M
	if v215 != int32(10) {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741868, 0, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741864, 0, 4)))
	v290 = base.I32_rem_u_s(base.I32_wrap_i64(int64(base.Ui64(v170)>>(uint(int64(32))%64)))+base.I32_wrap_i64(v170)*int32(31), v289)
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287+v290<<(uint(int32(2))%32))), 0, 4)))
	if v294 != 0 {
		goto L103
	} else {
		goto L104
	}
L75:
	;
	goto L73
L76:
	;
	goto L75
L77:
	;
	v220 = int32(-100)
	goto L78
L78:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v222 == int32(0) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	v235 = F___pthread_rwlock_tryrdlock(m, v212)
	mBase = m.M
	if v235 != int32(10) {
		goto L76
	} else {
		goto L86
	}
L80:
	;
	goto L79
L81:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v225 != 0 {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v226 = base.AtomicFence(m)
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	if v227 == int32(0) {
		goto L80
	} else {
		goto L83
	}
L83:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	if v230 != 0 {
		goto L80
	} else {
		goto L84
	}
L84:
	;
	v231 = base.AtomicFence(m)
	v233 = v220 + int32(2)
	if v233 != 0 {
		v220 = v233
		goto L78
	} else {
		goto L85
	}
L85:
	;
	goto L80
L86:
	;
	goto L87
L87:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v242 = int32(2147483647)
	if v241&v242 != v242 {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	goto L76
L89:
	;
	v277 = F___pthread_rwlock_tryrdlock(m, v212)
	mBase = m.M
	if v277 == int32(10) {
		goto L87
	} else {
		goto L99
	}
L90:
	;
	goto L91
L91:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v253 = base.AtomicRmwCmpxchg32(m, v212, int32(4), v249, v249+int32(1))
	if v249 != v253 {
		goto L91
	} else {
		goto L93
	}
L92:
	;
	v255 = int32(-1)
	v257 = base.AtomicRmwCmpxchg32(m, v212, int32(0), v241, v255)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 8, 4)))
	v260 = F___timedwait(m, v212, v255)
	mBase = m.M
	goto L94
L93:
	;
	goto L92
L94:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v268 = base.AtomicRmwCmpxchg32(m, v212, int32(4), v264, v264-int32(1))
	if v264 != v268 {
		goto L94
	} else {
		goto L96
	}
L95:
	;
	if v260 == int32(0) {
		goto L89
	} else {
		goto L97
	}
L96:
	;
	goto L95
L97:
	;
	if v260 != int32(27) {
		goto L76
	} else {
		goto L98
	}
L98:
	;
	goto L89
L99:
	;
	goto L88
L100:
	;
	goto L71
L101:
	;
	goto L201
L102:
	;
	v351 = int32(0)
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 38, 1))))
	if v352&int32(128) != 0 {
		v515 = v351
		goto L126
	} else {
		goto L127
	}
L103:
	;
	v295 = v294
	goto L106
L104:
	;
	goto L105
L105:
	;
	goto L110
L106:
	;
	v303 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 0, 8)))
	if v303 == v170 {
		goto L102
	} else {
		goto L108
	}
L107:
	;
	goto L105
L108:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 8, 4)))
	if v305 != 0 {
		v295 = v305
		goto L106
	} else {
		goto L109
	}
L109:
	;
	goto L107
L110:
	;
	v315 = int32(18741824)
	goto L114
L113:
	;
	goto L101
L114:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v327 = int32(1)
	v331 = v326 & int32(2147483647)
	if v331 != v327 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	if v338 != 0 {
		goto L123
	} else {
		goto L124
	}
L116:
	;
	v334 = v326 - v327
	goto L118
L117:
	;
	v334 = int32(0)
	goto L118
L118:
	;
	if v331 != int32(2147483647) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v338 = v334
	goto L121
L120:
	;
	v338 = int32(0)
	goto L121
L121:
	;
	v340 = base.AtomicRmwCmpxchg32(m, v315, int32(0), v326, v338)
	if v340 != v326 {
		goto L114
	} else {
		goto L122
	}
L122:
	;
	goto L115
L123:
	;
	goto L113
L124:
	;
	v342 = int32(0)
	if base.B2i32(v325 == v342)&base.B2i32(v342 <= v326) != 0 {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	F___wasilibc_futex_wake_wasix(m, v315, v331)
	mBase = m.M
	goto L123
L126:
	;
	goto L185
L127:
	;
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 49, 1))))
	if v355&int32(8) != 0 {
		v515 = v351
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 28, 4)))
	if v358 == int32(0) {
		v515 = v351
		goto L126
	} else {
		goto L129
	}
L129:
	;
	v362 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v358, int32(92), 4)))))
	if base.Ui32(int32(1073741824)) <= base.Ui32(v362) {
		v515 = v351
		goto L126
	} else {
		goto L130
	}
L130:
	;
	v367 = base.AtomicRmwAdd32(m, v295, int32(352), int32(1))
	v376 = F__ZNK12dict_table_t10parse_nameILb1EEEbRA193_cS2_PmS3_(m, v295, v140+int32(864), v140+int32(448), v140+int32(16), v140+int32(12))
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L55
	} else {
		goto L131
	}
L131:
	;
	if v376 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v515 = v295
	goto L126
L133:
	;
	goto L134
L134:
	;
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v380 != 0 {
		goto L135
	} else {
		goto L136
	}
L135:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 444, 4)))
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16, 4)))
	if v381 != v382 {
		goto L138
	} else {
		goto L139
	}
L136:
	;
	goto L137
L137:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 444, 4))) = v492
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 440, 4))) = v494
	v497 = v494 + int32(1)
	if v497 != 0 {
		goto L178
	} else {
		goto L179
	}
L138:
	;
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v137, v380)
	mBase = m.M
	v487 = m.ExcPending
	if v487 != 0 {
		goto L55
	} else {
		goto L177
	}
L139:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 440, 4)))
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 12, 4)))
	if v384 != v385 {
		goto L138
	} else {
		goto L140
	}
L140:
	;
	v391 = int32(0)
	if v381 == v391 {
		v415 = v391
		goto L142
	} else {
		goto L143
	}
L141:
	;
	if v415 != 0 {
		goto L138
	} else {
		goto L150
	}
L142:
	;
	goto L141
L143:
	;
	v396 = v140 + int32(1072)
	v397 = v140 + int32(864)
	v398 = v381
	goto L144
L144:
	;
	v402 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 1))))
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 0, 1))))
	if v402 == v403 {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	v415 = v402 - v403
	goto L142
L146:
	;
	v405 = int32(1)
	v410 = v398 - v405
	if v410 != 0 {
		v396 = v396 + v405
		v397 = v397 + v405
		v398 = v410
		goto L144
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	goto L145
L149:
	;
	v415 = v391
	goto L142
L150:
	;
	v422 = int32(0)
	if v384 == v422 {
		v446 = v422
		goto L152
	} else {
		goto L153
	}
L151:
	;
	if v446 != 0 {
		goto L138
	} else {
		goto L160
	}
L152:
	;
	goto L151
L153:
	;
	v427 = v140 + int32(656)
	v428 = v140 + int32(448)
	v429 = v384
	goto L154
L154:
	;
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 1))))
	v434 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 1))))
	if v433 == v434 {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	v446 = v433 - v434
	goto L152
L156:
	;
	v436 = int32(1)
	v441 = v429 - v436
	if v441 != 0 {
		v427 = v427 + v436
		v428 = v428 + v436
		v429 = v441
		goto L154
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	goto L155
L159:
	;
	v446 = v422
	goto L152
L160:
	;
	goto L161
L161:
	;
	v449 = int32(18741824)
	goto L165
L164:
	;
	v645 = v295
	goto L54
L165:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v461 = int32(1)
	v465 = v460 & int32(2147483647)
	if v465 != v461 {
		goto L167
	} else {
		goto L168
	}
L166:
	;
	if v472 != 0 {
		goto L174
	} else {
		goto L175
	}
L167:
	;
	v468 = v460 - v461
	goto L169
L168:
	;
	v468 = int32(0)
	goto L169
L169:
	;
	if v465 != int32(2147483647) {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v472 = v468
	goto L172
L171:
	;
	v472 = int32(0)
	goto L172
L172:
	;
	v474 = base.AtomicRmwCmpxchg32(m, v449, int32(0), v460, v472)
	if v474 != v460 {
		goto L165
	} else {
		goto L173
	}
L173:
	;
	goto L166
L174:
	;
	goto L164
L175:
	;
	v476 = int32(0)
	if base.B2i32(v459 == v476)&base.B2i32(v476 <= v460) != 0 {
		goto L174
	} else {
		goto L176
	}
L176:
	;
	F___wasilibc_futex_wake_wasix(m, v449, v465)
	mBase = m.M
	goto L174
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	goto L137
L178:
	;
	base.MemoryCopy(m, v140+int32(656), v140+int32(448), v497)
	goto L180
L179:
	;
	goto L180
L180:
	;
	v504 = v492 + int32(1)
	if v504 != 0 {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	base.MemoryCopy(m, v140+int32(1072), v140+int32(864), v504)
	goto L183
L182:
	;
	goto L183
L183:
	;
	v510 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 38, 1))))
	if v510&int32(128) == int32(0) {
		v159 = v295
		goto L61
	} else {
		goto L184
	}
L184:
	;
	goto L59
L185:
	;
	v517 = int32(18741824)
	goto L189
L188:
	;
	v606 = v515
	goto L100
L189:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v529 = int32(1)
	v533 = v528 & int32(2147483647)
	if v533 != v529 {
		goto L191
	} else {
		goto L192
	}
L190:
	;
	if v540 != 0 {
		goto L198
	} else {
		goto L199
	}
L191:
	;
	v536 = v528 - v529
	goto L193
L192:
	;
	v536 = int32(0)
	goto L193
L193:
	;
	if v533 != int32(2147483647) {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v540 = v536
	goto L196
L195:
	;
	v540 = int32(0)
	goto L196
L196:
	;
	v542 = base.AtomicRmwCmpxchg32(m, v517, int32(0), v528, v540)
	if v542 != v528 {
		goto L189
	} else {
		goto L197
	}
L197:
	;
	goto L190
L198:
	;
	goto L188
L199:
	;
	v544 = int32(0)
	if base.B2i32(v527 == v544)&base.B2i32(v544 <= v528) != 0 {
		goto L198
	} else {
		goto L200
	}
L200:
	;
	F___wasilibc_futex_wake_wasix(m, v517, v533)
	mBase = m.M
	goto L198
L201:
	;
	v555 = int32(0)
	v559 = base.AtomicRmwCmpxchg32(m, int32(18741824), v555, v555, int32(2147483647))
	goto L205
L202:
	;
	if v559 != 0 {
		goto L208
	} else {
		goto L209
	}
L204:
	;
	goto L202
L205:
	;
	goto L207
L207:
	;
	goto L204
L208:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L55
	} else {
		goto L211
	}
L209:
	;
	goto L210
L210:
	;
	v567 = F__Z21dict_load_table_on_idy17dict_err_ignore_t(m, v170, int32(1))
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L55
	} else {
		goto L212
	}
L211:
	;
	goto L210
L212:
	;
	goto L213
L213:
	;
	v569 = int32(18741824)
	goto L217
L214:
	;
	if v567 != 0 {
		goto L70
	} else {
		goto L229
	}
L216:
	;
	goto L214
L217:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 4, 4)))
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741824, 0, 4)))
	v581 = int32(1)
	v585 = v580 & int32(2147483647)
	if v585 != v581 {
		goto L219
	} else {
		goto L220
	}
L218:
	;
	if v592 != 0 {
		goto L226
	} else {
		goto L227
	}
L219:
	;
	v588 = v580 - v581
	goto L221
L220:
	;
	v588 = int32(0)
	goto L221
L221:
	;
	if v585 != int32(2147483647) {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v592 = v588
	goto L224
L223:
	;
	v592 = int32(0)
	goto L224
L224:
	;
	v594 = base.AtomicRmwCmpxchg32(m, v569, int32(0), v580, v592)
	if v594 != v580 {
		goto L217
	} else {
		goto L225
	}
L225:
	;
	goto L218
L226:
	;
	goto L216
L227:
	;
	v596 = int32(0)
	if base.B2i32(v579 == v596)&base.B2i32(v596 <= v580) != 0 {
		goto L226
	} else {
		goto L228
	}
L228:
	;
	F___wasilibc_futex_wake_wasix(m, v569, v585)
	mBase = m.M
	goto L226
L229:
	;
	v606 = int32(0)
	goto L100
L230:
	;
	v645 = v606
	goto L54
L231:
	;
	goto L232
L232:
	;
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v137, v613)
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L55
	} else {
		goto L233
	}
L233:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	v645 = v606
	goto L54
L234:
	;
	v645 = int32(0)
	goto L54
L235:
	;
	goto L236
L236:
	;
	F__ZN11MDL_context12release_lockEP10MDL_ticket(m, v137, v628)
	mBase = m.M
	v633 = m.ExcPending
	if v633 != 0 {
		goto L55
	} else {
		goto L237
	}
L237:
	;
	goto L58
}
