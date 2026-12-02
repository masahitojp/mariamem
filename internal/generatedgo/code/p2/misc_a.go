package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_AllocateSuites(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v3 != 0 {
		v31 = int32(0)
		return v31
	} else {
		v5 = F_wolfSSL_Malloc(m, int32(350))
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v5
			if v5 == int32(0) {
				return int32(-303)
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				if v14 == int32(0) {
					v25 = int32(0)
					base.MemoryFill(m, v5, v25, int32(350))
					v31 = v25
					return v31
				} else {
					v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 116, 4)))
					if v17 == int32(0) {
						v25 = int32(0)
						base.MemoryFill(m, v5, v25, int32(350))
						v31 = v25
						return v31
					} else {
						base.MemoryCopy(m, v5, v17, int32(350))
						return int32(0)
					}
				}
			}
		}
	}
}
func F_add_init_command(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v11 == int32(0) {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457472, 0, 4)))
		v18 = F_my_malloc(m, int32(28), int32(16))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v18
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457472, 0, 4)))
			v24 = int32(0)
			v25 = int32(5)
			v28 = F_init_dynamic_array2(m, v22, v18, int32(4), v24, v25, v25, v24)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457472, 0, 4)))
				v36 = F_my_strdup(m, l1, int32(16))
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v36
					if v36 != 0 {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
						v42 = F_insert_dynamic(m, v39, v9+int32(12))
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return
						} else {
							if v42 == int32(0) {
								m.G0 = v9 + int32(16)
								return
							} else {
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
								v47 = v46
								F_my_free(m, v47)
								mBase = m.M
								v49 = m.ExcPending
								if v49 != 0 {
									return
								} else {
									m.G0 = v9 + int32(16)
									return
								}
							}
						}
					} else {
						v47 = int32(0)
						F_my_free(m, v47)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return
						} else {
							m.G0 = v9 + int32(16)
							return
						}
					}
				}
			}
		}
	} else {
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27457472, 0, 4)))
		v36 = F_my_strdup(m, l1, int32(16))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v36
			if v36 != 0 {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
				v42 = F_insert_dynamic(m, v39, v9+int32(12))
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return
				} else {
					if v42 == int32(0) {
						m.G0 = v9 + int32(16)
						return
					} else {
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4)))
						v47 = v46
						F_my_free(m, v47)
						mBase = m.M
						v49 = m.ExcPending
						if v49 != 0 {
							return
						} else {
							m.G0 = v9 + int32(16)
							return
						}
					}
				}
			} else {
				v47 = int32(0)
				F_my_free(m, v47)
				mBase = m.M
				v49 = m.ExcPending
				if v49 != 0 {
					return
				} else {
					m.G0 = v9 + int32(16)
					return
				}
			}
		}
	}
}
func F_allocate_blobs(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v150 int64
	_ = v150
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v183 int64
	_ = v183
	var v186 int64
	_ = v186
	var v189 int64
	_ = v189
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v207 int32
	_ = v207
	var v210 int64
	_ = v210
	var v224 int32
	_ = v224
	var v235 int32
	_ = v235
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v278 int32
	_ = v278
	var v282 int32
	_ = v282
	var v283 int64
	_ = v283
	var v286 int64
	_ = v286
	var v289 int64
	_ = v289
	var v297 int32
	_ = v297
	var v300 int64
	_ = v300
	var v314 int32
	_ = v314
	var v329 int32
	_ = v329
	var v337 int64
	_ = v337
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v367 int64
	_ = v367
	var v369 int32
	_ = v369
	var v374 int64
	_ = v374
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v408 int64
	_ = v408
	var v411 int64
	_ = v411
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v438 int32
	_ = v438
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v474 int32
	_ = v474
	var v477 int64
	_ = v477
	var v478 int32
	_ = v478
	var v479 int64
	_ = v479
	var v485 int64
	_ = v485
	var v487 int64
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v507 int32
	_ = v507
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v555 int32
	_ = v555
	var v557 int32
	_ = v557
	var v574 int32
	_ = v574
	var v587 int32
	_ = v587
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 900, 4)))
	if v19 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v587
