package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_BIO_eof(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	if l0 == int32(0) {
		return int32(1)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
		if v6 == int32(3) {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
			return v9
		} else {
			v11 = F_wolfSSL_BIO_get_len(m, l0)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				return base.B2i32(v11 == int32(0))
			}
		}
	}
}
func F_wolfSSL_BIO_get_md_ctx(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	v3 = int32(0)
	v8 = base.B2i32(l0 != v3) & base.B2i32(l1 != v3)
	if v8 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v9
	} else {
	}
	return v8
}
func F_wolfSSL_BIO_get_mem_ptr(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	v3 = int32(0)
	if l0 == v3 {
		v30 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v30
L2:
	;
	if l1 == int32(0) {
		v30 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v11 = l0
	goto L4
L4:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4)))
	if v13 != 0 {
		v11 = v13
		goto L4
	} else {
		goto L6
	}
L5:
	;
	v17 = int32(0)
	v18 = v11
	goto L7
L6:
	;
	goto L5
L7:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 1))))
	if v19 == int32(4) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v30 = v25
	goto L1
L9:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v22
	v25 = int32(1)
	goto L11
L10:
	;
	v25 = v17
	goto L11
L11:
	;
	if l0 == v18 {
		v30 = v25
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4)))
	if v27 != 0 {
		v17 = v25
		v18 = v27
		goto L7
	} else {
		goto L13
	}
L13:
	;
	goto L8
}
func F_wolfSSL_BIO_new_connect(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	v6 = F_wolfSSL_BIO_new(m, int32(18531464))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		if v6 != 0 {
			v10 = int32(58)
			v11 = F___strchrnul(m, l0, v10)
			mBase = m.M
			v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))))
			if v13 == v10 {
				v17 = v11
			} else {
				v17 = int32(0)
			}
			if v17 != 0 {
				v24 = v17 + int32(1)
				for {
					v29 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
					v33 = v24 + int32(1)
					v35 = v29 & int32(255)
					if v35 == int32(32) {
						v24 = v33
						continue
					} else {
					}
					if base.Ui32(int32(-6)) < base.Ui32(v29-int32(14)) {
						v24 = v33
						continue
					} else {
						break
					}
					break
				}
				v40 = int32(1)
				switch v35 - int32(43) {
				case 0:
					v46 = v40
					v47 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
					v48 = v33
					v49 = v47
					v50 = v46
				default:
					v48 = v33 - int32(1)
					v49 = v29
					v50 = v40
				case 2:
					v46 = int32(0)
					v47 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 1))))
					v48 = v33
					v49 = v47
					v50 = v46
				}
				v51 = int32(0)
				v53 = v49 - int32(48)
				if base.Ui32(v53) <= base.Ui32(int32(9)) {
					v58 = v48 + int32(1)
					v59 = v53
					v60 = v51
					for {
						v63 = int32(10)
						v65 = v60*v63 - v59
						v66 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
						v70 = v66 - int32(48)
						if base.Ui32(v70) < base.Ui32(v63) {
							v58 = v58 + int32(1)
							v59 = v70
							v60 = v65
							continue
						} else {
							break
						}
						break
					}
					v75 = v65
				} else {
					v75 = v51
				}
				if v50 != 0 {
					v80 = int32(0) - v75
				} else {
					v80 = v75
				}
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 36, 2))) = uint16(v80)
				v84 = v17
			} else {
				v82 = F_strlen(m, l0)
				mBase = m.M
				v84 = v82 + l0
			}
			v85 = v84 - l0
			v88 = F_wolfSSL_Malloc(m, v85+int32(1))
			mBase = m.M
			v89 = m.ExcPending
			if v89 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4))) = v88
				if v88 != 0 {
					if v85 != 0 {
						base.MemoryCopy(m, v88, l0, v85)
					} else {
					}
					v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 32, 4)))
					v94 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92+v85)), 0, 1))) = uint8(v94)
					v96 = int32(2)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 80, 1))) = uint8(v96)
					return v6
				} else {
					v99 = F_wolfSSL_BIO_free(m, v6)
					mBase = m.M
					v100 = m.ExcPending
					if v100 != 0 {
						return int32(0)
					} else {
						return int32(0)
					}
				}
			}
		} else {
			return int32(0)
		}
	}
}
func F_wolfSSL_BIO_push(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	if l0 == int32(0) {
		return l1
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = l1
		if l1 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = l0
		} else {
		}
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
		if v9 != int32(3) {
			return l0
		} else {
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			if v12 == int32(0) {
				return l0
			} else {
				F_ssl_set_bio(m, v12, l1, l1)
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					return l0
				}
			}
		}
	}
}
func F_wolfSSL_BIO_tell(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	if l0 == int32(0) {
		return int32(-1)
	} else {
		v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
		if v6 != int32(6) {
			return int32(0)
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v12 = F_ftell(m, v11)
			mBase = m.M
			return v12 | v12>>(uint(int32(31))%32)
		}
	}
}
func F_wolfSSL_BIO_write(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int64
	_ = v159
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v211 int64
	_ = v211
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v228 int32
	_ = v228
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v319 int32
	_ = v319
	var v321 int32
	_ = v321
	var v323 int64
	_ = v323
	var v326 int64
	_ = v326
	var v328 int64
	_ = v328
	var v331 int64
	_ = v331
	var v332 int32
	_ = v332
	var v334 int32
	_ = v334
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int64
	_ = v370
	var v371 int64
	_ = v371
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v382 int32
	_ = v382
	var v383 int64
	_ = v383
	var v387 int64
	_ = v387
	var v391 int64
	_ = v391
	var v396 int64
	_ = v396
	var v402 int32
	_ = v402
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v432 int32
	_ = v432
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
	var v453 int32
	_ = v453
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v471 int32
	_ = v471
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v484 int32
	_ = v484
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v547 int32
	_ = v547
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v561 int32
	_ = v561
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v573 int32
	_ = v573
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v586 int32
	_ = v586
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v604 int32
	_ = v604
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v631 int32
	_ = v631
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v672 int32
	_ = v672
	var v673 int32
	_ = v673
	var v674 int64
	_ = v674
	var v678 int32
	_ = v678
	var v679 int32
	_ = v679
	var v680 int32
	_ = v680
	var v685 int32
	_ = v685
	var v687 int32
	_ = v687
	var v690 int32
	_ = v690
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v717 int32
	_ = v717
	var v723 int32
	_ = v723
	var v727 int32
	_ = v727
	var v735 int32
	_ = v735
	var v738 int32
	_ = v738
	var v742 int32
	_ = v742
	v4 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(16)
	m.G0 = v18
	if l0 == v4 {
		v723 = v4
		v727 = v4
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v18 + int32(16)
	return v742
L2:
	;
	if int32(0) < v723 {
		goto L264
	} else {
		goto L265
	}
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v22 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v26 = m.T0[v22].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, int32(3), l1, l2, int32(0), int32(1))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v32 = v4
	goto L6
L6:
	;
	v34 = l1
	v35 = l2
	v36 = v32
	v37 = l0
	v42 = v4
	v45 = v4
	goto L10
L7:
	;
	return int32(0)
L8:
	;
	if v26 <= int32(0) {
		v742 = v26
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v32 = v26
	goto L6
L10:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	if v48 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L11:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v708 != 0 {
		goto L258
	} else {
		goto L259
	}
L12:
	;
	goto L11
L13:
	;
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
	if v690 == int32(0) {
		goto L254
	} else {
		goto L255
	}
L14:
	;
	v674 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 8))) = v674 + base.I64_extend_i32_u(v667)
	v678 = v665
	v679 = v666
	v680 = v667
	v685 = v672
	v687 = v673
	goto L13
