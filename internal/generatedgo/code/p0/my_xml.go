package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_xml_error_pos(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v31 int32
	_ = v31
	var v40, v40__h uint64
	_, _ = v40, v40__h
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v42 int32
	_ = v42
	var v45, v45__h uint64
	_, _ = v45, v45__h
	var v49, v49__h uint64
	_, _ = v49, v49__h
	var v50 int32
	_ = v50
	var v51, v51__h uint64
	_, _ = v51, v51__h
	var v52, v52__h uint64
	_, _ = v52, v52__h
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63, v63__h uint64
	_, _ = v63, v63__h
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v67 int32
	_ = v67
	var v78 int32
	_ = v78
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	v13 = m.G0
	v15 = v13 - int32(16)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	if base.Ui32(v17) <= base.Ui32(v16) {
		v124 = v16
	} else {
		v19 = v17 - v16
		if base.Ui32(v19) < base.Ui32(int32(4)) {
			v92 = v16
			v93 = v16
			v104 = v92
			v105 = v93
			for {
				v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))))
				if v116 == int32(10) {
					v119 = v104
				} else {
					v119 = v105
				}
				v121 = v104 + int32(1)
				if v121 != v17 {
					v104 = v121
					v105 = v119
					continue
				} else {
					break
				}
				break
			}
			v124 = v119
		} else {
			v23 = v19 & int32(-4)
			v28, v28__h = 0x0, 0x0
			v29, v29__h = base.Simd_p_i32x4_splat(v16)
			v31 = int32(0)
			for {
				v40, v40__h = 0x100000000, 0x300000002
				v41, v41__h = base.Simd_p_fx10(m, v16+v31, v40, v40__h)
				v42 = int32(0)
				v49, v49__h = base.Simd_p_fx11(m, base.Simd_p_i32x4_extract_lane(v41, v41__h, v42), 0xa0a0a0a0a0a0a0a, 0xa0a0a0a0a0a0a0a)
				v50 = base.Simd_p_v128_any_true(v49, v49__h)
				if v50 != 0 {
					v51, v51__h = v41, v41__h
				} else {
					v51, v51__h = v29, v29__h
				}
				if v50 != 0 {
					v52, v52__h = v49, v49__h
				} else {
					v52, v52__h = v28, v28__h
				}
				v54 = v31 + int32(4)
				if v23 != v54 {
					v28, v28__h = v52, v52__h
					v29, v29__h = v51, v51__h
					v31 = v54
					continue
				} else {
					break
				}
				break
			}
			v56 = int32(0)
			v59 = int32(31)
			v64, v64__h = 0xf0e0d0c0b0a0908, 0x302010003020100
			v66, v66__h = base.Simd_p_fx12(m, v15, v51, v51__h, v40, v40__h, 0x0, 0x0, v52, v52__h, v64, v64__h)
			v67 = int32(1)
			__sv1, __sv1__h = base.Simd_p_fx13(m, base.Simd_p_i32x4_extract_lane(v66, v66__h, v67), v66, v66__h)
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15|base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, v56)&int32(3)<<(uint(int32(2))%32))), 0, 4)))
			v81, v81__h = base.Simd_p_fx14(m, v52, v52__h, v64, v64__h)
			__sv2, __sv2__h = base.Simd_p_fx15(m, base.Simd_p_i32x4_extract_lane(v81, v81__h, v67), v81, v81__h)
			if base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, v56)&v67 != 0 {
				v90 = v78
			} else {
				v90 = v16
			}
			if v19 == v23 {
				v124 = v90
			} else {
				v92 = v16 + v23
				v93 = v90
				v104 = v92
				v105 = v93
				for {
					v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 0, 1))))
					if v116 == int32(10) {
						v119 = v104
					} else {
						v119 = v105
					}
					v121 = v104 + int32(1)
					if v121 != v17 {
						v104 = v121
						v105 = v119
						continue
					} else {
						break
					}
					break
				}
				v124 = v119
			}
		}
	}
	return v17 - v124
}
func F_my_xml_parse(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v220 int32
	_ = v220
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v286 int32
	_ = v286
	var v290 int32
	_ = v290
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v322 int32
	_ = v322
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v413 int32
	_ = v413
	var v421 int32
	_ = v421
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v439 int32
	_ = v439
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v466 int32
	_ = v466
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v486 int64
	_ = v486
	var v490, v490__h uint64
	_, _ = v490, v490__h
	var v493 int32
	_ = v493
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v540 int32
	_ = v540
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v561 int32
	_ = v561
	var v564 int64
	_ = v564
	var v568, v568__h uint64
	_, _ = v568, v568__h
	var v572 int32
	_ = v572
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v581 int32
	_ = v581
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	v8 = m.G0
	v10 = v8 - int32(80)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4))) = l1
	v14 = l1 + l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 296, 4))) = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v16
	if l2 != 0 {
		goto L10
	} else {
		goto L11
	}
