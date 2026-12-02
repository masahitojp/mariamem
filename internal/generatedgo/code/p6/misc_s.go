package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F_SetASNInt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v113 int32
	_ = v113
	v4 = int32(0)
	if l2 == v4 {
		v10 = base.I32_extend8_s(l1)
		v13 = l0 + int32(base.Ui32(l1)>>(uint(int32(7))%32))
		if base.Ui32(v13) < base.Ui32(int32(128)) {
			if int32(0) <= v10 {
				v113 = int32(2)
			} else {
				v103 = int32(1)
				v113 = v103 + int32(2)
			}
			return v113
		} else {
			v32 = v13
			v36 = v4
			v37 = base.B2i32(int32(0) <= v10)
			if base.Ui32(int32(16777215)) < base.Ui32(v32) {
				v49 = int32(4)
			} else {
				if base.Ui32(int32(65535)) < base.Ui32(v32) {
					v49 = int32(3)
				} else {
					if base.Ui32(v32) < base.Ui32(int32(256)) {
						v48 = int32(1)
					} else {
						v48 = int32(2)
					}
					v49 = v48
				}
			}
			if l2 != 0 {
				v51 = v49 | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v51)
				v55 = v49
				v57 = int32(1)
				for {
					v62 = int32(255)
					v68 = int32(base.Ui32(v32) >> (uint(v55&v62<<(uint(int32(3))%32)-int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v36)), 0, 1))) = uint8(v68)
					v70 = int32(1)
					v71 = v57 + v70
					v73 = v55 - v70
					if v73&v62 != 0 {
						v55 = v73
						v57 = v71
						continue
					} else {
						break
					}
					break
				}
				v77 = v57 + int32(2)
				if v37 != 0 {
					v113 = v77
				} else {
					v93 = v71
					v94 = v77
					v98 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v94)), 0, 1))) = uint8(v98)
					v103 = v93
					v113 = v103 + int32(2)
				}
				return v113
			} else {
				if v37 != 0 {
					return v49 + int32(2)
				} else {
					v103 = v49 + int32(1)
					v113 = v103 + int32(2)
					return v113
				}
			}
		}
	} else {
		v18 = int32(2)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v18)
		v21 = int32(1)
		v23 = l2 + v21
		v24 = base.I32_extend8_s(l1)
		v27 = l0 + int32(base.Ui32(l1)>>(uint(int32(7))%32))
		if base.Ui32(v27) <= base.Ui32(int32(127)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))) = uint8(v27)
			if int32(0) <= v24 {
				v113 = v18
			} else {
				v93 = v21
				v94 = v18
				v98 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v94)), 0, 1))) = uint8(v98)
				v103 = v93
				v113 = v103 + int32(2)
			}
			return v113
		} else {
			v32 = v27
			v36 = v23
			v37 = base.B2i32(int32(0) <= v24)
			if base.Ui32(int32(16777215)) < base.Ui32(v32) {
				v49 = int32(4)
			} else {
				if base.Ui32(int32(65535)) < base.Ui32(v32) {
					v49 = int32(3)
				} else {
					if base.Ui32(v32) < base.Ui32(int32(256)) {
						v48 = int32(1)
					} else {
						v48 = int32(2)
					}
					v49 = v48
				}
			}
			if l2 != 0 {
				v51 = v49 | int32(128)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v51)
				v55 = v49
				v57 = int32(1)
				for {
					v62 = int32(255)
					v68 = int32(base.Ui32(v32) >> (uint(v55&v62<<(uint(int32(3))%32)-int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+v36)), 0, 1))) = uint8(v68)
					v70 = int32(1)
					v71 = v57 + v70
					v73 = v55 - v70
					if v73&v62 != 0 {
						v55 = v73
						v57 = v71
						continue
					} else {
						break
					}
					break
				}
				v77 = v57 + int32(2)
				if v37 != 0 {
					v113 = v77
				} else {
					v93 = v71
					v94 = v77
					v98 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v94)), 0, 1))) = uint8(v98)
					v103 = v93
					v113 = v103 + int32(2)
				}
				return v113
			} else {
				if v37 != 0 {
					return v49 + int32(2)
				} else {
					v103 = v49 + int32(1)
					v113 = v103 + int32(2)
					return v113
				}
			}
		}
	}
}
func F_SetASN_Items(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v24 int32
	_ = v24
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v82 int32
	_ = v82
	var v97 int32
	_ = v97
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v161 int32
	_ = v161
	var v180 int32
	_ = v180
	var v199 int32
	_ = v199
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v226 int32
	_ = v226
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v399, v399__h uint64
	_, _ = v399, v399__h
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v471 int32
	_ = v471
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v494 int32
	_ = v494
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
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
	var v516 int32
	_ = v516
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v529, v529__h uint64
	_, _ = v529, v529__h
	var v530 int32
	_ = v530
	var v534 int32
	_ = v534
	var v539 int32
	_ = v539
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v594 int32
	_ = v594
	var v601 int32
	_ = v601
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v619 int32
	_ = v619
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v638 int32
	_ = v638
	var v641 int32
	_ = v641
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v689 int32
	_ = v689
	var v695 int32
	_ = v695
	var v707 int32
	_ = v707
	var v710 int32
	_ = v710
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v727 int32
	_ = v727
	var v744 int32
	_ = v744
	var v755 int32
	_ = v755
	var v758 int32
	_ = v758
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v771 int32
	_ = v771
	var v775 int32
	_ = v775
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v779 int32
	_ = v779
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v787 int32
	_ = v787
	var v792 int32
	_ = v792
	var v798 int32
	_ = v798
	var v808 int32
	_ = v808
	var v809 int32
	_ = v809
	var v815 int32
	_ = v815
	var v817 int32
	_ = v817
	var v824 int32
	_ = v824
	var v830 int32
	_ = v830
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v854 int32
	_ = v854
	var v857 int32
	_ = v857
	var v858 int32
	_ = v858
	var v862 int32
	_ = v862
	var v867 int32
	_ = v867
	var v878 int32
	_ = v878
	var v889 int32
	_ = v889
	var v911 int32
	_ = v911
	var v916 int32
	_ = v916
	var v918 int32
	_ = v918
	var v919 int32
	_ = v919
	var v923 int32
	_ = v923
	var v943 int32
	_ = v943
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if int32(0) < l2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v24 = int32(0)
	goto L4
L2:
	;
	goto L3
L3:
	;
	return v16
L4:
	;
	v38 = l1 + v24*int32(20)
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 17, 1))))
	if v39 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v943 = v24 + int32(1)
	if v943 != l2 {
		v24 = v943
		goto L4
	} else {
		goto L206
	}
L7:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4)))
	v41 = l3 + v16 - v40
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 1))))
	if v42 == int32(7) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v918 = v916 + v41
	v919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	if v919 == int32(0) {
		goto L202
	} else {
		goto L203
	}
L9:
	;
	v916 = int32(0)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v48 = l0 + v24<<(uint(int32(2))%32)
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2, 1))))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))))
	v55 = v49<<(uint(int32(5))%32)&int32(32) | v54
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))) = uint8(v55)
	v57 = int32(1)
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 1))))
	switch v58 {
	case 0:
		goto L18
	case 1:
		goto L21
	case 2:
		goto L20
	default:
		goto L6
	case 7:
		v916 = v57
		goto L8
	case 8:
		goto L19
	}
L12:
	;
	v613 = v601 + int32(1)
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	v615 = int32(0)
	if v614 == v615 {
		v638 = v615
		goto L144
	} else {
		goto L145
	}
L13:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v521) {
		goto L136
	} else {
		goto L137
	}
L14:
	;
	v483 = v471 + int32(1)
	v484 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))))
	switch v484 - int32(2) {
	case 0:
		goto L130
	case 1:
		goto L129
	default:
		v503 = v483
		goto L128
	}
L15:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v391) {
		goto L119
	} else {
		goto L120
	}
L16:
	;
	v387 = int32(132)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 1))) = uint8(v387)
	v391 = int32(4)
	goto L15
L17:
	;
	v384 = int32(132)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))) = uint8(v384)
	v521 = int32(4)
	goto L13
L18:
	;
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))))
	switch v329 - int32(1) {
	case 0:
		goto L94
	default:
		goto L92
	case 4:
		goto L93
	}
L19:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	v220 = int32(0)
	if v219 == v220 {
		goto L53
	} else {
		goto L54
	}
L20:
	;
	v128 = int32(8)
	v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 2))))
	v132 = int32(base.Ui32(v130) >> (uint(v128) % 32))
	if v132 != 0 {
		goto L32
	} else {
		goto L33
	}
L21:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 1))))
	v60 = base.I32_extend8_s(v59)
	v61 = int32(2)
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))))
	switch v62 - v61 {
	case 0:
		goto L25
	case 1:
		goto L26
	default:
		v114 = v57
		v115 = v61
		goto L22
	}
L22:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))) = uint8(v114)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115+v41)), 0, 1))) = uint8(v60)
	goto L6
