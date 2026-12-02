package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___pthread_cond_timedwait(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int64
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v123 int32
	_ = v123
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v184 int32
	_ = v184
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int64
	_ = v264
	var v265 int64
	_ = v265
	var v266 int64
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v278 int64
	_ = v278
	var v280 int32
	_ = v280
	var v281 int64
	_ = v281
	var v293 int64
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int64
	_ = v339
	var v340 int64
	_ = v340
	var v341 int64
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v353 int64
	_ = v353
	var v355 int32
	_ = v355
	var v356 int64
	_ = v356
	var v368 int64
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v401 int32
	_ = v401
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v457 int32
	_ = v457
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v473 int32
	_ = v473
	var v492 int32
	_ = v492
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v540 int32
	_ = v540
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v577 int32
	_ = v577
	var v590 int32
	_ = v590
	var v594 int32
	_ = v594
	var v598 int32
	_ = v598
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v620 int32
	_ = v620
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v655 int32
	_ = v655
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v686 int32
	_ = v686
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v712 int32
	_ = v712
	var v716 int32
	_ = v716
	var v728 int32
	_ = v728
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v742 int32
	_ = v742
	var v747 int32
	_ = v747
	var v760 int32
	_ = v760
	var v764 int32
	_ = v764
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v787 int32
	_ = v787
	var v799 int32
	_ = v799
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v820 int32
	_ = v820
	var v828 int32
	_ = v828
	var v835 int32
	_ = v835
	var v840 int32
	_ = v840
	var v843 int32
	_ = v843
	var v854 int32
	_ = v854
	v4 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(24))), 0, 4))) = v4
	v21 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(16))), 0, 8))) = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 8))) = v21
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v26&int32(15) == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(32)
	return v854
L2:
	;
	if l2 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v31 = m.G1
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(4))), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v35 == v36&int32(2147483647) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v854 = int32(63)
	goto L1
L5:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v47 != 0 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(v43) <= base.Ui32(int32(999999999)) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v854 = int32(28)
	goto L1
L8:
	;
	v215 = F___pthread_mutex_unlock(m, l1)
	mBase = m.M
	v216 = int32(2)
	v218 = v13 + int32(4)
	goto L61
L9:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	goto L12
L10:
	;
	goto L11
L11:
	;
	v67 = int32(32)
	v68 = l0 + v67
	v72 = base.AtomicRmwCmpxchg32(m, l0, v67, int32(0), int32(1))
	if v72 != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v65 = base.AtomicRmwCmpxchg32(m, l0, int32(12), v61, v61+int32(1))
	if v61 != v65 {
		goto L12
	} else {
		goto L14
	}
L13:
	;
	v210 = v50
	v212 = l0 + int32(8)
	goto L8
L14:
	;
	goto L13
L15:
	;
	v76 = base.AtomicRmwCmpxchg32(m, v68, int32(0), int32(1), int32(2))
	goto L18
L16:
	;
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = int32(2)
	v167 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v167
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v13 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v169
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v174 == v167 {
		goto L53
	} else {
		goto L54
	}
L18:
	;
	v88 = int32(2)
	v94 = int32(-100)
	goto L24
L19:
	;
	goto L17
L20:
	;
	v151 = int32(0)
	v154 = base.AtomicRmwCmpxchg32(m, v68, v151, v151, int32(2))
	if v154 != 0 {
		goto L18
	} else {
		goto L51
	}
L21:
	;
	goto L20
L22:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v88 == v123 {
		goto L41
	} else {
		goto L42
	}
L24:
	;
	goto L27
L25:
	;
	goto L37
L27:
	;
	goto L28
L28:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v96 != v88 {
		goto L21
	} else {
		goto L30
	}
L30:
	;
	v98 = base.AtomicFence(m)
	goto L32
L32:
	;
	goto L33
L33:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v100 != v88 {
		goto L21
	} else {
		goto L35
	}
L35:
	;
	v102 = base.AtomicFence(m)
	v104 = v94 + int32(2)
	if v104 != 0 {
		v94 = v104
		goto L24
	} else {
		goto L36
	}
L36:
	;
	goto L25
L37:
	;
	goto L22
L41:
	;
	goto L44