L1:
	;
	m.G0 = v633 + int32(80)
	return v631
L2:
	;
	v631 = int32(1)
	v633 = v625
	goto L1
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 4))) = v614
	v620 = F_snprintf(m, v18+int32(8), int32(128), int32(8879929), v21+int32(32))
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L42
	} else {
		goto L217
	}
L4:
	;
	v614 = int32(8798188)
	goto L3
L5:
	;
	switch v133 - int32(60) {
	case 0:
		goto L211
	case 1:
		goto L212
	case 2:
		goto L210
	case 3:
		goto L207
	case 4, 6, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22:
		goto L204
	case 5:
		goto L213
	case 7:
		goto L209
	case 8:
		goto L206
	case 9:
		v607 = int32(8722708)
		goto L202
	case 23:
		goto L214
	case 24:
		goto L208
	default:
		goto L205
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 4))) = v581
	v587 = F_snprintf(m, v18+int32(8), int32(128), int32(8879958), v21+int32(48))
	mBase = m.M
	v588 = m.ExcPending
	if v588 != 0 {
		goto L42
	} else {
		goto L201
	}
L7:
	;
	v581 = int32(8798188)
	goto L6
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v572
	v578 = F_snprintf(m, v18+int32(8), int32(128), int32(8880074), v21+int32(16))
	mBase = m.M
	v579 = m.ExcPending
	if v579 != 0 {
		goto L42
	} else {
		goto L200
	}
L9:
	;
	v572 = int32(8798188)
	goto L8
L10:
	;
	v18 = l0
	v19 = l1
	v21 = v10
	v23 = v14
	goto L13
L11:
	;
	v544 = l0
	v547 = v10
	v551 = v16
	goto L12
L12:
	;
	v552 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 1))))
	if v552 == int32(0) {
		goto L195
	} else {
		goto L196
	}
L13:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	if v25 == int32(60) {
		goto L20
	} else {
		goto L21
	}
L14:
	;
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 280, 4)))
	v544 = v18
	v547 = v21
	v551 = v543
	goto L12
L15:
	;
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 292, 4)))
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 296, 4)))
	if base.Ui32(v540) < base.Ui32(v541) {
		v19 = v540
		v23 = v541
		goto L13
	} else {
		goto L194
	}
L16:
	;
	if v507 == int32(62) {
		goto L15
	} else {
		goto L180
	}
L17:
	;
	v505 = F_my_xml_scan(m, v18, v21+int32(72))
	mBase = m.M
	v507 = v505
	goto L16
L18:
	;
	v493 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))) = uint8(v493)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 284, 4))) = v315
	goto L17
L19:
	;
	v486 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8722713, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 8))) = v486
	base.Simd_p_fx9(m, v18)
	v625 = v21
	goto L2
L20:
	;
	v30 = F_my_xml_scan(m, v18, v21+int32(72))
	mBase = m.M
	if base.Ui32(v30-int32(67)) <= base.Ui32(int32(1)) {
		goto L23
	} else {
		goto L24
	}
