package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z30buf_page_verify_crypt_checksumPKhj(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	v4 = m.G0
	if l1&int32(16) == int32(0) {
		v13 = int32(base.Ui32(l1)>>(uint(int32(1))%32)) & int32(7)
		if v13 != 0 {
			v16 = int32(512) << (uint(v13) % 32)
		} else {
			v16 = int32(0)
		}
		v17 = F__Z31fil_space_verify_crypt_checksumPKhm(m, l0, v16)
		v18 = m.ExcPending
		if v18 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v33 = v17
			return v33
		}
	} else {
		v28 = F__Z21buf_page_is_corruptedbPKhj(m, int32(1), l0, l1)
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			v33 = base.B2i32(v28 == int32(0))
			return v33
		}
	}
}
func F__Z30dict_index_get_if_in_cache_lowy(m *base.Module, l0 int64) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int64
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739728, 0, 4)))
	if v5 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v44
L2:
	;
	v8 = v5
	goto L5
L3:
	;
	goto L4
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739744, 0, 4)))
	if v24 != 0 {
		goto L15
	} else {
		goto L16
	}
L5:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 92, 4)))
	if v9 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v11 = v9
	goto L10
L8:
	;
	goto L9
L9:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 156, 4)))
	if v19 != 0 {
		v8 = v19
		goto L5
	} else {
		goto L14
	}
L10:
	;
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8)))
	if l0 == v13 {
		v44 = v11
		goto L1
	} else {
		goto L12
	}
L11:
	;
	goto L9
L12:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 60, 4)))
	if v15 != 0 {
		v11 = v15
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	goto L6
L15:
	;
	v27 = v24
	goto L18
L16:
	;
	goto L17
L17:
	;
	v44 = int32(0)
	goto L1
L18:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 92, 4)))
	if v28 != 0 {
		goto L20
	} else {
		goto L21
	}
L19:
	;
	goto L17
L20:
	;
	v30 = v28
	goto L23
L21:
	;
	goto L22
L22:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 156, 4)))
	if v38 != 0 {
		v27 = v38
		goto L18
	} else {
		goto L27
	}
L23:
	;
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8)))
	if l0 == v32 {
		v44 = v30
		goto L1
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 60, 4)))
	if v34 != 0 {
		v30 = v34
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	goto L19
}
func F__Z30dict_table_get_nth_v_col_mysqlPK12dict_table_tm(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	v3 = int32(0)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v11 = int32(base.Ui32(v7)>>(uint(int32(10))%32)) & int32(1023)
	if v11 == v3 {
		v36 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v36 != v11 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v19 = v3
	v20 = v14 + int32(8)
	goto L3
L3:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if l1 == v23&int32(1023) {
		v36 = v19
		goto L1
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	v30 = v19 + int32(1)
	if v11 != v30 {
		v19 = v30
		v20 = v20 + int32(32)
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v45 = v41 + v36<<(uint(int32(5))%32)
	goto L9
L8:
	;
	v45 = v3
	goto L9
L9:
	;
	return v45
}
func F__Z30run_set_statement_if_requestedP3THDP3LEX(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50, v50__h uint64
	_, _ = v50, v50__h
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 float64
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int64
	_ = v325
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v339 int32
	_ = v339
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v366 int32
	_ = v366
	var v367 int64
	_ = v367
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v397 int32
	_ = v397
	var v399 int32
	_ = v399
	var v405 int32
	_ = v405
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int64
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v462 int32
	_ = v462
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v482 int32
	_ = v482
	var v494 int32
	_ = v494
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v505 int64
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v574 int32
	_ = v574
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v616 int32
	_ = v616
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v634 int32
	_ = v634
	var v636 int32
	_ = v636
	var v637 int32
	_ = v637
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
	var v643 int32
	_ = v643
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v678 int32
	_ = v678
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v736 int32
	_ = v736
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v749 int32
	_ = v749
	var v750 int32
	_ = v750
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v781 int32
	_ = v781
	v3 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(160)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2716, 4)))
	if v23 == int32(18584248) {
		v781 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v21 + int32(160)
	return v781
L2:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
	if v26 != 0 {
		v781 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v27 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2736, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2728, 4))) = int32(18584248)
	v32 = l1 + int32(2728)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2732, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4))) = int32(16780264)
	v36 = int32(1)
	v38 = v21 + int32(140)
	v39 = m.G0
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2744, 4)))
	if v40 == v27 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v107 != 0 {
		v781 = v36
		goto L1
	} else {
		goto L20
	}
L5:
	;
	v44 = F__Znwm(m, int32(36))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v64 = v40
	goto L7
L7:
	;
	goto L11
L8:
	;
	return int32(0)
L9:
	;
	v48 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 32, 4))) = v48
	v50, v50__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v44, int32(16), v50, v50__h)
	base.Simd_p_v128_store(m, v44, v48, v50, v50__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2744, 4))) = v44
	v58 = int32(1024)
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v48, v44, v58, v58, int32(65536))
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2744, 4)))
	v64 = v63
	goto L7
L11:
	;
	v66 = F_alloc_root(m, v64, int32(20))
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v66 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	m.ExcPending = 0
	m.G0 = v39
	F__ZSt9terminatev(m)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L8
	} else {
		goto L15
	}
L14:
	;
	goto L12
L15:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L16:
	;
	v76 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2740, 4))) = v76
	v107 = base.B2i32(v66 == v76)
	goto L4
L17:
	;
	goto L18
L18:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2744, 4)))
	v81 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 16, 2))) = uint16(v81)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4))) = v80
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4))) = int32(16816204)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2740, 4))) = v66
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2420, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 4))) = v92
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 4, 4))) = v94
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 12, 4))) = v96
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 20, 4))) = v98
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 16, 4))) = v100
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 24, 4))) = v102
	goto L19
L19:
	;
	v107 = base.B2i32(v66 == int32(0))
	goto L4
L20:
	;
	v109 = l1 + int32(2716)
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4)))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 4, 4)))
	if v111 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v115 = v111
	v126 = v110
	goto L24
L22:
	;
	goto L23
L23:
	;
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2420, 4)))
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2740, 4)))
	F__ZN3THD20restore_active_arenaEP11Query_arenaS1_(m, v736, v737, v21+int32(140))
	mBase = m.M
	goto L230
L24:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	v132 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 105, 1))))
	if v132&int32(32) != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v135
	F_my_error(m, int32(1971), int32(0), v21+int32(16))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L8
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 20, 4)))
	v157 = m.T0[v156].(func(*base.Module, int32, int32) int32)(m, v131, l0)
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L8
	} else {
		goto L34
	}
L29:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2420, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2740, 4)))
	F__ZN3THD20restore_active_arenaEP11Query_arenaS1_(m, v145, v146, v21+int32(140))
	mBase = m.M
	goto L30
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2732, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2728, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2736, 4))) = int32(0)
	F__ZN3LEX23free_arena_for_set_stmtEv(m, l1)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L8
	} else {
		goto L31
	}
L31:
	;
	v781 = v36
	goto L1
L32:
	;
	goto L220
L33:
	;
	if v164 == int32(0) {
		goto L216
	} else {
		goto L217
	}
L34:
	;
	if v157 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	goto L38
L36:
	;
	goto L37
L37:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 48, 4)))
	v175 = v173 & int32(63)
	if base.Ui32(int32(16)) < base.Ui32(v175) {
		goto L47
	} else {
		goto L48
	}
L38:
	;
	v159 = m.G1
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159+int32(372))), 0, 4)))
	goto L41
L40:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L8
	} else {
		goto L43
	}
L41:
	;
	v164 = F_thd_alloc(m, v162, int32(32))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	goto L33
L43:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L44:
	;
	if v198 == int32(0) {
		v678 = v198
		goto L32
	} else {
		goto L190
	}
L45:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	v504 = v115 + int32(24)
	v505 = F__ZN7sys_var7val_intEPbP3THD13enum_var_typePK25st_mysql_const_lex_string(m, v172, v21+int32(48), l0, v502, v504)
	mBase = m.M
	v506 = m.ExcPending
	if v506 != 0 {
		goto L8
	} else {
		goto L158
	}
L46:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	v410 = v115 + int32(24)
	v411 = F__ZN7sys_var7val_intEPbP3THD13enum_var_typePK25st_mysql_const_lex_string(m, v172, v21+int32(48), l0, v408, v410)
	mBase = m.M
	v412 = m.ExcPending
	if v412 != 0 {
		goto L8
	} else {
		goto L126
	}
L47:
	;
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4)))
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 16, 4)))
	v209 = m.T0[v208].(func(*base.Module, int32, int32) int32)(m, v172, l0)
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L8
	} else {
		goto L59
	}
L48:
	;
	v179 = int32(1) << (uint(v175) % 32)
	if v179&int32(65708) != 0 {
		goto L45
	} else {
		goto L49
	}
L49:
	;
	if v179&int32(336) != 0 {
		goto L46
	} else {
		goto L50
	}
L50:
	;
	if v175 != int32(14) {
		goto L47
	} else {
		goto L51
	}
L51:
	;
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	v190 = v115 + int32(24)
	v191 = F__ZN7sys_var8val_realEPbP3THD13enum_var_typePK25st_mysql_const_lex_string(m, v172, v21+int32(48), l0, v188, v190)
	mBase = m.M
	v192 = m.ExcPending
	if v192 != 0 {
		goto L8
	} else {
		goto L52
	}
L52:
	;
	goto L53
L53:
	;
	v193 = m.G1
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193+int32(372))), 0, 4)))
	goto L56
L55:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v205 = m.ExcPending
	if v205 != 0 {
		goto L8
	} else {
		goto L58
	}
L56:
	;
	v198 = F_thd_alloc(m, v196, int32(32))
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	goto L44
L58:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L59:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 8))) = int64(343597383760)
	v213 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 40, 4))) = v213
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 2))) = uint16(v213)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = v209
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4))) = v21 + int32(48)
	goto L61
L60:
	;
	v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 1))))
	if v392 != int32(1) {
		v678 = v386
		goto L32
	} else {
		goto L120
	}
L61:
	;
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	v222 = int32(24)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	v226 = v115 + v222
	v227 = F__ZN7sys_var7val_strEP6StringP3THD13enum_var_typePK25st_mysql_const_lex_string(m, v221, v21+v222, l0, v224, v226)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L63
	} else {
		goto L65
	}
L62:
	;
	v386 = v357
	goto L60
L63:
	;
	v366 = int32(m.ExcTag)
	v367 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v370 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 1))))
	if v370 == int32(1) {
		goto L112
	} else {
		goto L113
	}
L64:
	;
	if v230 != 0 {
		goto L88
	} else {
		goto L89
	}
L65:
	;
	if v227 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	goto L69
L67:
	;
	goto L68
L68:
	;
	v239 = F__ZN9Sql_allocnwEm(m, int32(32))
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L63
	} else {
		goto L74
	}
L69:
	;
	v230 = F_alloc_root(m, v112, int32(84))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v237 = m.ExcPending
	if v237 != 0 {
		goto L63
	} else {
		goto L73
	}
L72:
	;
	goto L64
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	if v239 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v386 = int32(0)
	goto L60
L76:
	;
	goto L77
L77:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	goto L78
L78:
	;
	v247 = F_alloc_root(m, v112, int32(84))
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L80
	} else {
		goto L81
	}
L79:
	;
	if v247 != 0 {
		goto L83
	} else {
		goto L84
	}
L80:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v254 = m.ExcPending
	if v254 != 0 {
		goto L63
	} else {
		goto L82
	}
L81:
	;
	goto L79
L82:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L83:
	;
	v255 = F__ZN4ItemC2EP3THD(m, v247, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 80, 4))) = int32(16278920)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 4))) = int32(16278044)
	v260 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 74, 1))) = uint8(v260)
	v262 = int32(8760815)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 52, 4))) = v262
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 4, 4))) = int32(0)
	v266 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 2))))
	v268 = v266 | v260
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 68, 2))) = uint16(v268)
	v271 = F_strlen(m, v262)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 16, 8))) = int64(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 12, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 56, 4))) = v271
	goto L86
L84:
	;
	goto L85
L85:
	;
	v277 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v239, l0, v245, v244, v226, v247)
	mBase = m.M
	v278 = m.ExcPending
	if v278 != 0 {
		goto L63
	} else {
		goto L87
	}
L86:
	;
	goto L85
L87:
	;
	v386 = v277
	goto L60
L88:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4)))
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 16, 4)))
	v282 = m.T0[v281].(func(*base.Module, int32, int32) int32)(m, v279, l0)
	mBase = m.M
	v283 = m.ExcPending
	if v283 != 0 {
		goto L63
	} else {
		goto L91
	}
L89:
	;
	goto L90
L90:
	;
	goto L102
L91:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 8, 4)))
	v286 = m.G0
	v287 = F__ZN4ItemC2EP3THD(m, v230, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 80, 4))) = int32(16281836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4))) = int32(16280956)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 16, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 12, 4))) = v282
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 12, 4)))
	if v297&int32(4096) != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v300 = int32(223)
	goto L94
L93:
	;
	v300 = int32(255)
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 20, 4))) = v300
	goto L95
L95:
	;
	v302 = int32(0)
	F__ZN4Item8set_nameEP3THDPKcmPK15charset_info_st(m, v287, l0, v302, v302, int32(18483136))
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 88, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 4, 4))) = v331 * v320
	goto L90
L97:
	;
	v324 = int32(m.ExcTag)
	v325 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v286
	v328 = F__ZN16Item_basic_valueD2Ev(m, v287)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		goto L63
	} else {
		goto L101
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 28, 4))) = v282
	v308 = int32(39)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 8, 2))) = uint16(v308)
	v312 = F__ZN13Binary_string4copyEPKcm(m, v287+int32(32), v284, v285)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L97
	} else {
		goto L99
	}
L99:
	;
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 28, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 32, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 36, 4)))
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 104, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 4, 4)))
	v320 = m.T0[v319].(func(*base.Module, int32, int32, int32) int32)(m, v314, v315, v315+v316)
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L97
	} else {
		goto L100
	}
L100:
	;
	goto L96
L101:
	;
	{
		m.ExcTag = uint32(v324)
		m.ExcVals[0] = uint64(v325)
		m.ExcPending = 1
	}
	goto L63
L102:
	;
	v339 = m.G1
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339+int32(372))), 0, 4)))
	goto L105
L103:
	;
	if v344 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L104:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v351 = m.ExcPending
	if v351 != 0 {
		goto L63
	} else {
		goto L107
	}
L105:
	;
	v344 = F_thd_alloc(m, v342, int32(32))
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	goto L103
L107:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L108:
	;
	v386 = int32(0)
	goto L60
L109:
	;
	goto L110
L110:
	;
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	v357 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v344, l0, v355, v356, v226, v230)
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L63
	} else {
		goto L111
	}
L111:
	;
	goto L62
L112:
	;
	v373 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 1))) = uint8(v373)
	goto L115
L113:
	;
	goto L114
L114:
	;
	{
		m.ExcTag = uint32(v366)
		m.ExcVals[0] = uint64(v367)
		m.ExcPending = 1
	}
	goto L8
L115:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	F_my_free(m, v375)
	mBase = m.M
	v377 = m.ExcPending
	if v377 != 0 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	goto L114
L117:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L8
	} else {
		goto L119
	}
L118:
	;
	goto L116
L119:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L120:
	;
	v395 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 44, 1))) = uint8(v395)
	goto L121
L121:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	F_my_free(m, v397)
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L8
	} else {
		goto L125
	}
L124:
	;
	v678 = v386
	goto L32
L125:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L126:
	;
	goto L127
L127:
	;
	v413 = m.G1
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413+int32(372))), 0, 4)))
	goto L130
L128:
	;
	if v418 == int32(0) {
		v678 = v418
		goto L32
	} else {
		goto L133
	}
L129:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L8
	} else {
		goto L132
	}
L130:
	;
	v418 = F_thd_alloc(m, v416, int32(32))
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L129
	} else {
		goto L131
	}
L131:
	;
	goto L128
L132:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L133:
	;
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	v430 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 1))))
	if v430 == int32(1) {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	if v434 == int32(0) {
		goto L153
	} else {
		goto L154
	}
L135:
	;
	goto L138
L136:
	;
	goto L137
L137:
	;
	goto L143
L138:
	;
	v434 = F_alloc_root(m, v112, int32(84))
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L140
	} else {
		goto L141
	}
L140:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L8
	} else {
		goto L142
	}
L141:
	;
	goto L134
L142:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L143:
	;
	v443 = F_alloc_root(m, v112, int32(96))
	mBase = m.M
	v444 = m.ExcPending
	if v444 != 0 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	if v443 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L145:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v450 = m.ExcPending
	if v450 != 0 {
		goto L8
	} else {
		goto L147
	}
L146:
	;
	goto L144
L147:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L148:
	;
	v454 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v418, l0, v429, v428, v410, int32(0))
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L8
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	v456 = F__ZN4ItemC2EP3THD(m, v443, l0)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 88, 8))) = v411
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 12, 4))) = int32(18519836)
	v462 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 10, 1))) = uint8(v462)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 4, 4))) = int32(10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 80, 4))) = int32(16266520)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4))) = int32(16265644)
	v470 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v418, l0, v429, v428, v410, v456)
	mBase = m.M
	v471 = m.ExcPending
	if v471 != 0 {
		goto L8
	} else {
		goto L152
	}
L151:
	;
	v678 = v418
	goto L32
L152:
	;
	v678 = v418
	goto L32
L153:
	;
	v475 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v418, l0, v429, v428, v410, int32(0))
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L8
	} else {
		goto L156
	}
L154:
	;
	goto L155
L155:
	;
	v477 = F__ZN4ItemC2EP3THD(m, v434, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 80, 4))) = int32(16278920)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 4))) = int32(16278044)
	v482 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 74, 1))) = uint8(v482)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 56, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 52, 4))) = int32(8760815)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 4, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 16, 8))) = int64(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 12, 4))) = int32(18519724)
	v494 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 68, 2))))
	v496 = v494 | v482
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 68, 2))) = uint16(v496)
	v498 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v418, l0, v429, v428, v410, v477)
	mBase = m.M
	v499 = m.ExcPending
	if v499 != 0 {
		goto L8
	} else {
		goto L157
	}
L156:
	;
	v678 = v418
	goto L32
L157:
	;
	v678 = v418
	goto L32
L158:
	;
	goto L159
L159:
	;
	v507 = m.G1
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507+int32(372))), 0, 4)))
	goto L162
L160:
	;
	if v512 == int32(0) {
		v678 = v512
		goto L32
	} else {
		goto L165
	}
L161:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v519 = m.ExcPending
	if v519 != 0 {
		goto L8
	} else {
		goto L164
	}
L162:
	;
	v512 = F_thd_alloc(m, v510, int32(32))
	mBase = m.M
	v513 = m.ExcPending
	if v513 != 0 {
		goto L161
	} else {
		goto L163
	}
L163:
	;
	goto L160
L164:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L165:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	v523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	v524 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 1))))
	if v524 == int32(1) {
		goto L167
	} else {
		goto L168
	}
L166:
	;
	if v528 == int32(0) {
		goto L185
	} else {
		goto L186
	}
L167:
	;
	goto L170
L168:
	;
	goto L169
L169:
	;
	goto L175
L170:
	;
	v528 = F_alloc_root(m, v112, int32(84))
	mBase = m.M
	v529 = m.ExcPending
	if v529 != 0 {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v535 = m.ExcPending
	if v535 != 0 {
		goto L8
	} else {
		goto L174
	}
L173:
	;
	goto L166
L174:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L175:
	;
	v537 = F_alloc_root(m, v112, int32(96))
	mBase = m.M
	v538 = m.ExcPending
	if v538 != 0 {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	if v537 == int32(0) {
		goto L180
	} else {
		goto L181
	}
L177:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v544 = m.ExcPending
	if v544 != 0 {
		goto L8
	} else {
		goto L179
	}
L178:
	;
	goto L176
L179:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L180:
	;
	v548 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v512, l0, v523, v522, v504, int32(0))
	mBase = m.M
	v549 = m.ExcPending
	if v549 != 0 {
		goto L8
	} else {
		goto L183
	}
L181:
	;
	goto L182
L182:
	;
	v550 = F__ZN4ItemC2EP3THD(m, v537, l0)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 88, 8))) = v505
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 80, 4))) = int32(16265600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4))) = int32(16264724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 4, 4))) = int32(21)
	v562 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v512, l0, v523, v522, v504, v550)
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L8
	} else {
		goto L184
	}
L183:
	;
	v678 = v512
	goto L32
L184:
	;
	v678 = v512
	goto L32
L185:
	;
	v567 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v512, l0, v523, v522, v504, int32(0))
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L8
	} else {
		goto L188
	}
L186:
	;
	goto L187
L187:
	;
	v569 = F__ZN4ItemC2EP3THD(m, v528, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 80, 4))) = int32(16278920)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 4))) = int32(16278044)
	v574 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 74, 1))) = uint8(v574)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 56, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 52, 4))) = int32(8760815)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 4, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 16, 8))) = int64(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 12, 4))) = int32(18519724)
	v586 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 68, 2))))
	v588 = v586 | v574
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 68, 2))) = uint16(v588)
	v590 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v512, l0, v523, v522, v504, v569)
	mBase = m.M
	v591 = m.ExcPending
	if v591 != 0 {
		goto L8
	} else {
		goto L189
	}
L188:
	;
	v678 = v512
	goto L32
L189:
	;
	v678 = v512
	goto L32
L190:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	v596 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 48, 1))))
	if v596 == int32(1) {
		goto L192
	} else {
		goto L193
	}
L191:
	;
	if v600 == int32(0) {
		goto L210
	} else {
		goto L211
	}
L192:
	;
	goto L195
L193:
	;
	goto L194
L194:
	;
	goto L200
L195:
	;
	v600 = F_alloc_root(m, v112, int32(84))
	mBase = m.M
	v601 = m.ExcPending
	if v601 != 0 {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		goto L8
	} else {
		goto L199
	}
L198:
	;
	goto L191
L199:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L200:
	;
	v609 = F_alloc_root(m, v112, int32(96))
	mBase = m.M
	v610 = m.ExcPending
	if v610 != 0 {
		goto L202
	} else {
		goto L203
	}
L201:
	;
	if v609 == int32(0) {
		goto L205
	} else {
		goto L206
	}
L202:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v616 = m.ExcPending
	if v616 != 0 {
		goto L8
	} else {
		goto L204
	}
L203:
	;
	goto L201
L204:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L205:
	;
	v620 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v198, l0, v595, v594, v190, int32(0))
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L8
	} else {
		goto L208
	}
L206:
	;
	goto L207
L207:
	;
	v622 = F__ZN4ItemC2EP3THD(m, v609, l0)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 12, 4))) = int32(18519836)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 88, 8))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 84, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 80, 4))) = int32(16269372)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 0, 4))) = int32(16268496)
	v634 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 8, 2))) = uint16(v634)
	v636 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v198, l0, v595, v594, v190, v622)
	mBase = m.M
	v637 = m.ExcPending
	if v637 != 0 {
		goto L8
	} else {
		goto L209
	}
L208:
	;
	v678 = v198
	goto L32
L209:
	;
	v678 = v198
	goto L32
L210:
	;
	v641 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v198, l0, v595, v594, v190, int32(0))
	mBase = m.M
	v642 = m.ExcPending
	if v642 != 0 {
		goto L8
	} else {
		goto L213
	}
L211:
	;
	goto L212
L212:
	;
	v643 = F__ZN4ItemC2EP3THD(m, v600, l0)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 80, 4))) = int32(16278920)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 0, 4))) = int32(16278044)
	v648 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 74, 1))) = uint8(v648)
	v650 = int32(8760815)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 52, 4))) = v650
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 4, 4))) = int32(0)
	v654 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 68, 2))))
	v656 = v654 | v648
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 68, 2))) = uint16(v656)
	v659 = F_strlen(m, v650)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 16, 8))) = int64(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 12, 4))) = int32(18519724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v643)), 56, 4))) = v659
	goto L214
L213:
	;
	v678 = v198
	goto L32
L214:
	;
	v665 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v198, l0, v595, v594, v190, v643)
	mBase = m.M
	v666 = m.ExcPending
	if v666 != 0 {
		goto L8
	} else {
		goto L215
	}
L215:
	;
	v678 = v198
	goto L32
L216:
	;
	v678 = int32(0)
	goto L32
L217:
	;
	goto L218
L218:
	;
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 12, 4)))
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 4, 4)))
	v675 = F__ZN7set_varC2EP3THD13enum_var_typeP7sys_varPK25st_mysql_const_lex_stringP4Item(m, v164, l0, v670, v671, v115+int32(24), int32(0))
	mBase = m.M
	v676 = m.ExcPending
	if v676 != 0 {
		goto L8
	} else {
		goto L219
	}
L219:
	;
	v678 = v675
	goto L32
L220:
	;
	v687 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v689 = F_alloc_root(m, v687, int32(8))
	mBase = m.M
	v690 = m.ExcPending
	if v690 != 0 {
		goto L222
	} else {
		goto L223
	}
L221:
	;
	if v689 == int32(0) {
		goto L226
	} else {
		goto L227
	}
L222:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v696 = m.ExcPending
	if v696 != 0 {
		goto L8
	} else {
		goto L224
	}
L223:
	;
	goto L221
L224:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L225:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4)))
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 4, 4)))
	if v715 != 0 {
		v115 = v715
		v126 = v714
		goto L24
	} else {
		goto L229
	}
L226:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2732, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v699)), 0, 4))) = int32(0)
	goto L225
L227:
	;
	goto L228
L228:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 4, 4))) = v678
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 4))) = int32(18584248)
	v705 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2732, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 4))) = v689
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2732, 4)))
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v707)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2732, 4))) = v708
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2736, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2736, 4))) = v710 + int32(1)
	goto L225
