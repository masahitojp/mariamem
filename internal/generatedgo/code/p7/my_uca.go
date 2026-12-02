package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_uca_hash_sort_nopad_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = l2 + l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = l1
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v17
	v21 = F_my_uca_scanner_next_utf8mb3(m, v9+int32(8), v9)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if int32(0) < v21 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v27 = v21
	goto L6
L4:
	;
	goto L5
L5:
	;
	m.G0 = v9 + int32(32)
	return
L6:
	;
	v32 = int32(base.Ui32(v27) >> (uint(int32(8)) % 32))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v33 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	goto L5
L8:
	;
	v83 = F_my_uca_scanner_next_utf8mb3(m, v9+int32(8), v9)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L1
	} else {
		goto L16
	}
L9:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v62 + int32(3)
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v62+v66&int32(63))*(v27&int32(255)) + v66<<(uint(int32(8))%32) ^ v66
	goto L8
L10:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v36 + int32(3)
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = (v36+v40&int32(63))*v32 + v40<<(uint(int32(8))%32) ^ v40
	goto L9
L11:
	;
	goto L12
L12:
	;
	m.T0[v33].(func(*base.Module, int32, int32))(m, l0, v32)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L1
	} else {
		goto L13
	}
L13:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if v52 == int32(0) {
		goto L9
	} else {
		goto L14
	}
L14:
	;
	m.T0[v52].(func(*base.Module, int32, int32))(m, l0, v27&int32(255))
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L1
	} else {
		goto L15
	}
L15:
	;
	goto L8
L16:
	;
	if int32(0) < v83 {
		v27 = v83
		goto L6
	} else {
		goto L17
	}
L17:
	;
	goto L7
}
func F_my_uca_scanner_next_implicit(m *base.Module, l0 int32, l1 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 24, 4)))
	switch v5 {
	case 0:
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v10 = v6 + v7<<(uint(int32(8))%32)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(56))), 0, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(168))), 0, 4)))
		if base.Ui32(int32(1400)) <= base.Ui32(v19) {
			if base.Ui32(v10-int32(19968)) < base.Ui32(int32(20992)) {
				v126 = v10
				v127 = int32(base.Ui32(v10)>>(uint(int32(15))%32)) | int32(64320)
			} else {
				v27 = v10 - int32(64014)
				if base.B2i32(base.Ui32(v27) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v27)%32))&int32(1)) != 0 {
					v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27<<(uint(int32(1))%32))), 13652008, 2))))
					v126 = v107
					v127 = int32(64321)
				} else {
					__sv1, __sv1__h = base.Simd_p_fx2(m, v10, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
					if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
						v126 = v10
						v127 = int32(base.Ui32(v10)>>(uint(int32(15))%32)) + int32(64384)
					} else {
						if base.Ui32(int32(-5763)) < base.Ui32(v10-int32(183970)) {
							v126 = v10
							v127 = int32(base.Ui32(v10)>>(uint(int32(15))%32)) + int32(64384)
						} else {
							if base.Ui32(int32(-7474)) < base.Ui32(v10-int32(191457)) {
								v126 = v10
								v127 = int32(base.Ui32(v10)>>(uint(int32(15))%32)) + int32(64384)
							} else {
								if base.Ui32(v10-int32(201547)) < base.Ui32(int32(-4939)) {
									if base.B2i32(v10&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v10-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
										v126 = v10 + int32(4096)
										v127 = int32(64256)
									} else {
										if base.Ui32(int32(-400)) <= base.Ui32(v10-int32(111360)) {
											v126 = v10 + int32(20112)
											v127 = int32(64257)
										} else {
											if base.Ui32(int32(-512)) <= base.Ui32(v10-int32(101632)) {
												v126 = v10 + int32(29952)
												v127 = int32(64258)
											} else {
												v126 = v10
												v127 = int32(base.Ui32(v10)>>(uint(int32(15))%32)) + int32(64448)
											}
										}
									}
								} else {
									v126 = v10
									v127 = int32(base.Ui32(v10)>>(uint(int32(15))%32)) + int32(64384)
								}
							}
						}
					}
				}
			}
		} else {
			if base.Ui32(v10-int32(19968)) < base.Ui32(int32(20902)) {
				v98 = int32(64320)
			} else {
				v98 = int32(64448)
			}
			if base.Ui32(v10-int32(13312)) < base.Ui32(int32(6582)) {
				v103 = int32(64384)
			} else {
				v103 = v98
			}
			v126 = v10
			v127 = int32(base.Ui32(v10)>>(uint(int32(15))%32)) + v103
		}
		v128 = int32(0)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 2))) = uint16(v128)
		v131 = v126 | int32(32768)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v131)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l0 + int32(12)
		return v127 & int32(65535)
	case 1:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
		return int32(32)
	case 2:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
		return int32(2)
	default:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(13651984)
		return int32(0)
	}
}
func F_my_uca_scanner_next_pad_trim_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v56 int64
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v184 int32
	_ = v184
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v243 int32
	_ = v243
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v286 int32
	_ = v286
	var v294 int32
	_ = v294
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v374 int32
	_ = v374
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v439 int32
	_ = v439
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	v7 = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
	if l3 == v7 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v56
	return
L2:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v61) < base.Ui32(v62) {
		goto L16
	} else {
		goto L17
	}
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v15 + int32(2)
	v56 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
	if v56 != int64(0) {
		goto L1
	} else {
		goto L12
	}
L4:
	;
	if v16&int32(65535) != 0 {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	if v16&int32(65535) == int32(0) {
		goto L2
	} else {
		goto L11
	}
L7:
	;
	v21 = int32(0)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 14, 1))))
	if v23&int32(2) == v21 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(8))), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(4))), 0, 4)))
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
	v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v36<<(uint(int32(6))%32))), 0, 2))))
	v41 = v40
	goto L10
L9:
	;
	v41 = v21
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v41
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v45 + int32(1)
	return
L11:
	;
	goto L3
L12:
	;
	goto L2
L13:
	;
	return
L14:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(v492) | base.I64_extend_i32_u(v491)<<(uint(int64(32))%64)
	if base.Ui32(v491) <= base.Ui32(l3) {
		goto L13
	} else {
		goto L127
	}
L15:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v482)), 84, 4)))
	v484 = v71 + v483
	if base.Ui32(v74) < base.Ui32(v484) {
		goto L124
	} else {
		goto L125
	}
L16:
	;
	v71 = v61
	v72 = v7
	v74 = v62
	goto L19
L17:
	;
	v439 = int32(1)
	goto L18
L18:
	;
	if l4&int32(1) != 0 {
		goto L117
	} else {
		goto L118
	}
L19:
	;
	v78 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))))
	v80 = v78 & int32(255)
	if int32(0) <= v78 {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v439 = v72 + int32(2)
	goto L18
L21:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if base.Ui32(v428) < base.Ui32(v429) {
		v71 = v428
		v72 = v72 + int32(1)
		v74 = v429
		goto L19
	} else {
		goto L116
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v71 + int32(1)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4)))
	if v87 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(v78) < base.Ui32(int32(-62)) {
		goto L15
	} else {
		goto L45
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v80
	v129 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v129
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 4, 4)))
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 1))))
	v139 = v133 + v135*v80<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v139 + int32(2)
	v143 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 2))))
	if v143 == v129 {
		goto L21
	} else {
		goto L44
	}
L26:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 20, 4)))
	v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v80)), 0, 1))))
	if v92&int32(129) == int32(0) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v97 = F_my_uca_context_weight_find(m, l1, l2, v80, l3)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return
L29:
	;
	if v97 == int32(0) {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v97 + int32(26)
	v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 24, 2))))
	if v104 == int32(0) {
		goto L21
	} else {
		goto L31
	}
L31:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 4)))
	if v107 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v491 = v72 + int32(2)
	v492 = v104
	goto L14
L33:
	;
	goto L34
L34:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 12, 4)))
	if v112 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v491 = v72 + int32(3)
	v492 = v104
	goto L14
L36:
	;
	goto L37
L37:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16, 4)))
	if v117 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v491 = v72 + int32(4)
	v492 = v104
	goto L14
L39:
	;
	goto L40
L40:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 20, 4)))
	if v124 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v125 = int32(6)
	goto L43
L42:
	;
	v125 = int32(5)
	goto L43
L43:
	;
	v491 = v125 + v72
	v492 = v104
	goto L14
L44:
	;
	v491 = v72 + int32(1)
	v492 = v143
	goto L14
L45:
	;
	if base.Ui32(v78) <= base.Ui32(int32(-33)) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v200 + v71
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	if base.Ui32(v204) < base.Ui32(v197) {
		goto L57
	} else {
		goto L58
	}
L47:
	;
	if base.Ui32(v74) < base.Ui32(v71+int32(2)) {
		goto L15
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	if base.Ui32(int32(-17)) < base.Ui32(v78) {
		goto L15
	} else {
		goto L52
	}
L50:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 1))))
	v159 = (v155 ^ int32(-128)) & int32(255)
	if base.Ui32(int32(63)) < base.Ui32(v159) {
		goto L15
	} else {
		goto L51
	}
L51:
	;
	v197 = v80<<(uint(int32(6))%32)&int32(1984) | v159
	v200 = int32(2)
	goto L46
L52:
	;
	if base.Ui32(v74) < base.Ui32(v71+int32(3)) {
		goto L15
	} else {
		goto L53
	}
L53:
	;
	v173 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 1, 1))))
	if int32(-65) < v173 {
		goto L15
	} else {
		goto L54
	}
L54:
	;
	v176 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 2, 1))))
	if int32(-65) < v176 {
		goto L15
	} else {
		goto L55
	}
L55:
	;
	if base.B2i32(v78 == int32(-32))&base.B2i32(base.Ui32(v173) < base.Ui32(int32(-96))) != 0 {
		goto L15
	} else {
		goto L56
	}
L56:
	;
	v184 = int32(63)
	v197 = v176&v184 | (v80<<(uint(int32(12))%32)&int32(61440) | v173&v184<<(uint(int32(6))%32))
	v200 = int32(3)
	goto L46
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v491 = v72 + int32(1)
	v492 = int32(65533)
	goto L14
L58:
	;
	goto L59
L59:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 12, 4)))
	if v211 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v255 = v197 & int32(255)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v255
	v258 = int32(base.Ui32(v197) >> (uint(int32(8)) % 32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v258
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 8, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+v258<<(uint(int32(2))%32))), 0, 4)))
	if v265 == int32(0) {
		goto L78
	} else {
		goto L79
	}
L61:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 20, 4)))
	v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+v197&int32(4095))), 0, 1))))
	if v218&int32(129) == int32(0) {
		goto L60
	} else {
		goto L62
	}
L62:
	;
	v223 = F_my_uca_context_weight_find(m, l1, l2, v197, l3)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L28
	} else {
		goto L63
	}
L63:
	;
	if v223 == int32(0) {
		goto L60
	} else {
		goto L64
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v223 + int32(26)
	v230 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 24, 2))))
	if v230 == int32(0) {
		goto L21
	} else {
		goto L65
	}
L65:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 8, 4)))
	if v233 == int32(0) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v491 = v72 + int32(2)
	v492 = v230
	goto L14
L67:
	;
	goto L68
L68:
	;
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 12, 4)))
	if v238 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v491 = v72 + int32(3)
	v492 = v230
	goto L14
L70:
	;
	goto L71
L71:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 16, 4)))
	if v243 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v491 = v72 + int32(4)
	v492 = v230
	goto L14
L73:
	;
	goto L74
L74:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 20, 4)))
	if v250 != 0 {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v251 = int32(6)
	goto L77
L76:
	;
	v251 = int32(5)
	goto L77
L77:
	;
	v491 = v251 + v72
	v492 = v230
	goto L14
L78:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 24, 4)))
	switch v272 {
	case 0:
		goto L87
	case 1:
		goto L86
	case 2:
		goto L85
	default:
		goto L84
	}
L79:
	;
	goto L80