L42:
	;
	goto L43
L43:
	;
	goto L21
L44:
	;
	v130 = F___wasilibc_futex_wait_wasix(m, v68, v88, int64(-1))
	mBase = m.M
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	if v131 == v88 {
		goto L44
	} else {
		goto L46
	}
L45:
	;
	goto L43
L46:
	;
	goto L45
L51:
	;
	goto L19
L52:
	;
	v184 = v13 + int32(20)
	goto L56
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v13 + int32(8)
	goto L52
L54:
	;
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4))) = v13 + int32(8)
	goto L52
L56:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 4)))
	v196 = int32(0)
	v198 = base.AtomicRmwCmpxchg32(m, v68, v196, v195, v196)
	if v195 != v198 {
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v200 = int32(2)
	if v195 != v200 {
		v210 = v200
		v212 = v184
		goto L8
	} else {
		goto L59
	}
L58:
	;
	goto L57
L59:
	;
	F___wasilibc_futex_wake_wasix(m, v68, int32(1))
	mBase = m.M
	v210 = v200
	v212 = v184
	goto L8
L60:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	if v233 == int32(1) {
		goto L67
	} else {
		goto L68
	}
L61:
	;
	v222 = m.G1
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222+int32(4))), 0, 4)))
	if v218 != 0 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	goto L60
L64:
	;
	v226 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 36, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = v226
	goto L66
L65:
	;
	goto L66
L66:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 36, 1))) = uint8(v216)
	goto L63
L67:
	;
	v236 = int32(1)
	goto L71
L68:
	;
	goto L69
L69:
	;
	v254 = m.G0
	v256 = v254 - int32(16)
	m.G0 = v256
	if l2 != 0 {
		goto L79
	} else {
		goto L80
	}
L70:
	;
	goto L69
L71:
	;
	v241 = m.G1
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241+int32(4))), 0, 4)))
	goto L75
L73:
	;
	goto L70
L75:
	;
	goto L76
L76:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 36, 1))) = uint8(v236)
	goto L73
L77:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	if v311 != v210 {
		v391 = v305
		goto L96
	} else {
		goto L97
	}
L78:
	;
	m.G0 = v256 + int32(16)
	goto L77
L79:
	;
	v259 = int32(28)
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(int32(999999999)) < base.Ui32(v260) {
		v305 = v259
		goto L78
	} else {
		goto L82
	}
L80:
	;
	v293 = int64(-1)
	goto L81
L81:
	;
	v294 = F___wasilibc_futex_wait_wasix(m, v212, v210, v293)
	mBase = m.M
	v295 = int32(0) - v294
	if v294&int32(-17) == int32(-27) {
		goto L90
	} else {
		goto L91
	}
L82:
	;
	v263 = F___clock_gettime(m, v25, v256)
	mBase = m.M
	if v263 != 0 {
		v305 = v259
		goto L78
	} else {
		goto L83
	}
L83:
	;
	v264 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v265 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 8)))
	v266 = v264 - v265
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 8))) = v266
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 8, 4)))
	v270 = v268 - v269
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 8, 4))) = v270
	if v270 < int32(0) {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v275 = v270 + int32(1000000000)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 8, 4))) = v275
	v278 = v266 - int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 0, 8))) = v278
	v280 = v275
	v281 = v278
	goto L86
L85:
	;
	v280 = v270
	v281 = v266
	goto L86
L86:
	;
	if v281 < int64(0) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v305 = int32(73)
	goto L78
L88:
	;
	goto L89
L89:
	;
	v293 = base.I64_extend_i32_s(v280) + v281*int64(1000000000)
	goto L81
L90:
	;
	v301 = v295
	goto L92
L91:
	;
	v301 = int32(0)
	goto L92