L229:
	;
	goto L25
L230:
	;
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2728, 4)))
	if v739 == int32(18584248) {
		goto L231
	} else {
		goto L232
	}
L231:
	;
	F__ZN3LEX23free_arena_for_set_stmtEv(m, l1)
	mBase = m.M
	v743 = m.ExcPending
	if v743 != 0 {
		goto L8
	} else {
		goto L234
	}
L232:
	;
	goto L233
L233:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v744)), 556, 4)))
	if v745 == int32(5) {
		goto L236
	} else {
		goto L237
	}
L234:
	;
	goto L233
L235:
	;
	v765 = int32(0)
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v766 != 0 {
		v781 = v765
		goto L1
	} else {
		goto L243
	}
L236:
	;
	v763 = F__ZN3LEX25restore_set_statement_varEv(m, l1)
	mBase = m.M
	v764 = m.ExcPending
	if v764 != 0 {
		goto L8
	} else {
		goto L242
	}
L237:
	;
	v749 = F__Z17sql_set_variablesP3THDP4ListI12set_var_baseEb(m, l0, v109, int32(0))
	mBase = m.M
	v750 = m.ExcPending
	if v750 != 0 {
		goto L8
	} else {
		goto L238
	}
L238:
	;
	if v749 == int32(0) {
		goto L235
	} else {
		goto L239
	}
L239:
	;
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v754 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v753)), 556, 4)))
	if v754 == int32(5) {
		goto L236
	} else {
		goto L240
	}
L240:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(8729411)
	F_my_error(m, int32(1210), int32(0), v21)
	mBase = m.M
	v762 = m.ExcPending
	if v762 != 0 {
		goto L8
	} else {
		goto L241
	}
L241:
	;
	goto L236
L242:
	;
	v781 = v36
	goto L1
L243:
	;
	v767 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10016, 1))) = uint8(v767)
	v781 = v765
	goto L1
}
func F__Z30unique_intersect_write_to_ptrsPvjS_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 552, 4)))
	if base.Ui32(v4) <= base.Ui32(l1) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 544, 4)))
		if v6 != 0 {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 780, 4)))
			base.MemoryCopy(m, v7, l0, v6)
		} else {
		}
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 780, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 544, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 780, 4))) = v9 + v10
		return int32(0)
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 540, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 540, 4))) = v15 + int32(1)
		return int32(0)
	}
}
func F__Z31dict_get_and_save_data_dir_pathP12dict_table_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v162 int32
	_ = v162
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v12 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v13 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v16 == int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616672, 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v23 = F_strlen(m, v20)
	mBase = m.M
	if v23 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v72 == int32(0) {
		goto L1
	} else {
		goto L20
	}
L6:
	;
	v72 = int32(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v29 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 1))))
	v72 = v63 - v65
	goto L5
L10:
	;
	v61 = v22
	v63 = int32(0)
	goto L9
L11:
	;
	goto L12
L12:
	;
	v33 = int32(1)
	v37 = v20 + v33
	v38 = v22
	v39 = v23 - v33
	v40 = v29
	goto L14
L13:
	;
	v61 = v57
	v63 = v59
	goto L9
L14:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 1))))
	if v40 != v42 {
		v57 = v38
		v59 = v40
		goto L13
	} else {
		goto L16
	}
L15:
	;
	v57 = v51
	v59 = int32(0)
	goto L13
L16:
	;
	if v42 == int32(0) {
		v57 = v38
		v59 = v40
		goto L13
	} else {
		goto L17
	}
L17:
	;
	if v39 == int32(0) {
		v57 = v38
		v59 = v40
		goto L13
	} else {
		goto L18
	}
L18:
	;
	v48 = int32(1)
	v51 = v38 + v48
	v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 1))))
	if v52 != 0 {
		v37 = v37 + v48
		v38 = v51
		v39 = v39 - v48
		v40 = v52
		goto L14
	} else {
		goto L19
	}
L19:
	;
	goto L15
L20:
	;
	goto L21
L21:
	;
	v76 = l0 + int32(280)
	v78 = int32(0)
	v82 = base.AtomicRmwCmpxchg32(m, v76, v78, v78, int32(2147483647))
	goto L25
L22:
	;
	if v82 != 0 {
		goto L28
	} else {
		goto L29
	}
L24:
	;
	goto L22
L25:
	;
	goto L27
L27:
	;
	goto L24
L28:
	;
	F__ZN9srw_lock_ILb1EE7wr_waitEv(m, v76)
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v89 | int32(64)
	v93 = F_strlen(m, v22)
	mBase = m.M
	v95 = v93 + int32(1)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 8, 4)))
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(24))), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97+int32(36))), 0, 4)))
	v107 = v93&int32(-8) + int32(8)
	v108 = v103 + v107
	if base.Ui32(v100) < base.Ui32(v108) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	return
L32:
	;
	goto L30
L33:
	;
	if v95 != 0 {
		goto L39
	} else {
		goto L40
	}
L34:
	;
	v111 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v96, v95)
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L31
	} else {
		goto L37
	}
L35:
	;
	v119 = v97
	v120 = v108
	v121 = v103
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119+int32(36))), 0, 4))) = v120
	v129 = v119 + v121
	goto L33
L37:
	;
	if v111 == int32(0) {
		v129 = int32(0)
		goto L33
	} else {
		goto L38
	}
L38:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+int32(36))), 0, 4)))
	v119 = v111
	v120 = v117 + v107
	v121 = v117
	goto L36
L39:
	;
	base.MemoryCopy(m, v129, v22, v95)
	goto L41
L40:
	;
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v129
	v135 = F_strlen(m, v129)
	mBase = m.M
	v142 = v135 + int32(1)
	goto L45
L42:
	;
	goto L67
L43:
	;
	if v154 == int32(0) {
		goto L42
	} else {
		goto L49
	}
L44:
	;
	goto L43
L45:
	;
	v144 = int32(0)
	if v142 == v144 {
		v154 = v144
		goto L44
	} else {
		goto L47
	}
L46:
	;
	v154 = v149
	goto L44
L47:
	;
	v148 = v142 - int32(1)
	v149 = v148 + v129
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 1))))
	if v150 != int32(46) {
		v142 = v148
		goto L45
	} else {
		goto L48
	}
L48:
	;
	goto L46
L49:
	;
	v157 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 1))) = uint8(v157)
	v162 = F_strlen(m, v129)
	mBase = m.M
	v169 = v162 + int32(1)
	goto L52
L50:
	;
	if v181 == int32(0) {
		goto L42
	} else {
		goto L56
	}
L51:
	;
	goto L50
L52:
	;
	v171 = int32(0)
	if v169 == v171 {
		v181 = v171
		goto L51
	} else {
		goto L54
	}
L53:
	;
	v181 = v176
	goto L51
L54:
	;
	v175 = v169 - int32(1)
	v176 = v175 + v129
	v177 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 1))))
	if v177 != int32(47) {
		v169 = v175
		goto L52
	} else {
		goto L55
	}
L55:
	;
	goto L53
L56:
	;
	v184 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 1))) = uint8(v184)
	v189 = F_strlen(m, v129)
	mBase = m.M
	v196 = v189 + int32(1)
	goto L59
L57:
	;
	if v208 == int32(0) {
		goto L42
	} else {
		goto L63
	}
L58:
	;
	goto L57
L59:
	;
	v198 = int32(0)
	if v196 == v198 {
		v208 = v198
		goto L58
	} else {
		goto L61
	}
L60:
	;
	v208 = v203
	goto L58
L61:
	;
	v202 = v196 - int32(1)
	v203 = v202 + v129
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 1))))
	if v204 != int32(47) {
		v196 = v202
		goto L59
	} else {
		goto L62
	}
L62:
	;
	goto L60
L63:
	;
	v211 = int32(1)
	v212 = v208 + v211
	v214 = v181 + v211
	v215 = F_strlen(m, v214)
	mBase = m.M
	if v215 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	base.MemoryCopy(m, v212, v214, v215)
	goto L66
L65:
	;
	goto L66
L66:
	;
	v218 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215+v212)), 0, 1))) = uint8(v218)
	goto L42
L67:
	;
	goto L71
L68:
	;
	goto L1
L70:
	;
	goto L68
L71:
	;
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4)))
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
	v234 = int32(1)
	v238 = v233 & int32(2147483647)
	if v238 != v234 {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	if v245 != 0 {
		goto L80
	} else {
		goto L81
	}
L73:
	;
	v241 = v233 - v234
	goto L75
L74:
	;
	v241 = int32(0)
	goto L75
L75:
	;
	if v238 != int32(2147483647) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v245 = v241
	goto L78
L77:
	;
	v245 = int32(0)
	goto L78
L78:
	;
	v247 = base.AtomicRmwCmpxchg32(m, v76, int32(0), v233, v245)
	if v247 != v233 {
		goto L71
	} else {
		goto L79
	}
L79:
	;
	goto L72
L80:
	;
	goto L70
L81:
	;
	v249 = int32(0)
	if base.B2i32(v232 == v249)&base.B2i32(v249 <= v233) != 0 {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	F___wasilibc_futex_wake_wasix(m, v76, v238)
	mBase = m.M
	goto L80
}
func F__Z31extension_based_table_discoveryP9st_my_dirPKcPN10handlerton15discovered_listE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v145 int32
	_ = v145
	var v146, v146__h uint64
	_, _ = v146, v146__h
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v210 int32
	_ = v210
	var v211, v211__h uint64
	_, _ = v211, v211__h
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v259 int64
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v310 int32
	_ = v310
	var v312 int32
	_ = v312
	var v326 int64
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v371 int32
	_ = v371
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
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
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v401 int32
	_ = v401
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v421 int32
	_ = v421
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v433 int32
	_ = v433
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v474 int32
	_ = v474
	var v475, v475__h uint64
	_, _ = v475, v475__h
	var v478 int32
	_ = v478
	var v483 int32
	_ = v483
	var v490 int32
	_ = v490
	var v493 int32
	_ = v493
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int64
	_ = v527
	var v530 int32
	_ = v530
	var v540 int32
	_ = v540
	var v551 int32
	_ = v551
	v4 = int32(0)
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403944, 0, 4)))
	v22 = F_strlen(m, l1)
	mBase = m.M
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v24 == v4 {
		v540 = v23
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = (v540 - v551) >> (uint(int32(3)) % 32)
	return int32(0)
L2:
	;
	v33 = v23
	v34 = v23
	v35 = v23
	v37 = v4
	v39 = v23
	v42 = v4
	goto L3
L3:
	;
	v51 = v37<<(uint(int32(3))%32) + v23
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v55 = int32(35)
	v56 = F___strchrnul(m, v52+int32(1), v55)
	mBase = m.M
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 1))))
	if v58 == v55 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	if v401&int32(1) != 0 {
		goto L89
	} else {
		goto L90
	}
L5:
	;
	v408 = int32(8)
	v413 = v35 + v408
	if base.Ui32(v413) < base.Ui32(v23+v24<<(uint(int32(3))%32)) {
		v33 = v392
		v34 = v393
		v35 = v413
		v37 = v37 + int32(1)
		v39 = v39 + v408
		v42 = v401
		goto L3
	} else {
		goto L88
	}
L6:
	;
	v371 = F_strlen(m, v71)
	mBase = m.M
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 4, 4)))
	v375 = m.T0[v374].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v21, v71, v371, l1, v22, int32(0))
	mBase = m.M
	v376 = m.ExcPending
	if v376 != 0 {
		goto L30
	} else {
		goto L80
	}
L7:
	;
	v356 = v338
	v358 = v336
	v364 = v92
	goto L6
L8:
	;
	v310 = v291
	v312 = v293
	goto L77
L9:
	;
	v291 = v33
	v293 = v34
	goto L8
L10:
	;
	if v62 != 0 {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v62 = v56
	goto L13
L12:
	;
	v62 = int32(0)
	goto L13
L13:
	;
	goto L10
L14:
	;
	v63 = v62
	goto L16
L15:
	;
	v63 = v52
	goto L16
L16:
	;
	v64 = int32(46)
	v65 = F___strchrnul(m, v63, v64)
	mBase = m.M
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 1))))
	if v67 == v64 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if v71 != 0 {
		goto L21
	} else {
		goto L22
	}
L18:
	;
	v71 = v65
	goto L20
L19:
	;
	v71 = int32(0)
	goto L20
L20:
	;
	goto L17
L21:
	;
	if v34 == v35 {
		v356 = v34
		v358 = v33
		v364 = v42
		goto L6
	} else {
		goto L24
	}
L22:
	;
	goto L23
L23:
	;
	if v42&int32(1) != 0 {
		goto L53
	} else {
		goto L54
	}
L24:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v74 = F_strlen(m, v73)
	mBase = m.M
	if v62 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	v92 = int32(0)
	if v42&int32(1) != 0 {
		goto L33
	} else {
		goto L34
	}
L26:
	;
	v75 = v62
	goto L28
L27:
	;
	v75 = v71
	goto L28
L28:
	;
	v76 = v75 - v52
	if base.Ui32(v74) <= base.Ui32(v76) {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
	v81 = m.T0[v80].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v21, v73, v76, v52, v76, int32(0))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	return int32(0)
L31:
	;
	if v81 != 0 {
		goto L25
	} else {
		goto L32
	}
L32:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85+v76)), 0, 1))))
	switch v87 - int32(35) {
	case 0, 11:
		v356 = v34
		v358 = v33
		v364 = v42
		goto L6
	default:
		goto L25
	}
L33:
	;
	v356 = v35
	v358 = v33
	v364 = v92
	goto L6
L34:
	;
	goto L35
L35:
	;
	if v34 == v33 {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v356 = v35
	v358 = v35
	v364 = v92
	goto L6
L37:
	;
	goto L38
L38:
	;
	if base.Ui32(v35) <= base.Ui32(v34) {
		v356 = v34
		v358 = v33
		v364 = v92
		goto L6
	} else {
		goto L39
	}
L39:
	;
	v96 = v34 ^ int32(-1)
	v98 = v34 + int32(8)
	if base.Ui32(v98) < base.Ui32(v51) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v100 = v51
	goto L42
L41:
	;
	v100 = v98
	goto L42
L42:
	;
	v103 = int32(base.Ui32(v96+v100) >> (uint(int32(3)) % 32))
	if v103 == int32(0) {
		goto L9
	} else {
		goto L43
	}
L43:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v34-v33) {
		goto L9
	} else {
		goto L44
	}
L44:
	;
	if base.Ui32(v98) < base.Ui32(v39) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v110 = v39
	goto L47
L46:
	;
	v110 = v98
	goto L47
L47:
	;
	v112 = int32(3)
	v114 = int32(1)
	v116 = int32(1073741822)
	v119 = v103 + v114
	v121 = v119 & v116
	v123 = v121 << (uint(v112) % 32)
	v124 = v34 + v123
	v125 = v123 + v33
	v130 = v34
	v132 = v33
	v133 = (int32(base.Ui32(v96+v110)>>(uint(v112)%32)) + v114) & v116
	goto L48
L48:
	;
	v145 = int32(0)
	base.Simd_p_fx0(m, v130, v132)
	v149 = int32(16)
	v154 = v133 - int32(2)
	if v154 != 0 {
		v130 = v130 + v149
		v132 = v132 + v149
		v133 = v154
		goto L48
	} else {
		goto L50
	}
L49:
	;
	if v119 == v121 {
		v336 = v125
		v338 = v124
		goto L7
	} else {
		goto L51
	}
L50:
	;
	goto L49
L51:
	;
	v291 = v125
	v293 = v124
	goto L8
L52:
	;
	v392 = v269
	v393 = v271 + int32(8)
	v401 = int32(0)
	goto L5
L53:
	;
	v269 = v33
	v271 = v35
	goto L52
L54:
	;
	goto L55
L55:
	;
	if v34 == v33 {
		v269 = v35
		v271 = v35
		goto L52
	} else {
		goto L56
	}
L56:
	;
	if base.Ui32(v35) <= base.Ui32(v34) {
		goto L57
	} else {
		goto L58
	}
L57:
	;
	v269 = v33
	v271 = v34
	goto L52
L58:
	;
	goto L59
L59:
	;
	v161 = v34 ^ int32(-1)
	v163 = v34 + int32(8)
	if base.Ui32(v163) < base.Ui32(v51) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	v243 = v224
	v245 = v226
	goto L74
L61:
	;
	v224 = v33
	v226 = v34
	goto L60
L62:
	;
	v165 = v51
	goto L64
L63:
	;
	v165 = v163
	goto L64
L64:
	;
	v168 = int32(base.Ui32(v161+v165) >> (uint(int32(3)) % 32))
	if v168 == int32(0) {
		goto L61
	} else {
		goto L65
	}
L65:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v34-v33) {
		goto L61
	} else {
		goto L66
	}
L66:
	;
	if base.Ui32(v163) < base.Ui32(v39) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v175 = v39
	goto L69
L68:
	;
	v175 = v163
	goto L69
L69:
	;
	v177 = int32(3)
	v179 = int32(1)
	v181 = int32(1073741822)
	v184 = v168 + v179
	v186 = v184 & v181
	v188 = v186 << (uint(v177) % 32)
	v189 = v34 + v188
	v190 = v188 + v33
	v195 = v34
	v197 = v33
	v200 = (int32(base.Ui32(v161+v175)>>(uint(v177)%32)) + v179) & v181
	goto L70
L70:
	;
	v210 = int32(0)
	base.Simd_p_fx0(m, v195, v197)
	v214 = int32(16)
	v219 = v200 - int32(2)
	if v219 != 0 {
		v195 = v195 + v214
		v197 = v197 + v214
		v200 = v219
		goto L70
	} else {
		goto L72
	}
L71:
	;
	if v184 == v186 {
		v269 = v190
		v271 = v189
		goto L52
	} else {
		goto L73
	}
L72:
	;
	goto L71
L73:
	;
	v224 = v190
	v226 = v189
	goto L60
L74:
	;
	v259 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 8))) = v259
	v261 = int32(8)
	v262 = v243 + v261
	v264 = v245 + v261
	if base.Ui32(v264) < base.Ui32(v35) {
		v243 = v262
		v245 = v264
		goto L74
	} else {
		goto L76
	}
L75:
	;
	v269 = v262
	v271 = v264
	goto L52
L76:
	;
	goto L75
L77:
	;
	v326 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 0, 8))) = v326
	v328 = int32(8)
	v329 = v310 + v328
	v331 = v312 + v328
	if base.Ui32(v331) < base.Ui32(v35) {
		v310 = v329
		v312 = v331
		goto L77
	} else {
		goto L79
	}
L78:
	;
	v336 = v329
	v338 = v331
	goto L7
L79:
	;
	goto L78
L80:
	;
	if v375 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v392 = v358
	v393 = v356
	v401 = v364
	goto L5
L82:
	;
	goto L83
L83:
	;
	v377 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))) = uint8(v377)
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
	v380 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v380)), 4, 4)))
	v382 = m.T0[v381].(func(*base.Module, int32, int32) int32)(m, l2, v379)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L30
	} else {
		goto L84
	}
L84:
	;
	if v382 != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	return int32(1)
L86:
	;
	goto L87
L87:
	;
	v386 = int32(46)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 1))) = uint8(v386)
	v392 = v358
	v393 = v356
	v401 = int32(1)
	goto L5
L88:
	;
	goto L4
L89:
	;
	v540 = v392
	goto L1
L90:
	;
	goto L91
L91:
	;
	if v392 == v393 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v540 = v413
	goto L1
L93:
	;
	goto L94
L94:
	;
	if base.Ui32(v413) <= base.Ui32(v393) {
		goto L95
	} else {
		goto L96
	}
L95:
	;
	v540 = v392
	goto L1
L96:
	;
	goto L97
L97:
	;
	v421 = v37<<(uint(int32(3))%32) + v23
	v422 = v421 - v393
	if base.Ui32(v422) <= base.Ui32(v421) {
		goto L100
	} else {
		goto L101
	}
L98:
	;
	v510 = v490 - int32(8)
	v514 = v493
	goto L112
L99:
	;
	v490 = v393
	v493 = v392
	goto L98
L100:
	;
	v425 = v422
	goto L102
L101:
	;
	v425 = int32(0)
	goto L102
L102:
	;
	v427 = v425 + int32(7)
	if base.Ui32(v427) < base.Ui32(int32(40)) {
		goto L99
	} else {
		goto L103
	}
L103:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v393-v392) {
		goto L99
	} else {
		goto L104
	}
L104:
	;
	v433 = v39 - v393
	if base.Ui32(v433) <= base.Ui32(v39) {
		goto L105
	} else {
		goto L106
	}
L105:
	;
	v436 = v433
	goto L107
L106:
	;
	v436 = int32(0)
	goto L107
L107:
	;
	v439 = int32(3)
	v441 = int32(1)
	v443 = int32(1073741822)
	v448 = int32(base.Ui32(v427)>>(uint(v439)%32)) + v441
	v450 = v448 & v443
	v452 = v450 << (uint(v439) % 32)
	v454 = v392 + v452
	v458 = v392
	v459 = v393
	v461 = (int32(base.Ui32(v436+int32(7))>>(uint(v439)%32)) + v441) & v443
	goto L108
L108:
	;
	v474 = int32(0)
	base.Simd_p_fx0(m, v459, v458)
	v478 = int32(16)
	v483 = v461 - int32(2)
	if v483 != 0 {
		v458 = v458 + v478
		v459 = v459 + v478
		v461 = v483
		goto L108
	} else {
		goto L110
	}
L109:
	;
	if v448 == v450 {
		v540 = v454
		goto L1
	} else {
		goto L111
	}
L110:
	;
	goto L109
L111:
	;
	v490 = v393 + v452
	v493 = v454
	goto L98
L112:
	;
	v525 = int32(8)
	v526 = v510 + v525
	v527 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 8))) = v527
	v530 = v514 + v525
	if base.Ui32(v526) < base.Ui32(v35) {
		v510 = v526
		v514 = v530
		goto L112
	} else {
		goto L114
	}
L113:
	;
	v540 = v530
	goto L1
L114:
	;
	goto L113
}
func F__Z31get_list_array_idx_for_endpointP14partition_infobb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int64
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v42 int64
	_ = v42
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v58 int64
	_ = v58
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	v3 = l2
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))) = uint8(v3)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 220, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 124, 4)))
	v21 = m.T0[v20].(func(*base.Module, int32, int32, int32) int64)(m, v16, l1, v11+int32(15))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	v26 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 10, 1))))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 74, 1))))
	if v27 != int32(1) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v11 + int32(16)
	return v79
L4:
	;
	v42 = v26<<(uint(int64(63))%64) ^ v21
	v44 = int32(0)
	v47 = v14 - int32(1)
	goto L8
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 120, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v25)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	switch v33 - int32(2) {
	case 0, 2:
		goto L4
	default:
		v79 = int32(0)
		goto L3
	}
L7:
	;
	v79 = v75 + v54
	goto L3
L8:
	;
	v54 = int32(base.Ui32(v44+v47) >> (uint(int32(1)) % 32))
	v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+v54<<(uint(int32(4))%32))), 0, 8)))
	if v58 < v42 {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	v75 = base.B2i32(v58 < v42)
	goto L7
L10:
	;
	if base.Ui32(v69) <= base.Ui32(v70) {
		v44 = v69
		v47 = v70
		goto L8
	} else {
		goto L19
	}
L11:
	;
	v69 = v54 + int32(1)
	v70 = v47
	goto L10
L12:
	;
	goto L13
L13:
	;
	if v42 < v58 {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v69 = v44
	v70 = v54 - int32(1)
	goto L10
L15:
	;
	if v54 != 0 {
		goto L14
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 15, 1))))
	v79 = v54 + base.B2i32(v64 != l1)
	goto L3
L18:
	;
	v75 = int32(0)
	goto L7
L19:
	;
	goto L9
}
func F__Z32innobase_parse_hint_from_commentP3THDP12dict_table_tPK11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v178 int32
	_ = v178
	var v183 int32
	_ = v183
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v194 int32
	_ = v194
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
	var v207 int32
	_ = v207
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v239 int32
	_ = v239
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v277 int32
	_ = v277
	var v288 int32
	_ = v288
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v316 int32
	_ = v316
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v342 int32
	_ = v342
	var v344 int64
	_ = v344
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v391 int32
	_ = v391
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v437 int32
	_ = v437
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v447 int32
	_ = v447
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v466 int32
	_ = v466
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v520 int32
	_ = v520
	var v522 int64
	_ = v522
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v543 int32
	_ = v543
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v565 int32
	_ = v565
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v580 int32
	_ = v580
	var v586 int32
	_ = v586
	var v588 int32
	_ = v588
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v609 int32
	_ = v609
	v4 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(320)
	m.G0 = v17
	v19 = int32(50)
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 292, 4)))
	if v20 == v4 {
		v119 = v19
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 644, 4)))
	if v120 != 0 {
		goto L34
	} else {
		goto L35
	}
L2:
	;
	v25 = base.AtomicLoad32_8u(m, int32(27746232), int32(0))
	if v25&int32(1) != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v40 = F_strstr(m, v20, int32(8802148))
	mBase = m.M
	if v40 == int32(0) {
		v119 = v19
		goto L1
	} else {
		goto L9
	}
L4:
	;
	v29 = F___cxa_guard_acquire(m, int32(27746232))
	mBase = m.M
	v30 = m.ExcPending
	if v30 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return
L6:
	;
	if v29 == int32(0) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746228, 0, 4))) = int32(16)
	F___cxa_guard_release(m, int32(27746232))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	goto L3
L9:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746228, 0, 4)))
	v50 = v40 + v44
	goto L11
L10:
	;
	if base.Ui32(v106-int32(1)) < base.Ui32(int32(50)) {
		v119 = v106
		goto L1
	} else {
		goto L28
	}
