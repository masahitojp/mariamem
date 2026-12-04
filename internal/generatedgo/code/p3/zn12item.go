package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12Item_decimalC2EP3THDPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v22 int32
	_ = v22
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v45 int64
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	v6 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v13
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v6)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v6
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v13
	v29, v29__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(32), v29, v29__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))) = uint16(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(-72057594037927932)
	v36 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v36)
	if v22&int32(4096) != 0 {
		v42 = int32(223)
	} else {
		v42 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v42
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v45
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v45
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v48
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l0
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 2320, 4)))
	if v52 == int32(0) {
	} else {
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 560, 4)))
		v56 = int32(1)
		if base.Ui32(v56) < base.Ui32(v55-v56) {
		} else {
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 512, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 512, 4))) = v60 + int32(1)
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(16269568)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16268692)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = l0 + int32(104)
	v82 = F__Z14str2my_decimaljPKcmPK15charset_info_stP10my_decimalPS0_(m, int32(30), l2, l3, l4, l0+int32(84), v11+int32(12))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		v84 = int32(m.ExcTag)
		v85 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v11
		v88 = F__ZN16Item_basic_valueD2Ev(m, l0)
		mBase = m.M
		v91 = m.ExcPending
		if v91 != 0 {
		} else {
			{
				m.ExcTag = uint32(v84)
				m.ExcVals[0] = uint64(v85)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4))) = l2
		if l2 != 0 {
			v95 = F_strlen(m, l2)
			mBase = m.M
			v96 = v95
		} else {
			v96 = int32(0)
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4))) = v96
		v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 1))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v98)
		v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v101 = v98 + v100
		v102 = int32(0)
		v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
		v108 = int32(65535)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = (v101 + base.B2i32(v98 != v102) + (v105^int32(1))&base.B2i32(v101&v108 != v102)) & v108
		m.G0 = v11 + int32(16)
		return l0
	}
}
func F__ZN12Item_decimalC2EP3THDxb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v18 int32
	_ = v18
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v41 int64
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v97 int64
	_ = v97
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int64
	_ = v106
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v128 int64
	_ = v128
	var v133 int32
	_ = v133
	var v137 int64
	_ = v137
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v160 int64
	_ = v160
	var v163 int64
	_ = v163
	var v167 int32
	_ = v167
	var v168 int64
	_ = v168
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v178 int64
	_ = v178
	var v179 int32
	_ = v179
	var v183 int64
	_ = v183
	var v185 int64
	_ = v185
	var v186 int64
	_ = v186
	var v188 int64
	_ = v188
	var v194 int64
	_ = v194
	var v199 int32
	_ = v199
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v234 int64
	_ = v234
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v273 int32
	_ = v273
	var v276 int64
	_ = v276
	var v277 int32
	_ = v277
	var v282 int64
	_ = v282
	var v283 int64
	_ = v283
	var v286 int64
	_ = v286
	var v287 int64
	_ = v287
	var v293 int64
	_ = v293
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v305 int64
	_ = v305
	var v311 int32
	_ = v311
	var v312 int64
	_ = v312
	var v319 int64
	_ = v319
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v328 int64
	_ = v328
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v352 int64
	_ = v352
	var v359 int32
	_ = v359
	var v363 int64
	_ = v363
	var v377 int32
	_ = v377
	var v380 int32
	_ = v380
	var v384 int32
	_ = v384
	var v386 int64
	_ = v386
	var v389 int64
	_ = v389
	var v393 int32
	_ = v393
	var v394 int64
	_ = v394
	var v395 int32
	_ = v395
	var v402 int32
	_ = v402
	var v405 int64
	_ = v405
	var v406 int32
	_ = v406
	var v411 int64
	_ = v411
	var v413 int64
	_ = v413
	var v414 int64
	_ = v414
	var v416 int64
	_ = v416
	var v422 int64
	_ = v422
	var v427 int32
	_ = v427
	var v430 int32
	_ = v430
	var v436 int32
	_ = v436
	var v437 int64
	_ = v437
	var v444 int64
	_ = v444
	var v446 int32
	_ = v446
	var v452 int32
	_ = v452
	var v453 int64
	_ = v453
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v475 int32
	_ = v475
	var v477 int64
	_ = v477
	var v484 int32
	_ = v484
	var v488 int64
	_ = v488
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v511 int32
	_ = v511
	var v513 int64
	_ = v513
	var v516 int64
	_ = v516
	var v520 int32
	_ = v520
	var v521 int64
	_ = v521
	var v522 int32
	_ = v522
	var v529 int32
	_ = v529
	var v531 int64
	_ = v531
	var v533 int32
	_ = v533
	var v538 int64
	_ = v538
	var v540 int64
	_ = v540
	var v541 int64
	_ = v541
	var v543 int64
	_ = v543
	var v549 int64
	_ = v549
	var v554 int32
	_ = v554
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v575 int32
	_ = v575
	var v578 int64
	_ = v578
	var v586 int64
	_ = v586
	var v589 int64
	_ = v589
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int64
	_ = v612
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	v5 = int32(0)
	v8 = m.G0
	v9 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v9
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v5)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v5
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v9
	v25, v25__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(32), v25, v25__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 2))) = uint16(v5)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 8))) = int64(-72057594037927932)
	v32 = int32(61)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 1))) = uint8(v32)
	if v18&int32(4096) != 0 {
		v38 = int32(223)
	} else {
		v38 = int32(255)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v38
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 8))) = v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8))) = v41
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v44
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l0
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 2320, 4)))
	if v48 == int32(0) {
	} else {
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 560, 4)))
		v52 = int32(1)
		if base.Ui32(v52) < base.Ui32(v51-v52) {
		} else {
			v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 512, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 512, 4))) = v56 + int32(1)
		}
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(18522012)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(16269568)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16268692)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = l0 + int32(104)
	v74 = l0 + int32(84)
	if l3 != 0 {
		v75 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 1))) = uint8(v75)
		if l2 != int64(0) {
			v85 = int32(1)
			if base.Ui64(int64(1000000000)) <= base.Ui64(l2) {
				v91 = v85
				v92 = l2
				for {
					v97 = base.I64_div_u_s(v92, int64(1000000000))
					v99 = v91 + int32(1)
					if base.Ui64(int64(999999999999999999)) < base.Ui64(v92) {
						v91 = v99
						v92 = v97
						continue
					} else {
						break
					}
					break
				}
				v105 = v99
				v106 = v97
			} else {
				v105 = v85
				v106 = l2
			}
			v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
			if v110 < v105 {
				v113 = v110
				v114 = int32(2)
			} else {
				v113 = v105
				v114 = v75
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = int32(0)
			v117 = int32(9)
			v120 = v113*v117 - v117
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v120
			if v106 != int64(0) {
				v126 = v120
				v128 = v106
				for {
					v133 = v126 + int32(1)
					v137 = base.I64_div_u_s(v128, int64(10))
					if base.Ui64(int64(9)) < base.Ui64(v128) {
						v126 = v133
						v128 = v137
						continue
					} else {
						break
					}
					break
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v133
			} else {
			}
			if v113 == int32(0) {
			} else {
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
				v152 = v149 + v113<<(uint(int32(2))%32)
				if v113&int32(1) == int32(0) {
					v167 = v152
					v168 = l2
					v169 = v113
				} else {
					v158 = v152 - int32(4)
					v160 = base.I64_div_u_s(l2, int64(1000000000))
					v163 = v160*int64(3294967296) + l2
					*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 4))) = uint32(v163)
					v167 = v158
					v168 = v160
					v169 = v113 - int32(1)
				}
				if v113 == int32(1) {
				} else {
					v176 = v167 - int32(8)
					v178 = v168
					v179 = v169
					for {
						v183 = base.I64_div_u_s(v178, int64(1000000000))
						v185 = base.I64_div_u_s(v178, int64(1000000000000000000))
						v186 = int64(3294967296)
						v188 = v183 + v185*v186
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 4))) = uint32(v188)
						v194 = v183*v186 + v178
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176+int32(4))), 0, 4))) = uint32(v194)
						v199 = v179 - int32(2)
						if v199 != 0 {
							v176 = v176 - int32(8)
							v178 = v185
							v179 = v199
							continue
						} else {
							break
						}
						break
					}
				}
			}
			v224 = v114
		} else {
			v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
			v209 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v208)), 0, 4))) = v209
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 1))) = uint8(v209)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = int64(1)
			v224 = v209
		}
		v602 = v224
	} else {
		v225 = int32(0)
		v234 = int64(base.Ui64(l2) >> (uint(int64(63)) % 64))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 1))) = uint8(v234)
		if l2 < int64(0) {
			if l2 == int64(-9223372036854775807-1) {
				v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
				if v241 <= int32(2) {
					v245 = v241
					v246 = int32(2)
				} else {
					v245 = int32(3)
					v246 = v225
				}
				v247 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = v247
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v245*int32(9) - int32(8)
				if v245 == v247 {
					v562 = v246
					v601 = v562
				} else {
					v257 = v245 << (uint(int32(2)) % 32)
					v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
					if v245 == int32(1) {
						v575 = v258 + v257
						v578 = int64(-9223372036854775807 - 1)
						v586 = base.I64_div_u_s(v578, int64(1000000000))
						v589 = v586*int64(3294967296) + v578
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575-int32(4))), 0, 4))) = uint32(v589)
						v601 = v246
					} else {
						v273 = v258 + v257 - int32(8)
						v276 = int64(-9223372036854775807 - 1)
						v277 = v245 & int32(-2)
						for {
							v282 = base.I64_div_u_s(v276, int64(1000000000000000000))
							v283 = int64(3294967296)
							v286 = base.I64_div_u_s(v276, int64(1000000000))
							v287 = v282*v283 + v286
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273)), 0, 4))) = uint32(v287)
							v293 = v276 + v286*v283
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273+int32(4))), 0, 4))) = uint32(v293)
							v296 = v273 - int32(8)
							v298 = v277 - int32(2)
							if v298 != 0 {
								v273 = v296
								v276 = v282
								v277 = v298
								continue
							} else {
								break
							}
							break
						}
						if v245&int32(1) == int32(0) {
							v562 = v246
							v601 = v562
						} else {
							v575 = v296 + int32(8)
							v578 = v282
							v586 = base.I64_div_u_s(v578, int64(1000000000))
							v589 = v586*int64(3294967296) + v578
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575-int32(4))), 0, 4))) = uint32(v589)
							v601 = v246
						}
					}
				}
			} else {
				v303 = int32(1)
				v305 = int64(0) - l2
				if base.Ui64(int64(1000000000)) <= base.Ui64(v305) {
					v311 = v303
					v312 = v305
					for {
						v319 = base.I64_div_u_s(v312, int64(1000000000))
						v321 = v311 + int32(1)
						if base.Ui64(int64(999999999999999999)) < base.Ui64(v312) {
							v311 = v321
							v312 = v319
							continue
						} else {
							break
						}
						break
					}
					v327 = v321
					v328 = v319
				} else {
					v327 = v303
					v328 = v305
				}
				v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
				if v334 < v327 {
					v337 = v334
					v338 = int32(2)
				} else {
					v337 = v327
					v338 = v225
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = int32(0)
				v341 = int32(9)
				v344 = v337*v341 - v341
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v344
				if v328 != int64(0) {
					v350 = v344
					v352 = v328
					for {
						v359 = v350 + int32(1)
						v363 = base.I64_div_u_s(v352, int64(10))
						if base.Ui64(int64(9)) < base.Ui64(v352) {
							v350 = v359
							v352 = v363
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v359
				} else {
				}
				if v337 == int32(0) {
					v562 = v338
				} else {
					v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
					v380 = v377 + v337<<(uint(int32(2))%32)
					if v337&int32(1) != 0 {
						v384 = v380 - int32(4)
						v386 = base.I64_div_u_s(v305, int64(1000000000))
						v389 = v386*int64(3294967296) - l2
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4))) = uint32(v389)
						v393 = v384
						v394 = v386
						v395 = v337 - int32(1)
					} else {
						v393 = v380
						v394 = v305
						v395 = v337
					}
					if v337 == int32(1) {
						v562 = v338
					} else {
						v402 = v393 - int32(8)
						v405 = v394
						v406 = v395
						for {
							v411 = base.I64_div_u_s(v405, int64(1000000000))
							v413 = base.I64_div_u_s(v405, int64(1000000000000000000))
							v414 = int64(3294967296)
							v416 = v411 + v413*v414
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4))) = uint32(v416)
							v422 = v411*v414 + v405
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402+int32(4))), 0, 4))) = uint32(v422)
							v427 = v406 - int32(2)
							if v427 != 0 {
								v402 = v402 - int32(8)
								v405 = v413
								v406 = v427
								continue
							} else {
								break
							}
							break
						}
						v562 = v338
					}
				}
				v601 = v562
			}
		} else {
			if l2 == int64(0) {
				v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
				v566 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v565)), 0, 4))) = v566
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 12, 1))) = uint8(v566)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 8))) = int64(1)
				v601 = v566
			} else {
				v430 = int32(1)
				if base.Ui64(int64(1000000000)) <= base.Ui64(l2) {
					v436 = v430
					v437 = l2
					for {
						v444 = base.I64_div_u_s(v437, int64(1000000000))
						v446 = v436 + int32(1)
						if base.Ui64(int64(999999999999999999)) < base.Ui64(v437) {
							v436 = v446
							v437 = v444
							continue
						} else {
							break
						}
						break
					}
					v452 = v446
					v453 = v444
				} else {
					v452 = v430
					v453 = l2
				}
				v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
				if v459 < v452 {
					v462 = v459
					v463 = int32(2)
				} else {
					v462 = v452
					v463 = v225
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4))) = int32(0)
				v466 = int32(9)
				v469 = v462*v466 - v466
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v469
				if v453 != int64(0) {
					v475 = v469
					v477 = v453
					for {
						v484 = v475 + int32(1)
						v488 = base.I64_div_u_s(v477, int64(10))
						if base.Ui64(int64(9)) < base.Ui64(v477) {
							v475 = v484
							v477 = v488
							continue
						} else {
							break
						}
						break
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v484
				} else {
				}
				if v462 == int32(0) {
					v562 = v463
				} else {
					v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 16, 4)))
					v505 = v502 + v462<<(uint(int32(2))%32)
					if v462&int32(1) == int32(0) {
						v520 = v505
						v521 = l2
						v522 = v462
					} else {
						v511 = v505 - int32(4)
						v513 = base.I64_div_u_s(l2, int64(1000000000))
						v516 = v513*int64(3294967296) + l2
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 4))) = uint32(v516)
						v520 = v511
						v521 = v513
						v522 = v462 - int32(1)
					}
					if v462 == int32(1) {
						v562 = v463
					} else {
						v529 = v520 - int32(8)
						v531 = v521
						v533 = v522
						for {
							v538 = base.I64_div_u_s(v531, int64(1000000000))
							v540 = base.I64_div_u_s(v531, int64(1000000000000000000))
							v541 = int64(3294967296)
							v543 = v538 + v540*v541
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 0, 4))) = uint32(v543)
							v549 = v538*v541 + v531
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529+int32(4))), 0, 4))) = uint32(v549)
							v554 = v533 - int32(2)
							if v554 != 0 {
								v529 = v529 - int32(8)
								v531 = v540
								v533 = v554
								continue
							} else {
								break
							}
							break
						}
						v562 = v463
					}
				}
				v601 = v562
			}
		}
		v602 = v601
	}
	if v602&int32(30) == int32(0) {
		v620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 1))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v620)
		v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v623 = v620 + v622
		v624 = int32(0)
		v627 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
		v630 = int32(65535)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = (v623 + base.B2i32(v620 != v624) + (v627^int32(1))&base.B2i32(v623&v630 != v624)) & v630
		return l0
	} else {
		v609 = F__Z25decimal_operation_resultsiPKcS0_(m, v602, int32(8953159), int32(8763149))
		mBase = m.M
		v610 = m.ExcPending
		if v610 != 0 {
			v611 = int32(m.ExcTag)
			v612 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			v615 = F__ZN16Item_basic_valueD2Ev(m, l0)
			mBase = m.M
			v618 = m.ExcPending
			if v618 != 0 {
			} else {
				{
					m.ExcTag = uint32(v611)
					m.ExcVals[0] = uint64(v612)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			v620 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 1))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v620)
			v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v623 = v620 + v622
			v624 = int32(0)
			v627 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))))
			v630 = int32(65535)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = (v623 + base.B2i32(v620 != v624) + (v627^int32(1))&base.B2i32(v623&v630 != v624)) & v630
			return l0
		}
	}
}
func F__ZN12Item_decimalD0Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16260496)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = int32(16269568)
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
	if v7 == int32(1) {
		v10 = m.G0
		v11 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v11)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		F_my_free(m, v13)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			m.ExcPending = 0
			m.G0 = v10
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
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
func F__ZN12Item_extract5printEP6String15enum_query_type(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v12 = F__ZN6String6appendEPKcm(m, l1, int32(8897231), int32(8))
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14<<(uint(int32(2))%32))), 16636992, 4)))
		v18 = F_strlen(m, v17)
		mBase = m.M
		v19 = F__ZN6String6appendEPKcm(m, l1, v17, v18)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return
		} else {
			v23 = F__ZN6String6appendEPKcm(m, l1, int32(8922030), int32(6))
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 296, 4)))
				m.T0[v28].(func(*base.Module, int32, int32, int32))(m, v26, l1, l2)
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					return
				} else {
					v31 = int32(41)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 15, 1))) = uint8(v31)
					v36 = F__ZN6String6appendEPKcm(m, l1, v8+int32(15), int32(1))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return
					} else {
						m.G0 = v8 + int32(16)
						return
					}
				}
			}
		}
	}
}
func F__ZN12Item_func_ge22date_conds_transformerEP3THDPh(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int64
	_ = v93
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v118 int64
	_ = v118
	var v150 int64
	_ = v150
	var v152 int64
	_ = v152
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v167, v167__h uint64
	_, _ = v167, v167__h
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v202 int64
	_ = v202
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v227 int64
	_ = v227
	var v259 int64
	_ = v259
	var v261 int64
	_ = v261
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v276, v276__h uint64
	_, _ = v276, v276__h
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v311 int64
	_ = v311
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v334 int32
	_ = v334
	var v336 int64
	_ = v336
	var v368 int64
	_ = v368
	var v370 int64
	_ = v370
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v385, v385__h uint64
	_, _ = v385, v385__h
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v420 int64
	_ = v420
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v443 int32
	_ = v443
	var v445 int64
	_ = v445
	var v477 int64
	_ = v477
	var v479 int64
	_ = v479
	var v484 int32
	_ = v484
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v494, v494__h uint64
	_, _ = v494, v494__h
	var v508 int32
	_ = v508
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v17 = v14 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = l1
	v19, v19__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v17, int32(4), v19, v19__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = l0
	v23 = F__ZN22Date_cmp_func_rewriter28check_cond_match_and_prepareEP24Item_bool_rowready_func2(m, v17, l0)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		return int32(0)
	} else {
		if v23 != 0 {
			v27 = m.G0
			v29 = v27 - int32(16)
			m.G0 = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
			switch v31 - int32(4) {
			case 0, 2:
				v55, v55__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v29, int32(0), v55, v55__h)
				v58 = int32(1)
				v60 = F__ZNK22Date_cmp_func_rewriter12create_boundEjjRK10TimeOfDay6(m, v17, v58, v58, v29)
				mBase = m.M
				v61 = m.ExcPending
				if v61 != 0 {
					return int32(0)
				} else {
					v62 = v60
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v62
					v64 = v62
					if v64 == int32(0) {
						m.G0 = v29 + int32(16)
						v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
						F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
						mBase = m.M
						v549 = m.ExcPending
						if v549 != 0 {
							return int32(0)
						} else {
							m.G0 = v14 + int32(32)
							return v547
						}
					} else {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
						v68 = m.G0
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
						switch v69 - int32(4) {
						case 0:
							v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
							v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 20, 4)))
							v402 = F_alloc_root(m, v400, int32(440))
							mBase = m.M
							v403 = m.ExcPending
							if v403 != 0 {
								m.ExcPending = 0
								m.G0 = v68
								F__ZSt9terminatev(m)
								mBase = m.M
								v409 = m.ExcPending
								if v409 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v402 == int32(0) {
									v508 = v4
								} else {
									v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v413 = F__ZN4ItemC2EP3THD(m, v402, v412)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 96, 4))) = int32(2)
									v416 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 80, 4))) = v416
									v418 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 112, 1))) = uint8(v418)
									v420 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 104, 8))) = v420
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 92, 4))) = v64
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 88, 4))) = v67
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 120, 8))) = v420
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4))) = int32(16362360)
									v429 = v413 + int32(88)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 84, 4))) = v429
									v431 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 68, 2))))
									v433 = v431 & int32(65531)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 68, 2))) = uint16(v433)
									v435 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 70, 2))))
									v436 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 12, 4))) = int32(18522012)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4))) = int32(16363304)
									v443 = v435 | v436
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 70, 2))) = uint16(v443)
									v445 = int64(80)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 200, 8))) = v445
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 192, 4))) = v413 + int32(210)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 184, 8))) = v420
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 168, 4))) = v416
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 164, 1))) = uint8(v418)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 148, 4))) = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 144, 4))) = int32(18769668)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 140, 4))) = v413 + int32(92)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 136, 4))) = v429
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 208, 2))) = uint16(v416)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 300, 8))) = v445
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 309, 1))) = uint8(v416)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 292, 4))) = v413 + int32(310)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 196, 4))) = v416
									v477 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
									v479 = v477 * int64(21)
									if base.I32_wrap_i64(int64(base.Ui64(v479)>>(uint(int64(32))%64))) != 0 {
										v484 = int32(-1)
									} else {
										v484 = base.I32_wrap_i64(v479)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 4, 4))) = v484
									v486 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 308, 1))) = uint8(v486)
									v488 = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 392, 4))) = v488
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 296, 4))) = v486
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 412, 2))) = uint16(v486)
									v494, v494__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v413, int32(396), v494, v494__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 416, 4))) = v488
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 436, 2))) = uint16(v486)
									base.Simd_p_v128_store(m, v413, int32(420), v494, v494__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 128, 4))) = int32(16235272)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4))) = int32(16234360)
									v508 = v413
								}
								v520 = v508
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v520
								if v520 == int32(0) {
									m.G0 = v29 + int32(16)
									v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
									mBase = m.M
									v549 = m.ExcPending
									if v549 != 0 {
										return int32(0)
									} else {
										m.G0 = v14 + int32(32)
										return v547
									}
								} else {
									v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
									v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 44, 4)))
									v527 = m.T0[v526].(func(*base.Module, int32, int32, int32) int32)(m, v520, v524, v29)
									mBase = m.M
									v528 = m.ExcPending
									if v528 != 0 {
										return int32(0)
									} else {
										if v527 != 0 {
										} else {
											v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v529
										}
										m.G0 = v29 + int32(16)
										v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
										F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
										mBase = m.M
										v549 = m.ExcPending
										if v549 != 0 {
											return int32(0)
										} else {
											m.G0 = v14 + int32(32)
											return v547
										}
									}
								}
							}
						case 1:
							v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
							v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 20, 4)))
							v293 = F_alloc_root(m, v291, int32(440))
							mBase = m.M
							v294 = m.ExcPending
							if v294 != 0 {
								m.ExcPending = 0
								m.G0 = v68
								F__ZSt9terminatev(m)
								mBase = m.M
								v300 = m.ExcPending
								if v300 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v293 == int32(0) {
									v508 = v4
									v520 = v508
								} else {
									v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v304 = F__ZN4ItemC2EP3THD(m, v293, v303)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 96, 4))) = int32(2)
									v307 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 80, 4))) = v307
									v309 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 112, 1))) = uint8(v309)
									v311 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 104, 8))) = v311
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 92, 4))) = v64
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 88, 4))) = v67
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 120, 8))) = v311
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4))) = int32(16362360)
									v320 = v304 + int32(88)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 84, 4))) = v320
									v322 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 68, 2))))
									v324 = v322 & int32(65531)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 68, 2))) = uint16(v324)
									v326 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 70, 2))))
									v327 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 12, 4))) = int32(18522012)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4))) = int32(16363304)
									v334 = v326 | v327
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 70, 2))) = uint16(v334)
									v336 = int64(80)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 200, 8))) = v336
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 192, 4))) = v304 + int32(210)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 184, 8))) = v311
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 168, 4))) = v307
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 164, 1))) = uint8(v309)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 148, 4))) = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 144, 4))) = int32(18769668)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 140, 4))) = v304 + int32(92)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 136, 4))) = v320
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 208, 2))) = uint16(v307)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 300, 8))) = v336
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 309, 1))) = uint8(v307)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 292, 4))) = v304 + int32(310)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 196, 4))) = v307
									v368 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
									v370 = v368 * int64(21)
									if base.I32_wrap_i64(int64(base.Ui64(v370)>>(uint(int64(32))%64))) != 0 {
										v375 = int32(-1)
									} else {
										v375 = base.I32_wrap_i64(v370)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4))) = v375
									v377 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 308, 1))) = uint8(v377)
									v379 = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 392, 4))) = v379
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 296, 4))) = v377
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 412, 2))) = uint16(v377)
									v385, v385__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v304, int32(396), v385, v385__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 416, 4))) = v379
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 436, 2))) = uint16(v377)
									base.Simd_p_v128_store(m, v304, int32(420), v385, v385__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 128, 4))) = int32(16234312)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4))) = int32(16233400)
									v520 = v304
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v520
								if v520 == int32(0) {
									m.G0 = v29 + int32(16)
									v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
									mBase = m.M
									v549 = m.ExcPending
									if v549 != 0 {
										return int32(0)
									} else {
										m.G0 = v14 + int32(32)
										return v547
									}
								} else {
									v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
									v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 44, 4)))
									v527 = m.T0[v526].(func(*base.Module, int32, int32, int32) int32)(m, v520, v524, v29)
									mBase = m.M
									v528 = m.ExcPending
									if v528 != 0 {
										return int32(0)
									} else {
										if v527 != 0 {
										} else {
											v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v529
										}
										m.G0 = v29 + int32(16)
										v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
										F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
										mBase = m.M
										v549 = m.ExcPending
										if v549 != 0 {
											return int32(0)
										} else {
											m.G0 = v14 + int32(32)
											return v547
										}
									}
								}
							}
						case 2:
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4)))
							v75 = F_alloc_root(m, v73, int32(440))
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								m.ExcPending = 0
								m.G0 = v68
								F__ZSt9terminatev(m)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v75 == int32(0) {
									v508 = v4
									v520 = v508
								} else {
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v86 = F__ZN4ItemC2EP3THD(m, v75, v85)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 96, 4))) = int32(2)
									v89 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 80, 4))) = v89
									v91 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 112, 1))) = uint8(v91)
									v93 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 104, 8))) = v93
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 92, 4))) = v64
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 88, 4))) = v67
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 120, 8))) = v93
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = int32(16362360)
									v102 = v86 + int32(88)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 84, 4))) = v102
									v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 68, 2))))
									v106 = v104 & int32(65531)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 68, 2))) = uint16(v106)
									v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 70, 2))))
									v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4))) = int32(18522012)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = int32(16363304)
									v116 = v108 | v109
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 70, 2))) = uint16(v116)
									v118 = int64(80)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 200, 8))) = v118
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 192, 4))) = v86 + int32(210)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 184, 8))) = v93
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 168, 4))) = v89
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 164, 1))) = uint8(v91)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 148, 4))) = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 144, 4))) = int32(18769668)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 140, 4))) = v86 + int32(92)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 136, 4))) = v102
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 208, 2))) = uint16(v89)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 300, 8))) = v118
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 309, 1))) = uint8(v89)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 292, 4))) = v86 + int32(310)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 196, 4))) = v89
									v150 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
									v152 = v150 * int64(21)
									if base.I32_wrap_i64(int64(base.Ui64(v152)>>(uint(int64(32))%64))) != 0 {
										v157 = int32(-1)
									} else {
										v157 = base.I32_wrap_i64(v152)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4))) = v157
									v159 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 308, 1))) = uint8(v159)
									v161 = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 392, 4))) = v161
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 296, 4))) = v159
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 412, 2))) = uint16(v159)
									v167, v167__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v86, int32(396), v167, v167__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 416, 4))) = v161
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 436, 2))) = uint16(v159)
									base.Simd_p_v128_store(m, v86, int32(420), v167, v167__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 128, 4))) = int32(16232392)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = int32(16231480)
									v520 = v86
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v520
								if v520 == int32(0) {
									m.G0 = v29 + int32(16)
									v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
									mBase = m.M
									v549 = m.ExcPending
									if v549 != 0 {
										return int32(0)
									} else {
										m.G0 = v14 + int32(32)
										return v547
									}
								} else {
									v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
									v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 44, 4)))
									v527 = m.T0[v526].(func(*base.Module, int32, int32, int32) int32)(m, v520, v524, v29)
									mBase = m.M
									v528 = m.ExcPending
									if v528 != 0 {
										return int32(0)
									} else {
										if v527 != 0 {
										} else {
											v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v529
										}
										m.G0 = v29 + int32(16)
										v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
										F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
										mBase = m.M
										v549 = m.ExcPending
										if v549 != 0 {
											return int32(0)
										} else {
											m.G0 = v14 + int32(32)
											return v547
										}
									}
								}
							}
						case 3:
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
							v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 20, 4)))
							v184 = F_alloc_root(m, v182, int32(440))
							mBase = m.M
							v185 = m.ExcPending
							if v185 != 0 {
								m.ExcPending = 0
								m.G0 = v68
								F__ZSt9terminatev(m)
								mBase = m.M
								v191 = m.ExcPending
								if v191 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v184 == int32(0) {
									v508 = v4
									v520 = v508
								} else {
									v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v195 = F__ZN4ItemC2EP3THD(m, v184, v194)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 96, 4))) = int32(2)
									v198 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 80, 4))) = v198
									v200 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 112, 1))) = uint8(v200)
									v202 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 104, 8))) = v202
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 92, 4))) = v64
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 88, 4))) = v67
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 120, 8))) = v202
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = int32(16362360)
									v211 = v195 + int32(88)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 84, 4))) = v211
									v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 68, 2))))
									v215 = v213 & int32(65531)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 68, 2))) = uint16(v215)
									v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 70, 2))))
									v218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 12, 4))) = int32(18522012)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = int32(16363304)
									v225 = v217 | v218
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 70, 2))) = uint16(v225)
									v227 = int64(80)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 200, 8))) = v227
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 192, 4))) = v195 + int32(210)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 184, 8))) = v202
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 168, 4))) = v198
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 164, 1))) = uint8(v200)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 148, 4))) = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 144, 4))) = int32(18769668)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 140, 4))) = v195 + int32(92)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 136, 4))) = v211
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 208, 2))) = uint16(v198)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 300, 8))) = v227
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 309, 1))) = uint8(v198)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 292, 4))) = v195 + int32(310)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 196, 4))) = v198
									v259 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
									v261 = v259 * int64(21)
									if base.I32_wrap_i64(int64(base.Ui64(v261)>>(uint(int64(32))%64))) != 0 {
										v266 = int32(-1)
									} else {
										v266 = base.I32_wrap_i64(v261)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 4))) = v266
									v268 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 308, 1))) = uint8(v268)
									v270 = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 392, 4))) = v270
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 296, 4))) = v268
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 412, 2))) = uint16(v268)
									v276, v276__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v195, int32(396), v276, v276__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 416, 4))) = v270
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 436, 2))) = uint16(v268)
									base.Simd_p_v128_store(m, v195, int32(420), v276, v276__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 128, 4))) = int32(16233352)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = int32(16232440)
									v520 = v195
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v520
								if v520 == int32(0) {
									m.G0 = v29 + int32(16)
									v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
									mBase = m.M
									v549 = m.ExcPending
									if v549 != 0 {
										return int32(0)
									} else {
										m.G0 = v14 + int32(32)
										return v547
									}
								} else {
									v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
									v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 44, 4)))
									v527 = m.T0[v526].(func(*base.Module, int32, int32, int32) int32)(m, v520, v524, v29)
									mBase = m.M
									v528 = m.ExcPending
									if v528 != 0 {
										return int32(0)
									} else {
										if v527 != 0 {
										} else {
											v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v529
										}
										m.G0 = v29 + int32(16)
										v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
										F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
										mBase = m.M
										v549 = m.ExcPending
										if v549 != 0 {
											return int32(0)
										} else {
											m.G0 = v14 + int32(32)
											return v547
										}
									}
								}
							}
						default:
							v508 = v4
							v520 = v508
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v520
							if v520 == int32(0) {
								m.G0 = v29 + int32(16)
								v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
								F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
								mBase = m.M
								v549 = m.ExcPending
								if v549 != 0 {
									return int32(0)
								} else {
									m.G0 = v14 + int32(32)
									return v547
								}
							} else {
								v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
								v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
								v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 44, 4)))
								v527 = m.T0[v526].(func(*base.Module, int32, int32, int32) int32)(m, v520, v524, v29)
								mBase = m.M
								v528 = m.ExcPending
								if v528 != 0 {
									return int32(0)
								} else {
									if v527 != 0 {
									} else {
										v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v529
									}
									m.G0 = v29 + int32(16)
									v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
									mBase = m.M
									v549 = m.ExcPending
									if v549 != 0 {
										return int32(0)
									} else {
										m.G0 = v14 + int32(32)
										return v547
									}
								}
							}
						}
					}
				}
			case 1, 3:
				v36 = int32(999999)
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
				v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 8, 2))))
				v42 = int32(3)
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-v40)<<(uint(v42)%32))), 18550368, 4)))
				v45 = base.I32_rem_s(v36, v44)
				v48, v48__h = base.Simd_p_i32x4_replace_lane(0x3b00000017, 0x3b, v42, v36-v45)
				base.Simd_p_v128_store(m, v29, int32(0), v48, v48__h)
				v53 = F__ZNK22Date_cmp_func_rewriter12create_boundEjjRK10TimeOfDay6(m, v17, int32(12), int32(31), v29)
				mBase = m.M
				v54 = m.ExcPending
				if v54 != 0 {
					return int32(0)
				} else {
					v62 = v53
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v62
					v64 = v62
					if v64 == int32(0) {
						m.G0 = v29 + int32(16)
						v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
						F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
						mBase = m.M
						v549 = m.ExcPending
						if v549 != 0 {
							return int32(0)
						} else {
							m.G0 = v14 + int32(32)
							return v547
						}
					} else {
						v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
						v68 = m.G0
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
						switch v69 - int32(4) {
						case 0:
							v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
							v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 20, 4)))
							v402 = F_alloc_root(m, v400, int32(440))
							mBase = m.M
							v403 = m.ExcPending
							if v403 != 0 {
								m.ExcPending = 0
								m.G0 = v68
								F__ZSt9terminatev(m)
								mBase = m.M
								v409 = m.ExcPending
								if v409 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v402 == int32(0) {
									v508 = v4
								} else {
									v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v413 = F__ZN4ItemC2EP3THD(m, v402, v412)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 96, 4))) = int32(2)
									v416 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 80, 4))) = v416
									v418 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 112, 1))) = uint8(v418)
									v420 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 104, 8))) = v420
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 92, 4))) = v64
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 88, 4))) = v67
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 120, 8))) = v420
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4))) = int32(16362360)
									v429 = v413 + int32(88)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 84, 4))) = v429
									v431 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 68, 2))))
									v433 = v431 & int32(65531)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 68, 2))) = uint16(v433)
									v435 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 70, 2))))
									v436 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 12, 4))) = int32(18522012)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4))) = int32(16363304)
									v443 = v435 | v436
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 70, 2))) = uint16(v443)
									v445 = int64(80)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 200, 8))) = v445
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 192, 4))) = v413 + int32(210)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 184, 8))) = v420
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 168, 4))) = v416
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 164, 1))) = uint8(v418)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 148, 4))) = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 144, 4))) = int32(18769668)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 140, 4))) = v413 + int32(92)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 136, 4))) = v429
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 208, 2))) = uint16(v416)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 300, 8))) = v445
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 309, 1))) = uint8(v416)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 292, 4))) = v413 + int32(310)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 196, 4))) = v416
									v477 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
									v479 = v477 * int64(21)
									if base.I32_wrap_i64(int64(base.Ui64(v479)>>(uint(int64(32))%64))) != 0 {
										v484 = int32(-1)
									} else {
										v484 = base.I32_wrap_i64(v479)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 4, 4))) = v484
									v486 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 308, 1))) = uint8(v486)
									v488 = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 392, 4))) = v488
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 296, 4))) = v486
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 412, 2))) = uint16(v486)
									v494, v494__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v413, int32(396), v494, v494__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 416, 4))) = v488
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 436, 2))) = uint16(v486)
									base.Simd_p_v128_store(m, v413, int32(420), v494, v494__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 128, 4))) = int32(16235272)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4))) = int32(16234360)
									v508 = v413
								}
								v520 = v508
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v520
								if v520 == int32(0) {
									m.G0 = v29 + int32(16)
									v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
									mBase = m.M
									v549 = m.ExcPending
									if v549 != 0 {
										return int32(0)
									} else {
										m.G0 = v14 + int32(32)
										return v547
									}
								} else {
									v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
									v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 44, 4)))
									v527 = m.T0[v526].(func(*base.Module, int32, int32, int32) int32)(m, v520, v524, v29)
									mBase = m.M
									v528 = m.ExcPending
									if v528 != 0 {
										return int32(0)
									} else {
										if v527 != 0 {
										} else {
											v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v529
										}
										m.G0 = v29 + int32(16)
										v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
										F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
										mBase = m.M
										v549 = m.ExcPending
										if v549 != 0 {
											return int32(0)
										} else {
											m.G0 = v14 + int32(32)
											return v547
										}
									}
								}
							}
						case 1:
							v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
							v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 20, 4)))
							v293 = F_alloc_root(m, v291, int32(440))
							mBase = m.M
							v294 = m.ExcPending
							if v294 != 0 {
								m.ExcPending = 0
								m.G0 = v68
								F__ZSt9terminatev(m)
								mBase = m.M
								v300 = m.ExcPending
								if v300 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v293 == int32(0) {
									v508 = v4
									v520 = v508
								} else {
									v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v304 = F__ZN4ItemC2EP3THD(m, v293, v303)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 96, 4))) = int32(2)
									v307 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 80, 4))) = v307
									v309 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 112, 1))) = uint8(v309)
									v311 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 104, 8))) = v311
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 92, 4))) = v64
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 88, 4))) = v67
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 120, 8))) = v311
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4))) = int32(16362360)
									v320 = v304 + int32(88)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 84, 4))) = v320
									v322 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 68, 2))))
									v324 = v322 & int32(65531)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 68, 2))) = uint16(v324)
									v326 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 70, 2))))
									v327 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 12, 4))) = int32(18522012)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4))) = int32(16363304)
									v334 = v326 | v327
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 70, 2))) = uint16(v334)
									v336 = int64(80)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 200, 8))) = v336
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 192, 4))) = v304 + int32(210)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 184, 8))) = v311
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 168, 4))) = v307
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 164, 1))) = uint8(v309)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 148, 4))) = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 144, 4))) = int32(18769668)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 140, 4))) = v304 + int32(92)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 136, 4))) = v320
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 208, 2))) = uint16(v307)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 300, 8))) = v336
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 309, 1))) = uint8(v307)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 292, 4))) = v304 + int32(310)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 196, 4))) = v307
									v368 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
									v370 = v368 * int64(21)
									if base.I32_wrap_i64(int64(base.Ui64(v370)>>(uint(int64(32))%64))) != 0 {
										v375 = int32(-1)
									} else {
										v375 = base.I32_wrap_i64(v370)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4))) = v375
									v377 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 308, 1))) = uint8(v377)
									v379 = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 392, 4))) = v379
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 296, 4))) = v377
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 412, 2))) = uint16(v377)
									v385, v385__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v304, int32(396), v385, v385__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 416, 4))) = v379
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 436, 2))) = uint16(v377)
									base.Simd_p_v128_store(m, v304, int32(420), v385, v385__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 128, 4))) = int32(16234312)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4))) = int32(16233400)
									v520 = v304
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v520
								if v520 == int32(0) {
									m.G0 = v29 + int32(16)
									v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
									mBase = m.M
									v549 = m.ExcPending
									if v549 != 0 {
										return int32(0)
									} else {
										m.G0 = v14 + int32(32)
										return v547
									}
								} else {
									v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
									v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 44, 4)))
									v527 = m.T0[v526].(func(*base.Module, int32, int32, int32) int32)(m, v520, v524, v29)
									mBase = m.M
									v528 = m.ExcPending
									if v528 != 0 {
										return int32(0)
									} else {
										if v527 != 0 {
										} else {
											v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v529
										}
										m.G0 = v29 + int32(16)
										v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
										F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
										mBase = m.M
										v549 = m.ExcPending
										if v549 != 0 {
											return int32(0)
										} else {
											m.G0 = v14 + int32(32)
											return v547
										}
									}
								}
							}
						case 2:
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4)))
							v75 = F_alloc_root(m, v73, int32(440))
							mBase = m.M
							v76 = m.ExcPending
							if v76 != 0 {
								m.ExcPending = 0
								m.G0 = v68
								F__ZSt9terminatev(m)
								mBase = m.M
								v82 = m.ExcPending
								if v82 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v75 == int32(0) {
									v508 = v4
									v520 = v508
								} else {
									v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v86 = F__ZN4ItemC2EP3THD(m, v75, v85)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 96, 4))) = int32(2)
									v89 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 80, 4))) = v89
									v91 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 112, 1))) = uint8(v91)
									v93 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 104, 8))) = v93
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 92, 4))) = v64
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 88, 4))) = v67
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 120, 8))) = v93
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = int32(16362360)
									v102 = v86 + int32(88)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 84, 4))) = v102
									v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 68, 2))))
									v106 = v104 & int32(65531)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 68, 2))) = uint16(v106)
									v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 70, 2))))
									v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4))) = int32(18522012)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = int32(16363304)
									v116 = v108 | v109
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 70, 2))) = uint16(v116)
									v118 = int64(80)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 200, 8))) = v118
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 192, 4))) = v86 + int32(210)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 184, 8))) = v93
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 168, 4))) = v89
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 164, 1))) = uint8(v91)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 148, 4))) = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 144, 4))) = int32(18769668)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 140, 4))) = v86 + int32(92)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 136, 4))) = v102
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 208, 2))) = uint16(v89)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 300, 8))) = v118
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 309, 1))) = uint8(v89)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 292, 4))) = v86 + int32(310)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 196, 4))) = v89
									v150 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
									v152 = v150 * int64(21)
									if base.I32_wrap_i64(int64(base.Ui64(v152)>>(uint(int64(32))%64))) != 0 {
										v157 = int32(-1)
									} else {
										v157 = base.I32_wrap_i64(v152)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4))) = v157
									v159 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 308, 1))) = uint8(v159)
									v161 = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 392, 4))) = v161
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 296, 4))) = v159
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 412, 2))) = uint16(v159)
									v167, v167__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v86, int32(396), v167, v167__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 416, 4))) = v161
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 436, 2))) = uint16(v159)
									base.Simd_p_v128_store(m, v86, int32(420), v167, v167__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 128, 4))) = int32(16232392)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = int32(16231480)
									v520 = v86
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v520
								if v520 == int32(0) {
									m.G0 = v29 + int32(16)
									v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
									mBase = m.M
									v549 = m.ExcPending
									if v549 != 0 {
										return int32(0)
									} else {
										m.G0 = v14 + int32(32)
										return v547
									}
								} else {
									v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
									v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 44, 4)))
									v527 = m.T0[v526].(func(*base.Module, int32, int32, int32) int32)(m, v520, v524, v29)
									mBase = m.M
									v528 = m.ExcPending
									if v528 != 0 {
										return int32(0)
									} else {
										if v527 != 0 {
										} else {
											v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v529
										}
										m.G0 = v29 + int32(16)
										v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
										F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
										mBase = m.M
										v549 = m.ExcPending
										if v549 != 0 {
											return int32(0)
										} else {
											m.G0 = v14 + int32(32)
											return v547
										}
									}
								}
							}
						case 3:
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
							v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 20, 4)))
							v184 = F_alloc_root(m, v182, int32(440))
							mBase = m.M
							v185 = m.ExcPending
							if v185 != 0 {
								m.ExcPending = 0
								m.G0 = v68
								F__ZSt9terminatev(m)
								mBase = m.M
								v191 = m.ExcPending
								if v191 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v184 == int32(0) {
									v508 = v4
									v520 = v508
								} else {
									v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v195 = F__ZN4ItemC2EP3THD(m, v184, v194)
									mBase = m.M
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 96, 4))) = int32(2)
									v198 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 80, 4))) = v198
									v200 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 112, 1))) = uint8(v200)
									v202 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 104, 8))) = v202
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 92, 4))) = v64
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 88, 4))) = v67
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 120, 8))) = v202
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = int32(16362360)
									v211 = v195 + int32(88)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 84, 4))) = v211
									v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 68, 2))))
									v215 = v213 & int32(65531)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 68, 2))) = uint16(v215)
									v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 70, 2))))
									v218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 16, 8))) = int64(957777707015)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 12, 4))) = int32(18522012)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = int32(16363304)
									v225 = v217 | v218
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 70, 2))) = uint16(v225)
									v227 = int64(80)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 200, 8))) = v227
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 192, 4))) = v195 + int32(210)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 184, 8))) = v202
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 168, 4))) = v198
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 164, 1))) = uint8(v200)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 148, 4))) = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 144, 4))) = int32(18769668)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 140, 4))) = v195 + int32(92)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 136, 4))) = v211
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 208, 2))) = uint16(v198)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 300, 8))) = v227
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 309, 1))) = uint8(v198)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 292, 4))) = v195 + int32(310)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 196, 4))) = v198
									v259 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
									v261 = v259 * int64(21)
									if base.I32_wrap_i64(int64(base.Ui64(v261)>>(uint(int64(32))%64))) != 0 {
										v266 = int32(-1)
									} else {
										v266 = base.I32_wrap_i64(v261)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 4))) = v266
									v268 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 308, 1))) = uint8(v268)
									v270 = int32(18521900)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 392, 4))) = v270
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 296, 4))) = v268
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 412, 2))) = uint16(v268)
									v276, v276__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v195, int32(396), v276, v276__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 416, 4))) = v270
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 436, 2))) = uint16(v268)
									base.Simd_p_v128_store(m, v195, int32(420), v276, v276__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 128, 4))) = int32(16233352)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = int32(16232440)
									v520 = v195
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v520
								if v520 == int32(0) {
									m.G0 = v29 + int32(16)
									v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
									mBase = m.M
									v549 = m.ExcPending
									if v549 != 0 {
										return int32(0)
									} else {
										m.G0 = v14 + int32(32)
										return v547
									}
								} else {
									v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
									v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
									v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 44, 4)))
									v527 = m.T0[v526].(func(*base.Module, int32, int32, int32) int32)(m, v520, v524, v29)
									mBase = m.M
									v528 = m.ExcPending
									if v528 != 0 {
										return int32(0)
									} else {
										if v527 != 0 {
										} else {
											v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v529
										}
										m.G0 = v29 + int32(16)
										v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
										F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
										mBase = m.M
										v549 = m.ExcPending
										if v549 != 0 {
											return int32(0)
										} else {
											m.G0 = v14 + int32(32)
											return v547
										}
									}
								}
							}
						default:
							v508 = v4
							v520 = v508
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v520
							if v520 == int32(0) {
								m.G0 = v29 + int32(16)
								v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
								F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
								mBase = m.M
								v549 = m.ExcPending
								if v549 != 0 {
									return int32(0)
								} else {
									m.G0 = v14 + int32(32)
									return v547
								}
							} else {
								v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
								v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
								v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 44, 4)))
								v527 = m.T0[v526].(func(*base.Module, int32, int32, int32) int32)(m, v520, v524, v29)
								mBase = m.M
								v528 = m.ExcPending
								if v528 != 0 {
									return int32(0)
								} else {
									if v527 != 0 {
									} else {
										v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v529
									}
									m.G0 = v29 + int32(16)
									v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
									mBase = m.M
									v549 = m.ExcPending
									if v549 != 0 {
										return int32(0)
									} else {
										m.G0 = v14 + int32(32)
										return v547
									}
								}
							}
						}
					}
				}
			default:
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
				v64 = v34
				if v64 == int32(0) {
					m.G0 = v29 + int32(16)
					v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
					F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
					mBase = m.M
					v549 = m.ExcPending
					if v549 != 0 {
						return int32(0)
					} else {
						m.G0 = v14 + int32(32)
						return v547
					}
				} else {
					v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
					v68 = m.G0
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
					switch v69 - int32(4) {
					case 0:
						v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
						v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 20, 4)))
						v402 = F_alloc_root(m, v400, int32(440))
						mBase = m.M
						v403 = m.ExcPending
						if v403 != 0 {
							m.ExcPending = 0
							m.G0 = v68
							F__ZSt9terminatev(m)
							mBase = m.M
							v409 = m.ExcPending
							if v409 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v402 == int32(0) {
								v508 = v4
							} else {
								v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
								v413 = F__ZN4ItemC2EP3THD(m, v402, v412)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 96, 4))) = int32(2)
								v416 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 80, 4))) = v416
								v418 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 112, 1))) = uint8(v418)
								v420 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 104, 8))) = v420
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 92, 4))) = v64
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 88, 4))) = v67
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 120, 8))) = v420
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4))) = int32(16362360)
								v429 = v413 + int32(88)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 84, 4))) = v429
								v431 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 68, 2))))
								v433 = v431 & int32(65531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 68, 2))) = uint16(v433)
								v435 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 70, 2))))
								v436 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 16, 8))) = int64(957777707015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 12, 4))) = int32(18522012)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4))) = int32(16363304)
								v443 = v435 | v436
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 70, 2))) = uint16(v443)
								v445 = int64(80)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 200, 8))) = v445
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 192, 4))) = v413 + int32(210)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 184, 8))) = v420
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 168, 4))) = v416
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 164, 1))) = uint8(v418)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 148, 4))) = int32(18521900)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 144, 4))) = int32(18769668)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 140, 4))) = v413 + int32(92)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 136, 4))) = v429
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 208, 2))) = uint16(v416)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 300, 8))) = v445
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 309, 1))) = uint8(v416)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 292, 4))) = v413 + int32(310)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 196, 4))) = v416
								v477 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
								v479 = v477 * int64(21)
								if base.I32_wrap_i64(int64(base.Ui64(v479)>>(uint(int64(32))%64))) != 0 {
									v484 = int32(-1)
								} else {
									v484 = base.I32_wrap_i64(v479)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 4, 4))) = v484
								v486 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 308, 1))) = uint8(v486)
								v488 = int32(18521900)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 392, 4))) = v488
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 296, 4))) = v486
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 412, 2))) = uint16(v486)
								v494, v494__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v413, int32(396), v494, v494__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 416, 4))) = v488
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 436, 2))) = uint16(v486)
								base.Simd_p_v128_store(m, v413, int32(420), v494, v494__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 128, 4))) = int32(16235272)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4))) = int32(16234360)
								v508 = v413
							}
							v520 = v508
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v520
							if v520 == int32(0) {
								m.G0 = v29 + int32(16)
								v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
								F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
								mBase = m.M
								v549 = m.ExcPending
								if v549 != 0 {
									return int32(0)
								} else {
									m.G0 = v14 + int32(32)
									return v547
								}
							} else {
								v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
								v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
								v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 44, 4)))
								v527 = m.T0[v526].(func(*base.Module, int32, int32, int32) int32)(m, v520, v524, v29)
								mBase = m.M
								v528 = m.ExcPending
								if v528 != 0 {
									return int32(0)
								} else {
									if v527 != 0 {
									} else {
										v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v529
									}
									m.G0 = v29 + int32(16)
									v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
									mBase = m.M
									v549 = m.ExcPending
									if v549 != 0 {
										return int32(0)
									} else {
										m.G0 = v14 + int32(32)
										return v547
									}
								}
							}
						}
					case 1:
						v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
						v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 20, 4)))
						v293 = F_alloc_root(m, v291, int32(440))
						mBase = m.M
						v294 = m.ExcPending
						if v294 != 0 {
							m.ExcPending = 0
							m.G0 = v68
							F__ZSt9terminatev(m)
							mBase = m.M
							v300 = m.ExcPending
							if v300 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v293 == int32(0) {
								v508 = v4
								v520 = v508
							} else {
								v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
								v304 = F__ZN4ItemC2EP3THD(m, v293, v303)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 96, 4))) = int32(2)
								v307 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 80, 4))) = v307
								v309 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 112, 1))) = uint8(v309)
								v311 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 104, 8))) = v311
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 92, 4))) = v64
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 88, 4))) = v67
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 120, 8))) = v311
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4))) = int32(16362360)
								v320 = v304 + int32(88)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 84, 4))) = v320
								v322 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 68, 2))))
								v324 = v322 & int32(65531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 68, 2))) = uint16(v324)
								v326 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 70, 2))))
								v327 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 16, 8))) = int64(957777707015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 12, 4))) = int32(18522012)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4))) = int32(16363304)
								v334 = v326 | v327
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 70, 2))) = uint16(v334)
								v336 = int64(80)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 200, 8))) = v336
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 192, 4))) = v304 + int32(210)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 184, 8))) = v311
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 168, 4))) = v307
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 164, 1))) = uint8(v309)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 148, 4))) = int32(18521900)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 144, 4))) = int32(18769668)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 140, 4))) = v304 + int32(92)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 136, 4))) = v320
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 208, 2))) = uint16(v307)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 300, 8))) = v336
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 309, 1))) = uint8(v307)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 292, 4))) = v304 + int32(310)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 196, 4))) = v307
								v368 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
								v370 = v368 * int64(21)
								if base.I32_wrap_i64(int64(base.Ui64(v370)>>(uint(int64(32))%64))) != 0 {
									v375 = int32(-1)
								} else {
									v375 = base.I32_wrap_i64(v370)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 4, 4))) = v375
								v377 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 308, 1))) = uint8(v377)
								v379 = int32(18521900)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 392, 4))) = v379
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 296, 4))) = v377
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 412, 2))) = uint16(v377)
								v385, v385__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v304, int32(396), v385, v385__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 416, 4))) = v379
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 436, 2))) = uint16(v377)
								base.Simd_p_v128_store(m, v304, int32(420), v385, v385__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 128, 4))) = int32(16234312)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 0, 4))) = int32(16233400)
								v520 = v304
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v520
							if v520 == int32(0) {
								m.G0 = v29 + int32(16)
								v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
								F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
								mBase = m.M
								v549 = m.ExcPending
								if v549 != 0 {
									return int32(0)
								} else {
									m.G0 = v14 + int32(32)
									return v547
								}
							} else {
								v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
								v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
								v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 44, 4)))
								v527 = m.T0[v526].(func(*base.Module, int32, int32, int32) int32)(m, v520, v524, v29)
								mBase = m.M
								v528 = m.ExcPending
								if v528 != 0 {
									return int32(0)
								} else {
									if v527 != 0 {
									} else {
										v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v529
									}
									m.G0 = v29 + int32(16)
									v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
									mBase = m.M
									v549 = m.ExcPending
									if v549 != 0 {
										return int32(0)
									} else {
										m.G0 = v14 + int32(32)
										return v547
									}
								}
							}
						}
					case 2:
						v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 20, 4)))
						v75 = F_alloc_root(m, v73, int32(440))
						mBase = m.M
						v76 = m.ExcPending
						if v76 != 0 {
							m.ExcPending = 0
							m.G0 = v68
							F__ZSt9terminatev(m)
							mBase = m.M
							v82 = m.ExcPending
							if v82 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v75 == int32(0) {
								v508 = v4
								v520 = v508
							} else {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
								v86 = F__ZN4ItemC2EP3THD(m, v75, v85)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 96, 4))) = int32(2)
								v89 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 80, 4))) = v89
								v91 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 112, 1))) = uint8(v91)
								v93 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 104, 8))) = v93
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 92, 4))) = v64
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 88, 4))) = v67
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 120, 8))) = v93
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = int32(16362360)
								v102 = v86 + int32(88)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 84, 4))) = v102
								v104 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 68, 2))))
								v106 = v104 & int32(65531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 68, 2))) = uint16(v106)
								v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 70, 2))))
								v109 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 16, 8))) = int64(957777707015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 12, 4))) = int32(18522012)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = int32(16363304)
								v116 = v108 | v109
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 70, 2))) = uint16(v116)
								v118 = int64(80)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 200, 8))) = v118
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 192, 4))) = v86 + int32(210)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 184, 8))) = v93
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 168, 4))) = v89
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 164, 1))) = uint8(v91)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 148, 4))) = int32(18521900)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 144, 4))) = int32(18769668)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 140, 4))) = v86 + int32(92)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 136, 4))) = v102
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 208, 2))) = uint16(v89)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 300, 8))) = v118
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 309, 1))) = uint8(v89)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 292, 4))) = v86 + int32(310)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 196, 4))) = v89
								v150 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
								v152 = v150 * int64(21)
								if base.I32_wrap_i64(int64(base.Ui64(v152)>>(uint(int64(32))%64))) != 0 {
									v157 = int32(-1)
								} else {
									v157 = base.I32_wrap_i64(v152)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 4, 4))) = v157
								v159 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 308, 1))) = uint8(v159)
								v161 = int32(18521900)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 392, 4))) = v161
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 296, 4))) = v159
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 412, 2))) = uint16(v159)
								v167, v167__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v86, int32(396), v167, v167__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 416, 4))) = v161
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 436, 2))) = uint16(v159)
								base.Simd_p_v128_store(m, v86, int32(420), v167, v167__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 128, 4))) = int32(16232392)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4))) = int32(16231480)
								v520 = v86
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v520
							if v520 == int32(0) {
								m.G0 = v29 + int32(16)
								v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
								F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
								mBase = m.M
								v549 = m.ExcPending
								if v549 != 0 {
									return int32(0)
								} else {
									m.G0 = v14 + int32(32)
									return v547
								}
							} else {
								v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
								v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
								v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 44, 4)))
								v527 = m.T0[v526].(func(*base.Module, int32, int32, int32) int32)(m, v520, v524, v29)
								mBase = m.M
								v528 = m.ExcPending
								if v528 != 0 {
									return int32(0)
								} else {
									if v527 != 0 {
									} else {
										v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v529
									}
									m.G0 = v29 + int32(16)
									v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
									mBase = m.M
									v549 = m.ExcPending
									if v549 != 0 {
										return int32(0)
									} else {
										m.G0 = v14 + int32(32)
										return v547
									}
								}
							}
						}
					case 3:
						v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
						v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 20, 4)))
						v184 = F_alloc_root(m, v182, int32(440))
						mBase = m.M
						v185 = m.ExcPending
						if v185 != 0 {
							m.ExcPending = 0
							m.G0 = v68
							F__ZSt9terminatev(m)
							mBase = m.M
							v191 = m.ExcPending
							if v191 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							if v184 == int32(0) {
								v508 = v4
								v520 = v508
							} else {
								v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
								v195 = F__ZN4ItemC2EP3THD(m, v184, v194)
								mBase = m.M
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 96, 4))) = int32(2)
								v198 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 80, 4))) = v198
								v200 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 112, 1))) = uint8(v200)
								v202 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 104, 8))) = v202
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 92, 4))) = v64
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 88, 4))) = v67
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 120, 8))) = v202
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = int32(16362360)
								v211 = v195 + int32(88)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 84, 4))) = v211
								v213 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 68, 2))))
								v215 = v213 & int32(65531)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 68, 2))) = uint16(v215)
								v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 70, 2))))
								v218 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 70, 2))))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 16, 8))) = int64(957777707015)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 12, 4))) = int32(18522012)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = int32(16363304)
								v225 = v217 | v218
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 70, 2))) = uint16(v225)
								v227 = int64(80)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 200, 8))) = v227
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 192, 4))) = v195 + int32(210)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 184, 8))) = v202
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 168, 4))) = v198
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 164, 1))) = uint8(v200)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 148, 4))) = int32(18521900)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 144, 4))) = int32(18769668)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 140, 4))) = v195 + int32(92)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 136, 4))) = v211
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 208, 2))) = uint16(v198)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 300, 8))) = v227
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 309, 1))) = uint8(v198)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 292, 4))) = v195 + int32(310)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 196, 4))) = v198
								v259 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
								v261 = v259 * int64(21)
								if base.I32_wrap_i64(int64(base.Ui64(v261)>>(uint(int64(32))%64))) != 0 {
									v266 = int32(-1)
								} else {
									v266 = base.I32_wrap_i64(v261)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 4))) = v266
								v268 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 308, 1))) = uint8(v268)
								v270 = int32(18521900)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 392, 4))) = v270
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 296, 4))) = v268
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 412, 2))) = uint16(v268)
								v276, v276__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v195, int32(396), v276, v276__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 416, 4))) = v270
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 436, 2))) = uint16(v268)
								base.Simd_p_v128_store(m, v195, int32(420), v276, v276__h)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 128, 4))) = int32(16233352)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4))) = int32(16232440)
								v520 = v195
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v520
							if v520 == int32(0) {
								m.G0 = v29 + int32(16)
								v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
								F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
								mBase = m.M
								v549 = m.ExcPending
								if v549 != 0 {
									return int32(0)
								} else {
									m.G0 = v14 + int32(32)
									return v547
								}
							} else {
								v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
								v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
								v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 44, 4)))
								v527 = m.T0[v526].(func(*base.Module, int32, int32, int32) int32)(m, v520, v524, v29)
								mBase = m.M
								v528 = m.ExcPending
								if v528 != 0 {
									return int32(0)
								} else {
									if v527 != 0 {
									} else {
										v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v529
									}
									m.G0 = v29 + int32(16)
									v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
									F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
									mBase = m.M
									v549 = m.ExcPending
									if v549 != 0 {
										return int32(0)
									} else {
										m.G0 = v14 + int32(32)
										return v547
									}
								}
							}
						}
					default:
						v508 = v4
						v520 = v508
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v520
						if v520 == int32(0) {
							m.G0 = v29 + int32(16)
							v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
							F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
							mBase = m.M
							v549 = m.ExcPending
							if v549 != 0 {
								return int32(0)
							} else {
								m.G0 = v14 + int32(32)
								return v547
							}
						} else {
							v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
							v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4)))
							v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 44, 4)))
							v527 = m.T0[v526].(func(*base.Module, int32, int32, int32) int32)(m, v520, v524, v29)
							mBase = m.M
							v528 = m.ExcPending
							if v528 != 0 {
								return int32(0)
							} else {
								if v527 != 0 {
								} else {
									v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4))) = v529
								}
								m.G0 = v29 + int32(16)
								v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
								F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
								mBase = m.M
								v549 = m.ExcPending
								if v549 != 0 {
									return int32(0)
								} else {
									m.G0 = v14 + int32(32)
									return v547
								}
							}
						}
					}
				}
			}
		} else {
			v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 20, 4)))
			F__Z23trace_date_item_rewriteP3THDP4ItemS2_(m, l1, v547, l0)
			mBase = m.M
			v549 = m.ExcPending
			if v549 != 0 {
				return int32(0)
			} else {
				m.G0 = v14 + int32(32)
				return v547
			}
		}
	}
}
func F__ZN12Item_func_ge8val_boolEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v5 = int32(1)
	v9 = l0 + v4>>(uint(v5)%32) + int32(136)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v4&v5 != 0 {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v10)), 0, 4)))
		v16 = v15
	} else {
		v16 = v10
	}
	v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v9)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		return int32(base.Ui32(v17^int32(-1)) >> (uint(int32(31)) % 32))
	}
}
func F__ZN12Item_func_le12negated_itemEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7, v7__h uint64
	_, _ = v7, v7__h
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v56 int64
	_ = v56
	var v88 int64
	_ = v88
	var v90 int64
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v105, v105__h uint64
	_, _ = v105, v105__h
	v7, v7__h = 0x0, 0x0
	v8 = m.G0
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v11 = F_alloc_root(m, v9, int32(440))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		m.ExcPending = 0
		m.G0 = v8
		F__ZSt9terminatev(m)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v11 != 0 {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
			v24 = F__ZN4ItemC2EP3THD(m, v11, l1)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 96, 4))) = int32(2)
			v27 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 80, 4))) = v27
			v29 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 112, 1))) = uint8(v29)
			v31 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 104, 8))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 92, 4))) = v23
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 88, 4))) = v22
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 120, 8))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16362360)
			v40 = v24 + int32(88)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 4))) = v40
			v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 2))))
			v44 = v42 & int32(65531)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 2))) = uint16(v44)
			v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 70, 2))))
			v47 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 70, 2))))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 8))) = int64(957777707015)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4))) = int32(18522012)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16363304)
			v54 = v47 | v46
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 70, 2))) = uint16(v54)
			v56 = int64(80)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 200, 8))) = v56
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 192, 4))) = v24 + int32(210)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 184, 8))) = v31
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 168, 4))) = v27
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 164, 1))) = uint8(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 148, 4))) = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 144, 4))) = int32(18769668)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 140, 4))) = v24 + int32(92)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 136, 4))) = v40
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 208, 2))) = uint16(v27)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 300, 8))) = v56
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 309, 1))) = uint8(v27)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 292, 4))) = v24 + int32(310)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 196, 4))) = v27
			v88 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18522100, 0, 4))))
			v90 = v88 * int64(21)
			if base.I32_wrap_i64(int64(base.Ui64(v90)>>(uint(int64(32))%64))) != 0 {
				v95 = int32(-1)
			} else {
				v95 = base.I32_wrap_i64(v90)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v95
			v97 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 308, 1))) = uint8(v97)
			v99 = int32(18521900)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 392, 4))) = v99
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 296, 4))) = v97
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 412, 2))) = uint16(v97)
			v105, v105__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v24, int32(396), v105, v105__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 416, 4))) = v99
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 436, 2))) = uint16(v97)
			base.Simd_p_v128_store(m, v24, int32(420), v7, v7__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 128, 4))) = int32(16233352)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4))) = int32(16232440)
		} else {
		}
		return v11
	}
}
func F__ZN12Item_func_sp10check_colsEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
		v17 = m.T0[v16].(func(*base.Module, int32) int32)(m, v11)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v17 != int32(3) {
				v21 = F__ZN4Item10check_colsEj(m, l0, l1)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					return int32(0)
				} else {
					v38 = v21
					m.G0 = v7 + int32(16)
					return v38
				}
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 684, 4)))
				v25 = m.T0[v24].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v26 = m.ExcPending
				if v26 != 0 {
					return int32(0)
				} else {
					if l1 != int32(1) {
						if l1 == v25 {
							v38 = int32(0)
							m.G0 = v7 + int32(16)
							return v38
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l1
							F_my_error(m, int32(1241), int32(0), v7)
							mBase = m.M
							v35 = m.ExcPending
							if v35 != 0 {
								return int32(0)
							} else {
								v38 = int32(1)
								m.G0 = v7 + int32(16)
								return v38
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l1
						F_my_error(m, int32(1241), int32(0), v7)
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return int32(0)
						} else {
							v38 = int32(1)
							m.G0 = v7 + int32(16)
							return v38
						}
					}
				}
			}
		}
	}
}
func F__ZN12Item_func_sp10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	v7 = m.G1
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+int32(372))), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v15 = F__ZN7Item_sp7executeEP3THDPbPP4Itemj(m, l0+int32(128), v10, l0+int32(74), v13, v14)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		return int32(0)
	} else {
		if v15 == int32(0) {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 136, 4)))
			v24 = m.T0[v23].(func(*base.Module, int32, int32) int32)(m, v21, l2)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v24)
				v27 = v24
				return v27
			}
		} else {
			v27 = int32(1)
			return v27
		}
	}
}
func F__ZN12Item_func_sp15make_send_fieldEP3THDP10Send_field(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 360, 4)))
	m.T0[v6].(func(*base.Module, int32, int32))(m, v4, l2)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		if v9 != 0 {
			v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 8))) = v10
		} else {
		}
		return
	}
}
func F__ZN12Item_func_spC2EP3THDP23Name_resolution_contextP7sp_namePK10Sp_handlerR4ListI4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v17 int64
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	v8 = m.G0
	v9 = F__ZN9Item_funcC2EP3THDR4ListI4ItemE(m, l0, l1, l5)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		v15 = l5
		v16 = int32(m.ExcTag)
		v17 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		v20 = F__ZN16Item_basic_valueD2Ev(m, v15)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
		} else {
			{
				m.ExcTag = uint32(v16)
				m.ExcVals[0] = uint64(v17)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v13 = F__ZN7Item_spC2EP3THDP23Name_resolution_contextP7sp_name(m, v9+int32(128), l1, l2, l3)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			v15 = v9
			v16 = int32(m.ExcTag)
			v17 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			v20 = F__ZN16Item_basic_valueD2Ev(m, v15)
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
			} else {
				{
					m.ExcTag = uint32(v16)
					m.ExcVals[0] = uint64(v17)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = int32(16361456)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16360568)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 276, 4))) = l4
			v30 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 2))))
			v32 = v30 | int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 68, 2))) = uint16(v32)
			return v9
		}
	}
}
func F__ZN12Item_splocal10check_colsEj(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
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
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
	v12 = m.T0[v11].(func(*base.Module, int32) int32)(m, v9)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 != int32(3) {
			if l1 != int32(1) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l1
				F_my_error(m, int32(1241), int32(0), v7)
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					return int32(0)
				} else {
					v41 = int32(1)
					m.G0 = v7 + int32(16)
					return v41
				}
			} else {
				v41 = int32(0)
				m.G0 = v7 + int32(16)
				return v41
			}
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 672, 4)))
			v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 684, 4)))
				v27 = m.T0[v26].(func(*base.Module, int32) int32)(m, v23)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					if l1 == int32(1) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l1
						F_my_error(m, int32(1241), int32(0), v7)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							v41 = int32(1)
							m.G0 = v7 + int32(16)
							return v41
						}
					} else {
						if v27 != l1 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = l1
							F_my_error(m, int32(1241), int32(0), v7)
							mBase = m.M
							v38 = m.ExcPending
							if v38 != 0 {
								return int32(0)
							} else {
								v41 = int32(1)
								m.G0 = v7 + int32(16)
								return v41
							}
						} else {
							v41 = int32(0)
							m.G0 = v7 + int32(16)
							return v41
						}
					}
				}
			}
		}
	}
}
func F__ZN12Item_splocal9set_valueEP3THDP11sp_rcontextPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 16, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32) int32)(m, v6, l2)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
		v14 = F__ZN11sp_rcontext12set_variableEP3THDjPP4Item(m, v9, l1, v13, l3)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			return base.B2i32(v14 != int32(0))
		}
	}
}
func F__ZN12Item_sum_avg11val_decimalEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v53 int64
	_ = v53
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v92 int32
	_ = v92
	var v95 int64
	_ = v95
	var v96 int32
	_ = v96
	var v101 int64
	_ = v101
	var v102 int64
	_ = v102
	var v105 int64
	_ = v105
	var v106 int64
	_ = v106
	var v112 int64
	_ = v112
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v122 int32
	_ = v122
	var v124 int64
	_ = v124
	var v130 int32
	_ = v130
	var v131 int64
	_ = v131
	var v138 int64
	_ = v138
	var v140 int32
	_ = v140
	var v146 int32
	_ = v146
	var v147 int64
	_ = v147
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v171 int64
	_ = v171
	var v178 int32
	_ = v178
	var v182 int64
	_ = v182
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v205 int64
	_ = v205
	var v208 int64
	_ = v208
	var v212 int32
	_ = v212
	var v213 int64
	_ = v213
	var v214 int32
	_ = v214
	var v221 int32
	_ = v221
	var v224 int64
	_ = v224
	var v225 int32
	_ = v225
	var v230 int64
	_ = v230
	var v232 int64
	_ = v232
	var v233 int64
	_ = v233
	var v235 int64
	_ = v235
	var v241 int64
	_ = v241
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v256 int64
	_ = v256
	var v263 int64
	_ = v263
	var v265 int32
	_ = v265
	var v271 int32
	_ = v271
	var v272 int64
	_ = v272
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v294 int32
	_ = v294
	var v296 int64
	_ = v296
	var v303 int32
	_ = v303
	var v307 int64
	_ = v307
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v330 int32
	_ = v330
	var v332 int64
	_ = v332
	var v335 int64
	_ = v335
	var v339 int32
	_ = v339
	var v340 int64
	_ = v340
	var v341 int32
	_ = v341
	var v348 int32
	_ = v348
	var v350 int64
	_ = v350
	var v352 int32
	_ = v352
	var v357 int64
	_ = v357
	var v359 int64
	_ = v359
	var v360 int64
	_ = v360
	var v362 int64
	_ = v362
	var v368 int64
	_ = v368
	var v373 int32
	_ = v373
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v394 int32
	_ = v394
	var v397 int64
	_ = v397
	var v405 int64
	_ = v405
	var v408 int64
	_ = v408
	var v420 int32
	_ = v420
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v462 int32
	_ = v462
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v478 int32
	_ = v478
	var v484 int32
	_ = v484
	var v490 int32
	_ = v490
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v506 int32
	_ = v506
	var v508 int32
	_ = v508
	var v511, v511__h uint64
	_, _ = v511, v511__h
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v540 int32
	_ = v540
	var v645 int32
	_ = v645
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4))) = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v6 + int32(-36)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	if v15 != 0 {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4)))
		m.T0[v17].(func(*base.Module, int32))(m, v15)
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
			if v22 == int64(0) {
				v25 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v25)
				v645 = int32(0)
				m.G0 = v8 - int32(-64)
				return v645
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4)))
				v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 52, 4)))
					v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v30)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						if v34 != int32(4) {
							v38 = F__ZN4Item21val_decimal_from_realEP10my_decimal(m, l0, l1)
							mBase = m.M
							v39 = m.ExcPending
							if v39 != 0 {
								return int32(0)
							} else {
								v645 = v38
								m.G0 = v8 - int32(-64)
								return v645
							}
						} else {
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
							v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
							v43 = v6 + int32(-56)
							v44 = int32(0)
							v53 = int64(base.Ui64(v41) >> (uint(int64(63)) % 64))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 1))) = uint8(v53)
							if v41 < int64(0) {
								if v41 == int64(-9223372036854775807-1) {
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
									if v60 <= int32(2) {
										v64 = v60
										v65 = int32(2)
									} else {
										v64 = int32(3)
										v65 = v44
									}
									v66 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v66
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v64*int32(9) - int32(8)
									if v64 == v66 {
										v381 = v65
										v420 = v381
									} else {
										v76 = v64 << (uint(int32(2)) % 32)
										v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
										if v64 == int32(1) {
											v394 = v77 + v76
											v397 = int64(-9223372036854775807 - 1)
											v405 = base.I64_div_u_s(v397, int64(1000000000))
											v408 = v405*int64(3294967296) + v397
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394-int32(4))), 0, 4))) = uint32(v408)
											v420 = v65
										} else {
											v92 = v77 + v76 - int32(8)
											v95 = int64(-9223372036854775807 - 1)
											v96 = v64 & int32(-2)
											for {
												v101 = base.I64_div_u_s(v95, int64(1000000000000000000))
												v102 = int64(3294967296)
												v105 = base.I64_div_u_s(v95, int64(1000000000))
												v106 = v101*v102 + v105
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = uint32(v106)
												v112 = v95 + v105*v102
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(4))), 0, 4))) = uint32(v112)
												v115 = v92 - int32(8)
												v117 = v96 - int32(2)
												if v117 != 0 {
													v92 = v115
													v95 = v101
													v96 = v117
													continue
												} else {
													break
												}
												break
											}
											if v64&int32(1) == int32(0) {
												v381 = v65
												v420 = v381
											} else {
												v394 = v115 + int32(8)
												v397 = v101
												v405 = base.I64_div_u_s(v397, int64(1000000000))
												v408 = v405*int64(3294967296) + v397
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394-int32(4))), 0, 4))) = uint32(v408)
												v420 = v65
											}
										}
									}
								} else {
									v122 = int32(1)
									v124 = int64(0) - v41
									if base.Ui64(int64(1000000000)) <= base.Ui64(v124) {
										v130 = v122
										v131 = v124
										for {
											v138 = base.I64_div_u_s(v131, int64(1000000000))
											v140 = v130 + int32(1)
											if base.Ui64(int64(999999999999999999)) < base.Ui64(v131) {
												v130 = v140
												v131 = v138
												continue
											} else {
												break
											}
											break
										}
										v146 = v140
										v147 = v138
									} else {
										v146 = v122
										v147 = v124
									}
									v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
									if v153 < v146 {
										v156 = v153
										v157 = int32(2)
									} else {
										v156 = v146
										v157 = v44
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = int32(0)
									v160 = int32(9)
									v163 = v156*v160 - v160
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v163
									if v147 != int64(0) {
										v169 = v163
										v171 = v147
										for {
											v178 = v169 + int32(1)
											v182 = base.I64_div_u_s(v171, int64(10))
											if base.Ui64(int64(9)) < base.Ui64(v171) {
												v169 = v178
												v171 = v182
												continue
											} else {
												break
											}
											break
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v178
									} else {
									}
									if v156 == int32(0) {
										v381 = v157
									} else {
										v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
										v199 = v196 + v156<<(uint(int32(2))%32)
										if v156&int32(1) != 0 {
											v203 = v199 - int32(4)
											v205 = base.I64_div_u_s(v124, int64(1000000000))
											v208 = v205*int64(3294967296) - v41
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = uint32(v208)
											v212 = v203
											v213 = v205
											v214 = v156 - int32(1)
										} else {
											v212 = v199
											v213 = v124
											v214 = v156
										}
										if v156 == int32(1) {
											v381 = v157
										} else {
											v221 = v212 - int32(8)
											v224 = v213
											v225 = v214
											for {
												v230 = base.I64_div_u_s(v224, int64(1000000000))
												v232 = base.I64_div_u_s(v224, int64(1000000000000000000))
												v233 = int64(3294967296)
												v235 = v230 + v232*v233
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = uint32(v235)
												v241 = v230*v233 + v224
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221+int32(4))), 0, 4))) = uint32(v241)
												v246 = v225 - int32(2)
												if v246 != 0 {
													v221 = v221 - int32(8)
													v224 = v232
													v225 = v246
													continue
												} else {
													break
												}
												break
											}
											v381 = v157
										}
									}
									v420 = v381
								}
							} else {
								if v41 == int64(0) {
									v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
									v385 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4))) = v385
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 1))) = uint8(v385)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8))) = int64(1)
									v420 = v385
								} else {
									v249 = int32(1)
									if base.Ui64(int64(1000000000)) <= base.Ui64(v41) {
										v255 = v249
										v256 = v41
										for {
											v263 = base.I64_div_u_s(v256, int64(1000000000))
											v265 = v255 + int32(1)
											if base.Ui64(int64(999999999999999999)) < base.Ui64(v256) {
												v255 = v265
												v256 = v263
												continue
											} else {
												break
											}
											break
										}
										v271 = v265
										v272 = v263
									} else {
										v271 = v249
										v272 = v41
									}
									v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
									if v278 < v271 {
										v281 = v278
										v282 = int32(2)
									} else {
										v281 = v271
										v282 = v44
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = int32(0)
									v285 = int32(9)
									v288 = v281*v285 - v285
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v288
									if v272 != int64(0) {
										v294 = v288
										v296 = v272
										for {
											v303 = v294 + int32(1)
											v307 = base.I64_div_u_s(v296, int64(10))
											if base.Ui64(int64(9)) < base.Ui64(v296) {
												v294 = v303
												v296 = v307
												continue
											} else {
												break
											}
											break
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v303
									} else {
									}
									if v281 == int32(0) {
										v381 = v282
									} else {
										v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
										v324 = v321 + v281<<(uint(int32(2))%32)
										if v281&int32(1) == int32(0) {
											v339 = v324
											v340 = v41
											v341 = v281
										} else {
											v330 = v324 - int32(4)
											v332 = base.I64_div_u_s(v41, int64(1000000000))
											v335 = v332*int64(3294967296) + v41
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4))) = uint32(v335)
											v339 = v330
											v340 = v332
											v341 = v281 - int32(1)
										}
										if v281 == int32(1) {
											v381 = v282
										} else {
											v348 = v339 - int32(8)
											v350 = v340
											v352 = v341
											for {
												v357 = base.I64_div_u_s(v350, int64(1000000000))
												v359 = base.I64_div_u_s(v350, int64(1000000000000000000))
												v360 = int64(3294967296)
												v362 = v357 + v359*v360
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4))) = uint32(v362)
												v368 = v357*v360 + v350
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348+int32(4))), 0, 4))) = uint32(v368)
												v373 = v352 - int32(2)
												if v373 != 0 {
													v348 = v348 - int32(8)
													v350 = v359
													v352 = v373
													continue
												} else {
													break
												}
												break
											}
											v381 = v282
										}
									}
									v420 = v381
								}
							}
							if v420&int32(30) != 0 {
								v425 = F__Z25decimal_operation_resultsiPKcS0_(m, v420, int32(8953159), int32(8763149))
								mBase = m.M
								v426 = m.ExcPending
								if v426 != 0 {
									return int32(0)
								} else {
									v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
									v436 = F_do_div_mod(m, l0+v40*int32(56)+int32(256), v6+int32(-56), l1, int32(0), v434)
									mBase = m.M
									if v436&int32(30) != 0 {
										v441 = F__Z25decimal_operation_resultsiPKcS0_(m, v436, int32(8953159), int32(8763149))
										mBase = m.M
										v442 = m.ExcPending
										if v442 != 0 {
											return int32(0)
										} else {
											if v436&int32(2) == int32(0) {
												v645 = l1
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
												v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
												v451 = int32(65)
												v452 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v452)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v451
												v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
												v467 = int32(9)
												v468 = base.I32_div_u_s(v451, v467)
												v471 = v451 - v468*v467
												if v471&int32(65535) != 0 {
													v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4))) = v478 - int32(1)
													v484 = v462 + int32(4)
												} else {
													v484 = v462
												}
												v490 = v468 - int32(1)
												if base.Ui32(v490) < base.Ui32(int32(3)) {
													v519 = v484
													v523 = v468
													v527 = v519
													v531 = v523
													for {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(999999999)
														v540 = v531 - int32(1)
														if v540&int32(65535) != 0 {
															v527 = v527 + int32(4)
															v531 = v540
															continue
														} else {
															break
														}
														break
													}
												} else {
													v496 = v490&int32(65535) + int32(1)
													v498 = v496 & int32(131068)
													v506 = v484
													v508 = v498
													for {
														v511, v511__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
														base.Simd_p_v128_store(m, v506, int32(0), v511, v511__h)
														v517 = v508 - int32(4)
														if v517 != 0 {
															v506 = v506 + int32(16)
															v508 = v517
															continue
														} else {
															break
														}
														break
													}
													if v498 == v496 {
													} else {
														v519 = v484 + v498<<(uint(int32(2))%32)
														v523 = v468 - v498
														v527 = v519
														v531 = v523
														for {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(999999999)
															v540 = v531 - int32(1)
															if v540&int32(65535) != 0 {
																v527 = v527 + int32(4)
																v531 = v540
																continue
															} else {
																break
															}
															break
														}
													}
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v452
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v450 != int32(0)))
												v645 = l1
											}
											m.G0 = v8 - int32(-64)
											return v645
										}
									} else {
										if v436&int32(2) == int32(0) {
											v645 = l1
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
											v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
											v451 = int32(65)
											v452 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v452)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v451
											v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
											v467 = int32(9)
											v468 = base.I32_div_u_s(v451, v467)
											v471 = v451 - v468*v467
											if v471&int32(65535) != 0 {
												v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4))) = v478 - int32(1)
												v484 = v462 + int32(4)
											} else {
												v484 = v462
											}
											v490 = v468 - int32(1)
											if base.Ui32(v490) < base.Ui32(int32(3)) {
												v519 = v484
												v523 = v468
												v527 = v519
												v531 = v523
												for {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(999999999)
													v540 = v531 - int32(1)
													if v540&int32(65535) != 0 {
														v527 = v527 + int32(4)
														v531 = v540
														continue
													} else {
														break
													}
													break
												}
											} else {
												v496 = v490&int32(65535) + int32(1)
												v498 = v496 & int32(131068)
												v506 = v484
												v508 = v498
												for {
													v511, v511__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
													base.Simd_p_v128_store(m, v506, int32(0), v511, v511__h)
													v517 = v508 - int32(4)
													if v517 != 0 {
														v506 = v506 + int32(16)
														v508 = v517
														continue
													} else {
														break
													}
													break
												}
												if v498 == v496 {
												} else {
													v519 = v484 + v498<<(uint(int32(2))%32)
													v523 = v468 - v498
													v527 = v519
													v531 = v523
													for {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(999999999)
														v540 = v531 - int32(1)
														if v540&int32(65535) != 0 {
															v527 = v527 + int32(4)
															v531 = v540
															continue
														} else {
															break
														}
														break
													}
												}
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v452
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v450 != int32(0)))
											v645 = l1
										}
										m.G0 = v8 - int32(-64)
										return v645
									}
								}
							} else {
								v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
								v436 = F_do_div_mod(m, l0+v40*int32(56)+int32(256), v6+int32(-56), l1, int32(0), v434)
								mBase = m.M
								if v436&int32(30) != 0 {
									v441 = F__Z25decimal_operation_resultsiPKcS0_(m, v436, int32(8953159), int32(8763149))
									mBase = m.M
									v442 = m.ExcPending
									if v442 != 0 {
										return int32(0)
									} else {
										if v436&int32(2) == int32(0) {
											v645 = l1
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
											v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
											v451 = int32(65)
											v452 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v452)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v451
											v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
											v467 = int32(9)
											v468 = base.I32_div_u_s(v451, v467)
											v471 = v451 - v468*v467
											if v471&int32(65535) != 0 {
												v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4))) = v478 - int32(1)
												v484 = v462 + int32(4)
											} else {
												v484 = v462
											}
											v490 = v468 - int32(1)
											if base.Ui32(v490) < base.Ui32(int32(3)) {
												v519 = v484
												v523 = v468
												v527 = v519
												v531 = v523
												for {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(999999999)
													v540 = v531 - int32(1)
													if v540&int32(65535) != 0 {
														v527 = v527 + int32(4)
														v531 = v540
														continue
													} else {
														break
													}
													break
												}
											} else {
												v496 = v490&int32(65535) + int32(1)
												v498 = v496 & int32(131068)
												v506 = v484
												v508 = v498
												for {
													v511, v511__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
													base.Simd_p_v128_store(m, v506, int32(0), v511, v511__h)
													v517 = v508 - int32(4)
													if v517 != 0 {
														v506 = v506 + int32(16)
														v508 = v517
														continue
													} else {
														break
													}
													break
												}
												if v498 == v496 {
												} else {
													v519 = v484 + v498<<(uint(int32(2))%32)
													v523 = v468 - v498
													v527 = v519
													v531 = v523
													for {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(999999999)
														v540 = v531 - int32(1)
														if v540&int32(65535) != 0 {
															v527 = v527 + int32(4)
															v531 = v540
															continue
														} else {
															break
														}
														break
													}
												}
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v452
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v450 != int32(0)))
											v645 = l1
										}
										m.G0 = v8 - int32(-64)
										return v645
									}
								} else {
									if v436&int32(2) == int32(0) {
										v645 = l1
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
										v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
										v451 = int32(65)
										v452 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v452)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v451
										v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
										v467 = int32(9)
										v468 = base.I32_div_u_s(v451, v467)
										v471 = v451 - v468*v467
										if v471&int32(65535) != 0 {
											v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4))) = v478 - int32(1)
											v484 = v462 + int32(4)
										} else {
											v484 = v462
										}
										v490 = v468 - int32(1)
										if base.Ui32(v490) < base.Ui32(int32(3)) {
											v519 = v484
											v523 = v468
											v527 = v519
											v531 = v523
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(999999999)
												v540 = v531 - int32(1)
												if v540&int32(65535) != 0 {
													v527 = v527 + int32(4)
													v531 = v540
													continue
												} else {
													break
												}
												break
											}
										} else {
											v496 = v490&int32(65535) + int32(1)
											v498 = v496 & int32(131068)
											v506 = v484
											v508 = v498
											for {
												v511, v511__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
												base.Simd_p_v128_store(m, v506, int32(0), v511, v511__h)
												v517 = v508 - int32(4)
												if v517 != 0 {
													v506 = v506 + int32(16)
													v508 = v517
													continue
												} else {
													break
												}
												break
											}
											if v498 == v496 {
											} else {
												v519 = v484 + v498<<(uint(int32(2))%32)
												v523 = v468 - v498
												v527 = v519
												v531 = v523
												for {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(999999999)
													v540 = v531 - int32(1)
													if v540&int32(65535) != 0 {
														v527 = v527 + int32(4)
														v531 = v540
														continue
													} else {
														break
													}
													break
												}
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v452
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v450 != int32(0)))
										v645 = l1
									}
									m.G0 = v8 - int32(-64)
									return v645
								}
							}
						}
					}
				}
			}
		}
	} else {
		v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
		if v22 == int64(0) {
			v25 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v25)
			v645 = int32(0)
			m.G0 = v8 - int32(-64)
			return v645
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 92, 4)))
			v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 52, 4)))
				v34 = m.T0[v33].(func(*base.Module, int32) int32)(m, v30)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					if v34 != int32(4) {
						v38 = F__ZN4Item21val_decimal_from_realEP10my_decimal(m, l0, l1)
						mBase = m.M
						v39 = m.ExcPending
						if v39 != 0 {
							return int32(0)
						} else {
							v645 = v38
							m.G0 = v8 - int32(-64)
							return v645
						}
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
						v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
						v43 = v6 + int32(-56)
						v44 = int32(0)
						v53 = int64(base.Ui64(v41) >> (uint(int64(63)) % 64))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 1))) = uint8(v53)
						if v41 < int64(0) {
							if v41 == int64(-9223372036854775807-1) {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
								if v60 <= int32(2) {
									v64 = v60
									v65 = int32(2)
								} else {
									v64 = int32(3)
									v65 = v44
								}
								v66 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = v66
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v64*int32(9) - int32(8)
								if v64 == v66 {
									v381 = v65
									v420 = v381
								} else {
									v76 = v64 << (uint(int32(2)) % 32)
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
									if v64 == int32(1) {
										v394 = v77 + v76
										v397 = int64(-9223372036854775807 - 1)
										v405 = base.I64_div_u_s(v397, int64(1000000000))
										v408 = v405*int64(3294967296) + v397
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394-int32(4))), 0, 4))) = uint32(v408)
										v420 = v65
									} else {
										v92 = v77 + v76 - int32(8)
										v95 = int64(-9223372036854775807 - 1)
										v96 = v64 & int32(-2)
										for {
											v101 = base.I64_div_u_s(v95, int64(1000000000000000000))
											v102 = int64(3294967296)
											v105 = base.I64_div_u_s(v95, int64(1000000000))
											v106 = v101*v102 + v105
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4))) = uint32(v106)
											v112 = v95 + v105*v102
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(4))), 0, 4))) = uint32(v112)
											v115 = v92 - int32(8)
											v117 = v96 - int32(2)
											if v117 != 0 {
												v92 = v115
												v95 = v101
												v96 = v117
												continue
											} else {
												break
											}
											break
										}
										if v64&int32(1) == int32(0) {
											v381 = v65
											v420 = v381
										} else {
											v394 = v115 + int32(8)
											v397 = v101
											v405 = base.I64_div_u_s(v397, int64(1000000000))
											v408 = v405*int64(3294967296) + v397
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394-int32(4))), 0, 4))) = uint32(v408)
											v420 = v65
										}
									}
								}
							} else {
								v122 = int32(1)
								v124 = int64(0) - v41
								if base.Ui64(int64(1000000000)) <= base.Ui64(v124) {
									v130 = v122
									v131 = v124
									for {
										v138 = base.I64_div_u_s(v131, int64(1000000000))
										v140 = v130 + int32(1)
										if base.Ui64(int64(999999999999999999)) < base.Ui64(v131) {
											v130 = v140
											v131 = v138
											continue
										} else {
											break
										}
										break
									}
									v146 = v140
									v147 = v138
								} else {
									v146 = v122
									v147 = v124
								}
								v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
								if v153 < v146 {
									v156 = v153
									v157 = int32(2)
								} else {
									v156 = v146
									v157 = v44
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = int32(0)
								v160 = int32(9)
								v163 = v156*v160 - v160
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v163
								if v147 != int64(0) {
									v169 = v163
									v171 = v147
									for {
										v178 = v169 + int32(1)
										v182 = base.I64_div_u_s(v171, int64(10))
										if base.Ui64(int64(9)) < base.Ui64(v171) {
											v169 = v178
											v171 = v182
											continue
										} else {
											break
										}
										break
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v178
								} else {
								}
								if v156 == int32(0) {
									v381 = v157
								} else {
									v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
									v199 = v196 + v156<<(uint(int32(2))%32)
									if v156&int32(1) != 0 {
										v203 = v199 - int32(4)
										v205 = base.I64_div_u_s(v124, int64(1000000000))
										v208 = v205*int64(3294967296) - v41
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4))) = uint32(v208)
										v212 = v203
										v213 = v205
										v214 = v156 - int32(1)
									} else {
										v212 = v199
										v213 = v124
										v214 = v156
									}
									if v156 == int32(1) {
										v381 = v157
									} else {
										v221 = v212 - int32(8)
										v224 = v213
										v225 = v214
										for {
											v230 = base.I64_div_u_s(v224, int64(1000000000))
											v232 = base.I64_div_u_s(v224, int64(1000000000000000000))
											v233 = int64(3294967296)
											v235 = v230 + v232*v233
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = uint32(v235)
											v241 = v230*v233 + v224
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221+int32(4))), 0, 4))) = uint32(v241)
											v246 = v225 - int32(2)
											if v246 != 0 {
												v221 = v221 - int32(8)
												v224 = v232
												v225 = v246
												continue
											} else {
												break
											}
											break
										}
										v381 = v157
									}
								}
								v420 = v381
							}
						} else {
							if v41 == int64(0) {
								v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
								v385 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4))) = v385
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 12, 1))) = uint8(v385)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 8))) = int64(1)
								v420 = v385
							} else {
								v249 = int32(1)
								if base.Ui64(int64(1000000000)) <= base.Ui64(v41) {
									v255 = v249
									v256 = v41
									for {
										v263 = base.I64_div_u_s(v256, int64(1000000000))
										v265 = v255 + int32(1)
										if base.Ui64(int64(999999999999999999)) < base.Ui64(v256) {
											v255 = v265
											v256 = v263
											continue
										} else {
											break
										}
										break
									}
									v271 = v265
									v272 = v263
								} else {
									v271 = v249
									v272 = v41
								}
								v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
								if v278 < v271 {
									v281 = v278
									v282 = int32(2)
								} else {
									v281 = v271
									v282 = v44
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4))) = int32(0)
								v285 = int32(9)
								v288 = v281*v285 - v285
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v288
								if v272 != int64(0) {
									v294 = v288
									v296 = v272
									for {
										v303 = v294 + int32(1)
										v307 = base.I64_div_u_s(v296, int64(10))
										if base.Ui64(int64(9)) < base.Ui64(v296) {
											v294 = v303
											v296 = v307
											continue
										} else {
											break
										}
										break
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4))) = v303
								} else {
								}
								if v281 == int32(0) {
									v381 = v282
								} else {
									v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 16, 4)))
									v324 = v321 + v281<<(uint(int32(2))%32)
									if v281&int32(1) == int32(0) {
										v339 = v324
										v340 = v41
										v341 = v281
									} else {
										v330 = v324 - int32(4)
										v332 = base.I64_div_u_s(v41, int64(1000000000))
										v335 = v332*int64(3294967296) + v41
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v330)), 0, 4))) = uint32(v335)
										v339 = v330
										v340 = v332
										v341 = v281 - int32(1)
									}
									if v281 == int32(1) {
										v381 = v282
									} else {
										v348 = v339 - int32(8)
										v350 = v340
										v352 = v341
										for {
											v357 = base.I64_div_u_s(v350, int64(1000000000))
											v359 = base.I64_div_u_s(v350, int64(1000000000000000000))
											v360 = int64(3294967296)
											v362 = v357 + v359*v360
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 4))) = uint32(v362)
											v368 = v357*v360 + v350
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348+int32(4))), 0, 4))) = uint32(v368)
											v373 = v352 - int32(2)
											if v373 != 0 {
												v348 = v348 - int32(8)
												v350 = v359
												v352 = v373
												continue
											} else {
												break
											}
											break
										}
										v381 = v282
									}
								}
								v420 = v381
							}
						}
						if v420&int32(30) != 0 {
							v425 = F__Z25decimal_operation_resultsiPKcS0_(m, v420, int32(8953159), int32(8763149))
							mBase = m.M
							v426 = m.ExcPending
							if v426 != 0 {
								return int32(0)
							} else {
								v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
								v436 = F_do_div_mod(m, l0+v40*int32(56)+int32(256), v6+int32(-56), l1, int32(0), v434)
								mBase = m.M
								if v436&int32(30) != 0 {
									v441 = F__Z25decimal_operation_resultsiPKcS0_(m, v436, int32(8953159), int32(8763149))
									mBase = m.M
									v442 = m.ExcPending
									if v442 != 0 {
										return int32(0)
									} else {
										if v436&int32(2) == int32(0) {
											v645 = l1
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
											v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
											v451 = int32(65)
											v452 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v452)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v451
											v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
											v467 = int32(9)
											v468 = base.I32_div_u_s(v451, v467)
											v471 = v451 - v468*v467
											if v471&int32(65535) != 0 {
												v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4))) = v478 - int32(1)
												v484 = v462 + int32(4)
											} else {
												v484 = v462
											}
											v490 = v468 - int32(1)
											if base.Ui32(v490) < base.Ui32(int32(3)) {
												v519 = v484
												v523 = v468
												v527 = v519
												v531 = v523
												for {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(999999999)
													v540 = v531 - int32(1)
													if v540&int32(65535) != 0 {
														v527 = v527 + int32(4)
														v531 = v540
														continue
													} else {
														break
													}
													break
												}
											} else {
												v496 = v490&int32(65535) + int32(1)
												v498 = v496 & int32(131068)
												v506 = v484
												v508 = v498
												for {
													v511, v511__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
													base.Simd_p_v128_store(m, v506, int32(0), v511, v511__h)
													v517 = v508 - int32(4)
													if v517 != 0 {
														v506 = v506 + int32(16)
														v508 = v517
														continue
													} else {
														break
													}
													break
												}
												if v498 == v496 {
												} else {
													v519 = v484 + v498<<(uint(int32(2))%32)
													v523 = v468 - v498
													v527 = v519
													v531 = v523
													for {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(999999999)
														v540 = v531 - int32(1)
														if v540&int32(65535) != 0 {
															v527 = v527 + int32(4)
															v531 = v540
															continue
														} else {
															break
														}
														break
													}
												}
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v452
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v450 != int32(0)))
											v645 = l1
										}
										m.G0 = v8 - int32(-64)
										return v645
									}
								} else {
									if v436&int32(2) == int32(0) {
										v645 = l1
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
										v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
										v451 = int32(65)
										v452 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v452)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v451
										v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
										v467 = int32(9)
										v468 = base.I32_div_u_s(v451, v467)
										v471 = v451 - v468*v467
										if v471&int32(65535) != 0 {
											v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4))) = v478 - int32(1)
											v484 = v462 + int32(4)
										} else {
											v484 = v462
										}
										v490 = v468 - int32(1)
										if base.Ui32(v490) < base.Ui32(int32(3)) {
											v519 = v484
											v523 = v468
											v527 = v519
											v531 = v523
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(999999999)
												v540 = v531 - int32(1)
												if v540&int32(65535) != 0 {
													v527 = v527 + int32(4)
													v531 = v540
													continue
												} else {
													break
												}
												break
											}
										} else {
											v496 = v490&int32(65535) + int32(1)
											v498 = v496 & int32(131068)
											v506 = v484
											v508 = v498
											for {
												v511, v511__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
												base.Simd_p_v128_store(m, v506, int32(0), v511, v511__h)
												v517 = v508 - int32(4)
												if v517 != 0 {
													v506 = v506 + int32(16)
													v508 = v517
													continue
												} else {
													break
												}
												break
											}
											if v498 == v496 {
											} else {
												v519 = v484 + v498<<(uint(int32(2))%32)
												v523 = v468 - v498
												v527 = v519
												v531 = v523
												for {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(999999999)
													v540 = v531 - int32(1)
													if v540&int32(65535) != 0 {
														v527 = v527 + int32(4)
														v531 = v540
														continue
													} else {
														break
													}
													break
												}
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v452
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v450 != int32(0)))
										v645 = l1
									}
									m.G0 = v8 - int32(-64)
									return v645
								}
							}
						} else {
							v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
							v436 = F_do_div_mod(m, l0+v40*int32(56)+int32(256), v6+int32(-56), l1, int32(0), v434)
							mBase = m.M
							if v436&int32(30) != 0 {
								v441 = F__Z25decimal_operation_resultsiPKcS0_(m, v436, int32(8953159), int32(8763149))
								mBase = m.M
								v442 = m.ExcPending
								if v442 != 0 {
									return int32(0)
								} else {
									if v436&int32(2) == int32(0) {
										v645 = l1
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
										v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
										v451 = int32(65)
										v452 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v452)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v451
										v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
										v467 = int32(9)
										v468 = base.I32_div_u_s(v451, v467)
										v471 = v451 - v468*v467
										if v471&int32(65535) != 0 {
											v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4))) = v478 - int32(1)
											v484 = v462 + int32(4)
										} else {
											v484 = v462
										}
										v490 = v468 - int32(1)
										if base.Ui32(v490) < base.Ui32(int32(3)) {
											v519 = v484
											v523 = v468
											v527 = v519
											v531 = v523
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(999999999)
												v540 = v531 - int32(1)
												if v540&int32(65535) != 0 {
													v527 = v527 + int32(4)
													v531 = v540
													continue
												} else {
													break
												}
												break
											}
										} else {
											v496 = v490&int32(65535) + int32(1)
											v498 = v496 & int32(131068)
											v506 = v484
											v508 = v498
											for {
												v511, v511__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
												base.Simd_p_v128_store(m, v506, int32(0), v511, v511__h)
												v517 = v508 - int32(4)
												if v517 != 0 {
													v506 = v506 + int32(16)
													v508 = v517
													continue
												} else {
													break
												}
												break
											}
											if v498 == v496 {
											} else {
												v519 = v484 + v498<<(uint(int32(2))%32)
												v523 = v468 - v498
												v527 = v519
												v531 = v523
												for {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(999999999)
													v540 = v531 - int32(1)
													if v540&int32(65535) != 0 {
														v527 = v527 + int32(4)
														v531 = v540
														continue
													} else {
														break
													}
													break
												}
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v452
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v450 != int32(0)))
										v645 = l1
									}
									m.G0 = v8 - int32(-64)
									return v645
								}
							} else {
								if v436&int32(2) == int32(0) {
									v645 = l1
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = l1 + int32(20)
									v450 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
									v451 = int32(65)
									v452 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(v452)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v451
									v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									v467 = int32(9)
									v468 = base.I32_div_u_s(v451, v467)
									v471 = v451 - v468*v467
									if v471&int32(65535) != 0 {
										v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v462)), 0, 4))) = v478 - int32(1)
										v484 = v462 + int32(4)
									} else {
										v484 = v462
									}
									v490 = v468 - int32(1)
									if base.Ui32(v490) < base.Ui32(int32(3)) {
										v519 = v484
										v523 = v468
										v527 = v519
										v531 = v523
										for {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(999999999)
											v540 = v531 - int32(1)
											if v540&int32(65535) != 0 {
												v527 = v527 + int32(4)
												v531 = v540
												continue
											} else {
												break
											}
											break
										}
									} else {
										v496 = v490&int32(65535) + int32(1)
										v498 = v496 & int32(131068)
										v506 = v484
										v508 = v498
										for {
											v511, v511__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
											base.Simd_p_v128_store(m, v506, int32(0), v511, v511__h)
											v517 = v508 - int32(4)
											if v517 != 0 {
												v506 = v506 + int32(16)
												v508 = v517
												continue
											} else {
												break
											}
											break
										}
										if v498 == v496 {
										} else {
											v519 = v484 + v498<<(uint(int32(2))%32)
											v523 = v468 - v498
											v527 = v519
											v531 = v523
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4))) = int32(999999999)
												v540 = v531 - int32(1)
												if v540&int32(65535) != 0 {
													v527 = v527 + int32(4)
													v531 = v540
													continue
												} else {
													break
												}
												break
											}
										}
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v452
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))) = uint8(base.B2i32(v450 != int32(0)))
									v645 = l1
								}
								m.G0 = v8 - int32(-64)
								return v645
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN12Item_sum_avg12update_fieldEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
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
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int64
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131, v131__h uint64
	_, _ = v131, v131__h
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v160 int32
	_ = v160
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 float64
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int64
	_ = v284
	var v288 float64
	_ = v288
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 92, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		return
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 52, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32) int32)(m, v18)
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return
		} else {
			if v22 == int32(4) {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
				v30 = F__ZN4VDecC2EP4Item(m, v10+int32(-60), v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return
				} else {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
					if v32 == int32(0) {
						m.G0 = v12 - int32(-64)
						return
					} else {
						v36 = l0 + int32(256)
						v38 = l0 + int32(312)
						v39 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 2))))
						v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 2))))
						v41 = F_bin2decimal(m, v15, v38, v39, v40)
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return
						} else {
							if v41&int32(30) != 0 {
								v47 = F__Z25decimal_operation_resultsiPKcS0_(m, v41, int32(8953159), int32(8763149))
								mBase = m.M
								v48 = m.ExcPending
								if v48 != 0 {
									return
								} else {
									v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4)))
									v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v49)), 0, 8)))
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
									v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 1))))
									v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 1))))
									if v53 == v54 {
										v56 = F_do_add(m, v52, v38, v36)
										mBase = m.M
										v58 = v56
									} else {
										v57 = F_do_sub(m, v52, v38, v36)
										mBase = m.M
										v58 = v57
									}
									if v58&int32(30) != 0 {
										v63 = F__Z25decimal_operation_resultsiPKcS0_(m, v58, int32(8953159), int32(8763149))
										mBase = m.M
										v64 = m.ExcPending
										if v64 != 0 {
											return
										} else {
											if v58&int32(2) != 0 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = l0 + int32(276)
												v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))))
												v71 = int32(65)
												v72 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 1))) = uint8(v72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v71
												v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
												v87 = int32(9)
												v88 = base.I32_div_u_s(v71, v87)
												v91 = v71 - v88*v87
												if v91&int32(65535) != 0 {
													v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v98 - int32(1)
													v104 = v82 + int32(4)
												} else {
													v104 = v82
												}
												v110 = v88 - int32(1)
												if base.Ui32(v110) < base.Ui32(int32(3)) {
													v139 = v104
													v143 = v88
													v147 = v139
													v151 = v143
													for {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(999999999)
														v160 = v151 - int32(1)
														if v160&int32(65535) != 0 {
															v147 = v147 + int32(4)
															v151 = v160
															continue
														} else {
															break
														}
														break
													}
												} else {
													v116 = v110&int32(65535) + int32(1)
													v118 = v116 & int32(131068)
													v126 = v104
													v128 = v118
													for {
														v131, v131__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
														base.Simd_p_v128_store(m, v126, int32(0), v131, v131__h)
														v137 = v128 - int32(4)
														if v137 != 0 {
															v126 = v126 + int32(16)
															v128 = v137
															continue
														} else {
															break
														}
														break
													}
													if v118 == v116 {
													} else {
														v139 = v104 + v118<<(uint(int32(2))%32)
														v143 = v88 - v118
														v147 = v139
														v151 = v143
														for {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(999999999)
															v160 = v151 - int32(1)
															if v160&int32(65535) != 0 {
																v147 = v147 + int32(4)
																v151 = v160
																continue
															} else {
																break
															}
															break
														}
													}
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = v72
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))) = uint8(base.B2i32(v70 != int32(0)))
											} else {
											}
											v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
											v266 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 2))))
											v268 = F__ZNK10my_decimal9to_binaryEPhitj(m, v36, v15, v265, v266, int32(30))
											mBase = m.M
											v269 = m.ExcPending
											if v269 != 0 {
												return
											} else {
												v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v270)), 0, 8))) = v51 + int64(1)
												m.G0 = v12 - int32(-64)
												return
											}
										}
									} else {
										if v58&int32(2) != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = l0 + int32(276)
											v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))))
											v71 = int32(65)
											v72 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 1))) = uint8(v72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v71
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
											v87 = int32(9)
											v88 = base.I32_div_u_s(v71, v87)
											v91 = v71 - v88*v87
											if v91&int32(65535) != 0 {
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v98 - int32(1)
												v104 = v82 + int32(4)
											} else {
												v104 = v82
											}
											v110 = v88 - int32(1)
											if base.Ui32(v110) < base.Ui32(int32(3)) {
												v139 = v104
												v143 = v88
												v147 = v139
												v151 = v143
												for {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(999999999)
													v160 = v151 - int32(1)
													if v160&int32(65535) != 0 {
														v147 = v147 + int32(4)
														v151 = v160
														continue
													} else {
														break
													}
													break
												}
											} else {
												v116 = v110&int32(65535) + int32(1)
												v118 = v116 & int32(131068)
												v126 = v104
												v128 = v118
												for {
													v131, v131__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
													base.Simd_p_v128_store(m, v126, int32(0), v131, v131__h)
													v137 = v128 - int32(4)
													if v137 != 0 {
														v126 = v126 + int32(16)
														v128 = v137
														continue
													} else {
														break
													}
													break
												}
												if v118 == v116 {
												} else {
													v139 = v104 + v118<<(uint(int32(2))%32)
													v143 = v88 - v118
													v147 = v139
													v151 = v143
													for {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(999999999)
														v160 = v151 - int32(1)
														if v160&int32(65535) != 0 {
															v147 = v147 + int32(4)
															v151 = v160
															continue
														} else {
															break
														}
														break
													}
												}
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = v72
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))) = uint8(base.B2i32(v70 != int32(0)))
										} else {
										}
										v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
										v266 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 2))))
										v268 = F__ZNK10my_decimal9to_binaryEPhitj(m, v36, v15, v265, v266, int32(30))
										mBase = m.M
										v269 = m.ExcPending
										if v269 != 0 {
											return
										} else {
											v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v270)), 0, 8))) = v51 + int64(1)
											m.G0 = v12 - int32(-64)
											return
										}
									}
								}
							} else {
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4)))
								v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v49)), 0, 8)))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
								v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 1))))
								v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 1))))
								if v53 == v54 {
									v56 = F_do_add(m, v52, v38, v36)
									mBase = m.M
									v58 = v56
								} else {
									v57 = F_do_sub(m, v52, v38, v36)
									mBase = m.M
									v58 = v57
								}
								if v58&int32(30) != 0 {
									v63 = F__Z25decimal_operation_resultsiPKcS0_(m, v58, int32(8953159), int32(8763149))
									mBase = m.M
									v64 = m.ExcPending
									if v64 != 0 {
										return
									} else {
										if v58&int32(2) != 0 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = l0 + int32(276)
											v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))))
											v71 = int32(65)
											v72 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 1))) = uint8(v72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v71
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
											v87 = int32(9)
											v88 = base.I32_div_u_s(v71, v87)
											v91 = v71 - v88*v87
											if v91&int32(65535) != 0 {
												v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v98 - int32(1)
												v104 = v82 + int32(4)
											} else {
												v104 = v82
											}
											v110 = v88 - int32(1)
											if base.Ui32(v110) < base.Ui32(int32(3)) {
												v139 = v104
												v143 = v88
												v147 = v139
												v151 = v143
												for {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(999999999)
													v160 = v151 - int32(1)
													if v160&int32(65535) != 0 {
														v147 = v147 + int32(4)
														v151 = v160
														continue
													} else {
														break
													}
													break
												}
											} else {
												v116 = v110&int32(65535) + int32(1)
												v118 = v116 & int32(131068)
												v126 = v104
												v128 = v118
												for {
													v131, v131__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
													base.Simd_p_v128_store(m, v126, int32(0), v131, v131__h)
													v137 = v128 - int32(4)
													if v137 != 0 {
														v126 = v126 + int32(16)
														v128 = v137
														continue
													} else {
														break
													}
													break
												}
												if v118 == v116 {
												} else {
													v139 = v104 + v118<<(uint(int32(2))%32)
													v143 = v88 - v118
													v147 = v139
													v151 = v143
													for {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(999999999)
														v160 = v151 - int32(1)
														if v160&int32(65535) != 0 {
															v147 = v147 + int32(4)
															v151 = v160
															continue
														} else {
															break
														}
														break
													}
												}
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = v72
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))) = uint8(base.B2i32(v70 != int32(0)))
										} else {
										}
										v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
										v266 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 2))))
										v268 = F__ZNK10my_decimal9to_binaryEPhitj(m, v36, v15, v265, v266, int32(30))
										mBase = m.M
										v269 = m.ExcPending
										if v269 != 0 {
											return
										} else {
											v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v270)), 0, 8))) = v51 + int64(1)
											m.G0 = v12 - int32(-64)
											return
										}
									}
								} else {
									if v58&int32(2) != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = l0 + int32(276)
										v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))))
										v71 = int32(65)
										v72 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 1))) = uint8(v72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4))) = v71
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 16, 4)))
										v87 = int32(9)
										v88 = base.I32_div_u_s(v71, v87)
										v91 = v71 - v88*v87
										if v91&int32(65535) != 0 {
											v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))) = v98 - int32(1)
											v104 = v82 + int32(4)
										} else {
											v104 = v82
										}
										v110 = v88 - int32(1)
										if base.Ui32(v110) < base.Ui32(int32(3)) {
											v139 = v104
											v143 = v88
											v147 = v139
											v151 = v143
											for {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(999999999)
												v160 = v151 - int32(1)
												if v160&int32(65535) != 0 {
													v147 = v147 + int32(4)
													v151 = v160
													continue
												} else {
													break
												}
												break
											}
										} else {
											v116 = v110&int32(65535) + int32(1)
											v118 = v116 & int32(131068)
											v126 = v104
											v128 = v118
											for {
												v131, v131__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
												base.Simd_p_v128_store(m, v126, int32(0), v131, v131__h)
												v137 = v128 - int32(4)
												if v137 != 0 {
													v126 = v126 + int32(16)
													v128 = v137
													continue
												} else {
													break
												}
												break
											}
											if v118 == v116 {
											} else {
												v139 = v104 + v118<<(uint(int32(2))%32)
												v143 = v88 - v118
												v147 = v139
												v151 = v143
												for {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 0, 4))) = int32(999999999)
													v160 = v151 - int32(1)
													if v160&int32(65535) != 0 {
														v147 = v147 + int32(4)
														v151 = v160
														continue
													} else {
														break
													}
													break
												}
											}
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4))) = v72
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 1))) = uint8(base.B2i32(v70 != int32(0)))
									} else {
									}
									v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 396, 4)))
									v266 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 2))))
									v268 = F__ZNK10my_decimal9to_binaryEPhitj(m, v36, v15, v265, v266, int32(30))
									mBase = m.M
									v269 = m.ExcPending
									if v269 != 0 {
										return
									} else {
										v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 404, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v270)), 0, 8))) = v51 + int64(1)
										m.G0 = v12 - int32(-64)
										return
									}
								}
							}
						}
					}
				}
			} else {
				v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4)))
				v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
				v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 128, 4)))
				v279 = m.T0[v278].(func(*base.Module, int32) float64)(m, v276)
				mBase = m.M
				v280 = m.ExcPending
				if v280 != 0 {
					return
				} else {
					v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 4)))
					v283 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 74, 1))))
					if v283 != 0 {
					} else {
						v284 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 8))) = v284 + int64(1)
						v288 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = base.F64_add(v279, v288)
					}
					m.G0 = v12 - int32(-64)
					return
				}
			}
		}
	}
}
func F__ZN12Item_sum_bit18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 860, 4)))
	m.T0[v13].(func(*base.Module, int32, int32))(m, v6+int32(8), l0)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		v20 = F__ZNK4Item25check_type_can_return_intERK25st_mysql_const_lex_string(m, v9, v6+int32(8))
		mBase = m.M
		v21 = m.ExcPending
		if v21 != 0 {
			return int32(0)
		} else {
			if v20 == int32(0) {
				v24 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10, 1))) = uint8(v24)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(21)
				v28 = int32(0)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 2))) = uint16(v28)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v28)
				v32 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
				v34 = v32 & int32(65534)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v34)
			} else {
			}
			m.G0 = v6 + int32(16)
			return v20
		}
	}
}
func F__ZN12Item_sum_int7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZN4Item19val_string_from_intEP6String(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}
