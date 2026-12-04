package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL8buf_dumpm(m *base.Module, l0 int32) {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v149 int32
	_ = v149
	var v150 int64
	_ = v150
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v181 int64
	_ = v181
	var v184 int64
	_ = v184
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v212 int32
	_ = v212
	var v213 int64
	_ = v213
	var v216 int64
	_ = v216
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v248 int64
	_ = v248
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v311 int64
	_ = v311
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v407 int32
	_ = v407
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v527 int32
	_ = v527
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v536 int64
	_ = v536
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v554 int64
	_ = v554
	var v559 int32
	_ = v559
	var v560 int64
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v578 int32
	_ = v578
	var v581 int64
	_ = v581
	var v584 int32
	_ = v584
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v610 int64
	_ = v610
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	v10 = m.G0
	v12 = v10 - int32(8384)
	m.G0 = v12
	F__ZL22buf_dump_generate_pathPcm(m, v12+int32(4384))
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 192, 4))) = v12 + int32(4384)
	v27 = F_snprintf(m, v12+int32(368), int32(4011), int32(8619791), v12+int32(192))
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 176, 4))) = v12 + int32(4384)
	F__ZL15buf_dump_status15status_severityPKcz(m, int32(0), int32(8509250), v12+int32(176))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 160, 4))) = int32(416)
	v45 = F___wrap_open(m, v12+int32(368), int32(1342214144), v12+int32(160))
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	m.G0 = v12 + int32(8384)
	return
L6:
	;
	v90 = F___pthread_mutex_lock(m, int32(18742272))
	mBase = m.M
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742852, 0, 4)))
	if v92 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L7:
	;
	if int32(0) <= v45 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v50 = F___fdopen(m, v45, int32(8423237))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L1
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v53 = m.G1
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v58 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	if v50 != 0 {
		goto L6
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v12 + int32(368)
	F__ZL15buf_dump_status15status_severityPKcz(m, int32(1), int32(8514805), v12)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L1
	} else {
		goto L20
	}
L14:
	;
	v62 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v62
	v65 = v62
	goto L16
L15:
	;
	v65 = v58
	goto L16
L16:
	;
	v67 = v54 >> (uint(int32(31)) % 32)
	v69 = v54 ^ v67 - v67
	if base.Ui32(v69) <= base.Ui32(int32(79)) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v73 = v69
	goto L19
L18:
	;
	v73 = int32(0)
	goto L19
L19:
	;
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73<<(uint(int32(1))%32))), 8390192, 2))))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 20, 4)))
	v80 = F___lctrans_impl(m, v76+int32(8388608), v79)
	mBase = m.M
	goto L13
L20:
	;
	goto L5
L21:
	;
	v474 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v12+int32(224))
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L1
	} else {
		goto L128
	}
L22:
	;
	v322 = F_fclose(m, v50)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L1
	} else {
		goto L90
	}
L23:
	;
	v96 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	goto L22
L24:
	;
	goto L25
L25:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621296, 0, 4)))
	if v98 == int32(100) {
		v120 = v92
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v122 = v120 << (uint(int32(3)) % 32)
	v123 = F___wrap_malloc(m, v122)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L1
	} else {
		goto L33
	}
L27:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742028, 0, 4)))
	v105 = base.I32_div_u_s(v102*v98, int32(100))
	if base.Ui32(v92) <= base.Ui32(v105) {
		v120 = v92
		goto L26
	} else {
		goto L28
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 148, 4))) = v98
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 144, 4))) = v105
	F__ZL15buf_dump_status15status_severityPKcz(m, int32(0), int32(8427489), v12+int32(144))
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L1
	} else {
		goto L29
	}
L29:
	;
	v115 = int32(1)
	if base.Ui32(v105) <= base.Ui32(v115) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v118 = v115
	goto L32
L31:
	;
	v118 = v105
	goto L32
L32:
	;
	v120 = v118
	goto L26
L33:
	;
	if v123 == int32(0) {
		goto L21
	} else {
		goto L34
	}
L34:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18742856, 0, 4)))
	if v128 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	if v123 == int32(0) {
		goto L87
	} else {
		goto L88
	}
L36:
	;
	v132 = v128
	v133 = int32(0)
	goto L39