L11:
	;
	v55 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))))
	v59 = v50 + int32(1)
	v61 = v55 & int32(255)
	if v61 == int32(32) {
		v50 = v59
		goto L11
	} else {
		goto L13
	}
L12:
	;
	v66 = int32(1)
	switch v61 - int32(43) {
	case 0:
		v72 = v66
		goto L16
	default:
		goto L18
	case 2:
		goto L17
	}
L13:
	;
	if base.Ui32(int32(-6)) < base.Ui32(v55-int32(14)) {
		v50 = v59
		goto L11
	} else {
		goto L14
	}
L14:
	;
	goto L12
L15:
	;
	v77 = int32(0)
	v79 = v75 - int32(48)
	if base.Ui32(v79) <= base.Ui32(int32(9)) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v73 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 1))))
	v74 = v59
	v75 = v73
	v76 = v72
	goto L15
L17:
	;
	v72 = int32(0)
	goto L16
L18:
	;
	v74 = v59 - int32(1)
	v75 = v55
	v76 = v66
	goto L15
L19:
	;
	v84 = v74 + int32(1)
	v85 = v79
	v86 = v77
	goto L22
L20:
	;
	v101 = v77
	goto L21
L21:
	;
	if v76 != 0 {
		goto L25
	} else {
		goto L26
	}
L22:
	;
	v89 = int32(10)
	v91 = v86*v89 - v85
	v92 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 1))))
	v96 = v92 - int32(48)
	if base.Ui32(v96) < base.Ui32(v89) {
		v84 = v84 + int32(1)
		v85 = v96
		v86 = v91
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v101 = v91
	goto L21
L24:
	;
	goto L23
L25:
	;
	v106 = int32(0) - v101
	goto L27
L26:
	;
	v106 = v101
	goto L27
L27:
	;
	goto L10
L28:
	;
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1478), int32(8853018), int32(0))
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L5
	} else {
		goto L29
	}
L29:
	;
	v119 = int32(50)
	goto L1
L30:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	if v422 != 0 {
		goto L108
	} else {
		goto L109
	}
L31:
	;
	if v391 == int32(0) {
		goto L30
	} else {
		goto L106
	}
L32:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 92, 4)))
	if v288 == int32(0) {
		v391 = v277
		goto L31
	} else {
		goto L83
	}
L33:
	;
	v264 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 37, 1))))
	if v264&int32(64) != 0 {
		v391 = v248
		goto L31
	} else {
		goto L78
	}
L34:
	;
	v127 = v120
	v129 = int32(100)
	v130 = v17 - int32(-64)
	v131 = v4
	goto L37
L35:
	;
	goto L36
L36:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 37, 1))))
	if v260&int32(64) != 0 {
		goto L30
	} else {
		goto L77
	}
L37:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 260, 4)))
	v139 = v138 + v129
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139-int32(99))), 0, 1))))
	if v142&int32(16) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	goto L33
L39:
	;
	if v249 != 0 {
		goto L73
	} else {
		goto L74
	}
L40:
	;
	v248 = v127
	v249 = v119
	goto L39
L41:
	;
	goto L42
L42:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 4)))
	if v147 == int32(0) {
		v248 = v127
		v249 = v119
		goto L39
	} else {
		goto L43
	}
L43:
	;
	v152 = base.AtomicLoad32_8u(m, int32(27746232), int32(0))
	if v152&int32(1) != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v167 = F_strstr(m, v147, int32(8802148))
	mBase = m.M
	if v167 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L45:
	;
	v156 = F___cxa_guard_acquire(m, int32(27746232))
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L5
	} else {
		goto L46
	}
L46:
	;
	if v156 == int32(0) {
		goto L44
	} else {
		goto L47
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746228, 0, 4))) = int32(16)
	F___cxa_guard_release(m, int32(27746232))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L5
	} else {
		goto L48
	}
L48:
	;
	goto L44
L49:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 644, 4)))
	v248 = v247
	v249 = v246
	goto L39
L50:
	;
	v246 = int32(0)
	goto L49
L51:
	;
	goto L52
L52:
	;
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27746228, 0, 4)))
	v178 = v167 + v172
	goto L54
L53:
	;
	if base.Ui32(v234-int32(1)) < base.Ui32(int32(50)) {
		v246 = v234
		goto L49
	} else {
		goto L71
	}
L54:
	;
	v183 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 0, 1))))
	v187 = v178 + int32(1)
	v189 = v183 & int32(255)
	if v189 == int32(32) {
		v178 = v187
		goto L54
	} else {
		goto L56
	}
L55:
	;
	v194 = int32(1)
	switch v189 - int32(43) {
	case 0:
		v200 = v194
		goto L59
	default:
		goto L61
	case 2:
		goto L60
	}
L56:
	;
	if base.Ui32(int32(-6)) < base.Ui32(v183-int32(14)) {
		v178 = v187
		goto L54
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v205 = int32(0)
	v207 = v203 - int32(48)
	if base.Ui32(v207) <= base.Ui32(int32(9)) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	v201 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 0, 1))))
	v202 = v187
	v203 = v201
	v204 = v200
	goto L58
L60:
	;
	v200 = int32(0)
	goto L59
L61:
	;
	v202 = v187 - int32(1)
	v203 = v183
	v204 = v194
	goto L58
L62:
	;
	v212 = v202 + int32(1)
	v213 = v207
	v214 = v205
	goto L65
L63:
	;
	v229 = v205
	goto L64
L64:
	;
	if v204 != 0 {
		goto L68
	} else {
		goto L69
	}
L65:
	;
	v217 = int32(10)
	v219 = v214*v217 - v213
	v220 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 0, 1))))
	v224 = v220 - int32(48)
	if base.Ui32(v224) < base.Ui32(v217) {
		v212 = v212 + int32(1)
		v213 = v224
		v214 = v219
		goto L65
	} else {
		goto L67
	}
L66:
	;
	v229 = v219
	goto L64
L67:
	;
	goto L66
L68:
	;
	v234 = int32(0) - v229
	goto L70
L69:
	;
	v234 = v229
	goto L70
L70:
	;
	goto L53
L71:
	;
	v239 = int32(0)
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1478), int32(8853018), v239)
	mBase = m.M
	v245 = m.ExcPending
	if v245 != 0 {
		goto L5
	} else {
		goto L72
	}
L72:
	;
	v246 = v239
	goto L49
L73:
	;
	v251 = v249
	goto L75
L74:
	;
	v251 = v119
	goto L75
L75:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4))) = v251
	v258 = v131 + int32(1)
	if base.Ui32(v258) < base.Ui32(v248) {
		v127 = v248
		v129 = v129 + int32(120)
		v130 = v130 + int32(4)
		v131 = v258
		goto L37
	} else {
		goto L76
	}
L76:
	;
	goto L38
L77:
	;
	v277 = int32(0)
	goto L32
L78:
	;
	if v248 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v277 = int32(0)
	goto L32
L80:
	;
	goto L81
L81:
	;
	if v248 == int32(0) {
		v277 = v248
		goto L32
	} else {
		goto L82
	}
L82:
	;
	base.MemoryFill(m, v17, int32(0), v248)
	v277 = v248
	goto L32
L83:
	;
	v299 = v288
	goto L84
L84:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 24, 4)))
	if v305&int32(16320) == int32(64) {
		goto L87
	} else {
		goto L88
	}
L85:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 644, 4)))
	v391 = v387
	goto L31
L86:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 60, 4)))
	if v386 != 0 {
		v299 = v386
		goto L84
	} else {
		goto L105
	}
L87:
	;
	F__Z30dict_index_set_merge_thresholdRK3THDP12dict_index_tm(m, l0, v299, v119)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L5
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 12, 4)))
	if v312 != 0 {
		goto L91
	} else {
		goto L92
	}
L90:
	;
	goto L86
L91:
	;
	v313 = F_strlen(m, v312)
	mBase = m.M
	v315 = v313
	goto L93
L92:
	;
	v315 = int32(0)
	goto L93
L93:
	;
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 644, 4)))
	if v316 == int32(0) {
		goto L86
	} else {
		goto L94
	}
L94:
	;
	v327 = int32(0)
	v328 = int32(56)
	v329 = v17 - int32(-64)
	v330 = v316
	goto L95
L95:
	;
	v337 = v327 + v17
	v338 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))))
	if v338 == int32(0) {
		goto L98
	} else {
		goto L99
	}
L96:
	;
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 4)))
	F__Z30dict_index_set_merge_thresholdRK3THDP12dict_index_tm(m, l0, v299, v367)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L5
	} else {
		goto L104
	}
L97:
	;
	goto L96
L98:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 260, 4)))
	v344 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342+v328)), 0, 8)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 4, 4)))
	v353 = m.T0[v352].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v344), base.I32_wrap_i64(int64(base.Ui64(v344)>>(uint(int64(32))%64))), v312, v315, int32(0))
	mBase = m.M
	v354 = m.ExcPending
	if v354 != 0 {
		goto L5
	} else {
		goto L101
	}
L99:
	;
	v358 = v330
	goto L100
L100:
	;
	v365 = v327 + int32(1)
	if base.Ui32(v365) < base.Ui32(v358) {
		v327 = v365
		v328 = v328 + int32(120)
		v329 = v329 + int32(4)
		v330 = v358
		goto L95
	} else {
		goto L103
	}
L101:
	;
	if v353 == int32(0) {
		goto L97
	} else {
		goto L102
	}
L102:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 644, 4)))
	v358 = v357
	goto L100
L103:
	;
	goto L86
L104:
	;
	v370 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 0, 1))) = uint8(v370)
	goto L86
L105:
	;
	goto L85
L106:
	;
	if v391 == int32(0) {
		goto L30
	} else {
		goto L107
	}
L107:
	;
	base.MemoryFill(m, v17, int32(0), v391)
	goto L30
L108:
	;
	v426 = v422
	goto L111
L109:
	;
	goto L110
L110:
	;
	m.G0 = v17 + int32(320)
	return
L111:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 24, 4)))
	if v437&int32(16320) == int32(64) {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	goto L110
L113:
	;
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 60, 4)))
	if v609 != 0 {
		v426 = v609
		goto L111
	} else {
		goto L163
	}
L114:
	;
	v443 = v426 + int32(160)
	v444 = m.G1
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444+int32(4))), 0, 4)))
	goto L118
L115:
	;
	goto L116
L116:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 12, 4)))
	if v490 != 0 {
		goto L133
	} else {
		goto L134
	}
L117:
	;
	v477 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v426, int32(292), 4))), uint32(v477))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v426, int32(284), 4))), uint32(v477))
	v483 = int32(3)
	v485 = base.AtomicRmwSub32(m, v426, int32(160), v483)
	if v485 == v483 {
		goto L113
	} else {
		goto L131
	}
L118:
	;
	v449 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v426, int32(292), 4)))))
	if v447 != v449 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v451 = int32(0)
	v454 = base.AtomicRmwCmpxchg32(m, v443, v451, v451, int32(3))
	if v454 != 0 {
		goto L122
	} else {
		goto L123
	}
L120:
	;
	goto L121
L121:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 24, 4))) = v437&int32(-16320) | v119
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 288, 4)))
	if v475 != 0 {
		goto L113
	} else {
		goto L130
	}
L122:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v443)
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L5
	} else {
		goto L125
	}
L123:
	;
	goto L124
L124:
	;
	v459 = base.AtomicRmwOr32(m, v426, int32(284), int32(-2147483648))
	if v459 != 0 {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	goto L124
L126:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v443, v459)
	mBase = m.M
	v461 = m.ExcPending
	if v461 != 0 {
		goto L5
	} else {
		goto L129
	}
L127:
	;
	goto L128
L128:
	;
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v426, int32(292), 4))), uint32(v447))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 288, 4))) = int32(0)
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 24, 4))) = v466&int32(-64) | v119
	goto L117
L129:
	;
	goto L128
L130:
	;
	goto L117
L131:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v443)
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L5
	} else {
		goto L132
	}
L132:
	;
	goto L113
L133:
	;
	v491 = F_strlen(m, v490)
	mBase = m.M
	v493 = v491
	goto L135
L134:
	;
	v493 = int32(0)
	goto L135
L135:
	;
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 644, 4)))
	if v494 == int32(0) {
		goto L113
	} else {
		goto L136
	}
L136:
	;
	v505 = int32(0)
	v506 = int32(56)
	v507 = v17 - int32(-64)
	v508 = v494
	goto L137
L137:
	;
	v515 = v505 + v17
	v516 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 1))))
	if v516 == int32(0) {
		goto L140
	} else {
		goto L141
	}
L138:
	;
	v546 = v426 + int32(160)
	v547 = m.G1
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v547+int32(4))), 0, 4)))
	goto L147
L139:
	;
	goto L138
L140:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 260, 4)))
	v522 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520+v506)), 0, 8)))
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529)), 4, 4)))
	v531 = m.T0[v530].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v522), base.I32_wrap_i64(int64(base.Ui64(v522)>>(uint(int64(32))%64))), v490, v493, int32(0))
	mBase = m.M
	v532 = m.ExcPending
	if v532 != 0 {
		goto L5
	} else {
		goto L143
	}
L141:
	;
	v536 = v508
	goto L142
L142:
	;
	v543 = v505 + int32(1)
	if base.Ui32(v543) < base.Ui32(v536) {
		v505 = v543
		v506 = v506 + int32(120)
		v507 = v507 + int32(4)
		v508 = v536
		goto L137
	} else {
		goto L145
	}
L143:
	;
	if v531 == int32(0) {
		goto L139
	} else {
		goto L144
	}
L144:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 644, 4)))
	v536 = v535
	goto L142
L145:
	;
	goto L113
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 288, 4))) = v570
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 24, 4)))
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 24, 4))) = v572&int32(-64) | v575&int32(63)
	if v570 != 0 {
		goto L159
	} else {
		goto L160
	}
L147:
	;
	v552 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v426, int32(292), 4)))))
	if v550 == v552 {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 288, 4)))
	v570 = v554
	goto L146
L149:
	;
	goto L150
L150:
	;
	v555 = int32(0)
	v558 = base.AtomicRmwCmpxchg32(m, v546, v555, v555, int32(3))
	if v558 != 0 {
		goto L151
	} else {
		goto L152
	}
L151:
	;
	F__ZN14srw_mutex_implILb1EE13wait_and_lockEv(m, v546)
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L5
	} else {
		goto L154
	}
L152:
	;
	goto L153
L153:
	;
	v563 = base.AtomicRmwOr32(m, v426, int32(284), int32(-2147483648))
	if v563 != 0 {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	goto L153
L155:
	;
	F__ZN14ssux_lock_implILb1EE7wr_waitEj(m, v546, v563)
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L5
	} else {
		goto L158
	}
L156:
	;
	goto L157
L157:
	;
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v426, int32(292), 4))), uint32(v550))
	v570 = int32(0)
	goto L146
L158:
	;
	goto L157
L159:
	;
	v593 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 0, 1))) = uint8(v593)
	goto L113
L160:
	;
	v580 = int32(0)
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v426, int32(292), 4))), uint32(v580))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v426, int32(284), 4))), uint32(v580))
	v586 = int32(3)
	v588 = base.AtomicRmwSub32(m, v426, int32(160), v586)
	if v588 == v586 {
		goto L159
	} else {
		goto L161
	}
L161:
	;
	F__ZN14srw_mutex_implILb1EE4wakeEv(m, v546)
	mBase = m.M
	v592 = m.ExcPending
	if v592 != 0 {
		goto L5
	} else {
		goto L162
	}
L162:
	;
	goto L159
L163:
	;
	goto L112
}
func F__Z32lock_sec_rec_read_check_and_lockmPK11buf_block_tPKhP12dict_index_tPKt9lock_modejP9que_thr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v46 int32
	_ = v46
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v98 int64
	_ = v98
	var v99 int64
	_ = v99
	var v101 int64
	_ = v101
	var v103 int64
	_ = v103
	var v106 int64
	_ = v106
	var v108 int64
	_ = v108
	var v110 int64
	_ = v110
	var v112 int64
	_ = v112
	var v133 int64
	_ = v133
	var v134 int64
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v145 int64
	_ = v145
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int64
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v209 int32
	_ = v209
	v9 = int32(0)
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27619056, 0, 1))))
	if v18 != 0 {
		v209 = v9
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v209
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 37, 1))))
	if v20&int32(64) != 0 {
		v209 = v9
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v23 = int32(40)
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6+v23)), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v23)), 0, 4)))
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(1300))), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28+int32(1304))), 0, 4)))
	if v31 != v34 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v46 = v31
	goto L7
L5:
	;
	goto L6
L6:
	;
	v85 = int32(0)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if l1&(v87-int32(1))&int32(65531) == int32(112) {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if v54 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L6
L9:
	;
	v67 = v46 + int32(4)
	if v67 != v34 {
		v46 = v67
		goto L7
	} else {
		goto L13
	}
L10:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 40, 4)))
	if v19 != v57 {
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 56, 4)))
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4+int32(16872560)+v59&int32(7)*int32(5))), 0, 1))))
	if v65 != 0 {
		v209 = v9
		goto L1
	} else {
		goto L12
	}
L12:
	;
	goto L9
L13:
	;
	goto L8
L14:
	;
	v168 = int32(0)
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(168))), 0, 4)))
	v177 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+int32(42))), 0, 1))))
	if v168 <= v177 {
		goto L33
	} else {
		goto L34
	}
L15:
	;
	v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((int32(0)-v87)&l1)), 56, 8)))
	v99 = int64(56)
	v101 = int64(65280)
	v103 = int64(40)
	v106 = int64(16711680)
	v108 = int64(24)
	v110 = int64(4278190080)
	v112 = int64(8)
	v133 = v98<<(uint(v99)%64) | v98&v101<<(uint(v103)%64) | (v98&v106<<(uint(v108)%64) | v98&v110<<(uint(v112)%64)) | (int64(base.Ui64(v98)>>(uint(v112)%64))&v110 | int64(base.Ui64(v98)>>(uint(v108)%64))&v106 | (int64(base.Ui64(v98)>>(uint(v103)%64))&v101 | int64(base.Ui64(v98)>>(uint(v99)%64))))
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 8)))
	if base.Ui64(v133) <= base.Ui64(v134) {
		v153 = v85
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if v153 != v28 {
		goto L28
	} else {
		goto L29
	}
L17:
	;
	v136 = F__ZN9trx_sys_t22find_same_or_older_lowEP5trx_ty(m, v28, v133)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return int32(0)
L19:
	;
	if v136 == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 8))) = v133
	v153 = v85
	goto L16
L21:
	;
	goto L22
L22:
	;
	v145 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(18637568), int32(0), 8)))))
	if base.Ui64(v145-int64(1)) < base.Ui64(v133) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	F__Z27lock_report_trx_id_insanityyPKhP12dict_index_tPKty(m, v133, l1, l2, l3, v145)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L18
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	v151 = F__Z22row_vers_impl_x_lockedP5trx_tPKhP12dict_index_tPKt(m, v28, l1, l2, l3)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L18
	} else {
		goto L27
	}
L26:
	;
	v153 = v85
	goto L16
L27:
	;
	v153 = v151
	goto L16
L28:
	;
	v156 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v158 = F__ZL37lock_rec_convert_impl_to_expl_for_trxP5trx_tRK11buf_block_tPKhP12dict_index_t(m, v153, v156, v157, l1, l2)
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L18
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v162 = base.AtomicRmwSub32(m, v153, int32(64), int32(1))
	if l5 == int32(1024) {
		v209 = v9
		goto L1
	} else {
		goto L32
	}
L31:
	;
	goto L14
L32:
	;
	goto L14
L33:
	;
	v180 = int32(-5)
	goto L35
L34:
	;
	v180 = int32(-4)
	goto L35
L35:
	;
	v182 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v180)), 0, 2))))
	v183 = int32(8)
	v192 = F__ZL13lock_rec_lockbjPK11buf_block_tmP12dict_index_tP9que_thr_t(m, v168, l4|l5, l0, int32(base.Ui32((v182<<(uint(v183)%32)|int32(base.Ui32(v182)>>(uint(v183)%32)))&int32(65528))>>(uint(int32(3))%32)), l2, l6)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L18
	} else {
		goto L36
	}
L36:
	;
	v209 = v192
	goto L1
}
func F__Z32push_new_name_resolution_contextP3THDP10TABLE_LISTS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v17 int32
	_ = v17
	var v22 int64
	_ = v22
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v25 int32
	_ = v25
	var v37 int32
	_ = v37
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
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	v5 = m.G0
	goto L1
L1:
	;
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v8 = F_alloc_root(m, v6, int32(44))
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	if v8 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v5
	F__ZSt9terminatev(m)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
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
	return int32(1)
L8:
	;
	goto L9
L9:
	;
	v22 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = v22
	v24, v24__h = 0x0, 0x0
	v25 = int32(0)
	base.Simd_p_v128_store(m, v8, v25, v24, v24__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 36, 8))) = v22
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 32, 1))) = uint8(v25)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 28, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = int32(4229)
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 481, 1))))
	if v37&int32(4) != 0 {
		v75 = l1
		goto L11
	} else {
		goto L12
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v75
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 481, 1))))
	if v81&int32(4) != 0 {
		v121 = l2
		goto L30
	} else {
		goto L31
	}
L11:
	;
	goto L10
L12:
	;
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 1))))
	if v40&int32(1) != 0 {
		v75 = l1
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 1))))
	if v43&int32(1) != 0 {
		v75 = l1
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 600, 4)))
	if v46 == int32(0) {
		v75 = l1
		goto L11
	} else {
		goto L15
	}
L15:
	;
	v50 = v46
	goto L16
L16:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	v54 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 568, 1))))
	if v54&int32(2) != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v75 = v62
	goto L11
L18:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 481, 1))))
	if v65&int32(4) != 0 {
		v75 = v62
		goto L11
	} else {
		goto L25
	}
L19:
	;
	v62 = v53
	goto L18
L20:
	;
	goto L21
L21:
	;
	v58 = v53
	v59 = v52
	goto L22
L22:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 4)))
	if v61 != 0 {
		v58 = v61
		v59 = v60
		goto L22
	} else {
		goto L24
	}
L23:
	;
	v62 = v58
	goto L18
L24:
	;
	goto L23
L25:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 124, 1))))
	if v68&int32(1) != 0 {
		v75 = v62
		goto L11
	} else {
		goto L26
	}
L26:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 136, 1))))
	if v71&int32(1) != 0 {
		v75 = v62
		goto L11
	} else {
		goto L27
	}
L27:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 600, 4)))
	if v74 != 0 {
		v50 = v74
		goto L16
	} else {
		goto L28
	}
L28:
	;
	goto L17
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v121
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4))) = v126
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 3064, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 3060, 4)))
	if v129 != v130-int32(1) {
		goto L48
	} else {
		goto L49
	}
L30:
	;
	goto L29
L31:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 124, 1))))
	if v84&int32(1) != 0 {
		v121 = l2
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 1))))
	if v87&int32(1) != 0 {
		v121 = l2
		goto L30
	} else {
		goto L33
	}
L33:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 600, 4)))
	if v90 == int32(0) {
		v121 = l2
		goto L30
	} else {
		goto L34
	}
L34:
	;
	v94 = v90
	goto L35
L35:
	;
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 4, 4)))
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 568, 1))))
	if v98&int32(2) == int32(0) {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	v121 = v108
	goto L30
L37:
	;
	v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 481, 1))))
	if v111&int32(4) != 0 {
		v121 = v108
		goto L30
	} else {
		goto L44
	}
L38:
	;
	v108 = v97
	goto L37
L39:
	;
	goto L40
L40:
	;
	v104 = v97
	v105 = v96
	goto L41
L41:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 4, 4)))
	if v107 != 0 {
		v104 = v107
		v105 = v106
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v108 = v104
	goto L37
L43:
	;
	goto L42
L44:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 124, 1))))
	if v114&int32(1) != 0 {
		v121 = v108
		goto L30
	} else {
		goto L45
	}
L45:
	;
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 136, 1))))
	if v117&int32(1) != 0 {
		v121 = v108
		goto L30
	} else {
		goto L46
	}
L46:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 600, 4)))
	if v120 != 0 {
		v94 = v120
		goto L35
	} else {
		goto L47
	}
L47:
	;
	goto L36
L48:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125+v130<<(uint(int32(2))%32)+int32(2796))), 0, 4)))
	v140 = v139
	goto L50
L49:
	;
	v140 = int32(0)
	goto L50
L50:
	;
	if v140 != 0 {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v144 = v140 + int32(44)
	goto L53
L52:
	;
	v144 = int32(0)
	goto L53
L53:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = v144
	v146 = F__ZN3LEX12push_contextEP23Name_resolution_context(m, v125, v8)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L5
	} else {
		goto L54
	}
L54:
	;
	return v146
}
func F__Z32setup_degenerate_jtbm_semi_joinsP4JOINP4ListI10TABLE_LISTERS1_I4ItemE(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v14 int32
	_ = v14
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v12 = v9
	v14 = v8
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 96, 4)))
	if v18 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 600, 4)))
	if v35 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L7:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 136, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 144, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 784, 4)))
	if v24 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
	if v25 != 0 {
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v26 = F__Z33execute_degenerate_jtbm_semi_joinP3THDP10TABLE_LISTP17Item_in_subselectR4ListI4ItemE(m, v10, v12, v18, l2)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	goto L10
L12:
	;
	return int32(0)
L13:
	;
	if v26 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(1)
L15:
	;
	goto L16
L16:
	;
	v32 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 952, 1))) = uint8(v32)
	goto L6
L17:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4)))
	if v45 != 0 {
		v12 = v45
		v14 = v44
		goto L4
	} else {
		goto L21
	}
L18:
	;
	v38 = F__Z32setup_degenerate_jtbm_semi_joinsP4JOINP4ListI10TABLE_LISTERS1_I4ItemE(m, l0, v35, l2)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L12
	} else {
		goto L19
	}
