package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_BuildTls13Message(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v207, v207__h uint64
	_, _ = v207, v207__h
	var v209, v209__h uint64
	_, _ = v209, v209__h
	var v210, v210__h uint64
	_, _ = v210, v210__h
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v227 int64
	_ = v227
	var v228 int64
	_ = v228
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v330 int32
	_ = v330
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v375 int32
	_ = v375
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v438 int32
	_ = v438
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v453 int32
	_ = v453
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v470, v470__h uint64
	_, _ = v470, v470__h
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v484 int32
	_ = v484
	var v487 int64
	_ = v487
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v501 int32
	_ = v501
	var v506 int32
	_ = v506
	var v509 int64
	_ = v509
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v536 int32
	_ = v536
	var v540 int32
	_ = v540
	var v546 int32
	_ = v546
	var v552 int32
	_ = v552
	var v558 int32
	_ = v558
	var v559, v559__h uint64
	_, _ = v559, v559__h
	var v562 int32
	_ = v562
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v576 int32
	_ = v576
	var v584 int32
	_ = v584
	var v588 int32
	_ = v588
	var v595 int32
	_ = v595
	var v600 int32
	_ = v600
	var v607 int32
	_ = v607
	var v612 int32
	_ = v612
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v631 int32
	_ = v631
	var v637 int32
	_ = v637
	var v638 int32
	_ = v638
	var v644 int32
	_ = v644
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v659 int32
	_ = v659
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v670 int32
	_ = v670
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v687 int32
	_ = v687
	var v688 int64
	_ = v688
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v703 int64
	_ = v703
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v730 int32
	_ = v730
	var v731 int32
	_ = v731
	var v740 int32
	_ = v740
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v752 int32
	_ = v752
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v771 int32
	_ = v771
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v776 int32
	_ = v776
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v795 int32
	_ = v795
	var v797 int32
	_ = v797
	var v801 int32
	_ = v801
	var v802 int32
	_ = v802
	var v808 int32
	_ = v808
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v823 int32
	_ = v823
	var v828 int32
	_ = v828
	var v839 int32
	_ = v839
	var v849 int32
	_ = v849
	var v856 int32
	_ = v856
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v873 int32
	_ = v873
	var v880 int32
	_ = v880
	var v903 int32
	_ = v903
	var v905 int32
	_ = v905
	var v907 int32
	_ = v907
	var v911 int32
	_ = v911
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v926 int32
	_ = v926
	var v934 int32
	_ = v934
	var v944 int32
	_ = v944
	var v953 int32
	_ = v953
	v6 = l5
	v10 = int32(0)
	v15, v15__h = 0x0, 0x0
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 833, 1))) = uint8(v10)
	if l7 != 0 {
		goto L12
	} else {
		goto L13
	}
L1:
	;
	m.G0 = v20 + int32(32)
	return v953
L2:
	;
	v944 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 833, 1))) = uint8(v944)
	v953 = v934
	goto L1
L3:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v905) {
		goto L215
	} else {
		goto L216
	}
L4:
	;
	v903 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 833, 1))) = uint8(v903)
	v953 = v36
	goto L1
L5:
	;
	v849 = base.AtomicFence(m)
	if v58&int32(3) == int32(0) {
		v905 = v79
		v907 = v58
		goto L3
	} else {
		goto L205
	}
L6:
	;
	v750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	v751 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
	v752 = base.AtomicFence(m)
	if v750&int32(3) == int32(0) {
		v801 = v750
		v802 = v751
		goto L180
	} else {
		goto L181
	}
L7:
	;
	v349 = v40 - v77
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
	switch v351 - int32(7) {
	case 0:
		goto L74
	default:
		v839 = int32(-314)
		goto L5
	case 2:
		goto L73
	}
L8:
	;
	v330 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))) = uint8(v330)
	goto L7
L9:
	;
	v291 = v274
	v294 = v277
	goto L69
L10:
	;
	v274 = v141
	v277 = v98
	goto L9
L11:
	;
	v265 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
	v953 = l4 + v265 + int32(6)
	goto L1
L12:
	;
	if l1|l3 == int32(0) {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v28 = int32(-173)
	if l1 == int32(0) {
		v953 = v28
		goto L1
	} else {
		goto L16
	}
L15:
	;
	v953 = int32(-173)
	goto L1
L16:
	;
	if l3 == int32(0) {
		v953 = v28
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
	v36 = l4 + v33 + int32(6)
	if base.Ui32(l2) < base.Ui32(v36) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v953 = int32(-132)
	goto L1
L19:
	;
	goto L20
L20:
	;
	v40 = v36 - int32(5)
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v41&int32(64) == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v46 = int32(23)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v46)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))) = uint8(v40)
	v51 = int32(base.Ui32(v40) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))) = uint8(v51)
	v53 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))) = uint8(v53)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))) = uint8(v48)
	goto L23
L22:
	;
	goto L23
L23:
	;
	v58 = l1 + int32(5)
	if l3 == v58 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v64 = l4 + int32(5)
	v65 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 833, 1))) = uint8(v65)
	if l6 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	if l4 == int32(0) {
		goto L24
	} else {
		goto L26
	}
L26:
	;
	base.MemoryCopy(m, v58, l3, l4)
	goto L24
L27:
	;
	v68 = F_HashOutput(m, l0, l1, v64, int32(0))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	goto L29
L29:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v64)), 0, 1))) = uint8(v6)
	v75 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 833, 1))) = uint8(v75)
	v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
	v79 = v40 & int32(65535)
	if base.Ui32(v79) < base.Ui32(v77) {
		goto L33
	} else {
		goto L34
	}
L30:
	;
	return int32(0)
L31:
	;
	if v68 != 0 {
		v934 = v68
		goto L2
	} else {
		goto L32
	}
L32:
	;
	goto L29
L33:
	;
	v839 = int32(-132)
	goto L5
L34:
	;
	goto L35
L35:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))))
	switch v83 {
	case 0:
		goto L37
	case 1:
		goto L7
	case 2:
		v740 = int32(0)
		goto L6
	default:
		goto L36
	}
L36:
	;
	v263 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))) = uint8(v263)
	goto L4
L37:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	if v84 != 0 {
		v90 = v84
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v91 = int32(12)
	v92 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
	if base.Ui32(v92) <= base.Ui32(v91) {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	v86 = F_wolfSSL_Malloc(m, int32(12))
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L30
	} else {
		goto L40
	}
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4))) = v86
	if v86 != 0 {
		v90 = v86
		goto L38
	} else {
		goto L41
	}
L41:
	;
	v839 = int32(-125)
	goto L5
L42:
	;
	v95 = v91
	goto L44
L43:
	;
	v95 = v92
	goto L44
L44:
	;
	v97 = v95 - int32(8)
	v98 = v90 + v97
	v99 = int32(0)
	v101 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v101&int32(64) != 0 {
		v113 = v99
		v114 = v99
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v117 = l0 + int32(748)
	v118 = int32(16)
	v121 = int32(-16711936)
	v123 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4))) = int32(base.Ui32((v113^base.I32_rotr(v113, v118))&v121)>>(uint(v123)%32)) ^ base.I32_rotr(v113, v123)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = int32(base.Ui32((v114^base.I32_rotr(v114, v118))&v121)>>(uint(v123)%32)) ^ base.I32_rotr(v114, v123)
	if v97 != 0 {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
	v106 = v104 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v106
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
	if v106 != 0 {
		v113 = v104
		v114 = v108
		goto L45
	} else {
		goto L47
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v108 + int32(1)
	v113 = int32(-1)
	v114 = v108
	goto L45
L48:
	;
	base.MemoryCopy(m, v90, v117, v97)
	goto L50
L49:
	;
	goto L50
L50:
	;
	v141 = v97 + v117
	if (v141|v98)&int32(3) == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4))) = v147 ^ v148
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 4))) = v151 ^ v152
	goto L8
