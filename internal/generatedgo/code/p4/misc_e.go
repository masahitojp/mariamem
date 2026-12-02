package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_emb_unbuffered_fetch(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 552, 4)))
	if v8 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 548, 4)))
	if v10 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v77 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v77
	return v77
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4))) = v10
	goto L9
L5:
	;
	goto L6
L6:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	if v56 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L7:
	;
	v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 556, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 611, 2))) = uint16(v42)
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 552, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 607, 4))) = v44
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4))) = v46
	F_my_free(m, v8)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L16
	} else {
		goto L17
	}
L8:
	;
	goto L7
L9:
	;
	v18 = l0 + int32(95)
	v19 = v9 + int32(32)
	v20 = int32(511)
	goto L12
L11:
	;
	v36 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 1))) = uint8(v36)
	goto L8
L12:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v22)
	if v22 == int32(0) {
		goto L8
	} else {
		goto L14
	}
L13:
	;
	goto L11
L14:
	;
	v26 = int32(1)
	v27 = v18 + v26
	v31 = v20 - v26
	if v31 != 0 {
		v18 = v27
		v19 = v19 + v26
		v20 = v31
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	return int32(0)
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 552, 4))) = int32(0)
	return int32(1)
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 556, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 552, 4))) = v61
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 556, 4))) = v64
	F_free_rows(m, v8)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L16
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v70
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v73
	return int32(0)
