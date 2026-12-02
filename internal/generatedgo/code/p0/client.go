package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ClientSessionToSession(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	v2 = int32(0)
	v6 = m.G0
	v8 = v6 + int32(-64)
	m.G0 = v8
	if l0 == v2 {
		v103 = v2
	} else {
		if base.Ui32(l0) < base.Ui32(int32(18978080)) {
			v103 = l0
		} else {
			if base.Ui32(int32(18995680)) <= base.Ui32(l0) {
				v103 = l0
			} else {
				v19 = F___pthread_mutex_lock(m, int32(18978048))
				mBase = m.M
				if v19 != 0 {
					v103 = v2
				} else {
					v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
					if base.Ui32(int32(10)) < base.Ui32(v21) {
						v94 = v2
					} else {
						v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
						if base.Ui32(int32(2)) < base.Ui32(v24) {
							v94 = v2
						} else {
							v27 = base.AtomicFence(m)
							v31 = F___pthread_mutex_lock(m, int32(18970800))
							mBase = m.M
							if v31 != 0 {
								v94 = v2
							} else {
								v33 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 2))))
								v34 = base.AtomicFence(m)
								v41 = v21*int32(656) + int32(18970832) + v33*int32(216)
								v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 108, 1))))
								if v42 == int32(0) {
									v86 = v2
								} else {
									v50 = int32(0)
									v52 = m.G0
									v54 = v52 - int32(96)
									m.G0 = v54
									v58 = F_wc_InitMd5_ex(m, v54, v50, int32(-2))
									mBase = m.M
									if v58 == v50 {
										v61 = F_wc_Md5Update(m, v54, v41+int32(76), int32(32))
										mBase = m.M
										if v61 == int32(0) {
											v64 = F_wc_Md5Final(m, v54, v8)
											mBase = m.M
											v65 = v64
										} else {
											v65 = v61
										}
										v66 = v65
									} else {
										v66 = v58
									}
									m.G0 = v54 + int32(96)
									if v66 != 0 {
										v86 = v2
									} else {
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
										v78 = int32(8)
										if v71 == int32(base.Ui32((v72^base.I32_rotr(v72, int32(16)))&int32(-16711936))>>(uint(v78)%32))^base.I32_rotr(v72, v78) {
											v84 = v41 + int32(8)
										} else {
											v84 = int32(0)
										}
										v86 = v84
									}
								}
								v91 = F___pthread_mutex_unlock(m, int32(18970800))
								mBase = m.M
								v94 = v86
							}
						}
					}
					v100 = F___pthread_mutex_unlock(m, int32(18978048))
					mBase = m.M
					v103 = v94
				}
			}
		}
	}
	m.G0 = v8 - int32(-64)
	return v103
}
func F_SendClientKeyExchange(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v47, v47__h uint64
	_, _ = v47, v47__h
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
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
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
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
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v202 int32
	_ = v202
	var v207 int32
	_ = v207
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v220 int32
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v263 int32
	_ = v263
	var v264 int32
	_ = v264
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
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
	var v281 int32
	_ = v281
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v289 int32
	_ = v289
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v343 int32
	_ = v343
	var v344 int32
	_ = v344
	var v346 int32
	_ = v346
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v370 int32
	_ = v370
	var v379 int32
	_ = v379
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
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
	var v433 int32
	_ = v433
	var v434 int32
	_ = v434
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v452 int32
	_ = v452
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v461 int32
	_ = v461
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v471 int32
	_ = v471
	var v481 int32
	_ = v481
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v496 int32
	_ = v496
	var v498 int32
	_ = v498
	var v503 int32
	_ = v503
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v519 int32
	_ = v519
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v532 int32
	_ = v532
	var v534 int32
	_ = v534
	var v537 int32
	_ = v537
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v552 int32
	_ = v552
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v602 int32
	_ = v602
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v633 int32
	_ = v633
	var v636 int32
	_ = v636
	var v639 int32
	_ = v639
	var v645 int32
	_ = v645
	var v652 int32
	_ = v652
	var v655 int32
	_ = v655
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v664 int32
	_ = v664
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v672 int32
	_ = v672
	var v677 int32
	_ = v677
	var v678 int32
	_ = v678
	var v681 int32
	_ = v681
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v706 int32
	_ = v706
	var v712 int32
	_ = v712
	var v724 int32
	_ = v724
	var v725 int32
	_ = v725
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v747 int32
	_ = v747
	var v748 int32
	_ = v748
	var v750 int32
	_ = v750
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v773 int32
	_ = v773
	var v774 int32
	_ = v774
	var v777 int32
	_ = v777
	var v778 int32
	_ = v778
	var v785 int32
	_ = v785
	var v787 int32
	_ = v787
	var v788 int32
	_ = v788
	var v790 int32
	_ = v790
	var v797 int32
	_ = v797
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v802 int32
	_ = v802
	var v809 int32
	_ = v809
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v814 int32
	_ = v814
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v827 int32
	_ = v827
	var v829 int32
	_ = v829
	var v834 int32
	_ = v834
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v849 int32
	_ = v849
	var v854 int32
	_ = v854
	var v855 int32
	_ = v855
	var v857 int32
	_ = v857
	var v860 int32
	_ = v860
	var v866 int32
	_ = v866
	var v867 int32
	_ = v867
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 888, 4))) = int32(2)
	v11 = int32(13)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))) = uint8(v11)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 884, 4)))
	if v13 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.T0[v13].(func(*base.Module, int32, int32, int32))(m, l0, int32(4097), int32(1))
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v20 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	return int32(0)
L5:
	;
	goto L3
