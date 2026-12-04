package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN9Log_event12write_headerEP16Log_event_writerm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int64
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v49 int64
	_ = v49
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v65 int64
	_ = v65
	var v66 int64
	_ = v66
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
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v92 int64
	_ = v92
	var v93 int64
	_ = v93
	var v100 int64
	_ = v100
	var v101 int64
	_ = v101
	var v102 int64
	_ = v102
	var v103 int64
	_ = v103
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v128 int64
	_ = v128
	var v130 int32
	_ = v130
	var v132 int64
	_ = v132
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	v8 = m.G0
	v9 = int32(32)
	v10 = v8 - v9
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = l2 + v12 + int32(19)
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 1))))
	if v17&v9 == int32(0) {
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
		v23 = int32(1)
		if base.Ui32(v23) < base.Ui32(v22-v23) {
			v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
			if v29 != int64(0) {
			} else {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4)))
				if v36 == int32(3) {
					v40 = v32 + int32(48)
					v41 = F___pthread_mutex_lock(m, v40)
					mBase = m.M
					v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 8)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 36, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 4)))
					v45 = F___pthread_mutex_unlock(m, v40)
					mBase = m.M
					v65 = v42 + base.I64_extend_i32_s(v44-v43)
				} else {
					v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 8)))
					if v36 == int32(2) {
						v54 = int32(40)
					} else {
						v54 = int32(16)
					}
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v54)), 0, 4)))
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
					v65 = v49 + base.I64_extend_i32_s(v56-v57)
				}
				v66 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v65 + v66
			}
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
		}
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(0)
	}
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v69 == int32(0) {
		v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
		if v72 != 0 {
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 7416, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v73
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 7420, 4)))
			v110 = v73
			v114 = v75
		} else {
			v76 = m.G1
			v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76+int32(372))), 0, 4)))
			if v79 != 0 {
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 7416, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v80
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 7420, 4)))
				v110 = v80
				v114 = v82
			} else {
				v86 = m.G0
				v87 = int32(16)
				v88 = v86 - v87
				m.G0 = v88
				v91 = F___clock_gettime(m, int32(0), v88)
				mBase = m.M
				v92 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 8)))
				v93 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 8, 4))))
				m.G0 = v88 + v87
				v100 = base.I64_div_u_s(v93, int64(1000))
				v101 = v92*int64(1000000) + v100
				v102 = int64(1000000)
				v103 = base.I64_div_u_s(v101, v102)
				v104 = base.I32_wrap_i64(v103)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v104
				v110 = v104
				v114 = base.I32_wrap_i64(v101 - v103*v102)
			}
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v114
		v116 = v110
	} else {
		v116 = v69
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v116
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 16, 4)))
	v123 = m.T0[v122].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		return int32(0)
	} else {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 1))) = uint8(v123)
		v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 13, 4))) = uint32(v128)
		v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 2))))
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 17, 2))) = uint16(v130)
		v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 5, 8))) = base.I64_rotl(v132, int64(32))
		v136 = F__ZN16Log_event_writer12write_headerEPhm(m, l1, v10)
		mBase = m.M
		v137 = m.ExcPending
		if v137 != 0 {
			return int32(0)
		} else {
			m.G0 = v10 + int32(32)
			return base.B2i32(v136 != int32(0))
		}
	}
}
func F__ZN9Log_event14read_log_eventEP11st_io_cachePiPK28Format_description_log_eventccm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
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
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v185 int64
	_ = v185
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v323 int32
	_ = v323
	var v360 int32
	_ = v360
	var v367 int32
	_ = v367
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v406 int32
	_ = v406
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v415, v415__h uint64
	_, _ = v415, v415__h
	var v419, v419__h uint64
	_, _ = v419, v419__h
	var v423, v423__h uint64
	_, _ = v423, v423__h
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v469 int32
	_ = v469
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v485 int32
	_ = v485
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v573, v573__h uint64
	_, _ = v573, v573__h
	var v576 int32
	_ = v576
	var v581 int32
	_ = v581
	var v586 int32
	_ = v586
	var v594 int32
	_ = v594
	var v599 int32
	_ = v599
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v610 int32
	_ = v610
	var v616 int32
	_ = v616
	var v640 int32
	_ = v640
	var v641 int64
	_ = v641
	var v644 int32
	_ = v644
	var v647 int32
	_ = v647
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v659 int32
	_ = v659
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v681 int32
	_ = v681
	var v687 int32
	_ = v687
	v6 = int32(0)
	v21, v21__h = 0x0, 0x0
	v27 = m.G0
	v29 = v27 - int32(48)
	m.G0 = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4))) = int32(18521900)
	base.Simd_p_v128_store(m, v29, int32(28), v21, v21__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 2))) = uint16(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4))) = v6
	goto L2