L21:
	;
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4))) = v19
	v341 = int32(0)
	if base.Ui32(v23) <= base.Ui32(v19) {
		goto L139
	} else {
		goto L140
	}
L23:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 140, 4))) = v35 + int32(1)
	goto L15
L24:
	;
	goto L25
L25:
	;
	switch v30 - int32(63) {
	case 0:
		goto L29
	case 1:
		goto L26
	case 2:
		goto L28
	default:
		goto L27
	}
L26:
	;
	v133 = F_my_xml_scan(m, v18, v21+int32(72))
	mBase = m.M
	if v133 != int32(73) {
		goto L57
	} else {
		goto L58
	}
L27:
	;
	if v30 == int32(256) {
		goto L19
	} else {
		goto L56
	}
L28:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	v85 = v83 + int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4))) = v85
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 76, 4)))
	v90 = v87 - v85 - int32(3)
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v91&int32(4) == int32(0) {
		goto L45
	} else {
		goto L46
	}
L29:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 76, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	v47 = v45 - v46
	if v47 == int32(3) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 140, 4))) = v65 + int32(1)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 316, 4)))
	if v70 == int32(0) {
		goto L15
	} else {
		goto L41
	}
L31:
	;
	v50 = v41 & int32(4)
	goto L33
L32:
	;
	v50 = int32(0)
	goto L33
L33:
	;
	if v50 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 140, 4)))
	v65 = v53
	goto L30
L35:
	;
	goto L36
L36:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 140, 4)))
	v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 2))))
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(2))), 0, 1))))
	if v55^int32(28024)|(v60^int32(108)) != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v65 = v54
	goto L30
L38:
	;
	goto L39
L39:
	;
	if v54 != 0 {
		v625 = v21
		goto L2
	} else {
		goto L40
	}
L40:
	;
	v65 = int32(0)
	goto L30
L41:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 292, 4)))
	v77 = m.T0[v70].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v18, v46, v47, v45, v73-v45-int32(2))
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	return int32(0)
L43:
	;
	if v77 == int32(0) {
		goto L15
	} else {
		goto L44
	}
L44:
	;
	v625 = v21
	goto L2
L45:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 308, 4)))
	if v122 == int32(0) {
		goto L15
	} else {
		goto L53
	}
L46:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 284, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 280, 4)))
	if v96 != v97 {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	if v90 == int32(0) {
		goto L15
	} else {
		goto L48
	}
L48:
	;
	v105 = v87 - v83
	goto L49
L49:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105+(v83-int32(4)))), 0, 1))))
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 15911152, 1))))
	if v113&int32(8) == int32(0) {
		v625 = v21
		goto L2
	} else {
		goto L51
	}
L50:
	;
	goto L15
L51:
	;
	v119 = v105 - int32(1)
	if v119 != int32(12) {
		v105 = v119
		goto L49
	} else {
		goto L52
	}
L52:
	;
	goto L50
L53:
	;
	v125 = m.T0[v122].(func(*base.Module, int32, int32, int32) int32)(m, v18, v85, v90)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L42
	} else {
		goto L54
	}
L54:
	;
	if v125 == int32(0) {
		goto L15
	} else {
		goto L55
	}
L55:
	;
	v625 = v21
	goto L2
L56:
	;
	goto L26
L57:
	;
	if v133 != int32(47) {
		goto L5
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = int32(0)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 76, 4)))
	v173 = F_my_xml_enter(m, v18, v170, v171-v170)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L42
	} else {
		goto L79
	}
L60:
	;
	v140 = F_my_xml_scan(m, v18, v21+int32(72))
	mBase = m.M
	if v140 != int32(73) {
		goto L61
	} else {
		goto L62
	}