L52:
	;
	goto L53
L53:
	;
	if (v98^v141)&int32(3) == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v162 = v117 + v95
	v164 = v141 + int32(4)
	if base.Ui32(v164) < base.Ui32(v162) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L56
L56:
	;
	if base.B2i32(base.Ui32(v141) < base.Ui32(v90+v95))&base.B2i32(base.Ui32(v98) < base.Ui32(v117+v95)) == int32(0) {
		goto L66
	} else {
		goto L67
	}
L57:
	;
	v166 = v162
	goto L59
L58:
	;
	v166 = v164
	goto L59
L59:
	;
	v167 = v141 ^ int32(-1) + v166
	if base.Ui32(v167) < base.Ui32(int32(76)) {
		goto L10
	} else {
		goto L60
	}
L60:
	;
	v173 = v167&int32(-4) + int32(4)
	if base.B2i32(base.Ui32(v98) < base.Ui32(v141+v173))&base.B2i32(base.Ui32(v141) < base.Ui32(v173+v98)) != 0 {
		goto L10
	} else {
		goto L61
	}
L61:
	;
	v179 = int32(2)
	v182 = int32(base.Ui32(v167)>>(uint(v179)%32)) + int32(1)
	v184 = v182 & int32(2147483644)
	v186 = v184 << (uint(v179) % 32)
	v195 = v98
	v197 = v141
	v200 = v184
	goto L62
L62:
	;
	v206 = int32(0)
	base.Simd_p_fx40(m, v195, v197)
	v213 = int32(16)
	v218 = v200 - int32(4)
	if v218 != 0 {
		v195 = v195 + v213
		v197 = v197 + v213
		v200 = v218
		goto L62
	} else {
		goto L64
	}
L63:
	;
	if v184 == v182 {
		goto L8
	} else {
		goto L65
	}
L64:
	;
	goto L63
L65:
	;
	v274 = v141 + v186
	v277 = v98 + v186
	goto L9
L66:
	;
	v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 8)))
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 8))) = v227 ^ v228
	goto L8
L67:
	;
	goto L68
L68:
	;
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))))
	v232 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 1))))
	v233 = v231 ^ v232
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 1))) = uint8(v233)
	v235 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1, 1))))
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 1, 1))))
	v237 = v235 ^ v236
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 1, 1))) = uint8(v237)
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 2, 1))))
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 2, 1))))
	v241 = v239 ^ v240
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 2, 1))) = uint8(v241)
	v243 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 3, 1))))
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 3, 1))))
	v245 = v243 ^ v244
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 3, 1))) = uint8(v245)
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 1))))
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 1))))
	v249 = v247 ^ v248
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 4, 1))) = uint8(v249)
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 5, 1))))
	v252 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 5, 1))))
	v253 = v251 ^ v252
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 5, 1))) = uint8(v253)
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 6, 1))))
	v256 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 6, 1))))
	v257 = v255 ^ v256
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 6, 1))) = uint8(v257)
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 7, 1))))
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 7, 1))))
	v261 = v259 ^ v260
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 7, 1))) = uint8(v261)
	goto L8
L69:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 4))) = v304 ^ v305
	v308 = int32(4)
	v311 = v291 + v308
	if base.Ui32(v311) < base.Ui32(v162) {
		v291 = v311
		v294 = v294 + v308
		goto L69
	} else {
		goto L71
	}
L70:
	;
	goto L8
L71:
	;
	goto L70
L72:
	;
	v731 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))) = uint8(v731)
	v740 = v730
	goto L6
L73:
	;
	v469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	v470, v470__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v20, int32(16), v470, v470__h)
	v473 = int32(0)
	base.Simd_p_v128_store(m, v20, v473, v15, v15__h)
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v479 = int32(-173)
	if v475 == v473 {
		v492 = v479
		goto L116
	} else {
		goto L117
	}
L74:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	v356 = int32(12)
	v358 = int32(-173)
	if v354 == int32(0) {
		v384 = v358
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if v384 != 0 {
		v730 = v384
		goto L72
	} else {
		goto L87
	}
L76:
	;
	goto L75
L77:
	;
	if v355 == int32(0) {
		v384 = v358
		goto L76
	} else {
		goto L78
	}
L78:
	;
	goto L79
L79:
	;
	goto L80
L80:
	;
	goto L81
L81:
	;
	base.MemoryCopy(m, v354+int32(248), v355, v356)
	goto L83
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 288, 4))) = v356
	v375 = int32(0)
	goto L85
L85:
	;
	goto L86
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 284, 4))) = v375
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 280, 4))) = int32(0)
	v384 = v375
	goto L76
L87:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	v387 = v349 & int32(65535)
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 204, 4)))
	v389 = int32(12)
	v394 = int32(-173)
	if v385 == int32(0) {
		v467 = v394
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v730 = v467
	goto L72
L89:
	;
	goto L88
L90:
	;
	if v387 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	if v58 == int32(0) {
		v467 = v394
		goto L89
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	if v388 == int32(0) {
		v467 = v394
		goto L89
	} else {
		goto L96
	}
L94:
	;
	if v58 == int32(0) {
		v467 = v394
		goto L89
	} else {
		goto L95
	}
L95:
	;
	goto L93
L96:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 288, 4)))
	if v389 != v403 {
		v467 = v394
		goto L89
	} else {
		goto L97
	}
L97:
	;
	goto L98
L98:
	;
	goto L100
L100:
	;
	if l1 == int32(0) {
		v467 = v394
		goto L89
	} else {
		goto L101
	}
L101:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 280, 4)))
	v411 = v409 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 280, 4))) = v411
	if v411 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 284, 4)))
	v417 = v415 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 284, 4))) = v417
	if v417 == int32(0) {
		v467 = int32(-260)
		goto L89
	} else {
		goto L105
	}
L103:
	;
	goto L104
L104:
	;
	v425 = v385 + int32(248)
	goto L106
L105:
	;
	goto L104
L106:
	;
	base.MemoryCopy(m, v388, v425, v389)
	goto L108
L108:
	;
	v427 = F_wc_AesGcmEncrypt(m, v385, v58, v58, v387, v425, v389, v387+v58, v77, l1, int32(5))
	mBase = m.M
	if v427 != 0 {
		v467 = v427
		goto L89
	} else {
		goto L109
	}
L109:
	;
	v428 = int32(0)
	goto L110
L110:
	;
	v438 = v389
	goto L111
L111:
	;
	v445 = v385 + int32(247) + v438
	v446 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))))
	v448 = v446 + int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 1))) = uint8(v448)
	if v448&int32(255) == v448 {
		v467 = v428
		goto L89
	} else {
		goto L113
	}
L112:
	;
	v467 = v428
	goto L89
L113:
	;
	v453 = int32(1)
	if v453 < v438 {
		v438 = v438 - v453
		goto L111
	} else {
		goto L114
	}
L114:
	;
	goto L112
L115:
	;
	if v492 != 0 {
		v730 = v492
		goto L72
	} else {
		goto L119
	}