L80:
	;
	v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 4, 4)))
	v407 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405+v258)), 0, 1))))
	v411 = v265 + v255*v407<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v411 + int32(2)
	v415 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 2))))
	if v415 == int32(0) {
		goto L21
	} else {
		goto L115
	}
L81:
	;
	v491 = v72 + int32(1)
	v492 = v404
	goto L14
L82:
	;
	v392 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 14, 2))) = uint16(v392)
	v395 = v390 | int32(32768)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 2))) = uint16(v395)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = l1 + int32(12)
	v404 = v391 & int32(65535)
	goto L81
L83:
	;
	v390 = v277
	v391 = int32(base.Ui32(v277)>>(uint(int32(15))%32)) | int32(64320)
	goto L82
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v404 = int32(0)
	goto L81
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v404 = int32(2)
	goto L81
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(13651984)
	v404 = int32(32)
	goto L81
L87:
	;
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v277 = v273 + v274<<(uint(int32(8))%32)
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280+int32(56))), 0, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283+int32(168))), 0, 4)))
	if base.Ui32(int32(1400)) <= base.Ui32(v286) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v374 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294<<(uint(int32(1))%32))), 13652008, 2))))
	v390 = v374
	v391 = int32(64321)
	goto L82
L89:
	;
	if base.Ui32(v277-int32(19968)) < base.Ui32(int32(20992)) {
		goto L83
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	if base.Ui32(v277-int32(19968)) < base.Ui32(int32(20902)) {
		goto L109
	} else {
		goto L110
	}
L92:
	;
	v294 = v277 - int32(64014)
	if base.B2i32(base.Ui32(v294) <= base.Ui32(int32(27)))&(int32(base.Ui32(int32(241827947))>>(uint(v294)%32))&int32(1)) != 0 {
		goto L88
	} else {
		goto L93
	}
L93:
	;
	__sv1, __sv1__h = base.Simd_p_fx2(m, v277, 0xfffd5920ffffb240, 0xfffd47e2fffd48c7, 0xffff591fffffe63f, 0xffffff21ffffefc6)
	if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if base.B2i32(v277&int32(-128) != int32(101632))&base.B2i32(base.Ui32(v277-int32(101120)) <= base.Ui32(int32(-6913))) == int32(0) {
		goto L100
	} else {
		goto L101
	}
L95:
	;
	v390 = v277
	v391 = int32(base.Ui32(v277)>>(uint(int32(15))%32)) + int32(64384)
	goto L82
L96:
	;
	if base.Ui32(int32(-5763)) < base.Ui32(v277-int32(183970)) {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	if base.Ui32(int32(-7474)) < base.Ui32(v277-int32(191457)) {
		goto L95
	} else {
		goto L98
	}
L98:
	;
	if base.Ui32(v277-int32(201547)) < base.Ui32(int32(-4939)) {
		goto L94
	} else {
		goto L99
	}
L99:
	;
	goto L95
L100:
	;
	v390 = v277 + int32(4096)
	v391 = int32(64256)
	goto L82
L101:
	;
	goto L102
L102:
	;
	if base.Ui32(int32(-400)) <= base.Ui32(v277-int32(111360)) {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v390 = v277 + int32(20112)
	v391 = int32(64257)
	goto L82
L104:
	;
	goto L105
L105:
	;
	if base.Ui32(int32(-512)) <= base.Ui32(v277-int32(101632)) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v390 = v277 + int32(29952)
	v391 = int32(64258)
	goto L82
L107:
	;
	goto L108
L108:
	;
	v390 = v277
	v391 = int32(base.Ui32(v277)>>(uint(int32(15))%32)) + int32(64448)
	goto L82
L109:
	;
	v365 = int32(64320)
	goto L111
L110:
	;
	v365 = int32(64448)
	goto L111
L111:
	;
	if base.Ui32(v277-int32(13312)) < base.Ui32(int32(6582)) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v370 = int32(64384)
	goto L114
L113:
	;
	v370 = v365
	goto L114
L114:
	;
	v390 = v277
	v391 = int32(base.Ui32(v277)>>(uint(int32(15))%32)) + v370
	goto L82
L115:
	;
	v491 = v72 + int32(1)
	v492 = v415
	goto L14
L116:
	;
	goto L20
L117:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450+int32(8))), 0, 4)))
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v453)), 0, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450+int32(4))), 0, 4)))
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457)), 0, 1))))
	v462 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v454+v458<<(uint(int32(6))%32))), 0, 2))))
	v464 = v462
	goto L119
L118:
	;
	v464 = int32(0)
	goto L119
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v464
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v439
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v467 + int32(1)
	if base.Ui32(v439) <= base.Ui32(l3) {
		goto L13
	} else {
		goto L120
	}
L120:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 14, 1))))
	if v473&int32(2) != 0 {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
	goto L123
L122:
	;
	goto L123
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	return
L124:
	;
	v486 = v74
	goto L126
L125:
	;
	v486 = v484
	goto L126
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v486
	v491 = v72 + int32(1)
	v492 = int32(65535)
	goto L14
L127:
	;
	v504 = int32(0)
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v506 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 14, 1))))
	if v506&int32(2) == v504 {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511+int32(8))), 0, 4)))
	v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511+int32(4))), 0, 4)))
	v519 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 0, 1))))
	v523 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515+v519<<(uint(int32(6))%32))), 0, 2))))
	v524 = v523
	goto L130
L129:
	;
	v524 = v504
	goto L130
L130:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v524
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v527 + int32(1)
	goto L13
}
func F_my_uca_strnncoll_multilevel_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v207 int32
	_ = v207
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v257 int32
	_ = v257
	var v264 int32
	_ = v264
	var v271 int32
	_ = v271
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v395 int32
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v404 int32
	_ = v404
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v428 int32
	_ = v428
	var v430 int32
	_ = v430
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v481 int32
	_ = v481
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v531 int32
	_ = v531
	var v540 int32
	_ = v540
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v581 int32
	_ = v581
	v7 = int32(0)
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if l5 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v15 - int32(-64)
	return v581
L2:
	;
	v581 = int32(0)
	goto L1
L3:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))))
	if v18 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	if v17 == int32(0) {
		goto L2
	} else {
		goto L54
	}
L6:
	;
	v19 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v19)
	goto L8
L7:
	;
	goto L8
L8:
	;
	if v17 == int32(0) {
		goto L2
	} else {
		goto L9
	}
L9:
	;
	v32 = v17
	v33 = v7
	goto L10
L10:
	;
	if v32&int32(1) == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L2
L12:
	;
	v291 = int32(1)
	v294 = int32(base.Ui32(v32) >> (uint(v291) % 32))
	if v294 != 0 {
		v32 = v294
		v33 = v33 + v291
		goto L10
	} else {
		goto L53
	}
L13:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = l1
	v44 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = l3 + l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v44
	v51 = v13 + int32(-24)
	v53 = v13 + int32(-48)
	v56 = v41 + v33*int32(40)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 36, 4)))
	v58 = int32(0)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v70 = v68 - v69
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v73 = v71 - v72
	if base.Ui32(v70) < base.Ui32(v73) {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	if v225 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L15:
	;
	v225 = v207
	goto L14
L16:
	;
	v75 = v70
	goto L18
L17:
	;
	v75 = v73
	goto L18
L18:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v75) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v79 = v57 + int32(655360)
	v83 = v72
	v85 = v75
	goto L22
L20:
	;
	v154 = v72
	v156 = v75
	goto L21
L21:
	;
	if v156 == int32(0) {
		v207 = v58
		goto L15
	} else {
		goto L34
	}
L22:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 1))))
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 1, 1))))
	v99 = int32(2)
	v101 = v79 + v94<<(uint(int32(10))%32) + v98<<(uint(v99)%32)
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 2))))
	v104 = v102 << (uint(int32(16)) % 32)
	v107 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101+v99)), 0, 2))))
	v108 = v104 | v107
	if v108 == int32(0) {
		v207 = v58
		goto L15
	} else {
		goto L24
	}
L23:
	;
	v154 = v145
	v156 = v148
	goto L21
L24:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 1))))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 1, 1))))
	v116 = int32(2)
	v118 = v79 + v111<<(uint(int32(10))%32) + v115<<(uint(v116)%32)
	v119 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 0, 2))))
	v121 = v119 << (uint(int32(16)) % 32)
	v124 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118+v116)), 0, 2))))
	v125 = v121 | v124
	if v125 != v108 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	if v125 == int32(0) {
		v207 = v58
		goto L15
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v140 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = v93 + v140
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	v145 = v143 + v140
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v145
	v148 = v85 - v140
	if base.Ui32(int32(1)) < base.Ui32(v148) {
		v83 = v145
		v85 = v148
		goto L22
	} else {
		goto L33
	}
L28:
	;
	v130 = int32(0)
	if base.B2i32(v104 == v121)&base.B2i32(base.B2i32(v107 == v130) != base.B2i32(v124 == v130)) != 0 {
		v207 = v58
		goto L15
	} else {
		goto L29
	}
L29:
	;
	if base.Ui32(v108) < base.Ui32(v125) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v139 = int32(-1)
	goto L32
L31:
	;
	v139 = int32(1)
	goto L32
L32:
	;
	v225 = v139
	goto L14
L33:
	;
	goto L23
L34:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	if v166-v167 != int32(1) {
		v207 = v58
		goto L15
	} else {
		goto L35
	}
L35:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	if v171-v154 != int32(1) {
		v207 = v58
		goto L15
	} else {
		goto L36
	}
L36:
	;
	v176 = v57 + int32(917504)
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))))
	v181 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+v177<<(uint(int32(1))%32))), 0, 2))))
	if v181 == int32(0) {
		v207 = v58
		goto L15
	} else {
		goto L37
	}
L37:
	;
	v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))))
	v188 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+v184<<(uint(int32(1))%32))), 0, 2))))
	if v188 == int32(0) {
		v207 = v58
		goto L15
	} else {
		goto L38
	}
L38:
	;
	v191 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = v167 + v191
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v194 + v191
	v207 = v181 - v188
	goto L15
L39:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4)))
	if base.Ui32(v229) <= base.Ui32(v228) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	v271 = v225
	goto L41
L41:
	;
	if v271 != 0 {
		v581 = v271
		goto L1
	} else {
		goto L52
	}
L42:
	;
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
	if base.Ui32(v232) <= base.Ui32(v231) {
		goto L12
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v56
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = l0
	goto L46
L45:
	;
	goto L44
L46:
	;
	v251 = v13 + int32(-56)
	v252 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v13+int32(-24), v251)
	mBase = m.M
	v257 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v13+int32(-48), v251)
	mBase = m.M
	if v252 <= int32(0) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v264 = base.B2i32(v257 != v252) & base.B2i32(v257 < int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v264)
	if v264 != 0 {
		goto L12
	} else {
		goto L51
	}
L48:
	;
	goto L47
L49:
	;
	if v257 == v252 {
		goto L46
	} else {
		goto L50
	}
L50:
	;
	goto L48
L51:
	;
	v271 = v252 - v257
	goto L41
L52:
	;
	goto L12
L53:
	;
	goto L11
L54:
	;
	v306 = v17
	v307 = v7
	goto L55
L55:
	;
	if v306&int32(1) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L2
L57:
	;
	v560 = int32(1)
	v563 = int32(base.Ui32(v306) >> (uint(v560) % 32))
	if v563 != 0 {
		v306 = v563
		v307 = v307 + v560
		goto L55
	} else {
		goto L97
	}
L58:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = l1
	v318 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4))) = v318
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = l3 + l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v318
	v325 = v13 + int32(-24)
	v327 = v13 + int32(-48)
	v330 = v315 + v307*int32(40)
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 36, 4)))
	v332 = int32(0)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 8, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	v344 = v342 - v343
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 8, 4)))
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4)))
	v347 = v345 - v346
	if base.Ui32(v344) < base.Ui32(v347) {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	if v499 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L60:
	;
	v499 = v481
	goto L59
L61:
	;
	v349 = v344
	goto L63
L62:
	;
	v349 = v347
	goto L63
L63:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v349) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v353 = v331 + int32(655360)
	v357 = v346
	v359 = v349
	goto L67
