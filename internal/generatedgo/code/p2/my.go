package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_aes_ctx_size(m *base.Module, l0 int32) int32 {
	return int32(1040)
}
func F_my_aes_get_size(m *base.Module, l0 int32, l1 int32) int32 {
	var v9 int32
	_ = v9
	if l0 == int32(2) {
		v9 = l1
	} else {
		v9 = l1&int32(-16) + int32(16)
	}
	return v9
}
func F_my_case_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	if l2 != 0 {
		base.MemoryCopy(m, l3, l1, l2)
	} else {
	}
	return l2
}
func F_my_coll_init_8bit_bin(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = int32(255)
	return int32(0)
}
func F_my_convert_fix(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	v10 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(16)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 104, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v10
	if l6 == v10 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v147
	m.G0 = v19 + int32(16)
	return v142 - l1
L2:
	;
	v142 = l1
	v147 = l4
	goto L1
L3:
	;
	goto L4
L4:
	;
	v31 = l1 + l2
	v32 = l4 + l5
	v37 = l4
	v38 = l1
	v39 = l6
	goto L5
L5:
	;
	v51 = m.T0[v24].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, v19+int32(12), v37, v32)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v142 = v134
	v147 = v83
	goto L1
L7:
	;
	v84 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v82, v38, v31)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L8
	} else {
		goto L29
	}
L8:
	;
	return int32(0)
L9:
	;
	if int32(0) < v51 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	v82 = v57
	v83 = v51 + v37
	goto L7
L11:
	;
	goto L12
L12:
	;
	if v51 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v77 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v77
	v82 = v77
	v83 = v37 + int32(1)
	goto L7
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 4))) = v37
	goto L13
L15:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 4)))
	if v61 == int32(0) {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if base.Ui32(int32(-100)) <= base.Ui32(v51) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L13
L19:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4)))
	if v66 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	goto L21
L21:
	;
	if base.Ui32(v32) <= base.Ui32(v37) {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v37
	goto L24
L23:
	;
	goto L24
L24:
	;
	v70 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v70
	v82 = v70
	v83 = v37 - v51
	goto L7
L25:
	;
	v142 = v38
	v147 = v37
	goto L1
L26:
	;
	goto L27
L27:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 4, 4)))
	if v75 != 0 {
		goto L13
	} else {
		goto L28
	}
L28:
	;
	goto L14
L29:
	;
	if v84 <= int32(0) {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v90 = v84
	goto L33
L31:
	;
	v120 = v84
	goto L32
L32:
	;
	v134 = v120 + v38
	v136 = v39 - int32(1)
	if v136 != 0 {
		v37 = v83
		v38 = v134
		v39 = v136
		goto L5
	} else {
		goto L46
	}
L33:
	;
	if v90 != 0 {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v120 = v114
	goto L32
L35:
	;
	v142 = v38
	v147 = v37
	goto L1
L36:
	;
	goto L37
L37:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4)))
	if v104 == int32(63) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v142 = v38
	v147 = v37
	goto L1
L39:
	;
	goto L40
L40:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4)))
	if v107 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l8)), 0, 4))) = v37
	goto L43
L42:
	;
	goto L43
L43:
	;
	v111 = int32(63)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 12, 4))) = v111
	v114 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v111, v38, v31)
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L8
	} else {
		goto L44
	}
L44:
	;
	if v114 <= int32(0) {
		v90 = v114
		goto L33
	} else {
		goto L45
	}
L45:
	;
	goto L34
L46:
	;
	goto L6
}
func F_my_end(m *base.Module, l0 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h uint64
	_, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v61, v61__h uint64
	_, _ = v61, v61__h
	var v65, v65__h uint64
	_, _ = v65, v65__h
	var v66, v66__h uint64
	_, _ = v66, v66__h
	var v69, v69__h uint64
	_, _ = v69, v69__h
	var v74, v74__h uint64
	_, _ = v74, v74__h
	var v76 int32
	_ = v76
	var v77, v77__h uint64
	_, _ = v77, v77__h
	var v79, v79__h uint64
	_, _ = v79, v79__h
	var v80, v80__h uint64
	_, _ = v80, v80__h
	var v83 int32
	_ = v83
	var v87, v87__h uint64
	_, _ = v87, v87__h
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v222 int32
	_ = v222
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v254 int64
	_ = v254
	var v272 int64
	_ = v272
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v283 int32
	_ = v283
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v296 int64
	_ = v296
	var v302 int32
	_ = v302
	var v303 int64
	_ = v303
	var v304 int64
	_ = v304
	var v305 int64
	_ = v305
	var v314 int64
	_ = v314
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v332 int64
	_ = v332
	var v337, v337__h uint64
	_, _ = v337, v337__h
	var v338 int32
	_ = v338
	var v343, v343__h uint64
	_, _ = v343, v343__h
	var v346 int64
	_ = v346
	var v347 int64
	_ = v347
	var v349 int64
	_ = v349
	var v350 int64
	_ = v350
	var v351 int64
	_ = v351
	var v354 float64
	_ = v354
	var v357 int64
	_ = v357
	var v360 int64
	_ = v360
	var v362 int64
	_ = v362
	var v369 int32
	_ = v369
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v402 int32
	_ = v402
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v414 int32
	_ = v414
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v424 int32
	_ = v424
	var v425 int64
	_ = v425
	var v426 int64
	_ = v426
	var v433 int64
	_ = v433
	var v436 int64
	_ = v436
	var v437 int64
	_ = v437
	var v441 int64
	_ = v441
	var v443 int64
	_ = v443
	var v447 int64
	_ = v447
	var v450 int32
	_ = v450
	var v466 int32
	_ = v466
	var v473 int32
	_ = v473
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v492 int32
	_ = v492
	var v499 int32
	_ = v499
	var v506 int32
	_ = v506
	var v513 int32
	_ = v513
	var v520 int32
	_ = v520
	var v527 int32
	_ = v527
	var v534 int32
	_ = v534
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v550 int32
	_ = v550
	var v557 int32
	_ = v557
	var v564 int32
	_ = v564
	var v571 int32
	_ = v571
	var v578 int32
	_ = v578
	var v585 int32
	_ = v585
	var v592 int32
	_ = v592
	var v599 int32
	_ = v599
	var v603 int32
	_ = v603
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v613 int32
	_ = v613
	var v617 int32
	_ = v617
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v628 int32
	_ = v628
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v642 int32
	_ = v642
	var v646 int32
	_ = v646
	var v655 int32
	_ = v655
	v2 = int32(0)
	v5, v5__h = 0x0, 0x0
	v15 = m.G0
	v17 = v15 - int32(592)
	m.G0 = v17
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18968580, 0, 1))))
	if v20 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l0&int32(1) == int32(0) {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	m.G0 = v17 + int32(592)
	return
L4:
	;
	F_free_charsets(m)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L25
	} else {
		goto L28
	}
L5:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129040, 0, 4)))
	if v26 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129044, 0, 4)))
	if base.Ui32(int32(5)) <= base.Ui32(v26) {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	v145 = v2
	v147 = v2
	goto L8
L8:
	;
	if v145|v147 == int32(0) {
		goto L4
	} else {
		goto L24
	}
L9:
	;
	v31 = int32(4)
	v34 = v26 & int32(3)
	if v34 != 0 {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v100 = v2
	v102 = v2
	v106 = v2
	goto L11
L11:
	;
	v114 = v106<<(uint(int32(3))%32) + v28 + int32(4)
	v116 = v26 - v106
	v120 = v100
	v122 = v102
	goto L18
L12:
	;
	v36 = v34
	goto L14
L13:
	;
	v36 = v31
	goto L14
L14:
	;
	v37 = v26 - v36
	v39 = v28 + v31
	v41 = v37
	v42, v42__h = v5, v5__h
	v44, v44__h = v5, v5__h
	goto L15
L15:
	;
	v66, v66__h = 0xfffffffefffffffe, 0xfffffffefffffffe
	v69, v69__h, v74, v74__h = base.Simd_p_fx351(m, v39, v42, v42__h, 0xfffffffbfffffffb, 0xfffffffbfffffffb, v44, v44__h, 0x0, 0x0, v66, v66__h)
	v76 = v41 - int32(4)
	if v76 != 0 {
		v39 = v39 + int32(32)
		v41 = v76
		v42, v42__h = v74, v74__h
		v44, v44__h = v69, v69__h
		goto L15
	} else {
		goto L17
	}
L16:
	;
	v77, v77__h = 0xf0e0d0c0b0a0908, 0x302010003020100
	v79, v79__h = base.Simd_p_fx352(m, v69, v69__h, v74, v74__h, v77, v77__h)
	v80, v80__h = 0x302010007060504, 0x302010003020100
	v83 = int32(0)
	v87, v87__h = base.Simd_p_fx353(m, v74, v74__h, v77, v77__h)
	__sv1, __sv1__h = base.Simd_p_fx353(m, v87, v87__h, v80, v80__h)
	v100 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, v83)
	__sv2, __sv2__h = base.Simd_p_fx352(m, v79, v79__h, v74, v74__h, v80, v80__h)
	v102 = base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, v83)
	v106 = v37
	goto L11
L17:
	;
	goto L16
L18:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	switch v127 {
	case 0:
		v132 = v120
		v133 = v122
		goto L20
	default:
		goto L21
	case 3, 4:
		goto L22
	}
L19:
	;
	v145 = v132
	v147 = v133
	goto L8
L20:
	;
	v137 = v116 - int32(1)
	if v137 != 0 {
		v114 = v114 + int32(8)
		v116 = v137
		v120 = v132
		v122 = v133
		goto L18
	} else {
		goto L23
	}
L21:
	;
	v132 = v120
	v133 = v122 + int32(1)
	goto L20
L22:
	;
	v132 = v120 + int32(1)
	v133 = v122
	goto L20
L23:
	;
	goto L19
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 64, 4))) = v147
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 68, 4))) = v145
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18493976, 0, 4)))
	v164 = F_my_snprintf(m, v17+int32(80), int32(512), v161, v17-int32(-64))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	return
L26:
	;
	F_my_message_stderr(m, int32(19), v17+int32(80), int32(4))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	goto L4
L28:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18493876, 0, 4)))
	if v189 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v191 = v189
	goto L32
L30:
	;
	goto L31
L31:
	;
	v222 = int32(18493876)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18493872, 0, 4))) = v222
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18493876, 0, 4))) = int32(0)
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895520, 0, 4)))
	if v228 != 0 {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4)))
	F_my_free(m, v191)
	mBase = m.M
	v206 = m.ExcPending
	if v206 != 0 {
		goto L25
	} else {
		goto L34
	}
L33:
	;
	goto L31
L34:
	;
	if v204 != 0 {
		v191 = v204
		goto L32
	} else {
		goto L35
	}
L35:
	;
	goto L33
L36:
	;
	v230 = v228
	goto L39
L37:
	;
	goto L38
L38:
	;
	v272 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18895524, 0, 4))))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521896, 0, 4)))
	m.T0[v276].(func(*base.Module, int64, int32))(m, int64(0)-v272, int32(0))
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L25
	} else {
		goto L46
	}
L39:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 4)))
	if v230 == int32(0) {
		goto L42
	} else {
		goto L43
	}
L40:
	;
	goto L38
L41:
	;
	if v243 != 0 {
		v230 = v243
		goto L39
	} else {
		goto L45
	}
L42:
	;
	F_dlfree(m, v230)
	mBase = m.M
	goto L41
L43:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v247 == int32(0) {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	v251 = F_malloc_usable_size(m, v230)
	mBase = m.M
	v254 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v251))
	goto L42
L45:
	;
	goto L40
L46:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18919072, 0, 8))) = int64(0)
	v283 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895524, 0, 4))) = v283
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895520, 0, 4))) = v283
	if l0&int32(2) != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v291 = v17 + int32(80)
	v292 = m.G0
	v293 = int32(16)
	v294 = v292 - v293
	m.G0 = v294
	v296 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 8, 8))) = v296
	v302 = F___wasi_clock_time_get(m, int32(1), v296, v294+int32(8))
	mBase = m.M
	v303 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 8, 8)))
	v304 = int64(1000000000)
	v305 = base.I64_div_u_s(v303, v304)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 8))) = v305
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 16, 8))) = v305
	v314 = (v303 - v305*v304) * int64(1000)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(88))), 0, 8))) = v314
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(104))), 0, 8))) = v314
	m.G0 = v294 + v293
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v293)), 0, 4))) = v324
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 120, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(20))), 0, 4))) = v328
	v332 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 128, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(24))), 0, 8))) = v332
	v338 = int32(0)
	base.Simd_p_fx354(m, v17)
	v346 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 80, 8)))
	v347 = int64(100)
	v349 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 88, 8)))
	v350 = int64(10000)
	v351 = base.I64_div_s(v349, v350)
	v354 = float64(100)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8))) = base.F64_div(base.F64_convert_i64_s(v346*v347+v351), v354)
	v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 96, 8)))
	v360 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 104, 8)))
	v362 = base.I64_div_s(v360, v350)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 8))) = base.F64_div(base.F64_convert_i64_s(v357*v347+v362), v354)
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
	v371 = F_fprintf(m, v369, int32(8938277), v17)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L25
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	v377 = int32(0)
	v379 = m.G1
	v381 = v379 + int32(368)
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4))) = v377
	if v382 == v377 {
		goto L52
	} else {
		goto L53
	}
L50:
	;
	goto L49
L51:
	;
	v412 = m.G0
	v414 = v412 - int32(32)
	m.G0 = v414
	v419 = m.G0
	v420 = int32(16)
	v421 = v419 - v420
	m.G0 = v421
	v424 = F___clock_gettime(m, int32(0), v421)
	mBase = m.M
	v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 0, 8)))
	v426 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v421)), 8, 4))))
	m.G0 = v421 + v420
	v433 = base.I64_div_u_s(v426, int64(1000))
	goto L58
L52:
	;
	goto L51
L53:
	;
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 144, 1))))
	if v387 == int32(0) {
		goto L52
	} else {
		goto L54
	}
L54:
	;
	v392 = F_pthread_mutex_destroy(m, v382+int32(56))
	mBase = m.M
	v395 = F_pthread_cond_destroy(m, v382+int32(4))
	mBase = m.M
	v397 = F___pthread_mutex_lock(m, int32(18968800))
	mBase = m.M
	v398 = int32(18968600)
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968600, 0, 4)))
	v402 = v400 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968600, 0, 4))) = v402
	if v402 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v407 = F_pthread_cond_signal(m, int32(18968856))
	mBase = m.M
	goto L57
L56:
	;
	goto L57
L57:
	;
	v409 = F___pthread_mutex_unlock(m, int32(18968800))
	mBase = m.M
	F___wrap_free(m, v382)
	mBase = m.M
	goto L52
L58:
	;
	v436 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18521892, 0, 4))))
	v437 = int64(1000000000)
	v441 = v436*v437 + (v425*int64(1000000)+v433)*int64(1000)
	v443 = base.I64_div_u_s(v441, v437)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 16, 8))) = v443
	v447 = v441 - v443*v437
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 24, 4))) = uint32(v447)
	v450 = F___pthread_mutex_lock(m, int32(18968800))
	mBase = m.M
	goto L61
L59:
	;
	v655 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18968908, 0, 1))) = uint8(v655)
	m.G0 = v414 + int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18968580, 0, 1))) = uint8(v655)
	goto L3
L60:
	;
	v539 = F___pthread_mutex_unlock(m, int32(18968800))
	mBase = m.M
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968604, 0, 4)))
	goto L98
L61:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968600, 0, 4)))
	if v466 == int32(0) {
		goto L60
	} else {
		goto L63
	}
L62:
	;
	v480 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968600, 0, 4)))
	if v480 != 0 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	v473 = F___pthread_cond_timedwait(m, int32(18968856), int32(18968800), v414+int32(16))
	mBase = m.M
	if base.B2i32(v473 != int32(218))&base.B2i32(v473 != int32(73)) != 0 {
		goto L61
	} else {
		goto L64
	}
L64:
	;
	goto L62
L65:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4))) = v480
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
	v485 = F_fprintf(m, v483, int32(8933339), v414)
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L25
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v488 = F___pthread_mutex_unlock(m, int32(18968800))
	mBase = m.M
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968604, 0, 4)))
	goto L70
L68:
	;
	goto L67
L69:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968632, 0, 4)))
	goto L74
L70:
	;
	goto L72
L72:
	;
	goto L69
L73:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968660, 0, 4)))
	goto L78
L74:
	;
	goto L76
L76:
	;
	goto L73
L77:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968688, 0, 4)))
	goto L82
L78:
	;
	goto L80
L80:
	;
	goto L77
L81:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968716, 0, 4)))
	goto L86
L82:
	;
	goto L84
L84:
	;
	goto L81
L85:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968744, 0, 4)))
	goto L90
L86:
	;
	goto L88
L88:
	;
	goto L85
L89:
	;
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968772, 0, 4)))
	goto L94
L90:
	;
	goto L92
L92:
	;
	goto L89
L93:
	;
	goto L59
L94:
	;
	goto L96
L96:
	;
	goto L93
L97:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968632, 0, 4)))
	goto L102
L98:
	;
	goto L100
L100:
	;
	goto L97
L101:
	;
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968660, 0, 4)))
	goto L106
L102:
	;
	goto L104
L104:
	;
	goto L101
L105:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968688, 0, 4)))
	goto L110
L106:
	;
	goto L108
L108:
	;
	goto L105
L109:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968716, 0, 4)))
	goto L114
L110:
	;
	goto L112
L112:
	;
	goto L109
L113:
	;
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968744, 0, 4)))
	goto L118
L114:
	;
	goto L116
L116:
	;
	goto L113
L117:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968772, 0, 4)))
	goto L122
L118:
	;
	goto L120
L120:
	;
	goto L117
L121:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968800, 0, 4)))
	goto L126
L122:
	;
	goto L124
L124:
	;
	goto L121
L125:
	;
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968828, 0, 4)))
	goto L130
L126:
	;
	goto L128
L128:
	;
	goto L125
L129:
	;
	v603 = int32(18968856)
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968856, 0, 4)))
	if v606 == int32(0) {
		goto L134
	} else {
		goto L135
	}
L130:
	;
	goto L132
L132:
	;
	goto L129
L133:
	;
	goto L59
L134:
	;
	goto L133
L135:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968856, 12, 4)))
	if v609 == int32(0) {
		goto L134
	} else {
		goto L136
	}
L136:
	;
	v613 = int32(18968868)
	goto L137
L137:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968868, 0, 4)))
	v621 = base.AtomicRmwCmpxchg32(m, v613, int32(0), v617, v617|int32(-2147483648))
	if v617 != v621 {
		goto L137
	} else {
		goto L139
	}
L138:
	;
	v624 = int32(18968864)
	goto L140
L139:
	;
	goto L138
L140:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968864, 0, 4)))
	v632 = base.AtomicRmwCmpxchg32(m, v624, int32(0), v628, v628+int32(1))
	if v628 != v632 {
		goto L140
	} else {
		goto L142
	}
L141:
	;
	v634 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v624, v634)
	mBase = m.M
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968868, 0, 4)))
	if v636&v634 == int32(0) {
		goto L134
	} else {
		goto L143
	}
L142:
	;
	goto L141
L143:
	;
	v642 = v636
	goto L144
L144:
	;
	F___wait(m, v613, int32(0), v642)
	mBase = m.M
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18968868, 0, 4)))
	if v646&int32(2147483647) != 0 {
		v642 = v646
		goto L144
	} else {
		goto L146
	}
L145:
	;
	goto L134
L146:
	;
	goto L145
}
func F_my_filename(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	v5 = int32(8749734)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129040, 0, 4)))
	if base.Ui32(v7) <= base.Ui32(l0) {
		v22 = v5
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129044, 0, 4)))
		v13 = v10 + l0<<(uint(int32(3))%32)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		if v14 == int32(0) {
			v22 = v5
		} else {
			if int32(0) <= l0 {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4)))
				if v19 != 0 {
					v22 = v14
				} else {
					v22 = int32(8793401)
				}
			} else {
				v22 = int32(8793401)
			}
		}
	}
	return v22
}
func F_my_interval_timer(m *base.Module) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v31 int64
	_ = v31
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	v4 = m.G0
	v5 = int32(16)
	v6 = v4 - v5
	m.G0 = v6
	v12 = m.G0
	v14 = v12 - v5
	m.G0 = v14
	v19 = F___wasi_clock_time_get(m, int32(1), int64(1), v14+int32(8))
	mBase = m.M
	if v19 != 0 {
		v20 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4))) = v19
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = int32(0)
		v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8)))
		v26 = int64(1000000000)
		v27 = base.I64_div_u_s(v25, v26)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8))) = v27
		v31 = v25 - v27*v26
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = uint32(v31)
	}
	m.G0 = v14 + int32(16)
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8)))
	v41 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))))
	m.G0 = v6 + int32(16)
	return v41 + v40*int64(1000000000)
}
func F_my_l10tostr_mb2_or_mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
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
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	v6 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(80)
	m.G0 = v12
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 65, 1))) = uint8(v6)
	v20 = base.B2i32(v6 <= l3&l4)
	if v6 <= l3&l4 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = l4
	goto L3
L2:
	;
	v21 = v6 - l4
	goto L3
L3:
	;
	v22 = int32(10)
	v23 = base.I32_div_u_s(v21, v22)
	v28 = v23*int32(246) + v21 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 1))) = uint8(v28)
	v31 = v12 - int32(-64)
	if base.Ui32(v22) <= base.Ui32(v21) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v37 = v31
	v38 = v23
	goto L7
L5:
	;
	v58 = v31
	goto L6
L6:
	;
	if v20 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v44 = v37 - int32(1)
	v46 = base.I32_div_u_s(v38, int32(10))
	v51 = v46*int32(246) + v38 + int32(48)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(v51)
	if base.Ui32(int32(9)) < base.Ui32(v38) {
		v37 = v44
		v38 = v46
		goto L7
	} else {
		goto L9
	}
L8:
	;
	v58 = v44
	goto L6
L9:
	;
	goto L8
L10:
	;
	v67 = v58 - int32(1)
	v68 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))) = uint8(v68)
	v70 = v67
	goto L12
L11:
	;
	v70 = v58
	goto L12
L12:
	;
	if l2 == int32(0) {
		v102 = l1
		goto L13
	} else {
		goto L14
	}
L13:
	;
	m.G0 = v12 + int32(80)
	return v102 - l1
L14:
	;
	v73 = l2 + l1
	v77 = v70
	v78 = l1
	goto L15
L15:
	;
	v83 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 1))))
	if v83 == int32(0) {
		v102 = v78
		goto L13
	} else {
		goto L17
	}
L16:
	;
	v102 = v96
	goto L13
L17:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 24, 4)))
	v88 = m.T0[v87].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v83, v78, v73)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return int32(0)
L19:
	;
	if v88 <= int32(0) {
		v102 = v78
		goto L13
	} else {
		goto L20
	}
L20:
	;
	v96 = v78 + v88
	if base.Ui32(v96) < base.Ui32(v73) {
		v77 = v77 + int32(1)
		v78 = v96
		goto L15
	} else {
		goto L21
	}
L21:
	;
	goto L16
}
func F_my_like_range_czech(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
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
	var v53 int32
	_ = v53
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v80 int32
	_ = v80
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v120, v120__h uint64
	_, _ = v120, v120__h
	var v121 int32
	_ = v121
	var v123, v123__h uint64
	_, _ = v123, v123__h
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v223 int32
	_ = v223
	var v231 int32
	_ = v231
	var v239 int32
	_ = v239
	var v247 int32
	_ = v247
	var v255 int32
	_ = v255
	var v263 int32
	_ = v263
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	v16 = l6 + l7
	if l2 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v88&int32(16) != 0 {
		goto L25
	} else {
		goto L26
	}
L2:
	;
	v74 = l7
	v80 = l8
	goto L1
L3:
	;
	goto L4
L4:
	;
	if l6 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v74 = l7
	v80 = l8
	goto L1
L6:
	;
	goto L7
L7:
	;
	v21 = l1 + l2
	v22 = int32(255)
	v29 = l1
	v30 = l7
	v36 = l8
	goto L8
L8:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))))
	if v43 == l4&v22 {
		v74 = v30
		v80 = v36
		goto L1
	} else {
		goto L10
	}
L9:
	;
	v74 = v66
	v80 = v67
	goto L1
L10:
	;
	if v43 == l5&v22 {
		v74 = v30
		v80 = v36
		goto L1
	} else {
		goto L11
	}
L11:
	;
	v47 = v29 + int32(1)
	if v47 != v21 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v49 = v47
	goto L14
L13:
	;
	v49 = v29
	goto L14