L19:
	;
	if v38 == int32(0) {
		goto L17
	} else {
		goto L20
	}
L20:
	;
	return int32(1)
L21:
	;
	goto L5
}
func F__Z34read_record_func_for_rr_and_unpackP11READ_RECORD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v5
L2:
	;
	return int32(0)
L3:
	;
	if v5 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v9 == v10 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v13 = v9
	goto L6
L6:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+int32(68))), 0, 4)))
	m.T0[v17].(func(*base.Module, int32))(m, v13)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L2
	} else {
		goto L8
	}
L7:
	;
	goto L1
L8:
	;
	v21 = v13 + int32(76)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	if v21 != v22 {
		v13 = v21
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
}
func F__Z34substitute_indexed_vcols_for_tableP5TABLEP4ItemP8st_orderP13st_select_lex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	v8 = m.G0
	v10 = v8 + int32(-64)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = int32(18584248)
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v16
	v19 = v8 + int32(-36)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 4))) = v19
	v22 = F__ZL31collect_indexed_vcols_for_tableP5TABLEP4ListI5FieldE(m, l0, v19)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		if v22 != 0 {
			v87 = int32(1)
			m.G0 = v10 - int32(-64)
			return v87
		} else {
			v26 = int32(0)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 36, 4)))
			if v27 == v26 {
				v87 = v26
				m.G0 = v10 - int32(-64)
				return v87
			} else {
				if l1 == int32(0) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = int32(0)
					if l2 != 0 {
						v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 144, 4)))
						F__ZL20subst_vcols_in_orderP18Vcol_subst_contextP8st_orderP4JOINb(m, v8+int32(-40), l2, v78, int32(0))
						mBase = m.M
						v81 = m.ExcPending
						if v81 != 0 {
							return int32(0)
						} else {
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16248, 4)))
							v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4)))
							v87 = base.B2i32(v84 == int32(5))
							m.G0 = v10 - int32(-64)
							return v87
						}
					} else {
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16248, 4)))
						v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4)))
						v87 = base.B2i32(v84 == int32(5))
						m.G0 = v10 - int32(-64)
						return v87
					}
				} else {
					v32 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = v32
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 60, 4))) = int32(1)
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4))) = v32
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4))) = int32(9863)
					v41 = int64(4294967956)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 8))) = v41
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 424, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v41
					v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v47
					v57 = m.T0[v44].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, v36, v8+int32(-48), v8+int32(-4), v8+int32(-56), v8+int32(-40))
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return int32(0)
					} else {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4)))
						if v59 == int32(0) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = int32(0)
							if l2 != 0 {
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 144, 4)))
								F__ZL20subst_vcols_in_orderP18Vcol_subst_contextP8st_orderP4JOINb(m, v8+int32(-40), l2, v78, int32(0))
								mBase = m.M
								v81 = m.ExcPending
								if v81 != 0 {
									return int32(0)
								} else {
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16248, 4)))
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4)))
									v87 = base.B2i32(v84 == int32(5))
									m.G0 = v10 - int32(-64)
									return v87
								}
							} else {
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16248, 4)))
								v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4)))
								v87 = base.B2i32(v84 == int32(5))
								m.G0 = v10 - int32(-64)
								return v87
							}
						} else {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4)))
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 10300, 4)))
							if v63 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = int32(0)
								if l2 != 0 {
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 144, 4)))
									F__ZL20subst_vcols_in_orderP18Vcol_subst_contextP8st_orderP4JOINb(m, v8+int32(-40), l2, v78, int32(0))
									mBase = m.M
									v81 = m.ExcPending
									if v81 != 0 {
										return int32(0)
									} else {
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16248, 4)))
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4)))
										v87 = base.B2i32(v84 == int32(5))
										m.G0 = v10 - int32(-64)
										return v87
									}
								} else {
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16248, 4)))
									v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4)))
									v87 = base.B2i32(v84 == int32(5))
									m.G0 = v10 - int32(-64)
									return v87
								}
							} else {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 36, 4)))
								if v66 != 0 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = int32(0)
									if l2 != 0 {
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 144, 4)))
										F__ZL20subst_vcols_in_orderP18Vcol_subst_contextP8st_orderP4JOINb(m, v8+int32(-40), l2, v78, int32(0))
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
											return int32(0)
										} else {
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16248, 4)))
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4)))
											v87 = base.B2i32(v84 == int32(5))
											m.G0 = v10 - int32(-64)
											return v87
										}
									} else {
										v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16248, 4)))
										v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4)))
										v87 = base.B2i32(v84 == int32(5))
										m.G0 = v10 - int32(-64)
										return v87
									}
								} else {
									F__Z15trace_conditionP3THDPKcS2_P4ItemS2_(m, v62, int32(8775650), int32(8546127), l1, int32(0))
									mBase = m.M
									v71 = m.ExcPending
									if v71 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 4))) = int32(0)
										if l2 != 0 {
											v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 144, 4)))
											F__ZL20subst_vcols_in_orderP18Vcol_subst_contextP8st_orderP4JOINb(m, v8+int32(-40), l2, v78, int32(0))
											mBase = m.M
											v81 = m.ExcPending
											if v81 != 0 {
												return int32(0)
											} else {
												v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
												v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16248, 4)))
												v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4)))
												v87 = base.B2i32(v84 == int32(5))
												m.G0 = v10 - int32(-64)
												return v87
											}
										} else {
											v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 16248, 4)))
											v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 556, 4)))
											v87 = base.B2i32(v84 == int32(5))
											m.G0 = v10 - int32(-64)
											return v87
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
func F__Z35os_aio_wait_until_no_pending_writesb(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v68 int32
	_ = v68
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616684, 0, 4)))
	goto L2
L1:
	;
	goto L25
L2:
	;
	if l0 == int32(0) {
		v21 = v10
		v22 = v2
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L1
L4:
	;
	m.ExcPending = 0
	m.G0 = v7
	F__ZSt9terminatev(m)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L23
	} else {
		goto L24
	}
L5:
	;
	v23 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 1))) = uint8(v23)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v21
	F__ZNSt3__25mutex4lockEv(m, v21)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L9
	}
L6:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 100, 4)))
	if v13 == int32(0) {
		v21 = v10
		v22 = v2
		goto L5
	} else {
		goto L7
	}
L7:
	;
	F_tpool_wait_begin(m)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616684, 0, 4)))
	v21 = v19
	v22 = int32(1)
	goto L5
L9:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v28 + int32(1)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 100, 4)))
	if v32 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	if v22 == int32(0) {
		goto L1
	} else {
		goto L21
	}
L11:
	;
	F__ZNSt3__25mutex6unlockEv(m, v56)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L4
	} else {
		goto L20
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v28
	v56 = v21
	goto L11
L13:
	;
	goto L14
L14:
	;
	goto L15
L15:
	;
	F__ZNSt3__218condition_variable4waitERNS_11unique_lockINS_5mutexEEE(m, v21+int32(24), v7+int32(8))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L17
	}
L16:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	v48 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v47 - v48
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 1))))
	if v51 != v48 {
		goto L10
	} else {
		goto L19
	}
L17:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 100, 4)))
	if v46 != 0 {
		goto L15
	} else {
		goto L18
	}
L18:
	;
	goto L16
L19:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
	v56 = v54
	goto L11
L20:
	;
	goto L10
L21:
	;
	F_tpool_wait_end(m)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L4
	} else {
		goto L22
	}
L22:
	;
	goto L3
L23:
	;
	return
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L25:
	;
	v79 = int32(27586712)
	v80 = F___pthread_mutex_lock(m, v79)
	mBase = m.M
	goto L28
L26:
	;
	m.G0 = v7 + int32(16)
	return
L28:
	;
	v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27586788, 0, 1))))
	if v87 == int32(1) {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v93 = F___pthread_mutex_unlock(m, int32(27586712))
	mBase = m.M
	goto L26
L30:
	;
	v91 = F___pthread_cond_timedwait(m, int32(27586740), v79, int32(0))
	mBase = m.M
	goto L33
L31:
	;
	goto L32
L32:
	;
	goto L29
L33:
	;
	goto L28
}
func F__Z36btr_search_drop_page_hash_when_freedP5mtr_t9page_id_t(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v28 int32
	_ = v28
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(512)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v15 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, l1, int32(2), v3, int32(12), l0, v3)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return
	} else {
		if v15 != 0 {
			F__ZL31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_tPj(m, v15, int32(0), v8)
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				F__ZN5mtr_t21rollback_to_savepointEmm(m, l0, v10, v20)
				mBase = m.M
				v22 = m.ExcPending
				if v22 != 0 {
					m.ExcPending = 0
					m.G0 = v8
					F__ZSt9terminatev(m)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					m.G0 = v8 + int32(512)
					return
				}
			}
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			F__ZN5mtr_t21rollback_to_savepointEmm(m, l0, v10, v20)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				m.ExcPending = 0
				m.G0 = v8
				F__ZSt9terminatev(m)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				m.G0 = v8 + int32(512)
				return
			}
		}
	}
}
func F__Z36calculate_cond_selectivity_for_tableP3THDP5TABLEPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int64
	_ = v40
	var v45 float64
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v59 int64
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int64
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int64
	_ = v145
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v162 int64
	_ = v162
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v203 int64
	_ = v203
	var v213 int32
	_ = v213
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v264 int32
	_ = v264
	var v290 int32
	_ = v290
	var v291 int64
	_ = v291
	var v293 float64
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v306 int32
	_ = v306
	var v310 int32
	_ = v310
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v354 int64
	_ = v354
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v371 int64
	_ = v371
	var v375 int32
	_ = v375
	var v382 int32
	_ = v382
	var v385 float64
	_ = v385
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v392 int64
	_ = v392
	var v393 float64
	_ = v393
	var v395 float64
	_ = v395
	var v396 float64
	_ = v396
	var v398 float64
	_ = v398
	var v403 int32
	_ = v403
	var v406 float64
	_ = v406
	var v407 int32
	_ = v407
	var v412 int32
	_ = v412
	var v423 int32
	_ = v423
	var v424 int32
	_ = v424
	var v454 int32
	_ = v454
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v465 int64
	_ = v465
	var v466 int64
	_ = v466
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v481 int32
	_ = v481
	var v482 int64
	_ = v482
	var v489 int32
	_ = v489
	var v491 int32
	_ = v491
	var v499 int32
	_ = v499
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v537 int32
	_ = v537
	var v538 int64
	_ = v538
	var v552 float64
	_ = v552
	var v555 int32
	_ = v555
	var v579 float64
	_ = v579
	var v582 int32
	_ = v582
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v594 int32
	_ = v594
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int64
	_ = v606
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v614 int64
	_ = v614
	var v616 float64
	_ = v616
	var v617 float64
	_ = v617
	var v622 int32
	_ = v622
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v630 int32
	_ = v630
	var v634 int32
	_ = v634
	var v638 int32
	_ = v638
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v641 int64
	_ = v641
	var v646 int32
	_ = v646
	var v647 int32
	_ = v647
	var v651 int32
	_ = v651
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v662 int32
	_ = v662
	var v669 int32
	_ = v669
	var v673 int32
	_ = v673
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v686 int32
	_ = v686
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v698 int64
	_ = v698
	var v702 int32
	_ = v702
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v711 int32
	_ = v711
	var v715 int32
	_ = v715
	var v718 int32
	_ = v718
	var v722 int32
	_ = v722
	var v725 int32
	_ = v725
	var v728 int64
	_ = v728
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v738, v738__h uint64
	_, _ = v738, v738__h
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v752 int32
	_ = v752
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v764 int32
	_ = v764
	var v766 int32
	_ = v766
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v783 int32
	_ = v783
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v798 int32
	_ = v798
	var v823 int32
	_ = v823
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v833 int32
	_ = v833
	var v837 int32
	_ = v837
	var v845 int32
	_ = v845
	var v847 int32
	_ = v847
	var v851 int32
	_ = v851
	var v878 int64
	_ = v878
	var v882 int32
	_ = v882
	var v883 int32
	_ = v883
	var v885 int64
	_ = v885
	var v889 int32
	_ = v889
	var v890 int32
	_ = v890
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v895 int64
	_ = v895
	var v899 int32
	_ = v899
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v912 int32
	_ = v912
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v927 int32
	_ = v927
	var v957 int32
	_ = v957
	var v962 int32
	_ = v962
	var v963 int32
	_ = v963
	var v969 int32
	_ = v969
	var v974 int32
	_ = v974
	var v1000 int32
	_ = v1000
	var v1002 int64
	_ = v1002
	var v1006 int32
	_ = v1006
	var v1008 int64
	_ = v1008
	var v1012 float64
	_ = v1012
	var v1018 int64
	_ = v1018
	var v1022 float64
	_ = v1022
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1032 int32
	_ = v1032
	var v1035 int32
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1039 int32
	_ = v1039
	var v1040 int32
	_ = v1040
	var v1042 int64
	_ = v1042
	var v1050 int32
	_ = v1050
	var v1052 int32
	_ = v1052
	var v1055 int32
	_ = v1055
	var v1058 int32
	_ = v1058
	var v1061 int32
	_ = v1061
	var v1062 int32
	_ = v1062
	var v1066 int32
	_ = v1066
	var v1067 int32
	_ = v1067
	var v1072 int32
	_ = v1072
	var v1078 int32
	_ = v1078
	var v1079 int32
	_ = v1079
	var v1083 int32
	_ = v1083
	var v1085 int32
	_ = v1085
	var v1089 int32
	_ = v1089
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1116 int64
	_ = v1116
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1124 int32
	_ = v1124
	var v1125 int32
	_ = v1125
	var v1126 int32
	_ = v1126
	var v1127 int32
	_ = v1127
	var v1130 int32
	_ = v1130
	var v1131 int32
	_ = v1131
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1134 int32
	_ = v1134
	var v1135 int32
	_ = v1135
	var v1138 int32
	_ = v1138
	var v1143 int32
	_ = v1143
	var v1144 int32
	_ = v1144
	var v1145 int32
	_ = v1145
	var v1146 int32
	_ = v1146
	var v1147 int32
	_ = v1147
	var v1152 int32
	_ = v1152
	var v1153 int32
	_ = v1153
	var v1156 int32
	_ = v1156
	var v1157 int32
	_ = v1157
	var v1158 int32
	_ = v1158
	var v1159 int32
	_ = v1159
	var v1160 int32
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1168 int32
	_ = v1168
	var v1173 int32
	_ = v1173
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1188 int32
	_ = v1188
	var v1191 int32
	_ = v1191
	var v1193 int32
	_ = v1193
	var v1194 int32
	_ = v1194
	var v1204 int32
	_ = v1204
	var v1210 int32
	_ = v1210
	var v1234 int32
	_ = v1234
	var v1235 int32
	_ = v1235
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1241 int32
	_ = v1241
	var v1242 int32
	_ = v1242
	var v1243 int32
	_ = v1243
	var v1249 int32
	_ = v1249
	var v1252 int32
	_ = v1252
	var v1253 int32
	_ = v1253
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1258 int32
	_ = v1258
	var v1259 int32
	_ = v1259
	var v1275 int32
	_ = v1275
	var v1297 int32
	_ = v1297
	var v1300 int32
	_ = v1300
	var v1301 int32
	_ = v1301
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1308 int32
	_ = v1308
	var v1314 int32
	_ = v1314
	var v1318 int32
	_ = v1318
	var v1324 int32
	_ = v1324
	var v1326 int32
	_ = v1326
	var v1327 int32
	_ = v1327
	var v1330 int32
	_ = v1330
	var v1332 int32
	_ = v1332
	var v1333 int32
	_ = v1333
	var v1334 int32
	_ = v1334
	var v1335 int32
	_ = v1335
	var v1336 int32
	_ = v1336
	var v1338 int32
	_ = v1338
	var v1344 int32
	_ = v1344
	var v1345 int32
	_ = v1345
	var v1348 int32
	_ = v1348
	var v1350 int32
	_ = v1350
	var v1357 int32
	_ = v1357
	var v1358 int32
	_ = v1358
	var v1361 int32
	_ = v1361
	var v1362 int32
	_ = v1362
	var v1363 int32
	_ = v1363
	var v1364 int32
	_ = v1364
	var v1366 int32
	_ = v1366
	var v1371 int32
	_ = v1371
	var v1374 int32
	_ = v1374
	var v1376 int32
	_ = v1376
	var v1378 int32
	_ = v1378
	var v1382, v1382__h uint64
	_, _ = v1382, v1382__h
	var v1385 int64
	_ = v1385
	var v1389 int32
	_ = v1389
	var v1396 int32
	_ = v1396
	var v1397 int32
	_ = v1397
	var v1400 int32
	_ = v1400
	var v1407 int32
	_ = v1407
	var v1411 int32
	_ = v1411
	var v1418 int32
	_ = v1418
	var v1419 int32
	_ = v1419
	var v1421 int32
	_ = v1421
	var v1423 int32
	_ = v1423
	var v1445 float64
	_ = v1445
	var v1464 int32
	_ = v1464
	var v1465 int32
	_ = v1465
	var v1468 int32
	_ = v1468
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1471 int32
	_ = v1471
	var v1472 int32
	_ = v1472
	var v1475 int32
	_ = v1475
	var v1476 int32
	_ = v1476
	var v1484 int32
	_ = v1484
	var v1487 int32
	_ = v1487
	var v1489 int32
	_ = v1489
	var v1490 int32
	_ = v1490
	var v1493 int32
	_ = v1493
	var v1494 int32
	_ = v1494
	var v1495 int32
	_ = v1495
	var v1496 int32
	_ = v1496
	var v1497 int32
	_ = v1497
	var v1499 int32
	_ = v1499
	var v1500 int32
	_ = v1500
	var v1505 int32
	_ = v1505
	var v1506 int32
	_ = v1506
	var v1511 int32
	_ = v1511
	var v1512 int32
	_ = v1512
	var v1515 int32
	_ = v1515
	var v1516 int32
	_ = v1516
	var v1518 int32
	_ = v1518
	var v1519 int32
	_ = v1519
	var v1520 int32
	_ = v1520
	var v1521 int32
	_ = v1521
	var v1522 int32
	_ = v1522
	var v1523 int32
	_ = v1523
	var v1528 int32
	_ = v1528
	var v1529 int32
	_ = v1529
	var v1532 int32
	_ = v1532
	var v1533 int32
	_ = v1533
	var v1536 int32
	_ = v1536
	var v1537 int32
	_ = v1537
	var v1538 int32
	_ = v1538
	var v1539 int32
	_ = v1539
	var v1540 int32
	_ = v1540
	var v1541 int32
	_ = v1541
	var v1542 int32
	_ = v1542
	var v1544 int32
	_ = v1544
	var v1545 int32
	_ = v1545
	var v1546 int32
	_ = v1546
	var v1549 int32
	_ = v1549
	var v1551 int32
	_ = v1551
	var v1553 int32
	_ = v1553
	var v1554 int64
	_ = v1554
	var v1557 int32
	_ = v1557
	var v1560 int32
	_ = v1560
	var v1562 int32
	_ = v1562
	var v1564 int32
	_ = v1564
	var v1570 int32
	_ = v1570
	var v1576 int32
	_ = v1576
	var v1577 int64
	_ = v1577
	var v1580 float64
	_ = v1580
	var v1581 int32
	_ = v1581
	var v1584 int32
	_ = v1584
	var v1586 int32
	_ = v1586
	var v1588 int32
	_ = v1588
	var v1594 int32
	_ = v1594
	var v1601 int32
	_ = v1601
	var v1603 int32
	_ = v1603
	var v1606 int32
	_ = v1606
	var v1609 int32
	_ = v1609
	var v1614 int32
	_ = v1614
	var v1619 int32
	_ = v1619
	var v1620 int32
	_ = v1620
	var v1621 float64
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1623 int64
	_ = v1623
	var v1624 float64
	_ = v1624
	var v1625 int32
	_ = v1625
	var v1628 int32
	_ = v1628
	var v1631 int32
	_ = v1631
	var v1635 float64
	_ = v1635
	var v1636 float64
	_ = v1636
	var v1637 int32
	_ = v1637
	var v1642 int32
	_ = v1642
	var v1643 int32
	_ = v1643
	var v1650 int32
	_ = v1650
	var v1652 float64
	_ = v1652
	var v1655 int32
	_ = v1655
	var v1660 int32
	_ = v1660
	var v1661 int32
	_ = v1661
	var v1663 int32
	_ = v1663
	var v1664 int32
	_ = v1664
	var v1665 int32
	_ = v1665
	var v1670 int32
	_ = v1670
	var v1671 int32
	_ = v1671
	var v1672 int32
	_ = v1672
	var v1676 int32
	_ = v1676
	var v1677 int32
	_ = v1677
	var v1679 int32
	_ = v1679
	var v1684 int32
	_ = v1684
	var v1689 int32
	_ = v1689
	var v1692 int64
	_ = v1692
	var v1695 float64
	_ = v1695
	var v1700 int32
	_ = v1700
	var v1703 int32
	_ = v1703
	var v1706 int32
	_ = v1706
	var v1710 int32
	_ = v1710
	var v1711 int32
	_ = v1711
	var v1712 float64
	_ = v1712
	var v1713 int32
	_ = v1713
	var v1718 int32
	_ = v1718
	var v1721 int64
	_ = v1721
	var v1724 float64
	_ = v1724
	var v1725 int32
	_ = v1725
	var v1728 int32
	_ = v1728
	var v1732 int32
	_ = v1732
	var v1733 int32
	_ = v1733
	var v1734 float64
	_ = v1734
	var v1735 int32
	_ = v1735
	var v1739 int32
	_ = v1739
	var v1740 int32
	_ = v1740
	var v1741 int32
	_ = v1741
	var v1742 int32
	_ = v1742
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1746 int32
	_ = v1746
	var v1747 int32
	_ = v1747
	var v1748 int32
	_ = v1748
	var v1749 int32
	_ = v1749
	var v1750 int32
	_ = v1750
	var v1751 float64
	_ = v1751
	var v1752 int32
	_ = v1752
	var v1754 float64
	_ = v1754
	var v1755 int32
	_ = v1755
	var v1756 int32
	_ = v1756
	var v1757 int32
	_ = v1757
	var v1758 int32
	_ = v1758
	var v1759 int32
	_ = v1759
	var v1761 int32
	_ = v1761
	var v1762 int32
	_ = v1762
	var v1763 int32
	_ = v1763
	var v1764 int32
	_ = v1764
	var v1765 int32
	_ = v1765
	var v1766 float64
	_ = v1766
	var v1767 int32
	_ = v1767
	var v1769 float64
	_ = v1769
	var v1771 float64
	_ = v1771
	var v1773 float64
	_ = v1773
	var v1777 float64
	_ = v1777
	var v1780 float64
	_ = v1780
	var v1787 float64
	_ = v1787
	var v1798 float64
	_ = v1798
	var v1810 int32
	_ = v1810
	var v1811 int64
	_ = v1811
	var v1816 int32
	_ = v1816
	var v1817 int32
	_ = v1817
	var v1820 float64
	_ = v1820
	var v1832 float64
	_ = v1832
	var v1835 int32
	_ = v1835
	var v1836 int64
	_ = v1836
	var v1844 int64
	_ = v1844
	var v1847 float64
	_ = v1847
	var v1851 int32
	_ = v1851
	var v1857 int32
	_ = v1857
	var v1859 float64
	_ = v1859
	var v1861 float64
	_ = v1861
	var v1872 float64
	_ = v1872
	var v1899 int32
	_ = v1899
	var v1902 int32
	_ = v1902
	var v1905 int32
	_ = v1905
	var v1906 float64
	_ = v1906
	var v1908 int32
	_ = v1908
	var v1909 int32
	_ = v1909
	var v1910 int32
	_ = v1910
	var v1912 int32
	_ = v1912
	var v1948 int32
	_ = v1948
	var v1949 int64
	_ = v1949
	var v1954 int32
	_ = v1954
	var v1955 int32
	_ = v1955
	var v1994 int32
	_ = v1994
	var v1997 int32
	_ = v1997
	var v2001 int32
	_ = v2001
	var v2007 int32
	_ = v2007
	var v2082 int32
	_ = v2082
	var v2084 int32
	_ = v2084
	var v2090 int32
	_ = v2090
	var v2091 int32
	_ = v2091
	var v2096 int32
	_ = v2096
	var v2128 int32
	_ = v2128
	var v2129 int32
	_ = v2129
	var v2132 int32
	_ = v2132
	var v2141 int32
	_ = v2141
	var v2142 int32
	_ = v2142
	var v2143 int32
	_ = v2143
	var v2144 int32
	_ = v2144
	var v2146 int32
	_ = v2146
	var v2147 int32
	_ = v2147
	var v2148 int32
	_ = v2148
	var v2152 int32
	_ = v2152
	var v2154 int32
	_ = v2154
	var v2158 int32
	_ = v2158
	var v2161 int32
	_ = v2161
	var v2162 int32
	_ = v2162
	var v2163 int32
	_ = v2163
	var v2165 int32
	_ = v2165
	var v2167 int32
	_ = v2167
	var v2168 int32
	_ = v2168
	var v2172 int32
	_ = v2172
	var v2174 int32
	_ = v2174
	var v2179 int32
	_ = v2179
	var v2185 int32
	_ = v2185
	var v2188 int32
	_ = v2188
	var v2190 int32
	_ = v2190
	var v2192 int32
	_ = v2192
	var v2193 int32
	_ = v2193
	var v2194 int32
	_ = v2194
	var v2197 int32
	_ = v2197
	var v2198 int32
	_ = v2198
	var v2199 int32
	_ = v2199
	var v2205 int32
	_ = v2205
	var v2206, v2206__h uint64
	_, _ = v2206, v2206__h
	var v2208, v2208__h uint64
	_, _ = v2208, v2208__h
	var v2209, v2209__h uint64
	_, _ = v2209, v2209__h
	var v2212 int32
	_ = v2212
	var v2217 int32
	_ = v2217
	var v2221 int32
	_ = v2221
	var v2222 int32
	_ = v2222
	var v2231 int32
	_ = v2231
	var v2232 int32
	_ = v2232
	var v2241 int64
	_ = v2241
	var v2242 int64
	_ = v2242
	var v2245 int32
	_ = v2245
	var v2246 int32
	_ = v2246
	var v2248 int32
	_ = v2248
	var v2250 int32
	_ = v2250
	var v2251 int32
	_ = v2251
	var v2260 int64
	_ = v2260
	var v2261 int64
	_ = v2261
	var v2264 int32
	_ = v2264
	var v2267 int64
	_ = v2267
	var v2272 int64
	_ = v2272
	var v2276 int32
	_ = v2276
	var v2279 int32
	_ = v2279
	var v2282 int32
	_ = v2282
	var v2284 int32
	_ = v2284
	var v2287 int32
	_ = v2287
	var v2293 int32
	_ = v2293
	var v2294 int32
	_ = v2294
	var v2295 int32
	_ = v2295
	var v2297 int32
	_ = v2297
	var v2298 int32
	_ = v2298
	var v2303 int32
	_ = v2303
	var v2307 int32
	_ = v2307
	var v2309 int32
	_ = v2309
	var v2312 int32
	_ = v2312
	var v2313 int32
	_ = v2313
	var v2314 int64
	_ = v2314
	var v2319 int32
	_ = v2319
	var v2320 int32
	_ = v2320
	var v2321 int32
	_ = v2321
	var v2325 int32
	_ = v2325
	var v2326 int32
	_ = v2326
	var v2327 int32
	_ = v2327
	var v2328 int32
	_ = v2328
	var v2335 int32
	_ = v2335
	var v2352 int32
	_ = v2352
	var v2366 int32
	_ = v2366
	var v2367 int32
	_ = v2367
	var v2405 int32
	_ = v2405
	var v2406 int32
	_ = v2406
	var v2407 int32
	_ = v2407
	var v2410 int32
	_ = v2410
	var v2418 int32
	_ = v2418
	var v2446 int32
	_ = v2446
	var v2447 int32
	_ = v2447
	var v2448 int32
	_ = v2448
	var v2450 int32
	_ = v2450
	var v2455 int32
	_ = v2455
	var v2462 int32
	_ = v2462
	var v2491 int32
	_ = v2491
	var v2492 int32
	_ = v2492
	var v2493 int32
	_ = v2493
	var v2494 int32
	_ = v2494
	var v2495 int32
	_ = v2495
	var v2496 int32
	_ = v2496
	var v2497 int32
	_ = v2497
	var v2501 int32
	_ = v2501
	var v2503 int32
	_ = v2503
	var v2512 int32
	_ = v2512
	var v2540 int32
	_ = v2540
	var v2544 int32
	_ = v2544
	var v2545 int32
	_ = v2545
	var v2546 int32
	_ = v2546
	var v2547 int32
	_ = v2547
	var v2583 int32
	_ = v2583
	var v2587 int32
	_ = v2587
	var v2595 int32
	_ = v2595
	var v2624 int32
	_ = v2624
	var v2625 int32
	_ = v2625
	var v2628 int32
	_ = v2628
	var v2631 int32
	_ = v2631
	var v2634 int32
	_ = v2634
	var v2635 float64
	_ = v2635
	var v2637 float64
	_ = v2637
	var v2640 int32
	_ = v2640
	var v2641 int32
	_ = v2641
	var v2642 int32
	_ = v2642
	var v2645 int32
	_ = v2645
	var v2651 int32
	_ = v2651
	var v2655 int32
	_ = v2655
	var v2661 int32
	_ = v2661
	var v2666 int32
	_ = v2666
	var v2668 int32
	_ = v2668
	var v2672 int32
	_ = v2672
	var v2673 int32
	_ = v2673
	var v2674 int32
	_ = v2674
	var v2675 int64
	_ = v2675
	var v2680 int32
	_ = v2680
	var v2681 int32
	_ = v2681
	var v2685 int32
	_ = v2685
	var v2686 int32
	_ = v2686
	var v2688 int32
	_ = v2688
	var v2691 float64
	_ = v2691
	var v2694 int32
	_ = v2694
	var v2695 int32
	_ = v2695
	var v2703 int32
	_ = v2703
	var v2734 float64
	_ = v2734
	var v2737 int32
	_ = v2737
	var v2738 float64
	_ = v2738
	var v2741 int32
	_ = v2741
	var v2742 int32
	_ = v2742
	var v2779 int32
	_ = v2779
	var v2780 int64
	_ = v2780
	var v2783 int32
	_ = v2783
	var v2784 int32
	_ = v2784
	var v2789 int32
	_ = v2789
	var v2790 int32
	_ = v2790
	var v2862 int32
	_ = v2862
	var v2863 int32
	_ = v2863
	var v2899 int32
	_ = v2899
	var v2902 float64
	_ = v2902
	var v2904 int32
	_ = v2904
	var v2905 int32
	_ = v2905
	var v2906 int32
	_ = v2906
	var v2908 int32
	_ = v2908
	var v2944 int32
	_ = v2944
	var v2945 int64
	_ = v2945
	var v2950 int32
	_ = v2950
	var v2951 int32
	_ = v2951
	var v2988 int32
	_ = v2988
	var v2991 int32
	_ = v2991
	var v2995 int32
	_ = v2995
	var v3001 int32
	_ = v3001
	var v3002 int32
	_ = v3002
	var v3005 int32
	_ = v3005
	var v3009 int32
	_ = v3009
	var v3015 int32
	_ = v3015
	var v3018 int32
	_ = v3018
	var v3019 int32
	_ = v3019
	var v3023 int32
	_ = v3023
	var v3024 int32
	_ = v3024
	var v3025 int32
	_ = v3025
	var v3027 int32
	_ = v3027
	var v3031 int32
	_ = v3031
	var v3033 int32
	_ = v3033
	var v3038 int32
	_ = v3038
	var v3039 int64
	_ = v3039
	var v3085 int32
	_ = v3085
	var v3117 int32
	_ = v3117
	var v3118 int64
	_ = v3118
	var v3123 int32
	_ = v3123
	var v3124 int32
	_ = v3124
	var v3129 int32
	_ = v3129
	var v3161 int32
	_ = v3161
	var v3162 int64
	_ = v3162
	var v3167 int32
	_ = v3167
	var v3168 int32
	_ = v3168
	v4 = int32(0)
	v36 = m.G0
	v38 = v36 - int32(2800)
	m.G0 = v38
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 392, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 424, 8))) = int64(4607182418800017408)
	if v40 == int64(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v38 + int32(2800)
	return
L2:
	;
	v45 = base.F64_convert_i64_u(v40)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 548, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 28, 4)))
	if v47 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v63 != 0 {
		goto L12
	} else {
		goto L13
	}