L65:
	;
	v428 = v346
	v430 = v349
	goto L66
L66:
	;
	if v430 == int32(0) {
		v481 = v332
		goto L60
	} else {
		goto L79
	}
L67:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))))
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 1, 1))))
	v373 = int32(2)
	v375 = v353 + v368<<(uint(int32(10))%32) + v372<<(uint(v373)%32)
	v376 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375)), 0, 2))))
	v378 = v376 << (uint(int32(16)) % 32)
	v381 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375+v373)), 0, 2))))
	v382 = v378 | v381
	if v382 == int32(0) {
		v481 = v332
		goto L60
	} else {
		goto L69
	}
L68:
	;
	v428 = v419
	v430 = v422
	goto L66
L69:
	;
	v385 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 1))))
	v389 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 1, 1))))
	v390 = int32(2)
	v392 = v353 + v385<<(uint(int32(10))%32) + v389<<(uint(v390)%32)
	v393 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 2))))
	v395 = v393 << (uint(int32(16)) % 32)
	v398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392+v390)), 0, 2))))
	v399 = v395 | v398
	if v399 != v382 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	if v399 == int32(0) {
		v481 = v332
		goto L60
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v414 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4))) = v367 + v414
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4)))
	v419 = v417 + v414
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4))) = v419
	v422 = v359 - v414
	if base.Ui32(int32(1)) < base.Ui32(v422) {
		v357 = v419
		v359 = v422
		goto L67
	} else {
		goto L78
	}
L73:
	;
	v404 = int32(0)
	if base.B2i32(v378 == v395)&base.B2i32(base.B2i32(v381 == v404) != base.B2i32(v398 == v404)) != 0 {
		v481 = v332
		goto L60
	} else {
		goto L74
	}
L74:
	;
	if base.Ui32(v382) < base.Ui32(v399) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v413 = int32(-1)
	goto L77
L76:
	;
	v413 = int32(1)
	goto L77
L77:
	;
	v499 = v413
	goto L59
L78:
	;
	goto L68
L79:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 8, 4)))
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4)))
	if v440-v441 != int32(1) {
		v481 = v332
		goto L60
	} else {
		goto L80
	}
L80:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 8, 4)))
	if v445-v428 != int32(1) {
		v481 = v332
		goto L60
	} else {
		goto L81
	}
L81:
	;
	v450 = v331 + int32(917504)
	v451 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 0, 1))))
	v455 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450+v451<<(uint(int32(1))%32))), 0, 2))))
	if v455 == int32(0) {
		v481 = v332
		goto L60
	} else {
		goto L82
	}
L82:
	;
	v458 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428)), 0, 1))))
	v462 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450+v458<<(uint(int32(1))%32))), 0, 2))))
	if v462 == int32(0) {
		v481 = v332
		goto L60
	} else {
		goto L83
	}
L83:
	;
	v465 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v325)), 4, 4))) = v441 + v465
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v327)), 4, 4))) = v468 + v465
	v481 = v455 - v462
	goto L60
L84:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4)))
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4)))
	if base.Ui32(v503) <= base.Ui32(v502) {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	v540 = v499
	goto L86
L86:
	;
	if v540 != 0 {
		v581 = v540
		goto L1
	} else {
		goto L96
	}
L87:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4)))
	if base.Ui32(v506) <= base.Ui32(v505) {
		goto L57
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v330
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = l0
	goto L91
L90:
	;
	goto L89
L91:
	;
	v525 = v13 + int32(-56)
	v526 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v13+int32(-24), v525)
	mBase = m.M
	v531 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v13+int32(-48), v525)
	mBase = m.M
	if v526 <= int32(0) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v540 = v526 - v531
	goto L86
L93:
	;
	goto L92
L94:
	;
	if v531 == v526 {
		goto L91
	} else {
		goto L95
	}
L95:
	;
	goto L93
L96:
	;
	goto L57
L97:
	;
	goto L56
}
func F_my_uca_strnncoll_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v14 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 40, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = l3 + l4
	goto L1
L1:
	;
	v38 = F_my_uca_scanner_next_utf16(m, v9+int32(-24), v9+int32(-56))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	if l5 != 0 {
		goto L10
	} else {
		goto L11
	}
L3:
	;
	goto L2
L4:
	;
	return int32(0)
L5:
	;
	v46 = F_my_uca_scanner_next_utf16(m, v9+int32(-48), v9+int32(-56))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v38 <= int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	if v38 == v46 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L3
L9:
	;
	m.G0 = v11 - int32(-64)
	return v60
L10:
	;
	v52 = int32(0)
	v54 = base.B2i32(v38 != v46) & base.B2i32(v46 < v52)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v54)
	if v54 != 0 {
		v60 = v52
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v60 = v38 - v46
	goto L9
L13:
	;
	goto L12
}
func F_my_uca_strnncollsp_nchars_multilevel_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v125 int32
	_ = v125
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v125
L2:
	;
	v19 = v11
	v20 = int32(0)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v125 = int32(0)
	goto L1
L5:
	;
	if v19&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v27 = m.G0
	v29 = v27 - int32(80)
	m.G0 = v29
	v31 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 56, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 60, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 64, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))) = v24 + v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 36, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 4))) = l3 + l4
	v45 = l5
	v49 = l5
	goto L12
L8:
	;
	goto L9
L9:
	;
	v104 = int32(base.Ui32(v19) >> (uint(int32(1)) % 32))
	if v104 != 0 {
		v19 = v104
		v20 = v20 + int32(40)
		goto L5
	} else {
		goto L26
	}
L10:
	;
	if v96 != 0 {
		v125 = v96
		goto L1
	} else {
		goto L25
	}
L11:
	;
	m.G0 = v29 + int32(80)
	goto L10
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4))) = int32(0)
	v55 = v29 + int32(12)
	v59 = v29 + int32(24)
	v61 = v29 + int32(20)
	F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb4(m, v55, v29+int32(56), v59, v45, l6, v61)
	mBase = m.M
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
	F_my_uca_scanner_next_pad_trim_no_contractions_utf8mb4(m, v55, v29+int32(32), v59, v49, l6, v61)
	mBase = m.M
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 12, 4)))
	v75 = v64 - v74
	if v75 != 0 {
		v96 = v75
		goto L11
	} else {
		goto L14
	}
L13:
	;
	v96 = int32(0)
	goto L11
L14:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4)))
	if v76 == int32(2) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	goto L13
L16:
	;
	if l6&int32(1) == int32(0) {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	v45 = v45 - v63
	v49 = v49 - v92
	goto L12
L19:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v83&int32(131072) == int32(0) {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	if base.Ui32(v45) < base.Ui32(v49) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v96 = int32(-1)
	goto L11
L22:
	;
	goto L23
L23:
	;
	if base.Ui32(v45) <= base.Ui32(v49) {
		goto L15
	} else {
		goto L24
	}
L24:
	;
	v96 = int32(1)
	goto L11
L25:
	;
	goto L9
L26:
	;
	goto L6
}
func F_my_uca_strnncollsp_nchars_multilevel_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v55 int32
	_ = v55
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v55
L2:
	;
	v19 = v11
	v20 = int32(0)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v55 = int32(0)
	goto L1
L5:
	;
	if v19&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v26 = F_my_uca_strnncollsp_nchars_onelevel_ucs2(m, l0, v24+v20, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v34 = int32(base.Ui32(v19) >> (uint(int32(1)) % 32))
	if v34 != 0 {
		v19 = v34
		v20 = v20 + int32(40)
		goto L5
	} else {
		goto L13
	}
L10:
	;
	return int32(0)
L11:
	;
	if v26 != 0 {
		v55 = v26
		goto L1
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	goto L6
}
func F_my_uca_strnncollsp_nchars_multilevel_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v55 int32
	_ = v55
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	if v11 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v55
L2:
	;
	v19 = v11
	v20 = int32(0)
	goto L5
L3:
	;
	goto L4
L4:
	;
	v55 = int32(0)
	goto L1
L5:
	;
	if v19&int32(1) != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v26 = F_my_uca_strnncollsp_nchars_onelevel_utf32(m, l0, v24+v20, l1, l2, l3, l4, l5, l6)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v34 = int32(base.Ui32(v19) >> (uint(int32(1)) % 32))
	if v34 != 0 {
		v19 = v34
		v20 = v20 + int32(40)
		goto L5
	} else {
		goto L13
	}
L10:
	;
	return int32(0)
L11:
	;
	if v26 != 0 {
		v55 = v26
		goto L1
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	goto L6
}
func F_my_uca_strnncollsp_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v128 int32
	_ = v128
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = l3 + l4
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 4)))
	v27 = F_my_uca_level_booster_simple_prefix_cmp(m, v8+int32(-24), v8+int32(-48), v26)
	mBase = m.M
	if v27 != 0 {
		v128 = v27
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v128
L2:
	;
	m.G0 = v10 - int32(-64)
	goto L1
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
	if base.Ui32(v29) <= base.Ui32(v28) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	if base.Ui32(v33) <= base.Ui32(v32) {
		v128 = int32(0)
		goto L2
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l0
	goto L8
L7:
	;
	goto L6
L8:
	;
	v48 = v8 + int32(-56)
	v49 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v8+int32(-24), v48)
	mBase = m.M
	v54 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v8+int32(-48), v48)
	mBase = m.M
	if v49 <= int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v49 <= int32(0) {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L9
L11:
	;
	if v49 == v54 {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	if int32(0) <= v49 {
		goto L22
	} else {
		goto L23
	}
L14:
	;
	if int32(0) <= v54 {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(8))), 0, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(4))), 0, 4)))
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v68)), 0, 1))))
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+v69<<(uint(int32(6))%32))), 0, 2))))
	v76 = v49
	goto L16
L16:
	;
	if v76 != v73 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v128 = v83
	goto L2
L18:
	;
	v128 = v76 - v73
	goto L2
L19:
	;
	goto L20
L20:
	;
	v83 = int32(0)
	v88 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v8+int32(-24), v8+int32(-56))
	mBase = m.M
	if v83 < v88 {
		v76 = v88
		goto L16
	} else {
		goto L21
	}
L21:
	;
	goto L17
L22:
	;
	v128 = v49 - v54
	goto L2
L23:
	;
	if v54 <= int32(0) {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(8))), 0, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(4))), 0, 4)))
	v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 1))))
	v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98+v102<<(uint(int32(6))%32))), 0, 2))))
	v111 = v54
	goto L25
L25:
	;
	if v106 != v111 {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v128 = v116
	goto L2
L27:
	;
	v128 = v106 - v111
	goto L2
L28:
	;
	goto L29
L29:
	;
	v116 = int32(0)
	v121 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v8+int32(-48), v8+int32(-56))
	mBase = m.M
	if v116 < v121 {
		v111 = v121
		goto L25
	} else {
		goto L30
	}
L30:
	;
	goto L26
}
func F_my_uca_strnncollsp_nopad_multilevel_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v179 int32
	_ = v179
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v243 int32
	_ = v243
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v295 int32
	_ = v295
	v6 = int32(0)
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4))) = l1
	v18 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = l3 + l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v18
	v26 = v10 + int32(-24)
	v28 = v10 + int32(-48)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4)))
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v42 = v40 - v41
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v45 = v43 - v44
	if base.Ui32(v42) < base.Ui32(v45) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v12 - int32(-64)
	return v295
L2:
	;
	v253 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
	v255 = int32(base.Ui32(v253) >> (uint(int32(1)) % 32))
	if v255 != 0 {
		goto L44
	} else {
		goto L45
	}
L3:
	;
	if v197 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L4:
	;
	v197 = v179
	goto L3
L5:
	;
	v47 = v42
	goto L7
L6:
	;
	v47 = v45
	goto L7
L7:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v47) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v51 = v29 + int32(655360)
	v55 = v44
	v57 = v47
	goto L11
L9:
	;
	v126 = v44
	v128 = v47
	goto L10
