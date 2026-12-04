package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_maria_chk_init(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v10 int64
	_ = v10
	var v14 int32
	_ = v14
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	base.MemoryFill(m, l0, int32(0), int32(101632))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2864, 8))) = int64(1121501860592640)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2856, 8))) = int64(268427264)
	v10 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 592, 8))) = v10
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v10
	v14 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100863, 1))) = uint8(v14)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100852, 4))) = int32(52)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100844, 4))) = int32(335593472)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2872, 4))) = int32(16)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2848, 8))) = int64(268434432)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101556, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100836, 4))) = int32(1024)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = int64(9223372036854775807)
	v30 = m.G1
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+int32(368))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101628, 4))) = int32(65536)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 584, 8))) = int64(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 101544, 4))) = v33 + int32(108)
	return
}
func F_maria_max_key_length(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v2 = int32(2300)
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v8 = base.I32_div_u_s(v4-int32(21), int32(3))
	v10 = v8 - int32(125)
	if base.Ui32(v2) <= base.Ui32(v10) {
		v13 = v2
	} else {
		v13 = v10
	}
	return v13
}
func F_maria_page_crc_check_bitmap(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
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
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	if l0 != 0 {
		v57 = int32(1)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v57
L2:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1464, 4)))
	v10 = v8 - int32(4)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+v11)), 0, 4)))
	if base.Ui32(int32(-2)) <= base.Ui32(v13) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	v48 = m.G1
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+int32(368))), 0, 4)))
	goto L23
L4:
	;
	if v13 != int32(-2) {
		goto L3
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v19 = int32(0)
	v20 = int32(-3)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v22 = F_crc32_z(m, v21, v11, v10)
	mBase = m.M
	if base.Ui32(v20) <= base.Ui32(v22) {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v57 = int32(0)
	goto L1
L8:
	;
	v25 = v20
	goto L10
L9:
	;
	v25 = v22
	goto L10
L10:
	;
	if v25 == v13 {
		v57 = v19
		goto L1
	} else {
		goto L11
	}
L11:
	;
	if v13 != 0 {
		goto L3
	} else {
		goto L12
	}
L12:
	;
	v27 = int32(0)
	if v10 == v27 {
		v43 = v27
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v43 == int32(0) {
		v57 = v19
		goto L1
	} else {
		goto L22
	}
L14:
	;
	goto L13
L15:
	;
	v30 = v11
	v31 = v10
	goto L16
L16:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	if v33 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v43 = int32(1)
	goto L14
L18:
	;
	v36 = int32(1)
	v39 = v31 - v36
	if v39 != 0 {
		v30 = v30 + v36
		v31 = v39
		goto L16
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	goto L17
L21:
	;
	v43 = v27
	goto L14
L22:
	;
	goto L3
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4))) = int32(176)
	v57 = int32(1)
	goto L1
}
func F_maria_rtree_delete_key(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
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
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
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
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v9 == int32(0) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 884, 4)))
		v14 = v12 + l2
	} else {
		v14 = l2
	}
	v15 = l1 - v9
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v18 = l1 + v14
	v20 = v16 + (v17 - v18)
	if v20 != 0 {
		base.MemoryCopy(m, v15, v18, v20)
	} else {
	}
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v24 = v23 + v14
	v25 = v22 - v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v25
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1380, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+v29-int32(1))), 0, 1))) = uint8(v25)
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1380, 4)))
	v40 = int32(base.Ui32(v25) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v35-int32(2))), 0, 1))) = uint8(v40)
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1543, 1))))
	if v42 != 0 {
		v44 = F__ma_log_delete(m, l0, v15, int32(0), v24)
		mBase = m.M
		v47 = m.ExcPending
		if v47 != 0 {
			return int32(0)
		} else {
			if v44 != 0 {
				v49 = int32(-1)
			} else {
				v49 = int32(0)
			}
			return v49
		}
	} else {
		v49 = int32(0)
		return v49
	}
}
func F_maria_rtree_real_delete(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int64
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int64
	_ = v63
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v223 int32
	_ = v223
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v303 int32
	_ = v303
	var v305 int64
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v351 int64
	_ = v351
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v372 int32
	_ = v372
	var v377 int64
	_ = v377
	var v378 int64
	_ = v378
	var v387 int64
	_ = v387
	var v395 int64
	_ = v395
	var v401 int64
	_ = v401
	var v409 int64
	_ = v409
	var v410 int64
	_ = v410
	var v420 int64
	_ = v420
	var v431 int64
	_ = v431
	var v445 int64
	_ = v445
	var v446 int64
	_ = v446
	var v451 int32
	_ = v451
	var v457 int32
	_ = v457
	var v466 int64
	_ = v466
	var v467 int64
	_ = v467
	var v468 int64
	_ = v468
	var v472 int64
	_ = v472
	var v476 int64
	_ = v476
	var v482 int64
	_ = v482
	var v483 int64
	_ = v483
	var v484 int64
	_ = v484
	var v488 int64
	_ = v488
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v507 int64
	_ = v507
	var v510 int64
	_ = v510
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v519 int64
	_ = v519
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v540 int32
	_ = v540
	var v544 int32
	_ = v544
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v559 int32
	_ = v559
	var v578 int32
	_ = v578
	var v582 int32
	_ = v582
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	v4 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(96)
	m.G0 = v22
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 260, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 45, 1))))
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v27<<(uint(int32(3))%32))), 0, 8)))
	if v31 == int64(-1) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v602 + int32(96)
	return v603