L23:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2, 1))) = uint8(v97)
	v114 = int32(2)
	v115 = int32(3)
	goto L22
L24:
	;
	v97 = int32(0)
	goto L23
L25:
	;
	if int32(0) <= v60 {
		v114 = v57
		v115 = v61
		goto L22
	} else {
		goto L31
	}
L26:
	;
	if v59&int32(1) != 0 {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	v71 = v57
	goto L28
L28:
	;
	v82 = int32(1)
	if int32(base.Ui32(v59)>>(uint(v71)%32))&v82 == int32(0) {
		v71 = v71 + v82
		goto L28
	} else {
		goto L30
	}
L29:
	;
	v97 = v71
	goto L23
L30:
	;
	goto L29
L31:
	;
	goto L24
L32:
	;
	v133 = v128
	goto L34
L33:
	;
	v133 = int32(0)
	goto L34
L34:
	;
	v134 = int32(2)
	if v132 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v137 = v134
	goto L37
L36:
	;
	v137 = int32(1)
	goto L37
L37:
	;
	v138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 1, 1))))
	switch v138 - int32(2) {
	case 0:
		goto L41
	case 1:
		goto L42
	default:
		v199 = v134
		v204 = v137
		goto L38
	}
L38:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))) = uint8(v204)
	v210 = v199 + v41
	v211 = int32(base.Ui32(v130) >> (uint(v133) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v211)
	if v132 == int32(0) {
		goto L6
	} else {
		goto L51
	}
L39:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2, 1))) = uint8(v180)
	v199 = int32(3)
	v204 = v137 + int32(1)
	goto L38
L40:
	;
	v180 = int32(0)
	goto L39
L41:
	;
	if int32(base.Ui32(v130)>>(uint(v133)%32))&int32(128) == int32(0) {
		v199 = v134
		v204 = v137
		goto L38
	} else {
		goto L50
	}
L42:
	;
	if v132 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v141 = v132
	goto L45
L44:
	;
	v141 = v130
	goto L45
L45:
	;
	if v141&int32(1) != 0 {
		goto L40
	} else {
		goto L46
	}
L46:
	;
	v150 = v57
	goto L47
L47:
	;
	v161 = int32(1)
	if int32(base.Ui32(v141&int32(254))>>(uint(v150)%32))&v161 == int32(0) {
		v150 = v150 + v161
		goto L47
	} else {
		goto L49
	}
L48:
	;
	v180 = v150
	goto L39
L49:
	;
	goto L48
L50:
	;
	goto L40
L51:
	;
	v217 = int32(base.Ui32(v130) >> (uint(v133-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1, 1))) = uint8(v217)
	goto L6
L52:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	v282 = int32(0)
	if v281 == v282 {
		v305 = v282
		goto L73
	} else {
		goto L74
	}
L53:
	;
	v280 = int32(0)
	goto L52
L54:
	;
	goto L55
L55:
	;
	v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 2))))
	if v226 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	v280 = (v270 + int32(7)) >> (uint(int32(3)) % 32)
	goto L52
L57:
	;
	v270 = v220
	goto L56
L58:
	;
	goto L59
L59:
	;
	v238 = v226<<(uint(int32(2))%32) + v219 + int32(4)
	v240 = v226 << (uint(int32(5)) % 32)
	v241 = v226 + int32(1)
	goto L61
L60:
	;
	if base.Ui32(v242) <= base.Ui32(int32(65535)) {
		goto L65
	} else {
		goto L66
	}
L61:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 4)))
	if v242 != 0 {
		goto L60
	} else {
		goto L63
	}
L62:
	;
	v270 = int32(0)
	goto L56
L63:
	;
	v248 = v241 - int32(1)
	if int32(2) <= v248 {
		v238 = v238 - int32(4)
		v240 = v240 - int32(32)
		v241 = v248
		goto L61
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	v270 = v240 - base.I32_clz(v242)
	goto L56
L66:
	;
	goto L67
L67:
	;
	if v242 < int32(0) {
		v270 = v240
		goto L56
	} else {
		goto L68
	}
L68:
	;
	v259 = v242
	v260 = v240
	goto L69
L69:
	;
	v262 = int32(1)
	v263 = v260 - v262
	v265 = v259 << (uint(v262) % 32)
	if int32(0) <= v265 {
		v259 = v265
		v260 = v263
		goto L69
	} else {
		goto L71
	}
L70:
	;
	v270 = v263
	goto L56
L71:
	;
	goto L70
L72:
	;
	v309 = v280 + base.B2i32(v305 != int32(0))
	if base.Ui32(v309) <= base.Ui32(int32(127)) {
		goto L79
	} else {
		goto L80
	}
L73:
	;
	goto L72
L74:
	;
	v286 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 2))))
	if v286 == int32(0) {
		v305 = v282
		goto L73
	} else {
		goto L75
	}
L75:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281+v286<<(uint(int32(2))%32)+int32(4))), 0, 4)))
	v295 = v294
	goto L76
L76:
	;
	if base.Ui32(int32(255)) < base.Ui32(v295) {
		v295 = int32(base.Ui32(v295) >> (uint(int32(8)) % 32))
		goto L76
	} else {
		goto L78
	}
L77:
	;
	v305 = int32(base.Ui32(v295) >> (uint(int32(7)) % 32))
	goto L73
L78:
	;
	goto L77
L79:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))) = uint8(v309)
	v601 = v57
	goto L12
L80:
	;
	goto L81
L81:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v309) {
		goto L17
	} else {
		goto L82
	}
L82:
	;
	if base.Ui32(int32(65536)) <= base.Ui32(v309) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v317 = int32(131)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))) = uint8(v317)
	v521 = int32(3)
	goto L13
L84:
	;
	goto L85
L85:
	;
	v323 = base.B2i32(base.Ui32(v309) < base.Ui32(int32(256)))
	if base.Ui32(v309) < base.Ui32(int32(256)) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v324 = int32(-127)
	goto L88
L87:
	;
	v324 = int32(-126)
	goto L88
L88:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))) = uint8(v324)
	if base.Ui32(v309) < base.Ui32(int32(256)) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v328 = int32(1)
	goto L91
L90:
	;
	v328 = int32(2)
	goto L91
L91:
	;
	v521 = v328
	goto L13
L92:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
	switch v329 - int32(2) {
	case 0:
		goto L102
	case 1:
		goto L101
	default:
		v359 = v341
		goto L100
	}
L93:
	;
	v339 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))) = uint8(v339)
	goto L6
L94:
	;
	v332 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))) = uint8(v332)
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 1))))
	if v336 != 0 {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v337 = int32(-1)
	goto L97
L96:
	;
	v337 = int32(0)
	goto L97
L97:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2, 1))) = uint8(v337)
	goto L6
L98:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v359) {
		goto L16
	} else {
		goto L109
	}
L99:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))) = uint8(v365)
	v471 = int32(1)
	goto L14
L100:
	;
	v361 = v41 + int32(1)
	if base.Ui32(int32(127)) < base.Ui32(v359) {
		goto L98
	} else {
		goto L108
	}
L101:
	;
	v359 = v341 + int32(1)
	goto L100
L102:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	if v344 == int32(0) {
		v359 = v341
		goto L100
	} else {
		goto L103
	}
L103:
	;
	if v341 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v364 = v41 + int32(1)
	v365 = int32(0)
	goto L99
L105:
	;
	goto L106
L106:
	;
	v352 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 1))))
	if int32(0) <= v352 {
		v359 = v341
		goto L100
	} else {
		goto L107
	}
L107:
	;
	goto L101
L108:
	;
	v364 = v361
	v365 = v359
	goto L99
L109:
	;
	if base.Ui32(int32(65536)) <= base.Ui32(v359) {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v372 = int32(131)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 1))) = uint8(v372)
	v391 = int32(3)
	goto L15
L111:
	;
	goto L112
L112:
	;
	v378 = base.B2i32(base.Ui32(v359) < base.Ui32(int32(256)))
	if base.Ui32(v359) < base.Ui32(int32(256)) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v379 = int32(-127)
	goto L115
L114:
	;
	v379 = int32(-126)
	goto L115
L115:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 1))) = uint8(v379)
	if base.Ui32(v359) < base.Ui32(int32(256)) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	v383 = int32(1)
	goto L118
L117:
	;
	v383 = int32(2)
	goto L118
L118:
	;
	v391 = v383
	goto L15
