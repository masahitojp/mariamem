package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN8DatetimeC2EP3THDPiPK10my_decimal11date_mode_tj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int64
	_ = v20
	var v24 int32
	_ = v24
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	var v36 int64
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v13 = v10 + int32(8)
	v18 = F__Z18my_decimal2secondsPK10my_decimalPyPmS3_(m, l3, v13, v10+int32(16), v10+int32(24))
	mBase = m.M
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 1))) = uint8(v18)
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 13, 1))) = uint8(base.B2i32(base.Ui64(int64(9223372036854775806)) < base.Ui64(v20)))
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 1))))
	if v24&int32(1) != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(2)
		v42 = int32(-2)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v42
		v44 = v42
	} else {
		v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8)))
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
		v36 = F_number_to_datetime_or_date(m, v31, v32, l0, base.I64_extend_i32_u(l4&int32(58720256)), l2)
		mBase = m.M
		if v36 == int64(-1) {
			v42 = int32(-2)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v42
			v44 = v42
		} else {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			if v39 != 0 {
				v44 = v39
			} else {
				v42 = int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v42
				v44 = v42
			}
		}
	}
	v46 = l4 & int32(96)
	if v44 != int32(1) {
		switch int32(base.Ui32(v46)>>(uint(int32(5))%32)) - int32(1) {
		case 0:
			if v44 != int32(1) {
			} else {
				v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l5)<<(uint(int32(3))%32))), 18550368, 4)))
				v81 = base.I32_rem_s(v75, v80)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v75 - v81
			}
			m.G0 = v10 + int32(32)
			return l0
		case 1:
			v84 = v44
			if v84 != int32(1) {
				m.G0 = v10 + int32(32)
				return l0
			} else {
				F__ZN8Datetime19round_or_invalidateEP3THDjPi(m, l0, l1, l5, l2)
				mBase = m.M
				v88 = m.ExcPending
				if v88 != 0 {
					return int32(0)
				} else {
					m.G0 = v10 + int32(32)
					return l0
				}
			}
		case 2:
			m.G0 = v10 + int32(32)
			return l0
		default:
			if v44 != int32(1) {
			} else {
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l5)<<(uint(int32(3))%32))), 18550368, 4)))
				v70 = base.I32_rem_s(v64, v69)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v64 - v70
			}
			m.G0 = v10 + int32(32)
			return l0
		}
	} else {
		if v46 != int32(64) {
			switch int32(base.Ui32(v46)>>(uint(int32(5))%32)) - int32(1) {
			case 0:
				if v44 != int32(1) {
				} else {
					v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l5)<<(uint(int32(3))%32))), 18550368, 4)))
					v81 = base.I32_rem_s(v75, v80)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v75 - v81
				}
				m.G0 = v10 + int32(32)
				return l0
			case 1:
				v84 = v44
				if v84 != int32(1) {
					m.G0 = v10 + int32(32)
					return l0
				} else {
					F__ZN8Datetime19round_or_invalidateEP3THDjPi(m, l0, l1, l5, l2)
					mBase = m.M
					v88 = m.ExcPending
					if v88 != 0 {
						return int32(0)
					} else {
						m.G0 = v10 + int32(32)
						return l0
					}
				}
			case 2:
				m.G0 = v10 + int32(32)
				return l0
			default:
				if v44 != int32(1) {
				} else {
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(6)-l5)<<(uint(int32(3))%32))), 18550368, 4)))
					v70 = base.I32_rem_s(v64, v69)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v64 - v70
				}
				m.G0 = v10 + int32(32)
				return l0
			}
		} else {
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
			F__ZN8Temporal28datetime_round_or_invalidateEP3THDjPim(m, l0, l1, int32(6), l2, v52)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				return int32(0)
			} else {
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				v84 = v57
				if v84 != int32(1) {
					m.G0 = v10 + int32(32)
					return l0
				} else {
					F__ZN8Datetime19round_or_invalidateEP3THDjPi(m, l0, l1, l5, l2)
					mBase = m.M
					v88 = m.ExcPending
					if v88 != 0 {
						return int32(0)
					} else {
						m.G0 = v10 + int32(32)
						return l0
					}
				}
			}
		}
	}
}
func F__ZN8PageBulk10finishPageILNS_6formatE1EEEvv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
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
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v87 int64
	_ = v87
	var v90 int64
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v129 int32
	_ = v129
	var v133 int64
	_ = v133
	var v134 int32
	_ = v134
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v161 int32
	_ = v161
	var v164 int64
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v255 int64
	_ = v255
	var v258 int64
	_ = v258
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v297 int32
	_ = v297
	var v301 int64
	_ = v301
	var v302 int32
	_ = v302
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v329 int32
	_ = v329
	var v332 int64
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v392 int32
	_ = v392
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v405 int64
	_ = v405
	var v408 int64
	_ = v408
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v424 int32
	_ = v424
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v435 int32
	_ = v435
	var v447 int32
	_ = v447
	var v451 int64
	_ = v451
	var v452 int32
	_ = v452
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v466 int32
	_ = v466
	var v479 int32
	_ = v479
	var v482 int64
	_ = v482
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v492 int32
	_ = v492
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v542 int32
	_ = v542
	var v544 int32
	_ = v544
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v566 int64
	_ = v566
	var v569 int64
	_ = v569
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v608 int32
	_ = v608
	var v612 int64
	_ = v612
	var v613 int32
	_ = v613
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v640 int32
	_ = v640
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v647 int64
	_ = v647
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v654 int32
	_ = v654
	var v660 int64
	_ = v660
	var v664 int32
	_ = v664
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v674 int32
	_ = v674
	var v677 int32
	_ = v677
	v2 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v19 = v16 + v18
	v20 = int32(-10)
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 97, 2))))
	v22 = int32(8)
	v28 = v21<<(uint(v22)%32) | int32(base.Ui32(v21)>>(uint(v22)%32)) + int32(99)
	if v28&int32(65535) == int32(112) {
		v351 = v20
		v353 = v2
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v375 = int32(28672)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 0, 2))) = uint16(v375)
	v377 = int32(1)
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 107, 1))))
	v383 = v367 + v377 | v380&int32(-16)
	v385 = l0 + int32(8)
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v387&v377 == int32(0) {
		goto L58
	} else {
		goto L59
	}
