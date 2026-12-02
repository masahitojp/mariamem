package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ChachaAEADEncrypt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v80 int64
	_ = v80
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v107 int32
	_ = v107
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v135 int32
	_ = v135
	var v142 int32
	_ = v142
	var v147 int32
	_ = v147
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v154, v154__h uint64
	_, _ = v154, v154__h
	var v156, v156__h uint64
	_, _ = v156, v156__h
	var v157, v157__h uint64
	_, _ = v157, v157__h
	var v160 int32
	_ = v160
	var v165 int32
	_ = v165
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v205 int32
	_ = v205
	var v229 int64
	_ = v229
	var v230 int64
	_ = v230
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v274 int32
	_ = v274
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v297 int32
	_ = v297
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v335 int32
	_ = v335
	var v340 int32
	_ = v340
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v359 int32
	_ = v359
	var v362 int32
	_ = v362
	var v367 int32
	_ = v367
	var v370 int64
	_ = v370
	var v371 int32
	_ = v371
	var v375 int32
	_ = v375
	var v377 int32
	_ = v377
	var v383 int32
	_ = v383
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v403 int32
	_ = v403
	var v406 int64
	_ = v406
	var v407 int32
	_ = v407
	var v411 int32
	_ = v411
	var v413 int32
	_ = v413
	var v424 int32
	_ = v424
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v436 int32
	_ = v436
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v445 int32
	_ = v445
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v453 int32
	_ = v453
	var v455 int32
	_ = v455
	var v456 int32
	_ = v456
	var v459 int32
	_ = v459
	var v462 int32
	_ = v462
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v486 int32
	_ = v486
	var v493 int32
	_ = v493
	var v498 int32
	_ = v498
	var v505 int32
	_ = v505
	var v510 int32
	_ = v510
	var v517 int32
	_ = v517
	var v519 int32
	_ = v519
	var v522 int32
	_ = v522
	var v529 int32
	_ = v529
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v542 int32
	_ = v542
	var v548 int32
	_ = v548
	var v549 int32
	_ = v549
	var v557 int32
	_ = v557
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v582 int32
	_ = v582
	var v588 int32
	_ = v588
	var v594 int32
	_ = v594
	var v595, v595__h uint64
	_, _ = v595, v595__h
	var v598 int32
	_ = v598
	var v606 int32
	_ = v606
	var v608 int32
	_ = v608
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v631 int32
	_ = v631
	var v636 int32
	_ = v636
	var v643 int32
	_ = v643
	var v648 int32
	_ = v648
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v660 int32
	_ = v660
	var v667 int32
	_ = v667
	var v673 int32
	_ = v673
	var v674 int32
	_ = v674
	var v680 int32
	_ = v680
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v695 int32
	_ = v695
	var v700 int32
	_ = v700
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v705 int32
	_ = v705
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v726 int32
	_ = v726
	var v727 int64
	_ = v727
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v742 int64
	_ = v742
	var v746 int32
	_ = v746
	var v749 int32
	_ = v749
	var v752 int32
	_ = v752
	var v754 int32
	_ = v754
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v763 int32
	_ = v763
	var v772 int32
	_ = v772
	var v779 int32
	_ = v779
	var v784 int32
	_ = v784
	var v791 int32
	_ = v791
	var v796 int32
	_ = v796
	var v803 int32
	_ = v803
	var v805 int32
	_ = v805
	var v808 int32
	_ = v808
	var v815 int32
	_ = v815
	var v821 int32
	_ = v821
	var v822 int32
	_ = v822
	var v828 int32
	_ = v828
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v843 int32
	_ = v843
	var v852 int32
	_ = v852
	var v859 int32
	_ = v859
	var v864 int32
	_ = v864
	var v871 int32
	_ = v871
	var v876 int32
	_ = v876
	var v883 int32
	_ = v883
	var v885 int32
	_ = v885
	var v888 int32
	_ = v888
	var v895 int32
	_ = v895
	var v901 int32
	_ = v901
	var v902 int32
	_ = v902
	var v908 int32
	_ = v908
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v923 int32
	_ = v923
	var v930, v930__h uint64
	_, _ = v930, v930__h
	var v933 int32
	_ = v933
	var v935 int32
	_ = v935
	var v940 int32
	_ = v940
	var v942 int32
	_ = v942
	var v947 int32
	_ = v947
	var v949 int32
	_ = v949
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v961 int32
	_ = v961
	var v963 int32
	_ = v963
	var v968 int32
	_ = v968
	var v970 int32
	_ = v970
	var v975 int32
	_ = v975
	var v977 int32
	_ = v977
	var v982 int32
	_ = v982
	var v984 int32
	_ = v984
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v991, v991__h uint64
	_, _ = v991, v991__h
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v999 int32
	_ = v999
	var v1001 int32
	_ = v1001
	v5 = l4
	v6 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(80)
	m.G0 = v18
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
	v21, v21__h = 0x0, 0x0
	v22 = int32(64)
	base.Simd_p_v128_store(m, v18, v22, v21, v21__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4))) = v6
	base.Simd_p_v128_store(m, v18, v6, v21, v21__h)
	base.Simd_p_v128_store(m, v18, int32(16), v21, v21__h)
	v34 = l3 - v20
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
	if v36&v22 != 0 {
		v48 = v6
		v49 = v6
	} else {
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4)))
		v41 = v39 + int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 784, 4))) = v41
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4)))
		if v41 != 0 {
			v48 = v39
			v49 = v43
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 780, 4))) = v43 + int32(1)
			v48 = int32(-1)
			v49 = v43
		}
	}
	v51 = int32(16)
	v54 = int32(-16711936)
	v56 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4))) = int32(base.Ui32((v48^base.I32_rotr(v48, v51))&v54)>>(uint(v56)%32)) ^ base.I32_rotr(v48, v56)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4))) = int32(base.Ui32((v49^base.I32_rotr(v49, v51))&v54)>>(uint(v56)%32)) ^ base.I32_rotr(v49, v56)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 1))) = uint8(v5)
	v74 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 57, 2))) = uint16(v74)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 60, 1))) = uint8(v34)
	v78 = int32(base.Ui32(v34) >> (uint(v56) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 59, 1))) = uint8(v78)
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 8))) = v80
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 4)))
	if v82&int32(32768) != 0 {
	} else {
		v86 = l0 + int32(748)
		v88 = v86 & int32(3)
		if v88 == int32(0) {
			v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 748, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v91
			v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 752, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = v93 ^ base.I32_wrap_i64(v80)
			v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 756, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4))) = v97 ^ base.I32_wrap_i64(int64(base.Ui64(v80)>>(uint(int64(32))%64)))
		} else {
			if v88 != 0 {
				v105 = v18 + int32(32)
				if base.B2i32(base.Ui32(v86) < base.Ui32(v18+int32(44)))&base.B2i32(base.Ui32(v105) < base.Ui32(l0+int32(760))) != 0 {
					v241 = v105
					v242 = v86
					v243 = int32(12)
				} else {
					v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
					v230 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8))) = v229 ^ v230
					v241 = v18 + int32(40)
					v242 = l0 + int32(756)
					v243 = int32(4)
				}
				v247 = v243 & int32(3)
				if v247 != 0 {
					v254 = v247
					v255 = v241
					v257 = v242
					for {
						v265 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))))
						v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 1))))
						v267 = v265 ^ v266
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255)), 0, 1))) = uint8(v267)
						v269 = int32(1)
						v270 = v255 + v269
						v272 = v257 + v269
						v274 = v254 - v269
						if v274 != 0 {
							v254 = v274
							v255 = v270
							v257 = v272
							continue
						} else {
							break
						}
						break
					}
					v280 = v270
					v282 = v272
					v283 = v243 & int32(12)
				} else {
					v280 = v241
					v282 = v242
					v283 = v243
				}
				if base.Ui32(v243-int32(1)) < base.Ui32(int32(3)) {
				} else {
					v297 = v280
					v299 = v282
					v300 = v283
					for {
						v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))))
						v308 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 1))))
						v309 = v307 ^ v308
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 0, 1))) = uint8(v309)
						v311 = int32(1)
						v312 = v297 + v311
						v313 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 1))))
						v316 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+v311)), 0, 1))))
						v317 = v313 ^ v316
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v312)), 0, 1))) = uint8(v317)
						v319 = int32(2)
						v320 = v297 + v319
						v321 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))))
						v324 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+v319)), 0, 1))))
						v325 = v321 ^ v324
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320)), 0, 1))) = uint8(v325)
						v327 = int32(3)
						v328 = v297 + v327
						v329 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))))
						v332 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299+v327)), 0, 1))))
						v333 = v329 ^ v332
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 1))) = uint8(v333)
						v335 = int32(4)
						v340 = v300 - v335
						if v340 != 0 {
							v297 = v297 + v335
							v299 = v299 + v335
							v300 = v340
							continue
						} else {
							break
						}
						break
					}
				}
			} else {
				v107 = v18 + int32(32)
				v111 = l0 + int32(760)
				v113 = l0 + int32(752)
				if base.Ui32(v113) < base.Ui32(v111) {
					v115 = v111
				} else {
					v115 = v113
				}
				v116 = v86 ^ int32(-1) + v115
				if base.Ui32(v116) < base.Ui32(int32(76)) {
					v173 = v107
					v175 = v86
					v188 = v173
					v190 = v175
					for {
						v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
						v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = v198 ^ v199
						v202 = int32(4)
						v205 = v190 + v202
						if base.Ui32(v205) < base.Ui32(v111) {
							v188 = v188 + v202
							v190 = v205
							continue
						} else {
							break
						}
						break
					}
				} else {
					v122 = v116&int32(-4) + int32(4)
					if base.B2i32(base.Ui32(v107) < base.Ui32(v86+v122))&base.B2i32(base.Ui32(v86) < base.Ui32(v107+v122)) != 0 {
						v173 = v107
						v175 = v86
						v188 = v173
						v190 = v175
						for {
							v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
							v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = v198 ^ v199
							v202 = int32(4)
							v205 = v190 + v202
							if base.Ui32(v205) < base.Ui32(v111) {
								v188 = v188 + v202
								v190 = v205
								continue
							} else {
								break
							}
							break
						}
					} else {
						v128 = int32(2)
						v131 = int32(base.Ui32(v116)>>(uint(v128)%32)) + int32(1)
						v133 = v131 & int32(2147483644)
						v135 = v133 << (uint(v128) % 32)
						v142 = v107
						v147 = v86
						v151 = v133
						for {
							v153 = int32(0)
							base.Simd_p_fx40(m, v142, v147)
							v160 = int32(16)
							v165 = v151 - int32(4)
							if v165 != 0 {
								v142 = v142 + v160
								v147 = v147 + v160
								v151 = v165
								continue
							} else {
								break
							}
							break
						}
						if v133 == v131 {
						} else {
							v173 = v107 + v135
							v175 = v86 + v135
							v188 = v173
							v190 = v175
							for {
								v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4)))
								v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v188)), 0, 4))) = v198 ^ v199
								v202 = int32(4)
								v205 = v190 + v202
								if base.Ui32(v205) < base.Ui32(v111) {
									v188 = v188 + v202
									v190 = v205
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
			}
		}
	}
	v356 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
	v358 = v18 + int32(32)
	v359 = int32(0)
	v362 = int32(-173)
	if v356 == v359 {
		v375 = v362
	} else {
		if v358 == int32(0) {
			v375 = v362
		} else {
			v367 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 64, 4))) = v367
			v370 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 8)))
			v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 60, 4))) = v371
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 52, 8))) = v370
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 48, 4))) = v359
			v375 = v367
		}
	}
	if v375 != 0 {
		v377 = base.AtomicFence(m)
		base.MemoryFill(m, v18+int32(32), int32(0), int32(12))
		v999 = base.AtomicFence(m)
		v1001 = v375
	} else {
		v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
		v385 = F_wc_Chacha_Process(m, v383, v18, v18, int32(32))
		mBase = m.M
		if v385 != 0 {
			v386 = base.AtomicFence(m)
			base.MemoryFill(m, v18+int32(32), int32(0), int32(12))
			v998 = base.AtomicFence(m)
			v1001 = v385
		} else {
			v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
			v394 = v18 + int32(32)
			v398 = int32(-173)
			if v392 == int32(0) {
				v411 = v398
			} else {
				if v394 == int32(0) {
					v411 = v398
				} else {
					v403 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 64, 4))) = v403
					v406 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 8)))
					v407 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 60, 4))) = v407
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 52, 8))) = v406
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v392)), 48, 4))) = int32(1)
					v411 = v403
				}
			}
			v413 = base.AtomicFence(m)
			if v411 != 0 {
				base.MemoryFill(m, v18+int32(32), int32(0), int32(12))
				v988 = v411
				v990 = base.AtomicFence(m)
				v991, v991__h = 0x0, 0x0
				base.Simd_p_v128_store(m, v18, int32(16), v991, v991__h)
				base.Simd_p_v128_store(m, v18, int32(0), v991, v991__h)
				v997 = base.AtomicFence(m)
				v1001 = v988
			} else {
				base.MemoryFill(m, v18+int32(32), int32(0), int32(12))
				v424 = base.AtomicFence(m)
				v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 4)))
				v426 = F_wc_Chacha_Process(m, v425, l1, l2, v34)
				mBase = m.M
				if v426 != 0 {
					v988 = v426
					v990 = base.AtomicFence(m)
					v991, v991__h = 0x0, 0x0
					base.Simd_p_v128_store(m, v18, int32(16), v991, v991__h)
					base.Simd_p_v128_store(m, v18, int32(0), v991, v991__h)
					v997 = base.AtomicFence(m)
					v1001 = v988
				} else {
					v427 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 809, 1))))
					if v427&int32(128) != 0 {
						v436 = m.G0
						v438 = v436 - int32(16)
						m.G0 = v438
						v440 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
						v441 = l3 - v440
						if v441 < int32(0) {
							v477 = int32(-301)
						} else {
							v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
							v447 = F_wc_Poly1305SetKey(m, v445, v18, int32(32))
							mBase = m.M
							if v447 != 0 {
								v477 = v447
							} else {
								v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
								v450 = F_wc_Poly1305Update(m, v448, v18+int32(48), int32(13))
								mBase = m.M
								if v450 != 0 {
									v477 = v450
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 8, 8))) = int64(0)
									v453 = int32(13)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 8, 1))) = uint8(v453)
									v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
									v456 = int32(8)
									v459 = F_wc_Poly1305Update(m, v455, v438+v456, v456)
									mBase = m.M
									if v459 != 0 {
										v477 = v459
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 8, 8))) = int64(0)
										v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
										v463 = F_wc_Poly1305Update(m, v462, l1, v441)
										mBase = m.M
										if v463 != 0 {
											v477 = v463
										} else {
											v464 = int32(0)
											*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 10, 2))) = uint16(v464)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 8, 1))) = uint8(v441)
											v467 = int32(8)
											v468 = int32(base.Ui32(v441) >> (uint(v467) % 32))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 9, 1))) = uint8(v468)
											v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
											v474 = F_wc_Poly1305Update(m, v470, v438+v467, v467)
											mBase = m.M
											if v474 != 0 {
												v477 = v474
											} else {
												v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
												v476 = F_wc_Poly1305Final(m, v475, v18-int32(-64))
												mBase = m.M
												v477 = v476
											}
										}
									}
								}
							}
						}
						m.G0 = v438 + int32(16)
						if v477 == int32(0) {
							v852 = base.AtomicFence(m)
							if v18&int32(3) == int32(0) {
								v901 = v18
								v902 = int32(32)
							} else {
								v859 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v859)
								v864 = v18 + int32(1)
								if v864&int32(3) == v859 {
									v901 = v864
									v902 = int32(31)
								} else {
									v871 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))) = uint8(v871)
									v876 = v18 + int32(2)
									if v876&int32(3) == v871 {
										v901 = v876
										v902 = int32(30)
									} else {
										v883 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 1))) = uint8(v883)
										v885 = int32(3)
										v888 = v18 + v885
										if v888&v885 == v883 {
											v901 = v888
											v902 = int32(29)
										} else {
											v895 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))) = uint8(v895)
											v901 = v18 + int32(4)
											v902 = int32(28)
										}
									}
								}
							}
							if base.Ui32(int32(4)) <= base.Ui32(v902) {
								v908 = v902 & int32(-4)
								if v908 != 0 {
									base.MemoryFill(m, v901, int32(0), v908)
								} else {
								}
								v914 = v901 + v908
								v915 = v902 & int32(3)
							} else {
								v914 = v901
								v915 = v902
							}
							if v915 == int32(0) {
							} else {
								if v915 == int32(0) {
								} else {
									base.MemoryFill(m, v914, int32(0), v915)
								}
							}
							v923 = base.AtomicFence(m)
							v930, v930__h = base.Simd_p_fx505(m, v18, l1, v34)
							v933 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 747, 1))))
							v935 = v933 + int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 747, 1))) = uint8(v935)
							if v935&int32(255) == v935 {
							} else {
								v940 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 746, 1))))
								v942 = v940 + int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 746, 1))) = uint8(v942)
								if v942&int32(255) == v942 {
								} else {
									v947 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 745, 1))))
									v949 = v947 + int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 745, 1))) = uint8(v949)
									if v949&int32(255) == v949 {
									} else {
										v954 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 1))))
										v956 = v954 + int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 1))) = uint8(v956)
										if v956&int32(255) == v956 {
										} else {
											v961 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 743, 1))))
											v963 = v961 + int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 743, 1))) = uint8(v963)
											if v963&int32(255) == v963 {
											} else {
												v968 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 742, 1))))
												v970 = v968 + int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 742, 1))) = uint8(v970)
												if v970&int32(255) == v970 {
												} else {
													v975 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 741, 1))))
													v977 = v975 + int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 741, 1))) = uint8(v977)
													if v977&int32(255) == v977 {
													} else {
														v982 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 1))))
														v984 = v982 + int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 1))) = uint8(v984)
													}
												}
											}
										}
									}
								}
							}
							v1001 = int32(0)
						} else {
							v486 = base.AtomicFence(m)
							if v18&int32(3) == int32(0) {
								v535 = v18
								v536 = int32(32)
							} else {
								v493 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v493)
								v498 = v18 + int32(1)
								if v498&int32(3) == v493 {
									v535 = v498
									v536 = int32(31)
								} else {
									v505 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))) = uint8(v505)
									v510 = v18 + int32(2)
									if v510&int32(3) == v505 {
										v535 = v510
										v536 = int32(30)
									} else {
										v517 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 1))) = uint8(v517)
										v519 = int32(3)
										v522 = v18 + v519
										if v522&v519 == v517 {
											v535 = v522
											v536 = int32(29)
										} else {
											v529 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))) = uint8(v529)
											v535 = v18 + int32(4)
											v536 = int32(28)
										}
									}
								}
							}
							if base.Ui32(int32(4)) <= base.Ui32(v536) {
								v542 = v536 & int32(-4)
								if v542 != 0 {
									base.MemoryFill(m, v535, int32(0), v542)
								} else {
								}
								v548 = v535 + v542
								v549 = v536 & int32(3)
							} else {
								v548 = v535
								v549 = v536
							}
							if v549 == int32(0) {
							} else {
								if v549 == int32(0) {
								} else {
									base.MemoryFill(m, v548, int32(0), v549)
								}
							}
							v557 = base.AtomicFence(m)
							v1001 = v477
						}
					} else {
						v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
						v565 = int32(-173)
						if v18 == int32(0) {
							v620 = v565
						} else {
							if v562 == int32(0) {
								v620 = v565
							} else {
								v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4))) = v572 & int32(67108863)
								v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 4, 4))) = int32(base.Ui32(v576)>>(uint(int32(2))%32)) & int32(67108611)
								v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 6, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 8, 4))) = int32(base.Ui32(v582)>>(uint(int32(4))%32)) & int32(67092735)
								v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 9, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 12, 4))) = int32(base.Ui32(v588)>>(uint(int32(6))%32)) & int32(66076671)
								v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 12, 4)))
								v595, v595__h = 0x0, 0x0
								base.Simd_p_v128_store(m, v562, int32(20), v595, v595__h)
								v598 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 36, 4))) = v598
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 16, 4))) = int32(base.Ui32(v594)>>(uint(int32(8))%32)) & int32(1048575)
								v606 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 40, 4))) = v606
								v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 44, 4))) = v608
								v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 48, 4))) = v610
								v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 28, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 76, 1))) = uint8(v598)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 56, 4))) = v598
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 52, 4))) = v612
								v620 = v598
							}
						}
						if v620 != 0 {
							v624 = base.AtomicFence(m)
							if v18&int32(3) == int32(0) {
								v673 = v18
								v674 = int32(32)
							} else {
								v631 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v631)
								v636 = v18 + int32(1)
								if v636&int32(3) == v631 {
									v673 = v636
									v674 = int32(31)
								} else {
									v643 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))) = uint8(v643)
									v648 = v18 + int32(2)
									if v648&int32(3) == v643 {
										v673 = v648
										v674 = int32(30)
									} else {
										v655 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 1))) = uint8(v655)
										v657 = int32(3)
										v660 = v18 + v657
										if v660&v657 == v655 {
											v673 = v660
											v674 = int32(29)
										} else {
											v667 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))) = uint8(v667)
											v673 = v18 + int32(4)
											v674 = int32(28)
										}
									}
								}
							}
							if base.Ui32(int32(4)) <= base.Ui32(v674) {
								v680 = v674 & int32(-4)
								if v680 != 0 {
									base.MemoryFill(m, v673, int32(0), v680)
								} else {
								}
								v686 = v673 + v680
								v687 = v674 & int32(3)
							} else {
								v686 = v673
								v687 = v674
							}
							if v687 == int32(0) {
							} else {
								if v687 == int32(0) {
								} else {
									base.MemoryFill(m, v686, int32(0), v687)
								}
							}
							v695 = base.AtomicFence(m)
							v1001 = v620
						} else {
							v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4488, 4)))
							v702 = v18 + int32(48)
							v703 = int32(13)
							v705 = v18 - int32(-64)
							v709 = m.G0
							v711 = v709 - int32(16)
							m.G0 = v711
							v713 = int32(-173)
							if v700 == int32(0) {
								v763 = v713
							} else {
								if l1 == int32(0) {
									v763 = v713
								} else {
									if v705 == int32(0) {
										v763 = v713
									} else {
										if v702 == int32(0) {
											v763 = v713
										} else {
											v726 = F_wc_Poly1305Update(m, v700, v702, v703)
											mBase = m.M
											if v726 != 0 {
												v763 = v726
											} else {
												v727 = int64(0)
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 7, 8))) = v727
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 8))) = v727
												v737 = F_wc_Poly1305Update(m, v700, v711, int32(3))
												mBase = m.M
												if v737 != 0 {
													v763 = v737
												} else {
													v739 = F_wc_Poly1305Update(m, v700, l1, v34)
													mBase = m.M
													if v739 != 0 {
														v763 = v739
													} else {
														if v34 == int32(0) {
															v754 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 12, 4))) = v754
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 8, 4))) = v34
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 4, 4))) = v754
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4))) = v703
															v761 = F_wc_Poly1305Update(m, v700, v711, int32(16))
															mBase = m.M
															if v761 != 0 {
																v763 = v761
															} else {
																v762 = F_wc_Poly1305Final(m, v700, v705)
																mBase = m.M
																v763 = v762
															}
														} else {
															v742 = int64(0)
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 7, 8))) = v742
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 8))) = v742
															v746 = int32(0)
															v749 = (v746 - v34) & int32(15)
															if v749 == v746 {
																v754 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 12, 4))) = v754
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 8, 4))) = v34
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 4, 4))) = v754
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4))) = v703
																v761 = F_wc_Poly1305Update(m, v700, v711, int32(16))
																mBase = m.M
																if v761 != 0 {
																	v763 = v761
																} else {
																	v762 = F_wc_Poly1305Final(m, v700, v705)
																	mBase = m.M
																	v763 = v762
																}
															} else {
																v752 = F_wc_Poly1305Update(m, v700, v711, v749)
																mBase = m.M
																if v752 != 0 {
																	v763 = v752
																} else {
																	v754 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 12, 4))) = v754
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 8, 4))) = v34
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 4, 4))) = v754
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 4))) = v703
																	v761 = F_wc_Poly1305Update(m, v700, v711, int32(16))
																	mBase = m.M
																	if v761 != 0 {
																		v763 = v761
																	} else {
																		v762 = F_wc_Poly1305Final(m, v700, v705)
																		mBase = m.M
																		v763 = v762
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
							m.G0 = v711 + int32(16)
							if v763 == int32(0) {
								v852 = base.AtomicFence(m)
								if v18&int32(3) == int32(0) {
									v901 = v18
									v902 = int32(32)
								} else {
									v859 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v859)
									v864 = v18 + int32(1)
									if v864&int32(3) == v859 {
										v901 = v864
										v902 = int32(31)
									} else {
										v871 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))) = uint8(v871)
										v876 = v18 + int32(2)
										if v876&int32(3) == v871 {
											v901 = v876
											v902 = int32(30)
										} else {
											v883 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 1))) = uint8(v883)
											v885 = int32(3)
											v888 = v18 + v885
											if v888&v885 == v883 {
												v901 = v888
												v902 = int32(29)
											} else {
												v895 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))) = uint8(v895)
												v901 = v18 + int32(4)
												v902 = int32(28)
											}
										}
									}
								}
								if base.Ui32(int32(4)) <= base.Ui32(v902) {
									v908 = v902 & int32(-4)
									if v908 != 0 {
										base.MemoryFill(m, v901, int32(0), v908)
									} else {
									}
									v914 = v901 + v908
									v915 = v902 & int32(3)
								} else {
									v914 = v901
									v915 = v902
								}
								if v915 == int32(0) {
								} else {
									if v915 == int32(0) {
									} else {
										base.MemoryFill(m, v914, int32(0), v915)
									}
								}
								v923 = base.AtomicFence(m)
								v930, v930__h = base.Simd_p_fx505(m, v18, l1, v34)
								v933 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 747, 1))))
								v935 = v933 + int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 747, 1))) = uint8(v935)
								if v935&int32(255) == v935 {
								} else {
									v940 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 746, 1))))
									v942 = v940 + int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 746, 1))) = uint8(v942)
									if v942&int32(255) == v942 {
									} else {
										v947 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 745, 1))))
										v949 = v947 + int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 745, 1))) = uint8(v949)
										if v949&int32(255) == v949 {
										} else {
											v954 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 1))))
											v956 = v954 + int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 1))) = uint8(v956)
											if v956&int32(255) == v956 {
											} else {
												v961 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 743, 1))))
												v963 = v961 + int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 743, 1))) = uint8(v963)
												if v963&int32(255) == v963 {
												} else {
													v968 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 742, 1))))
													v970 = v968 + int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 742, 1))) = uint8(v970)
													if v970&int32(255) == v970 {
													} else {
														v975 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 741, 1))))
														v977 = v975 + int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 741, 1))) = uint8(v977)
														if v977&int32(255) == v977 {
														} else {
															v982 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 1))))
															v984 = v982 + int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 740, 1))) = uint8(v984)
														}
													}
												}
											}
										}
									}
								}
								v1001 = int32(0)
							} else {
								v772 = base.AtomicFence(m)
								if v18&int32(3) == int32(0) {
									v821 = v18
									v822 = int32(32)
								} else {
									v779 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))) = uint8(v779)
									v784 = v18 + int32(1)
									if v784&int32(3) == v779 {
										v821 = v784
										v822 = int32(31)
									} else {
										v791 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1, 1))) = uint8(v791)
										v796 = v18 + int32(2)
										if v796&int32(3) == v791 {
											v821 = v796
											v822 = int32(30)
										} else {
											v803 = int32(0)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 2, 1))) = uint8(v803)
											v805 = int32(3)
											v808 = v18 + v805
											if v808&v805 == v803 {
												v821 = v808
												v822 = int32(29)
											} else {
												v815 = int32(0)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 3, 1))) = uint8(v815)
												v821 = v18 + int32(4)
												v822 = int32(28)
											}
										}
									}
								}
								if base.Ui32(int32(4)) <= base.Ui32(v822) {
									v828 = v822 & int32(-4)
									if v828 != 0 {
										base.MemoryFill(m, v821, int32(0), v828)
									} else {
									}
									v834 = v821 + v828
									v835 = v822 & int32(3)
								} else {
									v834 = v821
									v835 = v822
								}
								if v835 == int32(0) {
								} else {
									if v835 == int32(0) {
									} else {
										base.MemoryFill(m, v834, int32(0), v835)
									}
								}
								v843 = base.AtomicFence(m)
								v1001 = v763
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v18 + int32(80)
	return v1001
}
func F_CompareSuites(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v257 int32
	_ = v257
	var v260 int32
	_ = v260
	var v478 int32
	_ = v478
	var v481 int32
	_ = v481
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v920 int32
	_ = v920
	var v923 int32
	_ = v923
	var v1070 int32
	_ = v1070
	var v1141 int32
	_ = v1141
	var v1357 int32
	_ = v1357
	var v1360 int32
	_ = v1360
	var v1578 int32
	_ = v1578
	var v1591 int32
	_ = v1591
	var v1594 int32
	_ = v1594
	var v1597 int32
	_ = v1597
	var v1600 int32
	_ = v1600
	var v1603 int32
	_ = v1603
	var v1608 int32
	_ = v1608
	var v1615 int32
	_ = v1615
	var v1618 int32
	_ = v1618
	var v1621 int32
	_ = v1621
	var v1627 int32
	_ = v1627
	var v1637 int32
	_ = v1637
	var v1640 int32
	_ = v1640
	var v1642 int32
	_ = v1642
	var v1645 int32
	_ = v1645
	var v1658 int32
	_ = v1658
	var v1659 int32
	_ = v1659
	var v1660 int32
	_ = v1660
	var v1663 int32
	_ = v1663
	var v1666 int32
	_ = v1666
	var v1669 int32
	_ = v1669
	var v1679 int32
	_ = v1679
	var v1682 int32
	_ = v1682
	var v1683 int32
	_ = v1683
	var v1684 int32
	_ = v1684
	var v1689 int32
	_ = v1689
	var v1699 int32
	_ = v1699
	var v1702 int32
	_ = v1702
	var v1705 int32
	_ = v1705
	var v1717 int32
	_ = v1717
	var v1727 int32
	_ = v1727
	var v1730 int32
	_ = v1730
	var v1738 int32
	_ = v1738
	var v1739 int32
	_ = v1739
	var v1740 int32
	_ = v1740
	var v1750 int32
	_ = v1750
	var v1752 int32
	_ = v1752
	var v1755 int32
	_ = v1755
	var v1762 int32
	_ = v1762
	var v1763 int32
	_ = v1763
	var v1772 int32
	_ = v1772
	var v1777 int32
	_ = v1777
	var v1783 int32
	_ = v1783
	var v1795 int32
	_ = v1795
	var v1796 int32
	_ = v1796
	var v1797 int32
	_ = v1797
	var v1806 int32
	_ = v1806
	var v1807 int32
	_ = v1807
	var v1810 int32
	_ = v1810
	var v1819 int32
	_ = v1819
	var v1824 int32
	_ = v1824
	var v1830 int32
	_ = v1830
	var v1841 int32
	_ = v1841
	var v1842 int32
	_ = v1842
	var v1849 int32
	_ = v1849
	var v1861 int32
	_ = v1861
	var v1863 int32
	_ = v1863
	var v1869 int32
	_ = v1869
	v12 = m.G0
	v14 = v12 - int32(16)
	m.G0 = v14
	v16 = int32(-501)
	v17 = l1 + l3
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 1))))
	v19 = l2 + l4
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 1))))
	if v18 != v20 {
		v1869 = v16
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v14 + int32(16)
	return v1869
L2:
	;
	v22 = int32(4)
	v23 = v17 + v22
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
	v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v22)), 1, 1))))
	if v24 != v27 {
		v1869 = v16
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v30 != int32(3) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	switch v18 - int32(192) {
	case 0:
		goto L22
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
		goto L11
	case 12:
		goto L23
	case 16:
		goto L21
	default:
		goto L24
	}
L5:
	;
	if base.Ui32(v29&int32(255)) < base.Ui32(int32(4)) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if v18 == int32(19) {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v39&int32(768) == int32(0) {
		v1869 = v16
		goto L1
	} else {
		goto L8
	}
L8:
	;
	goto L4
L9:
	;
	if v257&int32(1) != 0 {
		goto L106
	} else {
		goto L107
	}
L10:
	;
	goto L9
L11:
	;
	v257 = int32(0)
	goto L10
L12:
	;
	v257 = int32(35)
	goto L10
L13:
	;
	goto L105
L14:
	;
	goto L104
L15:
	;
	goto L103
L16:
	;
	goto L102
L17:
	;
	goto L101
L18:
	;
	goto L100
L19:
	;
	switch v24 - int32(1) {
	case 0, 1, 58:
		goto L83
	default:
		v257 = int32(0)
		goto L10
	case 9:
		goto L88
	case 21:
		goto L77
	case 46:
		goto L87
	case 50:
		goto L80
	case 52:
		goto L85
	case 56:
		goto L79
	case 59:
		goto L86
	case 60:
		goto L84
	case 102:
		goto L82
	case 106:
		goto L81
	case 155, 156:
		goto L78
	case 157, 158:
		goto L13
	}
L20:
	;
	v257 = int32(0) & base.B2i32(base.Ui32((v24-int32(1))&int32(255)) < base.Ui32(int32(5)))
	goto L10
L21:
	;
	if v24 != int32(1) {
		goto L73
	} else {
		goto L74
	}
L22:
	;
	switch v24 - int32(3) {
	case 0:
		goto L52
	case 1:
		goto L48
	case 2:
		goto L46
	case 3:
		goto L34
	default:
		v257 = int32(0)
		goto L10
	case 5:
		goto L53
	case 6:
		goto L49
	case 7:
		goto L47
	case 10:
		goto L54
	case 11:
		goto L56
	case 12:
		goto L50
	case 15:
		goto L55
	case 16:
		goto L57
	case 17:
		goto L51
	case 32, 33:
		goto L36
	case 34, 35:
		goto L35
	case 36, 37:
		goto L39
	case 38, 39:
		goto L38
	case 40:
		goto L45
	case 41:
		goto L44
	case 42:
		goto L43
	case 43:
		goto L42
	case 44:
		goto L41
	case 45:
		goto L40
	case 46:
		goto L15
	case 47:
		goto L14
	case 52:
		goto L32
	case 55:
		goto L33
	case 169, 171, 172:
		goto L37
	}
L23:
	;
	switch v24 - int32(168) {
	case 0:
		goto L30
	case 1:
		goto L29
	case 2:
		goto L18
	case 3:
		goto L25
	case 4:
		goto L26
	case 5:
		goto L16
	default:
		goto L31
	}
L24:
	;
	switch v18 {
	case 0:
		goto L19
	default:
		goto L11
	case 19:
		goto L20
	}
L25:
	;
	v257 = int32(0)
	goto L10
L26:
	;
	v257 = int32(0)
	goto L10
L27:
	;
	v257 = int32(0)
	goto L10
L28:
	;
	v257 = int32(1)
	goto L10
L29:
	;
	v257 = int32(0)
	goto L10
L30:
	;
	v257 = int32(1)
	goto L10
L31:
	;
	switch v24 - int32(19) {
	case 0:
		goto L28
	case 1:
		goto L27
	case 2:
		goto L17
	default:
		v257 = int32(0)
		goto L10
	}
L32:
	;
	goto L11
L33:
	;
	goto L11
L34:
	;
	goto L11
L35:
	;
	goto L11
L36:
	;
	goto L11
L37:
	;
	v257 = int32(0)
	goto L10
L38:
	;
	v257 = int32(0)
	goto L10
L39:
	;
	goto L67
L40:
	;
	v257 = int32(1)
	goto L10
L41:
	;
	v257 = int32(1)
	goto L10
L42:
	;
	v257 = int32(0)
	goto L10
L43:
	;
	v257 = int32(0)
	goto L10
L44:
	;
	v257 = int32(0)
	goto L10
L45:
	;
	v257 = int32(0)
	goto L10
L46:
	;
	goto L11
L47:
	;
	goto L11
L48:
	;
	goto L11
L49:
	;
	goto L11
L50:
	;
	v257 = int32(0)
	goto L10
L51:
	;
	goto L62
L52:
	;
	goto L11
L53:
	;
	goto L11
L54:
	;
	v257 = int32(0)
	goto L10
L55:
	;
	goto L59
L56:
	;
	v257 = int32(0)
	goto L10
L57:
	;
	goto L58
L58:
	;
	v257 = int32(1)
	goto L10
L59:
	;
	v257 = int32(1)
	goto L10
L62:
	;
	v257 = int32(1)
	goto L10
L67:
	;
	v257 = int32(1)
	goto L10
L73:
	;
	v257 = int32(0)
	goto L10
L74:
	;
	goto L75
L75:
	;
	goto L11
L77:
	;
	goto L12
L78:
	;
	v257 = int32(1)
	goto L10
L79:
	;
	goto L98
L80:
	;
	goto L97
L81:
	;
	goto L96
L82:
	;
	goto L95
L83:
	;
	goto L94
L84:
	;
	goto L93
L85:
	;
	goto L92
L86:
	;
	goto L91
L87:
	;
	goto L90
L88:
	;
	goto L89
L89:
	;
	v257 = int32(1)
	goto L10
L90:
	;
	v257 = int32(1)
	goto L10
L91:
	;
	v257 = int32(1)
	goto L10
L92:
	;
	v257 = int32(1)
	goto L10
L93:
	;
	v257 = int32(1)
	goto L10
L94:
	;
	v257 = int32(1)
	goto L10
L95:
	;
	v257 = int32(1)
	goto L10
L96:
	;
	v257 = int32(1)
	goto L10
L97:
	;
	v257 = int32(1)
	goto L10
L98:
	;
	v257 = int32(1)
	goto L10
L100:
	;
	v257 = int32(67)
	goto L10
L101:
	;
	v257 = int32(67)
	goto L10
L102:
	;
	v257 = int32(82)
	goto L10
L103:
	;
	v257 = int32(104)
	goto L10
L104:
	;
	v257 = int32(104)
	goto L10
L105:
	;
	v257 = int32(67)
	goto L10
L106:
	;
	v260 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 807, 1))))
	if v260&int32(16) == int32(0) {
		v1869 = v16
		goto L1
	} else {
		goto L109
	}
