package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F_translog_create_new_file(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int64
	_ = v130
	var v133 int64
	_ = v133
	var v136 int64
	_ = v136
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int64
	_ = v147
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int64
	_ = v156
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v223 int32
	_ = v223
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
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
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v311 int32
	_ = v311
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v337 int32
	_ = v337
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v388 int32
	_ = v388
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v504 int32
	_ = v504
	var v507 int64
	_ = v507
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v518 int64
	_ = v518
	var v519 int64
	_ = v519
	var v526 int64
	_ = v526
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v540 int64
	_ = v540
	var v543 int64
	_ = v543
	var v545 int64
	_ = v545
	var v548 int64
	_ = v548
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v620 int32
	_ = v620
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v662 int32
	_ = v662
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v674 int64
	_ = v674
	var v676 int64
	_ = v676
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v687 int32
	_ = v687
	var v694 int32
	_ = v694
	var v698 int32
	_ = v698
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	v6 = m.G0
	v8 = v6 - int32(8224)
	m.G0 = v8
	v12 = F_my_malloc(m, int32(48), int32(0))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = v12
	v17 = int32(19004664)
	v20 = F___pthread_rwlock_tryrdlock(m, v17)
	mBase = m.M
	if v20 != int32(10) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
	v91 = int32(19004664)
	goto L29
L4:
	;
	goto L3
L5:
	;
	v25 = int32(-100)
	goto L6
L6:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v27 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v40 = F___pthread_rwlock_tryrdlock(m, v17)
	mBase = m.M
	if v40 != int32(10) {
		goto L4
	} else {
		goto L14
	}
L8:
	;
	goto L7
L9:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v30 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v31 = base.AtomicFence(m)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v32 == int32(0) {
		goto L8
	} else {
		goto L11
	}
L11:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v35 != 0 {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	v36 = base.AtomicFence(m)
	v38 = v25 + int32(2)
	if v38 != 0 {
		v25 = v38
		goto L6
	} else {
		goto L13
	}
L13:
	;
	goto L8
L14:
	;
	goto L15
L15:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v47 = int32(2147483647)
	if v46&v47 != v47 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L4
L17:
	;
	v82 = F___pthread_rwlock_tryrdlock(m, v17)
	mBase = m.M
	if v82 == int32(10) {
		goto L15
	} else {
		goto L27
	}
L18:
	;
	goto L19
L19:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v58 = base.AtomicRmwCmpxchg32(m, v17, int32(4), v54, v54+int32(1))
	if v54 != v58 {
		goto L19
	} else {
		goto L21
	}
L20:
	;
	v60 = int32(-1)
	v62 = base.AtomicRmwCmpxchg32(m, v17, int32(0), v46, v60)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 8, 4)))
	v65 = F___timedwait(m, v17, v60)
	mBase = m.M
	goto L22
L21:
	;
	goto L20
L22:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v73 = base.AtomicRmwCmpxchg32(m, v17, int32(4), v69, v69-int32(1))
	if v69 != v73 {
		goto L22
	} else {
		goto L24
	}
L23:
	;
	if v65 == int32(0) {
		goto L17
	} else {
		goto L25
	}
L24:
	;
	goto L23
L25:
	;
	if v65 != int32(27) {
		goto L4
	} else {
		goto L26
	}
L26:
	;
	goto L17
L27:
	;
	goto L16
L28:
	;
	if v12 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L29:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v103 = int32(1)
	v107 = v102 & int32(2147483647)
	if v107 != v103 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if v114 != 0 {
		goto L38
	} else {
		goto L39
	}
L31:
	;
	v110 = v102 - v103
	goto L33
L32:
	;
	v110 = int32(0)
	goto L33
L33:
	;
	if v107 != int32(2147483647) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v114 = v110
	goto L36
L35:
	;
	v114 = int32(0)
	goto L36
L36:
	;
	v116 = base.AtomicRmwCmpxchg32(m, v91, int32(0), v102, v114)
	if v116 != v102 {
		goto L29
	} else {
		goto L37
	}
L37:
	;
	goto L30
L38:
	;
	goto L28
L39:
	;
	v118 = int32(0)
	if base.B2i32(v101 == v118)&base.B2i32(v118 <= v102) != 0 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	F___wasilibc_futex_wake_wasix(m, v91, v107)
	mBase = m.M
	goto L38
L41:
	;
	m.G0 = v8 + int32(8224)
	return v706
L42:
	;
	v687 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395520, 0, 1))) = uint8(v687)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004088, 0, 4))) = int32(67108864)
	v694 = int32(19001504)
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v698 != int32(3) {
		goto L187
	} else {
		goto L188
	}
L43:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395140, 0, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 12, 4)))
	v130 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395184, 0, 8)))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 35, 4))) = uint32(v130)
	v133 = int64(base.Ui64(v130) >> (uint(int64(48)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 34, 1))) = uint8(v133)
	v136 = int64(base.Ui64(v130) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 2))) = uint16(v136)
	v143 = F_my_pwrite(m, v128, v8+int32(32), int32(7), int64(37), int32(52))
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L1
	} else {
		goto L44
	}
L44:
	;
	if v143 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v145 = int32(19001512)
	v147 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8))) = v147 + int64(1)
	goto L42
L46:
	;
	goto L47
L47:
	;
	v152 = F_my_sync(m, v128, int32(16))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L1
	} else {
		goto L48
	}
L48:
	;
	v154 = int32(19001512)
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8))) = v156 + int64(1)
	if v152 != 0 {
		goto L42
	} else {
		goto L49
	}
L49:
	;
	v160 = int32(19004664)
	v163 = F___pthread_rwlock_trywrlock(m, v160)
	mBase = m.M
	if v163 != int32(10) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004656, 0, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004660, 0, 4)))
	v237 = F_allocate_dynamic(m, int32(19004628), v231-v233+int32(2))
	mBase = m.M
	v238 = m.ExcPending
	if v238 != 0 {
		goto L1
	} else {
		goto L77
	}
L51:
	;
	goto L50
