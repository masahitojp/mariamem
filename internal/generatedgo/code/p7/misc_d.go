package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_DecodeAuthKeyId(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v57, v57__h uint64
	_, _ = v57, v57__h
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	v10 = m.G0
	v12 = v10 - int32(144)
	m.G0 = v12
	if l2 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(0)
	} else {
	}
	if l3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	} else {
	}
	if l4 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	} else {
	}
	if l5 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	} else {
	}
	if l6 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
	} else {
	}
	if l7 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = int32(0)
	} else {
	}
	v27 = v12 + int32(32)
	v28 = int32(0)
	base.MemoryFill(m, v27, v28, int32(112))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v28
	v38 = F_GetASN_Items(m, int32(15938656), v27, int32(4), int32(1), l0, v12, l1)
	mBase = m.M
	if l3 == v28 {
	} else {
		if l2 == int32(0) {
		} else {
			if v38 != 0 {
			} else {
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 68, 4)))
				if v43 == int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v43
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v47
				}
			}
		}
	}
	if v38 != 0 {
		v81 = v38
	} else {
		v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4)))
		if v50 == int32(0) {
			v81 = v38
		} else {
			v53 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4))) = v53
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v53
			v57, v57__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v12, v53, v57, v57__h)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = int64(0)
			v62 = int32(11)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 1))) = uint8(v62)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = int32(15938672)
			v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 100, 4)))
			v72 = F_GetASN_Items(m, int32(15938682), v12, int32(1), v53, v50, v12+int32(28), v71)
			mBase = m.M
			if l5 == v53 {
				v81 = v72
			} else {
				if l4 == int32(0) {
					v81 = v72
				} else {
					if v72 != 0 {
						v81 = v72
					} else {
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v77
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v79
						v81 = v72
					}
				}
			}
		}
	}
	if l7 == int32(0) {
	} else {
		if l6 == int32(0) {
		} else {
			if v81 != 0 {
			} else {
				v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 124, 4)))
				if v87 == int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v87
					v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v91
				}
			}
		}
	}
	m.G0 = v12 + int32(144)
	return v81
}
func F_DecodeECC_DSA_Sig_Ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(112)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v6
	base.MemoryFill(m, v10+int32(16), v6, int32(84))
	if l4 != 0 {
		v21 = int32(8)
	} else {
		v21 = int32(9)
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 1))) = uint8(v21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = l2
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 1))) = uint8(v21)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 4))) = l3
	v30 = int32(0)
	v33 = F_GetASN_Items(m, int32(15940024), v10+int32(16), int32(3), v30, l0, v10+int32(12), l1)
	mBase = m.M
	if v33 == v30 {
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
		if v36 == l1 {
			v79 = v6
		} else {
			if l2 != 0 {
				v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
				if v39 == int32(0) {
				} else {
					v43 = v39 << (uint(int32(2)) % 32)
					if v43 == int32(0) {
					} else {
						base.MemoryFill(m, l2+int32(8), int32(0), v43)
					}
				}
				v51 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v51)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v51
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v51)
			} else {
			}
			if l3 != 0 {
				v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
				if v59 == int32(0) {
				} else {
					v63 = v59 << (uint(int32(2)) % 32)
					if v63 == int32(0) {
					} else {
						base.MemoryFill(m, l3+int32(8), int32(0), v63)
					}
				}
				v71 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v71)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v71
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))) = uint8(v71)
			} else {
			}
			v79 = int32(-171)
		}
	} else {
		if l2 != 0 {
			v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
			if v39 == int32(0) {
			} else {
				v43 = v39 << (uint(int32(2)) % 32)
				if v43 == int32(0) {
				} else {
					base.MemoryFill(m, l2+int32(8), int32(0), v43)
				}
			}
			v51 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v51)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v51
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))) = uint8(v51)
		} else {
		}
		if l3 != 0 {
			v59 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))))
			if v59 == int32(0) {
			} else {
				v63 = v59 << (uint(int32(2)) % 32)
				if v63 == int32(0) {
				} else {
					base.MemoryFill(m, l3+int32(8), int32(0), v63)
				}
			}
			v71 = int32(0)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 2))) = uint16(v71)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v71
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 1))) = uint8(v71)
		} else {
		}
		v79 = int32(-171)
	}
	m.G0 = v10 + int32(112)
	return v79
}
func F_DecodePrivateKey(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v291 int32
	_ = v291
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354, v354__h uint64
	_, _ = v354, v354__h
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v367, v367__h uint64
	_, _ = v367, v367__h
	var v370 int32
	_ = v370
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v394 int32
	_ = v394
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v407 int32
	_ = v407
	var v414 int32
	_ = v414
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v447 int32
	_ = v447
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v520 int32
	_ = v520
	var v531 int32
	_ = v531
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v559 int32
	_ = v559
	var v562 int32
	_ = v562
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v586 int32
	_ = v586
	var v587 int32
	_ = v587
	var v590 int32
	_ = v590
	var v594 int32
	_ = v594
	var v599 int32
	_ = v599
	var v609 int32
	_ = v609
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(-317)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	if v14 == int32(0) {
		v609 = v13
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v609
L2:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	if v17 == int32(0) {
		v609 = v13
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 1))))
	if base.Ui32(int32(1)) < base.Ui32(v21) {
		v114 = int32(-173)
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v609 = int32(0)
	goto L1
L5:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v115 != 0 {
		goto L44
	} else {
		goto L45
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = int32(10)
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v26 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v609 = int32(-192)
	goto L1
L8:
	;
	goto L9
L9:
	;
	v29 = F_wolfSSL_Malloc(m, int32(16508))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v29
	if v29 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v609 = int32(-125)
	goto L1
L13:
	;
	goto L14
L14:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	if v29 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	if v79 != 0 {
		goto L22
	} else {
		goto L23
	}
L16:
	;
	v79 = int32(-173)
	goto L15
L17:
	;
	goto L18
L18:
	;
	v43 = int32(0)
	base.MemoryFill(m, v29, v43, int32(16508))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16480, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16488, 4))) = int32(-1)
	v50 = v29 + int32(2060)
	v55 = F_sp_init_multi(m, v29, v50, v43, v43, v43, v43)
	mBase = m.M
	if v55 != 0 {
		v74 = v55
		goto L19
	} else {
		goto L20
	}
L19:
	;
	v79 = v74
	goto L15
L20:
	;
	v56 = int32(0)
	v69 = F_sp_init_multi(m, v29+int32(4120), v29+int32(6180), v29+int32(8240), v29+int32(10300), v29+int32(12360), v29+int32(14420))
	mBase = m.M
	if v69 == v56 {
		v74 = v56
		goto L19
	} else {
		goto L21
	}
L21:
	;
	F_sp_clear(m, v29)
	mBase = m.M
	F_sp_clear(m, v50)
	mBase = m.M
	v74 = v69
	goto L19
L22:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v80 == int32(0) {
		v609 = v79
		goto L1
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v90 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v90
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	if v95 == v90 {
		goto L32
	} else {
		goto L33
	}
L25:
	;
	v83 = F_wc_FreeRsaKey(m, v80)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L10
	} else {
		goto L26
	}
L26:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v85 != 0 {
		goto L27
	} else {
		goto L28
	}
L27:
	;
	F_wolfSSL_Free(m, v85)
	mBase = m.M
	v87 = m.ExcPending
	if v87 != 0 {
		goto L10
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = int32(0)
	v609 = v79
	goto L1
L30:
	;
	goto L29
L31:
	;
	if v101 != 0 {
		v114 = v101
		goto L5
	} else {
		goto L35
	}
L32:
	;
	v101 = int32(-173)
	goto L31
L33:
	;
	goto L34
L34:
	;
	v100 = F__RsaPrivateKeyDecode(m, v92, v11+int32(12), v95, v96)
	mBase = m.M
	v101 = v100
	goto L31
L35:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v102 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	if v107 < int32(0) {
		v609 = v107
		goto L1
	} else {
		goto L40
	}
L37:
	;
	v107 = int32(-173)
	goto L36
L38:
	;
	goto L39
L39:
	;
	v106 = F_sp_unsigned_bin_size(m, v102)
	mBase = m.M
	v107 = v106
	goto L36
L40:
	;
	v110 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 842, 2))))
	if v107 < v110 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v609 = int32(-409)
	goto L1
L42:
	;
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v107
	goto L4
L44:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	switch v116 - int32(10) {
	case 0:
		goto L52
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		v179 = v115
		goto L48
	case 5:
		goto L50
	case 27:
		goto L51
	default:
		goto L53
	}
L45:
	;
	goto L46
L46:
	;
	switch v21 {
	case 0, 3:
		goto L80
	default:
		v483 = v114
		goto L79
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = int32(0)
	goto L46
L48:
	;
	F_wolfSSL_Free(m, v179)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L10
	} else {
		goto L78
	}
L49:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v176 == int32(0) {
		goto L47
	} else {
		goto L77
	}
L50:
	;
	if v115 != 0 {
		goto L74
	} else {
		goto L75
	}
L51:
	;
	if v115 != 0 {
		goto L70
	} else {
		goto L71
	}
L52:
	;
	v153 = F_wc_FreeRsaKey(m, v115)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L10
	} else {
		goto L68
	}
L53:
	;
	if v116 != int32(70) {
		v179 = v115
		goto L48
	} else {
		goto L54
	}
L54:
	;
	if v115 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	goto L49
L56:
	;
	v123 = base.AtomicFence(m)
	v125 = v115 & int32(3)
	if v125 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L57:
	;
	goto L58
L58:
	;
	goto L55
L59:
	;
	v149 = base.AtomicFence(m)
	goto L58
L60:
	;
	base.MemoryFill(m, v115, int32(0), int32(104))
	goto L59
L61:
	;
	goto L62
L62:
	;
	v132 = int32(4) - v125
	if v132 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	base.MemoryFill(m, v115, int32(0), v132)
	goto L65
L64:
	;
	goto L65
L65:
	;
	v135 = v115 + v132
	v136 = int32(0)
	base.MemoryFill(m, v135, v136, int32(100))
	if v125 == v136 {
		goto L59
	} else {
		goto L66
	}
L66:
	;
	if v125 == int32(0) {
		goto L59
	} else {
		goto L67
	}
L67:
	;
	base.MemoryFill(m, v135+int32(100), int32(0), v125)
	goto L59
L68:
	;
	goto L49
L69:
	;
	goto L49
L70:
	;
	F_sp_clear(m, v115+int32(24))
	mBase = m.M
	F_sp_clear(m, v115+int32(2084))
	mBase = m.M
	F_sp_clear(m, v115+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v115+int32(6208))
	mBase = m.M
	goto L72
L71:
	;
	goto L72
L72:
	;
	goto L69
L73:
	;
	goto L49
L74:
	;
	F_sp_clear(m, v115)
	mBase = m.M
	F_sp_clear(m, v115+int32(2060))
	mBase = m.M
	F_sp_clear(m, v115+int32(4120))
	mBase = m.M
	goto L76
L75:
	;
	goto L76
L76:
	;
	goto L73
L77:
	;
	v179 = v176
	goto L48
L78:
	;
	goto L47
L79:
	;
	switch v21 {
	case 0, 9:
		goto L184
	default:
		v609 = v483
		goto L1
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = int32(37)
	v190 = F_wolfSSL_Malloc(m, int32(8272))
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L10
	} else {
		goto L81
	}
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v190
	if v190 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v609 = int32(-125)
	goto L1
L83:
	;
	goto L84
L84:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	if v190 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	if v218 != 0 {
		goto L92
	} else {
		goto L93
	}
L86:
	;
	v218 = int32(-173)
	goto L85
L87:
	;
	goto L88
L88:
	;
	v201 = int32(0)
	base.MemoryFill(m, v190, v201, int32(8272))
	v214 = F_sp_init_multi(m, v190+int32(6208), v190+int32(24), v190+int32(2084), v190+int32(4144), v201, v201)
	mBase = m.M
	if v214 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v218 = int32(-125)
	goto L85
L90:
	;
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 20, 4))) = v196
	v218 = int32(0)
	goto L85
L92:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v219 == int32(0) {
		v609 = v218
		goto L1
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v240 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v240
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v244 = v11 + int32(12)
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v250 = m.G0
	v252 = v250 - int32(256)
	m.G0 = v252
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 15, 1))) = uint8(v240)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 4, 4))) = v240
	v273 = F_ToTraditionalInline_ex2(m, v242, v244, v246, v252+int32(8), v252+int32(4))
	mBase = m.M
	if v240 <= v273 {
		goto L105
	} else {
		goto L106
	}
L95:
	;
	if v219 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v235 != 0 {
		goto L100
	} else {
		goto L101
	}
L97:
	;
	F_sp_clear(m, v219+int32(24))
	mBase = m.M
	F_sp_clear(m, v219+int32(2084))
	mBase = m.M
	F_sp_clear(m, v219+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v219+int32(6208))
	mBase = m.M
	goto L99
L98:
	;
	goto L99
L99:
	;
	goto L96
L100:
	;
	F_wolfSSL_Free(m, v235)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L10
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = int32(0)
	v609 = v218
	goto L1
L103:
	;
	goto L102
L104:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v331 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L105:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 4, 4)))
	v277 = int32(0)
	v279 = F_wc_ecc_get_oid(m, v276, v277, v277)
	mBase = m.M
	v280 = v279
	goto L107
L106:
	;
	v280 = v240
	goto L107
L107:
	;
	if base.B2i32(v242 != v240)&base.B2i32(v244 != v240)&base.B2i32(v245 != v240)&base.B2i32(v246 != v240) == int32(0) {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	m.G0 = v252 + int32(256)
	goto L104
L109:
	;
	v331 = int32(-173)
	goto L108
L110:
	;
	goto L111
L111:
	;
	v285 = v252 + int32(16)
	base.MemoryFill(m, v285, int32(0), int32(224))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 144, 4))) = int32(3)
	v291 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 68, 1))) = uint8(v291)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 52, 4))) = v252 + int32(15)
	v301 = F_GetASN_Items(m, int32(15940048), v285, int32(8), v291, v242, v244, v246)
	mBase = m.M
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 15, 1))))
	if v303 != v291 {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 80, 4)))
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 84, 4)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 220, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 224, 4)))
	v330 = F_wc_ecc_import_private_key_ex(m, v326, v327, v328, v329, v245, v325)
	mBase = m.M
	v331 = v330
	goto L108
L113:
	;
	if v307 != 0 {
		v331 = v307
		goto L108
	} else {
		goto L127
	}
L114:
	;
	v306 = int32(-140)
	goto L116
L115:
	;
	v306 = v301
	goto L116
L116:
	;
	if v301 != 0 {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v307 = v301
	goto L119
L118:
	;
	v307 = v306
	goto L119
L119:
	;
	if v307 != 0 {
		goto L113
	} else {
		goto L120
	}
L120:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 125, 1))))
	if v308 == int32(0) {
		goto L113
	} else {
		goto L121
	}
L121:
	;
	v311 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 153, 1))))
	if v311 == int32(0) {
		goto L122
	} else {
		goto L123
	}
L122:
	;
	v331 = int32(-140)
	goto L108
L123:
	;
	goto L124
L124:
	;
	v315 = int32(-172)
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 148, 4)))
	v317 = int32(0)
	v320 = F_wc_ecc_get_oid(m, v316, v317, v252+int32(252))
	mBase = m.M
	if v320 < v317 {
		v331 = v315
		goto L108
	} else {
		goto L125
	}
L125:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v252)), 252, 4)))
	if v323 != 0 {
		v325 = v320
		goto L112
	} else {
		goto L126
	}
L126:
	;
	v331 = v315
	goto L108
L127:
	;
	v325 = v280
	goto L112
L128:
	;
	v339 = int32(0)
	if v336 == v339 {
		v347 = v339
		goto L132
	} else {
		goto L133
	}
L129:
	;
	goto L130
L130:
	;
	if v336 == int32(0) {
		v483 = v331
		goto L79
	} else {
		goto L151
	}
L131:
	;
	v348 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 2))))
	if v347 < v348 {
		goto L135
	} else {
		goto L136
	}
L132:
	;
	goto L131
L133:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 16, 4)))
	if v342 == int32(0) {
		v347 = v339
		goto L132
	} else {
		goto L134
	}
L134:
	;
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 4)))
	v347 = v345
	goto L132
L135:
	;
	v609 = int32(-410)
	goto L1
L136:
	;
	goto L137
L137:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v352 = int32(0)
	v354, v354__h = 0x0, 0x0
	v355 = m.G0
	v357 = v355 - int32(208)
	m.G0 = v357
	if v351 == v352 {
		v407 = v352
		goto L139
	} else {
		goto L140
	}
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v407
	goto L4
L139:
	;
	m.G0 = v357 + int32(208)
	goto L138
L140:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 16, 4)))
	if v361 == int32(0) {
		v407 = v352
		goto L139
	} else {
		goto L141
	}
L141:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 32, 8))) = int64(0)
	v367, v367__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v357, int32(16), v367, v367__h)
	v370 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 40, 4))) = v370
	base.Simd_p_v128_store(m, v357, v370, v354, v354__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 32, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 28, 4))) = v357 + int32(48)
	v380 = F_wc_ecc_curve_load(m, v361, v357, int32(8))
	mBase = m.M
	if v380 == v370 {
		goto L142
	} else {
		goto L143
	}
L142:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 16, 4)))
	v384 = F_sp_count_bits(m, v383)
	mBase = m.M
	F_wc_ecc_curve_free(m, v357)
	mBase = m.M
	v386 = v384
	goto L144
L143:
	;
	v386 = v380
	goto L144
L144:
	;
	v389 = int32(3)
	if v364<<(uint(v389)%32) < v386 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v394 = (v386 + int32(7)) >> (uint(v389) % 32)
	goto L147
L146:
	;
	v394 = v364
	goto L147
L147:
	;
	v397 = int32(7)
	if v386&v397 != 0 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v401 = v397
	goto L150
L149:
	;
	v401 = int32(9)
	goto L150
L150:
	;
	v402 = v394<<(uint(int32(1))%32) + v401
	v407 = v402 - base.B2i32(v402 < int32(130))
	goto L139
L151:
	;
	v414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	switch v414 - int32(10) {
	case 0:
		goto L157
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		v477 = v336
		goto L153
	case 5:
		goto L155
	case 27:
		goto L156
	default:
		goto L158
	}
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = int32(0)
	v483 = v331
	goto L79
L153:
	;
	F_wolfSSL_Free(m, v477)
	mBase = m.M
	v479 = m.ExcPending
	if v479 != 0 {
		goto L10
	} else {
		goto L183
	}
L154:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v474 == int32(0) {
		goto L152
	} else {
		goto L182
	}
L155:
	;
	if v336 != 0 {
		goto L179
	} else {
		goto L180
	}
L156:
	;
	if v336 != 0 {
		goto L175
	} else {
		goto L176
	}
L157:
	;
	v451 = F_wc_FreeRsaKey(m, v336)
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L10
	} else {
		goto L173
	}
L158:
	;
	if v414 != int32(70) {
		v477 = v336
		goto L153
	} else {
		goto L159
	}
L159:
	;
	if v336 != 0 {
		goto L161
	} else {
		goto L162
	}
L160:
	;
	goto L154
L161:
	;
	v421 = base.AtomicFence(m)
	v423 = v336 & int32(3)
	if v423 == int32(0) {
		goto L165
	} else {
		goto L166
	}
L162:
	;
	goto L163
L163:
	;
	goto L160
L164:
	;
	v447 = base.AtomicFence(m)
	goto L163
L165:
	;
	base.MemoryFill(m, v336, int32(0), int32(104))
	goto L164
L166:
	;
	goto L167
L167:
	;
	v430 = int32(4) - v423
	if v430 != 0 {
		goto L168
	} else {
		goto L169
	}
L168:
	;
	base.MemoryFill(m, v336, int32(0), v430)
	goto L170
L169:
	;
	goto L170
L170:
	;
	v433 = v336 + v430
	v434 = int32(0)
	base.MemoryFill(m, v433, v434, int32(100))
	if v423 == v434 {
		goto L164
	} else {
		goto L171
	}
L171:
	;
	if v423 == int32(0) {
		goto L164
	} else {
		goto L172
	}
L172:
	;
	base.MemoryFill(m, v433+int32(100), int32(0), v423)
	goto L164
L173:
	;
	goto L154
L174:
	;
	goto L154
L175:
	;
	F_sp_clear(m, v336+int32(24))
	mBase = m.M
	F_sp_clear(m, v336+int32(2084))
	mBase = m.M
	F_sp_clear(m, v336+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v336+int32(6208))
	mBase = m.M
	goto L177
L176:
	;
	goto L177
L177:
	;
	goto L174
L178:
	;
	goto L154
L179:
	;
	F_sp_clear(m, v336)
	mBase = m.M
	F_sp_clear(m, v336+int32(2060))
	mBase = m.M
	F_sp_clear(m, v336+int32(4120))
	mBase = m.M
	goto L181
L180:
	;
	goto L181
L181:
	;
	goto L178
L182:
	;
	v477 = v474
	goto L153
L183:
	;
	goto L152
L184:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = int32(70)
	v489 = F_wolfSSL_Malloc(m, int32(104))
	mBase = m.M
	v490 = m.ExcPending
	if v490 != 0 {
		goto L10
	} else {
		goto L185
	}
L185:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v489
	if v489 == int32(0) {
		goto L186
	} else {
		goto L187
	}
L186:
	;
	v609 = int32(-125)
	goto L1
L187:
	;
	goto L188
L188:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	if v489 == int32(0) {
		goto L190
	} else {
		goto L191
	}
L189:
	;
	v506 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v506
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v510 = v11 + int32(12)
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v516 = m.G0
	v518 = v516 - int32(144)
	m.G0 = v518
	v520 = int32(-173)
	if v508 == v506 {
		v594 = v520
		goto L194
	} else {
		goto L195
	}
L190:
	;
	goto L189
L191:
	;
	goto L192
L192:
	;
	base.MemoryFill(m, v489, int32(0), int32(100))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 100, 4))) = v495
	goto L189
L193:
	;
	if v594 != 0 {
		v609 = v594
		goto L1
	} else {
		goto L220
	}
L194:
	;
	m.G0 = v518 + int32(144)
	goto L193
L195:
	;
	if v510 == int32(0) {
		v594 = v520
		goto L194
	} else {
		goto L196
	}
L196:
	;
	if v511 == int32(0) {
		v594 = v520
		goto L194
	} else {
		goto L197
	}
L197:
	;
	if v512 == int32(0) {
		v594 = v520
		goto L194
	} else {
		goto L198
	}
L198:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 140, 4))) = int32(2140104148)
	v531 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 136, 4))) = v531
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 132, 4))) = v531
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 128, 4))) = v531
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 124, 4))) = v531
	v551 = F_DecodeAsymKey_Assign(m, v508, v510, v512, v531, v531, v518+int32(136), v518+int32(128), v518+int32(132), v518+int32(124), v518+int32(140))
	mBase = m.M
	if v551 != 0 {
		v594 = v551
		goto L194
	} else {
		goto L199
	}
L199:
	;
	v552 = int32(32)
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 128, 4)))
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 124, 4)))
	v559 = base.B2i32(base.Ui32(v553) < base.Ui32(int32(33))) & base.B2i32(base.Ui32(v556) < base.Ui32(int32(66)))
	if v559 == int32(0) {
		goto L202
	} else {
		goto L203
	}
L200:
	;
	if v571 != 0 {
		goto L214
	} else {
		goto L215
	}
L201:
	;
	if v571 == int32(0) {
		goto L200
	} else {
		goto L209
	}
L202:
	;
	v570 = v552
	v571 = v559
	goto L201
L203:
	;
	goto L204
L204:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 136, 4)))
	if v562 == int32(0) {
		v570 = v552
		v571 = v559
		goto L201
	} else {
		goto L205
	}
L205:
	;
	if v553 != 0 {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	base.MemoryCopy(m, v518+int32(80), v562, v553)
	goto L208
L207:
	;
	goto L208
L208:
	;
	v570 = v553
	v571 = int32(1)
	goto L201
L209:
	;
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 132, 4)))
	if v574 == int32(0) {
		goto L200
	} else {
		goto L210
	}
L210:
	;
	if v556 == int32(0) {
		goto L200
	} else {
		goto L211
	}
L211:
	;
	base.MemoryCopy(m, v518, v574, v556)
	goto L200
L212:
	;
	v590 = F_wc_ed25519_import_private_key(m, v518+int32(80), v570, v518, v587, v511)
	mBase = m.M
	v594 = v590
	goto L194
L213:
	;
	if v556 != 0 {
		v587 = v556
		goto L212
	} else {
		goto L219
	}
L214:
	;
	if v559 != 0 {
		goto L213
	} else {
		goto L217
	}
L215:
	;
	goto L216
L216:
	;
	if v559 != 0 {
		v587 = int32(65)
		goto L212
	} else {
		goto L218
	}
L217:
	;
	v594 = int32(-132)
	goto L194
L218:
	;
	v594 = int32(-132)
	goto L194
L219:
	;
	v586 = F_wc_ed25519_import_private_only(m, v518+int32(80), v570, v511)
	mBase = m.M
	v594 = v586
	goto L194