L61:
	;
	switch v140 - int32(47) {
	case 0:
		goto L70
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 17, 19, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35:
		goto L64
	case 13:
		goto L72
	case 14:
		goto L73
	case 15:
		goto L71
	case 16:
		goto L67
	case 18:
		goto L74
	case 20:
		goto L69
	case 21:
		goto L66
	case 22:
		v614 = int32(8722708)
		goto L3
	case 36:
		goto L75
	case 37:
		goto L68
	default:
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 76, 4)))
	v164 = F_my_xml_leave(m, v18, v161, v162-v161)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L42
	} else {
		goto L77
	}
L64:
	;
	v614 = int32(8568632)
	goto L3
L65:
	;
	if v140 == int32(256) {
		goto L4
	} else {
		goto L76
	}
L66:
	;
	v614 = int32(8784972)
	goto L3
L67:
	;
	v614 = int32(8909454)
	goto L3
L68:
	;
	v614 = int32(8722687)
	goto L3
L69:
	;
	v614 = int32(8726770)
	goto L3
L70:
	;
	v614 = int32(8909678)
	goto L3
L71:
	;
	v614 = int32(8909458)
	goto L3
L72:
	;
	v614 = int32(8909639)
	goto L3
L73:
	;
	v614 = int32(8909635)
	goto L3
L74:
	;
	v614 = int32(8798201)
	goto L3
L75:
	;
	v614 = int32(8767603)
	goto L3
L76:
	;
	goto L64
L77:
	;
	if v164 == int32(0) {
		goto L17
	} else {
		goto L78
	}
L78:
	;
	v625 = v21
	goto L2
L79:
	;
	if v173 != 0 {
		v625 = v21
		goto L2
	} else {
		goto L80
	}
L80:
	;
	v177 = F_my_xml_scan(m, v18, v21+int32(72))
	mBase = m.M
	if v177 != int32(73) {
		v290 = v177
		goto L81
	} else {
		goto L82
	}
L81:
	;
	if v290 != int32(47) {
		v507 = v290
		goto L16
	} else {
		goto L123
	}
L82:
	;
	goto L83
L83:
	;
	v189 = F_my_xml_scan(m, v18, v21-int32(-64))
	mBase = m.M
	switch v189 - int32(61) {
	case 0:
		goto L87
	default:
		v290 = v189
		goto L81
	case 12:
		goto L86
	}
L84:
	;
	v290 = v286
	goto L81
L85:
	;
	v286 = F_my_xml_scan(m, v18, v21+int32(72))
	mBase = m.M
	if v286 == int32(73) {
		goto L83
	} else {
		goto L122
	}
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = int32(1)
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 76, 4)))
	v272 = v271 - v270
	v273 = F_my_xml_enter(m, v18, v270, v272)
	mBase = m.M
	v274 = m.ExcPending
	if v274 != 0 {
		goto L42
	} else {
		goto L118
	}
L87:
	;
	v194 = F_my_xml_scan(m, v18, v21-int32(-64))
	mBase = m.M
	switch v194 - int32(73) {
	case 0, 10:
		goto L89
	default:
		goto L88
	}
L88:
	;
	switch v194 - int32(47) {
	case 0:
		goto L112
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 17, 19, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36:
		goto L106
	case 13:
		goto L114
	case 14:
		goto L115
	case 15:
		goto L113
	case 16:
		goto L109
	case 18:
		goto L116
	case 20:
		goto L111
	case 21:
		goto L108
	case 22:
		v581 = int32(8722708)
		goto L6
	case 37:
		goto L110
	default:
		goto L107
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = int32(1)
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 76, 4)))
	v201 = v200 - v199
	v202 = F_my_xml_enter(m, v18, v199, v201)
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L42
	} else {
		goto L90
	}
L90:
	;
	if v202 != 0 {
		v625 = v21
		goto L2
	} else {
		goto L91
	}
L91:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 68, 4)))
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 64, 4)))
	v206 = v204 - v205
	v207 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v207&int32(4) == int32(0) {
		goto L93
	} else {
		goto L94
	}
L92:
	;
	v247 = F_my_xml_leave(m, v18, v199, v201)
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L42
	} else {
		goto L104
	}