L52:
	;
	v168 = int32(-100)
	goto L53
L53:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v170 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v183 = F___pthread_rwlock_trywrlock(m, v160)
	mBase = m.M
	if v183 != int32(10) {
		goto L51
	} else {
		goto L61
	}
L55:
	;
	goto L54
L56:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v173 != 0 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	v174 = base.AtomicFence(m)
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v175 == int32(0) {
		goto L55
	} else {
		goto L58
	}
L58:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v178 != 0 {
		goto L55
	} else {
		goto L59
	}
L59:
	;
	v179 = base.AtomicFence(m)
	v181 = v168 + int32(2)
	if v181 != 0 {
		v168 = v181
		goto L53
	} else {
		goto L60
	}
L60:
	;
	goto L55
L61:
	;
	goto L62
L62:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v189 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	goto L51
L64:
	;
	v223 = F___pthread_rwlock_trywrlock(m, v160)
	mBase = m.M
	if v223 == int32(10) {
		goto L62
	} else {
		goto L74
	}
L65:
	;
	goto L66
L66:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v199 = base.AtomicRmwCmpxchg32(m, v160, int32(4), v195, v195+int32(1))
	if v195 != v199 {
		goto L66
	} else {
		goto L68
	}
L67:
	;
	v202 = v189 | int32(-2147483648)
	v204 = base.AtomicRmwCmpxchg32(m, v160, int32(0), v189, v202)
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 8, 4)))
	v206 = F___timedwait(m, v160, v202)
	mBase = m.M
	goto L69
L68:
	;
	goto L67
L69:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v214 = base.AtomicRmwCmpxchg32(m, v160, int32(4), v210, v210-int32(1))
	if v210 != v214 {
		goto L69
	} else {
		goto L71
	}
L70:
	;
	if v206 == int32(0) {
		goto L64
	} else {
		goto L72
	}
L71:
	;
	goto L70
L72:
	;
	if v206 != int32(27) {
		goto L51
	} else {
		goto L73
	}
L73:
	;
	goto L64
L74:
	;
	goto L63
L75:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 12, 4))) = v364
	v424 = v421 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 32, 4))) = int32(0)
	v427 = int32(1188)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 28, 4))) = v427
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 24, 4))) = int32(1189)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 20, 4))) = v427
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 16, 4))) = int32(1190)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 12, 4))) = v427
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424)), 0, 8))) = int64(0)
	goto L126
L76:
	;
	v388 = int32(19004664)
	goto L114
L77:
	;
	if v237 != 0 {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v242 = F_insert_dynamic(m, int32(19004628), v8+int32(16))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L1
	} else {
		goto L79
	}
L79:
	;
	if v242 != 0 {
		goto L76
	} else {
		goto L80
	}
L80:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v245 == int32(1) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8822617)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = int32(0)
	v257 = m.G0
	v259 = v257 - int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 12, 4))) = v8
	goto L85
L82:
	;
	goto L83
L83:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 12, 4))) = int32(-1)
	goto L76
L84:
	;
	v285 = v8 + int32(21)
	v289 = m.G0
	v291 = v289 - int32(80)
	if v127&int32(10) < int32(0) {
		goto L95
	} else {
		goto L96
	}
L85:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 12, 4)))
	v262 = v8 + int32(32)
	v263 = int32(19004116)
	v264 = v261
	goto L88
L87:
	;
	v282 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 1))) = uint8(v282)
	goto L84
L88:
	;
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 0, 1))) = uint8(v267)
	if v267 != 0 {
		goto L90
	} else {
		goto L91
	}
L89:
	;
	goto L87
L90:
	;
	v269 = int32(1)
	v262 = v262 + v269
	v263 = v263 + v269
	goto L88
L91:
	;
	goto L92
L92:
	;
	v274 = v264 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 12, 4))) = v274
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 4)))
	if v276 != 0 {
		v263 = v276
		v264 = v274
		goto L88
	} else {
		goto L93
	}
L93:
	;
	goto L89
L94:
	;
	v358 = F___stpcpy(m, v262+(v8-v347)+int32(22), v8+int32(21))
	mBase = m.M
	goto L107
L95:
	;
	v295 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 1))) = uint8(v295)
	v301 = int32(0) - v127
	v302 = v8 + int32(22)
	goto L97
L96:
	;
	v301 = v127
	v302 = v285
	goto L97
L97:
	;
	v303 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 64, 1))) = uint8(v303)
	v305 = int32(10)
	v306 = base.I32_div_u_s(v301, v305)
	v311 = v306*int32(246) + v301 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 63, 1))) = uint8(v311)
	v314 = v291 + int32(63)
	if base.Ui32(v305) <= base.Ui32(v301) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v319 = v306
	v320 = v314
	goto L101
L99:
	;
	v337 = v314
	goto L100
L100:
	;
	v343 = v302 - int32(1)
	v344 = v337
	goto L104
L101:
	;
	v323 = v320 - int32(1)
	v325 = base.I32_div_u_s(v319, int32(10))
	v330 = v325*int32(246) + v319 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 0, 1))) = uint8(v330)
	if base.Ui32(int32(9)) < base.Ui32(v319) {
		v319 = v325
		v320 = v323
		goto L101
	} else {
		goto L103
	}
L102:
	;
	v337 = v323
	goto L100
L103:
	;
	goto L102
L104:
	;
	v346 = int32(1)
	v347 = v343 + v346
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 1))) = uint8(v348)
	if v348 != 0 {
		v343 = v347
		v344 = v344 + v346
		goto L104
	} else {
		goto L106
	}
L105:
	;
	goto L94
L106:
	;
	goto L105
L107:
	;
	v364 = F_my_create(m, v8+int32(32), int32(0), int32(1409286144), int32(16))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L1
	} else {
		goto L108
	}
L108:
	;
	if int32(0) <= v364 {
		goto L75
	} else {
		goto L109
	}
L109:
	;
	v369 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395520, 0, 1))) = uint8(v369)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004088, 0, 4))) = int32(67108864)
	v374 = int32(19001504)
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v378 != int32(3) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v381 = int32(2)
	goto L112