L116:
	;
	goto L115
L117:
	;
	if v469 == int32(0) {
		v492 = v479
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v484 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 64, 4))) = v484
	v487 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 8)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 60, 4))) = v488
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 52, 8))) = v487
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 48, 4))) = v473
	v492 = v484
	goto L116
L119:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v496 = F_wc_Chacha_Process(m, v494, v20, v20, int32(32))
	mBase = m.M
	if v496 != 0 {
		v730 = v496
		goto L72
	} else {
		goto L120
	}
L120:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v501 = int32(-173)
	if v497 == int32(0) {
		v514 = v501
		goto L122
	} else {
		goto L123
	}
L121:
	;
	if v514 != 0 {
		v730 = v514
		goto L72
	} else {
		goto L125
	}
L122:
	;
	goto L121
L123:
	;
	if v469 == int32(0) {
		v514 = v501
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v506 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 64, 4))) = v506
	v509 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 0, 8)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v469)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 60, 4))) = v510
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 52, 8))) = v509
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 48, 4))) = int32(1)
	v514 = v506
	goto L122
L125:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v518 = v349 & int32(65535)
	v519 = F_wc_Chacha_Process(m, v516, v58, v58, v518)
	mBase = m.M
	if v519 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v520 = base.AtomicFence(m)
	base.Simd_p_v128_store(m, v20, int32(16), v15, v15__h)
	base.Simd_p_v128_store(m, v20, int32(0), v15, v15__h)
	v525 = base.AtomicFence(m)
	v730 = v519
	goto L72
L127:
	;
	goto L128
L128:
	;
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
	v529 = int32(-173)
	if v20 == int32(0) {
		v584 = v529
		goto L130
	} else {
		goto L131
	}
L129:
	;
	v588 = base.AtomicFence(m)
	if v20&int32(3) == int32(0) {
		v637 = v20
		v638 = int32(32)
		goto L136
	} else {
		goto L137
	}
L130:
	;
	goto L129
L131:
	;
	if v526 == int32(0) {
		v584 = v529
		goto L130
	} else {
		goto L132
	}
L132:
	;
	goto L133
L133:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 4))) = v536 & int32(67108863)
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 4, 4))) = int32(base.Ui32(v540)>>(uint(int32(2))%32)) & int32(67108611)
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 6, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 8, 4))) = int32(base.Ui32(v546)>>(uint(int32(4))%32)) & int32(67092735)
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 9, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 12, 4))) = int32(base.Ui32(v552)>>(uint(int32(6))%32)) & int32(66076671)
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v559, v559__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v526, int32(20), v559, v559__h)
	v562 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 36, 4))) = v562
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 16, 4))) = int32(base.Ui32(v558)>>(uint(int32(8))%32)) & int32(1048575)
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 40, 4))) = v570
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 44, 4))) = v572
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 48, 4))) = v574
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 76, 1))) = uint8(v562)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 56, 4))) = v562
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 52, 4))) = v576
	v584 = v562
	goto L130
L134:
	;
	if v584 != 0 {
		v730 = v584
		goto L72
	} else {
		goto L160
	}
L135:
	;
	goto L134
L136:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v638) {
		goto L151
	} else {
		goto L152
	}
L137:
	;
	goto L138
L138:
	;
	v595 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))) = uint8(v595)
	v600 = v20 + int32(1)
	if v600&int32(3) == v595 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v637 = v600
	v638 = int32(31)
	goto L136
L140:
	;
	goto L141
L141:
	;
	goto L142
L142:
	;
	v607 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 1, 1))) = uint8(v607)
	v612 = v20 + int32(2)
	if v612&int32(3) == v607 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v637 = v612
	v638 = int32(30)
	goto L136
L144:
	;
	goto L145
L145:
	;
	goto L146
L146:
	;
	v619 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 2, 1))) = uint8(v619)
	v621 = int32(3)
	v624 = v20 + v621
	if v624&v621 == v619 {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v637 = v624
	v638 = int32(29)
	goto L136
L148:
	;
	goto L149
L149:
	;
	goto L150
L150:
	;
	v631 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 1))) = uint8(v631)
	v637 = v20 + int32(4)
	v638 = int32(28)
	goto L136
L151:
	;
	v644 = v638 & int32(-4)
	if v644 != 0 {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	v650 = v637
	v651 = v638
	goto L153
L153:
	;
	if v651 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L154:
	;
	base.MemoryFill(m, v637, int32(0), v644)
	goto L156
L155:
	;
	goto L156
L156:
	;
	v650 = v637 + v644
	v651 = v638 & int32(3)
	goto L153
L157:
	;
	v659 = base.AtomicFence(m)
	goto L135
L158:
	;
	if v651 == int32(0) {
		goto L157
	} else {
		goto L159
	}
L159:
	;
	base.MemoryFill(m, v650, int32(0), v651)
	goto L157
L160:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
	v665 = int32(5)
	v666 = v518 + v58
	v670 = m.G0
	v672 = v670 - int32(16)
	m.G0 = v672
	v674 = int32(-173)
	if v664 == int32(0) {
		v724 = v674
		goto L162
	} else {
		goto L163
	}
L161:
	;
	v730 = v724
	goto L72
L162:
	;
	m.G0 = v672 + int32(16)
	goto L161
L163:
	;
	if v58 == int32(0) {
		v724 = v674
		goto L162
	} else {
		goto L164
	}
L164:
	;
	if v666 == int32(0) {
		v724 = v674
		goto L162
	} else {
		goto L165
	}
L165:
	;
	goto L166
L166:
	;
	goto L168
L167:
	;
	v700 = F_wc_Poly1305Update(m, v664, v58, v518)
	mBase = m.M
	if v700 != 0 {
		v724 = v700
		goto L162
	} else {
		goto L173
	}
L168:
	;
	if l1 == int32(0) {
		v724 = v674
		goto L162
	} else {
		goto L169
	}
L169:
	;
	v687 = F_wc_Poly1305Update(m, v664, l1, v665)
	mBase = m.M
	if v687 != 0 {
		v724 = v687
		goto L162
	} else {
		goto L170
	}
L170:
	;
	v688 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 7, 8))) = v688
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 8))) = v688
	goto L171
L171:
	;
	v698 = F_wc_Poly1305Update(m, v664, v672, int32(11))
	mBase = m.M
	if v698 != 0 {
		v724 = v698
		goto L162
	} else {
		goto L172
	}
L172:
	;
	goto L167
L173:
	;
	if v518 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L174:
	;
	v715 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 12, 4))) = v715
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 8, 4))) = v518
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 4, 4))) = v715
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 4))) = v665
	v722 = F_wc_Poly1305Update(m, v664, v672, int32(16))
	mBase = m.M
	if v722 != 0 {
		v724 = v722
		goto L162
	} else {
		goto L178
	}
L175:
	;
	v703 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 7, 8))) = v703
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v672)), 0, 8))) = v703
	v707 = int32(0)
	v710 = (v707 - v518) & int32(15)
	if v710 == v707 {
		goto L174
	} else {
		goto L176
	}
L176:
	;
	v713 = F_wc_Poly1305Update(m, v664, v672, v710)
	mBase = m.M
	if v713 != 0 {
		v724 = v713
		goto L162
	} else {
		goto L177
	}
L177:
	;
	goto L174
L178:
	;
	v723 = F_wc_Poly1305Final(m, v664, v666)
	mBase = m.M
	v724 = v723
	goto L162
