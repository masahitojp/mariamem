package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK27Type_handler_decimal_result19set_comparator_funcEP3THDP14Arg_comparator(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZN14Arg_comparator20set_cmp_func_decimalEP3THD(m, l2, l1)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZNK27Type_handler_decimal_result25Item_func_between_val_intEP17Item_func_between(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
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
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v117 int64
	_ = v117
	var v121 int64
	_ = v121
	v8 = m.G0
	v10 = v8 - int32(192)
	m.G0 = v10
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = F__ZN4VDecC2EP4Item(m, v10+int32(132), v15)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return int64(0)
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
		v22 = base.B2i32(v20 == int32(0))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v22)
		if v20 == int32(0) {
			v121 = int64(0)
			m.G0 = v10 + int32(192)
			return v121
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
			v31 = F__ZN4VDecC2EP4Item(m, v10+int32(72), v30)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int64(0)
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
				v37 = F__ZN4VDecC2EP4Item(m, v10+int32(12), v36)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int64(0)
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					if v40 != 0 {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
						v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 1))))
						v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 1))))
						if v44 == v45 {
							v48 = F_do_sub(m, v41, v40, int32(0))
							mBase = m.M
							v55 = v48
						} else {
							if base.I32_extend8_s(v45) < base.I32_extend8_s(v44) {
								v54 = int32(-1)
							} else {
								v54 = int32(1)
							}
							v55 = v54
						}
						if v39 == int32(0) {
							v109 = int32(0)
							v110 = base.B2i32(v109 <= v55)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v110)
							if v110 == v109 {
								v117 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
								v121 = v117
							} else {
								v121 = int64(0)
							}
						} else {
							v58 = int32(0)
							if v58 <= v55 {
								v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
								v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 12, 1))))
								v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 12, 1))))
								if v65 == v66 {
									v69 = F_do_sub(m, v61, v62, int32(0))
									mBase = m.M
									v76 = v69
								} else {
									if base.I32_extend8_s(v66) < base.I32_extend8_s(v65) {
										v75 = int32(-1)
									} else {
										v75 = int32(1)
									}
									v76 = v75
								}
								v79 = base.B2i32(v76 <= int32(0))
							} else {
								v79 = v58
							}
							v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
							v121 = base.I64_extend_i32_u(base.B2i32(v79 != v80))
						}
					} else {
						if v39 == int32(0) {
							v85 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v85)
							v121 = int64(0)
						} else {
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
							v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 1))))
							v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 12, 1))))
							if v91 == v92 {
								v95 = F_do_sub(m, v88, v39, int32(0))
								mBase = m.M
								v102 = v95
							} else {
								if base.I32_extend8_s(v92) < base.I32_extend8_s(v91) {
									v101 = int32(-1)
								} else {
									v101 = int32(1)
								}
								v102 = v101
							}
							v103 = int32(0)
							v104 = base.B2i32(v102 <= v103)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 74, 1))) = uint8(v104)
							if v104 == v103 {
								v117 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 1))))
								v121 = v117
							} else {
								v121 = int64(0)
							}
						}
					}
					m.G0 = v10 + int32(192)
					return v121
				}
			}
		}
	}
}
func F__ZNK27Type_handler_decimal_result25Item_func_min_max_val_strEP17Item_func_min_maxP6String(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v219 int32
	_ = v219
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v379 int32
	_ = v379
	var v385 int32
	_ = v385
	var v391 int32
	_ = v391
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v417 int32
	_ = v417
	var v425 int32
	_ = v425
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v438 int32
	_ = v438
	var v450 int32
	_ = v450
	var v461 int32
	_ = v461
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v497 int32
	_ = v497
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v518 int32
	_ = v518
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v553 int32
	_ = v553
	var v559 int32
	_ = v559
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v579 int32
	_ = v579
	var v589 int32
	_ = v589
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v599 int32
	_ = v599
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v621 int32
	_ = v621
	var v637 int32
	_ = v637
	var v654 int32
	_ = v654
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v670 int32
	_ = v670
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v6 + int32(-36)
	v16 = v6 + int32(-56)
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 168, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32) int32)(m, l1, v16)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v19
	if v19 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
	v26 = int32(0)
	if v26 < v24 {
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v670 = int32(0)
	goto L5
L5:
	;
	m.G0 = v8 - int32(-64)
	return v670
L6:
	;
	if v654&int32(30) != 0 {
		goto L146
	} else {
		goto L147
	}
L7:
	;
	v42 = base.I32_div_u_s(v24+int32(8), int32(9))
	v49 = v42
	goto L9
L8:
	;
	v43 = int32(0)
	v47 = base.I32_div_u_s(v43-v24, int32(9))
	v49 = v43 - v47
	goto L9
L9:
	;
	v51 = int32(0)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
	if v51 < v52 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v55 = int32(8)
	goto L12
L11:
	;
	v55 = v51
	goto L12
L12:
	;
	v58 = base.I32_div_s(v55+v52, int32(9))
	v60 = int32(0)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v60 < v61 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v64 = int32(8)
	goto L15
L14:
	;
	v64 = v60
	goto L15
L15:
	;
	v67 = base.I32_div_s(v64+v61, int32(9))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	switch int32(2) {
	case 0:
		goto L17
	default:
		v79 = int32(5)
		goto L16
	case 3:
		goto L19
	case 4:
		goto L18
	}
L16:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v81 = v49 + v58
	if v68 < v81 {
		goto L26
	} else {
		goto L27
	}
L17:
	;
	v79 = int32(10)
	goto L16
L18:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 1))))
	if v76 != 0 {
		goto L23
	} else {
		goto L24
	}