L2:
	;
	v602 = v582
	v603 = int32(1)
	goto L1
L3:
	;
	v34 = m.G1
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(368))), 0, 4)))
	goto L6
L4:
	;
	goto L5
L5:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 76, 8))) = int64(0)
	v43 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4))) = v43
	v50 = F_maria_rtree_delete_req(m, l0, l1, v31, v22+int32(88), v22+int32(76), v43)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L14
	} else {
		goto L15
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = int32(137)
	v582 = v22
	goto L2
L7:
	;
	F_my_free(m, v559)
	mBase = m.M
	v578 = m.ExcPending
	if v578 != 0 {
		goto L14
	} else {
		goto L90
	}
L8:
	;
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4)))
	F_my_free(m, v553)
	mBase = m.M
	v555 = m.ExcPending
	if v555 != 0 {
		goto L14
	} else {
		goto L88
	}
L9:
	;
	v351 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	if v351 == int64(-1) {
		v540 = v338
		v544 = v342
		goto L8
	} else {
		goto L68
	}
L10:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4)))
	F_my_free(m, v329)
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L14
	} else {
		goto L67
	}
L11:
	;
	v323 = m.G1
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323+int32(368))), 0, 4)))
	goto L66
L12:
	;
	v59 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 20, 4))) = v59
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v61
	v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 8))) = v63
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 76, 4)))
	if v65 == v59 {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = int64(-1)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4)))
	F_my_free(m, v56)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L14
	} else {
		goto L16
	}
L14:
	;
	return int32(0)
L15:
	;
	switch v50 {
	case 0:
		goto L12
	case 1:
		goto L11
	case 2:
		goto L13
	default:
		goto L10
	}
L16:
	;
	v602 = v22
	v603 = v4
	goto L1
L17:
	;
	v338 = v4
	v342 = v4
	goto L9
L18:
	;
	goto L19
L19:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4)))
	v72 = v22 + int32(92) - v71
	v73 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 46, 2))))
	if base.Ui32(v72) <= base.Ui32(v73+int32(32768)) {
		goto L22
	} else {
		goto L23
	}
L20:
	;
	v314 = m.G1
	v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314+int32(368))), 0, 4)))
	goto L64
L21:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4)))
	v107 = v4
	v114 = v99
	goto L27
L22:
	;
	v92 = F_my_malloc(m, v73, int32(65552))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L14
	} else {
		goto L25
	}