L179:
	;
	v828 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 1))) = uint8(v828)
	if v740 == v828 {
		goto L4
	} else {
		goto L204
	}
L180:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v802) {
		goto L195
	} else {
		goto L196
	}
L181:
	;
	if v751 == int32(0) {
		goto L179
	} else {
		goto L182
	}
L182:
	;
	v759 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 0, 1))) = uint8(v759)
	v761 = int32(1)
	v762 = v751 - v761
	v764 = v750 + v761
	if v764&int32(3) == v759 {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v801 = v764
	v802 = v762
	goto L180
L184:
	;
	goto L185
L185:
	;
	if v762 == int32(0) {
		goto L179
	} else {
		goto L186
	}
L186:
	;
	v771 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 1, 1))) = uint8(v771)
	v773 = int32(2)
	v774 = v751 - v773
	v776 = v750 + v773
	if v776&int32(3) == v771 {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v801 = v776
	v802 = v774
	goto L180
L188:
	;
	goto L189
L189:
	;
	if v774 == int32(0) {
		goto L179
	} else {
		goto L190
	}
L190:
	;
	v783 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 2, 1))) = uint8(v783)
	v785 = int32(3)
	v786 = v751 - v785
	v788 = v750 + v785
	if v788&v785 == v783 {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v801 = v788
	v802 = v786
	goto L180
L192:
	;
	goto L193
L193:
	;
	if v786 == int32(0) {
		goto L179
	} else {
		goto L194
	}
L194:
	;
	v795 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v750)), 3, 1))) = uint8(v795)
	v797 = int32(4)
	v801 = v750 + v797
	v802 = v751 - v797
	goto L180
L195:
	;
	v808 = v802 & int32(-4)
	if v808 != 0 {
		goto L198
	} else {
		goto L199
	}
L196:
	;
	v814 = v801
	v815 = v802
	goto L197
L197:
	;
	if v815 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L198:
	;
	base.MemoryFill(m, v801, int32(0), v808)
	goto L200
L199:
	;
	goto L200
L200:
	;
	v814 = v801 + v808
	v815 = v802 & int32(3)
	goto L197
L201:
	;
	v823 = base.AtomicFence(m)
	goto L179
L202:
	;
	if v815 == int32(0) {
		goto L201
	} else {
		goto L203
	}
L203:
	;
	base.MemoryFill(m, v814, int32(0), v815)
	goto L201
L204:
	;
	v839 = v740
	goto L5
L205:
	;
	if v79 == int32(0) {
		v934 = v839
		goto L2
	} else {
		goto L206
	}
L206:
	;
	v856 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))) = uint8(v856)
	v859 = v79 - int32(1)
	v861 = l1 + int32(6)
	if v861&int32(3) == v856 {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v905 = v859
	v907 = v861
	goto L3
L208:
	;
	goto L209
L209:
	;
	if v859 == int32(0) {
		v934 = v839
		goto L2
	} else {
		goto L210
	}
L210:
	;
	v868 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 6, 1))) = uint8(v868)
	v871 = v79 - int32(2)
	v873 = l1 + int32(7)
	if v873&int32(3) == v868 {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v905 = v871
	v907 = v873
	goto L3
L212:
	;
	goto L213
L213:
	;
	if v871 == int32(0) {
		v934 = v839
		goto L2
	} else {
		goto L214
	}
L214:
	;
	v880 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))) = uint8(v880)
	v905 = v79 - int32(3)
	v907 = l1 + int32(8)
	goto L3
L215:
	;
	v911 = v905 & int32(-4)
	if v911 != 0 {
		goto L218
	} else {
		goto L219
	}
L216:
	;
	v918 = v905
	v919 = v907
	goto L217
L217:
	;
	if v918 == int32(0) {
		goto L221
	} else {
		goto L222
	}
L218:
	;
	base.MemoryFill(m, v907, int32(0), v911)
	goto L220
L219:
	;
	goto L220
L220:
	;
	v918 = v905 & int32(3)
	v919 = v911 + v907
	goto L217
L221:
	;
	v926 = base.AtomicFence(m)
	v934 = v839
	goto L2
L222:
	;
	if v918 == int32(0) {
		goto L221
	} else {
		goto L223
	}
L223:
	;
	base.MemoryFill(m, v919, int32(0), v918)
	goto L221
}
func F_DoTls13ClientHello(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124, v124__h uint64
	_, _ = v124, v124__h
	var v130, v130__h uint64
	_, _ = v130, v130__h
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304 int32
	_ = v304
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
	var v313 int32
	_ = v313
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v374 int32
	_ = v374
	var v376 int32
	_ = v376
	var v382 int32
	_ = v382
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	v5 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v5)
	if base.Ui32(l3) < base.Ui32(int32(35)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v404
L2:
	;
	v404 = int32(-328)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v21 = l1 + v20
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 2))) = uint16(v22)
	if base.Ui32(v22&int32(255)) < base.Ui32(int32(3)) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v404 = int32(-326)
	goto L1
L6:
	;
	goto L7
L7:
	;
	v30 = int32(base.Ui32(v22) >> (uint(int32(8)) % 32))
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v31&int32(64) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v376&int32(16384) == int32(0) {
		goto L144
	} else {
		goto L145
	}
L9:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v371)
	v374 = v371
	goto L8
L10:
	;
	v37 = v22 & int32(255)
	if v37 != int32(3) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = int32(0)
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(34))), 0, 1))))
	v55 = v53 + int32(35)
	if base.Ui32(l3) < base.Ui32(v55) {
		goto L22
	} else {
		goto L23
	}
L13:
	;
	if v37 != int32(3) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	if base.Ui32(v30) <= base.Ui32(int32(3)) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v404 = int32(-326)
	goto L1
L16:
	;
	v371 = int32(3)
	goto L9
L17:
	;
	goto L18
L18:
	;
	if base.Ui32(v30) <= base.Ui32(int32(2)) {
		v371 = v30
		goto L9
	} else {
		goto L19
	}
L19:
	;
	goto L12
L20:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v123 = int32(0)
	base.Simd_p_fx378(m, v21, v120)
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(34))), 0, 1))))
	if base.Ui32(int32(32)) < base.Ui32(v135) {
		goto L37
	} else {
		goto L38
	}
L21:
	;
	if v95 < int32(0) {
		v404 = v95
		goto L1
	} else {
		goto L36
	}
L22:
	;
	v404 = int32(-328)
	goto L1
L23:
	;
	v58 = v53 + int32(37)
	if base.Ui32(l3) < base.Ui32(v58) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v60 = v55 + v21
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(1))), 0, 1))))
	v68 = v61<<(uint(int32(8))%32) | v66 + v58
	if base.Ui32(l3) <= base.Ui32(v68) {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68+v21)), 0, 1))))
	v72 = v68 + v71
	v74 = v72 + int32(1)
	if base.Ui32(l3) < base.Ui32(v74) {
		goto L22
	} else {
		goto L26
	}
L26:
	;
	if base.Ui32(l3) <= base.Ui32(v74) {
		v374 = v30
		goto L8
	} else {
		goto L27
	}
L27:
	;
	v78 = v72 + int32(3)
	if base.Ui32(l3) < base.Ui32(v78) {
		goto L22
	} else {
		goto L28
	}
L28:
	;
	v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74+v21)), 0, 2))))
	v82 = int32(8)
	v88 = (v81<<(uint(v82)%32) | int32(base.Ui32(v81)>>(uint(v82)%32))) & int32(65535)
	if v88 != l3-v78 {
		goto L22
	} else {
		goto L29
	}