L2:
	;
	v367 = v353
	v369 = v351 + v19 - int32(2)
	goto L1
L3:
	;
	v34 = l0 + int32(8)
	v36 = v20
	v38 = v2
	v40 = v28
	goto L4
L4:
	;
	v47 = v40 & int32(65535)
	v49 = v38 + int32(1)
	if v49 != int32(4) {
		v182 = v36
		v183 = v49
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v182 == int32(-10) {
		v351 = v182
		v353 = v183
		goto L2
	} else {
		goto L31
	}
L6:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188+v47-int32(2))), 0, 2))))
	v193 = int32(8)
	v198 = int32(65535)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v205 = ((v192<<(uint(v193)%32)|int32(base.Ui32(v192)>>(uint(v193)%32)))&v198 + v47) & (v202 + v198)
	if v205&v198 != int32(112) {
		v36 = v182
		v38 = v183
		v40 = v205
		goto L4
	} else {
		goto L30
	}
L7:
	;
	v53 = v36 - int32(2)
	v55 = int32(8)
	v61 = v40<<(uint(v55)%32) | int32(base.Ui32(v40&int32(65280))>>(uint(v55)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v53)), 0, 2))) = uint16(v61)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v64 = int32(0)
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v73 = v70 + v47 - int32(5)
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	v78 = v74&int32(-16) | int32(4)
	if base.B2i32(v65&int32(1) == v64)&base.B2i32(v78 == v74) != 0 {
		v182 = v53
		v183 = v64
		goto L6
	} else {
		goto L8
	}
L8:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v78)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 168, 4)))
	v87 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v87) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v161&int32(1) != 0 {
		v182 = v53
		v183 = v64
		goto L6
	} else {
		goto L27
	}
L10:
	;
	v90 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v63, int32(16), 8))), uint64(v90))
	goto L9
L11:
	;
	goto L12
L12:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 6, 1))))
	v95 = v93 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 6, 1))) = uint8(v95)
	if v93&int32(3) == int32(1) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	goto L9
L14:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4)))
	if v101 == int32(0) {
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
	v109 = v106
	v110 = v101 << (uint(int32(3)) % 32)
	goto L16
L16:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	if v113 != v63 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L13
L18:
	;
	v145 = int32(8)
	v148 = v110 - v145
	if v148 != 0 {
		v109 = v109 + v145
		v110 = v148
		goto L16
	} else {
		goto L26
	}
L19:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(4))), 0, 4)))
	if v117&int32(6) == int32(0) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	if v117&int32(16) != 0 {
		goto L13
	} else {
		goto L21
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109+int32(4))), 0, 4))) = v117 | int32(16)
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 6, 1))))
	if v129&int32(8) != 0 {
		goto L13
	} else {
		goto L22
	}