L37:
	;
	goto L38
L38:
	;
	v291 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	goto L35
L39:
	;
	__spinGuard++
	if __spinGuard&8191 == 0 {
		base.SpinRelax()
	}
	v140 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v132, int32(180), 4)))))
	if base.Ui32(v140) <= base.Ui32(int32(1073741823)) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	v168 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	if base.Ui32(v161) <= base.Ui32(v120) {
		goto L54
	} else {
		goto L55
	}
L41:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 196, 4)))
	if base.Ui32(v161) < base.Ui32(v120) {
		goto L48
	} else {
		goto L49
	}
L42:
	;
	if base.Ui32(int32(2)) < base.Ui32(v140) {
		v161 = v133
		goto L41
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 8)))
	if v150&int64(-4294967296) == int64(-8589934592) {
		v161 = v133
		goto L41
	} else {
		goto L47
	}
L45:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8794595), int32(8703566), int32(335))
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L1
	} else {
		goto L46
	}
L46:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L47:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123+v133<<(uint(int32(3))%32))), 0, 8))) = v150
	v161 = v133 + int32(1)
	goto L41
L48:
	;
	v166 = v163
	goto L50
L49:
	;
	v166 = int32(0)
	goto L50
L50:
	;
	if v166 != 0 {
		v132 = v163
		v133 = v161
		goto L39
	} else {
		goto L51
	}
L51:
	;
	goto L40
L52:
	;
	if v123 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L53:
	;
	v204 = v123
	v205 = v161
	goto L67
L54:
	;
	if v161 == int32(0) {
		goto L35
	} else {
		goto L57
	}
L55:
	;
	goto L56
L56:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8496565), int32(8703566), int32(350))
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L1
	} else {
		goto L66
	}
L57:
	;
	if l0 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	goto L53
L59:
	;
	goto L60
L60:
	;
	v174 = v123
	v175 = v161
	goto L61
L61:
	;
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 116, 4))) = uint32(v181)
	v184 = int64(base.Ui64(v181) >> (uint(int64(32)) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 112, 4))) = uint32(v184)
	v189 = F_fprintf(m, v50, int32(8932893), v12+int32(112))
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L1
	} else {
		goto L63
	}
L62:
	;
	goto L35
L63:
	;
	if v189 < int32(0) {
		goto L52
	} else {
		goto L64
	}
L64:
	;
	v196 = v175 - int32(1)
	if v196 != 0 {
		v174 = v174 + int32(8)
		v175 = v196
		goto L61
	} else {
		goto L65
	}
L65:
	;
	goto L62
L66:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L67:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746564, 0, 4)))
	if v212 != 0 {
		goto L35
	} else {
		goto L69
	}
L68:
	;
	goto L35
L69:
	;
	v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 132, 4))) = uint32(v213)
	v216 = int64(base.Ui64(v213) >> (uint(int64(32)) % 64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = uint32(v216)
	v221 = F_fprintf(m, v50, int32(8932893), v12+int32(128))
	mBase = m.M
	v222 = m.ExcPending
	if v222 != 0 {
		goto L1
	} else {
		goto L70
	}
L70:
	;
	if v221 < int32(0) {
		goto L52
	} else {
		goto L71
	}
L71:
	;
	v228 = v205 - int32(1)
	if v228 != 0 {
		v204 = v204 + int32(8)
		v205 = v228
		goto L67
	} else {
		goto L72
	}
L72:
	;
	goto L68
L73:
	;
	v250 = F_fclose(m, v50)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L1
	} else {
		goto L77
	}
L74:
	;
	F_dlfree(m, v123)
	mBase = m.M
	goto L73
L75:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v241 == int32(0) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	v245 = F_malloc_usable_size(m, v123)
	mBase = m.M
	v248 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v245))
	goto L74
L77:
	;
	v252 = m.G1
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 0, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v257 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 100, 4))) = v279
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4))) = v12 + int32(368)
	F__ZL15buf_dump_status15status_severityPKcz(m, int32(1), int32(8517260), v12+int32(96))
	mBase = m.M
	v289 = m.ExcPending
	if v289 != 0 {
		goto L1
	} else {
		goto L85
	}