L10:
	;
	if v128 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L23
	}
L11:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 1, 1))))
	v71 = int32(2)
	v73 = v51 + v66<<(uint(int32(10))%32) + v70<<(uint(v71)%32)
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 2))))
	v76 = v74 << (uint(int32(16)) % 32)
	v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+v71)), 0, 2))))
	v80 = v76 | v79
	if v80 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L13
	}
L12:
	;
	v126 = v117
	v128 = v120
	goto L10
L13:
	;
	v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 1))))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 1, 1))))
	v88 = int32(2)
	v90 = v51 + v83<<(uint(int32(10))%32) + v87<<(uint(v88)%32)
	v91 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 2))))
	v93 = v91 << (uint(int32(16)) % 32)
	v96 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+v88)), 0, 2))))
	v97 = v93 | v96
	if v97 != v80 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if v97 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v112 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v65 + v112
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	v117 = v115 + v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v117
	v120 = v57 - v112
	if base.Ui32(int32(1)) < base.Ui32(v120) {
		v55 = v117
		v57 = v120
		goto L11
	} else {
		goto L22
	}
L17:
	;
	v102 = int32(0)
	if base.B2i32(v76 == v93)&base.B2i32(base.B2i32(v79 == v102) != base.B2i32(v96 == v102)) != 0 {
		v179 = v6
		goto L4
	} else {
		goto L18
	}
L18:
	;
	if base.Ui32(v80) < base.Ui32(v97) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v111 = int32(-1)
	goto L21
L20:
	;
	v111 = int32(1)
	goto L21
L21:
	;
	v197 = v111
	goto L3
L22:
	;
	goto L12
L23:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	if v138-v139 != int32(1) {
		v179 = v6
		goto L4
	} else {
		goto L24
	}
L24:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 8, 4)))
	if v143-v126 != int32(1) {
		v179 = v6
		goto L4
	} else {
		goto L25
	}
L25:
	;
	v148 = v29 + int32(917504)
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	v153 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v149<<(uint(int32(1))%32))), 0, 2))))
	if v153 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L26
	}
L26:
	;
	v156 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 1))))
	v160 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148+v156<<(uint(int32(1))%32))), 0, 2))))
	if v160 == int32(0) {
		v179 = v6
		goto L4
	} else {
		goto L27
	}
L27:
	;
	v163 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v139 + v163
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4))) = v166 + v163
	v179 = v153 - v160
	goto L4
L28:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 44, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4)))
	if base.Ui32(v201) <= base.Ui32(v200) {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v243 = v197
	goto L30
L30:
	;
	if v243 != 0 {
		v295 = v243
		goto L1
	} else {
		goto L43
	}
L31:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	if base.Ui32(v204) <= base.Ui32(v203) {
		goto L2
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = l0
	goto L35
L34:
	;
	goto L33
L35:
	;
	v221 = F_my_uca_scanner_next_utf8mb3(m, v10+int32(-24), v10+int32(-56))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	v243 = v221 - v229
	goto L30
L37:
	;
	goto L36
L38:
	;
	return int32(0)
L39:
	;
	v229 = F_my_uca_scanner_next_utf8mb3(m, v10+int32(-48), v10+int32(-56))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	if v221 <= int32(0) {
		goto L37
	} else {
		goto L41
	}
L41:
	;
	if v221 == v229 {
		goto L35
	} else {
		goto L42
	}
L42:
	;
	goto L37
L43:
	;
	goto L2
L44:
	;
	v263 = v255
	v264 = int32(40)
	goto L47
L45:
	;
	goto L46
L46:
	;
	v295 = int32(0)
	goto L1
L47:
	;
	if v263&int32(1) != 0 {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	goto L46
L49:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v270 = F_my_uca_strnncollsp_onelevel_utf8mb3(m, l0, v268+v264, l1, l2, l3, l4)
	mBase = m.M
	v271 = m.ExcPending
	if v271 != 0 {
		goto L38
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v276 = int32(base.Ui32(v263) >> (uint(int32(1)) % 32))
	if v276 != 0 {
		v263 = v276
		v264 = v264 + int32(40)
		goto L47
	} else {
		goto L54
	}
L52:
	;
	if v270 != 0 {
		v295 = v270
		goto L1
	} else {
		goto L53
	}
L53:
	;
	goto L51
L54:
	;
	goto L48
}
func F_my_uca_strnncollsp_nopad_no_contractions_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v177 int32
	_ = v177
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v13 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = l3 + l4
	v24 = v8 + int32(-24)
	v26 = v8 + int32(-48)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 36, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v40 = v38 - v39
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v43 = v41 - v42
	if base.Ui32(v40) < base.Ui32(v43) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v10 - int32(-64)
	return v228
L2:
	;
	if v195 != 0 {
		v228 = v195
		goto L1
	} else {
		goto L27
	}
L3:
	;
	v195 = v177
	goto L2
L4:
	;
	v45 = v40
	goto L6
L5:
	;
	v45 = v43
	goto L6
L6:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v45) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v49 = v27 + int32(655360)
	v53 = v42
	v55 = v45
	goto L10
L8:
	;
	v124 = v42
	v126 = v45
	goto L9
L9:
	;
	if v126 == int32(0) {
		v177 = v6
		goto L3
	} else {
		goto L22
	}
L10:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
	v69 = int32(2)
	v71 = v49 + v64<<(uint(int32(10))%32) + v68<<(uint(v69)%32)
	v72 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 2))))
	v74 = v72 << (uint(int32(16)) % 32)
	v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v69)), 0, 2))))
	v78 = v74 | v77
	if v78 == int32(0) {
		v177 = v6
		goto L3
	} else {
		goto L12
	}
L11:
	;
	v124 = v115
	v126 = v118
	goto L9
L12:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 1, 1))))
	v86 = int32(2)
	v88 = v49 + v81<<(uint(int32(10))%32) + v85<<(uint(v86)%32)
	v89 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 2))))
	v91 = v89 << (uint(int32(16)) % 32)
	v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88+v86)), 0, 2))))
	v95 = v91 | v94
	if v95 != v78 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if v95 == int32(0) {
		v177 = v6
		goto L3
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v110 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v63 + v110
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v115 = v113 + v110
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v115
	v118 = v55 - v110
	if base.Ui32(int32(1)) < base.Ui32(v118) {
		v53 = v115
		v55 = v118
		goto L10
	} else {
		goto L21
	}
L16:
	;
	v100 = int32(0)
	if base.B2i32(v74 == v91)&base.B2i32(base.B2i32(v77 == v100) != base.B2i32(v94 == v100)) != 0 {
		v177 = v6
		goto L3
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(v78) < base.Ui32(v95) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v109 = int32(-1)
	goto L20
L19:
	;
	v109 = int32(1)
	goto L20
L20:
	;
	v195 = v109
	goto L2
L21:
	;
	goto L11
L22:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	if v136-v137 != int32(1) {
		v177 = v6
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
	if v141-v124 != int32(1) {
		v177 = v6
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v146 = v27 + int32(917504)
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 1))))
	v151 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+v147<<(uint(int32(1))%32))), 0, 2))))
	if v151 == int32(0) {
		v177 = v6
		goto L3
	} else {
		goto L25
	}
L25:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 1))))
	v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146+v154<<(uint(int32(1))%32))), 0, 2))))
	if v158 == int32(0) {
		v177 = v6
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v161 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v137 + v161
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4))) = v164 + v161
	v177 = v151 - v158
	goto L3
L27:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
	if base.Ui32(v197) <= base.Ui32(v196) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	if base.Ui32(v201) <= base.Ui32(v200) {
		v228 = int32(0)
		goto L1
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l0
	goto L32
L31:
	;
	goto L30
L32:
	;
	v216 = v8 + int32(-56)
	v217 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v8+int32(-24), v216)
	mBase = m.M
	v222 = F_my_uca_scanner_next_no_contractions_utf8mb3(m, v8+int32(-48), v216)
	mBase = m.M
	if v217 <= int32(0) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v228 = v217 - v222
	goto L1
L34:
	;
	goto L33
L35:
	;
	if v217 == v222 {
		goto L32
	} else {
		goto L36
	}
L36:
	;
	goto L34
}
func F_my_uca_strnncollsp_nopad_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v13 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = l3 + l4
	goto L1
L1:
	;
	v36 = F_my_uca_scanner_next_ucs2(m, v8+int32(-24), v8+int32(-56))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	m.G0 = v10 - int32(-64)
	return v36 - v44
L3:
	;
	goto L2
L4:
	;
	return int32(0)
L5:
	;
	v44 = F_my_uca_scanner_next_ucs2(m, v8+int32(-48), v8+int32(-56))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v36 <= int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	if v36 == v44 {
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L3
}
func F_my_uca_strnncollsp_onelevel_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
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
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v176 int32
	_ = v176
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v301 int32
	_ = v301
	v7 = int32(0)
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	v12 = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4))) = l2 + l3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = l4 + l5
	v23 = v8 + int32(-24)
	v25 = v8 + int32(-48)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v39 = v37 - v38
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v42 = v40 - v41
	if base.Ui32(v39) < base.Ui32(v42) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v10 - int32(-64)
	return v301
L2:
	;
	if v194 != 0 {
		v301 = v194
		goto L1
	} else {
		goto L27
	}
L3:
	;
	v194 = v176
	goto L2
L4:
	;
	v44 = v39
	goto L6
L5:
	;
	v44 = v42
	goto L6
L6:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v44) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v48 = v26 + int32(655360)
	v52 = v41
	v54 = v44
	goto L10
L8:
	;
	v123 = v41
	v125 = v44
	goto L9
L9:
	;
	if v125 == int32(0) {
		v176 = v7
		goto L3
	} else {
		goto L22
	}
L10:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 1, 1))))
	v68 = int32(2)
	v70 = v48 + v63<<(uint(int32(10))%32) + v67<<(uint(v68)%32)
	v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 2))))
	v73 = v71 << (uint(int32(16)) % 32)
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70+v68)), 0, 2))))
	v77 = v73 | v76
	if v77 == int32(0) {
		v176 = v7
		goto L3
	} else {
		goto L12
	}
L11:
	;
	v123 = v114
	v125 = v117
	goto L9
L12:
	;
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1, 1))))
	v85 = int32(2)
	v87 = v48 + v80<<(uint(int32(10))%32) + v84<<(uint(v85)%32)
	v88 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87)), 0, 2))))
	v90 = v88 << (uint(int32(16)) % 32)
	v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87+v85)), 0, 2))))
	v94 = v90 | v93
	if v94 != v77 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	if v94 == int32(0) {
		v176 = v7
		goto L3
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v109 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v62 + v109
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	v114 = v112 + v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v114
	v117 = v54 - v109
	if base.Ui32(int32(1)) < base.Ui32(v117) {
		v52 = v114
		v54 = v117
		goto L10
	} else {
		goto L21
	}
L16:
	;
	v99 = int32(0)
	if base.B2i32(v73 == v90)&base.B2i32(base.B2i32(v76 == v99) != base.B2i32(v93 == v99)) != 0 {
		v176 = v7
		goto L3
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(v77) < base.Ui32(v94) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v108 = int32(-1)
	goto L20
L19:
	;
	v108 = int32(1)
	goto L20
L20:
	;
	v194 = v108
	goto L2
L21:
	;
	goto L11
L22:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	if v135-v136 != int32(1) {
		v176 = v7
		goto L3
	} else {
		goto L23
	}
L23:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4)))
	if v140-v123 != int32(1) {
		v176 = v7
		goto L3
	} else {
		goto L24
	}
L24:
	;
	v145 = v26 + int32(917504)
	v146 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 1))))
	v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v146<<(uint(int32(1))%32))), 0, 2))))
	if v150 == int32(0) {
		v176 = v7
		goto L3
	} else {
		goto L25
	}
L25:
	;
	v153 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 1))))
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145+v153<<(uint(int32(1))%32))), 0, 2))))
	if v157 == int32(0) {
		v176 = v7
		goto L3
	} else {
		goto L26
	}
