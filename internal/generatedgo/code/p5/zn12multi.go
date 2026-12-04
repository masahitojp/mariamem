package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12multi_delete20prepare_to_read_rowsEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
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
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v6 = v4
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 176, 4)))
	v11 = v8
	goto L6
L5:
	;
	goto L3
L6:
	;
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 481, 1))))
	if v12&int32(16) != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 148, 4)))
	F__ZN5TABLE30mark_columns_needed_for_deleteEv(m, v40)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L24
	} else {
		goto L25
	}
L8:
	;
	goto L7
L9:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 576, 1))))
	if v15 == int32(1) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	if v35 == int32(0) {
		goto L8
	} else {
		goto L22
	}
L11:
	;
	v35 = v33
	goto L10
L12:
	;
	v18 = v11
	goto L15
L13:
	;
	goto L14
L14:
	;
	v33 = int32(0)
	goto L11
L15:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 244, 4)))
	if v19 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	v35 = int32(1)
	goto L10
L18:
	;
	goto L19
L19:
	;
	v23 = int32(1)
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 132, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 320, 4)))
	if v25 != v23 {
		v33 = v23
		goto L11
	} else {
		goto L20
	}
L20:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 324, 4)))
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 576, 1))))
	if v29 != 0 {
		v18 = v28
		goto L15
	} else {
		goto L21
	}
L21:
	;
	goto L16
L22:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 260, 4)))
	if v38 != 0 {
		v11 = v38
		goto L6
	} else {
		goto L23
	}
L23:
	;
	goto L8
L24:
	;
	return
L25:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	if v43 != 0 {
		v6 = v43
		goto L4
	} else {
		goto L26
	}
L26:
	;
	goto L5
}
func F__ZN12multi_deleteD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16785460)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = v11
	goto L4
L2:
	;
	goto L3
L3:
	;
	v34 = m.G0
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	if v35 == int32(0) {
		goto L10
	} else {
		goto L11
	}
L4:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 148, 4)))
	if v20 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	v21 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 522, 1))) = uint8(v21)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 518, 1))) = uint8(v21)
	goto L8
L7:
	;
	goto L8
L8:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	if v25 != 0 {
		v13 = v25
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
L10:
	;
	return l0
L11:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if v38 == int32(0) {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	v44 = int32(0)
	goto L13
L13:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v44<<(uint(int32(2))%32))), 0, 4)))
	if v53 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L10
L15:
	;
	v127 = v44 + int32(1)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	if base.Ui32(v127) < base.Ui32(v128) {
		v44 = v127
		goto L13
	} else {
		goto L38
	}
L16:
	;
	goto L17
L17:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	F__Z14free_tmp_tableP3THDP5TABLE(m, v56, v53)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v70 = v67 + v44*int32(120)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 4)))
	if v71 == int32(0) {
		goto L15
	} else {
		goto L23
	}
L19:
	;
	m.ExcPending = 0
	m.G0 = v34
	F__ZSt9terminatev(m)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	goto L18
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
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71-int32(4))), 0, 4)))
	if v76 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v80 = v76 * int32(76)
	goto L27
L25:
	;
	goto L26
L26:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 8))) = int64(0)
	goto L15
L27:
	;
	v87 = v80 + v71
	v89 = v87 - int32(12)
	v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))))
	if v90 == int32(1) {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	goto L26
L29:
	;
	v93 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 1))) = uint8(v93)
	goto L32
L30:
	;
	goto L31
L31:
	;
	v107 = v80 - int32(76)
	if v107 != 0 {
		v80 = v107
		goto L27
	} else {
		goto L37
	}
L32:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v87-int32(28))), 0, 4)))
	F_my_free(m, v97)
	mBase = m.M
	v99 = m.ExcPending
	if v99 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	goto L31
L34:
	;
	m.ExcPending = 0
	m.G0 = v34
	F__ZSt9terminatev(m)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L21
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L37:
	;
	goto L28