L107:
	;
	goto L108
L108:
	;
	switch v18 - int32(192) {
	case 0:
		goto L123
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
		goto L112
	case 12:
		goto L124
	case 16:
		goto L122
	default:
		goto L125
	}
L109:
	;
	goto L108
L110:
	;
	if v478&int32(1) != 0 {
		goto L207
	} else {
		goto L208
	}
L111:
	;
	goto L110
L112:
	;
	v478 = int32(0)
	goto L111
L113:
	;
	v478 = int32(17)
	goto L111
L114:
	;
	goto L206
L115:
	;
	goto L205
L116:
	;
	goto L204
L117:
	;
	goto L203
L118:
	;
	goto L202
L119:
	;
	goto L201
L120:
	;
	switch v24 - int32(1) {
	case 0, 1, 58:
		goto L184
	default:
		v478 = int32(0)
		goto L111
	case 9:
		goto L189
	case 21:
		goto L178
	case 46:
		goto L188
	case 50:
		goto L181
	case 52:
		goto L186
	case 56:
		goto L180
	case 59:
		goto L187
	case 60:
		goto L185
	case 102:
		goto L183
	case 106:
		goto L182
	case 155, 156:
		goto L179
	case 157, 158:
		goto L114
	}
L121:
	;
	v478 = int32(0) & base.B2i32(base.Ui32((v24-int32(1))&int32(255)) < base.Ui32(int32(5)))
	goto L111