L26:
	;
	v160 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4))) = v136 + v160
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4))) = v163 + v160
	v176 = v150 - v157
	goto L3
L27:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
	if base.Ui32(v196) <= base.Ui32(v195) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
	if base.Ui32(v200) <= base.Ui32(v199) {
		v301 = int32(0)
		goto L1
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l0
	goto L32
L31:
	;
	goto L30
L32:
	;
	v216 = F_my_uca_scanner_next_utf8mb4(m, v8+int32(-24), v8+int32(-56))
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	if v216 <= int32(0) {
		goto L40
	} else {
		goto L41
	}
L34:
	;
	goto L33
L35:
	;
	return int32(0)
L36:
	;
	v224 = F_my_uca_scanner_next_utf8mb4(m, v8+int32(-48), v8+int32(-56))
	mBase = m.M
	v225 = m.ExcPending
	if v225 != 0 {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	if v216 <= int32(0) {
		goto L34
	} else {
		goto L38
	}
L38:
	;
	if v216 == v224 {
		goto L32
	} else {
		goto L39
	}
L39:
	;
	goto L34
L40:
	;
	if int32(0) <= v216 {
		goto L50
	} else {
		goto L51
	}
L41:
	;
	if int32(0) <= v224 {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 4)))
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 1))))
	v244 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236+v240<<(uint(int32(6))%32))), 0, 2))))
	v247 = v216
	goto L43
L43:
	;
	if v247 != v244 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v301 = int32(0)
	goto L1
L45:
	;
	v301 = v247 - v244
	goto L1
L46:
	;
	goto L47
L47:
	;
	v259 = F_my_uca_scanner_next_utf8mb4(m, v8+int32(-24), v8+int32(-56))
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L35
	} else {
		goto L48
	}
L48:
	;
	if int32(0) < v259 {
		v247 = v259
		goto L43
	} else {
		goto L49
	}
L49:
	;
	goto L44
L50:
	;
	v301 = v216 - v224
	goto L1
L51:
	;
	if v224 <= int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(8))), 0, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(4))), 0, 4)))
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 1))))
	v278 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270+v274<<(uint(int32(6))%32))), 0, 2))))
	v283 = v224
	goto L53
L53:
	;
	if v278 != v283 {
		goto L55
	} else {
		goto L56
	}
L54:
	;
	v301 = int32(0)
	goto L1
L55:
	;
	v301 = v278 - v283
	goto L1
L56:
	;
	goto L57
L57:
	;
	v293 = F_my_uca_scanner_next_utf8mb4(m, v8+int32(-48), v8+int32(-56))
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L35
	} else {
		goto L58
	}
L58:
	;
	if int32(0) < v293 {
		v283 = v293
		goto L53
	} else {
		goto L59
	}