L111:
	;
	v381 = int32(0)
	goto L112
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4))) = v381
	goto L83
L113:
	;
	goto L42
L114:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v400 = int32(1)
	v404 = v399 & int32(2147483647)
	if v404 != v400 {
		goto L116
	} else {
		goto L117
	}
L115:
	;
	if v411 != 0 {
		goto L123
	} else {
		goto L124
	}
L116:
	;
	v407 = v399 - v400
	goto L118
L117:
	;
	v407 = int32(0)
	goto L118
L118:
	;
	if v404 != int32(2147483647) {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v411 = v407
	goto L121
L120:
	;
	v411 = int32(0)
	goto L121
L121:
	;
	v413 = base.AtomicRmwCmpxchg32(m, v388, int32(0), v399, v411)
	if v413 != v399 {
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
	v415 = int32(0)
	if base.B2i32(v398 == v415)&base.B2i32(v415 <= v399) != 0 {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	F___wasilibc_futex_wake_wasix(m, v388, v404)
	mBase = m.M
	goto L123
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 32, 4))) = int32(1212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 20, 4))) = int32(1224)
	v443 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 44, 2))) = uint16(v443)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 4))) = v127
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 36, 4))) = v421
	v447 = int32(19004656)
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004656, 0, 4)))
	v451 = v449 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004656, 0, 4))) = v451
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004660, 0, 4)))
	v457 = (v451 - v454) << (uint(int32(2)) % 32)
	if v457 != 0 {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 0, 4)))
	base.MemoryCopy(m, v459+int32(4), v459, v457)
	goto L129
L128:
	;
	goto L129
L129:
	;
	F_set_dynamic(m, int32(19004628), v8+int32(16), int32(0))
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L1
	} else {
		goto L130
	}
L130:
	;
	v470 = int32(19004664)
	goto L132
L131:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545216, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v504
	v507 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18545208, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 8))) = v507
	v512 = m.G0
	v513 = int32(16)
	v514 = v512 - v513
	m.G0 = v514
	v517 = F___clock_gettime(m, int32(0), v514)
	mBase = m.M
	v518 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 8)))
	v519 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 8, 4))))
	m.G0 = v514 + v513
	v526 = base.I64_div_u_s(v519, int64(1000))
	goto L144
L132:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v482 = int32(1)
	v486 = v481 & int32(2147483647)
	if v486 != v482 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	if v493 != 0 {
		goto L141
	} else {
		goto L142
	}
L134:
	;
	v489 = v481 - v482
	goto L136
L135:
	;
	v489 = int32(0)
	goto L136
L136:
	;
	if v486 != int32(2147483647) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v493 = v489
	goto L139
L138:
	;
	v493 = int32(0)
	goto L139
L139:
	;
	v495 = base.AtomicRmwCmpxchg32(m, v470, int32(0), v481, v493)
	if v495 != v481 {
		goto L132
	} else {
		goto L140
	}
L140:
	;
	goto L133
L141:
	;
	goto L131
L142:
	;
	v497 = int32(0)
	if base.B2i32(v480 == v497)&base.B2i32(v497 <= v481) != 0 {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	F___wasilibc_futex_wake_wasix(m, v470, v486)
	mBase = m.M
	goto L141
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 52, 4))) = int32(10000)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 44, 8))) = v518*int64(1000000) + v526
	v531 = int32(8191)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 64, 2))) = uint16(v531)
	v533 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 4))) = v533
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 71, 1))) = uint8(v533)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 69, 2))) = uint16(v533)
	v540 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19004096, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 56, 8))) = v540
	v543 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395136, 0, 8)))
	v545 = int64(base.Ui64(v543) >> (uint(int64(48)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 68, 1))) = uint8(v545)
	v548 = int64(base.Ui64(v543) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 66, 2))) = uint16(v548)
	base.MemoryFill(m, v8+int32(76), int32(255), int32(8148))
	v555 = int32(19004664)
	v558 = F___pthread_rwlock_tryrdlock(m, v555)
	mBase = m.M
	if v558 != int32(10) {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004628, 0, 4)))
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627)), 0, 4)))
	v629 = int32(19004664)
	goto L171
L146:
	;
	goto L145
L147:
	;
	v563 = int32(-100)
	goto L148
L148:
	;
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v565 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L149:
	;
	v578 = F___pthread_rwlock_tryrdlock(m, v555)
	mBase = m.M
	if v578 != int32(10) {
		goto L146
	} else {
		goto L156
	}
L150:
	;
	goto L149
L151:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v568 != 0 {
		goto L150
	} else {
		goto L152
	}
L152:
	;
	v569 = base.AtomicFence(m)
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	if v570 == int32(0) {
		goto L150
	} else {
		goto L153
	}
L153:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	if v573 != 0 {
		goto L150
	} else {
		goto L154
	}
L154:
	;
	v574 = base.AtomicFence(m)
	v576 = v563 + int32(2)
	if v576 != 0 {
		v563 = v576
		goto L148
	} else {
		goto L155
	}
L155:
	;
	goto L150
L156:
	;
	goto L157
L157:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v585 = int32(2147483647)
	if v584&v585 != v585 {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	goto L146
L159:
	;
	v620 = F___pthread_rwlock_tryrdlock(m, v555)
	mBase = m.M
	if v620 == int32(10) {
		goto L157
	} else {
		goto L169
	}
L160:
	;
	goto L161
L161:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v596 = base.AtomicRmwCmpxchg32(m, v555, int32(4), v592, v592+int32(1))
	if v592 != v596 {
		goto L161
	} else {
		goto L163
	}
L162:
	;
	v598 = int32(-1)
	v600 = base.AtomicRmwCmpxchg32(m, v555, int32(0), v584, v598)
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 8, 4)))
	v603 = F___timedwait(m, v555, v598)
	mBase = m.M
	goto L164
L163:
	;
	goto L162
L164:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v611 = base.AtomicRmwCmpxchg32(m, v555, int32(4), v607, v607-int32(1))
	if v607 != v611 {
		goto L164
	} else {
		goto L166
	}