L122:
	;
	if v24 != int32(1) {
		goto L174
	} else {
		goto L175
	}
L123:
	;
	switch v24 - int32(3) {
	case 0:
		goto L153
	case 1:
		goto L149
	case 2:
		goto L147
	case 3:
		goto L135
	default:
		v478 = int32(0)
		goto L111
	case 5:
		goto L154
	case 6:
		goto L150
	case 7:
		goto L148
	case 10:
		goto L155
	case 11:
		goto L157
	case 12:
		goto L151
	case 15:
		goto L156
	case 16:
		goto L158
	case 17:
		goto L152
	case 32, 33:
		goto L137
	case 34, 35:
		goto L136
	case 36, 37:
		goto L140
	case 38, 39:
		goto L139
	case 40:
		goto L146
	case 41:
		goto L145
	case 42:
		goto L144
	case 43:
		goto L143
	case 44:
		goto L142
	case 45:
		goto L141
	case 46:
		goto L116
	case 47:
		goto L115
	case 52:
		goto L133
	case 55:
		goto L134
	case 169, 171, 172:
		goto L138
	}
L124:
	;
	switch v24 - int32(168) {
	case 0:
		goto L131
	case 1:
		goto L130
	case 2:
		goto L119
	case 3:
		goto L126
	case 4:
		goto L127
	case 5:
		goto L117
	default:
		goto L132
	}