L119:
	;
	v395 = int32(3)
	v399, v399__h = base.Simd_p_fx730(m, v391<<(uint(v395)%32), 0xfffffff0fffffff8, 0xffffffe0ffffffe8)
	v400 = int32(0)
	v404 = int32(1)
	v409 = int32(2)
	__sv5, __sv5__h = base.Simd_p_i32x4_splat(int32(base.Ui32(v359) >> (uint(base.Simd_p_i32x4_extract_lane(v399, v399__h, v400)) % 32)))
	__sv4, __sv4__h = base.Simd_p_i32x4_replace_lane(__sv5, __sv5__h, v404, int32(base.Ui32(v359)>>(uint(base.Simd_p_i32x4_extract_lane(v399, v399__h, v404))%32)))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, v409, int32(base.Ui32(v359)>>(uint(base.Simd_p_i32x4_extract_lane(v399, v399__h, v409))%32)))
	__sv2, __sv2__h = base.Simd_p_i32x4_replace_lane(__sv3, __sv3__h, v395, int32(base.Ui32(v359)>>(uint(base.Simd_p_i32x4_extract_lane(v399, v399__h, v395))%32)))
	__sv1, __sv1__h = base.Simd_p_i8x16_shuffle(__sv2, __sv2__h, v399, v399__h, 0xc080400, 0x0)
	base.Simd_p_v128_store32_lane(m, v41, v409, v400, __sv1, __sv1__h)
	v425 = v391 & int32(4)
	v427 = v425 | v404
	if v425 == v391 {
		v471 = v427
		goto L14
	} else {
		goto L122
	}
L120:
	;
	v431 = int32(1)
	v433 = v391
	goto L121
L121:
	;
	v445 = v431 + int32(1)
	v447 = v433<<(uint(int32(3))%32) - int32(8)
	v449 = v433
	goto L123
L122:
	;
	v431 = v427
	v433 = v391 & int32(3)
	goto L121
L123:
	;
	v457 = int32(base.Ui32(v359) >> (uint(v447) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445+v41)), 0, 1))) = uint8(v457)
	v459 = int32(1)
	v460 = v445 + v459
	v464 = v449 - v459
	if v464 != 0 {
		v445 = v460
		v447 = v447 - int32(8)
		v449 = v464
		goto L123
	} else {
		goto L125
	}
L124:
	;
	v471 = v460 - int32(1)
	goto L14
L125:
	;
	goto L124
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v516 + v41
	goto L6
L127:
	;
	if v511 == int32(0) {
		goto L6
	} else {
		goto L135
	}
L128:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	if v505 == int32(0) {
		v516 = v503
		goto L126
	} else {
		goto L134
	}
L129:
	;
	v499 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483+v41)), 0, 1))) = uint8(v499)
	v503 = v471 + int32(2)
	goto L128
L130:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	if v487 == int32(0) {
		v516 = v483
		goto L126
	} else {
		goto L131
	}
L131:
	;
	v490 = int32(0)
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
	if v491 == v490 {
		v509 = v483
		v510 = v487
		v511 = v490
		goto L127
	} else {
		goto L132
	}
L132:
	;
	v494 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 1))))
	if int32(0) <= v494 {
		v503 = v483
		goto L128
	} else {
		goto L133
	}
L133:
	;
	goto L129
L134:
	;
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
	v509 = v503
	v510 = v505
	v511 = v508
	goto L127
L135:
	;
	base.MemoryCopy(m, v509+v41, v510, v511)
	goto L6
L136:
	;
	v525 = int32(3)
	v529, v529__h = base.Simd_p_fx730(m, v521<<(uint(v525)%32), 0xfffffff0fffffff8, 0xffffffe0ffffffe8)
	v530 = int32(0)
	v534 = int32(1)
	v539 = int32(2)
	__sv10, __sv10__h = base.Simd_p_i32x4_splat(int32(base.Ui32(v309) >> (uint(base.Simd_p_i32x4_extract_lane(v529, v529__h, v530)) % 32)))
	__sv9, __sv9__h = base.Simd_p_i32x4_replace_lane(__sv10, __sv10__h, v534, int32(base.Ui32(v309)>>(uint(base.Simd_p_i32x4_extract_lane(v529, v529__h, v534))%32)))
	__sv8, __sv8__h = base.Simd_p_i32x4_replace_lane(__sv9, __sv9__h, v539, int32(base.Ui32(v309)>>(uint(base.Simd_p_i32x4_extract_lane(v529, v529__h, v539))%32)))
	__sv7, __sv7__h = base.Simd_p_i32x4_replace_lane(__sv8, __sv8__h, v525, int32(base.Ui32(v309)>>(uint(base.Simd_p_i32x4_extract_lane(v529, v529__h, v525))%32)))
	__sv6, __sv6__h = base.Simd_p_i8x16_shuffle(__sv7, __sv7__h, v529, v529__h, 0xc080400, 0x0)
	base.Simd_p_v128_store32_lane(m, v41, v539, v530, __sv6, __sv6__h)
	v555 = v521 & int32(4)
	v557 = v555 | v534
	if v521 == v555 {
		v601 = v557
		goto L12
	} else {
		goto L139
	}
L137:
	;
	v561 = int32(1)
	v562 = v521
	goto L138
L138:
	;
	v575 = v561 + int32(1)
	v577 = v562
	v580 = v562<<(uint(int32(3))%32) - int32(8)
	goto L140
L139:
	;
	v561 = v557
	v562 = v521 & int32(3)
	goto L138
L140:
	;
	v587 = int32(base.Ui32(v309) >> (uint(v580) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575+v41)), 0, 1))) = uint8(v587)
	v589 = int32(1)
	v590 = v575 + v589
	v594 = v577 - v589
	if v594 != 0 {
		v575 = v590
		v577 = v594
		v580 = v580 - int32(8)
		goto L140
	} else {
		goto L142
	}
L141:
	;
	v601 = v590 - int32(1)
	goto L12
L142:
	;
	goto L141
L143:
	;
	if v638 != 0 {
		goto L150
	} else {
		goto L151
	}
L144:
	;
	goto L143
L145:
	;
	v619 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 0, 2))))
	if v619 == int32(0) {
		v638 = v615
		goto L144
	} else {
		goto L146
	}
L146:
	;
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614+v619<<(uint(int32(2))%32)+int32(4))), 0, 4)))
	v628 = v627
	goto L147
L147:
	;
	if base.Ui32(int32(255)) < base.Ui32(v628) {
		v628 = int32(base.Ui32(v628) >> (uint(int32(8)) % 32))
		goto L147
	} else {
		goto L149
	}
L148:
	;
	v638 = int32(base.Ui32(v628) >> (uint(int32(7)) % 32))
	goto L144
L149:
	;
	goto L148
L150:
	;
	v641 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+v613)), 0, 1))) = uint8(v641)
	v645 = v601 + int32(2)
	goto L152
L151:
	;
	v645 = v613
	goto L152
L152:
	;
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4)))
	v647 = v41 + v645
	v648 = int32(0)
	v660 = int32(-98)
	if v646 == v648 {
		v889 = v660
		goto L154
	} else {
		goto L155
	}
L153:
	;
	if v911 == int32(0) {
		goto L6
	} else {
		goto L201
	}
L154:
	;
	v911 = v889
	goto L153
L155:
	;
	v663 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 2))))
	if v663 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	if v647 == int32(0) {
		v889 = v660
		goto L154
	} else {
		goto L172
	}
L157:
	;
	v727 = v648
	goto L156
L158:
	;
	goto L159
L159:
	;
	v677 = v663 << (uint(int32(5)) % 32)
	v678 = v663 + int32(1)
	v679 = v663<<(uint(int32(2))%32) + v646 + int32(4)
	goto L161
L160:
	;
	if base.Ui32(v689) <= base.Ui32(int32(65535)) {
		goto L165
	} else {
		goto L166
	}
L161:
	;
	v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 0, 4)))
	if v689 != 0 {
		goto L160
	} else {
		goto L163
	}
L162:
	;
	v727 = int32(0)
	goto L156
L163:
	;
	v695 = v678 - int32(1)
	if int32(2) <= v695 {
		v677 = v677 - int32(32)
		v678 = v695
		v679 = v679 - int32(4)
		goto L161
	} else {
		goto L164
	}
L164:
	;
	goto L162
L165:
	;
	v727 = v677 - base.I32_clz(v689)
	goto L156
L166:
	;
	goto L167
L167:
	;
	if v689 < int32(0) {
		v727 = v677
		goto L156
	} else {
		goto L168
	}
L168:
	;
	v707 = v677
	v710 = v689
	goto L169
L169:
	;
	v719 = int32(1)
	v720 = v707 - v719
	v722 = v710 << (uint(v719) % 32)
	if int32(0) <= v722 {
		v707 = v720
		v710 = v722
		goto L169
	} else {
		goto L171
	}
L170:
	;
	v727 = v720
	goto L156
L171:
	;
	goto L170
L172:
	;
	v744 = (v727 + int32(7)) >> (uint(int32(3)) % 32)
	if v744 < int32(0) {
		v889 = v660
		goto L154
	} else {
		goto L173
	}
L173:
	;
	if v744 == int32(0) {
		goto L175
	} else {
		goto L176
	}
L174:
	;
	v878 = int32(0)
	if v867 == v878 {
		v889 = v878
		goto L154
	} else {
		goto L200
	}
L175:
	;
	if v744 != 0 {
		v867 = v744
		goto L174
	} else {
		goto L199
	}
L176:
	;
	if v663 == int32(0) {
		goto L175
	} else {
		goto L177
	}