L165:
	;
	if v603 == int32(0) {
		goto L159
	} else {
		goto L167
	}
L166:
	;
	goto L165
L167:
	;
	if v603 != int32(27) {
		goto L146
	} else {
		goto L168
	}
L168:
	;
	goto L159
L169:
	;
	goto L158
L170:
	;
	v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 12, 4)))
	v668 = F_my_pwrite(m, v662, v8+int32(32), int32(8192), int64(0), int32(52))
	mBase = m.M
	v669 = m.ExcPending
	if v669 != 0 {
		goto L1
	} else {
		goto L183
	}
L171:
	;
	v639 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 4, 4)))
	v640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004664, 0, 4)))
	v641 = int32(1)
	v645 = v640 & int32(2147483647)
	if v645 != v641 {
		goto L173
	} else {
		goto L174
	}
L172:
	;
	if v652 != 0 {
		goto L180
	} else {
		goto L181
	}
L173:
	;
	v648 = v640 - v641
	goto L175
L174:
	;
	v648 = int32(0)
	goto L175
L175:
	;
	if v645 != int32(2147483647) {
		goto L176
	} else {
		goto L177
	}
L176:
	;
	v652 = v648
	goto L178
L177:
	;
	v652 = int32(0)
	goto L178
L178:
	;
	v654 = base.AtomicRmwCmpxchg32(m, v629, int32(0), v640, v652)
	if v654 != v640 {
		goto L171
	} else {
		goto L179
	}
L179:
	;
	goto L172
L180:
	;
	goto L170
L181:
	;
	v656 = int32(0)
	if base.B2i32(v639 == v656)&base.B2i32(v656 <= v640) != 0 {
		goto L180
	} else {
		goto L182
	}
L182:
	;
	F___wasilibc_futex_wake_wasix(m, v629, v645)
	mBase = m.M
	goto L180
L183:
	;
	v670 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 45, 1))) = uint8(v670)
	if v668 != 0 {
		goto L42
	} else {
		goto L184
	}
L184:
	;
	v674 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001344, 0, 8)))
	v676 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001360, 0, 8)))
	v678 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 19001368, 0, 1))))
	v679 = F_ma_control_file_write_and_force(m, v674, v127, v676, v678)
	mBase = m.M
	v680 = m.ExcPending
	if v680 != 0 {
		goto L1
	} else {
		goto L185
	}
L185:
	;
	if v679 == int32(0) {
		v706 = int32(0)
		goto L41
	} else {
		goto L186
	}
L186:
	;
	goto L42
L187:
	;
	v701 = int32(2)
	goto L189
L188:
	;
	v701 = int32(0)
	goto L189
L189:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4))) = v701
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	F_my_free(m, v703)
	mBase = m.M
	v705 = m.ExcPending
	if v705 != 0 {
		goto L1
	} else {
		goto L190
	}
L190:
	;
	v706 = v687
	goto L41
}
func F_translog_deassign_id_from_share(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395592, 0, 4)))
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))))
	v8 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v3+v4<<(uint(int32(2))%32), int32(0), 4))), uint32(v8))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2120, 8))) = int64(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1220, 2))) = uint16(v8)
	return
}
func F_translog_destroy_scanner(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v7 int64
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8220, 4)))
	if v2 != 0 {
		v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
		v7 = int64(0)
		F_pagecache_unlock_by_link(m, v4, v2, int32(5), int32(3), v7, v7, int32(0))
		mBase = m.M
	} else {
	}
	return
}
func F_translog_hard_group_commit(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	v1 = l0
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395597, 0, 1))) = uint8(v1)
	return
}
func F_translog_page_next(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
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
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v49 int32
	_ = v49
	var v51 int64
	_ = v51
	var v53 int64
	_ = v53
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int64
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v109 int32
	_ = v109
	v4 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v4
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v15 = int32(-8192)
	v16 = v14 - v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v19 = v17 - int32(-1048576)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004092, 0, 4)))
	v24 = v22 + v15
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if base.B2i32(base.Ui32(v16) <= base.Ui32(v19))&base.B2i32(base.Ui32(v25) <= base.Ui32(v24)) == v4 {
		v34 = F_translog_buffer_next(m, l0, l1, base.B2i32(base.Ui32(v24) < base.Ui32(v25))|base.B2i32(base.Ui32(v16) <= base.Ui32(v19)))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return int32(0)
		} else {
			if v34 != 0 {
				v109 = int32(1)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v11
				v109 = int32(0)
			}
			return v109
		}
	} else {
		F_translog_finish_page(m, l0, l1)
		mBase = m.M
		v40 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 1))) = uint8(v40)
		v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		v45 = int64(base.Ui64(v43) >> (uint(int64(13)) % 64))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 2))) = uint16(v45)
		v49 = int32(base.Ui32(base.I32_wrap_i64(v43)) >> (uint(int32(29)) % 32))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2, 1))) = uint8(v49)
		v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		v53 = int64(base.Ui64(v51) >> (uint(int64(48)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 5, 1))) = uint8(v53)
		v56 = int64(base.Ui64(v51) >> (uint(int64(32)) % 64))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 3, 2))) = uint16(v56)
		v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v59 = int32(19004084)
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004084, 0, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 6, 1))) = uint8(v60)
		v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004084, 0, 4)))
		if v65&int32(1) != 0 {
			v68 = int32(11)
		} else {
			v68 = int32(7)
		}
		v69 = v42 + v68
		if v65&int32(2) != 0 {
			v72 = int32(27395617)
			v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395617, 0, 1))))
			v76 = v74 + int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395617, 0, 1))) = uint8(v76)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v74)
			v81 = v69 + int32(16)
		} else {
			v81 = v69
		}
		v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
		v85 = v81 - v84
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v83 + base.I64_extend_i32_u(v85)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 2))) = uint16(v85)
		v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 31, 1))))
		if v90 == int32(0) {
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
			v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1048624, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1048624, 4))) = v94 + v85
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v81
		v109 = int32(0)
		return v109
	}
}
func F_translog_prev_buffer_flush_wait(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int64
	_ = v8
	var v9 int64
	_ = v9
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v17 int32
	_ = v17
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v46 int32
	_ = v46
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048608, 8)))
	v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048736, 8)))
	if v8 != v9 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v46