L125:
	;
	switch v18 {
	case 0:
		goto L120
	default:
		goto L112
	case 19:
		goto L121
	}
L126:
	;
	v478 = int32(0)
	goto L111
L127:
	;
	v478 = int32(0)
	goto L111
L128:
	;
	v478 = int32(0)
	goto L111
L129:
	;
	v478 = int32(0)
	goto L111
L130:
	;
	v478 = int32(0)
	goto L111
L131:
	;
	v478 = int32(0)
	goto L111
L132:
	;
	switch v24 - int32(19) {
	case 0:
		goto L129
	case 1:
		goto L128
	case 2:
		goto L118
	default:
		v478 = int32(0)
		goto L111
	}
L133:
	;
	goto L112
L134:
	;
	goto L112
L135:
	;
	goto L112
L136:
	;
	goto L112
L137:
	;
	goto L112
L138:
	;
	v478 = int32(0)
	goto L111
L139:
	;
	v478 = int32(0)
	goto L111
L140:
	;
	goto L112
L141:
	;
	v478 = int32(0)
	goto L111
L142:
	;
	v478 = int32(0)
	goto L111
L143:
	;
	v478 = int32(0)
	goto L111
L144:
	;
	v478 = int32(0)
	goto L111
L145:
	;
	v478 = int32(0)
	goto L111
L146:
	;
	v478 = int32(0)
	goto L111
L147:
	;
	goto L112
L148:
	;
	goto L112
L149:
	;
	goto L112
L150:
	;
	goto L112
L151:
	;
	v478 = int32(0)
	goto L111
L152:
	;
	goto L112
L153:
	;
	goto L112
L154:
	;
	goto L112
L155:
	;
	v478 = int32(0)
	goto L111
L156:
	;
	goto L112
L157:
	;
	v478 = int32(0)
	goto L111
L158:
	;
	goto L112
L174:
	;
	v478 = int32(0)
	goto L111
L175:
	;
	goto L176
L176:
	;
	goto L112
L178:
	;
	goto L113
L179:
	;
	v478 = int32(0)
	goto L111
L180:
	;
	goto L199
L181:
	;
	goto L198
L182:
	;
	goto L197
L183:
	;
	goto L196
L184:
	;
	goto L112
L185:
	;
	goto L112
L186:
	;
	goto L112
L187:
	;
	goto L112
L188:
	;
	goto L112
L189:
	;
	goto L112
L196:
	;
	v478 = int32(1)
	goto L111
L197:
	;
	v478 = int32(1)
	goto L111
L198:
	;
	v478 = int32(1)
	goto L111
L199:
	;
	v478 = int32(1)
	goto L111
L201:
	;
	v478 = int32(33)
	goto L111
L202:
	;
	v478 = int32(33)
	goto L111
L203:
	;
	v478 = int32(41)
	goto L111
L204:
	;
	v478 = int32(52)
	goto L111
L205:
	;
	v478 = int32(52)
	goto L111
L206:
	;
	v478 = int32(33)
	goto L111
L207:
	;
	v481 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 807, 1))))
	if v481&int32(64) == int32(0) {
		v1869 = v16
		goto L1
	} else {
		goto L210
	}
L208:
	;
	goto L209
L209:
	;
	switch v18 - int32(192) {
	case 0:
		goto L224
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
		goto L213
	case 12:
		goto L225
	case 16:
		goto L223
	default:
		goto L226
	}
L210:
	;
	goto L209
L211:
	;
	if v699&int32(1) != 0 {
		goto L308
	} else {
		goto L309
	}
L212:
	;
	goto L211
L213:
	;
	v699 = int32(0)
	goto L212
L214:
	;
	v699 = int32(8)
	goto L212
L215:
	;
	goto L307
L216:
	;
	goto L306
L217:
	;
	goto L305
L218:
	;
	goto L304
L219:
	;
	goto L303
L220:
	;
	goto L302
L221:
	;
	switch v24 - int32(1) {
	case 0, 1, 58:
		goto L285
	default:
		v699 = int32(0)
		goto L212
	case 9:
		goto L290
	case 21:
		goto L279
	case 46:
		goto L289
	case 50:
		goto L282
	case 52:
		goto L287
	case 56:
		goto L281
	case 59:
		goto L288
	case 60:
		goto L286
	case 102:
		goto L284
	case 106:
		goto L283
	case 155, 156:
		goto L280
	case 157, 158:
		goto L215
	}
L222:
	;
	v699 = int32(0) & base.B2i32(base.Ui32((v24-int32(1))&int32(255)) < base.Ui32(int32(5)))
	goto L212
L223:
	;
	if v24 != int32(1) {
		goto L275
	} else {
		goto L276
	}
L224:
	;
	switch v24 - int32(3) {
	case 0:
		goto L254
	case 1:
		goto L250
	case 2:
		goto L248
	case 3:
		goto L236
	default:
		v699 = int32(0)
		goto L212
	case 5:
		goto L255
	case 6:
		goto L251
	case 7:
		goto L249
	case 10:
		goto L256
	case 11:
		goto L258
	case 12:
		goto L252
	case 15:
		goto L257
	case 16:
		goto L259
	case 17:
		goto L253
	case 32, 33:
		goto L238
	case 34, 35:
		goto L237
	case 36, 37:
		goto L241
	case 38, 39:
		goto L240
	case 40:
		goto L247
	case 41:
		goto L246
	case 42:
		goto L245
	case 43:
		goto L244
	case 44:
		goto L243
	case 45:
		goto L242
	case 46:
		goto L217
	case 47:
		goto L216
	case 52:
		goto L234
	case 55:
		goto L235
	case 169, 171, 172:
		goto L239
	}
L225:
	;
	switch v24 - int32(168) {
	case 0:
		goto L232
	case 1:
		goto L231
	case 2:
		goto L220
	case 3:
		goto L227
	case 4:
		goto L228
	case 5:
		goto L218
	default:
		goto L233
	}
L226:
	;
	switch v18 {
	case 0:
		goto L221
	default:
		goto L213
	case 19:
		goto L222
	}
L227:
	;
	v699 = int32(0)
	goto L212
L228:
	;
	v699 = int32(0)
	goto L212