L4:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4)))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 36, 4)))
	v52 = m.T0[v51].(func(*base.Module, int32) int32)(m, v47)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	return
L6:
	;
	if v52 != int32(7) {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	v56 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 8)))
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 416, 8)))
	if base.Ui64(v56) < base.Ui64(v57) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v59 = v56
	goto L10
L9:
	;
	v59 = v57
	goto L10
L10:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 424, 8))) = base.F64_div(base.F64_convert_i64_u(v59), v45)
	goto L1
L11:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 708, 4)))
	v75 = F_alloc_root(m, v72, v74)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L5
	} else {
		goto L16
	}
L12:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 224, 4)))
	if v65 == int32(0) {
		goto L11
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 416, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 424, 8))) = base.F64_div(base.F64_convert_i64_u(v68), v45)
	goto L1
L15:
	;
	goto L14
L16:
	;
	if v75 == int32(0) {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 588, 4)))
	v83 = F_my_bitmap_init(m, v38+int32(1352), v75, v82)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L5
	} else {
		goto L18
	}
L18:
	;
	goto L20
L19:
	;
	goto L1
L20:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v85 != 0 {
		goto L29
	} else {
		goto L30
	}
L22:
	;
	v3161 = int32(m.ExcTag)
	v3162 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v3129
	v3167 = F__ZN18Json_writer_objectD2Ev(m, v3129+int32(1336))
	mBase = m.M
	v3168 = m.ExcPending
	if v3168 != 0 {
		goto L5
	} else {
		goto L593
	}
L23:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 644, 4)))
	if v144 != 0 {
		goto L43
	} else {
		goto L44
	}
L24:
	;
	v125 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1332, 1))) = uint8(v125)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1320, 4))) = int32(16762568)
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1328, 4))) = v129
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1324, 4))) = v129
	if v129 == v125 {
		v142 = v125
		goto L23
	} else {
		goto L40
	}
L25:
	;
	v118 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1332, 1))) = uint8(v118)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1324, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1320, 4))) = int32(16762568)
	v142 = v118
	goto L23
L26:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 36, 4)))
	if v113 == int32(0) {
		goto L24
	} else {
		goto L39
	}
L27:
	;
	if v107 == int32(0) {
		goto L25
	} else {
		goto L38
	}
L28:
	;
	v95 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1348, 1))) = uint8(v95)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1336, 4))) = int32(16257352)
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1344, 4))) = v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1340, 4))) = v99
	if v99 == v95 {
		v111 = v85
		goto L26
	} else {
		goto L33
	}
L29:
	;
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 36, 4)))
	if v86 == int32(0) {
		goto L28
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v89 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1348, 1))) = uint8(v89)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1340, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1336, 4))) = int32(16257352)
	v107 = v85
	goto L27
L32:
	;
	goto L31
L33:
	;
	goto L34
L34:
	;
	F__ZN11Json_writer12start_objectEv(m, v99)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L36
	} else {
		goto L37
	}
L35:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	v107 = v106
	goto L27
L36:
	;
	v3129 = v38
	goto L22
L37:
	;
	goto L35
L38:
	;
	v111 = v107
	goto L26
L39:
	;
	goto L25
L40:
	;
	v136 = F__ZN11Json_writer10add_memberEPKc(m, v129, int32(8482145))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		v3129 = v38
		goto L22
	} else {
		goto L41
	}
L41:
	;
	F__ZN11Json_writer11start_arrayEv(m, v129)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		v3129 = v38
		goto L22
	} else {
		goto L42
	}
L42:
	;
	v142 = v129
	goto L23
L43:
	;
	v145 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 400, 8)))
	v152 = int32(0)
	v153 = v144
	v155 = v4
	v162 = int64(0)
	goto L46
L44:
	;
	v213 = v4
	goto L45
L45:
	;
	goto L52
L46:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v145)>>(uint(v162)%64))&int64(1)) != 0 {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v213 = v199
	goto L45
L48:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 408, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(1376)+v155<<(uint(int32(2))%32))), 0, 4))) = v192 + v152
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 644, 4)))
	v198 = v195
	v199 = v155 + int32(1)
	goto L50
L49:
	;
	v198 = v153
	v199 = v155
	goto L50
L50:
	;
	v203 = v162 + int64(1)
	if base.Ui64(v203) < base.Ui64(base.I64_extend_i32_u(v198)) {
		v152 = v152 + int32(128)
		v153 = v198
		v155 = v199
		v162 = v203
		goto L46
	} else {
		goto L51
	}
L51:
	;
	goto L47
L52:
	;
	F_my_qsort(m, v38+int32(1376), v213, int32(4), int32(9629))
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		v3085 = v38
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v3117 = int32(m.ExcTag)
	v3118 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v3085
	v3123 = F__ZN17Json_writer_arrayD2Ev(m, v3085+int32(1320))
	mBase = m.M
	v3124 = m.ExcPending
	if v3124 != 0 {
		v3129 = v3085
		goto L22
	} else {
		goto L592
	}
L55:
	;
	v248 = l1 + int32(312)
	v264 = v4
	goto L56
L56:
	;
	if base.Ui32(v264) < base.Ui32(v213) {
		goto L61
	} else {
		goto L62
	}
L58:
	;
	v264 = v264 + int32(1)
	goto L56
L59:
	;
	if v555 == int32(0) {
		goto L58
	} else {
		goto L591
	}
L60:
	;
	v3018 = F__ZN18Json_writer_objectD2Ev(m, v38+int32(96))
	mBase = m.M
	v3019 = m.ExcPending
	if v3019 != 0 {
		v3085 = v38
		goto L54
	} else {
		goto L590
	}
L61:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(1376)+v264<<(uint(int32(2))%32))), 0, 4)))
	v291 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 8, 8)))
	v293 = base.F64_div(base.F64_convert_i64_u(v291), v45)
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 408, 4)))
	v301 = v294 + (v290-v295)>>(uint(int32(7))%32)*int32(120)
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 0, 4)))
	if v302 == int32(0) {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	goto L63
L63:
	;
	v614 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 416, 8)))
	v616 = base.F64_div(base.F64_convert_i64_u(v614), v45)
	v617 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 424, 8)))
	if base.F64_lt(v616, v617) == int32(0) {
		goto L110
	} else {
		goto L111
	}
L64:
	;
	v579 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 424, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 424, 8))) = base.F64_mul(v552, v579)
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v582 == int32(0) {
		goto L59
	} else {
		goto L98
	}
L65:
	;
	v552 = v293
	v555 = int32(0)
	goto L64
L66:
	;
	goto L67
L67:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 72, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1352, 4)))
	v315 = v306 + int32(22)
	v321 = int32(0)
	goto L68
L68:
	;
	v346 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315)), 0, 2))))
	v348 = v346 - int32(1)
	v354 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310+int32(base.Ui32(v348)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v354)>>(uint(base.I64_extend_i32_u(v348))%64))&int64(1)) != 0 {
		goto L71
	} else {
		goto L72
	}
L69:
	;
	v412 = base.B2i32(v407 == int32(1))
	if v412 == int32(0) {
		goto L91
	} else {
		goto L92
	}
L70:
	;
	goto L69
L71:
	;
	if v321 == int32(0) {
		goto L58
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v403 = v321 + int32(1)
	if v302 != v403 {
		v315 = v315 + int32(28)
		v321 = v403
		goto L68
	} else {
		goto L90
	}
L74:
	;
	v363 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 32, 1))))
	if v363 == int32(1) {
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if base.F64_eq(v385, float64(0)) != 0 {
		goto L58
	} else {
		goto L82
	}
L76:
	;
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 88, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4)))
	v371 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367+int32(0))), 0, 8)))
	v385 = base.F64_div(base.F64_convert_i64_u(v371), float64(100000))
	goto L75
L77:
	;
	goto L78
L78:
	;
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 80, 4)))
	if v375 == int32(0) {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v385 = float64(0)
	goto L75
L80:
	;
	goto L81
L81:
	;
	v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v375+int32(0))), 0, 4)))
	v385 = base.F64_convert_i32_u(v382)
	goto L75
L82:
	;
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v290)), 120, 1))))
	if v388 != int32(1) {
		goto L58
	} else {
		goto L83
	}
L83:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v392 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v391)), 192, 8)))
	v393 = base.F64_convert_i64_u(v392)
	if base.F64_lt(v393, v385) != 0 {
		goto L84
	} else {
		goto L85
	}
L84:
	;
	v395 = v393
	goto L86
L85:
	;
	v395 = v385
	goto L86
L86:
	;
	v396 = base.F64_div(v395, v393)
	if base.F64_lt(v293, v396) != 0 {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	v398 = v396
	goto L89
L88:
	;
	v398 = v293
	goto L89
L89:
	;
	v406 = v398
	v407 = int32(1)
	goto L70
L90:
	;
	v406 = v293
	v407 = v302
	goto L70
L91:
	;
	v423 = v407 & int32(-2)
	v424 = v306
	goto L94
L92:
	;
	v499 = v306
	goto L93
L93:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1352, 4)))
	v530 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 22, 2))))
	v532 = v530 - int32(1)
	v537 = v529 + int32(base.Ui32(v532)>>(uint(int32(3))%32))&int32(536870904)
	v538 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 0, 8))) = v538 | int64(1)<<(uint(base.I64_extend_i32_u(v532))%64)
	v552 = v406
	v555 = v412
	goto L64
L94:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1352, 4)))
	v457 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+int32(22))), 0, 2))))
	v458 = int32(1)
	v459 = v457 - v458
	v460 = int32(3)
	v462 = int32(536870904)
	v464 = v454 + int32(base.Ui32(v459)>>(uint(v460)%32))&v462
	v465 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 8)))
	v466 = int64(1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 8))) = v465 | v466<<(uint(base.I64_extend_i32_u(v459))%64)
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1352, 4)))
	v474 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v424+int32(50))), 0, 2))))
	v476 = v474 - v458
	v481 = v471 + int32(base.Ui32(v476)>>(uint(v460)%32))&v462
	v482 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 8))) = v482 | v466<<(uint(base.I64_extend_i32_u(v476))%64)
	v489 = v424 + int32(56)
	v491 = v423 - int32(2)
	if v491 != 0 {
		v423 = v491
		v424 = v489
		goto L94
	} else {
		goto L96
	}
L95:
	;
	if v407&int32(1) == int32(0) {
		v552 = v406
		v555 = v412
		goto L64
	} else {
		goto L97
	}
L96:
	;
	goto L95
L97:
	;
	v499 = v489
	goto L93
L98:
	;
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 36, 4)))
	if v585 != 0 {
		goto L59
	} else {
		goto L99
	}
L99:
	;
	v586 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 108, 1))) = uint8(v586)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 96, 4))) = int32(16257352)
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v582)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 104, 4))) = v590
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 100, 4))) = v590
	if v590 != 0 {
		goto L100
	} else {
		goto L101
	}
L100:
	;
	F__ZN11Json_writer12start_objectEv(m, v590)
	mBase = m.M
	v594 = m.ExcPending
	if v594 != 0 {
		v3085 = v38
		goto L54
	} else {
		goto L103
	}
L101:
	;
	goto L102
L102:
	;
	goto L104
L103:
	;
	goto L102
L104:
	;
	v600 = F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m, v38+int32(96), int32(8637041), v301+int32(56))
	mBase = m.M
	v601 = m.ExcPending
	if v601 != 0 {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v605 = int32(m.ExcTag)
	v606 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v38
	v611 = F__ZN18Json_writer_objectD2Ev(m, v38+int32(96))
	mBase = m.M
	v612 = m.ExcPending
	if v612 != 0 {
		v3085 = v38
		goto L54
	} else {
		goto L109
	}
L107:
	;
	v603 = F__ZN18Json_writer_object3addEPKcd(m, v600, int32(8419591), v552)
	mBase = m.M
	v604 = m.ExcPending
	if v604 != 0 {
		goto L106
	} else {
		goto L108
	}
L108:
	;
	goto L60
L109:
	;
	{
		m.ExcTag = uint32(v605)
		m.ExcVals[0] = uint64(v606)
		m.ExcPending = 1
	}
	v3085 = v38
	goto L54
L110:
	;
	if v142 != 0 {
		goto L124
	} else {
		goto L125
	}
L111:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 424, 8))) = v616
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v622 == int32(0) {
		goto L110
	} else {
		goto L112
	}
L112:
	;
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 36, 4)))
	if v625 != 0 {
		goto L110
	} else {
		goto L113
	}
L113:
	;
	v626 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 108, 1))) = uint8(v626)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 96, 4))) = int32(16257352)
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 104, 4))) = v630
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 100, 4))) = v630
	if v630 != 0 {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	F__ZN11Json_writer12start_objectEv(m, v630)
	mBase = m.M
	v634 = m.ExcPending
	if v634 != 0 {
		v3085 = v38
		goto L54
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	goto L118
L117:
	;
	goto L116
L118:
	;
	v638 = F__ZN18Json_writer_object3addEPKcd(m, v38+int32(96), int32(8407972), v616)
	mBase = m.M
	v639 = m.ExcPending
	if v639 != 0 {
		goto L120
	} else {
		goto L121
	}
L119:
	;
	v651 = F__ZN18Json_writer_objectD2Ev(m, v38+int32(96))
	mBase = m.M
	v652 = m.ExcPending
	if v652 != 0 {
		v3085 = v38
		goto L54
	} else {
		goto L123
	}
L120:
	;
	v640 = int32(m.ExcTag)
	v641 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v38
	v646 = F__ZN18Json_writer_objectD2Ev(m, v38+int32(96))
	mBase = m.M
	v647 = m.ExcPending
	if v647 != 0 {
		v3085 = v38
		goto L54
	} else {
		goto L122
	}
L121:
	;
	goto L119
L122:
	;
	{
		m.ExcTag = uint32(v640)
		m.ExcVals[0] = uint64(v641)
		m.ExcPending = 1
	}
	v3085 = v38
	goto L54
L123:
	;
	goto L110
L124:
	;
	F__ZN11Json_writer9end_arrayEv(m, v142)
	mBase = m.M
	v655 = m.ExcPending
	if v655 != 0 {
		v3085 = v38
		goto L54
	} else {
		goto L127
	}
L125:
	;
	goto L126
L126:
	;
	v656 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1332, 1))) = uint8(v656)
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v658 != 0 {
		goto L130
	} else {
		goto L131
	}
L127:
	;
	goto L126
L128:
	;
	goto L138
L129:
	;
	v669 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1316, 1))) = uint8(v669)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1304, 4))) = int32(16762568)
	v673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1312, 4))) = v673
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4))) = v673
	if v673 == v669 {
		v685 = v669
		goto L128
	} else {
		goto L134
	}
L130:
	;
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v658)), 36, 4)))
	if v659 == int32(0) {
		goto L129
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	v662 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1316, 1))) = uint8(v662)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1304, 4))) = int32(16762568)
	v685 = v662
	goto L128
L133:
	;
	goto L132
L134:
	;
	v680 = F__ZN11Json_writer10add_memberEPKc(m, v673, int32(8476498))
	mBase = m.M
	v681 = m.ExcPending
	if v681 != 0 {
		v3085 = v38
		goto L54
	} else {
		goto L135
	}
L135:
	;
	F__ZN11Json_writer11start_arrayEv(m, v673)
	mBase = m.M
	v683 = m.ExcPending
	if v683 != 0 {
		v3085 = v38
		goto L54
	} else {
		goto L136
	}
L136:
	;
	v685 = v673
	goto L128
L137:
	;
	v2988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1324, 4)))
	if v2988 == int32(0) {
		goto L575
	} else {
		goto L576
	}
L138:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2212, 4)))
	if base.Ui32(v686) < base.Ui32(int32(3)) {
		v2096 = v685
		goto L141
	} else {
		goto L142
	}
L139:
	;
	goto L137
L140:
	;
	v2944 = int32(m.ExcTag)
	v2945 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v38
	v2950 = F__ZN17Json_writer_arrayD2Ev(m, v38+int32(1304))
	mBase = m.M
	v2951 = m.ExcPending
	if v2951 != 0 {
		v3085 = v38
		goto L54
	} else {
		goto L574
	}
L141:
	;
	if v2096 != 0 {
		goto L448
	} else {
		goto L449
	}
L142:
	;
	v691 = int32(1)
	v692 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 4, 4)))
	if base.Ui32(v693) < base.Ui32(v692) {
		v707 = v691
		goto L144
	} else {
		goto L145
	}
L143:
	;
	if v707 != 0 {
		v2096 = v685
		goto L141
	} else {
		goto L152
	}
L144:
	;
	goto L143
L145:
	;
	v696 = v692
	goto L146
L146:
	;
	v698 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 0, 8)))
	if v698 == int64(0) {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	v707 = int32(0)
	goto L144
L148:
	;
	v702 = v696 + int32(8)
	if base.Ui32(v702) <= base.Ui32(v693) {
		v696 = v702
		goto L146
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	goto L147
L151:
	;
	v707 = v691
	goto L144
L152:
	;
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2232, 4)))
	if v708 == int32(0) {
		v2096 = v685
		goto L141
	} else {
		goto L153
	}
L153:
	;
	v711 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 530, 1))))
	if v711 != int32(1) {
		v2096 = v685
		goto L141
	} else {
		goto L154
	}
L154:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27412684, 0, 4)))
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2284, 4)))
	F__Z14init_sql_allocjP11st_mem_rootjjm(m, v715, v38+int32(60), v718, int32(0), int32(65536))
	mBase = m.M
	v722 = m.ExcPending
	if v722 != 0 {
		goto L140
	} else {
		goto L155
	}
L155:
	;
	v725 = int32(0)
	base.MemoryFill(m, v38+int32(128), v725, int32(1176))
	v728 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 440, 8)))
	v729 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10447, 1))) = uint8(v729)
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 558, 1))) = uint8(v725)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 96, 4))) = l0
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 150, 1))) = uint8(v729)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 100, 4))) = l1
	v738, v738__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v38, int32(104), v738, v738__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 424, 4))) = v725
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 140, 4))) = v731
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 120, 8))) = v728
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 136, 4))) = v38 + int32(60)
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v759 = F_alloc_root(m, v752, int32(base.Ui32(v746+int32(63))>>(uint(int32(3))%32))&int32(536870904))
	mBase = m.M
	v760 = m.ExcPending
	if v760 != 0 {
		goto L140
	} else {
		goto L156
	}
L156:
	;
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 588, 4)))
	v763 = F_my_bitmap_init(m, v38+int32(32), v759, v762)
	mBase = m.M
	v764 = m.ExcPending
	if v764 != 0 {
		goto L140
	} else {
		goto L157
	}
L157:
	;
	v766 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4)))
	v772 = int32(base.Ui32(v766+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v772 != 0 {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
	base.MemoryFill(m, v773, int32(0), v772)
	goto L160
L159:
	;
	goto L160
L160:
	;
	v783 = v38 + int32(1796)
	v785 = v38 + int32(20)
	v787 = v38 + int32(432)
	v798 = int32(0)
	goto L161
L161:
	;
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4)))
	v829 = int32(base.Ui32(v823+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v829 != 0 {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	v2082 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10447, 1))) = uint8(v2082)
	v2084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v2084
	F_free_root(m, v38+int32(60), v2082)
	mBase = m.M
	v2090 = m.ExcPending
	if v2090 != 0 {
		goto L140
	} else {
		goto L447
	}