L2:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v25 = l0 + int32(484)
	v32 = v20
	goto L5
L3:
	;
	v574 = v17
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4))) = v574 - v17
	v587 = int32(0)
	goto L1
L5:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v42 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	v574 = v557
	goto L4
L7:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1464, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2128, 4)))
	v49 = v45 - v46 - int32(12)
	v50 = base.I32_div_u_s(v42, v49)
	v52 = v42 - v49*v50
	v57 = base.B2i32(base.Ui32(int32(base.Ui32(v45*int32(3))>>(uint(int32(2))%32))) <= base.Ui32(v52))
	v58 = v50 + v57
	if v58 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v555 = v32 + int32(4)
	if base.Ui32(v555) < base.Ui32(v20+v19<<(uint(int32(2))%32)) {
		v32 = v555
		goto L5
	} else {
		goto L110
	}
L10:
	;
	v59 = int32(1)
	v65 = F_allocate_dynamic(m, v25, v43+int32(base.Ui32(v58)>>(uint(int32(7))%32))+int32(2))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	v507 = v43
	goto L12
L12:
	;
	if base.Ui32(int32(base.Ui32(v45*int32(3))>>(uint(int32(2))%32))) <= base.Ui32(v52) {
		goto L102
	} else {
		goto L103
	}
L13:
	;
	return int32(0)
L14:
	;
	if v65 != 0 {
		v587 = v59
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v70 = v44 + int32(1824)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 484, 4)))
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	v78 = v71 + v72*int32(24)
	v79 = v58
	goto L16
L16:
	;
	v92 = int32(16383)
	if base.Ui32(v92) <= base.Ui32(v79) {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	v507 = v504
	goto L12
L18:
	;
	if v501 != 0 {
		v78 = v500
		v79 = v501
		goto L16
	} else {
		goto L101
	}
L19:
	;
	v95 = v92
	goto L21
L20:
	;
	v95 = v79
	goto L21
L21:
	;
	v96 = int32(0)
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 28, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 4)))
	v117 = base.I32_rem_u_s(v115, int32(6))
	v118 = v115 - v117
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 208, 4)))
	if base.Ui32(v119) <= base.Ui32(v118) {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	if v474 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L23:
	;
	v474 = int32(0)
	goto L22
L24:
	;
	goto L25
L25:
	;
	v122 = v119 + v113
	v123 = v114 + v113
	v124 = int32(128)
	if base.Ui32(v124) <= base.Ui32(v95) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v127 = v124
	goto L28
L27:
	;
	v127 = v95
	goto L28
L28:
	;
	goto L30
L30:
	;
	goto L31
L31:
	;
	v137 = v118 + v113
	v139 = v96
	v141 = int32(-1)
	v143 = v96
	v148 = v127
	v150 = int64(0)
	goto L32
L32:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 0, 4)))
	v154 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(4))), 0, 2))))
	if v151|v154 != 0 {
		goto L35
	} else {
		goto L36
	}
L33:
	;
	if v356 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L34:
	;
	v369 = v351 + int32(6)
	if base.Ui32(v369) < base.Ui32(v122) {
		v137 = v369
		v139 = v356
		v141 = v358
		v143 = v360
		v148 = v365
		v150 = v367
		goto L32
	} else {
		goto L67
	}
L35:
	;
	v351 = v137
	v356 = v139
	v358 = v141
	v360 = v143
	v365 = v148
	v367 = v150
	goto L34
L36:
	;
	goto L37
L37:
	;
	v161 = int32(0)
	goto L40
L38:
	;
	v278 = int32(0)
	if v137 == v113 {
		goto L53
	} else {
		goto L54
	}
L39:
	;
	v254 = base.I32_div_u_s(v122-v137, int32(6))
	v256 = v254 << (uint(int32(4)) % 32)
	if base.Ui32(v256) < base.Ui32(v141) {
		v261 = v122
		v263 = v256
		goto L38
	} else {
		goto L51
	}
L40:
	;
	v177 = v161 + v137
	v179 = v177 + int32(6)
	if base.Ui32(v123) <= base.Ui32(v179) {
		goto L39
	} else {
		goto L42
	}
