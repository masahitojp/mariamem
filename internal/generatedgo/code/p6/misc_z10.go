package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z10btr_createmP11fil_space_tyP12dict_index_tP5mtr_tP7dberr_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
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
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int64
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v92 int32
	_ = v92
	var v100 int32
	_ = v100
	v6 = int32(0)
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v13 = int32(-1)
	v17 = F__Z11fseg_createP11fil_space_tmP5mtr_tP7dberr_tbP11buf_block_t(m, l0, int32(84), l3, l4, v6, v6)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v100
L2:
	;
	return int32(0)
L3:
	;
	if v17 == int32(0) {
		v100 = v13
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v25 = F__Z11fseg_createP11fil_space_tmP5mtr_tP7dberr_tbP11buf_block_t(m, l0, int32(74), l3, l4, int32(0), v17)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L2
	} else {
		goto L6
	}
L5:
	;
	v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = v85
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = uint32(v83)
	F__Z15sql_print_errorPKcz(m, int32(8424189), v11)
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L2
	} else {
		goto L19
	}
L6:
	;
	if v25 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	F__Z31btr_search_drop_page_hash_indexP11buf_block_tPK12dict_index_t(m, v17, int32(0))
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L2
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	F__ZL18btr_root_page_initP11buf_block_tyP12dict_index_tP5mtr_t(m, v17, l1, l2, l3)
	mBase = m.M
	v80 = m.ExcPending
	if v80 != 0 {
		goto L2
	} else {
		goto L18
	}
L10:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 168, 4)))
	v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(92))), 0, 2))))
	v36 = int32(8)
	v42 = (v35<<(uint(v36)%32) | int32(base.Ui32(v35)>>(uint(v36)%32))) & int32(65535)
	if base.Ui32(v42) < base.Ui32(int32(38)) {
		goto L5
	} else {
		goto L11
	}
L11:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if base.Ui32(v46-int32(8)) < base.Ui32(v42) {
		goto L5
	} else {
		goto L12
	}
L12:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(84))), 0, 4)))
	v59 = int32(8)
	if v50 != int32(base.Ui32((v53^base.I32_rotr(v53, int32(16)))&int32(-16711936))>>(uint(v59)%32))^base.I32_rotr(v53, v59) {
		goto L5
	} else {
		goto L13
	}
L13:
	;
	goto L14
L14:
	;
	v75 = F__Z14fseg_free_stepP11buf_block_tmP5mtr_tb(m, v17, int32(84), l3, int32(0))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L2
	} else {
		goto L16
	}
L15:
	;
	v100 = v13
	goto L1
