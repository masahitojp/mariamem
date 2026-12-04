package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN16Item_copy_double7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 float64
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v4 != 0 {
		v13 = int32(0)
		return v13
	} else {
		v5 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
		v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))))
		v9 = F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m, l1, v5, v6, int32(18522012), int32(1))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			v13 = l1
			return v13
		}
	}
}
func F__ZN16Item_copy_string11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v9 == v3 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		v18 = F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_(m, int32(30), v13, v14, v15, l1, v7+int32(12))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = l1
			m.G0 = v7 + int32(16)
			return v22
		}
	} else {
		v22 = v3
		m.G0 = v7 + int32(16)
		return v22
	}
}
func F__ZN16Item_func_buffer11Transporter16start_collectionEi(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	v4 = int32(1)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v7 = F__ZN14Gcalc_function17reserve_op_bufferEj(m, v5, v4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v23 = v4
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 28, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v14)), 0, 4))) = int32(268435456) + l1
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v18 + int32(4)
			v23 = int32(0)
		}
		return v23
	}
}
func F__ZN16Item_func_buffer7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 float64
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v47 int32
	_ = v47
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 float64
	_ = v87
	var v88 float64
	_ = v88
	var v90 float64
	_ = v90
	var v91 float64
	_ = v91
	var v93 float64
	_ = v93
	var v94 float64
	_ = v94
	var v96 float64
	_ = v96
	var v97 float64
	_ = v97
	var v99 float64
	_ = v99
	var v100 float64
	_ = v100
	var v103 float64
	_ = v103
	var v104 float64
	_ = v104
	var v107 float64
	_ = v107
	var v108 float64
	_ = v108
	var v109 float64
	_ = v109
	var v110 float64
	_ = v110
	var v112 float64
	_ = v112
	var v113 float64
	_ = v113
	var v114 float64
	_ = v114
	var v116 float64
	_ = v116
	var v117 float64
	_ = v117
	var v118 float64
	_ = v118
	var v120 float64
	_ = v120
	var v122 float64
	_ = v122
	var v130 float64
	_ = v130
	var v132 float64
	_ = v132
	var v139 float64
	_ = v139
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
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
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var __phi461 int32
	_ = __phi461
	var v462 int32
	_ = v462
	var __phi462 int32
	_ = __phi462
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v502 int32
	_ = v502
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var __phi512 int32
	_ = __phi512
	var v513 int32
	_ = v513
	var __phi513 int32
	_ = __phi513
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v535 int32
	_ = v535
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v553 int32
	_ = v553
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v596 int32
	_ = v596
	var v610 int32
	_ = v610
	var v616 int32
	_ = v616
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v630 int32
	_ = v630
	var v634 int32
	_ = v634
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v670 int32
	_ = v670
	var v673 int32
	_ = v673
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v682 int32
	_ = v682
	var v692 int32
	_ = v692
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v703 int32
	_ = v703
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v715 int32
	_ = v715
	var v720 int32
	_ = v720
	var v722 int32
	_ = v722
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v735 int32
	_ = v735
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v767 int32
	_ = v767
	var v774 int32
	_ = v774
	var v775 int32
	_ = v775
	v14 = m.G0
	v16 = v14 - int32(192)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 148, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, v19, l1)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 128, 4)))
	v30 = m.T0[v29].(func(*base.Module, int32) float64)(m, v27)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v33 = l0 + int32(184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 72, 4))) = v33
	v36 = l0 + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 68, 4))) = v36
	v38 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4))) = v38
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 172, 1))) = uint8(v38)
	if base.F64_gt(v30, float64(0)) != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v47 = int32(268435456)
	goto L6
L5:
	;
	v47 = int32(1073741824)
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 164, 4))) = v47
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 160, 4))) = int32(0)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 88, 8))) = v30
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 76, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 4))) = int32(16459456)
	v56, v56__h = 0xffefffffffffffff, 0xffefffffffffffff
	base.Simd_p_v128_store(m, v16, int32(32), v56, v56__h)
	v59, v59__h = 0x7fefffffffffffff, 0x7fefffffffffffff
	base.Simd_p_v128_store(m, v16, int32(16), v59, v59__h)
	v62 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v62)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 74, 1))))
	if v66 != 0 {
		v722 = v38
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 48, 4)))
	if v732 != 0 {
		goto L226
	} else {
		goto L227
	}
L8:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 4, 4)))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 74, 1))))
	if v68 != 0 {
		v722 = v38
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
	v73 = F__ZN8Geometry9constructEP15Geometry_bufferPKcj(m, v16+int32(180), v71, v72)
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	if v73 == int32(0) {
		v722 = v38
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 40, 4)))
	v83 = m.T0[v82].(func(*base.Module, int32, int32, int32) int32)(m, v73, v16+int32(16), v16+int32(12))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	if v83 != 0 {
		v722 = v38
		goto L7
	} else {
		goto L13
	}
L13:
	;
	if base.F64_gt(v30, float64(0)) != 0 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v720 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v720)
	v722 = v715
	goto L7
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(18521900)
	v692 = int32(4)
	v696 = F__ZN13Binary_string7reserveEmm(m, l1+v692, v692, int32(512))
	mBase = m.M
	v697 = m.ExcPending
	if v697 != 0 {
		goto L1
	} else {
		goto L221
	}
L16:
	;
	v112 = float64(0.01)
	v113 = base.F64_abs(v107)
	v114 = base.F64_abs(v109)
	if base.F64_gt(v113, v114) != 0 {
		goto L23
	} else {
		goto L24
	}
L17:
	;
	v87 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8)))
	v88 = base.F64_sub(v87, v30)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = v88
	v90 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
	v91 = base.F64_sub(v90, v30)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8))) = v91
	v93 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8)))
	v94 = base.F64_add(v30, v93)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8))) = v94
	v96 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 8)))
	v97 = base.F64_add(v30, v96)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 8))) = v97
	v107 = v88
	v108 = v91
	v109 = v94
	v110 = v97
	goto L16
L18:
	;
	goto L19
L19:
	;
	v99 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8)))
	v100 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 8)))
	if base.F64_gt(v99, base.F64_add(v30, v100)) != 0 {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v103 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8)))
	v104 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 8)))
	if base.F64_gt(v103, base.F64_add(v30, v104)) != 0 {
		goto L15
	} else {
		goto L21
	}
L21:
	;
	v107 = v99
	v108 = v103
	v109 = v100
	v110 = v104
	goto L16
L22:
	;
	if base.F64_lt(base.F64_abs(v30), float64(1e-11)) != 0 {
		v715 = v22
		goto L14
	} else {
		goto L38
	}
L23:
	;
	v116 = v113
	goto L25
L24:
	;
	v116 = v114
	goto L25
L25:
	;
	v117 = base.F64_abs(v108)
	v118 = base.F64_abs(v110)
	if base.F64_gt(v117, v118) != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v120 = v117
	goto L28