L220:
	;
	v599 = int32(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 844, 2))))
	if int32(32) < v599 {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	v609 = int32(-410)
	goto L1
L222:
	;
	goto L223
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(64)
	goto L4
}
func F_DecryptTls13(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v117 int32
	_ = v117
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151, v151__h uint64
	_, _ = v151, v151__h
	var v153, v153__h uint64
	_, _ = v153, v153__h
	var v154, v154__h uint64
	_, _ = v154, v154__h
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v171 int64
	_ = v171
	var v172 int64
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283, v283__h uint64
	_, _ = v283, v283__h
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v300 int64
	_ = v300
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v319 int32
	_ = v319
	var v322 int64
	_ = v322
	var v323 int32
	_ = v323
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v345 int32
	_ = v345
	var v349 int32
	_ = v349
	var v355 int32
	_ = v355
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	var v368, v368__h uint64
	_, _ = v368, v368__h
	var v371 int32
	_ = v371
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v425 int32
	_ = v425
	var v426 int64
	_ = v426
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v441 int64
	_ = v441
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v468, v468__h uint64
	_, _ = v468, v468__h
	var v471, v471__h uint64
	_, _ = v471, v471__h
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v539 int32
	_ = v539
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v554 int32
	_ = v554
	var v563 int32
	_ = v563
	v15, v15__h = 0x0, 0x0
	v18 = m.G0
	v20 = v18 - int32(48)
	m.G0 = v20
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
	if base.Ui32(l3) < base.Ui32(v22) {
		v563 = int32(-173)
		m.G0 = v20 + int32(48)
		return v563
	} else {
		v25 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 1))) = uint8(v25)
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
		if v27 != 0 {
			v35 = v27
			v36 = int32(12)
			v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
			if base.Ui32(v37) <= base.Ui32(v36) {
				v40 = v36
			} else {
				v40 = v37
			}
			v42 = v40 - int32(8)
			v43 = v35 + v42
			v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
			if v45&int32(64) != 0 {
				v57 = int32(0)
				v58 = int32(0)
			} else {
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
				v50 = v48 + int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v50
				v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4)))
				if v50 != 0 {
					v57 = v48
					v58 = v52
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v52 + int32(1)
					v57 = int32(-1)
					v58 = v52
				}
			}
			v61 = l0 + int32(760)
			v62 = int32(16)
			v65 = int32(-16711936)
			v67 = int32(8)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = int32(base.Ui32((v57^base.I32_rotr(v57, v62))&v65)>>(uint(v67)%32)) ^ base.I32_rotr(v57, v67)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = int32(base.Ui32((v58^base.I32_rotr(v58, v62))&v65)>>(uint(v67)%32)) ^ base.I32_rotr(v58, v67)
			if v42 != 0 {
				base.MemoryCopy(m, v35, v61, v42)
			} else {
			}
			v85 = v42 + v61
			if (v85|v43)&int32(3) == int32(0) {
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v91 ^ v92
				v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v95 ^ v96
			} else {
				if (v43^v85)&int32(3) == int32(0) {
					v106 = v61 + v40
					v108 = v85 + int32(4)
					if base.Ui32(v108) < base.Ui32(v106) {
						v110 = v106
					} else {
						v110 = v108
					}
					v111 = v85 ^ int32(-1) + v110
					if base.Ui32(v111) < base.Ui32(int32(76)) {
						v215 = v85
						v216 = v43
						v232 = v215
						v233 = v216
						for {
							v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
							v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = v242 ^ v243
							v246 = int32(4)
							v249 = v232 + v246
							if base.Ui32(v249) < base.Ui32(v106) {
								v232 = v249
								v233 = v233 + v246
								continue
							} else {
								break
							}
							break
						}
					} else {
						v117 = v111&int32(-4) + int32(4)
						if base.B2i32(base.Ui32(v43) < base.Ui32(v85+v117))&base.B2i32(base.Ui32(v85) < base.Ui32(v43+v117)) != 0 {
							v215 = v85
							v216 = v43
							v232 = v215
							v233 = v216
							for {
								v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
								v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = v242 ^ v243
								v246 = int32(4)
								v249 = v232 + v246
								if base.Ui32(v249) < base.Ui32(v106) {
									v232 = v249
									v233 = v233 + v246
									continue
								} else {
									break
								}
								break
							}
						} else {
							v123 = int32(2)
							v126 = int32(base.Ui32(v111)>>(uint(v123)%32)) + int32(1)
							v128 = v126 & int32(2147483644)
							v130 = v128 << (uint(v123) % 32)
							v139 = v43
							v142 = v85
							v144 = v128
							for {
								v150 = int32(0)
								v151, v151__h, v153, v153__h, v154, v154__h = base.Simd_p_fx873(m, v139, v150, v142)
								v157 = int32(16)
								v162 = v144 - int32(4)
								if v162 != 0 {
									v139 = v139 + v157
									v142 = v142 + v157
									v144 = v162
									continue
								} else {
									break
								}
								break
							}
							if v128 == v126 {
							} else {
								v215 = v85 + v130
								v216 = v43 + v130
								v232 = v215
								v233 = v216
								for {
									v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
									v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = v242 ^ v243
									v246 = int32(4)
									v249 = v232 + v246
									if base.Ui32(v249) < base.Ui32(v106) {
										v232 = v249
										v233 = v233 + v246
										continue
									} else {
										break
									}
									break
								}
							}
						}
					}
				} else {
					if base.B2i32(base.Ui32(v85) < base.Ui32(v35+v40))&base.B2i32(base.Ui32(v43) < base.Ui32(v61+v40)) == int32(0) {
						v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8)))
						v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8))) = v171 ^ v172
					} else {
						v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
						v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
						v177 = v175 ^ v176
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v177)
						v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1, 1))))
						v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 1, 1))))
						v181 = v179 ^ v180
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1, 1))) = uint8(v181)
						v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2, 1))))
						v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 2, 1))))
						v185 = v183 ^ v184
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2, 1))) = uint8(v185)
						v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 3, 1))))
						v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 3, 1))))
						v189 = v187 ^ v188
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 3, 1))) = uint8(v189)
						v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 1))))
						v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 1))))
						v193 = v191 ^ v192
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 1))) = uint8(v193)
						v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 5, 1))))
						v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 5, 1))))
						v197 = v195 ^ v196
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 5, 1))) = uint8(v197)
						v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 6, 1))))
						v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 6, 1))))
						v201 = v199 ^ v200
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 6, 1))) = uint8(v201)
						v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 7, 1))))
						v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 7, 1))))
						v205 = v203 ^ v204
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 7, 1))) = uint8(v205)
					}
				}
			}
			v268 = l3 - v22
			v269 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 1))) = uint8(v269)
			v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
			switch v272 - int32(7) {
			case 0:
				v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
				v277 = v268 & int32(65535)
				v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
				v281 = F_wc_AesGcmDecrypt(m, v275, l1, l2, v277, v278, int32(12), l2+v277, v22, l4, l5)
				mBase = m.M
				v478 = v281
				v479 = int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 1))) = uint8(v479)
				v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
				v482 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
				v483 = base.AtomicFence(m)
				if v481&int32(3) == int32(0) {
					v533 = v481
					v534 = v482
					if base.Ui32(int32(4)) <= base.Ui32(v534) {
						v539 = v534 & int32(-4)
						if v539 != 0 {
							base.MemoryFill(m, v533, int32(0), v539)
						} else {
						}
						v546 = v539 + v533
						v547 = v534 & int32(3)
					} else {
						v546 = v533
						v547 = v534
					}
					if v547 == int32(0) {
					} else {
						if v547 == int32(0) {
						} else {
							base.MemoryFill(m, v546, int32(0), v547)
						}
					}
					v554 = base.AtomicFence(m)
					v563 = v478
				} else {
					if v482 == int32(0) {
						v563 = v478
					} else {
						v490 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 1))) = uint8(v490)
						v492 = int32(1)
						v493 = v482 - v492
						v495 = v481 + v492
						if v495&int32(3) == v490 {
							v533 = v495
							v534 = v493
							if base.Ui32(int32(4)) <= base.Ui32(v534) {
								v539 = v534 & int32(-4)
								if v539 != 0 {
									base.MemoryFill(m, v533, int32(0), v539)
								} else {
								}
								v546 = v539 + v533
								v547 = v534 & int32(3)
							} else {
								v546 = v533
								v547 = v534
							}
							if v547 == int32(0) {
							} else {
								if v547 == int32(0) {
								} else {
									base.MemoryFill(m, v546, int32(0), v547)
								}
							}
							v554 = base.AtomicFence(m)
							v563 = v478
						} else {
							if v493 == int32(0) {
								v563 = v478
							} else {
								v502 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 1, 1))) = uint8(v502)
								v504 = int32(2)
								v505 = v482 - v504
								v507 = v481 + v504
								if v507&int32(3) == v502 {
									v533 = v507
									v534 = v505
									if base.Ui32(int32(4)) <= base.Ui32(v534) {
										v539 = v534 & int32(-4)
										if v539 != 0 {
											base.MemoryFill(m, v533, int32(0), v539)
										} else {
										}
										v546 = v539 + v533
										v547 = v534 & int32(3)
									} else {
										v546 = v533
										v547 = v534
									}
									if v547 == int32(0) {
									} else {
										if v547 == int32(0) {
										} else {
											base.MemoryFill(m, v546, int32(0), v547)
										}
									}
									v554 = base.AtomicFence(m)
									v563 = v478
								} else {
									if v505 == int32(0) {
										v563 = v478
									} else {
										v514 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 2, 1))) = uint8(v514)
										v516 = int32(3)
										v517 = v482 - v516
										v519 = v481 + v516
										if v519&v516 == v514 {
											v533 = v519
											v534 = v517
											if base.Ui32(int32(4)) <= base.Ui32(v534) {
												v539 = v534 & int32(-4)
												if v539 != 0 {
													base.MemoryFill(m, v533, int32(0), v539)
												} else {
												}
												v546 = v539 + v533
												v547 = v534 & int32(3)
											} else {
												v546 = v533
												v547 = v534
											}
											if v547 == int32(0) {
											} else {
												if v547 == int32(0) {
												} else {
													base.MemoryFill(m, v546, int32(0), v547)
												}
											}
											v554 = base.AtomicFence(m)
											v563 = v478
										} else {
											if v517 == int32(0) {
												v563 = v478
											} else {
												v526 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 3, 1))) = uint8(v526)
												v528 = int32(4)
												v533 = v481 + v528
												v534 = v482 - v528
												if base.Ui32(int32(4)) <= base.Ui32(v534) {
													v539 = v534 & int32(-4)
													if v539 != 0 {
														base.MemoryFill(m, v533, int32(0), v539)
													} else {
													}
													v546 = v539 + v533
													v547 = v534 & int32(3)
												} else {
													v546 = v533
													v547 = v534
												}
												if v547 == int32(0) {
												} else {
													if v547 == int32(0) {
													} else {
														base.MemoryFill(m, v546, int32(0), v547)
													}
												}
												v554 = base.AtomicFence(m)
												v563 = v478
											}
										}
									}
								}
							}
						}
					}
				}
			default:
				v563 = int32(-312)
			case 2:
				v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
				v283, v283__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v20, int32(16), v283, v283__h)
				v286 = int32(0)
				base.Simd_p_v128_store(m, v20, v286, v15, v15__h)
				v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
				v292 = int32(-173)
				if v288 == v286 {
					v305 = v292
				} else {
					if v282 == int32(0) {
						v305 = v292
					} else {
						v297 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 64, 4))) = v297
						v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 8)))
						v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 60, 4))) = v301
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 52, 8))) = v300
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 48, 4))) = v286
						v305 = v297
					}
				}
				if v305 != 0 {
					v478 = v305
				} else {
					v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
					v309 = F_wc_Chacha_Process(m, v307, v20, v20, int32(32))
					mBase = m.M
					if v309 != 0 {
						v478 = v309
					} else {
						v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
						v314 = int32(-173)
						if v310 == int32(0) {
							v327 = v314
						} else {
							if v282 == int32(0) {
								v327 = v314
							} else {
								v319 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 64, 4))) = v319
								v322 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 8)))
								v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 60, 4))) = v323
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 52, 8))) = v322
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 48, 4))) = int32(1)
								v327 = v319
							}
						}
						if v327 != 0 {
							v329 = base.AtomicFence(m)
							base.Simd_p_v128_store(m, v20, int32(16), v15, v15__h)
							base.Simd_p_v128_store(m, v20, int32(0), v15, v15__h)
							v334 = base.AtomicFence(m)
							v478 = v327
						} else {
							v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
							v338 = int32(-173)
							if v20 == int32(0) {
								v393 = v338
							} else {
								if v335 == int32(0) {
									v393 = v338
								} else {
									v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = v345 & int32(67108863)
									v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 4))) = int32(base.Ui32(v349)>>(uint(int32(2))%32)) & int32(67108611)
									v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 6, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 8, 4))) = int32(base.Ui32(v355)>>(uint(int32(4))%32)) & int32(67092735)
									v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 9, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 12, 4))) = int32(base.Ui32(v361)>>(uint(int32(6))%32)) & int32(66076671)
									v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
									v368, v368__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v335, int32(20), v368, v368__h)
									v371 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 36, 4))) = v371
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 16, 4))) = int32(base.Ui32(v367)>>(uint(int32(8))%32)) & int32(1048575)
									v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 40, 4))) = v379
									v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 44, 4))) = v381
									v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 48, 4))) = v383
									v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 76, 1))) = uint8(v371)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 56, 4))) = v371
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 52, 4))) = v385
									v393 = v371
								}
							}
							v394 = base.AtomicFence(m)
							base.Simd_p_v128_store(m, v20, int32(16), v15, v15__h)
							base.Simd_p_v128_store(m, v20, int32(0), v15, v15__h)
							v399 = base.AtomicFence(m)
							if v393 != 0 {
								v478 = v393
							} else {
								v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
								v402 = v268 & int32(65535)
								v404 = v20 + int32(32)
								v408 = m.G0
								v410 = v408 - int32(16)
								m.G0 = v410
								v412 = int32(-173)
								if v400 == int32(0) {
									v462 = v412
								} else {
									if l2 == int32(0) {
										v462 = v412
									} else {
										if v404 == int32(0) {
											v462 = v412
										} else {
											if l5 == int32(0) {
												v438 = F_wc_Poly1305Update(m, v400, l2, v402)
												mBase = m.M
												if v438 != 0 {
													v462 = v438
												} else {
													if v402 == int32(0) {
														v453 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
														v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
														mBase = m.M
														if v460 != 0 {
															v462 = v460
														} else {
															v461 = F_wc_Poly1305Final(m, v400, v404)
															mBase = m.M
															v462 = v461
														}
													} else {
														v441 = int64(0)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 7, 8))) = v441
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 8))) = v441
														v445 = int32(0)
														v448 = (v445 - v402) & int32(15)
														if v448 == v445 {
															v453 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
															v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
															mBase = m.M
															if v460 != 0 {
																v462 = v460
															} else {
																v461 = F_wc_Poly1305Final(m, v400, v404)
																mBase = m.M
																v462 = v461
															}
														} else {
															v451 = F_wc_Poly1305Update(m, v400, v410, v448)
															mBase = m.M
															if v451 != 0 {
																v462 = v451
															} else {
																v453 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
																v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
																mBase = m.M
																if v460 != 0 {
																	v462 = v460
																} else {
																	v461 = F_wc_Poly1305Final(m, v400, v404)
																	mBase = m.M
																	v462 = v461
																}
															}
														}
													}
												}
											} else {
												if l4 == int32(0) {
													v462 = v412
												} else {
													v425 = F_wc_Poly1305Update(m, v400, l4, l5)
													mBase = m.M
													if v425 != 0 {
														v462 = v425
													} else {
														v426 = int64(0)
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 7, 8))) = v426
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 8))) = v426
														v430 = int32(0)
														v433 = (v430 - l5) & int32(15)
														if v433 == v430 {
															v438 = F_wc_Poly1305Update(m, v400, l2, v402)
															mBase = m.M
															if v438 != 0 {
																v462 = v438
															} else {
																if v402 == int32(0) {
																	v453 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
																	v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
																	mBase = m.M
																	if v460 != 0 {
																		v462 = v460
																	} else {
																		v461 = F_wc_Poly1305Final(m, v400, v404)
																		mBase = m.M
																		v462 = v461
																	}
																} else {
																	v441 = int64(0)
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 7, 8))) = v441
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 8))) = v441
																	v445 = int32(0)
																	v448 = (v445 - v402) & int32(15)
																	if v448 == v445 {
																		v453 = int32(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
																		v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
																		mBase = m.M
																		if v460 != 0 {
																			v462 = v460
																		} else {
																			v461 = F_wc_Poly1305Final(m, v400, v404)
																			mBase = m.M
																			v462 = v461
																		}
																	} else {
																		v451 = F_wc_Poly1305Update(m, v400, v410, v448)
																		mBase = m.M
																		if v451 != 0 {
																			v462 = v451
																		} else {
																			v453 = int32(0)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
																			v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
																			mBase = m.M
																			if v460 != 0 {
																				v462 = v460
																			} else {
																				v461 = F_wc_Poly1305Final(m, v400, v404)
																				mBase = m.M
																				v462 = v461
																			}
																		}
																	}
																}
															}
														} else {
															v436 = F_wc_Poly1305Update(m, v400, v410, v433)
															mBase = m.M
															if v436 != 0 {
																v462 = v436
															} else {
																v438 = F_wc_Poly1305Update(m, v400, l2, v402)
																mBase = m.M
																if v438 != 0 {
																	v462 = v438
																} else {
																	if v402 == int32(0) {
																		v453 = int32(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
																		v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
																		mBase = m.M
																		if v460 != 0 {
																			v462 = v460
																		} else {
																			v461 = F_wc_Poly1305Final(m, v400, v404)
																			mBase = m.M
																			v462 = v461
																		}
																	} else {
																		v441 = int64(0)
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 7, 8))) = v441
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 8))) = v441
																		v445 = int32(0)
																		v448 = (v445 - v402) & int32(15)
																		if v448 == v445 {
																			v453 = int32(0)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
																			v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
																			mBase = m.M
																			if v460 != 0 {
																				v462 = v460
																			} else {
																				v461 = F_wc_Poly1305Final(m, v400, v404)
																				mBase = m.M
																				v462 = v461
																			}
																		} else {
																			v451 = F_wc_Poly1305Update(m, v400, v410, v448)
																			mBase = m.M
																			if v451 != 0 {
																				v462 = v451
																			} else {
																				v453 = int32(0)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
																				v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
																				mBase = m.M
																				if v460 != 0 {
																					v462 = v460
																				} else {
																					v461 = F_wc_Poly1305Final(m, v400, v404)
																					mBase = m.M
																					v462 = v461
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
								m.G0 = v410 + int32(16)
								if v462 != 0 {
									v478 = v462
								} else {
									v468, v468__h = base.Simd_p_v128_load(m, v20, int32(32))
									v471, v471__h = base.Simd_p_fx874(m, l2, v402)
									__sv1, __sv1__h = base.Simd_p_i8x16_ne(v468, v468__h, v471, v471__h)
									if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
										v478 = int32(-305)
									} else {
										v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
										v475 = F_wc_Chacha_Process(m, v474, l1, l2, v402)
										mBase = m.M
										v478 = v475
									}
								}
							}
						}
					}
				}
				v479 = int32(2)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 1))) = uint8(v479)
				v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
				v482 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
				v483 = base.AtomicFence(m)
				if v481&int32(3) == int32(0) {
					v533 = v481
					v534 = v482
					if base.Ui32(int32(4)) <= base.Ui32(v534) {
						v539 = v534 & int32(-4)
						if v539 != 0 {
							base.MemoryFill(m, v533, int32(0), v539)
						} else {
						}
						v546 = v539 + v533
						v547 = v534 & int32(3)
					} else {
						v546 = v533
						v547 = v534
					}
					if v547 == int32(0) {
					} else {
						if v547 == int32(0) {
						} else {
							base.MemoryFill(m, v546, int32(0), v547)
						}
					}
					v554 = base.AtomicFence(m)
					v563 = v478
				} else {
					if v482 == int32(0) {
						v563 = v478
					} else {
						v490 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 1))) = uint8(v490)
						v492 = int32(1)
						v493 = v482 - v492
						v495 = v481 + v492
						if v495&int32(3) == v490 {
							v533 = v495
							v534 = v493
							if base.Ui32(int32(4)) <= base.Ui32(v534) {
								v539 = v534 & int32(-4)
								if v539 != 0 {
									base.MemoryFill(m, v533, int32(0), v539)
								} else {
								}
								v546 = v539 + v533
								v547 = v534 & int32(3)
							} else {
								v546 = v533
								v547 = v534
							}
							if v547 == int32(0) {
							} else {
								if v547 == int32(0) {
								} else {
									base.MemoryFill(m, v546, int32(0), v547)
								}
							}
							v554 = base.AtomicFence(m)
							v563 = v478
						} else {
							if v493 == int32(0) {
								v563 = v478
							} else {
								v502 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 1, 1))) = uint8(v502)
								v504 = int32(2)
								v505 = v482 - v504
								v507 = v481 + v504
								if v507&int32(3) == v502 {
									v533 = v507
									v534 = v505
									if base.Ui32(int32(4)) <= base.Ui32(v534) {
										v539 = v534 & int32(-4)
										if v539 != 0 {
											base.MemoryFill(m, v533, int32(0), v539)
										} else {
										}
										v546 = v539 + v533
										v547 = v534 & int32(3)
									} else {
										v546 = v533
										v547 = v534
									}
									if v547 == int32(0) {
									} else {
										if v547 == int32(0) {
										} else {
											base.MemoryFill(m, v546, int32(0), v547)
										}
									}
									v554 = base.AtomicFence(m)
									v563 = v478
								} else {
									if v505 == int32(0) {
										v563 = v478
									} else {
										v514 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 2, 1))) = uint8(v514)
										v516 = int32(3)
										v517 = v482 - v516
										v519 = v481 + v516
										if v519&v516 == v514 {
											v533 = v519
											v534 = v517
											if base.Ui32(int32(4)) <= base.Ui32(v534) {
												v539 = v534 & int32(-4)
												if v539 != 0 {
													base.MemoryFill(m, v533, int32(0), v539)
												} else {
												}
												v546 = v539 + v533
												v547 = v534 & int32(3)
											} else {
												v546 = v533
												v547 = v534
											}
											if v547 == int32(0) {
											} else {
												if v547 == int32(0) {
												} else {
													base.MemoryFill(m, v546, int32(0), v547)
												}
											}
											v554 = base.AtomicFence(m)
											v563 = v478
										} else {
											if v517 == int32(0) {
												v563 = v478
											} else {
												v526 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 3, 1))) = uint8(v526)
												v528 = int32(4)
												v533 = v481 + v528
												v534 = v482 - v528
												if base.Ui32(int32(4)) <= base.Ui32(v534) {
													v539 = v534 & int32(-4)
													if v539 != 0 {
														base.MemoryFill(m, v533, int32(0), v539)
													} else {
													}
													v546 = v539 + v533
													v547 = v534 & int32(3)
												} else {
													v546 = v533
													v547 = v534
												}
												if v547 == int32(0) {
												} else {
													if v547 == int32(0) {
													} else {
														base.MemoryFill(m, v546, int32(0), v547)
													}
												}
												v554 = base.AtomicFence(m)
												v563 = v478
											}
										}
									}
								}
							}
						}
					}
				}
			}
			m.G0 = v20 + int32(48)
			return v563
		} else {
			v29 = F_wolfSSL_Malloc(m, int32(12))
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))) = v29
				if v29 != 0 {
					v35 = v29
					v36 = int32(12)
					v37 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
					if base.Ui32(v37) <= base.Ui32(v36) {
						v40 = v36
					} else {
						v40 = v37
					}
					v42 = v40 - int32(8)
					v43 = v35 + v42
					v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
					if v45&int32(64) != 0 {
						v57 = int32(0)
						v58 = int32(0)
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
						v50 = v48 + int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4))) = v50
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4)))
						if v50 != 0 {
							v57 = v48
							v58 = v52
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 772, 4))) = v52 + int32(1)
							v57 = int32(-1)
							v58 = v52
						}
					}
					v61 = l0 + int32(760)
					v62 = int32(16)
					v65 = int32(-16711936)
					v67 = int32(8)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = int32(base.Ui32((v57^base.I32_rotr(v57, v62))&v65)>>(uint(v67)%32)) ^ base.I32_rotr(v57, v67)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = int32(base.Ui32((v58^base.I32_rotr(v58, v62))&v65)>>(uint(v67)%32)) ^ base.I32_rotr(v58, v67)
					if v42 != 0 {
						base.MemoryCopy(m, v35, v61, v42)
					} else {
					}
					v85 = v42 + v61
					if (v85|v43)&int32(3) == int32(0) {
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v91 ^ v92
						v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
						v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v95 ^ v96
					} else {
						if (v43^v85)&int32(3) == int32(0) {
							v106 = v61 + v40
							v108 = v85 + int32(4)
							if base.Ui32(v108) < base.Ui32(v106) {
								v110 = v106
							} else {
								v110 = v108
							}
							v111 = v85 ^ int32(-1) + v110
							if base.Ui32(v111) < base.Ui32(int32(76)) {
								v215 = v85
								v216 = v43
								v232 = v215
								v233 = v216
								for {
									v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
									v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = v242 ^ v243
									v246 = int32(4)
									v249 = v232 + v246
									if base.Ui32(v249) < base.Ui32(v106) {
										v232 = v249
										v233 = v233 + v246
										continue
									} else {
										break
									}
									break
								}
							} else {
								v117 = v111&int32(-4) + int32(4)
								if base.B2i32(base.Ui32(v43) < base.Ui32(v85+v117))&base.B2i32(base.Ui32(v85) < base.Ui32(v43+v117)) != 0 {
									v215 = v85
									v216 = v43
									v232 = v215
									v233 = v216
									for {
										v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
										v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = v242 ^ v243
										v246 = int32(4)
										v249 = v232 + v246
										if base.Ui32(v249) < base.Ui32(v106) {
											v232 = v249
											v233 = v233 + v246
											continue
										} else {
											break
										}
										break
									}
								} else {
									v123 = int32(2)
									v126 = int32(base.Ui32(v111)>>(uint(v123)%32)) + int32(1)
									v128 = v126 & int32(2147483644)
									v130 = v128 << (uint(v123) % 32)
									v139 = v43
									v142 = v85
									v144 = v128
									for {
										v150 = int32(0)
										v151, v151__h, v153, v153__h, v154, v154__h = base.Simd_p_fx873(m, v139, v150, v142)
										v157 = int32(16)
										v162 = v144 - int32(4)
										if v162 != 0 {
											v139 = v139 + v157
											v142 = v142 + v157
											v144 = v162
											continue
										} else {
											break
										}
										break
									}
									if v128 == v126 {
									} else {
										v215 = v85 + v130
										v216 = v43 + v130
										v232 = v215
										v233 = v216
										for {
											v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
											v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4))) = v242 ^ v243
											v246 = int32(4)
											v249 = v232 + v246
											if base.Ui32(v249) < base.Ui32(v106) {
												v232 = v249
												v233 = v233 + v246
												continue
											} else {
												break
											}
											break
										}
									}
								}
							}
						} else {
							if base.B2i32(base.Ui32(v85) < base.Ui32(v35+v40))&base.B2i32(base.Ui32(v43) < base.Ui32(v61+v40)) == int32(0) {
								v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8)))
								v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8))) = v171 ^ v172
							} else {
								v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
								v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 1))))
								v177 = v175 ^ v176
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))) = uint8(v177)
								v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1, 1))))
								v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 1, 1))))
								v181 = v179 ^ v180
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 1, 1))) = uint8(v181)
								v183 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2, 1))))
								v184 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 2, 1))))
								v185 = v183 ^ v184
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 2, 1))) = uint8(v185)
								v187 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 3, 1))))
								v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 3, 1))))
								v189 = v187 ^ v188
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 3, 1))) = uint8(v189)
								v191 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 1))))
								v192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4, 1))))
								v193 = v191 ^ v192
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 1))) = uint8(v193)
								v195 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 5, 1))))
								v196 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 5, 1))))
								v197 = v195 ^ v196
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 5, 1))) = uint8(v197)
								v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 6, 1))))
								v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 6, 1))))
								v201 = v199 ^ v200
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 6, 1))) = uint8(v201)
								v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 7, 1))))
								v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 7, 1))))
								v205 = v203 ^ v204
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 7, 1))) = uint8(v205)
							}
						}
					}
					v268 = l3 - v22
					v269 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 1))) = uint8(v269)
					v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
					switch v272 - int32(7) {
					case 0:
						v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
						v277 = v268 & int32(65535)
						v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
						v281 = F_wc_AesGcmDecrypt(m, v275, l1, l2, v277, v278, int32(12), l2+v277, v22, l4, l5)
						mBase = m.M
						v478 = v281
						v479 = int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 1))) = uint8(v479)
						v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
						v482 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
						v483 = base.AtomicFence(m)
						if v481&int32(3) == int32(0) {
							v533 = v481
							v534 = v482
							if base.Ui32(int32(4)) <= base.Ui32(v534) {
								v539 = v534 & int32(-4)
								if v539 != 0 {
									base.MemoryFill(m, v533, int32(0), v539)
								} else {
								}
								v546 = v539 + v533
								v547 = v534 & int32(3)
							} else {
								v546 = v533
								v547 = v534
							}
							if v547 == int32(0) {
							} else {
								if v547 == int32(0) {
								} else {
									base.MemoryFill(m, v546, int32(0), v547)
								}
							}
							v554 = base.AtomicFence(m)
							v563 = v478
						} else {
							if v482 == int32(0) {
								v563 = v478
							} else {
								v490 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 1))) = uint8(v490)
								v492 = int32(1)
								v493 = v482 - v492
								v495 = v481 + v492
								if v495&int32(3) == v490 {
									v533 = v495
									v534 = v493
									if base.Ui32(int32(4)) <= base.Ui32(v534) {
										v539 = v534 & int32(-4)
										if v539 != 0 {
											base.MemoryFill(m, v533, int32(0), v539)
										} else {
										}
										v546 = v539 + v533
										v547 = v534 & int32(3)
									} else {
										v546 = v533
										v547 = v534
									}
									if v547 == int32(0) {
									} else {
										if v547 == int32(0) {
										} else {
											base.MemoryFill(m, v546, int32(0), v547)
										}
									}
									v554 = base.AtomicFence(m)
									v563 = v478
								} else {
									if v493 == int32(0) {
										v563 = v478
									} else {
										v502 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 1, 1))) = uint8(v502)
										v504 = int32(2)
										v505 = v482 - v504
										v507 = v481 + v504
										if v507&int32(3) == v502 {
											v533 = v507
											v534 = v505
											if base.Ui32(int32(4)) <= base.Ui32(v534) {
												v539 = v534 & int32(-4)
												if v539 != 0 {
													base.MemoryFill(m, v533, int32(0), v539)
												} else {
												}
												v546 = v539 + v533
												v547 = v534 & int32(3)
											} else {
												v546 = v533
												v547 = v534
											}
											if v547 == int32(0) {
											} else {
												if v547 == int32(0) {
												} else {
													base.MemoryFill(m, v546, int32(0), v547)
												}
											}
											v554 = base.AtomicFence(m)
											v563 = v478
										} else {
											if v505 == int32(0) {
												v563 = v478
											} else {
												v514 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 2, 1))) = uint8(v514)
												v516 = int32(3)
												v517 = v482 - v516
												v519 = v481 + v516
												if v519&v516 == v514 {
													v533 = v519
													v534 = v517
													if base.Ui32(int32(4)) <= base.Ui32(v534) {
														v539 = v534 & int32(-4)
														if v539 != 0 {
															base.MemoryFill(m, v533, int32(0), v539)
														} else {
														}
														v546 = v539 + v533
														v547 = v534 & int32(3)
													} else {
														v546 = v533
														v547 = v534
													}
													if v547 == int32(0) {
													} else {
														if v547 == int32(0) {
														} else {
															base.MemoryFill(m, v546, int32(0), v547)
														}
													}
													v554 = base.AtomicFence(m)
													v563 = v478
												} else {
													if v517 == int32(0) {
														v563 = v478
													} else {
														v526 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 3, 1))) = uint8(v526)
														v528 = int32(4)
														v533 = v481 + v528
														v534 = v482 - v528
														if base.Ui32(int32(4)) <= base.Ui32(v534) {
															v539 = v534 & int32(-4)
															if v539 != 0 {
																base.MemoryFill(m, v533, int32(0), v539)
															} else {
															}
															v546 = v539 + v533
															v547 = v534 & int32(3)
														} else {
															v546 = v533
															v547 = v534
														}
														if v547 == int32(0) {
														} else {
															if v547 == int32(0) {
															} else {
																base.MemoryFill(m, v546, int32(0), v547)
															}
														}
														v554 = base.AtomicFence(m)
														v563 = v478
													}
												}
											}
										}
									}
								}
							}
						}
					default:
						v563 = int32(-312)
					case 2:
						v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
						v283, v283__h = 0x0, 0x0
						base.Simd_p_v128_store(m, v20, int32(16), v283, v283__h)
						v286 = int32(0)
						base.Simd_p_v128_store(m, v20, v286, v15, v15__h)
						v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
						v292 = int32(-173)
						if v288 == v286 {
							v305 = v292
						} else {
							if v282 == int32(0) {
								v305 = v292
							} else {
								v297 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 64, 4))) = v297
								v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 8)))
								v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 60, 4))) = v301
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 52, 8))) = v300
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 48, 4))) = v286
								v305 = v297
							}
						}
						if v305 != 0 {
							v478 = v305
						} else {
							v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
							v309 = F_wc_Chacha_Process(m, v307, v20, v20, int32(32))
							mBase = m.M
							if v309 != 0 {
								v478 = v309
							} else {
								v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
								v314 = int32(-173)
								if v310 == int32(0) {
									v327 = v314
								} else {
									if v282 == int32(0) {
										v327 = v314
									} else {
										v319 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 64, 4))) = v319
										v322 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 8)))
										v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 60, 4))) = v323
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 52, 8))) = v322
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 48, 4))) = int32(1)
										v327 = v319
									}
								}
								if v327 != 0 {
									v329 = base.AtomicFence(m)
									base.Simd_p_v128_store(m, v20, int32(16), v15, v15__h)
									base.Simd_p_v128_store(m, v20, int32(0), v15, v15__h)
									v334 = base.AtomicFence(m)
									v478 = v327
								} else {
									v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
									v338 = int32(-173)
									if v20 == int32(0) {
										v393 = v338
									} else {
										if v335 == int32(0) {
											v393 = v338
										} else {
											v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = v345 & int32(67108863)
											v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 3, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 4, 4))) = int32(base.Ui32(v349)>>(uint(int32(2))%32)) & int32(67108611)
											v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 6, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 8, 4))) = int32(base.Ui32(v355)>>(uint(int32(4))%32)) & int32(67092735)
											v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 9, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 12, 4))) = int32(base.Ui32(v361)>>(uint(int32(6))%32)) & int32(66076671)
											v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
											v368, v368__h = 0x0, 0x0
											base.Simd_p_v128_store(m, v335, int32(20), v368, v368__h)
											v371 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 36, 4))) = v371
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 16, 4))) = int32(base.Ui32(v367)>>(uint(int32(8))%32)) & int32(1048575)
											v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 16, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 40, 4))) = v379
											v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 20, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 44, 4))) = v381
											v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 24, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 48, 4))) = v383
											v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 28, 4)))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 76, 1))) = uint8(v371)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 56, 4))) = v371
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 52, 4))) = v385
											v393 = v371
										}
									}
									v394 = base.AtomicFence(m)
									base.Simd_p_v128_store(m, v20, int32(16), v15, v15__h)
									base.Simd_p_v128_store(m, v20, int32(0), v15, v15__h)
									v399 = base.AtomicFence(m)
									if v393 != 0 {
										v478 = v393
									} else {
										v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
										v402 = v268 & int32(65535)
										v404 = v20 + int32(32)
										v408 = m.G0
										v410 = v408 - int32(16)
										m.G0 = v410
										v412 = int32(-173)
										if v400 == int32(0) {
											v462 = v412
										} else {
											if l2 == int32(0) {
												v462 = v412
											} else {
												if v404 == int32(0) {
													v462 = v412
												} else {
													if l5 == int32(0) {
														v438 = F_wc_Poly1305Update(m, v400, l2, v402)
														mBase = m.M
														if v438 != 0 {
															v462 = v438
														} else {
															if v402 == int32(0) {
																v453 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
																v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
																mBase = m.M
																if v460 != 0 {
																	v462 = v460
																} else {
																	v461 = F_wc_Poly1305Final(m, v400, v404)
																	mBase = m.M
																	v462 = v461
																}
															} else {
																v441 = int64(0)
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 7, 8))) = v441
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 8))) = v441
																v445 = int32(0)
																v448 = (v445 - v402) & int32(15)
																if v448 == v445 {
																	v453 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
																	v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
																	mBase = m.M
																	if v460 != 0 {
																		v462 = v460
																	} else {
																		v461 = F_wc_Poly1305Final(m, v400, v404)
																		mBase = m.M
																		v462 = v461
																	}
																} else {
																	v451 = F_wc_Poly1305Update(m, v400, v410, v448)
																	mBase = m.M
																	if v451 != 0 {
																		v462 = v451
																	} else {
																		v453 = int32(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
																		v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
																		mBase = m.M
																		if v460 != 0 {
																			v462 = v460
																		} else {
																			v461 = F_wc_Poly1305Final(m, v400, v404)
																			mBase = m.M
																			v462 = v461
																		}
																	}
																}
															}
														}
													} else {
														if l4 == int32(0) {
															v462 = v412
														} else {
															v425 = F_wc_Poly1305Update(m, v400, l4, l5)
															mBase = m.M
															if v425 != 0 {
																v462 = v425
															} else {
																v426 = int64(0)
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 7, 8))) = v426
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 8))) = v426
																v430 = int32(0)
																v433 = (v430 - l5) & int32(15)
																if v433 == v430 {
																	v438 = F_wc_Poly1305Update(m, v400, l2, v402)
																	mBase = m.M
																	if v438 != 0 {
																		v462 = v438
																	} else {
																		if v402 == int32(0) {
																			v453 = int32(0)
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
																			v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
																			mBase = m.M
																			if v460 != 0 {
																				v462 = v460
																			} else {
																				v461 = F_wc_Poly1305Final(m, v400, v404)
																				mBase = m.M
																				v462 = v461
																			}
																		} else {
																			v441 = int64(0)
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 7, 8))) = v441
																			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 8))) = v441
																			v445 = int32(0)
																			v448 = (v445 - v402) & int32(15)
																			if v448 == v445 {
																				v453 = int32(0)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
																				v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
																				mBase = m.M
																				if v460 != 0 {
																					v462 = v460
																				} else {
																					v461 = F_wc_Poly1305Final(m, v400, v404)
																					mBase = m.M
																					v462 = v461
																				}
																			} else {
																				v451 = F_wc_Poly1305Update(m, v400, v410, v448)
																				mBase = m.M
																				if v451 != 0 {
																					v462 = v451
																				} else {
																					v453 = int32(0)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
																					v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
																					mBase = m.M
																					if v460 != 0 {
																						v462 = v460
																					} else {
																						v461 = F_wc_Poly1305Final(m, v400, v404)
																						mBase = m.M
																						v462 = v461
																					}
																				}
																			}
																		}
																	}
																} else {
																	v436 = F_wc_Poly1305Update(m, v400, v410, v433)
																	mBase = m.M
																	if v436 != 0 {
																		v462 = v436
																	} else {
																		v438 = F_wc_Poly1305Update(m, v400, l2, v402)
																		mBase = m.M
																		if v438 != 0 {
																			v462 = v438
																		} else {
																			if v402 == int32(0) {
																				v453 = int32(0)
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
																				v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
																				mBase = m.M
																				if v460 != 0 {
																					v462 = v460
																				} else {
																					v461 = F_wc_Poly1305Final(m, v400, v404)
																					mBase = m.M
																					v462 = v461
																				}
																			} else {
																				v441 = int64(0)
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 7, 8))) = v441
																				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 8))) = v441
																				v445 = int32(0)
																				v448 = (v445 - v402) & int32(15)
																				if v448 == v445 {
																					v453 = int32(0)
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
																					v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
																					mBase = m.M
																					if v460 != 0 {
																						v462 = v460
																					} else {
																						v461 = F_wc_Poly1305Final(m, v400, v404)
																						mBase = m.M
																						v462 = v461
																					}
																				} else {
																					v451 = F_wc_Poly1305Update(m, v400, v410, v448)
																					mBase = m.M
																					if v451 != 0 {
																						v462 = v451
																					} else {
																						v453 = int32(0)
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 12, 4))) = v453
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 8, 4))) = v402
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 4, 4))) = v453
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 4))) = l5
																						v460 = F_wc_Poly1305Update(m, v400, v410, int32(16))
																						mBase = m.M
																						if v460 != 0 {
																							v462 = v460
																						} else {
																							v461 = F_wc_Poly1305Final(m, v400, v404)
																							mBase = m.M
																							v462 = v461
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
										m.G0 = v410 + int32(16)
										if v462 != 0 {
											v478 = v462
										} else {
											v468, v468__h = base.Simd_p_v128_load(m, v20, int32(32))
											v471, v471__h = base.Simd_p_fx874(m, l2, v402)
											__sv2, __sv2__h = base.Simd_p_i8x16_ne(v468, v468__h, v471, v471__h)
											if base.Simd_p_v128_any_true(__sv2, __sv2__h) != 0 {
												v478 = int32(-305)
											} else {
												v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
												v475 = F_wc_Chacha_Process(m, v474, l1, l2, v402)
												mBase = m.M
												v478 = v475
											}
										}
									}
								}
							}
						}
						v479 = int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 1))) = uint8(v479)
						v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
						v482 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
						v483 = base.AtomicFence(m)
						if v481&int32(3) == int32(0) {
							v533 = v481
							v534 = v482
							if base.Ui32(int32(4)) <= base.Ui32(v534) {
								v539 = v534 & int32(-4)
								if v539 != 0 {
									base.MemoryFill(m, v533, int32(0), v539)
								} else {
								}
								v546 = v539 + v533
								v547 = v534 & int32(3)
							} else {
								v546 = v533
								v547 = v534
							}
							if v547 == int32(0) {
							} else {
								if v547 == int32(0) {
								} else {
									base.MemoryFill(m, v546, int32(0), v547)
								}
							}
							v554 = base.AtomicFence(m)
							v563 = v478
						} else {
							if v482 == int32(0) {
								v563 = v478
							} else {
								v490 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 1))) = uint8(v490)
								v492 = int32(1)
								v493 = v482 - v492
								v495 = v481 + v492
								if v495&int32(3) == v490 {
									v533 = v495
									v534 = v493
									if base.Ui32(int32(4)) <= base.Ui32(v534) {
										v539 = v534 & int32(-4)
										if v539 != 0 {
											base.MemoryFill(m, v533, int32(0), v539)
										} else {
										}
										v546 = v539 + v533
										v547 = v534 & int32(3)
									} else {
										v546 = v533
										v547 = v534
									}
									if v547 == int32(0) {
									} else {
										if v547 == int32(0) {
										} else {
											base.MemoryFill(m, v546, int32(0), v547)
										}
									}
									v554 = base.AtomicFence(m)
									v563 = v478
								} else {
									if v493 == int32(0) {
										v563 = v478
									} else {
										v502 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 1, 1))) = uint8(v502)
										v504 = int32(2)
										v505 = v482 - v504
										v507 = v481 + v504
										if v507&int32(3) == v502 {
											v533 = v507
											v534 = v505
											if base.Ui32(int32(4)) <= base.Ui32(v534) {
												v539 = v534 & int32(-4)
												if v539 != 0 {
													base.MemoryFill(m, v533, int32(0), v539)
												} else {
												}
												v546 = v539 + v533
												v547 = v534 & int32(3)
											} else {
												v546 = v533
												v547 = v534
											}
											if v547 == int32(0) {
											} else {
												if v547 == int32(0) {
												} else {
													base.MemoryFill(m, v546, int32(0), v547)
												}
											}
											v554 = base.AtomicFence(m)
											v563 = v478
										} else {
											if v505 == int32(0) {
												v563 = v478
											} else {
												v514 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 2, 1))) = uint8(v514)
												v516 = int32(3)
												v517 = v482 - v516
												v519 = v481 + v516
												if v519&v516 == v514 {
													v533 = v519
													v534 = v517
													if base.Ui32(int32(4)) <= base.Ui32(v534) {
														v539 = v534 & int32(-4)
														if v539 != 0 {
															base.MemoryFill(m, v533, int32(0), v539)
														} else {
														}
														v546 = v539 + v533
														v547 = v534 & int32(3)
													} else {
														v546 = v533
														v547 = v534
													}
													if v547 == int32(0) {
													} else {
														if v547 == int32(0) {
														} else {
															base.MemoryFill(m, v546, int32(0), v547)
														}
													}
													v554 = base.AtomicFence(m)
													v563 = v478
												} else {
													if v517 == int32(0) {
														v563 = v478
													} else {
														v526 = int32(0)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 3, 1))) = uint8(v526)
														v528 = int32(4)
														v533 = v481 + v528
														v534 = v482 - v528
														if base.Ui32(int32(4)) <= base.Ui32(v534) {
															v539 = v534 & int32(-4)
															if v539 != 0 {
																base.MemoryFill(m, v533, int32(0), v539)
															} else {
															}
															v546 = v539 + v533
															v547 = v534 & int32(3)
														} else {
															v546 = v533
															v547 = v534
														}
														if v547 == int32(0) {
														} else {
															if v547 == int32(0) {
															} else {
																base.MemoryFill(m, v546, int32(0), v547)
															}
														}
														v554 = base.AtomicFence(m)
														v563 = v478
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
					v563 = int32(-125)
				}
				m.G0 = v20 + int32(48)
				return v563
			}
		}
	}
}
func F_DeriveKeys(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int64
	_ = v126
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136, v136__h uint64
	_, _ = v136, v136__h
	var v137 int32
	_ = v137
	var v140, v140__h uint64
	_, _ = v140, v140__h
	var v141 int32
	_ = v141
	var v144, v144__h uint64
	_, _ = v144, v144__h
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150, v150__h uint64
	_, _ = v150, v150__h
	var v154, v154__h uint64
	_, _ = v154, v154__h
	var v158 int32
	_ = v158
	var v160, v160__h uint64
	_, _ = v160, v160__h
	var v164, v164__h uint64
	_, _ = v164, v164__h
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178, v178__h uint64
	_, _ = v178, v178__h
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v187, v187__h uint64
	_, _ = v187, v187__h
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v271, v271__h uint64
	_, _ = v271, v271__h
	var v274 int32
	_ = v274
	var v275, v275__h uint64
	_, _ = v275, v275__h
	var v278 int32
	_ = v278
	var v279, v279__h uint64
	_, _ = v279, v279__h
	var v282 int32
	_ = v282
	var v283, v283__h uint64
	_, _ = v283, v283__h
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v312 int32
	_ = v312
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v328 int32
	_ = v328
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v344 int32
	_ = v344
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v375 int32
	_ = v375
	var v379 int32
	_ = v379
	var v380, v380__h uint64
	_, _ = v380, v380__h
	var v381 int32
	_ = v381
	var v387, v387__h uint64
	_, _ = v387, v387__h
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v464 int32
	_ = v464
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v497 int32
	_ = v497
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v514 int32
	_ = v514
	var v520 int32
	_ = v520
	var v526 int32
	_ = v526
	v2 = int32(0)
	v10, v10__h = 0x0, 0x0
	v12 = m.G0
	v14 = v12 - int32(592)
	m.G0 = v14
	v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 498, 2))))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	base.Simd_p_v128_store(m, v14, int32(560), v10, v10__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 576, 4))) = v2
	v25 = v14 + int32(112)
	if v25 == v2 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v503 = base.AtomicFence(m)
	v504 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 576, 4))) = v504
	base.Simd_p_v128_store(m, v14, int32(560), v10, v10__h)
	v508 = base.AtomicFence(m)
	base.MemoryFill(m, v14+int32(480), v504, int32(68))
	v514 = base.AtomicFence(m)
	base.MemoryFill(m, v14+int32(352), v504, int32(121))
	v520 = base.AtomicFence(m)
	base.MemoryFill(m, v14+int32(208), v504, int32(144))
	v526 = base.AtomicFence(m)
	m.G0 = v14 + int32(592)
	return v497