L229:
	;
	v699 = int32(1)
	goto L212
L230:
	;
	v699 = int32(0)
	goto L212
L231:
	;
	v699 = int32(1)
	goto L212
L232:
	;
	v699 = int32(0)
	goto L212
L233:
	;
	switch v24 - int32(19) {
	case 0:
		goto L230
	case 1:
		goto L229
	case 2:
		goto L219
	default:
		v699 = int32(0)
		goto L212
	}
L234:
	;
	goto L213
L235:
	;
	goto L213
L236:
	;
	goto L272
L237:
	;
	goto L271
L238:
	;
	goto L270
L239:
	;
	v699 = int32(1)
	goto L212
L240:
	;
	v699 = int32(0)
	goto L212
L241:
	;
	goto L213
L242:
	;
	v699 = int32(0)
	goto L212
L243:
	;
	v699 = int32(0)
	goto L212
L244:
	;
	v699 = int32(0)
	goto L212
L245:
	;
	v699 = int32(0)
	goto L212
L246:
	;
	v699 = int32(1)
	goto L212
L247:
	;
	v699 = int32(1)
	goto L212
L248:
	;
	goto L213
L249:
	;
	goto L267
L250:
	;
	goto L213
L251:
	;
	goto L265
L252:
	;
	v699 = int32(0)
	goto L212
L253:
	;
	goto L213
L254:
	;
	goto L213
L255:
	;
	goto L262
L256:
	;
	v699 = int32(0)
	goto L212
L257:
	;
	goto L213
L258:
	;
	v699 = int32(0)
	goto L212
L259:
	;
	goto L213
L262:
	;
	v699 = int32(1)
	goto L212
L265:
	;
	v699 = int32(1)
	goto L212
L267:
	;
	v699 = int32(1)
	goto L212
L270:
	;
	v699 = int32(1)
	goto L212
L271:
	;
	v699 = int32(1)
	goto L212
L272:
	;
	v699 = int32(1)
	goto L212
L275:
	;
	v699 = int32(0)
	goto L212
L276:
	;
	goto L277
L277:
	;
	goto L213
L279:
	;
	goto L214
L280:
	;
	v699 = int32(0)
	goto L212
L281:
	;
	goto L213
L282:
	;
	goto L213
L283:
	;
	goto L213
L284:
	;
	goto L213
L285:
	;
	goto L213
L286:
	;
	goto L213
L287:
	;
	goto L213
L288:
	;
	goto L213
L289:
	;
	goto L213
L290:
	;
	goto L213
L302:
	;
	v699 = int32(16)
	goto L212
L303:
	;
	v699 = int32(16)
	goto L212
L304:
	;
	v699 = int32(20)
	goto L212
L305:
	;
	v699 = int32(26)
	goto L212
L306:
	;
	v699 = int32(26)
	goto L212
L307:
	;
	v699 = int32(16)
	goto L212
L308:
	;
	v702 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 807, 1))))
	if v702&int32(32) == int32(0) {
		v1869 = v16
		goto L1
	} else {
		goto L311
	}
L309:
	;
	goto L310
L310:
	;
	switch v18 - int32(192) {
	case 0:
		goto L325
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
		goto L314
	case 12:
		goto L326
	case 16:
		goto L324
	default:
		goto L327
	}
L311:
	;
	goto L310
L312:
	;
	if v920&int32(1) != 0 {
		goto L409
	} else {
		goto L410
	}
L313:
	;
	goto L312
L314:
	;
	v920 = int32(0)
	goto L313
L315:
	;
	v920 = int32(4)
	goto L313
L316:
	;
	goto L408
L317:
	;
	goto L407
L318:
	;
	goto L406
L319:
	;
	goto L405
L320:
	;
	goto L404
L321:
	;
	goto L403
L322:
	;
	switch v24 - int32(1) {
	case 0, 1, 58:
		goto L386
	default:
		v920 = int32(0)
		goto L313
	case 9:
		goto L391
	case 21:
		goto L380
	case 46:
		goto L390
	case 50:
		goto L383
	case 52:
		goto L388
	case 56:
		goto L382
	case 59:
		goto L389
	case 60:
		goto L387
	case 102:
		goto L385
	case 106:
		goto L384
	case 155, 156:
		goto L381
	case 157, 158:
		goto L316
	}
L323:
	;
	v920 = int32(0) & base.B2i32(base.Ui32((v24-int32(1))&int32(255)) < base.Ui32(int32(5)))
	goto L313
L324:
	;
	if v24 != int32(1) {
		goto L376
	} else {
		goto L377
	}
L325:
	;
	switch v24 - int32(3) {
	case 0:
		goto L355
	case 1:
		goto L351
	case 2:
		goto L349
	case 3:
		goto L337
	default:
		v920 = int32(0)
		goto L313
	case 5:
		goto L356
	case 6:
		goto L352
	case 7:
		goto L350
	case 10:
		goto L357
	case 11:
		goto L359
	case 12:
		goto L353
	case 15:
		goto L358
	case 16:
		goto L360
	case 17:
		goto L354
	case 32, 33:
		goto L339
	case 34, 35:
		goto L338
	case 36, 37:
		goto L342
	case 38, 39:
		goto L341
	case 40:
		goto L348
	case 41:
		goto L347
	case 42:
		goto L346
	case 43:
		goto L345
	case 44:
		goto L344
	case 45:
		goto L343
	case 46:
		goto L318
	case 47:
		goto L317
	case 52:
		goto L335
	case 55:
		goto L336
	case 169, 171, 172:
		goto L340
	}
L326:
	;
	switch v24 - int32(168) {
	case 0:
		goto L333
	case 1:
		goto L332
	case 2:
		goto L321
	case 3:
		goto L328
	case 4:
		goto L329
	case 5:
		goto L319
	default:
		goto L334
	}
L327:
	;
	switch v18 {
	case 0:
		goto L322
	default:
		goto L314
	case 19:
		goto L323
	}
L328:
	;
	v920 = int32(0)
	goto L313
L329:
	;
	v920 = int32(0)
	goto L313
L330:
	;
	v920 = int32(0)
	goto L313
L331:
	;
	v920 = int32(0)
	goto L313
L332:
	;
	v920 = int32(0)
	goto L313
L333:
	;
	v920 = int32(0)
	goto L313
L334:
	;
	switch v24 - int32(19) {
	case 0:
		goto L331
	case 1:
		goto L330
	case 2:
		goto L320
	default:
		v920 = int32(0)
		goto L313
	}
L335:
	;
	goto L314
L336:
	;
	goto L314
L337:
	;
	goto L314
L338:
	;
	goto L372
L339:
	;
	goto L314
L340:
	;
	v920 = int32(0)
	goto L313
L341:
	;
	v920 = int32(1)
	goto L313
L342:
	;
	goto L314
L343:
	;
	v920 = int32(0)
	goto L313
L344:
	;
	v920 = int32(0)
	goto L313
L345:
	;
	v920 = int32(1)
	goto L313
L346:
	;
	v920 = int32(1)
	goto L313
L347:
	;
	v920 = int32(0)
	goto L313
L348:
	;
	v920 = int32(0)
	goto L313
L349:
	;
	goto L369
L350:
	;
	goto L314
L351:
	;
	goto L367
L352:
	;
	goto L314
L353:
	;
	v920 = int32(1)
	goto L313
L354:
	;
	goto L314
L355:
	;
	goto L364
L356:
	;
	goto L314
L357:
	;
	v920 = int32(1)
	goto L313
L358:
	;
	goto L314
L359:
	;
	v920 = int32(1)
	goto L313
L360:
	;
	goto L314
L364:
	;
	v920 = int32(1)
	goto L313
L367:
	;
	v920 = int32(1)
	goto L313
L369:
	;
	v920 = int32(1)
	goto L313
L372:
	;
	v920 = int32(1)
	goto L313
L376:
	;
	v920 = int32(0)
	goto L313
L377:
	;
	goto L378
L378:
	;
	goto L314
L380:
	;
	goto L315
L381:
	;
	v920 = int32(0)
	goto L313
L382:
	;
	goto L314
L383:
	;
	goto L314
L384:
	;
	goto L314
L385:
	;
	goto L314
L386:
	;
	goto L314
L387:
	;
	goto L314
L388:
	;
	goto L314
L389:
	;
	goto L314
L390:
	;
	goto L314
L391:
	;
	goto L314
L403:
	;
	v920 = int32(8)
	goto L313
L404:
	;
	v920 = int32(8)
	goto L313
L405:
	;
	v920 = int32(10)
	goto L313
L406:
	;
	v920 = int32(13)
	goto L313
L407:
	;
	v920 = int32(13)
	goto L313
L408:
	;
	v920 = int32(8)
	goto L313
L409:
	;
	v923 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 808, 1))))
	if v923&int32(1) == int32(0) {
		v1869 = v16
		goto L1
	} else {
		goto L412
	}
L410:
	;
	goto L411
L411:
	;
	switch v18 - int32(192) {
	case 0:
		goto L426
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
		goto L415
	case 12:
		goto L427
	case 16:
		goto L425
	default:
		goto L428
	}
L412:
	;
	goto L411
L413:
	;
	if v1141&int32(1) != 0 {
		v1869 = v16
		goto L1
	} else {
		goto L510
	}
L414:
	;
	goto L413
L415:
	;
	v1141 = int32(0)
	goto L414
L416:
	;
	v1141 = int32(2)
	goto L414
L417:
	;
	goto L509
L418:
	;
	goto L508
L419:
	;
	goto L507
L420:
	;
	goto L506
L421:
	;
	goto L505
L422:
	;
	goto L504
L423:
	;
	switch v24 - int32(1) {
	case 0, 1, 58:
		goto L487
	default:
		v1141 = int32(0)
		goto L414
	case 9:
		goto L492
	case 21:
		goto L481
	case 46:
		goto L491
	case 50:
		goto L484
	case 52:
		goto L489
	case 56:
		goto L483
	case 59:
		goto L490
	case 60:
		goto L488
	case 102:
		goto L486
	case 106:
		goto L485
	case 155, 156:
		goto L482
	case 157, 158:
		goto L417
	}
L424:
	;
	v1141 = int32(0) & base.B2i32(base.Ui32((v24-int32(1))&int32(255)) < base.Ui32(int32(5)))
	goto L414
L425:
	;
	v1070 = int32(1)
	if v24 != v1070 {
		goto L477
	} else {
		goto L478
	}
L426:
	;
	switch v24 - int32(3) {
	case 0:
		goto L456
	case 1:
		goto L452
	case 2:
		goto L450
	case 3:
		goto L438
	default:
		v1141 = int32(0)
		goto L414
	case 5:
		goto L457
	case 6:
		goto L453
	case 7:
		goto L451
	case 10:
		goto L458
	case 11:
		goto L460
	case 12:
		goto L454
	case 15:
		goto L459
	case 16:
		goto L461
	case 17:
		goto L455
	case 32, 33:
		goto L440
	case 34, 35:
		goto L439
	case 36, 37:
		goto L443
	case 38, 39:
		goto L442
	case 40:
		goto L449
	case 41:
		goto L448
	case 42:
		goto L447
	case 43:
		goto L446
	case 44:
		goto L445
	case 45:
		goto L444
	case 46:
		goto L419
	case 47:
		goto L418
	case 52:
		goto L436
	case 55:
		goto L437
	case 169, 171, 172:
		goto L441
	}
L427:
	;
	switch v24 - int32(168) {
	case 0:
		goto L434
	case 1:
		goto L433
	case 2:
		goto L422
	case 3:
		goto L429
	case 4:
		goto L430
	case 5:
		goto L420
	default:
		goto L435
	}
L428:
	;
	switch v18 {
	case 0:
		goto L423
	default:
		goto L415
	case 19:
		goto L424
	}
L429:
	;
	v1141 = int32(1)
	goto L414
L430:
	;
	v1141 = int32(1)
	goto L414
L431:
	;
	v1141 = int32(0)
	goto L414