L177:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 8, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647+v744-int32(1))), 0, 1))) = uint8(v755)
	v758 = int32(base.Ui32(v755) >> (uint(int32(8)) % 32))
	v759 = int32(2)
	v762 = int32(base.Ui32(v744+v759) >> (uint(v759) % 32))
	if v762 != 0 {
		goto L179
	} else {
		goto L180
	}
L178:
	;
	v854 = int32(-98)
	if v844 != 0 {
		goto L193
	} else {
		goto L194
	}
L179:
	;
	v771 = int32(0)
	v775 = v771
	v777 = v758
	v778 = v755
	v779 = v771
	v781 = int32(-1)
	v782 = v647 - int32(5)
	goto L182
L180:
	;
	v830 = v758
	goto L181
L181:
	;
	v844 = v830
	v846 = v762
	goto L178
L182:
	;
	v787 = v744 + v782
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787+int32(3))), 0, 1))) = uint8(v777)
	v792 = int32(base.Ui32(v778) >> (uint(int32(16)) % 32))
	if v775 == v744-int32(2) {
		v844 = v792
		v846 = v779
		goto L178
	} else {
		goto L184
	}
L183:
	;
	v830 = v824
	goto L181
L184:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787+int32(2))), 0, 1))) = uint8(v792)
	v798 = int32(base.Ui32(v778) >> (uint(int32(24)) % 32))
	if base.Ui32(v744+v781) < base.Ui32(int32(3)) {
		v844 = v798
		v846 = v779
		goto L178
	} else {
		goto L185
	}
L185:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787+int32(1))), 0, 1))) = uint8(v798)
	if v775 == v744-int32(4) {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v844 = int32(0)
	v846 = v779
	goto L178
L187:
	;
	goto L188
L188:
	;
	v808 = v779 + int32(1)
	v809 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 2))))
	if base.Ui32(v809) <= base.Ui32(v808) {
		goto L189
	} else {
		goto L190
	}
L189:
	;
	v867 = v744 - v775 - int32(4)
	goto L174
L190:
	;
	goto L191
L191:
	;
	v815 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v775+(v646+int32(12)))), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787)), 0, 1))) = uint8(v815)
	v817 = int32(4)
	v824 = int32(base.Ui32(v815) >> (uint(int32(8)) % 32))
	if v808 != v762 {
		v775 = v775 + v817
		v777 = v824
		v778 = v815
		v779 = v808
		v781 = v781 - v817
		v782 = v782 - v817
		goto L182
	} else {
		goto L192
	}
L192:
	;
	goto L183
L193:
	;
	v857 = v854
	goto L195
L194:
	;
	v857 = int32(0)
	goto L195
L195:
	;
	v858 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646)), 0, 2))))
	if base.Ui32(v846) < base.Ui32(v858-int32(1)) {
		goto L196
	} else {
		goto L197
	}
L196:
	;
	v862 = v854
	goto L198
L197:
	;
	v862 = v857
	goto L198
L198:
	;
	v911 = v862
	goto L153
L199:
	;
	v911 = int32(0)
	goto L153
L200:
	;
	base.MemoryFill(m, v647, int32(0), v867)
	v889 = v878
	goto L154
L201:
	;
	return int32(-113)
L202:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v918
	goto L6
L203:
	;
	goto L204
L204:
	;
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4)))
	if v923 == int32(0) {
		goto L6
	} else {
		goto L205
	}
L205:
	;
	base.MemoryCopy(m, v918, v919, v923)
	goto L6
L206:
	;
	goto L5
}
func F_SetCAType(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v51 int64
	_ = v51
	var v52 int32
	_ = v52
	var v65 int32
	_ = v65
	var v68 int64
	_ = v68
	var v71 int64
	_ = v71
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	v3 = l2
	v4 = int32(0)
	if l0 == v4 {
		v97 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v97
L2:
	;
	if l1 == int32(0) {
		v97 = v4
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if base.Ui32(v3-int32(5)) < base.Ui32(int32(-4)) {
		v97 = v4
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v25 = l0 + int32(92)
	v28 = F___pthread_mutex_lock(m, v25)
	mBase = m.M
	goto L6
L5:
	;
	if v28 != 0 {
		v97 = v4
		goto L1
	} else {
		goto L9
	}
L6:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	v40 = base.I32_rem_u_s(v22<<(uint(int32(16))%32)|v23<<(uint(int32(24))%32)|v21<<(uint(int32(8))%32)|v20, int32(11))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v40<<(uint(int32(2))%32))), 0, 4)))
	if v44 == int32(0) {
		v82 = v4
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v92 = F___pthread_mutex_unlock(m, v25)
	mBase = m.M
	goto L19
L11:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(16))), 0, 4)))
	v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	v52 = v44
	goto L12
L12:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(92))), 0, 4)))
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 76, 8)))
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 84, 8)))
	if base.I64_extend_i32_u(v49^v65)|(v50^v68)|(v51^v71) == int64(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v82 = v4
	goto L10
L14:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 116, 1))) = uint8(v3)
	v82 = int32(1)
	goto L10
L15:
	;
	goto L16
L16:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 120, 4)))
	if v78 != 0 {
		v52 = v78
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	v97 = v82
	goto L1
L19:
	;
	goto L21
L21:
	;
	goto L18
}
func F_SetDhInternal(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v119 int32
	_ = v119
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	if l0 == int32(0) {
		return int32(-1)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v7 == int32(0) {
			return int32(-1)
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v10 != 0 {
				v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if v13 != 0 {
					F_sp_clear(m, v13)
					mBase = m.M
					F_sp_clear(m, v13+int32(2060))
					mBase = m.M
					F_sp_clear(m, v13+int32(4120))
					mBase = m.M
				} else {
				}
				v22 = int32(-1)
				if v13 == int32(0) {
					v40 = int32(-173)
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 6180, 8))) = int64(0)
					v32 = int32(0)
					v35 = F_sp_init_multi(m, v13, v13+int32(2060), v13+int32(4120), v32, v32, v32)
					mBase = m.M
					if v35 != 0 {
						v40 = int32(-125)
					} else {
						v37 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 6184, 4))) = v37
						v40 = v37
					}
				}
				if v40 != 0 {
					v139 = v22
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					if v41 == int32(0) {
						v139 = v22
					} else {
						if v13 == int32(0) {
							v139 = v22
						} else {
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
							if v46 == int32(0) {
								v139 = v22
							} else {
								v49 = int32(0)
								v58 = base.B2i32(v46 == v49) | base.B2i32(v13 == v49)
								if v58 != 0 {
									v59 = int32(-98)
								} else {
									v59 = v49
								}
								v61 = base.B2i32(v46 == v13)
								if v46 == v13 {
									v62 = v59
								} else {
									v62 = int32(-98)
								}
								if v46 == v13 {
									v86 = v62
								} else {
									if v58 != 0 {
										v86 = v62
									} else {
										v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 2))))
										v65 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 2, 2))))
										if base.Ui32(v65) < base.Ui32(v64) {
											v86 = int32(-98)
										} else {
											if v64 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 4))) = int32(0)
											} else {
												v72 = v64 << (uint(int32(2)) % 32)
												if v72 == int32(0) {
												} else {
													v75 = int32(8)
													base.MemoryCopy(m, v13+v75, v46+v75, v72)
												}
											}
											v81 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 2))))
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 2))) = uint16(v81)
											v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 1))) = uint8(v83)
											v86 = int32(0)
										}
									}
								}
								if v86 != 0 {
									v139 = v22
								} else {
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if v88 == int32(0) {
										v139 = v22
									} else {
										v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
										if v91 == int32(0) {
											v139 = v22
										} else {
											v95 = v13 + int32(2060)
											v96 = int32(0)
											v105 = base.B2i32(v91 == v96) | base.B2i32(v95 == v96)
											if v105 != 0 {
												v106 = int32(-98)
											} else {
												v106 = v96
											}
											v108 = base.B2i32(v91 == v95)
											if v91 == v95 {
												v109 = v106
											} else {
												v109 = int32(-98)
											}
											if v91 == v95 {
												v133 = v109
											} else {
												if v105 != 0 {
													v133 = v109
												} else {
													v111 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 2))))
													v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 2, 2))))
													if base.Ui32(v112) < base.Ui32(v111) {
														v133 = int32(-98)
													} else {
														if v111 == int32(0) {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4))) = int32(0)
														} else {
															v119 = v111 << (uint(int32(2)) % 32)
															if v119 == int32(0) {
															} else {
																base.MemoryCopy(m, v13+int32(2068), v91+int32(8), v119)
															}
														}
														v128 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 2))))
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 2))) = uint16(v128)
														v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 4, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 1))) = uint8(v130)
														v133 = int32(0)
													}
												}
											}
											if v133 != 0 {
												v139 = v22
											} else {
												v135 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v135)
												v139 = v135
											}
										}
									}
								}
							}
						}
					}
				}
				return v139
			} else {
				return int32(-1)
			}
		}
	}
}
func F_SetDigest(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	v5 = l1 - int32(2)
	v7 = v5 & int32(255)
	if base.Ui32(int32(4)) < base.Ui32(v7) {
	} else {
		if int32(base.Ui32(int32(29))>>(uint(v7)%32))&int32(1) == int32(0) {
		} else {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v16 | int32(8192)
			v21 = v5 & int32(255)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(15919476))), 0, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = v24
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
			v31 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21<<(uint(int32(1))%32)+int32(15919464))), 0, 2))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = v26 + v31
		}
	}
	return
}
func F_SetErrorString(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v232 int32
	_ = v232
	if int32(0) < l0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v56 = int32(80)
	if (l1^v55)&int32(3) != 0 {
		goto L22
	} else {
		goto L23
	}
L2:
	;
	v7 = l0 - int32(3)
	if base.Ui32(int32(62)) <= base.Ui32(v7) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v25 = l0
	goto L4
L4:
	;
	if base.B2i32(base.Ui32(int32(999)) < base.Ui32(v25+int32(1999)))&base.B2i32(base.Ui32(int32(204)) <= base.Ui32(v25+int32(300))) == int32(0) {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	v25 = int32(0) - l0
	goto L4
L6:
	;
	if base.I32_wrap_i64(int64(base.Ui64(int64(2882303761626074817))>>(uint(base.I64_extend_i32_u(v7))%64)))&int32(1) == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7<<(uint(int32(2))%32)+int32(18521908))), 0, 4)))
	v55 = v22
	goto L1
