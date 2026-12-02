package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN17Field_assoc_array15create_packableEP3THDP5Field(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v152 int32
	_ = v152
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	v4 = int32(0)
	v7 = m.G0
	if l2 == v4 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v61 = F__ZN10Item_fieldC2EP3THDP5Field(m, v23, l1, l2)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L6
	} else {
		goto L26
	}
L2:
	;
	return v59
L3:
	;
	goto L14
L4:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v10 != int32(16057568) {
		goto L3
	} else {
		goto L5
	}
L5:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 492, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
	v17 = F__ZN9Field_row17row_create_fieldsEP3THDRK16Spvar_definition(m, l2, l1, v16)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	return int32(0)
L7:
	;
	if v17 != 0 {
		v59 = v4
		goto L2
	} else {
		goto L8
	}
L8:
	;
	goto L9
L9:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v23 = F_alloc_root(m, v21, int32(208))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L6
	} else {
		goto L13
	}
L12:
	;
	goto L1
L13:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L14:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v33 = F_alloc_root(m, v31, int32(192))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v33 != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L6
	} else {
		goto L18
	}
L17:
	;
	goto L15
L18:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L19:
	;
	v41 = F__ZN10Item_fieldC2EP3THDP5Field(m, v33, l1, l2)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L6
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	if v33 != 0 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 188, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 180, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 176, 4))) = int32(16894992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 148, 4))) = int32(16894952)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = int32(16894056)
	goto L21
L23:
	;
	v57 = v33 + int32(176)
	goto L25
L24:
	;
	v57 = int32(0)
	goto L25
L25:
	;
	v59 = v57
	goto L2
L26:
	;
	v63 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 204, 4))) = v63
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 196, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 188, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 176, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 192, 4))) = int32(16892968)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 148, 4))) = int32(16892928)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 4))) = int32(16892032)
	v80 = m.G0
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 152, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 568, 4)))
	v87 = m.T0[v86].(func(*base.Module, int32) int32)(m, v84)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L6
	} else {
		goto L28
	}
L27:
	;
	if v159 != 0 {
		goto L46
	} else {
		goto L47
	}
L28:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 588, 4)))
	v91 = F__ZN9Item_args15alloc_argumentsEP3THDj(m, v61+int32(176), l1, v90)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L6
	} else {
		goto L29
	}
L29:
	;
	if v91 != 0 {
		v159 = int32(1)
		goto L27
	} else {
		goto L30
	}
L30:
	;
	v93 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 188, 4))) = v93
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 588, 4)))
	if v97 != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v98 = v93
	goto L34
L32:
	;
	v152 = int32(0)
	goto L33
L33:
	;
	v159 = v152
	goto L27
L34:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 116, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v98<<(uint(int32(2))%32))), 0, 4)))
	goto L36
L35:
	;
	v152 = int32(0)
	goto L33
L36:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v111 = F_alloc_root(m, v109, int32(176))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	if v111 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	m.ExcPending = 0
	m.G0 = v80
	F__ZSt9terminatev(m)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L6
	} else {
		goto L40
	}
L39:
	;
	goto L37
L40:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L41:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 176, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v122<<(uint(int32(2))%32))), 0, 4))) = int32(0)
	v159 = int32(1)
	goto L27
L42:
	;
	goto L43
L43:
	;
	v129 = F__ZN10Item_fieldC2EP3THDP5Field(m, v111, l1, v108)
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L6
	} else {
		goto L44
	}
L44:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 176, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+v132<<(uint(int32(2))%32))), 0, 4))) = v129
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 188, 4)))
	v139 = v137 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 188, 4))) = v139
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 588, 4)))
	if base.Ui32(v139) < base.Ui32(v142) {
		v98 = v139
		goto L34
	} else {
		goto L45
	}
L45:
	;
	goto L35
L46:
	;
	v160 = v63
	goto L48
L47:
	;
	v160 = v61 + int32(192)
	goto L48