L21:
	;
	return int32(0)
}
func F_evpCipherBlock(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v45 int32
	_ = v45
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v63 int32
	_ = v63
	var v76 int32
	_ = v76
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v118 int32
	_ = v118
	var v131 int32
	_ = v131
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 13, 1))))
	switch v6 - int32(1) {
	case 0, 1, 2:
		v10 = l0 + int32(32)
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		if v11 != 0 {
			v12 = F_wc_AesCbcEncrypt(m, v10, l1, l2, l3)
			mBase = m.M
			return base.B2i32(v12 == int32(0))
		} else {
			v16 = F_wc_AesCbcDecrypt(m, v10, l1, l2, l3)
			mBase = m.M
			return base.B2i32(v16 == int32(0))
		}
	case 3, 4, 5:
		v22 = F_wc_AesCtrEncrypt(m, l0+int32(32), l1, l2, l3)
		mBase = m.M
		return base.B2i32(v22 == int32(0))
	case 6, 7, 8:
		v27 = l0 + int32(32)
		v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		if v28 != 0 {
			v31 = m.G0
			v33 = v31 - int32(16)
			m.G0 = v33
			v35 = int32(-173)
			if v27 == int32(0) {
				v76 = v35
			} else {
				if l1 == int32(0) {
					v76 = v35
				} else {
					if l2 == int32(0) {
						v76 = v35
					} else {
						if l3&int32(15) != 0 {
							v76 = int32(-279)
						} else {
							v45 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4))) = v45
							if l3 != 0 {
								v52 = v45
								for {
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 240, 4)))
									F_AesEncrypt_C(m, v27, l2+v52, l1+v52, int32(base.Ui32(v56)>>(uint(int32(1))%32)), v33+int32(12))
									mBase = m.M
									v63 = v52 + int32(16)
									if base.Ui32(v63) < base.Ui32(l3) {
										v52 = v63
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							v76 = int32(0)
						}
					}
				}
			}
			m.G0 = v33 + int32(16)
			return base.B2i32(v76 == int32(0))
		} else {
			v86 = m.G0
			v88 = v86 - int32(16)
			m.G0 = v88
			v90 = int32(-173)
			if v27 == int32(0) {
				v131 = v90
			} else {
				if l1 == int32(0) {
					v131 = v90
				} else {
					if l2 == int32(0) {
						v131 = v90
					} else {
						if l3&int32(15) != 0 {
							v131 = int32(-279)
						} else {
							v100 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 12, 4))) = v100
							if l3 != 0 {
								v107 = v100
								for {
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 240, 4)))
									F_AesDecrypt_C(m, v27, l2+v107, l1+v107, int32(base.Ui32(v111)>>(uint(int32(1))%32)), v88+int32(12))
									mBase = m.M
									v118 = v107 + int32(16)
									if base.Ui32(v118) < base.Ui32(l3) {
										v107 = v118
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							v131 = int32(0)
						}
					}
				}
			}
			m.G0 = v88 + int32(16)
			return base.B2i32(v131 == int32(0))
		}
	case 9:
		v140 = l0 + int32(32)
		v141 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		if v141 != 0 {
			v142 = F_wc_Des_CbcEncrypt(m, v140, l1, l2, l3)
			mBase = m.M
			return base.B2i32(v142 == int32(0))
		} else {
			v146 = F_wc_Des_CbcDecrypt(m, v140, l1, l2, l3)
			mBase = m.M
			return base.B2i32(v146 == int32(0))
		}
	default:
		v158 = int32(0)
		return base.B2i32(v158 == int32(0))
	case 11:
		v151 = l0 + int32(32)
		v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 1))))
		if v152 != 0 {
			v153 = F_wc_Des3_CbcEncrypt(m, v151, l1, l2, l3)
			mBase = m.M
			return base.B2i32(v153 == int32(0))
		} else {
			v157 = F_wc_Des3_CbcDecrypt(m, v151, l1, l2, l3)
			mBase = m.M
			v158 = v157
			return base.B2i32(v158 == int32(0))
		}
	}
}
func F_extend_area_on_page(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v49 int32
	_ = v49
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int64
	_ = v205
	var v207 int32
	_ = v207
	var v208 int64
	_ = v208
	var v209 int32
	_ = v209
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v281 int64
	_ = v281
	var v284 int64
	_ = v284
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v326 int32
	_ = v326
	var v330 int32
	_ = v330
	var v336 int32
	_ = v336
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
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v372 int32
	_ = v372
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v379 int32
	_ = v379
	var v386 int32
	_ = v386
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v420 int32
	_ = v420
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v433 int32
	_ = v433
	var v445 int32
	_ = v445
	var v462 int32
	_ = v462
	var v473 int32
	_ = v473
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v487 int32
	_ = v487
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v502 int32
	_ = v502
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int64
	_ = v518
	var v521 int64
	_ = v521
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v548 int32
	_ = v548
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v570 int32
	_ = v570
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v594 int32
	_ = v594
	var v597 int32
	_ = v597
	var v600 int32
	_ = v600
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v628 int32
	_ = v628
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v649 int32
	_ = v649
	var v651 int32
	_ = v651
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v674 int32
	_ = v674
	var v680 int32
	_ = v680
	var v687 int32
	_ = v687
	var v702 int32
	_ = v702
	var v709 int32
	_ = v709
	var v714 int32
	_ = v714
	var v716 int32
	_ = v716
	var v740 int32
	_ = v740
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1464, 4)))
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v20 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v98 = v90 & int32(65535)
	if base.Ui32(l4) <= base.Ui32(v92) {
		v761 = v98
		v762 = v92
		goto L18
	} else {
		goto L19
	}
L2:
	;
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v21 + v22
	v90 = v20
	v92 = v21
	goto L1
L3:
	;
	goto L4
L4:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	if v25 == int32(255) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v39 = int32(255)
	v40 = v38 & v39
	if v40 != v39 {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9, 1))) = uint8(v28)
	v38 = v28
	goto L5
L7:
	;
	goto L8
L8:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 3, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v19-v25<<(uint(int32(2))%32)-int32(5))), 0, 1))) = uint8(v36)
	v38 = v36
	goto L5
L9:
	;
	v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v19-v40<<(uint(int32(2))%32)-int32(6))), 0, 1))) = uint8(v49)
	goto L11
L10:
	;
	goto L11
L11:
	;
	v63 = l2 - int32(4)
	goto L12
L12:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	if v69 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 2))))
	v90 = v80
	v92 = int32(0)
	goto L1