L8:
	;
	v38 = F_wc_GetErrorString(m, v25)
	mBase = m.M
	v55 = v38
	goto L1
L9:
	;
	goto L10
L10:
	;
	if v25 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v55 = int32(8579752)
	goto L1
L12:
	;
	goto L13
L13:
	;
	if base.Ui32(v25) <= base.Ui32(int32(-518)) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v55 = int32(8534982)
	goto L1
L15:
	;
	goto L16
L16:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25<<(uint(int32(2))%32)+int32(18524224))), 0, 4)))
	v55 = v52
	goto L1
L17:
	;
	v232 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 79, 1))) = uint8(v232)
	return
L18:
	;
	if v223 != 0 {
		goto L63
	} else {
		goto L64
	}
L19:
	;
	v223 = int32(0)
	v225 = v216
	goto L18
L20:
	;
	v197 = v189
	v198 = v190
	v199 = v191
	goto L57
L21:
	;
	if v179 == int32(0) {
		v216 = v180
		goto L19
	} else {
		goto L56
	}
L22:
	;
	v179 = v56
	v180 = l1
	v181 = v55
	goto L21
L23:
	;
	goto L24
L24:
	;
	if v55&int32(3) == int32(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	if v143 == int32(0) {
		v216 = v141
		goto L19
	} else {
		goto L47
	}
L26:
	;
	v140 = v56
	v141 = l1
	v142 = v55
	v143 = int32(1)
	goto L25
L27:
	;
	goto L28
L28:
	;
	goto L30
L30:
	;
	goto L31
L31:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))) = uint8(v73)
	if v73 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v223 = v56
	v225 = l1
	goto L18
L33:
	;
	goto L34
L34:
	;
	v77 = int32(1)
	v78 = l1 + v77
	v80 = int32(79)
	v84 = v55 + v77
	if v84&int32(3) == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v140 = v80
	v141 = v78
	v142 = v84
	v143 = int32(1)
	goto L25
L36:
	;
	goto L37
L37:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v91)
	if v91 == int32(0) {
		v223 = v80
		v225 = v78
		goto L18
	} else {
		goto L38
	}
L38:
	;
	v95 = int32(2)
	v96 = l1 + v95
	v98 = int32(78)
	v102 = v55 + v95
	if v102&int32(3) == int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v140 = v98
	v141 = v96
	v142 = v102
	v143 = int32(1)
	goto L25
L40:
	;
	goto L41
L41:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))) = uint8(v109)
	if v109 == int32(0) {
		v223 = v98
		v225 = v96
		goto L18
	} else {
		goto L42
	}
L42:
	;
	v113 = int32(3)
	v114 = l1 + v113
	v116 = int32(77)
	v120 = v55 + v113
	if v120&v113 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v140 = v116
	v141 = v114
	v142 = v120
	v143 = int32(1)
	goto L25
L44:
	;
	goto L45
L45:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))) = uint8(v127)
	if v127 == int32(0) {
		v223 = v116
		v225 = v114
		goto L18
	} else {
		goto L46
	}
L46:
	;
	v131 = int32(4)
	v140 = int32(76)
	v141 = l1 + v131
	v142 = v55 + v131
	v143 = int32(1)
	goto L25
L47:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 1))))
	if v147 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v223 = v140
	v225 = v141
	goto L18
L49:
	;
	goto L50
L50:
	;
	if base.Ui32(v140) < base.Ui32(int32(4)) {
		v179 = v140
		v180 = v141
		v181 = v142
		goto L21
	} else {
		goto L51
	}
L51:
	;
	v154 = v140
	v155 = v141
	v156 = v142
	goto L52
L52:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	v164 = int32(-2139062144)
	if (int32(16843008)-v161|v161)&v164 != v164 {
		v189 = v154
		v190 = v155
		v191 = v156
		goto L20
	} else {
		goto L54
	}
L53:
	;
	v179 = v174
	v180 = v170
	v181 = v172
	goto L21
L54:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4))) = v161
	v169 = int32(4)
	v170 = v155 + v169
	v172 = v156 + v169
	v174 = v154 - v169
	if base.Ui32(int32(3)) < base.Ui32(v174) {
		v154 = v174
		v155 = v170
		v156 = v172
		goto L52
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	v189 = v179
	v190 = v180
	v191 = v181
	goto L20
L57:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))) = uint8(v203)
	if v203 == int32(0) {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v216 = v208
	goto L19
L59:
	;
	v223 = v197
	v225 = v198
	goto L18
L60:
	;
	goto L61
L61:
	;
	v207 = int32(1)
	v208 = v198 + v207
	v212 = v197 - v207
	if v212 != 0 {
		v197 = v212
		v198 = v208
		v199 = v199 + v207
		goto L57
	} else {
		goto L62
	}
L62:
	;
	goto L58
L63:
	;
	base.MemoryFill(m, v225, int32(0), v223)
	goto L65
L64:
	;
	goto L65
L65:
	;
	goto L17
}
func F___SIG_IGN(m *base.Module, l0 int32) {
	return
}
func F___stdout_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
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
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v136 int32
	_ = v136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(4)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v6&int32(64) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v44 = m.G0
	v46 = v44 - int32(16)
	m.G0 = v46
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 8, 4))) = l1
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v50
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v53 = v52 - v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4))) = v53
	v55 = int32(2)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v58 = F_writev(m, v56, v46, v55)
	mBase = m.M
	v59 = l2 + v53
	if v58 != v59 {
		goto L12
	} else {
		goto L13
	}
L2:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	v17 = F___wasi_fd_fdstat_get(m, v9, v13+int32(8))
	mBase = m.M
	if v17 != 0 {
		v26 = v17
		goto L5
	} else {
		goto L6
	}
L3:
	;
	if v31 != 0 {
		goto L1
	} else {
		goto L9
	}
L4:
	;
	m.G0 = v13 + int32(32)
	goto L3
L5:
	;
	v27 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4))) = v26
	v31 = int32(0)
	goto L4
L6:
	;
	v18 = int32(59)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 8, 1))))
	if v19 != int32(2) {
		v26 = v18
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 1))))
	if v22&int32(36) != 0 {
		v26 = v18
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v31 = int32(1)
	goto L4
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(-1)
	goto L1
L10:
	;
	return v136
L11:
	;
	m.G0 = v46 + int32(16)
	goto L10
L12:
	;
	v62 = v58
	v64 = v46
	v66 = v55
	v69 = v59
	goto L15
L13:
	;
	goto L14
L14:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v120
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v120
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v120 + v123
	v136 = l2
	goto L11
L15:
	;
	if v62 < int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v73 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v73
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v77 | int32(32)
	if v66 == int32(2) {
		v136 = v73
		goto L11
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	v89 = base.B2i32(base.Ui32(v88) < base.Ui32(v62))
	if base.Ui32(v88) < base.Ui32(v62) {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	v136 = l2 - v84
	goto L11
L21:
	;
	v90 = int32(8)
	goto L23
L22:
	;
	v90 = int32(0)
	goto L23
L23:
	;
	v91 = v64 + v90
	if base.Ui32(v88) < base.Ui32(v62) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v93 = v88
	goto L26
L25:
	;
	v93 = int32(0)
	goto L26
L26:
	;
	v94 = v62 - v93
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4))) = v94 + v95
	if base.Ui32(v88) < base.Ui32(v62) {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v100 = int32(12)
	goto L29
L28:
	;
	v100 = int32(4)
	goto L29
L29:
	;
	v101 = v64 + v100
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4))) = v102 - v94
	v105 = v69 - v62
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v107 = v66 - v89
	v108 = F_writev(m, v106, v91, v107)
	mBase = m.M
	if v105 != v108 {
		v62 = v108
		v64 = v91
		v66 = v107
		v69 = v105
		goto L15
	} else {
		goto L30
	}