L14:
	;
	if l3&v22 == v43 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v51 = v49
	goto L17
L16:
	;
	v51 = v29
	goto L17
L17:
	;
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 1))))
	v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 14062248, 1))))
	if v53 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	if base.Ui32(v53) < base.Ui32(int32(3)) {
		v74 = v30
		v80 = v36
		goto L1
	} else {
		goto L21
	}
L19:
	;
	v66 = v30
	v67 = v36
	goto L20
L20:
	;
	v69 = v51 + int32(1)
	if v69 == v21 {
		v74 = v66
		v80 = v67
		goto L1
	} else {
		goto L23
	}
L21:
	;
	if v52&int32(223) == int32(67) {
		v74 = v30
		v80 = v36
		goto L1
	} else {
		goto L22
	}
L22:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v52)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))) = uint8(v52)
	v62 = int32(1)
	v66 = v30 + v62
	v67 = v36 + v62
	goto L20
L23:
	;
	if v66 != v16 {
		v29 = v69
		v30 = v66
		v36 = v67
		goto L8
	} else {
		goto L24
	}
L24:
	;
	goto L9
L25:
	;
	v91 = v74 - l7
	goto L27
L26:
	;
	v91 = l6
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l9)), 0, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l10)), 0, 4))) = l6
	if v74 == v16 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return int32(0)
L29:
	;
	v95 = v16 - v74
	if base.Ui32(v95) < base.Ui32(int32(16)) {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v150 = (v16 - v144) & int32(7)
	if v150 == int32(0) {
		goto L39
	} else {
		goto L40
	}
L31:
	;
	v134 = v80
	v144 = v74
	goto L30
L32:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v74-v80) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v102 = v95 & int32(-16)
	v107 = v74
	v110 = v102
	v113 = v80
	goto L34
L34:
	;
	v120, v120__h = 0x2020202020202020, 0x2020202020202020
	v121 = int32(0)
	base.Simd_p_v128_store(m, v107, v121, v120, v120__h)
	v123, v123__h = 0x3939393939393939, 0x3939393939393939
	base.Simd_p_v128_store(m, v113, v121, v123, v123__h)
	v126 = int32(16)
	v131 = v110 - v126
	if v131 != 0 {
		v107 = v107 + v126
		v110 = v131
		v113 = v113 + v126
		goto L34
	} else {
		goto L36
	}
L35:
	;
	if v95 == v102 {
		goto L28
	} else {
		goto L37
	}
L36:
	;
	goto L35
L37:
	;
	v134 = v80 + v102
	v144 = v74 + v102
	goto L30
L38:
	;
	if base.Ui32(int32(-8)) < base.Ui32(v144-v16) {
		goto L28
	} else {
		goto L45
	}
L39:
	;
	v179 = v134
	v180 = v144
	goto L38
L40:
	;
	goto L41
L41:
	;
	v154 = v134
	v155 = v144
	v161 = v150
	goto L42
L42:
	;
	v168 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))) = uint8(v168)
	v170 = int32(57)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))) = uint8(v170)
	v172 = int32(1)
	v173 = v154 + v172
	v175 = v155 + v172
	v177 = v161 - v172
	if v177 != 0 {
		v154 = v173
		v155 = v175
		v161 = v177
		goto L42
	} else {
		goto L44
	}
L43:
	;
	v179 = v173
	v180 = v175
	goto L38
L44:
	;
	goto L43
L45:
	;
	v197 = v179
	v198 = v180
	goto L46
L46:
	;
	v211 = int32(32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 1))) = uint8(v211)
	v213 = int32(57)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 1))) = uint8(v213)
	v215 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v215)), 0, 1))) = uint8(v211)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v215)), 0, 1))) = uint8(v213)
	v223 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v223)), 0, 1))) = uint8(v211)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v223)), 0, 1))) = uint8(v213)
	v231 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v231)), 0, 1))) = uint8(v211)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v231)), 0, 1))) = uint8(v213)
	v239 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v239)), 0, 1))) = uint8(v211)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v239)), 0, 1))) = uint8(v213)
	v247 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v247)), 0, 1))) = uint8(v211)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v247)), 0, 1))) = uint8(v213)
	v255 = int32(6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v255)), 0, 1))) = uint8(v211)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v255)), 0, 1))) = uint8(v213)
	v263 = int32(7)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198+v263)), 0, 1))) = uint8(v211)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v263)), 0, 1))) = uint8(v213)
	v271 = int32(8)
	v274 = v198 + v271
	if v274 != v16 {
		v197 = v197 + v271
		v198 = v274
		goto L46
	} else {
		goto L48
	}
L47:
	;
	goto L28
L48:
	;
	goto L47
}
func F_my_make_scrambled_password_1(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if l2 == int32(0) {
		v59 = int32(305419889)
		v65 = int32(1345345333)
	} else {
		v22 = l1
		v24 = int32(1345345333)
		v26 = int32(305419889)
		v27 = int32(7)
		for {
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
			if v29 == int32(9) {
				v47 = v24
				v48 = v26
				v49 = v27
			} else {
				if v29 == int32(32) {
					v47 = v24
					v48 = v26
					v49 = v27
				} else {
					v38 = int32(8)
					v41 = (v27+v24&int32(63))*v29 + v24<<(uint(v38)%32) ^ v24
					v47 = v41
					v48 = v41 ^ v26<<(uint(v38)%32) + v26
					v49 = v29 + v27
				}
			}
			v51 = v22 + int32(1)
			if base.Ui32(v51) < base.Ui32(l1+l2) {
				v22 = v51
				v24 = v47
				v26 = v48
				v27 = v49
				continue
			} else {
				break
			}
			break
		}
		v53 = int32(2147483647)
		v59 = v48 & v53
		v65 = v47 & v53
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v65
	v70 = F_snprintf(m, l0, int32(17), int32(8419074), v11)
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		return
	} else {
		m.G0 = v11 + int32(16)
		return
	}
}
func F_my_message(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129060, 0, 4)))
	m.T0[v5].(func(*base.Module, int32, int32, int32))(m, l0, l1, l2)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		return
	}
}
func F_my_mkdir(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129036, 0, 4)))
	v14 = F_mkdir(m, l0)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		return int32(0)
	} else {
		if v14 == int32(0) {
			v43 = int32(0)
			m.G0 = v8 + int32(16)
			return v43
		} else {
			v20 = m.G1
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v22 = m.G1
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(368))), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4))) = v21
			v27 = int32(-1)
			if l1&int32(25) == int32(0) {
				v43 = v27
				m.G0 = v8 + int32(16)
				return v43
			} else {
				v32 = m.G1
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(368))), 0, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v36
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l0
				F_my_error(m, int32(21), int32(4), v8)
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					v43 = v27
					m.G0 = v8 + int32(16)
					return v43
				}
			}
		}
	}
}
func F_my_net_set_read_timeout(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v3 == l1 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = l1
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v6 == int32(0) {
			return
		} else {
			F_vio_timeout(m, v6, int32(0), l1)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F_my_net_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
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
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	v4 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v11 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v75
L2:
	;
	v75 = v4
	goto L1
L3:
	;
	goto L4
L4:
	;
	if base.Ui32(int32(16777215)) <= base.Ui32(l2) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v17 = l1
	v18 = l2
	goto L8
L6:
	;
	v49 = l1
	v50 = l2
	goto L7
L7:
	;
	v54 = int32(1)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v55 + v54
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v55)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 2))) = uint16(v50)
	v62 = int32(base.Ui32(v50) >> (uint(int32(16)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 1))) = uint8(v62)
	v67 = F__ZL14net_write_buffP6st_netPKhm(m, l0, v9+int32(12), int32(4))
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L10
	} else {
		goto L16
	}
L8:
	;
	v22 = int32(1)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v23 + v22
	v27 = int32(255)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 14, 1))) = uint8(v27)
	v29 = int32(65535)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 2))) = uint16(v29)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 15, 1))) = uint8(v23)
	v35 = F__ZL14net_write_buffP6st_netPKhm(m, l0, v9+int32(12), int32(4))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v49 = v43
	v50 = v45
	goto L7
L10:
	;
	return int32(0)
L11:
	;
	if v35 != 0 {
		v75 = v22
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v40 = F__ZL14net_write_buffP6st_netPKhm(m, l0, v17, int32(16777215))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	if v40 != 0 {
		v75 = v22
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v42 = int32(16777215)
	v43 = v17 + v42
	v45 = v18 - v42
	if base.Ui32(int32(16777214)) < base.Ui32(v45) {
		v17 = v43
		v18 = v45
		goto L8
	} else {
		goto L15
	}
L15:
	;
	goto L9
L16:
	;
	if v67 != 0 {
		v75 = v54
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v69 = F__ZL14net_write_buffP6st_netPKhm(m, l0, v49, v50)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L10
	} else {
		goto L18
	}
L18:
	;
	v75 = v69
	goto L1
}
func F_my_numchars_mb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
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
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	v4 = int32(0)
	if base.Ui32(l1) < base.Ui32(l2) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = l1
	v10 = v4
	goto L4
L2:
	;
	v29 = v4
	goto L3
L3:
	;
	return v29
L4:
	;
	v12 = int32(1)
	v13 = v10 + v12
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 88, 4)))
	v17 = m.T0[v16].(func(*base.Module, int32, int32, int32) int32)(m, l0, v8, l2)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v29 = v13
	goto L3
L6:
	;
	return int32(0)
L7:
	;
	if v17 <= int32(1) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v23 = v12
	goto L10
L9:
	;
	v23 = v17
	goto L10
L10:
	;
	v24 = v8 + v23
	if base.Ui32(v24) < base.Ui32(l2) {
		v8 = v24
		v10 = v13
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L5
}
func F_my_once_memdup(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F_my_once_alloc(m, l1, int32(16))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 == int32(0) {
		} else {
			if l1 == int32(0) {
			} else {
				base.MemoryCopy(m, v5, l0, l1)
			}
		}
		return v5
	}
}
func F_my_printv_error(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	v6 = m.G0
	v7 = int32(512)
	v8 = v6 - v7
	m.G0 = v8
	v11 = F_my_vsnprintf(m, v8, v7, l1, l3)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129060, 0, 4)))
		m.T0[v14].(func(*base.Module, int32, int32, int32))(m, l0, v8, l2)
		mBase = m.M
		v16 = m.ExcPending
		if v16 != 0 {
			return
		} else {
			m.G0 = v8 + int32(512)
			return
		}
	}
}
func F_my_readlink(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = F_readlink(m, l1, l0, int32(511))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v65
L2:
	;
	return int32(0)
L3:
	;
	if v12 < int32(0) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v18 = m.G1
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v20 = m.G1
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(368))), 0, 4)))
	goto L7
L5:
	;
	goto L6
L6:
	;
	v63 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v12)), 0, 1))) = uint8(v63)
	v65 = int32(0)
	goto L1
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v19
	if v19 == int32(28) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	goto L13
L9:
	;
	goto L10
L10:
	;
	v50 = int32(-1)
	if l2&int32(16) == int32(0) {
		v65 = v50
		goto L1
	} else {
		goto L18
	}
L11:
	;
	v65 = int32(1)
	goto L1
L12:
	;
	goto L11
L13:
	;
	v31 = l0
	v32 = l1
	v33 = int32(512)
	goto L14
L14:
	;
	v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))) = uint8(v35)
	if v35 == int32(0) {
		goto L12
	} else {
		goto L16
	}
L15:
	;
	goto L12
L16:
	;
	v39 = int32(1)
	v44 = v33 - v39
	if v44 != 0 {
		v31 = v31 + v39
		v32 = v32 + v39
		v33 = v44
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v55
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l1
	F_my_error(m, int32(24), int32(0), v9)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L2
	} else {
		goto L19
	}
L19:
	;
	v65 = v50
	goto L1
}
func F_my_realloc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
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
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v73 int64
	_ = v73
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	if l0 != 0 {
		v23 = l0 - int32(12)
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
		v26 = v24 & int32(-4)
		v27 = int32(16)
		v28 = l0 - v27
		v32 = (l1 + int32(7)) & int32(-8)
		v35 = F___wrap_realloc(m, v28, v32+v27)
		mBase = m.M
		v36 = m.ExcPending
		if v36 != 0 {
			return int32(0)
		} else {
			if v35 == int32(0) {
				if base.Ui32(v32) < base.Ui32(v26) {
					v105 = l0
					m.G0 = v12 + int32(16)
					return v105
				} else {
					v40 = m.G1
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
					v42 = m.G1
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(368))), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v41
					if l2&int32(128) != 0 {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
						if v49&int32(2) != 0 {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521896, 0, 4)))
							m.T0[v60].(func(*base.Module, int64, int32))(m, int64(-16)-base.I64_extend_i32_u(v49&int32(-4)), v49&int32(1))
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return int32(0)
							} else {
								if v28 == int32(0) {
								} else {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v66 == int32(0) {
									} else {
										v70 = F_malloc_usable_size(m, v28)
										mBase = m.M
										v73 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v70))
									}
								}
								F_dlfree(m, v28)
								mBase = m.M
								v76 = int32(0)
								if l2&int32(24) == v76 {
									v105 = v76
									m.G0 = v12 + int32(16)
									return v105
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v32
									F_my_error(m, int32(5), int32(4100), v12)
									mBase = m.M
									v85 = m.ExcPending
									if v85 != 0 {
										return int32(0)
									} else {
										v105 = v76
										m.G0 = v12 + int32(16)
										return v105
									}
								}
							}
						} else {
							if v28 == int32(0) {
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v66 == int32(0) {
								} else {
									v70 = F_malloc_usable_size(m, v28)
									mBase = m.M
									v73 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v70))
								}
							}
							F_dlfree(m, v28)
							mBase = m.M
							v76 = int32(0)
							if l2&int32(24) == v76 {
								v105 = v76
								m.G0 = v12 + int32(16)
								return v105
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v32
								F_my_error(m, int32(5), int32(4100), v12)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return int32(0)
								} else {
									v105 = v76
									m.G0 = v12 + int32(16)
									return v105
								}
							}
						}
					} else {
						v76 = int32(0)
						if l2&int32(24) == v76 {
							v105 = v76
							m.G0 = v12 + int32(16)
							return v105
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v32
							F_my_error(m, int32(5), int32(4100), v12)
							mBase = m.M
							v85 = m.ExcPending
							if v85 != 0 {
								return int32(0)
							} else {
								v105 = v76
								m.G0 = v12 + int32(16)
								return v105
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v24&int32(3) | v32
				if v24&int32(2) != 0 {
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521896, 0, 4)))
					m.T0[v100].(func(*base.Module, int64, int32))(m, base.I64_extend_i32_u(v32)-base.I64_extend_i32_u(v26), v24&int32(1))
					mBase = m.M
					v102 = m.ExcPending
					if v102 != 0 {
						return int32(0)
					} else {
						v105 = v35 + int32(16)
						m.G0 = v12 + int32(16)
						return v105
					}
				} else {
					v105 = v35 + int32(16)
					m.G0 = v12 + int32(16)
					return v105
				}
			}
		}
	} else {
		if l2&int32(64) == int32(0) {
			v23 = l0 - int32(12)
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
			v26 = v24 & int32(-4)
			v27 = int32(16)
			v28 = l0 - v27
			v32 = (l1 + int32(7)) & int32(-8)
			v35 = F___wrap_realloc(m, v28, v32+v27)
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				if v35 == int32(0) {
					if base.Ui32(v32) < base.Ui32(v26) {
						v105 = l0
						m.G0 = v12 + int32(16)
						return v105
					} else {
						v40 = m.G1
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
						v42 = m.G1
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(368))), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4))) = v41
						if l2&int32(128) != 0 {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
							if v49&int32(2) != 0 {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521896, 0, 4)))
								m.T0[v60].(func(*base.Module, int64, int32))(m, int64(-16)-base.I64_extend_i32_u(v49&int32(-4)), v49&int32(1))
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return int32(0)
								} else {
									if v28 == int32(0) {
									} else {
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v66 == int32(0) {
										} else {
											v70 = F_malloc_usable_size(m, v28)
											mBase = m.M
											v73 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v70))
										}
									}
									F_dlfree(m, v28)
									mBase = m.M
									v76 = int32(0)
									if l2&int32(24) == v76 {
										v105 = v76
										m.G0 = v12 + int32(16)
										return v105
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v32
										F_my_error(m, int32(5), int32(4100), v12)
										mBase = m.M
										v85 = m.ExcPending
										if v85 != 0 {
											return int32(0)
										} else {
											v105 = v76
											m.G0 = v12 + int32(16)
											return v105
										}
									}
								}
							} else {
								if v28 == int32(0) {
								} else {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v66 == int32(0) {
									} else {
										v70 = F_malloc_usable_size(m, v28)
										mBase = m.M
										v73 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v70))
									}
								}
								F_dlfree(m, v28)
								mBase = m.M
								v76 = int32(0)
								if l2&int32(24) == v76 {
									v105 = v76
									m.G0 = v12 + int32(16)
									return v105
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v32
									F_my_error(m, int32(5), int32(4100), v12)
									mBase = m.M
									v85 = m.ExcPending
									if v85 != 0 {
										return int32(0)
									} else {
										v105 = v76
										m.G0 = v12 + int32(16)
										return v105
									}
								}
							}
						} else {
							v76 = int32(0)
							if l2&int32(24) == v76 {
								v105 = v76
								m.G0 = v12 + int32(16)
								return v105
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v32
								F_my_error(m, int32(5), int32(4100), v12)
								mBase = m.M
								v85 = m.ExcPending
								if v85 != 0 {
									return int32(0)
								} else {
									v105 = v76
									m.G0 = v12 + int32(16)
									return v105
								}
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v24&int32(3) | v32
					if v24&int32(2) != 0 {
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521896, 0, 4)))
						m.T0[v100].(func(*base.Module, int64, int32))(m, base.I64_extend_i32_u(v32)-base.I64_extend_i32_u(v26), v24&int32(1))
						mBase = m.M
						v102 = m.ExcPending
						if v102 != 0 {
							return int32(0)
						} else {
							v105 = v35 + int32(16)
							m.G0 = v12 + int32(16)
							return v105
						}
					} else {
						v105 = v35 + int32(16)
						m.G0 = v12 + int32(16)
						return v105
					}
				}
			}
		} else {
			v18 = F_my_malloc(m, l1, l2)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v105 = v18
				m.G0 = v12 + int32(16)
				return v105
			}
		}
	}
}
func F_my_redel(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v42 int64
	_ = v42
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v95 int64
	_ = v95
	var v97 int64
	_ = v97
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v246 int32
	_ = v246
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v275 int32
	_ = v275
	v11 = m.G0
	v13 = v11 - int32(576)
	m.G0 = v13
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18895537, 0, 1))))
	if v16 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	m.G0 = v13 + int32(576)
	return v275
L2:
	;
	v269 = F_my_rename(m, l1, l0, l3)
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L8
	} else {
		goto L77
	}
L3:
	;
	v275 = int32(1)
	goto L1
L4:
	;
	v19 = m.G0
	v21 = v19 - int32(208)
	m.G0 = v21
	v25 = F_my_stat(m, l0, v21-int32(-64), l3)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L8
	} else {
		goto L9
	}
L5:
	;
	goto L6
L6:
	;
	if l3&int32(256) != 0 {
		goto L34
	} else {
		goto L35
	}
L7:
	;
	m.G0 = v21 + int32(208)
	if v103 < int32(0) {
		goto L3
	} else {
		goto L33
	}
L8:
	;
	return int32(0)
L9:
	;
	if v25 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v103 = int32(-1)
	goto L7
L11:
	;
	goto L12
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4)))
	if v33&int32(57344) != int32(32768) {
		v103 = int32(1)
		goto L7
	} else {
		goto L13
	}
L13:
	;
	if l3&int32(32) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	v56 = int32(1)
	v62 = base.B2i32(base.Ui32(int32(2)) <= base.Ui32(v55+v56|(v54+v56)))
	if base.Ui32(int32(2)) <= base.Ui32(v55+v56|(v54+v56)) {
		goto L19
	} else {
		goto L20
	}
L15:
	;
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 8)))
	if base.Ui64(v42) < base.Ui64(int64(2)) {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 8))) = v42
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = l0
	F_my_error(m, int32(18), int32(4), v21+int32(16))
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L8
	} else {
		goto L17
	}
L17:
	;
	goto L14
L18:
	;
	if base.Ui32(int32(2)) <= base.Ui32(v55+v56|(v54+v56)) {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	v63 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = int32(52)
	goto L21
L20:
	;
	goto L21
L21:
	;
	goto L18
L22:
	;
	v69 = m.G1
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v71 = m.G1
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(368))), 0, 4)))
	goto L25
L23:
	;
	goto L24
L24:
	;
	v90 = int32(0)
	if l3&int32(64) == v90 {
		v103 = v90
		goto L7
	} else {
		goto L31
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v70
	if l3&int32(16) != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v78
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = l0
	F_my_error(m, int32(31), int32(4), v21)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L8
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	if l3&int32(8) != 0 {
		v103 = int32(-1)
		goto L7
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	goto L24
L31:
	;
	v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 8))) = v95
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 152, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 56, 8))) = v97
	F_utime(m, l1, v21+int32(48))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L8
	} else {
		goto L32
	}
L32:
	;
	v103 = v90
	goto L7
L33:
	;
	goto L6
L34:
	;
	v118 = int32(45)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 544, 1))) = uint8(v118)
	v120 = int32(1)
	F_get_date(m, v13+int32(544)|v120, int32(17), int32(6), l2)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L8
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v257 = F_my_delete(m, l0, l3)
	mBase = m.M
	v258 = m.ExcPending
	if v258 != 0 {
		goto L8
	} else {
		goto L75
	}
L37:
	;
	v130 = v13 + int32(544)
	v131 = F_strlen(m, v130)
	mBase = m.M
	v132 = v131 + v130
	goto L38
L38:
	;
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8764594, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 1))) = uint8(v134)
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8764590, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v137
	if (v13^l0)&int32(3) != 0 {
		goto L42
	} else {
		goto L43
	}
L39:
	;
	v254 = F___stpcpy(m, v251, v13+int32(544))
	mBase = m.M
	goto L72
L40:
	;
	v251 = v246
	goto L39
L41:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))) = uint8(v224)
	if v224&int32(255) == int32(0) {
		goto L66
	} else {
		goto L67
	}
L42:
	;
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v222 = v13
	v223 = l0
	v224 = v144
	goto L41
L43:
	;
	goto L44
L44:
	;
	if l0&int32(3) == int32(0) {
		v193 = v13
		v194 = l0
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	v201 = int32(-2139062144)
	if (int32(16843008)-v198|v198)&v201 != v201 {
		v222 = v193
		v223 = v194
		v224 = v198
		goto L41
	} else {
		goto L62
	}
L46:
	;
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))) = uint8(v149)
	if v149 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v251 = v13
	goto L39
L48:
	;
	goto L49
L49:
	;
	v153 = int32(1)
	v154 = v13 + v153
	v156 = l0 + v153
	if v156&int32(3) == int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v193 = v154
	v194 = v156
	goto L45
L51:
	;
	goto L52
L52:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))) = uint8(v161)
	if v161 == int32(0) {
		v246 = v154
		goto L40
	} else {
		goto L53
	}
L53:
	;
	v165 = int32(2)
	v166 = v13 + v165
	v168 = l0 + v165
	if v168&int32(3) == int32(0) {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v193 = v166
	v194 = v168
	goto L45
L55:
	;
	goto L56
L56:
	;
	v173 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 1))) = uint8(v173)
	if v173 == int32(0) {
		v246 = v166
		goto L40
	} else {
		goto L57
	}
L57:
	;
	v177 = int32(3)
	v178 = v13 + v177
	v180 = l0 + v177
	if v180&v177 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v193 = v178
	v194 = v180
	goto L45
L59:
	;
	goto L60
L60:
	;
	v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))) = uint8(v185)
	if v185 == int32(0) {
		v246 = v178
		goto L40
	} else {
		goto L61
	}
L61:
	;
	v189 = int32(4)
	v193 = v13 + v189
	v194 = l0 + v189
	goto L45
L62:
	;
	v205 = v193
	v206 = v194
	v207 = v198
	goto L63
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 0, 4))) = v207
	v210 = int32(4)
	v211 = v205 + v210
	v214 = v206 + v210
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	v218 = int32(-2139062144)
	if (int32(16843008)-v215|v215)&v218 == v218 {
		v205 = v211
		v206 = v214
		v207 = v215
		goto L63
	} else {
		goto L65
	}
L64:
	;
	v222 = v211
	v223 = v214
	v224 = v215
	goto L41
L65:
	;
	goto L64
L66:
	;
	v251 = v222
	goto L39
L67:
	;
	goto L68