L16:
	;
	if v75 == int32(0) {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	goto L15
L18:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v100 = v81
	goto L1
L19:
	;
	v100 = v13
	goto L1
}
func F__Z10fts_createP12dict_table_t(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	v2 = int32(0)
	v9 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v2, int32(512), v2)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 == int32(0) {
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8, 0, 4)))
			v25 = v16
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = int32(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 8))) = int64(16)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v9
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v9
			v25 = v9
		}
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(36))), 0, 4)))
		v30 = v28 + int32(32)
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(24))), 0, 4)))
		if base.Ui32(v33) < base.Ui32(v30) {
			v36 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, v9, int32(28))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				if v36 == int32(0) {
					v41 = F__ZN5fts_tC2EPK12dict_table_tP16mem_block_info_t(m, int32(0), l0, v9)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						return int32(0)
					} else {
						return v41
					}
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36+int32(36))), 0, 4)))
					v49 = v36
					v50 = v46 + int32(32)
					v51 = v46
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(36))), 0, 4))) = v50
					v56 = F__ZN5fts_tC2EPK12dict_table_tP16mem_block_info_t(m, v49+v51, l0, v9)
					mBase = m.M
					v57 = m.ExcPending
					if v57 != 0 {
						return int32(0)
					} else {
						return v56
					}
				}
			}
		} else {
			v49 = v25
			v50 = v30
			v51 = v28
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(36))), 0, 4))) = v50
			v56 = F__ZN5fts_tC2EPK12dict_table_tP16mem_block_info_t(m, v49+v51, l0, v9)
			mBase = m.M
			v57 = m.ExcPending
			if v57 != 0 {
				return int32(0)
			} else {
				return v56
			}
		}
	}
}
func F__Z10setup_wildP3THDP10TABLE_LISTR4ListI4ItemEPS5_P13st_select_lexb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v166, v166__h uint64
	_, _ = v166, v166__h
	var v175, v175__h uint64
	_, _ = v175, v175__h
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v251 int32
	_ = v251
	var v252 int64
	_ = v252
	var v254 int64
	_ = v254
	var v257 int64
	_ = v257
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int64
	_ = v300
	var v301 int64
	_ = v301
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int64
	_ = v306
	var v307 int64
	_ = v307
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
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
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v376 int32
	_ = v376
	var v384 int32
	_ = v384
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v400 int32
	_ = v400
	var v403 int32
	_ = v403
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v411 int32
	_ = v411
	var v415 int32
	_ = v415
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v440 int32
	_ = v440
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v460 int32
	_ = v460
	var v461 int64
	_ = v461
	var v463 int64
	_ = v463
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v475 int64
	_ = v475
	var v477 int32
	_ = v477
	var v478 int32
	_ = v478
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v489 int64
	_ = v489
	var v490 int64
	_ = v490
	var v493 int32
	_ = v493
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v506 int64
	_ = v506
	var v507 int64
	_ = v507
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int64
	_ = v512
	var v513 int64
	_ = v513
	var v516 int64
	_ = v516
	var v517 int64
	_ = v517
	var v520 int32
	_ = v520
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v526 int64
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int64
	_ = v529
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v542 int32
	_ = v542
	var v548 int32
	_ = v548
	var v553 int32
	_ = v553
	var v557 int32
	_ = v557
	var v579 int32
	_ = v579
	var v583 int32
	_ = v583
	var v589 int32
	_ = v589
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v638 int32
	_ = v638
	var v658 int32
	_ = v658
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v728 int32
	_ = v728
	var v747 int32
	_ = v747
	var v755 int32
	_ = v755
	var v763 int32
	_ = v763
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v794 int32
	_ = v794
	var v803 int32
	_ = v803
	var v804 int32
	_ = v804
	var v806 int32
	_ = v806
	var v808 int32
	_ = v808
	var v810 int32
	_ = v810
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v821 int32
	_ = v821
	var v824 int32
	_ = v824
	v6 = int32(0)
	v25 = m.G0
	v27 = v25 - int32(48)
	m.G0 = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 12, 4))) = int32(16780264)
	if l4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v36 = v33 + int32(1608)
	goto L3
L2:
	;
	v36 = l3
	goto L3
L3:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 592, 4)))
	if v37 == int32(0) {
		v821 = v6
		v824 = v27
		goto L4
	} else {
		goto L5
	}
L4:
	;
	m.G0 = v824 + int32(48)
	return v821
L5:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v40 == int32(0) {
		v821 = v6
		v824 = v27
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v44 == int32(5) {
		v72 = int32(0)
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 2320, 4)))
	v75 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 612, 4))) = v75
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 592, 4)))
	if v77 == v75 {
		v747 = l0
		v755 = v27
		v763 = v72
		goto L13
	} else {
		goto L14
	}
L8:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	if v49 == int32(3) {
		v72 = int32(0)
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	if v53 == v54 {
		v72 = int32(0)
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v57 = v27 + int32(12)
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 8, 4))) = v58
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 4, 4))) = v60
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 12, 4))) = v62
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v64
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v66
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v68
	goto L11
L11:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	v72 = v70
	goto L7