L6:
	;
	return v873
L7:
	;
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v774 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 4, 4)))
	if v774 == int32(0) {
		goto L252
	} else {
		goto L253
	}
L8:
	;
	v24 = F_wolfSSL_Malloc(m, int32(76))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L4
	} else {
		goto L11
	}
L9:
	;
	v35 = v20
	goto L10
L10:
	;
	v37 = v35 + int32(4)
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))))
	if v38 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4))) = v24
	if v24 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v766 = int32(-125)
	goto L7
L13:
	;
	goto L14
L14:
	;
	base.MemoryFill(m, v24, int32(0), int32(76))
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v35 = v33
	goto L10
L15:
	;
	v41 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v41)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 24, 4))) = v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 16, 8))) = int64(0)
	v47, v47__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v37, v41, v47, v47__h)
	v50 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v50)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = int32(719)
	goto L17
L16:
	;
	goto L17
L17:
	;
	v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))))
	switch v56 {
	case 0:
		goto L24
	case 1:
		goto L23
	case 2:
		goto L22
	case 3:
		goto L21
	case 4:
		goto L20
	case 5:
		goto L19
	default:
		v766 = int32(-301)
		goto L7
	}
L18:
	;
	if base.B2i32(v753 != int32(-108))&base.B2i32(v753 != int32(-327)) != 0 {
		v766 = v753
		goto L7
	} else {
		goto L250
	}
L19:
	;
	v652 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v652 == int32(0) {
		goto L222
	} else {
		goto L223
	}
L20:
	;
	v510 = int32(0)
	v511 = int32(2)
	v512 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 509, 1))))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v527 = base.B2i32(base.Ui32((v512-int32(5))&int32(255)) < base.Ui32(int32(3))) | base.B2i32(v519&int32(524288) == v510)&base.B2i32(v512 != v511)
	if v527 != 0 {
		goto L184
	} else {
		goto L185
	}
L21:
	;
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 509, 1))))
	switch v489 - int32(1) {
	case 0, 1:
		goto L179
	default:
		v766 = int32(-374)
		goto L7
	case 6:
		goto L180
	}
L22:
	;
	v409 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 509, 1))))
	switch v409 - int32(1) {
	case 0:
		goto L160
	case 1:
		goto L159
	default:
		v766 = int32(-374)
		goto L7
	case 6:
		goto L158
	}
L23:
	;
	v207 = int32(1024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4))) = v207
	v210 = F_wolfSSL_Malloc(m, v207)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L4
	} else {
		goto L102
	}
L24:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 509, 1))))
	switch v58 - int32(1) {
	case 0:
		goto L28
	case 1:
		goto L27
	default:
		v766 = int32(-374)
		goto L7
	case 6:
		goto L26
	}
L25:
	;
	v202 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v202)
	goto L23
L26:
	;
	v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 513, 1))))
	if v74 != 0 {
		goto L35
	} else {
		goto L36
	}
L27:
	;
	v66 = int32(-316)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
	if v67 == int32(0) {
		v766 = v66
		goto L7
	} else {
		goto L31
	}
L28:
	;
	v61 = int32(-316)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 920, 4)))
	if v62 == int32(0) {
		v766 = v61
		goto L7
	} else {
		goto L29
	}
L29:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 924, 1))))
	if v65 != 0 {
		goto L25
	} else {
		goto L30
	}
L30:
	;
	v766 = v61
	goto L7
L31:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4)))
	if v70 == int32(0) {
		v766 = v66
		goto L7
	} else {
		goto L32
	}
L32:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
	if v73 != 0 {
		goto L25
	} else {
		goto L33
	}
L33:
	;
	v766 = v66
	goto L7
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 4))) = int32(37)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v94 != 0 {
		goto L43
	} else {
		goto L44
	}
L35:
	;
	v75 = int32(-316)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1020, 4)))
	if v76 == int32(0) {
		v766 = v75
		goto L7
	} else {
		goto L38
	}
L36:
	;
	goto L37
L37:
	;
	v80 = int32(-316)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4)))
	if v81 == int32(0) {
		v766 = v80
		goto L7
	} else {
		goto L40
	}
L38:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1026, 1))))
	if v79 != 0 {
		goto L34
	} else {
		goto L39
	}
