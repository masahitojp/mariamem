package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK20Type_handler_newdate16make_table_fieldEP11st_mem_rootPK25st_mysql_const_lex_stringRK11Record_addrRK19Type_all_attributesP11TABLE_SHARE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v39 int64
	_ = v39
	var v74 int32
	_ = v74
	v7 = m.G0
	v9 = F_alloc_root(m, l1, int32(136))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v9 != 0 {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
			v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 1))))
			if v21 != 0 {
				v26 = int32(1) << (uint(v23) % 32)
			} else {
				v26 = int32(0)
			}
			v28 = v26 & int32(255)
			v29 = int32(0)
			v30, v30__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v29
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v19
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16040584)
			v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = v39
			base.Simd_p_v128_store(m, v9, int32(40), v30, v30__h)
			base.Simd_p_v128_store(m, v9, int32(56), v30, v30__h)
			base.Simd_p_v128_store(m, v9, int32(72), v30, v30__h)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 103, 1))) = uint8(v29)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 102, 1))) = uint8(v28)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 92, 4))) = int32(10)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 89, 1))) = uint8(v29)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 88, 1))) = uint8(v29)
			base.Simd_p_v128_store(m, v9, int32(116), v30, v30__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 132, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = base.B2i32(v21 == v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 112, 4))) = v29
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 8))) = int64(4607182418800017408)
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 100, 2))) = uint16(v29)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4))) = v29
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4))) = int32(8953159)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(16051296)
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 96, 4))) = v74 | int32(128)
		} else {
		}
		return v9
	}
}
func F__ZNK20Type_handler_typelib28max_display_length_for_fieldERK11Conv_source(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 1))))
	return v3
}
func F__ZNK20Type_handler_typelib32Column_definition_prepare_stage1EP3THDP11st_mem_rootP17Column_definition24column_definition_type_tPK25Column_derived_attributes(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v275 int32
	_ = v275
	var v276 int64
	_ = v276
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v286 int32
	_ = v286
	var v292 int32
	_ = v292
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v345 int32
	_ = v345
	var v346 int32
	_ = v346
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v393 int32
	_ = v393
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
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
	var v441 int32
	_ = v441
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v459 int32
	_ = v459
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v542 int32
	_ = v542
	var v543 int64
	_ = v543
	var v544 int32
	_ = v544
	var v545 int64
	_ = v545
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v555 int32
	_ = v555
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int32
	_ = v561
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v579 int32
	_ = v579
	var v584 int32
	_ = v584
	var v585 int32
	_ = v585
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v594 int32
	_ = v594
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v619 int32
	_ = v619
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v627 int32
	_ = v627
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v633 int32
	_ = v633
	var v640 int64
	_ = v640
	var v641 int32
	_ = v641
	var v642 int32
	_ = v642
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
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v655 int32
	_ = v655
	var v656 int32
	_ = v656
	var v657 int32
	_ = v657
	var v664 int32
	_ = v664
	var v669 int32
	_ = v669
	var v673 int32
	_ = v673
	var v674 int64
	_ = v674
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v690 int32
	_ = v690
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v703 int32
	_ = v703
	var v709 int32
	_ = v709
	var v722 int32
	_ = v722
	var v743 int32
	_ = v743
	v7 = int32(0)
	if l1 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v21 = l1 + int32(180)
	goto L3
L2:
	;
	v21 = v7
	goto L3
L3:
	;
	v24 = F__ZN17Column_definition26prepare_charset_for_stringEP8Sql_usedRK24Charset_collation_map_stPK25Column_derived_attributes(m, l3, v21, l1+int32(2576), l5)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return int32(0)
L5:
	;
	if v24 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v743 = int32(1)
	goto L8
L7:
	;
	v29 = m.G0
	v31 = v29 - int32(16)
	m.G0 = v31
	v33 = int32(1)
	v34 = int32(0)
	v35 = base.B2i32(l4 == v34)
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4)))
	if v36 == v34 {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	return v743
L9:
	;
	m.G0 = v31 + int32(16)
	v743 = v722
	goto L8
L10:
	;
	if v542 != 0 {
		v722 = v33
		goto L9
	} else {
		goto L105
	}
L11:
	;
	if l4 == v34 {
		goto L75
	} else {
		goto L76
	}
L12:
	;
	v39 = m.G0
	v41 = v39 - int32(672)
	m.G0 = v41
	v44 = F_alloc_root(m, l2, int32(20))
	mBase = m.M
	v45 = m.ExcPending
	if v45 != 0 {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v44
	if v44 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	m.G0 = v41 + int32(672)
	if v346 == int32(0) {
		goto L11
	} else {
		goto L74
	}
L15:
	;
	v346 = int32(1)
	goto L14
L16:
	;
	goto L17
L17:
	;
	v50 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 600, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 584, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 604, 2))) = uint16(v50)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 592, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 588, 4))) = v41 + int32(606)
	goto L20