L23:
	;
	if base.B2i32(base.Ui32(v72) <= base.Ui32(v73|int32(65536)))&base.B2i32(base.Ui32(int32(4097)) <= base.Ui32(v73)) != 0 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v87 = v22 - (v73+int32(15))&int32(131056)
	m.G0 = v87
	v97 = v87
	v98 = v4
	goto L21
L25:
	;
	if v92 == int32(0) {
		goto L20
	} else {
		goto L26
	}
L26:
	;
	v97 = v92
	v98 = int32(1)
	goto L21
L27:
	;
	v121 = int32(4)
	v123 = v99 + v107<<(uint(v121)%32)
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 8, 8)))
	v126 = F__ma_fetch_keypage(m, v22+int32(24), l0, v26, v124, v121, v97)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L14
	} else {
		goto L29
	}
L28:
	;
	v338 = v97
	v342 = v98
	goto L9
L29:
	;
	if v126 != 0 {
		v540 = v97
		v544 = v98
		goto L8
	} else {
		goto L30
	}
L30:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1380, 4)))
	v130 = v128 + v129
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4)))
	if base.Ui32(v131) <= base.Ui32(v130) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 4)))
	v303 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+v299<<(uint(int32(4))%32))), 12, 1))) = uint8(v303)
	v305 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8)))
	v307 = F__ma_dispose(m, l0, v305, int32(0))
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L14
	} else {
		goto L61
	}
L32:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 4)))
	v134 = v133 + v131
	v135 = v130 + v133
	if base.Ui32(v107) < base.Ui32(v65) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v142 = v135
	goto L36
L34:
	;
	goto L35
L35:
	;
	if v128 == int32(0) {
		goto L48
	} else {
		goto L49
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v142
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v160 = F_maria_rtree_insert_level(m, l0, v22+int32(4), v159, l2)
	mBase = m.M
	v161 = m.ExcPending
	if v161 != 0 {
		goto L14
	} else {
		goto L40
	}
L38:
	;
	if v128 != 0 {
		goto L44
	} else {
		goto L45
	}
L39:
	;
	v165 = v114
	v168 = v107
	goto L41
L40:
	;
	switch v160 + int32(1) {
	case 0:
		v540 = v97
		v544 = v98
		goto L8
	case 1:
		goto L38
	default:
		goto L39
	}
L41:
	;
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4)))
	v184 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 4))) = v183 + v184
	v190 = v168 + v184
	if base.Ui32(v190) < base.Ui32(v65) {
		v165 = v165 + int32(16)
		v168 = v190
		goto L41
	} else {
		goto L43
	}
L42:
	;
	goto L38
L43:
	;
	goto L42
L44:
	;
	v212 = v128
	goto L46
L45:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 884, 4)))
	v212 = v211
	goto L46
L46:
	;
	v214 = v212 + (v142 + v40)
	if base.Ui32(v214) < base.Ui32(v134) {
		v142 = v214
		goto L36
	} else {
		goto L47
	}
L47:
	;
	goto L31
L48:
	;
	v223 = v135
	goto L51
L49:
	;
	goto L50
L50:
	;
	v254 = v135
	goto L56
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v223
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v241 = F_maria_rtree_insert_level(m, l0, v22+int32(4), v240, l2)
	mBase = m.M
	v242 = m.ExcPending
	if v242 != 0 {
		goto L14
	} else {
		goto L53
	}
L53:
	;
	if v241 == int32(-1) {
		v540 = v97
		v544 = v98
		goto L8
	} else {
		goto L54
	}
L54:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 884, 4)))
	v247 = v245 + (v223 + v40)
	if base.Ui32(v247) < base.Ui32(v134) {
		v223 = v247
		goto L51
	} else {
		goto L55
	}
L55:
	;
	goto L31
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v254
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 0, 4)))
	v272 = F_maria_rtree_insert_level(m, l0, v22+int32(4), v271, l2)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L14
	} else {
		goto L58
	}
L57:
	;
	goto L31