L15:
	;
	if v658 <= int32(0) {
		v678 = v34
		v679 = v35
		v680 = v658
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L253
	}
L16:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 1))))
	switch v58 - int32(2) {
	case 0, 7:
		v695 = v34
		v696 = v35
		v699 = int32(-174)
		v703 = v42
		v705 = v45
		goto L12
	case 1:
		goto L23
	case 2:
		goto L26
	case 3:
		goto L27
	case 4:
		goto L24
	case 5:
		goto L28
	case 6:
		goto L22
	case 8:
		goto L25
	default:
		v658 = v36
		goto L15
	}
L17:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 260, 4)))
	if v51 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v54 = m.T0[v51].(func(*base.Module, int32, int32, int32) int32)(m, v37, v34, v35)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L7
	} else {
		goto L19
	}
L19:
	;
	v658 = v54
	goto L15
L20:
	;
	v678 = v34
	v679 = v35
	v680 = int32(-1)
	v685 = int32(-1)
	v687 = v45
	goto L13
L21:
	;
	F_wolfSSL_Free(m, v94)
	mBase = m.M
	v656 = m.ExcPending
	if v656 != 0 {
		goto L7
	} else {
		goto L252
	}
L22:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 12, 4)))
	if v471 == int32(0) {
		v658 = v36
		goto L15
	} else {
		goto L189
	}
L23:
	;
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v413 != 0 {
		goto L161
	} else {
		goto L162
	}
L24:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	if v303 != 0 {
		goto L133
	} else {
		goto L134
	}
L25:
	;
	v658 = v35
	goto L15
L26:
	;
	v240 = int32(0)
	if v34 == v240 {
		v678 = v34
		v679 = v35
		v680 = v240
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L115
	}
