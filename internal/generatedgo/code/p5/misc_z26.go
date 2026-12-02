package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z26optimize_wo_join_bufferingP4JOINjjybjPdS1_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 float64
	_ = v72
	var v75 float64
	_ = v75
	var v76 float64
	_ = v76
	var v78 float64
	_ = v78
	var v81 int64
	_ = v81
	var v86 int32
	_ = v86
	var v93 int64
	_ = v93
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int64
	_ = v138
	var v139 int64
	_ = v139
	var v143 int32
	_ = v143
	var v145 int64
	_ = v145
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v192 int64
	_ = v192
	var v197 float64
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 float64
	_ = v202
	var v205 float64
	_ = v205
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int64
	_ = v238
	var v240, v240__h uint64
	_, _ = v240, v240__h
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v277 int32
	_ = v277
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v353 int32
	_ = v353
	var v363 int32
	_ = v363
	var v369 int32
	_ = v369
	var v372 int64
	_ = v372
	var v374 int64
	_ = v374
	var v376 int32
	_ = v376
	var v377, v377__h uint64
	_, _ = v377, v377__h
	var v380 int64
	_ = v380
	var v383, v383__h uint64
	_, _ = v383, v383__h
	var v386 int64
	_ = v386
	var v396 int64
	_ = v396
	var v400 int64
	_ = v400
	var v404 int32
	_ = v404
	var v405, v405__h uint64
	_, _ = v405, v405__h
	var v410 int64
	_ = v410
	var v414 int64
	_ = v414
	var v419, v419__h uint64
	_, _ = v419, v419__h
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428, v428__h uint64
	_, _ = v428, v428__h
	var v429 int32
	_ = v429
	var v430 int64
	_ = v430
	var v433, v433__h uint64
	_, _ = v433, v433__h
	var v436 int32
	_ = v436
	var v445 int32
	_ = v445
	var v446 int64
	_ = v446
	var v447 float64
	_ = v447
	var v448 float64
	_ = v448
	var v452 int64
	_ = v452
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v460 float64
	_ = v460
	var v461 int32
	_ = v461
	var v470 int32
	_ = v470
	var v471 int64
	_ = v471
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v489 int32
	_ = v489
	var v493 float64
	_ = v493
	var v494 float64
	_ = v494
	var v496 float64
	_ = v496
	var v498 float64
	_ = v498
	var v500 int32
	_ = v500
	var v506 float64
	_ = v506
	var v510 float64
	_ = v510
	var v511 float64
	_ = v511
	var v512 float64
	_ = v512
	var v514 float64
	_ = v514
	var v518 float64
	_ = v518
	var v519 float64
	_ = v519
	var v523 float64
	_ = v523
	var v528 float64
	_ = v528
	var v529 int32
	_ = v529
	var v530 float64
	_ = v530
	var v533 float64
	_ = v533
	var v537 int32
	_ = v537
	var v544 float64
	_ = v544
	var v555 float64
	_ = v555
	var v563 float64
	_ = v563
	var v572 int64
	_ = v572
	var v573 int32
	_ = v573
	var v595 float64
	_ = v595
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	v47 = m.G0
	v49 = v47 - int32(608)
	m.G0 = v49
	v52 = v49 + int32(604)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v53
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(10272))), 28, 4)))
	if v57 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if base.Ui32(l1) <= base.Ui32(v62) {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 36, 4))) = v58 + int32(1)
	goto L4
L3:
	;
	goto L4
L4:
	;
	goto L1
L5:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v76
	if base.Ui32(l2) < base.Ui32(l1) {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v76 = float64(1)
	v78 = float64(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v69 = v66 + l1*int32(296)
	v72 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69-int32(232))), 0, 8)))
	v75 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69-int32(224))), 0, 8)))
	v76 = v72
	v78 = v75
	goto L5
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 0, 8))) = v572
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 8))) = v563
	v595 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	if base.F64_gt(v595, v555) != 0 {
		goto L61
	} else {
		goto L62
	}
L10:
	;
	v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 8))) = int64(0)
	v555 = v76
	v563 = v78
	v572 = v81
	v573 = l0 + int32(280)
	goto L9
L11:
	;
	goto L12
L12:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v93 = l3
	v99 = v86 + l1*int32(296)
	v100 = l1
	goto L13
L13:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 4)))
	v138 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 440, 8)))
	v139 = v138 | v93
	v143 = v100 + int32(1)
	if base.Ui32(v143) <= base.Ui32(l2) {
		v93 = v139
		v99 = v99 + int32(296)
		v100 = v143
		goto L13
	} else {
		goto L15
	}