L41:
	;
	v192 = v182 + v137
	v194 = base.I32_div_u_s(v182, int32(6))
	v196 = v194 << (uint(int32(4)) % 32)
	if base.Ui32(v141) <= base.Ui32(v196) {
		v351 = v192
		v356 = v139
		v358 = v141
		v360 = v143
		v365 = v148
		v367 = v150
		goto L34
	} else {
		goto L44
	}
L42:
	;
	v182 = v161 + int32(6)
	v183 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))))
	v186 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177+int32(10))), 0, 2))))
	v189 = v183 | v186<<(uint(int64(32))%64)
	if v189 == int64(0) {
		v161 = v182
		goto L40
	} else {
		goto L43
	}
L43:
	;
	goto L41
L44:
	;
	v198 = int32(0)
	if v183&int64(7) == int64(0) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v207 = v198
	v210 = v189
	goto L48
L46:
	;
	v235 = v198
	goto L47
L47:
	;
	v261 = v192
	v263 = v235 + v196
	goto L38
L48:
	;
	v224 = v207 + int32(1)
	if v210&int64(56) == int64(0) {
		v207 = v224
		v210 = int64(base.Ui64(v210) >> (uint(int64(3)) % 64))
		goto L48
	} else {
		goto L50
	}
L49:
	;
	v235 = v224
	goto L47
L50:
	;
	goto L49
L51:
	;
	v351 = v122
	v356 = v139
	v358 = v141
	v360 = v143
	v365 = v148
	v367 = v150
	goto L34
L52:
	;
	if base.Ui32(v329) < base.Ui32(v148) {
		v351 = v261
		v356 = v139
		v358 = v141
		v360 = v143
		v365 = v148
		v367 = v150
		goto L34
	} else {
		goto L62
	}
L53:
	;
	v329 = v263
	v337 = int64(0)
	v338 = v113
	v342 = v278
	goto L52
L54:
	;
	goto L55
L55:
	;
	v282 = v137 - int32(6)
	v283 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4))))
	v286 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137-int32(2))), 0, 2))))
	v289 = v283 | v286<<(uint(int64(32))%64)
	if base.Ui64(int64(8191)) < base.Ui64(v286) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v329 = v263
	v337 = v289
	v338 = v137
	v342 = v278
	goto L52
L57:
	;
	goto L58
L58:
	;
	v297 = int32(0)
	v300 = v289
	goto L59
L59:
	;
	v314 = v297 - int32(1)
	if v300&int64(30786325577728) == int64(0) {
		v297 = v314
		v300 = v300 << (uint(int64(3)) % 64)
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v329 = v263 - v314
	v337 = v289
	v338 = v282
	v342 = v314 + int32(16)
	goto L52
L61:
	;
	goto L60
L62:
	;
	if base.Ui32(v141) < base.Ui32(v329) {
		v351 = v261
		v356 = v139
		v358 = v141
		v360 = v143
		v365 = v148
		v367 = v150
		goto L34
	} else {
		goto L63
	}
L63:
	;
	if base.Ui32(v329) < base.Ui32(v95) {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v347 = v329
	goto L66
L65:
	;
	v347 = v95
	goto L66
L66:
	;
	v351 = v261
	v356 = v338
	v358 = v329
	v360 = v342
	v365 = v347
	v367 = v337
	goto L34
L67:
	;
	goto L33
L68:
	;
	v474 = int32(0)
	goto L22
L69:
	;
	goto L70
L70:
	;
	v374 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 8))) = int64(0)
	if base.Ui32(v358) < base.Ui32(v95) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v378 = v358
	goto L73
L72:
	;
	v378 = v95
	goto L73
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4))) = v378
	v380 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 20, 2))) = uint16(v380)
	v383 = int32(3)
	v386 = base.I32_div_u_s((v356-v113)<<(uint(v383)%32), v383)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8))) = v374 + base.I64_extend_i32_u(v386+v360) + int64(1)
	if v360 != 0 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v451 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 24, 1))) = uint8(v451)
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4)))
	v474 = v453
	goto L22