L19:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 1))))
	if v72 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v73 = int32(10)
	goto L22
L21:
	;
	v73 = int32(0)
	goto L22
L22:
	;
	v79 = v73
	goto L16
L23:
	;
	v77 = int32(0)
	goto L25
L24:
	;
	v77 = int32(10)
	goto L25
L25:
	;
	v79 = v77
	goto L16
L26:
	;
	v84 = v68 - v58
	v87 = v84 * int32(9)
	v88 = v84
	v89 = int32(1)
	goto L28
L27:
	;
	v87 = v24
	v88 = v49
	v89 = v26
	goto L28
L28:
	;
	if v87+v52 < int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v93 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4))) = v93
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 1))) = uint8(v93)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = int64(1)
	v654 = v93
	goto L6
L30:
	;
	goto L31
L31:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	if v19 != v16 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	if v88 < v67 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v168 = v80
	v169 = v100
	goto L34
L34:
	;
	if v67 < v88 {
		goto L50
	} else {
		goto L51
	}
L35:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 1))) = uint8(v156)
	if v58 < v68 {
		goto L45
	} else {
		goto L46
	}
L36:
	;
	v103 = v67
	goto L38
L37:
	;
	v103 = v88
	goto L38
L38:
	;
	v106 = (v58 + v103) << (uint(int32(2)) % 32)
	if v106 <= int32(0) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v146 = v80
	v147 = v80
	goto L35
L40:
	;
	goto L41
L41:
	;
	v109 = int32(2)
	v122 = v58<<(uint(v109)%32) + v103<<(uint(v109)%32) + v80 - int32(4)
	v123 = v100 + v106
	goto L42
L42:
	;
	v133 = int32(4)
	v134 = v123 - v133
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4))) = v135
	if base.Ui32(v100) < base.Ui32(v134) {
		v122 = v122 - v133
		v123 = v134
		goto L42
	} else {
		goto L44
	}
L43:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v146 = v140
	v147 = v140
	goto L35
L44:
	;
	goto L43
L45:
	;
	v159 = v58
	goto L47
L46:
	;
	v159 = v68
	goto L47
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v159 * int32(9)
	v168 = v146
	v169 = v147
	goto L34
L48:
	;
	v654 = v637
	goto L6
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v610
	v637 = v621
	goto L48
L50:
	;
	if v68 < v81 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	goto L52
L52:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v195 <= v87 {
		v610 = v87
		v621 = v89
		goto L49
	} else {
		goto L57
	}
L53:
	;
	v180 = v68
	goto L55
L54:
	;
	v180 = v81
	goto L55
L55:
	;
	v184 = (v180 - (v58 + v67)) << (uint(int32(2)) % 32)
	if v184 == int32(0) {
		v610 = v87
		v621 = v89
		goto L49
	} else {
		goto L56
	}
L56:
	;
	v187 = int32(2)
	base.MemoryFill(m, v168+v58<<(uint(v187)%32)+v67<<(uint(v187)%32), int32(0), v184)
	v610 = v87
	v621 = v89
	goto L49