L79:
	;
	v261 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v261
	v264 = v261
	goto L81
L80:
	;
	v264 = v257
	goto L81
L81:
	;
	v266 = v253 >> (uint(int32(31)) % 32)
	v268 = v253 ^ v266 - v266
	if base.Ui32(v268) <= base.Ui32(int32(79)) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v272 = v268
	goto L84
L83:
	;
	v272 = int32(0)
	goto L84
L84:
	;
	v275 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v272<<(uint(int32(1))%32))), 8390192, 2))))
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 20, 4)))
	v279 = F___lctrans_impl(m, v275+int32(8388608), v278)
	mBase = m.M
	goto L78
L85:
	;
	goto L5
L86:
	;
	goto L22
L87:
	;
	F_dlfree(m, v123)
	mBase = m.M
	goto L86
L88:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v304 == int32(0) {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	v308 = F_malloc_usable_size(m, v123)
	mBase = m.M
	v311 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v308))
	goto L87
L90:
	;
	if v322 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v324 = m.G1
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v329 == int32(0) {
		goto L95
	} else {
		goto L96
	}
L92:
	;
	goto L93
L93:
	;
	v364 = F_unlink(m, v12+int32(4384))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L1
	} else {
		goto L103
	}
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 4))) = v351
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4))) = v12 + int32(368)
	F__ZL15buf_dump_status15status_severityPKcz(m, int32(1), int32(8517423), v12-int32(-64))
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L1
	} else {
		goto L101
	}
L95:
	;
	v333 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v333
	v336 = v333
	goto L97
L96:
	;
	v336 = v329
	goto L97
L97:
	;
	v338 = v325 >> (uint(int32(31)) % 32)
	v340 = v325 ^ v338 - v338
	if base.Ui32(v340) <= base.Ui32(int32(79)) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v344 = v340
	goto L100
L99:
	;
	v344 = int32(0)
	goto L100
L100:
	;
	v347 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344<<(uint(int32(1))%32))), 8390192, 2))))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 20, 4)))
	v351 = F___lctrans_impl(m, v347+int32(8388608), v350)
	mBase = m.M
	goto L94
L101:
	;
	goto L5
L102:
	;
	v413 = F_rename(m, v12+int32(368), v12+int32(4384))
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L1
	} else {
		goto L114
	}
L103:
	;
	if v364 == int32(0) {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v368 = m.G1
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v368)), 0, 4)))
	if v369 == int32(44) {
		goto L102
	} else {
		goto L105
	}
L105:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v375 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 52, 4))) = v397
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = v12 + int32(4384)
	F__ZL15buf_dump_status15status_severityPKcz(m, int32(1), int32(8517400), v12+int32(48))
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L1
	} else {
		goto L113
	}
L107:
	;
	v379 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v379
	v382 = v379
	goto L109
L108:
	;
	v382 = v375
	goto L109
L109:
	;
	v384 = v369 >> (uint(int32(31)) % 32)
	v386 = v369 ^ v384 - v384
	if base.Ui32(v386) <= base.Ui32(int32(79)) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v390 = v386
	goto L112
L111:
	;
	v390 = int32(0)
	goto L112
L112:
	;
	v393 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390<<(uint(int32(1))%32))), 8390192, 2))))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 20, 4)))
	v397 = F___lctrans_impl(m, v393+int32(8388608), v396)
	mBase = m.M
	goto L106
L113:
	;
	goto L5
L114:
	;
	if v413 != 0 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v415 = m.G1
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4)))
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v420 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L116:
	;
	goto L117
L117:
	;
	F__Z20ut_sprintf_timestampPcm(m, v12+int32(224))
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L1
	} else {
		goto L126
	}
L118:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v442
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4))) = v12 + int32(4384)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 4))) = v12 + int32(368)
	F__ZL15buf_dump_status15status_severityPKcz(m, int32(1), int32(8517285), v12+int32(32))
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L1
	} else {
		goto L125
	}
L119:
	;
	v424 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v424
	v427 = v424
	goto L121
L120:
	;
	v427 = v420
	goto L121
L121:
	;
	v429 = v416 >> (uint(int32(31)) % 32)
	v431 = v416 ^ v429 - v429
	if base.Ui32(v431) <= base.Ui32(int32(79)) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v435 = v431
	goto L124