L93:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 308, 4)))
	if v235 == int32(0) {
		goto L92
	} else {
		goto L101
	}
L94:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 284, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 280, 4)))
	if v212 != v213 {
		goto L93
	} else {
		goto L95
	}
L95:
	;
	if v206 == int32(0) {
		goto L92
	} else {
		goto L96
	}
L96:
	;
	v220 = v206
	goto L97
L97:
	;
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220+(v205-int32(1)))), 0, 1))))
	v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 15911152, 1))))
	if v228&int32(8) == int32(0) {
		v625 = v21
		goto L2
	} else {
		goto L99
	}
L98:
	;
	goto L92
L99:
	;
	v234 = v220 - int32(1)
	if v234 != 0 {
		v220 = v234
		goto L97
	} else {
		goto L100
	}
L100:
	;
	goto L98
L101:
	;
	v238 = m.T0[v235].(func(*base.Module, int32, int32, int32) int32)(m, v18, v205, v206)
	mBase = m.M
	v239 = m.ExcPending
	if v239 != 0 {
		goto L42
	} else {
		goto L102
	}
L102:
	;
	if v238 != 0 {
		v625 = v21
		goto L2
	} else {
		goto L103
	}
L103:
	;
	goto L92
L104:
	;
	if v247 == int32(0) {
		goto L85
	} else {
		goto L105
	}
L105:
	;
	v625 = v21
	goto L2
L106:
	;
	v581 = int32(8568632)
	goto L6
L107:
	;
	if v194 == int32(256) {
		goto L7
	} else {
		goto L117
	}
L108:
	;
	v581 = int32(8784972)
	goto L6
L109:
	;
	v581 = int32(8909454)
	goto L6
L110:
	;
	v581 = int32(8722687)
	goto L6
L111:
	;
	v581 = int32(8726770)
	goto L6
L112:
	;
	v581 = int32(8909678)
	goto L6
L113:
	;
	v581 = int32(8909458)
	goto L6
L114:
	;
	v581 = int32(8909639)
	goto L6
L115:
	;
	v581 = int32(8909635)
	goto L6
L116:
	;
	v581 = int32(8798201)
	goto L6
L117:
	;
	goto L106
L118:
	;
	if v273 != 0 {
		v625 = v21
		goto L2
	} else {
		goto L119
	}
L119:
	;
	v275 = F_my_xml_leave(m, v18, v270, v272)
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L42
	} else {
		goto L120
	}
L120:
	;
	if v275 != 0 {
		v625 = v21
		goto L2
	} else {
		goto L121
	}
L121:
	;
	goto L85
L122:
	;
	goto L84
L123:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 284, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 280, 4)))
	if base.Ui32(v298) <= base.Ui32(v299) {
		v315 = v298
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 312, 4)))
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	if v322&int32(1) != 0 {
		goto L131
	} else {
		goto L132
	}
L125:
	;
	v302 = v298
	goto L126
L126:
	;
	v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 1))))
	if v308 == int32(47) {
		v315 = v302
		goto L124
	} else {
		goto L128
	}
L127:
	;
	v315 = v299
	goto L124
L128:
	;
	v312 = v302 - int32(1)
	if base.Ui32(v299) < base.Ui32(v312) {
		v302 = v312
		goto L126
	} else {
		goto L129
	}
L129:
	;
	goto L127
L130:
	;
	v337 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 1))) = uint8(v337)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 284, 4))) = v315
	if v336 != 0 {
		v625 = v21
		goto L2
	} else {
		goto L138
	}
L131:
	;
	if v321 == int32(0) {
		goto L18
	} else {
		goto L134
	}
L132:
	;
	goto L133
L133:
	;
	if v321 == int32(0) {
		goto L18
	} else {
		goto L136
	}
L134:
	;
	v327 = int32(0)
	v329 = m.T0[v321].(func(*base.Module, int32, int32, int32) int32)(m, v18, v327, v327)
	mBase = m.M
	v330 = m.ExcPending
	if v330 != 0 {
		goto L42
	} else {
		goto L135
	}