L14:
	;
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 8))) = int64(0)
	v151 = int32(280)
	v152 = l0 + v151
	v154 = v49 + int32(568)
	v158 = v49 + int32(220)
	v160 = v49 + int32(188)
	v162 = v49 + int32(164)
	v164 = v49 + int32(128)
	v166 = v49 + v151
	v170 = v49 + int32(16)
	v172 = v49 + int32(548)
	v174 = v49 + int32(516)
	v176 = v49 + int32(484)
	v178 = v49 + int32(460)
	v180 = v49 + int32(424)
	v182 = v49 + int32(576)
	v186 = v49 + int32(312)
	v192 = v139
	v197 = v76
	v198 = int32(0)
	v199 = l1 * int32(296)
	v202 = float64(1)
	v205 = v78
	goto L16
L15:
	;
	goto L14
L16:
	;
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v236 = v235 + v199
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	v238 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 8))) = v238
	v240, v240__h = 0x0, 0x0
	v241 = int32(8)
	base.Simd_p_v128_store(m, v186, v241, v240, v240__h)
	v244 = int32(0)
	base.Simd_p_v128_store(m, v49+int32(344), v244, v240, v240__h)
	base.Simd_p_v128_store(m, v180, v244, v240, v240__h)
	v250 = int32(16)
	base.Simd_p_v128_store(m, v180, v250, v240, v240__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 16, 2))) = uint16(v244)
	base.Simd_p_v128_store(m, v182, v244, v240, v240__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 544, 4))) = int32(16943504)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 512, 4))) = int32(16943760)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 480, 4))) = int32(16943692)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 456, 4))) = int32(16943616)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 464, 8))) = v238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 416, 4))) = v244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 400, 4))) = v244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 384, 4))) = v244
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 368, 8))) = v238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 304, 4))) = v244
	v277 = int32(61)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 460, 4))) = v277
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 484, 4))) = v277
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 504, 1))) = uint8(v244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 516, 4))) = v277
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 536, 1))) = uint8(v244)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 560, 8))) = v238
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 472, 2))) = uint16(v244)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 548, 1))) = uint8(v244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 552, 4))) = v244
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8))) = v238
	base.Simd_p_v128_store(m, v170, v241, v240, v240__h)
	base.Simd_p_v128_store(m, v49+int32(48), v244, v240, v240__h)
	base.Simd_p_v128_store(m, v164, v244, v240, v240__h)
	base.Simd_p_v128_store(m, v164, v250, v240, v240__h)
	base.Simd_p_v128_store(m, v166, v244, v240, v240__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 16, 2))) = uint16(v244)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 168, 8))) = v238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 120, 4))) = v244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 104, 4))) = v244
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 88, 4))) = v244
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 72, 8))) = v238
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = v244
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 176, 2))) = uint16(v244)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 264, 8))) = v238
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 240, 1))) = uint8(v244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 220, 4))) = v277
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 208, 1))) = uint8(v244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 188, 4))) = v277
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 164, 4))) = v277
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 252, 1))) = uint8(v244)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 256, 4))) = v244
	v344 = l1 + v198
	goto L21
L17:
	;
	if base.F64_gt(v530, float64(1)) == int32(0) {
		v555 = v533
		v563 = v518
		v572 = v145
		v573 = v152
		goto L9
	} else {
		goto L60
	}
L18:
	;
	v514 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_sub(v514, v447), v205) != 0 {
		goto L44
	} else {
		goto L45
	}
L19:
	;
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500+v199+int32(88))), 0, 8))) = base.F64_mul(v197, v460)
	v506 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8)))
	v510 = v506
	v511 = base.F64_div(float64(1.7976931348623153e+308), v506)
	v512 = base.F64_mul(v197, v506)
	goto L18
L20:
	;
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4)))
	v493 = base.F64_mul(v197, v448)
	v494 = float64(1.7976931348623153e+308)
	v496 = base.F64_div(v494, v448)
	if base.F64_gt(v496, v197) != 0 {
		goto L41
	} else {
		goto L42
	}
L21:
	;
	v345 = int32(0)
	v347 = l4 & base.B2i32(v198 == v345)
	if v347 == v345 {
		goto L27
	} else {
		goto L28
	}
L23:
	;
	v470 = int32(m.ExcTag)
	v471 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v49
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475+int32(10272))), 28, 4)))
	if v478 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L24:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 0, 4)))
	v446 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 440, 8)))
	v447 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 352, 8)))
	v448 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 328, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 8))) = v448
	v452 = v192 & (v446 ^ int64(-1))
	if v198+(l1-l2) == int32(0) {
		goto L20
	} else {
		goto L33
	}