L12:
	;
	v803 = v786 + int32(12)
	v804 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 8, 4))) = v804
	v806 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 4, 4))) = v806
	v808 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 12, 4))) = v808
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 20, 4))) = v810
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 16, 4))) = v812
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v803)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v778)), 24, 4))) = v814
	goto L162
L13:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v747)), 48, 4)))
	v772 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 612, 4))) = int32(-1)
	v775 = int32(0)
	if v763 == v775 {
		v821 = v775
		v824 = v755
		goto L4
	} else {
		goto L161
	}
L14:
	;
	v81 = l3 + int32(540)
	goto L15
L15:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 4))) = v106
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 44, 4))) = v108
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 36, 4))) = v108
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	if v111 == int32(0) {
		v747 = l0
		v755 = v27
		v763 = v72
		goto L13
	} else {
		goto L17
	}
L16:
	;
	v747 = l0
	v755 = v27
	v763 = v72
	goto L13
L17:
	;
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4)))
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 112, 4)))
	v116 = m.T0[v115].(func(*base.Module, int32) int32)(m, v111)
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L23
	} else {
		goto L24
	}
L18:
	;
	if v728 != 0 {
		goto L15
	} else {
		goto L160
	}
L19:
	;
	if l2 != 0 {
		goto L157
	} else {
		goto L158
	}
L20:
	;
	if v140 != 0 {
		goto L154
	} else {
		goto L155
	}
L21:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 108, 4)))
	v157 = v111 + int32(120)
	v159 = v27 + int32(32)
	v160 = m.G0
	v162 = v160 - int32(832)
	m.G0 = v162
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 808, 8))) = int64(0)
	v166, v166__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v162, int32(816), v166, v166__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 804, 4))) = int32(16842396)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 780, 4))) = int32(16842212)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 764, 4))) = int32(16842480)
	v175, v175__h = 0x100fe5000000000, 0x0
	base.Simd_p_v128_store(m, v162, int32(784), v175, v175__h)
	v179 = v111 + int32(112)
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 4)))
	v182 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 556, 1))) = uint8(v182)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 760, 4))) = v182
	if v180 == v182 {
		v210 = v180
		goto L36
	} else {
		goto L37
	}
L22:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 2320, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 612, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 612, 4))) = v150 + int32(1)
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 592, 4)))
	v728 = v154
	goto L18
L23:
	;
	return int32(0)
L24:
	;
	if v116 != 0 {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 128, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16784360, 0, 4)))
	if v120 != v122 {
		goto L22
	} else {
		goto L26
	}
L26:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 152, 4)))
	if v124 != 0 {
		goto L22
	} else {
		goto L27
	}
L27:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 2320, 4)))
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 8, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 1408, 4)))
	if v129 == int32(0) {
		goto L21
	} else {
		goto L28
	}
L28:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 856, 4)))
	v134 = m.T0[v133].(func(*base.Module, int32) int32)(m, v129)
	mBase = m.M
	v135 = m.ExcPending
	if v135 != 0 {
		goto L23
	} else {
		goto L29
	}
L29:
	;
	if v134 != int32(2) {
		goto L21
	} else {
		goto L30
	}
L30:
	;
	goto L31
L31:
	;
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v140 = F_alloc_root(m, v138, int32(96))
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	m.ExcPending = 0
	m.G0 = v27
	F__ZSt9terminatev(m)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L23
	} else {
		goto L35
	}
L34:
	;
	goto L20
L35:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L36:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	v216 = l4 | base.B2i32(v213 == int32(0))
	if v216 != 0 {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27395800, 0, 4)))
	if v189 == int32(0) {
		v210 = v180
		goto L36
	} else {
		goto L38
	}
L38:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483016, 0, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 36, 4)))
	v199 = m.T0[v198].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, int32(18482912), v180, v181, v162+int32(556), int32(201))
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L23
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 760, 4))) = v199
	v203 = v162 + int32(556)
	v205 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199+v203)), 0, 1))) = uint8(v205)
	v210 = v203
	goto L36