L27:
	;
	v120 = v118
	goto L28
L28:
	;
	if base.F64_gt(v116, v120) != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v122 = v116
	goto L31
L30:
	;
	v122 = v120
	goto L31
L31:
	;
	if base.F64_gt(v122, float64(0.01)) != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v130 = v112
	goto L35
L33:
	;
	v139 = v112
	goto L34
L34:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 32, 8))) = base.F64_div(base.F64_div(float64(1e+18), v139), float64(10))
	goto L22
L35:
	;
	v132 = base.F64_mul(v130, float64(10))
	if base.F64_lt(v132, v122) != 0 {
		v130 = v132
		goto L35
	} else {
		goto L37
	}
L36:
	;
	v139 = v132
	goto L34
L37:
	;
	goto L36
L38:
	;
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 116, 4)))
	v152 = m.T0[v151].(func(*base.Module, int32, int32) int32)(m, v73, v16+int32(48))
	mBase = m.M
	v153 = m.ExcPending
	if v153 != 0 {
		goto L1
	} else {
		goto L39
	}
L39:
	;
	if v152 != 0 {
		v722 = v38
		goto L7
	} else {
		goto L40
	}
L40:
	;
	v154 = int32(0)
	v166 = m.G0
	v168 = v166 - int32(768)
	m.G0 = v168
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4))) = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 44, 4))) = v154
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 48, 4)))
	if v176 < int32(2) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	v651 = F__ZN14Gcalc_function12alloc_statesEv(m, v33)
	mBase = m.M
	v652 = m.ExcPending
	if v652 != 0 {
		goto L1
	} else {
		goto L213
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4))) = v596
	if v596 != 0 {
		goto L195
	} else {
		goto L196
	}
L43:
	;
	v596 = v175
	goto L42
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 8, 4))) = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 4, 4))) = v176
	v183 = v168
	v184 = v175
	v187 = v176
	goto L46
L46:
	;
	if int32(4) <= v187 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v198 = v183
	v202 = v187
	goto L51
L49:
	;
	v228 = v183
	v232 = v187
	goto L50
L50:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4)))
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 48, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 48, 4)))
	if v242 != v243 {
		v259 = v243
		v260 = v242
		goto L58
	} else {
		goto L59
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(20))), 0, 4))) = int32(0)
	v217 = int32(base.Ui32(v202) >> (uint(int32(1)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+int32(16))), 0, 4))) = v217
	v219 = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v219)), 0, 4))) = v202 - v217
	v224 = v198 + int32(12)
	if v219 <= v217 {
		v198 = v224
		v202 = v217
		goto L51
	} else {
		goto L53
	}
L52:
	;
	v228 = v224
	v232 = v217
	goto L50
L53:
	;
	goto L52
L54:
	;
	if v232 == int32(2) {
		goto L74
	} else {
		goto L75
	}
L55:
	;
	v276 = v240
	v277 = v184
	goto L54
L56:
	;
	v276 = v184
	v277 = v240
	goto L54
L57:
	;
	if int32(0) <= v249 {
		goto L55
	} else {
		goto L72
	}
L58:
	;
	if base.Ui32(v259) < base.Ui32(v260) {
		goto L67
	} else {
		goto L68
	}
L59:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 52, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 52, 4)))
	if v245 != v246 {
		v259 = v246
		v260 = v245
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 40, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 40, 4)))
	if v248 == v249 {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 44, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 44, 4)))
	if v251 == v252 {
		goto L55
	} else {
		goto L64
	}
L62:
	;
	v254 = v249
	v255 = v248
	goto L63
L63:
	;
	if base.Ui32(v255) <= base.Ui32(v254) {
		goto L57
	} else {
		goto L65
	}
L64:
	;
	v254 = v252
	v255 = v251
	goto L63
L65:
	;
	if v248 < int32(0) {
		goto L55
	} else {
		goto L66
	}
L66:
	;
	goto L56
L67:
	;
	if v242 < int32(0) {
		goto L55
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	if v243 < int32(0) {
		goto L56
	} else {
		goto L71
	}
L70:
	;
	goto L56
L71:
	;
	goto L55
L72:
	;
	goto L56
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4))) = int32(0)
	v372 = v228
	v378 = v366
	goto L114
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4))) = v276
	v361 = v276
	v366 = v277
	v368 = v241
	goto L73
L75:
	;
	goto L76
L76:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 48, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 48, 4)))
	if v284 != v285 {
		v301 = v284
		v302 = v285
		goto L81
	} else {
		goto L82
	}
L77:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4))) = v352
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = v351
	v361 = v351
	v366 = v356
	v368 = v358
	goto L73
L78:
	;
	v351 = v241
	v352 = v276
	v356 = v277
	goto L77
L79:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 48, 4)))
	if v314 != v285 {
		v330 = v314
		v331 = v285
		goto L99
	} else {
		goto L100
	}
L80:
	;
	if int32(0) <= v291 {
		goto L78
	} else {
		goto L95
	}
L81:
	;
	if base.Ui32(v302) < base.Ui32(v301) {
		goto L90
	} else {
		goto L91
	}
L82:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 52, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 52, 4)))
	if v287 != v288 {
		v301 = v287
		v302 = v288
		goto L81
	} else {
		goto L83
	}
L83:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 40, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 40, 4)))
	if v290 == v291 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 44, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 44, 4)))
	if v293 == v294 {
		goto L78
	} else {
		goto L87
	}
L85:
	;
	v296 = v291
	v297 = v290
	goto L86
L86:
	;
	if base.Ui32(v297) <= base.Ui32(v296) {
		goto L80
	} else {
		goto L88
	}
L87:
	;
	v296 = v294
	v297 = v293
	goto L86
L88:
	;
	if v290 < int32(0) {
		goto L78
	} else {
		goto L89
	}
L89:
	;
	goto L79
L90:
	;
	if v284 < int32(0) {
		goto L78
	} else {
		goto L93
	}
L91:
	;
	goto L92
L92:
	;
	if v285 < int32(0) {
		goto L79
	} else {
		goto L94
	}
L93:
	;
	goto L79
L94:
	;
	goto L78
L95:
	;
	goto L79
L96:
	;
	v351 = v276
	v352 = v241
	v356 = v277
	goto L77
L97:
	;
	v351 = v276
	v352 = v277
	v356 = v241
	goto L77
L98:
	;
	if int32(0) <= v320 {
		goto L96
	} else {
		goto L113
	}
L99:
	;
	if base.Ui32(v331) < base.Ui32(v330) {
		goto L108
	} else {
		goto L109
	}
L100:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 52, 4)))
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 52, 4)))
	if v316 != v317 {
		v330 = v316
		v331 = v317
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 40, 4)))
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 40, 4)))
	if v320 == v319 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 44, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 44, 4)))
	if v322 == v323 {
		goto L96
	} else {
		goto L105
	}
L103:
	;
	v325 = v319
	v326 = v320
	goto L104