L75:
	;
	v395 = int32(16) - v360
	if base.Ui32(v378) < base.Ui32(v395) {
		goto L78
	} else {
		goto L79
	}
L76:
	;
	v421 = v378
	v423 = v356
	goto L77
L77:
	;
	v424 = int32(3)
	v425 = v421 * v424
	v427 = int32(base.Ui32(v425) >> (uint(v424) % 32))
	if v427 != 0 {
		goto L85
	} else {
		goto L86
	}
L78:
	;
	v397 = v378
	goto L80
L79:
	;
	v397 = v395
	goto L80
L80:
	;
	v398 = int32(3)
	v408 = (int64(-1)<<(uint(base.I64_extend_i32_u(v397*v398))%64)^int64(-1))<<(uint(base.I64_extend_i32_u(v360*v398))%64) | v367
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4))) = uint32(v408)
	v411 = int64(base.Ui64(v408) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 4, 2))) = uint16(v411)
	if base.Ui32(v378) <= base.Ui32(v395) {
		goto L74
	} else {
		goto L81
	}
L81:
	;
	v414 = v378 - v395
	if base.Ui32(v414) <= base.Ui32(v378) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v417 = v414
	goto L84
L83:
	;
	v417 = int32(0)
	goto L84
L84:
	;
	v421 = v417
	v423 = v356 + int32(6)
	goto L77
L85:
	;
	base.MemoryFill(m, v423, int32(255), v427)
	goto L87
L86:
	;
	goto L87
L87:
	;
	v430 = v427 + v423
	v432 = v425 & int32(7)
	if v432 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v433 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 1))))
	v434 = int32(-1)
	v438 = v433 | (v434<<(uint(v432)%32) ^ v434)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 0, 1))) = uint8(v438)
	v442 = v430 + int32(1)
	goto L90
L89:
	;
	v442 = v430
	goto L90
L90:
	;
	if base.Ui32(v442) <= base.Ui32(v123) {
		goto L74
	} else {
		goto L91
	}
L91:
	;
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 28, 4))) = v442 - v444
	goto L74
L92:
	;
	v477 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 1832, 8)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v479 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 208, 8)))
	if v479 == int64(-1) {
		goto L96
	} else {
		goto L97
	}
L93:
	;
	goto L94
L94:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = v492 + int32(1)
	v500 = v78 + int32(24)
	v501 = v79 - v474
	goto L18
L95:
	;
	v488 = F__ma_change_bitmap_page(m, l0, v70, v487)
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L13
	} else {
		goto L99
	}
L96:
	;
	v485 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 2048, 4))))
	v487 = v477 + v485
	goto L95
L97:
	;
	if v479 == v477 {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 208, 8))) = int64(-1)
	v487 = v479
	goto L95
L99:
	;
	if v488 == int32(0) {
		v500 = v78
		v501 = v79
		goto L18
	} else {
		goto L100
	}
L100:
	;
	v587 = v59
	goto L1
L101:
	;
	goto L17
L102:
	;
	v522 = int32(0)
	goto L104
L103:
	;
	v522 = v52
	goto L104
L104:
	;
	if v522 != 0 {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v523 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4))) = v507 + v523
	v527 = F_find_tail(m, l0, v522, v507)
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L13
	} else {
		goto L108
	}
L106:
	;
	v530 = v507
	goto L107
L107:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532+v43*int32(24))), 16, 4))) = v530 - v43
	goto L9
L108:
	;
	if v527 != 0 {
		v587 = v523
		goto L1
	} else {
		goto L109
	}
L109:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 4)))
	v530 = v529
	goto L107