L123:
	;
	v435 = int32(0)
	goto L124
L124:
	;
	v438 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435<<(uint(int32(1))%32))), 8390192, 2))))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 20, 4)))
	v442 = F___lctrans_impl(m, v438+int32(8388608), v441)
	mBase = m.M
	goto L118
L125:
	;
	goto L5
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v12 + int32(224)
	F__ZL15buf_dump_status15status_severityPKcz(m, int32(0), int32(8507700), v12+int32(16))
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L1
	} else {
		goto L127
	}
L127:
	;
	v470 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744601, 0, 1))) = uint8(v470)
	goto L5
L128:
	;
	goto L129
L129:
	;
	v477 = F___pthread_mutex_unlock(m, int32(18742272))
	mBase = m.M
	v478 = F_fclose(m, v50)
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	v566 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 219, 1))))
	if v566 < int32(0) {
		goto L157
	} else {
		goto L158
	}
L131:
	;
	v559 = int32(m.ExcTag)
	v560 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v563 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEED1Ev(m, v474)
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L1
	} else {
		goto L156
	}
L132:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 208, 8))) = base.I64_extend_i32_u(v122)
	F__ZN2iblsERNSt3__213basic_ostreamIcNS0_11char_traitsIcEEEERKNS_9bytes_iecE(m, v474, v12+int32(208))
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L131
	} else {
		goto L133
	}
L133:
	;
	F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m, v12+int32(208), v474+int32(4))
	mBase = m.M
	v491 = m.ExcPending
	if v491 != 0 {
		goto L131
	} else {
		goto L134
	}
L134:
	;
	v492 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 219, 1))))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 208, 4)))
	goto L135
L135:
	;
	v494 = m.G1
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 0, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
	if v499 == int32(0) {
		goto L139
	} else {
		goto L140
	}
L136:
	;
	goto L130
L137:
	;
	v535 = int32(m.ExcTag)
	v536 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v12
	v539 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 219, 1))))
	if v539 < int32(0) {
		goto L149
	} else {
		goto L150
	}
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 84, 4))) = v521
	if v492 < int32(0) {
		goto L145
	} else {
		goto L146
	}
L139:
	;
	v503 = int32(18772168)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v503
	v506 = v503
	goto L141
L140:
	;
	v506 = v499
	goto L141
L141:
	;
	v508 = v495 >> (uint(int32(31)) % 32)
	v510 = v495 ^ v508 - v508
	if base.Ui32(v510) <= base.Ui32(int32(79)) {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v514 = v510
	goto L144
L143:
	;
	v514 = int32(0)
	goto L144
L144:
	;
	v517 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514<<(uint(int32(1))%32))), 8390192, 2))))
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 20, 4)))
	v521 = F___lctrans_impl(m, v517+int32(8388608), v520)
	mBase = m.M
	goto L138
L145:
	;
	v527 = v493
	goto L147
L146:
	;
	v527 = v12 + int32(208)
	goto L147
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4))) = v527
	F__ZL15buf_dump_status15status_severityPKcz(m, int32(1), int32(8513594), v12+int32(80))
	mBase = m.M
	v534 = m.ExcPending
	if v534 != 0 {
		goto L137
	} else {
		goto L148
	}
L148:
	;
	goto L136
L149:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 216, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 208, 4)))
	if v543 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L150:
	;
	goto L151
L151:
	;
	{
		m.ExcTag = uint32(v535)
		m.ExcVals[0] = uint64(v536)
		m.ExcPending = 1
	}
	goto L131
L152:
	;
	goto L151
L153:
	;
	F_dlfree(m, v543)
	mBase = m.M
	goto L152
L154:
	;
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v547 == int32(0) {
		goto L153
	} else {
		goto L155
	}
L155:
	;
	v551 = F_malloc_usable_size(m, v543)
	mBase = m.M
	v554 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v551))
	goto L153
L156:
	;
	{
		m.ExcTag = uint32(v559)
		m.ExcVals[0] = uint64(v560)
		m.ExcPending = 1
	}
	goto L1
L157:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 216, 4)))
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 208, 4)))
	if v570 == int32(0) {
		goto L161
	} else {
		goto L162
	}