L22:
	;
	v133 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v63, int32(16), 8)))))
	v134 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 6, 1))))
	if base.Ui64(v133) < base.Ui64(int64(2)) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v141 = int32(8)
	goto L25
L24:
	;
	v141 = int32(0)
	goto L25
L25:
	;
	v142 = v134&int32(247) | v141
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 6, 1))) = uint8(v142)
	goto L9
L26:
	;
	goto L17
L27:
	;
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 8)))
	v165 = int32(1)
	v167 = v73 - v82
	v170 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v34, v164, v63, v165, v165, v167&int32(65535))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	return
L29:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 1))) = uint8(v172)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 516, 4))) = v170 - v174 - int32(7)
	v180 = v167 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v180)
	v182 = v53
	v183 = v64
	goto L6
L30:
	;
	goto L5
L31:
	;
	if base.Ui32(int32(8)) < base.Ui32(v183+int32(5)) {
		v351 = v182
		v353 = v183
		goto L2
	} else {
		goto L32
	}
L32:
	;
	v216 = v182 + v19
	v217 = int32(0)
	v220 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 2))))
	v221 = int32(8)
	v230 = v216&(v217-v202) + (v220<<(uint(v221)%32)|int32(base.Ui32(v220)>>(uint(v221)%32)))&int32(65535) - int32(5)
	v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
	v233 = v231 & int32(-16)
	v235 = v183 + int32(4)
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v237 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v237&int32(1) == v217 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v242 = int32(255)
	if v231&v242 == v233&v242 {
		v367 = v235
		v369 = v216
		goto L1
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))) = uint8(v233)
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 168, 4)))
	v250 = l0 + int32(8)
	v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v255) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L35
L37:
	;
	v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v329&int32(1) != 0 {
		v367 = v235
		v369 = v216
		goto L1
	} else {
		goto L55
	}
L38:
	;
	v258 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v236, int32(16), 8))), uint64(v258))
	goto L37
L39:
	;
	goto L40
L40:
	;
	v261 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 6, 1))))
	v263 = v261 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 6, 1))) = uint8(v263)
	if v261&int32(3) == int32(1) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	goto L37
L42:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 24, 4)))
	if v269 == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 20, 4)))
	v277 = v274
	v278 = v269 << (uint(int32(3)) % 32)
	goto L44
L44:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	if v281 != v236 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	goto L41
L46:
	;
	v313 = int32(8)
	v316 = v278 - v313
	if v316 != 0 {
		v277 = v277 + v313
		v278 = v316
		goto L44
	} else {
		goto L54
	}
L47:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(4))), 0, 4)))
	if v285&int32(6) == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	if v285&int32(16) != 0 {
		goto L41
	} else {
		goto L49
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277+int32(4))), 0, 4))) = v285 | int32(16)
	v297 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 6, 1))))
	if v297&int32(8) != 0 {
		goto L41
	} else {
		goto L50
	}
L50:
	;
	v301 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v236, int32(16), 8)))))
	v302 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 6, 1))))
	if base.Ui64(v301) < base.Ui64(int64(2)) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v309 = int32(8)
	goto L53
L52:
	;
	v309 = int32(0)
	goto L53
L53:
	;
	v310 = v302&int32(247) | v309
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 6, 1))) = uint8(v310)
	goto L37
L54:
	;
	goto L45
L55:
	;
	v332 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 8)))
	v333 = int32(1)
	v335 = v230 - v248
	v338 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v250, v332, v236, v333, v333, v335&int32(65535))
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L28
	} else {
		goto L56
	}
L56:
	;
	v340 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v338)), 0, 1))) = uint8(v340)
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 516, 4))) = v338 - v342 - int32(7)
	v348 = v335 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v348)
	v367 = v235
	v369 = v216
	goto L1
L57:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
	if v503 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L58:
	;
	v392 = int32(255)
	if v380&v392 == v383&v392 {
		goto L57
	} else {
		goto L61
	}
L59:
	;
	goto L60
L60:
	;
	v398 = v379 + int32(107)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 1))) = uint8(v383)
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 168, 4)))
	v405 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v405) {
		goto L63
	} else {
		goto L64
	}