L110:
	;
	goto L6
}
func F_allocate_full_pages(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v59 int64
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v95 int64
	_ = v95
	var v98 int64
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v116 int32
	_ = v116
	var v119 int64
	_ = v119
	var v133 int32
	_ = v133
	var v144 int32
	_ = v144
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v192 int64
	_ = v192
	var v195 int64
	_ = v195
	var v198 int64
	_ = v198
	var v206 int32
	_ = v206
	var v209 int64
	_ = v209
	var v223 int32
	_ = v223
	var v238 int32
	_ = v238
	var v246 int64
	_ = v246
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v276 int64
	_ = v276
	var v278 int32
	_ = v278
	var v284 int64
	_ = v284
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v318 int64
	_ = v318
	var v321 int64
	_ = v321
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v361 int32
	_ = v361
	var v363 int32
	_ = v363
	v5 = int32(0)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v25 = base.I32_rem_u_s(v23, int32(6))
	v26 = v23 - v25
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	if base.Ui32(v27) <= base.Ui32(v26) {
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
	v31 = v27 + v21
	v32 = v22 + v21
	v33 = int32(128)
	if base.Ui32(v33) <= base.Ui32(l1) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v36 = v33
	goto L6
L5:
	;
	v36 = l1
	goto L6
L6:
	;
	if l3 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v37 = l1
	goto L9
L8:
	;
	v37 = v36
	goto L9
L9:
	;
	v46 = v26 + v21
	v48 = v5
	v50 = int32(-1)
	v52 = v5
	v57 = v37
	v59 = int64(0)
	goto L10
L10:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(4))), 0, 2))))
	if v60|v63 != 0 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	if v265 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L12:
	;
	v278 = v260 + int32(6)
	if base.Ui32(v278) < base.Ui32(v31) {
		v46 = v278
		v48 = v265
		v50 = v267
		v52 = v269
		v57 = v274
		v59 = v276
		goto L10
	} else {
		goto L45
	}
L13:
	;
	v260 = v46
	v265 = v48
	v267 = v50
	v269 = v52
	v274 = v57
	v276 = v59
	goto L12
L14:
	;
	goto L15
L15:
	;
	v70 = int32(0)
	goto L18
L16:
	;
	v187 = int32(0)
	if v46 == v21 {
		goto L31
	} else {
		goto L32
	}
L17:
	;
	v163 = base.I32_div_u_s(v31-v46, int32(6))
	v165 = v163 << (uint(int32(4)) % 32)
	if base.Ui32(v165) < base.Ui32(v50) {
		v170 = v31
		v172 = v165
		goto L16
	} else {
		goto L29
	}
L18:
	;
	v86 = v70 + v46
	v88 = v86 + int32(6)
	if base.Ui32(v32) <= base.Ui32(v88) {
		goto L17
	} else {
		goto L20
	}
L19:
	;
	v101 = v91 + v46
	v103 = base.I32_div_u_s(v91, int32(6))
	v105 = v103 << (uint(int32(4)) % 32)
	if base.Ui32(v50) <= base.Ui32(v105) {
		v260 = v101
		v265 = v48
		v267 = v50
		v269 = v52
		v274 = v57
		v276 = v59
		goto L12
	} else {
		goto L22
	}
L20:
	;
	v91 = v70 + int32(6)
	v92 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))))
	v95 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86+int32(10))), 0, 2))))
	v98 = v92 | v95<<(uint(int64(32))%64)
	if v98 == int64(0) {
		v70 = v91
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v107 = int32(0)
	if v92&int64(7) == int64(0) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v116 = v107
	v119 = v98
	goto L26
L24:
	;
	v144 = v107
	goto L25
L25:
	;
	v170 = v101
	v172 = v144 + v105
	goto L16
L26:
	;
	v133 = v116 + int32(1)
	if v119&int64(56) == int64(0) {
		v116 = v133
		v119 = int64(base.Ui64(v119) >> (uint(int64(3)) % 64))
		goto L26
	} else {
		goto L28
	}
L27:
	;
	v144 = v133
	goto L25
L28:
	;
	goto L27
L29:
	;
	v260 = v31
	v265 = v48
	v267 = v50
	v269 = v52
	v274 = v57
	v276 = v59
	goto L12
L30:
	;
	if base.Ui32(v238) < base.Ui32(v57) {
		v260 = v170
		v265 = v48
		v267 = v50
		v269 = v52
		v274 = v57
		v276 = v59
		goto L12
	} else {
		goto L40
	}
L31:
	;
	v238 = v172
	v246 = int64(0)
	v247 = v21
	v251 = v187
	goto L30
L32:
	;
	goto L33
L33:
	;
	v191 = v46 - int32(6)
	v192 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))))
	v195 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46-int32(2))), 0, 2))))
	v198 = v192 | v195<<(uint(int64(32))%64)
	if base.Ui64(int64(8191)) < base.Ui64(v195) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v238 = v172
	v246 = v198
	v247 = v46
	v251 = v187
	goto L30