L14:
	;
	v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63+int32(1))), 0, 1))))
	if v76 == int32(0) {
		v63 = v63 - int32(4)
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	goto L13
L17:
	;
	goto L16
L18:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))) = uint16(v762)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v761)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = v761
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 0, 4))) = v762
	return int32(0)
L19:
	;
	v100 = int32(4)
	v114 = l2 + v100
	goto L22
L20:
	;
	v138 = v98 - v136 + v92
	if base.Ui32(l4) <= base.Ui32(v138) {
		goto L26
	} else {
		goto L27
	}
L21:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2128, 4)))
	v136 = v131 + int32(12)
	goto L20
L22:
	;
	if base.Ui32(l1+v19-v100) <= base.Ui32(v114) {
		goto L21
	} else {
		goto L24
	}
L23:
	;
	v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124-int32(2))), 0, 2))))
	v136 = v129 + v122
	goto L20
L24:
	;
	v122 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
	v124 = v114 + int32(4)
	if v122 == int32(0) {
		v114 = v124
		goto L22
	} else {
		goto L25
	}
L25:
	;
	goto L23
L26:
	;
	v761 = v136
	v762 = v138
	goto L18
L27:
	;
	goto L28
L28:
	;
	if v17-int32(1) != l3 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	if base.Ui32(l4) <= base.Ui32(v196) {
		goto L39
	} else {
		goto L40
	}
L30:
	;
	v155 = l2 - int32(4)
	goto L33
L31:
	;
	goto L32
L32:
	;
	v196 = v19 - (v17<<(uint(int32(2))%32) + v136) - int32(4)
	goto L29
L33:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	if v161 == int32(0) {
		goto L35
	} else {
		goto L36
	}
L34:
	;
	v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 2))))
	v196 = v172 - v136
	goto L29
L35:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+int32(1))), 0, 1))))
	if v168 == int32(0) {
		v155 = v155 - int32(4)
		goto L33
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	goto L34
L38:
	;
	goto L37
L39:
	;
	v761 = v136
	v762 = v196
	goto L18
L40:
	;
	goto L41
L41:
	;
	v198 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))) = uint16(v198)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v136)
	if l8 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 852, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v205 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 64, 8)))
	v207 = v203
	v208 = v205
	goto L44
L43:
	;
	v207 = v198
	v208 = int64(0)
	goto L44
L44:
	;
	v209 = int32(0)
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1464, 4)))
	v226 = l1 + v225
	v228 = l3 << (uint(int32(2)) % 32)
	v229 = v226 - v228
	v230 = int32(8)
	v231 = v229 - v230
	v233 = v226 - v230
	v234 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
	v236 = v209 - v228
	if v209 < v236 {
		v462 = v233
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v740 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if base.Ui32(v740) < base.Ui32(l4) {
		goto L159
	} else {
		goto L160
	}
L46:
	;
	v473 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 2))))
	if v234-int32(1) != l3 {
		goto L98
	} else {
		goto L99
	}
L47:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2128, 4)))
	v241 = v239 + int32(12)
	if v208 != int64(0) {
		goto L49
	} else {
		goto L50
	}
L48:
	;
	if v429 == v430 {
		v462 = v433
		goto L46
	} else {
		goto L96
	}
L49:
	;
	v250 = v241
	v251 = v241
	v252 = v241
	v254 = v209
	v255 = v233
	goto L52
L50:
	;
	goto L51
L51:
	;
	v356 = v241
	v357 = v241
	v358 = v241
	v360 = v209
	v361 = v233
	goto L77
L52:
	;
	v266 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 2))))
	if v266 == int32(0) {
		v338 = v250
		v339 = v251
		v340 = v252
		v342 = v254
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v428 = v338
	v429 = v339
	v430 = v340
	v433 = v348
	goto L48
L54:
	;
	v348 = v255 - int32(4)
	if base.Ui32(v231) <= base.Ui32(v348) {
		v250 = v338
		v251 = v339
		v252 = v340
		v254 = v342
		v255 = v348
		goto L52
	} else {
		goto L76
	}
L55:
	;
	v270 = v255 + int32(2)
	v271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 2))))
	if v271 == int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	if v300 != v250 {
		goto L62
	} else {
		goto L63
	}
