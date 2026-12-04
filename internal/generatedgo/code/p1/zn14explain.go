package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14Explain_insertD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16951456)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16785752)
			F_delete_dynamic(m, l0+int32(16))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16785752)
		F_delete_dynamic(m, l0+int32(16))
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			return l0
		}
	}
}
func F__ZN14Explain_update13print_explainEP13Explain_queryP18select_result_sinkhb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int64
	_ = v29
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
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
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v144 int64
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v172 int64
	_ = v172
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v193 int32
	_ = v193
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int64
	_ = v205
	var v208 int32
	_ = v208
	var v213 int32
	_ = v213
	var v215 int64
	_ = v215
	var v220 int32
	_ = v220
	var v226 int64
	_ = v226
	var v229 int32
	_ = v229
	var v236 int32
	_ = v236
	var v237 int32
	_ = v237
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v278 int32
	_ = v278
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v297 int32
	_ = v297
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v341 int32
	_ = v341
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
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
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v375 int32
	_ = v375
	var v378 int32
	_ = v378
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int64
	_ = v415
	var v419 int64
	_ = v419
	var v425 float64
	_ = v425
	var v426 int64
	_ = v426
	var v433 float64
	_ = v433
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v454 int32
	_ = v454
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v479 int32
	_ = v479
	var v483 int32
	_ = v483
	var v484 int32
	_ = v484
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v490 int32
	_ = v490
	var v491 int32
	_ = v491
	var v493 int32
	_ = v493
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v507 int32
	_ = v507
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v525 int32
	_ = v525
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v544 int32
	_ = v544
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v555 int32
	_ = v555
	var v556 int32
	_ = v556
	var v557 int64
	_ = v557
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v580 int32
	_ = v580
	var v581 int32
	_ = v581
	var v583 int32
	_ = v583
	var v584 int32
	_ = v584
	var v593 int32
	_ = v593
	var v596 int32
	_ = v596
	var v605 int32
	_ = v605
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v616 int32
	_ = v616
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v631 int32
	_ = v631
	var v633 int32
	_ = v633
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v646 int32
	_ = v646
	var v658 int32
	_ = v658
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v671 int32
	_ = v671
	var v690 int32
	_ = v690
	var v691 int64
	_ = v691
	var v694 int32
	_ = v694
	var v697 int32
	_ = v697
	var v699 int32
	_ = v699
	var v701 int32
	_ = v701
	var v709 int32
	_ = v709
	var v710 int32
	_ = v710
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v731 int32
	_ = v731
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v756 int32
	_ = v756
	var v758 int32
	_ = v758
	var v760 int32
	_ = v760
	var v766 int32
	_ = v766
	v6 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(352)
	m.G0 = v21
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 280, 4))) = v6
	v25 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 264, 4))) = v25
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 284, 2))) = uint16(v6)
	v29 = int64(274877906944)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 272, 8))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 268, 4))) = v21 + int32(286)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 180, 4))) = v21 + int32(198)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 176, 4))) = v25
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 2))) = uint16(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 8))) = v29
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = v21 + int32(110)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = v25
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 2))) = uint16(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 8))) = v29
	goto L2
L1:
	;
	v739 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 1))))
	if v739 == int32(1) {
		goto L249
	} else {
		goto L250
	}
L2:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 117, 1))))
	if v56 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L3:
	;
	goto L1
L4:
	;
	v690 = int32(m.ExcTag)
	v691 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v694 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 1))))
	if v694 == int32(1) {
		goto L224
	} else {
		goto L225
	}
L5:
	;
	v658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 1))))
	if v658 != int32(1) {
		goto L1
	} else {
		goto L218
	}
L6:
	;
	v74 = v21 + int32(92)
	v76 = v21 + int32(180)
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	if v77 != 0 {
		goto L19
	} else {
		goto L20
	}
L7:
	;
	v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 118, 1))))
	if v59 != int32(1) {
		goto L6
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	v62 = int32(1)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v56&v62 != 0 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	goto L9
L11:
	;
	v69 = int32(18769560)
	goto L13
L12:
	;
	v69 = int32(18769564)
	goto L13
L13:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
	v71 = F__Z26print_explain_message_lineP18select_result_sinkhbjPKcPyS2_(m, l2, l3, l4, v62, v63, int32(0), v70)
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L4
	} else {
		goto L14
	}
L14:
	;
	v646 = v71
	goto L5
L15:
	;
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 1))))
	if v322 == int32(1) {
		goto L81
	} else {
		goto L82
	}
L16:
	;
	v304 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 1))))
	if v304 != int32(1) {
		goto L15
	} else {
		goto L75
	}
L17:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	v291 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289+v124)), 0, 1))) = uint8(v291)
	if v119 != 0 {
		goto L72
	} else {
		goto L73
	}
L18:
	;
	if v137 != 0 {
		goto L16
	} else {
		goto L71
	}
L19:
	;
	F__ZN20Explain_quick_select9print_keyEP6String(m, v77, v21+int32(264))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L4
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	if v162 == int32(0) {
		goto L15
	} else {
		goto L48
	}
L22:
	;
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	F__ZN20Explain_quick_select13print_key_lenEP6String(m, v82, v21+int32(176))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L4
	} else {
		goto L23
	}
L23:
	;
	v87 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 4))) = v87
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = int32(18521900)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 2))) = uint16(v87)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 8))) = int64(274877906944)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v21 + int32(22)
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 0, 4)))
	if int32(1)<<(uint(v99)%32)&int32(137) != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v107 = base.B2i32(base.Ui32(v99) <= base.Ui32(int32(7)))
	goto L26
L25:
	;
	v107 = v87
	goto L26
L26:
	;
	if v107 != 0 {
		goto L16
	} else {
		goto L27
	}
L27:
	;
	goto L28
L28:
	;
	F__ZN20Explain_quick_select21print_extra_recursiveEP6String(m, v98, v21)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v143 = int32(m.ExcTag)
	v144 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 1))))
	if v147 == int32(1) {
		goto L40
	} else {
		goto L41
	}
L31:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v110 == int32(0) {
		goto L16
	} else {
		goto L32
	}
L32:
	;
	v117 = F__ZN6String6appendEPKcm(m, v21+int32(88), int32(8922406), int32(6))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L30
	} else {
		goto L33
	}
L33:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	if v119 == int32(0) {
		goto L16
	} else {
		goto L34
	}
L34:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	v124 = v123 + v119
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 100, 4)))
	if base.Ui32(v124) < base.Ui32(v125) {
		goto L17
	} else {
		goto L35
	}