L29:
	;
	v95 = F_TLSX_ParseVersion(m, l0, v78+v21, v88, int32(1), v13+int32(12))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	return int32(0)
L31:
	;
	if v95 != 0 {
		goto L21
	} else {
		goto L32
	}
L32:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v99 == int32(0) {
		v374 = v30
		goto L8
	} else {
		goto L33
	}
L33:
	;
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 10, 2))) = uint16(v102)
	v105 = v13 + int32(10)
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 1))))
	v107 = int32(3)
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 1, 1))))
	goto L34
L34:
	;
	if base.B2i32(v106 == v107)&base.B2i32(base.Ui32(v107) < base.Ui32(v109)) == int32(0) {
		v374 = v30
		goto L8
	} else {
		goto L35
	}
L35:
	;
	goto L20
L36:
	;
	goto L20
L37:
	;
	v404 = int32(-425)
	goto L1
L38:
	;
	goto L39
L39:
	;
	v140 = v20 + int32(35)
	v141 = v140 + v135
	if base.Ui32(l3) < base.Ui32(v141) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v404 = int32(-328)
	goto L1
L41:
	;
	goto L42
L42:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 100, 1))) = uint8(v135)
	if v135 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v155 != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	if v135 == int32(0) {
		goto L43
	} else {
		goto L45
	}
L45:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 4)))
	base.MemoryCopy(m, v150+int32(68), l1+v140, v135)
	goto L43
L46:
	;
	F_wolfSSL_Free(m, v155)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L30
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v159 = F_wolfSSL_Malloc(m, int32(350))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L30
	} else {
		goto L50
	}
L49:
	;
	goto L48
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v159
	if v159 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v404 = int32(-125)
	goto L1
L52:
	;
	goto L53
L53:
	;
	if base.Ui32(l3) < base.Ui32(v135+int32(37)) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v404 = int32(-328)
	goto L1
L55:
	;
	goto L56
L56:
	;
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v141)), 0, 2))))
	v171 = int32(8)
	v175 = v170<<(uint(v171)%32) | int32(base.Ui32(v170)>>(uint(v171)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 2))) = uint16(v175)
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v178 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 2))))
	if v178&int32(1) != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v404 = int32(-425)
	goto L1
L58:
	;
	goto L59
L59:
	;
	if base.Ui32(int32(300)) < base.Ui32(v178) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v404 = int32(-328)
	goto L1
L61:
	;
	goto L62
L62:
	;
	if base.Ui32(l3) < base.Ui32(v141-v20+v178+int32(3)) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v404 = int32(-328)
	goto L1
L64:
	;
	goto L65
L65:
	;
	v192 = v141 + int32(2)
	if v178 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	base.MemoryCopy(m, v177+int32(4), l1+v192, v178)
	goto L68
L67:
	;
	goto L68
L68:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v198 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 2, 2))) = uint16(v198)
	v200 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 2))))
	v201 = v192 + v200
	v203 = v201 + int32(1)
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v201)), 0, 1))))
	if base.Ui32(l3) < base.Ui32(v203-v20+v206) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v404 = int32(-328)
	goto L1
L70:
	;
	goto L71
L71:
	;
	if v206 != int32(1) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v404 = int32(-425)
	goto L1
L73:
	;
	goto L74
L74:
	;
	v214 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v203)), 0, 1))))
	if v214 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v404 = int32(-425)
	goto L1
L76:
	;
	goto L77
L77:
	;
	v217 = v201 + int32(2)
	v218 = v217 - v20
	if l3 == v218 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v404 = int32(-328)
	goto L1
L79:
	;
	goto L80
L80:
	;
	if base.Ui32(l3) < base.Ui32(v218+int32(2)) {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v404 = int32(-328)
	goto L1
L82:
	;
	goto L83
L83:
	;
	v227 = v201 + int32(4)
	v230 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v217)), 0, 2))))
	v231 = int32(8)
	v235 = v230<<(uint(v231)%32) | int32(base.Ui32(v230)>>(uint(v231)%32))
	v237 = v235 & int32(65535)
	if base.Ui32(l3) < base.Ui32(v227-v20+v237) {
		v404 = int32(-328)
		goto L1
	} else {
		goto L84
	}
L84:
	;
	v241 = F_TLSX_PopulateExtensions(m, l0, int32(1))
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L30
	} else {
		goto L85
	}
L85:
	;
	if v241 != 0 {
		v404 = v241
		goto L1
	} else {
		goto L86
	}
L86:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v248 = F_TLSX_Parse(m, l0, l1+v227, v235&int32(65535), int32(1), v247)
	mBase = m.M
	v249 = m.ExcPending
	if v249 != 0 {
		goto L30
	} else {
		goto L87
	}
L87:
	;
	if v248 != 0 {
		v404 = v248
		goto L1
	} else {
		goto L88
	}
L88:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v250&int32(-262157) | int32(262148)
	v256 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4508, 2))))
	if v256 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v257 = int32(-421)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v258 != 0 {
		goto L93
	} else {
		goto L94
	}
L90:
	;
	goto L91
L91:
	;
	v282 = F_HashInput(m, l0, v21, l3)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L30
	} else {
		goto L106
	}
L92:
	;
	if v270 == int32(0) {
		v404 = v257
		goto L1
	} else {
		goto L102
	}
L93:
	;
	v260 = v258
	goto L96
L94:
	;
	goto L95
L95:
	;
	v270 = int32(0)
	goto L92
L96:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 0, 4)))
	if int32(51) == v262 {
		goto L98
	} else {
		goto L99
	}
L97:
	;
	goto L95
L98:
	;
	v270 = v260
	goto L92
L99:
	;
	goto L100
L100:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 16, 4)))
	if v264 != 0 {
		v260 = v264
		goto L96
	} else {
		goto L101
	}
L101:
	;
	goto L97
L102:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 4, 4)))
	if v273 == int32(0) {
		v404 = v257
		goto L1
	} else {
		goto L103
	}
L103:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 36, 4)))
	if v276 != 0 {
		v404 = v257
		goto L1
	} else {
		goto L104
	}
L104:
	;
	v277 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 2))))
	v278 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4508, 2))))
	if v277 != v278 {
		v404 = v257
		goto L1
	} else {
		goto L105
	}
L105:
	;
	goto L91
L106:
	;
	if v282 != 0 {
		v404 = v282
		goto L1
	} else {
		goto L107
	}
L107:
	;
	v284 = int32(-310)
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4496, 4)))
	if v285 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	if v297 == int32(0) {
		v404 = v284
		goto L1
	} else {
		goto L118
	}
L109:
	;
	v287 = v285
	goto L112
L110:
	;
	goto L111
L111:
	;
	v297 = int32(0)
	goto L108
L112:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	if int32(51) == v289 {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	goto L111
L114:
	;
	v297 = v287
	goto L108
L115:
	;
	goto L116
L116:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 16, 4)))
	if v291 != 0 {
		v287 = v291
		goto L112
	} else {
		goto L117
	}
L117:
	;
	goto L113
L118:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v301 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 2, 2))))
	if v301 == int32(0) {
		v404 = v284
		goto L1
	} else {
		goto L119
	}
L119:
	;
	v304 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v304)
	v306 = F_CertSetupCbWrapper(m, l0)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L30
	} else {
		goto L120
	}