L57:
	;
	v300 = v266
	v301 = int32(0)
	goto L56
L58:
	;
	goto L59
L59:
	;
	v275 = v266 + l1
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 1))))
	if v276&int32(1) == int32(0) {
		v300 = v266
		v301 = v271
		goto L56
	} else {
		goto L60
	}
L60:
	;
	v281 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 1, 4))))
	v284 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275+int32(5))), 0, 2))))
	if base.Ui64(v208) <= base.Ui64(v281|v284<<(uint(int64(32))%64)) {
		v300 = v266
		v301 = v271
		goto L56
	} else {
		goto L61
	}
L61:
	;
	v289 = int32(6)
	v290 = v266 + v289
	v293 = v276 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v290)), 0, 1))) = uint8(v293)
	v296 = v271 - v289
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 2))) = uint16(v296)
	v300 = v290
	v301 = v296
	goto L56
L62:
	;
	v306 = v250 - v252
	if v251 == v252 {
		goto L65
	} else {
		goto L66
	}
L63:
	;
	v316 = v251
	v317 = v252
	v318 = v254
	goto L64
L64:
	;
	v319 = v300 - v318
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 2))) = uint16(v319)
	v321 = v300 + v301
	if base.Ui32(v207) <= base.Ui32(v301) {
		v338 = v321
		v339 = v316
		v340 = v317
		v342 = v318
		goto L54
	} else {
		goto L68
	}
L65:
	;
	v313 = v306 + v251
	v316 = v313
	v317 = v300
	v318 = v300 - v313
	goto L64
L66:
	;
	if v306 == int32(0) {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	base.MemoryCopy(m, l1+v251, l1+v252, v306)
	goto L65
L68:
	;
	if v301 == int32(0) {
		v338 = v321
		v339 = v316
		v340 = v317
		v342 = v318
		goto L54
	} else {
		goto L69
	}
L69:
	;
	v325 = l1 + v316
	v326 = v321 - v317
	if v326 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	base.MemoryCopy(m, v325, l1+v317, v326)
	goto L72
L71:
	;
	goto L72
L72:
	;
	v330 = v207 - v301
	if v330 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	base.MemoryFill(m, v326+v325, int32(0), v330)
	goto L75
L74:
	;
	goto L75
L75:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 2))) = uint16(v207)
	v336 = v207 + v316
	v338 = v336
	v339 = v336
	v340 = v336
	v342 = int32(0)
	goto L54
L76:
	;
	goto L53
L77:
	;
	v372 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 2))))
	if v372 == int32(0) {
		v411 = v356
		v412 = v357
		v413 = v358
		v415 = v360
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v428 = v411
	v429 = v412
	v430 = v413
	v433 = v420
	goto L48
L79:
	;
	v420 = v361 - int32(4)
	if base.Ui32(v231) <= base.Ui32(v420) {
		v356 = v411
		v357 = v412
		v358 = v413
		v360 = v415
		v361 = v420
		goto L77
	} else {
		goto L95
	}
L80:
	;
	v376 = v361 + int32(2)
	v377 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 2))))
	if v372 != v356 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v379 = v356 - v358
	if v357 == v358 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	v389 = v357
	v390 = v358
	v391 = v360
	goto L83
L83:
	;
	v392 = v372 - v391
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 2))) = uint16(v392)
	v394 = v372 + v377
	if base.Ui32(v207) <= base.Ui32(v377) {
		v411 = v394
		v412 = v389
		v413 = v390
		v415 = v391
		goto L79
	} else {
		goto L87
	}
L84:
	;
	v386 = v379 + v357
	v389 = v386
	v390 = v372
	v391 = v372 - v386
	goto L83
L85:
	;
	if v379 == int32(0) {
		goto L84
	} else {
		goto L86
	}
L86:
	;
	base.MemoryCopy(m, l1+v357, l1+v358, v379)
	goto L84