L35:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
	if base.Ui32(v127) <= base.Ui32(int32(4095)) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v133 = v127<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4))) = v133
	v135 = v133
	goto L38
L37:
	;
	v135 = v127
	goto L38
L38:
	;
	v137 = F__ZN13Binary_string11realloc_rawEm(m, v74, v135+v124)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L30
	} else {
		goto L39
	}
L39:
	;
	goto L18
L40:
	;
	v150 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 1))) = uint8(v150)
	goto L43
L41:
	;
	goto L42
L42:
	;
	{
		m.ExcTag = uint32(v143)
		m.ExcVals[0] = uint64(v144)
		m.ExcPending = 1
	}
	goto L4
L43:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	F_my_free(m, v152)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L45
	} else {
		goto L46
	}
L44:
	;
	goto L42
L45:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v160 = m.ExcPending
	if v160 != 0 {
		goto L4
	} else {
		goto L47
	}
L46:
	;
	goto L44
L47:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L48:
	;
	v165 = F_strlen(m, v162)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 276, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 272, 4))) = v165
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 268, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 264, 4))) = int32(18521900)
	v172 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4))))
	v178 = m.G0
	v180 = v178 - int32(80)
	if int64(0) <= v172 {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 176, 4))) = int32(18521900)
	v286 = F__ZN13Binary_string4copyEPKcm(m, v76, v21, v278-v21)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L4
	} else {
		goto L70
	}
L50:
	;
	goto L49
L51:
	;
	v199 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 64, 1))) = uint8(v199)
	v202 = v180 - int32(-64)
	if base.Ui64(int64(2147483648)) <= base.Ui64(v172) {
		goto L57
	} else {
		goto L58
	}
L52:
	;
	if v172 != int64(0) {
		goto L51
	} else {
		goto L55
	}
L53:
	;
	goto L52
L55:
	;
	v193 = int32(48)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 2))) = uint16(v193)
	v278 = v21 + int32(1)
	goto L50
L56:
	;
	v265 = v21 - int32(1)
	v266 = v257
	goto L67
L57:
	;
	v205 = v172
	v208 = v202
	goto L60
L58:
	;
	v226 = v172
	v229 = v202
	goto L59
L59:
	;
	v236 = base.I32_wrap_i64(v226)
	v237 = v229
	goto L64
L60:
	;
	v213 = v208 - int32(1)
	v215 = base.I64_div_u_s(v205, int64(10))
	v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v205+v215*int64(4294967286)))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 1))) = uint8(v220)
	if base.Ui64(int64(21474836479)) < base.Ui64(v205) {
		v205 = v215
		v208 = v213
		goto L60
	} else {
		goto L62
	}
L61:
	;
	if base.Ui64(v205) < base.Ui64(int64(10)) {
		v257 = v213
		goto L56
	} else {
		goto L63
	}
L62:
	;
	goto L61
L63:
	;
	v226 = v215
	v229 = v213
	goto L59
L64:
	;
	v242 = v237 - int32(1)
	v244 = base.I32_div_u_s(v236, int32(10))
	v250 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v244*int32(246)+v236)&int32(255))), 9692512, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 0, 1))) = uint8(v250)
	if base.Ui32(int32(9)) < base.Ui32(v236) {
		v236 = v244
		v237 = v242
		goto L64
	} else {
		goto L66
	}
L65:
	;
	v257 = v242
	goto L56
L66:
	;
	goto L65
L67:
	;
	v270 = int32(1)
	v271 = v265 + v270
	v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))) = uint8(v272)
	if v272 != 0 {
		v265 = v271
		v266 = v266 + v270
		goto L67
	} else {
		goto L69
	}
L68:
	;
	v278 = v271
	goto L50
L69:
	;
	goto L68
L70:
	;
	goto L15
L71:
	;
	goto L17
L72:
	;
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	base.MemoryCopy(m, v293+v294, v122, v119)
	goto L74
L73:
	;
	goto L74
L74:
	;
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v297 + v119
	goto L16
L75:
	;
	v307 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 20, 1))) = uint8(v307)
	goto L76
L76:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	F_my_free(m, v309)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	goto L15
L78:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L4
	} else {
		goto L80
	}
L79:
	;
	goto L77
L80:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L81:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	if v325 != 0 {
		goto L84
	} else {
		goto L85
	}
L82:
	;
	goto L83
L83:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	if v338 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L84:
	;
	v330 = F__ZN6String6appendEPKcm(m, v21+int32(88), int32(8928275), int32(2))
	mBase = m.M
	v331 = m.ExcPending
	if v331 != 0 {
		goto L4
	} else {
		goto L87
	}
L85:
	;
	goto L86
L86:
	;
	v336 = F__ZN6String6appendEPKcm(m, v21+int32(88), int32(8630094), int32(11))
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L4
	} else {
		goto L88
	}
L87:
	;
	goto L86
L88:
	;
	goto L83
L89:
	;
	v385 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	if v385 != 0 {
		goto L107
	} else {
		goto L108
	}
L90:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	if v341 != 0 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v346 = F__ZN6String6appendEPKcm(m, v21+int32(88), int32(8928275), int32(2))
	mBase = m.M
	v347 = m.ExcPending
	if v347 != 0 {
		goto L4
	} else {
		goto L94
	}
L92:
	;
	v351 = v338
	goto L93
L93:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	v354 = v353 + v351
	v355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 100, 4)))
	if base.Ui32(v355) <= base.Ui32(v354) {
		goto L96
	} else {
		goto L97
	}
L94:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	if v348 == int32(0) {
		goto L89
	} else {
		goto L95
	}
L95:
	;
	v351 = v348
	goto L93
L96:
	;
	v357 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4)))
	if base.Ui32(v357) <= base.Ui32(int32(4095)) {
		goto L99
	} else {
		goto L100
	}
L97:
	;
	goto L98
L98:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	v372 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370+v354)), 0, 1))) = uint8(v372)
	if v351 != 0 {
		goto L104
	} else {
		goto L105
	}
L99:
	;
	v363 = v357<<(uint(int32(1))%32) + int32(128)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 104, 4))) = v363
	v365 = v363
	goto L101
L100:
	;
	v365 = v357
	goto L101
L101:
	;
	v367 = F__ZN13Binary_string11realloc_rawEm(m, v74, v365+v354)
	mBase = m.M
	v368 = m.ExcPending
	if v368 != 0 {
		goto L4
	} else {
		goto L102
	}
L102:
	;
	if v367 != 0 {
		goto L89
	} else {
		goto L103
	}
L103:
	;
	goto L98
L104:
	;
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	v375 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	base.MemoryCopy(m, v374+v375, v352, v351)
	goto L106