L27:
	;
	v118 = int32(0)
	if v34 == v118 {
		v678 = v34
		v679 = v35
		v680 = v118
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L60
	}
L28:
	;
	v61 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4))) = v61
	if v34 == v61 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v65 = int32(-173)
	v678 = v34
	v679 = v35
	v680 = v65
	v685 = v65
	v687 = v45
	goto L13
L30:
	;
	goto L31
L31:
	;
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 76, 1))))
	if v67&int32(1) != 0 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	if v88 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L33:
	;
	v74 = F_DoBase64_Encode(m, v34, v35, int32(0), v18+int32(12), int32(2))
	mBase = m.M
	goto L36
L34:
	;
	goto L35
L35:
	;
	v79 = int32(0)
	v83 = F_DoBase64_Encode(m, v34, v35, v79, v18+int32(12), v79)
	mBase = m.M
	goto L38
L36:
	;
	if v74 == int32(-202) {
		goto L32
	} else {
		goto L37
	}
L37:
	;
	v77 = int32(-1)
	v678 = v34
	v679 = v35
	v680 = v77
	v685 = v77
	v687 = v45
	goto L13
L38:
	;
	if v83 == int32(-202) {
		goto L32
	} else {
		goto L39
	}
L39:
	;
	v86 = int32(-1)
	v678 = v34
	v679 = v35
	v680 = v86
	v685 = v86
	v687 = v45
	goto L13
L40:
	;
	v91 = int32(0)
	v678 = v34
	v679 = v35
	v680 = v91
	v685 = v91
	v687 = v45
	goto L13
L41:
	;
	goto L42
L42:
	;
	v94 = F_wolfSSL_Malloc(m, v88)
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L7
	} else {
		goto L43
	}
L43:
	;
	if v94 == int32(0) {
		goto L20
	} else {
		goto L44
	}
L44:
	;
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 76, 1))))
	if v98&int32(1) != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	if v45 != 0 {
		goto L53
	} else {
		goto L54
	}
L46:
	;
	v104 = F_DoBase64_Encode(m, v34, v35, v94, v18+int32(12), int32(2))
	mBase = m.M
	goto L49
L47:
	;
	goto L48
L48:
	;
	v110 = F_DoBase64_Encode(m, v34, v35, v94, v18+int32(12), int32(0))
	mBase = m.M
	goto L51
L49:
	;
	if int32(0) <= v104 {
		goto L45
	} else {
		goto L50
	}
L50:
	;
	goto L21
L51:
	;
	if v110 < int32(0) {
		goto L21
	} else {
		goto L52
	}
L52:
	;
	goto L45
L53:
	;
	F_wolfSSL_Free(m, v45)
	mBase = m.M
	v114 = m.ExcPending
	if v114 != 0 {
		goto L7
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	if v35 <= int32(0) {
		goto L57
	} else {
		goto L58
	}
L56:
	;
	goto L55
L57:
	;
	v678 = v34
	v679 = v35
	v680 = v35
	v685 = v35
	v687 = v94
	goto L13
L58:
	;
	goto L59
L59:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
	v665 = v94
	v666 = v117
	v667 = v35
	v672 = v35
	v673 = v94
	goto L14
L60:
	;
	if v35 == int32(0) {
		v678 = v34
		v679 = v35
		v680 = v118
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L61
	}
L61:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 76, 4))) = v123 & int32(-21)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	if v127 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v695 = v34
	v696 = v35
	v699 = int32(-2)
	v703 = v42
	v705 = v45
	goto L12
L63:
	;
	goto L64
L64:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 60, 4)))
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4)))
	if v132 < v131 {
		goto L66
	} else {
		goto L67
	}
L65:
	;
	if v35 < v151 {
		goto L75
	} else {
		goto L76
	}
L66:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 48, 4)))
	v151 = v131 - v132
	v153 = v132
	v154 = v135
	goto L65
L67:
	;
	goto L68
L68:
	;
	v136 = int32(-1)
	if base.B2i32(v131 == v132)&base.B2i32(int32(0) < v131) != 0 {
		v695 = v34
		v696 = v35
		v699 = v136
		v703 = v42
		v705 = v45
		goto L12
	} else {
		goto L69
	}
L69:
	;
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 48, 4)))
	v142 = v141 - v132
	if int32(0) < v142 {
		v151 = v142
		v153 = v132
		v154 = v141
		goto L65
	} else {
		goto L70
	}
L70:
	;
	if v131 == int32(0) {
		v695 = v34
		v696 = v35
		v699 = v136
		v703 = v42
		v705 = v45
		goto L12
	} else {
		goto L71
	}
L71:
	;
	v147 = int32(0)
	if v147 < v131 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v150 = v131
	goto L74
L73:
	;
	v150 = v141
	goto L74
