package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z19buf_calc_page_crc32PKh(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int64
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int64
	_ = v31
	var v32 int32
	_ = v32
	var v34 int64
	_ = v34
	var v41 int64
	_ = v41
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int64
	_ = v52
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v64 int64
	_ = v64
	var v65 int64
	_ = v65
	var v69 int32
	_ = v69
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v74 int64
	_ = v74
	var v79 int64
	_ = v79
	var v86 int64
	_ = v86
	var v87 int64
	_ = v87
	var v92 int64
	_ = v92
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v105 int64
	_ = v105
	var v112 int64
	_ = v112
	var v113 int64
	_ = v113
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int64
	_ = v120
	var v123 int32
	_ = v123
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v197 int32
	_ = v197
	var v202 int32
	_ = v202
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v249 int32
	_ = v249
	var v250 int64
	_ = v250
	var v251 int32
	_ = v251
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v296 int32
	_ = v296
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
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
	var v324 int32
	_ = v324
	var v325 int64
	_ = v325
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v337 int64
	_ = v337
	var v338 int32
	_ = v338
	var v340 int64
	_ = v340
	var v347 int64
	_ = v347
	var v350 int64
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int64
	_ = v358
	var v364 int32
	_ = v364
	var v367 int64
	_ = v367
	var v370 int64
	_ = v370
	var v371 int64
	_ = v371
	var v375 int32
	_ = v375
	var v377 int64
	_ = v377
	var v378 int64
	_ = v378
	var v380 int64
	_ = v380
	var v385 int64
	_ = v385
	var v392 int64
	_ = v392
	var v393 int64
	_ = v393
	var v398 int64
	_ = v398
	var v405 int64
	_ = v405
	var v406 int64
	_ = v406
	var v411 int64
	_ = v411
	var v418 int64
	_ = v418
	var v419 int64
	_ = v419
	var v421 int32
	_ = v421
	var v426 int64
	_ = v426
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v444 int64
	_ = v444
	var v445 int32
	_ = v445
	var v449 int32
	_ = v449
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v458 int32
	_ = v458
	var v461 int64
	_ = v461
	var v462 int32
	_ = v462
	var v464 int64
	_ = v464
	var v471 int64
	_ = v471
	var v474 int64
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v478 int32
	_ = v478
	var v479 int32
	_ = v479
	var v482 int64
	_ = v482
	var v488 int32
	_ = v488
	var v491 int64
	_ = v491
	var v494 int64
	_ = v494
	var v495 int64
	_ = v495
	var v499 int32
	_ = v499
	var v501 int64
	_ = v501
	var v502 int64
	_ = v502
	var v504 int64
	_ = v504
	var v509 int64
	_ = v509
	var v516 int64
	_ = v516
	var v517 int64
	_ = v517
	var v522 int64
	_ = v522
	var v529 int64
	_ = v529
	var v530 int64
	_ = v530
	var v535 int64
	_ = v535
	var v542 int64
	_ = v542
	var v543 int64
	_ = v543
	var v545 int32
	_ = v545
	var v549 int32
	_ = v549
	var v550 int64
	_ = v550
	var v553 int32
	_ = v553
	var v558 int32
	_ = v558
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v566 int32
	_ = v566
	var v569 int32
	_ = v569
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v577 int32
	_ = v577
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v586 int32
	_ = v586
	var v590 int32
	_ = v590
	var v592 int32
	_ = v592
	var v596 int32
	_ = v596
	var v598 int32
	_ = v598
	var v603 int32
	_ = v603
	var v608 int32
	_ = v608
	var v614 int32
	_ = v614
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v627 int32
	_ = v627
	var v632 int32
	_ = v632
	var v638 int32
	_ = v638
	var v644 int32
	_ = v644
	var v646 int32
	_ = v646
	var v651 int32
	_ = v651
	var v656 int32
	_ = v656
	var v662 int32
	_ = v662
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v670 int32
	_ = v670
	var v671 int32
	_ = v671
	var v673 int32
	_ = v673
	var v679 int32
	_ = v679
	var v680 int64
	_ = v680
	var v681 int32
	_ = v681
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v691 int32
	_ = v691
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v715 int32
	_ = v715
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v726 int32
	_ = v726
	var v731 int32
	_ = v731
	var v737 int32
	_ = v737
	var v743 int32
	_ = v743
	var v744 int32
	_ = v744
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v754 int32
	_ = v754
	var v755 int64
	_ = v755
	var v761 int32
	_ = v761
	var v764 int32
	_ = v764
	var v767 int64
	_ = v767
	var v768 int32
	_ = v768
	var v770 int64
	_ = v770
	var v777 int64
	_ = v777
	var v780 int64
	_ = v780
	var v781 int32
	_ = v781
	var v782 int32
	_ = v782
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v788 int64
	_ = v788
	var v794 int32
	_ = v794
	var v797 int64
	_ = v797
	var v800 int64
	_ = v800
	var v801 int64
	_ = v801
	var v805 int32
	_ = v805
	var v807 int64
	_ = v807
	var v808 int64
	_ = v808
	var v810 int64
	_ = v810
	var v815 int64
	_ = v815
	var v822 int64
	_ = v822
	var v823 int64
	_ = v823
	var v828 int64
	_ = v828
	var v835 int64
	_ = v835
	var v836 int64
	_ = v836
	var v841 int64
	_ = v841
	var v848 int64
	_ = v848
	var v849 int64
	_ = v849
	var v851 int32
	_ = v851
	var v856 int64
	_ = v856
	v7 = l0 + int32(4)
	v14 = base.I64_extend_i32_u(int32(-1))
	v15 = l0 + int32(26)
	v19 = (l0 + int32(19)) & int32(-16)
	if base.Ui32(v15) < base.Ui32(v19) {
		v119 = v7
		v120 = v14
	} else {
		if v7 == v19 {
			v119 = v7
			v120 = v14
		} else {
			v22 = int32(0)
			v25 = (v22 - v7) & int32(3)
			if v25 == v22 {
				v49 = v7
				v52 = v14
			} else {
				v28 = v7
				v31 = v14
				v32 = v25
				for {
					v34 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
					v41 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v34^v31&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
					v44 = v41 ^ int64(base.Ui64(v31)>>(uint(int64(8))%64))
					v45 = int32(1)
					v46 = v28 + v45
					v48 = v32 - v45
					if v48 != 0 {
						v28 = v46
						v31 = v44
						v32 = v48
						continue
					} else {
						break
					}
					break
				}
				v49 = v46
				v52 = v44
			}
			if base.Ui32(int32(-4)) < base.Ui32(v7-v19) {
				v119 = v19
				v120 = v52
			} else {
				v58 = v49
				v61 = v52
				for {
					v64 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 1))))
					v65 = int64(255)
					v69 = int32(2)
					v71 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v64^v61&v65)<<(uint(v69)%32))), 16320896, 4))))
					v72 = int64(8)
					v74 = v71 ^ int64(base.Ui64(v61)>>(uint(v72)%64))
					v79 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(1))), 0, 1))))
					v86 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v79^v74&v65)<<(uint(v69)%32))), 16320896, 4))))
					v87 = int64(base.Ui64(v74)>>(uint(v72)%64)) ^ v86
					v92 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v69)), 0, 1))))
					v99 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v92^v87&v65)<<(uint(v69)%32))), 16320896, 4))))
					v100 = int64(base.Ui64(v87)>>(uint(v72)%64)) ^ v99
					v105 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(3))), 0, 1))))
					v112 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v105^v100&v65)<<(uint(v69)%32))), 16320896, 4))))
					v113 = int64(base.Ui64(v100)>>(uint(v72)%64)) ^ v112
					v115 = v58 + int32(4)
					if v115 != v19 {
						v58 = v115
						v61 = v113
						continue
					} else {
						break
					}
					break
				}
				v119 = v19
				v120 = v113
			}
		}
	}
	v123 = v15 - v119
	if int32(16) <= v123 {
		v128 = base.I32_wrap_i64(v120)
		v130 = v119
		v132 = v15 - v119
		for {
			v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+int32(12))), 0, 4)))
			v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+int32(8))), 0, 4)))
			v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130+int32(4))), 0, 4)))
			v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
			v144 = v143 ^ v128
			v145 = int32(6)
			v147 = int32(1020)
			v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v144)>>(uint(v145)%32))&v147)), 16322944, 4)))
			v150 = int32(255)
			v152 = int32(2)
			v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144&v150<<(uint(v152)%32))), 16321920, 4)))
			v156 = int32(14)
			v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v144)>>(uint(v156)%32))&v147)), 16323968, 4)))
			v162 = int32(22)
			v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v144)>>(uint(v162)%32))&v147)), 16320896, 4)))
			v168 = v142 ^ (v149 ^ v154 ^ v160 ^ v166)
			v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v168)>>(uint(v145)%32))&v147)), 16322944, 4)))
			v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168&v150<<(uint(v152)%32))), 16321920, 4)))
			v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v168)>>(uint(v156)%32))&v147)), 16323968, 4)))
			v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v168)>>(uint(v162)%32))&v147)), 16320896, 4)))
			v192 = v139 ^ (v173 ^ v178 ^ v184 ^ v190)
			v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v192)>>(uint(v145)%32))&v147)), 16322944, 4)))
			v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v192&v150<<(uint(v152)%32))), 16321920, 4)))
			v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v192)>>(uint(v156)%32))&v147)), 16323968, 4)))
			v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v192)>>(uint(v162)%32))&v147)), 16320896, 4)))
			v216 = v136 ^ (v197 ^ v202 ^ v208 ^ v214)
			v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v216)>>(uint(v145)%32))&v147)), 16322944, 4)))
			v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216&v150<<(uint(v152)%32))), 16321920, 4)))
			v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v216)>>(uint(v156)%32))&v147)), 16323968, 4)))
			v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v216)>>(uint(v162)%32))&v147)), 16320896, 4)))
			v239 = v221 ^ v226 ^ v232 ^ v238
			v240 = int32(16)
			v241 = v130 + v240
			v243 = v132 - v240
			if int32(15) < v243 {
				v128 = v239
				v130 = v241
				v132 = v243
				continue
			} else {
				break
			}
			break
		}
		v249 = v241
		v250 = base.I64_extend_i32_u(v239)
		v251 = v243
	} else {
		v249 = v119
		v250 = v120
		v251 = v123
	}
	if int32(8) <= v251 {
		v257 = base.I32_wrap_i64(v250)
		v259 = v249
		v261 = v15 - v249
		for {
			v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259+int32(4))), 0, 4)))
			v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4)))
			v267 = v266 ^ v257
			v268 = int32(6)
			v270 = int32(1020)
			v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v267)>>(uint(v268)%32))&v270)), 16322944, 4)))
			v273 = int32(255)
			v275 = int32(2)
			v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267&v273<<(uint(v275)%32))), 16321920, 4)))
			v279 = int32(14)
			v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v267)>>(uint(v279)%32))&v270)), 16323968, 4)))
			v285 = int32(22)
			v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v267)>>(uint(v285)%32))&v270)), 16320896, 4)))
			v291 = v265 ^ (v272 ^ v277 ^ v283 ^ v289)
			v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v291)>>(uint(v268)%32))&v270)), 16322944, 4)))
			v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291&v273<<(uint(v275)%32))), 16321920, 4)))
			v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v291)>>(uint(v279)%32))&v270)), 16323968, 4)))
			v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v291)>>(uint(v285)%32))&v270)), 16320896, 4)))
			v314 = v296 ^ v301 ^ v307 ^ v313
			v315 = int32(8)
			v316 = v259 + v315
			v318 = v261 - v315
			if int32(7) < v318 {
				v257 = v314
				v259 = v316
				v261 = v318
				continue
			} else {
				break
			}
			break
		}
		v324 = v316
		v325 = base.I64_extend_i32_u(v314)
	} else {
		v324 = v249
		v325 = v250
	}
	if v324 == v15 {
		v426 = v325
	} else {
		v331 = (v15 - v324) & int32(3)
		if v331 == int32(0) {
			v355 = v324
			v358 = v325
		} else {
			v334 = v324
			v337 = v325
			v338 = v331
			for {
				v340 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 1))))
				v347 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v340^v337&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
				v350 = v347 ^ int64(base.Ui64(v337)>>(uint(int64(8))%64))
				v351 = int32(1)
				v352 = v334 + v351
				v354 = v338 - v351
				if v354 != 0 {
					v334 = v352
					v337 = v350
					v338 = v354
					continue
				} else {
					break
				}
				break
			}
			v355 = v352
			v358 = v350
		}
		if base.Ui32(int32(-4)) < base.Ui32(v324-v15) {
			v426 = v358
		} else {
			v364 = v355
			v367 = v358
			for {
				v370 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364)), 0, 1))))
				v371 = int64(255)
				v375 = int32(2)
				v377 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v370^v367&v371)<<(uint(v375)%32))), 16320896, 4))))
				v378 = int64(8)
				v380 = v377 ^ int64(base.Ui64(v367)>>(uint(v378)%64))
				v385 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+int32(1))), 0, 1))))
				v392 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v385^v380&v371)<<(uint(v375)%32))), 16320896, 4))))
				v393 = int64(base.Ui64(v380)>>(uint(v378)%64)) ^ v392
				v398 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+v375)), 0, 1))))
				v405 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v398^v393&v371)<<(uint(v375)%32))), 16320896, 4))))
				v406 = int64(base.Ui64(v393)>>(uint(v378)%64)) ^ v405
				v411 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v364+int32(3))), 0, 1))))
				v418 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v411^v406&v371)<<(uint(v375)%32))), 16320896, 4))))
				v419 = int64(base.Ui64(v406)>>(uint(v378)%64)) ^ v418
				v421 = v364 + int32(4)
				if v421 != v15 {
					v364 = v421
					v367 = v419
					continue
				} else {
					break
				}
				break
			}
			v426 = v419
		}
	}
	v434 = l0 + int32(38)
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v444 = base.I64_extend_i32_u(int32(-1))
	v445 = v434 + (v436 - int32(46))
	v449 = (l0 + int32(53)) & int32(-16)
	if base.Ui32(v445) < base.Ui32(v449) {
		v549 = v434
		v550 = v444
	} else {
		if v434 == v449 {
			v549 = v434
			v550 = v444
		} else {
			v452 = int32(0)
			v455 = (v452 - v434) & int32(3)
			if v455 == v452 {
				v479 = v434
				v482 = v444
			} else {
				v458 = v434
				v461 = v444
				v462 = v455
				for {
					v464 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v458)), 0, 1))))
					v471 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v464^v461&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
					v474 = v471 ^ int64(base.Ui64(v461)>>(uint(int64(8))%64))
					v475 = int32(1)
					v476 = v458 + v475
					v478 = v462 - v475
					if v478 != 0 {
						v458 = v476
						v461 = v474
						v462 = v478
						continue
					} else {
						break
					}
					break
				}
				v479 = v476
				v482 = v474
			}
			if base.Ui32(int32(-4)) < base.Ui32(v434-v449) {
				v549 = v449
				v550 = v482
			} else {
				v488 = v479
				v491 = v482
				for {
					v494 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488)), 0, 1))))
					v495 = int64(255)
					v499 = int32(2)
					v501 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v494^v491&v495)<<(uint(v499)%32))), 16320896, 4))))
					v502 = int64(8)
					v504 = v501 ^ int64(base.Ui64(v491)>>(uint(v502)%64))
					v509 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488+int32(1))), 0, 1))))
					v516 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v509^v504&v495)<<(uint(v499)%32))), 16320896, 4))))
					v517 = int64(base.Ui64(v504)>>(uint(v502)%64)) ^ v516
					v522 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488+v499)), 0, 1))))
					v529 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v522^v517&v495)<<(uint(v499)%32))), 16320896, 4))))
					v530 = int64(base.Ui64(v517)>>(uint(v502)%64)) ^ v529
					v535 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v488+int32(3))), 0, 1))))
					v542 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v535^v530&v495)<<(uint(v499)%32))), 16320896, 4))))
					v543 = int64(base.Ui64(v530)>>(uint(v502)%64)) ^ v542
					v545 = v488 + int32(4)
					if v545 != v449 {
						v488 = v545
						v491 = v543
						continue
					} else {
						break
					}
					break
				}
				v549 = v449
				v550 = v543
			}
		}
	}
	v553 = v445 - v549
	if int32(16) <= v553 {
		v558 = base.I32_wrap_i64(v550)
		v560 = v549
		v562 = v445 - v549
		for {
			v566 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+int32(12))), 0, 4)))
			v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+int32(8))), 0, 4)))
			v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+int32(4))), 0, 4)))
			v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560)), 0, 4)))
			v574 = v573 ^ v558
			v575 = int32(6)
			v577 = int32(1020)
			v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v574)>>(uint(v575)%32))&v577)), 16322944, 4)))
			v580 = int32(255)
			v582 = int32(2)
			v584 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v574&v580<<(uint(v582)%32))), 16321920, 4)))
			v586 = int32(14)
			v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v574)>>(uint(v586)%32))&v577)), 16323968, 4)))
			v592 = int32(22)
			v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v574)>>(uint(v592)%32))&v577)), 16320896, 4)))
			v598 = v572 ^ (v579 ^ v584 ^ v590 ^ v596)
			v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v598)>>(uint(v575)%32))&v577)), 16322944, 4)))
			v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598&v580<<(uint(v582)%32))), 16321920, 4)))
			v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v598)>>(uint(v586)%32))&v577)), 16323968, 4)))
			v620 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v598)>>(uint(v592)%32))&v577)), 16320896, 4)))
			v622 = v569 ^ (v603 ^ v608 ^ v614 ^ v620)
			v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v622)>>(uint(v575)%32))&v577)), 16322944, 4)))
			v632 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v622&v580<<(uint(v582)%32))), 16321920, 4)))
			v638 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v622)>>(uint(v586)%32))&v577)), 16323968, 4)))
			v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v622)>>(uint(v592)%32))&v577)), 16320896, 4)))
			v646 = v566 ^ (v627 ^ v632 ^ v638 ^ v644)
			v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v646)>>(uint(v575)%32))&v577)), 16322944, 4)))
			v656 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v646&v580<<(uint(v582)%32))), 16321920, 4)))
			v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v646)>>(uint(v586)%32))&v577)), 16323968, 4)))
			v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v646)>>(uint(v592)%32))&v577)), 16320896, 4)))
			v669 = v651 ^ v656 ^ v662 ^ v668
			v670 = int32(16)
			v671 = v560 + v670
			v673 = v562 - v670
			if int32(15) < v673 {
				v558 = v669
				v560 = v671
				v562 = v673
				continue
			} else {
				break
			}
			break
		}
		v679 = v671
		v680 = base.I64_extend_i32_u(v669)
		v681 = v673
	} else {
		v679 = v549
		v680 = v550
		v681 = v553
	}
	if int32(8) <= v681 {
		v687 = base.I32_wrap_i64(v680)
		v689 = v679
		v691 = v445 - v679
		for {
			v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689+int32(4))), 0, 4)))
			v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v689)), 0, 4)))
			v697 = v696 ^ v687
			v698 = int32(6)
			v700 = int32(1020)
			v702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v697)>>(uint(v698)%32))&v700)), 16322944, 4)))
			v703 = int32(255)
			v705 = int32(2)
			v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v697&v703<<(uint(v705)%32))), 16321920, 4)))
			v709 = int32(14)
			v713 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v697)>>(uint(v709)%32))&v700)), 16323968, 4)))
			v715 = int32(22)
			v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v697)>>(uint(v715)%32))&v700)), 16320896, 4)))
			v721 = v695 ^ (v702 ^ v707 ^ v713 ^ v719)
			v726 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v721)>>(uint(v698)%32))&v700)), 16322944, 4)))
			v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v721&v703<<(uint(v705)%32))), 16321920, 4)))
			v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v721)>>(uint(v709)%32))&v700)), 16323968, 4)))
			v743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(int32(base.Ui32(v721)>>(uint(v715)%32))&v700)), 16320896, 4)))
			v744 = v726 ^ v731 ^ v737 ^ v743
			v745 = int32(8)
			v746 = v689 + v745
			v748 = v691 - v745
			if int32(7) < v748 {
				v687 = v744
				v689 = v746
				v691 = v748
				continue
			} else {
				break
			}
			break
		}
		v754 = v746
		v755 = base.I64_extend_i32_u(v744)
	} else {
		v754 = v679
		v755 = v680
	}
	if v754 == v445 {
		v856 = v755
	} else {
		v761 = (v445 - v754) & int32(3)
		if v761 == int32(0) {
			v785 = v754
			v788 = v755
		} else {
			v764 = v754
			v767 = v755
			v768 = v761
			for {
				v770 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v764)), 0, 1))))
				v777 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v770^v767&int64(255))<<(uint(int32(2))%32))), 16320896, 4))))
				v780 = v777 ^ int64(base.Ui64(v767)>>(uint(int64(8))%64))
				v781 = int32(1)
				v782 = v764 + v781
				v784 = v768 - v781
				if v784 != 0 {
					v764 = v782
					v767 = v780
					v768 = v784
					continue
				} else {
					break
				}
				break
			}
			v785 = v782
			v788 = v780
		}
		if base.Ui32(int32(-4)) < base.Ui32(v754-v445) {
			v856 = v788
		} else {
			v794 = v785
			v797 = v788
			for {
				v800 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 1))))
				v801 = int64(255)
				v805 = int32(2)
				v807 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v800^v797&v801)<<(uint(v805)%32))), 16320896, 4))))
				v808 = int64(8)
				v810 = v807 ^ int64(base.Ui64(v797)>>(uint(v808)%64))
				v815 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794+int32(1))), 0, 1))))
				v822 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v815^v810&v801)<<(uint(v805)%32))), 16320896, 4))))
				v823 = int64(base.Ui64(v810)>>(uint(v808)%64)) ^ v822
				v828 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794+v805)), 0, 1))))
				v835 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v828^v823&v801)<<(uint(v805)%32))), 16320896, 4))))
				v836 = int64(base.Ui64(v823)>>(uint(v808)%64)) ^ v835
				v841 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794+int32(3))), 0, 1))))
				v848 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(base.I32_wrap_i64(v841^v836&v801)<<(uint(v805)%32))), 16320896, 4))))
				v849 = int64(base.Ui64(v836)>>(uint(v808)%64)) ^ v848
				v851 = v794 + int32(4)
				if v851 != v445 {
					v794 = v851
					v797 = v849
					continue
				} else {
					break
				}
				break
			}
			v856 = v849
		}
	}
	return base.I32_wrap_i64(v856) ^ int32(-1) ^ (base.I32_wrap_i64(v426) ^ int32(-1))
}
func F__Z19dict_mem_table_freeP12dict_table_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v111 int64
	_ = v111
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v127 int64
	_ = v127
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	v2 = int32(0)
	v7 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(37))), 0, 2))))
	if v7&int32(896) == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	F__Z36dict_mem_table_free_foreign_vcol_setP12dict_table_t(m, l0)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L4
	} else {
		goto L6
	}
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
	if v12 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	F__ZN5fts_tD2Ev(m, v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	goto L1
L6:
	;
	v21 = l0 + int32(180)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	if v22 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v29 = l0 + int32(192)
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 196, 4)))
	if v30 != 0 {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v21, v23)
	mBase = m.M
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v21, v25)
	mBase = m.M
	F___wrap_free(m, v22)
	mBase = m.M
	goto L10
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	if v36 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L12:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v29, v31)
	mBase = m.M
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	F__ZNSt3__26__treeIP14dict_foreign_t20dict_foreign_compare12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, v29, v33)
	mBase = m.M
	F___wrap_free(m, v30)
	mBase = m.M
	goto L14