L1:
	;
	v674 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 1))))
	if v674 == int32(1) {
		goto L179
	} else {
		goto L180
	}
L2:
	;
	v42 = m.G0
	v44 = v42 + int32(-64)
	m.G0 = v44
	v47 = v29 + int32(24)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 1))))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v51 = v49 + int32(19)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if base.Ui32(v51) <= base.Ui32(v52) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	v673 = v594
	goto L1
L4:
	;
	v640 = int32(m.ExcTag)
	v641 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v29
	v644 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 1))))
	if v644 == int32(1) {
		goto L170
	} else {
		goto L171
	}
L5:
	;
	m.G0 = v44 - int32(-64)
	switch v367 + int32(9) {
	case 0:
		goto L104
	default:
		goto L103
	case 2:
		goto L105
	case 3:
		goto L106
	case 4:
		goto L107
	case 6:
		goto L108
	case 7:
		v586 = int32(8666064)
		v594 = v6
		goto L101
	case 8:
		v673 = v6
		goto L1
	case 9:
		goto L102
	}
L6:
	;
	v78 = int32(-5)
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 41, 4)))
	v83 = F__ZN6String6appendEPKcm(m, v47, v42+int32(-32), int32(19))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L4
	} else {
		goto L18
	}
L7:
	;
	v55, v55__h = base.Simd_p_v128_load(m, v49, int32(0))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 15, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v51
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 47, 4))) = v56
	base.Simd_p_v128_store(m, v44, int32(32), v55, v55__h)
	goto L6
L8:
	;
	goto L9
L9:
	;
	v64 = F__my_b_read(m, l0, v42+int32(-32), int32(19))
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L4
	} else {
		goto L10
	}
L10:
	;
	if v64 == int32(0) {
		goto L6
	} else {
		goto L11
	}
L11:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if int32(0) < v70 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v73 = int32(-6)
	goto L14
L13:
	;
	v73 = int32(-3)
	goto L14
L14:
	;
	if v70 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v75 = v73
	goto L17
L16:
	;
	v75 = int32(-1)
	goto L17
L17:
	;
	v367 = v75
	goto L5
L18:
	;
	if v83 != 0 {
		v367 = v78
		goto L5
	} else {
		goto L19
	}
L19:
	;
	if base.Ui32(v79) < base.Ui32(int32(19)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v367 = int32(-2)
	goto L5
L21:
	;
	goto L22
L22:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397932, 0, 4)))
	v91 = v89 + int32(1192)
	if base.Ui32(v91) < base.Ui32(l4) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v93 = l4
	goto L25
L24:
	;
	v93 = v91
	goto L25
L25:
	;
	if base.Ui32(v93) < base.Ui32(v79) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v367 = int32(-7)
	goto L5
L27:
	;
	goto L28
L28:
	;
	v97 = v29 + int32(28)
	if v79 == int32(19) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 4)))
	if v184 != 0 {
		goto L61
	} else {
		goto L62
	}
L30:
	;
	v101 = v79 - int32(19)
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	v103 = v101 + v102
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 4)))
	if base.Ui32(v103) < base.Ui32(v104) {
		goto L35
	} else {
		goto L36
	}
L31:
	;
	if v164 == int32(0) {
		goto L29
	} else {
		goto L54
	}
