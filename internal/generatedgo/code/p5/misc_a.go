package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_AddPacketInfo(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	if l4 <= int32(0) {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
		if v11 == int32(0) {
			return int32(0)
		} else {
			v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
			if v14 == int32(1) {
				return int32(0)
			} else {
				v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
				m.T0[v11].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l5, (v17<<(uint(int32(4))%32)|v17)&int32(3855)+v23<<(uint(int32(8))%32)&int32(3840)|v23<<(uint(int32(12))%32)&int32(983040), l2, l3, l4, l0, v34)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					return int32(0)
				}
			}
		}
	}
}
func F_AddSessionToCache(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int64
	_ = v152
	var v153 int64
	_ = v153
	var v157 int64
	_ = v157
	var v160 int64
	_ = v160
	var v163 int64
	_ = v163
	var v164 int64
	_ = v164
	var v168 int64
	_ = v168
	var v171 int64
	_ = v171
	var v177 int32
	_ = v177
	var v182 int64
	_ = v182
	var v183 int64
	_ = v183
	var v187 int64
	_ = v187
	var v190 int64
	_ = v190
	var v193 int64
	_ = v193
	var v194 int64
	_ = v194
	var v198 int64
	_ = v198
	var v201 int64
	_ = v201
	var v207 int32
	_ = v207
	var v212 int64
	_ = v212
	var v213 int64
	_ = v213
	var v217 int64
	_ = v217
	var v220 int64
	_ = v220
	var v223 int64
	_ = v223
	var v224 int64
	_ = v224
	var v228 int64
	_ = v228
	var v231 int64
	_ = v231
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v278, v278__h uint64
	_, _ = v278, v278__h
	var v285 int32
	_ = v285
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v296, v296__h uint64
	_, _ = v296, v296__h
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v312, v312__h uint64
	_, _ = v312, v312__h
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v455 int32
	_ = v455
	var v461 int32
	_ = v461
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v497 int32
	_ = v497
	var v502 int32
	_ = v502
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v519, v519__h uint64
	_, _ = v519, v519__h
	var v523, v523__h uint64
	_, _ = v523, v523__h
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v562 int32
	_ = v562
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v601 int32
	_ = v601
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v617 int32
	_ = v617
	var v623 int32
	_ = v623
	var v628 int32
	_ = v628
	var v632 int32
	_ = v632
	var v638 int32
	_ = v638
	var v644 int32
	_ = v644
	var v648 int32
	_ = v648
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v668 int32
	_ = v668
	var v679 int32
	_ = v679
	v10, v10__h = 0x0, 0x0
	v15 = m.G0
	v17 = v15 + int32(-64)
	m.G0 = v17
	if l3 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v17 - int32(-64)
	return v679
L2:
	;
	v679 = int32(-173)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v22 = int32(0)
	v26 = m.G0
	v28 = v26 + int32(-64)
	m.G0 = v28
	if l1 == v22 {
		v92 = v22
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v92 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L6:
	;
	m.G0 = v28 - int32(-64)
	goto L5
L7:
	;
	if base.Ui32(l1) < base.Ui32(int32(18978080)) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v92 = l1
	goto L6
L9:
	;
	goto L10
L10:
	;
	if base.Ui32(int32(18995680)) <= base.Ui32(l1) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v92 = l1
	goto L6
L12:
	;
	goto L13
L13:
	;
	v37 = F_wc_LockMutex(m, int32(18978048))
	mBase = m.M
	if v37 != 0 {
		v92 = v22
		goto L6
	} else {
		goto L14
	}
L14:
	;
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if base.Ui32(int32(10)) < base.Ui32(v38) {
		v86 = v22
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v90 = F_wc_UnLockMutex(m, int32(18978048))
	mBase = m.M
	v92 = v86
	goto L6
L16:
	;
	v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	if base.Ui32(int32(2)) < base.Ui32(v41) {
		v86 = v22
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v44 = base.AtomicFence(m)
	v46 = F_wc_LockMutex(m, int32(18970800))
	mBase = m.M
	if v46 != 0 {
		v86 = v22
		goto L15
	} else {
		goto L18
	}
L18:
	;
	v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v48 = base.AtomicFence(m)
	v55 = v38*int32(656) + int32(18970832) + v47*int32(216)
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 108, 1))))
	if v56 == int32(0) {
		v81 = v22
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v84 = F_wc_UnLockMutex(m, int32(18970800))
	mBase = m.M
	v86 = v81
	goto L15
L20:
	;
	v64 = F_wc_Md5Hash(m, v55+int32(76), int32(32), v28)
	mBase = m.M
	if v64 != 0 {
		v81 = v22
		goto L19
	} else {
		goto L21
	}
L21:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v73 = int32(8)
	if v66 == int32(base.Ui32((v67^base.I32_rotr(v67, int32(16)))&int32(-16711936))>>(uint(v73)%32))^base.I32_rotr(v67, v73) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v79 = v55 + int32(8)
	goto L24
L23:
	;
	v79 = int32(0)
	goto L24
L24:
	;
	v81 = v79
	goto L19
L25:
	;
	v679 = int32(-125)
	goto L1
L26:
	;
	goto L27
L27:
	;
	v102 = int32(0)
	v104 = m.G0
	v106 = v104 - int32(96)
	m.G0 = v106
	v110 = F_wc_InitMd5_ex(m, v106, v102, int32(-2))
	mBase = m.M
	if v110 == v102 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v118 != 0 {
		v679 = v118
		goto L1
	} else {
		goto L35
	}
L29:
	;
	v113 = F_wc_Md5Update(m, v106, l2, int32(32))
	mBase = m.M
	if v113 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v118 = v110
	goto L31
L31:
	;
	m.G0 = v106 + int32(96)
	goto L28
L32:
	;
	v116 = F_wc_Md5Final(m, v106, v17)
	mBase = m.M
	v117 = v116
	goto L34
L33:
	;
	v117 = v113
	goto L34
L34:
	;
	v118 = v117
	goto L31
L35:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v128 = int32(8)
	v134 = base.I32_rem_u_s(int32(base.Ui32((v122^base.I32_rotr(v122, int32(16)))&int32(-16711936))>>(uint(v128)%32))^base.I32_rotr(v122, v128), int32(11))
	v139 = F___pthread_mutex_lock(m, int32(18970800))
	mBase = m.M
	goto L37
L36:
	;
	if v139 != 0 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	goto L39
L39:
	;
	goto L36
L40:
	;
	v679 = int32(-106)
	goto L1
L41:
	;
	goto L42
L42:
	;
	v145 = v134 * int32(656)
	v146 = int32(18970832) + v145
	v148 = v145 + int32(18970840)
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4)))
	if v149 <= int32(0) {
		goto L44
	} else {
		goto L45
	}