L92:
	;
	if v294 != int32(-73) {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	v304 = v301
	goto L95
L94:
	;
	v304 = v295
	goto L95
L95:
	;
	v305 = v304
	goto L78
L96:
	;
	if v391 != int32(27) {
		goto L124
	} else {
		goto L125
	}
L97:
	;
	v316 = v305
	goto L98
L98:
	;
	if v316 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	v391 = v380
	goto L96
L100:
	;
	v326 = base.B2i32(v316 != int32(27))
	goto L102
L101:
	;
	v326 = int32(0)
	goto L102
L102:
	;
	if v326 != 0 {
		v391 = v316
		goto L96
	} else {
		goto L103
	}
L103:
	;
	v329 = m.G0
	v331 = v329 - int32(16)
	m.G0 = v331
	if l2 != 0 {
		goto L106
	} else {
		goto L107
	}
L104:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 4)))
	if v386 == v210 {
		v316 = v380
		goto L98
	} else {
		goto L123
	}
L105:
	;
	m.G0 = v331 + int32(16)
	goto L104
L106:
	;
	v334 = int32(28)
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	if base.Ui32(int32(999999999)) < base.Ui32(v335) {
		v380 = v334
		goto L105
	} else {
		goto L109
	}
L107:
	;
	v368 = int64(-1)
	goto L108
L108:
	;
	v369 = F___wasilibc_futex_wait_wasix(m, v212, v210, v368)
	mBase = m.M
	v370 = int32(0) - v369
	if v369&int32(-17) == int32(-27) {
		goto L117
	} else {
		goto L118
	}
L109:
	;
	v338 = F___clock_gettime(m, v25, v331)
	mBase = m.M
	if v338 != 0 {
		v380 = v334
		goto L105
	} else {
		goto L110
	}
L110:
	;
	v339 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v340 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 8)))
	v341 = v339 - v340
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 8))) = v341
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 8, 4)))
	v345 = v343 - v344
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 8, 4))) = v345
	if v345 < int32(0) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v350 = v345 + int32(1000000000)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 8, 4))) = v350
	v353 = v341 - int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 0, 8))) = v353
	v355 = v350
	v356 = v353
	goto L113
L112:
	;
	v355 = v345
	v356 = v341
	goto L113
L113:
	;
	if v356 < int64(0) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v380 = int32(73)
	goto L105
L115:
	;
	goto L116
L116:
	;
	v368 = base.I64_extend_i32_s(v355) + v356*int64(1000000000)
	goto L108
L117:
	;
	v376 = v370
	goto L119
L118:
	;
	v376 = int32(0)
	goto L119
L119:
	;
	if v369 != int32(-73) {
		goto L120
	} else {
		goto L121
	}
L120:
	;
	v379 = v376
	goto L122
L121:
	;
	v379 = v370
	goto L122
L122:
	;
	v380 = v379
	goto L105
L123:
	;
	goto L99
L124:
	;
	v401 = v391
	goto L126
L125:
	;
	v401 = int32(0)
	goto L126
L126:
	;
	if v47 != 0 {
		goto L130
	} else {
		goto L131
	}
L127:
	;
	if base.Ui32(v835) <= base.Ui32(int32(2)) {
		goto L276
	} else {
		goto L277
	}
L128:
	;
	v803 = F___pthread_mutex_lock(m, l1)
	mBase = m.M
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	if base.Ui32(v804) <= base.Ui32(int32(2)) {
		goto L265
	} else {
		goto L266
	}
L129:
	;
	F___wasilibc_futex_wake_wasix(m, v781, int32(1))
	mBase = m.M
	v799 = v787
	goto L128
L130:
	;
	if v401 == int32(11) {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	goto L132
L132:
	;
	v430 = int32(0)
	v433 = base.AtomicRmwCmpxchg32(m, v13, int32(16), v430, int32(2))
	if v433 == v430 {
		goto L143
	} else {
		goto L144
	}
L133:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v406 == v210 {
		goto L136
	} else {
		goto L137
	}
L134:
	;
	v409 = v401
	goto L135
L135:
	;
	v411 = l0 + int32(12)
	goto L139
L136:
	;
	v408 = int32(11)
	goto L138
L137:
	;
	v408 = int32(0)
	goto L138
L138:
	;
	v409 = v408
	goto L135
L139:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4)))
	v426 = base.AtomicRmwCmpxchg32(m, v411, int32(0), v422, v422-int32(1))
	if v422 != v426 {
		goto L139
	} else {
		goto L141
	}
L140:
	;
	if v422 != int32(-2147483647) {
		v799 = v409
		goto L128
	} else {
		goto L142
	}
L141:
	;
	goto L140