L40:
	;
	m.G0 = v162 + int32(832)
	if v658 == int32(0) {
		goto L19
	} else {
		goto L152
	}
L41:
	;
	v217 = int32(8)
	goto L43
L42:
	;
	v217 = int32(4)
	goto L43
L43:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155+v217)), 0, 4)))
	if v219 != 0 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	if v216 != 0 {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v589 = v213
	goto L46
L46:
	;
	if v589 == int32(0) {
		goto L142
	} else {
		goto L143
	}
L47:
	;
	v222 = int32(140)
	goto L49
L48:
	;
	v222 = int32(0)
	goto L49
L49:
	;
	v227 = int32(0)
	v231 = v219
	goto L50
L50:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 148, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	if v249 != 0 {
		goto L53
	} else {
		goto L54
	}
L51:
	;
	if v557&int32(1) != 0 {
		v658 = int32(0)
		goto L40
	} else {
		goto L140
	}
L52:
	;
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+v222)), 0, 4)))
	if v579 != 0 {
		v227 = v557
		v231 = v579
		goto L50
	} else {
		goto L139
	}
L53:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403940, 0, 4)))
	v252 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 8)))
	v254 = int64(32)
	v257 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 44, 8)))
	v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v251)), 108, 4)))
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 4, 4)))
	v265 = m.T0[v264].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v251, base.I32_wrap_i64(v252), base.I32_wrap_i64(int64(base.Ui64(v252)>>(uint(v254)%64))), base.I32_wrap_i64(v257), base.I32_wrap_i64(int64(base.Ui64(v257)>>(uint(v254)%64))), int32(0))
	mBase = m.M
	v266 = m.ExcPending
	if v266 != 0 {
		goto L23
	} else {
		goto L56
	}
L54:
	;
	goto L55
L55:
	;
	if v210 != 0 {
		goto L58
	} else {
		goto L59
	}
L56:
	;
	if v265 != 0 {
		v557 = v227
		goto L52
	} else {
		goto L57
	}
L57:
	;
	goto L55
L58:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 20, 4)))
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 1))))
	v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 1))))
	if v273 == int32(0) {
		v296 = v272
		v297 = v273
		goto L62
	} else {
		goto L63
	}
L59:
	;
	goto L60
L60:
	;
	if v248 != 0 {
		goto L70
	} else {
		goto L71
	}
L61:
	;
	if v297-v296 != 0 {
		v557 = v227
		goto L52
	} else {
		goto L69
	}
L62:
	;
	goto L61
L63:
	;
	if v272 != v273 {
		v296 = v272
		v297 = v273
		goto L62
	} else {
		goto L64
	}
L64:
	;
	v277 = int32(1)
	v281 = v269 + v277
	v282 = v210 + v277
	goto L65
L65:
	;
	v285 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 1))))
	v286 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 0, 1))))
	if v286 == int32(0) {
		v296 = v285
		v297 = v286
		goto L62
	} else {
		goto L67
	}
L66:
	;
	v296 = v285
	v297 = v286
	goto L62
L67:
	;
	v289 = int32(1)
	if v285 == v286 {
		v281 = v281 + v289
		v282 = v282 + v289
		goto L65
	} else {
		goto L68
	}
L68:
	;
	goto L66
L69:
	;
	goto L60
L70:
	;
	v299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v300 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 4528, 8)))
	v301 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 440, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 4528, 8))) = v300 | v301
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 2320, 4)))
	v306 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 632, 8)))
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 440, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 632, 8))) = v306 | v307
	goto L72
L71:
	;
	goto L72
L72:
	;
	F__ZN24Field_iterator_table_ref3setEP10TABLE_LIST(m, v162+int32(764), v231)
	mBase = m.M
	v314 = m.ExcPending
	if v314 != 0 {
		goto L23
	} else {
		goto L73
	}
L73:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 188, 4)))
	v319 = v227
	v336 = v315
	goto L74
L74:
	;
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 768, 4)))
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 776, 4)))
	if v340 == v341 {
		goto L80
	} else {
		goto L81
	}