L43:
	;
	v323 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 52, 4))) = v323
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4))) = v134
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 4))) = int32(2)
	v332 = m.G0
	v334 = v332 + int32(-64)
	m.G0 = v334
	if v92 == v323 {
		v398 = v323
		goto L72
	} else {
		goto L73
	}
L44:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v248 = v148 + v245*int32(216)
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 48, 4)))
	if v249 != 0 {
		goto L57
	} else {
		goto L58
	}
L45:
	;
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 76, 8)))
	v157 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(16))), 0, 8)))
	v160 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+int32(18970924))), 0, 8)))
	v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 84, 8)))
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(24))), 0, 8)))
	v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+int32(18970932))), 0, 8)))
	if v152^v153|(v157^v160)|(v163^v164|(v168^v171)) != int64(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v318 = v148 + v240*int32(216)
	v321 = v240
	v322 = int32(0)
	goto L43
L47:
	;
	if v149 == int32(1) {
		goto L44
	} else {
		goto L50
	}
L48:
	;
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 64, 1))))
	if l5 != v177 {
		goto L47
	} else {
		goto L49
	}
L49:
	;
	v240 = int32(0)
	goto L46
L50:
	;
	v182 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v183 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 292, 8)))
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(16))), 0, 8)))
	v190 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+int32(18971140))), 0, 8)))
	v193 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	v194 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 300, 8)))
	v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(24))), 0, 8)))
	v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+int32(18971148))), 0, 8)))
	if v182^v183|(v187^v190)|(v193^v194|(v198^v201)) != int64(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	if v149 == int32(2) {
		goto L44
	} else {
		goto L54
	}
L52:
	;
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 280, 1))))
	if l5 != v207 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	v240 = int32(1)
	goto L46