L104:
	;
	if base.Ui32(v325) <= base.Ui32(v326) {
		goto L98
	} else {
		goto L106
	}
L105:
	;
	v325 = v322
	v326 = v323
	goto L104
L106:
	;
	if v319 < int32(0) {
		goto L96
	} else {
		goto L107
	}
L107:
	;
	goto L97
L108:
	;
	if v314 < int32(0) {
		goto L96
	} else {
		goto L111
	}
L109:
	;
	goto L110
L110:
	;
	if v285 < int32(0) {
		goto L97
	} else {
		goto L112
	}
L111:
	;
	goto L97
L112:
	;
	goto L96
L113:
	;
	goto L97
L114:
	;
	v385 = v372 - int32(12)
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 8, 4)))
	if v386 != int32(1) {
		goto L116
	} else {
		goto L117
	}
L116:
	;
	if v386 != 0 {
		v596 = v378
		goto L42
	} else {
		goto L119
	}
L117:
	;
	goto L118
L118:
	;
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 48, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 48, 4)))
	if v397 != v398 {
		v417 = v397
		v418 = v398
		goto L122
	} else {
		goto L123
	}
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 4))) = v378
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 8, 4))) = int32(1)
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372-int32(8))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 4, 4))) = v394
	v183 = v372
	v184 = v368
	v187 = v394
	goto L46
L120:
	;
	v440 = base.B2i32(v438 <= int32(0))
	if v438 <= int32(0) {
		goto L137
	} else {
		goto L138
	}
L121:
	;
	if int32(0) <= v404 {
		goto L134
	} else {
		goto L135
	}
L122:
	;
	if base.Ui32(v418) < base.Ui32(v417) {
		v438 = v397>>(uint(int32(31))%32) | int32(1)
		goto L120
	} else {
		goto L130
	}
L123:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 52, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 52, 4)))
	if v400 != v401 {
		v417 = v400
		v418 = v401
		goto L122
	} else {
		goto L124
	}
L124:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 40, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 40, 4)))
	if v404 == v403 {
		goto L125
	} else {
		goto L126
	}
L125:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 44, 4)))
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 44, 4)))
	if v407 == v408 {
		v438 = int32(0)
		goto L120
	} else {
		goto L128
	}
L126:
	;
	v410 = v403
	v411 = v404
	goto L127
L127:
	;
	if base.Ui32(v410) <= base.Ui32(v411) {
		goto L121
	} else {
		goto L129
	}
L128:
	;
	v410 = v407
	v411 = v408
	goto L127
L129:
	;
	v438 = v403>>(uint(int32(31))%32) | int32(1)
	goto L120
L130:
	;
	if int32(0) <= v398 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v428 = int32(-1)
	goto L133
L132:
	;
	v428 = int32(1)
	goto L133
L133:
	;
	v438 = v428
	goto L120
L134:
	;
	v433 = int32(-1)
	goto L136
L135:
	;
	v433 = int32(1)
	goto L136
L136:
	;
	v438 = v433
	goto L120
L137:
	;
	v441 = v378
	goto L139
L138:
	;
	v441 = v396
	goto L139
L139:
	;
	if v438 <= int32(0) {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	v442 = v396
	goto L142
L141:
	;
	v442 = v378
	goto L142
L142:
	;
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4)))
	if v443 == int32(0) {
		v576 = v442
		v578 = v441
		goto L143
	} else {
		goto L144
	}
L143:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 0, 4))) = v578
	v372 = v385
	v378 = v442
	goto L114
L144:
	;
	v447 = v442
	v448 = v443
	v449 = v441
	goto L145
L145:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 48, 4)))
	__phi461 = v447
	__phi462 = v448
	v461 = __phi461
	v462 = __phi462
	goto L147
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 0, 4))) = v462
	v372 = v385
	v378 = v442
	goto L114
L147:
	;
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 48, 4)))
	if v473 == v459 {
		goto L152
	} else {
		goto L153
	}
L148:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 4))) = v449
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 4)))
	if v508 != 0 {
		goto L171
	} else {
		goto L172
	}
L149:
	;
	goto L148
L150:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4)))
	if v502 != 0 {
		__phi461 = v462
		__phi462 = v502
		v461 = __phi461
		v462 = __phi462
		goto L147
	} else {
		goto L170
	}
L151:
	;
	v485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 40, 4)))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 40, 4)))
	if v485 == v486 {
		goto L161
	} else {
		goto L162
	}
L152:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 52, 4)))
	v476 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 52, 4)))
	if v475 == v476 {
		goto L151
	} else {
		goto L155
	}
L153:
	;
	v478 = v459
	v479 = v473
	goto L154
L154:
	;
	if base.Ui32(v479) < base.Ui32(v478) {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	v478 = v475
	v479 = v476
	goto L154
L156:
	;
	if int32(0) <= v459 {
		goto L150
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	if v473 < int32(0) {
		goto L150
	} else {
		goto L160
	}
L159:
	;
	goto L149
L160:
	;
	goto L149
L161:
	;
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 44, 4)))
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 44, 4)))
	if v488 == v489 {
		goto L149
	} else {
		goto L164
	}
L162:
	;
	v491 = v485
	v492 = v486
	goto L163
L163:
	;
	if base.Ui32(v492) < base.Ui32(v491) {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	v491 = v488
	v492 = v489
	goto L163
L165:
	;
	if int32(0) <= v485 {
		goto L150
	} else {
		goto L168
	}
L166:
	;
	goto L167
L167:
	;
	if int32(0) <= v486 {
		goto L149
	} else {
		goto L169
	}
L168:
	;
	goto L149
L169:
	;
	goto L150
L170:
	;
	v576 = v462
	v578 = v449
	goto L143
L171:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 48, 4)))
	__phi512 = v508
	__phi513 = v449
	v512 = __phi512
	v513 = __phi513
	goto L174
L172:
	;
	v564 = v449
	goto L173
L173:
	;
	goto L146
L174:
	;
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 48, 4)))
	if v523 != v509 {
		v539 = v509
		v540 = v523
		goto L180
	} else {
		goto L181
	}
L175:
	;
	v564 = v512
	goto L173
L176:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4)))
	if v560 != 0 {
		__phi512 = v560
		__phi513 = v512
		v512 = __phi512
		v513 = __phi513
		goto L174
	} else {
		goto L194
	}
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 4))) = v462
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4)))
	if v553 == int32(0) {
		v576 = v462
		v578 = v512
		goto L143
	} else {
		goto L193
	}
L178:
	;
	if v523 < int32(0) {
		goto L176
	} else {
		goto L192
	}
L179:
	;
	if int32(0) <= v529 {
		goto L177
	} else {
		goto L191
	}
L180:
	;
	if base.Ui32(v539) <= base.Ui32(v540) {
		goto L178
	} else {
		goto L189
	}