L142:
	;
	v781 = v411
	v787 = v409
	goto L129
L143:
	;
	v436 = int32(32)
	v437 = l0 + v436
	v441 = base.AtomicRmwCmpxchg32(m, l0, v436, int32(0), int32(1))
	if v441 != 0 {
		goto L146
	} else {
		goto L147
	}
L144:
	;
	goto L145
L145:
	;
	v602 = base.AtomicRmwCmpxchg32(m, v13, int32(20), int32(0), int32(1))
	if v602 != 0 {
		goto L204
	} else {
		goto L205
	}
L146:
	;
	v445 = base.AtomicRmwCmpxchg32(m, v437, int32(0), int32(1), int32(2))
	goto L149
L147:
	;
	goto L148
L148:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v534 == v13+int32(8) {
		goto L184
	} else {
		goto L185
	}
L149:
	;
	v457 = int32(2)
	v463 = int32(-100)
	goto L155
L150:
	;
	goto L148
L151:
	;
	v520 = int32(0)
	v523 = base.AtomicRmwCmpxchg32(m, v437, v520, v520, int32(2))
	if v523 != 0 {
		goto L149
	} else {
		goto L182
	}
L152:
	;
	goto L151
L153:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	if v457 == v492 {
		goto L172
	} else {
		goto L173
	}
L155:
	;
	goto L158
L156:
	;
	goto L168
L158:
	;
	goto L159
L159:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	if v465 != v457 {
		goto L152
	} else {
		goto L161
	}
L161:
	;
	v467 = base.AtomicFence(m)
	goto L163
L163:
	;
	goto L164
L164:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	if v469 != v457 {
		goto L152
	} else {
		goto L166
	}
L166:
	;
	v471 = base.AtomicFence(m)
	v473 = v463 + int32(2)
	if v473 != 0 {
		v463 = v473
		goto L155
	} else {
		goto L167
	}
L167:
	;
	goto L156
L168:
	;
	goto L153
L172:
	;
	goto L175
L173:
	;
	goto L174
L174:
	;
	goto L152
L175:
	;
	v499 = F___wasilibc_futex_wait_wasix(m, v437, v457, int64(-1))
	mBase = m.M
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	if v500 == v457 {
		goto L175
	} else {
		goto L177
	}
L176:
	;
	goto L174
L177:
	;
	goto L176
L182:
	;
	goto L150
L183:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v546 == v13+int32(8) {
		goto L189
	} else {
		goto L190
	}
L184:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v538
	goto L183
L185:
	;
	goto L186
L186:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	if v540 == int32(0) {
		goto L183
	} else {
		goto L187
	}
L187:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 4, 4))) = v543
	goto L183
L188:
	;
	goto L193
L189:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v550
	goto L188
L190:
	;
	goto L191
L191:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v552 == int32(0) {
		goto L188
	} else {
		goto L192
	}
L192:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 0, 4))) = v555
	goto L188
L193:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 4)))
	v569 = int32(0)
	v571 = base.AtomicRmwCmpxchg32(m, v437, v569, v568, v569)
	if v568 != v571 {
		goto L193
	} else {
		goto L195
	}
L194:
	;
	if v568 == int32(2) {
		goto L196
	} else {
		goto L197
	}
L195:
	;
	goto L194
L196:
	;
	F___wasilibc_futex_wake_wasix(m, v437, int32(1))
	mBase = m.M
	goto L198
L197:
	;
	goto L198
L198:
	;
	v577 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
	if v577 == int32(0) {
		v799 = v401
		goto L128
	} else {
		goto L199
	}
L199:
	;
	goto L200
L200:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 4)))
	v594 = base.AtomicRmwCmpxchg32(m, v577, int32(0), v590, v590-int32(1))
	if v590 != v594 {
		goto L200
	} else {
		goto L202
	}
L201:
	;
	if v590 != int32(1) {
		v799 = v401
		goto L128
	} else {
		goto L203
	}
L202:
	;
	goto L201
L203:
	;
	v598 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
	v781 = v598
	v787 = v401
	goto L129
L204:
	;
	v603 = int32(20)
	v604 = v13 + v603
	v608 = base.AtomicRmwCmpxchg32(m, v13, v603, int32(1), int32(2))
	goto L207