L57:
	;
	v197 = v88 + v58
	v201 = v197<<(uint(int32(2))%32) - int32(4)
	v202 = v168 + v201
	v204 = v88 * int32(9)
	if v204 == v87 {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	if v367 <= int32(999999999) {
		goto L89
	} else {
		goto L90
	}
L59:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v357 + int32(1)
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	v366 = v202
	v367 = v361
	goto L58
L60:
	;
	if int32(0) < v197 {
		goto L59
	} else {
		goto L87
	}
L61:
	;
	v206 = v201 + v169
	switch v79 {
	case 0:
		goto L68
	default:
		goto L66
	case 5:
		goto L67
	}
L62:
	;
	goto L63
L63:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	v287 = int32(2)
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204<<(uint(v287)%32)+(v87^int32(-1))<<(uint(v287)%32)+int32(16037152))), 0, 4)))
	v297 = base.I32_div_s(v286, v296)
	v298 = int32(10)
	v299 = base.I32_div_s(v297, v298)
	v302 = v297 - v299*v298
	if v79 < v302 {
		goto L81
	} else {
		goto L82
	}
L64:
	;
	v279 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 4))) = v279
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 1))) = uint8(v279)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 8))) = int64(1)
	v654 = v279
	goto L6
L65:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4)))
	v366 = v202
	v367 = v278
	goto L58
L66:
	;
	if v197 == int32(0) {
		goto L64
	} else {
		goto L79
	}
L67:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 4, 4)))
	if int32(599999999) < v232 {
		goto L60
	} else {
		goto L74
	}
L68:
	;
	v207 = v67 - v88
	if v207 <= int32(0) {
		goto L66
	} else {
		goto L69
	}
L69:
	;
	v219 = v206 + v207<<(uint(int32(2))%32)
	goto L70
L70:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	if v228 != 0 {
		goto L60
	} else {
		goto L72
	}
L71:
	;
	goto L66
L72:
	;
	v230 = v219 - int32(4)
	if base.Ui32(v206) < base.Ui32(v230) {
		v219 = v230
		goto L70
	} else {
		goto L73
	}
L73:
	;
	goto L71
L74:
	;
	if v232 < int32(500000000) {
		goto L66
	} else {
		goto L75
	}
L75:
	;
	goto L60
L79:
	;
	goto L65
L80:
	;
	v318 = (v316 - v302) * v296
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 4))) = v318
	v366 = v202
	v367 = v318
	goto L58
L81:
	;
	v316 = v297 + int32(10)
	goto L80
L82:
	;
	if v79 != int32(5) {
		v316 = v297
		goto L80
	} else {
		goto L83
	}
L83:
	;
	if v302 != int32(5) {
		v316 = v297
		goto L80
	} else {
		goto L84
	}
L84:
	;
	goto L81
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 4, 4))) = int32(1000000000)
	v340 = v202 + int32(4)
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4)))
	v366 = v340
	v367 = v341
	goto L58
L88:
	;
	if v67 <= v547 {
		goto L130
	} else {
		goto L131
	}
L89:
	;
	v379 = int32(2)
	v385 = int32(8)
	v391 = int32(-5) - v366
	v395 = v366
	v396 = v366 + v197<<(uint(v379)%32) - v58<<(uint(v379)%32) + v385
	v397 = v366 + v385
	goto L92
L90:
	;
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = v367 - int32(1000000000)
	v450 = v366 - int32(4)
	goto L105
L92:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 0, 4)))
	if v406 != 0 {
		v542 = v87
		v544 = v395
		v547 = v88
		v548 = v58
		v553 = v89
		goto L88
	} else {
		goto L94
	}
L93:
	;
	v417 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 1))) = uint8(v417)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(1)
	if v417 < v87 {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	v407 = int32(4)
	v408 = v391 + v407
	v410 = v397 - v407
	v412 = v396 - v407
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if v395 != v413 {
		v391 = v408
		v395 = v395 - v407
		v396 = v412
		v397 = v410
		goto L92
	} else {
		goto L95
	}
L95:
	;
	goto L93
L96:
	;
	v425 = v87
	goto L98
L97:
	;
	v425 = v417
	goto L98
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4, 4))) = v425
	if v88 < int32(0) {
		v637 = v417
		goto L48
	} else {
		goto L99
	}