L2:
	;
	if v39 != 0 {
		v497 = v39
		goto L1
	} else {
		goto L6
	}
L3:
	;
	v39 = int32(-173)
	goto L2
L4:
	;
	goto L5
L5:
	;
	v29, v29__h = 0xefcdab8967452301, 0x1032547698badcfe
	base.Simd_p_v128_store(m, v25, int32(76), v29, v29__h)
	v32 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 92, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 4))) = v32
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8))) = int64(0)
	v39 = v32
	goto L2
L6:
	;
	if v14 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	if v52 != 0 {
		v497 = v52
		goto L1
	} else {
		goto L11
	}
L8:
	;
	v52 = int32(-173)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v43, v43__h = 0xefcdab8967452301, 0x1032547698badcfe
	v44 = int32(76)
	base.Simd_p_v128_store(m, v14, v44, v43, v43__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 8))) = int64(3285377520)
	v48 = int32(0)
	base.MemoryFill(m, v14, v48, v44)
	v52 = v48
	goto L7
L11:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	base.Simd_p_fx868(m, v53, v14)
	v73 = int32(base.Ui32((v17+v18+v16)<<(uint(int32(1))%32)+int32(14)) >> (uint(int32(4)) % 32))
	if v73 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v497 = int32(-302)
	goto L1
L13:
	;
	v74 = int32(0)
	v78 = v14 + int32(528)
	v85 = int32(113)
	v87 = v74
	v90 = v14 + int32(208)
	goto L16
L14:
	;
	goto L15
L15:
	;
	v414 = l0 + int32(516)
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if v415 == int32(0) {
		v425 = v414
		goto L83
	} else {
		goto L84
	}
L16:
	;
	switch v85 - int32(113) {
	case 0:
		goto L27
	case 1:
		goto L26
	case 2:
		goto L25
	case 3:
		goto L24
	case 4:
		goto L23
	case 5:
		goto L22
	case 6:
		goto L21
	case 7:
		goto L20
	case 8:
		goto L19
	default:
		goto L12
	}
L17:
	;
	if v394 != 0 {
		v497 = v394
		goto L1
	} else {
		goto L82
	}
L18:
	;
	v131 = v14 + int32(352) + v85
	v133 = v131 - int32(112)
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v137 = int32(16)
	v141 = int32(32)
	v145 = int32(0)
	v158 = v131 - v141
	base.Simd_p_fx869(m, v134, v133, v131, v158)
	if v87 == v145 {
		goto L30
	} else {
		goto L31
	}
L19:
	;
	v123 = int32(8764399)
	v124 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8764399, 8, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 360, 1))) = uint8(v124)
	v126 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8764399, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 352, 8))) = v126
	goto L18
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 352, 8))) = int64(5208492444341520456)
	goto L18
L21:
	;
	v116 = int32(8768325)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8768325, 3, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 355, 4))) = v117
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8768325, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 352, 4))) = v119
	goto L18
L22:
	;
	v111 = int32(8769632)
	v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8769632, 4, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 356, 2))) = uint16(v112)
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8769632, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 352, 4))) = v114
	goto L18
L23:
	;
	v106 = int32(8783409)
	v107 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8783409, 4, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 356, 1))) = uint8(v107)
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8783409, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 352, 4))) = v109
	goto L18
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 352, 4))) = int32(1145324612)
	goto L18
L25:
	;
	v99 = int32(8796104)
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8796104, 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 354, 1))) = uint8(v100)
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 8796104, 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 352, 2))) = uint16(v102)
	goto L18
L26:
	;
	v97 = int32(16962)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 352, 2))) = uint16(v97)
	goto L18
L27:
	;
	v95 = int32(65)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 352, 1))) = uint8(v95)
	goto L18
L28:
	;
	v398 = v85 + int32(1)
	if v74-v73+v398 != int32(113) {
		v85 = v398
		v87 = v394
		v90 = v90 + int32(16)
		goto L16
	} else {
		goto L81
	}
L29:
	;
	v181 = int32(560)
	v183 = F_wc_ShaFinal(m, v14, v14+v181)
	mBase = m.M
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 576, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v184
	base.Simd_p_fx870(m, v14, v78)
	if v183 != 0 {
		v394 = v183
		goto L28
	} else {
		goto L34
	}
L30:
	;
	v171 = F_wc_ShaUpdate(m, v14, v14+int32(352), v85)
	mBase = m.M
	if v171 == int32(0) {
		goto L29
	} else {
		goto L33
	}
L31:
	;
	v174 = v87
	goto L32
L32:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 576, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 16, 4))) = v175
	base.Simd_p_fx870(m, v14, v78)
	v394 = v174
	goto L28
L33:
	;
	v174 = v171
	goto L32
L34:
	;
	v191 = v14 + int32(112)
	v193 = v14 + int32(480)
	v194 = int32(68)
	v200 = m.G0
	v202 = v200 - int32(16)
	m.G0 = v202
	v204 = int32(-173)
	if v191 == int32(0) {
		v312 = v204
		goto L36
	} else {
		goto L37
	}
L35:
	;
	if v312 != 0 {
		v394 = v312
		goto L28
	} else {
		goto L66
	}
L36:
	;
	m.G0 = v202 + int32(16)
	goto L35
L37:
	;
	goto L38
L38:
	;
	goto L40
L40:
	;
	if v193 == int32(0) {
		v312 = v204
		goto L36
	} else {
		goto L41
	}
L41:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	if base.Ui32(int32(63)) < base.Ui32(v212) {
		v312 = int32(-132)
		goto L36
	} else {
		goto L42
	}
L42:
	;
	v215 = int32(0)
	if v193|v194 == v215 {
		v312 = v215
		goto L36
	} else {
		goto L43
	}
L43:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4)))
	v220 = v219 + v194
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 4, 4))) = v220
	if base.Ui32(v220) < base.Ui32(v219) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 8, 4))) = v223 + int32(1)
	goto L46
L45:
	;
	goto L46
L46:
	;
	v228 = v14 + int32(124)
	if v212 == int32(0) {
		v256 = v193
		v257 = v194
		goto L47
	} else {
		goto L48
	}
L47:
	;
	if base.Ui32(int32(64)) <= base.Ui32(v257) {
		goto L56
	} else {
		goto L57
	}
L48:
	;
	v234 = int32(64) - v212
	if base.Ui32(v234) <= base.Ui32(v194) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v236 = int32(-1)
	goto L51
L50:
	;
	v236 = int32(0)
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 12, 4))) = v236
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 12, 4)))
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 12, 4)))
	v244 = v238&v234 | v194&(v240^int32(-1))
	if v244 != 0 {
		goto L52
	} else {
		goto L53
	}
L52:
	;
	base.MemoryCopy(m, v228+v212, v193, v244)
	goto L54
L53:
	;
	goto L54
L54:
	;
	v247 = v244 + v212
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = v247
	v249 = v194 - v244
	v250 = v193 + v244
	if v247 != int32(64) {
		v256 = v250
		v257 = v249
		goto L47
	} else {
		goto L55
	}
L55:
	;
	F_Transform_1(m, v191, v228)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = int32(0)
	v256 = v250
	v257 = v249
	goto L47
L56:
	;
	v263 = v256
	v264 = v257
	goto L59
L57:
	;
	v294 = v256
	v295 = v257
	goto L58
L58:
	;
	if v295 == int32(0) {
		v312 = v215
		goto L36
	} else {
		goto L62
	}
L59:
	;
	v270 = int32(48)
	v274 = int32(32)
	v278 = int32(16)
	v282 = int32(0)
	base.Simd_p_fx23(m, v263, v228)
	F_Transform_1(m, v191, v228)
	mBase = m.M
	v287 = int32(-64)
	v288 = v263 - v287
	v290 = v264 + v287
	if base.Ui32(int32(63)) < base.Ui32(v290) {
		v263 = v288
		v264 = v290
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v294 = v288
	v295 = v290
	goto L58
L61:
	;
	goto L60
L62:
	;
	if v295 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	base.MemoryCopy(m, v228, v294, v295)
	goto L65
L64:
	;
	goto L65
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = v295
	v312 = v215
	goto L36
L66:
	;
	v317 = v14 + int32(112)
	v322 = int32(-173)
	if v317 == int32(0) {
		v392 = v322
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v394 = v392
	goto L28
L68:
	;
	goto L67
L69:
	;
	if v90 == int32(0) {
		v392 = v322
		goto L68
	} else {
		goto L70
	}
L70:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4)))
	if base.Ui32(int32(63)) < base.Ui32(v328) {
		v392 = int32(-132)
		goto L68
	} else {
		goto L71
	}
L71:
	;
	v332 = v14 + int32(124)
	v334 = int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332+v328)), 0, 1))) = uint8(v334)
	v337 = v328 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4))) = v337
	if base.Ui32(int32(56)) <= base.Ui32(v328) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	if v328 == int32(63) {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	v357 = v337
	goto L74
L74:
	;
	v361 = int32(56) - v357
	if v361 != 0 {
		goto L78
	} else {
		goto L79
	}
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4))) = int32(64)
	F_Transform_1(m, v317, v332)
	mBase = m.M
	v354 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4))) = v354
	v357 = v354
	goto L74
L76:
	;
	v344 = v328 ^ int32(63)
	if v344 == int32(0) {
		goto L75
	} else {
		goto L77
	}
L77:
	;
	base.MemoryFill(m, v337+v332, int32(0), v344)
	goto L75
L78:
	;
	base.MemoryFill(m, v357+v332, int32(0), v361)
	goto L80
L79:
	;
	goto L80
L80:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 4, 4)))
	v366 = int32(3)
	v367 = v365 << (uint(v366) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 68, 4))) = v367
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 4, 4))) = v367
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 8, 4)))
	v375 = v370<<(uint(v366)%32) | int32(base.Ui32(v365)>>(uint(int32(29))%32))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 8, 4))) = v375
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 72, 4))) = v375
	F_Transform_1(m, v317, v332)
	mBase = m.M
	v379 = int32(76)
	v381 = int32(0)
	base.Simd_p_fx24(m, v317, v90)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 8, 4))) = v381
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 8))) = int64(0)
	v387, v387__h = 0xefcdab8967452301, 0x1032547698badcfe
	base.Simd_p_v128_store(m, v317, v379, v387, v387__h)
	v392 = int32(0)
	goto L68
L81:
	;
	goto L17
L82:
	;
	goto L15
L83:
	;
	v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
	if v427 != int32(2) {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 4, 4)))
	if v418 != int32(1) {
		v425 = v414
		goto L83
	} else {
		goto L85
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 4, 4))) = int32(2)
	v425 = v415 + int32(56)
	goto L83
L86:
	;
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	v431 = int32(0)
	v432 = base.B2i32(v430 == v431)
	if v432 == v431 {
		goto L89
	} else {
		goto L90
	}
L87:
	;
	v449 = int32(0)
	goto L88
L88:
	;
	v450 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 498, 2))))
	v451 = int32(0)
	v452 = base.B2i32(v450 == v451)
	if v452 == v451 {
		goto L95
	} else {
		goto L96
	}
L89:
	;
	base.MemoryCopy(m, v425, v14+int32(208), v430)
	goto L91
L90:
	;
	goto L91
L91:
	;
	if v432 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	base.MemoryCopy(m, v425-int32(-64), v14+int32(208)+v430, v430)
	goto L94
L93:
	;
	goto L94
L94:
	;
	v449 = v430 << (uint(int32(1)) % 32)
	goto L88
L95:
	;
	base.MemoryCopy(m, v425+int32(128), v14+int32(208)+v449, v450)
	goto L97
L96:
	;
	goto L97
L97:
	;
	v464 = v14 + int32(208) + (v450 + v449)
	if v452 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	base.MemoryCopy(m, v425+int32(160), v464, v450)
	goto L100
L99:
	;
	goto L100
L100:
	;
	v470 = v450 + v464
	v471 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
	v472 = int32(0)
	v473 = base.B2i32(v471 == v472)
	if v473 == v472 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	base.MemoryCopy(m, v425+int32(192), v470, v471)
	goto L103
L102:
	;
	goto L103
L103:
	;
	if v473 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	base.MemoryCopy(m, v425+int32(208), v471+v470, v471)
	goto L106
L105:
	;
	goto L106
L106:
	;
	v485 = int32(0)
	v486 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
	if v486 != int32(2) {
		v497 = v485
		goto L1
	} else {
		goto L107
	}
L107:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 224, 8))) = int64(0)
	v497 = v485
	goto L1
}
func F_DeriveTls13Keys(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v76 int32
	_ = v76
	var v88 int64
	_ = v88
	var v90 int32
	_ = v90
	var v102 int32
	_ = v102
	var v114 int64
	_ = v114
	var v116 int32
	_ = v116
	var v128 int32
	_ = v128
	var v140 int32
	_ = v140
	var v152 int32
	_ = v152
	var v165, v165__h uint64
	_, _ = v165, v165__h
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v198, v198__h uint64
	_, _ = v198, v198__h
	var v201 int32
	_ = v201
	var v202, v202__h uint64
	_, _ = v202, v202__h
	var v205 int32
	_ = v205
	var v206, v206__h uint64
	_, _ = v206, v206__h
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v246 int32
	_ = v246
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v359 int64
	_ = v359
	var v361 int32
	_ = v361
	var v373 int32
	_ = v373
	var v385 int64
	_ = v385
	var v387 int32
	_ = v387
	var v399 int32
	_ = v399
	var v411 int32
	_ = v411
	var v423 int32
	_ = v423
	var v436, v436__h uint64
	_, _ = v436, v436__h
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v457 int32
	_ = v457
	var v462 int32
	_ = v462
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v469, v469__h uint64
	_, _ = v469, v469__h
	var v472 int32
	_ = v472
	var v473, v473__h uint64
	_, _ = v473, v473__h
	var v476 int32
	_ = v476
	var v477, v477__h uint64
	_, _ = v477, v477__h
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v496 int32
	_ = v496
	var v499 int32
	_ = v499
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v508 int32
	_ = v508
	var v517 int32
	_ = v517
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v557 int32
	_ = v557
	var v560 int32
	_ = v560
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v574 int32
	_ = v574
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v600 int32
	_ = v600
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v611 int32
	_ = v611
	var v623 int64
	_ = v623
	var v625 int32
	_ = v625
	var v637 int32
	_ = v637
	var v649 int64
	_ = v649
	var v651 int32
	_ = v651
	var v663 int32
	_ = v663
	var v675 int32
	_ = v675
	var v687 int32
	_ = v687
	var v700, v700__h uint64
	_, _ = v700, v700__h
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v717 int32
	_ = v717
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v726 int32
	_ = v726
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v733, v733__h uint64
	_, _ = v733, v733__h
	var v736 int32
	_ = v736
	var v737, v737__h uint64
	_, _ = v737, v737__h
	var v740 int32
	_ = v740
	var v741, v741__h uint64
	_, _ = v741, v741__h
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v751 int32
	_ = v751
	var v762 int32
	_ = v762
	var v765 int32
	_ = v765
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v774 int32
	_ = v774
	var v783 int32
	_ = v783
	var v799 int32
	_ = v799
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v805 int32
	_ = v805
	var v809 int32
	_ = v809
	var v815 int32
	_ = v815
	var v816 int32
	_ = v816
	var v823 int32
	_ = v823
	var v826 int32
	_ = v826
	var v836 int32
	_ = v836
	var v839 int32
	_ = v839
	var v842 int32
	_ = v842
	var v846 int32
	_ = v846
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v856 int32
	_ = v856
	var v858 int32
	_ = v858
	var v860 int32
	_ = v860
	var v865 int32
	_ = v865
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v875 int32
	_ = v875
	var v877 int32
	_ = v877
	var v883 int32
	_ = v883
	var v895 int64
	_ = v895
	var v897 int32
	_ = v897
	var v909 int32
	_ = v909
	var v921 int64
	_ = v921
	var v923 int32
	_ = v923
	var v935 int32
	_ = v935
	var v947 int32
	_ = v947
	var v959 int32
	_ = v959
	var v972, v972__h uint64
	_, _ = v972, v972__h
	var v976 int32
	_ = v976
	var v978 int32
	_ = v978
	var v984 int32
	_ = v984
	var v986 int32
	_ = v986
	var v989 int32
	_ = v989
	var v991 int32
	_ = v991
	var v993 int32
	_ = v993
	var v998 int32
	_ = v998
	var v1001 int32
	_ = v1001
	var v1004 int32
	_ = v1004
	var v1005, v1005__h uint64
	_, _ = v1005, v1005__h
	var v1008 int32
	_ = v1008
	var v1009, v1009__h uint64
	_, _ = v1009, v1009__h
	var v1012 int32
	_ = v1012
	var v1013, v1013__h uint64
	_, _ = v1013, v1013__h
	var v1016 int32
	_ = v1016
	var v1017 int32
	_ = v1017
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1034 int32
	_ = v1034
	var v1037 int32
	_ = v1037
	var v1041 int32
	_ = v1041
	var v1043 int32
	_ = v1043
	var v1046 int32
	_ = v1046
	var v1055 int32
	_ = v1055
	var v1071 int32
	_ = v1071
	var v1075 int32
	_ = v1075
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1081 int32
	_ = v1081
	var v1087 int32
	_ = v1087
	var v1088 int32
	_ = v1088
	var v1095 int32
	_ = v1095
	var v1098 int32
	_ = v1098
	var v1108 int32
	_ = v1108
	var v1113 int32
	_ = v1113
	var v1114 int32
	_ = v1114
	var v1115, v1115__h uint64
	_, _ = v1115, v1115__h
	var v1122 int32
	_ = v1122
	var v1126 int32
	_ = v1126
	var v1134 int32
	_ = v1134
	var v1137 int32
	_ = v1137
	var v1141 int32
	_ = v1141
	var v1143 int32
	_ = v1143
	var v1146 int32
	_ = v1146
	var v1155 int32
	_ = v1155
	var v1176 int32
	_ = v1176
	var v1177 int32
	_ = v1177
	var v1181 int32
	_ = v1181
	var v1195 int32
	_ = v1195
	var v1202 int32
	_ = v1202
	var v1210 int32
	_ = v1210
	var v1215 int32
	_ = v1215
	var v1216 int32
	_ = v1216
	var v1217, v1217__h uint64
	_, _ = v1217, v1217__h
	var v1224 int32
	_ = v1224
	var v1228 int32
	_ = v1228
	var v1236 int32
	_ = v1236
	var v1239 int32
	_ = v1239
	var v1243 int32
	_ = v1243
	var v1245 int32
	_ = v1245
	var v1248 int32
	_ = v1248
	var v1257 int32
	_ = v1257
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1283 int32
	_ = v1283
	var v1297 int32
	_ = v1297
	var v1307 int32
	_ = v1307
	var v1315 int32
	_ = v1315
	var v1316 int32
	_ = v1316
	var v1319 int32
	_ = v1319
	var v1324 int32
	_ = v1324
	var v1325 int32
	_ = v1325
	var v1326, v1326__h uint64
	_, _ = v1326, v1326__h
	var v1343 int32
	_ = v1343
	var v1346 int32
	_ = v1346
	var v1349 int32
	_ = v1349
	var v1353 int32
	_ = v1353
	var v1355 int32
	_ = v1355
	var v1358 int32
	_ = v1358
	var v1367 int32
	_ = v1367
	var v1388 int32
	_ = v1388
	var v1389 int32
	_ = v1389
	var v1393 int32
	_ = v1393
	var v1407 int32
	_ = v1407
	var v1414 int32
	_ = v1414
	var v1415 int32
	_ = v1415
	var v1420 int32
	_ = v1420
	var v1423 int32
	_ = v1423
	var v1428 int32
	_ = v1428
	var v1429 int32
	_ = v1429
	var v1430, v1430__h uint64
	_, _ = v1430, v1430__h
	var v1448 int32
	_ = v1448
	var v1451 int32
	_ = v1451
	var v1454 int32
	_ = v1454
	var v1458 int32
	_ = v1458
	var v1460 int32
	_ = v1460
	var v1463 int32
	_ = v1463
	var v1472 int32
	_ = v1472
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1498 int32
	_ = v1498
	var v1512 int32
	_ = v1512
	var v1519 int32
	_ = v1519
	var v1521 int32
	_ = v1521
	var v1525 int32
	_ = v1525
	var v1528 int32
	_ = v1528
	var v1533 int32
	_ = v1533
	var v1534 int32
	_ = v1534
	var v1535, v1535__h uint64
	_, _ = v1535, v1535__h
	var v1553 int32
	_ = v1553
	var v1556 int32
	_ = v1556
	var v1559 int32
	_ = v1559
	var v1563 int32
	_ = v1563
	var v1565 int32
	_ = v1565
	var v1568 int32
	_ = v1568
	var v1577 int32
	_ = v1577
	var v1598 int32
	_ = v1598
	var v1599 int32
	_ = v1599
	var v1617 int32
	_ = v1617
	var v1624 int32
	_ = v1624
	var v1626 int32
	_ = v1626
	var v1632 int32
	_ = v1632
	var v1635 int32
	_ = v1635
	var v1640 int32
	_ = v1640
	var v1641 int32
	_ = v1641
	var v1642, v1642__h uint64
	_, _ = v1642, v1642__h
	var v1660 int32
	_ = v1660
	var v1663 int32
	_ = v1663
	var v1666 int32
	_ = v1666
	var v1670 int32
	_ = v1670
	var v1672 int32
	_ = v1672
	var v1675 int32
	_ = v1675
	var v1684 int32
	_ = v1684
	var v1705 int32
	_ = v1705
	var v1706 int32
	_ = v1706
	var v1724 int32
	_ = v1724
	var v1731 int32
	_ = v1731
	var v1733 int32
	_ = v1733
	var v1742 int32
	_ = v1742
	var v1743 int32
	_ = v1743
	var v1746 int32
	_ = v1746
	var v1753 int32
	_ = v1753
	var v1754 int32
	_ = v1754
	var v1760 int32
	_ = v1760
	var v1763 int32
	_ = v1763
	var v1765 int32
	_ = v1765
	var v1777 int32
	_ = v1777
	var v1778 int32
	_ = v1778
	var v1779 int32
	_ = v1779
	var v1785 int32
	_ = v1785
	var v1787 int32
	_ = v1787
	var v1793 int32
	_ = v1793
	var v1794 int32
	_ = v1794
	var v1800 int32
	_ = v1800
	var v1809 int32
	_ = v1809
	var v1822 int32
	_ = v1822
	var v1826 int32
	_ = v1826
	var v1827 int32
	_ = v1827
	var v1833 int32
	_ = v1833
	var v1834 int32
	_ = v1834
	var v1838 int32
	_ = v1838
	var v1842 int32
	_ = v1842
	var v1848 int32
	_ = v1848
	var v1849 int32
	_ = v1849
	var v1858 int32
	_ = v1858
	var v1862 int32
	_ = v1862
	v7, v7__h = 0x0, 0x0
	v10 = m.G0
	v12 = v10 - int32(288)
	m.G0 = v12
	v14 = int32(3)
	if l2 != v14 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = int32(1)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if base.B2i32(l2 == v17)^base.B2i32(v21&int32(768) != int32(256)) != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v28 = v14
	goto L3
L3:
	;
	switch l1 {
	case 0:
		v1307 = l1
		goto L12
	default:
		goto L13
	case 2:
		goto L16
	case 3:
		goto L15
	case 4:
		goto L14
	}
L4:
	;
	v27 = v17
	goto L6
L5:
	;
	v27 = int32(2)
	goto L6
L6:
	;
	v28 = v27
	goto L3
L7:
	;
	v1862 = base.AtomicFence(m)
	m.G0 = v12 + int32(288)
	return v1858
L8:
	;
	v1838 = base.AtomicFence(m)
	if base.Ui32(int32(4)) <= base.Ui32(v1833) {
		goto L496
	} else {
		goto L497
	}
L9:
	;
	v1833 = v1827
	v1834 = int32(-232)
	goto L8
L10:
	;
	v1826 = base.AtomicFence(m)
	v1858 = v1822
	goto L7
L11:
	;
	v1822 = int32(-232)
	goto L10
L12:
	;
	if l3 == int32(0) {
		v1822 = v1307
		goto L10
	} else {
		goto L305
	}
L13:
	;
	v1307 = int32(-173)
	goto L12
L14:
	;
	if v28&int32(1) != 0 {
		goto L233
	} else {
		goto L234
	}
L15:
	;
	if v28&int32(1) != 0 {
		goto L125
	} else {
		goto L126
	}
L16:
	;
	if v28&int32(1) != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v31 = int32(-173)
	if l0 == int32(0) {
		v1822 = v31
		goto L10
	} else {
		goto L20
	}
L18:
	;
	v299 = int32(-173)
	goto L19
L19:
	;
	if base.Ui32(v28) < base.Ui32(int32(2)) {
		v1307 = v299
		goto L12
	} else {
		goto L72
	}
L20:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v34 == int32(0) {
		v1822 = v31
		goto L10
	} else {
		goto L21
	}
L21:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4)))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v39 - int32(4) {
	case 0:
		goto L24
	case 1:
		goto L23
	default:
		v1822 = int32(-232)
		goto L10
	}