L18:
	;
	v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 604, 1))))
	if v332 != int32(1) {
		v346 = v331
		goto L14
	} else {
		goto L68
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(0)
	v331 = int32(1)
	goto L18
L20:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 104, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 24, 4)))
	v69 = m.T0[v68].(func(*base.Module, int32, int32, int32, int32) int32)(m, v61, int32(44), v41+int32(579), v41+int32(584))
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v275 = int32(m.ExcTag)
	v276 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v279 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 604, 1))))
	if v279 == int32(1) {
		goto L60
	} else {
		goto L61
	}
L23:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41+int32(32))), 0, 4))) = int32(0)
	v79 = v71<<(uint(int32(2))%32) + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 4))) = v79
	v82 = v44 + int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4))) = v82
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4))) = v79
	v86 = v44 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4))) = v86
	v90 = F_multi_alloc_root(m, l2, v41+int32(16))
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	if v90 == int32(0) {
		goto L19
	} else {
		goto L25
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = int32(8953159)
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = v96
	v99 = l3 + int32(76)
	v105 = v96
	v107 = v7
	v114 = v99
	goto L26
L26:
	;
	if base.Ui32(v107) < base.Ui32(v105) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	v240 = int32(2)
	v243 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239+v105<<(uint(v240)%32))), 0, 4))) = v243
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v245+v246<<(uint(v240)%32))), 0, 4))) = v243
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 80, 4))) = v99
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 76, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4))) = v243
	v331 = v243
	goto L18
L28:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 4, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v124 = v41 + int32(572)
	v125 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = v125
	if v121 == v122 {
		v150 = v125
		goto L33
	} else {
		goto L34
	}
L29:
	;
	goto L30
L30:
	;
	goto L27
L31:
	;
	if v174 == int32(0) {
		goto L19
	} else {
		goto L51
	}
L32:
	;
	if v150 != 0 {
		goto L42
	} else {
		goto L43
	}
L33:
	;
	goto L32
L34:
	;
	if v122 == int32(0) {
		v150 = v125
		goto L33
	} else {
		goto L35
	}
L35:
	;
	if v122 == int32(18521900) {
		v150 = v125
		goto L33
	} else {
		goto L36
	}
L36:
	;
	v133 = int32(16)
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121+v133)), 0, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+v133)), 0, 4)))
	if v135 == v138 {
		v150 = v125
		goto L33
	} else {
		goto L37
	}
L37:
	;
	if v121 == int32(18521900) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 84, 4)))
	v143 = base.I32_rem_u_s(v120, v142)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4))) = v143
	if v143 == int32(0) {
		v150 = v125
		goto L33
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	v150 = int32(1)
	goto L33
L41:
	;
	goto L40
L42:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v159 = F__ZN6String4copyEPKcmPK15charset_info_stS4_Pj(m, v41+int32(584), v153, v154, v155, v156, v41+int32(44))
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L22
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	if v35 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L45:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 588, 4)))
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 592, 4)))
	v163 = F_strmake_root(m, l2, v161, v162)
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L22
	} else {
		goto L46
	}
L46:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 592, 4)))
	v174 = v163
	v175 = v165
	goto L31
L47:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
	v170 = F_strmake_root(m, l2, v166, v169)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L22
	} else {
		goto L50
	}
L48:
	;
	v172 = v166
	goto L49
L49:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
	v174 = v172
	v175 = v173
	goto L31
L50:
	;
	v172 = v170
	goto L49
L51:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v178)), 104, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 12, 4)))
	v181 = m.T0[v180].(func(*base.Module, int32, int32, int32) int32)(m, v178, v174, v175)
	mBase = m.M
	v182 = m.ExcPending
	if v182 != 0 {
		goto L22
	} else {
		goto L52
	}