L99:
	;
	if base.Ui32(v410) < base.Ui32(v412) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v430 = v412
	goto L102
L101:
	;
	v430 = v410
	goto L102
L102:
	;
	v435 = (v430+v408)&int32(-4) + int32(4)
	if v435 == int32(0) {
		v637 = v417
		goto L48
	} else {
		goto L103
	}
L103:
	;
	v438 = int32(0)
	base.MemoryFill(m, v413, v438, v435)
	v654 = v438
	goto L6
L104:
	;
	v478 = v88 - int32(1)
	v479 = base.B2i32(v197 < v68)
	if v197 < v68 {
		goto L112
	} else {
		goto L113
	}
L105:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if base.Ui32(v450) < base.Ui32(v461) {
		goto L104
	} else {
		goto L107
	}
L106:
	;
	v542 = v87
	v544 = v472 + int32(4)
	v547 = v88
	v548 = v58
	v553 = v89
	goto L88
L107:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4)))
	v467 = base.B2i32(v465 < int32(999999999))
	if v465 < int32(999999999) {
		goto L108
	} else {
		goto L109
	}
L108:
	;
	v468 = int32(1)
	goto L110
L109:
	;
	v468 = int32(-999999999)
	goto L110
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 0, 4))) = v468 + v465
	v472 = v450 - int32(4)
	if v467 == int32(0) {
		v450 = v472
		goto L105
	} else {
		goto L111
	}
L111:
	;
	goto L106
L112:
	;
	v480 = v88
	goto L114
L113:
	;
	v480 = v478
	goto L114
L114:
	;
	v481 = int32(0)
	if v481 < v480 {
		goto L115
	} else {
		goto L116
	}
L115:
	;
	v484 = v480
	goto L117
L116:
	;
	v484 = v481
	goto L117
L117:
	;
	v485 = v58 + v484
	v488 = v461 + v485<<(uint(int32(2))%32)
	if int32(0) < v485 {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v497 = v488
	goto L121
L119:
	;
	v518 = v488
	goto L120
L120:
	;
	if v197 < v68 {
		goto L124
	} else {
		goto L125
	}
L121:
	;
	v509 = v497 - int32(4)
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4))) = v510
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	if base.Ui32(v512) < base.Ui32(v509) {
		v497 = v509
		goto L121
	} else {
		goto L123
	}
L122:
	;
	v518 = v509
	goto L120
L123:
	;
	goto L122
L124:
	;
	v529 = v87
	goto L126
L125:
	;
	v529 = v478 * int32(9)
	goto L126
L126:
	;
	if v197 < v68 {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v531 = v89
	goto L129
L128:
	;
	v531 = int32(1)
	goto L129
L129:
	;
	v532 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 4))) = v532
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v534 + v532
	v542 = v529
	v544 = v518
	v547 = v480
	v548 = v58 + v532
	v553 = v531
	goto L88
L130:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v591 = base.I32_rem_s(v589, int32(9))
	if v591 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L131:
	;
	if v542|v548 != 0 {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v559 = v547 + v548
	goto L134
L133:
	;
	v559 = int32(1)
	goto L134
L134:
	;
	if v68 <= v559 {
		goto L130
	} else {
		goto L135
	}
L135:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4)))
	v562 = int32(2)
	v563 = v559 << (uint(v562) % 32)
	v564 = v561 + v563
	v566 = v564 + int32(4)
	v569 = v68<<(uint(v562)%32) + v561
	if base.Ui32(v569) < base.Ui32(v566) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v571 = v566
	goto L138
L137:
	;
	v571 = v569
	goto L138
L138:
	;
	v579 = (v571+(v561^int32(-1))-v563)&int32(-4) + int32(4)
	if v579 == int32(0) {
		goto L130
	} else {
		goto L139
	}
L139:
	;
	base.MemoryFill(m, v564, int32(0), v579)
	goto L130
L140:
	;
	v604 = int32(0)
	if v604 < v542 {
		goto L143
	} else {
		goto L144
	}
L141:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 4)))
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591<<(uint(int32(2))%32)+int32(16037152))), 0, 4)))
	if v594 < v599 {
		goto L140
	} else {
		goto L142
	}
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v589 + int32(1)
	goto L140