L158:
	;
	goto L159
L159:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857416, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4))) = v584
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v584-int32(12))), 0, 4)))
	v591 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857428, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+v588)), 0, 4))) = v591
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 4, 4))) = int32(16856140)
	v595 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 47, 1))))
	if v595 < int32(0) {
		goto L164
	} else {
		goto L165
	}
L160:
	;
	goto L159
L161:
	;
	F_dlfree(m, v570)
	mBase = m.M
	goto L160
L162:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v574 == int32(0) {
		goto L161
	} else {
		goto L163
	}
L163:
	;
	v578 = F_malloc_usable_size(m, v570)
	mBase = m.M
	v581 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v578))
	goto L161
L164:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 44, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 36, 4)))
	if v599 == int32(0) {
		goto L168
	} else {
		goto L169
	}
L165:
	;
	goto L166
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 4, 4))) = int32(16855732)
	v616 = F__ZNSt3__26localeD1Ev(m, v474+int32(8))
	mBase = m.M
	v617 = m.ExcPending
	if v617 != 0 {
		goto L1
	} else {
		goto L171
	}
L167:
	;
	goto L166
L168:
	;
	F_dlfree(m, v599)
	mBase = m.M
	goto L167
L169:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v603 == int32(0) {
		goto L168
	} else {
		goto L170
	}
L170:
	;
	v607 = F_malloc_usable_size(m, v599)
	mBase = m.M
	v610 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v607))
	goto L168
L171:
	;
	v620 = F__ZNSt3__28ios_baseD2Ev(m, v474+int32(56))
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L1
	} else {
		goto L172
	}
L172:
	;
	goto L5
}
func F__ZL8ctx_initPvPKhjS1_jijj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v10 = F_my_aes_crypt_init(m, l0, int32(1), l5, l1, l2, l3, l4)
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F__ZL8sql_killP3THDy12killed_state11killed_type(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v81 int32
	_ = v81
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v148 int64
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int64
	_ = v225
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int64
	_ = v234
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v259 int32
	_ = v259
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v16 = int32(27402808)
	v19 = F___pthread_rwlock_tryrdlock(m, v16)
	mBase = m.M
	if v19 != int32(10) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v90 = base.B2i32(l3 == int32(2))
	if l3 == int32(2) {
		goto L26
	} else {
		goto L27
	}
L2:
	;
	goto L1
L3:
	;
	v24 = int32(-100)
	goto L4
L4:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	if v26 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v39 = F___pthread_rwlock_tryrdlock(m, v16)
	mBase = m.M
	if v39 != int32(10) {
		goto L2
	} else {
		goto L12
	}
L6:
	;
	goto L5
L7:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	if v29 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v30 = base.AtomicFence(m)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	if v31 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	if v34 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v35 = base.AtomicFence(m)
	v37 = v24 + int32(2)
	if v37 != 0 {
		v24 = v37
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L6
L12:
	;
	goto L13
L13:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	v46 = int32(2147483647)
	if v45&v46 != v46 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L2
L15:
	;
	v81 = F___pthread_rwlock_tryrdlock(m, v16)
	mBase = m.M
	if v81 == int32(10) {
		goto L13
	} else {
		goto L25
	}
L16:
	;
	goto L17
L17:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	v57 = base.AtomicRmwCmpxchg32(m, v16, int32(4), v53, v53+int32(1))
	if v53 != v57 {
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v59 = int32(-1)
	v61 = base.AtomicRmwCmpxchg32(m, v16, int32(0), v45, v59)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 8, 4)))
	v64 = F___timedwait(m, v16, v59)
	mBase = m.M
	goto L20
L19:
	;
	goto L18
L20:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	v72 = base.AtomicRmwCmpxchg32(m, v16, int32(4), v68, v68-int32(1))
	if v68 != v72 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	if v64 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	if v64 != int32(27) {
		goto L2
	} else {
		goto L24
	}
L24:
	;
	goto L15
L25:
	;
	goto L14
L26:
	;
	v91 = int32(10192)
	goto L28
L27:
	;
	v91 = int32(10312)
	goto L28
L28:
	;
	if l3 == int32(2) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v94 = int32(1957)
	goto L31