L52:
	;
	v184 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181+v174)), 0, 1))) = uint8(v184)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 0, 4)))
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v187)), 32, 4)))
	v189 = m.T0[v188].(func(*base.Module, int32) int32)(m, v186)
	mBase = m.M
	v190 = m.ExcPending
	if v190 != 0 {
		goto L22
	} else {
		goto L54
	}
L53:
	;
	v229 = v107 << (uint(int32(2)) % 32)
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229+v230)), 0, 4))) = v174
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233+v229)), 0, 4))) = v181
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 84, 4)))
	v105 = v238
	v107 = v107 + int32(1)
	v114 = v118
	goto L26
L54:
	;
	if v189 != int32(248) {
		goto L53
	} else {
		goto L55
	}
L55:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v196 = int32(0)
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 108, 4)))
	v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 32, 4)))
	v200 = m.T0[v199].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v193, v174, v181, v41+int32(579), v69, v196, v196)
	mBase = m.M
	v201 = m.ExcPending
	if v201 != 0 {
		goto L22
	} else {
		goto L56
	}
L56:
	;
	if v200 == int32(0) {
		goto L53
	} else {
		goto L57
	}
L57:
	;
	v205 = v41 + int32(48)
	v207 = int32(512)
	base.MemoryFill(m, v205, int32(0), v207)
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 560, 4))) = v209
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 44, 4))) = int32(16060348)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 564, 4))) = v213
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 568, 4))) = v215
	v218 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v205, v207, v209, v213, v215)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L22
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4))) = v205
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = int32(8454239)
	F_my_error(m, int32(1367), int32(0), v41)
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L22
	} else {
		goto L59
	}
L59:
	;
	goto L19
L60:
	;
	v282 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 604, 1))) = uint8(v282)
	goto L63
L61:
	;
	goto L62
L62:
	;
	{
		m.ExcTag = uint32(v275)
		m.ExcVals[0] = uint64(v276)
		m.ExcPending = 1
	}
	goto L4
L63:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 588, 4)))
	F_my_free(m, v284)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L65
	} else {
		goto L66
	}
L64:
	;
	goto L62
L65:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L4
	} else {
		goto L67
	}
L66:
	;
	goto L64
L67:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L68:
	;
	v335 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 604, 1))) = uint8(v335)
	goto L69
L69:
	;
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 588, 4)))
	F_my_free(m, v337)
	mBase = m.M
	v339 = m.ExcPending
	if v339 != 0 {
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v346 = v331
	goto L14
L71:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v345 = m.ExcPending
	if v345 != 0 {
		goto L4
	} else {
		goto L73
	}
L72:
	;
	goto L70
L73:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L74:
	;
	v542 = int32(1)
	goto L10
L75:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v393 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 0, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v393)), 32, 4)))
	v395 = m.T0[v394].(func(*base.Module, int32) int32)(m, v392)
	mBase = m.M
	v396 = m.ExcPending
	if v396 != 0 {
		goto L4
	} else {
		goto L79
	}
L76:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v387 = F_copy_typelib(m, l2, v386)
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L4
	} else {
		goto L77
	}
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = v387
	if v387 != 0 {
		goto L75
	} else {
		goto L78
	}
L78:
	;
	v542 = int32(1)
	goto L10
L79:
	;
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 8, 4)))
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 0, 4)))
	if v395 == int32(248) {
		goto L81
	} else {
		goto L82
	}
L80:
	;
	v518 = int32(765)
	if base.Ui32(v518) <= base.Ui32(v503) {
		goto L102
	} else {
		goto L103
	}
L81:
	;
	if v399 == int32(0) {
		goto L85
	} else {
		goto L86
	}
L82:
	;
	goto L83
L83:
	;
	if v399 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L84:
	;
	v459 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446)), 0, 4)))
	v503 = v459 + v448
	goto L80
L85:
	;
	v446 = v397
	v448 = int32(-1)
	goto L84
L86:
	;
	goto L87
L87:
	;
	v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 12, 4)))
	v409 = v407
	v411 = v398 + int32(4)
	v413 = int32(0)
	v415 = v399
	goto L88
L88:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v426)), 104, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 4, 4)))
	v431 = m.T0[v430].(func(*base.Module, int32, int32, int32) int32)(m, v426, v415, v415+v427)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L4
	} else {
		goto L90
	}