L120:
	;
	if v306 != 0 {
		v404 = v306
		goto L1
	} else {
		goto L121
	}
L121:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v309 = F_MatchSuite(m, l0, v308)
	mBase = m.M
	v310 = m.ExcPending
	if v310 != 0 {
		goto L30
	} else {
		goto L122
	}
L122:
	;
	if v309 < int32(0) {
		v404 = v309
		goto L1
	} else {
		goto L123
	}
L123:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 490, 4)))
	if v313&int32(6) == int32(4) {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v318 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 819, 1))))
	if v318 != v319 {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	goto L126
L126:
	;
	v327 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v327)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v227 + v237
	v331 = int32(12)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))) = uint8(v331)
	v333 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
	if v333 != int32(19) {
		goto L131
	} else {
		goto L132
	}
L127:
	;
	v404 = int32(-425)
	goto L1
L128:
	;
	goto L129
L129:
	;
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
	v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 820, 1))))
	if v323 != v324 {
		v404 = int32(-425)
		goto L1
	} else {
		goto L130
	}
L130:
	;
	goto L126
L131:
	;
	v404 = int32(-501)
	goto L1
L132:
	;
	goto L133
L133:
	;
	v339 = int32(-173)
	if l0 == int32(0) {
		v369 = v339
		goto L135
	} else {
		goto L136
	}
L134:
	;
	v404 = v369
	goto L1
L135:
	;
	goto L134
L136:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v342 == int32(0) {
		v369 = v339
		goto L135
	} else {
		goto L137
	}
L137:
	;
	v347 = int32(0)
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	if v355 == int32(5) {
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v358 = int32(7)
	goto L140
L139:
	;
	v358 = v347
	goto L140
L140:
	;
	if v355 == int32(4) {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v361 = int32(6)
	goto L143
L142:
	;
	v361 = v358
	goto L143
L143:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v368 = F_wc_Tls13_HKDF_Extract_ex(m, v342+int32(117), v347, v347, v342+int32(165), v347, v361, v364, v367)
	mBase = m.M
	v369 = v368
	goto L135
L144:
	;
	v404 = int32(-326)
	goto L1
L145:
	;
	goto L146
L146:
	;
	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 829, 1))))
	if v376&int32(4194304) == int32(0) {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v374)
	v398 = F_HashInput(m, l0, v21, l3)
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L30
	} else {
		goto L153
	}
L148:
	;
	if base.Ui32(v382&int32(255)) <= base.Ui32(v374) {
		goto L147
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	if base.Ui32(v382&int32(255)) < base.Ui32(v374) {
		v404 = int32(-326)
		goto L1
	} else {
		goto L152
	}
L151:
	;
	v404 = int32(-326)
	goto L1
L152:
	;
	goto L147
L153:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))) = uint8(v396)
	if v398 != 0 {
		v404 = v398
		goto L1
	} else {
		goto L154
	}
L154:
	;
	v401 = F_DoClientHello(m, l0, l1, l2, l3)
	mBase = m.M
	v402 = m.ExcPending
	if v402 != 0 {
		goto L30
	} else {
		goto L155
	}
L155:
	;
	v404 = v401
	goto L1
}
func F_SendTls13CertificateVerify(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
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
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v143 int64
	_ = v143
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170, v170__h uint64
	_, _ = v170, v170__h
	var v174, v174__h uint64
	_, _ = v174, v174__h
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190, v190__h uint64
	_, _ = v190, v190__h
	var v194, v194__h uint64
	_, _ = v194, v194__h
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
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
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	v2 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(48)
	m.G0 = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v2)
	v13 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v13)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8))) = int64(0)
	v17, v17__h = 0x0, 0x0
	v18 = int32(8)
	base.Simd_p_v128_store(m, v9, v18, v17, v17__h)
	base.Simd_p_v128_store(m, v9, int32(24), v17, v17__h)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v23&int32(12) != v18 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v28 = int32(1228)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v28
	v31 = F_CheckAvailableSize(m, l0, v28)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v539 = v2
	goto L3
L3:
	;
	m.G0 = v9 + int32(48)
	return v539
L4:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
	if v529 != 0 {
		goto L162
	} else {
		goto L163
	}
L5:
	;
	return int32(0)
L6:
	;
	if v31 != 0 {
		v525 = v31
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v39 = v35 + (v36 + v37)
	goto L8
L8:
	;
	v40 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v39
	v43 = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v43
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v39 + v43
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v49 == int32(0) {
		v525 = int32(-317)
		goto L4
	} else {
		goto L9
	}
L9:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	v55 = v9 | int32(12)
	v56 = F_DecodePrivateKey(m, l0, v55)
	mBase = m.M
	v57 = m.ExcPending
	if v57 != 0 {
		goto L5
	} else {
		goto L10
	}
L10:
	;
	if v56 != 0 {
		v525 = v56
		goto L4
	} else {
		goto L11
	}
L11:
	;
	v58 = int32(-132)
	v61 = v53 - v52 - int32(9)
	if v61 < int32(0) {
		v525 = v58
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	if v61 < v64 {
		v525 = v58
		goto L4
	} else {
		goto L13
	}
L13:
	;
	if v64 == int32(0) {
		v525 = int32(-317)
		goto L4
	} else {
		goto L14
	}
L14:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v70 == int32(10) {
		v80 = int32(8)
		goto L15
	} else {
		goto L16
	}
L15:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 22, 1))) = uint8(v80)
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	switch v80 - int32(3) {
	case 0:
		goto L26
	default:
		goto L23
	case 5:
		goto L24
	case 6:
		goto L25
	}
L16:
	;
	if v70 != int32(70) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	if v70 != int32(37) {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	v80 = int32(9)
	goto L15
L20:
	;
	v525 = int32(-133)
	goto L4
L21:
	;
	goto L22
L22:
	;
	v80 = int32(3)
	goto L15
L23:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
	if v121 != 0 {
		v136 = v121
		goto L35
	} else {
		goto L36
	}
L24:
	;
	v100 = int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))) = uint8(v100)
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 925, 1))))
	if v102 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L25:
	;
	v98 = int32(1800)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 2))) = uint16(v98)
	goto L23
L26:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1028, 4)))
	switch v86 - int32(2113786833) {
	case 0:
		goto L30
	default:
		goto L27
	case 10:
		goto L28
	case 12:
		goto L29
	}
L27:
	;
	v95 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1, 1))) = uint8(v95)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))) = uint8(v82)
	goto L23
L28:
	;
	v93 = int32(7176)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 2))) = uint16(v93)
	goto L23
L29:
	;
	v91 = int32(6920)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 2))) = uint16(v91)
	goto L23
L30:
	;
	v89 = int32(6664)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 2))) = uint16(v89)
	goto L23
L31:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1, 1))) = uint8(v82)
	goto L23
L32:
	;
	if base.Ui32(int32(2)) < base.Ui32((v82-int32(4))&int32(255)) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 950, 2))))
	if v111&(int32(1)<<(uint(v82)%32)) == int32(0) {
		goto L31
	} else {
		goto L34
	}
L34:
	;
	v118 = v82 + int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1, 1))) = uint8(v118)
	goto L23
L35:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v143 = int64(2314885530818453536)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 56, 8))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 48, 8))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 40, 8))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 32, 8))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 24, 8))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 8))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 8, 8))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 8))) = v143
	v162 = int32(base.Ui32(v142)>>(uint(int32(8))%32)) & int32(3)
	if v162 == int32(1) {
		goto L46
	} else {
		goto L47
	}