L38:
	;
	goto L14
}
func F__ZN12multi_update7prepareER4ListI4ItemEP18st_select_lex_unit(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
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
	var v37 int64
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v85 int64
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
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
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v222 int32
	_ = v222
	var v223, v223__h uint64
	_, _ = v223, v223__h
	var v225, v225__h uint64
	_, _ = v225, v225__h
	var v226, v226__h uint64
	_, _ = v226, v226__h
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v258 int64
	_ = v258
	var v259 int64
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v277 int64
	_ = v277
	var v278 int64
	_ = v278
	var v281 int32
	_ = v281
	var v284 int64
	_ = v284
	var v289 int64
	_ = v289
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v377 int32
	_ = v377
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v407 int32
	_ = v407
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v440 int32
	_ = v440
	var v446 int32
	_ = v446
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v463 int32
	_ = v463
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v481 int32
	_ = v481
	var v483 int32
	_ = v483
	var v487 int32
	_ = v487
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v574 int32
	_ = v574
	var v583 int32
	_ = v583
	var v587 int32
	_ = v587
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v631 int32
	_ = v631
	var v632 int32
	_ = v632
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v639 int32
	_ = v639
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v653 int64
	_ = v653
	var v654 int32
	_ = v654
	var v656 int32
	_ = v656
	var v658 int32
	_ = v658
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v664 int32
	_ = v664
	var v670 int32
	_ = v670
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v685 int32
	_ = v685
	var v687 int32
	_ = v687
	var v695 int32
	_ = v695
	var v698 int32
	_ = v698
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v713, v713__h uint64
	_, _ = v713, v713__h
	var v714 int32
	_ = v714
	var v759 int32
	_ = v759
	var v769 int32
	_ = v769
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v795, v795__h uint64
	_, _ = v795, v795__h
	var v796 int32
	_ = v796
	var v804 int32
	_ = v804
	var v807 int32
	_ = v807
	var v814 int32
	_ = v814
	var v822 int32
	_ = v822
	var v823 int32
	_ = v823
	var v832 int32
	_ = v832
	v12, v12__h = 0x0, 0x0
	v14 = m.G0
	v16 = v14 + int32(-64)
	m.G0 = v16
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 8))) = int64(0)
	v21 = v14 + int32(-8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4))) = v21
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 141, 1))))
	if v23 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 - int32(-64)
	return v832
L2:
	;
	v832 = int32(0)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v26 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 141, 1))) = uint8(v26)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 10364, 4))) = int32(2)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10072, 8))) = int64(0)
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18550084, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 7164, 8))) = base.I64_rotl(v37, int64(32))
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 4, 4)))
	if v42 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v44 = v42
	v45 = v41
	goto L8
L6:
	;
	goto L7
L7:
	;
	v85 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 8))) = v85
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 8))) = v85
	v94 = int32(0)
	v98 = F__Z12setup_fieldsP3THD20Bounds_checked_arrayIP4ItemER4ListIS2_E17enum_column_usagePS6_S9_b9THD_WHERE(m, v88, v14+int32(-56), v87, int32(2), v94, v94, v94, int32(7))
	mBase = m.M
	v101 = m.ExcPending
	if v101 != 0 {
		goto L14
	} else {
		goto L15
	}
L8:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 336, 4))) = v56 + int32(240)
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 256, 4)))
	v66 = int32(base.Ui32(v60+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v66 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 240, 4)))
	base.MemoryFill(m, v67, int32(0), v66)
	goto L12
L11:
	;
	goto L12
L12:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
	if v71 != 0 {
		v44 = v71
		v45 = v70
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L9
L14:
	;
	return int32(0)
L15:
	;
	if v98 != 0 {
		v832 = v26
		goto L1
	} else {
		goto L16
	}
L16:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4))) = v103
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 4)))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4)))
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = v108
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v106
	if v103 != 0 {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v113 = v105
	goto L19
L18:
	;
	v113 = v14 + int32(-36)
	goto L19
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v113
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v115
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 4, 4)))
	if v108 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v120 = v117
	goto L22
L21:
	;
	v120 = v14 + int32(-48)
	goto L22
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 4))) = v120
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
	v127 = F__ZN5TABLE35check_assignability_explicit_fieldsE4ListI4ItemES2_b(m, v14+int32(-36), v14+int32(-48), v126)
	mBase = m.M
	v128 = m.ExcPending
	if v128 != 0 {
		goto L14
	} else {
		goto L23
	}
L23:
	;
	if v127 != 0 {
		v832 = v26
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 4, 4)))
	if v130 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v132 = v129
	v133 = v130
	goto L28