L32:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4))) = v156 + v101
	v164 = int32(0)
	goto L31
L33:
	;
	v164 = int32(1)
	goto L31
L34:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	v114 = v112 + v113
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v116+v101) <= base.Ui32(v115) {
		goto L40
	} else {
		goto L41
	}
L35:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v108 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106+v103)), 0, 1))) = uint8(v108)
	goto L34
L36:
	;
	goto L37
L37:
	;
	v110 = F__ZN13Binary_string18realloc_with_extraEm(m, v97, v103)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L4
	} else {
		goto L38
	}
L38:
	;
	if v110 != 0 {
		goto L33
	} else {
		goto L39
	}
L39:
	;
	goto L34
L40:
	;
	if v101 != 0 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	v123 = F__my_b_read(m, l0, v114, v101)
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L4
	} else {
		goto L46
	}
L43:
	;
	base.MemoryCopy(m, v114, v116, v101)
	goto L45
L44:
	;
	goto L45
L45:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v120 + v101
	goto L32
L46:
	;
	if v123 == int32(0) {
		goto L32
	} else {
		goto L47
	}
L47:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 16, 1))))
	if v127 != int32(1) {
		goto L33
	} else {
		goto L48
	}
L48:
	;
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 4)))
	v131 = int32(1)
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4)))
	if base.Ui32(v132) <= base.Ui32(v131) {
		goto L49
	} else {
		goto L50
	}
L49:
	;
	v135 = v131
	goto L51
L50:
	;
	v135 = v132
	goto L51
L51:
	;
	if base.Ui32(v130) <= base.Ui32(v135&int32(-8)+int32(8)) {
		goto L33
	} else {
		goto L52
	}
L52:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27414904, 0, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 17, 1))))
	v147 = F_my_realloc(m, v143, v135, v144<<(uint(int32(16))%32))
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L4
	} else {
		goto L53
	}
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 8, 4))) = v135
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4))) = v147
	goto L33
L54:
	;
	v167 = m.G1
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167+int32(368))), 0, 4)))
	goto L55
L55:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4)))
	if v171 == int32(48) {
		v367 = v78
		goto L5
	} else {
		goto L56
	}
L56:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if int32(0) <= v176 {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v179 = int32(-6)
	goto L59
L58:
	;
	v179 = int32(-3)
	goto L59
L59:
	;
	v367 = v179
	goto L5
L60:
	;
	F_my_free(m, v207)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L4
	} else {
		goto L100
	}
L61:
	;
	v185 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 184, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 16, 8))) = v185
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 192, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 24, 4))) = v187
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v191 == int32(2) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L63
L63:
	;
	if v79 == int32(19) {
		goto L87
	} else {
		goto L88
	}
L64:
	;
	v194 = int32(40)
	goto L66
L65:
	;
	v194 = int32(16)
	goto L66
L66:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v194)), 0, 4)))
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 28, 4))) = v196 + (v197 - (v79 + v198))
	v203 = v79 + v48
	v207 = F_my_malloc(m, v203+int32(17), int32(16))
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L4
	} else {
		goto L67
	}
L67:
	;
	if v207 == int32(0) {
		v367 = v78
		goto L5
	} else {
		goto L68
	}
L68:
	;
	if v48 != 0 {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	base.MemoryCopy(m, v207, v211, v48)
	goto L71
L70:
	;
	goto L71
L71:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	v214 = v213 + v48
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 9, 4))) = v215
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v79 + int32(13)
	v220 = int32(4)
	v224 = v207 + v48
	v226 = v224 + v220
	v228 = v42 + int32(-52)
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 144, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 140, 4)))
	v235 = m.G0
	v237 = v235 - int32(16)
	m.G0 = v237
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752088, 0, 4)))
	v242 = m.T0[v241].(func(*base.Module, int32, int32) int32)(m, int32(1), v234)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L4
	} else {
		goto L72
	}