L13:
	;
	goto L14
L14:
	;
	goto L11
L15:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	if v49&int32(1047552) != 0 {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	F_dlfree(m, v36)
	mBase = m.M
	goto L15
L17:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v40 == int32(0) {
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v44 = F_malloc_usable_size(m, v36)
	mBase = m.M
	v47 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v44))
	goto L16
L19:
	;
	v54 = v49
	v55 = v2
	goto L22
L20:
	;
	goto L21
L21:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v94 != 0 {
		goto L35
	} else {
		goto L36
	}
L22:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v55<<(uint(int32(5))%32))), 28, 4)))
	if v60 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L21
L24:
	;
	v62 = v60
	goto L27
L25:
	;
	v81 = v54
	goto L26
L26:
	;
	v84 = v55 + int32(1)
	if base.Ui32(v84) < base.Ui32(int32(base.Ui32(v81)>>(uint(int32(10))%32))&int32(1023)) {
		v54 = v81
		v55 = v84
		goto L22
	} else {
		goto L34
	}
L27:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 4)))
	if v62 == int32(0) {
		goto L30
	} else {
		goto L31
	}
L28:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	v81 = v78
	goto L26
L29:
	;
	if v65 != 0 {
		v62 = v65
		goto L27
	} else {
		goto L33
	}