L39:
	;
	v766 = v75
	goto L7
L40:
	;
	v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1013, 1))))
	if v84 == int32(0) {
		v766 = v80
		goto L7
	} else {
		goto L41
	}
L41:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 16, 4)))
	if v87 == int32(0) {
		v766 = v80
		goto L7
	} else {
		goto L42
	}
L42:
	;
	goto L34
L43:
	;
	v766 = int32(-192)
	goto L7
L44:
	;
	goto L45
L45:
	;
	v97 = F_wolfSSL_Malloc(m, int32(8272))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L4
	} else {
		goto L46
	}
L46:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = v97
	if v97 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v766 = int32(-125)
	goto L7
L48:
	;
	goto L49
L49:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4484, 4)))
	if v97 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L50:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v125 != 0 {
		goto L57
	} else {
		goto L58
	}
L51:
	;
	v125 = int32(-173)
	goto L50
L52:
	;
	goto L53
L53:
	;
	v108 = int32(0)
	base.MemoryFill(m, v97, v108, int32(8272))
	v121 = F_sp_init_multi(m, v97+int32(6208), v97+int32(24), v97+int32(2084), v97+int32(4144), v108, v108)
	mBase = m.M
	if v121 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	v125 = int32(-125)
	goto L50
L55:
	;
	goto L56
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 20, 4))) = v103
	v125 = int32(0)
	goto L50
L57:
	;
	if v126 == int32(0) {
		v753 = v125
		goto L18
	} else {
		goto L60
	}
L58:
	;
	goto L59
L59:
	;
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1016, 4)))
	if v147 != 0 {
		goto L71
	} else {
		goto L72
	}
L60:
	;
	if v126 != 0 {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	if v142 != 0 {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	F_sp_clear(m, v126+int32(24))
	mBase = m.M
	F_sp_clear(m, v126+int32(2084))
	mBase = m.M
	F_sp_clear(m, v126+int32(4144))
	mBase = m.M
	F_sp_forcezero(m, v126+int32(6208))
	mBase = m.M
	goto L64
L63:
	;
	goto L64
L64:
	;
	goto L61
L65:
	;
	F_wolfSSL_Free(m, v142)
	mBase = m.M
	v144 = m.ExcPending
	if v144 != 0 {
		goto L4
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4))) = int32(0)
	v753 = v125
	goto L18
L68:
	;
	goto L67
L69:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v190 = F_wc_ecc_make_key_ex(m, v189, v187, v126, v188)
	mBase = m.M
	v191 = m.ExcPending
	if v191 != 0 {
		goto L4
	} else {
		goto L99
	}
L70:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 4, 4)))
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4)))
	v187 = v186
	v188 = v185
	goto L69
L71:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 16, 4)))
	if v148 != 0 {
		goto L70
	} else {
		goto L74
	}
L72:
	;
	goto L73
L73:
	;
	v150 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 2))))
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4)))
	if v151 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	goto L73
L75:
	;
	v187 = v150
	v188 = int32(0)
	goto L69
L76:
	;
	goto L77
L77:
	;
	if v151 <= int32(2131000839) {
		goto L83
	} else {
		goto L84
	}
L78:
	;
	v187 = v150
	v188 = v184
	goto L69
L79:
	;
	goto L94
L80:
	;
	v177 = int32(18535420)
	goto L79
L81:
	;
	v177 = int32(18535472)
	goto L79
L82:
	;
	v184 = int32(-174)
	goto L78
L83:
	;
	if v151 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	goto L85
L85:
	;
	switch v151 - int32(2131000840) {
	case 0:
		goto L81
	case 1:
		goto L80
	case 2:
		v177 = int32(18535264)
		goto L79
	default:
		goto L82
	}
L86:
	;
	v184 = int32(-173)
	goto L78
L87:
	;
	goto L88
L88:
	;
	if v151 != int32(1229554967) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	if v151 != int32(1246332183) {
		goto L82
	} else {
		goto L92
	}
L90:
	;
	goto L91
L91:
	;
	v177 = int32(18535368)
	goto L79
L92:
	;
	v177 = int32(18535316)
	goto L79
L94:
	;
	goto L95
L95:
	;
	goto L97
L97:
	;
	goto L98
L98:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 4, 4)))
	v184 = v182
	goto L78
L99:
	;
	if v190 != 0 {
		v753 = v190
		goto L18
	} else {
		goto L100
	}
L100:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 16, 4)))
	if v192 == int32(0) {
		goto L25
	} else {
		goto L101
	}
L101:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192)), 44, 4)))
	v196 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 926, 2))) = uint16(v196)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1004, 4))) = v195
	goto L25
L102:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4))) = v210
	v213 = int32(-125)
	if v210 == int32(0) {
		v766 = v213
		goto L7
	} else {
		goto L103
	}