L163:
	;
	v830 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
	base.MemoryFill(m, v830, int32(0), v829)
	goto L165
L164:
	;
	goto L165
L165:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v833+v798<<(uint(int32(2))%32))), 0, 4)))
	if v837 == int32(0) {
		v927 = v833
		goto L168
	} else {
		goto L169
	}
L166:
	;
	goto L162
L167:
	;
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 100, 4)))
	v1031 = v38 + int32(32)
	v1032 = int32(0)
	v1035 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1031)), 0, 4)))
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1031)), 4, 4)))
	if base.Ui32(v1035) <= base.Ui32(v1036) {
		goto L190
	} else {
		goto L191
	}
L168:
	;
	v957 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v927)), 0, 4)))
	if v957 == int32(0) {
		goto L166
	} else {
		goto L181
	}
L169:
	;
	v845 = v837
	v847 = int32(0)
	v851 = v798
	goto L171
L170:
	;
	if v918 != int32(-1) {
		goto L167
	} else {
		goto L180
	}
L171:
	;
	v878 = int64(1) << (uint(base.I64_extend_i32_u(v851)) % 64)
	v882 = int32(base.Ui32(v851)>>(uint(int32(6))%32)) << (uint(int32(3)) % 32)
	v883 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v885 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v882+v883)), 0, 8)))
	if v878&v885 == int64(0) {
		v905 = v847
		goto L173
	} else {
		goto L174
	}
L172:
	;
	if v905 == int32(0) {
		v927 = v906
		goto L168
	} else {
		goto L179
	}
L173:
	;
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v908 = v851 + int32(1)
	v912 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v906+v908<<(uint(int32(2))%32))), 0, 4)))
	if v912 != 0 {
		v845 = v912
		v847 = v905
		v851 = v908
		goto L171
	} else {
		goto L178
	}
L174:
	;
	v889 = F__Z14is_eits_usableP5Field(m, v845)
	mBase = m.M
	v890 = m.ExcPending
	if v890 != 0 {
		goto L140
	} else {
		goto L175
	}
L175:
	;
	if v889 == int32(0) {
		v905 = v847
		goto L173
	} else {
		goto L176
	}
L176:
	;
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
	v894 = v893 + v882
	v895 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v894)), 0, 8))) = v895 | v878
	v899 = v847 + int32(1)
	if v899 != int32(64) {
		v905 = v899
		goto L173
	} else {
		goto L177
	}
L177:
	;
	v918 = v851 + int32(1)
	goto L170
L178:
	;
	goto L172
L179:
	;
	v918 = v908
	goto L170
L180:
	;
	v921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v927 = v921
	goto L168
L181:
	;
	v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1352, 4)))
	v969 = v927 + int32(4)
	v974 = v957
	goto L182
L182:
	;
	v1000 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974)), 100, 2))))
	v1002 = int64(1) << (uint(base.I64_extend_i32_u(v1000)) % 64)
	v1006 = int32(base.Ui32(v1000)>>(uint(int32(6))%32)) << (uint(int32(3)) % 32)
	v1008 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v962+v1006)), 0, 8)))
	if v1002&v1008 == int64(0) {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	goto L166
L184:
	;
	v1028 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v969)), 0, 4)))
	if v1028 != 0 {
		v969 = v969 + int32(4)
		v974 = v1028
		goto L182
	} else {
		goto L188
	}
L185:
	;
	v1012 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v974)), 104, 8)))
	if base.F64_lt(v1012, float64(1)) == int32(0) {
		goto L184
	} else {
		goto L186
	}
L186:
	;
	v1018 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1006+v963)), 0, 8)))
	if v1018&v1002 != int64(0) {
		goto L184
	} else {
		goto L187
	}
L187:
	;
	v1022 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 424, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 424, 8))) = base.F64_mul(v1012, v1022)
	goto L184
L188:
	;
	goto L183
L189:
	;
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 136, 4)))
	v1061 = F_alloc_root(m, v1058, v1055*int32(20))
	mBase = m.M
	v1062 = m.ExcPending
	if v1062 != 0 {
		goto L140
	} else {
		goto L196
	}
L190:
	;
	v1039 = v1032
	v1040 = v1035
	goto L193
L191:
	;
	v1055 = v1032
	goto L192
L192:
	;
	goto L189
L193:
	;
	v1042 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1040)), 0, 8)))
	v1050 = base.I32_popcnt(base.I32_wrap_i64(v1042)) + v1039 + base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v1042)>>(uint(int64(32))%64))))
	v1052 = v1040 + int32(8)
	if base.Ui32(v1052) <= base.Ui32(v1036) {
		v1039 = v1050
		v1040 = v1052
		goto L193
	} else {
		goto L195
	}
L194:
	;
	v1055 = v1050
	goto L192
L195:
	;
	goto L194
L196:
	;
	if v1061 == int32(0) {
		goto L166
	} else {
		goto L197
	}
L197:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 128, 4))) = v1061
	v1066 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 116, 4)))
	v1067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1066)), 0, 4)))
	if v1067 == int32(0) {
		goto L199
	} else {
		goto L200
	}
L198:
	;
	v1235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 136, 4)))
	v1236 = F_alloc_root(m, v1235, v1234)
	mBase = m.M
	v1237 = m.ExcPending
	if v1237 != 0 {
		goto L140
	} else {
		goto L227
	}
L199:
	;
	v1204 = v1061
	v1210 = int32(0)
	v1234 = int32(1)
	goto L198
L200:
	;
	goto L201
L201:
	;
	v1072 = int32(0)
	v1078 = v1067
	v1079 = v1061
	v1083 = v1066
	v1085 = v1072
	v1089 = v1072
	goto L202
L202:
	;
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 32, 4)))
	v1110 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 100, 2))))
	v1116 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1109+int32(base.Ui32(v1110)>>(uint(int32(3))%32))&int32(8184))), 0, 8)))
	if base.I32_wrap_i64(int64(base.Ui64(v1116)>>(uint(base.I64_extend_i32_u(v1110))%64))&int64(1)) != 0 {
		goto L204
	} else {
		goto L205
	}
L203:
	;
	v1204 = v1188
	v1210 = v1191
	v1234 = v1193 + int32(1)
	goto L198
L204:
	;
	v1122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 4, 4)))
	v1123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 0, 4)))
	v1124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1123)), 488, 4)))
	v1125 = m.T0[v1124].(func(*base.Module, int32) int32)(m, v1122)
	mBase = m.M
	v1126 = m.ExcPending
	if v1126 != 0 {
		goto L140
	} else {
		goto L207
	}
L205:
	;
	v1188 = v1079
	v1191 = v1085
	v1193 = v1089
	goto L206
L206:
	;
	v1194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1083)), 4, 4)))
	if v1194 != 0 {
		v1078 = v1194
		v1079 = v1188
		v1083 = v1083 + int32(4)
		v1085 = v1191
		v1089 = v1193
		goto L202
	} else {
		goto L226
	}
L207:
	;
	v1127 = int32(3072)
	if base.Ui32(v1125) <= base.Ui32(v1127) {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v1130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1122)), 0, 4)))
	v1131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1130)), 488, 4)))
	v1132 = m.T0[v1131].(func(*base.Module, int32) int32)(m, v1122)
	mBase = m.M
	v1133 = m.ExcPending
	if v1133 != 0 {
		goto L140
	} else {
		goto L211
	}
L209:
	;
	v1134 = v1127
	goto L210
L210:
	;
	v1135 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 2, 2))) = uint16(v1135)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 0, 2))) = uint16(v1085)
	v1138 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 96, 1))))
	if v1138&int32(16) == v1135 {
		goto L212
	} else {
		goto L213
	}
L211:
	;
	v1134 = v1132
	goto L210
L212:
	;
	v1143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 0, 4)))
	v1144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1143)), 228, 4)))
	v1145 = m.T0[v1144].(func(*base.Module, int32) int32)(m, v1078)
	mBase = m.M
	v1146 = m.ExcPending
	if v1146 != 0 {
		goto L140
	} else {
		goto L215
	}
L213:
	;
	v1153 = v1134
	goto L214
L214:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 6, 2))) = uint16(v1153)
	v1156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 8, 4)))
	v1157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1078)), 0, 4)))
	v1158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1157)), 244, 4)))
	v1159 = m.T0[v1158].(func(*base.Module, int32) int32)(m, v1078)
	mBase = m.M
	v1160 = m.ExcPending
	if v1160 != 0 {
		goto L140
	} else {
		goto L219
	}
L215:
	;
	v1147 = int32(65535)
	if base.Ui32(v1134&v1147) < base.Ui32(v1145&v1147) {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	v1152 = v1134
	goto L218
L217:
	;
	v1152 = v1145
	goto L218
L218:
	;
	v1153 = v1152
	goto L214
L219:
	;
	v1161 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 16, 4))) = v1161
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 12, 4))) = v1078
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 9, 1))) = uint8(v1161)
	v1168 = v1153 + base.B2i32(v1156 != v1161)
	if v1159 == int32(15) {
		goto L220
	} else {
		goto L221
	}
L220:
	;
	v1173 = v1168 + int32(2)
	goto L222
L221:
	;
	v1173 = v1168
	goto L222
L222:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1079)), 4, 2))) = uint16(v1173)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v787+v1085<<(uint(int32(2))%32))), 0, 4))) = v1079
	v1180 = v1173 & int32(65535)
	if base.Ui32(v1180) < base.Ui32(v1089) {
		goto L223
	} else {
		goto L224
	}
L223:
	;
	v1182 = v1089
	goto L225
L224:
	;
	v1182 = v1180
	goto L225
L225:
	;
	v1188 = v1079 + int32(20)
	v1191 = v1085 + int32(1)
	v1193 = v1182
	goto L206
L226:
	;
	goto L203
L227:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 416, 4))) = v1236
	if v1236 == int32(0) {
		goto L166
	} else {
		goto L228
	}
L228:
	;
	v1241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 136, 4)))
	v1242 = F_alloc_root(m, v1241, v1234)
	mBase = m.M
	v1243 = m.ExcPending
	if v1243 != 0 {
		goto L140
	} else {
		goto L229
	}
L229:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 420, 4))) = v1242
	if v1242 == int32(0) {
		goto L166
	} else {
		goto L230
	}
L230:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 132, 4))) = v1204
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 144, 4))) = v1210
	v1249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1249)), 0, 4)))
	v1253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1252)), 320, 4)))
	v1254 = m.T0[v1253].(func(*base.Module, int32, int32, int32) int32)(m, v1249, v38+int32(96), l2)
	mBase = m.M
	v1255 = m.ExcPending
	if v1255 != 0 {
		goto L140
	} else {
		goto L231
	}
L231:
	;
	if v1254 == int32(0) {
		v798 = v918
		goto L161
	} else {
		goto L232
	}
L232:
	;
	v1258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 0, 4)))
	switch v1258 {
	case 0:
		goto L234
	case 1, 2:
		v798 = v918
		goto L161
	default:
		goto L233
	}
L233:
	;
	v1275 = int32(0)
	goto L235
L234:
	;
	v1259 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 558, 1))) = uint8(v1259)
	goto L166
L235:
	;
	v1297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 144, 4)))
	if base.Ui32(v1297) <= base.Ui32(v1275) {
		v798 = v918
		goto L161
	} else {
		goto L237
	}
L237:
	;
	v1300 = v1275 << (uint(int32(2)) % 32)
	v1301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 8, 4)))
	v1303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1300+v1301)), 0, 4)))
	if v1303 != 0 {
		goto L238
	} else {
		goto L239
	}
L238:
	;
	goto L242
L239:
	;
	goto L240
L240:
	;
	v1275 = v1275 + int32(1)
	goto L235
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = int32(16257352)
	v1994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	if v1994 == int32(0) {
		goto L438
	} else {
		goto L439
	}
L242:
	;
	v1304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v1304 != 0 {
		goto L248
	} else {
		goto L249
	}
L243:
	;
	goto L241
L244:
	;
	v1948 = int32(m.ExcTag)
	v1949 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v38
	v1954 = F__ZN18Json_writer_objectD2Ev(m, v38+int32(16))
	mBase = m.M
	v1955 = m.ExcPending
	if v1955 != 0 {
		goto L140
	} else {
		goto L437
	}
L245:
	;
	v1345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1303)), 56, 4)))
	if v1345 == int32(0) {
		goto L260
	} else {
		goto L261
	}
L246:
	;
	v1344 = v1303 + int32(16)
	goto L245
L247:
	;
	v1314 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 1))) = uint8(v1314)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = int32(16257352)
	v1318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4))) = v1318
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4))) = v1318
	if v1318 == v1314 {
		goto L246
	} else {
		goto L252
	}
L248:
	;
	v1305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1304)), 36, 4)))
	if v1305 == int32(0) {
		goto L247
	} else {
		goto L251
	}
L249:
	;
	goto L250
L250:
	;
	v1308 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 8, 1))) = uint8(v1308)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v785)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 16, 4))) = int32(16257352)
	goto L246
L251:
	;
	goto L250
L252:
	;
	goto L253
L253:
	;
	F__ZN11Json_writer12start_objectEv(m, v1318)
	mBase = m.M
	v1324 = m.ExcPending
	if v1324 != 0 {
		goto L255
	} else {
		goto L256
	}
L254:
	;
	v1326 = v1303 + int32(16)
	v1327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	if v1327 == int32(0) {
		v1344 = v1326
		goto L245
	} else {
		goto L257
	}
L255:
	;
	goto L140
L256:
	;
	goto L254
L257:
	;
	v1330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1303)), 16, 4)))
	v1332 = F__ZN11Json_writer10add_memberEPKc(m, v1327, int32(8637119))
	mBase = m.M
	v1333 = m.ExcPending
	if v1333 != 0 {
		goto L244
	} else {
		goto L258
	}
L258:
	;
	v1334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4)))
	v1335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1330)), 24, 4)))
	v1336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1330)), 28, 4)))
	F__ZN11Json_writer7add_strEPKcm(m, v1334, v1335, v1336)
	mBase = m.M
	v1338 = m.ExcPending
	if v1338 != 0 {
		goto L244
	} else {
		goto L259
	}
L259:
	;
	v1344 = v1326
	goto L245
L260:
	;
	v1348 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 558, 1))) = uint8(v1348)
	v1350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	if v1350 == int32(0) {
		goto L241
	} else {
		goto L263
	}
L261:
	;
	goto L262
L262:
	;
	v1363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4)))
	v1364 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = v1364
	v1366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1303)), 56, 4)))
	if v1366 == v1364 {
		goto L267
	} else {
		goto L268
	}
L263:
	;
	v1357 = F__ZN18Json_writer_object3addIivEERS_PKcT_(m, v38+int32(16), int32(8572990), int32(0))
	mBase = m.M
	v1358 = m.ExcPending
	if v1358 != 0 {
		goto L244
	} else {
		goto L264
	}
L264:
	;
	v1361 = F__ZN18Json_writer_object3addEPKcS1_(m, v1357, int32(8624829), int32(8652402))
	mBase = m.M
	v1362 = m.ExcPending
	if v1362 != 0 {
		goto L244
	} else {
		goto L265
	}
L265:
	;
	goto L241
L266:
	;
	v1899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1344)), 0, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1899)), 104, 8))) = base.F64_div(v1872, v45)
	v1902 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 20, 4)))
	if v1902 == int32(0) {
		goto L241
	} else {
		goto L434
	}
L267:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = v1363
	v1872 = float64(0)
	goto L266
L268:
	;
	goto L269
L269:
	;
	v1371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1852, 4))) = int32(64)
	v1374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1303)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1864, 4))) = v1303
	v1376 = int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2796, 2))) = uint16(v1376)
	v1378 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1892, 4))) = v1378
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2792, 4))) = v1378
	v1382, v1382__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v38, int32(1876), v1382, v1382__h)
	v1385 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 416, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1868, 8))) = v1385
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1848, 4))) = v1275
	v1389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1300+v787)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1216, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1860, 4))) = v1389
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1856, 4))) = v38 + int32(96)
	v1396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1371)), 10300, 4)))
	if v1396 != 0 {
		goto L272
	} else {
		goto L273
	}
L270:
	;
	v1445 = float64(0)
	goto L280
L271:
	;
	v1407 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1804, 1))) = uint8(v1407)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1792, 4))) = int32(16762568)
	v1411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1396)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1800, 4))) = v1411
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1796, 4))) = v1411
	if v1411 == v1407 {
		v1423 = v1407
		goto L270
	} else {
		goto L276
	}
L272:
	;
	v1397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1396)), 36, 4)))
	if v1397 == int32(0) {
		goto L271
	} else {
		goto L275
	}
L273:
	;
	goto L274
L274:
	;
	v1400 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 8, 1))) = uint8(v1400)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1792, 4))) = int32(16762568)
	v1423 = v1400
	goto L270
L275:
	;
	goto L274
L276:
	;
	v1418 = F__ZN11Json_writer10add_memberEPKc(m, v1411, int32(8495410))
	mBase = m.M
	v1419 = m.ExcPending
	if v1419 != 0 {
		goto L244
	} else {
		goto L277
	}
L277:
	;
	F__ZN11Json_writer11start_arrayEv(m, v1411)
	mBase = m.M
	v1421 = m.ExcPending
	if v1421 != 0 {
		goto L244
	} else {
		goto L278
	}
L278:
	;
	v1423 = v1411
	goto L270
L279:
	;
	if v1423 != 0 {
		goto L422
	} else {
		goto L423
	}
L280:
	;
	goto L283
L281:
	;
	v1835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 100, 4)))
	v1836 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1835)), 392, 8)))
	v1844 = v1836
	v1847 = v1832
	goto L279
L282:
	;
	goto L281
L283:
	;
	v1464 = F__Z22sel_arg_range_seq_nextPvP18st_key_multi_range(m, v38+int32(1848), v38+int32(1808))
	mBase = m.M
	v1465 = m.ExcPending
	if v1465 != 0 {
		goto L285
	} else {
		goto L288
	}
L284:
	;
	v1820 = float64(1.7976931348623157e+308)
	if base.F64_ne(v1798, v1820) != 0 {
		v1445 = base.F64_add(v1445, v1798)
		goto L280
	} else {
		goto L421
	}
L285:
	;
	v1810 = int32(m.ExcTag)
	v1811 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v38
	v1816 = F__ZN17Json_writer_arrayD2Ev(m, v38+int32(1792))
	mBase = m.M
	v1817 = m.ExcPending
	if v1817 != 0 {
		goto L244
	} else {
		goto L420
	}
L286:
	;
	if v1468 != 0 {
		goto L345
	} else {
		goto L346
	}
L287:
	;
	v1581 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1660, 1))))
	if v1581 != int32(1) {
		goto L286
	} else {
		goto L338
	}
L288:
	;
	if v1464 == int32(0) {
		goto L289
	} else {
		goto L290
	}
L289:
	;
	v1468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1812, 4)))
	v1469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1844, 4)))
	v1470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1828, 4)))
	v1471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1820, 4)))
	v1472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1371)), 10300, 4)))
	if v1472 == int32(0) {
		goto L286
	} else {
		goto L292
	}
L290:
	;
	goto L291
L291:
	;
	if base.F64_ne(v1445, float64(0)) != 0 {
		v1832 = v1445
		goto L282
	} else {
		goto L334
	}
L292:
	;
	v1475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1472)), 36, 4)))
	if v1475 != 0 {
		goto L286
	} else {
		goto L293
	}
L293:
	;
	v1476 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1656, 4))) = v1476
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1644, 4))) = v38 + int32(1662)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1660, 2))) = uint16(v1476)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1648, 8))) = int64(549755813888)
	v1484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1640, 4))) = v1484
	goto L294
L294:
	;
	v1487 = v38 + int32(1640)
	v1489 = v38 + int32(1808)
	v1490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1489)), 4, 4)))
	if v1490 == int32(0) {
		goto L297
	} else {
		goto L298
	}
L296:
	;
	v1553 = int32(m.ExcTag)
	v1554 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v38
	v1557 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1660, 1))))
	if v1557 == int32(1) {
		goto L326
	} else {
		goto L327
	}
L297:
	;
	v1518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 24, 4)))
	v1519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 28, 4)))
	v1520 = F__ZN6String6appendEPKcm(m, v1487, v1518, v1519)
	mBase = m.M
	v1521 = m.ExcPending
	if v1521 != 0 {
		goto L296
	} else {
		goto L310
	}
L298:
	;
	v1493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1489)), 0, 4)))
	v1494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 0, 4)))
	v1495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1494)), 228, 4)))
	v1496 = m.T0[v1495].(func(*base.Module, int32) int32)(m, v1374)
	mBase = m.M
	v1497 = m.ExcPending
	if v1497 != 0 {
		goto L296
	} else {
		goto L299
	}
L299:
	;
	F__ZN5Field20print_key_part_valueEP6StringPKhj(m, v1374, v1487, v1493, v1496)
	mBase = m.M
	v1499 = m.ExcPending
	if v1499 != 0 {
		goto L296
	} else {
		goto L300
	}
L300:
	;
	v1500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1489)), 12, 4)))
	if v1500 == int32(3) {
		goto L301
	} else {
		goto L302
	}
L301:
	;
	v1505 = F__ZN6String6appendEPKcm(m, v1487, int32(8926620), int32(3))
	mBase = m.M
	v1506 = m.ExcPending
	if v1506 != 0 {
		goto L296
	} else {
		goto L304
	}
L302:
	;
	goto L303
L303:
	;
	if base.Ui32(v1500) <= base.Ui32(int32(1)) {
		goto L305
	} else {
		goto L306
	}
L304:
	;
	goto L297
L305:
	;
	v1511 = F__ZN6String6appendEPKcm(m, v1487, int32(8926524), int32(4))
	mBase = m.M
	v1512 = m.ExcPending
	if v1512 != 0 {
		goto L296
	} else {
		goto L308
	}
L306:
	;
	goto L307
L307:
	;
	v1515 = F__ZN6String6appendEPKcm(m, v1487, int32(8926520), int32(3))
	mBase = m.M
	v1516 = m.ExcPending
	if v1516 != 0 {
		goto L296
	} else {
		goto L309
	}
L308:
	;
	goto L297
L309:
	;
	goto L297
L310:
	;
	v1522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1489)), 20, 4)))
	if v1522 != 0 {
		goto L311
	} else {
		goto L312
	}
L311:
	;
	v1523 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1489)), 28, 4)))
	switch v1523 - int32(3) {
	case 0:
		goto L316
	case 1:
		goto L317
	default:
		goto L315
	}
L312:
	;
	goto L313
L313:
	;
	v1545 = F__ZN13Binary_string10c_ptr_safeEv(m, v38+int32(1644))
	mBase = m.M
	v1546 = m.ExcPending
	if v1546 != 0 {
		goto L296
	} else {
		goto L323
	}
L314:
	;
	v1538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1489)), 16, 4)))
	v1539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 0, 4)))
	v1540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1539)), 228, 4)))
	v1541 = m.T0[v1540].(func(*base.Module, int32) int32)(m, v1374)
	mBase = m.M
	v1542 = m.ExcPending
	if v1542 != 0 {
		goto L296
	} else {
		goto L321
	}
L315:
	;
	v1536 = F__ZN6String6appendEPKcm(m, v1487, int32(8926520), int32(3))
	mBase = m.M
	v1537 = m.ExcPending
	if v1537 != 0 {
		goto L296
	} else {
		goto L320
	}
L316:
	;
	v1532 = F__ZN6String6appendEPKcm(m, v1487, int32(8926524), int32(4))
	mBase = m.M
	v1533 = m.ExcPending
	if v1533 != 0 {
		goto L296
	} else {
		goto L319
	}
L317:
	;
	v1528 = F__ZN6String6appendEPKcm(m, v1487, int32(8926620), int32(3))
	mBase = m.M
	v1529 = m.ExcPending
	if v1529 != 0 {
		goto L296
	} else {
		goto L318
	}
L318:
	;
	goto L314
L319:
	;
	goto L314
L320:
	;
	goto L314
L321:
	;
	F__ZN5Field20print_key_part_valueEP6StringPKhj(m, v1374, v1487, v1538, v1541)
	mBase = m.M
	v1544 = m.ExcPending
	if v1544 != 0 {
		goto L296
	} else {
		goto L322
	}
L322:
	;
	goto L313
L323:
	;
	if v1423 == int32(0) {
		goto L287
	} else {
		goto L324
	}
L324:
	;
	v1549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1648, 4)))
	F__ZN11Json_writer7add_strEPKcm(m, v1423, v1545, v1549)
	mBase = m.M
	v1551 = m.ExcPending
	if v1551 != 0 {
		goto L296
	} else {
		goto L325
	}
L325:
	;
	goto L287
L326:
	;
	v1560 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1660, 1))) = uint8(v1560)
	goto L329
L327:
	;
	goto L328
L328:
	;
	{
		m.ExcTag = uint32(v1553)
		m.ExcVals[0] = uint64(v1554)
		m.ExcPending = 1
	}
	goto L285
L329:
	;
	v1562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1644, 4)))
	F_my_free(m, v1562)
	mBase = m.M
	v1564 = m.ExcPending
	if v1564 != 0 {
		goto L331
	} else {
		goto L332
	}
L330:
	;
	goto L328
L331:
	;
	m.ExcPending = 0
	m.G0 = v38
	F__ZSt9terminatev(m)
	mBase = m.M
	v1570 = m.ExcPending
	if v1570 != 0 {
		goto L285
	} else {
		goto L333
	}
L332:
	;
	goto L330
L333:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L334:
	;
	v1576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 100, 4)))
	v1577 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1576)), 392, 8)))
	if v1577 != int64(0) {
		goto L335
	} else {
		goto L336
	}