L30:
	;
	F_dlfree(m, v62)
	mBase = m.M
	goto L29
L31:
	;
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v69 == int32(0) {
		goto L30
	} else {
		goto L32
	}
L32:
	;
	v73 = F_malloc_usable_size(m, v62)
	mBase = m.M
	v76 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v73))
	goto L30
L33:
	;
	goto L28
L34:
	;
	goto L23
L35:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	if v95 != 0 {
		goto L38
	} else {
		goto L39
	}
L36:
	;
	goto L37
L37:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 8, 4)))
	if v134 != 0 {
		goto L52
	} else {
		goto L53
	}
L38:
	;
	v97 = v95
	goto L41
L39:
	;
	goto L40
L40:
	;
	if v94 == int32(0) {
		goto L49
	} else {
		goto L50
	}
L41:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	if v97 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	goto L40
L43:
	;
	if v100 != 0 {
		v97 = v100
		goto L41
	} else {
		goto L47
	}
L44:
	;
	F_dlfree(m, v97)
	mBase = m.M
	goto L43
L45:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v104 == int32(0) {
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v108 = F_malloc_usable_size(m, v97)
	mBase = m.M
	v111 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v108))
	goto L44
L47:
	;
	goto L42
L48:
	;
	goto L37
L49:
	;
	F_dlfree(m, v94)
	mBase = m.M
	goto L48