L74:
	;
	v151 = v150
	v153 = v147
	v154 = v141
	goto L65
L75:
	;
	v156 = v35
	goto L77
L76:
	;
	v156 = v151
	goto L77
L77:
	;
	v157 = v156 + v153
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4))) = v157
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 8))) = v159 + base.I64_extend_i32_u(v156)
	if v131 <= int32(0) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	if v156 == int32(0) {
		goto L82
	} else {
		goto L83
	}
L79:
	;
	if v157 != v154 {
		goto L78
	} else {
		goto L80
	}
L80:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4))) = int32(0)
	goto L78
L81:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 76, 4))) = v234 | int32(20)
	v678 = v34
	v679 = v35
	v680 = v229
	v685 = v42
	v687 = v45
	goto L13
L82:
	;
	v229 = int32(-1)
	v234 = v123
	goto L81
L83:
	;
	goto L84
L84:
	;
	if v156 < int32(0) {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v695 = v34
	v696 = v35
	v699 = v156
	v703 = v42
	v705 = v45
	goto L12
L86:
	;
	goto L87
L87:
	;
	if v156 != 0 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	base.MemoryCopy(m, v173+v153, v34, v156)
	goto L90
L89:
	;
	goto L90
L90:
	;
	v176 = v35 - v156
	if v176 <= int32(0) {
		v678 = v34
		v679 = v35
		v680 = v156
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L91
	}
L91:
	;
	v179 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 80, 1))))
	if v179 != int32(5) {
		v678 = v34
		v679 = v35
		v680 = v156
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L92
	}
L92:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 4)))
	if v182 == int32(0) {
		v678 = v34
		v679 = v35
		v680 = v156
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L93
	}
L93:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 60, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4)))
	if v186 < v185 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if v176 < v204 {
		goto L104
	} else {
		goto L105
	}
L95:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 48, 4)))
	v204 = v185 - v186
	v205 = v186
	v206 = v189
	goto L94
L96:
	;
	goto L97
L97:
	;
	if base.B2i32(v185 == v186)&base.B2i32(int32(0) < v185) != 0 {
		v678 = v34
		v679 = v35
		v680 = v156
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L98
	}
L98:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 48, 4)))
	v195 = v194 - v186
	if int32(0) < v195 {
		v204 = v195
		v205 = v186
		v206 = v194
		goto L94
	} else {
		goto L99
	}
L99:
	;
	if v185 == int32(0) {
		v678 = v34
		v679 = v35
		v680 = v156
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L100
	}
L100:
	;
	v200 = int32(0)
	if v200 < v185 {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v203 = v185
	goto L103
L102:
	;
	v203 = v194
	goto L103
L103:
	;
	v204 = v203
	v205 = v200
	v206 = v194
	goto L94
L104:
	;
	v208 = v176
	goto L106
L105:
	;
	v208 = v204
	goto L106
L106:
	;
	v209 = v208 + v205
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4))) = v209
	v211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 96, 8))) = v211 + base.I64_extend_i32_u(v208)
	if v185 <= int32(0) {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	if v204 <= int32(0) {
		v678 = v34
		v679 = v35
		v680 = v156
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L110
	}
L108:
	;
	if v206 != v209 {
		goto L107
	} else {
		goto L109
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4))) = int32(0)
	goto L107
L110:
	;
	if v208 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	base.MemoryCopy(m, v222+v205, v34+v156, v208)
	goto L113
L112:
	;
	goto L113
L113:
	;
	v226 = v156 + v208
	if base.Ui32(v176) <= base.Ui32(v204) {
		v678 = v34
		v679 = v35
		v680 = v226
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L114
	}
L114:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 76, 4)))
	v229 = v226
	v234 = v228
	goto L81
L115:
	;
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v243 == int32(0) {
		v678 = v34
		v679 = v35
		v680 = v240
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L116
	}
L116:
	;
	v246 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 77, 1))))
	if v246&int32(2) != 0 {
		v678 = v34
		v679 = v35
		v680 = v240
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L117
	}
L117:
	;
	if v35 == int32(0) {
		goto L118
	} else {
		goto L119
	}
L118:
	;
	v665 = v34
	v666 = int32(0)
	v667 = int32(1)
	v672 = v42
	v673 = v45
	goto L14
L119:
	;
	goto L120
L120:
	;
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 48, 4)))
	v254 = v253 + v35
	if v254 < int32(0) {
		v678 = v34
		v679 = v35
		v680 = v240
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L121
	}
L121:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4)))
	if base.Ui32(v254) < base.Ui32(v257) {
		goto L123
	} else {
		goto L124
	}
L122:
	;
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 0, 4)))
	if v281 == int32(0) {
		v678 = v34
		v679 = v35
		v680 = v240
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L129
	}