L61:
	;
	goto L60
L62:
	;
	v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v479&int32(1) != 0 {
		goto L57
	} else {
		goto L80
	}
L63:
	;
	v408 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v386, int32(16), 8))), uint64(v408))
	goto L62
L64:
	;
	goto L65
L65:
	;
	v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 6, 1))))
	v413 = v411 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 6, 1))) = uint8(v413)
	if v411&int32(3) == int32(1) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	goto L62
L67:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 24, 4)))
	if v419 == int32(0) {
		goto L66
	} else {
		goto L68
	}
L68:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 20, 4)))
	v427 = v424
	v428 = v419 << (uint(int32(3)) % 32)
	goto L69
L69:
	;
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427)), 0, 4)))
	if v431 != v386 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	goto L66
L71:
	;
	v463 = int32(8)
	v466 = v428 - v463
	if v466 != 0 {
		v427 = v427 + v463
		v428 = v466
		goto L69
	} else {
		goto L79
	}
L72:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427+int32(4))), 0, 4)))
	if v435&int32(6) == int32(0) {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	if v435&int32(16) != 0 {
		goto L66
	} else {
		goto L74
	}
L74:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v427+int32(4))), 0, 4))) = v435 | int32(16)
	v447 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 6, 1))))
	if v447&int32(8) != 0 {
		goto L66
	} else {
		goto L75
	}
L75:
	;
	v451 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v386, int32(16), 8)))))
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 6, 1))))
	if base.Ui64(v451) < base.Ui64(int64(2)) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v459 = int32(8)
	goto L78
L77:
	;
	v459 = int32(0)
	goto L78
L78:
	;
	v460 = v452&int32(247) | v459
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 6, 1))) = uint8(v460)
	goto L62
L79:
	;
	goto L70
L80:
	;
	v482 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 8)))
	v483 = int32(1)
	v485 = v398 - v400
	v488 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v385, v482, v386, v483, v483, v485&int32(65535))
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L28
	} else {
		goto L81
	}
L81:
	;
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 1))) = uint8(v490)
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 516, 4))) = v488 - v492 - int32(7)
	v498 = v485 + int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v498)
	goto L57
L82:
	;
	m.G0 = v14 + int32(16)
	return
L83:
	;
	v506 = int32(2)
	v507 = v503 + v506
	v508 = int32(8)
	v512 = int32(65280)
	v516 = v507<<(uint(v508)%32) | int32(base.Ui32((v507|int32(32768))&v512)>>(uint(v508)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 2))) = uint16(v516)
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v520 = v518 - v519
	v527 = v520<<(uint(v508)%32) | int32(base.Ui32(v520&v512)>>(uint(v508)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 10, 2))) = uint16(v527)
	v531 = v19 - int32(10) - v369
	v533 = base.I32_div_s(v531, v506)
	v535 = v533 + int32(1)
	v542 = v535<<(uint(v508)%32) | int32(base.Ui32(v535&v512)>>(uint(v508)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 2))) = uint16(v542)
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	F__ZN5mtr_t6memcpyILNS_10write_typeE1EEEvRK11buf_block_tPvPKvm(m, v385, v544, v519+int32(38), v14+v508, int32(6))
	mBase = m.M
	v551 = m.ExcPending
	if v551 != 0 {
		goto L28
	} else {
		goto L84
	}
L84:
	;
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 760, 4)))
	v557 = F__ZN5mtr_t5writeILj2ELNS_10write_typeE1EmEEbRK11buf_block_tPvT1_(m, v385, v552, v553+int32(54), v556)
	mBase = m.M
	v558 = m.ExcPending
	if v558 != 0 {
		goto L28
	} else {
		goto L85
	}
L85:
	;
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 728, 4)))
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 168, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 732, 4)))
	v566 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 8)))
	if base.Ui64(int64(-8589934592)) <= base.Ui64(v566) {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v640 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 14, 1))))
	if v640&int32(1) != 0 {
		goto L82
	} else {
		goto L104
	}
L87:
	;
	v569 = int64(2)
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v559, int32(16), 8))), uint64(v569))
	goto L86
L88:
	;
	goto L89
L89:
	;
	v572 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 6, 1))))
	v574 = v572 | int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 6, 1))) = uint8(v574)
	if v572&int32(3) == int32(1) {
		goto L90
	} else {
		goto L91
	}
L90:
	;
	goto L86