L76:
	;
	F__ZN24Field_iterator_table_ref4nextEv(m, v162+int32(764))
	mBase = m.M
	v553 = m.ExcPending
	if v553 != 0 {
		goto L23
	} else {
		goto L138
	}
L77:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 112, 4)))
	v428 = m.T0[v427].(func(*base.Module, int32) int32)(m, v359)
	mBase = m.M
	v429 = m.ExcPending
	if v429 != 0 {
		goto L23
	} else {
		goto L116
	}
L78:
	;
	if v393 != 0 {
		goto L109
	} else {
		goto L110
	}
L79:
	;
	if v248 == int32(0) {
		v557 = v319
		goto L52
	} else {
		goto L108
	}
L80:
	;
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 828, 4)))
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4)))
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v344)), 16, 4)))
	v346 = m.T0[v345].(func(*base.Module, int32) int32)(m, v343)
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L23
	} else {
		goto L83
	}
L81:
	;
	goto L82
L82:
	;
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 828, 4)))
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v349)), 0, 4)))
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v350)), 28, 4)))
	v352 = m.T0[v351].(func(*base.Module, int32) int32)(m, v349)
	mBase = m.M
	v353 = m.ExcPending
	if v353 != 0 {
		goto L23
	} else {
		goto L85
	}
L83:
	;
	if v346 != 0 {
		goto L79
	} else {
		goto L84
	}
L84:
	;
	goto L82
L85:
	;
	if v352 != 0 {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 89, 1))))
	if v354 != 0 {
		v542 = v319
		v548 = v336
		goto L76
	} else {
		goto L89
	}
L87:
	;
	goto L88
L88:
	;
	v355 = int32(1)
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 828, 4)))
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 4)))
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 24, 4)))
	v359 = m.T0[v358].(func(*base.Module, int32, int32) int32)(m, v356, l0)
	mBase = m.M
	v360 = m.ExcPending
	if v360 != 0 {
		goto L23
	} else {
		goto L90
	}
L89:
	;
	goto L88
L90:
	;
	if v359 == int32(0) {
		v658 = v355
		goto L40
	} else {
		goto L91
	}
L91:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 188, 4)))
	if v363 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v336)), 0, 4)))
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 4, 4)))
	v366 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 52, 4))) = v366
	v368 = F_strlen(m, v366)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 56, 4))) = v368
	v371 = v364
	goto L94
L93:
	;
	v371 = v336
	goto L94
L94:
	;
	v372 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4)))
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 112, 4)))
	v374 = m.T0[v373].(func(*base.Module, int32) int32)(m, v359)
	mBase = m.M
	v375 = m.ExcPending
	if v375 != 0 {
		goto L23
	} else {
		goto L96
	}
L95:
	;
	if v319&int32(1) == int32(0) {
		goto L99
	} else {
		goto L100
	}
L96:
	;
	if v374 != 0 {
		goto L95
	} else {
		goto L97
	}
L97:
	;
	v376 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 613, 1))))
	if v376 != int32(1) {
		goto L95
	} else {
		goto L98
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 136, 4))) = v231
	goto L95
L99:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 4, 4))) = v359
	goto L77
L100:
	;
	goto L101
L101:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 0, 4)))
	goto L102
L102:
	;
	v388 = m.G1
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388+int32(372))), 0, 4)))
	goto L105
L104:
	;
	m.ExcPending = 0
	m.G0 = v162
	F__ZSt9terminatev(m)
	mBase = m.M
	v400 = m.ExcPending
	if v400 != 0 {
		goto L23
	} else {
		goto L107
	}
L105:
	;
	v393 = F_thd_alloc(m, v391, int32(8))
	mBase = m.M
	v394 = m.ExcPending
	if v394 != 0 {
		goto L104
	} else {
		goto L106
	}
L106:
	;
	goto L78