L205:
	;
	goto L206
L206:
	;
	v697 = F___pthread_mutex_lock(m, l1)
	mBase = m.M
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v698 != 0 {
		goto L241
	} else {
		goto L242
	}
L207:
	;
	v620 = int32(2)
	v626 = int32(-100)
	goto L213
L208:
	;
	goto L206
L209:
	;
	v686 = base.AtomicRmwCmpxchg32(m, v13, int32(20), int32(0), int32(2))
	if v686 != 0 {
		goto L207
	} else {
		goto L240
	}
L210:
	;
	goto L209
L211:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4)))
	if v620 == v655 {
		goto L230
	} else {
		goto L231
	}
L213:
	;
	goto L216
L214:
	;
	goto L226
L216:
	;
	goto L217
L217:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4)))
	if v628 != v620 {
		goto L210
	} else {
		goto L219
	}
L219:
	;
	v630 = base.AtomicFence(m)
	goto L221
L221:
	;
	goto L222
L222:
	;
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4)))
	if v632 != v620 {
		goto L210
	} else {
		goto L224
	}
L224:
	;
	v634 = base.AtomicFence(m)
	v636 = v626 + int32(2)
	if v636 != 0 {
		v626 = v636
		goto L213
	} else {
		goto L225
	}
L225:
	;
	goto L214
L226:
	;
	goto L211
L230:
	;
	goto L233
L231:
	;
	goto L232
L232:
	;
	goto L210
L233:
	;
	v662 = F___wasilibc_futex_wait_wasix(m, v604, v620, int64(-1))
	mBase = m.M
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 0, 4)))
	if v663 == v620 {
		goto L233
	} else {
		goto L235
	}
L234:
	;
	goto L232
L235:
	;
	goto L234
L240:
	;
	goto L208
L241:
	;
	if v697 != 0 {
		goto L247
	} else {
		goto L248
	}
L242:
	;
	v699 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v699&int32(8) != 0 {
		goto L241
	} else {
		goto L243
	}
L243:
	;
	goto L244
L244:
	;
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v716 = base.AtomicRmwCmpxchg32(m, l1, int32(8), v712, v712+int32(1))
	if v712 != v716 {
		goto L244
	} else {
		goto L246
	}
L245:
	;
	goto L241
L246:
	;
	goto L245
L247:
	;
	v728 = v697
	goto L249
L248:
	;
	v728 = v401
	goto L249
L249:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	if v729 != 0 {
		goto L251
	} else {
		goto L252
	}
L250:
	;
	if v728 != int32(11) {
		goto L261
	} else {
		goto L262
	}
L251:
	;
	v730 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if int32(0) < v730 {
		goto L254
	} else {
		goto L255
	}
L252:
	;
	goto L253
L253:
	;
	v747 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v747&int32(8) != 0 {
		goto L250
	} else {
		goto L257
	}
L254:
	;
	v736 = base.AtomicRmwCmpxchg32(m, l1, int32(4), v730, v730|int32(-2147483648))
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4)))
	v738 = v737
	goto L256
L255:
	;
	v738 = v729
	goto L256
L256:
	;
	v739 = base.AtomicFence(m)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 12, 4))) = int32(0)
	v742 = base.AtomicFence(m)
	F___wasilibc_futex_wake_wasix(m, v738+int32(12), int32(1))
	mBase = m.M
	goto L250
L257:
	;
	goto L258
L258:
	;
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v764 = base.AtomicRmwCmpxchg32(m, l1, int32(8), v760, v760-int32(1))
	if v760 != v764 {
		goto L258
	} else {
		goto L260
	}
L259:
	;
	goto L250
L260:
	;
	goto L259
L261:
	;
	v779 = v728
	goto L263
L262:
	;
	v779 = int32(0)
	goto L263
L263:
	;
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
	v828 = v779
	v835 = v780
	goto L127
L264:
	;
	if v803 != 0 {
		goto L271
	} else {
		goto L272
	}
L265:
	;
	v809 = m.G1
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v809+int32(4))), 0, 4)))
	goto L269
L266:
	;
	goto L267
L267:
	;
	goto L264
L269:
	;
	goto L270