L91:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 24, 4)))
	if v580 == int32(0) {
		goto L90
	} else {
		goto L92
	}
L92:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 20, 4)))
	v588 = v585
	v589 = v580 << (uint(int32(3)) % 32)
	goto L93
L93:
	;
	v592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588)), 0, 4)))
	if v592 != v559 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	goto L90
L95:
	;
	v624 = int32(8)
	v627 = v589 - v624
	if v627 != 0 {
		v588 = v588 + v624
		v589 = v627
		goto L93
	} else {
		goto L103
	}
L96:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588+int32(4))), 0, 4)))
	if v596&int32(6) == int32(0) {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	if v596&int32(16) != 0 {
		goto L90
	} else {
		goto L98
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v588+int32(4))), 0, 4))) = v596 | int32(16)
	v608 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 6, 1))))
	if v608&int32(8) != 0 {
		goto L90
	} else {
		goto L99
	}
L99:
	;
	v612 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v559, int32(16), 8)))))
	v613 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 6, 1))))
	if base.Ui64(v612) < base.Ui64(int64(2)) {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	v620 = int32(8)
	goto L102
L101:
	;
	v620 = int32(0)
	goto L102
L102:
	;
	v621 = v613&int32(247) | v620
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 6, 1))) = uint8(v621)
	goto L86
L103:
	;
	goto L94
L104:
	;
	v643 = v369 - v561
	v644 = v560 + v643
	if base.Ui32(v531) <= base.Ui32(int32(490)) {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	v677 = v531 + v643
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))) = uint16(v677)
	goto L82
L106:
	;
	v647 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 8)))
	v651 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v385, v647, v559, v531, int32(1), v643&int32(65535))
	mBase = m.M
	v652 = m.ExcPending
	if v652 != 0 {
		goto L28
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	v660 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 8)))
	v664 = F__ZN5mtr_t9log_writeILh48EEEPh9page_id_tPK10buf_page_tmbm(m, v385, v660, v559, v531, int32(0), v643&int32(65535))
	mBase = m.M
	v665 = m.ExcPending
	if v665 != 0 {
		goto L28
	} else {
		goto L113
	}
L109:
	;
	if v531 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	base.MemoryCopy(m, v651, v644, v531)
	goto L112
L111:
	;
	goto L112
L112:
	;
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v654)), 516, 4))) = v651 + v531 - v654 - int32(8)
	goto L105
L113:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v666)), 516, 4))) = v664 - v666 - int32(8)
	F__ZN9mtr_buf_t4pushEPKhj(m, l0+int32(168), v644, v531)
	mBase = m.M
	v674 = m.ExcPending
	if v674 != 0 {
		goto L28
	} else {
		goto L114
	}
L114:
	;
	goto L105
}
func F__ZN8Protocol14net_store_dataEPKhm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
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
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 572, 1))))
	if v6 == int32(1) {
		v9 = F__ZN8Protocol19wire_net_store_dataEPKhm(m, l0, l1, l2)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return v9
		}
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 528, 4)))
		if v14 == int32(0) {
			return int32(0)
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v22 = F_alloc_root(m, v19, l2+int32(5))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return int32(0)
			} else {
				if v22 == int32(0) {
					return int32(1)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = l2
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))) = v22 + int32(4)
					if l2 != 0 {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
						base.MemoryCopy(m, v34, l1, l2)
					} else {
					}
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
					v39 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37+l2)), 0, 1))) = uint8(v39)
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4)))
					if base.Ui32(v42) < base.Ui32(l2) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4))) = l2
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						v46 = v45
					} else {
						v46 = v41
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v46 + int32(84)
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v50 + int32(4)
					return int32(0)
				}
			}
		}
	}
}
func F__ZN8Protocol8send_eofEjj(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 124, 4)))
	v7 = m.T0[v6].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v4, l1, l2)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}
func F__ZN8feedbackL4freeEPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750344, 0, 4)))
	if v7 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = F___pthread_mutex_lock(m, int32(27750256))
	mBase = m.M
	v11 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27750336, 0, 1))) = uint8(v11)
	v13 = int32(27750284)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750284, 0, 4)))
	if v15 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v40 = F___pthread_mutex_unlock(m, int32(27750256))
	mBase = m.M
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750344, 0, 4)))
	if v42 != 0 {
		goto L14
	} else {
		goto L15
	}
L5:
	;
	v19 = F___private_cond_signal(m, v13, int32(1))
	mBase = m.M
	goto L4