L50:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v120 == int32(0) {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	v124 = F_malloc_usable_size(m, v94)
	mBase = m.M
	v127 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v124))
	goto L49
L52:
	;
	v136 = v134
	goto L55
L53:
	;
	goto L54
L54:
	;
	return
L55:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v133, v136)
	mBase = m.M
	v141 = m.ExcPending
	if v141 != 0 {
		goto L4
	} else {
		goto L57
	}
L56:
	;
	goto L54
L57:
	;
	if v139 != 0 {
		v136 = v139
		goto L55
	} else {
		goto L58
	}
L58:
	;
	goto L56
}
func F__Z19fts0t_create_bufferP8_IO_FILEiPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v80 int32
	_ = v80
	var v90 int32
	_ = v90
	v9 = F___wrap_malloc(m, int32(48))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		if v9 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(16384)
			v16 = F___wrap_malloc(m, int32(16386))
			mBase = m.M
			v17 = m.ExcPending
			if v17 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v16
				if v16 == int32(0) {
					if v9 == int32(0) {
					} else {
						v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v69 == int32(0) {
						} else {
							v73 = F_malloc_usable_size(m, v9)
							mBase = m.M
							v76 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v73))
						}
					}
					F_dlfree(m, v9)
					mBase = m.M
					F__ZL14yy_fatal_errorPKcPv_2(m, int32(8892950))
					mBase = m.M
					v80 = m.ExcPending
					if v80 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v21 = int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v21
					v23 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v23
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 2))) = uint16(v23)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 44, 4))) = v23
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4))) = v21
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v16
					v32 = m.G1
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
					if v33 == v23 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l0
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8))) = int64(1)
					} else {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v39 = v33 + v36<<(uint(int32(2))%32)
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
						if v40 == v9 {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v42
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v45
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v45
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v49
							v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 1))) = uint8(v51)
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 40, 4))) = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l0
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33+v57<<(uint(int32(2))%32))), 0, 4)))
						if v9 == v61 {
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 8))) = int64(1)
						}
					}
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 4))) = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v90
					return v9
				}
			}
		} else {
			F__ZL14yy_fatal_errorPKcPv_2(m, int32(8892950))
			mBase = m.M
			v65 = m.ExcPending
			if v65 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__Z19fts_cache_find_wordPK17fts_index_cache_tPK12fts_string_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v12 = F__Z10rbt_searchPK8ib_rbt_tP14ib_rbt_bound_tPKv(m, v9, v7+int32(8), l1)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return int32(0)
	} else {
		if v12 == int32(0) {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4)))
			v20 = v19
		} else {
			v20 = int32(0)
		}
		m.G0 = v7 + int32(16)
		return v20
	}
}
func F__Z19lock_update_discardPK11buf_block_tmS1_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int64
	_ = v21
	var v22 int64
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
	var v39 int64
	_ = v39
	var v41 int32
	_ = v41
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v121 int32
	_ = v121
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v149 int64
	_ = v149
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v158 int64
	_ = v158
	var v163 int32
	_ = v163
	var v167 int32
	_ = v167
	var v168 int64
	_ = v168
	var v171 int32
	_ = v171
	var v172 int64
	_ = v172
	var v173 int32
	_ = v173
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v245 int32
	_ = v245
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v279 int32
	_ = v279
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v307 int64
	_ = v307
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v314 int64
	_ = v314
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v326 int64
	_ = v326
	var v329 int32
	_ = v329
	var v330 int64
	_ = v330
	var v331 int32
	_ = v331
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v385 int32
	_ = v385
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v415 int32
	_ = v415
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v431 int32
	_ = v431
	var v439 int32
	_ = v439
	var v449 int32
	_ = v449
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v462 int32
	_ = v462
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v470 int32
	_ = v470
	var v471 int32
	_ = v471
	var v493 int32
	_ = v493
	var v498 int32
	_ = v498
	var v508 int64
	_ = v508
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v515 int64
	_ = v515
	var v522 int32
	_ = v522
	var v526 int32
	_ = v526
	var v527 int64
	_ = v527
	var v530 int32
	_ = v530
	var v531 int64
	_ = v531
	var v532 int32
	_ = v532
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v546 int64
	_ = v546
	var v550 int32
	_ = v550
	var v565 int32
	_ = v565
	v13 = m.G0
	v15 = v13 - int32(16)
	m.G0 = v15
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 168, 4)))
	goto L2