L123:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4))) = v254
	if v254 == int32(0) {
		v678 = v34
		v679 = v35
		v680 = v240
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L128
	}
L124:
	;
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 8, 4)))
	if base.Ui32(v254) <= base.Ui32(v259) {
		goto L123
	} else {
		goto L125
	}
L125:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
	v262 = int32(3)
	v265 = base.I32_div_u_s(v254+v262, v262)
	v267 = v265 << (uint(int32(2)) % 32)
	v268 = F_wolfSSL_Realloc(m, v261, v267)
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L7
	} else {
		goto L126
	}
L126:
	;
	if v268 == int32(0) {
		v678 = v34
		v679 = v35
		v680 = v240
		v685 = v42
		v687 = v45
		goto L13
	} else {
		goto L127
	}
L127:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 8, 4))) = v267
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = v268
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 4, 4))) = v254
	goto L122
L128:
	;
	goto L122
L129:
	;
	if v35 != 0 {
		goto L130
	} else {
		goto L131
	}
L130:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 48, 4)))
	base.MemoryCopy(m, v281+v284, v34, v35)
	goto L132
L131:
	;
	goto L132
L132:
	;
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4))) = v288
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 8, 4)))
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 48, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 48, 4))) = v291 + v35
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 56, 4))) = v294 + v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 4))) = v290
	goto L25
L133:
	;
	v305 = F_fwrite(m, v34, int32(1), v35, v303)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L7
	} else {
		goto L136
	}
L134:
	;
	goto L135
L135:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 68, 4)))
	v314 = m.G0
	v316 = v314 - int32(16)
	m.G0 = v316
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v319 != 0 {
		goto L138
	} else {
		goto L139
	}
L136:
	;
	v658 = v305
	goto L15
L137:
	;
	v658 = v352
	goto L15
L138:
	;
	v321 = F___clock_gettime(m, int32(1), v316)
	mBase = m.M
	v323 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
	v326 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 8, 4))))
	if v321 != 0 {
		goto L141
	} else {
		goto L142
	}
L139:
	;
	v331 = int64(0)
	goto L140
L140:
	;
	v332 = m.G0
	v334 = v332 - int32(16)
	m.G0 = v334
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 12, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 8, 4))) = v34
	v343 = F___wasi_fd_write(m, v307, v334+int32(8), int32(1), v334+int32(4))
	mBase = m.M
	if v343 != 0 {
		goto L145
	} else {
		goto L146
	}
L141:
	;
	v328 = int64(0)
	goto L143
L142:
	;
	v328 = v323*int64(-1000000000) - v326
	goto L143
L143:
	;
	v331 = v328
	goto L140
L144:
	;
	m.G0 = v334 + int32(16)
	v356 = m.G1
	if v352 < int32(0) {
		goto L151
	} else {
		goto L152
	}
L145:
	;
	v344 = m.G1
	if v343 == int32(76) {
		goto L148
	} else {
		goto L149
	}
L146:
	;
	goto L147
L147:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 4, 4)))
	v352 = v351
	goto L144
L148:
	;
	v348 = int32(8)
	goto L150
L149:
	;
	v348 = v343
	goto L150
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 0, 4))) = v348
	v352 = int32(-1)
	goto L144
L151:
	;
	m.G0 = v316 + int32(16)
	goto L137
L152:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v360 == int32(0) {
		goto L151
	} else {
		goto L153
	}
L153:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356+int32(344))), 0, 4)))
	if v365 != 0 {
		goto L151
	} else {
		goto L154
	}
L154:
	;
	v366 = m.G1
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	v369 = F___clock_gettime(m, int32(1), v316)
	mBase = m.M
	v370 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 8, 4))))
	v371 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v316)), 0, 8)))
	v373 = F___pthread_mutex_lock(m, int32(18771932))
	mBase = m.M
	if base.Ui32(int32(4095)) < base.Ui32(v307) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v402 = F___pthread_mutex_unlock(m, int32(18771932))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = v367
	goto L151
L156:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307<<(uint(int32(2))%32))), 18871616, 4)))
	if v378 < int32(0) {
		goto L155
	} else {
		goto L157
	}
L157:
	;
	v382 = v378 * int32(440)
	v383 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 18829768, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 18829768, 8))) = v383 + base.I64_extend_i32_u(v352)
	v387 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 18829784, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 18829784, 8))) = v387 + int64(1)
	v391 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 18829792, 8)))
	if v369 != 0 {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v396 = int64(0)
	goto L160
L159:
	;
	v396 = v371*int64(1000000000) + v370
	goto L160
L160:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v382)), 18829792, 8))) = v391 + (v396 + v331)
	goto L155
L161:
	;
	v695 = v34
	v696 = v35
	v699 = int32(-1)
	v703 = v42
	v705 = v45
	goto L12