L72:
	;
	v248 = v237 - (v242+int32(15))&int32(-16)
	m.G0 = v248
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4)))
	v255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752092, 0, 4)))
	v256 = m.T0[v255].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, v248, l2+int32(152), v231, v42+int32(-48), int32(16), int32(2), int32(1), v234)
	mBase = m.M
	v257 = m.ExcPending
	if v257 != 0 {
		goto L4
	} else {
		goto L73
	}
L73:
	;
	if v256 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752096, 0, 4)))
	v264 = m.T0[v263].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v248, v214+v220, v79-v220, v226, v237+int32(12))
	mBase = m.M
	v265 = m.ExcPending
	if v265 != 0 {
		goto L4
	} else {
		goto L77
	}
L75:
	;
	v282 = v256
	goto L76
L76:
	;
	m.G0 = v237 + int32(16)
	if v282 != 0 {
		goto L60
	} else {
		goto L82
	}
L77:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 8, 4))) = v250 - v266
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752100, 0, 4)))
	v274 = m.T0[v273].(func(*base.Module, int32, int32, int32) int32)(m, v248, v266+v226, v237+int32(8))
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L4
	} else {
		goto L78
	}
L78:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 8, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v228)), 0, 4))) = v276 + v277
	if v264 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v280 = v264
	goto L81
L80:
	;
	v280 = v274
	goto L81
L81:
	;
	v282 = v280
	goto L76
L82:
	;
	v287 = int32(1)
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 9, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 9, 4))) = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 4))) = v289
	v292 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 1))))
	if v292 == v287 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v295 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 1))) = uint8(v295)
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4)))
	F_my_free(m, v297)
	mBase = m.M
	v299 = m.ExcPending
	if v299 != 0 {
		goto L4
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v300 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 20, 1))) = uint8(v300)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 4))) = v203 + v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4))) = v203
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v207
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = int32(18521900)
	goto L63
L86:
	;
	goto L85
L87:
	;
	v367 = int32(0)
	goto L5
L88:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	goto L90
L89:
	;
	goto L87
L90:
	;
	goto L89
L100:
	;
	v367 = int32(-9)
	goto L5
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(0)
	v599 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4)))
	if base.Ui32(int32(19)) <= base.Ui32(v599) {
		goto L165
	} else {
		goto L166
	}
L102:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 32, 4)))
	v393 = int32(0)
	v394 = m.G0
	v396 = v394 - int32(80)
	m.G0 = v396
	v399 = v29 + int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4))) = v393
	if base.Ui32(v392) <= base.Ui32(int32(18)) {
		goto L110
	} else {
		goto L111
	}
L103:
	;
	v586 = int32(8522327)
	v594 = v6
	goto L101
L104:
	;
	v586 = int32(8628291)
	v594 = v6
	goto L101
L105:
	;
	v586 = int32(8608127)
	v594 = v6
	goto L101
L106:
	;
	v586 = int32(8675398)
	v594 = v6
	goto L101
L107:
	;
	v586 = int32(8410044)
	v594 = v6
	goto L101
L108:
	;
	v586 = int32(8523567)
	v594 = v6
	goto L101
L109:
	;
	m.G0 = v396 + int32(80)
	if v560 != 0 {
		goto L161
	} else {
		goto L162
	}
L110:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4))) = int32(8684647)
	v560 = v393
	goto L109
L111:
	;
	goto L112
L112:
	;
	v406 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 4, 1))))
	switch v406 - int32(1) {
	case 0:
		goto L114
	default:
		goto L116
	case 14:
		goto L115
	}
L113:
	;
	if l3 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L114:
	;
	v485 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4))) = v485
	v492 = v485
	goto L113
L115:
	;
	if base.Ui32(v392) < base.Ui32(int32(76)) {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
	v492 = v409
	goto L113
L117:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4))) = int32(8596995)
	v560 = int32(0)
	goto L109