L1:
	;
	F__ZN14LockMultiGuardD2Ev(m, v23)
	mBase = m.M
	v565 = m.ExcPending
	if v565 != 0 {
		goto L121
	} else {
		goto L123
	}
L2:
	;
	goto L5
L3:
	;
	goto L1
L4:
	;
	v545 = int32(m.ExcTag)
	v546 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__ZN14LockMultiGuardD2Ev(m, v541)
	mBase = m.M
	v550 = m.ExcPending
	if v550 != 0 {
		goto L121
	} else {
		goto L122
	}
L5:
	;
	v21 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v23 = F__ZN14LockMultiGuardC2ERN10lock_sys_t10hash_tableE9page_id_tS3_(m, v15+int32(8), int32(27585512), v21, v22)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v26 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v541 = int32(0)
	goto L4
L8:
	;
	goto L6
L9:
	;
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
	v378 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 42, 1))))
	if v378 < int32(0) {
		goto L90
	} else {
		goto L91
	}
L10:
	;
	v29 = v26
	goto L13
L11:
	;
	goto L12
L12:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585524, 0, 4)))
	v62 = base.I32_wrap_i64(v22) + base.I32_wrap_i64(int64(base.Ui64(v22)>>(uint(int64(32))%64)))*int32(1048577)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585520, 0, 4)))
	v65 = base.I32_rem_u_s(v62, v64)
	v66 = int32(2)
	v70 = base.I32_div_u_s(v65, int32(15))
	v75 = v55 + v65<<(uint(v66)%32) + v70<<(uint(v66)%32) + int32(4)
	v77 = v75 & int32(-64)
	v78 = int32(0)
	v81 = base.AtomicRmwCmpxchg32(m, v77, v78, v78, int32(-2147483648))
	if v81 != 0 {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 40, 8)))
	if v39 == v22 {
		goto L9
	} else {
		goto L15
	}