L87:
	;
	if v377 == int32(0) {
		v411 = v394
		v412 = v389
		v413 = v390
		v415 = v391
		goto L79
	} else {
		goto L88
	}
L88:
	;
	v398 = l1 + v389
	v399 = v394 - v390
	if v399 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	base.MemoryCopy(m, v398, l1+v390, v399)
	goto L91
L90:
	;
	goto L91
L91:
	;
	v403 = v207 - v377
	if v403 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	base.MemoryFill(m, v399+v398, int32(0), v403)
	goto L94
L93:
	;
	goto L94
L94:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 0, 2))) = uint16(v207)
	v409 = v207 + v389
	v411 = v409
	v412 = v409
	v413 = v409
	v415 = int32(0)
	goto L79
L95:
	;
	goto L78
L96:
	;
	v445 = v428 - v430
	if v445 == int32(0) {
		v462 = v433
		goto L46
	} else {
		goto L97
	}
L97:
	;
	base.MemoryCopy(m, l1+v429, l1+v430, v445)
	v462 = v433
	goto L46
L98:
	;
	v481 = v225 - v234<<(uint(int32(2))%32) - int32(4)
	v482 = l1 + v481
	if base.Ui32(v462) < base.Ui32(v482) {
		v680 = v482
		v687 = v481
		goto L101
	} else {
		goto L102
	}
L99:
	;
	goto L100
L100:
	;
	goto L156
L101:
	;
	v702 = v687 - v473
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v680)), 2, 2))) = uint16(v702)
	goto L45
L102:
	;
	if v208 != int64(0) {
		goto L104
	} else {
		goto L105
	}
L103:
	;
	if v658 == v659 {
		goto L149
	} else {
		goto L150
	}
L104:
	;
	v487 = v482
	v494 = v481
	v495 = v481
	v496 = v481
	v502 = int32(0)
	goto L107
L105:
	;
	goto L106
L106:
	;
	v600 = v482
	v605 = int32(0)
	v607 = v481
	v608 = v481
	v609 = v481
	goto L137
L107:
	;
	v509 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 2))))
	if v509 != 0 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	v651 = v597
	v658 = v587
	v659 = v588
	v660 = v589
	goto L103
L109:
	;
	v511 = v487 + int32(2)
	v512 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 2))))
	v513 = v512 + v509
	v514 = l1 + v509
	v515 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 1))))
	if v515&int32(1) != 0 {
		goto L112
	} else {
		goto L113
	}
L110:
	;
	v587 = v494
	v588 = v495
	v589 = v496
	v594 = v502
	goto L111
L111:
	;
	v597 = v487 + int32(4)
	if base.Ui32(v597) <= base.Ui32(v462) {
		v487 = v597
		v494 = v587
		v495 = v588
		v496 = v589
		v502 = v594
		goto L107
	} else {
		goto L136
	}
L112:
	;
	v518 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 1, 4))))
	v521 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514+int32(5))), 0, 2))))
	if base.Ui64(v518|v521<<(uint(int64(32))%64)) < base.Ui64(v208) {
		goto L115
	} else {
		goto L116
	}
L113:
	;
	v563 = v509
	v564 = v496
	v567 = v513
	goto L114
L114:
	;
	if v564 != v567 {
		goto L130
	} else {
		goto L131
	}
L115:
	;
	v526 = int32(6)
	v527 = v509 + v526
	v530 = v515 & int32(254)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v527)), 0, 1))) = uint8(v530)
	v533 = v512 - v526
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 2))) = uint16(v533)
	v535 = v527
	v536 = v533
	goto L117
L116:
	;
	v535 = v509
	v536 = v512
	goto L117
L117:
	;
	if base.Ui32(v536) < base.Ui32(v207) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v538 = v207 - v536
	if base.Ui32(v496) < base.Ui32(v538+v513) {
		goto L121
	} else {
		goto L122
	}
L119:
	;
	v557 = v535
	v558 = v496
	goto L120
L120:
	;
	v563 = v557
	v564 = v558
	v567 = v557 + v536
	goto L114