L103:
	;
	v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 4, 4)))
	if v217 == int32(0) {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	v220 = int32(1024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 8, 4))) = v220
	v223 = F_wolfSSL_Malloc(m, v220)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L4
	} else {
		goto L107
	}
L105:
	;
	goto L106
L106:
	;
	v236 = v35 + int32(16)
	v238 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 509, 1))))
	switch v238 - int32(1) {
	case 0:
		goto L113
	case 1:
		goto L112
	default:
		v766 = int32(-374)
		goto L7
	case 6:
		goto L111
	}
L107:
	;
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 4, 4))) = v223
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4)))
	if v228 == int32(0) {
		v766 = v213
		goto L7
	} else {
		goto L108
	}
L108:
	;
	base.MemoryFill(m, v228, int32(0), int32(1024))
	goto L106
L109:
	;
	v403 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v403)
	goto L22
L110:
	;
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	v396 = F_wc_DhGenerateKeyPair(m, v276, v391, v392, l0+int32(324), v395, v236)
	mBase = m.M
	v397 = m.ExcPending
	if v397 != 0 {
		goto L4
	} else {
		goto L154
	}
L111:
	;
	v281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v281)), 8, 4))) = int32(1024)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(172))), 0, 4)))
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	v289 = v287 + int32(1)
	v297 = m.G0
	v299 = v297 - int32(272)
	m.G0 = v299
	if v289 != 0 {
		goto L125
	} else {
		goto L126
	}
L112:
	;
	v260 = int32(1024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4))) = v260
	v263 = F_wolfSSL_Malloc(m, v260)
	mBase = m.M
	v264 = m.ExcPending
	if v264 != 0 {
		goto L4
	} else {
		goto L116
	}
L113:
	;
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v243 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v242)), 4, 4)))
	v247 = F_wc_RNG_GenerateBlock(m, v241, v243+int32(2), int32(46))
	mBase = m.M
	v248 = m.ExcPending
	if v248 != 0 {
		goto L4
	} else {
		goto L114
	}
L114:
	;
	if v247 != 0 {
		v753 = v247
		goto L18
	} else {
		goto L115
	}
L115:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249)), 4, 4)))
	v251 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 496, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 1))) = uint8(v251)
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253)), 4, 4)))
	v255 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 497, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 1, 1))) = uint8(v255)
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 8, 4))) = int32(48)
	goto L109
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4))) = v263
	if v263 == int32(0) {
		v766 = int32(-125)
		goto L7
	} else {
		goto L117
	}
L117:
	;
	v271 = l0 + int32(380)
	v272 = F_AllocKey(m, l0, int32(15), v271)
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L4
	} else {
		goto L118
	}
L118:
	;
	if v272 != 0 {
		v753 = v272
		goto L18
	} else {
		goto L119
	}
L119:
	;
	v274 = F_DhSetKey(m, l0)
	mBase = m.M
	v275 = m.ExcPending
	if v275 != 0 {
		goto L4
	} else {
		goto L120
	}
L120:
	;
	if v274 != 0 {
		v753 = v274
		goto L18
	} else {
		goto L121
	}
L121:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 4)))
	if v276 != 0 {
		goto L110
	} else {
		goto L122
	}
L122:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 8, 4))) = int32(1024)
	v766 = int32(-173)
	goto L7
L123:
	;
	if v379 == int32(0) {
		goto L109
	} else {
		goto L153
	}
L124:
	;
	m.G0 = v299 + int32(272)
	goto L123
L125:
	;
	v315 = int32(-170)
	if v289 == int32(0) {
		v379 = v315
		goto L124
	} else {
		goto L132
	}
L126:
	;
	if v286 == int32(0) {
		goto L125
	} else {
		goto L127
	}
L127:
	;
	if v236 == int32(0) {
		goto L125
	} else {
		goto L128
	}
L128:
	;
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 16, 4)))
	if v305 != 0 {
		goto L129
	} else {
		goto L130
	}
L129:
	;
	v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 0, 4)))
	v307 = int32(1)
	v312 = v306<<(uint(v307)%32) | v307
	goto L131
L130:
	;
	v312 = int32(133)
	goto L131
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = v312
	v379 = int32(-202)
	goto L124
L132:
	;
	if v286 == int32(0) {
		v379 = v315
		goto L124
	} else {
		goto L133
	}
L133:
	;
	if v236 == int32(0) {
		v379 = v315
		goto L124
	} else {
		goto L134
	}
L134:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 0, 4)))
	switch v323 {
	case 0:
		goto L136
	default:
		goto L137
	case 3:
		v379 = int32(-246)
		goto L124
	}
L135:
	;
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 4)))
	v333 = int32(1)
	v334 = v332 << (uint(v333) % 32)
	v336 = v334 | v333
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4)))
	if base.Ui32(v337) <= base.Ui32(v334) {
		goto L140
	} else {
		goto L141
	}
L136:
	;
	v379 = int32(-170)
	goto L124