L54:
	;
	v212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v213 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 508, 8)))
	v217 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(16))), 0, 8)))
	v220 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+int32(18971356))), 0, 8)))
	v223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	v224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 516, 8)))
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(24))), 0, 8)))
	v231 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+int32(18971364))), 0, 8)))
	if v212^v213|(v217^v220)|(v223^v224|(v228^v231)) != int64(0) {
		goto L44
	} else {
		goto L55
	}
L55:
	;
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 496, 1))))
	if l5 != v237 {
		goto L44
	} else {
		goto L56
	}
L56:
	;
	v240 = int32(2)
	goto L46
L57:
	;
	m.T0[v249].(func(*base.Module, int32, int32))(m, int32(0), v248)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	goto L59
L59:
	;
	v257 = int32(3)
	v258 = base.AtomicFence(m)
	v260 = v248 + int32(101)
	if v260&v257 != 0 {
		goto L65
	} else {
		goto L66
	}
L60:
	;
	return int32(0)
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 48, 4))) = int32(0)
	goto L59
L62:
	;
	v309 = base.AtomicFence(m)
	v310 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 100, 1))) = uint8(v310)
	v312, v312__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v248, int32(84), v312, v312__h)
	base.Simd_p_v128_store(m, v248, int32(68), v10, v10__h)
	v318 = v248
	v321 = v245
	v322 = int32(1)
	goto L43
L63:
	;
	v292 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 40, 4))) = v292
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 32, 8))) = int64(0)
	v296, v296__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v290, int32(16), v296, v296__h)
	base.Simd_p_v128_store(m, v290, v292, v10, v10__h)
	if v291 == v292 {
		goto L62
	} else {
		goto L70
	}
L64:
	;
	v285 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 103, 1))) = uint8(v285)
	v290 = v248 + int32(104)
	v291 = int32(1)
	goto L63
L65:
	;
	v263 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 101, 1))) = uint8(v263)
	v266 = v248 + int32(102)
	if v266&int32(3) == v263 {
		v290 = v266
		v291 = v257
		goto L63
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v278, v278__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v260, int32(32), v278, v278__h)
	base.Simd_p_v128_store(m, v260, int32(16), v10, v10__h)
	base.Simd_p_v128_store(m, v260, int32(0), v10, v10__h)
	goto L62
L68:
	;
	v271 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 102, 1))) = uint8(v271)
	v274 = v248 + int32(103)
	if v274&int32(3) != 0 {
		goto L64
	} else {
		goto L69
	}
L69:
	;
	v290 = v274
	v291 = int32(2)
	goto L63
L70:
	;
	base.MemoryFill(m, v290+int32(44), int32(0), v291)
	goto L62
L71:
	;
	v404 = int32(0)
	v408 = m.G0
	v410 = v408 + int32(-64)
	m.G0 = v410
	if v318 == v404 {
		v474 = v404
		goto L92
	} else {
		goto L93
	}
L72:
	;
	m.G0 = v334 - int32(-64)
	goto L71
L73:
	;
	if base.Ui32(v92) < base.Ui32(int32(18978080)) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v398 = v92
	goto L72
L75:
	;
	goto L76
L76:
	;
	if base.Ui32(int32(18995680)) <= base.Ui32(v92) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v398 = v92
	goto L72
L78:
	;
	goto L79