L30:
	;
	goto L16
}
func F_safe_net_field_length_ll(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v14 int64
	_ = v14
	var v28 int64
	_ = v28
	var v35 int64
	_ = v35
	var v38 int64
	_ = v38
	var v50 int64
	_ = v50
	if l1 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
		return int64(0)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
		if base.Ui32(v8) <= base.Ui32(int32(250)) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7 + int32(1)
			v14 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
			return v14
		} else {
			switch v8 - int32(251) {
			case 0:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7 + int32(1)
				return int64(4294967295)
			case 1:
				if base.Ui32(l1) < base.Ui32(int32(3)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
					return int64(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7 + int32(3)
					v28 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1, 2))))
					return v28
				}
			case 2:
				if base.Ui32(l1) < base.Ui32(int32(4)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
					return int64(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7 + int32(4)
					v35 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1, 2))))
					v38 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(3))), 0, 1))))
					return v35 | v38<<(uint(int64(16))%64)
				}
			default:
				if base.Ui32(l1) < base.Ui32(int32(9)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
					return int64(0)
				} else {
					if v8 != int32(254) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
						return int64(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v7 + int32(9)
						v50 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1, 8)))
						return v50
					}
				}
			}
		}
	}
}
func F_set_stmt_errmsg(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v3
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 95, 1))))
	if v5 != 0 {
		v10 = F___stpcpy(m, l0+int32(184), l1+int32(95))
		mBase = m.M
	} else {
	}
	v15 = F___stpcpy(m, l0+int32(696), l1+int32(607))
	mBase = m.M
	return
}
func F_set_table_bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v126 int32
	_ = v126
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v160 int32
	_ = v160
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v259 int32
	_ = v259
	var v268 int32
	_ = v268
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v18 = l0 + int32(20)
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v22 = v18 + int32(base.Ui32(v19)>>(uint(int32(3))%32))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	v24 = int32(1)
	v26 = v19 & int32(7)
	v28 = v23 | v24<<(uint(v26)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))) = uint8(v28)
	v31 = l1 + v24
	if l3 == int32(0) {
		v148 = v19
		v149 = v31
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l2 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L2:
	;
	if base.Ui32(v19) < base.Ui32(int32(192)) {
		v148 = v19
		v149 = v31
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if v19&int32(32) == int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v148 = v19<<(uint(int32(6))%32)&int32(1984) | v44&int32(63)
	v149 = l1 + int32(2)
	goto L1
L5:
	;
	goto L6
L6:
	;
	if v19&int32(16) == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v55 = int32(63)
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v148 = v54&v55 | (v19<<(uint(int32(12))%32)&int32(61440) | v61&v55<<(uint(int32(6))%32))
	v149 = l1 + int32(3)
	goto L1
L8:
	;
	goto L9
L9:
	;
	if v19&int32(8) == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	v75 = int32(63)
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v148 = v74&v75 | (v77&v75<<(uint(int32(12))%32) | v26<<(uint(int32(18))%32) | v85&v75<<(uint(int32(6))%32))
	v149 = l1 + int32(4)
	goto L1
L11:
	;
	goto L12
L12:
	;
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	v95 = int32(63)
	v96 = v94 & v95
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
	v99 = v97 & v95
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
	v102 = v100 & v95
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	v105 = v103 & v95
	if v19&int32(4) == int32(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v148 = v19<<(uint(int32(24))%32)&int32(50331648) | v105<<(uint(int32(18))%32) | v102<<(uint(int32(12))%32) | v99<<(uint(int32(6))%32) | v96
	v149 = l1 + int32(5)
	goto L1
L14:
	;
	goto L15
L15:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
	v142 = int32(6)
	v148 = v126&int32(63) | (v19<<(uint(int32(30))%32)&int32(1073741824) | v105<<(uint(int32(24))%32) | v102<<(uint(int32(18))%32) | v99<<(uint(int32(12))%32) | v96<<(uint(v142)%32))
	v149 = l1 + v142
	goto L1
L16:
	;
	m.G0 = v15 + int32(16)
	return v149
L17:
	;
	if l3|l4 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v160 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v148)>>(uint(int32(6))%32))&int32(33554430))), 16104128, 2))))
	v170 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160<<(uint(int32(8))%32)+int32(16121536)+v148&int32(127)<<(uint(int32(1))%32))), 0, 2))))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170*int32(12)+int32(16085360))), 4, 4)))
	v176 = v175 + v148
	if l3 != 0 {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+v148)), 256, 1))))
	v326 = v18 + int32(base.Ui32(v323)>>(uint(int32(3))%32))
	v327 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	v332 = v327 | int32(1)<<(uint(v323&int32(7))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))) = uint8(v332)
	goto L16
L21:
	;
	v178 = v15 + int32(10)
	v179 = int32(0)
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16073512, 0, 4)))
	if v184 == v179 {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(int32(255)) < base.Ui32(v176) {
		goto L16
	} else {
		goto L49
	}
L24:
	;
	v298 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 10, 1))))
	v301 = v18 + int32(base.Ui32(v298)>>(uint(int32(3))%32))
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))))
	v307 = v302 | int32(1)<<(uint(v298&int32(7))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 1))) = uint8(v307)
	goto L16
L25:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288<<(uint(int32(2))%32))), 16073520, 4)))
	v294 = v293 | v285
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 1))) = uint8(v294)
	goto L24
L26:
	;
	v285 = v176
	v287 = v178
	v288 = int32(0)
	goto L25
L27:
	;
	goto L28
L28:
	;
	v191 = int32(16073488)
	v193 = v179
	goto L33
L29:
	;
	v241 = v232
	v243 = v234
	v245 = v236
	goto L46
L30:
	;
	v285 = v176
	v287 = v203
	v288 = int32(0)
	goto L25
L31:
	;
	v210 = v207 & int32(3)
	if v210 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L32:
	;
	v203 = v178 + v193
	if v193 == int32(0) {
		goto L30
	} else {
		goto L37
	}
L33:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	if v176 <= v195 {
		goto L32
	} else {
		goto L35
	}
L34:
	;
	v206 = v178 + v184
	v207 = v184
	goto L31
L35:
	;
	v200 = v193 + int32(1)
	if v184 != v200 {
		v191 = v191 + int32(4)
		v193 = v200
		goto L33
	} else {
		goto L36
	}
L36:
	;
	goto L34
L37:
	;
	v206 = v203
	v207 = v193
	goto L31
L38:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v207) {
		goto L29
	} else {
		goto L45
	}
L39:
	;
	v232 = v176
	v234 = v206
	v236 = v207
	goto L38
L40:
	;
	goto L41
L41:
	;
	v213 = v176
	v215 = v206
	v217 = v207
	v218 = v210
	goto L42
L42:
	;
	v222 = v213&int32(63) | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 0, 1))) = uint8(v222)
	v224 = int32(1)
	v225 = v217 - v224
	v227 = int32(base.Ui32(v213) >> (uint(int32(6)) % 32))
	v229 = v215 - v224
	v231 = v218 - v224
	if v231 != 0 {
		v213 = v227
		v215 = v229
		v217 = v225
		v218 = v231
		goto L42
	} else {
		goto L44
	}
L43:
	;
	v232 = v227
	v234 = v229
	v236 = v225
	goto L38
L44:
	;
	goto L43
L45:
	;
	v285 = v232
	v287 = v178
	v288 = v207
	goto L25
L46:
	;
	v247 = int32(63)
	v249 = int32(128)
	v250 = v241&v247 | v249
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 1))) = uint8(v250)
	v259 = int32(base.Ui32(v241)>>(uint(int32(6))%32))&v247 | v249
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243-int32(1))), 0, 1))) = uint8(v259)
	v268 = int32(base.Ui32(v241)>>(uint(int32(12))%32))&v247 | v249
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243-int32(2))), 0, 1))) = uint8(v268)
	v277 = int32(base.Ui32(v241)>>(uint(int32(18))%32))&v247 | v249
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243-int32(3))), 0, 1))) = uint8(v277)
	v279 = int32(4)
	v282 = int32(base.Ui32(v241) >> (uint(int32(24)) % 32))
	v284 = v245 - v279
	if v284 != 0 {
		v241 = v282
		v243 = v243 - v279
		v245 = v284
		goto L46
	} else {
		goto L48
	}
L47:
	;
	v285 = v282
	v287 = v178
	v288 = v207
	goto L25
L48:
	;
	goto L47