L22:
	;
	if v216 != 0 {
		v1822 = v216
		goto L10
	} else {
		goto L39
	}
L23:
	;
	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v179 = v177 + int32(672)
	v182 = m.G0
	v184 = v182 - int32(224)
	m.G0 = v184
	v186 = int32(-173)
	if v179 == int32(0) {
		v210 = v186
		goto L33
	} else {
		goto L34
	}
L24:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v46 = v44 + int32(556)
	v49 = m.G0
	v51 = v49 - int32(112)
	m.G0 = v51
	v53 = int32(-173)
	if v46 == int32(0) {
		v171 = v53
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v214 = int32(32)
	v215 = int32(6)
	v216 = v171
	goto L22
L26:
	;
	m.G0 = v51 + int32(112)
	goto L25
L27:
	;
	if v12 == int32(0) {
		v171 = v53
		goto L26
	} else {
		goto L28
	}
L28:
	;
	v58 = base.AtomicFence(m)
	base.MemoryCopy(m, v51, v46, int32(112))
	v61 = F_Sha256Final(m, v51)
	mBase = m.M
	if v61 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v65 = int32(16)
	v68 = int32(-16711936)
	v70 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = int32(base.Ui32((v64^base.I32_rotr(v64, v65))&v68)>>(uint(v70)%32)) ^ base.I32_rotr(v64, v70)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4))) = int32(base.Ui32((v76^base.I32_rotr(v76, v65))&v68)>>(uint(v70)%32)) ^ base.I32_rotr(v76, v70)
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v88
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 4))) = int32(base.Ui32((v90^base.I32_rotr(v90, v65))&v68)>>(uint(v70)%32)) ^ base.I32_rotr(v90, v70)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 12, 4))) = int32(base.Ui32((v102^base.I32_rotr(v102, v65))&v68)>>(uint(v70)%32)) ^ base.I32_rotr(v102, v70)
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v114
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 16, 4))) = int32(base.Ui32((v116^base.I32_rotr(v116, v65))&v68)>>(uint(v70)%32)) ^ base.I32_rotr(v116, v70)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4))) = int32(base.Ui32((v128^base.I32_rotr(v128, v65))&v68)>>(uint(v70)%32)) ^ base.I32_rotr(v128, v70)
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 24, 4))) = int32(base.Ui32((v140^base.I32_rotr(v140, v65))&v68)>>(uint(v70)%32)) ^ base.I32_rotr(v140, v70)
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 28, 4))) = int32(base.Ui32((v152^base.I32_rotr(v152, v65))&v68)>>(uint(v70)%32)) ^ base.I32_rotr(v152, v70)
	base.Simd_p_fx145(m, v51, v12)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v169 = base.AtomicFence(m)
	v171 = v61
	goto L26
L32:
	;
	v214 = int32(48)
	v215 = int32(7)
	v216 = v210
	goto L22
L33:
	;
	m.G0 = v184 + int32(224)
	goto L32
L34:
	;
	if v12 == int32(0) {
		v210 = v186
		goto L33
	} else {
		goto L35
	}
L35:
	;
	v191 = base.AtomicFence(m)
	base.MemoryCopy(m, v184, v179, int32(224))
	v194 = F_Sha512Final(m, v184)
	mBase = m.M
	if v194 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v197 = int32(32)
	v201 = int32(16)
	v205 = int32(0)
	base.Simd_p_fx38(m, v184, v12)
	goto L38
L37:
	;
	goto L38
L38:
	;
	v209 = base.AtomicFence(m)
	v210 = v194
	goto L33
L39:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v232 = m.G0
	v234 = v232 - int32(112)
	m.G0 = v234
	v237 = int32(18)
	if base.Ui32(v214+int32(22)) <= base.Ui32(int32(111)) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v289 != 0 {
		v1822 = v289
		goto L10
	} else {
		goto L71
	}
L41:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 2, 1))) = uint8(v237)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 1, 1))) = uint8(v214)
	v246 = int32(base.Ui32(v214) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 1))) = uint8(v246)
	goto L44
L42:
	;
	v289 = int32(-132)
	goto L43
L43:
	;
	m.G0 = v234 + int32(112)
	goto L40
L44:
	;
	goto L47
L46:
	;
	goto L50
L47:
	;
	base.MemoryCopy(m, v234|int32(3), int32(15928792), int32(6))
	goto L49
L49:
	;
	goto L46
L50:
	;
	goto L53
L52:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(21)+v234)), 0, 1))) = uint8(v214)
	v262 = int32(22)
	if v214 != 0 {
		goto L56
	} else {
		goto L57
	}
L53:
	;
	base.MemoryCopy(m, int32(9)+v234, int32(15928898), int32(12))
	goto L55
L55:
	;
	goto L52
L56:
	;
	if v214 != 0 {
		goto L59
	} else {
		goto L60
	}
L57:
	;
	v266 = v262
	goto L58
L58:
	;
	v267 = F_wc_HKDF_Expand_ex(m, v215, v37, v214, v234, v266, l0+int32(24), v214, v225, v228)
	mBase = m.M
	v268 = base.AtomicFence(m)
	if base.Ui32(int32(4)) <= base.Ui32(v266) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	base.MemoryCopy(m, v262+v234, v12, v214)
	goto L61
L60:
	;
	goto L61
L61:
	;
	v266 = v262 + v214
	goto L58
L62:
	;
	v272 = v266 & int32(-4)
	if v272 != 0 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	v278 = v266
	v279 = v234
	goto L64
L64:
	;
	if v278 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L65:
	;
	base.MemoryFill(m, v234, int32(0), v272)
	goto L67
L66:
	;
	goto L67
L67:
	;
	v278 = v266 & int32(3)
	v279 = v272 + v234
	goto L64
L68:
	;
	v286 = base.AtomicFence(m)
	v289 = v267
	goto L43
L69:
	;
	if v278 == int32(0) {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	base.MemoryFill(m, v279, int32(0), v278)
	goto L68
L71:
	;
	v299 = int32(0)
	goto L19
L72:
	;
	v302 = int32(-173)
	if l0 == int32(0) {
		v1822 = v302
		goto L10
	} else {
		goto L73
	}
L73:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v305 == int32(0) {
		v1822 = v302
		goto L10
	} else {
		goto L74
	}
L74:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 4, 4)))
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v310 - int32(4) {
	case 0:
		goto L77
	case 1:
		goto L76
	default:
		v1822 = int32(-232)
		goto L10
	}
L75:
	;
	if v487 != 0 {
		v1822 = v487
		goto L10
	} else {
		goto L92
	}
L76:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v450 = v448 + int32(672)
	v453 = m.G0
	v455 = v453 - int32(224)
	m.G0 = v455
	v457 = int32(-173)
	if v450 == int32(0) {
		v481 = v457
		goto L86
	} else {
		goto L87
	}
L77:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v317 = v315 + int32(556)
	v320 = m.G0
	v322 = v320 - int32(112)
	m.G0 = v322
	v324 = int32(-173)
	if v317 == int32(0) {
		v442 = v324
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v485 = int32(32)
	v486 = int32(6)
	v487 = v442
	goto L75
L79:
	;
	m.G0 = v322 + int32(112)
	goto L78
L80:
	;
	if v12 == int32(0) {
		v442 = v324
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v329 = base.AtomicFence(m)
	base.MemoryCopy(m, v322, v317, int32(112))
	v332 = F_Sha256Final(m, v322)
	mBase = m.M
	if v332 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4)))
	v336 = int32(16)
	v339 = int32(-16711936)
	v341 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 4))) = int32(base.Ui32((v335^base.I32_rotr(v335, v336))&v339)>>(uint(v341)%32)) ^ base.I32_rotr(v335, v341)
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 4, 4))) = int32(base.Ui32((v347^base.I32_rotr(v347, v336))&v339)>>(uint(v341)%32)) ^ base.I32_rotr(v347, v341)
	v359 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v359
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 8, 4))) = int32(base.Ui32((v361^base.I32_rotr(v361, v336))&v339)>>(uint(v341)%32)) ^ base.I32_rotr(v361, v341)
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 12, 4))) = int32(base.Ui32((v373^base.I32_rotr(v373, v336))&v339)>>(uint(v341)%32)) ^ base.I32_rotr(v373, v341)
	v385 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v385
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 16, 4))) = int32(base.Ui32((v387^base.I32_rotr(v387, v336))&v339)>>(uint(v341)%32)) ^ base.I32_rotr(v387, v341)
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 20, 4))) = int32(base.Ui32((v399^base.I32_rotr(v399, v336))&v339)>>(uint(v341)%32)) ^ base.I32_rotr(v399, v341)
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 24, 4))) = int32(base.Ui32((v411^base.I32_rotr(v411, v336))&v339)>>(uint(v341)%32)) ^ base.I32_rotr(v411, v341)
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 28, 4))) = int32(base.Ui32((v423^base.I32_rotr(v423, v336))&v339)>>(uint(v341)%32)) ^ base.I32_rotr(v423, v341)
	base.Simd_p_fx145(m, v322, v12)
	goto L84
L83:
	;
	goto L84
L84:
	;
	v440 = base.AtomicFence(m)
	v442 = v332
	goto L79
L85:
	;
	v485 = int32(48)
	v486 = int32(7)
	v487 = v481
	goto L75
L86:
	;
	m.G0 = v455 + int32(224)
	goto L85
L87:
	;
	if v12 == int32(0) {
		v481 = v457
		goto L86
	} else {
		goto L88
	}
L88:
	;
	v462 = base.AtomicFence(m)
	base.MemoryCopy(m, v455, v450, int32(224))
	v465 = F_Sha512Final(m, v455)
	mBase = m.M
	if v465 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v468 = int32(32)
	v472 = int32(16)
	v476 = int32(0)
	base.Simd_p_fx38(m, v455, v12)
	goto L91
L90:
	;
	goto L91
L91:
	;
	v480 = base.AtomicFence(m)
	v481 = v465
	goto L86
L92:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v503 = m.G0
	v505 = v503 - int32(112)
	m.G0 = v505
	v508 = int32(18)
	if base.Ui32(v485+int32(22)) <= base.Ui32(int32(111)) {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	if v560 != 0 {
		v1822 = v560
		goto L10
	} else {
		goto L124
	}
L94:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 2, 1))) = uint8(v508)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 1, 1))) = uint8(v485)
	v517 = int32(base.Ui32(v485) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 0, 1))) = uint8(v517)
	goto L97
L95:
	;
	v560 = int32(-132)
	goto L96
L96:
	;
	m.G0 = v505 + int32(112)
	goto L93
L97:
	;
	goto L100
L99:
	;
	goto L103
L100:
	;
	base.MemoryCopy(m, v505|int32(3), int32(15928792), int32(6))
	goto L102
L102:
	;
	goto L99
L103:
	;
	goto L106
L105:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(21)+v505)), 0, 1))) = uint8(v485)
	v533 = int32(22)
	if v485 != 0 {
		goto L109
	} else {
		goto L110
	}
L106:
	;
	base.MemoryCopy(m, int32(9)+v505, int32(15928911), int32(12))
	goto L108
L108:
	;
	goto L105
L109:
	;
	if v485 != 0 {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	v537 = v533
	goto L111
L111:
	;
	v538 = F_wc_HKDF_Expand_ex(m, v486, v308, v485, v505, v537, l0+int32(72), v485, v496, v499)
	mBase = m.M
	v539 = base.AtomicFence(m)
	if base.Ui32(int32(4)) <= base.Ui32(v537) {
		goto L115
	} else {
		goto L116
	}
L112:
	;
	base.MemoryCopy(m, v533+v505, v12, v485)
	goto L114
L113:
	;
	goto L114
L114:
	;
	v537 = v533 + v485
	goto L111
L115:
	;
	v543 = v537 & int32(-4)
	if v543 != 0 {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	v549 = v537
	v550 = v505
	goto L117
L117:
	;
	if v549 == int32(0) {
		goto L121
	} else {
		goto L122
	}
L118:
	;
	base.MemoryFill(m, v505, int32(0), v543)
	goto L120
L119:
	;
	goto L120
L120:
	;
	v549 = v537 & int32(3)
	v550 = v543 + v505
	goto L117
L121:
	;
	v557 = base.AtomicFence(m)
	v560 = v538
	goto L96
L122:
	;
	if v549 == int32(0) {
		goto L121
	} else {
		goto L123
	}
L123:
	;
	base.MemoryFill(m, v550, int32(0), v549)
	goto L121
L124:
	;
	v1307 = int32(0)
	goto L12
L125:
	;
	v567 = int32(-173)
	if l0 == int32(0) {
		v1822 = v567
		goto L10
	} else {
		goto L128
	}
L126:
	;
	v836 = int32(-173)
	goto L127
L127:
	;
	if base.Ui32(v28) < base.Ui32(int32(2)) {
		v1307 = v836
		goto L12
	} else {
		goto L180
	}
L128:
	;
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v570 == int32(0) {
		v1822 = v567
		goto L10
	} else {
		goto L129
	}
L129:
	;
	v574 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v574 - int32(4) {
	case 0:
		goto L132
	case 1:
		goto L131
	default:
		v1822 = int32(-232)
		goto L10
	}
L130:
	;
	if v751 != 0 {
		v1822 = v751
		goto L10
	} else {
		goto L147
	}
L131:
	;
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v714 = v712 + int32(672)
	v717 = m.G0
	v719 = v717 - int32(224)
	m.G0 = v719
	v721 = int32(-173)
	if v714 == int32(0) {
		v745 = v721
		goto L141
	} else {
		goto L142
	}
L132:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v581 = v579 + int32(556)
	v584 = m.G0
	v586 = v584 - int32(112)
	m.G0 = v586
	v588 = int32(-173)
	if v581 == int32(0) {
		v706 = v588
		goto L134
	} else {
		goto L135
	}
L133:
	;
	v749 = int32(32)
	v750 = int32(6)
	v751 = v706
	goto L130
L134:
	;
	m.G0 = v586 + int32(112)
	goto L133
L135:
	;
	if v12 == int32(0) {
		v706 = v588
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v593 = base.AtomicFence(m)
	base.MemoryCopy(m, v586, v581, int32(112))
	v596 = F_Sha256Final(m, v586)
	mBase = m.M
	if v596 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 4)))
	v600 = int32(16)
	v603 = int32(-16711936)
	v605 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 4))) = int32(base.Ui32((v599^base.I32_rotr(v599, v600))&v603)>>(uint(v605)%32)) ^ base.I32_rotr(v599, v605)
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 4, 4))) = int32(base.Ui32((v611^base.I32_rotr(v611, v600))&v603)>>(uint(v605)%32)) ^ base.I32_rotr(v611, v605)
	v623 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v623
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 8, 4))) = int32(base.Ui32((v625^base.I32_rotr(v625, v600))&v603)>>(uint(v605)%32)) ^ base.I32_rotr(v625, v605)
	v637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 12, 4))) = int32(base.Ui32((v637^base.I32_rotr(v637, v600))&v603)>>(uint(v605)%32)) ^ base.I32_rotr(v637, v605)
	v649 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v649
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 16, 4))) = int32(base.Ui32((v651^base.I32_rotr(v651, v600))&v603)>>(uint(v605)%32)) ^ base.I32_rotr(v651, v605)
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 20, 4))) = int32(base.Ui32((v663^base.I32_rotr(v663, v600))&v603)>>(uint(v605)%32)) ^ base.I32_rotr(v663, v605)
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 24, 4))) = int32(base.Ui32((v675^base.I32_rotr(v675, v600))&v603)>>(uint(v605)%32)) ^ base.I32_rotr(v675, v605)
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v586)), 28, 4))) = int32(base.Ui32((v687^base.I32_rotr(v687, v600))&v603)>>(uint(v605)%32)) ^ base.I32_rotr(v687, v605)
	base.Simd_p_fx145(m, v586, v12)
	goto L139
L138:
	;
	goto L139
L139:
	;
	v704 = base.AtomicFence(m)
	v706 = v596
	goto L134
L140:
	;
	v749 = int32(48)
	v750 = int32(7)
	v751 = v745
	goto L130
L141:
	;
	m.G0 = v719 + int32(224)
	goto L140
L142:
	;
	if v12 == int32(0) {
		v745 = v721
		goto L141
	} else {
		goto L143
	}
L143:
	;
	v726 = base.AtomicFence(m)
	base.MemoryCopy(m, v719, v714, int32(224))
	v729 = F_Sha512Final(m, v719)
	mBase = m.M
	if v729 == int32(0) {
		goto L144
	} else {
		goto L145
	}
L144:
	;
	v732 = int32(32)
	v736 = int32(16)
	v740 = int32(0)
	base.Simd_p_fx38(m, v719, v12)
	goto L146
L145:
	;
	goto L146
L146:
	;
	v744 = base.AtomicFence(m)
	v745 = v729
	goto L141
L147:
	;
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v769 = m.G0
	v771 = v769 - int32(112)
	m.G0 = v771
	v774 = int32(18)
	if base.Ui32(v749+int32(22)) <= base.Ui32(int32(111)) {
		goto L149
	} else {
		goto L150
	}
L148:
	;
	if v826 != 0 {
		v1822 = v826
		goto L10
	} else {
		goto L179
	}
L149:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 2, 1))) = uint8(v774)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 1, 1))) = uint8(v749)
	v783 = int32(base.Ui32(v749) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 1))) = uint8(v783)
	goto L152
L150:
	;
	v826 = int32(-132)
	goto L151
L151:
	;
	m.G0 = v771 + int32(112)
	goto L148
L152:
	;
	goto L155
L154:
	;
	goto L158
L155:
	;
	base.MemoryCopy(m, v771|int32(3), int32(15928792), int32(6))
	goto L157
L157:
	;
	goto L154
L158:
	;
	goto L161
L160:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(21)+v771)), 0, 1))) = uint8(v749)
	v799 = int32(22)
	if v749 != 0 {
		goto L164
	} else {
		goto L165
	}
L161:
	;
	base.MemoryCopy(m, int32(9)+v771, int32(15928924), int32(12))
	goto L163
L163:
	;
	goto L160
L164:
	;
	if v749 != 0 {
		goto L167
	} else {
		goto L168
	}
L165:
	;
	v803 = v799
	goto L166
L166:
	;
	v804 = F_wc_HKDF_Expand_ex(m, v750, v570+int32(165), v749, v771, v803, l0+int32(24), v749, v762, v765)
	mBase = m.M
	v805 = base.AtomicFence(m)
	if base.Ui32(int32(4)) <= base.Ui32(v803) {
		goto L170
	} else {
		goto L171
	}
L167:
	;
	base.MemoryCopy(m, v799+v771, v12, v749)
	goto L169
L168:
	;
	goto L169
L169:
	;
	v803 = v799 + v749
	goto L166
L170:
	;
	v809 = v803 & int32(-4)
	if v809 != 0 {
		goto L173
	} else {
		goto L174
	}
L171:
	;
	v815 = v803
	v816 = v771
	goto L172
L172:
	;
	if v815 == int32(0) {
		goto L176
	} else {
		goto L177
	}
L173:
	;
	base.MemoryFill(m, v771, int32(0), v809)
	goto L175
L174:
	;
	goto L175
L175:
	;
	v815 = v803 & int32(3)
	v816 = v809 + v771
	goto L172
L176:
	;
	v823 = base.AtomicFence(m)
	v826 = v804
	goto L151
L177:
	;
	if v815 == int32(0) {
		goto L176
	} else {
		goto L178
	}
L178:
	;
	base.MemoryFill(m, v816, int32(0), v815)
	goto L176
L179:
	;
	v836 = int32(0)
	goto L127
L180:
	;
	v839 = int32(-173)
	if l0 == int32(0) {
		v1822 = v839
		goto L10
	} else {
		goto L181
	}
L181:
	;
	v842 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v842 == int32(0) {
		v1822 = v839
		goto L10
	} else {
		goto L182
	}
L182:
	;
	v846 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v846 - int32(4) {
	case 0:
		goto L185
	case 1:
		goto L184
	default:
		v1822 = int32(-232)
		goto L10
	}
L183:
	;
	if v1023 != 0 {
		v1822 = v1023
		goto L10
	} else {
		goto L200
	}
L184:
	;
	v984 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v986 = v984 + int32(672)
	v989 = m.G0
	v991 = v989 - int32(224)
	m.G0 = v991
	v993 = int32(-173)
	if v986 == int32(0) {
		v1017 = v993
		goto L194
	} else {
		goto L195
	}
L185:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v853 = v851 + int32(556)
	v856 = m.G0
	v858 = v856 - int32(112)
	m.G0 = v858
	v860 = int32(-173)
	if v853 == int32(0) {
		v978 = v860
		goto L187
	} else {
		goto L188
	}
L186:
	;
	v1021 = int32(32)
	v1022 = int32(6)
	v1023 = v978
	goto L183
L187:
	;
	m.G0 = v858 + int32(112)
	goto L186
L188:
	;
	if v12 == int32(0) {
		v978 = v860
		goto L187
	} else {
		goto L189
	}
L189:
	;
	v865 = base.AtomicFence(m)
	base.MemoryCopy(m, v858, v853, int32(112))
	v868 = F_Sha256Final(m, v858)
	mBase = m.M
	if v868 == int32(0) {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	v871 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 0, 4)))
	v872 = int32(16)
	v875 = int32(-16711936)
	v877 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 0, 4))) = int32(base.Ui32((v871^base.I32_rotr(v871, v872))&v875)>>(uint(v877)%32)) ^ base.I32_rotr(v871, v877)
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 4, 4))) = int32(base.Ui32((v883^base.I32_rotr(v883, v872))&v875)>>(uint(v877)%32)) ^ base.I32_rotr(v883, v877)
	v895 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8))) = v895
	v897 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 8, 4))) = int32(base.Ui32((v897^base.I32_rotr(v897, v872))&v875)>>(uint(v877)%32)) ^ base.I32_rotr(v897, v877)
	v909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 12, 4))) = int32(base.Ui32((v909^base.I32_rotr(v909, v872))&v875)>>(uint(v877)%32)) ^ base.I32_rotr(v909, v877)
	v921 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v921
	v923 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 16, 4))) = int32(base.Ui32((v923^base.I32_rotr(v923, v872))&v875)>>(uint(v877)%32)) ^ base.I32_rotr(v923, v877)
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 20, 4))) = int32(base.Ui32((v935^base.I32_rotr(v935, v872))&v875)>>(uint(v877)%32)) ^ base.I32_rotr(v935, v877)
	v947 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 24, 4))) = int32(base.Ui32((v947^base.I32_rotr(v947, v872))&v875)>>(uint(v877)%32)) ^ base.I32_rotr(v947, v877)
	v959 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v858)), 28, 4))) = int32(base.Ui32((v959^base.I32_rotr(v959, v872))&v875)>>(uint(v877)%32)) ^ base.I32_rotr(v959, v877)
	base.Simd_p_fx145(m, v858, v12)
	goto L192
L191:
	;
	goto L192
L192:
	;
	v976 = base.AtomicFence(m)
	v978 = v868
	goto L187
L193:
	;
	v1021 = int32(48)
	v1022 = int32(7)
	v1023 = v1017
	goto L183
L194:
	;
	m.G0 = v991 + int32(224)
	goto L193
L195:
	;
	if v12 == int32(0) {
		v1017 = v993
		goto L194
	} else {
		goto L196
	}
L196:
	;
	v998 = base.AtomicFence(m)
	base.MemoryCopy(m, v991, v986, int32(224))
	v1001 = F_Sha512Final(m, v991)
	mBase = m.M
	if v1001 == int32(0) {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v1004 = int32(32)
	v1008 = int32(16)
	v1012 = int32(0)
	base.Simd_p_fx38(m, v991, v12)
	goto L199
L198:
	;
	goto L199
L199:
	;
	v1016 = base.AtomicFence(m)
	v1017 = v1001
	goto L194
L200:
	;
	v1034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v1037 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v1041 = m.G0
	v1043 = v1041 - int32(112)
	m.G0 = v1043
	v1046 = int32(18)
	if base.Ui32(v1021+int32(22)) <= base.Ui32(int32(111)) {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	if v1098 != 0 {
		v1822 = v1098
		goto L10
	} else {
		goto L232
	}
L202:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 2, 1))) = uint8(v1046)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 1, 1))) = uint8(v1021)
	v1055 = int32(base.Ui32(v1021) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1043)), 0, 1))) = uint8(v1055)
	goto L205
L203:
	;
	v1098 = int32(-132)
	goto L204
L204:
	;
	m.G0 = v1043 + int32(112)
	goto L201
L205:
	;
	goto L208
L207:
	;
	goto L211
L208:
	;
	base.MemoryCopy(m, v1043|int32(3), int32(15928792), int32(6))
	goto L210
L210:
	;
	goto L207
L211:
	;
	goto L214
L213:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(21)+v1043)), 0, 1))) = uint8(v1021)
	v1071 = int32(22)
	if v1021 != 0 {
		goto L217
	} else {
		goto L218
	}
L214:
	;
	base.MemoryCopy(m, int32(9)+v1043, int32(15928937), int32(12))
	goto L216
L216:
	;
	goto L213
L217:
	;
	if v1021 != 0 {
		goto L220
	} else {
		goto L221
	}
L218:
	;
	v1075 = v1071
	goto L219
L219:
	;
	v1076 = F_wc_HKDF_Expand_ex(m, v1022, v842+int32(165), v1021, v1043, v1075, l0+int32(72), v1021, v1034, v1037)
	mBase = m.M
	v1077 = base.AtomicFence(m)
	if base.Ui32(int32(4)) <= base.Ui32(v1075) {
		goto L223
	} else {
		goto L224
	}
L220:
	;
	base.MemoryCopy(m, v1071+v1043, v12, v1021)
	goto L222
L221:
	;
	goto L222
L222:
	;
	v1075 = v1071 + v1021
	goto L219
L223:
	;
	v1081 = v1075 & int32(-4)
	if v1081 != 0 {
		goto L226
	} else {
		goto L227
	}
L224:
	;
	v1087 = v1075
	v1088 = v1043
	goto L225
L225:
	;
	if v1087 == int32(0) {
		goto L229
	} else {
		goto L230
	}
L226:
	;
	base.MemoryFill(m, v1043, int32(0), v1081)
	goto L228
L227:
	;
	goto L228
L228:
	;
	v1087 = v1075 & int32(3)
	v1088 = v1081 + v1043
	goto L225
L229:
	;
	v1095 = base.AtomicFence(m)
	v1098 = v1076
	goto L204
L230:
	;
	if v1087 == int32(0) {
		goto L229
	} else {
		goto L231
	}
L231:
	;
	base.MemoryFill(m, v1088, int32(0), v1087)
	goto L229
L232:
	;
	v1307 = int32(0)
	goto L12
L233:
	;
	v1108 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v1108 - int32(4) {
	case 0:
		v1113 = int32(32)
		v1114 = int32(6)
		goto L236
	case 1:
		goto L237
	default:
		goto L11
	}
L234:
	;
	v1202 = int32(-173)
	goto L235
L235:
	;
	if base.Ui32(v28) < base.Ui32(int32(2)) {
		v1307 = v1202
		goto L12
	} else {
		goto L270
	}
L236:
	;
	v1115, v1115__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(48), v1115, v1115__h)
	base.Simd_p_v128_store(m, v12, int32(32), v7, v7__h)
	base.Simd_p_v128_store(m, v12, int32(16), v7, v7__h)
	v1122 = int32(0)
	base.Simd_p_v128_store(m, v12, v1122, v7, v7__h)
	v1126 = l0 + int32(24)
	v1134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v1141 = m.G0
	v1143 = v1141 - int32(112)
	m.G0 = v1143
	v1146 = int32(17)
	goto L239
L237:
	;
	v1113 = int32(48)
	v1114 = int32(7)
	goto L236
L238:
	;
	if v1176 != 0 {
		v1822 = v1176
		goto L10
	} else {
		goto L269
	}
L239:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143)), 2, 1))) = uint8(v1146)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143)), 1, 1))) = uint8(v1113)
	v1155 = int32(base.Ui32(v1113) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143)), 0, 1))) = uint8(v1155)
	goto L242
L241:
	;
	m.G0 = v1143 + int32(112)
	goto L238
L242:
	;
	goto L245
L244:
	;
	goto L248
L245:
	;
	base.MemoryCopy(m, v1143|int32(3), int32(15928792), int32(6))
	goto L247
L247:
	;
	goto L244
L248:
	;
	goto L251
L250:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(20)+v1143)), 0, 1))) = uint8(v1122)
	goto L255
L251:
	;
	base.MemoryCopy(m, int32(9)+v1143, int32(15928950), int32(11))
	goto L253
L253:
	;
	goto L250
L255:
	;
	goto L256
L256:
	;
	v1176 = F_wc_HKDF_Expand_ex(m, v1114, v1126, v1113, v1143, int32(21), v1126, v1113, v1134, v1137)
	mBase = m.M
	v1177 = base.AtomicFence(m)
	goto L260
L260:
	;
	v1181 = int32(20)
	goto L263
L262:
	;
	goto L267
L263:
	;
	base.MemoryFill(m, v1143, int32(0), v1181)
	goto L265
L265:
	;
	goto L262
L266:
	;
	v1195 = base.AtomicFence(m)
	goto L241
L267:
	;
	goto L268
L268:
	;
	base.MemoryFill(m, v1181+v1143, int32(0), int32(1))
	goto L266
L269:
	;
	v1202 = v1122
	goto L235
L270:
	;
	v1210 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v1210 - int32(4) {
	case 0:
		v1215 = int32(32)
		v1216 = int32(6)
		goto L271
	case 1:
		goto L272
	default:
		goto L11
	}
L271:
	;
	v1217, v1217__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(48), v1217, v1217__h)
	base.Simd_p_v128_store(m, v12, int32(32), v7, v7__h)
	base.Simd_p_v128_store(m, v12, int32(16), v7, v7__h)
	v1224 = int32(0)
	base.Simd_p_v128_store(m, v12, v1224, v7, v7__h)
	v1228 = l0 + int32(72)
	v1236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v1239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v1243 = m.G0
	v1245 = v1243 - int32(112)
	m.G0 = v1245
	v1248 = int32(17)
	goto L274
L272:
	;
	v1215 = int32(48)
	v1216 = int32(7)
	goto L271
L273:
	;
	if v1278 == int32(0) {
		v1307 = v1224
		goto L12
	} else {
		goto L304
	}
L274:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 2, 1))) = uint8(v1248)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 1, 1))) = uint8(v1215)
	v1257 = int32(base.Ui32(v1215) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1245)), 0, 1))) = uint8(v1257)
	goto L277
L276:
	;
	m.G0 = v1245 + int32(112)
	goto L273
L277:
	;
	goto L280
L279:
	;
	goto L283