L68:
	;
	v235 = v223 + int32(1)
	v236 = v222
	goto L69
L69:
	;
	v237 = int32(1)
	v238 = v236 + v237
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 0, 1))) = uint8(v239)
	if v239 != 0 {
		v235 = v235 + v237
		v236 = v238
		goto L69
	} else {
		goto L71
	}
L70:
	;
	v246 = v238
	goto L40
L71:
	;
	goto L70
L72:
	;
	v255 = F_my_rename(m, l0, v13, l3)
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L8
	} else {
		goto L73
	}
L73:
	;
	if v255 != 0 {
		v275 = v120
		goto L1
	} else {
		goto L74
	}
L74:
	;
	goto L2
L75:
	;
	if v257 == int32(0) {
		goto L2
	} else {
		goto L76
	}
L76:
	;
	goto L3
L77:
	;
	v275 = base.B2i32(v269 != int32(0))
	goto L1
}
func F_my_scan_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	v5 = int32(0)
	switch l3 - int32(1) {
	case 0:
		goto L2
	case 1:
		goto L3
	case 2:
		goto L4
	default:
		v89 = v5
		goto L1
	}
L1:
	;
	return v89
L2:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	if v58 != int32(46) {
		v89 = v5
		goto L1
	} else {
		goto L17
	}
L3:
	;
	if base.Ui32(l2) <= base.Ui32(l1) {
		v54 = l1
		goto L11
	} else {
		goto L12
	}
L4:
	;
	if base.Ui32(l2) <= base.Ui32(l1) {
		v28 = l1
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return v28 - l1
L6:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v15 = l1
	goto L7
L7:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(1)+v17)), 0, 1))))
	if v19&int32(8) != 0 {
		v28 = v15
		goto L5
	} else {
		goto L9
	}
L8:
	;
	v28 = l2
	goto L5
L9:
	;
	v23 = v15 + int32(1)
	if v23 != l2 {
		v15 = v23
		goto L7
	} else {
		goto L10
	}
L10:
	;
	goto L8
L11:
	;
	return v54 - l1
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v39 = l1
	goto L13
L13:
	;
	v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))))
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+int32(1)+v41)), 0, 1))))
	if v43&int32(8) == int32(0) {
		v54 = v39
		goto L11
	} else {
		goto L15
	}
L14:
	;
	v54 = l2
	goto L11
L15:
	;
	v49 = v39 + int32(1)
	if v49 != l2 {
		v39 = v49
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v62 = l1 + int32(1)
	if v62 == l2 {
		v81 = l2
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v89 = v81 - l1
	goto L1
L19:
	;
	v69 = v62
	v70 = l1 + int32(1)
	goto L20
L20:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
	if v71 == int32(48) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	v81 = v70
	goto L18
L22:
	;
	v74 = int32(1)
	v77 = v69 + v74
	if l2 != v77 {
		v69 = v77
		v70 = v70 + v74
		goto L20
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	goto L21
L25:
	;
	v81 = l2
	goto L18
}
func F_my_sha1_init(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v6 int32
	_ = v6
	if l0 == int32(0) {
	} else {
		v5, v5__h = 0xefcdab8967452301, 0x1032547698badcfe
		v6 = int32(76)
		base.Simd_p_v128_store(m, l0, v6, v5, v5__h)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 8))) = int64(3285377520)
		base.MemoryFill(m, l0, int32(0), v6)
	}
	return
}
func F_my_sha256_context_size(m *base.Module) int32 {
	return int32(112)
}
func F_my_sha256_multi(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v84 int32
	_ = v84
	var v96 int32
	_ = v96
	var v108 int32
	_ = v108
	var v120 int32
	_ = v120
	var v132 int32
	_ = v132
	var v144 int32
	_ = v144
	var v157, v157__h uint64
	_, _ = v157, v157__h
	var v160 int32
	_ = v160
	var v161, v161__h uint64
	_, _ = v161, v161__h
	var v164, v164__h uint64
	_, _ = v164, v164__h
	var v167, v167__h uint64
	_, _ = v167, v167__h
	v5 = m.G0
	v7 = v5 - int32(128)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4))) = l1
	v11 = v7 + int32(12)
	if v11 == int32(0) {
	} else {
		v15, v15__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
		base.Simd_p_v128_store(m, v11, int32(16), v15, v15__h)
		v18, v18__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
		base.Simd_p_v128_store(m, v11, int32(0), v18, v18__h)
		v21, v21__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v11, int32(96), v21, v21__h)
	}
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4))) = v26 + int32(4)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	if v30 != 0 {
		v32 = v26
		v34 = v30
		for {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4))) = v32 + int32(8)
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
			v41 = F_wc_Sha256Update(m, v7+int32(12), v34, v40)
			mBase = m.M
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 124, 4))) = v42 + int32(4)
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
			if v46 != 0 {
				v32 = v42
				v34 = v46
				continue
			} else {
				break
			}
			break
		}
	} else {
	}
	v52 = v7 + int32(12)
	if v52 == int32(0) {
	} else {
		if l0 == int32(0) {
		} else {
			v59 = F_Sha256Final(m, v52)
			mBase = m.M
			if v59 != 0 {
			} else {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4)))
				v61 = int32(16)
				v64 = int32(-16711936)
				v66 = int32(8)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4))) = int32(base.Ui32((v60^base.I32_rotr(v60, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v60, v66)
				v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 4))) = int32(base.Ui32((v72^base.I32_rotr(v72, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v72, v66)
				v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 4))) = int32(base.Ui32((v84^base.I32_rotr(v84, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v84, v66)
				v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 28, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 28, 4))) = int32(base.Ui32((v96^base.I32_rotr(v96, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v96, v66)
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(base.Ui32((v108^base.I32_rotr(v108, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v108, v66)
				v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = int32(base.Ui32((v120^base.I32_rotr(v120, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v120, v66)
				v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4))) = int32(base.Ui32((v132^base.I32_rotr(v132, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v132, v66)
				v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4))) = int32(base.Ui32((v144^base.I32_rotr(v144, v61))&v64)>>(uint(v66)%32)) ^ base.I32_rotr(v144, v66)
				v160 = int32(0)
				v164, v164__h = 0x9b05688c510e527f, 0x5be0cd191f83d9ab
				v167, v167__h = 0xbb67ae856a09e667, 0xa54ff53a3c6ef372
				base.Simd_p_fx59(m, v52, l0, v164, v164__h, v167, v167__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 104, 4))) = v160
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 96, 8))) = int64(0)
			}
		}
	}
	m.G0 = v7 + int32(128)
	return
}
func F_my_sha384(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v22 int32
	_ = v22
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v33 int32
	_ = v33
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42, v42__h uint64
	_, _ = v42, v42__h
	var v45 int32
	_ = v45
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v49 int32
	_ = v49
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v53, v53__h uint64
	_, _ = v53, v53__h
	var v56, v56__h uint64
	_, _ = v56, v56__h
	var v59, v59__h uint64
	_, _ = v59, v59__h
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v68, v68__h uint64
	_, _ = v68, v68__h
	v5 = m.G0
	v7 = v5 - int32(224)
	m.G0 = v7
	if v7 == int32(0) {
	} else {
		v12, v12__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
		base.Simd_p_v128_store(m, v7, int32(48), v12, v12__h)
		v15, v15__h = 0x67332667ffc00b31, 0x8eb44a8768581511
		base.Simd_p_v128_store(m, v7, int32(32), v15, v15__h)
		v18, v18__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
		base.Simd_p_v128_store(m, v7, int32(16), v18, v18__h)
		v21, v21__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
		v22 = int32(0)
		base.Simd_p_v128_store(m, v7, v22, v21, v21__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 192, 4))) = v22
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 216, 4))) = v22
		v28, v28__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v7, int32(200), v28, v28__h)
	}
	v33 = F_wc_Sha512Update(m, v7, l1, l2)
	mBase = m.M
	if v7 == int32(0) {
	} else {
		if l0 == int32(0) {
		} else {
			v40 = F_Sha512Final(m, v7)
			mBase = m.M
			if v40 != 0 {
			} else {
				v41 = int32(32)
				v45 = int32(16)
				v49 = int32(0)
				v53, v53__h = 0xdb0c2e0d64f98fa7, 0x47b5481dbefa4fa4
				v56, v56__h = 0x67332667ffc00b31, 0x8eb44a8768581511
				v59, v59__h = 0xcbbb9d5dc1059ed8, 0x629a292a367cd507
				v62, v62__h = 0x9159015a3070dd17, 0x152fecd8f70e5939
				base.Simd_p_fx290(m, v7, l0, v53, v53__h, v56, v56__h, v59, v59__h, v62, v62__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 192, 4))) = v49
				v68, v68__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v7, int32(200), v68, v68__h)
			}
		}
	}
	m.G0 = v7 + int32(224)
	return
}
func F_my_snprintf(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = l3
	v12 = F_my_vsnprintf_ex(m, int32(18522012), l0, l1, l2, l3)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		m.G0 = v8 + int32(16)
		return v12
	}
}
func F_my_strcasecmp_8bit(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522060, 0, 4)))
	v9 = l0
	v10 = l1
	goto L2
L1:
	;
	return v17 - v20
L2:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 1))))
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+v15)), 0, 1))))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 1))))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+v18)), 0, 1))))
	if v17 != v20 {
		goto L1
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	v22 = int32(1)
	if v15 != 0 {
		v9 = v9 + v22
		v10 = v10 + v22
		goto L2
	} else {
		goto L5
	}
L5:
	;
	goto L3
}
func F_my_strntoll_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int64
	_ = v8
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v78 int64
	_ = v78
	var v79 int64
	_ = v79
	var v80 int32
	_ = v80
	var v86 int32
	_ = v86
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v110 int64
	_ = v110
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v159 int32
	_ = v159
	var v164 int64
	_ = v164
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v178 int64
	_ = v178
	var v180 int32
	_ = v180
	var v190 int32
	_ = v190
	var v197 int64
	_ = v197
	var v206 int64
	_ = v206
	var v214 int64
	_ = v214
	var v237 int64
	_ = v237
	var v249 int64
	_ = v249
	v7 = int32(0)
	v8 = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v7
	v22 = l1 + l2
	if l2 == v7 {
		v63 = l1
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v63 == v22 {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v34 = l1
	goto L3
L3:
	;
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(1)+v47)), 0, 1))))
	if v49&int32(8) == int32(0) {
		v63 = v34
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v63 = v55
	goto L1
L5:
	;
	v55 = v34 + int32(1)
	if base.Ui32(v55) < base.Ui32(v22) {
		v34 = v55
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	return v249
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(18)
	v237 = int64(0)
	if l4 == int32(0) {
		v249 = v237
		goto L7
	} else {
		goto L51
	}
L9:
	;
	v78 = base.I64_extend_i32_u(l3)
	v79 = base.I64_div_u_s(int64(-1), v78)
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	v86 = v63 + (base.B2i32(v80 == int32(45)) | base.B2i32(v80 == int32(43)))
	if v22 == v86 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	if v180 == v86 {
		goto L8
	} else {
		goto L34
	}
L11:
	;
	v178 = v8
	v180 = v22
	v190 = int32(1)
	goto L10
L12:
	;
	goto L13
L13:
	;
	if int32(36) < l3 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v97 = int32(-61)
	goto L16
L15:
	;
	v97 = int32(-87)
	goto L16
L16:
	;
	v104 = int32(0)
	v108 = v86
	v110 = v8
	goto L18
L17:
	;
	v178 = v164
	v180 = v168
	v190 = base.B2i32(v166 == int32(0))
	goto L10
L18:
	;
	v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 1))))
	v123 = v121 - int32(48)
	if base.Ui32(v123&int32(255)) < base.Ui32(int32(10)) {
		v143 = v123
		goto L20
	} else {
		goto L21
	}
L19:
	;
	v164 = v157
	v166 = v156
	v168 = v63 + (l1 + l2 - v63)
	goto L17
L20:
	;
	v145 = v143 & int32(255)
	if l3 <= v145 {
		v164 = v110
		v166 = v104
		v168 = v108
		goto L17
	} else {
		goto L26
	}
L21:
	;
	if base.Ui32((v121-int32(65))&int32(255)) <= base.Ui32(int32(25)) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v143 = v121 - int32(55)
	goto L20
L23:
	;
	goto L24
L24:
	;
	if base.Ui32(int32(25)) < base.Ui32((v121-int32(97))&int32(255)) {
		v164 = v110
		v166 = v104
		v168 = v108
		goto L17
	} else {
		goto L25
	}
L25:
	;
	v143 = v121 + v97
	goto L20
L26:
	;
	v147 = int32(1)
	if base.Ui64(v79) < base.Ui64(v110) {
		v156 = v147
		v157 = v110
		goto L27
	} else {
		goto L28
	}
L27:
	;
	v159 = v108 + int32(1)
	if v159 != v22 {
		v104 = v156
		v108 = v159
		v110 = v157
		goto L18
	} else {
		goto L33
	}
L28:
	;
	if v110 == v79 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	if base.Ui32(base.I32_wrap_i64(v79*v78)^int32(-1)) < base.Ui32(v145) {
		v156 = v147
		v157 = v79
		goto L27
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v156 = v104
	v157 = v110*v78 + base.I64_extend_i32_u(v143)&int64(255)
	goto L27
L32:
	;
	goto L31
L33:
	;
	goto L19
L34:
	;
	if l4 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v180
	goto L37
L36:
	;
	goto L37
L37:
	;
	if v80 == int32(45) {
		goto L41
	} else {
		goto L42
	}
L38:
	;
	if v80 == int32(45) {
		goto L48
	} else {
		goto L49
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(68)
	return v206
L40:
	;
	if v190 != 0 {
		goto L38
	} else {
		goto L47
	}
L41:
	;
	if int64(0) <= v178 {
		goto L40
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	if base.B2i32(int64(0) <= v178)&v190 != 0 {
		goto L38
	} else {
		goto L46
	}
L44:
	;
	v197 = int64(-9223372036854775807 - 1)
	if v178 != v197 {
		v206 = v197
		goto L39
	} else {
		goto L45
	}
L45:
	;
	v249 = v197
	goto L7
L46:
	;
	v206 = int64(9223372036854775807)
	goto L39
L47:
	;
	v206 = int64(-9223372036854775807 - 1)
	goto L39
L48:
	;
	v214 = int64(0) - v178
	goto L50
L49:
	;
	v214 = v178
	goto L50
L50:
	;
	return v214
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l1
	v249 = v237
	goto L7
}
func F_my_strntoull10rnd_mb2_or_mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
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
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v155 int32
	_ = v155
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v229 int64
	_ = v229
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v271 int64
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v278 int32
	_ = v278
	var v287 int32
	_ = v287
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v309 int32
	_ = v309
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v339 int32
	_ = v339
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v372 int32
	_ = v372
	var v380 int32
	_ = v380
	var v389 int64
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int64
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v414 int64
	_ = v414
	var v417 int32
	_ = v417
	var v422 int32
	_ = v422
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v474 int32
	_ = v474
	var v478 int32
	_ = v478
	var v484 int32
	_ = v484
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v511 int32
	_ = v511
	var v515 int32
	_ = v515
	var v521 int32
	_ = v521
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v536 int32
	_ = v536
	var v547 int32
	_ = v547
	var v555 int32
	_ = v555
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v578 int32
	_ = v578
	var v607 int64
	_ = v607
	var v608 int64
	_ = v608
	var v627 int64
	_ = v627
	var v628 int32
	_ = v628
	var v642 int64
	_ = v642
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v650 int32
	_ = v650
	var v657 int64
	_ = v657
	var v702 int32
	_ = v702
	var v725 int32
	_ = v725
	var v752 int64
	_ = v752
	var v753 int64
	_ = v753
	var v762 int32
	_ = v762
	var v796 int64
	_ = v796
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	v14 = m.G0
	v16 = v14 - int32(272)
	m.G0 = v16
	v20 = int32(255)
	if base.Ui32(v20) <= base.Ui32(l2) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v79 = v16 + int32(16)
	v82 = v67 - v79
	v83 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v83
	if v82 == v83 {
		goto L17
	} else {
		goto L18
	}
L2:
	;
	v23 = v20
	goto L4
L3:
	;
	v23 = l2
	goto L4
L4:
	;
	v24 = l1 + v23
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 20, 4)))
	v27 = m.T0[v26].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v16+int32(12), l1, v24)
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return int64(0)
L6:
	;
	if v27 <= int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v67 = v16 + int32(16)
	goto L1
L8:
	;
	goto L9
L9:
	;
	v39 = v16 + int32(16)
	v44 = v27
	v45 = l1
	goto L10
L10:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	if base.Ui32(int32(100)) < base.Ui32(v50-int32(1)) {
		v67 = v39
		goto L1
	} else {
		goto L12
	}
L11:
	;
	v67 = v57
	goto L1
L12:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 1))) = uint8(v50)
	v57 = v39 + int32(1)
	v60 = v44 + v45
	v61 = m.T0[v26].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v16+int32(12), v60, v24)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	if int32(0) < v61 {
		v39 = v57
		v44 = v61
		v45 = v60
		goto L10
	} else {
		goto L14
	}
L14:
	;
	goto L11
L15:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l1 + v797*(v798-(v16+int32(16)))
	m.G0 = v16 + int32(272)
	return v796
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v762
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(33)
	v796 = int64(0)
	goto L15
L17:
	;
	v762 = v79
	goto L16
L18:
	;
	goto L19
L19:
	;
	v100 = v79 + v82
	v101 = int32(1)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18522052, 0, 4)))
	v113 = v82 - v101
	v115 = v79
	goto L20
L20:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 1))))
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104+v101+v126)), 0, 1))))
	if v128&int32(8) != 0 {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	switch v126 - int32(43) {
	case 0, 2:
		goto L27
	default:
		v142 = v115
		goto L26
	}
L22:
	;
	v131 = int32(1)
	v134 = v115 + v131
	if base.Ui32(v134) < base.Ui32(v100) {
		v113 = v113 - v131
		v115 = v134
		goto L20
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	goto L21
L25:
	;
	v762 = v134
	goto L16
L26:
	;
	v143 = int32(0)
	v145 = v142 + int32(9)
	if base.Ui32(v100) < base.Ui32(v145) {
		goto L32
	} else {
		goto L33
	}
L27:
	;
	if v113 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v762 = v100
	goto L16
L29:
	;
	goto L30
L30:
	;
	v142 = v115 + int32(1)
	goto L26
L31:
	;
	if base.Ui32(v100) <= base.Ui32(v187) {
		goto L40
	} else {
		goto L41
	}
L32:
	;
	v147 = v100
	goto L34
L33:
	;
	v147 = v145
	goto L34
L34:
	;
	if base.Ui32(v147) <= base.Ui32(v142) {
		v181 = v143
		v187 = v142
		goto L31
	} else {
		goto L35
	}
L35:
	;
	v149 = v143
	v155 = v142
	goto L36
L36:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	v172 = (v168 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v172) {
		v181 = v149
		v187 = v155
		goto L31
	} else {
		goto L38
	}
L37:
	;
	v181 = v177
	v187 = v179
	goto L31
L38:
	;
	v177 = v149*int32(10) + v172
	v179 = v155 + int32(1)
	if base.Ui32(v179) < base.Ui32(v147) {
		v149 = v177
		v155 = v179
		goto L36
	} else {
		goto L39
	}
L39:
	;
	goto L37
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v187
	if v126 == int32(45) {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	v218 = v79 + v82
	v219 = v218 - v187
	v222 = int32(0)
	v229 = base.I64_extend_i32_u(v181)
	v234 = v83
	v237 = v187 - v142
	goto L55
L43:
	;
	if l3 != 0 {
		goto L46
	} else {
		goto L47
	}
L44:
	;
	goto L45
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	v796 = base.I64_extend_i32_u(v181)
	goto L15
L46:
	;
	if v181 != 0 {
		goto L49
	} else {
		goto L50
	}
L47:
	;
	goto L48
L48:
	;
	v209 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v209
	v796 = base.I64_extend_i32_s(v209 - v181)
	goto L15
L49:
	;
	v206 = int32(34)
	goto L51
L50:
	;
	v206 = int32(0)
	goto L51
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v206
	v796 = int64(0)
	goto L15
L52:
	;
	if v422 == int32(0) {
		v762 = v142
		goto L16
	} else {
		goto L96
	}
L53:
	;
	v405 = int32(0)
	v408 = v222 + v187
	v413 = v405
	v414 = v229
	v417 = v405
	v422 = v237
	goto L52
L54:
	;
	v400 = int32(0)
	if v398 != 0 {
		goto L93
	} else {
		goto L94
	}
L55:
	;
	v241 = v222 + v187
	v242 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 0, 1))))
	v244 = v242 - int32(48)
	v246 = v244 & int32(255)
	if base.Ui32(v246) <= base.Ui32(int32(9)) {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	v396 = v218
	v397 = v389
	v398 = v390
	v399 = v391
	goto L54
L57:
	;
	v393 = v222 + int32(1)
	if v219 != v393 {
		v222 = v393
		v229 = v389
		v234 = v390
		v237 = v391
		goto L55
	} else {
		goto L92
	}
L58:
	;
	if base.Ui64(int64(1844674407370955161)) <= base.Ui64(v229) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	goto L60
L60:
	;
	if v242&int32(255) != int32(46) {
		v396 = v241
		v397 = v229
		v398 = v234
		v399 = v237
		goto L54
	} else {
		goto L90
	}
L61:
	;
	v264 = base.B2i32(v229 == int64(1844674407370955161))
	v269 = v264 | base.B2i32(base.Ui32(int32(52)) < base.Ui32(v242&int32(255)))
	if v229 == int64(1844674407370955161) {
		goto L67
	} else {
		goto L68
	}
L62:
	;
	if v229 != int64(1844674407370955161) {
		goto L61
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v389 = v229*int64(10) + base.I64_extend_i32_u(v244)&int64(255)
	v390 = v234
	v391 = v237 + int32(1)
	goto L57
L65:
	;
	if base.Ui32(int32(5)) < base.Ui32(v246) {
		goto L61
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	v271 = int64(-1)
	goto L69
L68:
	;
	v271 = v229
	goto L69
L69:
	;
	v272 = v187 + v264
	v273 = v272 + v222
	if v234 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v276 = int32(0)
	if base.Ui32(v100) <= base.Ui32(v273) {
		v408 = v273
		v413 = v276
		v414 = v271
		v417 = v269
		v422 = v237
		goto L52
	} else {
		goto L73
	}
L71:
	;
	goto L72
L72:
	;
	v351 = v234 - v264 - v187 - v222
	if base.Ui32(v100) <= base.Ui32(v273) {
		v408 = v273
		v413 = v351
		v414 = v271
		v417 = v269
		v422 = v237
		goto L52
	} else {
		goto L85
	}
L73:
	;
	v278 = v222 + v272
	v287 = v276
	goto L75
L74:
	;
	if v301&int32(255) != int32(46) {
		v408 = v300
		v413 = v287
		v414 = v271
		v417 = v269
		v422 = v237
		goto L52
	} else {
		goto L79
	}
L75:
	;
	v300 = v278 + v287
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v301-int32(48))&int32(255)) {
		goto L74
	} else {
		goto L77
	}
L76:
	;
	v408 = v218
	v413 = v219 - v264 - v222
	v414 = v271
	v417 = v269
	v422 = v237
	goto L52
L77:
	;
	v309 = v287 + int32(1)
	if base.Ui32(v309+v278) < base.Ui32(v100) {
		v287 = v309
		goto L75
	} else {
		goto L78
	}
L78:
	;
	goto L76
L79:
	;
	v318 = v278 + v287 + int32(1)
	if base.Ui32(v100) <= base.Ui32(v318) {
		v408 = v318
		v413 = v287
		v414 = v271
		v417 = v269
		v422 = v237
		goto L52
	} else {
		goto L80
	}
L80:
	;
	v321 = v318
	goto L81
L81:
	;
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 1))))
	if base.Ui32(int32(10)) <= base.Ui32((v339-int32(48))&int32(255)) {
		v408 = v321
		v413 = v287
		v414 = v271
		v417 = v269
		v422 = v237
		goto L52
	} else {
		goto L83
	}
L82:
	;
	v408 = v347
	v413 = v287
	v414 = v271
	v417 = v269
	v422 = v237
	goto L52
L83:
	;
	v347 = v321 + int32(1)
	if base.Ui32(v347) < base.Ui32(v100) {
		v321 = v347
		goto L81
	} else {
		goto L84
	}
L84:
	;
	goto L82
L85:
	;
	v354 = v273
	goto L86
L86:
	;
	v372 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v354)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v372-int32(48))&int32(255)) {
		v408 = v354
		v413 = v351
		v414 = v271
		v417 = v269
		v422 = v237
		goto L52
	} else {
		goto L88
	}