L36:
	;
	v122 = int32(162)
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	if base.Ui32(v124) <= base.Ui32(v122) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v127 = v122
	goto L39
L38:
	;
	v127 = v124
	goto L39
L39:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v128 != int32(10) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v131 = v122
	goto L42
L41:
	;
	v131 = v127
	goto L42
L42:
	;
	v132 = F_wolfSSL_Malloc(m, v131)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L5
	} else {
		goto L43
	}
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v132
	if v132 != 0 {
		v136 = v132
		goto L35
	} else {
		goto L44
	}
L44:
	;
	v525 = int32(-125)
	goto L4
L45:
	;
	if v222 != 0 {
		v525 = v222
		goto L4
	} else {
		goto L63
	}
L46:
	;
	v166 = int32(15930944)
	v167 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 15930944, 32, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 96, 2))) = uint16(v167)
	base.Simd_p_fx228(m, v136)
	goto L48
L47:
	;
	goto L48
L48:
	;
	v178 = int32(1)
	if int32(0)|v162 != 0 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v185 = base.B2i32(v162 == v178) & int32(0)
	goto L51
L50:
	;
	v185 = v178
	goto L51
L51:
	;
	if v185 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	v186 = int32(15930992)
	v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 15930992, 32, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 96, 2))) = uint16(v187)
	base.Simd_p_fx229(m, v136)
	goto L54
L53:
	;
	goto L54
L54:
	;
	v199 = v136 + int32(98)
	v201 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v201 - int32(4) {
	case 0:
		goto L59
	case 1:
		goto L58
	default:
		v217 = int32(0)
		goto L56
	}
L55:
	;
	goto L45
L56:
	;
	v219 = v217 + int32(98)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(28))), 0, 2))) = uint16(v219)
	v222 = int32(0)
	goto L55
L57:
	;
	if v214 < int32(0) {
		v222 = v214
		goto L55
	} else {
		goto L62
	}
L58:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v212 = F_wc_Sha384GetHash(m, v209+int32(672), v199)
	mBase = m.M
	if v212 != 0 {
		v214 = v212
		goto L57
	} else {
		goto L61
	}
L59:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v207 = F_wc_Sha256GetHash(m, v204+int32(556), v199)
	mBase = m.M
	if v207 != 0 {
		v214 = v207
		goto L57
	} else {
		goto L60
	}
L60:
	;
	v217 = int32(32)
	goto L56
L61:
	;
	v217 = int32(48)
	goto L56
L62:
	;
	v217 = v214
	goto L56
L63:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v223 == int32(10) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v226 = int32(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v226
	v229 = F_wolfSSL_Malloc(m, v226)
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L5
	} else {
		goto L67
	}
L65:
	;
	v283 = v223
	goto L66
L66:
	;
	if v283 == int32(37) {
		goto L93
	} else {
		goto L94
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = v229
	if v229 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v525 = int32(-125)
	goto L4
L69:
	;
	goto L70
L70:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
	v236 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))))
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v239 = m.G0
	v241 = v239 - int32(224)
	m.G0 = v241
	switch v237 - int32(4) {
	case 0:
		goto L76
	case 1:
		goto L75
	case 2:
		goto L74
	default:
		v274 = int32(-173)
		goto L72
	}
L71:
	;
	if v274 < int32(0) {
		v525 = v274
		goto L4
	} else {
		goto L92
	}
L72:
	;
	m.G0 = v241 + int32(224)
	goto L71
L73:
	;
	if v270 != 0 {
		goto L89
	} else {
		goto L90
	}
L74:
	;
	v262 = F_wc_InitSha512_1(m, v241)
	mBase = m.M
	if v262 != 0 {
		v274 = v262
		goto L72
	} else {
		goto L85
	}
L75:
	;
	v254 = F_wc_InitSha384(m, v241)
	mBase = m.M
	if v254 != 0 {
		v274 = v254
		goto L72
	} else {
		goto L81
	}
L76:
	;
	v246 = F_wc_InitSha256(m, v241)
	mBase = m.M
	if v246 != 0 {
		v274 = v246
		goto L72
	} else {
		goto L77
	}
L77:
	;
	v247 = F_wc_Sha256Update(m, v241, v235, v236)
	mBase = m.M
	if v247 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v250 = F_wc_Sha256Final(m, v241, v229)
	mBase = m.M
	v251 = v250
	goto L80
L79:
	;
	v251 = v247
	goto L80
L80:
	;
	F_wc_Sha224Free(m, v241)
	mBase = m.M
	v270 = v251
	v271 = int32(32)
	goto L73
L81:
	;
	v255 = F_wc_Sha512Update(m, v241, v235, v236)
	mBase = m.M
	if v255 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v258 = F_wc_Sha384Final(m, v241, v229)
	mBase = m.M
	v259 = v258
	goto L84
L83:
	;
	v259 = v255
	goto L84
L84:
	;
	F_wc_Sha512Free(m, v241)
	mBase = m.M
	v270 = v259
	v271 = int32(48)
	goto L73
L85:
	;
	v263 = F_wc_Sha512Update(m, v241, v235, v236)
	mBase = m.M
	if v263 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v266 = F_wc_Sha512Final(m, v241, v229)
	mBase = m.M
	v267 = v266
	goto L88
L87:
	;
	v267 = v263
	goto L88
L88:
	;
	F_wc_Sha512Free(m, v241)
	mBase = m.M
	v270 = v267
	v271 = int32(64)
	goto L73
L89:
	;
	v272 = v270
	goto L91
L90:
	;
	v272 = v271
	goto L91
L91:
	;
	v274 = v272
	goto L72
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v274
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v283 = v281
	goto L66
L93:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	v289 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v286 - v287 - v289
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
	v293 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))))
	v294 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v297 = m.G0
	v299 = v297 - int32(224)
	m.G0 = v299
	switch v294 - v289 {
	case 0:
		goto L101
	case 1:
		goto L100
	case 2:
		goto L99
	default:
		v332 = int32(-173)
		goto L97
	}
L94:
	;
	v341 = v283
	goto L95
L95:
	;
	if v341 == int32(70) {
		goto L118
	} else {
		goto L119
	}
L96:
	;
	if v332 < int32(0) {
		v525 = v332
		goto L4
	} else {
		goto L117
	}
L97:
	;
	m.G0 = v299 + int32(224)
	goto L96
L98:
	;
	if v328 != 0 {
		goto L114
	} else {
		goto L115
	}
L99:
	;
	v320 = F_wc_InitSha512_1(m, v299)
	mBase = m.M
	if v320 != 0 {
		v332 = v320
		goto L97
	} else {
		goto L110
	}
L100:
	;
	v312 = F_wc_InitSha384(m, v299)
	mBase = m.M
	if v312 != 0 {
		v332 = v312
		goto L97
	} else {
		goto L106
	}
L101:
	;
	v304 = F_wc_InitSha256(m, v299)
	mBase = m.M
	if v304 != 0 {
		v332 = v304
		goto L97
	} else {
		goto L102
	}
L102:
	;
	v305 = F_wc_Sha256Update(m, v299, v292, v293)
	mBase = m.M
	if v305 == int32(0) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v308 = F_wc_Sha256Final(m, v299, v292)
	mBase = m.M
	v309 = v308
	goto L105
L104:
	;
	v309 = v305
	goto L105
L105:
	;
	F_wc_Sha224Free(m, v299)
	mBase = m.M
	v328 = v309
	v329 = int32(32)
	goto L98