L59:
	;
	goto L54
}
func F_my_uca_strnncollsp_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v7 = F_my_uca_strnncollsp_onelevel_ucs2(m, l0, v6, l1, l2, l3, l4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_my_uca_strnncollsp_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v7 = F_my_uca_strnncollsp_onelevel_utf32(m, l0, v6, l1, l2, l3, l4)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F_my_uca_strnxfrm_no_contractions_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v74, v74__h uint64
	_, _ = v74, v74__h
	var v76 int32
	_ = v76
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v147 int32
	_ = v147
	var v153 int32
	_ = v153
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v188 int32
	_ = v188
	var v197 int32
	_ = v197
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v232 int32
	_ = v232
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v247, v247__h uint64
	_, _ = v247, v247__h
	var v248, v248__h uint64
	_, _ = v248, v248__h
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v323 int32
	_ = v323
	var v324, v324__h uint64
	_, _ = v324, v324__h
	var v326, v326__h uint64
	_, _ = v326, v326__h
	var v327, v327__h uint64
	_, _ = v327, v327__h
	var v328, v328__h uint64
	_, _ = v328, v328__h
	var v332, v332__h uint64
	_, _ = v332, v332__h
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v375 int32
	_ = v375
	var v377 int64
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v407 int32
	_ = v407
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v437 int32
	_ = v437
	v20 = m.G0
	v22 = v20 - int32(16)
	m.G0 = v22
	v25 = l7 & int32(64)
	if v25 != 0 {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
		v28 = m.T0[v27].(func(*base.Module, int32, int32, int32) int32)(m, l1, l5, l6)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return
		} else {
			v30 = v28
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = l4
			v33 = l2 + l3
			F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb4(m, v22, l1, v31, l2, v33, v22+int32(12), l5, v30)
			mBase = m.M
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			if v25 == int32(0) {
				v188 = v37
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
				if v40 == int32(0) {
					v188 = v37
				} else {
					v45 = int32(base.Ui32(l3-v37) >> (uint(int32(1)) % 32))
					v46 = base.B2i32(base.Ui32(v45) < base.Ui32(v40))
					if base.Ui32(v45) < base.Ui32(v40) {
						v47 = v45
					} else {
						v47 = v40
					}
					if v45 == int32(0) {
					} else {
						v52 = int32(8)
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v52)), 0, 4)))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(4))), 0, 4)))
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
						v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v59<<(uint(int32(6))%32))), 0, 2))))
						v65 = int32(base.Ui32(v63) >> (uint(v52) % 32))
						v66 = l2 + v37
						if base.Ui32(v47) < base.Ui32(int32(16)) {
							v113 = v47
							v114 = v66
							v132 = v113
							v133 = v114
							for {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))) = uint8(v65)
								v147 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v147)), 0, 1))) = uint8(v63)
								v153 = v132 - v147
								if v153 != 0 {
									v132 = v153
									v133 = v133 + int32(2)
									continue
								} else {
									break
								}
								break
							}
						} else {
							v74, v74__h = base.Simd_p_fx208(m, v65, v63)
							v76 = v47 & int32(2147483632)
							v84 = v76
							v88 = v66
							for {
								base.Simd_p_v128_store(m, v88, int32(0), v74, v74__h)
								v101 = int32(16)
								base.Simd_p_v128_store(m, v88, v101, v74, v74__h)
								v106 = v84 - v101
								if v106 != 0 {
									v84 = v106
									v88 = v88 + int32(32)
									continue
								} else {
									break
								}
								break
							}
							if v47 == v76 {
							} else {
								v113 = v47 & int32(15)
								v114 = v66 + v76<<(uint(int32(1))%32)
								v132 = v113
								v133 = v114
								for {
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))) = uint8(v65)
									v147 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v147)), 0, 1))) = uint8(v63)
									v153 = v132 - v147
									if v153 != 0 {
										v132 = v153
										v133 = v133 + int32(2)
										continue
									} else {
										break
									}
									break
								}
							}
						}
					}
					v173 = v37 + v47<<(uint(int32(1))%32)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v173
					v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v175 | v46
					v188 = v173
				}
			}
			v197 = l2 + v188
			v204 = l7 & int32(65536)
			if l7&int32(256) != 0 {
				if v204 != 0 {
					v208 = v197 - int32(1)
					if base.Ui32(v208) < base.Ui32(l2) {
					} else {
						v210 = l2
						v214 = v208
						for {
							v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))))
							v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
							v220 = int32(-1)
							v221 = v219 ^ v220
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v221)
							v224 = v218 ^ v220
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))) = uint8(v224)
							v226 = int32(1)
							v227 = v210 + v226
							v229 = v214 - v226
							if base.Ui32(v227) <= base.Ui32(v229) {
								v210 = v227
								v214 = v229
								continue
							} else {
								break
							}
							break
						}
					}
				} else {
					if base.Ui32(v197) <= base.Ui32(l2) {
					} else {
						v232 = v197 - l2
						if base.Ui32(v232) < base.Ui32(int32(16)) {
							v260 = l2
							v268 = v260
							for {
								v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))))
								v274 = v272 ^ int32(-1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))) = uint8(v274)
								v277 = v268 + int32(1)
								if v277 != v197 {
									v268 = v277
									continue
								} else {
									break
								}
								break
							}
						} else {
							v236 = v232 & int32(-16)
							v238 = l2
							v240 = v236
							for {
								v246 = int32(0)
								v247, v247__h, v248, v248__h = base.Simd_p_fx207(m, v238, v246)
								v251 = int32(16)
								v254 = v240 - v251
								if v254 != 0 {
									v238 = v238 + v251
									v240 = v254
									continue
								} else {
									break
								}
								break
							}
							if v232 == v236 {
							} else {
								v260 = l2 + v236
								v268 = v260
								for {
									v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))))
									v274 = v272 ^ int32(-1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))) = uint8(v274)
									v277 = v268 + int32(1)
									if v277 != v197 {
										v268 = v277
										continue
									} else {
										break
									}
									break
								}
							}
						}
					}
				}
			} else {
				if v204 == int32(0) {
				} else {
					v282 = v197 - int32(1)
					if base.Ui32(v282) <= base.Ui32(l2) {
					} else {
						v287 = v197 - int32(2)
						v289 = l2 + int32(1)
						if base.Ui32(v289) < base.Ui32(v287) {
							v291 = v287
						} else {
							v291 = v289
						}
						v292 = l2 ^ int32(-1) + v291
						v294 = base.B2i32(v292 != int32(0))
						v296 = int32(1)
						v298 = int32(base.Ui32(v292-v294)>>(uint(v296)%32)) + v294
						v300 = v298 + v296
						if base.Ui32(v300) < base.Ui32(int32(32)) {
							v343 = l2
							v346 = v282
							v351 = v343
							v354 = v346
							for {
								v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
								v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
								v362 = int32(1)
								v363 = v351 + v362
								v365 = v354 - v362
								if base.Ui32(v363) < base.Ui32(v365) {
									v351 = v363
									v354 = v365
									continue
								} else {
									break
								}
								break
							}
						} else {
							if base.Ui32(v197) <= base.Ui32(l2) {
								v312 = v300 & int32(-16)
								v315 = l2
								v317 = v197 - int32(16)
								v318 = v312
								for {
									v323 = int32(0)
									v327, v327__h = 0x8090a0b0c0d0e0f, 0x1020304050607
									v324, v324__h, v326, v326__h, v328, v328__h, v332, v332__h = base.Simd_p_fx6(m, v317, v323, v315, v327, v327__h)
									v335 = int32(16)
									v340 = v318 - v335
									if v340 != 0 {
										v315 = v315 + v335
										v317 = v317 - v335
										v318 = v340
										continue
									} else {
										break
									}
									break
								}
								if v300 == v312 {
								} else {
									v343 = l2 + v312
									v346 = v282 - v312
									v351 = v343
									v354 = v346
									for {
										v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
										v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
										v362 = int32(1)
										v363 = v351 + v362
										v365 = v354 - v362
										if base.Ui32(v363) < base.Ui32(v365) {
											v351 = v363
											v354 = v365
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								if base.Ui32(v289+v298) <= base.Ui32(v197+(v298^int32(-1))) {
									v312 = v300 & int32(-16)
									v315 = l2
									v317 = v197 - int32(16)
									v318 = v312
									for {
										v323 = int32(0)
										v327, v327__h = 0x8090a0b0c0d0e0f, 0x1020304050607
										v324, v324__h, v326, v326__h, v328, v328__h, v332, v332__h = base.Simd_p_fx6(m, v317, v323, v315, v327, v327__h)
										v335 = int32(16)
										v340 = v318 - v335
										if v340 != 0 {
											v315 = v315 + v335
											v317 = v317 - v335
											v318 = v340
											continue
										} else {
											break
										}
										break
									}
									if v300 == v312 {
									} else {
										v343 = l2 + v312
										v346 = v282 - v312
										v351 = v343
										v354 = v346
										for {
											v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
											v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
											v362 = int32(1)
											v363 = v351 + v362
											v365 = v354 - v362
											if base.Ui32(v363) < base.Ui32(v365) {
												v351 = v363
												v354 = v365
												continue
											} else {
												break
											}
											break
										}
									}
								} else {
									v343 = l2
									v346 = v282
									v351 = v343
									v354 = v346
									for {
										v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
										v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
										v362 = int32(1)
										v363 = v351 + v362
										v365 = v354 - v362
										if base.Ui32(v363) < base.Ui32(v365) {
											v351 = v363
											v354 = v365
											continue
										} else {
											break
										}
										break
									}
								}
							}
						}
					}
				}
			}
			v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v375
			v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v377
			v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v380 = l2 + v379
			if l7&int32(128) == int32(0) {
				v437 = v380
			} else {
				if base.Ui32(l3) <= base.Ui32(v379) {
					v437 = v380
				} else {
					v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
					v387 = int32(8)
					v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386+v387)), 0, 4)))
					v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4)))
					v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386+int32(4))), 0, 4)))
					v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))))
					v398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+v394<<(uint(int32(6))%32))), 0, 2))))
					v400 = int32(base.Ui32(v398) >> (uint(v387) % 32))
					v407 = v380
					for {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))) = uint8(v400)
						v422 = v407 + int32(1)
						if base.Ui32(v422) < base.Ui32(v33) {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 1, 1))) = uint8(v398)
							v427 = v407 + int32(2)
						} else {
							v427 = v422
						}
						if base.Ui32(v427) < base.Ui32(v33) {
							v407 = v427
							continue
						} else {
							break
						}
						break
					}
					v437 = v427
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v437 - l2
			m.G0 = v22 + int32(16)
			return
		}
	} else {
		v30 = l6
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = l4
		v33 = l2 + l3
		F_my_uca_strnxfrm_onelevel_internal_no_contractions_utf8mb4(m, v22, l1, v31, l2, v33, v22+int32(12), l5, v30)
		mBase = m.M
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
		if v25 == int32(0) {
			v188 = v37
		} else {
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
			if v40 == int32(0) {
				v188 = v37
			} else {
				v45 = int32(base.Ui32(l3-v37) >> (uint(int32(1)) % 32))
				v46 = base.B2i32(base.Ui32(v45) < base.Ui32(v40))
				if base.Ui32(v45) < base.Ui32(v40) {
					v47 = v45
				} else {
					v47 = v40
				}
				if v45 == int32(0) {
				} else {
					v52 = int32(8)
					v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+v52)), 0, 4)))
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(4))), 0, 4)))
					v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
					v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v59<<(uint(int32(6))%32))), 0, 2))))
					v65 = int32(base.Ui32(v63) >> (uint(v52) % 32))
					v66 = l2 + v37
					if base.Ui32(v47) < base.Ui32(int32(16)) {
						v113 = v47
						v114 = v66
						v132 = v113
						v133 = v114
						for {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))) = uint8(v65)
							v147 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v147)), 0, 1))) = uint8(v63)
							v153 = v132 - v147
							if v153 != 0 {
								v132 = v153
								v133 = v133 + int32(2)
								continue
							} else {
								break
							}
							break
						}
					} else {
						v74, v74__h = base.Simd_p_fx208(m, v65, v63)
						v76 = v47 & int32(2147483632)
						v84 = v76
						v88 = v66
						for {
							base.Simd_p_v128_store(m, v88, int32(0), v74, v74__h)
							v101 = int32(16)
							base.Simd_p_v128_store(m, v88, v101, v74, v74__h)
							v106 = v84 - v101
							if v106 != 0 {
								v84 = v106
								v88 = v88 + int32(32)
								continue
							} else {
								break
							}
							break
						}
						if v47 == v76 {
						} else {
							v113 = v47 & int32(15)
							v114 = v66 + v76<<(uint(int32(1))%32)
							v132 = v113
							v133 = v114
							for {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 1))) = uint8(v65)
								v147 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133+v147)), 0, 1))) = uint8(v63)
								v153 = v132 - v147
								if v153 != 0 {
									v132 = v153
									v133 = v133 + int32(2)
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
				v173 = v37 + v47<<(uint(int32(1))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v173
				v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v175 | v46
				v188 = v173
			}
		}
		v197 = l2 + v188
		v204 = l7 & int32(65536)
		if l7&int32(256) != 0 {
			if v204 != 0 {
				v208 = v197 - int32(1)
				if base.Ui32(v208) < base.Ui32(l2) {
				} else {
					v210 = l2
					v214 = v208
					for {
						v218 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))))
						v219 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))))
						v220 = int32(-1)
						v221 = v219 ^ v220
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))) = uint8(v221)
						v224 = v218 ^ v220
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 1))) = uint8(v224)
						v226 = int32(1)
						v227 = v210 + v226
						v229 = v214 - v226
						if base.Ui32(v227) <= base.Ui32(v229) {
							v210 = v227
							v214 = v229
							continue
						} else {
							break
						}
						break
					}
				}
			} else {
				if base.Ui32(v197) <= base.Ui32(l2) {
				} else {
					v232 = v197 - l2
					if base.Ui32(v232) < base.Ui32(int32(16)) {
						v260 = l2
						v268 = v260
						for {
							v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))))
							v274 = v272 ^ int32(-1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))) = uint8(v274)
							v277 = v268 + int32(1)
							if v277 != v197 {
								v268 = v277
								continue
							} else {
								break
							}
							break
						}
					} else {
						v236 = v232 & int32(-16)
						v238 = l2
						v240 = v236
						for {
							v246 = int32(0)
							v247, v247__h, v248, v248__h = base.Simd_p_fx207(m, v238, v246)
							v251 = int32(16)
							v254 = v240 - v251
							if v254 != 0 {
								v238 = v238 + v251
								v240 = v254
								continue
							} else {
								break
							}
							break
						}
						if v232 == v236 {
						} else {
							v260 = l2 + v236
							v268 = v260
							for {
								v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))))
								v274 = v272 ^ int32(-1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 1))) = uint8(v274)
								v277 = v268 + int32(1)
								if v277 != v197 {
									v268 = v277
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
			}
		} else {
			if v204 == int32(0) {
			} else {
				v282 = v197 - int32(1)
				if base.Ui32(v282) <= base.Ui32(l2) {
				} else {
					v287 = v197 - int32(2)
					v289 = l2 + int32(1)
					if base.Ui32(v289) < base.Ui32(v287) {
						v291 = v287
					} else {
						v291 = v289
					}
					v292 = l2 ^ int32(-1) + v291
					v294 = base.B2i32(v292 != int32(0))
					v296 = int32(1)
					v298 = int32(base.Ui32(v292-v294)>>(uint(v296)%32)) + v294
					v300 = v298 + v296
					if base.Ui32(v300) < base.Ui32(int32(32)) {
						v343 = l2
						v346 = v282
						v351 = v343
						v354 = v346
						for {
							v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
							v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
							v362 = int32(1)
							v363 = v351 + v362
							v365 = v354 - v362
							if base.Ui32(v363) < base.Ui32(v365) {
								v351 = v363
								v354 = v365
								continue
							} else {
								break
							}
							break
						}
					} else {
						if base.Ui32(v197) <= base.Ui32(l2) {
							v312 = v300 & int32(-16)
							v315 = l2
							v317 = v197 - int32(16)
							v318 = v312
							for {
								v323 = int32(0)
								v327, v327__h = 0x8090a0b0c0d0e0f, 0x1020304050607
								v324, v324__h, v326, v326__h, v328, v328__h, v332, v332__h = base.Simd_p_fx6(m, v317, v323, v315, v327, v327__h)
								v335 = int32(16)
								v340 = v318 - v335
								if v340 != 0 {
									v315 = v315 + v335
									v317 = v317 - v335
									v318 = v340
									continue
								} else {
									break
								}
								break
							}
							if v300 == v312 {
							} else {
								v343 = l2 + v312
								v346 = v282 - v312
								v351 = v343
								v354 = v346
								for {
									v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
									v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
									v362 = int32(1)
									v363 = v351 + v362
									v365 = v354 - v362
									if base.Ui32(v363) < base.Ui32(v365) {
										v351 = v363
										v354 = v365
										continue
									} else {
										break
									}
									break
								}
							}
						} else {
							if base.Ui32(v289+v298) <= base.Ui32(v197+(v298^int32(-1))) {
								v312 = v300 & int32(-16)
								v315 = l2
								v317 = v197 - int32(16)
								v318 = v312
								for {
									v323 = int32(0)
									v327, v327__h = 0x8090a0b0c0d0e0f, 0x1020304050607
									v324, v324__h, v326, v326__h, v328, v328__h, v332, v332__h = base.Simd_p_fx6(m, v317, v323, v315, v327, v327__h)
									v335 = int32(16)
									v340 = v318 - v335
									if v340 != 0 {
										v315 = v315 + v335
										v317 = v317 - v335
										v318 = v340
										continue
									} else {
										break
									}
									break
								}
								if v300 == v312 {
								} else {
									v343 = l2 + v312
									v346 = v282 - v312
									v351 = v343
									v354 = v346
									for {
										v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
										v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
										v362 = int32(1)
										v363 = v351 + v362
										v365 = v354 - v362
										if base.Ui32(v363) < base.Ui32(v365) {
											v351 = v363
											v354 = v365
											continue
										} else {
											break
										}
										break
									}
								}
							} else {
								v343 = l2
								v346 = v282
								v351 = v343
								v354 = v346
								for {
									v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))))
									v359 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 1))) = uint8(v359)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))) = uint8(v358)
									v362 = int32(1)
									v363 = v351 + v362
									v365 = v354 - v362
									if base.Ui32(v363) < base.Ui32(v365) {
										v351 = v363
										v354 = v365
										continue
									} else {
										break
									}
									break
								}
							}
						}
					}
				}
			}
		}
		v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v375
		v377 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v377
		v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v380 = l2 + v379
		if l7&int32(128) == int32(0) {
			v437 = v380
		} else {
			if base.Ui32(l3) <= base.Ui32(v379) {
				v437 = v380
			} else {
				v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
				v387 = int32(8)
				v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386+v387)), 0, 4)))
				v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4)))
				v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386+int32(4))), 0, 4)))
				v394 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 1))))
				v398 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390+v394<<(uint(int32(6))%32))), 0, 2))))
				v400 = int32(base.Ui32(v398) >> (uint(v387) % 32))
				v407 = v380
				for {
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))) = uint8(v400)
					v422 = v407 + int32(1)
					if base.Ui32(v422) < base.Ui32(v33) {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 1, 1))) = uint8(v398)
						v427 = v407 + int32(2)
					} else {
						v427 = v422
					}
					if base.Ui32(v427) < base.Ui32(v33) {
						v407 = v427
						continue
					} else {
						break
					}
					break
				}
				v437 = v427
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v437 - l2
		m.G0 = v22 + int32(16)
		return
	}
}
func F_my_uca_strnxfrm_nopad_onelevel_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v90 int32
	_ = v90
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v180 int32
	_ = v180
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v195, v195__h uint64
	_, _ = v195, v195__h
	var v197 int32
	_ = v197
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v220 int32
	_ = v220
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v245 int32
	_ = v245
	var v249 int32
	_ = v249
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v288 int32
	_ = v288
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v357, v357__h uint64
	_, _ = v357, v357__h
	var v358, v358__h uint64
	_, _ = v358, v358__h
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v370 int32
	_ = v370
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v434, v434__h uint64
	_, _ = v434, v434__h
	var v436, v436__h uint64
	_, _ = v436, v436__h
	var v437, v437__h uint64
	_, _ = v437, v437__h
	var v438, v438__h uint64
	_, _ = v438, v438__h
	var v442, v442__h uint64
	_, _ = v442, v442__h
	var v445 int32
	_ = v445
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = l6 + l7
	v31 = F_my_uca_scanner_next_utf16(m, v20+int32(8), v20)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v146
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v149
	if l8&int32(64) == int32(0) {
		v300 = v149
		goto L25
	} else {
		goto L26
	}
L2:
	;
	if base.Ui32(v38) < base.Ui32(l4) {
		goto L22
	} else {
		goto L23
	}
L3:
	;
	return
L4:
	;
	if v31 <= int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v104 = l5
	v116 = l3
	goto L7