L270:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v812)), 36, 1))) = uint8(v804)
	goto L267
L271:
	;
	v820 = v803
	goto L273
L272:
	;
	v820 = v799
	goto L273
L273:
	;
	if v820 != int32(11) {
		v854 = v820
		goto L1
	} else {
		goto L274
	}
L274:
	;
	v828 = int32(11)
	v835 = int32(1)
	goto L127
L275:
	;
	v854 = v828
	goto L1
L276:
	;
	v840 = m.G1
	v843 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840+int32(4))), 0, 4)))
	goto L280
L277:
	;
	goto L278
L278:
	;
	goto L275
L280:
	;
	goto L281
L281:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v843)), 36, 1))) = uint8(v835)
	goto L278
}
func F___pthread_key_create(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(4))), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4)))
	if v10 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 4))) = int32(18888816)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v15 = int32(18889328)
	v18 = F___pthread_rwlock_trywrlock(m, v15)
	mBase = m.M
	if v18 != int32(10) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if l1 != 0 {
		goto L29
	} else {
		goto L30
	}
L5:
	;
	goto L4
L6:
	;
	v23 = int32(-100)
	goto L7
L7:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889328, 0, 4)))
	if v25 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v38 = F___pthread_rwlock_trywrlock(m, v15)
	mBase = m.M
	if v38 != int32(10) {
		goto L5
	} else {
		goto L15
	}
L9:
	;
	goto L8
L10:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889328, 4, 4)))
	if v28 != 0 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v29 = base.AtomicFence(m)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889328, 0, 4)))
	if v30 == int32(0) {
		goto L9
	} else {
		goto L12
	}
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889328, 4, 4)))
	if v33 != 0 {
		goto L9
	} else {
		goto L13
	}
L13:
	;
	v34 = base.AtomicFence(m)
	v36 = v23 + int32(2)
	if v36 != 0 {
		v23 = v36
		goto L7
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	goto L16
L16:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889328, 0, 4)))
	if v44 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L5
L18:
	;
	v78 = F___pthread_rwlock_trywrlock(m, v15)
	mBase = m.M
	if v78 == int32(10) {
		goto L16
	} else {
		goto L28
	}
L19:
	;
	goto L20
L20:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889328, 4, 4)))
	v54 = base.AtomicRmwCmpxchg32(m, v15, int32(4), v50, v50+int32(1))
	if v50 != v54 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	v57 = v44 | int32(-2147483648)
	v59 = base.AtomicRmwCmpxchg32(m, v15, int32(0), v44, v57)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889328, 8, 4)))
	v61 = F___timedwait(m, v15, v57)
	mBase = m.M
	goto L23
L22:
	;
	goto L21
L23:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889328, 4, 4)))
	v69 = base.AtomicRmwCmpxchg32(m, v15, int32(4), v65, v65-int32(1))
	if v65 != v69 {
		goto L23
	} else {
		goto L25
	}
L24:
	;
	if v61 == int32(0) {
		goto L18
	} else {
		goto L26
	}
L25:
	;
	goto L24
L26:
	;
	if v61 != int32(27) {
		goto L5
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	goto L17
L29:
	;
	v85 = l1
	goto L31
L30:
	;
	v85 = int32(94)
	goto L31
L31:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889360, 0, 4)))
	v89 = v87
	goto L33
L32:
	;
	v113 = int32(18889328)
	goto L40
L33:
	;
	v94 = v89 << (uint(int32(2)) % 32)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 18889376, 4)))
	if v95 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v112 = int32(6)
	goto L32
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94+int32(18889376))), 0, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889360, 0, 4))) = v89
	v112 = int32(0)
	goto L32
L36:
	;
	goto L37
L37:
	;
	v108 = (v89 + int32(1)) & int32(127)
	if v108 != v87 {
		v89 = v108
		goto L33
	} else {
		goto L38
	}
L38:
	;
	goto L34
L39:
	;
	return v112