L2:
	;
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048632, 4)))
	v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048592, 8)))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048733, 1))))
	goto L5
L3:
	;
	goto L4
L4:
	;
	v46 = int32(0)
	goto L1
L5:
	;
	v26 = F___pthread_cond_timedwait(m, l0+int32(1048744), l0+int32(1048704), int32(0))
	mBase = m.M
	goto L7
L6:
	;
	goto L4
L7:
	;
	v27 = int32(1)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048632, 4)))
	if v28 != v11 {
		v46 = v27
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048592, 8)))
	if v30 != v12 {
		v46 = v27
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048733, 1))))
	if v32 != v17 {
		v46 = v27
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048608, 8)))
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048736, 8)))
	if v34 != v35 {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	goto L6
}
func F_translog_read_record_header_from_buffer(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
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
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int64
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v152 int32
	_ = v152
	var v156 int64
	_ = v156
	var v159 int64
	_ = v159
	var v162 int64
	_ = v162
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v208 int32
	_ = v208
	var v210 int64
	_ = v210
	var v218 int32
	_ = v218
	var v219 int64
	_ = v219
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v236 int32
	_ = v236
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int64
	_ = v255
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v274 int64
	_ = v274
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int64
	_ = v282
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v306 int64
	_ = v306
	var v310 int32
	_ = v310
	var v318 int32
	_ = v318
	var v322 int64
	_ = v322
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v332 int64
	_ = v332
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v396 int64
	_ = v396
	var v405 int64
	_ = v405
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v430 int32
	_ = v430
	var v437 int32
	_ = v437
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v470 int64
	_ = v470
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v492 int64
	_ = v492
	var v494 int64
	_ = v494
	var v496 int32
	_ = v496
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v507 int32
	_ = v507
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v525 int32
	_ = v525
	var v528 int32
	_ = v528
	var v530 int32
	_ = v530
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v547 int32
	_ = v547
	var v552 int32
	_ = v552
	var v557 int32
	_ = v557
	var v558 int64
	_ = v558
	var v567 int64
	_ = v567
	var v575 int32
	_ = v575
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
	var v600 int32
	_ = v600
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v618 int32
	_ = v618
	var v626 int32
	_ = v626
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v642 int32
	_ = v642
	v5 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(8240)
	m.G0 = v22
	v24 = l0 + l1
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	v27 = v25 & int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1052, 4))) = v27
	v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 2))) = uint16(v29)
	v33 = v27 * int32(40)
	v35 = v33 + int32(19001520)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 19001520, 4)))
	switch v36 - int32(1) {
	case 0:
		goto L3
	case 1, 2:
		goto L2
	default:
		v642 = int32(-1)
		goto L1
	}
L1:
	;
	m.G0 = v22 + int32(8240)
	return v642
L2:
	;
	v482 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 2))))
	v483 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v483
	v486 = l2 + int32(20)
	v488 = v24 + int32(3)
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	if v489 != int32(2) {
		goto L83
	} else {
		goto L84
	}
L3:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 1))))
	switch v41 - int32(251) {
	case 0:
		goto L8
	case 1:
		goto L7
	case 2:
		goto L6
	case 3, 4:
		v61 = v24 + int32(3)
		v62 = v5
		goto L4
	default:
		goto L5
	}
L4:
	;
	v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 6, 2))))
	v64 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v62
	v67 = v61 + int32(2)
	v68 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 2))))
	if v68 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L5:
	;
	v61 = v24 + int32(4)
	v62 = v41
	goto L4
L6:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v61 = v24 + int32(8)
	v62 = v58
	goto L4
L7:
	;
	v49 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))))
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(6))), 0, 1))))
	v61 = v24 + int32(7)
	v62 = v49 | v52<<(uint(int32(16))%32)
	goto L4
L8:
	;
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))))
	v61 = v24 + int32(6)
	v62 = v46
	goto L4
L9:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	F_my_free(m, v477)
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L19
	} else {
		goto L81
	}
L10:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
	v470 = int64(0)
	F_pagecache_unlock_by_link(m, v467, v464, int32(5), int32(3), v470, v470, int32(0))
	mBase = m.M
	v476 = v465
	goto L9
L11:
	;
	v460 = int32(-1)
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 8220, 4)))
	if v461 == int32(0) {
		v476 = v460
		goto L9
	} else {
		goto L80
	}
L12:
	;
	v330 = l2 + int32(20)
	if v64 != 0 {
		goto L62
	} else {
		goto L63
	}
L13:
	;
	v75 = (l0 - v67 - int32(-8192)) & int32(65535)
	if base.Ui32(v75) < base.Ui32(v62) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1044, 4))) = v79
	v84 = F_my_malloc(m, v79<<(uint(int32(4))%32), int32(0))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v77 = v75
	goto L18
L17:
	;
	v77 = v62
	goto L18
L18:
	;
	v78 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v310 = l0
	v318 = v67
	v322 = v78
	v325 = v77
	goto L12
L19:
	;
	return int32(0)
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v84
	if v84 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v642 = int32(-1)
	goto L1
L22:
	;
	goto L23
L23:
	;
	v93 = v61 + int32(4)
	v94 = v93 - v24
	v96 = int32(0)
	v99 = l1
	v101 = l3
	v102 = v93
	v103 = l0 - v93
	v104 = v96
	v105 = v96
	v108 = v79
	v111 = v68
	goto L25