L87:
	;
	v408 = v218
	v413 = v351
	v414 = v271
	v417 = v269
	v422 = v237
	goto L52
L88:
	;
	v380 = v354 + int32(1)
	if base.Ui32(v380) < base.Ui32(v100) {
		v354 = v380
		goto L86
	} else {
		goto L89
	}
L89:
	;
	goto L87
L90:
	;
	if v234 != 0 {
		goto L53
	} else {
		goto L91
	}
L91:
	;
	v389 = v229
	v390 = v222 + v187 + int32(1)
	v391 = v237
	goto L57
L92:
	;
	goto L56
L93:
	;
	v403 = v398 - v396
	goto L95
L94:
	;
	v403 = v400
	goto L95
L95:
	;
	v408 = v396
	v413 = v403
	v414 = v397
	v417 = v400
	v422 = v399
	goto L52
L96:
	;
	if base.Ui32(v100) <= base.Ui32(v408) {
		goto L101
	} else {
		goto L102
	}
L97:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v725
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(34)
	if v126 == int32(45) {
		goto L170
	} else {
		goto L171
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v702
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	v796 = int64(0)
	goto L15
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v650
	if l3 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L100:
	;
	if v578 == int32(0) {
		goto L135
	} else {
		goto L136
	}
L101:
	;
	v572 = v408
	v578 = v413
	goto L100
L102:
	;
	goto L103
L103:
	;
	v429 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v408)), 0, 1))))
	if v429|int32(32) != int32(101) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v572 = v408
	v578 = v413
	goto L100
L105:
	;
	goto L106
L106:
	;
	v435 = v408 + int32(1)
	if base.Ui32(v100) <= base.Ui32(v435) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v572 = v408
	v578 = v413
	goto L100
L108:
	;
	goto L109
L109:
	;
	v437 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 0, 1))))
	switch v437 - int32(43) {
	case 0, 2:
		goto L111
	default:
		v443 = v435
		goto L110
	}
L110:
	;
	if base.B2i32(v437 != int32(45))&base.B2i32(int32(0) < v413) != 0 {
		v725 = v443
		goto L97
	} else {
		goto L113
	}
L111:
	;
	v441 = v408 + int32(2)
	if v441 != v100 {
		v443 = v441
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v650 = v408
	v657 = v414
	goto L99
L113:
	;
	if base.Ui32(v100) <= base.Ui32(v443) {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	if v437 == int32(45) {
		goto L132
	} else {
		goto L133
	}
L115:
	;
	v547 = v443
	v555 = int32(0)
	goto L114
L116:
	;
	goto L117
L117:
	;
	v451 = v218 - v443
	if v437 != int32(45) {
		goto L119
	} else {
		goto L120
	}
L118:
	;
	v547 = v218
	v555 = v536
	goto L114
L119:
	;
	v455 = v443
	v463 = int32(0)
	v464 = v451
	goto L122
L120:
	;
	goto L121
L121:
	;
	v492 = v443
	v500 = int32(0)
	v501 = v451
	goto L127
L122:
	;
	v474 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 0, 1))))
	v478 = (v474 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v478) {
		v547 = v455
		v555 = v463
		goto L114
	} else {
		goto L124
	}
L123:
	;
	v536 = v488
	goto L118
L124:
	;
	if int32(20) < v413+v463 {
		v725 = v455
		goto L97
	} else {
		goto L125
	}
L125:
	;
	v484 = int32(1)
	v488 = v463*int32(10) + v478
	v490 = v464 - v484
	if v490 != 0 {
		v455 = v455 + v484
		v463 = v488
		v464 = v490
		goto L122
	} else {
		goto L126
	}
L126:
	;
	goto L123
L127:
	;
	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 1))))
	v515 = (v511 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v515) {
		v547 = v492
		v555 = v500
		goto L114
	} else {
		goto L129
	}
L128:
	;
	v536 = v525
	goto L118
L129:
	;
	if int32(20) < v500-v413 {
		v702 = v492
		goto L98
	} else {
		goto L130
	}
L130:
	;
	v521 = int32(1)
	v525 = v500*int32(10) + v515
	v527 = v501 - v521
	if v527 != 0 {
		v492 = v492 + v521
		v500 = v525
		v501 = v527
		goto L127
	} else {
		goto L131
	}
L131:
	;
	goto L128
L132:
	;
	v570 = int32(0) - v555
	goto L134
L133:
	;
	v570 = v555
	goto L134
L134:
	;
	v572 = v547
	v578 = v570 + v413
	goto L100
L135:
	;
	if v417 == int32(0) {
		v650 = v572
		v657 = v414
		goto L99
	} else {
		goto L138
	}
L136:
	;
	goto L137
L137:
	;
	if v578 < int32(0) {
		goto L140
	} else {
		goto L141
	}
L138:
	;
	if v414 == int64(-1) {
		v725 = v572
		goto L97
	} else {
		goto L139
	}
L139:
	;
	v650 = v572
	v657 = v414 + int64(1)
	goto L99
L140:
	;
	if base.Ui32(v578) < base.Ui32(int32(-19)) {
		v702 = v572
		goto L98
	} else {
		goto L143
	}
L141:
	;
	goto L142
L142:
	;
	if base.Ui32(v578) <= base.Ui32(int32(20)) {
		goto L144
	} else {
		goto L145
	}
L143:
	;
	v607 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(8966112)-v578<<(uint(int32(3))%32))), 0, 8)))
	v608 = base.I64_div_u_s(v414, v607)
	v650 = v572
	v657 = v608 + base.I64_extend_i32_u(base.B2i32(base.Ui64(v607) <= base.Ui64((v414-v607*v608)<<(uint(int64(1))%64))))
	goto L99
L144:
	;
	v627 = v414
	v628 = v578 + int32(1)
	goto L147
L145:
	;
	goto L146
L146:
	;
	if v414 != int64(0) {
		v725 = v572
		goto L97
	} else {
		goto L151
	}
L147:
	;
	if base.Ui64(int64(1844674407370955161)) < base.Ui64(v627) {
		v725 = v572
		goto L97
	} else {
		goto L149
	}
L148:
	;
	v650 = v572
	v657 = v642
	goto L99
L149:
	;
	v642 = v627 * int64(10)
	v643 = int32(1)
	v644 = v628 - v643
	if v643 < v644 {
		v627 = v642
		v628 = v644
		goto L147
	} else {
		goto L150
	}
L150:
	;
	goto L148
L151:
	;
	v650 = v572
	v657 = int64(0)
	goto L99
L152:
	;
	if v126 == int32(45) {
		goto L155
	} else {
		goto L156
	}
L153:
	;
	goto L154
L154:
	;
	if v126 != int32(45) {
		goto L167
	} else {
		goto L168
	}
L155:
	;
	if v657 < int64(0) {
		goto L158
	} else {
		goto L159
	}
L156:
	;
	goto L157
L157:
	;
	if v657 < int64(0) {
		goto L164
	} else {
		goto L165
	}
L158:
	;
	if v657 == int64(-9223372036854775807-1) {
		goto L161
	} else {
		goto L162
	}
L159:
	;
	goto L160
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	v796 = int64(0) - v657
	goto L15
L161:
	;
	v796 = int64(-9223372036854775807 - 1)
	goto L15
L162:
	;
	goto L163
L163:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(34)
	v796 = int64(-9223372036854775807 - 1)
	goto L15
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(34)
	v796 = int64(9223372036854775807)
	goto L15
L165:
	;
	goto L166
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	v796 = v657
	goto L15
L167:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(0)
	v796 = v657
	goto L15
L168:
	;
	if v657 == int64(0) {
		goto L167
	} else {
		goto L169
	}
L169:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = int32(34)
	v796 = int64(0)
	goto L15
L170:
	;
	v752 = int64(-9223372036854775807 - 1)
	goto L172
L171:
	;
	v752 = int64(9223372036854775807)
	goto L172
L172:
	;
	if l3 != 0 {
		goto L173
	} else {
		goto L174
	}
L173:
	;
	v753 = int64(-1)
	goto L175
L174:
	;
	v753 = v752
	goto L175
L175:
	;
	v796 = v753
	goto L15
}
func F_my_strnxfrmlen_utf8mb4_general1400_as_ci(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v7 = base.I32_div_u_s(l1+v3-int32(1), v3)
	return v7 << (uint(int32(2)) % 32)
}
func F_my_strtod(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v88 int32
	_ = v88
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v130 int32
	_ = v130
	var v135 int32
	_ = v135
	var v139 int32
	_ = v139
	var v146 int32
	_ = v146
	var v157 int32
	_ = v157
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v196 int32
	_ = v196
	var v214 int32
	_ = v214
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v247 int32
	_ = v247
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v279 int32
	_ = v279
	var v304 int32
	_ = v304
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v367 int32
	_ = v367
	var v371 int32
	_ = v371
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v402 int32
	_ = v402
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v464 int32
	_ = v464
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v481 int32
	_ = v481
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v513 int32
	_ = v513
	var v520 int32
	_ = v520
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v593 int32
	_ = v593
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v634 int32
	_ = v634
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v661 int32
	_ = v661
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v668 int32
	_ = v668
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v694 int32
	_ = v694
	var v698 int32
	_ = v698
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v704 int32
	_ = v704
	var v717 int32
	_ = v717
	var v724 int32
	_ = v724
	var v742 int32
	_ = v742
	var v745 int32
	_ = v745
	var v748 int32
	_ = v748
	var v759 int32
	_ = v759
	var v762 int32
	_ = v762
	var v764 int32
	_ = v764
	var v777 int32
	_ = v777
	var v795 int32
	_ = v795
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v813 int32
	_ = v813
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v818 int32
	_ = v818
	var v832 int32
	_ = v832
	var v850 int32
	_ = v850
	var v854 int32
	_ = v854
	var v857 int32
	_ = v857
	var v869 int32
	_ = v869
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v889 int32
	_ = v889
	var v902 int32
	_ = v902
	var v909 int32
	_ = v909
	var v922 int32
	_ = v922
	var v924 int32
	_ = v924
	var v926 int32
	_ = v926
	var v955 float64
	_ = v955
	var v957 int32
	_ = v957
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v968 float64
	_ = v968
	var v971 float64
	_ = v971
	var v975 float64
	_ = v975
	var v983 float64
	_ = v983
	var v990 int32
	_ = v990
	var v991 int32
	_ = v991
	var v993 int32
	_ = v993
	var v995 float64
	_ = v995
	var v1002 float64
	_ = v1002
	var v1011 float64
	_ = v1011
	var v1014 float64
	_ = v1014
	var v1016 int32
	_ = v1016
	var v1020 int32
	_ = v1020
	var v1023 float64
	_ = v1023
	var v1024 float64
	_ = v1024
	var v1026 float64
	_ = v1026
	var v1028 int32
	_ = v1028
	var v1033 int32
	_ = v1033
	var v1042 int32
	_ = v1042
	var v1044 int32
	_ = v1044
	var v1045 int32
	_ = v1045
	var v1046 float64
	_ = v1046
	var v1072 float64
	_ = v1072
	var v1074 float64
	_ = v1074
	var v1077 int32
	_ = v1077
	var v1078 int32
	_ = v1078
	var v1089 int32
	_ = v1089
	var v1090 float64
	_ = v1090
	var v1116 int64
	_ = v1116
	var v1124 float64
	_ = v1124
	var v1125 float64
	_ = v1125
	var v1126 float64
	_ = v1126
	var v1131 int32
	_ = v1131
	var v1133 int32
	_ = v1133
	var v1140 int32
	_ = v1140
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1149 float64
	_ = v1149
	var v1150 float64
	_ = v1150
	var v1152 float64
	_ = v1152
	var v1154 int32
	_ = v1154
	var v1163 int32
	_ = v1163
	var v1165 int32
	_ = v1165
	var v1167 float64
	_ = v1167
	var v1193 float64
	_ = v1193
	var v1195 float64
	_ = v1195
	var v1199 int32
	_ = v1199
	var v1202 int32
	_ = v1202
	var v1203 int64
	_ = v1203
	var v1206 int32
	_ = v1206
	var v1210 int32
	_ = v1210
	var v1234 float64
	_ = v1234
	var v1238 float64
	_ = v1238
	var v1243 int32
	_ = v1243
	var v1296 int32
	_ = v1296
	var v1310 int32
	_ = v1310
	var v1314 int32
	_ = v1314
	var v1323 int32
	_ = v1323
	var v1325 int32
	_ = v1325
	var v1330 int32
	_ = v1330
	var v1352 int32
	_ = v1352
	var v1353 int32
	_ = v1353
	var v1354 int32
	_ = v1354
	var v1356 int32
	_ = v1356
	var v1359 int32
	_ = v1359
	var v1362 int32
	_ = v1362
	var v1365 int32
	_ = v1365
	var v1367 int32
	_ = v1367
	var v1403 int32
	_ = v1403
	var v1408 int32
	_ = v1408
	var v1411 int32
	_ = v1411
	var v1412 int32
	_ = v1412
	var v1425 int32
	_ = v1425
	var v1461 int32
	_ = v1461
	var v1463 int32
	_ = v1463
	var v1468 int32
	_ = v1468
	var v1489 int32
	_ = v1489
	var v1490 int32
	_ = v1490
	var v1494 int32
	_ = v1494
	var v1499 int32
	_ = v1499
	var v1500 int32
	_ = v1500
	var v1502 int32
	_ = v1502
	var v1509 int32
	_ = v1509
	var v1514 int32
	_ = v1514
	var v1516 int32
	_ = v1516
	var v1542 int32
	_ = v1542
	var v1544 int32
	_ = v1544
	var v1549 int32
	_ = v1549
	var v1571 int32
	_ = v1571
	var v1576 int32
	_ = v1576
	var v1577 int32
	_ = v1577
	var v1578 int32
	_ = v1578
	var v1581 int32
	_ = v1581
	var v1592 int32
	_ = v1592
	var v1613 int32
	_ = v1613
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1622 int32
	_ = v1622
	var v1655 int32
	_ = v1655
	var v1660 int32
	_ = v1660
	var v1661 int32
	_ = v1661
	var v1664 int32
	_ = v1664
	var v1670 int32
	_ = v1670
	var v1674 int32
	_ = v1674
	var v1675 int32
	_ = v1675
	var v1676 int32
	_ = v1676
	var v1679 int32
	_ = v1679
	var v1680 int32
	_ = v1680
	var v1681 int32
	_ = v1681
	var v1687 int32
	_ = v1687
	var v1693 int32
	_ = v1693
	var v1697 int32
	_ = v1697
	var v1709 int32
	_ = v1709
	var v1710 int32
	_ = v1710
	var v1711 int32
	_ = v1711
	var v1712 int32
	_ = v1712
	var v1714 int32
	_ = v1714
	var v1716 int32
	_ = v1716
	var v1717 int32
	_ = v1717
	var v1721 int32
	_ = v1721
	var v1722 int32
	_ = v1722
	var v1723 int32
	_ = v1723
	var v1727 int32
	_ = v1727
	var v1735 int32
	_ = v1735
	var v1736 int32
	_ = v1736
	var v1740 int32
	_ = v1740
	var v1745 int32
	_ = v1745
	var v1746 int32
	_ = v1746
	var v1748 int32
	_ = v1748
	var v1749 int32
	_ = v1749
	var v1750 int32
	_ = v1750
	var v1751 int32
	_ = v1751
	var v1753 int32
	_ = v1753
	var v1755 int32
	_ = v1755
	var v1757 int32
	_ = v1757
	var v1759 int32
	_ = v1759
	var v1760 int32
	_ = v1760
	var v1763 int32
	_ = v1763
	var v1764 int32
	_ = v1764
	var v1769 int32
	_ = v1769
	var v1770 int32
	_ = v1770
	var v1773 int32
	_ = v1773
	var v1774 int32
	_ = v1774
	var v1775 int32
	_ = v1775
	var v1777 int32
	_ = v1777
	var v1782 int32
	_ = v1782
	var v1786 int32
	_ = v1786
	var v1789 int64
	_ = v1789
	var v1791 int32
	_ = v1791
	var v1796 int32
	_ = v1796
	var v1797 int32
	_ = v1797
	var v1801 int32
	_ = v1801
	var v1802 int32
	_ = v1802
	var v1807 int32
	_ = v1807
	var v1808 int32
	_ = v1808
	var v1809 int32
	_ = v1809
	var v1810 int32
	_ = v1810
	var v1815 int32
	_ = v1815
	var v1816 int32
	_ = v1816
	var v1817 int32
	_ = v1817
	var v1818 int32
	_ = v1818
	var v1823 int32
	_ = v1823
	var v1824 int32
	_ = v1824
	var v1825 int32
	_ = v1825
	var v1830 int32
	_ = v1830
	var v1831 int32
	_ = v1831
	var v1832 int32
	_ = v1832
	var v1835 int32
	_ = v1835
	var v1836 int32
	_ = v1836
	var v1837 int32
	_ = v1837
	var v1840 int32
	_ = v1840
	var v1841 int32
	_ = v1841
	var v1842 int32
	_ = v1842
	var v1846 int32
	_ = v1846
	var v1847 int32
	_ = v1847
	var v1851 int32
	_ = v1851
	var v1880 int32
	_ = v1880
	var v1882 int32
	_ = v1882
	var v1886 int32
	_ = v1886
	var v1890 int32
	_ = v1890
	var v1893 int32
	_ = v1893
	var v1895 int32
	_ = v1895
	var v1896 int32
	_ = v1896
	var v1899 int32
	_ = v1899
	var v1903 int32
	_ = v1903
	var v1912 int32
	_ = v1912
	var v1924 int32
	_ = v1924
	var v1937 float64
	_ = v1937
	var v1952 float64
	_ = v1952
	var v1961 float64
	_ = v1961
	var v1967 int32
	_ = v1967
	var v1968 int32
	_ = v1968
	var v1974 int32
	_ = v1974
	var v1977 int32
	_ = v1977
	var v2002 int32
	_ = v2002
	var v2013 int32
	_ = v2013
	var v2015 int32
	_ = v2015
	var v2016 int32
	_ = v2016
	var v2018 int32
	_ = v2018
	var v2019 int32
	_ = v2019
	var v2024 int32
	_ = v2024
	var v2026 int32
	_ = v2026
	var v2027 int32
	_ = v2027
	var v2032 int32
	_ = v2032
	var v2034 int32
	_ = v2034
	var v2035 int32
	_ = v2035
	var v2040 int32
	_ = v2040
	var v2042 int32
	_ = v2042
	var v2043 int32
	_ = v2043
	var v2049 int32
	_ = v2049
	var v2052 int32
	_ = v2052
	var v2055 int32
	_ = v2055
	var v2061 int32
	_ = v2061
	var v2066 int32
	_ = v2066
	var v2067 int32
	_ = v2067
	var v2077 int32
	_ = v2077
	var v2078 int32
	_ = v2078
	var v2079 int32
	_ = v2079
	var v2080 int32
	_ = v2080
	var v2082 int32
	_ = v2082
	var v2087 int32
	_ = v2087
	var v2093 int32
	_ = v2093
	var v2094 int32
	_ = v2094
	var v2099 int32
	_ = v2099
	var v2103 int32
	_ = v2103
	var v2114 float64
	_ = v2114
	var v2117 int32
	_ = v2117
	var v2128 int32
	_ = v2128
	var v2130 int32
	_ = v2130
	var v2131 int32
	_ = v2131
	var v2133 int32
	_ = v2133
	var v2134 int32
	_ = v2134
	var v2139 int32
	_ = v2139
	var v2141 int32
	_ = v2141
	var v2142 int32
	_ = v2142
	var v2147 int32
	_ = v2147
	var v2149 int32
	_ = v2149
	var v2150 int32
	_ = v2150
	var v2155 int32
	_ = v2155
	var v2157 int32
	_ = v2157
	var v2158 int32
	_ = v2158
	var v2164 int32
	_ = v2164
	var v2167 int32
	_ = v2167
	var v2170 int32
	_ = v2170
	var v2176 int32
	_ = v2176
	var v2181 int32
	_ = v2181
	var v2182 int32
	_ = v2182
	var v2192 int32
	_ = v2192
	var v2193 int32
	_ = v2193
	var v2194 int32
	_ = v2194
	var v2195 int32
	_ = v2195
	var v2197 int32
	_ = v2197
	var v2202 int32
	_ = v2202
	var v2208 int32
	_ = v2208
	var v2209 int32
	_ = v2209
	var v2214 int32
	_ = v2214
	var v2218 int32
	_ = v2218
	var v2229 float64
	_ = v2229
	var v2230 int32
	_ = v2230
	var v2231 int32
	_ = v2231
	var v2235 int32
	_ = v2235
	var v2238 int64
	_ = v2238
	var v2239 int64
	_ = v2239
	var v2252 int64
	_ = v2252
	var v2253 int64
	_ = v2253
	var v2266 float64
	_ = v2266
	var v2267 float64
	_ = v2267
	var v2269 float64
	_ = v2269
	var v2272 float64
	_ = v2272
	var v2274 int32
	_ = v2274
	var v2278 int32
	_ = v2278
	var v2281 float64
	_ = v2281
	var v2286 float64
	_ = v2286
	var v2288 float64
	_ = v2288
	var v2291 int32
	_ = v2291
	var v2293 float64
	_ = v2293
	var v2295 float64
	_ = v2295
	var v2297 float64
	_ = v2297
	var v2298 float64
	_ = v2298
	var v2299 int32
	_ = v2299
	var v2301 int32
	_ = v2301
	var v2304 int64
	_ = v2304
	var v2310 float64
	_ = v2310
	var v2311 float64
	_ = v2311
	var v2313 int64
	_ = v2313
	var v2316 int32
	_ = v2316
	var v2326 int32
	_ = v2326
	var v2332 float64
	_ = v2332
	var v2341 int32
	_ = v2341
	var v2342 int32
	_ = v2342
	var v2345 int32
	_ = v2345
	var v2346 float64
	_ = v2346
	var v2348 float64
	_ = v2348
	var v2351 float64
	_ = v2351
	var v2352 int64
	_ = v2352
	var v2353 int64
	_ = v2353
	var v2367 float64
	_ = v2367
	var v2374 int64
	_ = v2374
	var v2378 float64
	_ = v2378
	var v2379 float64
	_ = v2379
	var v2381 int64
	_ = v2381
	var v2385 int32
	_ = v2385
	var v2387 int64
	_ = v2387
	var v2394 float64
	_ = v2394
	var v2414 int32
	_ = v2414
	var v2416 int32
	_ = v2416
	var v2424 int32
	_ = v2424
	var v2428 int32
	_ = v2428
	var v2431 int64
	_ = v2431
	var v2433 int32
	_ = v2433
	var v2438 int32
	_ = v2438
	var v2439 int32
	_ = v2439
	var v2442 int32
	_ = v2442
	var v2443 int32
	_ = v2443
	var v2444 int32
	_ = v2444
	var v2445 int32
	_ = v2445
	var v2455 int32
	_ = v2455
	var v2459 int32
	_ = v2459
	var v2462 int64
	_ = v2462
	var v2464 int32
	_ = v2464
	var v2469 int32
	_ = v2469
	var v2470 int32
	_ = v2470
	var v2473 int32
	_ = v2473
	var v2474 int32
	_ = v2474
	var v2475 int32
	_ = v2475
	var v2476 int32
	_ = v2476
	var v2486 int32
	_ = v2486
	var v2490 int32
	_ = v2490
	var v2493 int64
	_ = v2493
	var v2495 int32
	_ = v2495
	var v2500 int32
	_ = v2500
	var v2501 int32
	_ = v2501
	var v2504 int32
	_ = v2504
	var v2505 int32
	_ = v2505
	var v2506 int32
	_ = v2506
	var v2507 int32
	_ = v2507
	var v2517 int32
	_ = v2517
	var v2521 int32
	_ = v2521
	var v2524 int64
	_ = v2524
	var v2526 int32
	_ = v2526
	var v2531 int32
	_ = v2531
	var v2532 int32
	_ = v2532
	var v2632 int32
	_ = v2632
	var v2634 int32
	_ = v2634
	var v2638 int32
	_ = v2638
	var v2643 int32
	_ = v2643
	var v2644 int32
	_ = v2644
	var v2650 int32
	_ = v2650
	var v2651 int32
	_ = v2651
	var v2655 int32
	_ = v2655
	var v2656 int32
	_ = v2656
	var v2657 int32
	_ = v2657
	var v2658 int32
	_ = v2658
	var v2660 int32
	_ = v2660
	var v2662 int32
	_ = v2662
	var v2666 int32
	_ = v2666
	var v2667 int32
	_ = v2667
	var v2672 int32
	_ = v2672
	var v2673 int32
	_ = v2673
	var v2674 int32
	_ = v2674
	var v2679 int32
	_ = v2679
	var v2689 int32
	_ = v2689
	var v2695 int32
	_ = v2695
	var v2698 int32
	_ = v2698
	var v2701 int32
	_ = v2701
	var v2734 int32
	_ = v2734
	var v2767 int32
	_ = v2767
	var v2798 float64
	_ = v2798
	var v2808 int32
	_ = v2808
	var v2839 int32
	_ = v2839
	var v2841 int32
	_ = v2841
	var v2849 int32
	_ = v2849
	var v2853 int32
	_ = v2853
	var v2856 int64
	_ = v2856
	var v2858 int32
	_ = v2858
	var v2863 int32
	_ = v2863
	var v2864 int32
	_ = v2864
	var v2867 int32
	_ = v2867
	var v2868 int32
	_ = v2868
	var v2869 int32
	_ = v2869
	var v2870 int32
	_ = v2870
	var v2880 int32
	_ = v2880
	var v2884 int32
	_ = v2884
	var v2887 int64
	_ = v2887
	var v2889 int32
	_ = v2889
	var v2894 int32
	_ = v2894
	var v2895 int32
	_ = v2895
	var v2898 int32
	_ = v2898
	var v2899 int32
	_ = v2899
	var v2900 int32
	_ = v2900
	var v2901 int32
	_ = v2901
	var v2911 int32
	_ = v2911
	var v2915 int32
	_ = v2915
	var v2918 int64
	_ = v2918
	var v2920 int32
	_ = v2920
	var v2925 int32
	_ = v2925
	var v2926 int32
	_ = v2926
	var v2929 int32
	_ = v2929
	var v2930 int32
	_ = v2930
	var v2931 int32
	_ = v2931
	var v2932 int32
	_ = v2932
	var v2942 int32
	_ = v2942
	var v2946 int32
	_ = v2946
	var v2949 int64
	_ = v2949
	var v2951 int32
	_ = v2951
	var v2956 int32
	_ = v2956
	var v2957 int32
	_ = v2957
	var v2960 int32
	_ = v2960
	var v2961 int32
	_ = v2961
	var v2962 int32
	_ = v2962
	var v2963 int32
	_ = v2963
	var v2973 int32
	_ = v2973
	var v2977 int32
	_ = v2977
	var v2980 int64
	_ = v2980
	var v2982 int32
	_ = v2982
	var v2988 int32
	_ = v2988
	var v3027 int32
	_ = v3027
	var v3029 int32
	_ = v3029
	var v3038 int32
	_ = v3038
	var v3057 float64
	_ = v3057
	var v3059 float64
	_ = v3059
	var v3062 int32
	_ = v3062
	var v3064 int32
	_ = v3064
	var v3091 float64
	_ = v3091
	var v3092 int32
	_ = v3092
	var v3100 float64
	_ = v3100
	var v3101 float64
	_ = v3101
	v4 = int32(0)
	v27, v27__h = 0x0, 0x0
	v32 = m.G0
	v34 = v32 - int32(1952)
	m.G0 = v34
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1860, 4))) = v34 + int32(1840)
	base.Simd_p_v128_store(m, v34, int32(1864), v27, v27__h)
	base.Simd_p_v128_store(m, v34, int32(1880), v27, v27__h)
	base.Simd_p_v128_store(m, v34, int32(1896), v27, v27__h)
	base.Simd_p_v128_store(m, v34, int32(1912), v27, v27__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1856, 4))) = v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1852, 4))) = v34
	v55 = int32(1)
	if base.Ui32(v36) <= base.Ui32(l0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if base.Ui32(v36) <= base.Ui32(v106) {
		v922 = l0
		v924 = l2
		v926 = v34
		goto L16
	} else {
		goto L17
	}
L2:
	;
	v106 = l0
	v130 = v55
	goto L1
L3:
	;
	goto L4
L4:
	;
	v60 = l0
	goto L5
L5:
	;
	v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	if base.Ui32(v88-int32(9)) < base.Ui32(int32(5)) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v106 = v36
	v130 = v55
	goto L1
L7:
	;
	v101 = v60 + int32(1)
	if v101 != v36 {
		v60 = v101
		goto L5
	} else {
		goto L12
	}
L8:
	;
	switch v88 - int32(32) {
	case 0:
		goto L7
	default:
		v106 = v60
		v130 = v55
		goto L1
	case 11:
		goto L10
	case 13:
		goto L11
	}
L9:
	;
	v106 = v60 + int32(1)
	v130 = v97
	goto L1
L10:
	;
	v97 = int32(1)
	goto L9
L11:
	;
	v97 = int32(0)
	goto L9
L12:
	;
	goto L6
L13:
	;
	v3092 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3062)), 0, 4)))
	m.G0 = v3064 + int32(1952)
	if base.F64_lt(v3091, float64(0)) != 0 {
		goto L628
	} else {
		goto L629
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v3038
	v3057 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3029)), 1928, 8)))
	if v130 != 0 {
		goto L625
	} else {
		goto L626
	}