L280:
	;
	base.MemoryCopy(m, v1245|int32(3), int32(15928792), int32(6))
	goto L282
L282:
	;
	goto L279
L283:
	;
	goto L286
L285:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(20)+v1245)), 0, 1))) = uint8(v1224)
	goto L290
L286:
	;
	base.MemoryCopy(m, int32(9)+v1245, int32(15928950), int32(11))
	goto L288
L288:
	;
	goto L285
L290:
	;
	goto L291
L291:
	;
	v1278 = F_wc_HKDF_Expand_ex(m, v1216, v1228, v1215, v1245, int32(21), v1228, v1215, v1236, v1239)
	mBase = m.M
	v1279 = base.AtomicFence(m)
	goto L295
L295:
	;
	v1283 = int32(20)
	goto L298
L297:
	;
	goto L302
L298:
	;
	base.MemoryFill(m, v1245, int32(0), v1283)
	goto L300
L300:
	;
	goto L297
L301:
	;
	v1297 = base.AtomicFence(m)
	goto L276
L302:
	;
	goto L303
L303:
	;
	base.MemoryFill(m, v1283+v1245, int32(0), int32(1))
	goto L301
L304:
	;
	v1822 = v1278
	goto L10
L305:
	;
	v1315 = v28 & int32(1)
	if v1315 != 0 {
		goto L306
	} else {
		goto L307
	}
L306:
	;
	v1316 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 498, 2))))
	v1319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v1319 - int32(4) {
	case 0:
		v1324 = int32(32)
		v1325 = int32(6)
		goto L309
	case 1:
		goto L310
	default:
		goto L11
	}
L307:
	;
	v1415 = int32(0)
	goto L308
L308:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v28) {
		goto L343
	} else {
		goto L344
	}
L309:
	;
	v1326, v1326__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(272), v1326, v1326__h)
	base.Simd_p_v128_store(m, v12, int32(256), v7, v7__h)
	base.Simd_p_v128_store(m, v12, int32(240), v7, v7__h)
	base.Simd_p_v128_store(m, v12, int32(224), v7, v7__h)
	v1343 = int32(0)
	v1346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v1349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v1353 = m.G0
	v1355 = v1353 - int32(112)
	m.G0 = v1355
	v1358 = int32(9)
	goto L312
L310:
	;
	v1324 = int32(48)
	v1325 = int32(7)
	goto L309
L311:
	;
	if v1388 != 0 {
		v1822 = v1388
		goto L10
	} else {
		goto L342
	}
L312:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 2, 1))) = uint8(v1358)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 1, 1))) = uint8(v1316)
	v1367 = int32(base.Ui32(v1316) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1355)), 0, 1))) = uint8(v1367)
	goto L315
L314:
	;
	m.G0 = v1355 + int32(112)
	goto L311
L315:
	;
	goto L318
L317:
	;
	goto L321
L318:
	;
	base.MemoryCopy(m, v1355|int32(3), int32(15928792), int32(6))
	goto L320
L320:
	;
	goto L317
L321:
	;
	goto L324
L323:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(12)+v1355)), 0, 1))) = uint8(v1343)
	goto L328
L324:
	;
	base.MemoryCopy(m, int32(9)+v1355, int32(15928807), int32(3))
	goto L326
L326:
	;
	goto L323
L328:
	;
	goto L329
L329:
	;
	v1388 = F_wc_HKDF_Expand_ex(m, v1325, l0+int32(24), v1324, v1355, int32(13), v12, v1316, v1346, v1349)
	mBase = m.M
	v1389 = base.AtomicFence(m)
	goto L333
L333:
	;
	v1393 = int32(12)
	goto L336
L335:
	;
	goto L340
L336:
	;
	base.MemoryFill(m, v1355, int32(0), v1393)
	goto L338
L338:
	;
	goto L335
L339:
	;
	v1407 = base.AtomicFence(m)
	goto L314
L340:
	;
	goto L341
L341:
	;
	base.MemoryFill(m, v1393+v1355, int32(0), int32(1))
	goto L339
L342:
	;
	v1414 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 498, 2))))
	v1415 = v1414
	goto L308
L343:
	;
	v1420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 498, 2))))
	v1423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v1423 - int32(4) {
	case 0:
		v1428 = int32(32)
		v1429 = int32(6)
		goto L346
	case 1:
		goto L347
	default:
		v1827 = v1415
		goto L9
	}
L344:
	;
	v1521 = v1415
	goto L345
L345:
	;
	if v1315 != 0 {
		goto L380
	} else {
		goto L381
	}
L346:
	;
	v1430, v1430__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(272), v1430, v1430__h)
	base.Simd_p_v128_store(m, v12, int32(256), v7, v7__h)
	base.Simd_p_v128_store(m, v12, int32(240), v7, v7__h)
	base.Simd_p_v128_store(m, v12, int32(224), v7, v7__h)
	v1448 = int32(0)
	v1451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v1454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v1458 = m.G0
	v1460 = v1458 - int32(112)
	m.G0 = v1460
	v1463 = int32(9)
	goto L349
L347:
	;
	v1428 = int32(48)
	v1429 = int32(7)
	goto L346
L348:
	;
	if v1493 != 0 {
		v1833 = v1415
		v1834 = v1493
		goto L8
	} else {
		goto L379
	}
L349:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1460)), 2, 1))) = uint8(v1463)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1460)), 1, 1))) = uint8(v1420)
	v1472 = int32(base.Ui32(v1420) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1460)), 0, 1))) = uint8(v1472)
	goto L352
L351:
	;
	m.G0 = v1460 + int32(112)
	goto L348
L352:
	;
	goto L355
L354:
	;
	goto L358
L355:
	;
	base.MemoryCopy(m, v1460|int32(3), int32(15928792), int32(6))
	goto L357
L357:
	;
	goto L354
L358:
	;
	goto L361
L360:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(12)+v1460)), 0, 1))) = uint8(v1448)
	goto L365
L361:
	;
	base.MemoryCopy(m, int32(9)+v1460, int32(15928807), int32(3))
	goto L363
L363:
	;
	goto L360
L365:
	;
	goto L366
L366:
	;
	v1493 = F_wc_HKDF_Expand_ex(m, v1429, l0+int32(72), v1428, v1460, int32(13), v1415+v12, v1420, v1451, v1454)
	mBase = m.M
	v1494 = base.AtomicFence(m)
	goto L370
L370:
	;
	v1498 = int32(12)
	goto L373
L372:
	;
	goto L377
L373:
	;
	base.MemoryFill(m, v1460, int32(0), v1498)
	goto L375
L375:
	;
	goto L372
L376:
	;
	v1512 = base.AtomicFence(m)
	goto L351
L377:
	;
	goto L378
L378:
	;
	base.MemoryFill(m, v1498+v1460, int32(0), int32(1))
	goto L376
L379:
	;
	v1519 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 498, 2))))
	v1521 = v1415 + v1519
	goto L345
L380:
	;
	v1525 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
	v1528 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v1528 - int32(4) {
	case 0:
		v1533 = int32(32)
		v1534 = int32(6)
		goto L383
	case 1:
		goto L384
	default:
		v1827 = v1521
		goto L9
	}
L381:
	;
	v1626 = v1521
	goto L382
L382:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v28) {
		goto L417
	} else {
		goto L418
	}
L383:
	;
	v1535, v1535__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(272), v1535, v1535__h)
	base.Simd_p_v128_store(m, v12, int32(256), v7, v7__h)
	base.Simd_p_v128_store(m, v12, int32(240), v7, v7__h)
	base.Simd_p_v128_store(m, v12, int32(224), v7, v7__h)
	v1553 = int32(0)
	v1556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v1559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v1563 = m.G0
	v1565 = v1563 - int32(112)
	m.G0 = v1565
	v1568 = int32(8)
	goto L386
L384:
	;
	v1533 = int32(48)
	v1534 = int32(7)
	goto L383
L385:
	;
	if v1598 != 0 {
		v1833 = v1521
		v1834 = v1598
		goto L8
	} else {
		goto L416
	}
L386:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565)), 2, 1))) = uint8(v1568)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565)), 1, 1))) = uint8(v1525)
	v1577 = int32(base.Ui32(v1525) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1565)), 0, 1))) = uint8(v1577)
	goto L389
L388:
	;
	m.G0 = v1565 + int32(112)
	goto L385
L389:
	;
	goto L392
L391:
	;
	goto L395
L392:
	;
	base.MemoryCopy(m, v1565|int32(3), int32(15928792), int32(6))
	goto L394
L394:
	;
	goto L391
L395:
	;
	goto L398
L397:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(11)+v1565)), 0, 1))) = uint8(v1553)
	goto L402
L398:
	;
	base.MemoryCopy(m, int32(9)+v1565, int32(15928811), int32(2))
	goto L400
L400:
	;
	goto L397
L402:
	;
	goto L403
L403:
	;
	v1598 = F_wc_HKDF_Expand_ex(m, v1534, l0+int32(24), v1533, v1565, int32(12), v1521+v12, v1525, v1556, v1559)
	mBase = m.M
	v1599 = base.AtomicFence(m)
	goto L407
L407:
	;
	goto L410
L409:
	;
	goto L413
L410:
	;
	base.MemoryFill(m, v1565, int32(0), int32(12))
	goto L412
L412:
	;
	goto L409
L413:
	;
	v1617 = base.AtomicFence(m)
	goto L388
L416:
	;
	v1624 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
	v1626 = v1521 + v1624
	goto L382
L417:
	;
	v1632 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
	v1635 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 1))))
	switch v1635 - int32(4) {
	case 0:
		v1640 = int32(32)
		v1641 = int32(6)
		goto L420
	case 1:
		goto L421
	default:
		v1827 = v1626
		goto L9
	}
L418:
	;
	v1733 = v1626
	goto L419
L419:
	;
	v1742 = l0 + int32(516)
	v1743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
	if v1743 == int32(0) {
		v1753 = v1742
		goto L455
	} else {
		goto L456
	}
L420:
	;
	v1642, v1642__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v12, int32(272), v1642, v1642__h)
	base.Simd_p_v128_store(m, v12, int32(256), v7, v7__h)
	base.Simd_p_v128_store(m, v12, int32(240), v7, v7__h)
	base.Simd_p_v128_store(m, v12, int32(224), v7, v7__h)
	v1660 = int32(0)
	v1663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(144))), 0, 4)))
	v1666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4484))), 0, 4)))
	v1670 = m.G0
	v1672 = v1670 - int32(112)
	m.G0 = v1672
	v1675 = int32(8)
	goto L423
L421:
	;
	v1640 = int32(48)
	v1641 = int32(7)
	goto L420
L422:
	;
	if v1705 != 0 {
		v1833 = v1626
		v1834 = v1705
		goto L8
	} else {
		goto L453
	}
L423:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1672)), 2, 1))) = uint8(v1675)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1672)), 1, 1))) = uint8(v1632)
	v1684 = int32(base.Ui32(v1632) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1672)), 0, 1))) = uint8(v1684)
	goto L426
L425:
	;
	m.G0 = v1672 + int32(112)
	goto L422
L426:
	;
	goto L429
L428:
	;
	goto L432
L429:
	;
	base.MemoryCopy(m, v1672|int32(3), int32(15928792), int32(6))
	goto L431
L431:
	;
	goto L428
L432:
	;
	goto L435
L434:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(11)+v1672)), 0, 1))) = uint8(v1660)
	goto L439
L435:
	;
	base.MemoryCopy(m, int32(9)+v1672, int32(15928811), int32(2))
	goto L437
L437:
	;
	goto L434
L439:
	;
	goto L440
L440:
	;
	v1705 = F_wc_HKDF_Expand_ex(m, v1641, l0+int32(72), v1640, v1672, int32(12), v1626+v12, v1632, v1663, v1666)
	mBase = m.M
	v1706 = base.AtomicFence(m)
	goto L444
L444:
	;
	goto L447
L446:
	;
	goto L450
L447:
	;
	base.MemoryFill(m, v1672, int32(0), int32(12))
	goto L449
L449:
	;
	goto L446
L450:
	;
	v1724 = base.AtomicFence(m)
	goto L425
L453:
	;
	v1731 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
	v1733 = v1626 + v1731
	goto L419
L454:
	;
	v1833 = v1733
	v1834 = int32(0)
	goto L8
L455:
	;
	v1754 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
	if v1754 == int32(2) {
		goto L459
	} else {
		goto L460
	}
L456:
	;
	v1746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1743)), 4, 4)))
	if v1746 != int32(1) {
		v1753 = v1742
		goto L455
	} else {
		goto L457
	}
L457:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1743)), 4, 4))) = int32(2)
	v1753 = v1743 + int32(56)
	goto L455
L458:
	;
	v1779 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 498, 2))))
	if v1777 != 0 {
		goto L472
	} else {
		goto L473
	}
L459:
	;
	v1777 = v28 & int32(1)
	v1778 = int32(0)
	goto L458
L460:
	;
	goto L461
L461:
	;
	v1760 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
	v1763 = v28 & int32(1)
	if v1763 != 0 {
		goto L462
	} else {
		goto L463
	}
L462:
	;
	if v1760 != 0 {
		goto L465
	} else {
		goto L466
	}
L463:
	;
	v1765 = int32(0)
	goto L464
L464:
	;
	if v28&int32(2) == int32(0) {
		v1777 = v1763
		v1778 = v1765
		goto L458
	} else {
		goto L468
	}
L465:
	;
	base.MemoryCopy(m, v1753, v12, v1760)
	goto L467
L466:
	;
	goto L467
L467:
	;
	v1765 = v1760
	goto L464
L468:
	;
	if v1760 != 0 {
		goto L469
	} else {
		goto L470
	}
L469:
	;
	base.MemoryCopy(m, v1753-int32(-64), v12+v1765, v1760)
	goto L471
L470:
	;
	goto L471
L471:
	;
	v1777 = v1763
	v1778 = v1765 + v1760
	goto L458
L472:
	;
	if v1779 != 0 {
		goto L475
	} else {
		goto L476
	}
L473:
	;
	v1785 = v1778
	goto L474
L474:
	;
	v1787 = v28 & int32(2)
	if v1787 != 0 {
		goto L478
	} else {
		goto L479
	}
L475:
	;
	base.MemoryCopy(m, v1753+int32(128), v12+v1778, v1779)
	goto L477
L476:
	;
	goto L477
L477:
	;
	v1785 = v1778 + v1779
	goto L474
L478:
	;
	if v1779 != 0 {
		goto L481
	} else {
		goto L482
	}
L479:
	;
	v1793 = v1785
	goto L480
L480:
	;
	v1794 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
	if v1777 != 0 {
		goto L484
	} else {
		goto L485
	}
L481:
	;
	base.MemoryCopy(m, v1753+int32(160), v12+v1785, v1779)
	goto L483
L482:
	;
	goto L483
L483:
	;
	v1793 = v1785 + v1779
	goto L480
L484:
	;
	if v1794 != 0 {
		goto L487
	} else {
		goto L488
	}
L485:
	;
	v1800 = v1793
	goto L486
L486:
	;
	if v1787 == int32(0) {
		goto L490
	} else {
		goto L491
	}
L487:
	;
	base.MemoryCopy(m, v1753+int32(192), v12+v1793, v1794)
	goto L489
L488:
	;
	goto L489
L489:
	;
	v1800 = v1793 + v1794
	goto L486
L490:
	;
	v1809 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
	if v1809 == int32(2) {
		goto L493
	} else {
		goto L494
	}
L491:
	;
	if v1794 == int32(0) {
		goto L490
	} else {
		goto L492
	}
L492:
	;
	base.MemoryCopy(m, v1753+int32(208), v12+v1800, v1794)
	goto L490
L493:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1753)), 224, 8))) = int64(0)
	goto L495
L494:
	;
	goto L495
L495:
	;
	goto L454
L496:
	;
	v1842 = v1833 & int32(524284)
	if v1842 != 0 {
		goto L499
	} else {
		goto L500
	}
L497:
	;
	v1848 = v12
	v1849 = v1833
	goto L498
L498:
	;
	if v1849 == int32(0) {
		v1858 = v1834
		goto L7
	} else {
		goto L502
	}
L499:
	;
	base.MemoryFill(m, v12, int32(0), v1842)
	goto L501
L500:
	;
	goto L501
L501:
	;
	v1848 = v1842 + v12
	v1849 = v1833 & int32(3)
	goto L498
L502:
	;
	if v1849 == int32(0) {
		v1858 = v1834
		goto L7
	} else {
		goto L503
	}
L503:
	;
	base.MemoryFill(m, v1848, int32(0), v1849)
	v1858 = v1834
	goto L7
}
func F_DhSetKey(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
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
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	if v12&int32(50331648) == int32(16777216) {
		v17 = int32(0)
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		v21 = F__DhSetKey(m, v11, v10, v9, v8, v7, v17, v17, v17, v20)
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			if v21 != 0 {
				v33 = v21
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4))) = v25 | int32(33554432)
				v33 = int32(0)
			}
			return v33
		}
	} else {
		v29 = F_wc_DhSetKey(m, v11, v10, v9, v8, v7)
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			if v29 != 0 {
				v33 = v29
			} else {
				v33 = int32(0)
			}
			return v33
		}
	}
}
func F_DoApplicationData(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
	if v8 == int32(0) {
		v11 = int32(-373)
		if l3 != 0 {
			v92 = v11
			return v92
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
			if v12 == int32(0) {
				v34 = F_SendAlert_ex(m, l0, int32(2), int32(10))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					return int32(-373)
				}
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
				v18 = F_SendAlert_ex(m, l0, v12, v15)
				mBase = m.M
				v21 = m.ExcPending
				if v21 != 0 {
					return int32(0)
				} else {
					if v18 == int32(0) {
						v34 = F_SendAlert_ex(m, l0, int32(2), int32(10))
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							return int32(-373)
						}
					} else {
						v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
						if v24 == int32(2) {
							v92 = v11
							return v92
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934602)
							return int32(-373)
						}
					}
				}
			}
		}
	} else {
		v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 476, 2))))
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
		v40 = v38 - v39
		if v40 < int32(0) {
			v43 = int32(-328)
			if l3 != 0 {
				v92 = v43
				return v92
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
				if v44 == int32(0) {
					v64 = F_SendAlert_ex(m, l0, int32(2), int32(10))
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
						return int32(0)
					} else {
						return int32(-328)
					}
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
					v50 = F_SendAlert_ex(m, l0, v44, v47)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						if v50 == int32(0) {
							v64 = F_SendAlert_ex(m, l0, int32(2), int32(10))
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
								return int32(0)
							} else {
								return int32(-328)
							}
						} else {
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
							if v54 == int32(2) {
								v92 = v43
								return v92
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(8589934602)
								return int32(-328)
							}
						}
					}
				}
			}
		} else {
			v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			if v39 != v38 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 316, 4))) = v40
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 312, 4))) = l1 + v68
				v74 = v68 + v40
			} else {
				v74 = v68
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v74 + v39
			v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
			if v77 == int32(0) {
				v92 = int32(0)
			} else {
				v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
				if v80 == int32(0) {
					v92 = int32(0)
				} else {
					v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 828, 1))))
					if v83 == int32(0) {
						v92 = int32(0)
					} else {
						v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 1))))
						if v87 != int32(16) {
							v92 = int32(-441)
						} else {
							v92 = int32(0)
						}
					}
				}
			}
			return v92
		}
	}
}
func F_DoFinished(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v69 int32
	_ = v69
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v108 int32
	_ = v108
	var v116 int32
	_ = v116
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int64
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	v8 = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v15&int32(524288) != 0 {
		v18 = int32(12)
	} else {
		v18 = int32(36)
	}
	if l3 != v18 {
		return int32(-328)
	} else {
		if l3 == l4 {
			if l5 != 0 {
				v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
				if v137 != 0 {
					if v15&int32(768) == int32(256) {
						v144 = int32(20)
					} else {
						v144 = int32(8)
					}
					v145 = v137 + v144
					v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v147 = l1 + v146
					v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 4))) = v148
					v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 8))) = v150
					v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
					v153 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 1, 1))) = uint8(v153)
				} else {
				}
				v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v157 + (v158 + l3)
				v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
				v164 = v162 & int32(32768)
				if v162&int32(768) == int32(256) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(2)
					v171 = int32(3850)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 2))) = uint16(v171)
					if v164 != 0 {
						return int32(0)
					} else {
						v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
						if v173 == int32(0) {
							v197 = v162
							v199 = int32(272)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v199)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v197<<(uint(int32(1))%32)&int32(65536) | v197&int32(-65537)
							return int32(0)
						} else {
							m.T0[v173].(func(*base.Module, int32, int32, int32))(m, l0, int32(4097), int32(1))
							mBase = m.M
							v181 = m.ExcPending
							if v181 != 0 {
								return int32(0)
							} else {
								v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
								v197 = v196
								v199 = int32(272)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v199)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v197<<(uint(int32(1))%32)&int32(65536) | v197&int32(-65537)
								return int32(0)
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(1)
					v184 = int32(3850)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 2))) = uint16(v184)
					if v164 == int32(0) {
						return int32(0)
					} else {
						v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
						if v188 == int32(0) {
							v197 = v162
							v199 = int32(272)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v199)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v197<<(uint(int32(1))%32)&int32(65536) | v197&int32(-65537)
							return int32(0)
						} else {
							m.T0[v188].(func(*base.Module, int32, int32, int32))(m, l0, int32(8193), int32(1))
							mBase = m.M
							v194 = m.ExcPending
							if v194 != 0 {
								return int32(0)
							} else {
								v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
								v197 = v196
								v199 = int32(272)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v199)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v197<<(uint(int32(1))%32)&int32(65536) | v197&int32(-65537)
								return int32(0)
							}
						}
					}
				}
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
				if base.Ui32(int32(4)) <= base.Ui32(l3) {
					v36 = l3 & int32(-4)
					v41 = l1 + v30
					v42 = v31
					v43, v43__h = 0x0, 0x0
					v44 = v36
					for {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
						v55, v55__h = base.Simd_p_fx235(m, v49^v50, v43, v43__h)
						v56 = int32(4)
						v61 = v44 - v56
						if v61 != 0 {
							v41 = v41 + v56
							v42 = v42 + v56
							v43, v43__h = v55, v55__h
							v44 = v61
							continue
						} else {
							break
						}
						break
					}
					v64, v64__h = base.Simd_p_fx236(m, v55, v55__h)
					__sv1, __sv1__h = base.Simd_p_fx222(m, v64, v64__h)
					v69 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
					if l3 == v36 {
						v116 = v69
					} else {
						v78 = v69
						v80 = v36
						v91 = v31 + v80
						v92 = l1 + (v80 + v30)
						v94 = v78
						v95 = l3 - v80
						for {
							v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
							v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
							v102 = v94 | (v99 ^ v100)
							v103 = int32(1)
							v108 = v95 - v103
							if v108 != 0 {
								v91 = v91 + v103
								v92 = v92 + v103
								v94 = v102
								v95 = v108
								continue
							} else {
								break
							}
							break
						}
						v116 = v102
					}
				} else {
					v78 = v8
					v80 = v8
					v91 = v31 + v80
					v92 = l1 + (v80 + v30)
					v94 = v78
					v95 = l3 - v80
					for {
						v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
						v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
						v102 = v94 | (v99 ^ v100)
						v103 = int32(1)
						v108 = v95 - v103
						if v108 != 0 {
							v91 = v91 + v103
							v92 = v92 + v103
							v94 = v102
							v95 = v108
							continue
						} else {
							break
						}
						break
					}
					v116 = v102
				}
				if v116 == int32(0) {
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
					if v137 != 0 {
						if v15&int32(768) == int32(256) {
							v144 = int32(20)
						} else {
							v144 = int32(8)
						}
						v145 = v137 + v144
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v147 = l1 + v146
						v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 4))) = v148
						v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 8))) = v150
						v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
						v153 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 1, 1))) = uint8(v153)
					} else {
					}
					v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v157 + (v158 + l3)
					v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					v164 = v162 & int32(32768)
					if v162&int32(768) == int32(256) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(2)
						v171 = int32(3850)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 2))) = uint16(v171)
						if v164 != 0 {
							return int32(0)
						} else {
							v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
							if v173 == int32(0) {
								v197 = v162
								v199 = int32(272)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v199)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v197<<(uint(int32(1))%32)&int32(65536) | v197&int32(-65537)
								return int32(0)
							} else {
								m.T0[v173].(func(*base.Module, int32, int32, int32))(m, l0, int32(4097), int32(1))
								mBase = m.M
								v181 = m.ExcPending
								if v181 != 0 {
									return int32(0)
								} else {
									v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									v197 = v196
									v199 = int32(272)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v199)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v197<<(uint(int32(1))%32)&int32(65536) | v197&int32(-65537)
									return int32(0)
								}
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(1)
						v184 = int32(3850)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 2))) = uint16(v184)
						if v164 == int32(0) {
							return int32(0)
						} else {
							v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
							if v188 == int32(0) {
								v197 = v162
								v199 = int32(272)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v199)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v197<<(uint(int32(1))%32)&int32(65536) | v197&int32(-65537)
								return int32(0)
							} else {
								m.T0[v188].(func(*base.Module, int32, int32, int32))(m, l0, int32(8193), int32(1))
								mBase = m.M
								v194 = m.ExcPending
								if v194 != 0 {
									return int32(0)
								} else {
									v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									v197 = v196
									v199 = int32(272)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v199)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v197<<(uint(int32(1))%32)&int32(65536) | v197&int32(-65537)
									return int32(0)
								}
							}
						}
					}
				} else {
					return int32(-304)
				}
			}
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			if base.Ui32(v23+(v24+l3)) <= base.Ui32(l4) {
				if l5 != 0 {
					v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
					if v137 != 0 {
						if v15&int32(768) == int32(256) {
							v144 = int32(20)
						} else {
							v144 = int32(8)
						}
						v145 = v137 + v144
						v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v147 = l1 + v146
						v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 4))) = v148
						v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 8))) = v150
						v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
						v153 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 1, 1))) = uint8(v153)
					} else {
					}
					v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v157 + (v158 + l3)
					v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
					v164 = v162 & int32(32768)
					if v162&int32(768) == int32(256) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(2)
						v171 = int32(3850)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 2))) = uint16(v171)
						if v164 != 0 {
							return int32(0)
						} else {
							v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
							if v173 == int32(0) {
								v197 = v162
								v199 = int32(272)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v199)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v197<<(uint(int32(1))%32)&int32(65536) | v197&int32(-65537)
								return int32(0)
							} else {
								m.T0[v173].(func(*base.Module, int32, int32, int32))(m, l0, int32(4097), int32(1))
								mBase = m.M
								v181 = m.ExcPending
								if v181 != 0 {
									return int32(0)
								} else {
									v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									v197 = v196
									v199 = int32(272)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v199)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v197<<(uint(int32(1))%32)&int32(65536) | v197&int32(-65537)
									return int32(0)
								}
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(1)
						v184 = int32(3850)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 2))) = uint16(v184)
						if v164 == int32(0) {
							return int32(0)
						} else {
							v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
							if v188 == int32(0) {
								v197 = v162
								v199 = int32(272)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v199)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v197<<(uint(int32(1))%32)&int32(65536) | v197&int32(-65537)
								return int32(0)
							} else {
								m.T0[v188].(func(*base.Module, int32, int32, int32))(m, l0, int32(8193), int32(1))
								mBase = m.M
								v194 = m.ExcPending
								if v194 != 0 {
									return int32(0)
								} else {
									v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
									v197 = v196
									v199 = int32(272)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v199)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v197<<(uint(int32(1))%32)&int32(65536) | v197&int32(-65537)
									return int32(0)
								}
							}
						}
					}
				} else {
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
					if base.Ui32(int32(4)) <= base.Ui32(l3) {
						v36 = l3 & int32(-4)
						v41 = l1 + v30
						v42 = v31
						v43, v43__h = 0x0, 0x0
						v44 = v36
						for {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
							v55, v55__h = base.Simd_p_fx235(m, v49^v50, v43, v43__h)
							v56 = int32(4)
							v61 = v44 - v56
							if v61 != 0 {
								v41 = v41 + v56
								v42 = v42 + v56
								v43, v43__h = v55, v55__h
								v44 = v61
								continue
							} else {
								break
							}
							break
						}
						v64, v64__h = base.Simd_p_fx236(m, v55, v55__h)
						__sv2, __sv2__h = base.Simd_p_fx222(m, v64, v64__h)
						v69 = base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, int32(0))
						if l3 == v36 {
							v116 = v69
						} else {
							v78 = v69
							v80 = v36
							v91 = v31 + v80
							v92 = l1 + (v80 + v30)
							v94 = v78
							v95 = l3 - v80
							for {
								v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
								v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
								v102 = v94 | (v99 ^ v100)
								v103 = int32(1)
								v108 = v95 - v103
								if v108 != 0 {
									v91 = v91 + v103
									v92 = v92 + v103
									v94 = v102
									v95 = v108
									continue
								} else {
									break
								}
								break
							}
							v116 = v102
						}
					} else {
						v78 = v8
						v80 = v8
						v91 = v31 + v80
						v92 = l1 + (v80 + v30)
						v94 = v78
						v95 = l3 - v80
						for {
							v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 1))))
							v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 1))))
							v102 = v94 | (v99 ^ v100)
							v103 = int32(1)
							v108 = v95 - v103
							if v108 != 0 {
								v91 = v91 + v103
								v92 = v92 + v103
								v94 = v102
								v95 = v108
								continue
							} else {
								break
							}
							break
						}
						v116 = v102
					}
					if v116 == int32(0) {
						v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
						if v137 != 0 {
							if v15&int32(768) == int32(256) {
								v144 = int32(20)
							} else {
								v144 = int32(8)
							}
							v145 = v137 + v144
							v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							v147 = l1 + v146
							v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 8, 4))) = v148
							v150 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 8))) = v150
							v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4504, 4)))
							v153 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 1, 1))) = uint8(v153)
						} else {
						}
						v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
						v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 792, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v157 + (v158 + l3)
						v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
						v164 = v162 & int32(32768)
						if v162&int32(768) == int32(256) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(2)
							v171 = int32(3850)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 2))) = uint16(v171)
							if v164 != 0 {
								return int32(0)
							} else {
								v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
								if v173 == int32(0) {
									v197 = v162
									v199 = int32(272)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v199)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v197<<(uint(int32(1))%32)&int32(65536) | v197&int32(-65537)
									return int32(0)
								} else {
									m.T0[v173].(func(*base.Module, int32, int32, int32))(m, l0, int32(4097), int32(1))
									mBase = m.M
									v181 = m.ExcPending
									if v181 != 0 {
										return int32(0)
									} else {
										v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
										v197 = v196
										v199 = int32(272)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v199)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v197<<(uint(int32(1))%32)&int32(65536) | v197&int32(-65537)
										return int32(0)
									}
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(1)
							v184 = int32(3850)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 825, 2))) = uint16(v184)
							if v164 == int32(0) {
								return int32(0)
							} else {
								v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
								if v188 == int32(0) {
									v197 = v162
									v199 = int32(272)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v199)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v197<<(uint(int32(1))%32)&int32(65536) | v197&int32(-65537)
									return int32(0)
								} else {
									m.T0[v188].(func(*base.Module, int32, int32, int32))(m, l0, int32(8193), int32(1))
									mBase = m.M
									v194 = m.ExcPending
									if v194 != 0 {
										return int32(0)
									} else {
										v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
										v197 = v196
										v199 = int32(272)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 827, 2))) = uint16(v199)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v197<<(uint(int32(1))%32)&int32(65536) | v197&int32(-65537)
										return int32(0)
									}
								}
							}
						}
					} else {
						return int32(-304)
					}
				}
			} else {
				return int32(-132)
			}
		}
	}
}
func F_DupCRL_list(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96, v96__h uint64
	_, _ = v96, v96__h
	var v99 int32
	_ = v99
	var v100, v100__h uint64
	_, _ = v100, v100__h
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106, v106__h uint64
	_, _ = v106, v106__h
	var v109 int32
	_ = v109
	var v110, v110__h uint64
	_, _ = v110, v110__h
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int64
	_ = v230
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v299 int32
	_ = v299
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	v2 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v2
	if l0 == v2 {
		v329 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v13 + int32(16)
	return v329
L2:
	;
	v21 = l0
	v29 = v13 + int32(12)
	goto L4
L3:
	;
	v257 = int32(0)
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	if v258 == v257 {
		v329 = v257
		goto L1
	} else {
		goto L83
	}
L4:
	;
	v32 = F_wolfSSL_Malloc(m, int32(308))
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4)))
	v329 = v246
	goto L1