L105:
	;
	goto L106
L106:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4))) = v378 + v351
	goto L89
L107:
	;
	v386 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	if v386 != 0 {
		goto L110
	} else {
		goto L111
	}
L108:
	;
	goto L109
L109:
	;
	v399 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 1))))
	if v399 == int32(1) {
		goto L115
	} else {
		goto L116
	}
L110:
	;
	v391 = F__ZN6String6appendEPKcm(m, v21+int32(88), int32(8928275), int32(2))
	mBase = m.M
	v392 = m.ExcPending
	if v392 != 0 {
		goto L4
	} else {
		goto L113
	}
L111:
	;
	goto L112
L112:
	;
	v397 = F__ZN6String6appendEPKcm(m, v21+int32(88), int32(8441100), int32(14))
	mBase = m.M
	v398 = m.ExcPending
	if v398 != 0 {
		goto L4
	} else {
		goto L114
	}
L113:
	;
	goto L112
L114:
	;
	goto L109
L115:
	;
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	if v402 != 0 {
		goto L118
	} else {
		goto L119
	}
L116:
	;
	goto L117
L117:
	;
	v415 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8)))
	if v415 == int64(0) {
		goto L123
	} else {
		goto L124
	}
L118:
	;
	v407 = F__ZN6String6appendEPKcm(m, v21+int32(88), int32(8928275), int32(2))
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L4
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	v413 = F__ZN6String6appendEPKcm(m, v21+int32(88), int32(8533933), int32(12))
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L4
	} else {
		goto L122
	}
L121:
	;
	goto L120
L122:
	;
	goto L117
L123:
	;
	v425 = float64(100)
	goto L125
L124:
	;
	v419 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8)))
	v425 = base.F64_mul(base.F64_div(base.F64_convert_i64_u(v419), base.F64_convert_i64_u(v415)), float64(100))
	goto L125
L125:
	;
	v426 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
	if v426 == int64(0) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v433 = float64(0)
	goto L128
L127:
	;
	v433 = base.F64_div(base.F64_convert_i64_u(v415), base.F64_convert_i64_u(v426))
	goto L128
L128:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 8))) = v433
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	if v436 == int32(0) {
		goto L130
	} else {
		goto L131
	}
L129:
	;
	v465 = int32(0)
	v467 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
	if v467 != int32(1) {
		v497 = v465
		goto L143
	} else {
		goto L144
	}
L130:
	;
	v464 = int32(8953159)
	goto L129
L131:
	;
	goto L132
L132:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	v441 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 1))))
	if v441 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L133:
	;
	v445 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v440+v436)), 0, 1))))
	if v445 == int32(0) {
		v464 = v436
		goto L129
	} else {
		goto L136
	}
L134:
	;
	goto L135
L135:
	;
	v449 = l0 + int32(124)
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if base.Ui32(v450) <= base.Ui32(v440) {
		goto L138
	} else {
		goto L139
	}
L136:
	;
	goto L135
L137:
	;
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 4)))
	v464 = v461
	goto L129
L138:
	;
	v454 = F__ZN13Binary_string11realloc_rawEm(m, v449, v440+int32(1))
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L4
	} else {
		goto L141
	}
L139:
	;
	v457 = v436
	goto L140
L140:
	;
	v459 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457+v440)), 0, 1))) = uint8(v459)
	goto L137
L141:
	;
	if v454 != 0 {
		goto L137
	} else {
		goto L142
	}
L142:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v449)), 0, 4)))
	v457 = v456
	goto L140
L143:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 272, 4)))
	if v500 == int32(0) {
		v528 = v465
		goto L158
	} else {
		goto L159
	}
L144:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 52, 4)))
	if v470 == int32(0) {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v497 = int32(8953159)
	goto L143
L146:
	;
	goto L147
L147:
	;
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v475 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 1))))
	if v475 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L148:
	;
	v479 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474+v470)), 0, 1))))
	if v479 == int32(0) {
		v497 = v470
		goto L143
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	v483 = l0 + int32(52)
	v484 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if base.Ui32(v484) <= base.Ui32(v474) {
		goto L153
	} else {
		goto L154
	}
L151:
	;
	goto L150
L152:
	;
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4)))
	v497 = v495
	goto L143
L153:
	;
	v488 = F__ZN13Binary_string11realloc_rawEm(m, v483, v474+int32(1))
	mBase = m.M
	v489 = m.ExcPending
	if v489 != 0 {
		goto L4
	} else {
		goto L156
	}
L154:
	;
	v491 = v470
	goto L155
L155:
	;
	v493 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v491+v474)), 0, 1))) = uint8(v493)
	goto L152
L156:
	;
	if v488 != 0 {
		goto L152
	} else {
		goto L157
	}
L157:
	;
	v490 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v483)), 0, 4)))
	v491 = v490
	goto L155
L158:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 184, 4)))
	if v529 == int32(0) {
		goto L174
	} else {
		goto L175
	}
L159:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 268, 4)))
	if v503 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v528 = int32(8953159)
	goto L158
L161:
	;
	goto L162
L162:
	;
	v507 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 284, 1))))
	if v507 == int32(0) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500+v503)), 0, 1))))
	if v511 == int32(0) {
		v528 = v503
		goto L158
	} else {
		goto L166
	}
L164:
	;
	goto L165
L165:
	;
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 276, 4)))
	if base.Ui32(v514) <= base.Ui32(v500) {
		goto L168
	} else {
		goto L169
	}
L166:
	;
	goto L165
L167:
	;
	v527 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 268, 4)))
	v528 = v527
	goto L158
L168:
	;
	v520 = F__ZN13Binary_string11realloc_rawEm(m, v21+int32(268), v500+int32(1))
	mBase = m.M
	v521 = m.ExcPending
	if v521 != 0 {
		goto L4
	} else {
		goto L171
	}
L169:
	;
	v523 = v503
	goto L170
L170:
	;
	v525 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523+v500)), 0, 1))) = uint8(v525)
	goto L167
L171:
	;
	if v520 != 0 {
		goto L167
	} else {
		goto L172
	}
L172:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 268, 4)))
	v523 = v522
	goto L170
L173:
	;
	v557 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
	v558 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 96, 4)))
	v559 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	if v559 != 0 {
		goto L192
	} else {
		goto L193
	}
L174:
	;
	v556 = int32(0)
	goto L173
L175:
	;
	goto L176
L176:
	;
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 180, 4)))
	if v533 == int32(0) {
		goto L177
	} else {
		goto L178
	}
L177:
	;
	v556 = int32(8953159)
	goto L173
L178:
	;
	goto L179