L24:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v282 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 8)))
	v287 = F_translog_scanner_init(m, v282, int32(1), v278, base.B2i32(v278 == v22+int32(8)))
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L19
	} else {
		goto L58
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1048, 4))) = v104 + int32(1)
	v123 = (v103 - int32(-8192)) & int32(65535)
	v124 = int32(3)
	if base.Ui32(v123) < base.Ui32(v108<<(uint(v124)%32)) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8192, 8)))
	v257 = v129 << (uint(int32(3)) % 32)
	v260 = v111 - v257 + int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1070, 2))) = uint16(v260)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1056, 8))) = v255 + base.I64_extend_i32_u(v99+v94+v257)
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8220, 4)))
	if v267 == int32(0) {
		v278 = v101
		goto L24
	} else {
		goto L57
	}
L27:
	;
	v129 = int32(base.Ui32(v123) >> (uint(v124) % 32))
	goto L29
L28:
	;
	v129 = v108
	goto L29
L29:
	;
	if v129 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v137 = v102
	v138 = v105 << (uint(int32(4)) % 32)
	v139 = v129
	goto L33
L31:
	;
	v189 = v105
	goto L32
L32:
	;
	v201 = v108 - v129
	if v201 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L33:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v156 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(3))), 0, 4))))
	v159 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(2))), 0, 1))))
	v162 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152+v138)), 0, 8))) = v156 | (v159<<(uint(int64(48))%64) | v162<<(uint(int64(32))%64))
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v170 = int32(8)
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(7))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168+v138+v170)), 0, 1))) = uint8(v174)
	v181 = v139 - int32(1)
	if v181 != 0 {
		v137 = v137 + v170
		v138 = v138 + int32(16)
		v139 = v181
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v189 = v105 + v129
	goto L32
L35:
	;
	goto L34
L36:
	;
	goto L26
L37:
	;
	if v101 != 0 {
		goto L36
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	if v101 != 0 {
		v229 = v101
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v205 = v129 << (uint(int32(3)) % 32)
	v208 = v111 - v205 + int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1070, 2))) = uint16(v208)
	v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1056, 8))) = v210 + base.I64_extend_i32_u(v205+v94)
	v278 = v22 + int32(8)
	goto L24
L41:
	;
	v230 = F_translog_get_next_chunk(m, v229)
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L19
	} else {
		goto L45
	}
L42:
	;
	v218 = v22 + int32(8)
	v219 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v224 = F_translog_scanner_init(m, v219, int32(1), v218, int32(0))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L19
	} else {
		goto L43
	}
L43:
	;
	if v224 == int32(0) {
		v229 = v218
		goto L41
	} else {
		goto L44
	}
L44:
	;
	v476 = int32(-1)
	goto L9
L45:
	;
	if v230 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	if v229 == v22+int32(8) {
		goto L11
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 8216, 4)))
	if v236 == int32(27395596) {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v476 = int32(-1)
	goto L9
L50:
	;
	if v22+int32(8) != v229 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 8224, 4)))
	v250 = v246 + v236 + v94
	v253 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250-int32(4))), 0, 2))))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1048, 4)))
	v99 = v246
	v101 = v229
	v102 = v250
	v103 = int32(0) - (v94 + v246)
	v104 = v254
	v105 = v189
	v108 = v201
	v111 = v253
	goto L25
L53:
	;
	v476 = int32(-2)
	goto L9
L54:
	;
	goto L55
L55:
	;
	v243 = int32(-2)
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 8220, 4)))
	if v244 != 0 {
		v464 = v244
		v465 = v243
		goto L10
	} else {
		goto L56
	}
L56:
	;
	v476 = v243
	goto L9
L57:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
	v274 = int64(0)
	F_pagecache_unlock_by_link(m, v271, v267, int32(5), int32(3), v274, v274, int32(0))
	mBase = m.M
	v278 = v101
	goto L24
L58:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8224, 4)))
	v291 = int32(8191) - v290
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8216, 4)))
	v295 = v292 + v290 + int32(1)
	if v278 != v22+int32(8) {
		v310 = v292
		v318 = v295
		v322 = v282
		v325 = v291
		goto L12
	} else {
		goto L59
	}
L59:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v278)), 8220, 4)))
	if v299 == int32(0) {
		v310 = v292
		v318 = v295
		v322 = v282
		v325 = v291
		goto L12
	} else {
		goto L60
	}
L60:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004080, 0, 4)))
	v306 = int64(0)
	F_pagecache_unlock_by_link(m, v303, v299, int32(5), int32(3), v306, v306, int32(0))
	mBase = m.M
	v310 = v292
	v318 = v295
	v322 = v282
	v325 = v291
	goto L12
L61:
	;
	v453 = v451 & int32(65535)
	if v453 != 0 {
		goto L77
	} else {
		goto L78
	}
L62:
	;
	v332 = int64(base.Ui64(v322) >> (uint(int64(32)) % 64))
	v334 = base.I32_wrap_i64(v322)
	v339 = v330
	v340 = v318
	v345 = v64
	goto L65
L63:
	;
	goto L64
L64:
	;
	v430 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1064, 2))) = uint16(v430)
	v437 = v318
	v447 = v325
	v450 = v330
	v451 = v63
	goto L61
L65:
	;
	v354 = int32(1)
	v355 = v340 + v354
	v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
	v358 = v356 & int32(63)
	v360 = int32(base.Ui32(v356) >> (uint(int32(6)) % 32))
	switch v360 - v354 {
	case 0:
		goto L71
	case 1:
		goto L70
	case 2:
		goto L69
	default:
		goto L72
	}
L66:
	;
	v418 = v318 - v413
	v420 = v64 * int32(7)
	v421 = v418 + v420
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1064, 2))) = uint16(v421)
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v423 + base.I32_extend16_s(v421)
	v437 = v413
	v447 = v418 + v325
	v450 = v420 + v330
	v451 = v63 - v420
	goto L61
L67:
	;
	v417 = v345 - int32(1)
	if v417 != 0 {
		v339 = v339 + int32(7)
		v340 = v413
		v345 = v417
		goto L65
	} else {
		goto L76
	}
L68:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 2))) = uint16(v396)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339+int32(3))), 0, 4))) = v334 - v394
	v405 = int64(base.Ui64(v396) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339+int32(2))), 0, 1))) = uint8(v405)
	v413 = v355 + v360 + int32(1)
	goto L67