L79:
	;
	v343 = F_wc_LockMutex(m, int32(18978048))
	mBase = m.M
	if v343 != 0 {
		v398 = v323
		goto L72
	} else {
		goto L80
	}
L80:
	;
	v344 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 2))))
	if base.Ui32(int32(10)) < base.Ui32(v344) {
		v392 = v323
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v396 = F_wc_UnLockMutex(m, int32(18978048))
	mBase = m.M
	v398 = v392
	goto L72
L82:
	;
	v347 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 2, 2))))
	if base.Ui32(int32(2)) < base.Ui32(v347) {
		v392 = v323
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v350 = base.AtomicFence(m)
	v352 = F_wc_LockMutex(m, int32(18970800))
	mBase = m.M
	if v352 != 0 {
		v392 = v323
		goto L81
	} else {
		goto L84
	}
L84:
	;
	v353 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 2, 2))))
	v354 = base.AtomicFence(m)
	v361 = v344*int32(656) + int32(18970832) + v353*int32(216)
	v362 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 108, 1))))
	if v362 == int32(0) {
		v387 = v323
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v390 = F_wc_UnLockMutex(m, int32(18970800))
	mBase = m.M
	v392 = v387
	goto L81
L86:
	;
	v370 = F_wc_Md5Hash(m, v361+int32(76), int32(32), v334)
	mBase = m.M
	if v370 != 0 {
		v387 = v323
		goto L85
	} else {
		goto L87
	}
L87:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 4, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	v379 = int32(8)
	if v372 == int32(base.Ui32((v373^base.I32_rotr(v373, int32(16)))&int32(-16711936))>>(uint(v379)%32))^base.I32_rotr(v373, v379) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v385 = v361 + int32(8)
	goto L90
L89:
	;
	v385 = int32(0)
	goto L90
L90:
	;
	v387 = v385
	goto L85
L91:
	;
	if v398 == int32(0) {
		goto L112
	} else {
		goto L113
	}
L92:
	;
	m.G0 = v410 - int32(-64)
	goto L91
L93:
	;
	if base.Ui32(v318) < base.Ui32(int32(18978080)) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v474 = v318
	goto L92
L95:
	;
	goto L96
L96:
	;
	if base.Ui32(int32(18995680)) <= base.Ui32(v318) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v474 = v318
	goto L92
L98:
	;
	goto L99
L99:
	;
	v419 = F_wc_LockMutex(m, int32(18978048))
	mBase = m.M
	if v419 != 0 {
		v474 = v404
		goto L92
	} else {
		goto L100
	}
L100:
	;
	v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 2))))
	if base.Ui32(int32(10)) < base.Ui32(v420) {
		v468 = v404
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v472 = F_wc_UnLockMutex(m, int32(18978048))
	mBase = m.M
	v474 = v468
	goto L92
L102:
	;
	v423 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 2, 2))))
	if base.Ui32(int32(2)) < base.Ui32(v423) {
		v468 = v404
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v426 = base.AtomicFence(m)
	v428 = F_wc_LockMutex(m, int32(18970800))
	mBase = m.M
	if v428 != 0 {
		v468 = v404
		goto L101
	} else {
		goto L104
	}
L104:
	;
	v429 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 2, 2))))
	v430 = base.AtomicFence(m)
	v437 = v420*int32(656) + int32(18970832) + v429*int32(216)
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 108, 1))))
	if v438 == int32(0) {
		v463 = v404
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v466 = F_wc_UnLockMutex(m, int32(18970800))
	mBase = m.M
	v468 = v463
	goto L101
L106:
	;
	v446 = F_wc_Md5Hash(m, v437+int32(76), int32(32), v410)
	mBase = m.M
	if v446 != 0 {
		v463 = v404
		goto L105
	} else {
		goto L107
	}
L107:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4)))
	v455 = int32(8)
	if v448 == int32(base.Ui32((v449^base.I32_rotr(v449, int32(16)))&int32(-16711936))>>(uint(v455)%32))^base.I32_rotr(v449, v455) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v461 = v437 + int32(8)
	goto L110