L179:
	;
	v537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 1))))
	if v537 == int32(0) {
		goto L180
	} else {
		goto L181
	}
L180:
	;
	v541 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v529+v533)), 0, 1))))
	if v541 == int32(0) {
		v556 = v533
		goto L173
	} else {
		goto L183
	}
L181:
	;
	goto L182
L182:
	;
	v544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 188, 4)))
	if base.Ui32(v544) <= base.Ui32(v529) {
		goto L185
	} else {
		goto L186
	}
L183:
	;
	goto L182
L184:
	;
	v555 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 180, 4)))
	v556 = v555
	goto L173
L185:
	;
	v548 = F__ZN13Binary_string11realloc_rawEm(m, v76, v529+int32(1))
	mBase = m.M
	v549 = m.ExcPending
	if v549 != 0 {
		goto L4
	} else {
		goto L188
	}
L186:
	;
	v551 = v533
	goto L187
L187:
	;
	v553 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551+v529)), 0, 1))) = uint8(v553)
	goto L184
L188:
	;
	if v548 != 0 {
		goto L184
	} else {
		goto L189
	}
L189:
	;
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 180, 4)))
	v551 = v550
	goto L187
L190:
	;
	v572 = int32(0)
	if v557 == int64(0) {
		goto L198
	} else {
		goto L199
	}
L191:
	;
	v569 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v558+v567)), 0, 1))) = uint8(v569)
	goto L190
L192:
	;
	v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 100, 4)))
	if base.Ui32(v558) < base.Ui32(v560) {
		v567 = v559
		goto L191
	} else {
		goto L195
	}
L193:
	;
	goto L194
L194:
	;
	v564 = F__ZN13Binary_string11realloc_rawEm(m, v74, v558+int32(1))
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L4
	} else {
		goto L196
	}
L195:
	;
	goto L194
L196:
	;
	if v564 != 0 {
		goto L190
	} else {
		goto L197
	}
L197:
	;
	v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	v567 = v566
	goto L191
L198:
	;
	v580 = v572
	goto L200
L199:
	;
	v580 = v21
	goto L200
L200:
	;
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	F__ZL17print_explain_rowP18select_result_sinkhbjPKcS2_S2_9join_typeP11String_listS2_S2_S2_PyPddS2_(m, l2, l3, l4, v435, v464, v497, v499, l0+int32(212), v528, v556, l0+int32(352), v580, v425, v581)
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L4
	} else {
		goto L201
	}
L201:
	;
	v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v584 <= int32(0) {
		v646 = v572
		goto L5
	} else {
		goto L202
	}
L202:
	;
	v593 = v572
	v596 = v584
	goto L203
L203:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605+v593<<(uint(int32(2))%32))), 0, 4)))
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	if base.Ui32(v609) < base.Ui32(v610) {
		goto L207
	} else {
		goto L208
	}
L204:
	;
	v646 = int32(0)
	goto L5
L205:
	;
	v637 = v593 + int32(1)
	if v637 < v635 {
		v593 = v637
		v596 = v635
		goto L203
	} else {
		goto L217
	}
L206:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627)), 0, 4)))
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v628)), 8, 4)))
	v630 = m.T0[v629].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, v627, l1, l2, l3, l4)
	mBase = m.M
	v631 = m.ExcPending
	if v631 != 0 {
		goto L4
	} else {
		goto L213
	}
L207:
	;
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612+v609<<(uint(int32(2))%32))), 0, 4)))
	if v616 != 0 {
		v627 = v616
		goto L206
	} else {
		goto L210
	}
L208:
	;
	goto L209
L209:
	;
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
	if base.Ui32(v618) <= base.Ui32(v609) {
		v635 = v596
		goto L205
	} else {
		goto L211
	}
L210:
	;
	goto L209
L211:
	;
	v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v620+v609<<(uint(int32(2))%32))), 0, 4)))
	if v624 == int32(0) {
		v635 = v596
		goto L205
	} else {
		goto L212
	}
L212:
	;
	v627 = v624
	goto L206
L213:
	;
	if v630 != 0 {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v646 = int32(1)
	goto L5
L215:
	;
	goto L216
L216:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v635 = v633
	goto L205
L217:
	;
	goto L204
L218:
	;
	v661 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 1))) = uint8(v661)
	goto L219
L219:
	;
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	F_my_free(m, v663)
	mBase = m.M
	v665 = m.ExcPending
	if v665 != 0 {
		goto L221
	} else {
		goto L222
	}
L220:
	;
	goto L3
L221:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v671 = m.ExcPending
	if v671 != 0 {
		goto L4
	} else {
		goto L223
	}
L222:
	;
	goto L220
L223:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L224:
	;
	v697 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 108, 1))) = uint8(v697)
	goto L227
L225:
	;
	goto L226
L226:
	;
	v710 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 1))))
	if v710 == int32(1) {
		goto L233
	} else {
		goto L234
	}
L227:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4)))
	F_my_free(m, v699)
	mBase = m.M
	v701 = m.ExcPending
	if v701 != 0 {
		goto L229
	} else {
		goto L230
	}
L228:
	;
	goto L226
L229:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v709 = m.ExcPending
	if v709 != 0 {
		goto L231
	} else {
		goto L232
	}
L230:
	;
	goto L228
L231:
	;
	return int32(0)
L232:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L233:
	;
	v713 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 1))) = uint8(v713)
	goto L236
L234:
	;
	goto L235
L235:
	;
	v724 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 284, 1))))
	if v724 == int32(1) {
		goto L241
	} else {
		goto L242
	}
L236:
	;
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 180, 4)))
	F_my_free(m, v715)
	mBase = m.M
	v717 = m.ExcPending
	if v717 != 0 {
		goto L238
	} else {
		goto L239
	}
L237:
	;
	goto L235
L238:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v723 = m.ExcPending
	if v723 != 0 {
		goto L231
	} else {
		goto L240
	}
L239:
	;
	goto L237
L240:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L241:
	;
	v727 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 284, 1))) = uint8(v727)
	goto L244
L242:
	;
	goto L243
L243:
	;
	{
		m.ExcTag = uint32(v690)
		m.ExcVals[0] = uint64(v691)
		m.ExcPending = 1
	}
	goto L231
L244:
	;
	v729 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 268, 4)))
	F_my_free(m, v729)
	mBase = m.M
	v731 = m.ExcPending
	if v731 != 0 {
		goto L246
	} else {
		goto L247
	}
L245:
	;
	goto L243
L246:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v737 = m.ExcPending
	if v737 != 0 {
		goto L231
	} else {
		goto L248
	}
L247:
	;
	goto L245