L49:
	;
	v313 = v18 + int32(base.Ui32(v176)>>(uint(int32(3))%32))
	v314 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))))
	v319 = v314 | int32(1)<<(uint(v176&int32(7))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 1))) = uint8(v319)
	goto L16
}
func F_setbuf(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v6 | int32(64)
	return
}
func F_srv_master_callback(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v28 int64
	_ = v28
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int64
	_ = v129
	var v130 int64
	_ = v130
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v147 int64
	_ = v147
	var v150 int32
	_ = v150
	var v151 int64
	_ = v151
	var v153 int64
	_ = v153
	var v162 int64
	_ = v162
	var v164 int64
	_ = v164
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int64
	_ = v199
	var v200 int64
	_ = v200
	var v208 int64
	_ = v208
	var v211 int64
	_ = v211
	var v214 int64
	_ = v214
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v237 int64
	_ = v237
	var v239 int64
	_ = v239
	var v242 int64
	_ = v242
	var v249 int64
	_ = v249
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v267 int32
	_ = v267
	var v269 int64
	_ = v269
	var v271 int64
	_ = v271
	var v274 int64
	_ = v274
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v296 int64
	_ = v296
	var v297 int64
	_ = v297
	var v305 int64
	_ = v305
	var v308 int64
	_ = v308
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v332 int32
	_ = v332
	var v334 int64
	_ = v334
	var v336 int64
	_ = v336
	var v339 int64
	_ = v339
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v362 int64
	_ = v362
	var v364 int64
	_ = v364
	var v367 int64
	_ = v367
	var v374 int32
	_ = v374
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v387 int64
	_ = v387
	var v388 int64
	_ = v388
	var v396 int64
	_ = v396
	var v399 int64
	_ = v399
	var v403 int32
	_ = v403
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v465 int64
	_ = v465
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v476 int32
	_ = v476
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v494 int32
	_ = v494
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744388, 0, 4)))
	if v11 < int32(2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v61 = base.I64_div_u_s(v44+v43*int64(1000000000), int64(1000000000))
	v62 = base.I32_wrap_i64(v61)
	v65 = int32(1)
	v69 = int32(base.Ui32(v62&int32(65535)-v65)>>(uint(int32(31))%32)) | v62
	v70 = int32(0)
	base.AtomicStore32_16(m, int32(18740032), v70, v69)
	v74 = base.AtomicLoad32_8u(m, int32(27584905), v70)
	if v74 != v65 {
		goto L14
	} else {
		goto L15
	}
L2:
	;
	v15 = int32(0)
	v16 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v16&int32(8192) == v15 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8790103), int32(8701563), int32(1323))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L12
	} else {
		goto L13
	}
L5:
	;
	goto L8
L6:
	;
	v21 = int32(27565096)
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565096, 0, 8)))
	v25 = v23 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565096, 0, 8))) = v25
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565104, 0, 8)))
	if v23 < v28 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565104, 0, 8))) = v25
	goto L5
L8:
	;
	v37 = m.G0
	v38 = int32(16)
	v39 = v37 - v38
	m.G0 = v39
	v42 = F___clock_gettime(m, int32(1), v39)
	mBase = m.M
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 8)))
	v44 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 4))))
	m.G0 = v39 + v38
	goto L11
L11:
	;
	goto L1
L12:
	;
	return
L13:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L14:
	;
	v123 = m.G0
	v124 = int32(16)
	v125 = v123 - v124
	m.G0 = v125
	v128 = F___clock_gettime(m, int32(1), v125)
	mBase = m.M
	v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 8)))
	v130 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 8, 4))))
	m.G0 = v125 + v124
	goto L31
L15:
	;
	v79 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27584908), int32(0), 4)))))
	if v79 != 0 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	v82 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27743688), int32(0), 4)))))
	if v82 != 0 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619044, 0, 1))))
	if v84 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v90 = int32(0)
	goto L22
L19:
	;
	goto L20
L20:
	;
	v111 = base.AtomicRmwAdd32(m, int32(0), int32(27743688), int32(1))
	if v111 != 0 {
		goto L14
	} else {
		goto L29
	}
L21:
	;
	if base.B2i32(v95 != int32(0)) == int32(0) {
		goto L14
	} else {
		goto L28
	}
L22:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(18654440))), 0, 4)))
	if v95 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L21
L24:
	;
	if v90 != int32(16256) {
		v90 = v90 + int32(128)
		goto L22
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	goto L23
L27:
	;
	goto L26
L28:
	;
	goto L20
L29:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619116, 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	m.T0[v116].(func(*base.Module, int32, int32))(m, v113, int32(27743352))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L12
	} else {
		goto L30
	}
L30:
	;
	goto L14
L31:
	;
	v140 = m.G0
	v142 = v140 - int32(16)
	m.G0 = v142
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 8, 8))) = int64(0)
	v147 = int64(1000000000)
	v150 = F___wasi_clock_time_get(m, int32(0), v147, v142+int32(8))
	mBase = m.M
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 8, 8)))
	v153 = base.I64_div_u_s(v151, v147)
	goto L34
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740932, 0, 4))) = int32(8598423)
	v162 = base.I64_div_u_s(v130+v129*int64(1000000000), int64(1000))
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27743760, 0, 8)))
	goto L36
L34:
	;
	goto L35
L35:
	;
	m.G0 = v142 + int32(16)
	goto L32
L36:
	;
	v168 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619100, 0, 4)))
	if base.F64_ge(base.F64_convert_i64_s(v153-v164), base.F64_convert_i32_u(v168)) != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	F__Z24log_buffer_flush_to_diskb(m, int32(1))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L12
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	v183 = int32(0)
	v184 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v184&int32(131072) == v183 {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27743760, 0, 8))) = v153
	v176 = int32(27742904)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742904, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742904, 0, 4))) = v178 + int32(1)
	goto L39
L41:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741056, 0, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743692, 0, 4)))
	if v216 != v218 {
		goto L48
	} else {
		goto L49
	}
L42:
	;
	v214 = v162
	goto L41
L43:
	;
	goto L44
L44:
	;
	v193 = m.G0
	v194 = int32(16)
	v195 = v193 - v194
	m.G0 = v195
	v198 = F___clock_gettime(m, int32(1), v195)
	mBase = m.M
	v199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 8)))
	v200 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4))))
	m.G0 = v195 + v194
	goto L45
L45:
	;
	v208 = base.I64_div_u_s(v200+v199*int64(1000000000), int64(1000))
	v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565480, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565480, 0, 8))) = v208 - v162 + v211
	v214 = v208
	goto L41
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740932, 0, 4))) = int32(8603222)
	return
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740932, 0, 4))) = int32(8533889)
	v417 = int32(18740864)
	goto L77
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27743692, 0, 4))) = v216
	v222 = int32(27742896)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742896, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742896, 0, 4))) = v224 + int32(1)
	v229 = int32(0)
	v230 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v230&int32(32768) == v229 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L50
L50:
	;
	v319 = int32(27742900)
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742900, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27742900, 0, 4))) = v321 + int32(1)
	v326 = int32(0)
	v327 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v327&int32(65536) == v326 {
		goto L64
	} else {
		goto L65
	}
L51:
	;
	v249 = base.I64_rem_u_s(v214, int64(47000000))
	if v249 != int64(0) {
		goto L54
	} else {
		goto L55
	}
L52:
	;
	v235 = int32(27565288)
	v237 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565288, 0, 8)))
	v239 = v237 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565288, 0, 8))) = v239
	v242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565296, 0, 8)))
	if v237 < v242 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565296, 0, 8))) = v239
	goto L51
L54:
	;
	v314 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 27742896, 0, 2))))
	if v314&int32(1023) == int32(0) {
		goto L47
	} else {
		goto L63
	}
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740932, 0, 4))) = int32(8450827)
	v256 = F__ZN10dict_sys_t15evict_table_LRUEb(m, int32(1))
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L12
	} else {
		goto L57
	}
L56:
	;
	v280 = int32(0)
	v281 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v281&int32(262144) == v280 {
		goto L54
	} else {
		goto L61
	}
L57:
	;
	if v256 == int32(0) {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v261 = int32(0)
	v262 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v262&int32(524288) == v261 {
		goto L56
	} else {
		goto L59
	}
L59:
	;
	v267 = int32(27565672)
	v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565672, 0, 8)))
	v271 = v269 + base.I64_extend_i32_u(v256)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565672, 0, 8))) = v271
	v274 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565680, 0, 8)))
	if v271 <= v274 {
		goto L56
	} else {
		goto L60
	}
L60:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565680, 0, 8))) = v271
	goto L56
L61:
	;
	v290 = m.G0
	v291 = int32(16)
	v292 = v290 - v291
	m.G0 = v292
	v295 = F___clock_gettime(m, int32(1), v292)
	mBase = m.M
	v296 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 0, 8)))
	v297 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v292)), 8, 4))))
	m.G0 = v292 + v291
	goto L62
L62:
	;
	v305 = base.I64_div_u_s(v297+v296*int64(1000000000), int64(1000))
	v308 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565576, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565576, 0, 8))) = v305 - v214 + v308
	goto L54