L26:
	;
	v297 = v129
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4))) = v21
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 8))) = int64(0)
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 4, 4)))
	if v312 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L28:
	;
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 148, 4)))
	v146 = v144 + int32(192)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 336, 4))) = v146
	v149 = v144 + int32(240)
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 16, 4)))
	v161 = int32(63)
	v163 = int32(6)
	v164 = int32(base.Ui32(v160+v161) >> (uint(v163) % 32))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 16, 4)))
	v169 = int32(base.Ui32(v165+v161) >> (uint(v163) % 32))
	if base.Ui32(v164) < base.Ui32(v169) {
		goto L32
	} else {
		goto L33
	}
L29:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v297 = v295
	goto L27
L30:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 4, 4)))
	if v294 != 0 {
		v132 = v293
		v133 = v294
		goto L28
	} else {
		goto L61
	}
L31:
	;
	v277 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 8)))
	v278 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 0, 8)))
	if base.Ui32(v160) < base.Ui32(v165) {
		goto L55
	} else {
		goto L56
	}
L32:
	;
	v171 = v164
	goto L34
L33:
	;
	v171 = v169
	goto L34
L34:
	;
	if base.Ui32(v171) < base.Ui32(int32(2)) {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v267 = v159
	v268 = v158
	goto L31
L36:
	;
	goto L37
L37:
	;
	v175 = v158 ^ int32(-1)
	v178 = v158 + v171<<(uint(int32(3))%32)
	v179 = int32(8)
	v180 = v178 - v179
	v182 = v158 + v179
	if base.Ui32(v182) < base.Ui32(v180) {
		goto L40
	} else {
		goto L41
	}
L38:
	;
	v248 = v238
	v249 = v239
	goto L52
L39:
	;
	v238 = v159
	v239 = v158
	goto L38
L40:
	;
	v184 = v180
	goto L42
L41:
	;
	v184 = v182
	goto L42
L42:
	;
	v185 = v175 + v184
	if base.Ui32(v185) < base.Ui32(int32(152)) {
		goto L39
	} else {
		goto L43
	}
L43:
	;
	v189 = v178 - int32(8)
	if base.Ui32(v182) < base.Ui32(v189) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	v191 = v189
	goto L46
L45:
	;
	v191 = v182
	goto L46
L46:
	;
	v196 = (v191+v175)&int32(-8) + int32(8)
	if base.B2i32(base.Ui32(v158) < base.Ui32(v159+v196))&base.B2i32(base.Ui32(v159) < base.Ui32(v196+v158)) != 0 {
		goto L39
	} else {
		goto L47
	}
L47:
	;
	v202 = int32(3)
	v205 = int32(base.Ui32(v185)>>(uint(v202)%32)) + int32(1)
	v207 = v205 & int32(1073741822)
	v209 = v207 << (uint(v202) % 32)
	v210 = v159 + v209
	v211 = v209 + v158
	v214 = v158
	v215 = v159
	v216 = v207
	goto L48
L48:
	;
	v222 = int32(0)
	base.Simd_p_fx108(m, v214, v215)
	v229 = int32(16)
	v234 = v216 - int32(2)
	if v234 != 0 {
		v214 = v214 + v229
		v215 = v215 + v229
		v216 = v234
		goto L48
	} else {
		goto L50
	}
L49:
	;
	if v207 == v205 {
		v267 = v210
		v268 = v211
		goto L31
	} else {
		goto L51
	}
L50:
	;
	goto L49
L51:
	;
	v238 = v210
	v239 = v211
	goto L38
L52:
	;
	v258 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 8)))
	v259 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v248)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 0, 8))) = v258 | v259
	v262 = int32(8)
	v263 = v248 + v262
	v265 = v249 + v262
	if base.Ui32(v265) < base.Ui32(v180) {
		v248 = v263
		v249 = v265
		goto L52
	} else {
		goto L54
	}
L53:
	;
	v267 = v263
	v268 = v265
	goto L31
L54:
	;
	goto L53
L55:
	;
	v281 = v160
	goto L57
L56:
	;
	v281 = v165
	goto L57
L57:
	;
	v284 = int64(-1)
	if v281&int32(63) != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v289 = int64(-1)<<(uint(base.I64_extend_i32_u(v281))%64) ^ v284
	goto L60
L59:
	;
	v289 = v284
	goto L60
L60:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 8))) = v277 | v278&v289
	goto L30
L61:
	;
	goto L29
L62:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = v385
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v388 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 10448, 1))))
	if v388 != 0 {
		v832 = v26
		goto L1
	} else {
		goto L78
	}