L48:
	;
	return v160
}
func F__ZN17Field_new_decimal11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	v5 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v6 = F_bin2decimal(m, v3, l1, v4, v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6&int32(30) != 0 {
			v14 = F__Z25decimal_operation_resultsiPKcS0_(m, v6, int32(8951523), int32(8762854))
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return int32(0)
			} else {
				return l1
			}
		} else {
			return l1
		}
	}
}
func F__ZN17Field_new_decimal5storeEd(m *base.Module, l0 int32, l1 float64) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v102, v102__h uint64
	_, _ = v102, v102__h
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v131 int32
	_ = v131
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v252 int32
	_ = v252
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
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v303, v303__h uint64
	_, _ = v303, v303__h
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v374 int32
	_ = v374
	var v377, v377__h uint64
	_, _ = v377, v377__h
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v423 int32
	_ = v423
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v483 int64
	_ = v483
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v496 int32
	_ = v496
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	v8 = m.G0
	v10 = v8 - int32(80)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = int32(9)
	v15 = v10 + int32(40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v17 != 0 {
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 32, 4)))
		v23 = v18
	} else {
		v19 = m.G1
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(372))), 0, 4)))
		v23 = v22
	}
	v26 = F_double2decimal(m, l1, v10+int32(20))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		if v26&int32(28) != 0 {
			v34 = F__Z25decimal_operation_resultsiPKcS0_(m, v26, int32(8951523), int32(8762854))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				if v26&int32(2) != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v15
					v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 1))))
					v40 = int32(65)
					v41 = int32(0)
					v43 = v10 + int32(20)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 1))) = uint8(v41)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v40
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
					v58 = int32(9)
					v59 = base.I32_div_u_s(v40, v58)
					v62 = v40 - v59*v58
					if v62&int32(65535) != 0 {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v69 - int32(1)
						v75 = v53 + int32(4)
					} else {
						v75 = v53
					}
					v81 = v59 - int32(1)
					if base.Ui32(v81) < base.Ui32(int32(3)) {
						v110 = v75
						v114 = v59
						v118 = v110
						v122 = v114
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(999999999)
							v131 = v122 - int32(1)
							if v131&int32(65535) != 0 {
								v118 = v118 + int32(4)
								v122 = v131
								continue
							} else {
								break
							}
							break
						}
					} else {
						v87 = v81&int32(65535) + int32(1)
						v89 = v87 & int32(131068)
						v97 = v75
						v99 = v89
						for {
							v102, v102__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
							base.Simd_p_v128_store(m, v97, int32(0), v102, v102__h)
							v108 = v99 - int32(4)
							if v108 != 0 {
								v97 = v97 + int32(16)
								v99 = v108
								continue
							} else {
								break
							}
							break
						}
						if v89 == v87 {
						} else {
							v110 = v75 + v89<<(uint(int32(2))%32)
							v114 = v59 - v89
							v118 = v110
							v122 = v114
							for {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(999999999)
								v131 = v122 - int32(1)
								if v131&int32(65535) != 0 {
									v118 = v118 + int32(4)
									v122 = v131
									continue
								} else {
									break
								}
								break
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v41
					v233 = base.B2i32(v39 != int32(0))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 1))) = uint8(v233)
					if v26 == int32(2) {
						v239 = v233
						v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
						v242 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
						v244 = v10 + int32(20)
						v245 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 12, 1))) = uint8(v245)
						v252 = v241 - v242
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = v252
						v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 16, 4)))
						v256 = v252 & int32(65535)
						if v256 == v245 {
							v335 = v254
						} else {
							v259 = int32(9)
							v260 = base.I32_div_u_s(v256, v259)
							v263 = v252 - v260*v259
							if v263&int32(65535) != 0 {
								v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = v270 - int32(1)
								v276 = v254 + int32(4)
							} else {
								v276 = v254
							}
							if base.Ui32(v252&int32(65535)) < base.Ui32(int32(9)) {
								v335 = v276
							} else {
								v282 = v260 - int32(1)
								if base.Ui32(v282) < base.Ui32(int32(3)) {
									v311 = v276
									v315 = v260
									v319 = v311
									v323 = v315
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4))) = int32(999999999)
										v330 = v319 + int32(4)
										v332 = v323 - int32(1)
										if v332&int32(65535) != 0 {
											v319 = v330
											v323 = v332
											continue
										} else {
											break
										}
										break
									}
									v335 = v330
								} else {
									v288 = v282&int32(65535) + int32(1)
									v290 = v288 & int32(131068)
									v294 = v276 + v290<<(uint(int32(2))%32)
									v298 = v276
									v300 = v290
									for {
										v303, v303__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
										base.Simd_p_v128_store(m, v298, int32(0), v303, v303__h)
										v309 = v300 - int32(4)
										if v309 != 0 {
											v298 = v298 + int32(16)
											v300 = v309
											continue
										} else {
											break
										}
										break
									}
									if v290 == v288 {
										v335 = v294
									} else {
										v311 = v294
										v315 = v260 - v290
										v319 = v311
										v323 = v315
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4))) = int32(999999999)
											v330 = v319 + int32(4)
											v332 = v323 - int32(1)
											if v332&int32(65535) != 0 {
												v319 = v330
												v323 = v332
												continue
											} else {
												break
											}
											break
										}
										v335 = v330
									}
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 4, 4))) = v242
						if v242 == int32(0) {
						} else {
							v346 = int32(9)
							v347 = base.I32_div_u_s(v242, v346)
							v352 = (v242 - v347*v346) & int32(65535)
							if base.Ui32(v242) < base.Ui32(v346) {
								v412 = v335
							} else {
								v356 = v347 - int32(1)
								if base.Ui32(v356) < base.Ui32(int32(3)) {
									v388 = v335
									v389 = v347
									v396 = v388
									v397 = v389
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4))) = int32(999999999)
										v404 = v396 + int32(4)
										v406 = v397 - int32(1)
										if v406&int32(65535) != 0 {
											v396 = v404
											v397 = v406
											continue
										} else {
											break
										}
										break
									}
									v412 = v404
								} else {
									v362 = v356&int32(65535) + int32(1)
									v364 = v362 & int32(131068)
									v368 = v335 + v364<<(uint(int32(2))%32)
									v369 = v335
									v374 = v364
									for {
										v377, v377__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
										base.Simd_p_v128_store(m, v369, int32(0), v377, v377__h)
										v383 = v374 - int32(4)
										if v383 != 0 {
											v369 = v369 + int32(16)
											v374 = v383
											continue
										} else {
											break
										}
										break
									}
									if v364 == v362 {
										v412 = v368
									} else {
										v388 = v368
										v389 = v347 - v364
										v396 = v388
										v397 = v389
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4))) = int32(999999999)
											v404 = v396 + int32(4)
											v406 = v397 - int32(1)
											if v406&int32(65535) != 0 {
												v396 = v404
												v397 = v406
												continue
											} else {
												break
											}
											break
										}
										v412 = v404
									}
								}
							}
							if v352 == int32(0) {
							} else {
								v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352<<(uint(int32(2))%32)+int32(16035068))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4))) = v423
							}
						}
						if v239&int32(255) == int32(0) {
						} else {
							v437 = int32(1)
							v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
							if v438 == v437 {
								v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
								v442 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4))) = v442
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 8))) = int64(1)
								v447 = v442
							} else {
								v447 = v437
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 1))) = uint8(v447)
						}
					} else {
					}
					v451 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10461, 1))) = uint8(v451)
					v455 = v451
				} else {
					switch v26 {
					case 0:
						v455 = int32(1)
					default:
						v451 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10461, 1))) = uint8(v451)
						v455 = v451
					case 2:
						v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 1))))
						v239 = v238
						v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
						v242 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
						v244 = v10 + int32(20)
						v245 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 12, 1))) = uint8(v245)
						v252 = v241 - v242
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = v252
						v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 16, 4)))
						v256 = v252 & int32(65535)
						if v256 == v245 {
							v335 = v254
						} else {
							v259 = int32(9)
							v260 = base.I32_div_u_s(v256, v259)
							v263 = v252 - v260*v259
							if v263&int32(65535) != 0 {
								v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = v270 - int32(1)
								v276 = v254 + int32(4)
							} else {
								v276 = v254
							}
							if base.Ui32(v252&int32(65535)) < base.Ui32(int32(9)) {
								v335 = v276
							} else {
								v282 = v260 - int32(1)
								if base.Ui32(v282) < base.Ui32(int32(3)) {
									v311 = v276
									v315 = v260
									v319 = v311
									v323 = v315
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4))) = int32(999999999)
										v330 = v319 + int32(4)
										v332 = v323 - int32(1)
										if v332&int32(65535) != 0 {
											v319 = v330
											v323 = v332
											continue
										} else {
											break
										}
										break
									}
									v335 = v330
								} else {
									v288 = v282&int32(65535) + int32(1)
									v290 = v288 & int32(131068)
									v294 = v276 + v290<<(uint(int32(2))%32)
									v298 = v276
									v300 = v290
									for {
										v303, v303__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
										base.Simd_p_v128_store(m, v298, int32(0), v303, v303__h)
										v309 = v300 - int32(4)
										if v309 != 0 {
											v298 = v298 + int32(16)
											v300 = v309
											continue
										} else {
											break
										}
										break
									}
									if v290 == v288 {
										v335 = v294
									} else {
										v311 = v294
										v315 = v260 - v290
										v319 = v311
										v323 = v315
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4))) = int32(999999999)
											v330 = v319 + int32(4)
											v332 = v323 - int32(1)
											if v332&int32(65535) != 0 {
												v319 = v330
												v323 = v332
												continue
											} else {
												break
											}
											break
										}
										v335 = v330
									}
								}
							}
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 4, 4))) = v242
						if v242 == int32(0) {
						} else {
							v346 = int32(9)
							v347 = base.I32_div_u_s(v242, v346)
							v352 = (v242 - v347*v346) & int32(65535)
							if base.Ui32(v242) < base.Ui32(v346) {
								v412 = v335
							} else {
								v356 = v347 - int32(1)
								if base.Ui32(v356) < base.Ui32(int32(3)) {
									v388 = v335
									v389 = v347
									v396 = v388
									v397 = v389
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4))) = int32(999999999)
										v404 = v396 + int32(4)
										v406 = v397 - int32(1)
										if v406&int32(65535) != 0 {
											v396 = v404
											v397 = v406
											continue
										} else {
											break
										}
										break
									}
									v412 = v404
								} else {
									v362 = v356&int32(65535) + int32(1)
									v364 = v362 & int32(131068)
									v368 = v335 + v364<<(uint(int32(2))%32)
									v369 = v335
									v374 = v364
									for {
										v377, v377__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
										base.Simd_p_v128_store(m, v369, int32(0), v377, v377__h)
										v383 = v374 - int32(4)
										if v383 != 0 {
											v369 = v369 + int32(16)
											v374 = v383
											continue
										} else {
											break
										}
										break
									}
									if v364 == v362 {
										v412 = v368
									} else {
										v388 = v368
										v389 = v347 - v364
										v396 = v388
										v397 = v389
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4))) = int32(999999999)
											v404 = v396 + int32(4)
											v406 = v397 - int32(1)
											if v406&int32(65535) != 0 {
												v396 = v404
												v397 = v406
												continue
											} else {
												break
											}
											break
										}
										v412 = v404
									}
								}
							}
							if v352 == int32(0) {
							} else {
								v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352<<(uint(int32(2))%32)+int32(16035068))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4))) = v423
							}
						}
						if v239&int32(255) == int32(0) {
						} else {
							v437 = int32(1)
							v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
							if v438 == v437 {
								v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
								v442 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4))) = v442
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 8))) = int64(1)
								v447 = v442
							} else {
								v447 = v437
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 1))) = uint8(v447)
						}
						v451 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10461, 1))) = uint8(v451)
						v455 = v451
					}
				}
				v460 = F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi(m, l0, v10+int32(20), v10+int32(76))
				mBase = m.M
				v461 = m.ExcPending
				if v461 != 0 {
					return int32(0)
				} else {
					if v460 != 0 {
						if v460|v455 != 0 {
							v503 = v460
							m.G0 = v10 + int32(80)
							return v503
						} else {
							v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10461, 1))))
							if v468 != 0 {
								v503 = v26
								m.G0 = v10 + int32(80)
								return v503
							} else {
								if v26 != int32(2) {
									v503 = int32(0)
									m.G0 = v10 + int32(80)
									return v503
								} else {
									v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									if v472 != 0 {
										v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 32, 4)))
										v478 = v473
									} else {
										v474 = m.G1
										v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+int32(372))), 0, 4)))
										v478 = v477
									}
									v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10364, 4)))
									if v479 < int32(2) {
										v503 = int32(1)
										m.G0 = v10 + int32(80)
										return v503
									} else {
										v483 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10072, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10072, 8))) = v483 + int64(1)
										v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 2516, 4)))
										v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
										v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 1056, 4)))
										v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 16248, 4)))
										v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 688, 4)))
										v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 64, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v493
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v490
										v496 = int32(1)
										F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v478, v496, int32(1264), v489, v10)
										mBase = m.M
										v500 = m.ExcPending
										if v500 != 0 {
											return int32(0)
										} else {
											v503 = v496
											m.G0 = v10 + int32(80)
											return v503
										}
									}
								}
							}
						}
					} else {
						v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 4)))
						if v462 != int32(1) {
							if v460|v455 != 0 {
								v503 = v460
								m.G0 = v10 + int32(80)
								return v503
							} else {
								v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10461, 1))))
								if v468 != 0 {
									v503 = v26
									m.G0 = v10 + int32(80)
									return v503
								} else {
									if v26 != int32(2) {
										v503 = int32(0)
										m.G0 = v10 + int32(80)
										return v503
									} else {
										v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										if v472 != 0 {
											v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 32, 4)))
											v478 = v473
										} else {
											v474 = m.G1
											v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+int32(372))), 0, 4)))
											v478 = v477
										}
										v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10364, 4)))
										if v479 < int32(2) {
											v503 = int32(1)
											m.G0 = v10 + int32(80)
											return v503
										} else {
											v483 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10072, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10072, 8))) = v483 + int64(1)
											v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 2516, 4)))
											v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
											v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 1056, 4)))
											v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 16248, 4)))
											v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 688, 4)))
											v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 64, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v493
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v490
											v496 = int32(1)
											F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v478, v496, int32(1264), v489, v10)
											mBase = m.M
											v500 = m.ExcPending
											if v500 != 0 {
												return int32(0)
											} else {
												v503 = v496
												m.G0 = v10 + int32(80)
												return v503
											}
										}
									}
								}
							}
						} else {
							F__ZNK5Field8set_noteEji(m, l0)
							mBase = m.M
							v466 = m.ExcPending
							if v466 != 0 {
								return int32(0)
							} else {
								if v460|v455 != 0 {
									v503 = v460
									m.G0 = v10 + int32(80)
									return v503
								} else {
									v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10461, 1))))
									if v468 != 0 {
										v503 = v26
										m.G0 = v10 + int32(80)
										return v503
									} else {
										if v26 != int32(2) {
											v503 = int32(0)
											m.G0 = v10 + int32(80)
											return v503
										} else {
											v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											if v472 != 0 {
												v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 32, 4)))
												v478 = v473
											} else {
												v474 = m.G1
												v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+int32(372))), 0, 4)))
												v478 = v477
											}
											v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10364, 4)))
											if v479 < int32(2) {
												v503 = int32(1)
												m.G0 = v10 + int32(80)
												return v503
											} else {
												v483 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10072, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10072, 8))) = v483 + int64(1)
												v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 2516, 4)))
												v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
												v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 1056, 4)))
												v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
												v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 16248, 4)))
												v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 688, 4)))
												v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 64, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v493
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v490
												v496 = int32(1)
												F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v478, v496, int32(1264), v489, v10)
												mBase = m.M
												v500 = m.ExcPending
												if v500 != 0 {
													return int32(0)
												} else {
													v503 = v496
													m.G0 = v10 + int32(80)
													return v503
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
			if v26&int32(2) != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = v15
				v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 1))))
				v40 = int32(65)
				v41 = int32(0)
				v43 = v10 + int32(20)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 1))) = uint8(v41)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v40
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
				v58 = int32(9)
				v59 = base.I32_div_u_s(v40, v58)
				v62 = v40 - v59*v58
				if v62&int32(65535) != 0 {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v69 - int32(1)
					v75 = v53 + int32(4)
				} else {
					v75 = v53
				}
				v81 = v59 - int32(1)
				if base.Ui32(v81) < base.Ui32(int32(3)) {
					v110 = v75
					v114 = v59
					v118 = v110
					v122 = v114
					for {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(999999999)
						v131 = v122 - int32(1)
						if v131&int32(65535) != 0 {
							v118 = v118 + int32(4)
							v122 = v131
							continue
						} else {
							break
						}
						break
					}
				} else {
					v87 = v81&int32(65535) + int32(1)
					v89 = v87 & int32(131068)
					v97 = v75
					v99 = v89
					for {
						v102, v102__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
						base.Simd_p_v128_store(m, v97, int32(0), v102, v102__h)
						v108 = v99 - int32(4)
						if v108 != 0 {
							v97 = v97 + int32(16)
							v99 = v108
							continue
						} else {
							break
						}
						break
					}
					if v89 == v87 {
					} else {
						v110 = v75 + v89<<(uint(int32(2))%32)
						v114 = v59 - v89
						v118 = v110
						v122 = v114
						for {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 4))) = int32(999999999)
							v131 = v122 - int32(1)
							if v131&int32(65535) != 0 {
								v118 = v118 + int32(4)
								v122 = v131
								continue
							} else {
								break
							}
							break
						}
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v41
				v233 = base.B2i32(v39 != int32(0))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 1))) = uint8(v233)
				if v26 == int32(2) {
					v239 = v233
					v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
					v242 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
					v244 = v10 + int32(20)
					v245 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 12, 1))) = uint8(v245)
					v252 = v241 - v242
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = v252
					v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 16, 4)))
					v256 = v252 & int32(65535)
					if v256 == v245 {
						v335 = v254
					} else {
						v259 = int32(9)
						v260 = base.I32_div_u_s(v256, v259)
						v263 = v252 - v260*v259
						if v263&int32(65535) != 0 {
							v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = v270 - int32(1)
							v276 = v254 + int32(4)
						} else {
							v276 = v254
						}
						if base.Ui32(v252&int32(65535)) < base.Ui32(int32(9)) {
							v335 = v276
						} else {
							v282 = v260 - int32(1)
							if base.Ui32(v282) < base.Ui32(int32(3)) {
								v311 = v276
								v315 = v260
								v319 = v311
								v323 = v315
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4))) = int32(999999999)
									v330 = v319 + int32(4)
									v332 = v323 - int32(1)
									if v332&int32(65535) != 0 {
										v319 = v330
										v323 = v332
										continue
									} else {
										break
									}
									break
								}
								v335 = v330
							} else {
								v288 = v282&int32(65535) + int32(1)
								v290 = v288 & int32(131068)
								v294 = v276 + v290<<(uint(int32(2))%32)
								v298 = v276
								v300 = v290
								for {
									v303, v303__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
									base.Simd_p_v128_store(m, v298, int32(0), v303, v303__h)
									v309 = v300 - int32(4)
									if v309 != 0 {
										v298 = v298 + int32(16)
										v300 = v309
										continue
									} else {
										break
									}
									break
								}
								if v290 == v288 {
									v335 = v294
								} else {
									v311 = v294
									v315 = v260 - v290
									v319 = v311
									v323 = v315
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4))) = int32(999999999)
										v330 = v319 + int32(4)
										v332 = v323 - int32(1)
										if v332&int32(65535) != 0 {
											v319 = v330
											v323 = v332
											continue
										} else {
											break
										}
										break
									}
									v335 = v330
								}
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 4, 4))) = v242
					if v242 == int32(0) {
					} else {
						v346 = int32(9)
						v347 = base.I32_div_u_s(v242, v346)
						v352 = (v242 - v347*v346) & int32(65535)
						if base.Ui32(v242) < base.Ui32(v346) {
							v412 = v335
						} else {
							v356 = v347 - int32(1)
							if base.Ui32(v356) < base.Ui32(int32(3)) {
								v388 = v335
								v389 = v347
								v396 = v388
								v397 = v389
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4))) = int32(999999999)
									v404 = v396 + int32(4)
									v406 = v397 - int32(1)
									if v406&int32(65535) != 0 {
										v396 = v404
										v397 = v406
										continue
									} else {
										break
									}
									break
								}
								v412 = v404
							} else {
								v362 = v356&int32(65535) + int32(1)
								v364 = v362 & int32(131068)
								v368 = v335 + v364<<(uint(int32(2))%32)
								v369 = v335
								v374 = v364
								for {
									v377, v377__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
									base.Simd_p_v128_store(m, v369, int32(0), v377, v377__h)
									v383 = v374 - int32(4)
									if v383 != 0 {
										v369 = v369 + int32(16)
										v374 = v383
										continue
									} else {
										break
									}
									break
								}
								if v364 == v362 {
									v412 = v368
								} else {
									v388 = v368
									v389 = v347 - v364
									v396 = v388
									v397 = v389
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4))) = int32(999999999)
										v404 = v396 + int32(4)
										v406 = v397 - int32(1)
										if v406&int32(65535) != 0 {
											v396 = v404
											v397 = v406
											continue
										} else {
											break
										}
										break
									}
									v412 = v404
								}
							}
						}
						if v352 == int32(0) {
						} else {
							v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352<<(uint(int32(2))%32)+int32(16035068))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4))) = v423
						}
					}
					if v239&int32(255) == int32(0) {
					} else {
						v437 = int32(1)
						v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
						if v438 == v437 {
							v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
							v442 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4))) = v442
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 8))) = int64(1)
							v447 = v442
						} else {
							v447 = v437
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 1))) = uint8(v447)
					}
				} else {
				}
				v451 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10461, 1))) = uint8(v451)
				v455 = v451
			} else {
				switch v26 {
				case 0:
					v455 = int32(1)
				default:
					v451 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10461, 1))) = uint8(v451)
					v455 = v451
				case 2:
					v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 1))))
					v239 = v238
					v241 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
					v242 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
					v244 = v10 + int32(20)
					v245 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 12, 1))) = uint8(v245)
					v252 = v241 - v242
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 0, 4))) = v252
					v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 16, 4)))
					v256 = v252 & int32(65535)
					if v256 == v245 {
						v335 = v254
					} else {
						v259 = int32(9)
						v260 = base.I32_div_u_s(v256, v259)
						v263 = v252 - v260*v259
						if v263&int32(65535) != 0 {
							v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263&int32(65535)<<(uint(int32(2))%32))), 16035024, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4))) = v270 - int32(1)
							v276 = v254 + int32(4)
						} else {
							v276 = v254
						}
						if base.Ui32(v252&int32(65535)) < base.Ui32(int32(9)) {
							v335 = v276
						} else {
							v282 = v260 - int32(1)
							if base.Ui32(v282) < base.Ui32(int32(3)) {
								v311 = v276
								v315 = v260
								v319 = v311
								v323 = v315
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4))) = int32(999999999)
									v330 = v319 + int32(4)
									v332 = v323 - int32(1)
									if v332&int32(65535) != 0 {
										v319 = v330
										v323 = v332
										continue
									} else {
										break
									}
									break
								}
								v335 = v330
							} else {
								v288 = v282&int32(65535) + int32(1)
								v290 = v288 & int32(131068)
								v294 = v276 + v290<<(uint(int32(2))%32)
								v298 = v276
								v300 = v290
								for {
									v303, v303__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
									base.Simd_p_v128_store(m, v298, int32(0), v303, v303__h)
									v309 = v300 - int32(4)
									if v309 != 0 {
										v298 = v298 + int32(16)
										v300 = v309
										continue
									} else {
										break
									}
									break
								}
								if v290 == v288 {
									v335 = v294
								} else {
									v311 = v294
									v315 = v260 - v290
									v319 = v311
									v323 = v315
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4))) = int32(999999999)
										v330 = v319 + int32(4)
										v332 = v323 - int32(1)
										if v332&int32(65535) != 0 {
											v319 = v330
											v323 = v332
											continue
										} else {
											break
										}
										break
									}
									v335 = v330
								}
							}
						}
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 4, 4))) = v242
					if v242 == int32(0) {
					} else {
						v346 = int32(9)
						v347 = base.I32_div_u_s(v242, v346)
						v352 = (v242 - v347*v346) & int32(65535)
						if base.Ui32(v242) < base.Ui32(v346) {
							v412 = v335
						} else {
							v356 = v347 - int32(1)
							if base.Ui32(v356) < base.Ui32(int32(3)) {
								v388 = v335
								v389 = v347
								v396 = v388
								v397 = v389
								for {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4))) = int32(999999999)
									v404 = v396 + int32(4)
									v406 = v397 - int32(1)
									if v406&int32(65535) != 0 {
										v396 = v404
										v397 = v406
										continue
									} else {
										break
									}
									break
								}
								v412 = v404
							} else {
								v362 = v356&int32(65535) + int32(1)
								v364 = v362 & int32(131068)
								v368 = v335 + v364<<(uint(int32(2))%32)
								v369 = v335
								v374 = v364
								for {
									v377, v377__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
									base.Simd_p_v128_store(m, v369, int32(0), v377, v377__h)
									v383 = v374 - int32(4)
									if v383 != 0 {
										v369 = v369 + int32(16)
										v374 = v383
										continue
									} else {
										break
									}
									break
								}
								if v364 == v362 {
									v412 = v368
								} else {
									v388 = v368
									v389 = v347 - v364
									v396 = v388
									v397 = v389
									for {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 0, 4))) = int32(999999999)
										v404 = v396 + int32(4)
										v406 = v397 - int32(1)
										if v406&int32(65535) != 0 {
											v396 = v404
											v397 = v406
											continue
										} else {
											break
										}
										break
									}
									v412 = v404
								}
							}
						}
						if v352 == int32(0) {
						} else {
							v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352<<(uint(int32(2))%32)+int32(16035068))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4))) = v423
						}
					}
					if v239&int32(255) == int32(0) {
					} else {
						v437 = int32(1)
						v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
						if v438 == v437 {
							v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
							v442 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 4))) = v442
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 8))) = int64(1)
							v447 = v442
						} else {
							v447 = v437
						}
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 1))) = uint8(v447)
					}
					v451 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10461, 1))) = uint8(v451)
					v455 = v451
				}
			}
			v460 = F__ZN17Field_new_decimal11store_valueEPK10my_decimalPi(m, l0, v10+int32(20), v10+int32(76))
			mBase = m.M
			v461 = m.ExcPending
			if v461 != 0 {
				return int32(0)
			} else {
				if v460 != 0 {
					if v460|v455 != 0 {
						v503 = v460
						m.G0 = v10 + int32(80)
						return v503
					} else {
						v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10461, 1))))
						if v468 != 0 {
							v503 = v26
							m.G0 = v10 + int32(80)
							return v503
						} else {
							if v26 != int32(2) {
								v503 = int32(0)
								m.G0 = v10 + int32(80)
								return v503
							} else {
								v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								if v472 != 0 {
									v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 32, 4)))
									v478 = v473
								} else {
									v474 = m.G1
									v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+int32(372))), 0, 4)))
									v478 = v477
								}
								v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10364, 4)))
								if v479 < int32(2) {
									v503 = int32(1)
									m.G0 = v10 + int32(80)
									return v503
								} else {
									v483 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10072, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10072, 8))) = v483 + int64(1)
									v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 2516, 4)))
									v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
									v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 1056, 4)))
									v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
									v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 16248, 4)))
									v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 688, 4)))
									v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 64, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v493
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v490
									v496 = int32(1)
									F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v478, v496, int32(1264), v489, v10)
									mBase = m.M
									v500 = m.ExcPending
									if v500 != 0 {
										return int32(0)
									} else {
										v503 = v496
										m.G0 = v10 + int32(80)
										return v503
									}
								}
							}
						}
					}
				} else {
					v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 4)))
					if v462 != int32(1) {
						if v460|v455 != 0 {
							v503 = v460
							m.G0 = v10 + int32(80)
							return v503
						} else {
							v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10461, 1))))
							if v468 != 0 {
								v503 = v26
								m.G0 = v10 + int32(80)
								return v503
							} else {
								if v26 != int32(2) {
									v503 = int32(0)
									m.G0 = v10 + int32(80)
									return v503
								} else {
									v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
									if v472 != 0 {
										v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 32, 4)))
										v478 = v473
									} else {
										v474 = m.G1
										v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+int32(372))), 0, 4)))
										v478 = v477
									}
									v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10364, 4)))
									if v479 < int32(2) {
										v503 = int32(1)
										m.G0 = v10 + int32(80)
										return v503
									} else {
										v483 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10072, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10072, 8))) = v483 + int64(1)
										v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 2516, 4)))
										v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
										v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 1056, 4)))
										v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 16248, 4)))
										v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 688, 4)))
										v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 64, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v493
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v490
										v496 = int32(1)
										F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v478, v496, int32(1264), v489, v10)
										mBase = m.M
										v500 = m.ExcPending
										if v500 != 0 {
											return int32(0)
										} else {
											v503 = v496
											m.G0 = v10 + int32(80)
											return v503
										}
									}
								}
							}
						}
					} else {
						F__ZNK5Field8set_noteEji(m, l0)
						mBase = m.M
						v466 = m.ExcPending
						if v466 != 0 {
							return int32(0)
						} else {
							if v460|v455 != 0 {
								v503 = v460
								m.G0 = v10 + int32(80)
								return v503
							} else {
								v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 10461, 1))))
								if v468 != 0 {
									v503 = v26
									m.G0 = v10 + int32(80)
									return v503
								} else {
									if v26 != int32(2) {
										v503 = int32(0)
										m.G0 = v10 + int32(80)
										return v503
									} else {
										v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
										if v472 != 0 {
											v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 32, 4)))
											v478 = v473
										} else {
											v474 = m.G1
											v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+int32(372))), 0, 4)))
											v478 = v477
										}
										v479 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10364, 4)))
										if v479 < int32(2) {
											v503 = int32(1)
											m.G0 = v10 + int32(80)
											return v503
										} else {
											v483 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10072, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 10072, 8))) = v483 + int64(1)
											v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 2516, 4)))
											v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 4)))
											v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 1056, 4)))
											v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
											v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 16248, 4)))
											v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 688, 4)))
											v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 64, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v493
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v490
											v496 = int32(1)
											F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v478, v496, int32(1264), v489, v10)
											mBase = m.M
											v500 = m.ExcPending
											if v500 != 0 {
												return int32(0)
											} else {
												v503 = v496
												m.G0 = v10 + int32(80)
												return v503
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
func F__ZN17Field_new_decimal7val_strEP6StringS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
	v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = v7 + int32(-36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(9)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
	v22 = F_bin2decimal(m, v18, v7+int32(-56), v12, v21)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		if v22&int32(30) != 0 {
			v30 = F__Z25decimal_operation_resultsiPKcS0_(m, v22, int32(8951523), int32(8762854))
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				if v11&int32(1) != 0 {
					v37 = v12
				} else {
					v37 = int32(0)
				}
				v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
				v40 = F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m, v7+int32(-56), l1, v37, v38, int32(48))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					m.G0 = v9 - int32(-64)
					if v40 != 0 {
						v46 = int32(0)
					} else {
						v46 = l1
					}
					return v46
				}
			}
		} else {
			if v11&int32(1) != 0 {
				v37 = v12
			} else {
				v37 = int32(0)
			}
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
			v40 = F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m, v7+int32(-56), l1, v37, v38, int32(48))
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return int32(0)
			} else {
				m.G0 = v9 - int32(-64)
				if v40 != 0 {
					v46 = int32(0)
				} else {
					v46 = l1
				}
				return v46
			}
		}
	}
}
func F__ZN17Field_vers_trx_id8get_dateEP13st_mysql_time11date_mode_ty(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int64
	_ = v37
	var v39 int32
	_ = v39
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v72 int32
	_ = v72
	var v73, v73__h uint64
	_, _ = v73, v73__h
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int64
	_ = v91
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(1328)
	m.G0 = v12
	v14 = int32(1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v15 == v5 {
		v105 = v14
		m.G0 = v12 + int32(1328)
		return v105
	} else {
		if l3 == int64(0) {
			v105 = v14
			m.G0 = v12 + int32(1328)
			return v105
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			if v20 == int32(0) {
				v105 = v14
				m.G0 = v12 + int32(1328)
				return v105
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4)))
				if l3 == int64(-1) {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2524, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
					m.T0[v29].(func(*base.Module, int32, int32, int32))(m, v26, l1, int32(2147483647))
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(999999)
						v105 = int32(0)
						m.G0 = v12 + int32(1328)
						return v105
					}
				} else {
					v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
					if l3 == v37 {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v39
						v47 = int32(0)
						base.Simd_p_fx407(m, l0, l1)
						v105 = v47
						m.G0 = v12 + int32(1328)
						return v105
					} else {
						v53 = F__ZN8TR_tableC2EP3THDb(m, v12+int32(16), v23, int32(0))
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							v88 = v5
							v90 = int32(m.ExcTag)
							v91 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							F__ZN8TR_tableD2Ev(m, v88)
							mBase = m.M
							v95 = m.ExcPending
							if v95 != 0 {
							} else {
								{
									m.ExcTag = uint32(v90)
									m.ExcVals[0] = uint64(v91)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v55 = F__ZN8TR_table5queryEy(m, v53, l3)
							mBase = m.M
							v56 = m.ExcPending
							if v56 != 0 {
								v88 = v53
								v90 = int32(m.ExcTag)
								v91 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								F__ZN8TR_tableD2Ev(m, v88)
								mBase = m.M
								v95 = m.ExcPending
								if v95 != 0 {
								} else {
									{
										m.ExcTag = uint32(v90)
										m.ExcVals[0] = uint64(v91)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								if v55 != 0 {
									v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 148, 4)))
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 116, 4)))
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 12, 4)))
									v61 = l0 + int32(140)
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 428, 4)))
									v64 = m.T0[v63].(func(*base.Module, int32, int32, int32) int32)(m, v59, v61, l2)
									mBase = m.M
									v65 = m.ExcPending
									if v65 != 0 {
										v88 = v53
										v90 = int32(m.ExcTag)
										v91 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										F__ZN8TR_tableD2Ev(m, v88)
										mBase = m.M
										v95 = m.ExcPending
										if v95 != 0 {
										} else {
											{
												m.ExcTag = uint32(v90)
												m.ExcVals[0] = uint64(v91)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 32, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v66
										v68 = int32(16)
										v72 = int32(0)
										base.Simd_p_fx42(m, v61, l1)
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8))) = l3
										F__ZN8TR_tableD2Ev(m, v53)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											v105 = v55 ^ int32(1)
											m.G0 = v12 + int32(1328)
											return v105
										}
									}
								} else {
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 2516, 4)))
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 12, 4)))
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 516, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = l3
									F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, v23, int32(1), int32(4129), v79, v12)
									mBase = m.M
									v84 = m.ExcPending
									if v84 != 0 {
										v88 = v53
										v90 = int32(m.ExcTag)
										v91 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v12
										F__ZN8TR_tableD2Ev(m, v88)
										mBase = m.M
										v95 = m.ExcPending
										if v95 != 0 {
										} else {
											{
												m.ExcTag = uint32(v90)
												m.ExcVals[0] = uint64(v91)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										F__ZN8TR_tableD2Ev(m, v53)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											v105 = v55 ^ int32(1)
											m.G0 = v12 + int32(1328)
											return v105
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