L40:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889328, 4, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889328, 0, 4)))
	v125 = int32(1)
	v129 = v124 & int32(2147483647)
	if v129 != v125 {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	if v136 != 0 {
		goto L49
	} else {
		goto L50
	}
L42:
	;
	v132 = v124 - v125
	goto L44
L43:
	;
	v132 = int32(0)
	goto L44
L44:
	;
	if v129 != int32(2147483647) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v136 = v132
	goto L47
L46:
	;
	v136 = int32(0)
	goto L47
L47:
	;
	v138 = base.AtomicRmwCmpxchg32(m, v113, int32(0), v124, v136)
	if v138 != v124 {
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
	v140 = int32(0)
	if base.B2i32(v123 == v140)&base.B2i32(v140 <= v124) != 0 {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	F___wasilibc_futex_wake_wasix(m, v113, v129)
	mBase = m.M
	goto L49
}
func F___pthread_once(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966400, 0, 4)))
	if v5 == int32(2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = base.AtomicFence(m)
	return
L2:
	;
	goto L3
L3:
	;
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	goto L4
L4:
	;
	v17 = int32(0)
	v20 = base.AtomicRmwCmpxchg32(m, int32(18966400), v17, v17, int32(1))
	switch v20 {
	case 0:
		goto L10
	case 1:
		goto L8
	case 2:
		goto L9
	case 3:
		goto L7
	default:
		goto L4
	}
L5:
	;
	return
L6:
	;
	goto L5
L7:
	;
	v71 = int32(18966400)
	v73 = int32(3)
	v79 = int32(-100)
	goto L21
L8:
	;
	v70 = base.AtomicRmwCmpxchg32(m, int32(18966400), int32(0), int32(1), int32(3))
	goto L7
L9:
	;
	m.G0 = v11 + int32(16)
	goto L6
L10:
	;
	v21 = int32(4)
	v22 = v11 + v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = int32(18966400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = int32(499)
	v27 = m.G1
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v21)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 64, 4))) = v22
	m.T0[int32(668)].(func(*base.Module))(m)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return
L12:
	;
	v37 = m.G1
	v38 = int32(4)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+v38)), 0, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+v38)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 64, 4))) = v43
	goto L13
L13:
	;
	v48 = int32(18966400)
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966400, 0, 4)))
	v53 = base.AtomicRmwCmpxchg32(m, v48, int32(0), v49, int32(2))
	if v49 != v53 {
		goto L13
	} else {
		goto L15
	}
L14:
	;
	if v49 != int32(3) {
		goto L9
	} else {
		goto L16
	}
L15:
	;
	goto L14
L16:
	;
	F___wasilibc_futex_wake_wasix(m, int32(18966400), int32(2147483647))
	mBase = m.M
	goto L9
L17:
	;
	goto L4
L18:
	;
	goto L17
L19:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966400, 0, 4)))
	if v73 == v108 {
		goto L38
	} else {
		goto L39
	}
L21:
	;
	goto L24
L22:
	;
	goto L34
L24:
	;
	goto L25
L25:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966400, 0, 4)))
	if v81 != v73 {
		goto L18
	} else {
		goto L27
	}
L27:
	;
	v83 = base.AtomicFence(m)
	goto L29
L29:
	;
	goto L30
L30:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966400, 0, 4)))
	if v85 != v73 {
		goto L18
	} else {
		goto L32
	}
L32:
	;
	v87 = base.AtomicFence(m)
	v89 = v79 + int32(2)
	if v89 != 0 {
		v79 = v89
		goto L21
	} else {
		goto L33
	}
L33:
	;
	goto L22
L34:
	;
	goto L19
L38:
	;
	goto L41
L39:
	;
	goto L40
L40:
	;
	goto L18
L41:
	;
	v115 = F___wasilibc_futex_wait_wasix(m, v71, v73, int64(-1))
	mBase = m.M
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18966400, 0, 4)))
	if v116 == v73 {
		goto L41
	} else {
		goto L43
	}
L42:
	;
	goto L40
