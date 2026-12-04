package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_dynamic_column_time_read_internal(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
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
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v103 int32
	_ = v103
	switch l2 - int32(3) {
	case 0:
		v47 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v47
		v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v50 = int32(63)
		v51 = v49 & v50
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v51
		v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
		v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v61 = v53<<(uint(int32(2))%32)&int32(60) | int32(base.Ui32(v58)>>(uint(int32(6))%32))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v61
		v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
		v66 = int32(4)
		v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
		v71 = v63&v50<<(uint(v66)%32) | int32(base.Ui32(v68)>>(uint(v66)%32))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v71
		v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
		v75 = int32(base.Ui32(v73) >> (uint(int32(7)) % 32))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))) = uint8(v75)
		v78 = v51
		v80 = v61
		v81 = v71
		v82 = v47
		if base.Ui32(int32(59)) < base.Ui32(v78) {
			v96 = int32(-1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v96
			v103 = v96
		} else {
			if base.Ui32(int32(59)) < base.Ui32(v80) {
				v96 = int32(-1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v96
				v103 = v96
			} else {
				if base.Ui32(int32(838)) < base.Ui32(v81) {
					v96 = int32(-1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v96
					v103 = v96
				} else {
					v89 = int32(0)
					if v82 == v89 {
						v103 = v89
					} else {
						v96 = int32(-1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v96
						v103 = v96
					}
				}
			}
		}
	default:
		v96 = int32(-1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v96
		v103 = v96
	case 3:
		v9 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
		v15 = v9 | v10&int32(15)<<(uint(int32(16))%32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v15
		v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
		v18 = int32(4)
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
		v25 = v17<<(uint(v18)%32)&int32(48) | int32(base.Ui32(v22)>>(uint(v18)%32))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v25
		v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
		v28 = int32(2)
		v29 = int32(base.Ui32(v27) >> (uint(v28) % 32))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v29
		v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
		v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
		v37 = v31 | v32&int32(3)<<(uint(int32(8))%32)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v37
		v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 5, 1))))
		v43 = int32(base.Ui32(v39)>>(uint(v28)%32)) & int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 1))) = uint8(v43)
		v78 = v25
		v80 = v29
		v81 = v37
		v82 = base.B2i32(base.Ui32(int32(999999)) < base.Ui32(v15))
		if base.Ui32(int32(59)) < base.Ui32(v78) {
			v96 = int32(-1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v96
			v103 = v96
		} else {
			if base.Ui32(int32(59)) < base.Ui32(v80) {
				v96 = int32(-1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v96
				v103 = v96
			} else {
				if base.Ui32(int32(838)) < base.Ui32(v81) {
					v96 = int32(-1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v96
					v103 = v96
				} else {
					v89 = int32(0)
					if v82 == v89 {
						v103 = v89
					} else {
						v96 = int32(-1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v96
						v103 = v96
					}
				}
			}
		}
	}
	return v103
}
func F_dynamic_column_update_copy(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v171 int32
	_ = v171
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v206 int32
	_ = v206
	var v213 int32
	_ = v213
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238, v238__h uint64
	_, _ = v238, v238__h
	var v239 int32
	_ = v239
	var v253 int32
	_ = v253
	var v262 int32
	_ = v262
	var v270 int32
	_ = v270
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v315 int32
	_ = v315
	var v324 int32
	_ = v324
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v341 int32
	_ = v341
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v391 int32
	_ = v391
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v464 int32
	_ = v464
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int32
	_ = v510
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v551 int32
	_ = v551
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v625 int32
	_ = v625
	var v633 int32
	_ = v633
	v7 = int32(0)
	v29 = m.G0
	v31 = v29 - int32(112)
	m.G0 = v31
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 36, 4)))
	v42 = v40 * int32(48)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16215600, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	v48 = int32(80)
	v51 = F_init_dynamic_string(m, v31+int32(96), v7, v38+(v39+(v43+v44))+v48, v48)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v31 + int32(112)
	return v633
L2:
	;
	return int32(0)
L3:
	;
	if v51 != 0 {
		v633 = int32(-3)
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if v43 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 96, 4)))
	base.MemoryFill(m, v55, int32(0), v43)
	goto L7
L6:
	;
	goto L7
L7:
	;
	v61 = v42 + int32(16215600)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 28, 4)))
	m.T0[v62].(func(*base.Module, int32, int32))(m, v31+int32(96), l4)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L2
	} else {
		goto L8
	}
L8:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 44, 4))) = v65
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 52, 4))) = v67
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 28, 4)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	v72 = v69 + (v70 + v43)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 100, 4))) = v72
	v77 = l3 + int32(56)
	v87 = v31 + int32(76)
	v97 = int32(0)
	v98 = v42
	v102 = v7
	goto L9