L6:
	;
	if l5 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v118 = v117 - l6
	v119 = v116 - l3
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	if v121 != 0 {
		goto L18
	} else {
		goto L19
	}
L8:
	;
	v104 = v42 - int32(1)
	v116 = v38 + int32(2)
	goto L7
L9:
	;
	v38 = l3
	v42 = l5
	v44 = v31
	goto L12
L10:
	;
	v74 = l3
	goto L11
L11:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v144 = int32(0)
	v146 = v90 - l6
	v149 = v74 - l3
	v156 = int32(2)
	goto L1
L12:
	;
	if base.Ui32(l4-int32(1)) <= base.Ui32(v38) {
		goto L2
	} else {
		goto L14
	}
L13:
	;
	v74 = v70
	goto L11
L14:
	;
	v55 = int32(8)
	v61 = v44<<(uint(v55)%32) | int32(base.Ui32(v44&int32(65280))>>(uint(v55)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v61)
	v65 = F_my_uca_scanner_next_utf16(m, v20+v55, v20)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	if v65 <= int32(0) {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v70 = v38 + int32(2)
	v72 = v42 - int32(1)
	if v72 != 0 {
		v38 = v70
		v42 = v72
		v44 = v65
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	v122 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v120 + v122
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	if v126 != 0 {
		v144 = v104
		v146 = v118
		v149 = v119
		v156 = v122
		goto L1
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v144 = v104
	v146 = v118
	v149 = v119
	v156 = int32(0)
	goto L1
L21:
	;
	goto L20
L22:
	;
	v130 = int32(base.Ui32(v44) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v130)
	v134 = v38 + int32(1)
	goto L24
L23:
	;
	v134 = v38
	goto L24
L24:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v144 = v42
	v146 = v135 - l6
	v149 = v134 - l3
	v156 = int32(2)
	goto L1
L25:
	;
	v307 = l3 + v300
	v314 = l8 & int32(65536)
	if l8&int32(256) != 0 {
		goto L52
	} else {
		goto L53
	}
L26:
	;
	if v144 == int32(0) {
		v300 = v149
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v166 = l3 + v149
	v169 = int32(base.Ui32(l4-v166) >> (uint(int32(1)) % 32))
	v170 = base.B2i32(base.Ui32(v169) < base.Ui32(v144))
	if base.Ui32(v169) < base.Ui32(v144) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v171 = v169
	goto L30
L29:
	;
	v171 = v144
	goto L30
L30:
	;
	if v169 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v156 | v170
	v288 = v149 + v171<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v288
	v300 = v288
	goto L25
L32:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(24))), 0, 4)))
	if v180 == int32(1) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v183 = int32(32)
	goto L35
L34:
	;
	v183 = int32(2)
	goto L35
L35:
	;
	if v180 != 0 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v185 = v183
	goto L38
L37:
	;
	v185 = int32(512)
	goto L38
L38:
	;
	v187 = int32(base.Ui32(v185) >> (uint(int32(8)) % 32))
	if base.Ui32(v171) < base.Ui32(int32(16)) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v245 = v228
	v249 = v232
	goto L47
L40:
	;
	v228 = v166
	v232 = v171
	goto L39
L41:
	;
	goto L42
L42:
	;
	v195, v195__h = base.Simd_p_fx208(m, v187, v185)
	v197 = v171 & int32(2147483632)
	v208 = v166
	v212 = v197
	goto L43
L43:
	;
	base.Simd_p_v128_store(m, v208, int32(0), v195, v195__h)
	v220 = int32(16)
	base.Simd_p_v128_store(m, v208, v220, v195, v195__h)
	v225 = v212 - v220
	if v225 != 0 {
		v208 = v208 + int32(32)
		v212 = v225
		goto L43
	} else {
		goto L45
	}
L44:
	;
	if v171 == v197 {
		goto L31
	} else {
		goto L46
	}
L45:
	;
	goto L44
L46:
	;
	v228 = v166 + v197<<(uint(int32(1))%32)
	v232 = v171 & int32(15)
	goto L39
L47:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 1))) = uint8(v187)
	v262 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v262)), 0, 1))) = uint8(v185)
	v268 = v249 - v262
	if v268 != 0 {
		v245 = v245 + int32(2)
		v249 = v268
		goto L47
	} else {
		goto L49
	}
L48:
	;
	goto L31
L49:
	;
	goto L48
L50:
	;
	m.G0 = v20 + int32(32)
	return
L51:
	;
	goto L50
L52:
	;
	if v314 != 0 {
		goto L55
	} else {
		goto L56
	}
L53:
	;
	goto L54
L54:
	;
	if v314 == int32(0) {
		goto L51
	} else {
		goto L74
	}
L55:
	;
	v318 = v307 - int32(1)
	if base.Ui32(v318) < base.Ui32(l3) {
		goto L51
	} else {
		goto L58
	}
L56:
	;
	goto L57
L57:
	;
	if base.Ui32(v307) <= base.Ui32(l3) {
		goto L51
	} else {
		goto L62
	}
L58:
	;
	v320 = l3
	v324 = v318
	goto L59
L59:
	;
	v328 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))))
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))))
	v330 = int32(-1)
	v331 = v329 ^ v330
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))) = uint8(v331)
	v334 = v328 ^ v330
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 0, 1))) = uint8(v334)
	v336 = int32(1)
	v337 = v320 + v336
	v339 = v324 - v336
	if base.Ui32(v337) <= base.Ui32(v339) {
		v320 = v337
		v324 = v339
		goto L59
	} else {
		goto L61
	}
L60:
	;
	goto L51
L61:
	;
	goto L60
L62:
	;
	v342 = v307 - l3
	if base.Ui32(v342) < base.Ui32(int32(16)) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	v378 = v370
	goto L71
L64:
	;
	v370 = l3
	goto L63
L65:
	;
	goto L66
L66:
	;
	v346 = v342 & int32(-16)
	v348 = l3
	v350 = v346
	goto L67
L67:
	;
	v356 = int32(0)
	base.Simd_p_fx3(m, v348)
	v361 = int32(16)
	v364 = v350 - v361
	if v364 != 0 {
		v348 = v348 + v361
		v350 = v364
		goto L67
	} else {
		goto L69
	}
L68:
	;
	if v342 == v346 {
		goto L51
	} else {
		goto L70
	}
L69:
	;
	goto L68
L70:
	;
	v370 = l3 + v346
	goto L63
L71:
	;
	v382 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))))
	v384 = v382 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 1))) = uint8(v384)
	v387 = v378 + int32(1)
	if v387 != v307 {
		v378 = v387
		goto L71
	} else {
		goto L73
	}
L72:
	;
	goto L51
L73:
	;
	goto L72
L74:
	;
	v392 = v307 - int32(1)
	if base.Ui32(v392) <= base.Ui32(l3) {
		goto L51
	} else {
		goto L75
	}
L75:
	;
	v397 = v307 - int32(2)
	v399 = l3 + int32(1)
	if base.Ui32(v399) < base.Ui32(v397) {
		goto L77
	} else {
		goto L78
	}
L76:
	;
	v461 = v453
	v464 = v456
	goto L90
L77:
	;
	v401 = v397
	goto L79
L78:
	;
	v401 = v399
	goto L79
L79:
	;
	v402 = l3 ^ int32(-1) + v401
	v404 = base.B2i32(v402 != int32(0))
	v406 = int32(1)
	v408 = int32(base.Ui32(v402-v404)>>(uint(v406)%32)) + v404
	v410 = v408 + v406
	if base.Ui32(v410) < base.Ui32(int32(32)) {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v453 = l3
	v456 = v392
	goto L76
L81:
	;
	goto L82
L82:
	;
	if base.Ui32(v307) <= base.Ui32(l3) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v422 = v410 & int32(-16)
	v425 = l3
	v427 = v307 - int32(16)
	v428 = v422
	goto L86
L84:
	;
	if base.Ui32(v399+v408) <= base.Ui32(v307+(v408^int32(-1))) {
		goto L83
	} else {
		goto L85
	}
L85:
	;
	v453 = l3
	v456 = v392
	goto L76
L86:
	;
	v433 = int32(0)
	v437, v437__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v427, v425, v437, v437__h)
	v445 = int32(16)
	v450 = v428 - v445
	if v450 != 0 {
		v425 = v425 + v445
		v427 = v427 - v445
		v428 = v450
		goto L86
	} else {
		goto L88
	}
L87:
	;
	if v410 == v422 {
		goto L51
	} else {
		goto L89
	}
L88:
	;
	goto L87
L89:
	;
	v453 = l3 + v422
	v456 = v392 - v422
	goto L76
L90:
	;
	v468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))))
	v469 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 1))) = uint8(v469)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 1))) = uint8(v468)
	v472 = int32(1)
	v473 = v461 + v472
	v475 = v464 - v472
	if base.Ui32(v473) < base.Ui32(v475) {
		v461 = v473
		v464 = v475
		goto L90
	} else {
		goto L92
	}
L91:
	;
	goto L51
L92:
	;
	goto L91
}
func F_my_uca_strnxfrm_onelevel_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v90 int32
	_ = v90
	var v104 int32
	_ = v104
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v197, v197__h uint64
	_, _ = v197, v197__h
	var v199 int32
	_ = v199
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v234 int32
	_ = v234
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v290 int32
	_ = v290
	var v302 int32
	_ = v302
	var v309 int32
	_ = v309
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v358 int32
	_ = v358
	var v359, v359__h uint64
	_, _ = v359, v359__h
	var v360, v360__h uint64
	_, _ = v360, v360__h
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v436, v436__h uint64
	_, _ = v436, v436__h
	var v438, v438__h uint64
	_, _ = v438, v438__h
	var v439, v439__h uint64
	_, _ = v439, v439__h
	var v440, v440__h uint64
	_, _ = v440, v440__h
	var v444, v444__h uint64
	_, _ = v444, v444__h
	var v447 int32
	_ = v447
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	v18 = m.G0
	v20 = v18 - int32(32)
	m.G0 = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = int32(13651984)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 4, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4))) = l6 + l7
	v31 = F_my_uca_scanner_next_utf16(m, v20+int32(8), v20)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v156
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v146
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v149
	if l8&int32(64) == int32(0) {
		v302 = v149
		goto L25
	} else {
		goto L26
	}
L2:
	;
	if base.Ui32(v38) < base.Ui32(l4) {
		goto L22
	} else {
		goto L23
	}
L3:
	;
	return
L4:
	;
	if v31 <= int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v104 = l5
	v116 = l3
	goto L7
L6:
	;
	if l5 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v118 = v117 - l6
	v119 = v116 - l3
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	if v121 != 0 {
		goto L18
	} else {
		goto L19
	}
L8:
	;
	v104 = v42 - int32(1)
	v116 = v38 + int32(2)
	goto L7
L9:
	;
	v38 = l3
	v42 = l5
	v44 = v31
	goto L12
L10:
	;
	v74 = l3
	goto L11
L11:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v144 = int32(0)
	v146 = v90 - l6
	v149 = v74 - l3
	v156 = int32(2)
	goto L1
L12:
	;
	if base.Ui32(l4-int32(1)) <= base.Ui32(v38) {
		goto L2
	} else {
		goto L14
	}
L13:
	;
	v74 = v70
	goto L11
L14:
	;
	v55 = int32(8)
	v61 = v44<<(uint(v55)%32) | int32(base.Ui32(v44&int32(65280))>>(uint(v55)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 2))) = uint16(v61)
	v65 = F_my_uca_scanner_next_utf16(m, v20+v55, v20)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L3
	} else {
		goto L15
	}
L15:
	;
	if v65 <= int32(0) {
		goto L8
	} else {
		goto L16
	}
L16:
	;
	v70 = v38 + int32(2)
	v72 = v42 - int32(1)
	if v72 != 0 {
		v38 = v70
		v42 = v72
		v44 = v65
		goto L12
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	v122 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4))) = v120 + v122
	v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 2))))
	if v126 != 0 {
		v144 = v104
		v146 = v118
		v149 = v119
		v156 = v122
		goto L1
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v144 = v104
	v146 = v118
	v149 = v119
	v156 = int32(0)
	goto L1
L21:
	;
	goto L20
L22:
	;
	v130 = int32(base.Ui32(v44) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))) = uint8(v130)
	v134 = v38 + int32(1)
	goto L24