L30:
	;
	v94 = int32(1094)
	goto L31
L31:
	;
	v101 = int32(27402792)
	goto L34
L32:
	;
	m.G0 = v13 + int32(16)
	return
L33:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = l1
	F_my_error(m, v313, int32(0), v13)
	mBase = m.M
	v318 = m.ExcPending
	if v318 != 0 {
		goto L77
	} else {
		goto L126
	}
L34:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	if v106 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v151 = v106 + int32(5244)
	v152 = F___pthread_mutex_lock(m, v151)
	mBase = m.M
	v153 = int32(27402808)
	goto L57
L36:
	;
	v109 = base.B2i32(int32(27402796) != v106)
	goto L38
L37:
	;
	v109 = int32(0)
	goto L38
L38:
	;
	if v109 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v112 = int32(27402808)
	goto L43
L40:
	;
	goto L41
L41:
	;
	v148 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v91)), 0, 8)))
	if l1 != v148 {
		v101 = v106 + int32(8)
		goto L34
	} else {
		goto L55
	}
L42:
	;
	v313 = v94
	goto L33
L43:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	v124 = int32(1)
	v128 = v123 & int32(2147483647)
	if v128 != v124 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	if v135 != 0 {
		goto L52
	} else {
		goto L53
	}
L45:
	;
	v131 = v123 - v124
	goto L47
L46:
	;
	v131 = int32(0)
	goto L47
L47:
	;
	if v128 != int32(2147483647) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v135 = v131
	goto L50
L49:
	;
	v135 = int32(0)
	goto L50
L50:
	;
	v137 = base.AtomicRmwCmpxchg32(m, v112, int32(0), v123, v135)
	if v137 != v123 {
		goto L43
	} else {
		goto L51
	}
L51:
	;
	goto L44
L52:
	;
	goto L42
L53:
	;
	v139 = int32(0)
	if base.B2i32(v122 == v139)&base.B2i32(v139 <= v123) != 0 {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	F___wasilibc_futex_wake_wasix(m, v112, v128)
	mBase = m.M
	goto L52
L55:
	;
	goto L35
L56:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 7404, 4)))
	if v186 == int32(29) {
		goto L69
	} else {
		goto L70
	}
L57:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 4, 4)))
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27402808, 0, 4)))
	v165 = int32(1)
	v169 = v164 & int32(2147483647)
	if v169 != v165 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	if v176 != 0 {
		goto L66
	} else {
		goto L67
	}
L59:
	;
	v172 = v164 - v165
	goto L61
L60:
	;
	v172 = int32(0)
	goto L61
L61:
	;
	if v169 != int32(2147483647) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v176 = v172
	goto L64
L63:
	;
	v176 = int32(0)
	goto L64
L64:
	;
	v178 = base.AtomicRmwCmpxchg32(m, v153, int32(0), v164, v176)
	if v178 != v164 {
		goto L57
	} else {
		goto L65
	}
L65:
	;
	goto L58
L66:
	;
	goto L56
L67:
	;
	v180 = int32(0)
	if base.B2i32(v163 == v180)&base.B2i32(v180 <= v164) != 0 {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	F___wasilibc_futex_wake_wasix(m, v153, v169)
	mBase = m.M
	goto L66
L69:
	;
	v189 = F___pthread_mutex_unlock(m, v151)
	mBase = m.M
	v313 = v94
	goto L33
L70:
	;
	goto L71
L71:
	;
	v191 = v106 + int32(5216)
	v192 = F___pthread_mutex_lock(m, v191)
	mBase = m.M
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7160, 4)))
	v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 1700, 1))))
	if v194&int32(1) == int32(0) {
		goto L74
	} else {
		goto L75
	}
L72:
	;
	v215 = F___pthread_mutex_unlock(m, v191)
	mBase = m.M
	v216 = F___pthread_mutex_unlock(m, v151)
	mBase = m.M
	if v214 != 0 {
		v313 = v214
		goto L33
	} else {
		goto L84
	}
L73:
	;
	if l3 == int32(2) {
		goto L81
	} else {
		goto L82
	}
L74:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 7160, 4)))
	v200 = F__ZNK16Security_context17priv_user_matchesEPKS_(m, v199, v193)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L77
	} else {
		goto L78
	}