L118:
	;
	v412 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 69, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 64, 2))) = uint16(v412)
	v424 = int32(16)
	base.Simd_p_fx134(m, v391, v396)
	v426 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 65, 1))) = uint8(v426)
	v433 = F__ZN28Format_description_log_event20master_version_splitC2EPKc(m, v396+int32(8), v396+v424)
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L4
	} else {
		goto L120
	}
L119:
	;
	if v469 < int32(0) {
		v492 = int32(255)
		goto L113
	} else {
		goto L130
	}
L120:
	;
	v435 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 2))))
	v436 = int32(8)
	v442 = (v435<<(uint(v436)%32) | int32(base.Ui32(v435)>>(uint(v436)%32))) & int32(65535)
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 4, 4)))
	if v445 == int32(1) {
		goto L121
	} else {
		goto L122
	}
L121:
	;
	v448 = int32(16752741)
	goto L123
L122:
	;
	v448 = int32(16752738)
	goto L123
L123:
	;
	v449 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 0, 2))))
	v450 = int32(8)
	v456 = (v449<<(uint(v450)%32) | int32(base.Ui32(v449)>>(uint(v450)%32))) & int32(65535)
	if v442 != v456 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	if base.Ui32(v442) < base.Ui32(v456) {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	goto L126
L126:
	;
	v462 = int32(2)
	v464 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433+v462)), 0, 1))))
	v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448+v462)), 0, 1))))
	v469 = v464 - v467
	goto L119
L127:
	;
	v461 = int32(-1)
	goto L129
L128:
	;
	v461 = int32(1)
	goto L129
L129:
	;
	v469 = v461
	goto L119
L130:
	;
	v473 = v392 - int32(5)
	if base.Ui32(v473) < base.Ui32(int32(76)) {
		goto L117
	} else {
		goto L131
	}
L131:
	;
	v477 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391+v473)), 0, 1))))
	v492 = v477
	goto L113
L132:
	;
	if v492 != int32(255) {
		goto L151
	} else {
		goto L152
	}
L133:
	;
	v495 = int32(0)
	if v492 == v495 {
		v523 = v495
		goto L135
	} else {
		goto L136
	}
L134:
	;
	if v523 == int32(0) {
		goto L132
	} else {
		goto L144
	}
L135:
	;
	goto L134
L136:
	;
	if v492 == int32(255) {
		v523 = v495
		goto L135
	} else {
		goto L137
	}
L137:
	;
	v501 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 4, 1))))
	if v501 != int32(15) {
		v512 = int32(0)
		goto L138
	} else {
		goto L139
	}
L138:
	;
	v514 = v392 - int32(4)
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514+v391)), 0, 4)))
	v518 = F_crc32_z(m, int32(0), v391, v514)
	mBase = m.M
	if v512 != 0 {
		goto L141
	} else {
		goto L142
	}
L139:
	;
	v504 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 17, 2))))
	if v504&int32(1) == int32(0) {
		v512 = v504
		goto L138
	} else {
		goto L140
	}
L140:
	;
	v510 = v504 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 17, 1))) = uint8(v510)
	v512 = v504
	goto L138
L141:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 17, 1))) = uint8(v512)
	goto L143
L142:
	;
	goto L143
L143:
	;
	v523 = base.B2i32(v516 != v518)
	goto L135
L144:
	;
	v526 = m.G1
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526+int32(372))), 0, 4)))
	goto L146
L145:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 4)))
	v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542)), 0, 4)))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v543)), 2976, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4))) = v544
	v560 = int32(0)
	goto L109
L146:
	;
	if v529 != 0 {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v530 = m.G1
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530+int32(372))), 0, 4)))
	goto L150
L148:
	;
	goto L149
L149:
	;
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406132, 0, 4)))
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 60, 4)))
	v541 = v538 + int32(4)
	goto L145
L150:
	;
	v541 = v533 + int32(2516)
	goto L145
L151:
	;
	v550 = v392 - int32(4)
	if v492 != 0 {
		goto L154
	} else {
		goto L155
	}
L152:
	;
	v556 = v392
	goto L153