L69:
	;
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 4)))
	v394 = v390
	v396 = base.I64_extend_i32_u(base.I32_wrap_i64(v332) - v358 - base.B2i32(base.Ui32(v334) < base.Ui32(v390)))
	goto L68
L70:
	;
	v379 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 1, 2))))
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340+int32(3))), 0, 1))))
	v394 = v379 | v358<<(uint(int32(24))%32) | v385<<(uint(int32(16))%32)
	v396 = v332
	goto L68
L71:
	;
	v375 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 2))))
	v394 = v375 | v358<<(uint(int32(16))%32)
	v396 = v332
	goto L68
L72:
	;
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
	if v358 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v394 = v358<<(uint(int32(8))%32) | v363
	v396 = v332
	goto L68
L74:
	;
	if v363 != int32(1) {
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 5, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 3, 4))) = v366
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 2, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4))) = v368
	v413 = v340 + int32(9)
	goto L67
L76:
	;
	goto L66
L77:
	;
	base.MemoryCopy(m, v450, v437, v453)
	goto L79
L78:
	;
	goto L79
L79:
	;
	v455 = v447 - v451
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1068, 2))) = uint16(v455)
	v458 = v451 + v437 - v310
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1066, 2))) = uint16(v458)
	v642 = v63
	goto L1
L80:
	;
	v464 = v461
	v465 = v460
	goto L10
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1044, 4))) = int32(0)
	v642 = v476
	goto L1
L82:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1064, 2))) = uint16(v611)
	if v613 != 0 {
		goto L101
	} else {
		goto L102
	}
L83:
	;
	v610 = v488
	v611 = v5
	v613 = v483
	v618 = v486
	goto L82
L84:
	;
	goto L85
L85:
	;
	if v482 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v492 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v494 = int64(base.Ui64(v492) >> (uint(int64(32)) % 64))
	v496 = base.I32_wrap_i64(v492)
	v501 = v486
	v502 = v488
	v507 = v482
	goto L89
L87:
	;
	v585 = v488
	goto L88
L88:
	;
	v600 = v482 * int32(7)
	v610 = v585
	v611 = v600 + v488 - v585
	v613 = v483 - v600
	v618 = v600 + v486
	goto L82
L89:
	;
	v516 = int32(1)
	v517 = v502 + v516
	v518 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 0, 1))))
	v520 = v518 & int32(63)
	v522 = int32(base.Ui32(v518) >> (uint(int32(6)) % 32))
	switch v522 - v516 {
	case 0:
		goto L95
	case 1:
		goto L94
	case 2:
		goto L93
	default:
		goto L96
	}
L90:
	;
	v585 = v575
	goto L88
L91:
	;
	v579 = v507 - int32(1)
	if v579 != 0 {
		v501 = v501 + int32(7)
		v502 = v575
		v507 = v579
		goto L89
	} else {
		goto L100
	}
L92:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 2))) = uint16(v558)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501+int32(3))), 0, 4))) = v496 - v557
	v567 = int64(base.Ui64(v558) >> (uint(int64(16)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501+int32(2))), 0, 1))) = uint8(v567)
	v575 = v517 + v522 + int32(1)
	goto L91
L93:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4)))
	v557 = v552
	v558 = base.I64_extend_i32_u(base.I32_wrap_i64(v494) - v520 - base.B2i32(base.Ui32(v496) < base.Ui32(v552)))
	goto L92
L94:
	;
	v541 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 1, 2))))
	v547 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502+int32(3))), 0, 1))))
	v557 = v541 | v520<<(uint(int32(24))%32) | v547<<(uint(int32(16))%32)
	v558 = v494
	goto L92
L95:
	;
	v537 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 2))))
	v557 = v537 | v520<<(uint(int32(16))%32)
	v558 = v494
	goto L92
L96:
	;
	v525 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 1))))
	if v520 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v557 = v520<<(uint(int32(8))%32) | v525
	v558 = v494
	goto L92
L98:
	;
	if v525 != int32(1) {
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 5, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 3, 4))) = v528
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 2, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 0, 4))) = v530
	v575 = v502 + int32(9)
	goto L91
L100:
	;
	goto L90
L101:
	;
	base.MemoryCopy(m, v618, v610, v613)
	goto L103
L102:
	;
	goto L103
L103:
	;
	v626 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1068, 2))) = uint16(v626)
	v630 = v610 + v613 + (l1 - v24)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1066, 2))) = uint16(v630)
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v642 = v632
	goto L1
}
func F_translog_set_lsn_for_files(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v54 int32
	_ = v54
	var v57 int64
	_ = v57
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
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
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v227 int64
	_ = v227
	var v228 int64
	_ = v228
	var v231 int64
	_ = v231
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v258 int64
	_ = v258
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	v10 = m.G0
	v12 = v10 - int32(544)
	m.G0 = v12
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395140, 0, 4)))
	if v54 == l1 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v14 = int32(27395174)
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v19 = v15*int32(1048800) + int32(20053408)
	v20 = F___pthread_mutex_lock(m, v19)
	mBase = m.M
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v15 == v22 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v30 = v19
	goto L4
L4:
	;
	v33 = F___pthread_mutex_unlock(m, v30)
	mBase = m.M
	v34 = int32(27395174)
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	v39 = v35*int32(1048800) + int32(20053408)
	v40 = F___pthread_mutex_lock(m, v39)
	mBase = m.M
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395174, 0, 1))))
	if v35 != v42 {
		v30 = v39
		goto L4
	} else {
		goto L6
	}
L5:
	;
	goto L1
L6:
	;
	goto L5
L7:
	;
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395184, 0, 8)))
	if v57 < l2 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v63 = l1
	goto L9
L9:
	;
	if l3 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27395184, 0, 8))) = l2
	goto L12
L11:
	;
	goto L12
L12:
	;
	v63 = l1 - int32(1)
	goto L9
L13:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395164, 0, 4)))
	v70 = F___pthread_mutex_unlock(m, v67+int32(1048704))
	mBase = m.M
	goto L15