L143:
	;
	v607 = v542
	goto L145
L144:
	;
	v607 = v604
	goto L145
L145:
	;
	v610 = v607
	v621 = v553
	goto L49
L146:
	;
	v659 = F__Z25decimal_operation_resultsiPKcS0_(m, v654, int32(8953159), int32(8763149))
	mBase = m.M
	v660 = m.ExcPending
	if v660 != 0 {
		goto L1
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	v661 = int32(0)
	v665 = F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m, v16, l2, v661, v661, v661)
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L1
	} else {
		goto L150
	}
L149:
	;
	goto L148
L150:
	;
	if v665 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	v667 = v661
	goto L153
L152:
	;
	v667 = l2
	goto L153
L153:
	;
	v670 = v667
	goto L5
}
func F__ZNK27Type_handler_decimal_result25Item_param_set_from_valueEP3THDP10Item_paramPK19Type_all_attributesPK8st_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 10, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))) = uint8(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 108, 4))) = int32(2)
	v11 = l2 + int32(168)
	v13 = l4 + int32(72)
	if v11 != v13 {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v15
		v17 = int32(0)
		base.Simd_p_fx0(m, v13, v11)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 188, 4))) = v21
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 4))) = v23
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 196, 4))) = v25
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 200, 4))) = v27
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 204, 4))) = v29
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 40, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 208, 4))) = v31
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 212, 4))) = v33
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 216, 4))) = v35
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 4))) = l2 + int32(188)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 220, 4))) = v37
	} else {
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = int32(18522012)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 10, 1))) = uint8(v6)
	v48 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v48)
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 172, 1))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 2))) = uint16(v50)
	v52 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))))
	v54 = v52 & int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 68, 2))) = uint16(v54)
	v58 = int32(65)
	v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 2))))
	v62 = (v50 + v59) & int32(65535)
	if base.Ui32(v58) <= base.Ui32(v62) {
		v65 = v58
	} else {
		v65 = v62
	}
	v69 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = base.B2i32(v50 != v48) + v65 + (v6^int32(1))&base.B2i32(v62 != v69)
	return v69
}
func F__ZNK27Type_handler_decimal_result34Item_func_minus_fix_length_and_decEP15Item_func_minus(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 10, 1))))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 10, 1))))
	v8 = v5 & v7
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))) = uint8(v8)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 912, 4)))
	m.T0[v11].(func(*base.Module, int32))(m, l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))))
		if v16 != int32(39) {
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			if base.Ui32(int32(39)) < base.Ui32(v19) {
			} else {
				v23 = v19 - int32(1)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 2))) = uint16(v23)
			}
		}
		F__ZN15Item_func_minus17fix_unsigned_flagEv(m, l1)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	}
}
func F__ZNK27Type_handler_decimal_result35Item_func_hybrid_field_type_val_intEP27Item_func_hybrid_field_type(m *base.Module, l0 int32, l1 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v25 int32
	_ = v25
	var v27 int64
	_ = v27
	v5 = m.G0
	v7 = v5 + int32(-64)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 24, 4))) = v5 + int32(-36)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 888, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32, int32) int32)(m, l1, v5+int32(-56))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int64(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v18
		if v18 != 0 {
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 1))))
			v24 = F__ZNK10my_decimal11to_longlongEb(m, v18, v23)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int64(0)
			} else {
				v27 = v24
				m.G0 = v7 - int32(-64)
				return v27
			}
		} else {
			v27 = int64(0)
			m.G0 = v7 - int32(-64)
			return v27
		}
	}
}
func F__ZNK27Type_handler_decimal_result36Item_func_hybrid_field_type_get_dateEP3THDP27Item_func_hybrid_field_typePN8Temporal4WarnEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	if l4 == int32(0) {
		m.G0 = v9 - int32(-64)
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(9)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v7 + int32(-36)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 888, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32, int32) int32)(m, l2, v7+int32(-56))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v22
			if v22 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4))) = int32(-2)
				m.G0 = v9 - int32(-64)
				return
			} else {
				F__ZN8Temporal17make_from_decimalEP3THDPNS_4WarnEPK10my_decimal11date_mode_t(m, l4, l1, l3, v22, l5)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return
				} else {
					m.G0 = v9 - int32(-64)
					return
				}
			}
		}
	}
}