L107:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L108:
	;
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 4)))
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v403)), 588, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 464, 4))) = v404
	v557 = v319
	goto L52
L109:
	;
	v406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 4, 4))) = v359
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 0, 4))) = v406
	goto L111
L110:
	;
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 4))) = v393
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 8, 4))) = v411 + int32(1)
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 4, 4)))
	if v386 == v415 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 4, 4))) = v393
	goto L114
L113:
	;
	goto L114
L114:
	;
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4)))
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v418)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 4, 4))) = v419
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 12, 4))) = v419
	goto L77
L115:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 828, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 0, 4)))
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 28, 4)))
	v448 = m.T0[v447].(func(*base.Module, int32) int32)(m, v445)
	mBase = m.M
	v449 = m.ExcPending
	if v449 != 0 {
		goto L23
	} else {
		goto L122
	}
L116:
	;
	if v428 != 0 {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4)))
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v430)), 92, 4)))
	v432 = m.T0[v431].(func(*base.Module, int32) int32)(m, v359)
	mBase = m.M
	v433 = m.ExcPending
	if v433 != 0 {
		goto L23
	} else {
		goto L118
	}
L118:
	;
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4)))
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v434)), 28, 4)))
	v436 = m.T0[v435].(func(*base.Module, int32) int32)(m, v432)
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L23
	} else {
		goto L119
	}
L119:
	;
	if v436 != int32(16) {
		goto L115
	} else {
		goto L120
	}
L120:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v440 + int32(1)
	goto L115
L121:
	;
	v535 = int32(1)
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 2320, 4)))
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 612, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 612, 4))) = v538 + v535
	v542 = v535
	v548 = v371
	goto L76
L122:
	;
	if v448 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 12, 4)))
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v450)), 336, 4)))
	v452 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 100, 2))))
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v451)), 0, 4)))
	v460 = v455 + int32(base.Ui32(v452)>>(uint(int32(3))%32))&int32(536870904)
	v461 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 8)))
	v463 = base.I64_extend_i32_u(v452)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460)), 0, 8))) = v461 | int64(1)<<(uint(v463)%64)
	goto L127
L124:
	;
	goto L125
L125:
	;
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4)))
	v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 236, 4)))
	v526 = m.T0[v525].(func(*base.Module, int32) int64)(m, v359)
	mBase = m.M
	v527 = m.ExcPending
	if v527 != 0 {
		goto L23
	} else {
		goto L137
	}
L126:
	;
	if v248 != 0 {
		goto L131
	} else {
		goto L132
	}
L127:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v461)>>(uint(v463)%64)))&int32(1) != 0 {
		goto L126
	} else {
		goto L128
	}
L128:
	;
	v471 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 124, 4)))
	if v471 == int32(0) {
		goto L126
	} else {
		goto L129
	}
L129:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 12, 4)))
	v475 = int64(4294967784)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 32, 8))) = v475
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
	v478 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 408, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 24, 8))) = v475
	v485 = m.T0[v478].(func(*base.Module, int32, int32, int32, int32) int32)(m, v474, v162+int32(24), int32(0), int32(1))
	mBase = m.M
	v486 = m.ExcPending
	if v486 != 0 {
		goto L23
	} else {
		goto L130
	}
L130:
	;
	goto L126
L131:
	;
	v489 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 56, 8)))
	v490 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 56, 8))) = v489 & v490
	goto L133
L132:
	;
	goto L133
L133:
	;
	v493 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 124, 1))))
	if v493 != int32(1) {
		goto L121
	} else {
		goto L134
	}
L134:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162+int32(764))), 60, 4)))
	if v498 == int32(0) {
		v658 = v355
		goto L40
	} else {
		goto L135
	}
L135:
	;
	v501 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 8, 4)))
	v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v501)), 148, 4)))
	if v502 == int32(0) {
		goto L121
	} else {
		goto L136
	}