L14:
	;
	goto L12
L15:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 16, 4)))
	if v41 != 0 {
		v29 = v41
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v83 = F___pthread_mutex_lock(m, int32(27585440))
	mBase = m.M
	v84 = int32(0)
	v87 = base.AtomicRmwCmpxchg32(m, v77, v84, v84, int32(-2147483648))
	if v87 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
	if v134 == int32(0) {
		goto L27
	} else {
		goto L28
	}
L20:
	;
	goto L23
L21:
	;
	goto L22
L22:
	;
	v121 = F___pthread_mutex_unlock(m, int32(27585440))
	mBase = m.M
	goto L19
L23:
	;
	v103 = F___pthread_cond_timedwait(m, int32(27585464), int32(27585440), int32(0))
	mBase = m.M
	goto L25
L24:
	;
	goto L22
L25:
	;
	v104 = int32(0)
	v107 = base.AtomicRmwCmpxchg32(m, v77, v104, v104, int32(-2147483648))
	if v107 != 0 {
		goto L23
	} else {
		goto L26
	}
L26:
	;
	goto L24
L27:
	;
	v187 = F___pthread_mutex_lock(m, int32(27585440))
	mBase = m.M
	v189 = int32(0)
	v190 = base.AtomicRmwSub32(m, v77, v189, int32(-2147483648))
	v191 = int32(27585464)
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585464, 0, 4)))
	if v193 == v189 {
		goto L44
	} else {
		goto L45
	}