L15:
	;
	v955 = base.F64_convert_i32_u(v657)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = v955
	v957 = int32(16)
	if v957 <= v663 {
		goto L155
	} else {
		goto L156
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v922
	v3062 = v924
	v3064 = v926
	v3091 = float64(0)
	goto L13
L17:
	;
	v135 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
	if v135 != int32(48) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v214 = v34 + int32(1864)
	v222 = v196
	v224 = v4
	v225 = v4
	v226 = int32(0)
	goto L32
L19:
	;
	v185 = v106
	v196 = v106
	goto L18
L20:
	;
	goto L21
L21:
	;
	v139 = v106 + int32(1)
	if base.Ui32(v36) <= base.Ui32(v139) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v3027 = l2
	v3029 = v34
	v3038 = v36
	goto L14
L23:
	;
	goto L24
L24:
	;
	v146 = v106 + int32(1)
	v157 = v139
	goto L25
L25:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
	if v174 != int32(48) {
		v185 = v146
		v196 = v157
		goto L18
	} else {
		goto L27
	}
L26:
	;
	v3027 = l2
	v3029 = v34
	v3038 = v36
	goto L14
L27:
	;
	v177 = int32(1)
	v180 = v157 + v177
	if base.Ui32(v180) < base.Ui32(v36) {
		v146 = v146 + v177
		v157 = v180
		goto L25
	} else {
		goto L28
	}
L28:
	;
	goto L26
L29:
	;
	if v135 == int32(48) {
		v3027 = l2
		v3029 = v34
		v3038 = v902
		goto L14
	} else {
		goto L153
	}
L30:
	;
	v680 = int32(0)
	if v661&int32(-33) != int32(69) {
		goto L109
	} else {
		goto L110
	}
L31:
	;
	v656 = v643
	v657 = v644
	v658 = v645
	v659 = v642
	v661 = v247
	v662 = v196
	v663 = v645
	v668 = v4
	v679 = int32(0)
	goto L30
L32:
	;
	v247 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 1))))
	if base.Ui32((v247-int32(48))&int32(255)) <= base.Ui32(int32(9)) {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v275 = int32(46)
	if v247 != v275 {
		v642 = v222
		v643 = v224
		v644 = v225
		v645 = v226
		goto L31
	} else {
		goto L43
	}
L34:
	;
	if base.Ui32(v226) <= base.Ui32(int32(8)) {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	v270 = int32(1)
	v271 = v226 + v270
	v273 = v222 + v270
	if base.Ui32(v273) < base.Ui32(v36) {
		v222 = v273
		v224 = v268
		v225 = v269
		v226 = v271
		goto L32
	} else {
		goto L42
	}
L38:
	;
	v268 = v224
	v269 = v225*int32(10) + v247 - int32(48)
	goto L37
L39:
	;
	goto L40
L40:
	;
	if base.Ui32(int32(15)) < base.Ui32(v226) {
		v268 = v224
		v269 = v225
		goto L37
	} else {
		goto L41
	}
L41:
	;
	v268 = v224*int32(10) + v247 - int32(48)
	v269 = v225
	goto L37
L42:
	;
	v642 = v273
	v643 = v268
	v644 = v269
	v645 = v271
	goto L31
L43:
	;
	v279 = v222 + int32(1)
	if v226 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	v371 = v367
	v376 = v224
	v377 = v225
	v379 = v347
	v380 = v4
	v381 = v349
	v384 = v352
	v385 = v275
	v387 = v355
	goto L58
L45:
	;
	v346 = v226
	v347 = v279
	v349 = v247
	v352 = v226
	v355 = v4
	v359 = v196
	v367 = int32(0)
	goto L44
L46:
	;
	goto L47
L47:
	;
	if base.Ui32(v36) <= base.Ui32(v279) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v889 = l0
	v902 = v279
	v909 = v4
	goto L29
L49:
	;
	goto L50
L50:
	;
	v304 = int32(1)
	goto L51
L51:
	;
	v316 = v222 + v304
	v317 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 1))))
	if v317 == int32(48) {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v324 = base.I32_extend8_s(v317)
	v325 = int32(0)
	v327 = v304 - int32(1)
	if base.Ui32(int32(9)) <= base.Ui32((v317-int32(49))&int32(255)) {
		v656 = v224
		v657 = v225
		v658 = v325
		v659 = v316
		v661 = v324
		v662 = v196
		v663 = v4
		v668 = v327
		v679 = v325
		goto L30
	} else {
		goto L57
	}
L53:
	;
	v321 = v304 + int32(1)
	if base.Ui32(v222+v321) < base.Ui32(v36) {
		v304 = v321
		goto L51
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	goto L52
L56:
	;
	v3027 = l2
	v3029 = v34
	v3038 = v196 + (v36 - v185)
	goto L14
L57:
	;
	v346 = v325
	v347 = v316
	v349 = v324
	v352 = v4
	v355 = v327
	v359 = v316
	v367 = int32(1)
	goto L44
L58:
	;
	if v371 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	if int32(29) < v384 {
		goto L64
	} else {
		goto L65
	}
L61:
	;
	if base.Ui32(v36) <= base.Ui32(v379) {
		goto L104
	} else {
		goto L105
	}
L63:
	;
	v371 = int32(0)
	v376 = v607
	v377 = v608
	v379 = v379 + int32(1)
	v380 = v611
	v384 = v615
	v385 = v616
	v387 = v618
	goto L58
L64:
	;
	v607 = v376
	v608 = v377
	v611 = v380
	v615 = v384
	v616 = v381
	v618 = v387
	goto L63
L65:
	;
	goto L66
L66:
	;
	v402 = v380 + int32(1)
	v404 = v381 - int32(48)
	if v404 == int32(0) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v607 = v376
	v608 = v377
	v611 = v402
	v615 = v384
	v616 = int32(0)
	v618 = v387
	goto L63
L68:
	;
	goto L69
L69:
	;
	v408 = v402 + v387
	if v380 <= int32(0) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v561 = v376
	v562 = v377
	v584 = v384
	goto L72
L71:
	;
	if v380 == int32(1) {
		goto L75
	} else {
		goto L76
	}
L72:
	;
	v586 = v584 + int32(1)
	if v584 <= int32(8) {
		goto L100
	} else {
		goto L101
	}
L73:
	;
	v561 = v529
	v562 = v530
	v584 = v380 + v384
	goto L72
L74:
	;
	if v481 < int32(9) {
		goto L94
	} else {
		goto L95
	}
L75:
	;
	v481 = v384
	v486 = v376
	v487 = v377
	goto L74
L76:
	;
	goto L77
L77:
	;
	v420 = v384
	v423 = v380 & int32(2147483646)
	v425 = v376
	v426 = v377
	goto L78
L78:
	;
	if v420 < int32(9) {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	if v380&int32(1) == int32(0) {
		v529 = v471
		v530 = v457
		goto L73
	} else {
		goto L93
	}
L80:
	;
	v452 = v426 * int32(10)
	goto L82
L81:
	;
	v452 = v426
	goto L82
L82:
	;
	if v420 < int32(8) {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v457 = v452 * int32(10)
	goto L85
L84:
	;
	v457 = v452
	goto L85
L85:
	;
	if base.Ui32(v420-int32(16)) < base.Ui32(int32(-7)) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v464 = v425
	goto L88
L87:
	;
	v464 = v425 * int32(10)
	goto L88
L88:
	;
	if base.Ui32(v420-int32(15)) < base.Ui32(int32(-7)) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v471 = v464
	goto L91
L90:
	;
	v471 = v464 * int32(10)
	goto L91
L91:
	;
	v472 = int32(2)
	v473 = v420 + v472
	v475 = v423 - v472
	if v475 != 0 {
		v420 = v473
		v423 = v475
		v425 = v471
		v426 = v457
		goto L78
	} else {
		goto L92
	}
L92:
	;
	goto L79
L93:
	;
	v481 = v473
	v486 = v471
	v487 = v457
	goto L74
L94:
	;
	v513 = v487 * int32(10)
	goto L96
L95:
	;
	v513 = v487
	goto L96
L96:
	;
	if base.Ui32(v481-int32(16)) < base.Ui32(int32(-7)) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v520 = v486
	goto L99
L98:
	;
	v520 = v486 * int32(10)
	goto L99
L99:
	;
	v529 = v520
	v530 = v513
	goto L73
L100:
	;
	v607 = v561
	v608 = v562*int32(10) + v404
	v611 = int32(0)
	v615 = v586
	v616 = v404
	v618 = v408
	goto L63
L101:
	;
	goto L102
L102:
	;
	v593 = int32(0)
	if base.Ui32(int32(15)) < base.Ui32(v584) {
		v607 = v561
		v608 = v562
		v611 = v593
		v615 = v586
		v616 = v404
		v618 = v408
		goto L63
	} else {
		goto L103
	}
L103:
	;
	v607 = v561*int32(10) + v404
	v608 = v562
	v611 = v593
	v615 = v586
	v616 = v404
	v618 = v408
	goto L63
L104:
	;
	v656 = v376
	v657 = v377
	v658 = v346
	v659 = v379
	v661 = v385
	v662 = v359
	v663 = v384
	v668 = v380
	v679 = v387
	goto L30
L105:
	;
	goto L106
L106:
	;
	v634 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v634-int32(48))&int32(255)) {
		v656 = v376
		v657 = v377
		v658 = v346
		v659 = v379
		v661 = v634
		v662 = v359
		v663 = v384
		v668 = v380
		v679 = v387
		goto L30
	} else {
		goto L107
	}
L107:
	;
	v371 = int32(1)
	v381 = v634
	goto L58
L108:
	;
	if v663 != 0 {
		goto L15
	} else {
		goto L152
	}
L109:
	;
	v869 = l0
	v870 = v680
	v871 = v659
	goto L108
L110:
	;
	if base.Ui32(v36) <= base.Ui32(v659) {
		goto L109
	} else {
		goto L111
	}
L111:
	;
	if v135 == int32(48) {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v690 = int32(1)
	v692 = v659 + v690
	if base.Ui32(v36) <= base.Ui32(v692) {
		v701 = v692
		v702 = v690
		goto L116
	} else {
		goto L117
	}
L113:
	;
	if v663 != 0 {
		goto L112
	} else {
		goto L114
	}
L114:
	;
	if v668 == int32(0) {
		v922 = l0
		v924 = l2
		v926 = v34
		goto L16
	} else {
		goto L115
	}
L115:
	;
	goto L112
L116:
	;
	if base.Ui32(v36) <= base.Ui32(v701) {
		goto L120
	} else {
		goto L121
	}
L117:
	;
	v694 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 1))))
	switch v694 - int32(43) {
	case 0:
		v698 = v690
		goto L118
	default:
		v701 = v692
		v702 = v690
		goto L116
	case 2:
		goto L119
	}
L118:
	;
	v701 = v659 + int32(2)
	v702 = v698
	goto L116
L119:
	;
	v698 = int32(0)
	goto L118
L120:
	;
	v869 = v659
	v870 = v680
	v871 = v659
	goto L108
L121:
	;
	goto L122
L122:
	;
	v704 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v701)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v704-int32(48))&int32(255)) {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v869 = v659
	v870 = v680
	v871 = v659
	goto L108
L124:
	;
	goto L125
L125:
	;
	v717 = v701
	v724 = v701
	goto L127
L126:
	;
	if base.Ui32(int32(8)) < base.Ui32((v742-int32(49))&int32(255)) {
		v869 = v659
		v870 = v680
		v871 = v724
		goto L108
	} else {
		goto L131
	}
L127:
	;
	v742 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 0, 1))))
	if v742 != int32(48) {
		goto L126
	} else {
		goto L129
	}
L128:
	;
	v869 = v659
	v870 = v680
	v871 = v36
	goto L108
L129:
	;
	v745 = int32(1)
	v748 = v724 + v745
	if v748 != v36 {
		v717 = v717 + v745
		v724 = v748
		goto L127
	} else {
		goto L130
	}
L130:
	;
	goto L128
L131:
	;
	v759 = (v742 - int32(48)) & int32(255)
	v762 = v724 + int32(1)
	if base.Ui32(v762) < base.Ui32(v36) {
		goto L132
	} else {
		goto L133
	}
L132:
	;
	v764 = v759
	v777 = v762
	goto L136
L133:
	;
	v832 = v762
	v850 = v759
	goto L134
L134:
	;
	if int32(8) < v832-v717 {
		goto L146
	} else {
		goto L147
	}
L135:
	;
	v815 = int32(19999)
	if v815 <= v813 {
		goto L143
	} else {
		goto L144
	}
L136:
	;
	v795 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 1))))
	if base.Ui32(int32(9)) < base.Ui32((v795-int32(48))&int32(255)) {
		v813 = v764
		v814 = v777
		goto L135
	} else {
		goto L138
	}
L137:
	;
	v813 = v809
	v814 = v36
	goto L135
L138:
	;
	if v764 < int32(19999) {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v809 = v764*int32(10) + v795 - int32(48)
	goto L141
L140:
	;
	v809 = v764
	goto L141
L141:
	;
	v811 = v777 + int32(1)
	if base.Ui32(v811) < base.Ui32(v36) {
		v764 = v809
		v777 = v811
		goto L136
	} else {
		goto L142
	}
L142:
	;
	goto L137
L143:
	;
	v818 = v815
	goto L145
L144:
	;
	v818 = v813
	goto L145
L145:
	;
	v832 = v814
	v850 = v818
	goto L134
L146:
	;
	v854 = int32(19999)
	goto L148
L147:
	;
	v854 = v850
	goto L148
L148:
	;
	if v702 != 0 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v857 = v854
	goto L151
L150:
	;
	v857 = int32(0) - v854
	goto L151
L151:
	;
	v869 = v659
	v870 = v857
	v871 = v832
	goto L108
L152:
	;
	v889 = v869
	v902 = v871
	v909 = v668
	goto L29
L153:
	;
	if v909 != 0 {
		v3027 = l2
		v3029 = v34
		v3038 = v902
		goto L14
	} else {
		goto L154
	}
L154:
	;
	v922 = v889
	v924 = l2
	v926 = v34
	goto L16
L155:
	;
	v960 = v957
	goto L157
L156:
	;
	v960 = v663
	goto L157
L157:
	;
	v961 = v870 - v679
	if int32(10) <= v663 {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	v1016 = v961 + (v663 - v960)
	if int32(0) < v1016 {
		goto L184
	} else {
		goto L185
	}
L159:
	;
	v968 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v960<<(uint(int32(3))%32)+int32(8965688))), 0, 8)))
	v971 = base.F64_add(base.F64_mul(v968, v955), base.F64_convert_i32_u(v656))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = v971
	if base.Ui32(int32(15)) < base.Ui32(v663) {
		v1014 = v971
		goto L158
	} else {
		goto L162
	}
L160:
	;
	v975 = v955
	goto L161
L161:
	;
	if v679 == v870 {
		v3027 = l2
		v3029 = v34
		v3038 = v871
		goto L14
	} else {
		goto L163
	}
L162:
	;
	v975 = v971
	goto L161
L163:
	;
	if int32(0) < v961 {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	if base.Ui32(v961) <= base.Ui32(int32(22)) {
		goto L167
	} else {
		goto L168
	}
L165:
	;
	goto L166
L166:
	;
	if base.Ui32(v961) < base.Ui32(int32(-22)) {
		v1014 = v975
		goto L158
	} else {
		goto L171
	}
L167:
	;
	v983 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v961<<(uint(int32(3))%32))), 8965760, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = base.F64_mul(v975, v983)
	v3027 = l2
	v3029 = v34
	v3038 = v871
	goto L14
L168:
	;
	goto L169
L169:
	;
	if int32(37)-v663 < v961 {
		v1014 = v975
		goto L158
	} else {
		goto L170
	}
L170:
	;
	v990 = int32(15) - v663
	v991 = int32(3)
	v993 = int32(8965760)
	v995 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v990<<(uint(v991)%32)+v993)), 0, 8)))
	v1002 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v961-v990)<<(uint(v991)%32)+v993)), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = base.F64_mul(base.F64_mul(v975, v995), v1002)
	v3027 = l2
	v3029 = v34
	v3038 = v871
	goto L14
L171:
	;
	v1011 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(8965760)-v961<<(uint(int32(3))%32))), 0, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = base.F64_div(v975, v1011)
	v3027 = l2
	v3029 = v34
	v3038 = v871
	goto L14
L172:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(61)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = int64(9218868437227405312)
	v3027 = l2
	v3029 = v34
	v3038 = v871
	goto L14
L173:
	;
	v2839 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1860, 4)))
	v2841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1852, 4)))
	if base.B2i32(base.Ui32(v1809) < base.Ui32(v2839))&base.B2i32(base.Ui32(v2841) <= base.Ui32(v1809)) == int32(0) {
		goto L582
	} else {
		goto L583
	}
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(61)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = int64(9218868437227405312)
	if v1592 == int32(0) {
		v3027 = l2
		v3029 = v34
		v3038 = v871
		goto L14
	} else {
		goto L580
	}
L175:
	;
	v2798 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = base.F64_mul(v2798, float64(1.232595164407831e-32))
	v2808 = v2767
	goto L173
L176:
	;
	if v1296 == int32(0) {
		v2808 = v2734
		goto L173
	} else {
		goto L579
	}
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 4))) = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1932, 4))) = v2701 - int32(1)
	v2734 = v2698
	goto L176
L178:
	;
	v2632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 4)))
	if v1837|v2632 != 0 {
		v2734 = v1835
		goto L176
	} else {
		goto L557
	}
L179:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = int64(0)
	if v1592 != 0 {
		v2808 = v1835
		goto L173
	} else {
		goto L556
	}
L180:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = int64(0)
	v3027 = l2
	v3029 = v34
	v3038 = v871
	goto L14
L181:
	;
	if v658 != 0 {
		goto L230
	} else {
		goto L231
	}
L182:
	;
	v1296 = int32(0)
	goto L181
L183:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1932, 4))) = v1131 + int32(55574528)
	goto L182
L184:
	;
	v1020 = v1016 & int32(15)
	if v1020 != 0 {
		goto L187
	} else {
		goto L188
	}
L185:
	;
	goto L186
L186:
	;
	v1140 = int32(0)
	if v1140 <= v1016 {
		v1296 = v1140
		goto L181
	} else {
		goto L203
	}
L187:
	;
	v1023 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1020<<(uint(int32(3))%32))), 8965760, 8)))
	v1024 = base.F64_mul(v1014, v1023)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = v1024
	v1026 = v1024
	goto L189
L188:
	;
	v1026 = v1014
	goto L189
L189:
	;
	v1028 = v1016 & int32(2147483632)
	if v1028 == int32(0) {
		goto L182
	} else {
		goto L190
	}
L190:
	;
	if base.Ui32(int32(309)) <= base.Ui32(v1028) {
		goto L172
	} else {
		goto L191
	}
L191:
	;
	v1033 = int32(0)
	if base.Ui32(int32(32)) <= base.Ui32(v1016) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	v1042 = int32(base.Ui32(v1016) >> (uint(int32(4)) % 32))
	v1044 = int32(8965952)
	v1045 = v1033
	v1046 = v1026
	goto L195
L193:
	;
	v1089 = v1033
	v1090 = v1026
	goto L194
L194:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = v1090
	v1116 = int64(32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1932, 4))) = base.I32_wrap_i64(int64(base.Ui64(base.I64_reinterpret_f64(v1090))>>(uint(v1116)%64))) - int32(55574528)
	v1124 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1089<<(uint(int32(3))%32))), 8965952, 8)))
	v1125 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8)))
	v1126 = base.F64_mul(v1124, v1125)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = v1126
	v1131 = base.I32_wrap_i64(int64(base.Ui64(base.I64_reinterpret_f64(v1126)) >> (uint(v1116) % 64)))
	v1133 = v1131 & int32(2146435072)
	if base.Ui32(int32(2090860544)) < base.Ui32(v1133) {
		goto L172
	} else {
		goto L201
	}