L75:
	;
	goto L76
L76:
	;
	v204 = int32(0)
	F__ZN3THD14awake_no_mutexE12killed_stateiPKc(m, v106, l2, v204, v204)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L77
	} else {
		goto L80
	}
L77:
	;
	return
L78:
	;
	if v200 == int32(0) {
		goto L73
	} else {
		goto L79
	}
L79:
	;
	goto L76
L80:
	;
	v214 = v204
	goto L72
L81:
	;
	v213 = int32(1979)
	goto L83
L82:
	;
	v213 = int32(1095)
	goto L83
L83:
	;
	v214 = v213
	goto L72
L84:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v217 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10064, 8))) = int64(0)
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v223 != 0 {
		goto L88
	} else {
		goto L89
	}
L86:
	;
	goto L87
L87:
	;
	v266 = l0 + int32(5244)
	v267 = F___pthread_mutex_lock(m, v266)
	mBase = m.M
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v269 != 0 {
		goto L105
	} else {
		goto L106
	}
L88:
	;
	v224 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 564, 1))))
	if v224 != 0 {
		goto L32
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	v225 = int64(0)
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 556, 4)))
	switch v229 - int32(3) {
	case 0:
		goto L96
	default:
		goto L95
	case 2, 3:
		goto L93
	}
L91:
	;
	goto L90
L92:
	;
	goto L32
L93:
	;
	goto L92
L94:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 544, 8))) = v225
	goto L102
L95:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 688, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 552, 4))) = v241
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 536, 8))) = v225
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 564, 1))))
	if v246 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 688, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 60, 4)))
	v234 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 536, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 536, 8))) = v234 + v225
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 552, 4))) = v233 + v237
	goto L94
L97:
	;
	v247 = int32(3)
	goto L99
L98:
	;
	v247 = int32(1)
	goto L99
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 556, 4))) = v247
	if v246 == int32(0) {
		goto L94
	} else {
		goto L100
	}
L100:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 560, 4))) = int32(3)
	goto L94
L102:
	;
	goto L103
L103:
	;
	v259 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+int32(18))), 0, 1))) = uint8(v259)
	goto L93
L104:
	;
	if v286 != 0 {
		goto L118
	} else {
		goto L119
	}
L105:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
	v286 = v270
	goto L104
L106:
	;
	goto L107
L107:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	switch v272 - int32(4) {
	case 0, 1:
		goto L114
	default:
		goto L109
	case 4, 5:
		goto L113
	case 6:
		goto L111
	case 8, 9, 10, 11:
		v284 = int32(1927)
		goto L108
	case 12, 13:
		goto L112
	case 14, 15:
		goto L110
	}
L108:
	;
	v286 = v284
	goto L104
L109:
	;
	v284 = int32(0)
	goto L108
L110:
	;
	v286 = int32(1159)
	goto L104
L111:
	;
	v286 = int32(4052)
	goto L104
L112:
	;
	v286 = int32(1053)
	goto L104
L113:
	;
	v278 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v278 != 0 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	v286 = int32(1317)
	goto L104
L115:
	;
	v279 = int32(4192)
	goto L117
L116:
	;
	v279 = int32(1969)
	goto L117
L117:
	;
	v286 = v279
	goto L104
L118:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10408, 4)))
	if v287 != 0 {
		goto L122
	} else {
		goto L123
	}
L119:
	;
	goto L120
L120:
	;
	v310 = F___pthread_mutex_unlock(m, v266)
	mBase = m.M
	goto L32
L121:
	;
	F_my_message(m, v286, v305, int32(0))
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L77
	} else {
		goto L125
	}
L122:
	;
	v305 = v287 + int32(4)
	goto L121
L123:
	;
	goto L124
L124:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2516, 4)))
	v291 = int32(1000)
	v294 = base.I32_div_s(v286-v291, v291)
	v295 = int32(2)
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290+v294<<(uint(v295)%32))), 0, 4)))
	v300 = base.I32_rem_s(v286, v291)
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+v300<<(uint(v295)%32))), 0, 4)))
	v305 = v304
	goto L121
L125:
	;
	goto L120
L126:
	;
	goto L32
}