L335:
	;
	v1580 = float64(1)
	goto L337
L336:
	;
	v1580 = float64(0)
	goto L337
L337:
	;
	v1844 = v1577
	v1847 = v1580
	goto L279
L338:
	;
	v1584 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1660, 1))) = uint8(v1584)
	goto L339
L339:
	;
	v1586 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1644, 4)))
	F_my_free(m, v1586)
	mBase = m.M
	v1588 = m.ExcPending
	if v1588 != 0 {
		goto L341
	} else {
		goto L342
	}
L340:
	;
	goto L286
L341:
	;
	m.ExcPending = 0
	m.G0 = v38
	F__ZSt9terminatev(m)
	mBase = m.M
	v1594 = m.ExcPending
	if v1594 != 0 {
		goto L285
	} else {
		goto L343
	}
L342:
	;
	goto L340
L343:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L344:
	;
	goto L284
L345:
	;
	v1601 = v38 + int32(1808)
	goto L347
L346:
	;
	v1601 = int32(0)
	goto L347
L347:
	;
	if v1470 != 0 {
		goto L348
	} else {
		goto L349
	}
L348:
	;
	v1603 = v38 + int32(1824)
	goto L350
L349:
	;
	v1603 = int32(0)
	goto L350
L350:
	;
	v1606 = v1469 | base.B2i32(v1468 == int32(0))
	if v1470 != 0 {
		goto L351
	} else {
		goto L352
	}
L351:
	;
	v1609 = v1606
	goto L353
L352:
	;
	v1609 = v1606 | int32(2)
	goto L353
L353:
	;
	if v1471 == int32(3) {
		goto L354
	} else {
		goto L355
	}
L354:
	;
	v1614 = v1609 | int32(4)
	goto L356
L355:
	;
	v1614 = v1609
	goto L356
L356:
	;
	if v1471 == int32(4) {
		goto L357
	} else {
		goto L358
	}
L357:
	;
	v1619 = v1614 | int32(8)
	goto L359
L358:
	;
	v1619 = v1614
	goto L359
L359:
	;
	v1620 = int32(0)
	v1621 = float64(0)
	v1622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 12, 4)))
	v1623 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 392, 8)))
	v1624 = base.F64_convert_i64_u(v1623)
	v1625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 116, 4)))
	if v1625 == v1620 {
		v1798 = v1624
		goto L344
	} else {
		goto L360
	}
L360:
	;
	v1628 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 530, 1))))
	if v1628 != int32(1) {
		v1798 = v1624
		goto L344
	} else {
		goto L361
	}
L361:
	;
	v1631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1625)), 12, 4)))
	v1635 = base.F64_mul(base.F64_div(base.F64_convert_i32_u(v1631), float64(100000)), v1624)
	v1636 = base.F64_sub(v1624, v1635)
	v1637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 8, 4)))
	if v1601 == int32(0) {
		v1650 = v1620
		goto L362
	} else {
		goto L363
	}
L362:
	;
	if v1650 != 0 {
		goto L366
	} else {
		goto L367
	}
L363:
	;
	if v1637 == int32(0) {
		v1650 = v1620
		goto L362
	} else {
		goto L364
	}
L364:
	;
	v1642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1601)), 0, 4)))
	v1643 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1642)), 0, 1))))
	if v1643 == int32(0) {
		v1650 = v1620
		goto L362
	} else {
		goto L365
	}
L365:
	;
	v1650 = base.B2i32(v1619&int32(4) == int32(0))
	goto L362
L366:
	;
	v1652 = v1635
	goto L368
L367:
	;
	v1652 = float64(0)
	goto L368
L368:
	;
	if base.F64_lt(v1636, float64(1)) != 0 {
		v1798 = v1652
		goto L344
	} else {
		goto L369
	}
L369:
	;
	v1655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1622)), 32, 4)))
	if v1601 == int32(0) {
		goto L371
	} else {
		goto L372
	}
L370:
	;
	v1798 = v1787
	goto L344
L371:
	;
	v1718 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1625)), 0, 1))))
	if v1718&int32(24) != 0 {
		v1777 = v1636
		goto L393
	} else {
		goto L394
	}
L372:
	;
	if v1603 == int32(0) {
		goto L371
	} else {
		goto L373
	}
L373:
	;
	v1660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1601)), 4, 4)))
	v1661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1603)), 4, 4)))
	if v1660 != v1661 {
		goto L371
	} else {
		goto L374
	}
L374:
	;
	v1663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1601)), 0, 4)))
	v1664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1603)), 0, 4)))
	v1665 = int32(0)
	if v1660 == v1665 {
		v1689 = v1665
		goto L376
	} else {
		goto L377
	}
L375:
	;
	if v1689 != 0 {
		goto L371
	} else {
		goto L384
	}
L376:
	;
	goto L375
L377:
	;
	v1670 = v1663
	v1671 = v1664
	v1672 = v1660
	goto L378
L378:
	;
	v1676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1670)), 0, 1))))
	v1677 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 0, 1))))
	if v1676 == v1677 {
		goto L380
	} else {
		goto L381
	}
L379:
	;
	v1689 = v1676 - v1677
	goto L376
L380:
	;
	v1679 = int32(1)
	v1684 = v1672 - v1679
	if v1684 != 0 {
		v1670 = v1670 + v1679
		v1671 = v1671 + v1679
		v1672 = v1684
		goto L378
	} else {
		goto L383
	}
L381:
	;
	goto L382
L382:
	;
	goto L379
L383:
	;
	v1689 = v1665
	goto L376
L384:
	;
	if v1650 != 0 {
		v1787 = v1635
		goto L370
	} else {
		goto L385
	}
L385:
	;
	v1692 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1625)), 24, 8)))
	v1695 = base.F64_div(base.F64_convert_i64_u(v1692), float64(100000))
	if base.F64_gt(v1695, float64(1.000001)) == int32(0) {
		goto L386
	} else {
		goto L387
	}
L386:
	;
	if base.F64_ne(v1695, float64(0)) != 0 {
		v1787 = v1695
		goto L370
	} else {
		goto L392
	}
L387:
	;
	v1700 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1625)), 0, 1))))
	if v1700&int32(24) != 0 {
		goto L386
	} else {
		goto L388
	}
L388:
	;
	v1703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1625)), 32, 4)))
	if v1703 == int32(0) {
		v1787 = v1695
		goto L370
	} else {
		goto L389
	}
L389:
	;
	v1706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1655)), 2212, 4)))
	if base.Ui32(v1706) < base.Ui32(int32(4)) {
		v1787 = v1695
		goto L370
	} else {
		goto L390
	}
L390:
	;
	v1710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1703)), 0, 4)))
	v1711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1710)), 32, 4)))
	v1712 = m.T0[v1711].(func(*base.Module, int32, int32, int32, float64) float64)(m, v1703, v1374, v1601, base.F64_div(v1695, v1636))
	mBase = m.M
	v1713 = m.ExcPending
	if v1713 != 0 {
		goto L285
	} else {
		goto L391
	}
L391:
	;
	v1798 = base.F64_mul(v1636, v1712)
	goto L344
L392:
	;
	v1798 = v1624
	goto L344
L393:
	;
	if v1650 != 0 {
		goto L417
	} else {
		goto L418
	}
L394:
	;
	v1721 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1625)), 24, 8)))
	v1724 = base.F64_div(base.F64_convert_i64_u(v1721), float64(100000))
	v1725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1625)), 32, 4)))
	if v1725 == int32(0) {
		goto L395
	} else {
		goto L396
	}
L395:
	;
	if v1601 == int32(0) {
		v1754 = v1621
		goto L399
	} else {
		goto L400
	}
L396:
	;
	v1728 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1655)), 2212, 4)))
	if base.Ui32(v1728) < base.Ui32(int32(4)) {
		goto L395
	} else {
		goto L397
	}
L397:
	;
	v1732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1725)), 0, 4)))
	v1733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1732)), 36, 4)))
	v1734 = m.T0[v1733].(func(*base.Module, int32, int32, int32, int32, float64) float64)(m, v1725, v1374, v1601, v1603, base.F64_div(v1724, v1636))
	mBase = m.M
	v1735 = m.ExcPending
	if v1735 != 0 {
		goto L285
	} else {
		goto L398
	}
L398:
	;
	v1777 = base.F64_mul(v1636, v1734)
	goto L393
L399:
	;
	if v1603 != 0 {
		goto L408
	} else {
		goto L409
	}
L400:
	;
	v1739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1601)), 0, 4)))
	if v1637 != 0 {
		goto L401
	} else {
		goto L402
	}
L401:
	;
	v1740 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1739)), 0, 1))))
	if v1740 != 0 {
		v1754 = v1621
		goto L399
	} else {
		goto L404
	}
L402:
	;
	goto L403
L403:
	;
	v1741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 0, 4)))
	v1742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1741)), 228, 4)))
	v1743 = m.T0[v1742].(func(*base.Module, int32) int32)(m, v1374)
	mBase = m.M
	v1744 = m.ExcPending
	if v1744 != 0 {
		goto L285
	} else {
		goto L405
	}
L404:
	;
	goto L403
L405:
	;
	F__Z22store_key_image_to_recP5FieldPhj(m, v1374, v1739, v1743)
	mBase = m.M
	v1746 = m.ExcPending
	if v1746 != 0 {
		goto L285
	} else {
		goto L406
	}
L406:
	;
	v1747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1625)), 4, 4)))
	v1748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1625)), 8, 4)))
	v1749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 0, 4)))
	v1750 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1749)), 520, 4)))
	v1751 = m.T0[v1750].(func(*base.Module, int32, int32, int32) float64)(m, v1374, v1747, v1748)
	mBase = m.M
	v1752 = m.ExcPending
	if v1752 != 0 {
		goto L285
	} else {
		goto L407
	}
L407:
	;
	v1754 = v1751
	goto L399
L408:
	;
	v1755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1603)), 0, 4)))
	v1756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 0, 4)))
	v1757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1756)), 228, 4)))
	v1758 = m.T0[v1757].(func(*base.Module, int32) int32)(m, v1374)
	mBase = m.M
	v1759 = m.ExcPending
	if v1759 != 0 {
		goto L285
	} else {
		goto L411
	}
L409:
	;
	v1769 = float64(1)
	goto L410
L410:
	;
	v1771 = base.F64_mul(v1636, base.F64_sub(v1769, v1754))
	if base.F64_gt(v1724, v1771) != 0 {
		goto L414
	} else {
		goto L415
	}
L411:
	;
	F__Z22store_key_image_to_recP5FieldPhj(m, v1374, v1755, v1758)
	mBase = m.M
	v1761 = m.ExcPending
	if v1761 != 0 {
		goto L285
	} else {
		goto L412
	}
L412:
	;
	v1762 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1625)), 4, 4)))
	v1763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1625)), 8, 4)))
	v1764 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1374)), 0, 4)))
	v1765 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1764)), 520, 4)))
	v1766 = m.T0[v1765].(func(*base.Module, int32, int32, int32) float64)(m, v1374, v1762, v1763)
	mBase = m.M
	v1767 = m.ExcPending
	if v1767 != 0 {
		goto L285
	} else {
		goto L413
	}
L413:
	;
	v1769 = v1766
	goto L410
L414:
	;
	v1773 = v1724
	goto L416
L415:
	;
	v1773 = v1771
	goto L416
L416:
	;
	v1777 = v1773
	goto L393
L417:
	;
	v1780 = base.F64_add(v1635, v1777)
	goto L419
L418:
	;
	v1780 = v1777
	goto L419
L419:
	;
	v1787 = v1780
	goto L370
L420:
	;
	{
		m.ExcTag = uint32(v1810)
		m.ExcVals[0] = uint64(v1811)
		m.ExcPending = 1
	}
	goto L244
L421:
	;
	v1832 = v1820
	goto L282
L422:
	;
	goto L425
L423:
	;
	goto L424
L424:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10364, 4))) = v1363
	v1859 = base.F64_convert_i64_u(v1844)
	if base.F64_gt(v1859, v1847) != 0 {
		goto L430
	} else {
		goto L431
	}
L425:
	;
	F__ZN11Json_writer9end_arrayEv(m, v1423)
	mBase = m.M
	v1851 = m.ExcPending
	if v1851 != 0 {
		goto L427
	} else {
		goto L428
	}
L426:
	;
	goto L424
L427:
	;
	m.ExcPending = 0
	m.G0 = v38
	F__ZSt9terminatev(m)
	mBase = m.M
	v1857 = m.ExcPending
	if v1857 != 0 {
		goto L244
	} else {
		goto L429
	}
L428:
	;
	goto L426
L429:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L430:
	;
	v1861 = v1847
	goto L432
L431:
	;
	v1861 = v1859
	goto L432
L432:
	;
	if base.F64_eq(v1861, float64(1.7976931348623157e+308)) != 0 {
		goto L241
	} else {
		goto L433
	}
L433:
	;
	v1872 = v1861
	goto L266
L434:
	;
	v1905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1344)), 0, 4)))
	v1906 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1905)), 104, 8)))
	v1908 = F__ZN11Json_writer10add_memberEPKc(m, v1902, int32(8572990))
	mBase = m.M
	v1909 = m.ExcPending
	if v1909 != 0 {
		goto L244
	} else {
		goto L435
	}
L435:
	;
	v1910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 24, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v1910, v1906)
	mBase = m.M
	v1912 = m.ExcPending
	if v1912 != 0 {
		goto L244
	} else {
		goto L436
	}
L436:
	;
	goto L243
L437:
	;
	{
		m.ExcTag = uint32(v1948)
		m.ExcVals[0] = uint64(v1949)
		m.ExcPending = 1
	}
	goto L140
L438:
	;
	if v1345 == int32(0) {
		goto L166
	} else {
		goto L446
	}
L439:
	;
	v1997 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 28, 1))))
	if v1997&int32(1) != 0 {
		goto L438
	} else {
		goto L440
	}
L440:
	;
	goto L441
L441:
	;
	F__ZN11Json_writer10end_objectEv(m, v1994)
	mBase = m.M
	v2001 = m.ExcPending
	if v2001 != 0 {
		goto L443
	} else {
		goto L444
	}
L442:
	;
	goto L438
L443:
	;
	m.ExcPending = 0
	m.G0 = v38
	F__ZSt9terminatev(m)
	mBase = m.M
	v2007 = m.ExcPending
	if v2007 != 0 {
		goto L140
	} else {
		goto L445
	}
L444:
	;
	goto L442
L445:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L446:
	;
	goto L240
L447:
	;
	v2091 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1308, 4)))
	v2096 = v2091
	goto L141
L448:
	;
	F__ZN11Json_writer9end_arrayEv(m, v2096)
	mBase = m.M
	v2128 = m.ExcPending
	if v2128 != 0 {
		goto L140
	} else {
		goto L451
	}
L449:
	;
	goto L450
L450:
	;
	v2129 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1316, 1))) = uint8(v2129)
	v2132 = v38 + int32(1352)
	v2141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v2142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2132)), 0, 4)))
	v2143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 16, 4)))
	v2144 = int32(63)
	v2146 = int32(6)
	v2147 = int32(base.Ui32(v2143+v2144) >> (uint(v2146) % 32))
	v2148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2132)), 16, 4)))
	v2152 = int32(base.Ui32(v2148+v2144) >> (uint(v2146) % 32))
	if base.Ui32(v2147) < base.Ui32(v2152) {
		goto L454
	} else {
		goto L455
	}
L451:
	;
	goto L450
L452:
	;
	v2276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v2276 == int32(0) {
		goto L483
	} else {
		goto L484
	}
L453:
	;
	v2260 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2251)), 0, 8)))
	v2261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2250)), 0, 8)))
	if base.Ui32(v2143) < base.Ui32(v2148) {
		goto L477
	} else {
		goto L478
	}
L454:
	;
	v2154 = v2147
	goto L456
L455:
	;
	v2154 = v2152
	goto L456
L456:
	;
	if base.Ui32(v2154) < base.Ui32(int32(2)) {
		goto L457
	} else {
		goto L458
	}
L457:
	;
	v2250 = v2142
	v2251 = v2141
	goto L453
L458:
	;
	goto L459
L459:
	;
	v2158 = v2141 ^ int32(-1)
	v2161 = v2141 + v2154<<(uint(int32(3))%32)
	v2162 = int32(8)
	v2163 = v2161 - v2162
	v2165 = v2141 + v2162
	if base.Ui32(v2165) < base.Ui32(v2163) {
		goto L462
	} else {
		goto L463
	}
L460:
	;
	v2231 = v2221
	v2232 = v2222
	goto L474
L461:
	;
	v2221 = v2142
	v2222 = v2141
	goto L460
L462:
	;
	v2167 = v2163
	goto L464
L463:
	;
	v2167 = v2165
	goto L464
L464:
	;
	v2168 = v2158 + v2167
	if base.Ui32(v2168) < base.Ui32(int32(152)) {
		goto L461
	} else {
		goto L465
	}
L465:
	;
	v2172 = v2161 - int32(8)
	if base.Ui32(v2165) < base.Ui32(v2172) {
		goto L466
	} else {
		goto L467
	}
L466:
	;
	v2174 = v2172
	goto L468
L467:
	;
	v2174 = v2165
	goto L468
L468:
	;
	v2179 = (v2174+v2158)&int32(-8) + int32(8)
	if base.B2i32(base.Ui32(v2141) < base.Ui32(v2142+v2179))&base.B2i32(base.Ui32(v2142) < base.Ui32(v2179+v2141)) != 0 {
		goto L461
	} else {
		goto L469
	}
L469:
	;
	v2185 = int32(3)
	v2188 = int32(base.Ui32(v2168)>>(uint(v2185)%32)) + int32(1)
	v2190 = v2188 & int32(1073741822)
	v2192 = v2190 << (uint(v2185) % 32)
	v2193 = v2142 + v2192
	v2194 = v2192 + v2141
	v2197 = v2141
	v2198 = v2142
	v2199 = v2190
	goto L470
L470:
	;
	v2205 = int32(0)
	base.Simd_p_fx108(m, v2197, v2198)
	v2212 = int32(16)
	v2217 = v2199 - int32(2)
	if v2217 != 0 {
		v2197 = v2197 + v2212
		v2198 = v2198 + v2212
		v2199 = v2217
		goto L470
	} else {
		goto L472
	}
L471:
	;
	if v2190 == v2188 {
		v2250 = v2193
		v2251 = v2194
		goto L453
	} else {
		goto L473
	}
L472:
	;
	goto L471
L473:
	;
	v2221 = v2193
	v2222 = v2194
	goto L460
L474:
	;
	v2241 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2232)), 0, 8)))
	v2242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2231)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2232)), 0, 8))) = v2241 | v2242
	v2245 = int32(8)
	v2246 = v2231 + v2245
	v2248 = v2232 + v2245
	if base.Ui32(v2248) < base.Ui32(v2163) {
		v2231 = v2246
		v2232 = v2248
		goto L474
	} else {
		goto L476
	}
L475:
	;
	v2250 = v2246
	v2251 = v2248
	goto L453
L476:
	;
	goto L475
L477:
	;
	v2264 = v2143
	goto L479
L478:
	;
	v2264 = v2148
	goto L479
L479:
	;
	v2267 = int64(-1)
	if v2264&int32(63) != 0 {
		goto L480
	} else {
		goto L481
	}
L480:
	;
	v2272 = int64(-1)<<(uint(base.I64_extend_i32_u(v2264))%64) ^ v2267
	goto L482
L481:
	;
	v2272 = v2267
	goto L482
L482:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2251)), 0, 8))) = v2260 | v2261&v2272
	goto L452
L483:
	;
	v2899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1340, 4)))
	if v2899 == int32(0) {
		goto L137
	} else {
		goto L571
	}
L484:
	;
	v2279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2208, 4)))
	v2282 = base.I32_trunc_sat_f64_u(base.F64_mul(v45, float64(0.1)))
	if base.Ui32(v2279) < base.Ui32(v2282) {
		goto L485
	} else {
		goto L486
	}
L485:
	;
	v2284 = v2279
	goto L487
L486:
	;
	v2284 = v2282
	goto L487
L487:
	;
	if base.Ui32(v2284) < base.Ui32(int32(11)) {
		goto L483
	} else {
		goto L488
	}
L488:
	;
	v2287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2212, 4)))
	if base.Ui32(v2287) < base.Ui32(int32(5)) {
		goto L483
	} else {
		goto L489
	}
L489:
	;
	v2293 = F__ZN17Json_writer_arrayC2EP3THDPKc(m, v38+int32(96), l0, int32(8408094))
	mBase = m.M
	v2294 = m.ExcPending
	if v2294 != 0 {
		goto L140
	} else {
		goto L490
	}
L490:
	;
	goto L494
L491:
	;
	v2862 = F__ZN17Json_writer_arrayD2Ev(m, v2293)
	mBase = m.M
	v2863 = m.ExcPending
	if v2863 != 0 {
		goto L140
	} else {
		goto L570
	}
L492:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 432, 4))) = v2307
	goto L491
L493:
	;
	v2789 = F__ZN17Json_writer_arrayD2Ev(m, v2293)
	mBase = m.M
	v2790 = m.ExcPending
	if v2790 != 0 {
		goto L140
	} else {
		goto L569
	}
L494:
	;
	v2295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v2297 = F_alloc_root(m, v2295, int32(16))
	mBase = m.M
	v2298 = m.ExcPending
	if v2298 != 0 {
		goto L496
	} else {
		goto L497
	}
L496:
	;
	v2779 = int32(m.ExcTag)
	v2780 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v38
	v2783 = F__ZN17Json_writer_arrayD2Ev(m, v2293)
	mBase = m.M
	v2784 = m.ExcPending
	if v2784 != 0 {
		goto L140
	} else {
		goto L568
	}
L497:
	;
	if v2297 == int32(0) {
		goto L493
	} else {
		goto L498
	}
L498:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2297)), 4, 4))) = int32(18584248)
	v2303 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2297)), 12, 4))) = v2303
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2297)), 0, 4))) = l1
	v2307 = v2297 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2297)), 8, 4))) = v2307
	v2309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1848, 8))) = int64(4294967848)
	v2312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2309)), 0, 4)))
	v2313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2312)), 408, 4)))
	v2314 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1848, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 8, 8))) = v2314
	v2319 = m.T0[v2313].(func(*base.Module, int32, int32, int32, int32) int32)(m, v2309, v38+int32(8), v2297, v2303)
	mBase = m.M
	v2320 = m.ExcPending
	if v2320 != 0 {
		goto L496
	} else {
		goto L499
	}
L499:
	;
	if v2319 != 0 {
		goto L493
	} else {
		goto L500
	}
L500:
	;
	v2321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2297)), 12, 4)))
	if v2321 == int32(0) {
		goto L491
	} else {
		goto L501
	}
L501:
	;
	v2325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v2326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v2327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2307)), 0, 4)))
	v2328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2327)), 4, 4)))
	if v2328 != 0 {
		goto L503
	} else {
		goto L504
	}
L502:
	;
	if base.Ui32(v2583) < base.Ui32(int32(11)) {
		goto L492
	} else {
		goto L537
	}
L503:
	;
	v2335 = v2327
	v2352 = v2328
	goto L506
L504:
	;
	goto L505
L505:
	;
	v2405 = F__ZN7handler22ha_rnd_init_with_errorEb(m, v2326, int32(1))
	mBase = m.M
	v2406 = m.ExcPending
	if v2406 != 0 {
		goto L496
	} else {
		goto L509
	}
L506:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2352)), 8, 4))) = int32(0)
	v2366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2335)), 0, 4)))
	v2367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2366)), 4, 4)))
	if v2367 != 0 {
		v2335 = v2366
		v2352 = v2367
		goto L506
	} else {
		goto L508
	}
L507:
	;
	goto L505
L508:
	;
	goto L507
L509:
	;
	if v2405 != 0 {
		v2583 = int32(0)
		goto L502
	} else {
		goto L510
	}
L510:
	;
	v2407 = int32(1)
	if base.Ui32(v2284) <= base.Ui32(v2407) {
		goto L511
	} else {
		goto L512
	}
L511:
	;
	v2410 = v2407
	goto L513
L512:
	;
	v2410 = v2284
	goto L513
L513:
	;
	v2418 = int32(0)
	goto L515
L514:
	;
	v2540 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2326)), 352, 4))) = v2540
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2326)), 404, 4))) = v2540
	v2544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2326)), 0, 4)))
	v2545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2544)), 644, 4)))
	v2546 = m.T0[v2545].(func(*base.Module, int32) int32)(m, v2326)
	mBase = m.M
	v2547 = m.ExcPending
	if v2547 != 0 {
		goto L496
	} else {
		goto L536
	}
L515:
	;
	v2446 = F__ZN7handler11ha_rnd_nextEPh(m, v2326, v2325)
	mBase = m.M
	v2447 = m.ExcPending
	if v2447 != 0 {
		goto L496
	} else {
		goto L517
	}
L516:
	;
	v2512 = v2410
	goto L514
L517:
	;
	v2448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10404, 4)))
	if v2448 != 0 {
		goto L518
	} else {
		goto L519
	}
L518:
	;
	F__ZN3THD17send_kill_messageEv(m, l0)
	mBase = m.M
	v2450 = m.ExcPending
	if v2450 != 0 {
		goto L496
	} else {
		goto L521
	}
L519:
	;
	goto L520
L520:
	;
	if v2446 != 0 {
		goto L522
	} else {
		goto L523
	}
L521:
	;
	v2512 = int32(0)
	goto L514
L522:
	;
	if v2446 == int32(137) {
		v2512 = v2418
		goto L514
	} else {
		goto L525
	}
L523:
	;
	goto L524
L524:
	;
	v2455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2307)), 0, 4)))
	v2462 = v2455
	goto L526
L525:
	;
	v2512 = int32(0)
	goto L514