L121:
	;
	v542 = v538 + (v513 - v496)
	if v536 != 0 {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	v548 = v535
	goto L123
L123:
	;
	if v538 != 0 {
		goto L127
	} else {
		goto L128
	}
L124:
	;
	v543 = l1 + v535
	base.MemoryCopy(m, v543-v542, v543, v536)
	goto L126
L125:
	;
	goto L126
L126:
	;
	v548 = v535 - v542
	goto L123
L127:
	;
	base.MemoryFill(m, l1+v496-v538, int32(0), v538)
	goto L129
L128:
	;
	goto L129
L129:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 2))) = uint16(v207)
	v557 = v548
	v558 = v496 - v538
	goto L120
L130:
	;
	v570 = v495 - v564
	if v494 == v495 {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	v580 = v494
	v581 = v495
	v583 = v502
	goto L132
L132:
	;
	v584 = v563 + v583
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 0, 2))) = uint16(v584)
	v587 = v580
	v588 = v581
	v589 = v563
	v594 = v583
	goto L111
L133:
	;
	v578 = v494 - v570
	v580 = v578
	v581 = v567
	v583 = v578 - v567
	goto L132
L134:
	;
	if v570 == int32(0) {
		goto L133
	} else {
		goto L135
	}
L135:
	;
	base.MemoryCopy(m, l1+v494-v570, l1+v564, v570)
	goto L133
L136:
	;
	goto L108
L137:
	;
	v622 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 0, 2))))
	if v622 != 0 {
		goto L139
	} else {
		goto L140
	}
L138:
	;
	v651 = v649
	v658 = v644
	v659 = v645
	v660 = v646
	goto L103
L139:
	;
	v625 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600+int32(2))), 0, 2))))
	v626 = v625 + v622
	if v609 != v626 {
		goto L142
	} else {
		goto L143
	}
L140:
	;
	v643 = v605
	v644 = v607
	v645 = v608
	v646 = v609
	goto L141
L141:
	;
	v649 = v600 + int32(4)
	if base.Ui32(v649) <= base.Ui32(v462) {
		v600 = v649
		v605 = v643
		v607 = v644
		v608 = v645
		v609 = v646
		goto L137
	} else {
		goto L148
	}
L142:
	;
	v628 = v608 - v609
	if v607 == v608 {
		goto L145
	} else {
		goto L146
	}
L143:
	;
	v638 = v605
	v639 = v607
	v640 = v608
	goto L144
L144:
	;
	v641 = v638 + v622
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 0, 2))) = uint16(v641)
	v643 = v638
	v644 = v639
	v645 = v640
	v646 = v622
	goto L141
L145:
	;
	v636 = v607 - v628
	v638 = v636 - v626
	v639 = v636
	v640 = v626
	goto L144
L146:
	;
	if v628 == int32(0) {
		goto L145
	} else {
		goto L147
	}
L147:
	;
	base.MemoryCopy(m, l1+v607-v628, l1+v609, v628)
	goto L145
L148:
	;
	goto L138
L149:
	;
	v680 = v651
	v687 = v660
	goto L101
L150:
	;
	goto L151
L151:
	;
	v674 = v659 - v660
	if v674 != 0 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	base.MemoryCopy(m, l1+v658-v674, l1+v660, v674)
	goto L154
L153:
	;
	goto L154
L154:
	;
	v680 = v651
	v687 = v658 - v674
	goto L101
L155:
	;
	v714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))))
	v716 = v714 & int32(127)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 1))) = uint8(v716)
	goto L45
L156:
	;
	v709 = v225 + v236 - v473 - int32(8)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229-int32(6))), 0, 2))) = uint16(v709)
	goto L155
L159:
	;
	F__ma_set_fatal_error(m, l0, int32(127))
	mBase = m.M
	v746 = m.ExcPending
	if v746 != 0 {
		goto L162
	} else {
		goto L163
	}
L160:
	;
	goto L161
L161:
	;
	v749 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v740
	v761 = v749
	v762 = v740
	goto L18
L162:
	;
	return int32(0)
L163:
	;
	return int32(1)
}