L153:
	;
	v557 = F__ZN9Log_event26read_log_event_no_checksumEPKhmPPKcPK28Format_description_log_event(m, v391, v556, v399, l2)
	mBase = m.M
	v558 = m.ExcPending
	if v558 != 0 {
		goto L4
	} else {
		goto L160
	}
L154:
	;
	v551 = v550
	goto L156
L155:
	;
	v551 = v392
	goto L156
L156:
	;
	if v406 == int32(15) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v554 = v550
	goto L159
L158:
	;
	v554 = v551
	goto L159
L159:
	;
	v556 = v554
	goto L153
L160:
	;
	v560 = v557
	goto L109
L161:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4)))
	v570 = v29 + int32(28)
	v571 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v570)), 16, 2))) = uint16(v571)
	v573, v573__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v570, v571, v573, v573__h)
	v576 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 42, 1))) = uint8(v576)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 16, 4))) = v568
	goto L163
L162:
	;
	goto L163
L163:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4)))
	if v581 == int32(0) {
		v673 = v560
		goto L1
	} else {
		goto L164
	}
L164:
	;
	v586 = v581
	v594 = v560
	goto L101
L165:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4)))
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 9, 4)))
	v604 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v602)), 4, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 8, 4))) = v604
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4))) = v603
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v586
	F__Z15sql_print_errorPKcz(m, int32(8431937), v29)
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L4
	} else {
		goto L168
	}
L166:
	;
	goto L167
L167:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4))) = v586
	F__Z15sql_print_errorPKcz(m, int32(8909908), v29+int32(16))
	mBase = m.M
	v616 = m.ExcPending
	if v616 != 0 {
		goto L4
	} else {
		goto L169
	}
L168:
	;
	v673 = v594
	goto L1
L169:
	;
	goto L3
L170:
	;
	v647 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 1))) = uint8(v647)
	goto L173
L171:
	;
	goto L172
L172:
	;
	{
		m.ExcTag = uint32(v640)
		m.ExcVals[0] = uint64(v641)
		m.ExcPending = 1
	}
	goto L177
L173:
	;
	v649 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4)))
	F_my_free(m, v649)
	mBase = m.M
	v651 = m.ExcPending
	if v651 != 0 {
		goto L175
	} else {
		goto L176
	}
L174:
	;
	goto L172
L175:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v659 = m.ExcPending
	if v659 != 0 {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	goto L174
L177:
	;
	return int32(0)
L178:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L179:
	;
	v677 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 1))) = uint8(v677)
	goto L182
L180:
	;
	goto L181
L181:
	;
	m.G0 = v29 + int32(48)
	return v673
L182:
	;
	v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 28, 4)))
	F_my_free(m, v679)
	mBase = m.M
	v681 = m.ExcPending
	if v681 != 0 {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	goto L181
L184:
	;
	m.ExcPending = 0
	m.G0 = v29
	F__ZSt9terminatev(m)
	mBase = m.M
	v687 = m.ExcPending
	if v687 != 0 {
		goto L177
	} else {
		goto L186
	}
L185:
	;
	goto L183
L186:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN9log_crypt6appendEPhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v22 = l0 + int32(256)
	v24 = l1
	v25 = l2
	goto L2
L1:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L2:
	;
	v35 = int32(256)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	v37 = v36 + v25
	if base.Ui32(v35) <= base.Ui32(v37) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v15 + int32(16)
	return v134
L4:
	;
	v40 = v35
	goto L6
L5:
	;
	v40 = v37
	goto L6
L6:
	;
	v41 = v40 - v36
	if v41 != 0 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	base.MemoryCopy(m, l0+v36, v24, v41)
	goto L9
L8:
	;
	goto L9
L9:
	;
	if base.Ui32(int32(16)) <= base.Ui32(v37) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L3
L11:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	v84 = v48 - v83
	if v84 != 0 {
		goto L23
	} else {
		goto L24
	}
L12:
	;
	goto L15
L13:
	;
	goto L14
L14:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4))) = v70 + int32(1)
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4))) = v74 + v25
	v79 = l0 + int32(512) + v70<<(uint(int32(3))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 4))) = v24
	v134 = v24 + v25
	goto L10