L25:
	;
	v427 = int32(0)
	v428, v428__h = base.Simd_p_v128_load(m, v426, v427)
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 16, 4)))
	v430 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 264, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 8))) = v430
	base.Simd_p_fx766(m, v425, v154)
	v436 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425)), 288, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 24, 2))) = uint16(v436)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 16, 4))) = v429
	base.Simd_p_v128_store(m, v172, v427, v428, v428__h)
	goto L24
L26:
	;
	base.MemoryCopy(m, v49+int32(304), v236, int32(152))
	v396 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+int32(162))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 6, 8))) = v396
	v400 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+int32(156))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 8))) = v400
	v404 = int32(0)
	base.Simd_p_fx767(m, v350, v176)
	v410 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+int32(193))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 13, 8))) = v410
	v414 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+int32(225))), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 13, 8))) = v414
	base.Simd_p_fx768(m, v350, v174)
	v425 = v236
	v426 = v350 + int32(244)
	goto L25
L27:
	;
	v350 = v199 + v235
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350+int32(288))), 0, 1))))
	if v353 != int32(1) {
		goto L26
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_(m, l0, v237, v192, v235, v344, int32(1), v197, v49+int32(304), v49+int32(8))
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L23
	} else {
		goto L31
	}
L30:
	;
	goto L29
L31:
	;
	if v347 == int32(0) {
		goto L24
	} else {
		goto L32
	}
L32:
	;
	v369 = v49 + int32(8)
	base.MemoryCopy(m, v49+int32(304), v369, int32(152))
	v372 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 6, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 6, 8))) = v372
	v374 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 8))) = v374
	v376 = int32(0)
	base.Simd_p_fx0(m, v160, v176)
	v380 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 13, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 13, 8))) = v380
	base.Simd_p_fx0(m, v158, v174)
	v386 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 13, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 13, 8))) = v386
	v425 = v369
	v426 = v49 + int32(252)
	goto L25
L33:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 2212, 4)))
	if base.Ui32(v457) < base.Ui32(int32(2)) {
		goto L20
	} else {
		goto L34
	}
L34:
	;
	v460 = F__ZL28table_after_join_selectivityP4JOINjP13st_join_tableyPd(m, l0, v344, v237, v452, v49)
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L23
	} else {
		goto L35
	}
L35:
	;
	goto L19
L36:
	;
	{
		m.ExcTag = uint32(v470)
		m.ExcVals[0] = uint64(v471)
		m.ExcPending = 1
	}
	goto L40
L37:
	;
	goto L36
L38:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 36, 4)))
	if v481 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 36, 4))) = v481 - int32(1)
	goto L37
L40:
	;
	return
L41:
	;
	v498 = v493
	goto L43
L42:
	;
	v498 = v494
	goto L43
L43:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489+v199+int32(88))), 0, 8))) = v498
	v510 = v448
	v511 = v496
	v512 = v493
	goto L18
L44:
	;
	v518 = base.F64_add(v205, v447)
	goto L46
L45:
	;
	v518 = v514
	goto L46
L46:
	;
	v519 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	if base.F64_lt(v519, v511) != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v523 = base.F64_mul(v510, v519)
	goto L49
L48:
	;
	v523 = float64(1.7976931348623153e+308)
	goto L49
L49:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v523
	if base.F64_lt(v202, v511) != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v528 = base.F64_mul(v202, v510)
	goto L52
L51:
	;
	v528 = float64(1.7976931348623153e+308)
	goto L52
L52:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 668, 4)))
	if v529 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v530 = v528
	goto L55
L54:
	;
	v530 = v202
	goto L55
L55:
	;
	if base.F64_lt(v197, v511) != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v533 = v512
	goto L58
L57:
	;
	v533 = float64(1.7976931348623153e+308)
	goto L58
L58:
	;
	v537 = v198 + int32(1)
	if base.Ui32(l1+v537) <= base.Ui32(l2) {
		v192 = v452
		v197 = v533
		v198 = v537
		v199 = v199 + int32(296)
		v202 = v530
		v205 = v518
		goto L16
	} else {
		goto L59
	}
L59:
	;
	goto L17
L60:
	;
	v544 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = base.F64_div(v544, v530)
	v555 = v533
	v563 = v518
	v572 = v145
	v573 = v152
	goto L9
L61:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 8))) = v555
	goto L63
L62:
	;
	goto L63
L63:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v599+int32(10272))), 28, 4)))
	if v602 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	m.G0 = v49 + int32(608)
	return
L65:
	;
	goto L64
L66:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 36, 4)))
	if v605 == int32(0) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 36, 4))) = v605 - int32(1)
	goto L65
}