L35:
	;
	goto L36
L36:
	;
	v206 = int32(0)
	v209 = v198
	goto L37
L37:
	;
	v223 = v206 - int32(1)
	if v209&int64(30786325577728) == int64(0) {
		v206 = v223
		v209 = v209 << (uint(int64(3)) % 64)
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v238 = v172 - v223
	v246 = v198
	v247 = v191
	v251 = v223 + int32(16)
	goto L30
L39:
	;
	goto L38
L40:
	;
	if base.Ui32(v50) < base.Ui32(v238) {
		v260 = v170
		v265 = v48
		v267 = v50
		v269 = v52
		v274 = v57
		v276 = v59
		goto L12
	} else {
		goto L41
	}
L41:
	;
	if base.Ui32(v238) < base.Ui32(l1) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v256 = v238
	goto L44
L43:
	;
	v256 = l1
	goto L44
L44:
	;
	v260 = v170
	v265 = v247
	v267 = v238
	v269 = v251
	v274 = v256
	v276 = v246
	goto L12
L45:
	;
	goto L11
L46:
	;
	return int32(0)
L47:
	;
	goto L48
L48:
	;
	v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 8))) = int64(0)
	if base.Ui32(v267) < base.Ui32(l1) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v288 = v267
	goto L51
L50:
	;
	v288 = l1
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v288
	v290 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 2))) = uint16(v290)
	v293 = int32(3)
	v296 = base.I32_div_u_s((v265-v21)<<(uint(v293)%32), v293)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v284 + base.I64_extend_i32_u(v296+v269) + int64(1)
	if v269 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v361 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))) = uint8(v361)
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	return v363
L53:
	;
	v305 = int32(16) - v269
	if base.Ui32(v288) < base.Ui32(v305) {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v331 = v288
	v333 = v265
	goto L55
L55:
	;
	v334 = int32(3)
	v335 = v331 * v334
	v337 = int32(base.Ui32(v335) >> (uint(v334) % 32))
	if v337 != 0 {
		goto L63
	} else {
		goto L64
	}
L56:
	;
	v307 = v288
	goto L58
L57:
	;
	v307 = v305
	goto L58
L58:
	;
	v308 = int32(3)
	v318 = (int64(-1)<<(uint(base.I64_extend_i32_u(v307*v308))%64)^int64(-1))<<(uint(base.I64_extend_i32_u(v269*v308))%64) | v276
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 0, 4))) = uint32(v318)
	v321 = int64(base.Ui64(v318) >> (uint(int64(32)) % 64))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 4, 2))) = uint16(v321)
	if base.Ui32(v288) <= base.Ui32(v305) {
		goto L52
	} else {
		goto L59
	}
L59:
	;
	v324 = v288 - v305
	if base.Ui32(v324) <= base.Ui32(v288) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v327 = v324
	goto L62
L61:
	;
	v327 = int32(0)
	goto L62
L62:
	;
	v331 = v327
	v333 = v265 + int32(6)
	goto L55
L63:
	;
	base.MemoryFill(m, v333, int32(255), v337)
	goto L65
L64:
	;
	goto L65
L65:
	;
	v340 = v337 + v333
	v342 = v335 & int32(7)
	if v342 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
	v344 = int32(-1)
	v348 = v343 | (v344<<(uint(v342)%32) ^ v344)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))) = uint8(v348)
	v352 = v340 + int32(1)
	goto L68
L67:
	;
	v352 = v340
	goto L68
L68:
	;
	if base.Ui32(v352) <= base.Ui32(v32) {
		goto L52
	} else {
		goto L69
	}
L69:
	;
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v352 - v354
	goto L52
}