L58:
	;
	if v272 == int32(-1) {
		v540 = v97
		v544 = v98
		goto L8
	} else {
		goto L59
	}
L59:
	;
	v277 = v254 + v40 + v128
	if base.Ui32(v277) < base.Ui32(v134) {
		v254 = v277
		goto L56
	} else {
		goto L60
	}
L60:
	;
	goto L57
L61:
	;
	if v307 != 0 {
		v540 = v97
		v544 = v98
		goto L8
	} else {
		goto L62
	}
L62:
	;
	v312 = v107 + int32(1)
	if v65 != v312 {
		v107 = v312
		v114 = v114 + int32(16)
		goto L27
	} else {
		goto L63
	}
L63:
	;
	goto L28
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v317)), 0, 4))) = int32(128)
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4)))
	F_my_free(m, v320)
	mBase = m.M
	v322 = m.ExcPending
	if v322 != 0 {
		goto L14
	} else {
		goto L65
	}
L65:
	;
	v559 = int32(0)
	goto L7
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4))) = int32(120)
	goto L10
L67:
	;
	v582 = v22
	goto L2
L68:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	v358 = F__ma_fetch_keypage(m, v22+int32(24), l0, v26, v351, int32(4), v357)
	mBase = m.M
	v359 = m.ExcPending
	if v359 != 0 {
		goto L14
	} else {
		goto L69
	}
L69:
	;
	if v358 != 0 {
		v540 = v338
		v544 = v342
		goto L8
	} else {
		goto L70
	}
L70:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 4)))
	if v360 == int32(0) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = int32(8)
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 84, 4)))
	F_my_free(m, v526)
	mBase = m.M
	v528 = m.ExcPending
	if v528 != 0 {
		goto L14
	} else {
		goto L85
	}
L72:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 4)))
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1380, 4)))
	if v363 != v364+(v360+v40) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
	v372 = v368 + v364 + v360 - v360
	switch v360 - int32(1) {
	case 0:
		goto L76
	case 1:
		goto L77
	case 2:
		goto L78
	case 3:
		goto L79
	case 4:
		goto L80
	case 5:
		goto L81
	case 6:
		goto L82
	default:
		v507 = int64(-1)
		goto L75
	}
L74:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v510
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 512, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 4)))
	v517 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512+v513<<(uint(int32(4))%32))), 12, 1))) = uint8(v517)
	v519 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8)))
	v521 = F__ma_dispose(m, l0, v519, int32(0))
	mBase = m.M
	v522 = m.ExcPending
	if v522 != 0 {
		goto L14
	} else {
		goto L83
	}
L75:
	;
	v510 = v507
	goto L74
L76:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v504 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))))
	v507 = base.I64_extend_i32_u(v503 * v504)
	goto L75
L77:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4)))
	v495 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 1, 1))))
	v496 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))))
	v510 = base.I64_extend_i32_u(v494 * (v495 | v496<<(uint(int32(8))%32)))
	goto L74
L78:
	;
	v482 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v483 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 2, 1))))
	v484 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 1, 1))))
	v488 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))))
	v510 = v482 * (v483 | v484<<(uint(int64(8))%64) | v488<<(uint(int64(16))%64))
	goto L74
L79:
	;
	v466 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v467 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 3, 1))))
	v468 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 2, 1))))
	v472 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 1, 1))))
	v476 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))))
	v510 = v466 * (v467 | v468<<(uint(int64(8))%64) | v472<<(uint(int64(16))%64) | v476<<(uint(int64(24))%64))
	goto L74
L80:
	;
	v445 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v446 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+int32(1))), 0, 4)))
	v457 = int32(8)
	v510 = v445 * (v446<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v451^base.I32_rotr(v451, int32(16)))&int32(-16711936))>>(uint(v457)%32))^base.I32_rotr(v451, v457)))
	goto L74