L195:
	;
	if v1042&int32(1) != 0 {
		goto L197
	} else {
		goto L198
	}
L196:
	;
	v1089 = v1078
	v1090 = v1074
	goto L194
L197:
	;
	v1072 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1044)), 0, 8)))
	v1074 = base.F64_mul(v1046, v1072)
	goto L199
L198:
	;
	v1074 = v1046
	goto L199
L199:
	;
	v1077 = int32(1)
	v1078 = v1045 + v1077
	if base.Ui32(int32(3)) < base.Ui32(v1042) {
		v1042 = int32(base.Ui32(v1042) >> (uint(v1077) % 32))
		v1044 = v1044 + int32(8)
		v1045 = v1078
		v1046 = v1074
		goto L195
	} else {
		goto L200
	}
L200:
	;
	goto L196
L201:
	;
	if base.Ui32(v1133) < base.Ui32(int32(2089811969)) {
		goto L183
	} else {
		goto L202
	}
L202:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = int64(9218868437227405311)
	goto L182
L203:
	;
	v1144 = int32(0) - v1016
	v1146 = v1144 & int32(15)
	if v1146 != 0 {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v1149 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1146<<(uint(int32(3))%32))), 8965760, 8)))
	v1150 = base.F64_div(v1014, v1149)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = v1150
	v1152 = v1150
	goto L206
L205:
	;
	v1152 = v1014
	goto L206
L206:
	;
	v1154 = int32(base.Ui32(v1144) >> (uint(int32(4)) % 32))
	if v1154 == int32(0) {
		v1296 = v1140
		goto L181
	} else {
		goto L207
	}
L207:
	;
	if base.Ui32(int32(511)) < base.Ui32(v1144) {
		goto L180
	} else {
		goto L208
	}
L208:
	;
	v1163 = v1154
	v1165 = int32(8966000)
	v1167 = v1152
	goto L209
L209:
	;
	if v1163&int32(1) != 0 {
		goto L211
	} else {
		goto L212
	}
L210:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = v1195
	v1202 = base.B2i32(base.Ui32(v1144) < base.Ui32(int32(256)))
	if base.Ui32(v1144) < base.Ui32(int32(256)) {
		goto L215
	} else {
		goto L216
	}
L211:
	;
	v1193 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1165)), 0, 8)))
	v1195 = base.F64_mul(v1167, v1193)
	goto L213
L212:
	;
	v1195 = v1167
	goto L213
L213:
	;
	v1199 = int32(base.Ui32(v1163) >> (uint(int32(1)) % 32))
	if v1199 != 0 {
		v1163 = v1199
		v1165 = v1165 + int32(8)
		v1167 = v1195
		goto L209
	} else {
		goto L214
	}
L214:
	;
	goto L210
L215:
	;
	v1238 = v1195
	goto L217
L216:
	;
	v1203 = base.I64_reinterpret_f64(v1195)
	v1206 = base.I32_wrap_i64(int64(base.Ui64(v1203) >> (uint(int64(32)) % 64)))
	v1210 = int32(base.Ui32(v1206)>>(uint(int32(20))%32)) & int32(2047)
	if base.Ui32(int32(106)) < base.Ui32(v1210) {
		goto L218
	} else {
		goto L219
	}
L217:
	;
	if base.F64_eq(v1238, float64(0)) != 0 {
		goto L180
	} else {
		goto L226
	}
L218:
	;
	v1234 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8)))
	v1238 = v1234
	goto L217
L219:
	;
	if base.Ui32(v1210) <= base.Ui32(int32(75)) {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 4))) = int32(0)
	if base.Ui32(v1210) <= base.Ui32(int32(54)) {
		goto L223
	} else {
		goto L224
	}
L221:
	;
	goto L222
L222:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 4))) = base.I32_wrap_i64(v1203) & (int32(-1) << (uint(int32(107)-v1210) % 32))
	goto L218
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1932, 4))) = int32(57671680)
	goto L218
L224:
	;
	goto L225
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1932, 4))) = int32(-1) << (uint(int32(75)-v1210) % 32) & v1206
	goto L218
L226:
	;
	if base.Ui32(v1144) < base.Ui32(int32(256)) {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v1243 = int32(0)
	goto L229
L228:
	;
	v1243 = int32(106)
	goto L229
L229:
	;
	v1296 = v1243
	goto L181
L230:
	;
	v1310 = v658
	goto L232
L231:
	;
	v1310 = v663
	goto L232
L232:
	;
	v1314 = base.I32_div_s(v663+int32(8), int32(9))
	if v663 < int32(10) {
		v1367 = int32(0)
		goto L234
	} else {
		goto L235
	}
L233:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1425)), 20, 4))) = v657
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1425)), 12, 8))) = int64(4294967296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1425)), 0, 4))) = v1425 + int32(20)
	if int32(10) <= v1310 {
		goto L248
	} else {
		goto L249
	}
L234:
	;
	v1403 = int32(4)<<(uint(v1367)%32) + int32(20)
	if v1403 <= int32(1840) {
		goto L242
	} else {
		goto L243
	}
L235:
	;
	v1323 = int32(-1)
	v1325 = v214
	v1330 = int32(1)
	goto L236
L236:
	;
	v1352 = v1325 + int32(4)
	v1353 = int32(1)
	v1354 = v1323 + v1353
	v1356 = v1330 << (uint(v1353) % 32)
	if v1356 < v1314 {
		v1323 = v1354
		v1325 = v1352
		v1330 = v1356
		goto L236
	} else {
		goto L238
	}
L237:
	;
	v1359 = v1323 + int32(2)
	if base.Ui32(int32(14)) < base.Ui32(v1354) {
		v1367 = v1359
		goto L234
	} else {
		goto L239
	}
L238:
	;
	goto L237
L239:
	;
	v1362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1352)), 0, 4)))
	if v1362 == int32(0) {
		v1367 = v1359
		goto L234
	} else {
		goto L240
	}
L240:
	;
	v1365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1362)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1352)), 0, 4))) = v1365
	v1425 = v1362
	goto L233
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1412)), 8, 4))) = int32(1) << (uint(v1367) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1412)), 4, 4))) = v1367
	v1425 = v1412
	goto L233
L242:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1856, 4))) = v34 + v1403
	v1412 = v34
	goto L241
L243:
	;
	goto L244
L244:
	;
	v1408 = F___wrap_malloc(m, v1403)
	mBase = m.M
	v1411 = m.ExcPending
	if v1411 != 0 {
		goto L245
	} else {
		goto L246
	}
L245:
	;
	return float64(0)
L246:
	;
	v1412 = v1408
	goto L241
L247:
	;
	if v1514 < v663 {
		goto L255
	} else {
		goto L256
	}
L248:
	;
	v1461 = v662 + int32(10)
	v1463 = v1310 - int32(9)
	v1468 = v1425
	goto L251
L249:
	;
	goto L250
L250:
	;
	v1509 = v662 + int32(10)
	v1514 = int32(9)
	v1516 = v1425
	goto L247
L251:
	;
	v1489 = int32(1)
	v1490 = v1461 + v1489
	v1494 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1461-v1489)), 0, 1))))
	v1499 = F_multadd(m, v1468, int32(10), v1494-int32(48), v34+int32(1852))
	mBase = m.M
	v1500 = m.ExcPending
	if v1500 != 0 {
		goto L245
	} else {
		goto L253
	}
L252:
	;
	v1509 = v1490
	v1514 = v1310
	v1516 = v1499
	goto L247
L253:
	;
	v1502 = v1463 - int32(1)
	if v1502 != 0 {
		v1461 = v1490
		v1463 = v1502
		v1468 = v1499
		goto L251
	} else {
		goto L254
	}
L254:
	;
	goto L252
L255:
	;
	v1542 = v1509
	v1544 = v663 - v1514
	v1549 = v1516
	goto L258
L256:
	;
	v1592 = v1516
	goto L257
L257:
	;
	v1613 = int32(0)
	v1617 = base.B2i32(v1613 <= v961)
	if v1613 <= v961 {
		goto L262
	} else {
		goto L263
	}
L258:
	;
	v1571 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1542)), 0, 1))))
	v1576 = F_multadd(m, v1549, int32(10), v1571-int32(48), v34+int32(1852))
	mBase = m.M
	v1577 = m.ExcPending
	if v1577 != 0 {
		goto L245
	} else {
		goto L260
	}
L259:
	;
	v1592 = v1576
	goto L257
L260:
	;
	v1578 = int32(1)
	v1581 = v1544 - v1578
	if v1581 != 0 {
		v1542 = v1542 + v1578
		v1544 = v1581
		v1549 = v1576
		goto L258
	} else {
		goto L261
	}
L261:
	;
	goto L259
L262:
	;
	v1618 = v1613
	goto L264
L263:
	;
	v1618 = v1613 - v961
	goto L264
L264:
	;
	if v1613 <= v961 {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	v1622 = v961
	goto L267
L266:
	;
	v1622 = int32(0)
	goto L267
L267:
	;
	goto L268
L268:
	;
	v1655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 4, 4)))
	if int32(15) < v1655 {
		goto L271
	} else {
		goto L272
	}
L270:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1687)), 12, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1687)), 0, 4))) = v1687 + int32(20)
	v1693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 16, 4)))
	v1697 = v1693<<(uint(int32(2))%32) + int32(8)
	if v1697 != 0 {
		goto L279
	} else {
		goto L280
	}
L271:
	;
	v1670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1856, 4)))
	v1674 = int32(4)<<(uint(v1655)%32) + int32(20)
	v1675 = v1670 + v1674
	v1676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1860, 4)))
	if base.Ui32(v1675) <= base.Ui32(v1676) {
		goto L275
	} else {
		goto L276
	}
L272:
	;
	v1660 = v214 + v1655<<(uint(int32(2))%32)
	v1661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660)), 0, 4)))
	if v1661 == int32(0) {
		goto L271
	} else {
		goto L273
	}
L273:
	;
	v1664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1661)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1660)), 0, 4))) = v1664
	v1687 = v1661
	goto L270
L274:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1681)), 8, 4))) = int32(1) << (uint(v1655) % 32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1681)), 4, 4))) = v1655
	v1687 = v1681
	goto L270
L275:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1856, 4))) = v1675
	v1681 = v1670
	goto L274
L276:
	;
	goto L277
L277:
	;
	v1679 = F___wrap_malloc(m, v1674)
	mBase = m.M
	v1680 = m.ExcPending
	if v1680 != 0 {
		goto L245
	} else {
		goto L278
	}
L278:
	;
	v1681 = v1679
	goto L274
L279:
	;
	base.MemoryCopy(m, v1687+int32(12), v1592+int32(12), v1697)
	goto L281
L280:
	;
	goto L281
L281:
	;
	v1709 = F_d2b(m, v34+int32(1928), v34+int32(1940), v34+int32(1936), v34+int32(1852))
	mBase = m.M
	v1710 = m.ExcPending
	if v1710 != 0 {
		goto L245
	} else {
		goto L282
	}
L282:
	;
	v1711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1868, 4)))
	if v1711 != 0 {
		goto L284
	} else {
		goto L285
	}
L283:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 0, 4))) = v1727 + int32(20)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 12, 8))) = int64(4294967296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 20, 4))) = int32(1)
	v1735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1940, 4)))
	v1736 = v1735 - v1296
	v1740 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1936, 4)))
	if v1736+v1740 < int32(-1021) {
		goto L292
	} else {
		goto L293
	}
L284:
	;
	v1712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1711)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1868, 4))) = v1712
	v1727 = v1711
	goto L283
L285:
	;
	goto L286
L286:
	;
	v1714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1856, 4)))
	v1716 = v1714 + int32(28)
	v1717 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1860, 4)))
	if base.Ui32(v1716) <= base.Ui32(v1717) {
		goto L288
	} else {
		goto L289
	}
L287:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1723)), 4, 8))) = int64(8589934593)
	v1727 = v1723
	goto L283
L288:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1856, 4))) = v1716
	v1723 = v1714
	goto L287
L289:
	;
	goto L290
L290:
	;
	v1721 = F___wrap_malloc(m, int32(28))
	mBase = m.M
	v1722 = m.ExcPending
	if v1722 != 0 {
		goto L245
	} else {
		goto L291
	}
L291:
	;
	v1723 = v1721
	goto L287
L292:
	;
	v1745 = v1736 + int32(1075)
	goto L294
L293:
	;
	v1745 = int32(54) - v1740
	goto L294
L294:
	;
	v1746 = int32(0)
	v1748 = base.B2i32(v1746 <= v1735)
	if v1746 <= v1735 {
		goto L295
	} else {
		goto L296
	}
L295:
	;
	v1749 = v1735
	goto L297
L296:
	;
	v1749 = v1746
	goto L297
L297:
	;
	v1750 = v1749 + v1618
	v1751 = v1745 + v1750
	if v1746 <= v1735 {
		goto L298
	} else {
		goto L299
	}
L298:
	;
	v1753 = int32(0)
	goto L300
L299:
	;
	v1753 = v1735
	goto L300
L300:
	;
	v1755 = v1296 + v1622 - v1753 + v1745
	if v1751 < v1755 {
		goto L301
	} else {
		goto L302
	}
L301:
	;
	v1757 = v1751
	goto L303
L302:
	;
	v1757 = v1755
	goto L303
L303:
	;
	if v1757 < v1750 {
		goto L304
	} else {
		goto L305
	}
L304:
	;
	v1759 = v1757
	goto L306
L305:
	;
	v1759 = v1750
	goto L306
L306:
	;
	v1760 = int32(0)
	if v1760 < v1759 {
		goto L307
	} else {
		goto L308
	}
L307:
	;
	v1763 = v1759
	goto L309
L308:
	;
	v1763 = v1760
	goto L309
L309:
	;
	v1764 = v1751 - v1763
	if v1618 == int32(0) {
		goto L311
	} else {
		goto L312
	}
L310:
	;
	if int32(0) < v1764 {
		goto L326
	} else {
		goto L327
	}
L311:
	;
	v1801 = v1727
	v1802 = v1709
	goto L310
L312:
	;
	goto L313
L313:
	;
	v1769 = F_pow5mult(m, v1727, v1618, v34+int32(1852))
	mBase = m.M
	v1770 = m.ExcPending
	if v1770 != 0 {
		goto L245
	} else {
		goto L314
	}
L314:
	;
	v1773 = F_mult(m, v1769, v1709, v34+int32(1852))
	mBase = m.M
	v1774 = m.ExcPending
	if v1774 != 0 {
		goto L245
	} else {
		goto L315
	}
L315:
	;
	v1775 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1852, 4)))
	if base.Ui32(v1775) <= base.Ui32(v1709) {
		goto L317
	} else {
		goto L318
	}
L316:
	;
	v1791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1709)), 4, 4)))
	if int32(15) < v1791 {
		v1801 = v1769
		v1802 = v1773
		goto L310
	} else {
		goto L325
	}
L317:
	;
	v1777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1860, 4)))
	if base.Ui32(v1709) < base.Ui32(v1777) {
		goto L316
	} else {
		goto L320
	}
L318:
	;
	goto L319
L319:
	;
	if v1709 == int32(0) {
		goto L322
	} else {
		goto L323
	}
L320:
	;
	goto L319
L321:
	;
	v1801 = v1769
	v1802 = v1773
	goto L310
L322:
	;
	F_dlfree(m, v1709)
	mBase = m.M
	goto L321
L323:
	;
	v1782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v1782 == int32(0) {
		goto L322
	} else {
		goto L324
	}
L324:
	;
	v1786 = F_malloc_usable_size(m, v1709)
	mBase = m.M
	v1789 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v1786))
	goto L322
L325:
	;
	v1796 = v214 + v1791<<(uint(int32(2))%32)
	v1797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1796)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1709)), 0, 4))) = v1797
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1796)), 0, 4))) = v1709
	v1801 = v1769
	v1802 = v1773
	goto L310
L326:
	;
	v1807 = F_lshift(m, v1802, v1764, v34+int32(1852))
	mBase = m.M
	v1808 = m.ExcPending
	if v1808 != 0 {
		goto L245
	} else {
		goto L329
	}
L327:
	;
	v1809 = v1802
	goto L328
L328:
	;
	v1810 = v1755 - v1763
	if int32(0) < v1622 {
		goto L330
	} else {
		goto L331
	}
L329:
	;
	v1809 = v1807
	goto L328
L330:
	;
	v1815 = F_pow5mult(m, v1687, v1622, v34+int32(1852))
	mBase = m.M
	v1816 = m.ExcPending
	if v1816 != 0 {
		goto L245
	} else {
		goto L333
	}
L331:
	;
	v1817 = v1687
	goto L332
L332:
	;
	v1818 = v1750 - v1763
	if int32(0) < v1810 {
		goto L334
	} else {
		goto L335
	}
L333:
	;
	v1817 = v1815
	goto L332
L334:
	;
	v1823 = F_lshift(m, v1817, v1810, v34+int32(1852))
	mBase = m.M
	v1824 = m.ExcPending
	if v1824 != 0 {
		goto L245
	} else {
		goto L337
	}
L335:
	;
	v1825 = v1817
	goto L336
L336:
	;
	if int32(0) < v1818 {
		goto L338
	} else {
		goto L339
	}
L337:
	;
	v1825 = v1823
	goto L336
L338:
	;
	v1830 = F_lshift(m, v1801, v1818, v34+int32(1852))
	mBase = m.M
	v1831 = m.ExcPending
	if v1831 != 0 {
		goto L245
	} else {
		goto L341
	}
L339:
	;
	v1832 = v1801
	goto L340
L340:
	;
	v1835 = F_diff(m, v1809, v1825, v34+int32(1852))
	mBase = m.M
	v1836 = m.ExcPending
	if v1836 != 0 {
		goto L245
	} else {
		goto L342
	}
L341:
	;
	v1832 = v1830
	goto L340
L342:
	;
	v1837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1835)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1835)), 12, 4))) = int32(0)
	v1840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1835)), 16, 4)))
	v1841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1832)), 16, 4)))
	v1842 = v1840 - v1841
	if v1840 == v1841 {
		goto L344
	} else {
		goto L345
	}
L343:
	;
	v2002 = int32(0)
	v2013 = v1974 + v1840<<(uint(int32(2))%32)
	v2015 = v2013 - int32(4)
	v2016 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2015)), 0, 4)))
	v2018 = base.B2i32(base.Ui32(v2016) < base.Ui32(int32(65536)))
	if base.Ui32(v2016) < base.Ui32(int32(65536)) {
		goto L373
	} else {
		goto L374
	}
L344:
	;
	v1846 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1832)), 0, 4)))
	v1847 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1835)), 0, 4)))
	v1851 = v1840 << (uint(int32(2)) % 32)
	goto L347
L345:
	;
	goto L346
L346:
	;
	if v1842 < int32(0) {
		goto L178
	} else {
		goto L371
	}
L347:
	;
	v1880 = int32(4)
	v1882 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1851+v1847-v1880)), 0, 4)))
	v1886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1851+v1846-v1880)), 0, 4)))
	if v1882 != v1886 {
		goto L349
	} else {
		goto L350
	}
L348:
	;
	v1893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1932, 4)))
	v1895 = v1893 & int32(1048575)
	v1896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 4)))
	if v1837 != 0 {
		goto L356
	} else {
		goto L357
	}
L349:
	;
	if base.Ui32(v1886) <= base.Ui32(v1882) {
		v1974 = v1847
		v1977 = v1846
		goto L343
	} else {
		goto L352
	}
L350:
	;
	goto L351
L351:
	;
	v1890 = v1851 - int32(4)
	if base.Ui32(v1847) < base.Ui32(v1847+v1890) {
		v1851 = v1890
		goto L347
	} else {
		goto L353
	}
L352:
	;
	goto L178
L353:
	;
	goto L348
L354:
	;
	if v1896&int32(1) == int32(0) {
		v2734 = v1835
		goto L176
	} else {
		goto L369
	}
L355:
	;
	if v1896&int32(1) == int32(0) {
		v2734 = v1835
		goto L176
	} else {
		goto L368
	}
L356:
	;
	if v1895 != int32(1048575) {
		goto L355
	} else {
		goto L359
	}
L357:
	;
	goto L358
L358:
	;
	if v1896|v1895 != 0 {
		goto L354
	} else {
		goto L364
	}
L359:
	;
	v1899 = int32(-1)
	if v1296 == int32(0) {
		v1912 = v1899
		goto L360
	} else {
		goto L361
	}
L360:
	;
	if v1896 != v1912 {
		goto L355
	} else {
		goto L363
	}
L361:
	;
	v1903 = v1893 & int32(2146435072)
	if base.Ui32(int32(111149056)) < base.Ui32(v1903) {
		v1912 = v1899
		goto L360
	} else {
		goto L362
	}
L362:
	;
	v1912 = int32(-1) << (uint(int32(107)-int32(base.Ui32(v1903)>>(uint(int32(20))%32))) % 32)
	goto L360
L363:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1932, 4))) = v1893&int32(2146435072) - int32(-1048576)
	v2734 = v1835
	goto L176
L364:
	;
	v1924 = v1893 & int32(2146435072)
	if v1296 == int32(0) {
		v2698 = v1835
		v2701 = v1924
		goto L177
	} else {
		goto L365
	}
L365:
	;
	if base.Ui32(int32(112197632)) < base.Ui32(v1924) {
		v2698 = v1835
		v2701 = v1924
		goto L177
	} else {
		goto L366
	}
L366:
	;
	if base.Ui32(int32(57671680)) < base.Ui32(v1924) {
		v2767 = v1835
		goto L175
	} else {
		goto L367
	}
L367:
	;
	goto L179
L368:
	;
	v1937 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = base.F64_add(v1937, base.F64_reinterpret_i64(base.I64_extend_i32_u(v1893&int32(2146435072)-int32(54525952))<<(uint(int64(32))%64)))
	v2734 = v1835
	goto L176
L369:
	;
	v1952 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8)))
	v1961 = base.F64_sub(v1952, base.F64_reinterpret_i64(base.I64_extend_i32_u(v1893&int32(2146435072)-int32(54525952))<<(uint(int64(32))%64)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = v1961
	if base.F64_ne(v1961, float64(0)) != 0 {
		v2734 = v1835
		goto L176
	} else {
		goto L370
	}
L370:
	;
	goto L179
L371:
	;
	v1967 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1832)), 0, 4)))
	v1968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1835)), 0, 4)))
	v1974 = v1968
	v1977 = v1967
	goto L343
L372:
	;
	v2117 = int32(0)
	v2128 = v1977 + v1841<<(uint(int32(2))%32)
	v2130 = v2128 - int32(4)
	v2131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2130)), 0, 4)))
	v2133 = base.B2i32(base.Ui32(v2131) < base.Ui32(int32(65536)))
	if base.Ui32(v2131) < base.Ui32(int32(65536)) {
		goto L420
	} else {
		goto L421
	}
L373:
	;
	v2019 = int32(16)
	goto L375
L374:
	;
	v2019 = v2002
	goto L375
L375:
	;
	if base.Ui32(v2016) < base.Ui32(int32(65536)) {
		goto L376
	} else {
		goto L377
	}
L376:
	;
	v2024 = v2016 << (uint(int32(16)) % 32)
	goto L378
L377:
	;
	v2024 = v2016
	goto L378
L378:
	;
	v2026 = base.B2i32(base.Ui32(v2024) < base.Ui32(int32(16777216)))
	if base.Ui32(v2024) < base.Ui32(int32(16777216)) {
		goto L379
	} else {
		goto L380
	}
L379:
	;
	v2027 = v2019 | int32(8)
	goto L381
L380:
	;
	v2027 = v2019
	goto L381
L381:
	;
	if base.Ui32(v2024) < base.Ui32(int32(16777216)) {
		goto L382
	} else {
		goto L383
	}
L382:
	;
	v2032 = v2024 << (uint(int32(8)) % 32)
	goto L384
L383:
	;
	v2032 = v2024
	goto L384
L384:
	;
	v2034 = base.B2i32(base.Ui32(v2032) < base.Ui32(int32(268435456)))
	if base.Ui32(v2032) < base.Ui32(int32(268435456)) {
		goto L385
	} else {
		goto L386
	}
L385:
	;
	v2035 = v2027 | int32(4)
	goto L387
L386:
	;
	v2035 = v2027
	goto L387
L387:
	;
	if base.Ui32(v2032) < base.Ui32(int32(268435456)) {
		goto L388
	} else {
		goto L389
	}
L388:
	;
	v2040 = v2032 << (uint(int32(4)) % 32)
	goto L390