L135:
	;
	v336 = v329
	goto L130
L136:
	;
	v334 = m.T0[v321].(func(*base.Module, int32, int32, int32) int32)(m, v18, v299, v298-v299)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L42
	} else {
		goto L137
	}
L137:
	;
	v336 = v334
	goto L130
L138:
	;
	goto L17
L139:
	;
	v365 = v341
	v370 = v19
	goto L141
L140:
	;
	v345 = v341
	goto L142
L141:
	;
	v371 = v19 + v365
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 76, 4))) = v371
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v373&int32(2) != 0 {
		v447 = v19
		v450 = v371
		goto L148
	} else {
		goto L149
	}
L142:
	;
	v350 = v19 + v345
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 0, 1))))
	if v351 != int32(60) {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	v365 = v361
	v370 = v19 + v361
	goto L141
L144:
	;
	v354 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 292, 4))) = v350 + v354
	v358 = v345 + v354
	if v19+v358 != v23 {
		v345 = v358
		goto L142
	} else {
		goto L147
	}
L145:
	;
	v361 = v345
	goto L146
L146:
	;
	goto L143
L147:
	;
	v361 = v358
	goto L146
L148:
	;
	if v447 == v450 {
		goto L15
	} else {
		goto L169
	}
L149:
	;
	if v365 != 0 {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	v377 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 15911152, 1))))
	if v377&int32(8) == int32(0) {
		v413 = v19
		goto L153
	} else {
		goto L154
	}
L151:
	;
	v421 = v19
	goto L152
L152:
	;
	if base.Ui32(v371) <= base.Ui32(v421) {
		v447 = v421
		v450 = v371
		goto L148
	} else {
		goto L162
	}
L153:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4))) = v413
	v421 = v413
	goto L152
L154:
	;
	if v365 != int32(1) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v384 = int32(1)
	v389 = v19 + v384
	v390 = v365 - v384
	goto L158
L156:
	;
	goto L157
L157:
	;
	v413 = v370
	goto L153
L158:
	;
	v395 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 1))))
	v396 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v395)), 15911152, 1))))
	if v396&int32(8) == int32(0) {
		v413 = v389
		goto L153
	} else {
		goto L160
	}
L159:
	;
	goto L157
L160:
	;
	v401 = int32(1)
	v404 = v390 - v401
	if v404 != 0 {
		v389 = v389 + v401
		v390 = v404
		goto L158
	} else {
		goto L161
	}
L161:
	;
	goto L159
L162:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 76, 4)))
	v433 = v371
	v434 = v428
	goto L163
L163:
	;
	v437 = v433 - int32(1)
	v438 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 0, 1))))
	v439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 15911152, 1))))
	if v439&int32(8) != 0 {
		goto L165
	} else {
		goto L166
	}
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 76, 4))) = v444
	v447 = v421
	v450 = v443
	goto L148
L165:
	;
	if base.Ui32(v421) < base.Ui32(v437) {
		v433 = v437
		v434 = v437
		goto L163
	} else {
		goto L168
	}
L166:
	;
	v443 = v433
	v444 = v434
	goto L167
L167:
	;
	goto L164
L168:
	;
	v443 = v437
	v444 = v437
	goto L167
L169:
	;
	v454 = v450 - v447
	if v373&int32(4) == int32(0) {
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 308, 4)))
	if v480 == int32(0) {
		goto L15
	} else {
		goto L177
	}
L171:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 284, 4)))
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 280, 4)))
	if v459 != v460 {
		goto L170
	} else {
		goto L172
	}
L172:
	;
	v466 = v454
	goto L173
L173:
	;
	v472 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v447-int32(1)+v466)), 0, 1))))
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 15911152, 1))))
	if v473&int32(8) == int32(0) {
		v625 = v21
		goto L2
	} else {
		goto L175
	}
L174:
	;
	goto L15
L175:
	;
	v479 = v466 - int32(1)
	if v479 != 0 {
		v466 = v479
		goto L173
	} else {
		goto L176
	}