L181:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 52, 4)))
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 52, 4)))
	if v525 != v526 {
		v539 = v525
		v540 = v526
		goto L180
	} else {
		goto L182
	}
L182:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 40, 4)))
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 40, 4)))
	if v528 == v529 {
		goto L183
	} else {
		goto L184
	}
L183:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 44, 4)))
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 44, 4)))
	if v531 == v532 {
		goto L177
	} else {
		goto L186
	}
L184:
	;
	v534 = v528
	v535 = v529
	goto L185
L185:
	;
	if base.Ui32(v534) <= base.Ui32(v535) {
		goto L179
	} else {
		goto L187
	}
L186:
	;
	v534 = v531
	v535 = v532
	goto L185
L187:
	;
	if int32(0) <= v528 {
		goto L176
	} else {
		goto L188
	}
L188:
	;
	goto L177
L189:
	;
	if int32(0) <= v509 {
		goto L176
	} else {
		goto L190
	}
L190:
	;
	goto L177
L191:
	;
	goto L176
L192:
	;
	goto L177
L193:
	;
	v447 = v462
	v448 = v553
	v449 = v512
	goto L145
L194:
	;
	goto L175
L195:
	;
	v610 = v596
	goto L198
L196:
	;
	goto L197
L197:
	;
	m.G0 = v168 + int32(768)
	goto L41
L198:
	;
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 12, 4)))
	if v616 != 0 {
		goto L200
	} else {
		goto L201
	}
L199:
	;
	goto L197
L200:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 56, 4))) = int32(0)
	v619 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 12, 4)))
	if v610 == v619 {
		goto L203
	} else {
		goto L204
	}
L201:
	;
	goto L202
L202:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 16, 4)))
	if v625 != 0 {
		goto L206
	} else {
		goto L207
	}
L203:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 12, 4))) = v621
	goto L205
L204:
	;
	goto L205
L205:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v616)), 16, 4))) = int32(0)
	goto L202
L206:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 56, 4))) = int32(0)
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 12, 4)))
	if v610 == v628 {
		goto L209
	} else {
		goto L210
	}
L207:
	;
	goto L208
L208:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v610)), 0, 4)))
	if v634 != 0 {
		v610 = v634
		goto L198
	} else {
		goto L212
	}
L209:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 12, 4))) = v630
	goto L211
L210:
	;
	goto L211
L211:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 16, 4))) = int32(0)
	goto L208
L212:
	;
	goto L199
L213:
	;
	if v651 != 0 {
		v722 = v38
		goto L7
	} else {
		goto L214
	}
L214:
	;
	v654 = l0 + int32(344)
	v655 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 68, 4))) = v655
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 60, 4))) = v655
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 48, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 40, 4))) = v655
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 28, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 44, 4))) = l0 + int32(384)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 36, 4))) = l0 + int32(376)
	goto L215
L215:
	;
	v670 = m.G1
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v670+int32(372))), 0, 4)))
	goto L216
L216:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 372, 4))) = v673 + int32(10404)
	v677 = F__ZN23Gcalc_operation_reducer9count_allEP10Gcalc_heap(m, v654, v36)
	mBase = m.M
	v678 = m.ExcPending
	if v678 != 0 {
		goto L1
	} else {
		goto L217
	}
L217:
	;
	if v677 != 0 {
		v722 = v38
		goto L7
	} else {
		goto L218
	}
L218:
	;
	v681 = F__ZN23Gcalc_operation_reducer10get_resultEP21Gcalc_result_receiver(m, v654, l0+int32(248))
	mBase = m.M
	v682 = m.ExcPending
	if v682 != 0 {
		goto L1
	} else {
		goto L219
	}
L219:
	;
	if v681 != 0 {
		v722 = v38
		goto L7
	} else {
		goto L220
	}
L220:
	;
	goto L15
L221:
	;
	if v696 != 0 {
		v722 = v38
		goto L7
	} else {
		goto L222
	}
L222:
	;
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698+v699)), 0, 4))) = int32(0)
	v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v703 + int32(4)
	v711 = F__ZN8Geometry20create_from_opresultEP15Geometry_bufferP6StringR21Gcalc_result_receiver(m, v16+int32(180), l1, l0+int32(248))
	mBase = m.M
	v712 = m.ExcPending
	if v712 != 0 {
		goto L1
	} else {
		goto L223
	}
L223:
	;
	if v711 == int32(0) {
		v722 = v38
		goto L7
	} else {
		goto L224
	}
L224:
	;
	v715 = l1
	goto L14
L225:
	;
	v767 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4))) = v767
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 8, 4))) = v767
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 60, 4))) = v767
	goto L239
L226:
	;
	v733 = m.G0
	v735 = v733 - int32(16)
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 44, 4)))
	if v736 != 0 {
		goto L229
	} else {
		goto L230
	}
L227:
	;
	goto L228
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 44, 4))) = l0 + int32(168)
	goto L225
L229:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v736)), 0, 4))) = int32(0)
	goto L231
L230:
	;
	goto L231
L231:
	;
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 12, 4))) = v739
	if v739 == int32(0) {
		goto L233
	} else {
		goto L234
	}
L232:
	;
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 0, 4))) = v754
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v735)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 20, 4))) = v756
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 48, 4))) = int32(0)
	goto L228
L233:
	;
	v753 = v735 + int32(12)
	goto L232
L234:
	;
	goto L235
L235:
	;
	v746 = v739
	goto L236
L236:
	;
	v749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v746)), 0, 4)))
	if v749 != 0 {
		v746 = v749
		goto L236
	} else {
		goto L238
	}
L237:
	;
	v753 = v746
	goto L232
L238:
	;
	goto L237
L239:
	;
	v774 = l0 + int32(248)
	v775 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 32, 1))) = uint8(v775)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 8, 4))) = v775
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 36, 8))) = int64(0)
	goto L240