L81:
	;
	v409 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v410 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4))))
	v420 = int64(8)
	v431 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+int32(4))), 0, 2))))
	v510 = v409 * (v410<<(uint(int64(40))%64)&int64(280375465082880) | v410<<(uint(int64(24))%64)&int64(1095216660480) | (v410<<(uint(v420)%64)&int64(4278190080) | int64(base.Ui64(v410)>>(uint(v420)%64))&int64(16711680) | (v431<<(uint(v420)%64)&int64(65280) | int64(base.Ui64(v431<<(uint(int64(48))%64))>>(uint(int64(56))%64)))))
	goto L74
L82:
	;
	v377 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18545248, 0, 4))))
	v378 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 4))))
	v387 = int64(16)
	v395 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 4, 2))))
	v401 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 6, 1))))
	v510 = v377 * (v378<<(uint(int64(48))%64)&int64(71776119061217280) | (v378<<(uint(int64(32))%64)&int64(280375465082880) | v378<<(uint(v387)%64)&int64(1095216660480)) | (v378&int64(4278190080) | v395<<(uint(v387)%64)&int64(16711680) | (v401 | v395&int64(65280))))
	goto L74
L83:
	;
	if v521 != 0 {
		v540 = v338
		v544 = v342
		goto L8
	} else {
		goto L84
	}
L84:
	;
	goto L71
L85:
	;
	v529 = int32(0)
	if v342 == v529 {
		v602 = v22
		v603 = v529
		goto L1
	} else {
		goto L86
	}
L86:
	;
	F_my_free(m, v338)
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L14
	} else {
		goto L87
	}
L87:
	;
	v602 = v22
	v603 = v529
	goto L1
L88:
	;
	if v544 == int32(0) {
		v582 = v22
		goto L2
	} else {
		goto L89
	}
L89:
	;
	v559 = v540
	goto L7