L176:
	;
	goto L174
L177:
	;
	v483 = m.T0[v480].(func(*base.Module, int32, int32, int32) int32)(m, v18, v447, v454)
	mBase = m.M
	v484 = m.ExcPending
	if v484 != 0 {
		goto L42
	} else {
		goto L178
	}
L178:
	;
	if v483 != 0 {
		v625 = v21
		goto L2
	} else {
		goto L179
	}
L179:
	;
	goto L15
L180:
	;
	switch v507 - int32(47) {
	case 0:
		goto L187
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 15, 17, 19, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35:
		goto L181
	case 13:
		goto L188
	case 14:
		goto L189
	case 16:
		goto L184
	case 18:
		goto L190
	case 20:
		goto L186
	case 21:
		goto L183
	case 22:
		v572 = int32(8722708)
		goto L8
	case 26:
		goto L191
	case 36:
		goto L192
	case 37:
		goto L185
	default:
		goto L182
	}
L181:
	;
	v572 = int32(8568632)
	goto L8
L182:
	;
	if v507 == int32(256) {
		goto L9
	} else {
		goto L193
	}
L183:
	;
	v572 = int32(8784972)
	goto L8
L184:
	;
	v572 = int32(8909454)
	goto L8
L185:
	;
	v572 = int32(8722687)
	goto L8
L186:
	;
	v572 = int32(8726770)
	goto L8
L187:
	;
	v572 = int32(8909678)
	goto L8
L188:
	;
	v572 = int32(8909639)
	goto L8
L189:
	;
	v572 = int32(8909635)
	goto L8
L190:
	;
	v572 = int32(8798201)
	goto L8
L191:
	;
	v572 = int32(8727709)
	goto L8
L192:
	;
	v572 = int32(8767603)
	goto L8
L193:
	;
	goto L181
L194:
	;
	goto L14
L195:
	;
	v555 = int32(0)
	v556 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 0, 1))))
	if v556&int32(4) == v555 {
		v631 = v555
		v633 = v547
		goto L1
	} else {
		goto L198
	}
L196:
	;
	goto L197
L197:
	;
	v564 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8722713, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 24, 8))) = v564
	base.Simd_p_fx9(m, v544)
	v625 = v547
	goto L2
L198:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 136, 4)))
	if v561 != 0 {
		v631 = v555
		v633 = v547
		goto L1
	} else {
		goto L199
	}
L199:
	;
	goto L197
L200:
	;
	v625 = v21
	goto L2
L201:
	;
	v625 = v21
	goto L2
L202:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v607
	v611 = F_snprintf(m, v18+int32(8), int32(128), int32(8880101), v21)
	mBase = m.M
	v612 = m.ExcPending
	if v612 != 0 {
		goto L42
	} else {
		goto L216
	}
L203:
	;
	v607 = int32(8798188)
	goto L202
L204:
	;
	v607 = int32(8568632)
	goto L202
L205:
	;
	if v133 == int32(256) {
		goto L203
	} else {
		goto L215
	}
L206:
	;
	v607 = int32(8784972)
	goto L202
L207:
	;
	v607 = int32(8909454)
	goto L202
L208:
	;
	v607 = int32(8722687)
	goto L202
L209:
	;
	v607 = int32(8726770)
	goto L202
L210:
	;
	v607 = int32(8909458)
	goto L202
L211:
	;
	v607 = int32(8909639)
	goto L202
L212:
	;
	v607 = int32(8909635)
	goto L202
L213:
	;
	v607 = int32(8798201)
	goto L202
L214:
	;
	v607 = int32(8767603)
	goto L202
L215:
	;
	goto L204
L216:
	;
	v625 = v21
	goto L2
L217:
	;
	v625 = v21
	goto L2
}
func F_my_xml_parser_create(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	base.MemoryFill(m, l0, int32(0), int32(320))
	v7 = l0 + int32(144)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = int32(128)
	return
}