L240:
	;
	m.G0 = v16 + int32(192)
	return v722
}
func F__ZN16Item_func_concatC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v40 int32
	_ = v40
	v5 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 96, 4))) = int32(2)
	v8 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = v8
	v10 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 1))) = uint8(v10)
	v12 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 104, 8))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 92, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 120, 8))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 84, 4))) = v5 + int32(88)
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))))
	v25 = v23 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))) = uint16(v25)
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	v29 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 2))) = uint16(v29)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16538012)
	v35, v35__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v5, int32(132), v35, v35__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 148, 2))) = uint16(v8)
	v40 = v28 | v27
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 70, 2))) = uint16(v40)
	return v5
}
func F__ZN16Item_func_isnull15neg_transformerEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int64
	_ = v27
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v52 int64
	_ = v52
	var v57 int64
	_ = v57
	var v62 int32
	_ = v62
	v5 = m.G0
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(136))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v5
		F__ZSt9terminatev(m)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v8 != 0 {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v20 = F__ZN4ItemC2EP3THD(m, v8, l1)
			mBase = m.M
			v21 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 96, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 80, 4))) = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 112, 1))) = uint8(v21)
			v27 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 104, 8))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 88, 4))) = v19
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 120, 8))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(16362360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 84, 4))) = v20 + int32(88)
			v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 2))))
			v39 = v37 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 68, 2))) = uint16(v39)
			v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = int32(18522012)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(16363304)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 70, 2))) = uint16(v41)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 128, 4))) = int32(16249648)
			v52 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = int32(16248748)
			v57 = v52 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v57)>>(uint(int64(32))%64))) != 0 {
				v62 = int32(-1)
			} else {
				v62 = base.I32_wrap_i64(v57)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = v62
		} else {
		}
		return v8
	}
}
func F__ZN16Item_func_istrueC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v39 int64
	_ = v39
	var v44 int64
	_ = v44
	var v49 int32
	_ = v49
	v4 = int64(0)
	v5 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v6 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 96, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 1))) = uint8(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 104, 8))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 120, 8))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 84, 4))) = v5 + int32(88)
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))))
	v24 = v22 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))) = uint16(v24)
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16363304)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 70, 2))) = uint16(v26)
	v34 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 132, 2))) = uint16(v34)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4))) = int32(16759808)
	v39 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16758904)
	v44 = v39 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v44)>>(uint(int64(32))%64))) != 0 {
		v49 = int32(-1)
	} else {
		v49 = base.I32_wrap_i64(v44)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v49
	return v5
}
func F__ZN16Item_func_locateD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16401748)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
			if v20 == int32(1) {
				v23 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v23)
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				F_my_free(m, v25)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v36 == int32(1) {
						v39 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v39)
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v41)
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v49 = m.ExcPending
							if v49 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return
						}
					} else {
						return
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v36 == int32(1) {
					v39 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v39)
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v41)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				} else {
					return
				}
			}
		}
	} else {
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
		if v20 == int32(1) {
			v23 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v23)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			F_my_free(m, v25)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
				v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v36 == int32(1) {
					v39 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v39)
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v41)
					mBase = m.M
					v43 = m.ExcPending
					if v43 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return
					}
				} else {
					return
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v36 == int32(1) {
				v39 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v39)
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v41)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v49 = m.ExcPending
					if v49 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	}
}
func F__ZN16Item_func_nullif10decimal_opEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 876, 4)))
		v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, v6)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
			v15 = int32(1)
			v19 = l0 + v14>>(uint(v15)%32) + int32(144)
			if v14&v15 != 0 {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v13)), 0, 4)))
				v25 = v24
			} else {
				v25 = v13
			}
			v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v19)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if v26 == int32(0) {
					v30 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v30)
					return int32(0)
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 168, 4)))
					v38 = m.T0[v37].(func(*base.Module, int32, int32) int32)(m, v35, l1)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 74, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v42)
						return v38
					}
				}
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
		v15 = int32(1)
		v19 = l0 + v14>>(uint(v15)%32) + int32(144)
		if v14&v15 != 0 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v13)), 0, 4)))
			v25 = v24
		} else {
			v25 = v13
		}
		v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v19)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			if v26 == int32(0) {
				v30 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v30)
				return int32(0)
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 168, 4)))
				v38 = m.T0[v37].(func(*base.Module, int32, int32) int32)(m, v35, l1)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
					v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 74, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v42)
					return v38
				}
			}
		}
	}
}
func F__ZN16Item_func_nullif22propagate_equal_fieldsEP3THDRKN12Value_source7ContextEP10COND_EQUAL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	F__ZN4Item43propagate_equal_fields_and_change_item_treeEP3THDRKN12Value_source7ContextEP10COND_EQUALPPS_(m, v16, l1, v9+int32(20), l3, v15)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
		F__ZN4Item43propagate_equal_fields_and_change_item_treeEP3THDRKN12Value_source7ContextEP10COND_EQUALPPS_(m, v24, l1, v9+int32(20), l3, v23+int32(4))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
			if v32 != v16 {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(18521900)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(18770124)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(1)
				v41 = int32(8)
				F__ZN4Item43propagate_equal_fields_and_change_item_treeEP3THDRKN12Value_source7ContextEP10COND_EQUALPPS_(m, v34, l1, v9+v41, l3, v31+v41)
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 + int32(32)
					return l0
				}
			} else {
				m.G0 = v9 + int32(32)
				return l0
			}
		}
	}
}
func F__ZN16Item_func_nullif6str_opEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 876, 4)))
		v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, v6)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
			v15 = int32(1)
			v19 = l0 + v14>>(uint(v15)%32) + int32(144)
			if v14&v15 != 0 {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v13)), 0, 4)))
				v25 = v24
			} else {
				v25 = v13
			}
			v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v19)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if v26 == int32(0) {
					v30 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v30)
					return int32(0)
				} else {
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 148, 4)))
					v38 = m.T0[v37].(func(*base.Module, int32, int32) int32)(m, v35, l1)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
						v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 74, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v42)
						return v38
					}
				}
			}
		}
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
		v15 = int32(1)
		v19 = l0 + v14>>(uint(v15)%32) + int32(144)
		if v14&v15 != 0 {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v13)), 0, 4)))
			v25 = v24
		} else {
			v25 = v13
		}
		v26 = m.T0[v25].(func(*base.Module, int32) int32)(m, v19)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			if v26 == int32(0) {
				v30 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v30)
				return int32(0)
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 148, 4)))
				v38 = m.T0[v37].(func(*base.Module, int32, int32) int32)(m, v35, l1)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
					v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 74, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v42)
					return v38
				}
			}
		}
	}
}
func F__ZN16Item_func_repeatC2EP3THDP4ItemS3_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v40 int32
	_ = v40
	v5 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 96, 4))) = int32(2)
	v8 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = v8
	v10 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 1))) = uint8(v10)
	v12 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 104, 8))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 92, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 120, 8))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16362360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 84, 4))) = v5 + int32(88)
	v23 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))))
	v25 = v23 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))) = uint16(v25)
	v27 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 70, 2))))
	v28 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	v29 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 2))) = uint16(v29)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 128, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16576060)
	v35, v35__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v5, int32(132), v35, v35__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 148, 2))) = uint16(v8)
	v40 = v28 | v27
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 70, 2))) = uint16(v40)
	return v5
}
func F__ZN16Item_func_repeatD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16576060)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return
				}
			} else {
				return
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__ZN16Item_func_substr12get_positionEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int64
	_ = v6
	var v9 int32
	_ = v9
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 132, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int64)(m, v3)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int64(0)
	} else {
		return v6
	}
}
func F__ZN16Item_method_funcI17Item_handled_funcE14append_for_logEP3THDP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	v8 = m.G0
	v10 = v8 - int32(96)
	m.G0 = v10
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v12&int32(4) == int32(0) {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 44, 4)))
		v21 = m.T0[v20].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, int32(0))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				v120 = int32(1)
				m.G0 = v10 + int32(96)
				return v120
			} else {
				v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))))
				if v26 == int32(1) {
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 132, 4)))
					v33 = m.T0[v32].(func(*base.Module, int32) int64)(m, l0)
					mBase = m.M
					v34 = m.ExcPending
					if v34 != 0 {
						return int32(0)
					} else {
						v35 = F__ZN13Binary_string16append_ulonglongEy(m, l2+int32(4), v33)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return int32(0)
						} else {
							v120 = v35
							m.G0 = v10 + int32(96)
							return v120
						}
					}
				} else {
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
					v38 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v38
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v10 + int32(26)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v37
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 2))) = uint16(v38)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 8))) = int64(274877906944)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
					v53 = F__ZN6String6appendEPKcmPK15charset_info_st(m, v10+int32(4), v50, v51, int32(18485424))
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						v84 = int32(m.ExcTag)
						v85 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
						if v88 == int32(1) {
							v91 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							F_my_free(m, v93)
							mBase = m.M
							v95 = m.ExcPending
							if v95 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v101 = m.ExcPending
								if v101 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v84)
									m.ExcVals[0] = uint64(v85)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v84)
								m.ExcVals[0] = uint64(v85)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						v55 = int32(1)
						if v53 != 0 {
							v103 = v55
							v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
							if v106 != int32(1) {
								v120 = v103
								m.G0 = v10 + int32(96)
								return v120
							} else {
								v109 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
								F_my_free(m, v111)
								mBase = m.M
								v113 = m.ExcPending
								if v113 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v119 = m.ExcPending
									if v119 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v120 = v103
									m.G0 = v10 + int32(96)
									return v120
								}
							}
						} else {
							v58 = F__ZN6String6appendEPKcm(m, l2, int32(8897470), int32(11))
							mBase = m.M
							v59 = m.ExcPending
							if v59 != 0 {
								v84 = int32(m.ExcTag)
								v85 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
								if v88 == int32(1) {
									v91 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
									F_my_free(m, v93)
									mBase = m.M
									v95 = m.ExcPending
									if v95 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v84)
											m.ExcVals[0] = uint64(v85)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v84)
										m.ExcVals[0] = uint64(v85)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								if v58 != 0 {
									v103 = v55
									v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
									if v106 != int32(1) {
										v120 = v103
										m.G0 = v10 + int32(96)
										return v120
									} else {
										v109 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
										F_my_free(m, v111)
										mBase = m.M
										v113 = m.ExcPending
										if v113 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v119 = m.ExcPending
											if v119 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v120 = v103
											m.G0 = v10 + int32(96)
											return v120
										}
									}
								} else {
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									v63 = F__Z19append_query_stringPK15charset_info_stP6StringPKcmb(m, v37, l2, v60, v61, int32(0))
									mBase = m.M
									v64 = m.ExcPending
									if v64 != 0 {
										v84 = int32(m.ExcTag)
										v85 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
										if v88 == int32(1) {
											v91 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
											F_my_free(m, v93)
											mBase = m.M
											v95 = m.ExcPending
											if v95 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v101 = m.ExcPending
												if v101 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v84)
													m.ExcVals[0] = uint64(v85)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v84)
												m.ExcVals[0] = uint64(v85)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										if v63 != 0 {
											v103 = v55
											v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
											if v106 != int32(1) {
												v120 = v103
												m.G0 = v10 + int32(96)
												return v120
											} else {
												v109 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
												v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
												F_my_free(m, v111)
												mBase = m.M
												v113 = m.ExcPending
												if v113 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v119 = m.ExcPending
													if v119 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v120 = v103
													m.G0 = v10 + int32(96)
													return v120
												}
											}
										} else {
											v65 = int32(44)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 95, 1))) = uint8(v65)
											v70 = F__ZN6String6appendEPKcm(m, l2, v10+int32(95), int32(1))
											mBase = m.M
											v71 = m.ExcPending
											if v71 != 0 {
												v84 = int32(m.ExcTag)
												v85 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
												if v88 == int32(1) {
													v91 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
													v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
													F_my_free(m, v93)
													mBase = m.M
													v95 = m.ExcPending
													if v95 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v101 = m.ExcPending
														if v101 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v84)
															m.ExcVals[0] = uint64(v85)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													{
														m.ExcTag = uint32(v84)
														m.ExcVals[0] = uint64(v85)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												if v70 != 0 {
													v103 = v55
													v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
													if v106 != int32(1) {
														v120 = v103
														m.G0 = v10 + int32(96)
														return v120
													} else {
														v109 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
														v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
														F_my_free(m, v111)
														mBase = m.M
														v113 = m.ExcPending
														if v113 != 0 {
															m.ExcPending = 0
															m.G0 = v10
															F__ZSt9terminatev(m)
															mBase = m.M
															v119 = m.ExcPending
															if v119 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v120 = v103
															m.G0 = v10 + int32(96)
															return v120
														}
													}
												} else {
													v72 = F__ZN16Item_method_funcI17Item_handled_funcE20append_value_for_logEP3THDP6String(m, l0, l1, l2)
													mBase = m.M
													v73 = m.ExcPending
													if v73 != 0 {
														v84 = int32(m.ExcTag)
														v85 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
														if v88 == int32(1) {
															v91 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
															v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
															F_my_free(m, v93)
															mBase = m.M
															v95 = m.ExcPending
															if v95 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v101 = m.ExcPending
																if v101 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v84)
																	m.ExcVals[0] = uint64(v85)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															{
																m.ExcTag = uint32(v84)
																m.ExcVals[0] = uint64(v85)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														if v72 != 0 {
															v103 = v55
															v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
															if v106 != int32(1) {
																v120 = v103
																m.G0 = v10 + int32(96)
																return v120
															} else {
																v109 = int32(0)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
																v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
																F_my_free(m, v111)
																mBase = m.M
																v113 = m.ExcPending
																if v113 != 0 {
																	m.ExcPending = 0
																	m.G0 = v10
																	F__ZSt9terminatev(m)
																	mBase = m.M
																	v119 = m.ExcPending
																	if v119 != 0 {
																		return int32(0)
																	} else {
																		base.Wasm_trap_unreachable()
																		for {
																		}
																	}
																} else {
																	v120 = v103
																	m.G0 = v10 + int32(96)
																	return v120
																}
															}
														} else {
															v74 = int32(41)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 95, 1))) = uint8(v74)
															v79 = F__ZN6String6appendEPKcm(m, l2, v10+int32(95), int32(1))
															mBase = m.M
															v80 = m.ExcPending
															if v80 != 0 {
																v84 = int32(m.ExcTag)
																v85 = int64(m.ExcVals[0])
																m.ExcPending = 0
																m.G0 = v10
																v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
																if v88 == int32(1) {
																	v91 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
																	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
																	F_my_free(m, v93)
																	mBase = m.M
																	v95 = m.ExcPending
																	if v95 != 0 {
																		m.ExcPending = 0
																		m.G0 = v10
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v101 = m.ExcPending
																		if v101 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		{
																			m.ExcTag = uint32(v84)
																			m.ExcVals[0] = uint64(v85)
																			m.ExcPending = 1
																		}
																		return int32(0)
																	}
																} else {
																	{
																		m.ExcTag = uint32(v84)
																		m.ExcVals[0] = uint64(v85)
																		m.ExcPending = 1
																	}
																	return int32(0)
																}
															} else {
																v103 = v79
																v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
																if v106 != int32(1) {
																	v120 = v103
																	m.G0 = v10 + int32(96)
																	return v120
																} else {
																	v109 = int32(0)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
																	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
																	F_my_free(m, v111)
																	mBase = m.M
																	v113 = m.ExcPending
																	if v113 != 0 {
																		m.ExcPending = 0
																		m.G0 = v10
																		F__ZSt9terminatev(m)
																		mBase = m.M
																		v119 = m.ExcPending
																		if v119 != 0 {
																			return int32(0)
																		} else {
																			base.Wasm_trap_unreachable()
																			for {
																			}
																		}
																	} else {
																		v120 = v103
																		m.G0 = v10 + int32(96)
																		return v120
																	}
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 1))))
		if v26 == int32(1) {
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 132, 4)))
			v33 = m.T0[v32].(func(*base.Module, int32) int64)(m, l0)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				v35 = F__ZN13Binary_string16append_ulonglongEy(m, l2+int32(4), v33)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return int32(0)
				} else {
					v120 = v35
					m.G0 = v10 + int32(96)
					return v120
				}
			}
		} else {
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2484, 4)))
			v38 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v38
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v10 + int32(26)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v37
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 2))) = uint16(v38)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 8))) = int64(274877906944)
			v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
			v53 = F__ZN6String6appendEPKcmPK15charset_info_st(m, v10+int32(4), v50, v51, int32(18485424))
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				v84 = int32(m.ExcTag)
				v85 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v10
				v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
				if v88 == int32(1) {
					v91 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
					v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
					F_my_free(m, v93)
					mBase = m.M
					v95 = m.ExcPending
					if v95 != 0 {
						m.ExcPending = 0
						m.G0 = v10
						F__ZSt9terminatev(m)
						mBase = m.M
						v101 = m.ExcPending
						if v101 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						{
							m.ExcTag = uint32(v84)
							m.ExcVals[0] = uint64(v85)
							m.ExcPending = 1
						}
						return int32(0)
					}
				} else {
					{
						m.ExcTag = uint32(v84)
						m.ExcVals[0] = uint64(v85)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				v55 = int32(1)
				if v53 != 0 {
					v103 = v55
					v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
					if v106 != int32(1) {
						v120 = v103
						m.G0 = v10 + int32(96)
						return v120
					} else {
						v109 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						F_my_free(m, v111)
						mBase = m.M
						v113 = m.ExcPending
						if v113 != 0 {
							m.ExcPending = 0
							m.G0 = v10
							F__ZSt9terminatev(m)
							mBase = m.M
							v119 = m.ExcPending
							if v119 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							v120 = v103
							m.G0 = v10 + int32(96)
							return v120
						}
					}
				} else {
					v58 = F__ZN6String6appendEPKcm(m, l2, int32(8897470), int32(11))
					mBase = m.M
					v59 = m.ExcPending
					if v59 != 0 {
						v84 = int32(m.ExcTag)
						v85 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
						if v88 == int32(1) {
							v91 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
							v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							F_my_free(m, v93)
							mBase = m.M
							v95 = m.ExcPending
							if v95 != 0 {
								m.ExcPending = 0
								m.G0 = v10
								F__ZSt9terminatev(m)
								mBase = m.M
								v101 = m.ExcPending
								if v101 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								{
									m.ExcTag = uint32(v84)
									m.ExcVals[0] = uint64(v85)
									m.ExcPending = 1
								}
								return int32(0)
							}
						} else {
							{
								m.ExcTag = uint32(v84)
								m.ExcVals[0] = uint64(v85)
								m.ExcPending = 1
							}
							return int32(0)
						}
					} else {
						if v58 != 0 {
							v103 = v55
							v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
							if v106 != int32(1) {
								v120 = v103
								m.G0 = v10 + int32(96)
								return v120
							} else {
								v109 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
								F_my_free(m, v111)
								mBase = m.M
								v113 = m.ExcPending
								if v113 != 0 {
									m.ExcPending = 0
									m.G0 = v10
									F__ZSt9terminatev(m)
									mBase = m.M
									v119 = m.ExcPending
									if v119 != 0 {
										return int32(0)
									} else {
										base.Wasm_trap_unreachable()
										for {
										}
									}
								} else {
									v120 = v103
									m.G0 = v10 + int32(96)
									return v120
								}
							}
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
							v63 = F__Z19append_query_stringPK15charset_info_stP6StringPKcmb(m, v37, l2, v60, v61, int32(0))
							mBase = m.M
							v64 = m.ExcPending
							if v64 != 0 {
								v84 = int32(m.ExcTag)
								v85 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
								if v88 == int32(1) {
									v91 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
									v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
									F_my_free(m, v93)
									mBase = m.M
									v95 = m.ExcPending
									if v95 != 0 {
										m.ExcPending = 0
										m.G0 = v10
										F__ZSt9terminatev(m)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										{
											m.ExcTag = uint32(v84)
											m.ExcVals[0] = uint64(v85)
											m.ExcPending = 1
										}
										return int32(0)
									}
								} else {
									{
										m.ExcTag = uint32(v84)
										m.ExcVals[0] = uint64(v85)
										m.ExcPending = 1
									}
									return int32(0)
								}
							} else {
								if v63 != 0 {
									v103 = v55
									v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
									if v106 != int32(1) {
										v120 = v103
										m.G0 = v10 + int32(96)
										return v120
									} else {
										v109 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
										v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
										F_my_free(m, v111)
										mBase = m.M
										v113 = m.ExcPending
										if v113 != 0 {
											m.ExcPending = 0
											m.G0 = v10
											F__ZSt9terminatev(m)
											mBase = m.M
											v119 = m.ExcPending
											if v119 != 0 {
												return int32(0)
											} else {
												base.Wasm_trap_unreachable()
												for {
												}
											}
										} else {
											v120 = v103
											m.G0 = v10 + int32(96)
											return v120
										}
									}
								} else {
									v65 = int32(44)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 95, 1))) = uint8(v65)
									v70 = F__ZN6String6appendEPKcm(m, l2, v10+int32(95), int32(1))
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										v84 = int32(m.ExcTag)
										v85 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
										if v88 == int32(1) {
											v91 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
											v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
											F_my_free(m, v93)
											mBase = m.M
											v95 = m.ExcPending
											if v95 != 0 {
												m.ExcPending = 0
												m.G0 = v10
												F__ZSt9terminatev(m)
												mBase = m.M
												v101 = m.ExcPending
												if v101 != 0 {
													return int32(0)
												} else {
													base.Wasm_trap_unreachable()
													for {
													}
												}
											} else {
												{
													m.ExcTag = uint32(v84)
													m.ExcVals[0] = uint64(v85)
													m.ExcPending = 1
												}
												return int32(0)
											}
										} else {
											{
												m.ExcTag = uint32(v84)
												m.ExcVals[0] = uint64(v85)
												m.ExcPending = 1
											}
											return int32(0)
										}
									} else {
										if v70 != 0 {
											v103 = v55
											v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
											if v106 != int32(1) {
												v120 = v103
												m.G0 = v10 + int32(96)
												return v120
											} else {
												v109 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
												v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
												F_my_free(m, v111)
												mBase = m.M
												v113 = m.ExcPending
												if v113 != 0 {
													m.ExcPending = 0
													m.G0 = v10
													F__ZSt9terminatev(m)
													mBase = m.M
													v119 = m.ExcPending
													if v119 != 0 {
														return int32(0)
													} else {
														base.Wasm_trap_unreachable()
														for {
														}
													}
												} else {
													v120 = v103
													m.G0 = v10 + int32(96)
													return v120
												}
											}
										} else {
											v72 = F__ZN16Item_method_funcI17Item_handled_funcE20append_value_for_logEP3THDP6String(m, l0, l1, l2)
											mBase = m.M
											v73 = m.ExcPending
											if v73 != 0 {
												v84 = int32(m.ExcTag)
												v85 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
												if v88 == int32(1) {
													v91 = int32(0)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
													v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
													F_my_free(m, v93)
													mBase = m.M
													v95 = m.ExcPending
													if v95 != 0 {
														m.ExcPending = 0
														m.G0 = v10
														F__ZSt9terminatev(m)
														mBase = m.M
														v101 = m.ExcPending
														if v101 != 0 {
															return int32(0)
														} else {
															base.Wasm_trap_unreachable()
															for {
															}
														}
													} else {
														{
															m.ExcTag = uint32(v84)
															m.ExcVals[0] = uint64(v85)
															m.ExcPending = 1
														}
														return int32(0)
													}
												} else {
													{
														m.ExcTag = uint32(v84)
														m.ExcVals[0] = uint64(v85)
														m.ExcPending = 1
													}
													return int32(0)
												}
											} else {
												if v72 != 0 {
													v103 = v55
													v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
													if v106 != int32(1) {
														v120 = v103
														m.G0 = v10 + int32(96)
														return v120
													} else {
														v109 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
														v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
														F_my_free(m, v111)
														mBase = m.M
														v113 = m.ExcPending
														if v113 != 0 {
															m.ExcPending = 0
															m.G0 = v10
															F__ZSt9terminatev(m)
															mBase = m.M
															v119 = m.ExcPending
															if v119 != 0 {
																return int32(0)
															} else {
																base.Wasm_trap_unreachable()
																for {
																}
															}
														} else {
															v120 = v103
															m.G0 = v10 + int32(96)
															return v120
														}
													}
												} else {
													v74 = int32(41)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 95, 1))) = uint8(v74)
													v79 = F__ZN6String6appendEPKcm(m, l2, v10+int32(95), int32(1))
													mBase = m.M
													v80 = m.ExcPending
													if v80 != 0 {
														v84 = int32(m.ExcTag)
														v85 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
														if v88 == int32(1) {
															v91 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v91)
															v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
															F_my_free(m, v93)
															mBase = m.M
															v95 = m.ExcPending
															if v95 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v101 = m.ExcPending
																if v101 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																{
																	m.ExcTag = uint32(v84)
																	m.ExcVals[0] = uint64(v85)
																	m.ExcPending = 1
																}
																return int32(0)
															}
														} else {
															{
																m.ExcTag = uint32(v84)
																m.ExcVals[0] = uint64(v85)
																m.ExcPending = 1
															}
															return int32(0)
														}
													} else {
														v103 = v79
														v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))))
														if v106 != int32(1) {
															v120 = v103
															m.G0 = v10 + int32(96)
															return v120
														} else {
															v109 = int32(0)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 1))) = uint8(v109)
															v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
															F_my_free(m, v111)
															mBase = m.M
															v113 = m.ExcPending
															if v113 != 0 {
																m.ExcPending = 0
																m.G0 = v10
																F__ZSt9terminatev(m)
																mBase = m.M
																v119 = m.ExcPending
																if v119 != 0 {
																	return int32(0)
																} else {
																	base.Wasm_trap_unreachable()
																	for {
																	}
																}
															} else {
																v120 = v103
																m.G0 = v10 + int32(96)
																return v120
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN16Item_sp_variable15make_send_fieldEP3THDP10Send_field(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int64
	_ = v18
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 672, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4)))
		m.T0[v10].(func(*base.Module, int32, int32, int32))(m, v7, l1, l2)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
			if v15 != 0 {
				v16 = int32(52)
			} else {
				v16 = int32(84)
			}
			v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v16)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 8))) = v18
			return
		}
	}
}
func F__ZN16Item_sp_variable25check_vcol_func_processorEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v12 int32
	_ = v12
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v5 | int32(32)
	if base.Ui32(v5) <= base.Ui32(int32(31)) {
		if v4 != 0 {
			v12 = v4
		} else {
			v12 = int32(8953159)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v12
	} else {
	}
	return int32(0)
}
func F__ZN16Item_sum_min_max10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v6 == int32(0) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 152, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32, int32, int32) int32)(m, v9, l1, l2)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v12)
			v17 = v12
			return v17
		}
	} else {
		v17 = int32(1)
		return v17
	}
}
func F__ZN16Item_sum_min_max12setup_cachesEP3THD(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	F__ZN16Item_sum_min_max12setup_hybridEP3THDP4ItemS3_(m, l0, l1, v4, int32(0))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		return
	}
}
func F__ZN16Item_sum_min_max35restore_to_before_no_rows_in_resultEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))))
	if v3 == int32(0) {
		v6 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v6)
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 201, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 74, 1))) = uint8(v9)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v9)
	} else {
	}
	return
}
func F__ZN16Item_sum_min_max8val_realEv(m *base.Module, l0 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 float64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 float64
	_ = v17
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v4 == int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 128, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32) float64)(m, v7)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return float64(0)
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v15)
			v17 = v10
			return v17
		}
	} else {
		v17 = float64(0)
		return v17
	}
}
func F__ZN16Item_window_func26register_field_in_read_mapEPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v3 == int32(0) {
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 12, 4)))
		if l1 != v7 {
			v9 = l1
		} else {
			v9 = int32(0)
		}
		if v9 != 0 {
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 336, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 100, 2))))
			v17 = v11 + int32(base.Ui32(v12)>>(uint(int32(3))%32))&int32(8184)
			v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = v18 | int64(1)<<(uint(base.I64_extend_i32_u(v12))%64)
		}
	}
	return int32(0)
}