L6:
	;
	return int32(0)
L7:
	;
	if v32 == int32(0) {
		goto L3
	} else {
		goto L8
	}
L8:
	;
	v38 = int32(0)
	base.MemoryFill(m, v32, v38, int32(308))
	v46 = F_pthread_mutex_init(m, v32+int32(16), v38)
	mBase = m.M
	goto L10
L9:
	;
	if v46 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L12
L12:
	;
	goto L9
L13:
	;
	F_wolfSSL_Free(m, v32)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L6
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v50 = int32(40)
	base.MemoryCopy(m, v32+v50, v21+v50, int32(268))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 248, 4)))
	v57 = int32(0)
	v60 = v56
	v63 = v57
	v65 = v57
	goto L18
L16:
	;
	goto L3
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 248, 4))) = v168
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 248, 4)))
	if v175 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L18:
	;
	if v60 == int32(0) {
		v168 = v63
		goto L17
	} else {
		goto L20
	}
L19:
	;
	v168 = int32(0)
	goto L17
L20:
	;
	v72 = F_wolfSSL_Malloc(m, int32(88))
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L6
	} else {
		goto L23
	}
L21:
	;
	goto L19
L22:
	;
	if v72 != 0 {
		v60 = v143
		v63 = v152
		v65 = v148
		goto L18
	} else {
		goto L50
	}
L23:
	;
	if v72 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	if v63 == int32(0) {
		goto L21
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v95 = int32(16)
	v99 = int32(0)
	base.Simd_p_fx42(m, v60, v72)
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 32, 4))) = v103
	v105 = int32(56)
	v109 = int32(40)
	base.Simd_p_fx860(m, v60, v72)
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 72, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 72, 1))) = uint8(v113)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 76, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 80, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 76, 4))) = v115
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 80, 4)))
	if v119 == v99 {
		goto L36
	} else {
		goto L37
	}
L27:
	;
	v82 = v63
	goto L28
L28:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 36, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 80, 4)))
	if v89 != 0 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v143 = v82
	v148 = v65
	v152 = int32(0)
	goto L22
L30:
	;
	F_wolfSSL_Free(m, v89)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L6
	} else {
		goto L33
	}
L31:
	;
	goto L32
L32:
	;
	F_wolfSSL_Free(m, v82)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L6
	} else {
		goto L34
	}
L33:
	;
	goto L32
L34:
	;
	if v88 != 0 {
		v82 = v88
		goto L28
	} else {
		goto L35
	}
L35:
	;
	goto L29
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 36, 4))) = int32(0)
	if v65 != 0 {
		goto L44
	} else {
		goto L45
	}
L37:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 84, 4)))
	if v122 == int32(0) {
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v125 = F_wolfSSL_Malloc(m, v122)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L6
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 80, 4))) = v125
	if v125 == int32(0) {
		goto L36
	} else {
		goto L40
	}
L40:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 84, 4)))
	if v130 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 80, 4)))
	base.MemoryCopy(m, v125, v131, v130)
	goto L43
L42:
	;
	goto L43
L43:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 84, 4))) = v133
	goto L36
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 36, 4))) = v72
	goto L46
L45:
	;
	goto L46
L46:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 36, 4)))
	if v63 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v141 = v63
	goto L49
L48:
	;
	v141 = v72
	goto L49
L49:
	;
	v143 = v140
	v148 = v72
	v152 = v141
	goto L22
L50:
	;
	goto L21
L51:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v181 = F_wolfSSL_X509_NAME_dup(m, v180)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L6
	} else {
		goto L55
	}
L52:
	;
	if v168 != 0 {
		goto L51
	} else {
		goto L53
	}
L53:
	;
	F_CRL_Entry_free(m, v32)
	mBase = m.M
	v179 = m.ExcPending
	if v179 != 0 {
		goto L6
	} else {
		goto L54
	}
L54:
	;
	goto L3
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4))) = v181
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v184 == int32(0) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 260, 4)))
	if v189 == int32(0) {
		goto L61
	} else {
		goto L62
	}
L57:
	;
	if v181 != 0 {
		goto L56
	} else {
		goto L58
	}
L58:
	;
	F_CRL_Entry_free(m, v32)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L6
	} else {
		goto L59
	}
L59:
	;
	goto L3
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v32
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	if v245 != 0 {
		v21 = v245
		v29 = v32 + int32(12)
		goto L4
	} else {
		goto L82
	}
L61:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 264, 4)))
	v193 = F_wolfSSL_Malloc(m, v192)
	mBase = m.M
	v194 = m.ExcPending
	if v194 != 0 {
		goto L6
	} else {
		goto L64
	}
L62:
	;
	goto L63
L63:
	;
	v230 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8))) = v230
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 264, 8))) = v230
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 276, 8))) = v230
	v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 304, 1))))
	v238 = v236 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 304, 1))) = uint8(v238)
	goto L60
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v193
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 268, 4)))
	v197 = F_wolfSSL_Malloc(m, v196)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L6
	} else {
		goto L65
	}
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4))) = v197
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 276, 4)))
	v201 = F_wolfSSL_Malloc(m, v200)
	mBase = m.M
	v202 = m.ExcPending
	if v202 != 0 {
		goto L6
	} else {
		goto L66
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 280, 4))) = v201
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	if v204 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 264, 4)))
	if v215 != 0 {
		goto L74
	} else {
		goto L75
	}
L68:
	;
	F_CRL_Entry_free(m, v32)
	mBase = m.M
	v214 = m.ExcPending
	if v214 != 0 {
		goto L6
	} else {
		goto L73
	}
L69:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	if v207 == int32(0) {
		goto L68
	} else {
		goto L70
	}
L70:
	;
	if v201 != 0 {
		goto L67
	} else {
		goto L71
	}
L71:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 276, 4)))
	if v210 == int32(0) {
		goto L67
	} else {
		goto L72
	}
L72:
	;
	goto L68
L73:
	;
	goto L3
L74:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	base.MemoryCopy(m, v204, v216, v215)
	goto L76
L75:
	;
	goto L76
L76:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 268, 4)))
	if v218 != 0 {
		goto L77
	} else {
		goto L78
	}
L77:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	base.MemoryCopy(m, v219, v220, v218)
	goto L79
L78:
	;
	goto L79
L79:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 276, 4)))
	if v222 == int32(0) {
		goto L60
	} else {
		goto L80
	}
L80:
	;
	if v222 == int32(0) {
		goto L60
	} else {
		goto L81
	}
L81:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 280, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 280, 4)))
	base.MemoryCopy(m, v227, v228, v222)
	goto L60
L82:
	;
	goto L5
L83:
	;
	v267 = v258
	goto L84
L84:
	;
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 12, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 248, 4)))
	if v272 != 0 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	v329 = v257
	goto L1
L86:
	;
	v274 = v272
	goto L89
L87:
	;
	goto L88
L88:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 4, 4)))
	if v299 != 0 {
		goto L97
	} else {
		goto L98
	}
L89:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 36, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 80, 4)))
	if v284 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L88
L91:
	;
	F_wolfSSL_Free(m, v284)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L6
	} else {
		goto L94
	}
L92:
	;
	goto L93
L93:
	;
	F_wolfSSL_Free(m, v274)
	mBase = m.M
	v288 = m.ExcPending
	if v288 != 0 {
		goto L6
	} else {
		goto L95
	}
L94:
	;
	goto L93
L95:
	;
	if v283 != 0 {
		v274 = v283
		goto L89
	} else {
		goto L96
	}
L96:
	;
	goto L90
L97:
	;
	F_wolfSSL_Free(m, v299)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L6
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 4)))
	if v302 != 0 {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	goto L99
L101:
	;
	F_wolfSSL_Free(m, v302)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L6
	} else {
		goto L104
	}
L102:
	;
	goto L103
L103:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 280, 4)))
	if v305 != 0 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	goto L103
L105:
	;
	F_wolfSSL_Free(m, v305)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L6
	} else {
		goto L108
	}
L106:
	;
	goto L107
L107:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 8, 4)))
	if v308 == int32(0) {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	goto L107
L109:
	;
	v323 = F_pthread_mutex_destroy(m, v267+int32(16))
	mBase = m.M
	goto L115
L110:
	;
	F_FreeX509Name(m, v308)
	mBase = m.M
	v312 = m.ExcPending
	if v312 != 0 {
		goto L6
	} else {
		goto L111
	}
L111:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 8, 4)))
	if v313 == int32(0) {
		goto L109
	} else {
		goto L112
	}
L112:
	;
	F_wolfSSL_Free(m, v313)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L6
	} else {
		goto L113
	}
L113:
	;
	goto L109
L114:
	;
	F_wolfSSL_Free(m, v267)
	mBase = m.M
	v326 = m.ExcPending
	if v326 != 0 {
		goto L6
	} else {
		goto L118
	}
L115:
	;
	goto L117
L117:
	;
	goto L114
L118:
	;
	if v271 != 0 {
		v267 = v271
		goto L84
	} else {
		goto L119
	}
L119:
	;
	goto L85
}
func F_delete_head_or_tail(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v182 int32
	_ = v182
	var v200 int32
	_ = v200
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v224 int32
	_ = v224
	var v230 int32
	_ = v230
	var v242 int32
	_ = v242
	var v250 int64
	_ = v250
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int64
	_ = v275
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v303 int64
	_ = v303
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v394 int32
	_ = v394
	v2 = l1
	v3 = l2
	v6 = int32(0)
	v12 = m.G0
	v14 = v12 + int32(-64)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1196, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1484, 4)))
	v26 = F_pagecache_read(m, v17, l0+int32(768), v2, v6, v6, v22, int32(4), v12+int32(-32))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 44, 1))) = uint8(base.B2i32(v26 != int32(0)))
	v36 = l0 + int32(512)
	v39 = F_insert_dynamic(m, v36, v12+int32(-32))
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if v26 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v14 - int32(-64)
	return v394
L5:
	;
	v43 = m.G1
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(368))), 0, 4)))
	goto L8
L6:
	;
	goto L7
L7:
	;
	v51 = int32(1)
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(1464))), 0, 4)))
	v65 = int32(-1)
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 1))))
	if base.Ui32(v66) <= base.Ui32(v3) {
		v230 = v65
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	F__ma_set_fatal_error(m, l0, v47)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v394 = int32(1)
	goto L4
L10:
	;
	if v230 < int32(0) {
		v394 = v51
		goto L4
	} else {
		goto L40
	}
L11:
	;
	goto L10
L12:
	;
	if base.Ui32(int32(base.Ui32(v54-int32(13))>>(uint(int32(2))%32))) < base.Ui32(v3) {
		v230 = v65
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v73 = v54 + v26
	v75 = v3 << (uint(int32(2)) % 32)
	v76 = v73 - v75
	v78 = v76 - int32(6)
	v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))))
	v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10, 2))))
	if v66-int32(1) == v3 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(-4))), 0, 4))) = v212
	v230 = v224
	goto L11
L15:
	;
	v205 = v200 + v79
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10, 2))) = uint16(v205)
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7, 1))))
	v209 = v207 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7, 1))) = uint8(v209)
	v212 = v205
	v224 = int32(0)
	goto L14
L16:
	;
	if v3 != 0 {
		goto L20
	} else {
		goto L21
	}
L17:
	;
	goto L18
L18:
	;
	v169 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 1))) = uint8(v169)
	v174 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73+(int32(-8)-v75))), 0, 1))) = uint8(v174)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76-int32(7))), 0, 1))) = uint8(v174)
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 9, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76-int32(5))), 0, 1))) = uint8(v182)
	if v182 != v169 {
		goto L37
	} else {
		goto L38
	}
L19:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 1))) = uint8(v147)
	v200 = v150
	goto L15
L20:
	;
	v86 = int32(4)
	v92 = v3
	v94 = int32(0) - v75
	v97 = v80 + v86
	goto L23
L21:
	;
	goto L22
L22:
	;
	v165 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7, 1))) = uint8(v165)
	v212 = v54
	v224 = int32(1)
	goto L14
L23:
	;
	v102 = v94 + (v73 - v86)
	v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))))
	if v103 != 0 {
		v147 = v92
		v150 = v97
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v147 != 0 {
		goto L19
	} else {
		goto L36
	}
L25:
	;
	goto L24
L26:
	;
	v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(1))), 0, 1))))
	if v106 != 0 {
		v147 = v92
		v150 = v97
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v108 = v102 + int32(2)
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	if v109 == int32(255) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v126 = int32(255)
	v127 = v125 & v126
	if v127 != v126 {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(3))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 9, 1))) = uint8(v114)
	v125 = v114
	goto L28
L30:
	;
	goto L31
L31:
	;
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(3))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73-v109<<(uint(int32(2))%32)-int32(5))), 0, 1))) = uint8(v123)
	v125 = v123
	goto L28
L32:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73-v127<<(uint(int32(2))%32)-int32(6))), 0, 1))) = uint8(v135)
	goto L34
L33:
	;
	goto L34
L34:
	;
	v137 = int32(4)
	v138 = v97 + v137
	v140 = v92 - int32(1)
	if v94-v137 < int32(-8) {
		v92 = v140
		v94 = v94 + v137
		v97 = v138
		goto L23
	} else {
		goto L35
	}
L35:
	;
	v147 = v140
	v150 = v138
	goto L25
L36:
	;
	goto L22
L37:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73-v182<<(uint(int32(2))%32)-int32(6))), 0, 1))) = uint8(v3)
	goto L39
L38:
	;
	goto L39
L39:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 9, 1))) = uint8(v3)
	v200 = v80
	goto L15
L40:
	;
	if v230 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1196, 4)))
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	if l4 != 0 {
		goto L56
	} else {
		goto L57
	}
L42:
	;
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1543, 1))))
	if v242 == int32(0) {
		goto L41
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v270 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 1543, 1))))
	if v270 != 0 {
		goto L51
	} else {
		goto L52
	}
L45:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 31, 1))) = uint8(v3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = int32(8)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 26, 4))) = uint32(v2)
	v250 = int64(base.Ui64(v2) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 30, 1))) = uint8(v250)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v12 + int32(-40)
	if l3 != 0 {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v259 = int32(6)
	goto L48
L47:
	;
	v259 = int32(7)
	goto L48
L48:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v266 = F_translog_write_record(m, v12+int32(-16), v259, v260, l0, int32(8), int32(3), v14, v12+int32(-40), int32(0))
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L1
	} else {
		goto L49
	}
L49:
	;
	if v266 == int32(0) {
		goto L41
	} else {
		goto L50
	}
L50:
	;
	v394 = v51
	goto L4
L51:
	;
	v271 = int32(7)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v271
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 26, 4))) = uint32(v2)
	v275 = int64(base.Ui64(v2) >> (uint(int64(32)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 30, 1))) = uint8(v275)
	v278 = v12 + int32(-40)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v278
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v289 = F_translog_write_record(m, v12+int32(-16), int32(9), v283, l0, v271, int32(3), v14, v278, int32(0))
	mBase = m.M
	v290 = m.ExcPending
	if v290 != 0 {
		goto L1
	} else {
		goto L54
	}
L52:
	;
	goto L53
L53:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 4)))
	v292 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 72, 2))))
	v294 = v292 | int32(128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 72, 2))) = uint16(v294)
	goto L41
L54:
	;
	if v289 != 0 {
		v394 = v51
		goto L4
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	v301 = int32(2)
	goto L58
L57:
	;
	v301 = int32(7)
	goto L58
L58:
	;
	v303 = int64(0)
	F_pagecache_unlock_by_link(m, v297, v298, v301, int32(0), v303, v303, int32(1))
	mBase = m.M
	if l4 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v309 = int32(6)
	goto L61
L60:
	;
	v309 = int32(5)
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 36, 4))) = v309
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 516, 4)))
	F_set_dynamic(m, v36, v12+int32(-32), v313-int32(1))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L1
	} else {
		goto L62
	}
L62:
	;
	if l3 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
	v384 = F__ma_bitmap_set(m, l0, v2, l3, v383)
	mBase = m.M
	v385 = m.ExcPending
	if v385 != 0 {
		goto L1
	} else {
		goto L74
	}
L64:
	;
	if v230 != 0 {
		goto L63
	} else {
		goto L65
	}
L65:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 900, 4)))
	v319 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 1))))
	v322 = v318 + v319 + int32(1)
	if base.Ui32(v322) < base.Ui32(int32(256)) {
		goto L63
	} else {
		goto L66
	}
L66:
	;
	v325 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 9, 1))))
	if v325 == int32(255) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4))) = int32(0)
	goto L63
L68:
	;
	v329 = v322 - int32(256)
	if v329 == int32(0) {
		goto L63
	} else {
		goto L69
	}
L69:
	;
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(1464))), 0, 4)))
	v338 = v329
	v344 = v325
	goto L70
L70:
	;
	v347 = int32(255)
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+v334-v344&v347<<(uint(int32(2))%32)-int32(5))), 0, 1))))
	if v354 == v347 {
		goto L67
	} else {
		goto L72
	}
L71:
	;
	goto L63
L72:
	;
	v358 = v338 - int32(1)
	if v358 != 0 {
		v338 = v358
		v344 = v354
		goto L70
	} else {
		goto L73
	}
L73:
	;
	goto L71
L74:
	;
	v394 = v384
	goto L4
}
func F_digest_to_binary(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	if l1 != int32(70) {
		if l1 == int32(0) {
			v14 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v14
			v58 = v14
			m.G0 = v8 + int32(32)
			return v58
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(70)
			F_my_printf_error(m, int32(1372), int32(8598921), int32(0), v8)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				v58 = int32(1)
				m.G0 = v8 + int32(32)
				return v58
			}
		}
	} else {
		v27 = int32(68)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v27
		v29 = int32(0)
		base.MemoryFill(m, l2, v29, v27)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = l2 + int32(24)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = l2 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = l2
		v43 = F_sscanf(m, l0, int32(8706451), v8+int32(16))
		mBase = m.M
		v44 = m.ExcPending
		if v44 != 0 {
			return int32(0)
		} else {
			if v43 <= int32(2) {
				v49 = int32(0)
				F_my_printf_error(m, int32(1372), int32(8592191), v49, v49)
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return int32(0)
				} else {
					v58 = int32(1)
					m.G0 = v8 + int32(32)
					return v58
				}
			} else {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v54 * int32(1000)
				v58 = v29
				m.G0 = v8 + int32(32)
				return v58
			}
		}
	}
}
func F_dirname_part(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	v12 = l1 - int32(1)
	v14 = l1
	goto L2
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v63 - l0
	return v21
L2:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
	if v15 != int32(47) {
		goto L6
	} else {
		goto L7
	}
L3:
	;
	if v53 == int32(47) {
		goto L24
	} else {
		goto L25
	}
L4:
	;
	goto L3
L5:
	;
	v12 = v54
	v14 = v14 + int32(1)
	goto L2
L6:
	;
	if v15 != 0 {
		v54 = v12
		goto L5
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	v54 = v14
	goto L5
L9:
	;
	v18 = int32(510)
	v21 = v12 - l1 + int32(1)
	if v18 <= v21 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v24 = v18
	goto L12
L11:
	;
	v24 = v21
	goto L12
L12:
	;
	if v24 != 0 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	if v46 == l0 {
		v63 = l0
		goto L1
	} else {
		goto L22
	}
L14:
	;
	goto L13
L15:
	;
	v26 = l0
	v27 = l1
	v28 = v24
	goto L18
L16:
	;
	v40 = l0
	goto L17
L17:
	;
	v44 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))) = uint8(v44)
	v46 = v40
	goto L14
L18:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))) = uint8(v30)
	if v30 == int32(0) {
		v46 = v26
		goto L14
	} else {
		goto L20
	}
L19:
	;
	v40 = v35
	goto L17
L20:
	;
	v34 = int32(1)
	v35 = v26 + v34
	v39 = v28 - v34
	if v39 != 0 {
		v26 = v35
		v27 = v27 + v34
		v28 = v39
		goto L18
	} else {
		goto L21
	}
L21:
	;
	goto L19
L22:
	;
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46-int32(1))), 0, 1))))
	if v53 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	v63 = v46
	goto L1
L24:
	;
	v63 = v46
	goto L1
L25:
	;
	goto L26
L26:
	;
	v59 = int32(47)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 2))) = uint16(v59)
	v63 = v46 + int32(1)
	goto L1
}
func F_dtoa(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v52 int64
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v70 float64
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v97 int64
	_ = v97
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v121 int32
	_ = v121
	var v129 int64
	_ = v129
	var v130 int32
	_ = v130
	var v141 float64
	_ = v141
	var v148 int32
	_ = v148
	var v151 float64
	_ = v151
	var v154 float64
	_ = v154
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 float64
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 float64
	_ = v239
	var v240 float64
	_ = v240
	var v242 float64
	_ = v242
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v278 float64
	_ = v278
	var v280 float64
	_ = v280
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v286 float64
	_ = v286
	var v290 int32
	_ = v290
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v328 float64
	_ = v328
	var v329 float64
	_ = v329
	var v331 int32
	_ = v331
	var v335 float64
	_ = v335
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v371 float64
	_ = v371
	var v373 float64
	_ = v373
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v379 float64
	_ = v379
	var v383 int32
	_ = v383
	var v421 int32
	_ = v421
	var v427 float64
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v438 float64
	_ = v438
	var v442 float64
	_ = v442
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v456 int32
	_ = v456
	var v458 float64
	_ = v458
	var v464 float64
	_ = v464
	var v466 float64
	_ = v466
	var v472 float64
	_ = v472
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v489 float64
	_ = v489
	var v509 float64
	_ = v509
	var v510 float64
	_ = v510
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v520 float64
	_ = v520
	var v522 float64
	_ = v522
	var v526 float64
	_ = v526
	var v533 int32
	_ = v533
	var v624 int32
	_ = v624
	var v633 float64
	_ = v633
	var v634 int32
	_ = v634
	var v639 float64
	_ = v639
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v646 int32
	_ = v646
	var v649 float64
	_ = v649
	var v660 int32
	_ = v660
	var v663 int32
	_ = v663
	var v673 float64
	_ = v673
	var v689 float64
	_ = v689
	var v691 int32
	_ = v691
	var v693 int32
	_ = v693
	var v697 float64
	_ = v697
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v723 float64
	_ = v723
	var v738 float64
	_ = v738
	var v752 int32
	_ = v752
	var v759 int32
	_ = v759
	var v777 int32
	_ = v777
	var v789 int32
	_ = v789
	var v813 int32
	_ = v813
	var v819 int32
	_ = v819
	var v823 int32
	_ = v823
	var v825 int32
	_ = v825
	var v828 int32
	_ = v828
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v836 int32
	_ = v836
	var v839 int32
	_ = v839
	var v843 int32
	_ = v843
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v850 int32
	_ = v850
	var v851 int32
	_ = v851
	var v864 int32
	_ = v864
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v880 int32
	_ = v880
	var v881 int32
	_ = v881
	var v882 int32
	_ = v882
	var v884 int32
	_ = v884
	var v889 int32
	_ = v889
	var v893 int32
	_ = v893
	var v896 int64
	_ = v896
	var v898 int32
	_ = v898
	var v903 int32
	_ = v903
	var v904 int32
	_ = v904
	var v908 int32
	_ = v908
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v911 int32
	_ = v911
	var v913 int32
	_ = v913
	var v915 int32
	_ = v915
	var v916 int32
	_ = v916
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v922 int32
	_ = v922
	var v926 int32
	_ = v926
	var v927 int32
	_ = v927
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v942 int32
	_ = v942
	var v943 int32
	_ = v943
	var v950 int32
	_ = v950
	var v956 int32
	_ = v956
	var v957 int32
	_ = v957
	var v958 int32
	_ = v958
	var v963 int32
	_ = v963
	var v964 int32
	_ = v964
	var v970 int32
	_ = v970
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v986 int32
	_ = v986
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v994 int32
	_ = v994
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v1003 int32
	_ = v1003
	var v1006 int32
	_ = v1006
	var v1009 int32
	_ = v1009
	var v1015 int32
	_ = v1015
	var v1018 int32
	_ = v1018
	var v1021 int32
	_ = v1021
	var v1025 int32
	_ = v1025
	var v1032 int32
	_ = v1032
	var v1037 int32
	_ = v1037
	var v1038 int32
	_ = v1038
	var v1039 int32
	_ = v1039
	var v1044 int32
	_ = v1044
	var v1045 int32
	_ = v1045
	var v1046 int32
	_ = v1046
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1053 int32
	_ = v1053
	var v1056 int32
	_ = v1056
	var v1057 int32
	_ = v1057
	var v1059 int32
	_ = v1059
	var v1061 int32
	_ = v1061
	var v1063 int32
	_ = v1063
	var v1074 int32
	_ = v1074
	var v1075 int32
	_ = v1075
	var v1100 int32
	_ = v1100
	var v1101 int32
	_ = v1101
	var v1102 int32
	_ = v1102
	var v1147 int32
	_ = v1147
	var v1148 int32
	_ = v1148
	var v1153 int32
	_ = v1153
	var v1154 int32
	_ = v1154
	var v1197 int32
	_ = v1197
	var v1199 int32
	_ = v1199
	var v1201 int32
	_ = v1201
	var v1209 int32
	_ = v1209
	var v1229 int32
	_ = v1229
	var v1230 int32
	_ = v1230
	var v1231 int32
	_ = v1231
	var v1232 int32
	_ = v1232
	var v1234 int32
	_ = v1234
	var v1236 int32
	_ = v1236
	var v1238 int32
	_ = v1238
	var v1249 int32
	_ = v1249
	var v1250 int32
	_ = v1250
	var v1275 int32
	_ = v1275
	var v1276 int32
	_ = v1276
	var v1277 int32
	_ = v1277
	var v1288 int32
	_ = v1288
	var v1289 int32
	_ = v1289
	var v1290 int32
	_ = v1290
	var v1291 int32
	_ = v1291
	var v1294 int32
	_ = v1294
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1303 int32
	_ = v1303
	var v1309 int32
	_ = v1309
	var v1313 int32
	_ = v1313
	var v1314 int32
	_ = v1314
	var v1315 int32
	_ = v1315
	var v1318 int32
	_ = v1318
	var v1319 int32
	_ = v1319
	var v1320 int32
	_ = v1320
	var v1325 int32
	_ = v1325
	var v1332 int32
	_ = v1332
	var v1336 int32
	_ = v1336
	var v1337 int32
	_ = v1337
	var v1345 int32
	_ = v1345
	var v1346 int32
	_ = v1346
	var v1351 int32
	_ = v1351
	var v1354 int32
	_ = v1354
	var v1363 int32
	_ = v1363
	var v1365 int32
	_ = v1365
	var v1368 int32
	_ = v1368
	var v1377 int32
	_ = v1377
	var v1385 int32
	_ = v1385
	var v1386 int32
	_ = v1386
	var v1389 int32
	_ = v1389
	var v1390 int32
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1393 int32
	_ = v1393
	var v1394 int32
	_ = v1394
	var v1395 int32
	_ = v1395
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1398 int32
	_ = v1398
	var v1400 int32
	_ = v1400
	var v1401 int32
	_ = v1401
	var v1404 int64
	_ = v1404
	var v1413 int32
	_ = v1413
	var v1414 int32
	_ = v1414
	var v1427 int64
	_ = v1427
	var v1433 int64
	_ = v1433
	var v1438 int64
	_ = v1438
	var v1439 int64
	_ = v1439
	var v1441 int64
	_ = v1441
	var v1445 int64
	_ = v1445
	var v1447 int32
	_ = v1447
	var v1449 int64
	_ = v1449
	var v1456 int32
	_ = v1456
	var v1458 int32
	_ = v1458
	var v1459 int32
	_ = v1459
	var v1461 int32
	_ = v1461
	var v1462 int32
	_ = v1462
	var v1471 int32
	_ = v1471
	var v1480 int32
	_ = v1480
	var v1496 int32
	_ = v1496
	var v1498 int32
	_ = v1498
	var v1500 int32
	_ = v1500
	var v1518 int32
	_ = v1518
	var v1548 int32
	_ = v1548
	var v1551 int32
	_ = v1551
	var v1567 int32
	_ = v1567
	var v1571 int32
	_ = v1571
	var v1572 int32
	_ = v1572
	var v1575 int32
	_ = v1575
	var v1606 int32
	_ = v1606
	var v1608 int32
	_ = v1608
	var v1612 int32
	_ = v1612
	var v1616 int32
	_ = v1616
	var v1620 int32
	_ = v1620
	var v1621 int32
	_ = v1621
	var v1629 int32
	_ = v1629
	var v1630 int32
	_ = v1630
	var v1662 int32
	_ = v1662
	var v1663 int32
	_ = v1663
	var v1676 int64
	_ = v1676
	var v1687 int64
	_ = v1687
	var v1688 int64
	_ = v1688
	var v1690 int64
	_ = v1690
	var v1692 int32
	_ = v1692
	var v1699 int32
	_ = v1699
	var v1702 int32
	_ = v1702
	var v1703 int32
	_ = v1703
	var v1706 int32
	_ = v1706
	var v1707 int32
	_ = v1707
	var v1708 int32
	_ = v1708
	var v1720 int32
	_ = v1720
	var v1726 int32
	_ = v1726
	var v1745 int32
	_ = v1745
	var v1747 int32
	_ = v1747
	var v1749 int32
	_ = v1749
	var v1764 int32
	_ = v1764
	var v1797 int32
	_ = v1797
	var v1804 int32
	_ = v1804
	var v1816 int32
	_ = v1816
	var v1817 int32
	_ = v1817
	var v1818 int32
	_ = v1818
	var v1820 int32
	_ = v1820
	var v1822 int32
	_ = v1822
	var v1833 int32
	_ = v1833
	var v1834 int32
	_ = v1834
	var v1859 int32
	_ = v1859
	var v1860 int32
	_ = v1860
	var v1861 int32
	_ = v1861
	var v1866 int32
	_ = v1866
	var v1873 int32
	_ = v1873
	var v1905 int32
	_ = v1905
	var v1906 int32
	_ = v1906
	var v1907 int32
	_ = v1907
	var v1909 int32
	_ = v1909
	var v1910 int32
	_ = v1910
	var v1911 int32
	_ = v1911
	var v1912 int32
	_ = v1912
	var v1914 int32
	_ = v1914
	var v1916 int32
	_ = v1916
	var v1927 int32
	_ = v1927
	var v1928 int32
	_ = v1928
	var v1953 int32
	_ = v1953
	var v1954 int32
	_ = v1954
	var v1955 int32
	_ = v1955
	var v1960 int32
	_ = v1960
	var v1972 int32
	_ = v1972
	var v1997 int32
	_ = v1997
	var v1999 int32
	_ = v1999
	var v2004 int32
	_ = v2004
	var v2008 int32
	_ = v2008
	var v2011 int64
	_ = v2011
	var v2013 int32
	_ = v2013
	var v2018 int32
	_ = v2018
	var v2019 int32
	_ = v2019
	var v2024 int32
	_ = v2024
	var v2025 int32
	_ = v2025
	var v2034 int32
	_ = v2034
	var v2040 int32
	_ = v2040
	var v2043 int32
	_ = v2043
	var v2044 int32
	_ = v2044
	var v2049 int32
	_ = v2049
	var v2057 int32
	_ = v2057
	var v2058 int32
	_ = v2058
	var v2062 int32
	_ = v2062
	var v2063 int32
	_ = v2063
	var v2064 int32
	_ = v2064
	var v2065 int32
	_ = v2065
	var v2067 int32
	_ = v2067
	var v2069 int32
	_ = v2069
	var v2073 int32
	_ = v2073
	var v2074 int32
	_ = v2074
	var v2079 int32
	_ = v2079
	var v2080 int32
	_ = v2080
	var v2081 int32
	_ = v2081
	var v2086 int32
	_ = v2086
	var v2096 int32
	_ = v2096
	var v2102 int32
	_ = v2102
	var v2114 int32
	_ = v2114
	var v2115 int32
	_ = v2115
	var v2124 int32
	_ = v2124
	var v2125 int32
	_ = v2125
	var v2130 int32
	_ = v2130
	var v2136 int32
	_ = v2136
	var v2142 int32
	_ = v2142
	var v2143 int32
	_ = v2143
	var v2149 int32
	_ = v2149
	var v2150 int32
	_ = v2150
	var v2155 int32
	_ = v2155
	var v2156 int32
	_ = v2156
	var v2161 int32
	_ = v2161
	var v2162 int32
	_ = v2162
	var v2163 int32
	_ = v2163
	var v2164 int32
	_ = v2164
	var v2170 int32
	_ = v2170
	var v2171 int32
	_ = v2171
	var v2175 int32
	_ = v2175
	var v2176 int32
	_ = v2176
	var v2177 int32
	_ = v2177
	var v2178 int32
	_ = v2178
	var v2180 int32
	_ = v2180
	var v2182 int32
	_ = v2182
	var v2186 int32
	_ = v2186
	var v2187 int32
	_ = v2187
	var v2192 int32
	_ = v2192
	var v2193 int32
	_ = v2193
	var v2194 int32
	_ = v2194
	var v2199 int32
	_ = v2199
	var v2209 int32
	_ = v2209
	var v2215 int32
	_ = v2215
	var v2223 int32
	_ = v2223
	var v2224 int32
	_ = v2224
	var v2226 int32
	_ = v2226
	var v2239 int32
	_ = v2239
	var v2264 int32
	_ = v2264
	var v2265 int32
	_ = v2265
	var v2269 int32
	_ = v2269
	var v2273 int32
	_ = v2273
	var v2276 int32
	_ = v2276
	var v2293 int32
	_ = v2293
	var v2310 int32
	_ = v2310
	var v2312 int32
	_ = v2312
	var v2320 int32
	_ = v2320
	var v2321 float64
	_ = v2321
	var v2335 int32
	_ = v2335
	var v2336 int32
	_ = v2336
	var v2337 int32
	_ = v2337
	var v2339 int32
	_ = v2339
	var v2357 int32
	_ = v2357
	var v2359 int32
	_ = v2359
	var v2374 int32
	_ = v2374
	var v2375 int32
	_ = v2375
	var v2376 int32
	_ = v2376
	var v2400 int32
	_ = v2400
	var v2406 int32
	_ = v2406
	var v2409 int32
	_ = v2409
	var v2410 int32
	_ = v2410
	var v2411 int32
	_ = v2411
	var v2413 int32
	_ = v2413
	var v2431 int32
	_ = v2431
	var v2433 int32
	_ = v2433
	var v2438 int32
	_ = v2438
	var v2442 int32
	_ = v2442
	var v2445 int64
	_ = v2445
	var v2447 int32
	_ = v2447
	var v2452 int32
	_ = v2452
	var v2453 int32
	_ = v2453
	var v2459 int32
	_ = v2459
	var v2460 int32
	_ = v2460
	var v2472 int32
	_ = v2472
	var v2476 int32
	_ = v2476
	var v2479 int64
	_ = v2479
	var v2481 int32
	_ = v2481
	var v2486 int32
	_ = v2486
	var v2487 int32
	_ = v2487
	var v2490 int32
	_ = v2490
	var v2491 int32
	_ = v2491
	var v2493 int32
	_ = v2493
	var v2494 int32
	_ = v2494
	var v2503 int32
	_ = v2503
	var v2507 int32
	_ = v2507
	var v2510 int64
	_ = v2510
	var v2512 int32
	_ = v2512
	var v2517 int32
	_ = v2517
	var v2518 int32
	_ = v2518
	var v2528 int32
	_ = v2528
	var v2538 float64
	_ = v2538
	var v2561 int32
	_ = v2561
	var v2564 int32
	_ = v2564
	var v2568 int32
	_ = v2568
	var v2586 int32
	_ = v2586
	var v2588 int32
	_ = v2588
	var v2593 int32
	_ = v2593
	var v2597 int32
	_ = v2597
	var v2600 int64
	_ = v2600
	var v2602 int32
	_ = v2602
	var v2608 int32
	_ = v2608
	var v2611 int32
	_ = v2611
	var v2622 int32
	_ = v2622
	var v2623 int32
	_ = v2623
	v8 = int32(0)
	v29, v29__h = 0x0, 0x0
	v33 = m.G0
	v35 = v33 - int32(96)
	m.G0 = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = l6 + int32(1840)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = l6
	base.Simd_p_v128_store(m, v35, int32(16), v29, v29__h)
	base.Simd_p_v128_store(m, v35, int32(32), v29, v29__h)
	base.Simd_p_v128_store(m, v35, int32(48), v29, v29__h)
	base.Simd_p_v128_store(m, v35, int32(64), v29, v29__h)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 8))) = l0
	v52 = base.I64_reinterpret_f64(l0)
	v55 = base.I32_wrap_i64(int64(base.Ui64(v52) >> (uint(int64(32)) % 64)))
	if v52 < int64(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v59 = v55 & int32(2147483647)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 84, 4))) = v59
	v62 = v59
	v63 = int32(1)
	goto L3