L28:
	;
	v139 = v134
	goto L29
L29:
	;
	v149 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 40, 8)))
	if v22 == v149 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	goto L27
L31:
	;
	v153 = v139
	v155 = v139
	v158 = v22
	goto L34
L32:
	;
	goto L33
L33:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 16, 4)))
	if v173 != 0 {
		v139 = v173
		goto L29
	} else {
		goto L42
	}
L34:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 16, 4)))
	if v163 == int32(0) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m, v153, v75)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		v541 = v23
		goto L4
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	v168 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 40, 8)))
	if v168 != v158 {
		v155 = v163
		goto L34
	} else {
		goto L40
	}
L39:
	;
	goto L27
L40:
	;
	F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m, v153, v75)
	mBase = m.M
	v171 = m.ExcPending
	if v171 != 0 {
		v541 = v23
		goto L4
	} else {
		goto L41
	}
L41:
	;
	v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 40, 8)))
	v153 = v163
	v155 = v163
	v158 = v172
	goto L34
L42:
	;
	goto L30
L43:
	;
	v218 = F___pthread_mutex_unlock(m, int32(27585440))
	mBase = m.M
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585532, 0, 4)))
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585528, 0, 4)))
	v223 = base.I32_rem_u_s(v62, v222)
	v224 = int32(2)
	v228 = base.I32_div_u_s(v223, int32(15))
	v233 = v220 + v223<<(uint(v224)%32) + v228<<(uint(v224)%32) + int32(4)
	v235 = v233 & int32(-64)
	v236 = int32(0)
	v239 = base.AtomicRmwCmpxchg32(m, v235, v236, v236, int32(-2147483648))
	if v239 != 0 {
		goto L53
	} else {
		goto L54
	}
L44:
	;
	v197 = F___private_cond_signal(m, v191, int32(1))
	mBase = m.M
	goto L43
L45:
	;
	goto L46
L46:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585464, 12, 4)))
	if v198 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v200 = int32(27585472)
	goto L50
L48:
	;
	goto L49
L49:
	;
	goto L43
L50:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585472, 0, 4)))
	v207 = base.AtomicRmwCmpxchg32(m, v200, int32(0), v203, v203+int32(1))
	if v203 != v207 {
		goto L50
	} else {
		goto L52
	}
L51:
	;
	F___wasilibc_futex_wake_wasix(m, v200, int32(1))
	mBase = m.M
	goto L49
L52:
	;
	goto L51
L53:
	;
	v241 = F___pthread_mutex_lock(m, int32(27585440))
	mBase = m.M
	v242 = int32(0)
	v245 = base.AtomicRmwCmpxchg32(m, v235, v242, v242, int32(-2147483648))
	if v245 != 0 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	goto L55
L55:
	;
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v233)), 0, 4)))
	if v292 == int32(0) {
		goto L63
	} else {
		goto L64
	}
L56:
	;
	goto L59
L57:
	;
	goto L58
L58:
	;
	v279 = F___pthread_mutex_unlock(m, int32(27585440))
	mBase = m.M
	goto L55
L59:
	;
	v261 = F___pthread_cond_timedwait(m, int32(27585464), int32(27585440), int32(0))
	mBase = m.M
	goto L61
L60:
	;
	goto L58
L61:
	;
	v262 = int32(0)
	v265 = base.AtomicRmwCmpxchg32(m, v235, v262, v262, int32(-2147483648))
	if v265 != 0 {
		goto L59
	} else {
		goto L62
	}
L62:
	;
	goto L60
L63:
	;
	v345 = F___pthread_mutex_lock(m, int32(27585440))
	mBase = m.M
	v347 = int32(0)
	v348 = base.AtomicRmwSub32(m, v235, v347, int32(-2147483648))
	v349 = int32(27585464)
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585464, 0, 4)))
	if v351 == v347 {
		goto L80
	} else {
		goto L81
	}
L64:
	;
	v297 = v292
	goto L65
L65:
	;
	v307 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 40, 8)))
	if v22 == v307 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	goto L63
L67:
	;
	v311 = v297
	v313 = v297
	v314 = v22
	goto L70
L68:
	;
	goto L69
L69:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 16, 4)))
	if v331 != 0 {
		v297 = v331
		goto L65
	} else {
		goto L78
	}
L70:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 16, 4)))
	if v321 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m, v311, v233)
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		v541 = v23
		goto L4
	} else {
		goto L75
	}
L73:
	;
	goto L74
L74:
	;
	v326 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 40, 8)))
	if v326 != v314 {
		v313 = v321
		goto L70
	} else {
		goto L76
	}
L75:
	;
	goto L63
L76:
	;
	F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m, v311, v233)
	mBase = m.M
	v329 = m.ExcPending
	if v329 != 0 {
		v541 = v23
		goto L4
	} else {
		goto L77
	}
L77:
	;
	v330 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v321)), 40, 8)))
	v311 = v321
	v313 = v321
	v314 = v330
	goto L70
L78:
	;
	goto L66
L79:
	;
	v376 = F___pthread_mutex_unlock(m, int32(27585440))
	mBase = m.M
	goto L1
L80:
	;
	v355 = F___private_cond_signal(m, v349, int32(1))
	mBase = m.M
	goto L79
L81:
	;
	goto L82
L82:
	;
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585464, 12, 4)))
	if v356 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v358 = int32(27585472)
	goto L86
L84:
	;
	goto L85
L85:
	;
	goto L79