L137:
	;
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 4, 4)))
	if base.Ui32(v324-int32(5)) < base.Ui32(int32(-6)) {
		goto L136
	} else {
		goto L138
	}
L138:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 16, 4)))
	if v329 != 0 {
		goto L135
	} else {
		goto L139
	}
L139:
	;
	goto L136
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = v336
	v379 = int32(-132)
	goto L124
L141:
	;
	goto L142
L142:
	;
	v342 = v286 + int32(24)
	v343 = F_sp_unsigned_bin_size(m, v342)
	mBase = m.M
	v344 = int32(-132)
	v346 = v286 + int32(2084)
	v347 = F_sp_unsigned_bin_size(m, v346)
	mBase = m.M
	if base.Ui32(v332) < base.Ui32(v343) {
		v379 = v344
		goto L124
	} else {
		goto L143
	}
L143:
	;
	if base.Ui32(v332) < base.Ui32(v347) {
		v379 = v344
		goto L124
	} else {
		goto L144
	}
L144:
	;
	v350 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 1))) = uint8(v350)
	base.MemoryFill(m, v299, int32(0), int32(257))
	v357 = F_sp_to_unsigned_bin(m, v342, v299+(v332-v343))
	mBase = m.M
	if v357 != 0 {
		v379 = v357
		goto L124
	} else {
		goto L145
	}
L145:
	;
	v359 = v287 + int32(2)
	v360 = int32(0)
	v361 = base.B2i32(v332 == v360)
	if v361 == v360 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	base.MemoryCopy(m, v359, v299, v332)
	goto L148
L147:
	;
	goto L148
L148:
	;
	base.MemoryFill(m, v299, int32(0), int32(257))
	v370 = F_sp_to_unsigned_bin(m, v346, v299+(v332-v347))
	mBase = m.M
	if v370 != 0 {
		v379 = v370
		goto L124
	} else {
		goto L149
	}
L149:
	;
	if v361 == int32(0) {
		goto L150
	} else {
		goto L151
	}
L150:
	;
	base.MemoryCopy(m, v359+v332, v299, v332)
	goto L152
L151:
	;
	goto L152
L152:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 0, 4))) = v336
	v379 = int32(0)
	goto L124
L153:
	;
	v766 = int32(-354)
	goto L7
L154:
	;
	v398 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398)), 8, 4))) = int32(1024)
	if v396 != 0 {
		v753 = v396
		goto L18
	} else {
		goto L155
	}
L155:
	;
	goto L109
L156:
	;
	v481 = int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v481)
	goto L21
L157:
	;
	if v471 != 0 {
		v753 = v471
		goto L18
	} else {
		goto L178
	}
L158:
	;
	v439 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 513, 1))))
	if v439 != 0 {
		goto L164
	} else {
		goto L165
	}
L159:
	;
	v424 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
	v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 4)))
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
	v428 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v430 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v429)), 4, 4)))
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 348, 4)))
	v434 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v435 = F_DhAgree(m, l0, v424, v425, v426, v427, v428, v430, v429+int32(8), v433, v434)
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		goto L4
	} else {
		goto L163
	}
L160:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v413 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v412)), 4, 4)))
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 920, 4)))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v419 = F_wc_RsaPublicEncrypt(m, v413, int32(48), v415, v416, v417, v418)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L4
	} else {
		goto L161
	}
L161:
	;
	if v419 <= int32(0) {
		v471 = v419
		goto L157
	} else {
		goto L162
	}
L162:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4))) = v419
	goto L156
L163:
	;
	v471 = v435
	goto L157
L164:
	;
	v440 = int32(1020)
	goto L166
L165:
	;
	v440 = int32(1016)
	goto L166
L166:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v440)), 0, 4)))
	v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v444 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 4, 4)))
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v445 == int32(0) {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	if v452 == int32(0) {
		goto L171
	} else {
		goto L172
	}
L168:
	;
	v452 = int32(-173)
	goto L167
L169:
	;
	goto L170
L170:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v445)), 8268, 4))) = v446
	v452 = int32(0)
	goto L167
L171:
	;
	v457 = F_wc_ecc_shared_secret(m, v445, v442, v444, v443+int32(8))
	mBase = m.M
	v458 = m.ExcPending
	if v458 != 0 {
		goto L4
	} else {
		goto L174
	}
L172:
	;
	v459 = v452
	goto L173
L173:
	;
	v460 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 513, 1))))
	if v460 != 0 {
		v471 = v459
		goto L157
	} else {
		goto L175
	}
L174:
	;
	v459 = v457
	goto L173
L175:
	;
	v461 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 810, 1))))
	if v461&int32(4) != 0 {
		v471 = v459
		goto L157
	} else {
		goto L176
	}
L176:
	;
	F_FreeKey(m, l0, int32(37), l0+int32(1016))
	mBase = m.M
	v468 = m.ExcPending
	if v468 != 0 {
		goto L4
	} else {
		goto L177
	}