L9:
	;
	if base.Ui32(v97) < base.Ui32(l2) {
		goto L15
	} else {
		goto L16
	}
L10:
	;
	F_dynstr_free(m, v31+int32(96))
	mBase = m.M
	v625 = m.ExcPending
	if v625 != 0 {
		goto L2
	} else {
		goto L85
	}
L11:
	;
	if base.Ui32(v102) < base.Ui32(v286) {
		goto L30
	} else {
		goto L31
	}
L12:
	;
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	v282 = v253
	v284 = v270
	v286 = v270
	v291 = v262
	goto L11
L13:
	;
	F_dynstr_free(m, l0)
	mBase = m.M
	v236 = m.ExcPending
	if v236 != 0 {
		goto L2
	} else {
		goto L28
	}
L14:
	;
	v188 = base.B2i32(base.Ui32(v97) < base.Ui32(l2))
	if l2 == v171 {
		v253 = v171
		v262 = v188
		goto L12
	} else {
		goto L23
	}
L15:
	;
	v127 = l1 + int32(60) + v97<<(uint(int32(6))%32)
	v132 = v97
	goto L18
L16:
	;
	goto L17
L17:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	if base.Ui32(v158) <= base.Ui32(v102) {
		goto L13
	} else {
		goto L22
	}
L18:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 4)))
	if v149 != int32(3) {
		v171 = v132
		goto L14
	} else {
		goto L20
	}
L19:
	;
	v253 = l2
	v262 = int32(0)
	goto L12
L20:
	;
	v155 = v132 + int32(1)
	if l2 != v155 {
		v127 = v127 - int32(-64)
		v132 = v155
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v171 = v97
	goto L14
L23:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v198 = l1 + v171<<(uint(int32(6))%32)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 8, 4)))
	v206 = v190 + v191*(v102-int32(1))
	v213 = v102
	goto L24
L24:
	;
	v229 = v213 + int32(1)
	v230 = v206 + v191
	if base.Ui32(v230) < base.Ui32(v199) {
		v206 = v230
		v213 = v229
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v233 = v229 - int32(1)
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 60, 4)))
	switch v234 {
	case 0, 2:
		v282 = v171
		v284 = v229
		v286 = v233
		v291 = v188
		goto L11
	default:
		goto L27
	}
L26:
	;
	goto L25
L27:
	;
	v282 = v171
	v284 = v233
	v286 = v233
	v291 = v188
	goto L11
L28:
	;
	v239 = int32(0)
	base.Simd_p_fx742(m, v31, l0)
	v633 = v239
	goto L1
L29:
	;
	goto L10
L30:
	;
	v315 = v102
	v324 = v98
	goto L33
L31:
	;
	v551 = v98
	goto L32
L32:
	;
	if v291 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L33:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v332 = v331 * v315
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v334 = v332 + v333
	v335 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 2))))
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	if v336 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 20, 4)))
	v493 = v490 + v491*v102
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 44, 4))) = v493
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 36, 4)))
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498*int32(48))), 16215644, 4)))
	v502 = m.T0[v501].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3-int32(-64), v77, v493+int32(2), v497)
	mBase = m.M
	v503 = m.ExcPending
	if v503 != 0 {
		goto L2
	} else {
		goto L65
	}
L35:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33*int32(48)+int32(16215600))), 44, 4)))
	v473 = m.T0[v472].(func(*base.Module, int32, int32, int32, int32) int32)(m, v31+int32(76), v31+int32(84), v334+int32(2), v471)
	mBase = m.M
	v474 = m.ExcPending
	if v474 != 0 {
		goto L2
	} else {
		goto L56
	}
L36:
	;
	if l5 != 0 {
		goto L39
	} else {
		goto L40
	}
L37:
	;
	goto L38
L38:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 28, 4)))
	if base.Ui32(v419) < base.Ui32(v335) {
		goto L29
	} else {
		goto L49
	}
L39:
	;
	if v335 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 80, 4))) = v335
	v464 = v31 + int32(80)
	goto L35
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 4))) = v391
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 92, 4))) = v87 - v391
	v464 = v31 + int32(88)
	goto L35
L43:
	;
	v341 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 75, 1))) = uint8(v341)
	v391 = v31 + int32(75)
	goto L42
L44:
	;
	goto L45
L45:
	;
	v349 = v335
	v351 = v87
	goto L46
L46:
	;
	v372 = v351 - int32(1)
	v373 = int32(10)
	v374 = base.I32_div_u_s(v349, v373)
	v379 = v349 - v374*v373 | int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))) = uint8(v379)
	if base.Ui32(int32(9)) < base.Ui32(v349) {
		v349 = v374
		v351 = v372
		goto L46
	} else {
		goto L48
	}