L248:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L249:
	;
	v742 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 196, 1))) = uint8(v742)
	goto L252
L250:
	;
	goto L251
L251:
	;
	v753 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 284, 1))))
	if v753 == int32(1) {
		goto L257
	} else {
		goto L258
	}
L252:
	;
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 180, 4)))
	F_my_free(m, v744)
	mBase = m.M
	v746 = m.ExcPending
	if v746 != 0 {
		goto L254
	} else {
		goto L255
	}
L253:
	;
	goto L251
L254:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v752 = m.ExcPending
	if v752 != 0 {
		goto L231
	} else {
		goto L256
	}
L255:
	;
	goto L253
L256:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L257:
	;
	v756 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 284, 1))) = uint8(v756)
	goto L260
L258:
	;
	goto L259
L259:
	;
	m.G0 = v21 + int32(352)
	return v646
L260:
	;
	v758 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 268, 4)))
	F_my_free(m, v758)
	mBase = m.M
	v760 = m.ExcPending
	if v760 != 0 {
		goto L262
	} else {
		goto L263
	}
L261:
	;
	goto L259
L262:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v766 = m.ExcPending
	if v766 != 0 {
		goto L231
	} else {
		goto L264
	}
L263:
	;
	goto L261
L264:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZN14Explain_update18print_explain_jsonEP13Explain_queryP11Json_writerb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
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
	var v26 int32
	_ = v26
	var v29 int64
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v40 int64
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v217 int32
	_ = v217
	var v221 int64
	_ = v221
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v245 int32
	_ = v245
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int64
	_ = v257
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v287 int32
	_ = v287
	var v290 int32
	_ = v290
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v304, v304__h uint64
	_, _ = v304, v304__h
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v319 int64
	_ = v319
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v340 int32
	_ = v340
	var v342 int32
	_ = v342
	var v344 int32
	_ = v344
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v384 int32
	_ = v384
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v440 int32
	_ = v440
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v461 int32
	_ = v461
	var v462 int32
	_ = v462
	var v463 int64
	_ = v463
	var v465 int32
	_ = v465
	var v466 int32
	_ = v466
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int32
	_ = v470
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v476 int64
	_ = v476
	var v477 int64
	_ = v477
	var v485 int64
	_ = v485
	var v489 int64
	_ = v489
	var v493 int64
	_ = v493
	var v494 int64
	_ = v494
	var v502 int64
	_ = v502
	var v506 int64
	_ = v506
	var v511 int64
	_ = v511
	var v512 float64
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int64
	_ = v523
	var v526 int64
	_ = v526
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v535 int64
	_ = v535
	var v538 int64
	_ = v538
	var v548 float64
	_ = v548
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v553 int32
	_ = v553
	var v554 int64
	_ = v554
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int64
	_ = v560
	var v565 int64
	_ = v565
	var v569 int32
	_ = v569
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v573 int64
	_ = v573
	var v578 int64
	_ = v578
	var v582 int32
	_ = v582
	var v586 float64
	_ = v586
	var v587 int32
	_ = v587
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v593 int32
	_ = v593
	var v594 int32
	_ = v594
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v599 int32
	_ = v599
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v613 int32
	_ = v613
	var v626 int32
	_ = v626
	v12 = m.G0
	v14 = v12 - int32(176)
	m.G0 = v14
	v17 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8580827))
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	F__ZN11Json_writer12start_objectEv(m, v17)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v22 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8666957))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	F__ZN11Json_writer6add_llEx(m, v22, int64(1))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L1
	} else {
		goto L5
	}
L5:
	;
	if l3 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 117, 1))))
	if v45 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L7:
	;
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8)))
	if v29 == int64(0) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v33 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8478175))
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L1
	} else {
		goto L9
	}
L9:
	;
	v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 432, 8)))
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27397392, 0, 8)))
	F__ZN11Json_writer10add_doubleEd(m, v33, base.F64_div(base.F64_mul(base.F64_convert_i64_u(v35), float64(1000)), base.F64_convert_i64_u(v40)))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	goto L6
L11:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v626 = m.ExcPending
	if v626 != 0 {
		goto L1
	} else {
		goto L230
	}
L12:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	if v69 == int32(0) {
		goto L25
	} else {
		goto L26
	}
L13:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 118, 1))))
	if v48 != int32(1) {
		goto L12
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	if v45&int32(1) != 0 {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L15
L17:
	;
	v55 = int32(18769560)
	goto L19
L18:
	;
	v55 = int32(18769564)
	goto L19
L19:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 0, 4)))
	v58 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8647212))
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L1
	} else {
		goto L20
	}
L20:
	;
	F__ZN11Json_writer12start_objectEv(m, v58)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L1
	} else {
		goto L21
	}
L21:
	;
	v63 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8653866))
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	F__ZN11Json_writer7add_strEPKc(m, v63, v56)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L1
	} else {
		goto L23
	}
L23:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L1
	} else {
		goto L24
	}
L24:
	;
	goto L11
L25:
	;
	v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 1))))
	if v82 != int32(1) {
		goto L31
	} else {
		goto L32
	}
L26:
	;
	v73 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8441106))
	mBase = m.M
	v74 = m.ExcPending
	if v74 != 0 {
		goto L1
	} else {
		goto L27
	}
L27:
	;
	F__ZN11Json_writer12start_objectEv(m, v73)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L1
	} else {
		goto L28
	}
L28:
	;
	if l3 == int32(0) {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	F__ZN16Filesort_tracker18print_json_membersEP11Json_writer(m, v79, l2)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L1
	} else {
		goto L30
	}
L30:
	;
	goto L25
L31:
	;
	v93 = base.B2i32(v69 != int32(0))
	goto L33
L32:
	;
	v88 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8534339))
	mBase = m.M
	v89 = m.ExcPending
	if v89 != 0 {
		goto L1
	} else {
		goto L34
	}
L33:
	;
	v95 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8647212))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L1
	} else {
		goto L36
	}
L34:
	;
	F__ZN11Json_writer12start_objectEv(m, v88)
	mBase = m.M
	v91 = m.ExcPending
	if v91 != 0 {
		goto L1
	} else {
		goto L35
	}
L35:
	;
	v93 = int32(1)
	goto L33
L36:
	;
	F__ZN11Json_writer12start_objectEv(m, v95)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L1
	} else {
		goto L37
	}
L37:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 0, 4)))
	v103 = m.T0[v102].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L1
	} else {
		goto L38
	}
L38:
	;
	if v103 == int32(3) {
		goto L39
	} else {
		goto L40
	}
L39:
	;
	v107 = int32(8622493)
	goto L41