L63:
	;
	v315 = int32(0)
	v377 = v315
	v385 = v315
	goto L62
L64:
	;
	goto L65
L65:
	;
	v319 = v297
	v323 = int32(0)
	v324 = v312
	goto L66
L66:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 148, 4)))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 20, 4)))
	v335 = F_memdup_root(m, v333, v324, int32(1304))
	mBase = m.M
	v336 = m.ExcPending
	if v336 != 0 {
		goto L14
	} else {
		goto L68
	}
L67:
	;
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 56, 4)))
	v377 = v368
	v385 = v371
	goto L62
L68:
	;
	if v335 == int32(0) {
		goto L69
	} else {
		goto L70
	}
L69:
	;
	v832 = v26
	goto L1
L70:
	;
	goto L71
L71:
	;
	v339 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4)))
	v340 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))) = v339 + v340
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v343)), 0, 4))) = v335
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 572, 4))) = v323
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 60, 4))) = v335
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v335)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 572, 4))) = v323
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 56, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 518, 1))) = uint8(v340)
	v354 = F__ZN5TABLE41prepare_triggers_for_update_stmt_or_eventEv(m, v331)
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L14
	} else {
		goto L72
	}
L72:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 368, 4)))
	v363 = int32(base.Ui32(v357+int32(63))>>(uint(int32(3))%32)) & int32(536870904)
	if v363 != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v368 = v323 + int32(1)
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 4, 4)))
	if v370 != 0 {
		v319 = v369
		v323 = v368
		v324 = v370
		goto L66
	} else {
		goto L77
	}
L74:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331)), 352, 4)))
	base.MemoryFill(m, v364, int32(0), v363)
	goto L76
L75:
	;
	goto L76
L76:
	;
	goto L73
L77:
	;
	goto L67
L78:
	;
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v389 == int32(0) {
		v463 = v387
		goto L79
	} else {
		goto L80
	}
L79:
	;
	v472 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v472)), 4, 4)))
	if v473 != 0 {
		goto L103
	} else {
		goto L104
	}
L80:
	;
	v392 = int32(0)
	v396 = v392
	v398 = v392
	goto L81
L81:
	;
	goto L83
L82:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v456 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v455)), 10448, 1))))
	if v456 == int32(0) {
		v463 = v455
		goto L79
	} else {
		goto L102
	}
L83:
	;
	v407 = m.G1
	v410 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407+int32(372))), 0, 4)))
	goto L86
L84:
	;
	if v412 != 0 {
		goto L89
	} else {
		goto L90
	}
L85:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v419 = m.ExcPending
	if v419 != 0 {
		goto L14
	} else {
		goto L88
	}
L86:
	;
	v412 = F_thd_alloc(m, v410, int32(12))
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L85
	} else {
		goto L87
	}
L87:
	;
	goto L84
L88:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 4, 4))) = v412
	goto L91
L90:
	;
	goto L91
L91:
	;
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v425+v396)), 0, 4))) = v412
	goto L92
L92:
	;
	v428 = m.G1
	v431 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v428+int32(372))), 0, 4)))
	goto L95
L93:
	;
	if v433 != 0 {
		goto L98
	} else {
		goto L99
	}
L94:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L14
	} else {
		goto L97
	}
L95:
	;
	v433 = F_thd_alloc(m, v431, int32(12))
	mBase = m.M
	v434 = m.ExcPending
	if v434 != 0 {
		goto L94
	} else {
		goto L96
	}
L96:
	;
	goto L93
L97:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4))) = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 4, 4))) = v433
	goto L100
L99:
	;
	goto L100
L100:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446+v396)), 0, 4))) = v433
	v452 = v398 + int32(1)
	v453 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if base.Ui32(v452) < base.Ui32(v453) {
		v396 = v396 + int32(4)
		v398 = v452
		goto L81
	} else {
		goto L101
	}
L101:
	;
	goto L82
L102:
	;
	v832 = v26
	goto L1
L103:
	;
	v475 = v473
	v481 = v24
	v483 = v472
	goto L106
L104:
	;
	v574 = v463
	goto L105
L105:
	;
	v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if v583 == int32(0) {
		goto L132
	} else {
		goto L133
	}