L432:
	;
	v1141 = int32(0)
	goto L414
L433:
	;
	v1141 = int32(0)
	goto L414
L434:
	;
	v1141 = int32(0)
	goto L414
L435:
	;
	switch v24 - int32(19) {
	case 0:
		goto L432
	case 1:
		goto L431
	case 2:
		goto L421
	default:
		v1141 = int32(0)
		goto L414
	}
L436:
	;
	goto L476
L437:
	;
	goto L475
L438:
	;
	goto L415
L439:
	;
	goto L415
L440:
	;
	goto L415
L441:
	;
	v1141 = int32(0)
	goto L414
L442:
	;
	v1141 = int32(0)
	goto L414
L443:
	;
	goto L415
L444:
	;
	v1141 = int32(0)
	goto L414
L445:
	;
	v1141 = int32(0)
	goto L414
L446:
	;
	v1141 = int32(0)
	goto L414
L447:
	;
	v1141 = int32(0)
	goto L414
L448:
	;
	v1141 = int32(0)
	goto L414
L449:
	;
	v1141 = int32(0)
	goto L414
L450:
	;
	goto L415
L451:
	;
	goto L415
L452:
	;
	goto L415
L453:
	;
	goto L415
L454:
	;
	v1141 = int32(0)
	goto L414
L455:
	;
	goto L415
L456:
	;
	goto L415
L457:
	;
	goto L415
L458:
	;
	v1141 = int32(0)
	goto L414
L459:
	;
	goto L415
L460:
	;
	v1141 = int32(0)
	goto L414
L461:
	;
	goto L415
L475:
	;
	v1141 = int32(1)
	goto L414
L476:
	;
	v1141 = int32(1)
	goto L414
L477:
	;
	v1141 = int32(0)
	goto L414
L478:
	;
	goto L479
L479:
	;
	goto L480
L480:
	;
	v1141 = v1070
	goto L414
L481:
	;
	goto L416
L482:
	;
	v1141 = int32(0)
	goto L414
L483:
	;
	goto L415
L484:
	;
	goto L415
L485:
	;
	goto L415
L486:
	;
	goto L415
L487:
	;
	goto L415
L488:
	;
	goto L415
L489:
	;
	goto L415
L490:
	;
	goto L415
L491:
	;
	goto L415
L492:
	;
	goto L415
L504:
	;
	v1141 = int32(4)
	goto L414
L505:
	;
	v1141 = int32(4)
	goto L414
L506:
	;
	v1141 = int32(5)
	goto L414
L507:
	;
	v1141 = int32(6)
	goto L414
L508:
	;
	v1141 = int32(6)
	goto L414
L509:
	;
	v1141 = int32(4)
	goto L414
L510:
	;
	switch v18 - int32(192) {
	case 0:
		goto L524
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
		goto L513
	case 12:
		goto L525
	case 16:
		goto L523
	default:
		goto L526
	}
L511:
	;
	if v1357&int32(1) != 0 {
		goto L608
	} else {
		goto L609
	}
L512:
	;
	goto L511
L513:
	;
	v1357 = int32(0)
	goto L512
L514:
	;
	v1357 = int32(1)
	goto L512
L515:
	;
	goto L607
L516:
	;
	goto L606
L517:
	;
	goto L605
L518:
	;
	goto L604
L519:
	;
	goto L603
L520:
	;
	goto L602
L521:
	;
	switch v24 - int32(1) {
	case 0, 1, 58:
		goto L585
	default:
		v1357 = int32(0)
		goto L512
	case 9:
		goto L590
	case 21:
		goto L579
	case 46:
		goto L589
	case 50:
		goto L582
	case 52:
		goto L587
	case 56:
		goto L581
	case 59:
		goto L588
	case 60:
		goto L586
	case 102:
		goto L584
	case 106:
		goto L583
	case 155, 156:
		goto L580
	case 157, 158:
		goto L515
	}
L522:
	;
	v1357 = int32(0) & base.B2i32(base.Ui32((v24-int32(1))&int32(255)) < base.Ui32(int32(5)))
	goto L512
L523:
	;
	if v24 != int32(1) {
		goto L575
	} else {
		goto L576
	}
L524:
	;
	switch v24 - int32(3) {
	case 0:
		goto L554
	case 1:
		goto L550
	case 2:
		goto L548
	case 3:
		goto L536
	default:
		v1357 = int32(0)
		goto L512
	case 5:
		goto L555
	case 6:
		goto L551
	case 7:
		goto L549
	case 10:
		goto L556
	case 11:
		goto L558
	case 12:
		goto L552
	case 15:
		goto L557
	case 16:
		goto L559
	case 17:
		goto L553
	case 32, 33:
		goto L538
	case 34, 35:
		goto L537
	case 36, 37:
		goto L541
	case 38, 39:
		goto L540
	case 40:
		goto L547
	case 41:
		goto L546
	case 42:
		goto L545
	case 43:
		goto L544
	case 44:
		goto L543
	case 45:
		goto L542
	case 46:
		goto L517
	case 47:
		goto L516
	case 52:
		goto L534
	case 55:
		goto L535
	case 169, 171, 172:
		goto L539
	}
L525:
	;
	switch v24 - int32(168) {
	case 0:
		goto L532
	case 1:
		goto L531
	case 2:
		goto L520
	case 3:
		goto L527
	case 4:
		goto L528
	case 5:
		goto L518
	default:
		goto L533
	}
L526:
	;
	switch v18 {
	case 0:
		goto L521
	default:
		goto L513
	case 19:
		goto L522
	}
L527:
	;
	v1357 = int32(0)
	goto L512
L528:
	;
	v1357 = int32(0)
	goto L512
L529:
	;
	v1357 = int32(0)
	goto L512
L530:
	;
	v1357 = int32(0)
	goto L512
L531:
	;
	v1357 = int32(0)
	goto L512
L532:
	;
	v1357 = int32(0)
	goto L512
L533:
	;
	switch v24 - int32(19) {
	case 0:
		goto L530
	case 1:
		goto L529
	case 2:
		goto L519
	default:
		v1357 = int32(0)
		goto L512
	}
L534:
	;
	goto L513
L535:
	;
	goto L513
L536:
	;
	goto L513
L537:
	;
	goto L513
L538:
	;
	goto L513
L539:
	;
	v1357 = int32(0)
	goto L512
L540:
	;
	v1357 = int32(1)
	goto L512
L541:
	;
	goto L513
L542:
	;
	v1357 = int32(0)
	goto L512
L543:
	;
	v1357 = int32(0)
	goto L512
L544:
	;
	v1357 = int32(0)
	goto L512
L545:
	;
	v1357 = int32(0)
	goto L512
L546:
	;
	v1357 = int32(0)
	goto L512
L547:
	;
	v1357 = int32(0)
	goto L512
L548:
	;
	goto L513
L549:
	;
	goto L513
L550:
	;
	goto L513
L551:
	;
	goto L513
L552:
	;
	v1357 = int32(1)
	goto L512
L553:
	;
	goto L513
L554:
	;
	goto L513
L555:
	;
	goto L513
L556:
	;
	v1357 = int32(1)
	goto L512
L557:
	;
	goto L513
L558:
	;
	v1357 = int32(1)
	goto L512
L559:
	;
	goto L513
L575:
	;
	v1357 = int32(0)
	goto L512
L576:
	;
	goto L577
L577:
	;
	goto L513
L579:
	;
	goto L514
L580:
	;
	v1357 = int32(0)
	goto L512
L581:
	;
	goto L513
L582:
	;
	goto L513
L583:
	;
	goto L513
L584:
	;
	goto L513
L585:
	;
	goto L513
L586:
	;
	goto L513
L587:
	;
	goto L513
L588:
	;
	goto L513
L589:
	;
	goto L513
L590:
	;
	goto L513
L602:
	;
	v1357 = int32(2)
	goto L512
L603:
	;
	v1357 = int32(2)
	goto L512
L604:
	;
	v1357 = int32(2)
	goto L512
L605:
	;
	v1357 = int32(3)
	goto L512
L606:
	;
	v1357 = int32(3)
	goto L512
L607:
	;
	v1357 = int32(2)
	goto L512
L608:
	;
	v1360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
	if v1360&int32(-2147482880) == int32(-2147483648) {
		v1869 = v16
		goto L1
	} else {
		goto L611
	}
L609:
	;
	goto L610
L610:
	;
	switch v18 - int32(192) {
	case 0:
		goto L625
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
		goto L614
	case 12:
		goto L626
	case 16:
		goto L624
	default:
		goto L627
	}
L611:
	;
	goto L610
L612:
	;
	if v30 != int32(3) {
		goto L709
	} else {
		goto L710
	}
L613:
	;
	goto L612
L614:
	;
	v1578 = int32(0)
	goto L613
L616:
	;
	goto L708
L617:
	;
	goto L707
L618:
	;
	goto L706
L619:
	;
	goto L705
L620:
	;
	goto L704
L621:
	;
	goto L703
L622:
	;
	switch v24 - int32(1) {
	case 0, 1, 58:
		goto L686
	default:
		v1578 = int32(0)
		goto L613
	case 9:
		goto L691
	case 21:
		goto L680
	case 46:
		goto L690
	case 50:
		goto L683
	case 52:
		goto L688
	case 56:
		goto L682
	case 59:
		goto L689
	case 60:
		goto L687
	case 102:
		goto L685
	case 106:
		goto L684
	case 155, 156:
		goto L681
	case 157, 158:
		goto L616
	}
L623:
	;
	v1578 = int32(1) & base.B2i32(base.Ui32((v24-int32(1))&int32(255)) < base.Ui32(int32(5)))
	goto L613
L624:
	;
	if v24 != int32(1) {
		goto L676
	} else {
		goto L677
	}
L625:
	;
	switch v24 - int32(3) {
	case 0:
		goto L655
	case 1:
		goto L651
	case 2:
		goto L649
	case 3:
		goto L637
	default:
		v1578 = int32(0)
		goto L613
	case 5:
		goto L656
	case 6:
		goto L652
	case 7:
		goto L650
	case 10:
		goto L657
	case 11:
		goto L659
	case 12:
		goto L653
	case 15:
		goto L658
	case 16:
		goto L660
	case 17:
		goto L654
	case 32, 33:
		goto L639
	case 34, 35:
		goto L638
	case 36, 37:
		goto L642
	case 38, 39:
		goto L641
	case 40:
		goto L648
	case 41:
		goto L647
	case 42:
		goto L646
	case 43:
		goto L645
	case 44:
		goto L644
	case 45:
		goto L643
	case 46:
		goto L618
	case 47:
		goto L617
	case 52:
		goto L635
	case 55:
		goto L636
	case 169, 171, 172:
		goto L640
	}
L626:
	;
	switch v24 - int32(168) {
	case 0:
		goto L633
	case 1:
		goto L632
	case 2:
		goto L621
	case 3:
		goto L628
	case 4:
		goto L629
	case 5:
		goto L619
	default:
		goto L634
	}
L627:
	;
	switch v18 {
	case 0:
		goto L622
	default:
		goto L614
	case 19:
		goto L623
	}
L628:
	;
	v1578 = int32(1)
	goto L613
L629:
	;
	v1578 = int32(1)
	goto L613
L630:
	;
	v1578 = int32(1)
	goto L613
L631:
	;
	v1578 = int32(1)
	goto L613
L632:
	;
	v1578 = int32(1)
	goto L613
L633:
	;
	v1578 = int32(1)
	goto L613
L634:
	;
	switch v24 - int32(19) {
	case 0:
		goto L631
	case 1:
		goto L630
	case 2:
		goto L620
	default:
		v1578 = int32(0)
		goto L613
	}
L635:
	;
	goto L614
L636:
	;
	goto L614
L637:
	;
	goto L614
L638:
	;
	goto L614
L639:
	;
	goto L614
L640:
	;
	v1578 = int32(1)
	goto L613
L641:
	;
	v1578 = int32(0)
	goto L613