L89:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v446 = v441
	v448 = v433 - int32(1)
	goto L84
L90:
	;
	v433 = v431 + v413
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v411)), 0, 4)))
	v435 = int32(4)
	if v434 != 0 {
		v409 = v409 + v435
		v411 = v411 + v435
		v413 = v433
		v415 = v434
		goto L88
	} else {
		goto L91
	}
L91:
	;
	goto L89
L92:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = int64(0)
	v542 = int32(0)
	goto L10
L93:
	;
	goto L94
L94:
	;
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v397)), 12, 4)))
	v470 = v398 + int32(4)
	v472 = int32(0)
	v474 = v468
	v476 = v399
	goto L95
L95:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 104, 4)))
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v490)), 4, 4)))
	v492 = m.T0[v491].(func(*base.Module, int32, int32, int32) int32)(m, v487, v476, v476+v488)
	mBase = m.M
	v493 = m.ExcPending
	if v493 != 0 {
		goto L4
	} else {
		goto L97
	}
L96:
	;
	v503 = v495
	goto L80
L97:
	;
	if base.Ui32(v492) < base.Ui32(v472) {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v495 = v472
	goto L100
L99:
	;
	v495 = v492
	goto L100
L100:
	;
	v496 = int32(4)
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 0, 4)))
	if v498 != 0 {
		v470 = v470 + v496
		v472 = v495
		v474 = v474 + v496
		v476 = v498
		goto L95
	} else {
		goto L101
	}
L101:
	;
	goto L96
L102:
	;
	v521 = v518
	goto L104
L103:
	;
	v521 = v503
	goto L104
L104:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = base.I64_extend_i32_u(v521)
	v542 = int32(0)
	goto L10
L105:
	;
	v543 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8)))
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v545 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v544)), 88, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 16, 8))) = v543 * v545
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 100, 4)))
	if v548 == int32(0) {
		goto L106
	} else {
		goto L107
	}
L106:
	;
	v722 = int32(0)
	goto L9
L107:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v548)), 12, 4)))
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 4)))
	v553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v552)), 248, 4)))
	v554 = m.T0[v553].(func(*base.Module, int32) int32)(m, v551)
	mBase = m.M
	v555 = m.ExcPending
	if v555 != 0 {
		goto L4
	} else {
		goto L108
	}
L108:
	;
	if v554 == int32(0) {
		goto L106
	} else {
		goto L109
	}
L109:
	;
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 100, 4)))
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 12, 4)))
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 12, 4)))
	if v558 != v561 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 0, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 776, 4)))
	v565 = m.T0[v564].(func(*base.Module, int32, int32, int32) int32)(m, v560, l1, v558)
	mBase = m.M
	v566 = m.ExcPending
	if v566 != 0 {
		goto L4
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v591 = int32(0)
	v592 = m.G0
	v594 = v592 - int32(816)
	m.G0 = v594
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 44, 4))) = v591
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 36, 8))) = int64(3289944948736)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 48, 2))) = uint16(v591)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 28, 4))) = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 32, 4))) = v594 + int32(50)
	goto L123
L113:
	;
	if v565 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v569
	F_my_error(m, int32(1067), int32(0), v31)
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L4
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	v575 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 100, 4)))
	v577 = v575 + int32(12)
	v578 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9964, 4)))
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v578)), 12, 4)))
	if v579 != int32(3) {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	v722 = v33
	goto L9
L118:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 4)))
	v585 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	F__ZN16Item_change_list33nocheck_register_item_tree_changeEPP4ItemS1_P11st_mem_root(m, l1+int32(184), v577, v584, v585)
	mBase = m.M
	v587 = m.ExcPending
	if v587 != 0 {
		goto L4
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v577)), 0, 4))) = v565
	goto L112
L121:
	;
	goto L120
L122:
	;
	v696 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 48, 1))))
	if v696 == int32(1) {
		goto L150
	} else {
		goto L151
	}
L123:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 100, 4)))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 12, 4)))
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v608)), 0, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 148, 4)))
	v613 = m.T0[v612].(func(*base.Module, int32, int32) int32)(m, v608, v594+int32(28))
	mBase = m.M
	v614 = m.ExcPending
	if v614 != 0 {
		goto L125
	} else {
		goto L127
	}
L124:
	;
	v695 = int32(1)
	goto L122