L526:
	;
	v2491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2462)), 4, 4)))
	if v2491 != 0 {
		goto L528
	} else {
		goto L529
	}
L527:
	;
	v2503 = v2418 + int32(1)
	if v2503 != v2410 {
		v2418 = v2503
		goto L515
	} else {
		goto L535
	}
L528:
	;
	v2492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2491)), 0, 4)))
	v2493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2492)), 0, 4)))
	v2494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2493)), 172, 4)))
	v2495 = m.T0[v2494].(func(*base.Module, int32) int32)(m, v2492)
	mBase = m.M
	v2496 = m.ExcPending
	if v2496 != 0 {
		goto L496
	} else {
		goto L531
	}
L529:
	;
	goto L530
L530:
	;
	goto L527
L531:
	;
	if v2495 != 0 {
		goto L532
	} else {
		goto L533
	}
L532:
	;
	v2497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2491)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2491)), 8, 4))) = v2497 + int32(1)
	goto L534
L533:
	;
	goto L534
L534:
	;
	v2501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2462)), 0, 4)))
	v2462 = v2501
	goto L526
L535:
	;
	goto L516
L536:
	;
	v2583 = v2512
	goto L502
L537:
	;
	v2587 = v38 + int32(1852)
	v2595 = v2307
	goto L538
L538:
	;
	v2624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2595)), 0, 4)))
	v2625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2624)), 4, 4)))
	if v2625 == int32(0) {
		goto L492
	} else {
		goto L540
	}
L540:
	;
	v2628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2625)), 8, 4)))
	if v2628 == int32(0) {
		goto L541
	} else {
		goto L542
	}
L541:
	;
	v2631 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2625)), 8, 4))) = v2631
	v2634 = v2631
	goto L543
L542:
	;
	v2634 = v2628
	goto L543
L543:
	;
	v2635 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 424, 8)))
	v2637 = base.F64_div(base.F64_convert_i32_u(v2634), base.F64_convert_i32_u(v2583))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 424, 8))) = base.F64_mul(v2635, v2637)
	v2640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2293)), 4, 4)))
	if v2640 != 0 {
		goto L544
	} else {
		goto L545
	}
L544:
	;
	v2641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10300, 4)))
	if v2641 != 0 {
		goto L549
	} else {
		goto L550
	}
L545:
	;
	goto L546
L546:
	;
	v2688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2625)), 4, 4)))
	if v2688 == int32(0) {
		v2595 = v2624
		goto L538
	} else {
		goto L562
	}
L547:
	;
	goto L555
L548:
	;
	v2651 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1860, 1))) = uint8(v2651)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1848, 4))) = int32(16257352)
	v2655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2641)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1856, 4))) = v2655
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1852, 4))) = v2655
	if v2655 == v2651 {
		goto L547
	} else {
		goto L553
	}
L549:
	;
	v2642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2641)), 36, 4)))
	if v2642 == int32(0) {
		goto L548
	} else {
		goto L552
	}
L550:
	;
	goto L551
L551:
	;
	v2645 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2587)), 8, 1))) = uint8(v2645)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2587)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1848, 4))) = int32(16257352)
	goto L547
L552:
	;
	goto L551
L553:
	;
	F__ZN11Json_writer12start_objectEv(m, v2655)
	mBase = m.M
	v2661 = m.ExcPending
	if v2661 != 0 {
		goto L496
	} else {
		goto L554
	}
L554:
	;
	goto L547
L555:
	;
	v2666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2625)), 0, 4)))
	F__ZN18Json_writer_object3addEPKcP4Item(m, v38+int32(1848), int32(8663322), v2666)
	mBase = m.M
	v2668 = m.ExcPending
	if v2668 != 0 {
		goto L557
	} else {
		goto L558
	}
L556:
	;
	v2685 = F__ZN18Json_writer_objectD2Ev(m, v38+int32(1848))
	mBase = m.M
	v2686 = m.ExcPending
	if v2686 != 0 {
		goto L496
	} else {
		goto L561
	}
L557:
	;
	v2674 = int32(m.ExcTag)
	v2675 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v38
	v2680 = F__ZN18Json_writer_objectD2Ev(m, v38+int32(1848))
	mBase = m.M
	v2681 = m.ExcPending
	if v2681 != 0 {
		goto L496
	} else {
		goto L560
	}
L558:
	;
	v2672 = F__ZN18Json_writer_object3addEPKcd(m, v38+int32(1848), int32(8408197), v2637)
	mBase = m.M
	v2673 = m.ExcPending
	if v2673 != 0 {
		goto L557
	} else {
		goto L559
	}
L559:
	;
	goto L556
L560:
	;
	{
		m.ExcTag = uint32(v2674)
		m.ExcVals[0] = uint64(v2675)
		m.ExcPending = 1
	}
	goto L496
L561:
	;
	goto L546
L562:
	;
	v2691 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2688)), 104, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2688)), 104, 8))) = base.F64_mul(v2637, v2691)
	v2694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2625)), 4, 4)))
	v2695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2694)), 112, 4)))
	if v2695 == int32(0) {
		v2595 = v2624
		goto L538
	} else {
		goto L563
	}
L563:
	;
	if v2695 == v2694 {
		v2595 = v2624
		goto L538
	} else {
		goto L564
	}
L564:
	;
	v2703 = v2695
	goto L565
L565:
	;
	v2734 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2703)), 104, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2703)), 104, 8))) = base.F64_mul(v2637, v2734)
	v2737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2703)), 12, 4)))
	v2738 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2737)), 424, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2737)), 424, 8))) = base.F64_mul(v2637, v2738)
	v2741 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2703)), 112, 4)))
	v2742 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2625)), 4, 4)))
	if v2741 != v2742 {
		v2703 = v2741
		goto L565
	} else {
		goto L567
	}
L566:
	;
	v2595 = v2624
	goto L538
L567:
	;
	goto L566
L568:
	;
	{
		m.ExcTag = uint32(v2779)
		m.ExcVals[0] = uint64(v2780)
		m.ExcPending = 1
	}
	goto L140
L569:
	;
	goto L137
L570:
	;
	goto L483
L571:
	;
	v2902 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 424, 8)))
	v2904 = F__ZN11Json_writer10add_memberEPKc(m, v2899, int32(8408077))
	mBase = m.M
	v2905 = m.ExcPending
	if v2905 != 0 {
		goto L140
	} else {
		goto L572
	}
L572:
	;
	v2906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1344, 4)))
	F__ZN11Json_writer10add_doubleEd(m, v2906, v2902)
	mBase = m.M
	v2908 = m.ExcPending
	if v2908 != 0 {
		goto L140
	} else {
		goto L573
	}
L573:
	;
	goto L139
L574:
	;
	{
		m.ExcTag = uint32(v2944)
		m.ExcVals[0] = uint64(v2945)
		m.ExcPending = 1
	}
	v3085 = v38
	goto L54
L575:
	;
	v3002 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1340, 4)))
	if v3002 == int32(0) {
		goto L19
	} else {
		goto L583
	}
L576:
	;
	v2991 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1332, 1))))
	if v2991&int32(1) != 0 {
		goto L575
	} else {
		goto L577
	}
L577:
	;
	goto L578
L578:
	;
	F__ZN11Json_writer9end_arrayEv(m, v2988)
	mBase = m.M
	v2995 = m.ExcPending
	if v2995 != 0 {
		goto L580
	} else {
		goto L581
	}
L579:
	;
	goto L575
L580:
	;
	m.ExcPending = 0
	m.G0 = v38
	F__ZSt9terminatev(m)
	mBase = m.M
	v3001 = m.ExcPending
	if v3001 != 0 {
		v3085 = v38
		goto L54
	} else {
		goto L582
	}
L581:
	;
	goto L579
L582:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L583:
	;
	v3005 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1348, 1))))
	if v3005&int32(1) != 0 {
		goto L19
	} else {
		goto L584
	}
L584:
	;
	goto L585
L585:
	;
	F__ZN11Json_writer10end_objectEv(m, v3002)
	mBase = m.M
	v3009 = m.ExcPending
	if v3009 != 0 {
		goto L587
	} else {
		goto L588
	}
L587:
	;
	m.ExcPending = 0
	m.G0 = v38
	F__ZSt9terminatev(m)
	mBase = m.M
	v3015 = m.ExcPending
	if v3015 != 0 {
		v3085 = v38
		goto L54
	} else {
		goto L589
	}
L588:
	;
	goto L19
L589:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L590:
	;
	goto L59
L591:
	;
	v3023 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v3024 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 72, 4)))
	v3025 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3024)), 22, 2))))
	v3027 = v3025 - int32(1)
	v3031 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3023+v3027<<(uint(int32(2))%32))), 0, 4)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3031)), 104, 8))) = v552
	v3033 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 312, 4)))
	v3038 = v3033 + int32(base.Ui32(v3027)>>(uint(int32(3))%32))&int32(536870904)
	v3039 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3038)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3038)), 0, 8))) = v3039 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(v3027))
	goto L58
L592:
	;
	{
		m.ExcTag = uint32(v3117)
		m.ExcVals[0] = uint64(v3118)
		m.ExcPending = 1
	}
	v3129 = v3085
	goto L22
L593:
	;
	{
		m.ExcTag = uint32(v3161)
		m.ExcVals[0] = uint64(v3162)
		m.ExcPending = 1
	}
	goto L5
}
func F__Z36check_duplic_insert_without_overlapsP3THDP5TABLE15enum_duplicates(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = int32(1)
	if base.Ui32(v10) < base.Ui32(l1-v10) {
		v46 = v3
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return v46
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 644, 4)))
	if v15 == int32(0) {
		v46 = v3
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v22 = v18 + int32(33)
	v24 = v15
	goto L4
L4:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 1))))
	if v26 != int32(1) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = int32(8733863)
	v35 = int32(1235)
	F_my_error(m, v35, int32(0), v8)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	v32 = v24 - int32(1)
	if v32 != 0 {
		v22 = v22 + int32(120)
		v24 = v32
		goto L4
	} else {
		goto L9
	}
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	v46 = v3
	goto L1
L10:
	;
	return int32(0)
L11:
	;
	v46 = v35
	goto L1
}
func F__Z37row_upd_changes_ord_field_binary_funcP12dict_index_tPK5upd_tPK8dtuple_tPK9row_ext_tm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v149 int32
	_ = v149
	var v158 int32
	_ = v158
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v209 int32
	_ = v209
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v333 int32
	_ = v333
	var v339 int32
	_ = v339
	var v343 int32
	_ = v343
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v422 int32
	_ = v422
	var v428 int32
	_ = v428
	var v434 int32
	_ = v434
	var v441 int32
	_ = v441
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v478 float64
	_ = v478
	var v479 float64
	_ = v479
	var v481 float64
	_ = v481
	var v482 float64
	_ = v482
	var v484 float64
	_ = v484
	var v485 float64
	_ = v485
	var v487 float64
	_ = v487
	var v488 float64
	_ = v488
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v542 int32
	_ = v542
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v603 int32
	_ = v603
	var v611 int32
	_ = v611
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v665 int32
	_ = v665
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v690 int32
	_ = v690
	var v695 int32
	_ = v695
	var v718 int32
	_ = v718
	var v744 int32
	_ = v744
	var v749 int32
	_ = v749
	var v789 int32
	_ = v789
	v20 = m.G0
	v22 = v20 - int32(96)
	m.G0 = v22
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(28))), 0, 4)))
	v30 = int32(base.Ui32(v26)>>(uint(int32(10))%32)) & int32(1023)
	if v30 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	m.G0 = v22 + int32(96)
	return v789
L2:
	;
	v789 = int32(1)
	goto L1
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8568527), int32(8705500), int32(1432))
	mBase = m.M
	v749 = m.ExcPending
	if v749 != 0 {
		goto L61
	} else {
		goto L154
	}
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8770752), int32(8705500), int32(1429))
	mBase = m.M
	v744 = m.ExcPending
	if v744 != 0 {
		goto L61
	} else {
		goto L153
	}
L5:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 92, 4)))
	v47 = int32(0)
	goto L8
L6:
	;
	goto L7
L7:
	;
	v789 = int32(0)
	goto L1
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 4))) = int32(0)
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v59 = v56 + v47*int32(12)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60+int32(8))), 0, 4)))
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
	v66 = v64 & int32(8192)
	if v66 != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	goto L7
L10:
	;
	v718 = v47 + int32(1)
	if v718 != v30 {
		v47 = v718
		goto L8
	} else {
		goto L152
	}
L11:
	;
	if l2 == int32(0) {
		goto L2
	} else {
		goto L41
	}
L12:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(12))), 0, 4)))
	if v69 == int32(0) {
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 28, 4)))
	v112 = int32(base.Ui32(v108)>>(uint(int32(20))%32)) & int32(1023)
	if v112 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L15:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 24, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v82 = v77
	v84 = v69
	goto L16
L16:
	;
	v99 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(21))), 0, 1))))
	if v99&int32(32) != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	goto L10
L18:
	;
	v102 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 2))))
	if v102 == int32(base.Ui32(v72)>>(uint(int32(10))%32))&int32(1023) {
		v214 = v82
		v219 = v60
		goto L11
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v107 = v84 - int32(1)
	if v107 != 0 {
		v82 = v82 + int32(32)
		v84 = v107
		goto L16
	} else {
		goto L22
	}
L21:
	;
	goto L20
L22:
	;
	goto L17
L23:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(12))), 0, 4)))
	if v173 == int32(0) {
		goto L10
	} else {
		goto L34
	}
L24:
	;
	v158 = int32(65535)
	goto L23
L25:
	;
	goto L26
L26:
	;
	v116 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 40, 4)))
	v122 = v116
	v124 = int32(0)
	goto L27
L27:
	;
	v139 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+int32(8))), 0, 2))))
	if v139&int32(4095) == int32(0) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v158 = int32(-1)
	goto L23
L29:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	if v144 == v60 {
		v158 = v124
		goto L23
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	v149 = v124 + int32(1)
	if v112 != v149 {
		v122 = v122 + int32(12)
		v124 = v149
		goto L27
	} else {
		goto L33
	}
L32:
	;
	goto L31
L33:
	;
	goto L28
L34:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v183 = v176
	v184 = v173
	goto L35
L35:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183+int32(21))), 0, 1))))
	if v200&int32(32) != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L10
L37:
	;
	v209 = v184 - int32(1)
	if v209 != 0 {
		v183 = v183 + int32(32)
		v184 = v209
		goto L35
	} else {
		goto L40
	}
L38:
	;
	v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 2))))
	if v203 != v158&int32(65535) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v214 = v183
	v219 = int32(0)
	goto L11
L40:
	;
	goto L36
L41:
	;
	v232 = v63 & int32(1023)
	if v66 != 0 {
		goto L43
	} else {
		goto L44
	}
L42:
	;
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v47 != 0 {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 24, 4)))
	v246 = v233 + int32(base.Ui32(v234)>>(uint(int32(10))%32))&int32(1023)*int32(20)
	goto L42
L44:
	;
	goto L45
L45:
	;
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v246 = v242 + v232*int32(20)
	goto L42
L46:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 8, 4)))
	v491 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 8, 2))))
	v493 = v491 & int32(4095)
	if v493 == int32(0) {
		v639 = v490
		v640 = v246
		goto L99
	} else {
		goto L100
	}
L47:
	;
	if v247&int32(4096) == int32(0) {
		goto L46
	} else {
		goto L48
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = int32(0)
	if l3 != 0 {
		goto L50
	} else {
		goto L51
	}
L49:
	;
	v271 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 4, 1))))
	if v271&int32(1) != 0 {
		goto L58
	} else {
		goto L59
	}
L50:
	;
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 4)))
	v270 = v254
	goto L49
L51:
	;
	goto L52
L52:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 28, 4)))
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 192, 4)))
	if v258&int32(16) != 0 {
		v270 = int32(0)
		goto L49
	} else {
		goto L53
	}
L53:
	;
	v265 = int32(base.Ui32(v258)>>(uint(int32(1))%32)) & int32(7)
	if v265 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v268 = int32(512) << (uint(v265) % 32)
	goto L56
L55:
	;
	v268 = int32(0)
	goto L56
L56:
	;
	v270 = v268
	goto L49
L57:
	;
	v303 = int32(4)
	v304 = v302 + v303
	v308 = v22 + int32(48)
	v312 = m.G0
	v314 = v312 - int32(16)
	m.G0 = v314
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 12, 4))) = v304
	v321 = v308
	v323 = int32(2)
	goto L68
L58:
	;
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 8, 4)))
	v276 = int32(0)
	v279 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v276, int32(1000), v276)
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	goto L60
L60:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v297
	v300 = int32(0)
	v301 = v297
	v302 = v296
	goto L57
L61:
	;
	return int32(0)
L62:
	;
	if v279 != 0 {
		goto L63
	} else {
		goto L64
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 8, 4))) = v279
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 4, 4))) = v279
	goto L65
L64:
	;
	goto L65
L65:
	;
	v293 = F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t(m, v22+int32(12), v274, v270, v275, v279)
	mBase = m.M
	v294 = m.ExcPending
	if v294 != 0 {
		goto L61
	} else {
		goto L66
	}
L66:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v300 = v279
	v301 = v295
	v302 = v293
	goto L57
L67:
	;
	v343 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 12, 1))))
	if v343&int32(1) != 0 {
		goto L72
	} else {
		goto L73
	}
L68:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 0, 8))) = int64(9218868437227405311)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321+int32(8))), 0, 8))) = int64(-4503599627370497)
	v333 = v323 - int32(1)
	if v333 != 0 {
		v321 = v321 + int32(16)
		v323 = v333
		goto L68
	} else {
		goto L70
	}
L69:
	;
	v339 = F__ZL22rtree_get_geometry_mbrPPKhS0_jPdi(m, v314+int32(12), v304+(v301-v303), int32(2), v308, int32(1))
	mBase = m.M
	m.G0 = v314 + int32(16)
	goto L67
L70:
	;
	goto L69
L71:
	;
	v392 = int32(4)
	v393 = v388 + v392
	v396 = int32(16)
	v397 = v22 + v396
	v401 = m.G0
	v403 = v401 - v396
	m.G0 = v403
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 12, 4))) = v393
	v410 = v397
	v412 = int32(2)
	goto L85
L72:
	;
	if l4 != int32(2) {
		goto L76
	} else {
		goto L77
	}
L73:
	;
	goto L74
L74:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v385
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
	v388 = v387
	v389 = v300
	v390 = v385
	goto L71
L75:
	;
	if v300 != 0 {
		v379 = v300
		goto L79
	} else {
		goto L80
	}
L76:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16, 4)))
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
	v360 = v358
	v361 = v359
	goto L75
L77:
	;
	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v347 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v346)), 36, 1))))
	if v347&int32(32) == int32(0) {
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v352 = int32(20)
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
	v354 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16, 4)))
	v360 = v352
	v361 = v353 + v354 - v352
	goto L75
L79:
	;
	v382 = F__Z32btr_copy_externally_stored_fieldPmPKhmmP16mem_block_info_t(m, v22+int32(12), v361, v270, v360, v379)
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L61
	} else {
		goto L83
	}
L80:
	;
	v362 = int32(0)
	v366 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v362, int32(1000), v362)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L61
	} else {
		goto L81
	}
L81:
	;
	if v366 == int32(0) {
		v379 = v362
		goto L79
	} else {
		goto L82
	}
L82:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 4))) = v366
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 4, 4))) = v366
	v379 = v366
	goto L79
L83:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	v388 = v382
	v389 = v379
	v390 = v384
	goto L71
L84:
	;
	if v389 == int32(0) {
		goto L88
	} else {
		goto L89
	}
L85:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 8))) = int64(9218868437227405311)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410+int32(8))), 0, 8))) = int64(-4503599627370497)
	v422 = v412 - int32(1)
	if v422 != 0 {
		v410 = v410 + int32(16)
		v412 = v422
		goto L85
	} else {
		goto L87
	}
L86:
	;
	v428 = F__ZL22rtree_get_geometry_mbrPPKhS0_jPdi(m, v403+int32(12), v393+(v390-v392), int32(2), v397, int32(1))
	mBase = m.M
	m.G0 = v403 + int32(16)
	goto L84
L87:
	;
	goto L86
L88:
	;
	v478 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 8)))
	v479 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 48, 8)))
	if base.F64_ne(v478, v479) != 0 {
		goto L2
	} else {
		goto L95
	}
L89:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 8, 4)))
	if v434 == int32(0) {
		goto L88
	} else {
		goto L90
	}
L90:
	;
	v441 = v434
	goto L91
L91:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v441)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v389, v441)
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L61
	} else {
		goto L93
	}
L92:
	;
	goto L88
L93:
	;
	if v456 != 0 {
		v441 = v456
		goto L91
	} else {
		goto L94
	}
L94:
	;
	goto L92
L95:
	;
	v481 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 8)))
	v482 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 56, 8)))
	if base.F64_ne(v481, v482) != 0 {
		goto L2
	} else {
		goto L96
	}
L96:
	;
	v484 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 32, 8)))
	v485 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 64, 8)))
	if base.F64_ne(v484, v485) != 0 {
		goto L2
	} else {
		goto L97
	}
L97:
	;
	v487 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 40, 8)))
	v488 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 72, 8)))
	if base.F64_eq(v487, v488) != 0 {
		goto L10
	} else {
		goto L98
	}
L98:
	;
	goto L2
L99:
	;
	v654 = v493 - int32(1)
	if base.Ui32(v639) <= base.Ui32(v654) {
		goto L128
	} else {
		goto L129
	}
L100:
	;
	if v490 == int32(-1) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v639 = int32(-1)
	v640 = v246
	goto L99
L102:
	;
	goto L103
L103:
	;
	if l3 != 0 {
		goto L105
	} else {
		goto L106
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 92, 4))) = v619
	v639 = v617
	v640 = v22 + int32(92)
	goto L99
L105:
	;
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if v502 != 0 {
		goto L109
	} else {
		goto L110
	}
L106:
	;
	goto L107
L107:
	;
	v595 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 4, 1))))
	if v595&int32(1) == int32(0) {
		v639 = v490
		v640 = v246
		goto L99
	} else {
		goto L125
	}
L108:
	;
	if v583 == int32(0) {
		v639 = v490
		v640 = v246
		goto L99
	} else {
		goto L121
	}
L109:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v513 = v505
	v516 = l3 + int32(20)
	v517 = int32(0)
	goto L112
L110:
	;
	goto L111
L111:
	;
	v583 = int32(0)
	goto L108
L112:
	;
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 0, 4)))
	if v525 == v232 {
		goto L114
	} else {
		goto L115
	}
L113:
	;
	goto L111
L114:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(88))), 0, 4))) = v527
	if v527 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L115:
	;
	goto L116
L116:
	;
	v537 = int32(4)
	v542 = v517 + int32(1)
	if v502 != v542 {
		v513 = v513 + v537
		v516 = v516 + v537
		v517 = v542
		goto L112
	} else {
		goto L120
	}
L117:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617392, 0, 4)))
	v583 = v532
	goto L108
L118:
	;
	goto L119
L119:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	v583 = v533 + v534*v517
	goto L108
L120:
	;
	goto L113
L121:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617392, 0, 4)))
	if v583 == v587 {
		goto L2
	} else {
		goto L122
	}
L122:
	;
	v589 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 4)))
	if v589 != 0 {
		v617 = v589
		v619 = v583
		goto L104
	} else {
		goto L123
	}
L123:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822687), int32(8705500), int32(1436))
	mBase = m.M
	v594 = m.ExcPending
	if v594 != 0 {
		goto L61
	} else {
		goto L124
	}
L124:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L125:
	;
	if base.Ui32(v490) <= base.Ui32(int32(20)) {
		goto L4
	} else {
		goto L126
	}
L126:
	;
	v603 = v490 - int32(20)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 88, 4))) = v603
	if base.B2i32(v247&int32(64) == int32(0))&base.B2i32(base.Ui32(v603) < base.Ui32(v493)) != 0 {
		goto L3
	} else {
		goto L127
	}
L127:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	v617 = v603
	v619 = v611
	goto L104
L128:
	;
	v656 = v639
	goto L130
L129:
	;
	v656 = v493
	goto L130
L130:
	;
	if v639 == int32(-1) {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	v659 = v639
	goto L133
L132:
	;
	v659 = v656
	goto L133
L133:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16, 4)))
	if base.Ui32(v660) <= base.Ui32(v654) {
		goto L134
	} else {
		goto L135
	}
L134:
	;
	v662 = v660
	goto L136
L135:
	;
	v662 = v493
	goto L136
L136:
	;
	if v660 == int32(-1) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v665 = v660
	goto L139
L138:
	;
	v665 = v662
	goto L139
L139:
	;
	if v659 != v665 {
		goto L2
	} else {
		goto L140
	}
L140:
	;
	if v659 == int32(-1) {
		goto L10
	} else {
		goto L141
	}
L141:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v640)), 0, 4)))
	v670 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4)))
	v671 = int32(0)
	if v659 == v671 {
		v695 = v671
		goto L143
	} else {
		goto L144
	}
L142:
	;
	if v695 != 0 {
		goto L2
	} else {
		goto L151
	}
L143:
	;
	goto L142
L144:
	;
	v676 = v669
	v677 = v670
	v678 = v659
	goto L145
L145:
	;
	v682 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 0, 1))))
	v683 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 0, 1))))
	if v682 == v683 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	v695 = v682 - v683
	goto L143
L147:
	;
	v685 = int32(1)
	v690 = v678 - v685
	if v690 != 0 {
		v676 = v676 + v685
		v677 = v677 + v685
		v678 = v690
		goto L145
	} else {
		goto L150
	}
L148:
	;
	goto L149
L149:
	;
	goto L146
L150:
	;
	v695 = v671
	goto L143
L151:
	;
	goto L10
L152:
	;
	goto L9
L153:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L154:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