L642:
	;
	goto L614
L643:
	;
	v1578 = int32(1)
	goto L613
L644:
	;
	v1578 = int32(1)
	goto L613
L645:
	;
	v1578 = int32(1)
	goto L613
L646:
	;
	v1578 = int32(1)
	goto L613
L647:
	;
	v1578 = int32(1)
	goto L613
L648:
	;
	v1578 = int32(1)
	goto L613
L649:
	;
	goto L614
L650:
	;
	goto L614
L651:
	;
	goto L614
L652:
	;
	goto L614
L653:
	;
	v1578 = int32(0)
	goto L613
L654:
	;
	goto L614
L655:
	;
	goto L614
L656:
	;
	goto L614
L657:
	;
	v1578 = int32(0)
	goto L613
L658:
	;
	goto L614
L659:
	;
	v1578 = int32(0)
	goto L613
L660:
	;
	goto L614
L676:
	;
	v1578 = int32(0)
	goto L613
L677:
	;
	goto L678
L678:
	;
	goto L614
L680:
	;
	goto L702
L681:
	;
	v1578 = int32(1)
	goto L613
L682:
	;
	goto L614
L683:
	;
	goto L614
L684:
	;
	goto L614
L685:
	;
	goto L614
L686:
	;
	goto L614
L687:
	;
	goto L614
L688:
	;
	goto L614
L689:
	;
	goto L614
L690:
	;
	goto L614
L691:
	;
	goto L614
L702:
	;
	goto L614
L703:
	;
	v1578 = int32(1)
	goto L613
L704:
	;
	v1578 = int32(1)
	goto L613
L705:
	;
	v1578 = int32(1)
	goto L613
L706:
	;
	v1578 = int32(1)
	goto L613
L707:
	;
	v1578 = int32(1)
	goto L613
L708:
	;
	v1578 = int32(1)
	goto L613
L709:
	;
	v1591 = F_TLSX_ValidateSupportedCurves(m, l0, v18, v24, l5+int32(4))
	mBase = m.M
	if v1591 == int32(0) {
		v1869 = v16
		goto L1
	} else {
		goto L713
	}
L710:
	;
	if v1578&int32(1) == int32(0) {
		goto L709
	} else {
		goto L711
	}
L711:
	;
	if base.Ui32(v29&int32(255)) < base.Ui32(int32(3)) {
		v1869 = v16
		goto L1
	} else {
		goto L712
	}
L712:
	;
	goto L709
L713:
	;
	v1594 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
	if v1594 != int32(3) {
		goto L715
	} else {
		goto L716
	}
L714:
	;
	v1861 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 1))) = uint8(v1861)
	v1863 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 1, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 1, 1))) = uint8(v1863)
	v1869 = int32(0)
	goto L1
L715:
	;
	switch v18 {
	case 0:
		goto L784
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto L714
	case 19:
		v1869 = v16
		goto L1
	default:
		goto L785
	}
L716:
	;
	v1597 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
	if base.Ui32(v1597) < base.Ui32(int32(4)) {
		goto L715
	} else {
		goto L717
	}
L717:
	;
	v1600 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v1600&int32(3) != 0 {
		goto L715
	} else {
		goto L718
	}
L718:
	;
	v1603 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 15, 1))) = uint8(v1603)
	v1608 = v14 + int32(15)
	v1615 = int32(-173)
	if l0 == v1603 {
		v1830 = v1615
		goto L720
	} else {
		goto L721
	}
L719:
	;
	if v1830 == int32(-125) {
		v1869 = v16
		goto L1
	} else {
		goto L778
	}
L720:
	;
	goto L719
L721:
	;
	v1618 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	if v1618&int32(3) != 0 {
		v1830 = v1615
		goto L720
	} else {
		goto L722
	}
L722:
	;
	v1621 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1608)), 0, 1))) = uint8(v1621)
	if l6 == v1621 {
		v1819 = v1603
		goto L723
	} else {
		goto L724
	}
L723:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5+int32(8))), 0, 4))) = v1819
	v1824 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1608)), 0, 1))) = uint8(v1824)
	v1830 = int32(0)
	goto L720
L724:
	;
	v1627 = l6
	goto L725
L725:
	;
	v1637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1627)), 0, 4)))
	if v1637 != int32(51) {
		goto L727
	} else {
		goto L728
	}
L726:
	;
	v1642 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1627)), 12, 1))))
	if v1642 == int32(1) {
		v1830 = int32(-310)
		goto L720
	} else {
		goto L731
	}
L727:
	;
	v1640 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1627)), 16, 4)))
	if v1640 != 0 {
		v1627 = v1640
		goto L725
	} else {
		goto L730
	}
L728:
	;
	goto L729
L729:
	;
	goto L726
L730:
	;
	v1819 = v1603
	goto L723
L731:
	;
	v1645 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1627)), 4, 4)))
	if v1645 == int32(0) {
		v1819 = v1603
		goto L723
	} else {
		goto L732
	}
L732:
	;
	v1658 = v1645
	v1659 = v1603
	v1660 = int32(10)
	goto L733
L733:
	;
	v1663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1658)), 4, 4)))
	if v1663 == int32(0) {
		v1806 = v1659
		v1807 = v1660
		goto L735
	} else {
		goto L736
	}
L734:
	;
	v1819 = v1806
	goto L723
L735:
	;
	v1810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1658)), 36, 4)))
	if v1810 != 0 {
		v1658 = v1810
		v1659 = v1806
		v1660 = v1807
		goto L733
	} else {
		goto L777
	}
L736:
	;
	v1666 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1658)), 0, 2))))
	v1669 = l6
	goto L738
L737:
	;
	v1717 = v1705
	goto L747
L738:
	;
	v1679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669)), 0, 4)))
	if v1679 == int32(10) {
		v1705 = v1669
		goto L737
	} else {
		goto L740
	}
L739:
	;
	v1683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v1684 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1683)), 344, 4)))
	if v1684 == int32(0) {
		v1806 = v1659
		v1807 = v1660
		goto L735
	} else {
		goto L742
	}
L740:
	;
	v1682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1669)), 16, 4)))
	if v1682 != 0 {
		v1669 = v1682
		goto L738
	} else {
		goto L741
	}
L741:
	;
	goto L739
L742:
	;
	v1689 = v1684
	goto L743
L743:
	;
	v1699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1689)), 0, 4)))
	if v1699 == int32(10) {
		v1705 = v1689
		goto L737
	} else {
		goto L745
	}
L744:
	;
	v1806 = v1659
	v1807 = v1660
	goto L735
L745:
	;
	v1702 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1689)), 16, 4)))
	if v1702 != 0 {
		v1689 = v1702
		goto L743
	} else {
		goto L746
	}
L746:
	;
	goto L744
L747:
	;
	v1727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1717)), 4, 4)))
	if v1727 == int32(0) {
		v1806 = v1659
		v1807 = v1660
		goto L735
	} else {
		goto L749
	}
L748:
	;
	if v1666&int32(65280) != int32(256) {
		goto L751
	} else {
		goto L752
	}
L749:
	;
	v1730 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1727)), 0, 2))))
	if v1730 != v1666 {
		v1717 = v1727
		goto L747
	} else {
		goto L750
	}
L750:
	;
	goto L748
L751:
	;
	if base.Ui32(int32(41)) < base.Ui32(v1666) {
		v1806 = v1659
		v1807 = v1660
		goto L735
	} else {
		goto L754
	}
L752:
	;
	v1740 = v1666
	goto L753
L753:
	;
	if v1740 != int32(256) {
		goto L756
	} else {
		goto L757
	}
L754:
	;
	v1738 = F_wolfSSL_curve_is_disabled(m, l0, v1666)
	mBase = m.M
	if v1738 != 0 {
		v1806 = v1659
		v1807 = v1660
		goto L735
	} else {
		goto L755
	}
L755:
	;
	v1739 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1658)), 0, 2))))
	v1740 = v1739
	goto L753
L756:
	;
	if int32(1)<<(uint(v1740)%32)&int32(60817408) != 0 {
		goto L759
	} else {
		goto L760
	}
L757:
	;
	v1752 = int32(1)
	goto L758
L758:
	;
	if v1752 == int32(0) {
		v1806 = v1659
		v1807 = v1660
		goto L735
	} else {
		goto L762
	}
L759:
	;
	v1750 = base.B2i32(base.Ui32(v1740) <= base.Ui32(int32(25)))
	goto L761
L760:
	;
	v1750 = int32(0)
	goto L761
L761:
	;
	v1752 = v1750
	goto L758
L762:
	;
	v1755 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 948, 1))))
	if v1755 == int32(0) {
		goto L764
	} else {
		goto L765
	}
L763:
	;
	v1795 = base.B2i32(v1783 != int32(-1)) & base.B2i32(v1783 < v1660)
	if v1795 != 0 {
		goto L771
	} else {
		goto L772
	}
L764:
	;
	v1783 = int32(0)
	goto L763
L765:
	;
	goto L766
L766:
	;
	v1762 = l0 + int32(928)
	v1763 = int32(0)
	goto L767
L767:
	;
	v1772 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762)), 0, 2))))
	if v1740 == v1772 {
		v1783 = v1763
		goto L763
	} else {
		goto L769
	}
L768:
	;
	v1783 = int32(-1)
	goto L763
L769:
	;
	v1777 = v1763 + int32(1)
	if v1755 != v1777 {
		v1762 = v1762 + int32(2)
		v1763 = v1777
		goto L767
	} else {
		goto L770
	}
L770:
	;
	goto L768
L771:
	;
	v1796 = v1783
	goto L773
L772:
	;
	v1796 = v1660
	goto L773
L773:
	;
	if v1795 != 0 {
		goto L774
	} else {
		goto L775
	}
L774:
	;
	v1797 = v1658
	goto L776
L775:
	;
	v1797 = v1659
	goto L776
L776:
	;
	v1806 = v1797
	v1807 = v1796
	goto L735
L777:
	;
	goto L734
L778:
	;
	v1841 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	if v1841 != 0 {
		goto L779
	} else {
		goto L780
	}
L779:
	;
	if v1830 == int32(0) {
		goto L714
	} else {
		goto L782
	}
L780:
	;
	v1842 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 15, 1))))
	if v1842 == int32(0) {
		goto L779
	} else {
		goto L781
	}
L781:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4))) = int32(1)
	goto L714
L782:
	;
	v1849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4)))
	if v1849 != 0 {
		goto L714
	} else {
		goto L783
	}
L783:
	;
	v1869 = v16
	goto L1
L784:
	;
	if v24&int32(254) == int32(198) {
		v1869 = v16
		goto L1
	} else {
		goto L788
	}
L785:
	;
	if v18 != int32(192) {
		goto L714
	} else {
		goto L786
	}
L786:
	;
	if v24&int32(254) != int32(180) {
		goto L714
	} else {
		goto L787
	}
L787:
	;
	v1869 = v16
	goto L1