L40:
	;
	v107 = int32(8620905)
	goto L41
L41:
	;
	v108 = F__ZN11Json_writer10add_memberEPKc(m, l2, v107)
	mBase = m.M
	v109 = m.ExcPending
	if v109 != 0 {
		goto L1
	} else {
		goto L42
	}
L42:
	;
	F__ZN11Json_writer6add_llEx(m, v108, int64(1))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L1
	} else {
		goto L43
	}
L43:
	;
	v114 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8637301))
	mBase = m.M
	v115 = m.ExcPending
	if v115 != 0 {
		goto L1
	} else {
		goto L44
	}
L44:
	;
	F__ZN11Json_writer7add_strERK6String(m, v114, l0+int32(120))
	mBase = m.M
	v119 = m.ExcPending
	if v119 != 0 {
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 1))))
	if v120 == int32(1) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v124 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8471369))
	mBase = m.M
	v125 = m.ExcPending
	if v125 != 0 {
		goto L1
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v158 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8630818))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L1
	} else {
		goto L58
	}
L49:
	;
	F__ZN11Json_writer11start_arrayEv(m, v124)
	mBase = m.M
	v127 = m.ExcPending
	if v127 != 0 {
		goto L1
	} else {
		goto L50
	}
L50:
	;
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v134 = v128
	goto L51
L51:
	;
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 4, 4)))
	if v140 != 0 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	F__ZN11Json_writer9end_arrayEv(m, l2)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L1
	} else {
		goto L57
	}
L53:
	;
	F__ZN11Json_writer7add_strEPKc(m, l2, v140)
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L1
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
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v134 = v143
	goto L51
L57:
	;
	goto L48
L58:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160<<(uint(int32(2))%32))), 18623664, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v158, v163)
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L1
	} else {
		goto L59
	}
L59:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	if v166 != int32(18586424) {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v170 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8457467))
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		goto L1
	} else {
		goto L63
	}
L61:
	;
	goto L62
L62:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	if v203 == int32(0) {
		goto L74
	} else {
		goto L75
	}
L63:
	;
	F__ZN11Json_writer11start_arrayEv(m, v170)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L1
	} else {
		goto L64
	}
L64:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4)))
	v180 = v174
	goto L65
L65:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4)))
	if v186 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	F__ZN11Json_writer9end_arrayEv(m, l2)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L1
	} else {
		goto L71
	}
L67:
	;
	F__ZN11Json_writer7add_strEPKc(m, l2, v186)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L1
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	goto L66
L70:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v180 = v189
	goto L65
L71:
	;
	goto L62
L72:
	;
	v381 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	if v381 == int32(0) {
		goto L141
	} else {
		goto L142
	}
L73:
	;
	v351 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 1))))
	if v351 == int32(1) {
		goto L126
	} else {
		goto L127
	}
L74:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	if v290 == int32(0) {
		goto L72
	} else {
		goto L103
	}
L75:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 0, 4)))
	if base.Ui32(int32(7)) < base.Ui32(v206) {
		goto L74
	} else {
		goto L76
	}
L76:
	;
	if int32(1)<<(uint(v206)%32)&int32(137) == int32(0) {
		goto L74
	} else {
		goto L77
	}
L77:
	;
	v215 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 104, 4))) = v215
	v217 = int32(18521900)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = v217
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 2))) = uint16(v215)
	v221 = int64(274877906944)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 8))) = v221
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4))) = v14 + int32(110)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v215
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v14 + int32(22)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v217
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 2))) = uint16(v215)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = v221
	goto L78
L78:
	;
	F__ZN20Explain_quick_select21print_extra_recursiveEP6String(m, v203, v14+int32(88))
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L80
	} else {
		goto L81
	}
L80:
	;
	v256 = int32(m.ExcTag)
	v257 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 1))))
	if v260 == int32(1) {
		goto L87
	} else {
		goto L88
	}
L81:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	F__ZN20Explain_quick_select13print_key_lenEP6String(m, v241, v14)
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L80
	} else {
		goto L82
	}
L82:
	;
	v245 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8416957))
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L80
	} else {
		goto L83
	}
L83:
	;
	F__ZN11Json_writer7add_strERK6String(m, v245, v14+int32(88))
	mBase = m.M
	v250 = m.ExcPending
	if v250 != 0 {
		goto L80
	} else {
		goto L84
	}
L84:
	;
	v252 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8589835))
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L80
	} else {
		goto L85
	}
L85:
	;
	F__ZN11Json_writer7add_strERK6String(m, v252, v14)
	mBase = m.M
	v255 = m.ExcPending
	if v255 != 0 {
		goto L80
	} else {
		goto L86
	}
L86:
	;
	goto L73
L87:
	;
	v263 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 1))) = uint8(v263)
	goto L90
L88:
	;
	goto L89
L89:
	;
	v274 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 1))))
	if v274 == int32(1) {
		goto L95
	} else {
		goto L96
	}
L90:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	F_my_free(m, v265)
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	goto L89
L92:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L1
	} else {
		goto L94
	}
L93:
	;
	goto L91
L94:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L95:
	;
	v277 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 1))) = uint8(v277)
	goto L98
L96:
	;
	goto L97
L97:
	;
	{
		m.ExcTag = uint32(v256)
		m.ExcVals[0] = uint64(v257)
		m.ExcPending = 1
	}
	goto L1
L98:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4)))
	F_my_free(m, v279)
	mBase = m.M
	v281 = m.ExcPending
	if v281 != 0 {
		goto L100
	} else {
		goto L101
	}
L99:
	;
	goto L97
L100:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L1
	} else {
		goto L102
	}
L101:
	;
	goto L99
L102:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L103:
	;
	v294 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8416957))
	mBase = m.M
	v295 = m.ExcPending
	if v295 != 0 {
		goto L1
	} else {
		goto L104
	}
L104:
	;
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v294, v296)
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L1
	} else {
		goto L105
	}
L105:
	;
	v300 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8589835))
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L1
	} else {
		goto L106
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 88, 4))) = int32(18521900)
	v304, v304__h = 0x0, 0x0
	v305 = int32(92)
	base.Simd_p_v128_store(m, v14, v305, v304, v304__h)
	v307 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 2))) = uint16(v307)
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
	v312 = F__ZN13Binary_string10real_allocEm(m, v14+v305, v311)
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L1
	} else {
		goto L107
	}
L107:
	;
	goto L108
L108:
	;
	F__ZN11Json_writer7add_strERK6String(m, v300, v14+int32(88))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 1))))
	if v337 != int32(1) {
		goto L72
	} else {
		goto L120
	}