L177:
	;
	v469 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1013, 1))) = uint8(v469)
	v471 = v459
	goto L157
L178:
	;
	goto L156
L179:
	;
	v503 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v503)
	goto L20
L180:
	;
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	if v492 == int32(0) {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v766 = int32(-192)
	goto L7
L182:
	;
	goto L183
L183:
	;
	v496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 1))) = uint8(v496)
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4))) = v498 + int32(1)
	goto L179
L184:
	;
	v528 = v510
	goto L186
L185:
	;
	v528 = v511
	goto L186
L186:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
	v530 = v528 + v529
	v532 = v530 + int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))) = v532
	v534 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v534 == int32(0) {
		v543 = v532
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v544 = F_CheckAvailableSize(m, l0, v543)
	mBase = m.M
	v545 = m.ExcPending
	if v545 != 0 {
		goto L4
	} else {
		goto L190
	}
L188:
	;
	v537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
	if v537 == int32(0) {
		v543 = v532
		goto L187
	} else {
		goto L189
	}
L189:
	;
	v541 = v530 + int32(111)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))) = v541
	v543 = v541
	goto L187
L190:
	;
	if v544 != 0 {
		v753 = v544
		goto L18
	} else {
		goto L191
	}
L191:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4)))
	v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	v550 = v546 + (v547 + v548)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = v550
	v552 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
	v553 = v552 + v528
	if v547 == int32(0) {
		goto L192
	} else {
		goto L193
	}
L192:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 8, 1))) = uint8(v553)
	v585 = int32(16)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 5, 1))) = uint8(v585)
	v588 = int32(base.Ui32(v553) >> (uint(int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 7, 1))) = uint8(v588)
	v591 = int32(base.Ui32(v553) >> (uint(v585) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 6, 1))) = uint8(v591)
	if v527 == int32(0) {
		goto L201
	} else {
		goto L202
	}
L193:
	;
	v556 = int32(22)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 1))) = uint8(v556)
	v558 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 1, 1))) = uint8(v558)
	v560 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(int32(4)) <= base.Ui32(v560) {
		goto L194
	} else {
		goto L195
	}
L194:
	;
	v564 = int32(3)
	goto L196
L195:
	;
	v564 = v560
	goto L196
L196:
	;
	if v558 != int32(3) {
		goto L197
	} else {
		goto L198
	}
L197:
	;
	v567 = v560
	goto L199
L198:
	;
	v567 = v564
	goto L199
L199:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 2, 1))) = uint8(v567)
	v569 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v569&int32(64) != 0 {
		goto L192
	} else {
		goto L200
	}
L200:
	;
	v573 = v553 + int32(4)
	v574 = int32(8)
	v580 = v573<<(uint(v574)%32) | int32(base.Ui32(v573&int32(65280))>>(uint(v574)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 3, 2))) = uint16(v580)
	goto L192
L201:
	;
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v597 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 2))))
	v598 = int32(8)
	v602 = v597<<(uint(v598)%32) | int32(base.Ui32(v597)>>(uint(v598)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 9, 2))) = uint16(v602)
	v605 = int32(11)
	goto L203
L202:
	;
	v605 = int32(9)
	goto L203
L203:
	;
	v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
	if v606 != 0 {
		goto L204
	} else {
		goto L205
	}
L204:
	;
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
	base.MemoryCopy(m, v607+v605, v609, v606)
	goto L206
L205:
	;
	goto L206
L206:
	;
	v611 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v611 == int32(0) {
		goto L207
	} else {
		goto L208
	}
L207:
	;
	v645 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 832, 1))) = uint8(v645)
	goto L19
L208:
	;
	v614 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
	if v614 == int32(0) {
		goto L207
	} else {
		goto L209
	}
L209:
	;
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4)))
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	v623 = v621 & int32(4194304)
	if v623 != 0 {
		goto L210
	} else {
		goto L211
	}
L210:
	;
	v624 = int32(-13)
	goto L212
L211:
	;
	v624 = int32(-5)
	goto L212
L212:
	;
	v625 = v617 + v605 + v624
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4))) = v625
	v627 = F_wolfSSL_Malloc(m, v625)
	mBase = m.M
	v628 = m.ExcPending
	if v628 != 0 {
		goto L4
	} else {
		goto L213
	}
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v627
	if v627 == int32(0) {
		goto L214
	} else {
		goto L215
	}
L214:
	;
	v766 = int32(-125)
	goto L7
L215:
	;
	goto L216
L216:
	;
	v633 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
	if v633 == int32(0) {
		goto L207
	} else {
		goto L217
	}
L217:
	;
	v636 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	if v623 != 0 {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v639 = int32(13)
	goto L220
L219:
	;
	v639 = int32(5)
	goto L220
L220:
	;
	base.MemoryCopy(m, v627, v636+v639, v633)
	goto L207
L221:
	;
	v693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1049, 1))))
	if v693 == int32(0) {
		goto L235
	} else {
		goto L236
	}