L125:
	;
	v673 = int32(m.ExcTag)
	v674 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v594
	v677 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 48, 1))))
	if v677 == int32(1) {
		goto L142
	} else {
		goto L143
	}
L126:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 0, 4))) = v664
	F_my_error(m, int32(1067), int32(0), v594)
	mBase = m.M
	v669 = m.ExcPending
	if v669 != 0 {
		goto L125
	} else {
		goto L141
	}
L127:
	;
	if v613 == int32(0) {
		goto L128
	} else {
		goto L129
	}
L128:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 68, 4)))
	v619 = v617 & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 27, 1))) = uint8(v619)
	if v619 != 0 {
		goto L126
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v621 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 27, 1))) = uint8(v621)
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 0, 4)))
	v625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624)), 32, 4)))
	v626 = m.T0[v625].(func(*base.Module, int32) int32)(m, v623)
	mBase = m.M
	v627 = m.ExcPending
	if v627 != 0 {
		goto L125
	} else {
		goto L132
	}
L131:
	;
	v695 = v591
	goto L122
L132:
	;
	if v626 == int32(248) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v631 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 4, 4)))
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 8, 4)))
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v640 = F__Z8find_setPK10st_typelibPKcmPK15charset_info_stPPcPjPb(m, v630, v631, v632, v633, v594+int32(20), v594+int32(16), v594+int32(27))
	mBase = m.M
	v641 = m.ExcPending
	if v641 != 0 {
		goto L125
	} else {
		goto L136
	}
L134:
	;
	goto L135
L135:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 4, 4)))
	v646 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 8, 4)))
	v647 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 104, 4)))
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v647)), 12, 4)))
	v649 = m.T0[v648].(func(*base.Module, int32, int32, int32) int32)(m, v644, v645, v646)
	mBase = m.M
	v650 = m.ExcPending
	if v650 != 0 {
		goto L125
	} else {
		goto L138
	}
L136:
	;
	v642 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 27, 1))))
	if v642 != 0 {
		goto L126
	} else {
		goto L137
	}
L137:
	;
	v695 = int32(0)
	goto L122
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 8, 4))) = v649
	v653 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4)))
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 4, 4)))
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 24, 4)))
	v656 = F__Z10find_type2PK10st_typelibPKcmPcPK15charset_info_st(m, v653, v654, v649, v655)
	mBase = m.M
	v657 = m.ExcPending
	if v657 != 0 {
		goto L125
	} else {
		goto L139
	}
L139:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 27, 1))) = uint8(base.B2i32(v656 == int32(0)))
	if v656 != 0 {
		v695 = int32(0)
		goto L122
	} else {
		goto L140
	}
L140:
	;
	goto L126
L141:
	;
	goto L124
L142:
	;
	v680 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 48, 1))) = uint8(v680)
	goto L145
L143:
	;
	goto L144
L144:
	;
	{
		m.ExcTag = uint32(v673)
		m.ExcVals[0] = uint64(v674)
		m.ExcPending = 1
	}
	goto L4
L145:
	;
	v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 32, 4)))
	F_my_free(m, v682)
	mBase = m.M
	v684 = m.ExcPending
	if v684 != 0 {
		goto L147
	} else {
		goto L148
	}
L146:
	;
	goto L144
L147:
	;
	m.ExcPending = 0
	m.G0 = v594
	F__ZSt9terminatev(m)
	mBase = m.M
	v690 = m.ExcPending
	if v690 != 0 {
		goto L4
	} else {
		goto L149
	}
L148:
	;
	goto L146
L149:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L150:
	;
	v699 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 48, 1))) = uint8(v699)
	goto L153
L151:
	;
	goto L152
L152:
	;
	m.G0 = v594 + int32(816)
	if v695 != 0 {
		v722 = v33
		goto L9
	} else {
		goto L158
	}
L153:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 32, 4)))
	F_my_free(m, v701)
	mBase = m.M
	v703 = m.ExcPending
	if v703 != 0 {
		goto L155
	} else {
		goto L156
	}
L154:
	;
	goto L152
L155:
	;
	m.ExcPending = 0
	m.G0 = v594
	F__ZSt9terminatev(m)
	mBase = m.M
	v709 = m.ExcPending
	if v709 != 0 {
		goto L4
	} else {
		goto L157
	}
L156:
	;
	goto L154
L157:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L158:
	;
	goto L106
}