L162:
	;
	goto L163
L163:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	if v415 == int32(0) {
		goto L164
	} else {
		goto L165
	}
L164:
	;
	v695 = v34
	v696 = v35
	v699 = int32(-173)
	v703 = v42
	v705 = v45
	goto L12
L165:
	;
	goto L166
L166:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 76, 4))) = v419 & int32(-17)
	v423 = int32(-173)
	if v34 == int32(0) {
		v448 = v415
		v449 = v423
		goto L169
	} else {
		goto L170
	}
L167:
	;
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 76, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 76, 4))) = v467 | int32(16)
	v695 = v34
	v696 = v35
	v699 = v449
	v703 = v42
	v705 = v45
	goto L12
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(1)
	v695 = v34
	v696 = v35
	v699 = v463
	v703 = v42
	v705 = v45
	goto L12
L169:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 448, 4)))
	switch v450 + int32(343) {
	case 0:
		v463 = v449
		goto L168
	default:
		goto L184
	case 16, 20:
		goto L167
	}
L170:
	;
	if v35 < int32(0) {
		v448 = v415
		v449 = v423
		goto L169
	} else {
		goto L171
	}
L171:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 884, 4)))
	if v428 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	m.T0[v428].(func(*base.Module, int32, int32, int32))(m, v415, int32(8), int32(1))
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L7
	} else {
		goto L175
	}
L173:
	;
	goto L174
L174:
	;
	v435 = F_SendData(m, v415, v34, v35)
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		goto L7
	} else {
		goto L176
	}
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 888, 4))) = int32(8)
	goto L174
L176:
	;
	if v435 == int32(0) {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(1)
	v695 = v34
	v696 = v35
	v699 = int32(0)
	v703 = v42
	v705 = v45
	goto L12
L178:
	;
	goto L179
L179:
	;
	v442 = int32(-1)
	if int32(0) <= v435 {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v695 = v34
	v696 = v35
	v699 = v435
	v703 = v42
	v705 = v45
	goto L12
L181:
	;
	goto L182
L182:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	if v445 == int32(0) {
		v463 = v442
		goto L168
	} else {
		goto L183
	}
L183:
	;
	v448 = v445
	v449 = v442
	goto L169
L184:
	;
	v453 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 814, 1))))
	if v453 != 0 {
		v463 = v449
		goto L168
	} else {
		goto L185
	}
L185:
	;
	if v450 == int32(-501) {
		v463 = v449
		goto L168
	} else {
		goto L186
	}
L186:
	;
	if v450 == int32(-397) {
		v463 = v449
		goto L168
	} else {
		goto L187
	}
L187:
	;
	if v450&int32(-2) == int32(2) {
		goto L167
	} else {
		goto L188
	}
L188:
	;
	v463 = v449
	goto L168
L189:
	;
	if v34 == int32(0) {
		goto L190
	} else {
		goto L191
	}
L190:
	;
	v695 = int32(0)
	v696 = v35
	v699 = int32(-173)
	v703 = v42
	v705 = v45
	goto L12
L191:
	;
	goto L192
L192:
	;
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4)))
	if v478 == int32(0) {
		goto L194
	} else {
		goto L195
	}
L193:
	;
	v618 = int32(-173)
	if v478 == int32(0) {
		v648 = v618
		goto L235
	} else {
		goto L236
	}
L194:
	;
	v561 = int32(0)
	if v478 == v561 {
		v582 = v561
		goto L227
	} else {
		goto L228
	}
L195:
	;
	v481 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 560, 4)))
	if v481 != 0 {
		goto L193
	} else {
		goto L196
	}
L196:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 552, 4)))
	v484 = v482 - int32(3)
	if base.Ui32(int32(14)) < base.Ui32(v484) {
		v499 = v482
		goto L197
	} else {
		goto L198
	}
L197:
	;
	if v499 != int32(855) {
		goto L194
	} else {
		goto L200
	}
L198:
	;
	if int32(base.Ui32(int32(26559))>>(uint(v484)%32))&int32(1) == int32(0) {
		v499 = v482
		goto L197
	} else {
		goto L199
	}
L199:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484<<(uint(int32(2))%32)+int32(18534004))), 0, 4)))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 4, 4)))
	v499 = v498
	goto L197
L200:
	;
	v502 = int32(0)
	if v478 == v502 {
		v522 = v502
		goto L212
	} else {
		goto L213
	}
L201:
	;
	v554 = int32(1)
	v678 = v34
	v679 = v35
	v680 = base.B2i32(v553 == v554) - v554
	v685 = v42
	v687 = v45
	goto L13
L202:
	;
	v553 = v551
	goto L201
L203:
	;
	v551 = int32(-174)
	goto L202