L222:
	;
	v677 = int32(-173)
	v678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v678 == int32(0) {
		v766 = v677
		goto L7
	} else {
		goto L231
	}
L223:
	;
	v655 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 213, 1))))
	if v655 == int32(0) {
		goto L222
	} else {
		goto L224
	}
L224:
	;
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 4)))
	v664 = int32(0)
	v667 = F_BuildMessage(m, l0, v658, v659, v660, v661, int32(22), int32(1), v664, v664, v664)
	mBase = m.M
	v668 = m.ExcPending
	if v668 != 0 {
		goto L4
	} else {
		goto L225
	}
L225:
	;
	v669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4)))
	if v669 != 0 {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	F_wolfSSL_Free(m, v669)
	mBase = m.M
	v671 = m.ExcPending
	if v671 != 0 {
		goto L4
	} else {
		goto L229
	}
L227:
	;
	goto L228
L228:
	;
	v672 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 12, 4))) = v672
	if v667 < v672 {
		v753 = v667
		goto L18
	} else {
		goto L230
	}
L229:
	;
	goto L228
L230:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))) = v667
	goto L221
L231:
	;
	v681 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	if v681 == int32(0) {
		v766 = v677
		goto L7
	} else {
		goto L232
	}
L232:
	;
	v684 = int32(5)
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
	v689 = F_HashRaw(m, l0, v678+v684, v686-v684)
	mBase = m.M
	v690 = m.ExcPending
	if v690 != 0 {
		goto L4
	} else {
		goto L233
	}
L233:
	;
	if v689 != 0 {
		v753 = v689
		goto L18
	} else {
		goto L234
	}
L234:
	;
	goto L221
L235:
	;
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = v731 + v732
	v736 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
	if v736&int32(4) != 0 {
		v745 = int32(0)
		goto L241
	} else {
		goto L242
	}
L236:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4)))
	if v696 <= int32(0) {
		goto L235
	} else {
		goto L237
	}
L237:
	;
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
	if v699 == int32(0) {
		goto L235
	} else {
		goto L238
	}
L238:
	;
	v702 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 796, 1))))
	if v702 == int32(1) {
		goto L235
	} else {
		goto L239
	}
L239:
	;
	v706 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	v712 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4)))
	v725 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1044, 4)))
	m.T0[v699].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, int32(1), (v706<<(uint(int32(4))%32)|v706)&int32(3855)+v712<<(uint(int32(8))%32)&int32(3840)|v712<<(uint(int32(12))%32)&int32(983040), int32(22), v724, v696, l0, v725)
	mBase = m.M
	v727 = m.ExcPending
	if v727 != 0 {
		goto L4
	} else {
		goto L240
	}
L240:
	;
	goto L235
L241:
	;
	v746 = F_MakeMasterSecret(m, l0)
	mBase = m.M
	v747 = m.ExcPending
	if v747 != 0 {
		goto L4
	} else {
		goto L246
	}
L242:
	;
	v739 = F_SendBuffered(m, l0)
	mBase = m.M
	v740 = m.ExcPending
	if v740 != 0 {
		goto L4
	} else {
		goto L243
	}
L243:
	;
	if v739 == int32(0) {
		v745 = v739
		goto L241
	} else {
		goto L244
	}
L244:
	;
	if v739 != int32(-327) {
		v753 = v739
		goto L18
	} else {
		goto L245
	}
L245:
	;
	v745 = v739
	goto L241
L246:
	;
	v748 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))) = uint8(v748)
	v750 = int32(13)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 826, 1))) = uint8(v750)
	if v746 != 0 {
		goto L247
	} else {
		goto L248
	}
L247:
	;
	v752 = v746
	goto L249
L248:
	;
	v752 = v745
	goto L249
L249:
	;
	v753 = v752
	goto L18
L250:
	;
	v765 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 812, 1))))
	if v765 != 0 {
		v873 = v753
		goto L6
	} else {
		goto L251
	}
L251:
	;
	v766 = v753
	goto L7
L252:
	;
	v854 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v855 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v854)), 8, 4))) = v855
	v857 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	if v857 == v855 {
		goto L278
	} else {
		goto L279
	}
L253:
	;
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v773)), 8, 4)))
	v778 = base.AtomicFence(m)
	if v774&int32(3) == int32(0) {
		v827 = v777
		v829 = v774
		goto L254
	} else {
		goto L255
	}
L254:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v827) {
		goto L269
	} else {
		goto L270
	}
L255:
	;
	if v777 == int32(0) {
		goto L252
	} else {
		goto L256
	}
L256:
	;
	v785 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 0, 1))) = uint8(v785)
	v787 = int32(1)
	v788 = v777 - v787
	v790 = v774 + v787
	if v790&int32(3) == v785 {
		goto L257
	} else {
		goto L258
	}