L110:
	;
	v318 = int32(m.ExcTag)
	v319 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v322 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 1))))
	if v322 == int32(1) {
		goto L112
	} else {
		goto L113
	}
L111:
	;
	goto L109
L112:
	;
	v325 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 1))) = uint8(v325)
	goto L115
L113:
	;
	goto L114
L114:
	;
	{
		m.ExcTag = uint32(v318)
		m.ExcVals[0] = uint64(v319)
		m.ExcPending = 1
	}
	goto L1
L115:
	;
	v327 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4)))
	F_my_free(m, v327)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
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
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v335 = m.ExcPending
	if v335 != 0 {
		goto L1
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
	v340 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 1))) = uint8(v340)
	goto L121
L121:
	;
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4)))
	F_my_free(m, v342)
	mBase = m.M
	v344 = m.ExcPending
	if v344 != 0 {
		goto L123
	} else {
		goto L124
	}
L123:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v350 = m.ExcPending
	if v350 != 0 {
		goto L1
	} else {
		goto L125
	}
L124:
	;
	goto L72
L125:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L126:
	;
	v354 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 1))) = uint8(v354)
	goto L129
L127:
	;
	goto L128
L128:
	;
	v365 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 1))))
	if v365 != int32(1) {
		goto L72
	} else {
		goto L134
	}
L129:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
	F_my_free(m, v356)
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L131
	} else {
		goto L132
	}
L130:
	;
	goto L128
L131:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L1
	} else {
		goto L133
	}
L132:
	;
	goto L130
L133:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L134:
	;
	v368 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 108, 1))) = uint8(v368)
	goto L135
L135:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 92, 4)))
	F_my_free(m, v370)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L137
	} else {
		goto L138
	}
L136:
	;
	goto L72
L137:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v378 = m.ExcPending
	if v378 != 0 {
		goto L1
	} else {
		goto L139
	}
L138:
	;
	goto L136
L139:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L140:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	if v400 != int32(18586424) {
		goto L145
	} else {
		goto L146
	}
L141:
	;
	v399 = l0 + int32(240)
	goto L140
L142:
	;
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 4)))
	if base.Ui32(int32(7)) < base.Ui32(v384) {
		goto L141
	} else {
		goto L143
	}
L143:
	;
	if int32(1)<<(uint(v384)%32)&int32(137) == int32(0) {
		goto L141
	} else {
		goto L144
	}
L144:
	;
	v399 = v381 + int32(20)
	goto L140
L145:
	;
	v404 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8461564))
	mBase = m.M
	v405 = m.ExcPending
	if v405 != 0 {
		goto L1
	} else {
		goto L148
	}
L146:
	;
	v432 = v381
	goto L147
L147:
	;
	if v432 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L148:
	;
	F__ZN11Json_writer11start_arrayEv(m, v404)
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L1
	} else {
		goto L149
	}
L149:
	;
	v408 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v399)), 0, 4)))
	v414 = v408
	goto L150
L150:
	;
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 4, 4)))
	if v420 != 0 {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	F__ZN11Json_writer9end_arrayEv(m, l2)
	mBase = m.M
	v425 = m.ExcPending
	if v425 != 0 {
		goto L1
	} else {
		goto L156
	}
L152:
	;
	F__ZN11Json_writer7add_strEPKc(m, l2, v420)
	mBase = m.M
	v422 = m.ExcPending
	if v422 != 0 {
		goto L1
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	goto L151
L155:
	;
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 4)))
	v414 = v423
	goto L150
L156:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	v432 = v426
	goto L147
L157:
	;
	v461 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8458825))
	mBase = m.M
	v462 = m.ExcPending
	if v462 != 0 {
		goto L1
	} else {
		goto L167
	}
L158:
	;
	v440 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 0, 4)))
	if int32(1)<<(uint(v440)%32)&int32(137) != 0 {
		goto L159
	} else {
		goto L160
	}
L159:
	;
	v448 = base.B2i32(base.Ui32(v440) <= base.Ui32(int32(7)))
	goto L161
L160:
	;
	v448 = int32(0)
	goto L161
L161:
	;
	if v448 != 0 {
		goto L157
	} else {
		goto L162
	}
L162:
	;
	v450 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8651845))
	mBase = m.M
	v451 = m.ExcPending
	if v451 != 0 {
		goto L1
	} else {
		goto L163
	}
L163:
	;
	F__ZN11Json_writer12start_objectEv(m, v450)
	mBase = m.M
	v453 = m.ExcPending
	if v453 != 0 {
		goto L1
	} else {
		goto L164
	}
L164:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	F__ZN20Explain_quick_select10print_jsonEP11Json_writer(m, v454, l2)
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L1
	} else {
		goto L165
	}
L165:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L1
	} else {
		goto L166
	}
L166:
	;
	goto L157
L167:
	;
	v463 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 8)))
	F__ZN11Json_writer7add_ullEy(m, v461, v463)
	mBase = m.M
	v465 = m.ExcPending
	if v465 != 0 {
		goto L1
	} else {
		goto L168
	}
L168:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	if v466 != 0 {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v468 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8630830))
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L1
	} else {
		goto L172
	}
L170:
	;
	goto L171
L171:
	;
	if l3 == int32(0) {
		v586 = float64(0)
		goto L174
	} else {
		goto L175
	}
L172:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 256, 4)))
	F__ZN11Json_writer7add_strEPKc(m, v468, v470)
	mBase = m.M
	v472 = m.ExcPending
	if v472 != 0 {
		goto L1
	} else {
		goto L173
	}
L173:
	;
	goto L171
L174:
	;
	v587 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 4)))
	F__ZL18trace_engine_statsP7handlerP11Json_writer(m, v587, l2)
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L1
	} else {
		goto L209
	}
L175:
	;
	if v93 != 0 {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	v550 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8680707))
	mBase = m.M
	v551 = m.ExcPending
	if v551 != 0 {
		goto L1
	} else {
		goto L202
	}
L177:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	if v475 != 0 {
		goto L181
	} else {
		goto L182
	}
L178:
	;
	goto L179
L179:
	;
	v521 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8458267))
	mBase = m.M
	v522 = m.ExcPending
	if v522 != 0 {
		goto L1
	} else {
		goto L194
	}
L180:
	;
	v514 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8458267))
	mBase = m.M
	v515 = m.ExcPending
	if v515 != 0 {
		goto L1
	} else {
		goto L192
	}
L181:
	;
	v476 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 48, 8)))
	v477 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 0, 8)))
	if v477 == int64(0) {
		goto L184
	} else {
		goto L185
	}
L182:
	;
	goto L183