L389:
	;
	v2040 = v2032
	goto L390
L390:
	;
	v2042 = base.B2i32(base.Ui32(v2040) < base.Ui32(int32(1073741824)))
	if base.Ui32(v2040) < base.Ui32(int32(1073741824)) {
		goto L391
	} else {
		goto L392
	}
L391:
	;
	v2043 = v2035 | int32(2)
	goto L393
L392:
	;
	v2043 = v2035
	goto L393
L393:
	;
	if base.Ui32(v2040) < base.Ui32(int32(1073741824)) {
		goto L394
	} else {
		goto L395
	}
L394:
	;
	v2049 = v2040 << (uint(int32(2)) % 32)
	goto L396
L395:
	;
	v2049 = v2040
	goto L396
L396:
	;
	if base.Ui32(v2049) < base.Ui32(int32(1073741824)) {
		goto L397
	} else {
		goto L398
	}
L397:
	;
	v2052 = int32(32)
	goto L399
L398:
	;
	v2052 = v2043 + int32(1)
	goto L399
L399:
	;
	if v2049 < int32(0) {
		goto L400
	} else {
		goto L401
	}
L400:
	;
	v2055 = v2043
	goto L402
L401:
	;
	v2055 = v2052
	goto L402
L402:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(1948))), 0, 4))) = int32(32) - v2055
	if base.Ui32(v2055) <= base.Ui32(int32(10)) {
		goto L404
	} else {
		goto L405
	}
L403:
	;
	v2114 = base.F64_reinterpret_i64(base.I64_extend_i32_u(v2103) | base.I64_extend_i32_u(v2099|int32(1072693248))<<(uint(int64(32))%64))
	goto L372
L404:
	;
	v2061 = int32(11) - v2055
	if base.Ui32(v1974) < base.Ui32(v2015) {
		goto L407
	} else {
		goto L408
	}
L405:
	;
	goto L406
L406:
	;
	if int32(2) <= v1840 {
		goto L410
	} else {
		goto L411
	}
L407:
	;
	v2066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2013-int32(8))), 0, 4)))
	v2067 = v2066
	goto L409
L408:
	;
	v2067 = int32(0)
	goto L409
L409:
	;
	v2099 = int32(base.Ui32(v2016) >> (uint(v2061) % 32))
	v2103 = v2016<<(uint(v2055+int32(21))%32) | int32(base.Ui32(v2067)>>(uint(v2061)%32))
	goto L403
L410:
	;
	v2077 = v2013 - int32(8)
	v2078 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2077)), 0, 4)))
	v2079 = v2078
	v2080 = v2077
	goto L412
L411:
	;
	v2079 = v2002
	v2080 = v2015
	goto L412
L412:
	;
	v2082 = v2055 - int32(11)
	if v2082 == int32(0) {
		goto L413
	} else {
		goto L414
	}
L413:
	;
	v2099 = v2016
	v2103 = v2079
	goto L403
L414:
	;
	goto L415
L415:
	;
	v2087 = int32(43) - v2055
	if base.Ui32(v1974) < base.Ui32(v2080) {
		goto L416
	} else {
		goto L417
	}
L416:
	;
	v2093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080-int32(4))), 0, 4)))
	v2094 = v2093
	goto L418
L417:
	;
	v2094 = int32(0)
	goto L418
L418:
	;
	v2099 = v2016<<(uint(v2082)%32) | int32(base.Ui32(v2079)>>(uint(v2087)%32))
	v2103 = v2079<<(uint(v2082)%32) | int32(base.Ui32(v2094)>>(uint(v2087)%32))
	goto L403
L419:
	;
	v2230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1948, 4)))
	v2231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1944, 4)))
	v2235 = v2230 - v2231 + v1842<<(uint(int32(5))%32)
	if int32(0) < v2235 {
		goto L467
	} else {
		goto L468
	}
L420:
	;
	v2134 = int32(16)
	goto L422
L421:
	;
	v2134 = v2117
	goto L422
L422:
	;
	if base.Ui32(v2131) < base.Ui32(int32(65536)) {
		goto L423
	} else {
		goto L424
	}
L423:
	;
	v2139 = v2131 << (uint(int32(16)) % 32)
	goto L425
L424:
	;
	v2139 = v2131
	goto L425
L425:
	;
	v2141 = base.B2i32(base.Ui32(v2139) < base.Ui32(int32(16777216)))
	if base.Ui32(v2139) < base.Ui32(int32(16777216)) {
		goto L426
	} else {
		goto L427
	}
L426:
	;
	v2142 = v2134 | int32(8)
	goto L428
L427:
	;
	v2142 = v2134
	goto L428
L428:
	;
	if base.Ui32(v2139) < base.Ui32(int32(16777216)) {
		goto L429
	} else {
		goto L430
	}
L429:
	;
	v2147 = v2139 << (uint(int32(8)) % 32)
	goto L431
L430:
	;
	v2147 = v2139
	goto L431
L431:
	;
	v2149 = base.B2i32(base.Ui32(v2147) < base.Ui32(int32(268435456)))
	if base.Ui32(v2147) < base.Ui32(int32(268435456)) {
		goto L432
	} else {
		goto L433
	}
L432:
	;
	v2150 = v2142 | int32(4)
	goto L434
L433:
	;
	v2150 = v2142
	goto L434
L434:
	;
	if base.Ui32(v2147) < base.Ui32(int32(268435456)) {
		goto L435
	} else {
		goto L436
	}
L435:
	;
	v2155 = v2147 << (uint(int32(4)) % 32)
	goto L437
L436:
	;
	v2155 = v2147
	goto L437
L437:
	;
	v2157 = base.B2i32(base.Ui32(v2155) < base.Ui32(int32(1073741824)))
	if base.Ui32(v2155) < base.Ui32(int32(1073741824)) {
		goto L438
	} else {
		goto L439
	}
L438:
	;
	v2158 = v2150 | int32(2)
	goto L440
L439:
	;
	v2158 = v2150
	goto L440
L440:
	;
	if base.Ui32(v2155) < base.Ui32(int32(1073741824)) {
		goto L441
	} else {
		goto L442
	}
L441:
	;
	v2164 = v2155 << (uint(int32(2)) % 32)
	goto L443
L442:
	;
	v2164 = v2155
	goto L443
L443:
	;
	if base.Ui32(v2164) < base.Ui32(int32(1073741824)) {
		goto L444
	} else {
		goto L445
	}
L444:
	;
	v2167 = int32(32)
	goto L446
L445:
	;
	v2167 = v2158 + int32(1)
	goto L446
L446:
	;
	if v2164 < int32(0) {
		goto L447
	} else {
		goto L448
	}
L447:
	;
	v2170 = v2158
	goto L449
L448:
	;
	v2170 = v2167
	goto L449
L449:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(1944))), 0, 4))) = int32(32) - v2170
	if base.Ui32(v2170) <= base.Ui32(int32(10)) {
		goto L451
	} else {
		goto L452
	}
L450:
	;
	v2229 = base.F64_reinterpret_i64(base.I64_extend_i32_u(v2218) | base.I64_extend_i32_u(v2214|int32(1072693248))<<(uint(int64(32))%64))
	goto L419
L451:
	;
	v2176 = int32(11) - v2170
	if base.Ui32(v1977) < base.Ui32(v2130) {
		goto L454
	} else {
		goto L455
	}
L452:
	;
	goto L453
L453:
	;
	if int32(2) <= v1841 {
		goto L457
	} else {
		goto L458
	}
L454:
	;
	v2181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2128-int32(8))), 0, 4)))
	v2182 = v2181
	goto L456
L455:
	;
	v2182 = int32(0)
	goto L456
L456:
	;
	v2214 = int32(base.Ui32(v2131) >> (uint(v2176) % 32))
	v2218 = v2131<<(uint(v2170+int32(21))%32) | int32(base.Ui32(v2182)>>(uint(v2176)%32))
	goto L450
L457:
	;
	v2192 = v2128 - int32(8)
	v2193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2192)), 0, 4)))
	v2194 = v2193
	v2195 = v2192
	goto L459
L458:
	;
	v2194 = v2117
	v2195 = v2130
	goto L459
L459:
	;
	v2197 = v2170 - int32(11)
	if v2197 == int32(0) {
		goto L460
	} else {
		goto L461
	}
L460:
	;
	v2214 = v2131
	v2218 = v2194
	goto L450
L461:
	;
	goto L462
L462:
	;
	v2202 = int32(43) - v2170
	if base.Ui32(v1977) < base.Ui32(v2195) {
		goto L463
	} else {
		goto L464
	}
L463:
	;
	v2208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2195-int32(4))), 0, 4)))
	v2209 = v2208
	goto L465
L464:
	;
	v2209 = int32(0)
	goto L465
L465:
	;
	v2214 = v2131<<(uint(v2197)%32) | int32(base.Ui32(v2194)>>(uint(v2202)%32))
	v2218 = v2194<<(uint(v2197)%32) | int32(base.Ui32(v2209)>>(uint(v2202)%32))
	goto L450
L466:
	;
	v2269 = base.F64_div(v2266, v2267)
	if base.F64_le(v2269, float64(2)) != 0 {
		goto L471
	} else {
		goto L472
	}
L467:
	;
	v2238 = base.I64_reinterpret_f64(v2114)
	v2239 = int64(32)
	v2266 = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(base.Ui64(v2238)>>(uint(v2239)%64)))+v2235<<(uint(int32(20))%32))<<(uint(v2239)%64) | v2238&int64(4294967295))
	v2267 = v2229
	goto L466
L468:
	;
	goto L469
L469:
	;
	v2252 = base.I64_reinterpret_f64(v2229)
	v2253 = int64(32)
	v2266 = v2114
	v2267 = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(base.Ui64(v2252)>>(uint(v2253)%64)))-v2235<<(uint(int32(20))%32))<<(uint(v2253)%64) | v2252&int64(4294967295))
	goto L466
L470:
	;
	v2299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1932, 4)))
	v2301 = v2299 & int32(2146435072)
	if v2301 == int32(2145386496) {
		goto L491
	} else {
		goto L492
	}
L471:
	;
	v2272 = float64(1)
	if v1837 != 0 {
		goto L474
	} else {
		goto L475
	}
L472:
	;
	goto L473
L473:
	;
	v2293 = base.F64_mul(v2269, float64(0.5))
	if v1837 != 0 {
		goto L486
	} else {
		goto L487
	}
L474:
	;
	v2297 = v2272
	v2298 = float64(1)
	goto L470
L475:
	;
	goto L476
L476:
	;
	v2274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 4)))
	if v2274 == int32(0) {
		goto L477
	} else {
		goto L478
	}
L477:
	;
	v2278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1932, 4)))
	if v2278&int32(1048575) != 0 {
		v2297 = v2272
		v2298 = float64(-1)
		goto L470
	} else {
		goto L480
	}
L478:
	;
	goto L479
L479:
	;
	v2288 = float64(-1)
	if v2274 != int32(1) {
		v2297 = v2272
		v2298 = v2288
		goto L470
	} else {
		goto L484
	}
L480:
	;
	v2281 = float64(0.5)
	if base.F64_lt(v2269, float64(1)) != 0 {
		goto L481
	} else {
		goto L482
	}
L481:
	;
	v2286 = v2281
	goto L483
L482:
	;
	v2286 = base.F64_mul(v2269, v2281)
	goto L483
L483:
	;
	v2297 = v2286
	v2298 = base.F64_neg(v2286)
	goto L470
L484:
	;
	v2291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1932, 4)))
	if v2291 != 0 {
		v2297 = v2272
		v2298 = v2288
		goto L470
	} else {
		goto L485
	}
L485:
	;
	goto L179
L486:
	;
	v2295 = v2293
	goto L488
L487:
	;
	v2295 = base.F64_neg(v2293)
	goto L488
L488:
	;
	v2297 = v2293
	v2298 = v2295
	goto L470
L489:
	;
	v2414 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1860, 4)))
	v2416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1852, 4)))
	if base.B2i32(base.Ui32(v1809) < base.Ui32(v2414))&base.B2i32(base.Ui32(v2416) <= base.Ui32(v1809)) == int32(0) {
		goto L522
	} else {
		goto L523
	}
L490:
	;
	if v1296 != 0 {
		goto L489
	} else {
		goto L511
	}
L491:
	;
	v2304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1932, 4))) = v2299 - int32(55574528)
	v2310 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8)))
	v2311 = base.F64_add(base.F64_mul(v2298, float64(2.2158278651204453e+276)), v2310)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = v2311
	v2313 = base.I64_reinterpret_f64(v2311)
	v2316 = base.I32_wrap_i64(int64(base.Ui64(v2313) >> (uint(int64(32)) % 64)))
	if base.Ui32(int32(2090860544)) <= base.Ui32(v2316&int32(2145386496)) {
		goto L494
	} else {
		goto L495
	}
L492:
	;
	goto L493
L493:
	;
	if v1296 == int32(0) {
		goto L498
	} else {
		goto L499
	}
L494:
	;
	if v2304 == int64(9218868437227405311) {
		goto L174
	} else {
		goto L497
	}
L495:
	;
	goto L496
L496:
	;
	v2326 = v2316 + int32(55574528)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1932, 4))) = v2326
	v2385 = v2326
	v2387 = v2313
	goto L490
L497:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = int64(9218868437227405311)
	goto L489
L498:
	;
	v2374 = int64(32)
	v2378 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8)))
	v2379 = base.F64_add(base.F64_mul(v2298, base.F64_reinterpret_i64(base.I64_extend_i32_u(v2301-int32(54525952))<<(uint(v2374)%64))), v2378)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = v2379
	v2381 = base.I64_reinterpret_f64(v2379)
	v2385 = base.I32_wrap_i64(int64(base.Ui64(v2381) >> (uint(v2374) % 64)))
	v2387 = v2381
	goto L490
L499:
	;
	if base.Ui32(int32(111149056)) < base.Ui32(v2301) {
		goto L498
	} else {
		goto L500
	}
L500:
	;
	v2332 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8)))
	if base.F64_le(v2297, float64(2.147483647e+09)) != 0 {
		goto L501
	} else {
		goto L502
	}
L501:
	;
	v2341 = int32(1)
	v2342 = base.I32_trunc_sat_f64_u(v2297)
	if base.Ui32(v2342) <= base.Ui32(v2341) {
		goto L504
	} else {
		goto L505
	}
L502:
	;
	v2351 = v2298
	goto L503
L503:
	;
	v2352 = base.I64_reinterpret_f64(v2351)
	v2353 = int64(32)
	v2367 = base.F64_add(v2332, base.F64_mul(base.F64_reinterpret_i64(base.I64_extend_i32_u(v2301-int32(54525952))<<(uint(int64(32))%64)), base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(base.Ui64(v2352)>>(uint(v2353)%64)))-v2301+int32(112197632))<<(uint(v2353)%64)|v2352&int64(4294967295))))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1928, 8))) = v2367
	if base.F64_eq(v2367, float64(0)) != 0 {
		goto L179
	} else {
		goto L510
	}
L504:
	;
	v2345 = v2341
	goto L506
L505:
	;
	v2345 = v2342
	goto L506
L506:
	;
	v2346 = base.F64_convert_i32_u(v2345)
	if v1837 != 0 {
		goto L507
	} else {
		goto L508
	}
L507:
	;
	v2348 = v2346
	goto L509
L508:
	;
	v2348 = base.F64_neg(v2346)
	goto L509
L509:
	;
	v2351 = v2348
	goto L503
L510:
	;
	goto L489
L511:
	;
	if v2301 != v2385&int32(2146435072) {
		goto L489
	} else {
		goto L512
	}
L512:
	;
	v2394 = base.F64_sub(v2297, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(v2297)))
	if v1837 != 0 {
		goto L514
	} else {
		goto L515
	}
L513:
	;
	if base.F64_lt(v2394, float64(0.24999995)) != 0 {
		v2808 = v1835
		goto L173
	} else {
		goto L520
	}
L514:
	;
	if base.F64_lt(v2394, float64(0.4999999)) != 0 {
		v2808 = v1835
		goto L173
	} else {
		goto L518
	}
L515:
	;
	if v2387&int64(4294967295) != int64(0) {
		goto L514
	} else {
		goto L516
	}
L516:
	;
	if v2385&int32(1048575) == int32(0) {
		goto L513
	} else {
		goto L517
	}
L517:
	;
	goto L514
L518:
	;
	if base.F64_gt(v2394, float64(0.5000001)) != 0 {
		v2808 = v1835
		goto L173
	} else {
		goto L519
	}
L519:
	;
	goto L489
L520:
	;
	goto L489
L521:
	;
	if base.B2i32(base.Ui32(v2445) <= base.Ui32(v1825))&base.B2i32(base.Ui32(v1825) < base.Ui32(v2444)) == int32(0) {
		goto L531
	} else {
		goto L532
	}
L522:
	;
	if v1809 == int32(0) {
		goto L526
	} else {
		goto L527
	}
L523:
	;
	goto L524
L524:
	;
	v2433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 4, 4)))
	if int32(15) < v2433 {
		v2444 = v2414
		v2445 = v2416
		goto L521
	} else {
		goto L529
	}
L525:
	;
	v2444 = v2414
	v2445 = v2416
	goto L521
L526:
	;
	F_dlfree(m, v1809)
	mBase = m.M
	goto L525
L527:
	;
	v2424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2424 == int32(0) {
		goto L526
	} else {
		goto L528
	}
L528:
	;
	v2428 = F_malloc_usable_size(m, v1809)
	mBase = m.M
	v2431 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2428))
	goto L526
L529:
	;
	v2438 = v214 + v2433<<(uint(int32(2))%32)
	v2439 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2438)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 0, 4))) = v2439
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2438)), 0, 4))) = v1809
	v2442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1860, 4)))
	v2443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1852, 4)))
	v2444 = v2442
	v2445 = v2443
	goto L521
L530:
	;
	if base.B2i32(base.Ui32(v2476) <= base.Ui32(v1832))&base.B2i32(base.Ui32(v1832) < base.Ui32(v2475)) == int32(0) {
		goto L540
	} else {
		goto L541
	}
L531:
	;
	if v1825 == int32(0) {
		goto L535
	} else {
		goto L536
	}
L532:
	;
	goto L533
L533:
	;
	v2464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1825)), 4, 4)))
	if int32(15) < v2464 {
		v2475 = v2444
		v2476 = v2445
		goto L530
	} else {
		goto L538
	}
L534:
	;
	v2475 = v2444
	v2476 = v2445
	goto L530
L535:
	;
	F_dlfree(m, v1825)
	mBase = m.M
	goto L534
L536:
	;
	v2455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2455 == int32(0) {
		goto L535
	} else {
		goto L537
	}
L537:
	;
	v2459 = F_malloc_usable_size(m, v1825)
	mBase = m.M
	v2462 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2459))
	goto L535
L538:
	;
	v2469 = v214 + v2464<<(uint(int32(2))%32)
	v2470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2469)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1825)), 0, 4))) = v2470
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2469)), 0, 4))) = v1825
	v2473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1860, 4)))
	v2474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1852, 4)))
	v2475 = v2473
	v2476 = v2474
	goto L530
L539:
	;
	if base.B2i32(base.Ui32(v1835) < base.Ui32(v2506))&base.B2i32(base.Ui32(v2507) <= base.Ui32(v1835)) == int32(0) {
		goto L548
	} else {
		goto L549
	}
L540:
	;
	if v1832 == int32(0) {
		goto L544
	} else {
		goto L545
	}
L541:
	;
	goto L542
L542:
	;
	v2495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1832)), 4, 4)))
	if int32(15) < v2495 {
		v2506 = v2475
		v2507 = v2476
		goto L539
	} else {
		goto L547
	}
L543:
	;
	v2506 = v2475
	v2507 = v2476
	goto L539
L544:
	;
	F_dlfree(m, v1832)
	mBase = m.M
	goto L543
L545:
	;
	v2486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2486 == int32(0) {
		goto L544
	} else {
		goto L546
	}
L546:
	;
	v2490 = F_malloc_usable_size(m, v1832)
	mBase = m.M
	v2493 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2490))
	goto L544
L547:
	;
	v2500 = v214 + v2495<<(uint(int32(2))%32)
	v2501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2500)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1832)), 0, 4))) = v2501
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2500)), 0, 4))) = v1832
	v2504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1860, 4)))
	v2505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1852, 4)))
	v2506 = v2504
	v2507 = v2505
	goto L539
L548:
	;
	if v1835 == int32(0) {
		goto L552
	} else {
		goto L553
	}
L549:
	;
	goto L550
L550:
	;
	v2526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1835)), 4, 4)))
	if int32(15) < v2526 {
		goto L268
	} else {
		goto L555
	}
L551:
	;
	goto L268
L552:
	;
	F_dlfree(m, v1835)
	mBase = m.M
	goto L551
L553:
	;
	v2517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2517 == int32(0) {
		goto L552
	} else {
		goto L554
	}
L554:
	;
	v2521 = F_malloc_usable_size(m, v1835)
	mBase = m.M
	v2524 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2521))
	goto L552
L555:
	;
	v2531 = v214 + v2526<<(uint(int32(2))%32)
	v2532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2531)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1835)), 0, 4))) = v2532
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2531)), 0, 4))) = v1835
	goto L268
L556:
	;
	v3027 = l2
	v3029 = v34
	v3038 = v871
	goto L14
L557:
	;
	v2634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1932, 4)))
	if v2634&int32(1048575) != 0 {
		v2734 = v1835
		goto L176
	} else {
		goto L558
	}
L558:
	;
	v2638 = v2634 & int32(2146435072)
	if base.Ui32(v2638) < base.Ui32(int32(112197633)) {
		v2734 = v1835
		goto L176
	} else {
		goto L559
	}
L559:
	;
	if v1840 <= int32(1) {
		goto L560
	} else {
		goto L561
	}
L560:
	;
	v2643 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1835)), 0, 4)))
	v2644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2643)), 0, 4)))
	if v2644 == int32(0) {
		v2734 = v1835
		goto L176
	} else {
		goto L563
	}
L561:
	;
	goto L562
L562:
	;
	v2650 = F_lshift(m, v1835, int32(1), v34+int32(1852))
	mBase = m.M
	v2651 = m.ExcPending
	if v2651 != 0 {
		goto L245
	} else {
		goto L564
	}
L563:
	;
	goto L562
L564:
	;
	v2655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2650)), 16, 4)))
	v2656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1832)), 16, 4)))
	v2657 = v2655 - v2656
	if v2657 != 0 {
		goto L566
	} else {
		goto L567
	}
L565:
	;
	if v2695 <= int32(0) {
		v2734 = v2650
		goto L176
	} else {
		goto L578
	}
L566:
	;
	v2689 = v2657
	goto L568
L567:
	;
	v2658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2650)), 0, 4)))
	v2660 = v2656 << (uint(int32(2)) % 32)
	v2662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1832)), 0, 4)))
	v2666 = v2658 + v2660
	v2667 = v2660 + v2662 - int32(4)
	goto L569
L568:
	;
	v2695 = v2689
	goto L565
L569:
	;
	v2672 = v2666 - int32(4)
	v2673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2672)), 0, 4)))
	v2674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2667)), 0, 4)))
	if v2673 != v2674 {
		goto L571
	} else {
		goto L572
	}
L570:
	;
	v2689 = int32(0)
	goto L568
L571:
	;
	if base.Ui32(v2673) < base.Ui32(v2674) {
		goto L574
	} else {
		goto L575
	}
L572:
	;
	goto L573
L573:
	;
	if base.Ui32(v2658) < base.Ui32(v2672) {
		v2666 = v2672
		v2667 = v2667 - int32(4)
		goto L569
	} else {
		goto L577
	}
L574:
	;
	v2679 = int32(-1)
	goto L576
L575:
	;
	v2679 = int32(1)
	goto L576
L576:
	;
	v2695 = v2679
	goto L565
L577:
	;
	goto L570
L578:
	;
	v2698 = v2650
	v2701 = v2638
	goto L177
L579:
	;
	v2767 = v2734
	goto L175
L580:
	;
	v2808 = v1835
	goto L173
L581:
	;
	if base.B2i32(base.Ui32(v2869) <= base.Ui32(v1825))&base.B2i32(base.Ui32(v1825) < base.Ui32(v2870)) == int32(0) {
		goto L591
	} else {
		goto L592
	}
L582:
	;
	if v1809 == int32(0) {
		goto L586
	} else {
		goto L587
	}
L583:
	;
	goto L584
L584:
	;
	v2858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 4, 4)))
	if int32(15) < v2858 {
		v2869 = v2841
		v2870 = v2839
		goto L581
	} else {
		goto L589
	}
L585:
	;
	v2869 = v2841
	v2870 = v2839
	goto L581