L6:
	;
	goto L7
L7:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750284, 12, 4)))
	if v20 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v22 = int32(27750292)
	goto L11
L9:
	;
	goto L10
L10:
	;
	goto L4
L11:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750292, 0, 4)))
	v29 = base.AtomicRmwCmpxchg32(m, v22, int32(0), v25, v25+int32(1))
	if v25 != v29 {
		goto L11
	} else {
		goto L13
	}
L12:
	;
	F___wasilibc_futex_wake_wasix(m, v22, int32(1))
	mBase = m.M
	goto L10
L13:
	;
	goto L12
L14:
	;
	v44 = int32(0)
	v45 = int32(0)
	goto L17
L15:
	;
	goto L16
L16:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750368, 0, 4)))
	v77 = m.G0
	v79 = v77 - int32(16)
	m.G0 = v79
	F___pthread_setcancelstate(m, int32(1), v79+int32(12))
	mBase = m.M
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4)))
	if v85 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L17:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750340, 0, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+v44)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	m.T0[v54].(func(*base.Module, int32))(m, v52)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	goto L16
L19:
	;
	return int32(0)
L20:
	;
	v62 = v45 + int32(1)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750344, 0, 4)))
	if base.Ui32(v62) < base.Ui32(v64) {
		v44 = v44 + int32(4)
		v45 = v62
		goto L17
	} else {
		goto L21
	}
L21:
	;
	goto L18
L22:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750256, 0, 4)))
	goto L46
L23:
	;
	v88 = int32(0)
	F___pthread_setcancelstate(m, v88, v88)
	mBase = m.M
	goto L25
L24:
	;
	goto L25
L25:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 28, 4)))
	if v91 != 0 {
		goto L29
	} else {
		goto L30
	}
L26:
	;
	m.G0 = v79 + int32(16)
	goto L22
L27:
	;
	v126 = base.AtomicFence(m)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18890984, 0, 4)))
	if v128 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L28:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L29:
	;
	v93 = v72 + int32(28)
	v97 = v91
	goto L32
L30:
	;
	goto L31
L31:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4)))
	F___pthread_setcancelstate(m, v118, int32(0))
	mBase = m.M
	goto L27
L32:
	;
	if int32(3) <= v97 {
		goto L28
	} else {
		goto L34
	}
L33:
	;
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4)))
	F___pthread_setcancelstate(m, v111, int32(0))
	mBase = m.M
	if v103 == int32(28) {
		goto L26
	} else {
		goto L39
	}
L34:
	;
	v101 = int32(0)
	v103 = F___timedwait_cp(m, v93, v97, v101, v101)
	mBase = m.M
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 0, 4)))
	if v104 == v101 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	if v103 == int32(73) {
		goto L35
	} else {
		goto L37
	}
L37:
	;
	if v103 != int32(28) {
		v97 = v104
		goto L32
	} else {
		goto L38
	}
L38:
	;
	goto L35
L39:
	;
	if v103 == int32(73) {
		goto L26
	} else {
		goto L40
	}
L40:
	;
	goto L27
L41:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 40, 4)))
	if v142 == int32(0) {
		goto L26
	} else {
		goto L44
	}
L42:
	;
	v132 = int32(18892100)
	F___wait(m, int32(18890984), v132, v128)
	mBase = m.M
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18892100, 0, 4)))
	if v135 == int32(0) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	F___wasilibc_futex_wake_wasix(m, int32(18890984), int32(1))
	mBase = m.M
	goto L41
L44:
	;
	F___wrap_free(m, v142)
	mBase = m.M
	goto L26
L45:
	;
	v161 = int32(27750284)
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750284, 0, 4)))
	if v164 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L46:
	;
	goto L48
L48:
	;
	goto L45
L49:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750340, 0, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750344, 0, 4)))
	if v214 != 0 {
		goto L63
	} else {
		goto L64
	}
L50:
	;
	goto L49
L51:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750284, 12, 4)))
	if v167 == int32(0) {
		goto L50
	} else {
		goto L52
	}
L52:
	;
	v171 = int32(27750296)
	goto L53