L183:
	;
	v493 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 8)))
	v494 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 8)))
	if v494 == int64(0) {
		goto L188
	} else {
		goto L189
	}
L184:
	;
	v485 = int64(0)
	goto L186
L185:
	;
	v485 = base.I64_trunc_sat_f64_u(base.F64_div(base.F64_convert_i64_u(v476), base.F64_convert_i64_u(v477)))
	goto L186
L186:
	;
	if v476 == int64(0) {
		v511 = v485
		v512 = float64(1)
		goto L180
	} else {
		goto L187
	}
L187:
	;
	v489 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475)), 56, 8)))
	v511 = v485
	v512 = base.F64_div(base.F64_convert_i64_u(v489), base.F64_convert_i64_u(v476))
	goto L180
L188:
	;
	v502 = int64(0)
	goto L190
L189:
	;
	v502 = base.I64_trunc_sat_f64_u(base.F64_div(base.F64_convert_i64_u(v493), base.F64_convert_i64_u(v494)))
	goto L190
L190:
	;
	if v493 == int64(0) {
		v511 = v502
		v512 = float64(1)
		goto L180
	} else {
		goto L191
	}
L191:
	;
	v506 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 8)))
	v511 = v502
	v512 = base.F64_div(base.F64_convert_i64_u(v506), base.F64_convert_i64_u(v493))
	goto L180
L192:
	;
	F__ZN11Json_writer7add_ullEy(m, v514, v511)
	mBase = m.M
	v517 = m.ExcPending
	if v517 != 0 {
		goto L1
	} else {
		goto L193
	}
L193:
	;
	v548 = base.F64_mul(v512, float64(100))
	goto L176
L194:
	;
	v523 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 400, 8)))
	if v523 != int64(0) {
		goto L196
	} else {
		goto L197
	}
L195:
	;
	v535 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8)))
	if v535 == int64(0) {
		v548 = float64(100)
		goto L176
	} else {
		goto L201
	}
L196:
	;
	v526 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 408, 8)))
	F__ZN11Json_writer10add_doubleEd(m, l2, base.F64_div(base.F64_convert_i64_u(v526), base.F64_convert_i64_u(v523)))
	mBase = m.M
	v531 = m.ExcPending
	if v531 != 0 {
		goto L1
	} else {
		goto L199
	}
L197:
	;
	goto L198
L198:
	;
	F__ZN11Json_writer8add_nullEv(m, l2)
	mBase = m.M
	v533 = m.ExcPending
	if v533 != 0 {
		goto L1
	} else {
		goto L200
	}
L199:
	;
	goto L195
L200:
	;
	goto L195
L201:
	;
	v538 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 416, 8)))
	v548 = base.F64_mul(base.F64_div(base.F64_convert_i64_u(v538), base.F64_convert_i64_u(v535)), float64(100))
	goto L176
L202:
	;
	F__ZN11Json_writer10add_doubleEd(m, v550, v548)
	mBase = m.M
	v553 = m.ExcPending
	if v553 != 0 {
		goto L1
	} else {
		goto L203
	}
L203:
	;
	v554 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 8)))
	if v554 == int64(0) {
		v586 = v548
		goto L174
	} else {
		goto L204
	}
L204:
	;
	v558 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8478226))
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L1
	} else {
		goto L205
	}
L205:
	;
	v560 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 464, 8)))
	v565 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27397392, 0, 8)))
	F__ZN11Json_writer10add_doubleEd(m, v558, base.F64_div(base.F64_mul(base.F64_convert_i64_u(v560), float64(1000)), base.F64_convert_i64_u(v565)))
	mBase = m.M
	v569 = m.ExcPending
	if v569 != 0 {
		goto L1
	} else {
		goto L206
	}
L206:
	;
	v571 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8478159))
	mBase = m.M
	v572 = m.ExcPending
	if v572 != 0 {
		goto L1
	} else {
		goto L207
	}
L207:
	;
	v573 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 488, 8)))
	v578 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27397392, 0, 8)))
	F__ZN11Json_writer10add_doubleEd(m, v571, base.F64_div(base.F64_mul(base.F64_convert_i64_u(v573), float64(1000)), base.F64_convert_i64_u(v578)))
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		goto L1
	} else {
		goto L208
	}
L208:
	;
	v586 = v548
	goto L174
L209:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
	if v590 != 0 {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v592 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8549281))
	mBase = m.M
	v593 = m.ExcPending
	if v593 != 0 {
		goto L1
	} else {
		goto L213
	}
L211:
	;
	goto L212
L212:
	;
	if l3 != 0 {
		goto L215
	} else {
		goto L216
	}
L213:
	;
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
	F__ZL10write_itemP11Json_writerP4Item(m, l2, v594)
	mBase = m.M
	v596 = m.ExcPending
	if v596 != 0 {
		goto L1
	} else {
		goto L214
	}
L214:
	;
	goto L212
L215:
	;
	v598 = F__ZN11Json_writer10add_memberEPKc(m, l2, int32(8680681))
	mBase = m.M
	v599 = m.ExcPending
	if v599 != 0 {
		goto L1
	} else {
		goto L218
	}
L216:
	;
	goto L217
L217:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 392, 4)))
	if v602 != 0 {
		goto L220
	} else {
		goto L221
	}
L218:
	;
	F__ZN11Json_writer10add_doubleEd(m, v598, v586)
	mBase = m.M
	v601 = m.ExcPending
	if v601 != 0 {
		goto L1
	} else {
		goto L219
	}
L219:
	;
	goto L217
L220:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v604 = m.ExcPending
	if v604 != 0 {
		goto L1
	} else {
		goto L223
	}
L221:
	;
	goto L222
L222:
	;
	v605 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 1))))
	if v605 == int32(1) {
		goto L224
	} else {
		goto L225
	}
L223:
	;
	goto L222
L224:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v609 = m.ExcPending
	if v609 != 0 {
		goto L1
	} else {
		goto L227
	}
L225:
	;
	goto L226
L226:
	;
	F__ZN11Json_writer10end_objectEv(m, l2)
	mBase = m.M
	v611 = m.ExcPending
	if v611 != 0 {
		goto L1
	} else {
		goto L228
	}
L227:
	;
	goto L226
L228:
	;
	F__ZN12Explain_node31print_explain_json_for_childrenEP13Explain_queryP11Json_writerb(m, l0, l1, l2, l3)
	mBase = m.M
	v613 = m.ExcPending
	if v613 != 0 {
		goto L1
	} else {
		goto L229
	}
L229:
	;
	goto L11
L230:
	;
	m.G0 = v14 + int32(176)
	return
}