L136:
	;
	v505 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v506 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 4528, 8)))
	v507 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 440, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v505)), 4528, 8))) = v506 | v507
	v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 2320, 4)))
	v512 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 632, 8)))
	v513 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 440, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 632, 8))) = v512 | v513
	v516 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 56, 8)))
	v517 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 56, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 56, 8))) = v516 & v517
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 464, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 464, 4))) = v520 + int32(1)
	goto L121
L137:
	;
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v529 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 4528, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 4528, 8))) = v526 | v529
	goto L121
L138:
	;
	v319 = v542
	v336 = v548
	goto L74
L139:
	;
	goto L51
L140:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4)))
	v589 = v583
	goto L46
L141:
	;
	v658 = int32(1)
	goto L40
L142:
	;
	v611 = int32(0)
	F_my_error(m, int32(1096), v611, v611)
	mBase = m.M
	v614 = m.ExcPending
	if v614 != 0 {
		goto L23
	} else {
		goto L145
	}
L143:
	;
	goto L144
L144:
	;
	if v210 != 0 {
		v621 = v210
		goto L146
	} else {
		goto L147
	}
L145:
	;
	goto L141
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 16, 4))) = v621
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 20, 4))) = v589
	v630 = F_my_snprintf(m, v162+int32(32), int32(512), int32(8506122), v162+int32(16))
	mBase = m.M
	v631 = m.ExcPending
	if v631 != 0 {
		goto L23
	} else {
		goto L150
	}
L147:
	;
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	if v615 != 0 {
		v621 = v615
		goto L146
	} else {
		goto L148
	}
L148:
	;
	v617 = int32(0)
	F_my_error(m, int32(1046), v617, v617)
	mBase = m.M
	v620 = m.ExcPending
	if v620 != 0 {
		goto L23
	} else {
		goto L149
	}
L149:
	;
	goto L141
L150:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = v162 + int32(32)
	F_my_error(m, int32(1051), int32(0), v162)
	mBase = m.M
	v638 = m.ExcPending
	if v638 != 0 {
		goto L23
	} else {
		goto L151
	}
L151:
	;
	goto L141
L152:
	;
	v670 = int32(-1)
	if v72 != 0 {
		v778 = l0
		v783 = v670
		v786 = v27
		v794 = v72
		goto L12
	} else {
		goto L153
	}
L153:
	;
	v821 = v670
	v824 = v27
	goto L4
L154:
	;
	v671 = F__ZN4ItemC2EP3THD(m, v140, l0)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 12, 4))) = int32(18519836)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 88, 8))) = int64(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 80, 4))) = int32(16265600)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 0, 4))) = int32(16264724)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 56, 4))) = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 52, 4))) = int32(8675807)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 4, 4))) = int32(21)
	goto L156
L155:
	;
	goto L156
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4))) = v140
	goto L19
L157:
	;
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v714 + (v715 - v125)
	goto L159
L158:
	;
	goto L159
L159:
	;
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 592, 4)))
	v721 = v719 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 592, 4))) = v721
	v728 = v721
	goto L18
L160:
	;
	goto L16
L161:
	;
	v778 = v747
	v783 = v775
	v786 = v755
	v794 = v763
	goto L12
L162:
	;
	v821 = v783
	v824 = v786
	goto L4
}
func F__Z10thd_to_trxPK3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744484, 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v6<<(uint(int32(5))%32))), 7552, 4)))
	return v10
}
func F__Z10trx_createv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27744412, 0, 4)))
	v7 = F__ZN11PoolManagerI4PoolI5trx_t10TrxFactory11TrxPoolLockE18TrxPoolManagerLockE3getEv(m, v6)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		v11 = int32(18637888)
		v12 = F___pthread_mutex_lock(m, v11)
		mBase = m.M
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18637952, 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v7
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v7
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v14
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v15
		v20 = F___pthread_mutex_unlock(m, v11)
		mBase = m.M
		F__ZN13rw_trx_vector12register_trxEP5trx_t(m, v7)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			return v7
		}
	}
}