L586:
	;
	F_dlfree(m, v1809)
	mBase = m.M
	goto L585
L587:
	;
	v2849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2849 == int32(0) {
		goto L586
	} else {
		goto L588
	}
L588:
	;
	v2853 = F_malloc_usable_size(m, v1809)
	mBase = m.M
	v2856 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2853))
	goto L586
L589:
	;
	v2863 = v214 + v2858<<(uint(int32(2))%32)
	v2864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2863)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1809)), 0, 4))) = v2864
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2863)), 0, 4))) = v1809
	v2867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1860, 4)))
	v2868 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1852, 4)))
	v2869 = v2868
	v2870 = v2867
	goto L581
L590:
	;
	if base.B2i32(base.Ui32(v2900) <= base.Ui32(v1832))&base.B2i32(base.Ui32(v1832) < base.Ui32(v2901)) == int32(0) {
		goto L600
	} else {
		goto L601
	}
L591:
	;
	if v1825 == int32(0) {
		goto L595
	} else {
		goto L596
	}
L592:
	;
	goto L593
L593:
	;
	v2889 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1825)), 4, 4)))
	if int32(15) < v2889 {
		v2900 = v2869
		v2901 = v2870
		goto L590
	} else {
		goto L598
	}
L594:
	;
	v2900 = v2869
	v2901 = v2870
	goto L590
L595:
	;
	F_dlfree(m, v1825)
	mBase = m.M
	goto L594
L596:
	;
	v2880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2880 == int32(0) {
		goto L595
	} else {
		goto L597
	}
L597:
	;
	v2884 = F_malloc_usable_size(m, v1825)
	mBase = m.M
	v2887 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2884))
	goto L595
L598:
	;
	v2894 = v214 + v2889<<(uint(int32(2))%32)
	v2895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2894)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1825)), 0, 4))) = v2895
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2894)), 0, 4))) = v1825
	v2898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1860, 4)))
	v2899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1852, 4)))
	v2900 = v2899
	v2901 = v2898
	goto L590
L599:
	;
	if base.B2i32(base.Ui32(v2931) <= base.Ui32(v1592))&base.B2i32(base.Ui32(v1592) < base.Ui32(v2932)) == int32(0) {
		goto L609
	} else {
		goto L610
	}
L600:
	;
	if v1832 == int32(0) {
		goto L604
	} else {
		goto L605
	}
L601:
	;
	goto L602
L602:
	;
	v2920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1832)), 4, 4)))
	if int32(15) < v2920 {
		v2931 = v2900
		v2932 = v2901
		goto L599
	} else {
		goto L607
	}
L603:
	;
	v2931 = v2900
	v2932 = v2901
	goto L599
L604:
	;
	F_dlfree(m, v1832)
	mBase = m.M
	goto L603
L605:
	;
	v2911 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2911 == int32(0) {
		goto L604
	} else {
		goto L606
	}
L606:
	;
	v2915 = F_malloc_usable_size(m, v1832)
	mBase = m.M
	v2918 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2915))
	goto L604
L607:
	;
	v2925 = v214 + v2920<<(uint(int32(2))%32)
	v2926 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2925)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1832)), 0, 4))) = v2926
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2925)), 0, 4))) = v1832
	v2929 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1860, 4)))
	v2930 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1852, 4)))
	v2931 = v2930
	v2932 = v2929
	goto L599
L608:
	;
	if base.B2i32(base.Ui32(v2808) < base.Ui32(v2963))&base.B2i32(base.Ui32(v2962) <= base.Ui32(v2808)) == int32(0) {
		goto L617
	} else {
		goto L618
	}
L609:
	;
	if v1592 == int32(0) {
		goto L613
	} else {
		goto L614
	}
L610:
	;
	goto L611
L611:
	;
	v2951 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 4, 4)))
	if int32(15) < v2951 {
		v2962 = v2931
		v2963 = v2932
		goto L608
	} else {
		goto L616
	}
L612:
	;
	v2962 = v2931
	v2963 = v2932
	goto L608
L613:
	;
	F_dlfree(m, v1592)
	mBase = m.M
	goto L612
L614:
	;
	v2942 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2942 == int32(0) {
		goto L613
	} else {
		goto L615
	}
L615:
	;
	v2946 = F_malloc_usable_size(m, v1592)
	mBase = m.M
	v2949 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2946))
	goto L613
L616:
	;
	v2956 = v214 + v2951<<(uint(int32(2))%32)
	v2957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2956)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1592)), 0, 4))) = v2957
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2956)), 0, 4))) = v1592
	v2960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1860, 4)))
	v2961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1852, 4)))
	v2962 = v2961
	v2963 = v2960
	goto L608
L617:
	;
	if v2808 == int32(0) {
		goto L621
	} else {
		goto L622
	}
L618:
	;
	goto L619
L619:
	;
	v2982 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2808)), 4, 4)))
	if int32(15) < v2982 {
		v3027 = l2
		v3029 = v34
		v3038 = v871
		goto L14
	} else {
		goto L624
	}
L620:
	;
	v3027 = l2
	v3029 = v34
	v3038 = v871
	goto L14
L621:
	;
	F_dlfree(m, v2808)
	mBase = m.M
	goto L620
L622:
	;
	v2973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v2973 == int32(0) {
		goto L621
	} else {
		goto L623
	}
L623:
	;
	v2977 = F_malloc_usable_size(m, v2808)
	mBase = m.M
	v2980 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v2977))
	goto L621
L624:
	;
	v2988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214+v2982<<(uint(int32(2))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2808)), 0, 4))) = v2988
	v3027 = l2
	v3029 = v34
	v3038 = v871
	goto L14
L625:
	;
	v3059 = v3057
	goto L627
L626:
	;
	v3059 = base.F64_neg(v3057)
	goto L627
L627:
	;
	v3062 = v3027
	v3064 = v3029
	v3091 = v3059
	goto L13
L628:
	;
	v3100 = float64(-1.7976931348623157e+308)
	goto L630
L629:
	;
	v3100 = float64(1.7976931348623157e+308)
	goto L630
L630:
	;
	if v3092 != 0 {
		goto L631
	} else {
		goto L632
	}
L631:
	;
	v3101 = v3100
	goto L633
L632:
	;
	v3101 = v3091
	goto L633
L633:
	;
	return v3101
}
func F_my_strtoll10_utf32(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v181 int32
	_ = v181
	var v183 int32
	_ = v183
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v295 int64
	_ = v295
	var v298 int64
	_ = v298
	var v301 int64
	_ = v301
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v363 int32
	_ = v363
	var v388 int64
	_ = v388
	var v391 int64
	_ = v391
	var v405 int64
	_ = v405
	var v445 int64
	_ = v445
	var v455 int64
	_ = v455
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v477 int64
	_ = v477
	v5 = int32(0)
	if l2 == v5 {
		goto L4
	} else {
		goto L5
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v461
	if v107 != 0 {
		goto L119
	} else {
		goto L120
	}
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(34)
	if v107 != 0 {
		goto L116
	} else {
		goto L117
	}
L3:
	;
	return v445
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(33)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = l1
	v445 = int64(0)
	goto L3
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v19 = v18 - l1
	v20 = int32(4)
	v21 = base.I32_div_s(v19, v20)
	v24 = l1 + v21<<(uint(int32(2))%32)
	if v19 < v20 {
		v60 = l1
		goto L6
	} else {
		goto L7
	}
L6:
	;
	if v60 == v24 {
		goto L4
	} else {
		goto L15
	}
L7:
	;
	v27 = l1
	goto L8
L8:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))))
	if v42 != 0 {
		v60 = v27
		goto L6
	} else {
		goto L10
	}
L9:
	;
	v60 = v58
	goto L6
L10:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(1))), 0, 1))))
	if v45 != 0 {
		v60 = v27
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(2))), 0, 1))))
	if v48 != 0 {
		v60 = v27
		goto L6
	} else {
		goto L12
	}
L12:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(3))), 0, 1))))
	if base.B2i32(v51 != int32(32))&base.B2i32(v51 != int32(9)) != 0 {
		v60 = v27
		goto L6
	} else {
		goto L13
	}
L13:
	;
	v58 = v27 + int32(4)
	if base.Ui32(v58) < base.Ui32(v24) {
		v27 = v58
		goto L8
	} else {
		goto L14
	}
L14:
	;
	goto L9
L15:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	if v76 != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))))
	if v111 != 0 {
		goto L4
	} else {
		goto L28
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
	if v93 != 0 {
		goto L4
	} else {
		goto L23
	}
L18:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 1, 1))))
	if v77 != 0 {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v78 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 2, 1))))
	if v78 != 0 {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 3, 1))))
	if v79 != int32(45) {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(-1)
	v85 = v60 + int32(4)
	if v85 == v24 {
		goto L4
	} else {
		goto L22
	}
L22:
	;
	v106 = v85
	v107 = int32(0)
	v108 = int32(92233720)
	v109 = int32(8)
	v110 = int32(368547758)
	goto L16
L23:
	;
	v94 = int32(15)
	v95 = int32(737095516)
	v96 = int32(184467440)
	v97 = int32(1)
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 1, 1))))
	if v98 != 0 {
		v106 = v60
		v107 = v97
		v108 = v96
		v109 = v94
		v110 = v95
		goto L16
	} else {
		goto L24
	}
L24:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 2, 1))))
	if v99 != 0 {
		v106 = v60
		v107 = v97
		v108 = v96
		v109 = v94
		v110 = v95
		goto L16
	} else {
		goto L25
	}
L25:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 3, 1))))
	if v100 != int32(43) {
		v106 = v60
		v107 = v97
		v108 = v96
		v109 = v94
		v110 = v95
		goto L16
	} else {
		goto L26
	}
L26:
	;
	v104 = v60 + int32(4)
	if v104 == v24 {
		goto L4
	} else {
		goto L27
	}
L27:
	;
	v106 = v104
	v107 = v97
	v108 = v96
	v109 = v94
	v110 = v95
	goto L16
L28:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 1, 1))))
	if v112 != 0 {
		goto L4
	} else {
		goto L29
	}
L29:
	;
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 1))))
	if v113 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	if base.Ui32(v24) < base.Ui32(v167) {
		goto L46
	} else {
		goto L47
	}
L31:
	;
	v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 2, 1))))
	if v154 != 0 {
		goto L4
	} else {
		goto L44
	}
L32:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 3, 1))))
	if v114 != int32(48) {
		goto L31
	} else {
		goto L33
	}
L33:
	;
	v119 = v106 + int32(40)
	goto L34
L34:
	;
	v135 = v119 - int32(36)
	if v24 == v135 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v167 = v119
	v171 = v5
	v181 = v119 - int32(36)
	goto L30
L36:
	;
	v461 = v24
	v462 = v5
	goto L1
L37:
	;
	goto L38
L38:
	;
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 1))))
	if v137 != 0 {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	goto L35
L40:
	;
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119-int32(35))), 0, 1))))
	if v140 != 0 {
		goto L39
	} else {
		goto L41
	}
L41:
	;
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119-int32(34))), 0, 1))))
	if v143 != 0 {
		goto L39
	} else {
		goto L42
	}
L42:
	;
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119-int32(33))), 0, 1))))
	if v148 == int32(48) {
		v119 = v119 + int32(4)
		goto L34
	} else {
		goto L43
	}
L43:
	;
	goto L39
L44:
	;
	v155 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 3, 1))))
	v159 = (v155 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v159) {
		goto L4
	} else {
		goto L45
	}
L45:
	;
	v167 = v106 + int32(36)
	v171 = v159
	v181 = v106 + int32(4)
	goto L30
L46:
	;
	v183 = v24
	goto L48
L47:
	;
	v183 = v167
	goto L48
L48:
	;
	if v181 != v183 {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v185 = v181
	v190 = v171
	goto L52
L50:
	;
	v222 = v181
	v227 = v171
	goto L51
L51:
	;
	if v222 == v24 {
		goto L67
	} else {
		goto L68
	}
L52:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185)), 0, 1))))
	if v200 != 0 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v222 = v220
	v227 = v218
	goto L51
L54:
	;
	v461 = v185
	v462 = v190
	goto L1
L55:
	;
	goto L56
L56:
	;
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(1))), 0, 1))))
	if v203 != 0 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v461 = v185
	v462 = v190
	goto L1
L58:
	;
	goto L59
L59:
	;
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(2))), 0, 1))))
	if v206 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v461 = v185
	v462 = v190
	goto L1
L61:
	;
	goto L62
L62:
	;
	v209 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v185+int32(3))), 0, 1))))
	v213 = (v209 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v213) {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	v461 = v185
	v462 = v190
	goto L1
L64:
	;
	goto L65
L65:
	;
	v218 = v190*int32(10) + v213
	v220 = v185 + int32(4)
	if v220 != v183 {
		v185 = v220
		v190 = v218
		goto L52
	} else {
		goto L66
	}
L66:
	;
	goto L53
L67:
	;
	v461 = v222
	v462 = v227
	goto L1
L68:
	;
	goto L69
L69:
	;
	v239 = v222 + int32(36)
	if base.Ui32(v24) < base.Ui32(v239) {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	v241 = v24
	goto L72
L71:
	;
	v241 = v239
	goto L72
L72:
	;
	v244 = int32(0)
	v251 = v5
	goto L77
L73:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v321
	v405 = base.I64_extend_i32_u(v278)*int64(10) + base.I64_extend_i32_u(v227)*int64(10000000000) + base.I64_extend_i32_u(v315)&int64(255)
	if v107 != 0 {
		v445 = v405
		goto L3
	} else {
		goto L114
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v281
	v388 = base.I64_extend_i32_u(v278) + base.I64_extend_i32_u(v227)*int64(1000000000)
	if v107 != 0 {
		goto L111
	} else {
		goto L112
	}
L75:
	;
	v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 1))))
	if v303 != 0 {
		goto L74
	} else {
		goto L89
	}
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v289
	v295 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v289-v222)&int32(-4))), 9694752, 4))))
	v298 = base.I64_extend_i32_u(v288) + v295*base.I64_extend_i32_u(v227)
	if v107 != 0 {
		goto L86
	} else {
		goto L87
	}
L77:
	;
	v258 = v222 + v244
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))))
	if v259 != 0 {
		v288 = v251
		v289 = v258
		goto L76
	} else {
		goto L79
	}
L78:
	;
	if v24 != v241 {
		goto L75
	} else {
		goto L84
	}
L79:
	;
	v260 = v222 + v244
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260+int32(1))), 0, 1))))
	if v263 != 0 {
		v288 = v251
		v289 = v258
		goto L76
	} else {
		goto L80
	}
L80:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260+int32(2))), 0, 1))))
	if v266 != 0 {
		v288 = v251
		v289 = v258
		goto L76
	} else {
		goto L81
	}
L81:
	;
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260+int32(3))), 0, 1))))
	v273 = (v269 - int32(48)) & int32(255)
	if base.Ui32(int32(9)) < base.Ui32(v273) {
		v288 = v251
		v289 = v258
		goto L76
	} else {
		goto L82
	}
L82:
	;
	v278 = v251*int32(10) + v273
	v280 = v244 + int32(4)
	v281 = v222 + v280
	if v281 != v241 {
		v244 = v280
		v251 = v278
		goto L77
	} else {
		goto L83
	}
L83:
	;
	goto L78
L84:
	;
	if v280 == int32(36) {
		goto L74
	} else {
		goto L85
	}
L85:
	;
	v288 = v278
	v289 = v281
	goto L76
L86:
	;
	v301 = v298
	goto L88
L87:
	;
	v301 = int64(0) - v298
	goto L88
L88:
	;
	return v301
L89:
	;
	v304 = v222 + v280
	v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(1))), 0, 1))))
	if v307 != 0 {
		goto L74
	} else {
		goto L90
	}
L90:
	;
	v310 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(2))), 0, 1))))
	if v310 != 0 {
		goto L74
	} else {
		goto L91
	}
L91:
	;
	v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(3))), 0, 1))))
	v315 = v313 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v315&int32(255)) {
		goto L74
	} else {
		goto L92
	}
L92:
	;
	v321 = v304 + int32(4)
	if v321 == v24 {
		goto L73
	} else {
		goto L93
	}
L93:
	;
	v323 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 1))))
	if v323 != 0 {
		goto L73
	} else {
		goto L94
	}
L94:
	;
	v326 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(5))), 0, 1))))
	if v326 != 0 {
		goto L73
	} else {
		goto L95
	}
L95:
	;
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(6))), 0, 1))))
	if v329 != 0 {
		goto L73
	} else {
		goto L96
	}
L96:
	;
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(7))), 0, 1))))
	v334 = v332 - int32(48)
	if base.Ui32(int32(9)) < base.Ui32(v334&int32(255)) {
		goto L73
	} else {
		goto L97
	}
L97:
	;
	v340 = v304 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v340
	if v24 == v340 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	v363 = v334 + v315*int32(10)
	if v227 != v108 {
		goto L107
	} else {
		goto L108
	}
L99:
	;
	if base.Ui32(v108) < base.Ui32(v227) {
		goto L2
	} else {
		goto L106
	}
L100:
	;
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 1))))
	if v343 != 0 {
		goto L99
	} else {
		goto L101
	}
L101:
	;
	v346 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(9))), 0, 1))))
	if v346 != 0 {
		goto L99
	} else {
		goto L102
	}
L102:
	;
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(10))), 0, 1))))
	if v349 != 0 {
		goto L99
	} else {
		goto L103
	}
L103:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304+int32(11))), 0, 1))))
	if base.Ui32((v352-int32(48))&int32(255)) < base.Ui32(int32(10)) {
		goto L2
	} else {
		goto L104
	}
L104:
	;
	if base.Ui32(v227) <= base.Ui32(v108) {
		goto L98
	} else {
		goto L105
	}
L105:
	;
	goto L2
L106:
	;
	goto L98
L107:
	;
	return base.I64_extend_i32_u(v278)*int64(100) + base.I64_extend_i32_u(v227)*int64(100000000000) + base.I64_extend_i32_u(v363)&int64(255)
L108:
	;
	if base.Ui32(v278) < base.Ui32(v110) {
		goto L107
	} else {
		goto L109
	}
L109:
	;
	if base.Ui32(v109) < base.Ui32(v363&int32(255)) {
		goto L2
	} else {
		goto L110
	}
L110:
	;
	goto L107
L111:
	;
	v391 = v388
	goto L113
L112:
	;
	v391 = int64(0) - v388
	goto L113
L113:
	;
	return v391
L114:
	;
	if base.Ui64(int64(-9223372036854775807-1)) < base.Ui64(v405) {
		goto L2
	} else {
		goto L115
	}
L115:
	;
	return int64(0) - v405
L116:
	;
	v455 = int64(-1)
	goto L118
L117:
	;
	v455 = int64(-9223372036854775807 - 1)
	goto L118
L118:
	;
	return v455
L119:
	;
	v477 = base.I64_extend_i32_u(v462)
	goto L121
L120:
	;
	v477 = base.I64_extend_i32_s(int32(0) - v462)
	goto L121
L121:
	;
	return v477
}
func F_my_sync(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18895533, 0, 1))))
	if v12 != 0 {
		v113 = int32(0)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v9 + int32(16)
	return v113
L2:
	;
	v13 = int32(18919024)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919024, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919024, 0, 4))) = v15 + int32(1)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919016, 0, 4)))
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	m.T0[v20].(func(*base.Module))(m)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v25 = m.G1
	goto L8
L6:
	;
	return int32(0)
L7:
	;
	goto L5
L8:
	;
	v32 = F_fdatasync(m, l0)
	mBase = m.M
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v32 != int32(-1) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	if v32 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	goto L9
L11:
	;
	if v33 == int32(27) {
		goto L8
	} else {
		goto L12
	}
L12:
	;
	goto L10
L13:
	;
	v38 = m.G1
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(368))), 0, 4)))
	goto L16
L14:
	;
	goto L15
L15:
	;
	v103 = int32(0)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919020, 0, 4)))
	if v105 == v103 {
		v113 = v103
		goto L1
	} else {
		goto L44
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v33
	if v33 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v45 = m.G1
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(368))), 0, 4)))
	goto L20
L18:
	;
	goto L19
L19:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18919020, 0, 4)))
	if v52 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = int32(-1)
	goto L19
L21:
	;
	m.T0[v52].(func(*base.Module))(m)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L6
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if l1&int32(32) != 0 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	goto L23
L25:
	;
	v57 = int32(0)
	if v33 == int32(8) {
		v113 = v57
		goto L1
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	if l1&int32(16) == int32(0) {
		goto L31
	} else {
		goto L32
	}
L28:
	;
	if v33 == int32(28) {
		v113 = v57
		goto L1
	} else {
		goto L29
	}
L29:
	;
	if v33 == int32(69) {
		v113 = v57
		goto L1
	} else {
		goto L30
	}
L30:
	;
	goto L27
L31:
	;
	v113 = v32
	goto L1
L32:
	;
	goto L33
L33:
	;
	v72 = int32(8749734)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129040, 0, 4)))
	if base.Ui32(v74) <= base.Ui32(l0) {
		v89 = v72
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v92 = m.G1
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+int32(368))), 0, 4)))
	goto L42
L35:
	;
	goto L34
L36:
	;
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129044, 0, 4)))
	v80 = v77 + l0<<(uint(int32(3))%32)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	if v81 == int32(0) {
		v89 = v72
		goto L35
	} else {
		goto L37
	}
L37:
	;
	if int32(0) <= l0 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	if v86 != 0 {
		v89 = v81
		goto L35
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v89 = int32(8793401)
	goto L35
L41:
	;
	goto L40
L42:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v96
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v89
	F_my_error(m, int32(27), int32(4), v9)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L6
	} else {
		goto L43
	}
L43:
	;
	v113 = v32
	goto L1
L44:
	;
	m.T0[v105].(func(*base.Module))(m)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L6
	} else {
		goto L45
	}
L45:
	;
	v113 = v103
	goto L1
}
func F_my_timer_microseconds(m *base.Module) int64 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v28 int64
	_ = v28
	var v29 int64
	_ = v29
	var v32 int64
	_ = v32
	v3 = m.G0
	v4 = int32(16)
	v5 = v3 - v4
	m.G0 = v5
	v9 = m.G0
	v11 = v9 - v4
	m.G0 = v11
	if v5 != 0 {
		v14 = F___clock_gettime(m, int32(0), v11)
		mBase = m.M
		v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 8))) = v15
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4)))
		v19 = base.I32_div_s(v17, int32(1000))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8))) = base.I64_extend_i32_s(v19)
	} else {
	}
	m.G0 = v11 + int32(16)
	v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 8)))
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 8)))
	v32 = v28 + v29*int64(1000000)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v32
	m.G0 = v5 + int32(16)
	return v32
}
func F_my_utf16_uni(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v23 int32
	_ = v23
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	v8 = l2 + int32(2)
	if base.Ui32(l3) < base.Ui32(v8) {
		return int32(-102)
	} else {
		v12 = int32(0)
		v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		switch v13&int32(252) - int32(216) {
		case 0:
			if base.Ui32(l3) < base.Ui32(l2+int32(4)) {
				return int32(-104)
			} else {
				v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
				if v23&int32(252) != int32(220) {
					v53 = v12
				} else {
					v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
					v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
					v49 = v28 | (v13<<(uint(int32(18))%32)|v23<<(uint(int32(8))%32))&int32(787200) | v37<<(uint(int32(10))%32) + int32(65536)
					v51 = int32(4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v49
					v53 = v51
				}
				return v53
			}
		default:
			v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
			v49 = v44 | v13<<(uint(int32(8))%32)
			v51 = int32(2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v49
			v53 = v51
			return v53
		case 4:
			v53 = v12
			return v53
		}
	}
}
func F_my_utf16le_uni(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v29 int32
	_ = v29
	var v47 int32
	_ = v47
	v7 = int32(2)
	v9 = l2 + v7
	if base.Ui32(l3) < base.Ui32(v9) {
		return int32(-102)
	} else {
		v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v13
		if base.Ui32((v13-int32(-8192))&int32(65535)) < base.Ui32(int32(63488)) {
			v47 = v7
			return v47
		} else {
			v21 = int32(0)
			if base.Ui32(int32(56319)) < base.Ui32(v13) {
				v47 = v21
				return v47
			} else {
				if base.Ui32(l3) < base.Ui32(l2+int32(4)) {
					return int32(-104)
				} else {
					v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 2))))
					if base.Ui32((v29-int32(-8192))&int32(65535)) < base.Ui32(int32(64512)) {
						v47 = v21
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v13<<(uint(int32(10))%32)&int32(1047552) | v29&int32(1023) + int32(65536)
						v47 = int32(4)
					}
					return v47
				}
			}
		}
	}
}