L47:
	;
	v391 = v372
	goto L42
L48:
	;
	goto L47
L49:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 88, 4))) = v421 + v335
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v424 == v331+v332 {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 92, 4))) = v431 - v335
	v464 = v31 + int32(88)
	goto L35
L51:
	;
	v431 = v419
	goto L50
L52:
	;
	goto L53
L53:
	;
	v428 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331+v334)), 0, 2))))
	if base.Ui32(v428) < base.Ui32(v335) {
		goto L29
	} else {
		goto L54
	}
L54:
	;
	if base.Ui32(v419) < base.Ui32(v428) {
		goto L29
	} else {
		goto L55
	}
L55:
	;
	v431 = v428
	goto L50
L56:
	;
	if v473 != 0 {
		goto L29
	} else {
		goto L57
	}
L57:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 84, 4)))
	if v315 != v102 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	if base.Ui32(v475) < base.Ui32(v324) {
		goto L29
	} else {
		goto L61
	}
L59:
	;
	v478 = v475
	goto L60
L60:
	;
	v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v282<<(uint(int32(6))%32))), 24, 4)))
	v480 = v475 + v479
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 84, 4))) = v480
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v482
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
	v485 = m.T0[v484].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, v464, v31, v480)
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L2
	} else {
		goto L62
	}
L61:
	;
	v478 = v324
	goto L60
L62:
	;
	if v485 != 0 {
		goto L29
	} else {
		goto L63
	}
L63:
	;
	v488 = v315 + int32(1)
	if v488 != v286 {
		v315 = v488
		v324 = v478
		goto L33
	} else {
		goto L64
	}
L64:
	;
	goto L34
L65:
	;
	if v502 != 0 {
		goto L29
	} else {
		goto L66
	}
L66:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 56, 4)))
	if base.Ui32(v504) < base.Ui32(v505) {
		goto L29
	} else {
		goto L67
	}
L67:
	;
	v508 = v490 + v491*v286
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	if v508 == v509+v510 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v527 = v504
	v528 = v504 - v505
	goto L70
L69:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v519 = m.T0[v501].(func(*base.Module, int32, int32, int32, int32) int32)(m, v31+int32(88), v31, v508+int32(2), v518)
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		goto L2
	} else {
		goto L71
	}
L70:
	;
	if v528 < int32(0) {
		goto L29
	} else {
		goto L74
	}
L71:
	;
	if v519 != 0 {
		goto L29
	} else {
		goto L72
	}
L72:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if base.Ui32(v521) < base.Ui32(v522) {
		goto L29
	} else {
		goto L73
	}
L73:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	v527 = v521
	v528 = v522 - v524
	goto L70
L74:
	;
	if base.Ui32(v527-v478) < base.Ui32(v528) {
		goto L29
	} else {
		goto L75
	}
L75:
	;
	if v528 != 0 {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 96, 4)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 100, 4)))
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	base.MemoryCopy(m, v533+v534, v536+v478, v528)
	goto L78
L77:
	;
	goto L78
L78:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 100, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 100, 4))) = v539 + v528
	v551 = v478
	goto L32
L79:
	;
	v97 = v282 + int32(1)
	v98 = v551
	v102 = v284
	goto L9
L80:
	;
	v574 = l1 + v282<<(uint(int32(6))%32)
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 60, 4)))
	if base.Ui32(int32(1)) < base.Ui32(v575) {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 4, 4)))
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 4)))
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 100, 4)))
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
	v583 = m.T0[v582].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, v578, v579, v580-v72)
	mBase = m.M
	v584 = m.ExcPending
	if v584 != 0 {
		goto L2
	} else {
		goto L82
	}
L82:
	;
	if v583 != 0 {
		goto L29
	} else {
		goto L83
	}
L83:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574)), 0, 4)))
	v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 36, 4)))
	v589 = F_data_store(m, v31+int32(96), v587, v588)
	mBase = m.M
	v590 = m.ExcPending
	if v590 != 0 {
		goto L2
	} else {
		goto L84
	}
L84:
	;
	goto L79
L85:
	;
	v633 = int32(-1)
	goto L1
}
func F_insert_dynamic(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v4 == v5 {
		v7 = F_alloc_dynamic(m, l0)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				return int32(1)
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				v23 = v15
				v24 = v7
				if v23 != 0 {
					base.MemoryCopy(m, v24, l1, v23)
				} else {
				}
				return int32(0)
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v4 + int32(1)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v23 = v20
		v24 = v19 + v20*v4
		if v23 != 0 {
			base.MemoryCopy(m, v24, l1, v23)
		} else {
		}
		return int32(0)
	}
}