L14:
	;
	goto L15
L15:
	;
	v72 = F___pthread_mutex_lock(m, int32(27395392))
	mBase = m.M
	if base.Ui32(v63) < base.Ui32(l0) {
		v298 = int32(0)
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v300 = F___pthread_mutex_unlock(m, int32(27395392))
	mBase = m.M
	m.G0 = v12 + int32(544)
	return v298
L17:
	;
	v77 = base.I32_wrap_i64(int64(base.Ui64(l2) >> (uint(int64(48)) % 64)))
	v80 = base.I32_wrap_i64(int64(base.Ui64(l2) >> (uint(int64(32)) % 64)))
	v82 = l0
	goto L19
L18:
	;
	v274 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27395520, 0, 1))) = uint8(v274)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004088, 0, 4))) = int32(67108864)
	v279 = int32(19001504)
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4)))
	if v283 != int32(3) {
		goto L62
	} else {
		goto L63
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = int32(8822617)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(0)
	v95 = int32(16)
	v100 = m.G0
	v102 = v100 - v95
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 12, 4))) = v12
	goto L22
L20:
	;
	v298 = int32(0)
	goto L16
L21:
	;
	v128 = v12 + int32(533)
	v132 = m.G0
	v134 = v132 - int32(80)
	if v82&int32(10) < int32(0) {
		goto L32
	} else {
		goto L33
	}
L22:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 12, 4)))
	v105 = v12 + v95
	v106 = int32(19004116)
	v107 = v104
	goto L25
L24:
	;
	v125 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v125)
	goto L21
L25:
	;
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))) = uint8(v110)
	if v110 != 0 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	goto L24
L27:
	;
	v112 = int32(1)
	v105 = v105 + v112
	v106 = v106 + v112
	goto L25
L28:
	;
	goto L29
L29:
	;
	v117 = v107 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 12, 4))) = v117
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	if v119 != 0 {
		v106 = v119
		v107 = v117
		goto L25
	} else {
		goto L30
	}
L30:
	;
	goto L26
L31:
	;
	v201 = F___stpcpy(m, v105+(v12-v190)+int32(534), v12+int32(533))
	mBase = m.M
	goto L44
L32:
	;
	v138 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 1))) = uint8(v138)
	v144 = int32(0) - v82
	v145 = v12 + int32(534)
	goto L34
L33:
	;
	v144 = v82
	v145 = v128
	goto L34
L34:
	;
	v146 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 64, 1))) = uint8(v146)
	v148 = int32(10)
	v149 = base.I32_div_u_s(v144, v148)
	v154 = v149*int32(246) + v144 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 63, 1))) = uint8(v154)
	v157 = v134 + int32(63)
	if base.Ui32(v148) <= base.Ui32(v144) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v162 = v149
	v163 = v157
	goto L38
L36:
	;
	v180 = v157
	goto L37
L37:
	;
	v186 = v145 - int32(1)
	v187 = v180
	goto L41
L38:
	;
	v166 = v163 - int32(1)
	v168 = base.I32_div_u_s(v162, int32(10))
	v173 = v168*int32(246) + v162 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))) = uint8(v173)
	if base.Ui32(int32(9)) < base.Ui32(v162) {
		v162 = v168
		v163 = v166
		goto L38
	} else {
		goto L40
	}
L39:
	;
	v180 = v166
	goto L37
L40:
	;
	goto L39
L41:
	;
	v189 = int32(1)
	v190 = v186 + v189
	v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 1))) = uint8(v191)
	if v191 != 0 {
		v186 = v190
		v187 = v187 + v189
		goto L41
	} else {
		goto L43
	}
L42:
	;
	goto L31
L43:
	;
	goto L42
L44:
	;
	v202 = int32(16)
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19004088, 0, 4)))
	v209 = F_my_open(m, v12+v202, v205|int32(1073741824), v202)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	return int32(0)
L46:
	;
	if v209 < int32(0) {
		goto L18
	} else {
		goto L47
	}
L47:
	;
	v217 = v209 | v209>>(uint(int32(31))%32)
	v223 = F_my_pread(m, v217, v12+int32(16), int32(44), int64(0), int32(18))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L45
	} else {
		goto L49
	}
L48:
	;
	v264 = F_my_close(m, v217, int32(16))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L45
	} else {
		goto L59
	}
L49:
	;
	if v223 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v262 = int32(1)
	goto L48
L51:
	;
	goto L52
L52:
	;
	v227 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4))))
	v228 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 55, 1))))
	v231 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 53, 2))))
	if l2 <= v227|(v228<<(uint(int64(48))%64)|v231<<(uint(int64(32))%64)) {
		v262 = int32(0)
		goto L48
	} else {
		goto L53
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 19, 4))) = base.I32_wrap_i64(l2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 18, 1))) = uint8(v77)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 2))) = uint16(v80)
	v246 = F_my_pwrite(m, v217, v12+int32(16), int32(7), int64(37), int32(52))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L45
	} else {
		goto L54
	}
L54:
	;
	if v246 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v251 = F_my_sync(m, v217, int32(16))
	mBase = m.M
	v252 = m.ExcPending
	if v252 != 0 {
		goto L45
	} else {
		goto L58
	}
L56:
	;
	v255 = int32(1)
	goto L57
L57:
	;
	v256 = int32(19001512)
	v258 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 19001512, 0, 8))) = v258 + int64(1)
	v262 = v255
	goto L48
L58:
	;
	v255 = base.B2i32(v251 != int32(0))
	goto L57
L59:
	;
	if v264|v262 != 0 {
		goto L18
	} else {
		goto L60
	}
L60:
	;
	v268 = v82 + int32(1)
	if base.Ui32(v268) <= base.Ui32(v63) {
		v82 = v268
		goto L19
	} else {
		goto L61
	}
L61:
	;
	goto L20
L62:
	;
	v286 = int32(2)
	goto L64
L63:
	;
	v286 = int32(0)
	goto L64
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 19001504, 0, 4))) = v286
	v298 = int32(1)
	goto L16
}