L106:
	;
	v313 = F_wc_Sha512Update(m, v299, v292, v293)
	mBase = m.M
	if v313 == int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v316 = F_wc_Sha384Final(m, v299, v292)
	mBase = m.M
	v317 = v316
	goto L109
L108:
	;
	v317 = v313
	goto L109
L109:
	;
	F_wc_Sha512Free(m, v299)
	mBase = m.M
	v328 = v317
	v329 = int32(48)
	goto L98
L110:
	;
	v321 = F_wc_Sha512Update(m, v299, v292, v293)
	mBase = m.M
	if v321 == int32(0) {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v324 = F_wc_Sha512Final(m, v299, v292)
	mBase = m.M
	v325 = v324
	goto L113
L112:
	;
	v325 = v321
	goto L113
L113:
	;
	F_wc_Sha512Free(m, v299)
	mBase = m.M
	v328 = v325
	v329 = int32(64)
	goto L98
L114:
	;
	v330 = v328
	goto L116
L115:
	;
	v330 = v329
	goto L116
L116:
	;
	v332 = v330
	goto L97
L117:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))) = uint16(v332)
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v341 = v339
	goto L95
L118:
	;
	v345 = int32(0)
	v348 = m.G0
	v350 = v348 - int32(16)
	m.G0 = v350
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v352 == v345 {
		v369 = v345
		goto L122
	} else {
		goto L123
	}
L119:
	;
	v378 = int32(0)
	v379 = v341
	goto L120
L120:
	;
	v380 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v380)
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v384 = v382 + int32(4)
	if v379 == int32(37) {
		goto L127
	} else {
		goto L128
	}
L121:
	;
	if v369 < int32(0) {
		v525 = v369
		goto L4
	} else {
		goto L126
	}
L122:
	;
	m.G0 = v350 + int32(16)
	goto L121
L123:
	;
	v355 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 96, 1))))
	if v355&int32(2) != 0 {
		v369 = v345
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 8, 4)))
	v365 = F_wc_CertGetPubKey(m, v359, v360, v350+int32(12), v350+int32(8))
	mBase = m.M
	if v365 != 0 {
		v369 = v365
		goto L122
	} else {
		goto L125
	}
L125:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 12, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 8, 4)))
	v368 = F_wc_ed25519_import_public(m, v366, v367, v352)
	mBase = m.M
	v369 = v368
	goto L122
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(64)
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v378 = v369
	v379 = v377
	goto L120
L127:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
	v388 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v391 = F_EccSign(m, l0, v387, v388, v384, v55, v389, int32(0))
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L5
	} else {
		goto L130
	}
L128:
	;
	v396 = v378
	v397 = v379
	goto L129
L129:
	;
	if v397 == int32(70) {
		goto L132
	} else {
		goto L133
	}
L130:
	;
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 2))) = uint16(v393)
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v396 = v391
	v397 = v395
	goto L129
L131:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	v431 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 2))))
	v432 = int32(8)
	v436 = v431<<(uint(v432)%32) | int32(base.Ui32(v431)>>(uint(v432)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 2, 2))) = uint16(v436)
	v438 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v438)
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	if v440 == int32(10) {
		goto L143
	} else {
		goto L144
	}
L132:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
	v401 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 2))))
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v404 = F_wc_ed25519_sign_msg(m, v400, v401, v384, v55, v402)
	mBase = m.M
	goto L135
L133:
	;
	v408 = v396
	v409 = v397
	goto L134
L134:
	;
	if v409 == int32(10) {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 2))) = uint16(v405)
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	v408 = v404
	v409 = v407
	goto L134
L136:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = v412
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v414
	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 22, 1))))
	v417 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v420 = F_RsaSign(m, l0, v412, v414, v384, v55, v416, v417, v418, v419)
	mBase = m.M
	v421 = m.ExcPending
	if v421 != 0 {
		goto L5
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	if v408 != 0 {
		v525 = v408
		goto L4
	} else {
		goto L142
	}
L139:
	;
	if v420 != 0 {
		v525 = v420
		goto L4
	} else {
		goto L140
	}
L140:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 2))) = uint16(v422)
	if v422 == int32(0) {
		goto L131
	} else {
		goto L141
	}
L141:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
	base.MemoryCopy(m, v426, v384, v422)
	goto L131
L142:
	;
	goto L131
L143:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 22, 1))))
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 821, 1))))
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v451 = F_VerifyRsaSign(m, l0, v443, v444, v445, v446, v447, v448, v449, v450)
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L5
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	v454 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 2))))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v456 = int32(22)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 1))) = uint8(v456)
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	v460 = v454 + int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 8, 1))) = uint8(v460)
	v462 = int32(8)
	v463 = int32(base.Ui32(v460) >> (uint(v462) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 7, 1))) = uint8(v463)
	v466 = int32(base.Ui32(v460) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 6, 1))) = uint8(v466)
	v468 = int32(15)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 5, 1))) = uint8(v468)
	v471 = v454 + v462
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 4, 1))) = uint8(v471)
	v474 = int32(base.Ui32(v471) >> (uint(v462) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 3, 1))) = uint8(v474)
	v476 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 2, 1))) = uint8(v476)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 1, 1))) = uint8(v458)
	v479 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v479)
	v481 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v481 + int32(13)
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v494 = F_BuildTls13Message(m, l0, v485, int32(1126), v485+v479, v481+v462, v456, int32(1), int32(0), v9)
	mBase = m.M
	v495 = m.ExcPending
	if v495 != 0 {
		goto L5
	} else {
		goto L148
	}
L146:
	;
	if v451 != 0 {
		v525 = v451
		goto L4
	} else {
		goto L147
	}
L147:
	;
	goto L145
L148:
	;
	if v494 < int32(0) {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v525 = v494
	goto L4
L150:
	;
	goto L151
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v494
	v499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1048, 1))))
	if v499 != 0 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v501 = v500
	goto L154
L153:
	;
	v501 = v494
	goto L154
L154:
	;
	v502 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
	if v502 != 0 {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v509 = F_AddPacketInfo(m, l0, int32(8415209), int32(22), v505, v501, int32(1), int32(0), v508)
	mBase = m.M
	v510 = m.ExcPending
	if v510 != 0 {
		goto L5
	} else {
		goto L158
	}
L156:
	;
	v513 = v501
	goto L157
L157:
	;
	v514 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v514)
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v517 + v513
	v520 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
	if v520&int32(4) != 0 {
		v525 = v514
		goto L4
	} else {
		goto L160
	}
L158:
	;
	if v509 != 0 {
		v525 = v509
		goto L4
	} else {
		goto L159
	}
L159:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4)))
	v513 = v511
	goto L157
L160:
	;
	v523 = F_SendBuffered(m, l0)
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L5
	} else {
		goto L161
	}
L161:
	;
	v525 = v523
	goto L4
L162:
	;
	F_wolfSSL_Free(m, v529)
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L5
	} else {
		goto L165
	}
L163:
	;
	goto L164
L164:
	;
	F_FreeKeyExchange(m, l0)
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L5
	} else {
		goto L166
	}
L165:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = int32(0)
	goto L164
L166:
	;
	F_FreeAsyncCtx(m, l0, int32(0))
	mBase = m.M
	v538 = m.ExcPending
	if v538 != 0 {
		goto L5
	} else {
		goto L167
	}
L167:
	;
	v539 = v525
	goto L3
}