L15:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
	v48 = v40 & int32(496)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752096, 0, 4)))
	v53 = m.T0[v52].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v46, l0, v48, v22, v15+int32(12))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	m.ExcPending = 0
	m.G0 = v15
	F__ZSt9terminatev(m)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	if v53 == int32(0) {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8882951), int32(8702310), int32(584))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	goto L1
L21:
	;
	return int32(0)
L22:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L23:
	;
	base.MemoryCopy(m, v24, v83+v22, v84)
	goto L25
L24:
	;
	goto L25
L25:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4)))
	if v87 != 0 {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v92 = l0 + int32(516)
	v93 = v22
	v95 = int32(0)
	goto L29
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4))) = int32(0)
	v131 = v24 + v84
	v132 = v25 - v84
	if v132 != 0 {
		v24 = v131
		v25 = v132
		goto L2
	} else {
		goto L35
	}
L29:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	if v101 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L28
L31:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92-int32(4))), 0, 4)))
	base.MemoryCopy(m, v104, v93, v101)
	goto L33
L32:
	;
	goto L33
L33:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4))) = v106 - v107
	v114 = v95 + int32(1)
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4)))
	if base.Ui32(v114) < base.Ui32(v115) {
		v92 = v92 + int32(8)
		v93 = v93 + v107
		v95 = v114
		goto L29
	} else {
		goto L34
	}
L34:
	;
	goto L30
L35:
	;
	v134 = v131
	goto L10
}
func F__ZN9log_crypt6finishEv(m *base.Module, l0 int32) {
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v11
	if v11 == int32(0) {
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
		v33 = l0 + int32(256)
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752100, 0, 4)))
		v38 = m.T0[v37].(func(*base.Module, int32, int32, int32) int32)(m, v31, v33, v9+int32(12))
		mBase = m.M
		v39 = m.ExcPending
		if v39 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v38 == int32(0) {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4)))
				if v54 != 0 {
					v58 = l0 + int32(516)
					v60 = v33
					v62 = int32(0)
					for {
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
						if v63 != 0 {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58-int32(4))), 0, 4)))
							base.MemoryCopy(m, v66, v60, v63)
						} else {
						}
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4))) = v68 - v69
						v76 = v62 + int32(1)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4)))
						if base.Ui32(v76) < base.Ui32(v77) {
							v58 = v58 + int32(8)
							v60 = v60 + v69
							v62 = v76
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4))) = int32(0)
				m.G0 = v9 + int32(16)
				return
			} else {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8882839), int32(8702310), int32(538))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752096, 0, 4)))
		v22 = m.T0[v21].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v15, l0, v11, l0+int32(256), v9+int32(12))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			if v22 == int32(0) {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 640, 4)))
				v33 = l0 + int32(256)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752100, 0, 4)))
				v38 = m.T0[v37].(func(*base.Module, int32, int32, int32) int32)(m, v31, v33, v9+int32(12))
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if v38 == int32(0) {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4)))
						if v54 != 0 {
							v58 = l0 + int32(516)
							v60 = v33
							v62 = int32(0)
							for {
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
								if v63 != 0 {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58-int32(4))), 0, 4)))
									base.MemoryCopy(m, v66, v60, v63)
								} else {
								}
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4)))
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 632, 4))) = v68 - v69
								v76 = v62 + int32(1)
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4)))
								if base.Ui32(v76) < base.Ui32(v77) {
									v58 = v58 + int32(8)
									v60 = v60 + v69
									v62 = v76
									continue
								} else {
									break
								}
								break
							}
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 636, 4))) = int32(0)
						m.G0 = v9 + int32(16)
						return
					} else {
						F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8882839), int32(8702310), int32(538))
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							m.ExcPending = 0
							m.G0 = v9
							F__ZSt9terminatev(m)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			} else {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8882888), int32(8702310), int32(536))
				mBase = m.M
				v30 = m.ExcPending
				if v30 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