L86:
	;
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585472, 0, 4)))
	v365 = base.AtomicRmwCmpxchg32(m, v358, int32(0), v361, v361+int32(1))
	if v361 != v365 {
		goto L86
	} else {
		goto L88
	}
L87:
	;
	F___wasilibc_futex_wake_wasix(m, v358, int32(1))
	mBase = m.M
	goto L85
L88:
	;
	goto L87
L89:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	if v493 == int32(0) {
		goto L1
	} else {
		goto L106
	}
L90:
	;
	v385 = v17 + int32(99)
	goto L93
L91:
	;
	goto L92
L92:
	;
	v439 = v17 + int32(101)
	goto L101
L93:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v399 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385-int32(4))), 0, 2))))
	v400 = int32(8)
	v408 = int32(base.Ui32((v399<<(uint(v400)%32)|int32(base.Ui32(v399)>>(uint(v400)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm(m, v377, v21, v395, v22, v396, l1, v408)
	mBase = m.M
	v410 = m.ExcPending
	if v410 != 0 {
		v541 = v23
		goto L4
	} else {
		goto L95
	}
L94:
	;
	goto L89
L95:
	;
	v411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm(m, v411, v22, v408)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		v541 = v23
		goto L4
	} else {
		goto L96
	}
L96:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385-int32(2))), 0, 2))))
	v421 = int32(8)
	if v420 != 0 {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v431 = (v415 - int32(1)) & (v385 + (v420<<(uint(v421)%32)|int32(base.Ui32(v420)>>(uint(v421)%32)))&int32(65535))
	goto L99
L98:
	;
	v431 = int32(0)
	goto L99
L99:
	;
	if v408 != int32(1) {
		v385 = v17 + v431
		goto L93
	} else {
		goto L100
	}
L100:
	;
	goto L94
L101:
	;
	v449 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 4)))
	v453 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439-int32(5))), 0, 2))))
	v454 = int32(8)
	v462 = int32(base.Ui32((v453<<(uint(v454)%32)|int32(base.Ui32(v453)>>(uint(v454)%32)))&int32(65528)) >> (uint(int32(3)) % 32))
	F__ZL23lock_rec_inherit_to_gapILb0EEvR11hash_cell_t9page_id_tRKS0_S2_PKhmm(m, v377, v21, v449, v22, v450, l1, v462)
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		v541 = v23
		goto L4
	} else {
		goto L103
	}
L102:
	;
	goto L89
L103:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	F__ZL31lock_rec_reset_and_release_waitRK11hash_cell_t9page_id_tm(m, v465, v22, v462)
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		v541 = v23
		goto L4
	} else {
		goto L104
	}
L104:
	;
	v470 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439-int32(2))), 0, 2))))
	v471 = int32(8)
	if v462 != int32(1) {
		v439 = v17 + (v470<<(uint(v471)%32)|int32(base.Ui32(v470)>>(uint(v471)%32)))&int32(65535)
		goto L101
	} else {
		goto L105
	}
L105:
	;
	goto L102
L106:
	;
	v498 = v493
	goto L107
L107:
	;
	v508 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 40, 8)))
	if v22 == v508 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	goto L3
L109:
	;
	v512 = v498
	v513 = v498
	v515 = v22
	goto L112
L110:
	;
	goto L111
L111:
	;
	v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 16, 4)))
	if v532 != 0 {
		v498 = v532
		goto L107
	} else {
		goto L120
	}
L112:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 16, 4)))
	if v522 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m, v512, v25)
	mBase = m.M
	v526 = m.ExcPending
	if v526 != 0 {
		v541 = v23
		goto L4
	} else {
		goto L117
	}
L115:
	;
	goto L116
L116:
	;
	v527 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 40, 8)))
	if v527 != v515 {
		v513 = v522
		goto L112
	} else {
		goto L118
	}
L117:
	;
	goto L1
L118:
	;
	F__Z16lock_rec_discardP9ib_lock_tR11hash_cell_t(m, v512, v25)
	mBase = m.M
	v530 = m.ExcPending
	if v530 != 0 {
		v541 = v23
		goto L4
	} else {
		goto L119
	}
L119:
	;
	v531 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 40, 8)))
	v512 = v522
	v513 = v522
	v515 = v531
	goto L112
L120:
	;
	goto L108
L121:
	;
	return
L122:
	;
	{
		m.ExcTag = uint32(v545)
		m.ExcVals[0] = uint64(v546)
		m.ExcPending = 1
	}
	goto L121
L123:
	;
	m.G0 = v15 + int32(16)
	return
}
func F__Z19os_file_delete_funcPKc(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	v2 = F_unlink(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		if v2 != 0 {
			v5 = int32(0)
			v7 = F__ZL30os_file_handle_error_cond_exitPKcS0_bb(m, l0, int32(8620886), v5, v5)
			v8 = m.ExcPending
			if v8 != 0 {
				return
			} else {
				return
			}
		} else {
			return
		}
	}
}
func F__Z19page_zip_empty_sizemm(m *base.Module, l0 int32, l1 int32) int32 {
	var v6 int32
	_ = v6
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	v6 = l0<<(uint(int32(1))%32) + int32(2)
	v19 = v6 + int32(base.Ui32(v6)>>(uint(int32(12))%32)) + int32(base.Ui32(v6)>>(uint(int32(14))%32)) + int32(base.Ui32(v6)>>(uint(int32(25))%32)) + int32(13)
	if base.Ui32(v19) < base.Ui32(v6) {
		v21 = int32(-1)
	} else {
		v21 = v19
	}
	v24 = l1 - v21 - int32(106)
	v25 = int32(0)
	if v25 < v24 {
		v28 = v24
	} else {
		v28 = v25
	}
	return v28
}