L204:
	;
	v547 = F_wc_Sha512Update(m, v478, v34, v35)
	mBase = m.M
	v553 = base.B2i32(v547 == int32(0))
	goto L201
L205:
	;
	v544 = F_wc_Sha512Update(m, v478, v34, v35)
	mBase = m.M
	v553 = base.B2i32(v544 == int32(0))
	goto L201
L206:
	;
	v541 = F_wc_Sha512Update(m, v478, v34, v35)
	mBase = m.M
	v553 = base.B2i32(v541 == int32(0))
	goto L201
L207:
	;
	v538 = F_wc_Sha512Update(m, v478, v34, v35)
	mBase = m.M
	v553 = base.B2i32(v538 == int32(0))
	goto L201
L208:
	;
	v535 = F_wc_Sha256Update(m, v478, v34, v35)
	mBase = m.M
	v553 = base.B2i32(v535 == int32(0))
	goto L201
L209:
	;
	v532 = F_wc_Sha256Update(m, v478, v34, v35)
	mBase = m.M
	v553 = base.B2i32(v532 == int32(0))
	goto L201
L210:
	;
	v529 = F_wc_ShaUpdate(m, v478, v34, v35)
	mBase = m.M
	v553 = base.B2i32(v529 == int32(0))
	goto L201
L211:
	;
	v526 = F_wc_Md5Update(m, v478, v34, v35)
	mBase = m.M
	v553 = base.B2i32(v526 == int32(0))
	goto L201
L212:
	;
	v523 = F_EvpMd2MacType(m, v522)
	mBase = m.M
	switch v523 - int32(3) {
	case 0:
		goto L211
	case 1:
		goto L210
	case 2:
		goto L209
	case 3:
		goto L208
	case 4:
		goto L207
	case 5:
		goto L206
	default:
		v551 = v502
		goto L202
	case 13:
		goto L205
	case 14:
		goto L204
	case 15, 16, 17:
		goto L203
	}
L213:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 560, 4)))
	if v509 != 0 {
		v522 = int32(8796163)
		goto L212
	} else {
		goto L214
	}
L214:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 552, 4)))
	v513 = v511 - int32(3)
	if base.Ui32(int32(14)) < base.Ui32(v513) {
		v522 = int32(0)
		goto L212
	} else {
		goto L215
	}
L215:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513<<(uint(int32(2))%32)+int32(18534248))), 0, 4)))
	v522 = v520
	goto L212
L216:
	;
	if v613 != int32(1) {
		goto L231
	} else {
		goto L232
	}
L217:
	;
	v613 = v611
	goto L216
L218:
	;
	v611 = int32(-174)
	goto L217
L219:
	;
	v607 = F_wc_Sha512Update(m, v478, v34, v35)
	mBase = m.M
	v613 = base.B2i32(v607 == int32(0))
	goto L216
L220:
	;
	v604 = F_wc_Sha512Update(m, v478, v34, v35)
	mBase = m.M
	v613 = base.B2i32(v604 == int32(0))
	goto L216
L221:
	;
	v601 = F_wc_Sha512Update(m, v478, v34, v35)
	mBase = m.M
	v613 = base.B2i32(v601 == int32(0))
	goto L216
L222:
	;
	v598 = F_wc_Sha512Update(m, v478, v34, v35)
	mBase = m.M
	v613 = base.B2i32(v598 == int32(0))
	goto L216
L223:
	;
	v595 = F_wc_Sha256Update(m, v478, v34, v35)
	mBase = m.M
	v613 = base.B2i32(v595 == int32(0))
	goto L216
L224:
	;
	v592 = F_wc_Sha256Update(m, v478, v34, v35)
	mBase = m.M
	v613 = base.B2i32(v592 == int32(0))
	goto L216
L225:
	;
	v589 = F_wc_ShaUpdate(m, v478, v34, v35)
	mBase = m.M
	v613 = base.B2i32(v589 == int32(0))
	goto L216
L226:
	;
	v586 = F_wc_Md5Update(m, v478, v34, v35)
	mBase = m.M
	v613 = base.B2i32(v586 == int32(0))
	goto L216
L227:
	;
	v583 = F_EvpMd2MacType(m, v582)
	mBase = m.M
	switch v583 - int32(3) {
	case 0:
		goto L226
	case 1:
		goto L225
	case 2:
		goto L224
	case 3:
		goto L223
	case 4:
		goto L222
	case 5:
		goto L221
	default:
		v611 = v561
		goto L217
	case 13:
		goto L220
	case 14:
		goto L219
	case 15, 16, 17:
		goto L218
	}
L228:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 560, 4)))
	if v569 != 0 {
		v582 = int32(8796163)
		goto L227
	} else {
		goto L229
	}