L109:
	;
	v461 = int32(0)
	goto L110
L110:
	;
	v463 = v461
	goto L105
L111:
	;
	v491 = int32(56)
	base.MemoryCopy(m, v474+v491, v398+v491, int32(160))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
	if v497 != int32(2) {
		goto L120
	} else {
		goto L121
	}
L112:
	;
	v488 = F___pthread_mutex_unlock(m, int32(18970800))
	mBase = m.M
	goto L117
L113:
	;
	if v474 == int32(0) {
		goto L112
	} else {
		goto L114
	}
L114:
	;
	if v474 != v398 {
		goto L111
	} else {
		goto L115
	}
L115:
	;
	goto L112
L116:
	;
	v679 = int32(1)
	goto L1
L117:
	;
	goto L119
L119:
	;
	goto L116
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 4, 4))) = int32(-1)
	goto L122
L121:
	;
	goto L122
L122:
	;
	if v322 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4)))
	if v502 <= int32(2) {
		goto L126
	} else {
		goto L127
	}
L124:
	;
	goto L125
L125:
	;
	if v92+int32(68) != l2 {
		goto L129
	} else {
		goto L130
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4))) = v502 + int32(1)
	goto L128
L127:
	;
	goto L128
L128:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v512 = base.I32_rem_s(v508+int32(1), int32(3))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v512
	goto L125
L129:
	;
	base.Simd_p_fx727(m, l2, v318)
	v526 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 100, 1))) = uint8(v526)
	goto L131
L130:
	;
	goto L131
L131:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
	if v528 != 0 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 48, 4))) = v528
	goto L134
L133:
	;
	goto L134
L134:
	;
	v533 = F___pthread_mutex_unlock(m, int32(18970800))
	mBase = m.M
	goto L136
L135:
	;
	v535 = int32(0)
	if l7 == v535 {
		v679 = v535
		goto L1
	} else {
		goto L139
	}
L136:
	;
	goto L138
L138:
	;
	goto L135
L139:
	;
	v539 = v92 + int32(158)
	v540 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 156, 2))))
	v541 = int32(0)
	v543 = m.G0
	v545 = v543 + int32(-64)
	m.G0 = v545
	if l5 != int32(1) {
		v668 = v541
		goto L141
	} else {
		goto L142
	}
L140:
	;
	if v668 == int32(0) {
		v679 = v535
		goto L1
	} else {
		goto L168
	}
L141:
	;
	m.G0 = v545 - int32(-64)
	goto L140
L142:
	;
	if v134 == int32(-1) {
		v668 = v541
		goto L141
	} else {
		goto L143
	}
L143:
	;
	if v539|v540 == int32(0) {
		v668 = v541
		goto L141
	} else {
		goto L144
	}
L144:
	;
	if v540 != 0 {
		goto L146
	} else {
		goto L147
	}
L145:
	;
	if v586 != 0 {
		v668 = v541
		goto L141
	} else {
		goto L152
	}
L146:
	;
	v555 = F_wc_Md5Hash(m, v539, v540, v545)
	mBase = m.M
	if v555 != 0 {
		v586 = v555
		v588 = v541
		goto L145
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	if v539 == int32(0) {
		v668 = v541
		goto L141
	} else {
		goto L150
	}
L149:
	;
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4)))
	v562 = int32(8)
	v568 = base.I32_rem_u_s(int32(base.Ui32((v556^base.I32_rotr(v556, int32(16)))&int32(-16711936))>>(uint(v562)%32))^base.I32_rotr(v556, v562), int32(88))
	v586 = v555
	v588 = v568
	goto L145
L150:
	;
	v572 = F_wc_Md5Hash(m, l2, int32(32), v545)
	mBase = m.M
	if v572 != 0 {
		v586 = v572
		v588 = v541
		goto L145
	} else {
		goto L151
	}