L106:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 4)))
	v488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v487)), 396, 4)))
	v489 = m.T0[v488].(func(*base.Module, int32) int32)(m, v475)
	mBase = m.M
	v490 = m.ExcPending
	if v490 != 0 {
		goto L14
	} else {
		goto L108
	}
L107:
	;
	v568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v568)), 10448, 1))))
	if v569 != 0 {
		v832 = v26
		goto L1
	} else {
		goto L130
	}
L108:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v489)), 152, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491)), 12, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 144, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 572, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 4)))
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 4, 4)))
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v496)), 0, 4)))
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 844, 4)))
	v500 = m.T0[v499].(func(*base.Module, int32, int32, int32) int32)(m, v496, v497, v489)
	mBase = m.M
	v501 = m.ExcPending
	if v501 != 0 {
		goto L14
	} else {
		goto L109
	}
L109:
	;
	if v500 != 0 {
		v832 = v26
		goto L1
	} else {
		goto L110
	}
L110:
	;
	v503 = v494 << (uint(int32(2)) % 32)
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503+v504)), 0, 4)))
	goto L111
L111:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 20, 4)))
	v510 = F_alloc_root(m, v508, int32(8))
	mBase = m.M
	v511 = m.ExcPending
	if v511 != 0 {
		goto L113
	} else {
		goto L114
	}
L112:
	;
	if v510 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L113:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L14
	} else {
		goto L115
	}
L114:
	;
	goto L112
L115:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L116:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535+v503)), 0, 4)))
	goto L120
L117:
	;
	v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v520)), 0, 4))) = int32(0)
	goto L116
L118:
	;
	goto L119
L119:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 4, 4))) = v489
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 0, 4))) = int32(18586424)
	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v526)), 0, 4))) = v510
	v528 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 4, 4)))
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 4, 4))) = v529
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 8, 4))) = v531 + int32(1)
	goto L116
L120:
	;
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v538)), 20, 4)))
	v541 = F_alloc_root(m, v539, int32(8))
	mBase = m.M
	v542 = m.ExcPending
	if v542 != 0 {
		goto L122
	} else {
		goto L123
	}
L121:
	;
	if v541 == int32(0) {
		goto L126
	} else {
		goto L127
	}
L122:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L14
	} else {
		goto L124
	}
L123:
	;
	goto L121
L124:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L125:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4)))
	v567 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v566)), 4, 4)))
	if v567 != 0 {
		v475 = v567
		v481 = v495
		v483 = v566
		goto L106
	} else {
		goto L129
	}
L126:
	;
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 0, 4))) = int32(0)
	goto L125
L127:
	;
	goto L128
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 4, 4))) = v496
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v541)), 0, 4))) = int32(18586424)
	v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v557)), 0, 4))) = v541
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 4, 4)))
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v559)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 4, 4))) = v560
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 8, 4))) = v562 + int32(1)
	goto L125
L129:
	;
	goto L107
L130:
	;
	v574 = v568
	goto L105
L131:
	;
	goto L146
L132:
	;
	v637 = int32(0)
	v639 = v574
	goto L131
L133:
	;
	goto L134
L134:
	;
	v587 = int32(0)
	v591 = v587
	v592 = v587
	v596 = v587
	goto L135
L135:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603+v591)), 0, 4)))
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 8, 4)))
	v607 = v606 + v377
	if v606 == int32(0) {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	v634 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v637 = v627
	v639 = v634
	goto L131
L137:
	;
	if base.Ui32(v607) < base.Ui32(v592) {
		goto L142
	} else {
		goto L143
	}
L138:
	;
	v611 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 0, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v611)), 4, 4)))
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 152, 4)))
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 12, 4)))
	F__Z33switch_to_nullable_trigger_fieldsR4ListI4ItemEP5TABLE(m, v605, v614)
	mBase = m.M
	v616 = m.ExcPending
	if v616 != 0 {
		goto L14
	} else {
		goto L139
	}
L139:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v618 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v617)), 1884, 1))))
	if v618&int32(2) != 0 {
		goto L137
	} else {
		goto L140
	}
L140:
	;
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 108, 4)))
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621+v591)), 0, 4)))
	F__Z33switch_to_nullable_trigger_fieldsR4ListI4ItemEP5TABLE(m, v623, v614)
	mBase = m.M
	v625 = m.ExcPending
	if v625 != 0 {
		goto L14
	} else {
		goto L141
	}
L141:
	;
	goto L137
L142:
	;
	v627 = v592
	goto L144