L53:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750296, 0, 4)))
	v179 = base.AtomicRmwCmpxchg32(m, v171, int32(0), v175, v175|int32(-2147483648))
	if v175 != v179 {
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v182 = int32(27750292)
	goto L56
L55:
	;
	goto L54
L56:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750292, 0, 4)))
	v190 = base.AtomicRmwCmpxchg32(m, v182, int32(0), v186, v186+int32(1))
	if v186 != v190 {
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v192 = int32(2147483647)
	F___wasilibc_futex_wake_wasix(m, v182, v192)
	mBase = m.M
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750296, 0, 4)))
	if v194&v192 == int32(0) {
		goto L50
	} else {
		goto L59
	}
L58:
	;
	goto L57
L59:
	;
	v200 = v194
	goto L60
L60:
	;
	F___wait(m, v171, int32(0), v200)
	mBase = m.M
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750296, 0, 4)))
	if v204&int32(2147483647) != 0 {
		v200 = v204
		goto L60
	} else {
		goto L62
	}
L61:
	;
	goto L50
L62:
	;
	goto L61
L63:
	;
	v215 = int32(0)
	v217 = v215
	v219 = v215
	v220 = v212
	v221 = v214
	goto L66
L64:
	;
	v242 = v212
	goto L65
L65:
	;
	F_my_free(m, v242)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L19
	} else {
		goto L73
	}
L66:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217+v220)), 0, 4)))
	if v223 != 0 {
		goto L68
	} else {
		goto L69
	}
L67:
	;
	v242 = v232
	goto L65
L68:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 4, 4)))
	m.T0[v225].(func(*base.Module, int32))(m, v223)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L19
	} else {
		goto L71
	}
L69:
	;
	v232 = v220
	v233 = v221
	goto L70
L70:
	;
	v237 = v219 + int32(1)
	if base.Ui32(v237) < base.Ui32(v233) {
		v217 = v217 + int32(4)
		v219 = v237
		v220 = v232
		v221 = v233
		goto L66
	} else {
		goto L72
	}
L71:
	;
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750344, 0, 4)))
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750340, 0, 4)))
	v232 = v231
	v233 = v229
	goto L70
L72:
	;
	goto L67
L73:
	;
	goto L3
}
func F__ZN8io_slotsD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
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
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v88 int64
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	v8 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 1))) = uint8(v8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4))) = l0
	goto L1
L1:
	;
	F__ZNSt3__25mutex4lockEv(m, l0)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v21 + int32(1)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v25 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v6
	F__ZSt9terminatev(m)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L2
L5:
	;
	return int32(0)
L6:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L7:
	;
	F__ZN5tpool10task_groupD2Ev(m, l0+int32(112))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L5
	} else {
		goto L18
	}
L8:
	;
	F__ZNSt3__25mutex6unlockEv(m, v50)
	mBase = m.M
	v52 = m.ExcPending
	if v52 != 0 {
		goto L5
	} else {
		goto L17
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v21
	v50 = l0
	goto L8
L10:
	;
	goto L11
L11:
	;
	goto L12
L12:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, l0+int32(24), v6+int32(8))
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L5
	} else {
		goto L14
	}
L13:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v40 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v39 - v40
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 1))))
	if v43 != v40 {
		goto L7
	} else {
		goto L16
	}
L14:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v38 != 0 {
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 8, 4)))
	v50 = v46
	goto L8
L17:
	;
	goto L7
L18:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	if v60 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v60
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v60 == int32(0) {
		goto L23
	} else {
		goto L24
	}
L20:
	;
	goto L21
L21:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v75 != 0 {
		goto L26
	} else {
		goto L27
	}
L22:
	;
	goto L21
L23:
	;
	F_dlfree(m, v60)
	mBase = m.M
	goto L22
L24:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v66 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v70 = F_malloc_usable_size(m, v60)
	mBase = m.M
	v73 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v70))
	goto L23
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4))) = v75
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	if v75 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L27:
	;
	goto L28
L28:
	;
	v92 = F__ZNSt3__218condition_variableD2Ev(m, l0+int32(24))
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L5
	} else {
		goto L33
	}
L29:
	;
	goto L28
L30:
	;
	F_dlfree(m, v75)
	mBase = m.M
	goto L29
L31:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v81 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v85 = F_malloc_usable_size(m, v75)
	mBase = m.M
	v88 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v85))
	goto L30
L33:
	;
	v94 = F__ZNSt3__25mutexD2Ev(m, l0)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L5
	} else {
		goto L34
	}
L34:
	;
	m.G0 = v6 + int32(16)
	return v94
}
func F__ZN8sp_instr17opt_shortcut_jumpEP7sp_headPS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	return v4
}