L23:
	;
	v134 = v38
	goto L24
L24:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
	v144 = v42
	v146 = v135 - l6
	v149 = v134 - l3
	v156 = int32(2)
	goto L1
L25:
	;
	v309 = l3 + v302
	v316 = l8 & int32(65536)
	if l8&int32(256) != 0 {
		goto L46
	} else {
		goto L47
	}
L26:
	;
	if v144 == int32(0) {
		v302 = v149
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v166 = l3 + v149
	v169 = int32(base.Ui32(l4-v166) >> (uint(int32(1)) % 32))
	v170 = base.B2i32(base.Ui32(v169) < base.Ui32(v144))
	if base.Ui32(v169) < base.Ui32(v144) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v171 = v169
	goto L30
L29:
	;
	v171 = v144
	goto L30
L30:
	;
	if v169 == int32(0) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v156 | v170
	v290 = v149 + v171<<(uint(int32(1))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v290
	v302 = v290
	goto L25
L32:
	;
	v176 = int32(8)
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v176)), 0, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 4)))
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 4)))
	v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))))
	v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179+v183<<(uint(int32(6))%32))), 0, 2))))
	v189 = int32(base.Ui32(v187) >> (uint(v176) % 32))
	if base.Ui32(v171) < base.Ui32(int32(16)) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v247 = v230
	v251 = v234
	goto L41
L34:
	;
	v230 = v166
	v234 = v171
	goto L33
L35:
	;
	goto L36
L36:
	;
	v197, v197__h = base.Simd_p_fx208(m, v189, v187)
	v199 = v171 & int32(2147483632)
	v210 = v166
	v214 = v199
	goto L37
L37:
	;
	base.Simd_p_v128_store(m, v210, int32(0), v197, v197__h)
	v222 = int32(16)
	base.Simd_p_v128_store(m, v210, v222, v197, v197__h)
	v227 = v214 - v222
	if v227 != 0 {
		v210 = v210 + int32(32)
		v214 = v227
		goto L37
	} else {
		goto L39
	}
L38:
	;
	if v171 == v199 {
		goto L31
	} else {
		goto L40
	}
L39:
	;
	goto L38
L40:
	;
	v230 = v166 + v199<<(uint(int32(1))%32)
	v234 = v171 & int32(15)
	goto L33
L41:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 1))) = uint8(v189)
	v264 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247+v264)), 0, 1))) = uint8(v187)
	v270 = v251 - v264
	if v270 != 0 {
		v247 = v247 + int32(2)
		v251 = v270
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
	m.G0 = v20 + int32(32)
	return
L45:
	;
	goto L44
L46:
	;
	if v316 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	if v316 == int32(0) {
		goto L45
	} else {
		goto L68
	}
L49:
	;
	v320 = v309 - int32(1)
	if base.Ui32(v320) < base.Ui32(l3) {
		goto L45
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	if base.Ui32(v309) <= base.Ui32(l3) {
		goto L45
	} else {
		goto L56
	}
L52:
	;
	v322 = l3
	v326 = v320
	goto L53
L53:
	;
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))))
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))))
	v332 = int32(-1)
	v333 = v331 ^ v332
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 1))) = uint8(v333)
	v336 = v330 ^ v332
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 1))) = uint8(v336)
	v338 = int32(1)
	v339 = v322 + v338
	v341 = v326 - v338
	if base.Ui32(v339) <= base.Ui32(v341) {
		v322 = v339
		v326 = v341
		goto L53
	} else {
		goto L55
	}
L54:
	;
	goto L45
L55:
	;
	goto L54
L56:
	;
	v344 = v309 - l3
	if base.Ui32(v344) < base.Ui32(int32(16)) {
		goto L58
	} else {
		goto L59
	}
L57:
	;
	v380 = v372
	goto L65
L58:
	;
	v372 = l3
	goto L57
L59:
	;
	goto L60
L60:
	;
	v348 = v344 & int32(-16)
	v350 = l3
	v352 = v348
	goto L61
L61:
	;
	v358 = int32(0)
	base.Simd_p_fx3(m, v350)
	v363 = int32(16)
	v366 = v352 - v363
	if v366 != 0 {
		v350 = v350 + v363
		v352 = v366
		goto L61
	} else {
		goto L63
	}
L62:
	;
	if v344 == v348 {
		goto L45
	} else {
		goto L64
	}
L63:
	;
	goto L62
L64:
	;
	v372 = l3 + v348
	goto L57
L65:
	;
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))))
	v386 = v384 ^ int32(-1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 0, 1))) = uint8(v386)
	v389 = v380 + int32(1)
	if v389 != v309 {
		v380 = v389
		goto L65
	} else {
		goto L67
	}
L66:
	;
	goto L45
L67:
	;
	goto L66
L68:
	;
	v394 = v309 - int32(1)
	if base.Ui32(v394) <= base.Ui32(l3) {
		goto L45
	} else {
		goto L69
	}
L69:
	;
	v399 = v309 - int32(2)
	v401 = l3 + int32(1)
	if base.Ui32(v401) < base.Ui32(v399) {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v463 = v455
	v466 = v458
	goto L84
L71:
	;
	v403 = v399
	goto L73
L72:
	;
	v403 = v401
	goto L73
L73:
	;
	v404 = l3 ^ int32(-1) + v403
	v406 = base.B2i32(v404 != int32(0))
	v408 = int32(1)
	v410 = int32(base.Ui32(v404-v406)>>(uint(v408)%32)) + v406
	v412 = v410 + v408
	if base.Ui32(v412) < base.Ui32(int32(32)) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v455 = l3
	v458 = v394
	goto L70
L75:
	;
	goto L76
L76:
	;
	if base.Ui32(v309) <= base.Ui32(l3) {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v424 = v412 & int32(-16)
	v427 = l3
	v429 = v309 - int32(16)
	v430 = v424
	goto L80
L78:
	;
	if base.Ui32(v401+v410) <= base.Ui32(v309+(v410^int32(-1))) {
		goto L77
	} else {
		goto L79
	}
L79:
	;
	v455 = l3
	v458 = v394
	goto L70
L80:
	;
	v435 = int32(0)
	v439, v439__h = 0x8090a0b0c0d0e0f, 0x1020304050607
	base.Simd_p_fx4(m, v429, v427, v439, v439__h)
	v447 = int32(16)
	v452 = v430 - v447
	if v452 != 0 {
		v427 = v427 + v447
		v429 = v429 - v447
		v430 = v452
		goto L80
	} else {
		goto L82
	}
L81:
	;
	if v412 == v424 {
		goto L45
	} else {
		goto L83
	}
L82:
	;
	goto L81
L83:
	;
	v455 = l3 + v424
	v458 = v394 - v424
	goto L70
L84:
	;
	v470 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 1))))
	v471 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 1))) = uint8(v471)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 1))) = uint8(v470)
	v474 = int32(1)
	v475 = v463 + v474
	v477 = v466 - v474
	if base.Ui32(v475) < base.Ui32(v477) {
		v463 = v475
		v466 = v477
		goto L84
	} else {
		goto L86
	}
L85:
	;
	goto L45
L86:
	;
	goto L85
}
func F_my_uca_strnxfrm_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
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
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	if l7&int32(64) != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32, int32, int32) int32)(m, l1, l5, l6)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			v16 = v14
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			v18 = l2 + l3
			F_my_uca_strnxfrm_onelevel_ucs2(m, l0, l1, v17, l2, v18, l4, l5, v16, l7)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v22 = l2 + v21
				if l7&int32(128) == int32(0) {
					v62 = v22
				} else {
					if base.Ui32(l3) <= base.Ui32(v21) {
						v62 = v22
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
						v29 = int32(8)
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v29)), 0, 4)))
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(4))), 0, 4)))
						v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
						v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v36<<(uint(int32(6))%32))), 0, 2))))
						v42 = int32(base.Ui32(v40) >> (uint(v29) % 32))
						v49 = v22
						for {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v42)
							v54 = v49 + int32(1)
							if base.Ui32(v54) < base.Ui32(v18) {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1, 1))) = uint8(v40)
								v59 = v49 + int32(2)
							} else {
								v59 = v54
							}
							if base.Ui32(v59) < base.Ui32(v18) {
								v49 = v59
								continue
							} else {
								break
							}
							break
						}
						v62 = v59
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v62 - l2
				return
			}
		}
	} else {
		v16 = l6
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
		v18 = l2 + l3
		F_my_uca_strnxfrm_onelevel_ucs2(m, l0, l1, v17, l2, v18, l4, l5, v16, l7)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v22 = l2 + v21
			if l7&int32(128) == int32(0) {
				v62 = v22
			} else {
				if base.Ui32(l3) <= base.Ui32(v21) {
					v62 = v22
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
					v29 = int32(8)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v29)), 0, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(4))), 0, 4)))
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
					v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v36<<(uint(int32(6))%32))), 0, 2))))
					v42 = int32(base.Ui32(v40) >> (uint(v29) % 32))
					v49 = v22
					for {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v42)
						v54 = v49 + int32(1)
						if base.Ui32(v54) < base.Ui32(v18) {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1, 1))) = uint8(v40)
							v59 = v49 + int32(2)
						} else {
							v59 = v54
						}
						if base.Ui32(v59) < base.Ui32(v18) {
							v49 = v59
							continue
						} else {
							break
						}
						break
					}
					v62 = v59
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v62 - l2
			return
		}
	}
}
func F_my_uca_strnxfrm_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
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
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	if l7&int32(64) != 0 {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32, int32, int32) int32)(m, l1, l5, l6)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			v16 = v14
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
			v18 = l2 + l3
			F_my_uca_strnxfrm_onelevel_utf8mb4(m, l0, l1, v17, l2, v18, l4, l5, v16, l7)
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return
			} else {
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v22 = l2 + v21
				if l7&int32(128) == int32(0) {
					v62 = v22
				} else {
					if base.Ui32(l3) <= base.Ui32(v21) {
						v62 = v22
					} else {
						v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
						v29 = int32(8)
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v29)), 0, 4)))
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(4))), 0, 4)))
						v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
						v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v36<<(uint(int32(6))%32))), 0, 2))))
						v42 = int32(base.Ui32(v40) >> (uint(v29) % 32))
						v49 = v22
						for {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v42)
							v54 = v49 + int32(1)
							if base.Ui32(v54) < base.Ui32(v18) {
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1, 1))) = uint8(v40)
								v59 = v49 + int32(2)
							} else {
								v59 = v54
							}
							if base.Ui32(v59) < base.Ui32(v18) {
								v49 = v59
								continue
							} else {
								break
							}
							break
						}
						v62 = v59
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v62 - l2
				return
			}
		}
	} else {
		v16 = l6
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
		v18 = l2 + l3
		F_my_uca_strnxfrm_onelevel_utf8mb4(m, l0, l1, v17, l2, v18, l4, l5, v16, l7)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v22 = l2 + v21
			if l7&int32(128) == int32(0) {
				v62 = v22
			} else {
				if base.Ui32(l3) <= base.Ui32(v21) {
					v62 = v22
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
					v29 = int32(8)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v29)), 0, 4)))
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(4))), 0, 4)))
					v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 1))))
					v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v36<<(uint(int32(6))%32))), 0, 2))))
					v42 = int32(base.Ui32(v40) >> (uint(v29) % 32))
					v49 = v22
					for {
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 1))) = uint8(v42)
						v54 = v49 + int32(1)
						if base.Ui32(v54) < base.Ui32(v18) {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 1, 1))) = uint8(v40)
							v59 = v49 + int32(2)
						} else {
							v59 = v54
						}
						if base.Ui32(v59) < base.Ui32(v18) {
							v49 = v59
							continue
						} else {
							break
						}
						break
					}
					v62 = v59
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v62 - l2
			return
		}
	}
}