L90:
	;
	v582 = v22
	goto L2
}
func F_maria_scan(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int64
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v3 & int32(1025)
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 1248, 4)))
	v11 = m.T0[v10].(func(*base.Module, int32, int32, int64, int32) int32)(m, l0, l1, v7, int32(1))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		return v11
	}
}
func F_maria_scan_end(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 1252, 4)))
	m.T0[v3].(func(*base.Module, int32))(m, l0)
	mBase = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		return
	} else {
		return
	}
}
func F_maria_update_state_info(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v29 int64
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 float64
	_ = v67
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v81 float64
	_ = v81
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v115 float64
	_ = v115
	var v119 int32
	_ = v119
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v151 int64
	_ = v151
	var v154 int32
	_ = v154
	var v155 int64
	_ = v155
	var v157 int64
	_ = v157
	var v163 int64
	_ = v163
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	v4 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1537, 1))))
	if v18 != 0 {
		v209 = v4
		m.G0 = v15 + int32(16)
		return v209
	} else {
		if l2&int32(16) != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 332, 4))) = int32(0)
			v23 = int32(1)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1534, 2))) = uint16(v23)
		} else {
		}
		if l2&int32(2) == int32(0) {
		} else {
			v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 24, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 272, 8))) = v29
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 336, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 336, 4))) = v31 & int32(-9)
			if v29 == int64(0) {
			} else {
				v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 15, 1))))
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 14, 1))))
				v41 = v37 | v38<<(uint(int32(8))%32)
				if v41 == int32(0) {
				} else {
					if v41 != int32(1) {
						v47 = v37 & int32(1)
						v54 = int32(0)
						v55 = v4
						for {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 248, 4)))
							v64 = l0 + v54
							v67 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(35528))), 0, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+v54)), 0, 8))) = v67
							if base.F64_eq(v67, float64(0)) != 0 {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 336, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 336, 4))) = v71 | int32(8)
							} else {
							}
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 248, 4)))
							v81 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64+int32(35536))), 0, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75+v54+int32(8))), 0, 8))) = v81
							if base.F64_eq(v81, float64(0)) != 0 {
								v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 336, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 336, 4))) = v85 | int32(8)
							} else {
							}
							v92 = v55 + int32(2)
							if v41-v47 != v92 {
								v54 = v54 + int32(16)
								v55 = v92
								continue
							} else {
								break
							}
							break
						}
						if v47 == int32(0) {
						} else {
							v101 = v92
							v109 = v101 << (uint(int32(3)) % 32)
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 248, 4)))
							v115 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(35528)+v109)), 0, 8)))
							*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v110)), 0, 8))) = v115
							if base.F64_ne(v115, float64(0)) != 0 {
							} else {
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 336, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 336, 4))) = v119 | int32(8)
							}
						}
					} else {
						v101 = v4
						v109 = v101 << (uint(int32(3)) % 32)
						v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 248, 4)))
						v115 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(35528)+v109)), 0, 8)))
						*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+v110)), 0, 8))) = v115
						if base.F64_ne(v115, float64(0)) != 0 {
						} else {
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 336, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 336, 4))) = v119 | int32(8)
						}
					}
				}
			}
		}
		if l2&int32(15) != 0 {
			if l2&int32(1) == int32(0) {
			} else {
				v144 = m.G0
				v146 = v144 - int32(16)
				m.G0 = v146
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 8))) = int64(0)
				v151 = int64(1000000000)
				v154 = F___wasi_clock_time_get(m, int32(0), v151, v146+int32(8))
				mBase = m.M
				v155 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 8)))
				v157 = base.I64_div_u_s(v155, v151)
				m.G0 = v146 + int32(16)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 320, 8))) = v157
				v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 304, 8)))
				if v163 != int64(0) {
				} else {
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 304, 8))) = v157
				}
			}
			v169 = F__ma_state_info_write(m, v17, int32(3))
			mBase = m.M
			v172 = m.ExcPending
			if v172 != 0 {
				return int32(0)
			} else {
				if v169 != 0 {
					v195 = m.G1
					v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+int32(368))), 0, 4)))
					v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v199
					F__ma_check_print_error(m, l0, int32(8638623), v15)
					mBase = m.M
					v203 = m.ExcPending
					if v203 != 0 {
						return int32(0)
					} else {
						v209 = int32(1)
						m.G0 = v15 + int32(16)
						return v209
					}
				} else {
					v174 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1460, 4))) = v174
					v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1456, 4)))
					v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1452, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1452, 8))) = int64(0)
					v182 = F__ma_writeinfo(m, l1, int32(2))
					mBase = m.M
					v183 = m.ExcPending
					if v183 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1460, 4))) = v177 + v178
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1452, 4))) = v178
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1456, 4))) = v177
						if v182 == int32(0) {
							v209 = v174
							m.G0 = v15 + int32(16)
							return v209
						} else {
							v195 = m.G1
							v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+int32(368))), 0, 4)))
							v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v199
							F__ma_check_print_error(m, l0, int32(8638623), v15)
							mBase = m.M
							v203 = m.ExcPending
							if v203 != 0 {
								return int32(0)
							} else {
								v209 = int32(1)
								m.G0 = v15 + int32(16)
								return v209
							}
						}
					}
				}
			}
		} else {
			v174 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1460, 4))) = v174
			v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1456, 4)))
			v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1452, 4)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1452, 8))) = int64(0)
			v182 = F__ma_writeinfo(m, l1, int32(2))
			mBase = m.M
			v183 = m.ExcPending
			if v183 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1460, 4))) = v177 + v178
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1452, 4))) = v178
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 1456, 4))) = v177
				if v182 == int32(0) {
					v209 = v174
					m.G0 = v15 + int32(16)
					return v209
				} else {
					v195 = m.G1
					v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195+int32(368))), 0, 4)))
					v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v199
					F__ma_check_print_error(m, l0, int32(8638623), v15)
					mBase = m.M
					v203 = m.ExcPending
					if v203 != 0 {
						return int32(0)
					} else {
						v209 = int32(1)
						m.G0 = v15 + int32(16)
						return v209
					}
				}
			}
		}
	}
}