L63:
	;
	goto L46
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18740932, 0, 4))) = int32(8450827)
	v349 = F__ZN10dict_sys_t15evict_table_LRUEb(m, int32(0))
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L12
	} else {
		goto L68
	}
L65:
	;
	v332 = int32(27565384)
	v334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565384, 0, 8)))
	v336 = v334 + int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565384, 0, 8))) = v336
	v339 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565392, 0, 8)))
	if v334 < v339 {
		goto L64
	} else {
		goto L66
	}
L66:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565392, 0, 8))) = v336
	goto L64
L67:
	;
	v374 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v374&int32(262144) != 0 {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	if v349 == int32(0) {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v354 = int32(0)
	v355 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27567300), int32(0), 4)))))
	if v355&int32(1048576) == v354 {
		goto L67
	} else {
		goto L70
	}
L70:
	;
	v360 = int32(27565768)
	v362 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565768, 0, 8)))
	v364 = v362 + base.I64_extend_i32_u(v349)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565768, 0, 8))) = v364
	v367 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565776, 0, 8)))
	if v364 <= v367 {
		goto L67
	} else {
		goto L71
	}
L71:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565776, 0, 8))) = v364
	goto L67
L72:
	;
	v381 = m.G0
	v382 = int32(16)
	v383 = v381 - v382
	m.G0 = v383
	v386 = F___clock_gettime(m, int32(1), v383)
	mBase = m.M
	v387 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 8)))
	v388 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 8, 4))))
	m.G0 = v383 + v382
	goto L75
L73:
	;
	goto L74
L74:
	;
	v403 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27742900, 0, 1))))
	if v403&int32(15) != 0 {
		goto L46
	} else {
		goto L76
	}
L75:
	;
	v396 = base.I64_div_u_s(v388+v387*int64(1000000000), int64(1000))
	v399 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565576, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27565576, 0, 8))) = v396 - v214 + v399
	goto L74
L76:
	;
	goto L47
L77:
	;
	v422 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v417, int32(12), 4)))))
	if v422 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L46
L79:
	;
	v494 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v417, int32(8), 4)))))
	if v494 != 0 {
		v417 = v494
		goto L77
	} else {
		goto L97
	}
L80:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 0, 4)))
	if v425 == int32(0) {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417)), 4, 4)))
	v431 = v428 + v425<<(uint(int32(4))%32)
	v435 = v428
	goto L82
L82:
	;
	v441 = base.AtomicLoad32_8u(m, v435, int32(0))
	if v441 != 0 {
		goto L84
	} else {
		goto L85
	}
L83:
	;
	goto L79
L84:
	;
	v483 = v435 + int32(16)
	if v483 != v431 {
		v435 = v483
		goto L82
	} else {
		goto L96
	}
L85:
	;
	v442 = int32(1)
	v444 = base.AtomicRmwXchg32_8u(m, v435, int32(0), v442)
	if v444&v442 != 0 {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	v447 = int32(0)
	v449 = base.AtomicRmwXchg32_8u(m, v435, int32(1), v447)
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 4, 4)))
	if v450 == v447 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v472 = int32(0)
	base.AtomicStore32_8(m, v435, v472, v472)
	v476 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v417, int32(12), 4)))))
	if v476 == v472 {
		goto L79
	} else {
		goto L94
	}
L88:
	;
	if v449&int32(1) != 0 {
		goto L87
	} else {
		goto L89
	}
L89:
	;
	if v450 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 4, 4))) = int32(0)
	v471 = base.AtomicRmwSub32(m, v417, int32(12), int32(1))
	goto L87
L91:
	;
	F_dlfree(m, v450)
	mBase = m.M
	goto L90
L92:
	;
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v458 == int32(0) {
		goto L91
	} else {
		goto L93
	}
L93:
	;
	v462 = F_malloc_usable_size(m, v450)
	mBase = m.M
	v465 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v462))
	goto L91
L94:
	;
	v480 = v435 + int32(16)
	if v480 != v431 {
		v435 = v480
		goto L82
	} else {
		goto L95
	}
L95:
	;
	goto L79
L96:
	;
	goto L83
L97:
	;
	goto L78
}
func F_strerror_r(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v8 == int32(0) {
		v12 = int32(18769992)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v12
		v15 = v12
	} else {
		v15 = v8
	}
	v17 = l0 >> (uint(int32(31)) % 32)
	v19 = l0 ^ v17 - v17
	if base.Ui32(v19) <= base.Ui32(int32(79)) {
		v23 = v19
	} else {
		v23 = int32(0)
	}
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23<<(uint(int32(1))%32))), 8390192, 2))))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v30 = F___lctrans_impl(m, v26+int32(8388608), v29)
	mBase = m.M
	v31 = F_strlen(m, v30)
	mBase = m.M
	if base.Ui32(l2) <= base.Ui32(v31) {
		if l2 == int32(0) {
			v49 = int32(68)
			return v49
		} else {
			v37 = l2 - int32(1)
			if v37 != 0 {
				base.MemoryCopy(m, l1, v30, v37)
			} else {
			}
			v40 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v37)), 0, 1))) = uint8(v40)
			return int32(68)
		}
	} else {
		v45 = v31 + int32(1)
		if v45 != 0 {
			base.MemoryCopy(m, l1, v30, v45)
		} else {
		}
		v49 = int32(0)
		return v49
	}
}
func F_strncat(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	v6 = F_strlen(m, l0)
	mBase = m.M
	v7 = v6 + l0
	if l2 == int32(0) {
		v28 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v30 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))) = uint8(v30)
	return l0
L2:
	;
	v11 = l1
	v12 = l2
	v13 = v7
	goto L3
L3:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
	if v15 == int32(0) {
		v28 = v13
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v28 = v20
	goto L1
L5:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v15)
	v19 = int32(1)
	v20 = v13 + v19
	v24 = v12 - v19
	if v24 != 0 {
		v11 = v11 + v19
		v12 = v24
		v13 = v20
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
}
func F_strncmp(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	if l2 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v10 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	return v44 - v46
L5:
	;
	v42 = l1
	v44 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v14 = int32(1)
	v18 = l0 + v14
	v19 = l1
	v20 = l2 - v14
	v21 = v10
	goto L9
L8:
	;
	v42 = v38
	v44 = v40
	goto L4
L9:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if v21 != v23 {
		v38 = v19
		v40 = v21
		goto L8
	} else {
		goto L11
	}
L10:
	;
	v38 = v32
	v40 = int32(0)
	goto L8
L11:
	;
	if v23 == int32(0) {
		v38 = v19
		v40 = v21
		goto L8
	} else {
		goto L12
	}
L12:
	;
	if v20 == int32(0) {
		v38 = v19
		v40 = v21
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v29 = int32(1)
	v32 = v19 + v29
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v33 != 0 {
		v18 = v18 + v29
		v19 = v32
		v20 = v20 - v29
		v21 = v33
		goto L9
	} else {
		goto L14
	}
L14:
	;
	goto L10
}
func F_strtoul(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v39 int64
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	v6 = m.G0
	v8 = v6 - int32(144)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(-1)
	v15 = v8 + int32(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 104, 8))) = int64(0)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 8))) = base.I64_extend_i32_s(v20 - v21)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 100, 4))) = v25
	v39 = F___intscan(m, v8+int32(8), l2, int32(1), int64(4294967295))
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		return int32(0)
	} else {
		if l1 != 0 {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 120, 4)))
			v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v43 + (l0 + (v44 - v45))
		} else {
		}
		m.G0 = v8 + int32(144)
		return base.I32_wrap_i64(v39)
	}
}
func F_struct_end_eos(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v3 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-3)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3+v7<<(uint(int32(2))%32))), 0, 4)))
		v12 = int32(1) << (uint(v11) % 32)
		if v12&int32(919) != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-3)
		} else {
			if v12&int32(40) == int32(0) {
			} else {
				for {
					continue
				}
			}
		}
	}
	return int32(1)
}
func F_syntax_error(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-4)
	return int32(1)
}
func F_sysconf(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	if base.Ui32(l0) <= base.Ui32(int32(248)) {
		v12 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0<<(uint(int32(1))%32))), 8962528, 2))))
		if v12 != 0 {
			if int32(-2) < v12 {
				v40 = v12
			} else {
				switch v12&int32(255) - int32(1) {
				case 0:
					v40 = int32(200809)
				case 1:
					v40 = int32(131072)
				default:
					v40 = v12
				case 3:
					v40 = int32(65536)
				case 5, 6:
					v28 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = v28
					v32 = m.Wasix_32v1.Thread_parallelism(m, v6+int32(12))
					mBase = m.M
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
					if v32&int32(65535) != 0 {
						v37 = v28
					} else {
						v37 = v36
					}
					v40 = v37
				case 9:
					v40 = int32(0)
				case 10:
					v40 = int32(2147483647)
				}
			}
		} else {
			v14 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(28)
			v40 = int32(-1)
		}
	} else {
		v14 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(28)
		v40 = int32(-1)
	}
	m.G0 = v6 + int32(16)
	return v40
}