L257:
	;
	v827 = v788
	v829 = v790
	goto L254
L258:
	;
	goto L259
L259:
	;
	if v788 == int32(0) {
		goto L252
	} else {
		goto L260
	}
L260:
	;
	v797 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 1, 1))) = uint8(v797)
	v799 = int32(2)
	v800 = v777 - v799
	v802 = v774 + v799
	if v802&int32(3) == v797 {
		goto L261
	} else {
		goto L262
	}
L261:
	;
	v827 = v800
	v829 = v802
	goto L254
L262:
	;
	goto L263
L263:
	;
	if v800 == int32(0) {
		goto L252
	} else {
		goto L264
	}
L264:
	;
	v809 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 2, 1))) = uint8(v809)
	v811 = int32(3)
	v812 = v777 - v811
	v814 = v774 + v811
	if v814&v811 == v809 {
		goto L265
	} else {
		goto L266
	}
L265:
	;
	v827 = v812
	v829 = v814
	goto L254
L266:
	;
	goto L267
L267:
	;
	if v812 == int32(0) {
		goto L252
	} else {
		goto L268
	}
L268:
	;
	v821 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v774)), 3, 1))) = uint8(v821)
	v823 = int32(4)
	v827 = v777 - v823
	v829 = v774 + v823
	goto L254
L269:
	;
	v834 = v827 & int32(-4)
	if v834 != 0 {
		goto L272
	} else {
		goto L273
	}
L270:
	;
	v840 = v827
	v842 = v829
	goto L271
L271:
	;
	if v840 == int32(0) {
		goto L275
	} else {
		goto L276
	}
L272:
	;
	base.MemoryFill(m, v829, int32(0), v834)
	goto L274
L273:
	;
	goto L274
L274:
	;
	v840 = v827 & int32(3)
	v842 = v834 + v829
	goto L271
L275:
	;
	v849 = base.AtomicFence(m)
	goto L252
L276:
	;
	if v840 == int32(0) {
		goto L275
	} else {
		goto L277
	}
L277:
	;
	base.MemoryFill(m, v842, int32(0), v840)
	goto L275
L278:
	;
	F_FreeKeyExchange(m, l0)
	mBase = m.M
	v872 = m.ExcPending
	if v872 != 0 {
		goto L4
	} else {
		goto L282
	}
L279:
	;
	v860 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4)))
	if v860 == int32(0) {
		goto L278
	} else {
		goto L280
	}
L280:
	;
	m.T0[v860].(func(*base.Module, int32, int32))(m, l0, v857+int32(4))
	mBase = m.M
	v866 = m.ExcPending
	if v866 != 0 {
		goto L4
	} else {
		goto L281
	}
L281:
	;
	v867 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 0, 4))) = int32(0)
	goto L278
L282:
	;
	v873 = v766
	goto L6
}
func F_client_mpvio_info(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v6 = m.G0
	v8 = v6 - int32(32)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = int64(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 128, 4)))
	switch v14 - int32(1) {
	case 0, 4:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(1)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v19
	case 1:
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(2)
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v23
	default:
	case 3:
		v25 = int32(16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v25
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
		v32 = F_getsockname(m, v27, v8+v25, v8+int32(12))
		mBase = m.M
		if v32 != 0 {
		} else {
			v35 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 2))))
			if v35 == int32(3) {
				v38 = int32(2)
			} else {
				v38 = int32(1)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v38
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v40
		}
	}
	m.G0 = v8 + int32(32)
	return
}
func F_client_mpvio_read_packet(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v7 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v7
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = int32(0)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v11 + int32(1)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
		return v15
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
		if v18 == int32(0) {
			v22 = int32(0)
			v24 = F_client_mpvio_write_packet(m, l0, v22, v22)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if v24 != 0 {
					v59 = int32(-1)
					return v59
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 944, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4)))
					v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v17)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v31
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v34
						v36 = int32(-1)
						if v31 == v36 {
							v59 = v36
						} else {
							v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
							if v39 == int32(254) {
								v59 = v36
							} else {
								v42 = int32(0)
								if v31 == v42 {
									v52 = v42
								} else {
									if v39 != int32(1) {
										v52 = v31
									} else {
										v47 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v34 + v47
										v52 = v31 - v47
									}
								}
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v53 + int32(1)
								v59 = v52
							}
						}
						return v59
					}
				}
			}
		} else {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 944, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 24, 4)))
			v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v17)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v31
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v34
				v36 = int32(-1)
				if v31 == v36 {
					v59 = v36
				} else {
					v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
					if v39 == int32(254) {
						v59 = v36
					} else {
						v42 = int32(0)
						if v31 == v42 {
							v52 = v42
						} else {
							if v39 != int32(1) {
								v52 = v31
							} else {
								v47 = int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v34 + v47
								v52 = v31 - v47
							}
						}
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v53 + int32(1)
						v59 = v52
					}
				}
				return v59
			}
		}
	}
}