L788:
	;
	goto L714
}
func F___clock_gettime(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int64
	_ = v19
	var v20 int64
	_ = v20
	var v21 int64
	_ = v21
	var v25 int64
	_ = v25
	var v30 int32
	_ = v30
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v13 = F___wasi_clock_time_get(m, l0, int64(1), v8+int32(8))
	mBase = m.M
	if v13 != 0 {
		v14 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v13
		v30 = int32(-1)
	} else {
		v17 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v17
		v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 8)))
		v20 = int64(1000000000)
		v21 = base.I64_div_u_s(v19, v20)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v21
		v25 = v19 - v21*v20
		*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = uint32(v25)
		v30 = v17
	}
	m.G0 = v8 + int32(16)
	return v30
}
func F__current_thd(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v1 int32
	_ = v1
	var v4 int32
	_ = v4
	v1 = m.G1
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1+int32(372))), 0, 4)))
	return v4
}
func F_close_cached_file(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24))), 0, 4)))
	if v5 != 0 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
		if int32(0) <= v6 {
			v10 = F_my_close(m, v6, int32(0))
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = int32(-1)
				v14 = F_end_io_cache(m, l0)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4))) = int32(-1)
			v14 = F_end_io_cache(m, l0)
			mBase = m.M
			v15 = m.ExcPending
			if v15 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		return
	}
}
func F_cmdfunc_curves(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	if l0 == int32(0) {
		return int32(0)
	} else {
		if l1 == int32(0) {
			return int32(-3)
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if v13 == int32(0) {
				v30 = int32(-3)
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v31 == int32(0) {
					v39 = v30
					return v39
				} else {
					v36 = F_set_curves_list(m, v31, int32(0), l1, int32(1))
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						v39 = v36
						return v39
					}
				}
			} else {
				v17 = int32(1)
				v20 = F_set_curves_list(m, int32(0), v13, l1, v17)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return int32(0)
				} else {
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v24 == int32(0) {
						v39 = v20
						return v39
					} else {
						if v20 == int32(0) {
							v39 = v20
							return v39
						} else {
							v30 = v17
							v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v31 == int32(0) {
								v39 = v30
								return v39
							} else {
								v36 = F_set_curves_list(m, v31, int32(0), l1, int32(1))
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									return int32(0)
								} else {
									v39 = v36
									return v39
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_cmp_sec_link_1(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 4)))
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 8)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 8)))
	return base.B2i32(base.Ui64(v10) < base.Ui64(v7)) - base.B2i32(base.Ui64(v7) < base.Ui64(v10))
}
func F_column_sort_num(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	return v4 - v6
}
func F_compare_timespec(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int64
	_ = v7
	var v8 int64
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	v6 = int32(1)
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	if v8 < v7 {
		v18 = v6
		return v18
	} else {
		if v7 != v8 {
			if v7 < v8 {
				v25 = int32(-1)
			} else {
				v25 = int32(0)
			}
			return v25
		} else {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			if v12 < v11 {
				v18 = v6
			} else {
				if v11 < v12 {
					v17 = int32(-1)
				} else {
					v17 = int32(0)
				}
				v18 = v17
			}
			return v18
		}
	}
}
func F_compile_eclass_nested(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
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
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v165 int32
	_ = v165
	var v168 int32
	_ = v168
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190, v190__h uint64
	_, _ = v190, v190__h
	var v191, v191__h uint64
	_, _ = v191, v191__h
	var v194 int32
	_ = v194
	var v195, v195__h uint64
	_, _ = v195, v195__h
	var v196, v196__h uint64
	_, _ = v196, v196__h
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273, v273__h uint64
	_, _ = v273, v273__h
	var v274, v274__h uint64
	_, _ = v274, v274__h
	var v277 int32
	_ = v277
	var v278, v278__h uint64
	_, _ = v278, v278__h
	var v279, v279__h uint64
	_, _ = v279, v279__h
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v317 int32
	_ = v317
	v7 = int32(0)
	v12 = m.G0
	v14 = v12 + int32(-64)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v18 = v16 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v18
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4))) = v18
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4))) = v22
	v25 = base.B2i32(v20 == int32(-2146566143))
	v31 = F_compile_class_binary_tight(m, l0, l1^v25, v12+int32(-4), v12+int32(-8), l4, l5)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 - int32(-64)
	return v317
L2:
	;
	return int32(0)
L3:
	;
	if v31 == int32(0) {
		v317 = v7
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if base.Ui32(int32(131072)) < base.Ui32(v38+int32(2142961664)) {
		v301 = v37
		goto L5
	} else {
		goto L6
	}
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v301
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v305
	v317 = int32(1)
	goto L1
L6:
	;
	if l1 == v25 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	if l5 != 0 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	if l5 != 0 {
		goto L35
	} else {
		goto L36
	}
L10:
	;
	v51 = v38
	v52 = v37
	goto L13
L11:
	;
	goto L12
L12:
	;
	v93 = v38
	v94 = v37
	goto L24
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4))) = v52 + int32(4)
	v59 = base.B2i32(v51 == int32(-2142896128))
	v66 = F_compile_class_binary_tight(m, l0, v59, v12+int32(-4), v12+int32(-8), v12+int32(-52), l5)
	mBase = m.M
	v67 = m.ExcPending
	if v67 != 0 {
		goto L2
	} else {
		goto L15
	}
L15:
	;
	if v66 == int32(0) {
		v317 = v7
		goto L1
	} else {
		goto L16
	}
L16:
	;
	if v51 == int32(-2142896128) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v73 = int32(1)
	goto L19
L18:
	;
	v73 = int32(3)
	goto L19
L19:
	;
	if v51 == int32(-2142961664) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v76 = int32(2)
	goto L22
L21:
	;
	v76 = v73
	goto L22
L22:
	;
	F_fold_binary(m, v76, l4, v12+int32(-52), l5)
	mBase = m.M
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	if base.Ui32(v81+int32(2142961664)) < base.Ui32(int32(131073)) {
		v51 = v81
		v52 = v80
		goto L13
	} else {
		goto L23
	}
L23:
	;
	v301 = v80
	goto L5
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4))) = v94 + int32(4)
	v101 = base.B2i32(v93 == int32(-2142896128))
	v109 = F_compile_class_binary_tight(m, l0, v101, v12+int32(-4), v12+int32(-8), v12+int32(-52), int32(0))
	mBase = m.M
	v110 = m.ExcPending
	if v110 != 0 {
		goto L2
	} else {
		goto L26
	}
L25:
	;
	v301 = v128
	goto L5
L26:
	;
	if v109 == int32(0) {
		v317 = v7
		goto L1
	} else {
		goto L27
	}
L27:
	;
	if v93 == int32(-2142896128) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	v116 = int32(1)
	goto L30
L29:
	;
	v116 = int32(3)
	goto L30
L30:
	;
	if v93 == int32(-2142961664) {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v119 = int32(2)
	goto L33
L32:
	;
	v119 = v116
	goto L33
L33:
	;
	F_fold_binary(m, v119, l4, v12+int32(-52), int32(0))
	mBase = m.M
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4))) = v124 + v125
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4)))
	if base.Ui32(v129+int32(2142961664)) < base.Ui32(int32(131073)) {
		v93 = v129
		v94 = v128
		goto L24
	} else {
		goto L34
	}
L34:
	;
	goto L25
L35:
	;
	v141 = v38
	v142 = v37
	goto L38
L36:
	;
	goto L37
L37:
	;
	v213 = v38
	v214 = v37
	goto L58
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4))) = v142 + int32(4)
	v156 = F_compile_class_binary_tight(m, l0, base.B2i32(v141 != int32(-2142896128)), v12+int32(-4), v12+int32(-8), v12+int32(-52), l5)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L2
	} else {
		goto L40
	}
L40:
	;
	if v156 == int32(0) {
		v317 = v7
		goto L1
	} else {
		goto L41
	}
L41:
	;
	if v141 == int32(-2142896128) {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v165 = int32(2)
	goto L44
L43:
	;
	v165 = int32(3)
	goto L44
L44:
	;
	if v141 == int32(-2142961664) {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v168 = int32(1)
	goto L47
L46:
	;
	v168 = v165
	goto L47
L47:
	;
	F_fold_binary(m, v168, l4, v12+int32(-52), l5)
	mBase = m.M
	if v141 == int32(-2142830592) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v174 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
	switch v174 {
	case 0:
		goto L53
	default:
		goto L51
	case 6, 7:
		goto L52
	}
L49:
	;
	goto L50
L50:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4)))
	if base.Ui32(v201+int32(2142961664)) < base.Ui32(int32(131073)) {
		v141 = v201
		v142 = v200
		goto L38
	} else {
		goto L57
	}
L51:
	;
	v189 = int32(12)
	v194 = int32(28)
	base.Simd_p_fx543(m, l4)
	goto L50
L52:
	;
	v184 = int32(7)
	if v174 == v184 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v176 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v175 + v176
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v179 + v176
	goto L51
L54:
	;
	v187 = int32(6)
	goto L56
L55:
	;
	v187 = v184
	goto L56
L56:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v187)
	goto L51
L57:
	;
	v301 = v200
	goto L5
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4))) = v214 + int32(4)
	v229 = F_compile_class_binary_tight(m, l0, base.B2i32(v213 != int32(-2142896128)), v12+int32(-4), v12+int32(-8), v12+int32(-52), int32(0))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L2
	} else {
		goto L60
	}
L59:
	;
	v301 = v287
	goto L5
L60:
	;
	if v229 == int32(0) {
		v317 = v7
		goto L1
	} else {
		goto L61
	}
L61:
	;
	if v213 == int32(-2142896128) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v238 = int32(2)
	goto L64
L63:
	;
	v238 = int32(3)
	goto L64
L64:
	;
	if v213 == int32(-2142961664) {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v241 = int32(1)
	goto L67
L66:
	;
	v241 = v238
	goto L67
L67:
	;
	F_fold_binary(m, v241, l4, v12+int32(-52), int32(0))
	mBase = m.M
	if v213 == int32(-2142830592) {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	v248 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))))
	switch v248 {
	case 0:
		goto L74
	default:
		goto L72
	case 6, 7:
		goto L73
	}
L69:
	;
	goto L70
L70:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4))) = v283 + v284
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 0, 4)))
	if base.Ui32(v288+int32(2142961664)) < base.Ui32(int32(131073)) {
		v213 = v288
		v214 = v287
		goto L58
	} else {
		goto L78
	}
L71:
	;
	v272 = int32(12)
	v277 = int32(28)
	base.Simd_p_fx543(m, l4)
	goto L70
L72:
	;
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v267 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 3, 1))))
	v269 = v267 ^ int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v266)), 3, 1))) = uint8(v269)
	goto L71
L73:
	;
	v259 = int32(7)
	if v248 == v259 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	v252 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v249+v250)), 0, 1))) = uint8(v252)
	v254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v254 + int32(1)
	goto L71
L75:
	;
	v262 = int32(6)
	goto L77
L76:
	;
	v262 = v259
	goto L77
L77:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 1))) = uint8(v262)
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v264)), 0, 1))) = uint8(v262)
	goto L71
L78:
	;
	goto L59
}
func F_compress2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	v10 = m.G0
	v12 = v10 + int32(-64)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v15 = int32(-2)
	if l2 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v87
	m.G0 = v12 - int32(-64)
	return v85
L2:
	;
	if l0 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	if l3 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v85 = v15
	v87 = v14
	goto L1
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 48, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 8))) = int64(0)
	v26 = F_deflateInit_(m, v10+int32(-56), l4)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	if v14 == int32(0) {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v85 = v15
	v87 = v14
	goto L1
L8:
	;
	return int32(0)
L9:
	;
	if v26 != 0 {
		v85 = v26
		v87 = int32(0)
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v30 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l2
	v40 = l3
	v43 = v30
	v44 = v14
	goto L11
L11:
	;
	if v43 == int32(0) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v64 != int32(1) {
		goto L27
	} else {
		goto L28
	}
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v44
	v50 = int32(0)
	goto L15
L14:
	;
	v50 = v44
	goto L15
L15:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
	if v53 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	v64 = F_deflate(m, v10+int32(-56), v63)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L8
	} else {
		goto L23
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v40
	v62 = int32(0)
	v63 = int32(4)
	goto L16
L18:
	;
	goto L19
L19:
	;
	if v40 != 0 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v61 = int32(0)
	goto L22
L21:
	;
	v61 = int32(4)
	goto L22
L22:
	;
	v62 = v40
	v63 = v61
	goto L16
L23:
	;
	if v64 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4)))
	v40 = v62
	v43 = v68
	v44 = v50
	goto L11
L25:
	;
	goto L26
L26:
	;
	goto L12
L27:
	;
	v72 = v64
	goto L29
L28:
	;
	v72 = int32(0)
	goto L29
L29:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4)))
	v77 = F_deflateEnd(m, v10+int32(-56))
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L8
	} else {
		goto L30
	}
L30:
	;
	v85 = v72
	v87 = v73 - l0
	goto L1
}