L43:
	;
	goto L42
}
func F___pthread_rwlock_unlock(m *base.Module, l0 int32) {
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
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	for {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v13 = int32(1)
		v17 = v12 & int32(2147483647)
		if v17 != v13 {
			v20 = v12 - v13
		} else {
			v20 = int32(0)
		}
		if v17 != int32(2147483647) {
			v24 = v20
		} else {
			v24 = int32(0)
		}
		v26 = base.AtomicRmwCmpxchg32(m, l0, int32(0), v12, v24)
		if v26 != v12 {
			continue
		} else {
			break
		}
		break
	}
	if v24 != 0 {
	} else {
		v28 = int32(0)
		if base.B2i32(v11 == v28)&base.B2i32(v28 <= v12) != 0 {
		} else {
			F___wasilibc_futex_wake_wasix(m, l0, v17)
			mBase = m.M
		}
	}
	return
}
func F_pthread_attr_init(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v29 int64
	_ = v29
	var v33 int64
	_ = v33
	var v37 int64
	_ = v37
	var v41 int64
	_ = v41
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	v11 = int32(16)
	v12 = v9 + v11
	v13 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v13
	v15 = int32(24)
	v16 = v9 + v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = v13
	v19 = int32(32)
	v20 = v9 + v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8))) = v13
	v24 = v9 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8))) = v13
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v29
	v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(8))), 0, 8))) = v33
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v11)), 0, 8))) = v37
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v15)), 0, 8))) = v41
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v19)), 0, 4))) = v45
	v47 = int32(18889888)
	v50 = F___pthread_rwlock_tryrdlock(m, v47)
	mBase = m.M
	if v50 != int32(10) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126564, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v119
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18126568, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v122
	v124 = int32(18889888)
	goto L27
L2:
	;
	goto L1
L3:
	;
	v55 = int32(-100)
	goto L4
L4:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 0, 4)))
	if v57 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v70 = F___pthread_rwlock_tryrdlock(m, v47)
	mBase = m.M
	if v70 != int32(10) {
		goto L2
	} else {
		goto L12
	}
L6:
	;
	goto L5
L7:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 4, 4)))
	if v60 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v61 = base.AtomicFence(m)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 0, 4)))
	if v62 == int32(0) {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 4, 4)))
	if v65 != 0 {
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v66 = base.AtomicFence(m)
	v68 = v55 + int32(2)
	if v68 != 0 {
		v55 = v68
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
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 0, 4)))
	v77 = int32(2147483647)
	if v76&v77 != v77 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L2
L15:
	;
	v112 = F___pthread_rwlock_tryrdlock(m, v47)
	mBase = m.M
	if v112 == int32(10) {
		goto L13
	} else {
		goto L25
	}
L16:
	;
	goto L17
L17:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 4, 4)))
	v88 = base.AtomicRmwCmpxchg32(m, v47, int32(4), v84, v84+int32(1))
	if v84 != v88 {
		goto L17
	} else {
		goto L19
	}
L18:
	;
	v90 = int32(-1)
	v92 = base.AtomicRmwCmpxchg32(m, v47, int32(0), v76, v90)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 8, 4)))
	v95 = F___timedwait(m, v47, v90)
	mBase = m.M
	goto L20
L19:
	;
	goto L18
L20:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 4, 4)))
	v103 = base.AtomicRmwCmpxchg32(m, v47, int32(4), v99, v99-int32(1))
	if v99 != v103 {
		goto L20
	} else {
		goto L22
	}
L21:
	;
	if v95 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L22:
	;
	goto L21
L23:
	;
	if v95 != int32(27) {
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
	m.G0 = v9 + int32(48)
	return
L27:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 4, 4)))
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18889888, 0, 4)))
	v136 = int32(1)
	v140 = v135 & int32(2147483647)
	if v140 != v136 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	if v147 != 0 {
		goto L36
	} else {
		goto L37
	}
L29:
	;
	v143 = v135 - v136
	goto L31
L30:
	;
	v143 = int32(0)
	goto L31
L31:
	;
	if v140 != int32(2147483647) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v147 = v143
	goto L34
L33:
	;
	v147 = int32(0)
	goto L34
L34:
	;
	v149 = base.AtomicRmwCmpxchg32(m, v124, int32(0), v135, v147)
	if v149 != v135 {
		goto L27
	} else {
		goto L35
	}
L35:
	;
	goto L28
L36:
	;
	goto L26
L37:
	;
	v151 = int32(0)
	if base.B2i32(v134 == v151)&base.B2i32(v151 <= v135) != 0 {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	F___wasilibc_futex_wake_wasix(m, v124, v140)
	mBase = m.M
	goto L36
}