L143:
	;
	v627 = v607
	goto L144
L144:
	;
	v631 = v596 + int32(1)
	v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	if base.Ui32(v631) < base.Ui32(v632) {
		v591 = v591 + int32(4)
		v592 = v627
		v596 = v631
		goto L135
	} else {
		goto L145
	}
L145:
	;
	goto L136
L146:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v639)), 20, 4)))
	v649 = int32(-1)
	v653 = base.I64_extend_i32_u(v637) * int64(76)
	v654 = base.I32_wrap_i64(v653)
	v656 = v654 + int32(4)
	if base.Ui32(v656) < base.Ui32(v654) {
		goto L149
	} else {
		goto L150
	}
L147:
	;
	if v663 == int32(0) {
		goto L158
	} else {
		goto L159
	}
L148:
	;
	m.ExcPending = 0
	m.G0 = v16
	F__ZSt9terminatev(m)
	mBase = m.M
	v670 = m.ExcPending
	if v670 != 0 {
		goto L14
	} else {
		goto L156
	}
L149:
	;
	v658 = v649
	goto L151
L150:
	;
	v658 = v656
	goto L151
L151:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v653)>>(uint(int64(32))%64))) != 0 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v662 = v649
	goto L154
L153:
	;
	v662 = v658
	goto L154
L154:
	;
	v663 = F_alloc_root(m, v648, v662)
	mBase = m.M
	v664 = m.ExcPending
	if v664 != 0 {
		goto L148
	} else {
		goto L155
	}
L155:
	;
	goto L147
L156:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L157:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v814
	v822 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v823 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v822)), 10448, 1))))
	v832 = v823
	goto L1
L158:
	;
	v814 = int32(0)
	goto L157
L159:
	;
	goto L160
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 0, 4))) = v637
	v675 = int32(4)
	v677 = v663 + v675
	if v637 == int32(0) {
		v814 = v677
		goto L157
	} else {
		goto L161
	}
L161:
	;
	v680 = int32(76)
	v681 = v654 - v680
	v683 = base.I32_div_u_s(v681, v680)
	v685 = v683 + int32(1)
	v687 = v685 & int32(3)
	if base.Ui32(int32(228)) <= base.Ui32(v681) {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v695 = int32(0)
	v698 = v685 & int32(134217724)
	goto L165
L163:
	;
	v769 = v675
	goto L164
L164:
	;
	v783 = v663 + v769 + int32(48)
	v784 = v687 * int32(76)
	goto L169
L165:
	;
	v706 = v695 + v663
	v709 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706+int32(48))), 0, 4))) = v709
	v713, v713__h = 0x0, 0x0
	v714 = int32(0)
	base.Simd_p_v128_store(m, v706+int32(52), v714, v713, v713__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706+int32(68))), 0, 2))) = uint16(v714)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706+int32(124))), 0, 4))) = v709
	base.Simd_p_v128_store(m, v706+int32(128), v714, v12, v12__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706+int32(144))), 0, 2))) = uint16(v714)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706+int32(200))), 0, 4))) = v709
	base.Simd_p_v128_store(m, v706+int32(204), v714, v12, v12__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706+int32(220))), 0, 2))) = uint16(v714)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706+int32(276))), 0, 4))) = v709
	base.Simd_p_v128_store(m, v706+int32(280), v714, v12, v12__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706+int32(296))), 0, 2))) = uint16(v714)
	v759 = v698 - int32(4)
	if v759 != 0 {
		v695 = v695 + int32(304)
		v698 = v759
		goto L165
	} else {
		goto L167
	}
L166:
	;
	if v687 == int32(0) {
		v814 = v677
		goto L157
	} else {
		goto L168
	}
L167:
	;
	goto L166
L168:
	;
	v769 = v695 + int32(308)
	goto L164
L169:
	;
	v795, v795__h = 0x0, 0x0
	v796 = int32(0)
	base.Simd_p_v128_store(m, v783, v796, v795, v795__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783)), 16, 2))) = uint16(v796)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v783-int32(4))), 0, 4))) = int32(18521900)
	v804 = int32(76)
	v807 = v784 - v804
	if v807 != 0 {
		v783 = v783 + v804
		v784 = v807
		goto L169
	} else {
		goto L171
	}
L170:
	;
	v814 = v677
	goto L157
L171:
	;
	goto L170
}