L229:
	;
	v571 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 552, 4)))
	v573 = v571 - int32(3)
	if base.Ui32(int32(14)) < base.Ui32(v573) {
		v582 = int32(0)
		goto L227
	} else {
		goto L230
	}
L230:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573<<(uint(int32(2))%32)+int32(18534248))), 0, 4)))
	v582 = v580
	goto L227
L231:
	;
	v616 = int32(-1)
	goto L233
L232:
	;
	v616 = v561
	goto L233
L233:
	;
	v678 = v34
	v679 = v35
	v680 = v616
	v685 = v42
	v687 = v45
	goto L13
L234:
	;
	v678 = v34
	v679 = v35
	v680 = base.B2i32(v650 == int32(0)) - int32(1)
	v685 = v42
	v687 = v45
	goto L13
L235:
	;
	v650 = v648
	goto L234
L236:
	;
	if v35 != 0 {
		goto L237
	} else {
		goto L238
	}
L237:
	;
	v622 = v34
	goto L239
L238:
	;
	v622 = int32(1)
	goto L239
L239:
	;
	if v622 == int32(0) {
		v648 = v618
		goto L235
	} else {
		goto L240
	}
L240:
	;
	v625 = int32(0)
	if v35 == v625 {
		v648 = v625
		goto L235
	} else {
		goto L241
	}
L241:
	;
	v628 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 549, 1))))
	if v628 == int32(0) {
		goto L242
	} else {
		goto L243
	}
L242:
	;
	v631 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 548, 1))))
	v634 = F_HmacKeyHashUpdate(m, v631, v478, v478+int32(224))
	mBase = m.M
	if v634 != 0 {
		v648 = v634
		goto L235
	} else {
		goto L245
	}
L243:
	;
	goto L244
L244:
	;
	v639 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 548, 1))))
	switch v639 - int32(3) {
	case 0:
		goto L251
	case 1:
		goto L250
	case 2:
		goto L249
	case 3:
		goto L248
	case 4:
		goto L247
	case 5:
		goto L246
	default:
		v648 = int32(0)
		goto L235
	}
L245:
	;
	v635 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v478)), 549, 1))) = uint8(v635)
	goto L244
L246:
	;
	v647 = F_wc_Sha512Update(m, v478, v34, v35)
	mBase = m.M
	v648 = v647
	goto L235
L247:
	;
	v646 = F_wc_Sha512Update(m, v478, v34, v35)
	mBase = m.M
	v650 = v646
	goto L234
L248:
	;
	v645 = F_wc_Sha256Update(m, v478, v34, v35)
	mBase = m.M
	v650 = v645
	goto L234
L249:
	;
	v644 = F_wc_Sha256Update(m, v478, v34, v35)
	mBase = m.M
	v650 = v644
	goto L234
L250:
	;
	v643 = F_wc_ShaUpdate(m, v478, v34, v35)
	mBase = m.M
	v650 = v643
	goto L234
L251:
	;
	v642 = F_wc_Md5Update(m, v478, v34, v35)
	mBase = m.M
	v650 = v642
	goto L234
L252:
	;
	goto L20
L253:
	;
	v665 = v34
	v666 = v35
	v667 = v658
	v672 = v42
	v673 = v45
	goto L14
L254:
	;
	v695 = v678
	v696 = v679
	v699 = v680
	v703 = v685
	v705 = v687
	goto L12
L255:
	;
	goto L256
L256:
	;
	if int32(0) <= v680 {
		v34 = v678
		v35 = v679
		v36 = v680
		v37 = v690
		v42 = v685
		v45 = v687
		goto L10
	} else {
		goto L257
	}
L257:
	;
	v695 = v678
	v696 = v679
	v699 = v680
	v703 = v685
	v705 = v687
	goto L12
L258:
	;
	v711 = m.T0[v708].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, int32(131), v695, v696, int32(0), v699)
	mBase = m.M
	v712 = m.ExcPending
	if v712 != 0 {
		goto L7
	} else {
		goto L261
	}
L259:
	;
	v713 = v699
	goto L260
L260:
	;
	if v705 == int32(0) {
		v723 = v713
		v727 = v703
		goto L2
	} else {
		goto L262
	}
L261:
	;
	v713 = v711
	goto L260
L262:
	;
	F_wolfSSL_Free(m, v705)
	mBase = m.M
	v717 = m.ExcPending
	if v717 != 0 {
		goto L7
	} else {
		goto L263
	}
L263:
	;
	v723 = v713
	v727 = v703
	goto L2
L264:
	;
	v735 = v727
	goto L266
L265:
	;
	v735 = v723
	goto L266
L266:
	;
	if int32(0) < v727 {
		goto L267
	} else {
		goto L268
	}
L267:
	;
	v738 = v735
	goto L269
L268:
	;
	v738 = v723
	goto L269
L269:
	;
	v742 = v738
	goto L1
}