L2:
	;
	v62 = v55
	v63 = v8
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v63
	v65 = int32(2146435072)
	if v62&v65 == v65 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v2623
	m.G0 = v35 + int32(96)
	return v2622
L5:
	;
	v88 = F_d2b(m, v35+int32(80), v35+int32(88), v35+int32(92), v35+int32(4))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v74 = int32(9999)
	goto L8
L7:
	;
	v70 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 8)))
	if base.F64_ne(v70, float64(0)) != 0 {
		goto L5
	} else {
		goto L9
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v74
	v76 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 2))) = uint16(v76)
	v2622 = l6
	v2623 = l6 + int32(1)
	goto L4
L9:
	;
	v74 = int32(1)
	goto L8
L10:
	;
	return int32(0)
L11:
	;
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 84, 4)))
	v96 = int32(base.Ui32(v92)>>(uint(int32(20))%32)) & int32(2047)
	if v96 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v141 = base.F64_add(base.F64_mul(base.F64_convert_i32_s(v130), float64(0.301029995663981)), base.F64_add(base.F64_mul(base.F64_add(base.F64_reinterpret_i64(v129), float64(-1.5)), float64(0.289529654602168)), float64(0.1760912590558)))
	v148 = base.I32_trunc_sat_f64_s(v141) - base.F64_ne(v141, base.F64_trunc(v141))&base.F64_lt(v141, float64(0))
	if base.Ui32(int32(22)) < base.Ui32(v148) {
		v160 = v148
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 8)))
	v129 = v97&int64(4503599627370495) | int64(4607182418800017408)
	v130 = v96 - int32(1023)
	goto L12
L14:
	;
	goto L15
L15:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 88, 4)))
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 92, 4)))
	v106 = v104 + v105
	if int32(-1041) <= v106 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v129 = base.I64_reinterpret_f64(base.F64_convert_i32_u(v121)) - int64(139611588448485376)
	v130 = v106 - int32(1)
	goto L12
L17:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 4)))
	v121 = v92<<(uint(int32(-1010)-v106)%32) | int32(base.Ui32(v112)>>(uint(v106+int32(1042))%32))
	goto L16
L18:
	;
	goto L19
L19:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 4)))
	v121 = v117 << (uint(int32(-1042)-v106) % 32)
	goto L16
L20:
	;
	v161 = int32(0)
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 92, 4)))
	v166 = v163 + (v130 ^ int32(-1))
	v169 = base.B2i32(v161 <= v166)
	if v161 <= v166 {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	v151 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 8)))
	v154 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148<<(uint(int32(3))%32))), 8963632, 8)))
	if base.F64_lt(v151, v154) == int32(0) {
		v160 = v148
		goto L20
	} else {
		goto L22
	}
L22:
	;
	v160 = v148 - int32(1)
	goto L20
L23:
	;
	v170 = v161
	goto L25
L24:
	;
	v170 = v161 - v166
	goto L25
L25:
	;
	if v161 <= v166 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v172 = v166
	goto L28
L27:
	;
	v172 = int32(0)
	goto L28
L28:
	;
	if int32(0) <= v160 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if l1 != int32(5) {
		goto L34
	} else {
		goto L35
	}
L30:
	;
	v180 = v172 + v160
	v181 = v170
	v182 = v160
	v183 = int32(0)
	goto L29
L31:
	;
	goto L32
L32:
	;
	v180 = v172
	v181 = v170 - v160
	v182 = v8
	v183 = int32(0) - v160
	goto L29
L33:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	v206 = v201 + (v198+int32(3))&int32(2147483644)
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	if base.Ui32(v206) <= base.Ui32(v207) {
		goto L44
	} else {
		goto L45
	}
L34:
	;
	v186 = int32(1)
	if l2 <= v186 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	v190 = int32(1)
	v191 = l2 + v160
	v193 = v191 + v190
	if v193 <= v190 {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	v189 = v186
	goto L39
L38:
	;
	v189 = l2
	goto L39
L39:
	;
	v197 = v189
	v198 = v189
	v199 = v189
	v200 = v189
	goto L33
L40:
	;
	v196 = v190
	goto L42
L41:
	;
	v196 = v193
	goto L42
L42:
	;
	v197 = l2
	v198 = v196
	v199 = v193
	v200 = v191
	goto L33
L43:
	;
	v215 = v35 + int32(16)
	if base.Ui32(v199) <= base.Ui32(int32(14)) {
		goto L57
	} else {
		goto L58
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = v206
	v212 = v201
	v213 = v206
	goto L43
L45:
	;
	goto L46
L46:
	;
	v210 = F___wrap_malloc(m, v198)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L10
	} else {
		goto L47
	}
L47:
	;
	v212 = v210
	v213 = v201
	goto L43
L48:
	;
	v2586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if base.Ui32(v2586) <= base.Ui32(v2564) {
		goto L490
	} else {
		goto L491
	}
L49:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 8))) = v2538
	v2561 = v2528
	v2564 = v88
	v2568 = v160
	goto L48
L50:
	;
	v2431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if base.Ui32(v2431) <= base.Ui32(v2410) {
		goto L459
	} else {
		goto L460
	}
L51:
	;
	v2400 = int32(0)
	v2406 = v212
	v2409 = v2374
	v2410 = v2375
	v2411 = v2376
	v2413 = v197 ^ int32(-1)
	goto L50
L52:
	;
	v2357 = int32(49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))) = uint8(v2357)
	v2359 = int32(1)
	v2400 = int32(0)
	v2406 = v212 + v2359
	v2409 = v2335
	v2410 = v2336
	v2411 = v2337
	v2413 = v2339 + v2359
	goto L50
L53:
	;
	if v199 < int32(0) {
		goto L453
	} else {
		goto L454
	}
L54:
	;
	if v96 != 0 {
		goto L130
	} else {
		goto L131
	}
L55:
	;
	v777 = int32(1)
	v789 = v752 - v777
	goto L126
L56:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 8))) = v472
	v752 = v479
	v759 = v429
	goto L55
L57:
	;
	v218 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 8)))
	if int32(0) < v160 {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	goto L59
L59:
	;
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 88, 4)))
	if int32(14) < v160 {
		goto L54
	} else {
		goto L109
	}
L60:
	;
	if base.Ui32(v148) < base.Ui32(int32(23)) {
		goto L89
	} else {
		goto L90
	}
L61:
	;
	v222 = int32(base.Ui32(v160) >> (uint(int32(4)) % 32))
	v223 = int32(3)
	if v160&int32(256) == int32(0) {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	goto L63
L63:
	;
	v319 = int32(2)
	if v160 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L64:
	;
	v240 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160&int32(15)<<(uint(v223)%32))), 8963632, 8)))
	if v238 != 0 {
		goto L68
	} else {
		goto L69
	}
L65:
	;
	v237 = int32(2)
	v238 = v222
	v239 = v218
	goto L64
L66:
	;
	goto L67
L67:
	;
	v237 = v223
	v238 = v222 & int32(15)
	v239 = base.F64_div(v218, float64(1e+256))
	goto L64
L68:
	;
	v242 = v240
	v246 = v237
	v249 = v238
	v250 = int32(8963824)
	goto L71
L69:
	;
	v286 = v240
	v290 = v237
	goto L70
L70:
	;
	v379 = base.F64_div(v239, v286)
	v383 = v290
	goto L60
L71:
	;
	if v249&int32(1) != 0 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v286 = v280
	v290 = v281
	goto L70
L73:
	;
	v278 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 8)))
	v280 = base.F64_mul(v242, v278)
	v281 = v246 + int32(1)
	goto L75
L74:
	;
	v280 = v242
	v281 = v246
	goto L75
L75:
	;
	v285 = int32(base.Ui32(v249) >> (uint(int32(1)) % 32))
	if v285 != 0 {
		v242 = v280
		v246 = v281
		v249 = v285
		v250 = v250 + int32(8)
		goto L71
	} else {
		goto L76
	}
L76:
	;
	goto L72
L77:
	;
	v379 = v218
	v383 = v319
	goto L60
L78:
	;
	goto L79
L79:
	;
	v322 = int32(0)
	v323 = v322 - v160
	v328 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323&int32(15)<<(uint(int32(3))%32))), 8963632, 8)))
	v329 = base.F64_mul(v218, v328)
	v331 = int32(base.Ui32(v323) >> (uint(int32(4)) % 32))
	if v331 == v322 {
		v379 = v329
		v383 = v319
		goto L60
	} else {
		goto L80
	}
L80:
	;
	v335 = v329
	v339 = v319
	v342 = v331
	v343 = int32(8963824)
	goto L81
L81:
	;
	if v342&int32(1) != 0 {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v379 = v373
	v383 = v374
	goto L60
L83:
	;
	v371 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 8)))
	v373 = base.F64_mul(v371, v335)
	v374 = v339 + int32(1)
	goto L85
L84:
	;
	v373 = v335
	v374 = v339
	goto L85
L85:
	;
	v378 = int32(base.Ui32(v342) >> (uint(int32(1)) % 32))
	if v378 != 0 {
		v335 = v373
		v339 = v374
		v342 = v378
		v343 = v343 + int32(8)
		goto L81
	} else {
		goto L86
	}
L86:
	;
	goto L82
L87:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 8))) = v218
	goto L59
L88:
	;
	v438 = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_add(base.F64_mul(base.F64_convert_i32_s(v428), v427), float64(7))) - int64(234187180623265792))
	if v430 == int32(0) {
		goto L94
	} else {
		goto L95
	}
L89:
	;
	v427 = v379
	v428 = v383
	v429 = v160
	v430 = v199
	goto L88
L90:
	;
	if base.F64_lt(v379, float64(1)) == int32(0) {
		goto L89
	} else {
		goto L91
	}
L91:
	;
	if v199 == int32(0) {
		goto L89
	} else {
		goto L92
	}
L92:
	;
	if v200 <= int32(0) {
		goto L87
	} else {
		goto L93
	}
L93:
	;
	v421 = int32(1)
	v427 = base.F64_mul(v379, float64(10))
	v428 = v383 + v421
	v429 = v160 - v421
	v430 = v200
	goto L88
L94:
	;
	v442 = base.F64_add(v427, float64(-5))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 8))) = v442
	if base.F64_gt(v442, v438) != 0 {
		goto L97
	} else {
		goto L98
	}
L95:
	;
	goto L96
L96:
	;
	v451 = base.I32_trunc_sat_f64_s(v427)
	v453 = v451 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))) = uint8(v453)
	v456 = v212 + int32(1)
	v458 = base.F64_sub(v427, base.F64_convert_i32_s(v451))
	v464 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430<<(uint(int32(3))%32)+int32(8963624))), 0, 8)))
	v466 = base.F64_sub(base.F64_div(float64(0.5), v464), v438)
	if base.F64_lt(v458, v466) == int32(0) {
		goto L101
	} else {
		goto L102
	}
L97:
	;
	v2335 = v88
	v2336 = int32(0)
	v2337 = v8
	v2339 = v429
	goto L52
L98:
	;
	goto L99
L99:
	;
	if base.F64_lt(v442, base.F64_neg(v438)) == int32(0) {
		goto L87
	} else {
		goto L100
	}
L100:
	;
	v2374 = v88
	v2375 = int32(0)
	v2376 = v8
	goto L51
L101:
	;
	v472 = v458
	v479 = v456
	v480 = v430 - int32(1)
	v489 = v466
	goto L104
L102:
	;
	v526 = v458
	v533 = v456
	goto L103
L103:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 8))) = v526
	v2561 = v533
	v2564 = v88
	v2568 = v429
	goto L48
L104:
	;
	if base.F64_lt(base.F64_sub(float64(1), v472), v489) != 0 {
		goto L56
	} else {
		goto L106
	}
L105:
	;
	v526 = v520
	v533 = v518
	goto L103
L106:
	;
	if v480 == int32(0) {
		goto L87
	} else {
		goto L107
	}
L107:
	;
	v509 = float64(10)
	v510 = base.F64_mul(v472, v509)
	v511 = base.I32_trunc_sat_f64_s(v510)
	v513 = v511 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 1))) = uint8(v513)
	v515 = int32(1)
	v518 = v479 + v515
	v520 = base.F64_sub(v510, base.F64_convert_i32_s(v511))
	v522 = base.F64_mul(v489, v509)
	if base.F64_lt(v520, v522) == int32(0) {
		v472 = v520
		v479 = v518
		v480 = v480 - v515
		v489 = v522
		goto L104
	} else {
		goto L108
	}
L108:
	;
	goto L105
L109:
	;
	if v624 < int32(0) {
		goto L54
	} else {
		goto L110
	}
L110:
	;
	v633 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160<<(uint(int32(3))%32)+int32(8963632))), 0, 8)))
	v634 = int32(0)
	if base.B2i32(v197 < v634)&base.B2i32(v199 <= v634) != 0 {
		goto L53
	} else {
		goto L111
	}
L111:
	;
	v639 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 8)))
	v641 = base.I32_trunc_sat_f64_s(base.F64_div(v639, v633))
	v643 = v641 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))) = uint8(v643)
	v646 = v212 + int32(1)
	v649 = base.F64_sub(v639, base.F64_mul(base.F64_convert_i32_s(v641), v633))
	if base.F64_eq(v649, float64(0)) != 0 {
		v2528 = v646
		v2538 = v649
		goto L49
	} else {
		goto L112
	}
L112:
	;
	if v199 != int32(1) {
		goto L113
	} else {
		goto L114
	}
L113:
	;
	v660 = v199 - int32(1)
	v663 = v646
	v673 = v649
	goto L116
L114:
	;
	v713 = v646
	v714 = v641
	v723 = v649
	goto L115
L115:
	;
	v738 = base.F64_add(v723, v723)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 8))) = v738
	if base.F64_lt(v633, v738) != 0 {
		v752 = v713
		v759 = v160
		goto L55
	} else {
		goto L122
	}
L116:
	;
	v689 = base.F64_mul(v673, float64(10))
	v691 = base.I32_trunc_sat_f64_s(base.F64_div(v689, v633))
	v693 = v691 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 1))) = uint8(v693)
	v697 = base.F64_sub(v689, base.F64_mul(base.F64_convert_i32_s(v691), v633))
	if base.F64_eq(v697, float64(0)) != 0 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	v713 = v703
	v714 = v691
	v723 = v697
	goto L115
L118:
	;
	v2528 = v663 + int32(1)
	v2538 = v697
	goto L49
L119:
	;
	goto L120
L120:
	;
	v702 = int32(1)
	v703 = v663 + v702
	v705 = v660 - v702
	if v705 != 0 {
		v660 = v705
		v663 = v703
		v673 = v697
		goto L116
	} else {
		goto L121
	}
L121:
	;
	goto L117
L122:
	;
	if base.F64_ne(v633, v738) != 0 {
		v2561 = v713
		v2564 = v88
		v2568 = v160
		goto L48
	} else {
		goto L123
	}
L123:
	;
	if v714&int32(1) != 0 {
		v752 = v713
		v759 = v160
		goto L55
	} else {
		goto L124
	}
L124:
	;
	v2561 = v713
	v2564 = v88
	v2568 = v160
	goto L48
L125:
	;
	v825 = int32(1)
	v828 = v813 + v825
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 0, 1))) = uint8(v828)
	v2561 = v789 + v825
	v2564 = v88
	v2568 = v759
	goto L48
L126:
	;
	v813 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 0, 1))))
	if v813 != int32(57) {
		goto L125
	} else {
		goto L128
	}
L127:
	;
	v819 = int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))) = uint8(v819)
	v823 = int32(49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))) = uint8(v823)
	v2561 = v212 + v777
	v2564 = v88
	v2568 = v759 + int32(1)
	goto L48
L128:
	;
	if v212 != v789 {
		v789 = v789 - int32(1)
		goto L126
	} else {
		goto L129
	}
L129:
	;
	goto L127
L130:
	;
	v834 = int32(54) - v163
	goto L132
L131:
	;
	v834 = v624 + int32(1075)
	goto L132
L132:
	;
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
	if v835 != 0 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	v850 = v834 + v180
	v851 = v834 + v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 20, 4))) = int32(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 12, 8))) = int64(4294967296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 0, 4))) = v849 + int32(20)
	if v181 <= int32(0) {
		v869 = v850
		v870 = v851
		v871 = v181
		goto L142
	} else {
		goto L143
	}
L134:
	;
	v836 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v835)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4))) = v836
	v849 = v835
	goto L133
L135:
	;
	goto L136
L136:
	;
	v839 = v213 + int32(28)
	if base.Ui32(v839) <= base.Ui32(v207) {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v845)), 4, 8))) = int64(8589934593)
	v849 = v845
	goto L133
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = v839
	v845 = v213
	goto L137
L139:
	;
	goto L140
L140:
	;
	v843 = F___wrap_malloc(m, int32(28))
	mBase = m.M
	v844 = m.ExcPending
	if v844 != 0 {
		goto L10
	} else {
		goto L141
	}
L141:
	;
	v845 = v843
	goto L137
L142:
	;
	if v183 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L143:
	;
	if v850 <= int32(0) {
		v869 = v850
		v870 = v851
		v871 = v181
		goto L142
	} else {
		goto L144
	}
L144:
	;
	if base.Ui32(v181) < base.Ui32(v850) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v864 = v181
	goto L147
L146:
	;
	v864 = v850
	goto L147
L147:
	;
	v869 = v850 - v864
	v870 = v851 - v864
	v871 = v181 - v864
	goto L142
L148:
	;
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4)))
	if v910 != 0 {
		goto L165
	} else {
		goto L166
	}
L149:
	;
	v908 = v849
	v909 = v88
	goto L148
L150:
	;
	goto L151
L151:
	;
	v876 = F_pow5mult(m, v849, v183, v35+int32(4))
	mBase = m.M
	v877 = m.ExcPending
	if v877 != 0 {
		goto L10
	} else {
		goto L152
	}
L152:
	;
	v880 = F_mult(m, v876, v88, v35+int32(4))
	mBase = m.M
	v881 = m.ExcPending
	if v881 != 0 {
		goto L10
	} else {
		goto L153
	}
L153:
	;
	v882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if base.Ui32(v882) <= base.Ui32(v88) {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	if int32(15) < v898 {
		v908 = v876
		v909 = v880
		goto L148
	} else {
		goto L163
	}
L155:
	;
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	if base.Ui32(v88) < base.Ui32(v884) {
		goto L154
	} else {
		goto L158
	}
L156:
	;
	goto L157
L157:
	;
	if v88 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L158:
	;
	goto L157
L159:
	;
	v908 = v876
	v909 = v880
	goto L148
L160:
	;
	F_dlfree(m, v88)
	mBase = m.M
	goto L159
L161:
	;
	v889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v889 == int32(0) {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	v893 = F_malloc_usable_size(m, v88)
	mBase = m.M
	v896 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v893))
	goto L160
L163:
	;
	v903 = v215 + v898<<(uint(int32(2))%32)
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v904
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v903)), 0, 4))) = v88
	v908 = v876
	v909 = v880
	goto L148
L164:
	;
	v927 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 20, 4))) = v927
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 12, 8))) = int64(4294967296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v926)), 0, 4))) = v926 + int32(20)
	if int32(0) < v182 {
		goto L173
	} else {
		goto L174
	}
L165:
	;
	v911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v910)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4))) = v911
	v926 = v910
	goto L164
L166:
	;
	goto L167
L167:
	;
	v913 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	v915 = v913 + int32(28)
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	if base.Ui32(v915) <= base.Ui32(v916) {
		goto L169
	} else {
		goto L170
	}
L168:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v922)), 4, 8))) = int64(8589934593)
	v926 = v922
	goto L164
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = v915
	v922 = v913
	goto L168
L170:
	;
	goto L171
L171:
	;
	v920 = F___wrap_malloc(m, int32(28))
	mBase = m.M
	v921 = m.ExcPending
	if v921 != 0 {
		goto L10
	} else {
		goto L172
	}
L172:
	;
	v922 = v920
	goto L168
L173:
	;
	v939 = F_pow5mult(m, v926, v182, v35+int32(4))
	mBase = m.M
	v940 = m.ExcPending
	if v940 != 0 {
		goto L10
	} else {
		goto L176
	}
L174:
	;
	v941 = v926
	goto L175
L175:
	;
	v942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 4)))
	if v942 != 0 {
		v956 = v869
		v957 = v870
		v958 = v927
		goto L177
	} else {
		goto L178
	}
L176:
	;
	v941 = v939
	goto L175
L177:
	;
	if v182 != 0 {
		goto L182
	} else {
		goto L183
	}
L178:
	;
	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 84, 4)))
	if v943&int32(1048575) != 0 {
		v956 = v869
		v957 = v870
		v958 = v927
		goto L177
	} else {
		goto L179
	}
L179:
	;
	if v943&int32(2145386496) == int32(0) {
		v956 = v869
		v957 = v870
		v958 = v927
		goto L177
	} else {
		goto L180
	}
L180:
	;
	v950 = int32(1)
	v956 = v869 + v950
	v957 = v870 + v950
	v958 = int32(0)
	goto L177
L181:
	;
	if int32(0) < v1038 {
		goto L222
	} else {
		goto L223
	}
L182:
	;
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v941)), 0, 4)))
	v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v941)), 16, 4)))
	v970 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963+v964<<(uint(int32(2))%32)-int32(4))), 0, 4)))
	v972 = base.B2i32(base.Ui32(v970) < base.Ui32(int32(65536)))
	if base.Ui32(v970) < base.Ui32(int32(65536)) {
		goto L185
	} else {
		goto L186
	}
L183:
	;
	v1015 = int32(1)
	goto L184
L184:
	;
	v1018 = (v1015 + v956) & int32(31)
	if v1018 != 0 {
		goto L215
	} else {
		goto L216
	}
L185:
	;
	v973 = int32(16)
	goto L187
L186:
	;
	v973 = int32(0)
	goto L187
L187:
	;
	if base.Ui32(v970) < base.Ui32(int32(65536)) {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v978 = v970 << (uint(int32(16)) % 32)
	goto L190
L189:
	;
	v978 = v970
	goto L190
L190:
	;
	v980 = base.B2i32(base.Ui32(v978) < base.Ui32(int32(16777216)))
	if base.Ui32(v978) < base.Ui32(int32(16777216)) {
		goto L191
	} else {
		goto L192
	}
L191:
	;
	v981 = v973 | int32(8)
	goto L193
L192:
	;
	v981 = v973
	goto L193
L193:
	;
	if base.Ui32(v978) < base.Ui32(int32(16777216)) {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v986 = v978 << (uint(int32(8)) % 32)
	goto L196
L195:
	;
	v986 = v978
	goto L196
L196:
	;
	v988 = base.B2i32(base.Ui32(v986) < base.Ui32(int32(268435456)))
	if base.Ui32(v986) < base.Ui32(int32(268435456)) {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v989 = v981 | int32(4)
	goto L199
L198:
	;
	v989 = v981
	goto L199
L199:
	;
	if base.Ui32(v986) < base.Ui32(int32(268435456)) {
		goto L200
	} else {
		goto L201
	}
L200:
	;
	v994 = v986 << (uint(int32(4)) % 32)
	goto L202
L201:
	;
	v994 = v986
	goto L202
L202:
	;
	v996 = base.B2i32(base.Ui32(v994) < base.Ui32(int32(1073741824)))
	if base.Ui32(v994) < base.Ui32(int32(1073741824)) {
		goto L203
	} else {
		goto L204
	}
L203:
	;
	v997 = v989 | int32(2)
	goto L205
L204:
	;
	v997 = v989
	goto L205
L205:
	;
	if base.Ui32(v994) < base.Ui32(int32(1073741824)) {
		goto L206
	} else {
		goto L207
	}
L206:
	;
	v1003 = v994 << (uint(int32(2)) % 32)
	goto L208
L207:
	;
	v1003 = v994
	goto L208
L208:
	;
	if base.Ui32(v1003) < base.Ui32(int32(1073741824)) {
		goto L209
	} else {
		goto L210
	}
L209:
	;
	v1006 = int32(32)
	goto L211
L210:
	;
	v1006 = v997 + int32(1)
	goto L211
L211:
	;
	if v1003 < int32(0) {
		goto L212
	} else {
		goto L213
	}
L212:
	;
	v1009 = v997
	goto L214
L213:
	;
	v1009 = v1006
	goto L214
L214:
	;
	v1015 = int32(32) - v1009
	goto L184
L215:
	;
	v1021 = int32(32) - v1018
	goto L217
L216:
	;
	v1021 = int32(0)
	goto L217
L217:
	;
	if base.Ui32(int32(5)) <= base.Ui32(v1021) {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v1025 = v1021 - int32(4)
	v1037 = v1025 + v956
	v1038 = v1025 + v957
	v1039 = v1025 + v871
	goto L181
L219:
	;
	goto L220
L220:
	;
	if v1021 == int32(4) {
		v1037 = v956
		v1038 = v957
		v1039 = v871
		goto L181
	} else {
		goto L221
	}
L221:
	;
	v1032 = v1021 + int32(28)
	v1037 = v1032 + v956
	v1038 = v1032 + v957
	v1039 = v1032 + v871
	goto L181
L222:
	;
	v1044 = F_lshift(m, v909, v1038, v35+int32(4))
	mBase = m.M
	v1045 = m.ExcPending
	if v1045 != 0 {
		goto L10
	} else {
		goto L225
	}
L223:
	;
	v1046 = v909
	goto L224
L224:
	;
	if int32(0) < v1037 {
		goto L226
	} else {
		goto L227
	}
L225:
	;
	v1046 = v1044
	goto L224
L226:
	;
	v1051 = F_lshift(m, v941, v1037, v35+int32(4))
	mBase = m.M
	v1052 = m.ExcPending
	if v1052 != 0 {
		goto L10
	} else {
		goto L229
	}
L227:
	;
	v1053 = v941
	goto L228
L228:
	;
	if base.Ui32(v148) < base.Ui32(int32(23)) {
		goto L231
	} else {
		goto L232
	}
L229:
	;
	v1053 = v1051
	goto L228
L230:
	;
	if l1 != int32(5) {
		goto L247
	} else {
		goto L248
	}
L231:
	;
	v1197 = v1046
	v1199 = v908
	v1201 = v160
	v1209 = v199
	goto L230
L232:
	;
	v1056 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046)), 16, 4)))
	v1057 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 16, 4)))
	if v1056 == v1057 {
		goto L234
	} else {
		goto L235
	}
L233:
	;
	v1147 = F_multadd(m, v1046, int32(10), int32(0), v35+int32(4))
	mBase = m.M
	v1148 = m.ExcPending
	if v1148 != 0 {
		goto L10
	} else {
		goto L245
	}
L234:
	;
	v1059 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1046)), 0, 4)))
	v1061 = v1056 << (uint(int32(2)) % 32)
	v1063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 0, 4)))
	v1074 = v1059 + v1061
	v1075 = v1061 + v1063 - int32(4)
	goto L237
L235:
	;
	goto L236
L236:
	;
	if v1057 <= v1056 {
		goto L231
	} else {
		goto L244
	}
L237:
	;
	v1100 = v1074 - int32(4)
	v1101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1100)), 0, 4)))
	v1102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1075)), 0, 4)))
	if v1101 != v1102 {
		goto L239
	} else {
		goto L240
	}
L238:
	;
	goto L231
L239:
	;
	if base.Ui32(v1102) <= base.Ui32(v1101) {
		goto L231
	} else {
		goto L242
	}
L240:
	;
	goto L241
L241:
	;
	if base.Ui32(v1059) < base.Ui32(v1100) {
		v1074 = v1100
		v1075 = v1075 - int32(4)
		goto L237
	} else {
		goto L243
	}
L242:
	;
	goto L233
L243:
	;
	goto L238
L244:
	;
	goto L233