L151:
	;
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4)))
	v579 = int32(8)
	v585 = base.I32_rem_u_s(int32(base.Ui32((v573^base.I32_rotr(v573, int32(16)))&int32(-16711936))>>(uint(v579)%32))^base.I32_rotr(v573, v579), int32(88))
	v586 = v572
	v588 = v585
	goto L145
L152:
	;
	v590 = F_wc_LockMutex(m, int32(18978048))
	mBase = m.M
	if v590 != 0 {
		v668 = v541
		goto L141
	} else {
		goto L153
	}
L153:
	;
	v595 = v588*int32(200) + int32(18978080)
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 4)))
	if base.Ui32(v596) <= base.Ui32(int32(23)) {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	v661 = F_wc_UnLockMutex(m, int32(18978048))
	mBase = m.M
	v668 = v659
	goto L141
L155:
	;
	v601 = v595 + v596<<(uint(int32(3))%32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 10, 2))) = uint16(v321)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 8, 2))) = uint16(v134)
	v605 = v601 + int32(8)
	if l2 != 0 {
		goto L158
	} else {
		goto L159
	}
L156:
	;
	v651 = int32(0)
	v653 = v541
	goto L157
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 4))) = v653
	v659 = v651
	goto L154
L158:
	;
	v606 = int32(0)
	v607 = m.G0
	v609 = v607 + int32(-64)
	m.G0 = v609
	v612 = F_wc_Md5Hash(m, l2, int32(32), v609)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4))) = v612
	if v612 == v606 {
		goto L161
	} else {
		goto L162
	}
L159:
	;
	goto L160
L160:
	;
	v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 4, 4)))
	if v638 <= int32(23) {
		goto L165
	} else {
		goto L166
	}
L161:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 0, 4)))
	v623 = int32(8)
	v628 = int32(base.Ui32((v617^base.I32_rotr(v617, int32(16)))&int32(-16711936))>>(uint(v623)%32)) ^ base.I32_rotr(v617, v623)
	goto L163
L162:
	;
	v628 = v606
	goto L163
L163:
	;
	m.G0 = v609 - int32(-64)
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v545)), 0, 4)))
	if v632 != 0 {
		v659 = v606
		goto L154
	} else {
		goto L164
	}
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 4, 4))) = v628
	goto L160
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 4, 4))) = v638 + int32(1)
	goto L167
L166:
	;
	goto L167
L167:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 0, 4)))
	v648 = base.I32_rem_s(v644+int32(1), int32(24))
	v651 = v605
	v653 = v648
	goto L157
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v668
	v679 = v535
	goto L1
}
func F_AddSigner(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int64
	_ = v65
	var v68 int64
	_ = v68
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v95 int32
	_ = v95
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v150 int32
	_ = v150
	v11 = int32(-173)
	if l0 == int32(0) {
		v150 = v11
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v150
L2:
	;
	if l1 == int32(0) {
		v150 = v11
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 79, 1))))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 78, 1))))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 77, 1))))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 1))))
	v21 = l0 + int32(92)
	v24 = F___pthread_mutex_lock(m, v21)
	mBase = m.M
	if v24 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v150 = int32(0)
	goto L1
L5:
	;
	if v25 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v25 = int32(-106)
	goto L8
L7:
	;
	v25 = int32(0)
	goto L8
L8:
	;
	goto L5
L9:
	;
	v38 = base.I32_rem_u_s(v18<<(uint(int32(16))%32)|v19<<(uint(int32(24))%32)|v17<<(uint(int32(8))%32)|v16, int32(11))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v38<<(uint(int32(2))%32))), 0, 4)))
	if v42 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 79, 1))))
	v108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 78, 1))))
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 77, 1))))
	v110 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 1))))
	v114 = F___pthread_mutex_lock(m, v21)
	mBase = m.M
	goto L31
L12:
	;
	v95 = F___pthread_mutex_unlock(m, v21)
	mBase = m.M
	goto L27