L245:
	;
	v1153 = F_multadd(m, v908, int32(10), int32(0), v35+int32(4))
	mBase = m.M
	v1154 = m.ExcPending
	if v1154 != 0 {
		goto L10
	} else {
		goto L246
	}
L246:
	;
	v1197 = v1147
	v1199 = v1153
	v1201 = v160 - int32(1)
	v1209 = v200
	goto L230
L247:
	;
	if v1039 <= int32(0) {
		goto L264
	} else {
		goto L265
	}
L248:
	;
	if int32(0) < v1209 {
		goto L247
	} else {
		goto L249
	}
L249:
	;
	if v1209 < int32(0) {
		v2374 = v1197
		v2375 = v1053
		v2376 = v1199
		goto L51
	} else {
		goto L250
	}
L250:
	;
	v1229 = F_multadd(m, v1053, int32(5), int32(0), v35+int32(4))
	mBase = m.M
	v1230 = m.ExcPending
	if v1230 != 0 {
		goto L10
	} else {
		goto L251
	}
L251:
	;
	v1231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 16, 4)))
	v1232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1229)), 16, 4)))
	if v1231 == v1232 {
		goto L252
	} else {
		goto L253
	}
L252:
	;
	v1234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 0, 4)))
	v1236 = v1231 << (uint(int32(2)) % 32)
	v1238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1229)), 0, 4)))
	v1249 = v1234 + v1236
	v1250 = v1236 + v1238 - int32(4)
	goto L255
L253:
	;
	goto L254
L254:
	;
	if v1232 < v1231 {
		v2335 = v1197
		v2336 = v1229
		v2337 = v1199
		v2339 = v1201
		goto L52
	} else {
		goto L262
	}
L255:
	;
	v1275 = v1249 - int32(4)
	v1276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1275)), 0, 4)))
	v1277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1250)), 0, 4)))
	if v1276 != v1277 {
		goto L257
	} else {
		goto L258
	}
L256:
	;
	v2374 = v1197
	v2375 = v1229
	v2376 = v1199
	goto L51
L257:
	;
	if base.Ui32(v1276) < base.Ui32(v1277) {
		v2374 = v1197
		v2375 = v1229
		v2376 = v1199
		goto L51
	} else {
		goto L260
	}
L258:
	;
	goto L259
L259:
	;
	if base.Ui32(v1234) < base.Ui32(v1275) {
		v1249 = v1275
		v1250 = v1250 - int32(4)
		goto L255
	} else {
		goto L261
	}
L260:
	;
	v2335 = v1197
	v2336 = v1229
	v2337 = v1199
	v2339 = v1201
	goto L52
L261:
	;
	goto L256
L262:
	;
	v2374 = v1197
	v2375 = v1229
	v2376 = v1199
	goto L51
L263:
	;
	if v958 == int32(0) {
		goto L268
	} else {
		goto L269
	}
L264:
	;
	v1290 = v1199
	v1291 = v1199
	goto L263
L265:
	;
	goto L266
L266:
	;
	v1288 = F_lshift(m, v1199, v1039, v35+int32(4))
	mBase = m.M
	v1289 = m.ExcPending
	if v1289 != 0 {
		goto L10
	} else {
		goto L267
	}
L267:
	;
	v1290 = v1288
	v1291 = v1288
	goto L263
L268:
	;
	v1294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1290)), 4, 4)))
	if int32(15) < v1294 {
		goto L272
	} else {
		goto L273
	}
L269:
	;
	v1351 = v1291
	goto L270
L270:
	;
	v1354 = v1290
	v1363 = v1197
	v1365 = v1351
	v1368 = v212
	v1377 = int32(1)
	goto L286
L271:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 12, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 0, 4))) = v1325 + int32(20)
	v1332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1290)), 16, 4)))
	v1336 = v1332<<(uint(int32(2))%32) + int32(8)
	if v1336 != 0 {
		goto L280
	} else {
		goto L281
	}
L272:
	;
	v1309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	v1313 = int32(4)<<(uint(v1294)%32) + int32(20)
	v1314 = v1309 + v1313
	v1315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	if base.Ui32(v1314) <= base.Ui32(v1315) {
		goto L276
	} else {
		goto L277
	}
L273:
	;
	v1299 = v215 + v1294<<(uint(int32(2))%32)
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 0, 4)))
	if v1300 == int32(0) {
		goto L272
	} else {
		goto L274
	}
L274:
	;
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1300)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 0, 4))) = v1303
	v1325 = v1300
	goto L271
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1320)), 8, 4))) = int32(1) << (uint(v1294) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1320)), 4, 4))) = v1294
	v1325 = v1320
	goto L271
L276:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = v1314
	v1320 = v1309
	goto L275
L277:
	;
	goto L278
L278:
	;
	v1318 = F___wrap_malloc(m, v1313)
	mBase = m.M
	v1319 = m.ExcPending
	if v1319 != 0 {
		goto L10
	} else {
		goto L279
	}
L279:
	;
	v1320 = v1318
	goto L275
L280:
	;
	v1337 = int32(12)
	base.MemoryCopy(m, v1325+v1337, v1290+v1337, v1336)
	goto L282
L281:
	;
	goto L282
L282:
	;
	v1345 = F_lshift(m, v1325, int32(1), v35+int32(4))
	mBase = m.M
	v1346 = m.ExcPending
	if v1346 != 0 {
		goto L10
	} else {
		goto L283
	}
L283:
	;
	v1351 = v1345
	goto L270
L284:
	;
	v2293 = v1368
	goto L450
L285:
	;
	v2226 = v1368 + (v212 - v2223)
	v2239 = v2223
	goto L446
L286:
	;
	v1385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 16, 4)))
	v1386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 16, 4)))
	if v1385 < v1386 {
		goto L289
	} else {
		goto L290
	}
L287:
	;
	v2170 = F_lshift(m, v1363, int32(1), v35+int32(4))
	mBase = m.M
	v2171 = m.ExcPending
	if v2171 != 0 {
		goto L10
	} else {
		goto L428
	}
L288:
	;
	v1816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1354)), 16, 4)))
	v1817 = v1797 - v1816
	if v1817 != 0 {
		v1873 = v1817
		goto L334
	} else {
		goto L335
	}
L289:
	;
	v1797 = v1385
	v1804 = int32(0)
	goto L288
L290:
	;
	goto L291
L291:
	;
	v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 0, 4)))
	v1390 = int32(1)
	v1391 = v1386 - v1390
	v1393 = v1391 << (uint(int32(2)) % 32)
	v1394 = v1389 + v1393
	v1395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 0, 4)))
	v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 0, 4)))
	v1397 = v1396 + v1393
	v1398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1397)), 0, 4)))
	v1400 = v1398 + v1390
	v1401 = base.I32_div_u_s(v1395, v1400)
	if base.Ui32(v1395) < base.Ui32(v1400) {
		v1548 = v1391
		v1551 = v1385
		goto L292
	} else {
		goto L293
	}
L292:
	;
	v1567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 16, 4)))
	if v1567 == v1551 {
		goto L309
	} else {
		goto L310
	}
L293:
	;
	v1404 = int64(0)
	v1413 = v1389
	v1414 = v1396
	v1427 = v1404
	v1433 = v1404
	goto L294
L294:
	;
	v1438 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1413)), 0, 4))))
	v1439 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1414)), 0, 4))))
	v1441 = v1439*base.I64_extend_i32_u(v1401) + v1433
	v1445 = v1438 - (v1427 + v1441&int64(4294967295))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1413)), 0, 4))) = uint32(v1445)
	v1447 = int32(4)
	v1449 = int64(32)
	v1456 = v1414 + v1447
	if base.Ui32(v1456) <= base.Ui32(v1397) {
		v1413 = v1413 + v1447
		v1414 = v1456
		v1427 = int64(base.Ui64(v1445)>>(uint(v1449)%64)) & int64(1)
		v1433 = int64(base.Ui64(v1441) >> (uint(v1449) % 64))
		goto L294
	} else {
		goto L296
	}
L295:
	;
	v1458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1394)), 0, 4)))
	if v1458 != 0 {
		goto L297
	} else {
		goto L298
	}
L296:
	;
	goto L295
L297:
	;
	v1459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 16, 4)))
	v1548 = v1391
	v1551 = v1459
	goto L292
L298:
	;
	goto L299
L299:
	;
	v1461 = v1394 - int32(4)
	v1462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 0, 4)))
	if base.Ui32(v1461) <= base.Ui32(v1462) {
		goto L301
	} else {
		goto L302
	}
L300:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 16, 4))) = v1518
	v1548 = v1518
	v1551 = v1518
	goto L292
L301:
	;
	v1518 = v1391
	goto L300
L302:
	;
	goto L303
L303:
	;
	v1471 = v1461
	v1480 = v1391
	goto L304
L304:
	;
	v1496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1471)), 0, 4)))
	if v1496 != 0 {
		v1518 = v1480
		goto L300
	} else {
		goto L306
	}
L305:
	;
	v1518 = v1498
	goto L300
L306:
	;
	v1498 = v1480 - int32(1)
	v1500 = v1471 - int32(4)
	if base.Ui32(v1462) < base.Ui32(v1500) {
		v1471 = v1500
		v1480 = v1498
		goto L304
	} else {
		goto L307
	}
L307:
	;
	goto L305
L308:
	;
	v1662 = v1629
	v1663 = v1630
	v1676 = int64(0)
	goto L322
L309:
	;
	v1571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 0, 4)))
	v1572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 0, 4)))
	v1575 = v1551 << (uint(int32(2)) % 32)
	goto L312
L310:
	;
	goto L311
L311:
	;
	if v1551 < v1567 {
		goto L319
	} else {
		goto L320
	}
L312:
	;
	v1606 = int32(4)
	v1608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1575+v1572-v1606)), 0, 4)))
	v1612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1575+v1571-v1606)), 0, 4)))
	if v1608 != v1612 {
		goto L314
	} else {
		goto L315
	}
L313:
	;
	v1629 = v1572
	v1630 = v1571
	goto L308
L314:
	;
	if base.Ui32(v1612) <= base.Ui32(v1608) {
		v1629 = v1572
		v1630 = v1571
		goto L308
	} else {
		goto L317
	}
L315:
	;
	goto L316
L316:
	;
	v1616 = v1575 - int32(4)
	if base.Ui32(v1572) < base.Ui32(v1572+v1616) {
		v1575 = v1616
		goto L312
	} else {
		goto L318
	}
L317:
	;
	v1797 = v1551
	v1804 = v1401
	goto L288
L318:
	;
	goto L313
L319:
	;
	v1797 = v1551
	v1804 = v1401
	goto L288
L320:
	;
	goto L321
L321:
	;
	v1620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 0, 4)))
	v1621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 0, 4)))
	v1629 = v1621
	v1630 = v1620
	goto L308
L322:
	;
	v1687 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 0, 4))))
	v1688 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1663)), 0, 4))))
	v1690 = v1687 - (v1676 + v1688)
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1662)), 0, 4))) = uint32(v1690)
	v1692 = int32(4)
	v1699 = v1663 + v1692
	if base.Ui32(v1699) <= base.Ui32(v1397) {
		v1662 = v1662 + v1692
		v1663 = v1699
		v1676 = int64(base.Ui64(v1690)>>(uint(int64(32))%64)) & int64(1)
		goto L322
	} else {
		goto L324
	}
L323:
	;
	v1702 = v1401 + int32(1)
	v1703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 0, 4)))
	v1706 = v1703 + v1548<<(uint(int32(2))%32)
	v1707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1706)), 0, 4)))
	if v1707 != 0 {
		goto L325
	} else {
		goto L326
	}
L324:
	;
	goto L323
L325:
	;
	v1708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 16, 4)))
	v1797 = v1708
	v1804 = v1702
	goto L288
L326:
	;
	goto L327
L327:
	;
	if v1548 < int32(2) {
		v1764 = v1548
		goto L328
	} else {
		goto L329
	}
L328:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 16, 4))) = v1764
	v1797 = v1764
	v1804 = v1702
	goto L288
L329:
	;
	v1720 = v1706 - int32(4)
	v1726 = v1548
	goto L330
L330:
	;
	v1745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1720)), 0, 4)))
	if v1745 != 0 {
		v1764 = v1726
		goto L328
	} else {
		goto L332
	}
L331:
	;
	v1764 = v1747
	goto L328
L332:
	;
	v1747 = v1726 - int32(1)
	v1749 = v1720 - int32(4)
	if base.Ui32(v1703) < base.Ui32(v1749) {
		v1720 = v1749
		v1726 = v1747
		goto L330
	} else {
		goto L333
	}
L333:
	;
	goto L331
L334:
	;
	v1905 = F_diff(m, v1053, v1365, v35+int32(4))
	mBase = m.M
	v1906 = m.ExcPending
	if v1906 != 0 {
		goto L10
	} else {
		goto L346
	}
L335:
	;
	v1818 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 0, 4)))
	v1820 = v1816 << (uint(int32(2)) % 32)
	v1822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1354)), 0, 4)))
	v1833 = v1818 + v1820
	v1834 = v1822 + v1820 - int32(4)
	goto L336
L336:
	;
	v1859 = v1833 - int32(4)
	v1860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1859)), 0, 4)))
	v1861 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1834)), 0, 4)))
	if v1860 != v1861 {
		goto L338
	} else {
		goto L339
	}
L337:
	;
	v1873 = int32(0)
	goto L334
L338:
	;
	if base.Ui32(v1860) < base.Ui32(v1861) {
		goto L341
	} else {
		goto L342
	}
L339:
	;
	goto L340
L340:
	;
	if base.Ui32(v1818) < base.Ui32(v1859) {
		v1833 = v1859
		v1834 = v1834 - int32(4)
		goto L336
	} else {
		goto L344
	}
L341:
	;
	v1866 = int32(-1)
	goto L343
L342:
	;
	v1866 = int32(1)
	goto L343
L343:
	;
	v1873 = v1866
	goto L334
L344:
	;
	goto L337
L345:
	;
	v1997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if base.Ui32(v1997) <= base.Ui32(v1905) {
		goto L362
	} else {
		goto L363
	}
L346:
	;
	v1907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1905)), 12, 4)))
	if v1907 != 0 {
		goto L347
	} else {
		goto L348
	}
L347:
	;
	v1972 = int32(1)
	goto L345
L348:
	;
	goto L349
L349:
	;
	v1909 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 16, 4)))
	v1910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1905)), 16, 4)))
	v1911 = v1909 - v1910
	if v1911 != 0 {
		v1972 = v1911
		goto L345
	} else {
		goto L350
	}
L350:
	;
	v1912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 0, 4)))
	v1914 = v1910 << (uint(int32(2)) % 32)
	v1916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1905)), 0, 4)))
	v1927 = v1912 + v1914
	v1928 = v1916 + v1914 - int32(4)
	goto L351
L351:
	;
	v1953 = v1927 - int32(4)
	v1954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1953)), 0, 4)))
	v1955 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1928)), 0, 4)))
	if v1954 != v1955 {
		goto L353
	} else {
		goto L354
	}
L352:
	;
	v1972 = int32(0)
	goto L345
L353:
	;
	if base.Ui32(v1954) < base.Ui32(v1955) {
		goto L356
	} else {
		goto L357
	}
L354:
	;
	goto L355
L355:
	;
	if base.Ui32(v1912) < base.Ui32(v1953) {
		v1927 = v1953
		v1928 = v1928 - int32(4)
		goto L351
	} else {
		goto L359
	}
L356:
	;
	v1960 = int32(-1)
	goto L358
L357:
	;
	v1960 = int32(1)
	goto L358
L358:
	;
	v1972 = v1960
	goto L345
L359:
	;
	goto L352
L360:
	;
	v2024 = v1804 + int32(48)
	if v1972 != 0 {
		goto L374
	} else {
		goto L375
	}
L361:
	;
	v2013 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1905)), 4, 4)))
	if int32(15) < v2013 {
		goto L360
	} else {
		goto L370
	}
L362:
	;
	v1999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	if base.Ui32(v1905) < base.Ui32(v1999) {
		goto L361
	} else {
		goto L365
	}
L363:
	;
	goto L364
L364:
	;
	if v1905 == int32(0) {
		goto L367
	} else {
		goto L368
	}
L365:
	;
	goto L364
L366:
	;
	goto L360
L367:
	;
	F_dlfree(m, v1905)
	mBase = m.M
	goto L366
L368:
	;
	v2004 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v2004 == int32(0) {
		goto L367
	} else {
		goto L369
	}
L369:
	;
	v2008 = F_malloc_usable_size(m, v1905)
	mBase = m.M
	v2011 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v2008))
	goto L367
L370:
	;
	v2018 = v215 + v2013<<(uint(int32(2))%32)
	v2019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2018)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1905)), 0, 4))) = v2019
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2018)), 0, 4))) = v1905
	goto L360
L371:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 0, 1))) = uint8(v2024)
	v2136 = v1368 + int32(1)
	if v1209 != v1377 {
		goto L417
	} else {
		goto L418
	}
L372:
	;
	v2130 = v1804 + int32(49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 0, 1))) = uint8(v2130)
	v2400 = v1354
	v2406 = v1368 + int32(1)
	v2409 = v1363
	v2410 = v1053
	v2411 = v1365
	v2413 = v1201
	goto L50
L373:
	;
	v2125 = int32(57)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 0, 1))) = uint8(v2125)
	v2223 = v1368 + int32(1)
	v2224 = v2124
	goto L285
L374:
	;
	if int32(0) <= v1873 {
		goto L382
	} else {
		goto L383
	}
L375:
	;
	v2025 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 1))))
	if v2025&int32(1) != 0 {
		goto L374
	} else {
		goto L376
	}
L376:
	;
	if v2024 == int32(57) {
		v2124 = v1363
		goto L373
	} else {
		goto L377
	}
L377:
	;
	if int32(0) < v1873 {
		goto L378
	} else {
		goto L379
	}
L378:
	;
	v2034 = v1804 + int32(49)
	goto L380
L379:
	;
	v2034 = v2024
	goto L380
L380:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 0, 1))) = uint8(v2034)
	v2400 = v1354
	v2406 = v1368 + int32(1)
	v2409 = v1363
	v2410 = v1053
	v2411 = v1365
	v2413 = v1201
	goto L50
L381:
	;
	if v1972 <= int32(0) {
		goto L371
	} else {
		goto L415
	}
L382:
	;
	if v1873 != 0 {
		goto L381
	} else {
		goto L385
	}
L383:
	;
	goto L384
L384:
	;
	v2043 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 0, 4)))
	v2044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2043)), 0, 4)))
	if v2044 == int32(0) {
		goto L389
	} else {
		goto L390
	}
L385:
	;
	v2040 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 1))))
	if v2040&int32(1) != 0 {
		goto L381
	} else {
		goto L386
	}
L386:
	;
	goto L384
L387:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1368)), 0, 1))) = uint8(v2114)
	v2400 = v1354
	v2406 = v1368 + int32(1)
	v2409 = v2115
	v2410 = v1053
	v2411 = v1365
	v2413 = v1201
	goto L50
L388:
	;
	v2057 = F_lshift(m, v1363, int32(1), v35+int32(4))
	mBase = m.M
	v2058 = m.ExcPending
	if v2058 != 0 {
		goto L10
	} else {
		goto L395
	}
L389:
	;
	if v1972 <= int32(0) {
		v2114 = v2024
		v2115 = v1363
		goto L387
	} else {
		goto L392
	}
L390:
	;
	goto L391
L391:
	;
	if v1972 <= int32(0) {
		v2114 = v2024
		v2115 = v1363
		goto L387
	} else {
		goto L394
	}
L392:
	;
	v2049 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 16, 4)))
	if int32(1) < v2049 {
		goto L388
	} else {
		goto L393
	}
L393:
	;
	v2114 = v2024
	v2115 = v1363
	goto L387
L394:
	;
	goto L388
L395:
	;
	v2062 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 16, 4)))
	v2063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 16, 4)))
	v2064 = v2062 - v2063
	if v2064 != 0 {
		goto L397
	} else {
		goto L398
	}
L396:
	;
	if v2102 <= int32(0) {
		goto L409
	} else {
		goto L410
	}
L397:
	;
	v2096 = v2064
	goto L399
L398:
	;
	v2065 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2057)), 0, 4)))
	v2067 = v2063 << (uint(int32(2)) % 32)
	v2069 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 0, 4)))
	v2073 = v2065 + v2067
	v2074 = v2067 + v2069 - int32(4)
	goto L400
L399:
	;
	v2102 = v2096
	goto L396
L400:
	;
	v2079 = v2073 - int32(4)
	v2080 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2079)), 0, 4)))
	v2081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2074)), 0, 4)))
	if v2080 != v2081 {
		goto L402
	} else {
		goto L403
	}
L401:
	;
	v2096 = int32(0)
	goto L399
L402:
	;
	if base.Ui32(v2080) < base.Ui32(v2081) {
		goto L405
	} else {
		goto L406
	}
L403:
	;
	goto L404
L404:
	;
	if base.Ui32(v2065) < base.Ui32(v2079) {
		v2073 = v2079
		v2074 = v2074 - int32(4)
		goto L400
	} else {
		goto L408
	}
L405:
	;
	v2086 = int32(-1)
	goto L407
L406:
	;
	v2086 = int32(1)
	goto L407
L407:
	;
	v2102 = v2086
	goto L396
L408:
	;
	goto L401
L409:
	;
	if v1804&int32(1) == int32(0) {
		v2114 = v2024
		v2115 = v2057
		goto L387
	} else {
		goto L412
	}
L410:
	;
	goto L411
L411:
	;
	if v2024 == int32(57) {
		v2124 = v2057
		goto L373
	} else {
		goto L414
	}
L412:
	;
	if v2102 != 0 {
		v2114 = v2024
		v2115 = v2057
		goto L387
	} else {
		goto L413
	}
L413:
	;
	goto L411
L414:
	;
	v2114 = v1804 + int32(49)
	v2115 = v2057
	goto L387
L415:
	;
	if v2024 != int32(57) {
		goto L372
	} else {
		goto L416
	}
L416:
	;
	v2124 = v1363
	goto L373
L417:
	;
	v2142 = F_multadd(m, v1363, int32(10), int32(0), v35+int32(4))
	mBase = m.M
	v2143 = m.ExcPending
	if v2143 != 0 {
		goto L10
	} else {
		goto L420
	}
L418:
	;
	goto L419
L419:
	;
	goto L287
L420:
	;
	if v1354 == v1365 {
		goto L422
	} else {
		goto L423
	}
L421:
	;
	v1354 = v2163
	v1363 = v2142
	v1365 = v2164
	v1368 = v2136
	v1377 = v1377 + int32(1)
	goto L286
L422:
	;
	v2149 = F_multadd(m, v1365, int32(10), int32(0), v35+int32(4))
	mBase = m.M
	v2150 = m.ExcPending
	if v2150 != 0 {
		goto L10
	} else {
		goto L425
	}
L423:
	;
	goto L424
L424:
	;
	v2155 = F_multadd(m, v1354, int32(10), int32(0), v35+int32(4))
	mBase = m.M
	v2156 = m.ExcPending
	if v2156 != 0 {
		goto L10
	} else {
		goto L426
	}
L425:
	;
	v2163 = v2149
	v2164 = v2149
	goto L421
L426:
	;
	v2161 = F_multadd(m, v1365, int32(10), int32(0), v35+int32(4))
	mBase = m.M
	v2162 = m.ExcPending
	if v2162 != 0 {
		goto L10
	} else {
		goto L427
	}
L427:
	;
	v2163 = v2155
	v2164 = v2161
	goto L421
L428:
	;
	v2175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2170)), 16, 4)))
	v2176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 16, 4)))
	v2177 = v2175 - v2176
	if v2177 != 0 {
		goto L430
	} else {
		goto L431
	}
L429:
	;
	if int32(0) < v2215 {
		v2223 = v2136
		v2224 = v2170
		goto L285
	} else {
		goto L442
	}
L430:
	;
	v2209 = v2177
	goto L432
L431:
	;
	v2178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2170)), 0, 4)))
	v2180 = v2176 << (uint(int32(2)) % 32)
	v2182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1053)), 0, 4)))
	v2186 = v2178 + v2180
	v2187 = v2180 + v2182 - int32(4)
	goto L433
L432:
	;
	v2215 = v2209
	goto L429
L433:
	;
	v2192 = v2186 - int32(4)
	v2193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2192)), 0, 4)))
	v2194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2187)), 0, 4)))
	if v2193 != v2194 {
		goto L435
	} else {
		goto L436
	}
L434:
	;
	v2209 = int32(0)
	goto L432
L435:
	;
	if base.Ui32(v2193) < base.Ui32(v2194) {
		goto L438
	} else {
		goto L439
	}
L436:
	;
	goto L437
L437:
	;
	if base.Ui32(v2178) < base.Ui32(v2192) {
		v2186 = v2192
		v2187 = v2187 - int32(4)
		goto L433
	} else {
		goto L441
	}
L438:
	;
	v2199 = int32(-1)
	goto L440
L439:
	;
	v2199 = int32(1)
	goto L440
L440:
	;
	v2215 = v2199
	goto L429
L441:
	;
	goto L434
L442:
	;
	if v1804&int32(1) == int32(0) {
		goto L284
	} else {
		goto L443
	}
L443:
	;
	if v2215 != 0 {
		goto L284
	} else {
		goto L444
	}
L444:
	;
	v2223 = v2136
	v2224 = v2170
	goto L285
L445:
	;
	v2273 = int32(1)
	v2276 = v2265 + v2273
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2239-v2273)), 0, 1))) = uint8(v2276)
	v2400 = v1354
	v2406 = v2239
	v2409 = v2224
	v2410 = v1053
	v2411 = v1365
	v2413 = v1201
	goto L50
L446:
	;
	v2264 = v2239 - int32(1)
	v2265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2264)), 0, 1))))
	if v2265 != int32(57) {
		goto L445
	} else {
		goto L448
	}
L447:
	;
	v2269 = int32(49)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2226+int32(1))), 0, 1))) = uint8(v2269)
	v2400 = v1354
	v2406 = v2226 + int32(2)
	v2409 = v2224
	v2410 = v1053
	v2411 = v1365
	v2413 = v1201 + int32(1)
	goto L50
L448:
	;
	if v212 != v2264 {
		v2239 = v2264
		goto L446
	} else {
		goto L449
	}
L449:
	;
	goto L447
L450:
	;
	v2310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2293)), 0, 1))))
	v2312 = v2293 - int32(1)
	if v2310 == int32(48) {
		v2293 = v2312
		goto L450
	} else {
		goto L452
	}
L451:
	;
	v2400 = v1354
	v2406 = v2312 + int32(2)
	v2409 = v2170
	v2410 = v1053
	v2411 = v1365
	v2413 = v1201
	goto L50
L452:
	;
	goto L451
L453:
	;
	v2374 = v88
	v2375 = int32(0)
	v2376 = v8
	goto L51
L454:
	;
	goto L455
L455:
	;
	v2320 = int32(0)
	v2321 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 80, 8)))
	if base.F64_le(v2321, base.F64_mul(v633, float64(5))) != 0 {
		v2374 = v88
		v2375 = v2320
		v2376 = v8
		goto L51
	} else {
		goto L456
	}
L456:
	;
	v2335 = v88
	v2336 = v2320
	v2337 = v8
	v2339 = v160
	goto L52
L457:
	;
	if v2411 == int32(0) {
		v2561 = v2406
		v2564 = v2409
		v2568 = v2413
		goto L48
	} else {
		goto L468
	}
L458:
	;
	v2447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2410)), 4, 4)))
	if int32(15) < v2447 {
		goto L457
	} else {
		goto L467
	}
L459:
	;
	v2433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	if base.Ui32(v2410) < base.Ui32(v2433) {
		goto L458
	} else {
		goto L462
	}
L460:
	;
	goto L461
L461:
	;
	if v2410 == int32(0) {
		goto L464
	} else {
		goto L465
	}
L462:
	;
	goto L461
L463:
	;
	goto L457
L464:
	;
	F_dlfree(m, v2410)
	mBase = m.M
	goto L463
L465:
	;
	v2438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v2438 == int32(0) {
		goto L464
	} else {
		goto L466
	}
L466:
	;
	v2442 = F_malloc_usable_size(m, v2410)
	mBase = m.M
	v2445 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v2442))
	goto L464
L467:
	;
	v2452 = v215 + v2447<<(uint(int32(2))%32)
	v2453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2452)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2410)), 0, 4))) = v2453
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2452)), 0, 4))) = v2410
	goto L457
L468:
	;
	v2459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	v2460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if v2400 == int32(0) {
		v2493 = v2459
		v2494 = v2460
		goto L469
	} else {
		goto L470
	}
L469:
	;
	if base.B2i32(base.Ui32(v2494) <= base.Ui32(v2411))&base.B2i32(base.Ui32(v2411) < base.Ui32(v2493)) == int32(0) {
		goto L480
	} else {
		goto L481
	}
L470:
	;
	if v2400 == v2411 {
		v2493 = v2459
		v2494 = v2460
		goto L469
	} else {
		goto L471
	}
L471:
	;
	if base.B2i32(base.Ui32(v2400) < base.Ui32(v2459))&base.B2i32(base.Ui32(v2460) <= base.Ui32(v2400)) == int32(0) {
		goto L472
	} else {
		goto L473
	}
L472:
	;
	if v2400 == int32(0) {
		goto L476
	} else {
		goto L477
	}
L473:
	;
	goto L474
L474:
	;
	v2481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2400)), 4, 4)))
	if int32(15) < v2481 {
		v2493 = v2459
		v2494 = v2460
		goto L469
	} else {
		goto L479
	}
L475:
	;
	v2493 = v2459
	v2494 = v2460
	goto L469
L476:
	;
	F_dlfree(m, v2400)
	mBase = m.M
	goto L475
L477:
	;
	v2472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v2472 == int32(0) {
		goto L476
	} else {
		goto L478
	}
L478:
	;
	v2476 = F_malloc_usable_size(m, v2400)
	mBase = m.M
	v2479 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v2476))
	goto L476
L479:
	;
	v2486 = v215 + v2481<<(uint(int32(2))%32)
	v2487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2486)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2400)), 0, 4))) = v2487
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2486)), 0, 4))) = v2400
	v2490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	v2491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v2493 = v2490
	v2494 = v2491
	goto L469
L480:
	;
	if v2411 == int32(0) {
		goto L484
	} else {
		goto L485
	}
L481:
	;
	goto L482
L482:
	;
	v2512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2411)), 4, 4)))
	if int32(15) < v2512 {
		v2561 = v2406
		v2564 = v2409
		v2568 = v2413
		goto L48
	} else {
		goto L487
	}
L483:
	;
	v2561 = v2406
	v2564 = v2409
	v2568 = v2413
	goto L48
L484:
	;
	F_dlfree(m, v2411)
	mBase = m.M
	goto L483
L485:
	;
	v2503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v2503 == int32(0) {
		goto L484
	} else {
		goto L486
	}
L486:
	;
	v2507 = F_malloc_usable_size(m, v2411)
	mBase = m.M
	v2510 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v2507))
	goto L484
L487:
	;
	v2517 = v215 + v2512<<(uint(int32(2))%32)
	v2518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2517)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2411)), 0, 4))) = v2518
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2517)), 0, 4))) = v2411
	v2561 = v2406
	v2564 = v2409
	v2568 = v2413
	goto L48
L488:
	;
	v2611 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2561)), 0, 1))) = uint8(v2611)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v2568 + int32(1)
	v2622 = v212
	v2623 = v2561
	goto L4
L489:
	;
	v2602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2564)), 4, 4)))
	if int32(15) < v2602 {
		goto L488
	} else {
		goto L498
	}
L490:
	;
	v2588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	if base.Ui32(v2564) < base.Ui32(v2588) {
		goto L489
	} else {
		goto L493
	}
L491:
	;
	goto L492
L492:
	;
	if v2564 == int32(0) {
		goto L495
	} else {
		goto L496
	}
L493:
	;
	goto L492
L494:
	;
	goto L488
L495:
	;
	F_dlfree(m, v2564)
	mBase = m.M
	goto L494
L496:
	;
	v2593 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v2593 == int32(0) {
		goto L495
	} else {
		goto L497
	}
L497:
	;
	v2597 = F_malloc_usable_size(m, v2564)
	mBase = m.M
	v2600 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v2597))
	goto L495
L498:
	;
	v2608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v2602<<(uint(int32(2))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2564)), 0, 4))) = v2608
	goto L488
}