L13:
	;
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 76, 8)))
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 8)))
	v49 = v42
	goto L14
L14:
	;
	v57 = int32(92)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v57)), 0, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v57)), 0, 4)))
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 76, 8)))
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 84, 8)))
	if base.I64_extend_i32_u(v59^v62)|(v45^v65)|(v46^v68) != int64(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v76 = F___pthread_mutex_unlock(m, v21)
	mBase = m.M
	goto L21
L16:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 120, 4)))
	if v73 != 0 {
		v49 = v73
		goto L14
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	goto L12
L20:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	F_FreeSigner(m, l1, v78)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L24
	} else {
		goto L25
	}
L21:
	;
	goto L23
L23:
	;
	goto L20
L24:
	;
	return int32(0)
L25:
	;
	goto L4
L26:
	;
	goto L11
L27:
	;
	goto L29
L29:
	;
	goto L26
L30:
	;
	if v114 != 0 {
		v150 = int32(-106)
		goto L1
	} else {
		goto L34
	}
L31:
	;
	goto L33
L33:
	;
	goto L30
L34:
	;
	v126 = base.I32_rem_u_s(v109<<(uint(int32(16))%32)|v110<<(uint(int32(24))%32)|v108<<(uint(int32(8))%32)|v107, int32(11))
	v129 = l0 + v126<<(uint(int32(2))%32)
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4))) = v130
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4))) = l1
	v135 = F___pthread_mutex_unlock(m, v21)
	mBase = m.M
	goto L36
L35:
	;
	goto L4
L36:
	;
	goto L38
L38:
	;
	goto L35
}
func F_AlertTypeToString(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	if base.Ui32(l0) <= base.Ui32(int32(120)) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(2))%32)+int32(18521424))), 0, 4)))
		v10 = v9
	} else {
		v10 = int32(0)
	}
	return v10
}
func F_aligned_alloc(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	if base.Ui32(l0) <= base.Ui32(int32(16)) {
		v5 = F_dlmalloc(m, l1)
		v8 = m.ExcPending
		if v8 != 0 {
			return int32(0)
		} else {
			return v5
		}
	} else {
		v10 = F_internal_memalign(m, l0, l1)
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			return v10
		}
	}
}
func F_array_append_string_unique(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v7 == int32(0) {
		v49 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(v49) < base.Ui32(l1+int32(28)) {
		goto L15
	} else {
		goto L16
	}
L2:
	;
	v11 = l1
	v13 = v7
	goto L3
L3:
	;
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	if v17 == int32(0) {
		v40 = v16
		v41 = v17
		goto L6
	} else {
		goto L7
	}
L4:
	;
	v49 = v46
	goto L1
L5:
	;
	if v41-v40 == int32(0) {
		v49 = v11
		goto L1
	} else {
		goto L13
	}
L6:
	;
	goto L5
L7:
	;
	if v16 != v17 {
		v40 = v16
		v41 = v17
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v21 = int32(1)
	v25 = v13 + v21
	v26 = l0 + v21
	goto L9
L9:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v30 == int32(0) {
		v40 = v29
		v41 = v30
		goto L6
	} else {
		goto L11
	}
L10:
	;
	v40 = v29
	v41 = v30
	goto L6
L11:
	;
	v33 = int32(1)
	if v29 == v30 {
		v25 = v25 + v33
		v26 = v26 + v33
		goto L9
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v46 = v11 + int32(4)
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v47 != 0 {
		v11 = v46
		v13 = v47
		goto L3
	} else {
		goto L14
	}
L14:
	;
	goto L4
L15:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4)))
	if v53 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	return
L18:
	;
	v55 = v49
	v56 = v53
	goto L21
L19:
	;
	v65 = v49
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = l0
	goto L17
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4))) = v56
	v60 = v55 + int32(4)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(8))), 0, 4)))
	if v63 != 0 {
		v55 = v60
		v56 = v63
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v65 = v60
	goto L20
L23:
	;
	goto L22
}
