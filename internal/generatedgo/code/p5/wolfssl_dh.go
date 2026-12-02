package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_DH_compute_key_padded(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	v5 = F__DH_compute_key(m, l0, l1, l2, int32(1))
	return v5
}
func F_wolfSSL_DH_get0_pqg(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	if l0 == int32(0) {
	} else {
		if l1 != 0 {
			v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v7
		} else {
		}
		if l2 != 0 {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v9
		} else {
		}
		if l3 == int32(0) {
		} else {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v13
		}
	}
	return
}
func F_wolfSSL_DH_get_2048_256(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v66 int32
	_ = v66
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v104 int32
	_ = v104
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v150 int64
	_ = v150
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v183 int64
	_ = v183
	var v184 int64
	_ = v184
	var v186 int64
	_ = v186
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int64
	_ = v193
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v250 int32
	_ = v250
	var v256 int32
	_ = v256
	var v261 int32
	_ = v261
	var v269 int32
	_ = v269
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v279 int32
	_ = v279
	var v286 int32
	_ = v286
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v306 int32
	_ = v306
	var v312 int32
	_ = v312
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v335 int32
	_ = v335
	var v352 int32
	_ = v352
	var v357 int32
	_ = v357
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v377 int32
	_ = v377
	var v381 int64
	_ = v381
	var v387 int32
	_ = v387
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v405 int32
	_ = v405
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v411 int32
	_ = v411
	var v414 int64
	_ = v414
	var v415 int64
	_ = v415
	var v417 int64
	_ = v417
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v424 int64
	_ = v424
	var v430 int32
	_ = v430
	var v434 int32
	_ = v434
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v448 int32
	_ = v448
	var v455 int32
	_ = v455
	var v463 int32
	_ = v463
	var v465 int32
	_ = v465
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v477 int32
	_ = v477
	var v481 int32
	_ = v481
	var v487 int32
	_ = v487
	var v492 int32
	_ = v492
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v510 int32
	_ = v510
	var v517 int32
	_ = v517
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v537 int32
	_ = v537
	var v543 int32
	_ = v543
	var v549 int32
	_ = v549
	var v552 int32
	_ = v552
	var v556 int32
	_ = v556
	var v566 int32
	_ = v566
	var v583 int32
	_ = v583
	var v588 int32
	_ = v588
	var v591 int32
	_ = v591
	var v593 int32
	_ = v593
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v599 int32
	_ = v599
	var v604 int32
	_ = v604
	var v608 int32
	_ = v608
	var v612 int64
	_ = v612
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v628 int32
	_ = v628
	var v636 int32
	_ = v636
	var v638 int32
	_ = v638
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v645 int64
	_ = v645
	var v646 int64
	_ = v646
	var v648 int64
	_ = v648
	var v651 int32
	_ = v651
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v655 int64
	_ = v655
	var v661 int32
	_ = v661
	var v665 int32
	_ = v665
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v669 int32
	_ = v669
	var v679 int32
	_ = v679
	var v686 int32
	_ = v686
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v720 int32
	_ = v720
	var v723 int32
	_ = v723
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v737 int32
	_ = v737
	var v741 int32
	_ = v741
	var v747 int32
	_ = v747
	var v752 int32
	_ = v752
	v4 = F_wolfSSL_DH_new(m)
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			v9 = F_wolfSSL_Malloc(m, int32(2068))
			mBase = m.M
			v10 = m.ExcPending
			if v10 != 0 {
				return int32(0)
			} else {
				if v9 != 0 {
					v11 = int32(0)
					base.MemoryFill(m, v9, v11, int32(2068))
					v15 = v9 + int32(8)
					if v15 == v11 {
					} else {
						v19 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))) = uint16(v19)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 8, 4))) = v19
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 1))) = uint8(v19)
						v25 = int32(513)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 2))) = uint16(v25)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v15
					v30 = int32(15919936)
					v38 = m.G0
					v40 = v38 - int32(16)
					v41 = int32(-98)
					if v15 == int32(0) {
						v224 = v41
					} else {
						v48 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 2, 2))))
						if base.Ui32(v48<<(uint(int32(2))%32)) < base.Ui32(int32(256)) {
							v224 = v41
						} else {
							v55 = int32(64)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))) = uint16(v55)
							v66 = int32(259)
							v70 = v9 + int32(16)
							for {
								v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+v66-int32(7))), 0, 4)))
								v81 = int32(8)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = int32(base.Ui32((v75^base.I32_rotr(v75, int32(16)))&int32(-16711936))>>(uint(v81)%32)) ^ base.I32_rotr(v75, v81)
								v87 = int32(4)
								v90 = v66 - v87
								if base.Ui32(int32(6)) < base.Ui32(v90) {
									v66 = v90
									v70 = v70 + v87
									continue
								} else {
									break
								}
								break
							}
							v94 = v90 - int32(4)
							v104 = int32(0)
							if v104 <= v94 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(272)-int32(4))), 0, 4))) = int32(0)
								switch v94 - int32(1) {
								case 0:
									v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919936, 1, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(272)-int32(2))), 0, 1))) = uint8(v126)
								case 1:
									v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919936, 2, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(272)-int32(3))), 0, 1))) = uint8(v121)
									v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919936, 1, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(272)-int32(2))), 0, 1))) = uint8(v126)
								default:
								}
								v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15919936, 0, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(271))), 0, 1))) = uint8(v129)
								v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))))
								v133 = v131
							} else {
								v133 = v55
							}
							v134 = int32(65535)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))) = uint16(v134)
							v137 = v133 & v134
							if v137 == int32(0) {
								v217 = v104
							} else {
								if v133&int32(1) != 0 {
									v142 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))))
									v146 = v137 - int32(1)
									v150 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(16)+v146<<(uint(int32(2))%32))), 0, 4))))
									v156 = v142 & base.I32_wrap_i64(int64(base.Ui64(v150-int64(1))>>(uint(int64(32))%64)))
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))) = uint16(v156)
									v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))))
									v160 = v146
									v161 = v158 + v133
								} else {
									v160 = v137
									v161 = v133
								}
								if v133&int32(65535) == int32(1) {
									v217 = v161
								} else {
									v166 = int32(2)
									v174 = v15 + v160<<(uint(v166)%32)
									v176 = v160 + v166
									v178 = v161
									for {
										v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))))
										v183 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174+int32(4))), 0, 4))))
										v184 = int64(1)
										v186 = int64(32)
										v189 = v180 & base.I32_wrap_i64(int64(base.Ui64(v183-v184)>>(uint(v186)%64)))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))) = uint16(v189)
										v191 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))))
										v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))))
										v193 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4))))
										v199 = v192 & base.I32_wrap_i64(int64(base.Ui64(v193-v184)>>(uint(v186)%64)))
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))) = uint16(v199)
										v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 14, 2))))
										v205 = v203 + (v191 + v178)
										v206 = int32(2)
										v207 = v176 - v206
										if v206 < v207 {
											v174 = v174 - int32(8)
											v176 = v207
											v178 = v205
											continue
										} else {
											break
										}
										break
									}
									v217 = v205
								}
							}
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 2))) = uint16(v217)
							v224 = int32(0)
						}
					}
					if v224 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = v9
						v240 = F_wolfSSL_Malloc(m, int32(2068))
						mBase = m.M
						v241 = m.ExcPending
						if v241 != 0 {
							return int32(0)
						} else {
							if v240 != 0 {
								v242 = int32(0)
								base.MemoryFill(m, v240, v242, int32(2068))
								v246 = v240 + int32(8)
								if v246 == v242 {
								} else {
									v250 = int32(0)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 2))) = uint16(v250)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 8, 4))) = v250
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 4, 1))) = uint8(v250)
									v256 = int32(513)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 2, 2))) = uint16(v256)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 4, 4))) = v246
								v261 = int32(15920192)
								v269 = m.G0
								v271 = v269 - int32(16)
								v272 = int32(-98)
								if v246 == int32(0) {
									v455 = v272
								} else {
									v279 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 2, 2))))
									if base.Ui32(v279<<(uint(int32(2))%32)) < base.Ui32(int32(256)) {
										v455 = v272
									} else {
										v286 = int32(64)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 2))) = uint16(v286)
										v297 = int32(259)
										v301 = v240 + int32(16)
										for {
											v306 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+v297-int32(7))), 0, 4)))
											v312 = int32(8)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 4))) = int32(base.Ui32((v306^base.I32_rotr(v306, int32(16)))&int32(-16711936))>>(uint(v312)%32)) ^ base.I32_rotr(v306, v312)
											v318 = int32(4)
											v321 = v297 - v318
											if base.Ui32(int32(6)) < base.Ui32(v321) {
												v297 = v321
												v301 = v301 + v318
												continue
											} else {
												break
											}
											break
										}
										v325 = v321 - int32(4)
										v335 = int32(0)
										if v335 <= v325 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+int32(272)-int32(4))), 0, 4))) = int32(0)
											switch v325 - int32(1) {
											case 0:
												v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15920192, 1, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+int32(272)-int32(2))), 0, 1))) = uint8(v357)
											case 1:
												v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15920192, 2, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+int32(272)-int32(3))), 0, 1))) = uint8(v352)
												v357 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15920192, 1, 1))))
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+int32(272)-int32(2))), 0, 1))) = uint8(v357)
											default:
											}
											v360 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15920192, 0, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+int32(271))), 0, 1))) = uint8(v360)
											v362 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 2))))
											v364 = v362
										} else {
											v364 = v286
										}
										v365 = int32(65535)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 14, 2))) = uint16(v365)
										v368 = v364 & v365
										if v368 == int32(0) {
											v448 = v335
										} else {
											if v364&int32(1) != 0 {
												v373 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 14, 2))))
												v377 = v368 - int32(1)
												v381 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240+int32(16)+v377<<(uint(int32(2))%32))), 0, 4))))
												v387 = v373 & base.I32_wrap_i64(int64(base.Ui64(v381-int64(1))>>(uint(int64(32))%64)))
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 14, 2))) = uint16(v387)
												v389 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 14, 2))))
												v391 = v377
												v392 = v389 + v364
											} else {
												v391 = v368
												v392 = v364
											}
											if v364&int32(65535) == int32(1) {
												v448 = v392
											} else {
												v397 = int32(2)
												v405 = v246 + v391<<(uint(v397)%32)
												v407 = v391 + v397
												v409 = v392
												for {
													v411 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 14, 2))))
													v414 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405+int32(4))), 0, 4))))
													v415 = int64(1)
													v417 = int64(32)
													v420 = v411 & base.I32_wrap_i64(int64(base.Ui64(v414-v415)>>(uint(v417)%64)))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 14, 2))) = uint16(v420)
													v422 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 14, 2))))
													v423 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 14, 2))))
													v424 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v405)), 0, 4))))
													v430 = v423 & base.I32_wrap_i64(int64(base.Ui64(v424-v415)>>(uint(v417)%64)))
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 14, 2))) = uint16(v430)
													v434 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 14, 2))))
													v436 = v434 + (v422 + v409)
													v437 = int32(2)
													v438 = v407 - v437
													if v437 < v438 {
														v405 = v405 - int32(8)
														v407 = v438
														v409 = v436
														continue
													} else {
														break
													}
													break
												}
												v448 = v436
											}
										}
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 2))) = uint16(v448)
										v455 = int32(0)
									}
								}
								if v455 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = v240
									v471 = F_wolfSSL_Malloc(m, int32(2068))
									mBase = m.M
									v472 = m.ExcPending
									if v472 != 0 {
										return int32(0)
									} else {
										if v471 != 0 {
											v473 = int32(0)
											base.MemoryFill(m, v471, v473, int32(2068))
											v477 = v471 + int32(8)
											if v477 == v473 {
											} else {
												v481 = int32(0)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 2))) = uint16(v481)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 8, 4))) = v481
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 4, 1))) = uint8(v481)
												v487 = int32(513)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 2, 2))) = uint16(v487)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 4, 4))) = v477
											v492 = int32(15920448)
											v500 = m.G0
											v502 = v500 - int32(16)
											v503 = int32(-98)
											if v477 == int32(0) {
												v686 = v503
											} else {
												v510 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 2, 2))))
												if base.Ui32(v510<<(uint(int32(2))%32)) < base.Ui32(int32(32)) {
													v686 = v503
												} else {
													v517 = int32(8)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 2))) = uint16(v517)
													v528 = int32(35)
													v532 = v471 + int32(16)
													for {
														v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492+v528-int32(7))), 0, 4)))
														v543 = int32(8)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 0, 4))) = int32(base.Ui32((v537^base.I32_rotr(v537, int32(16)))&int32(-16711936))>>(uint(v543)%32)) ^ base.I32_rotr(v537, v543)
														v549 = int32(4)
														v552 = v528 - v549
														if base.Ui32(int32(6)) < base.Ui32(v552) {
															v528 = v552
															v532 = v532 + v549
															continue
														} else {
															break
														}
														break
													}
													v556 = v552 - int32(4)
													v566 = int32(0)
													if v566 <= v556 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471+int32(48)-int32(4))), 0, 4))) = int32(0)
														switch v556 - int32(1) {
														case 0:
															v588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15920448, 1, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471+int32(48)-int32(2))), 0, 1))) = uint8(v588)
														case 1:
															v583 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15920448, 2, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471+int32(48)-int32(3))), 0, 1))) = uint8(v583)
															v588 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15920448, 1, 1))))
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471+int32(48)-int32(2))), 0, 1))) = uint8(v588)
														default:
														}
														v591 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 15920448, 0, 1))))
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471+int32(47))), 0, 1))) = uint8(v591)
														v593 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 2))))
														v595 = v593
													} else {
														v595 = v517
													}
													v596 = int32(65535)
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 14, 2))) = uint16(v596)
													v599 = v595 & v596
													if v599 == int32(0) {
														v679 = v566
													} else {
														if v595&int32(1) != 0 {
															v604 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 14, 2))))
															v608 = v599 - int32(1)
															v612 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471+int32(16)+v608<<(uint(int32(2))%32))), 0, 4))))
															v618 = v604 & base.I32_wrap_i64(int64(base.Ui64(v612-int64(1))>>(uint(int64(32))%64)))
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 14, 2))) = uint16(v618)
															v620 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 14, 2))))
															v622 = v608
															v623 = v620 + v595
														} else {
															v622 = v599
															v623 = v595
														}
														if v595&int32(65535) == int32(1) {
															v679 = v623
														} else {
															v628 = int32(2)
															v636 = v477 + v622<<(uint(v628)%32)
															v638 = v622 + v628
															v640 = v623
															for {
																v642 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 14, 2))))
																v645 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636+int32(4))), 0, 4))))
																v646 = int64(1)
																v648 = int64(32)
																v651 = v642 & base.I32_wrap_i64(int64(base.Ui64(v645-v646)>>(uint(v648)%64)))
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 14, 2))) = uint16(v651)
																v653 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 14, 2))))
																v654 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 14, 2))))
																v655 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v636)), 0, 4))))
																v661 = v654 & base.I32_wrap_i64(int64(base.Ui64(v655-v646)>>(uint(v648)%64)))
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 14, 2))) = uint16(v661)
																v665 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 14, 2))))
																v667 = v665 + (v653 + v640)
																v668 = int32(2)
																v669 = v638 - v668
																if v668 < v669 {
																	v636 = v636 - int32(8)
																	v638 = v669
																	v640 = v667
																	continue
																} else {
																	break
																}
																break
															}
															v679 = v667
														}
													}
													*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v477)), 0, 2))) = uint16(v679)
													v686 = int32(0)
												}
											}
											if v686 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4))) = v471
												if v4 == int32(0) {
													v741 = int32(-1)
												} else {
													v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
													if v706 == int32(0) {
														v741 = int32(-1)
													} else {
														v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
														if v709 != 0 {
															v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 20, 4)))
															v712 = F_wc_FreeDhKey(m, v711)
															mBase = m.M
															v713 = int32(-1)
															v714 = F_wc_InitDhKey(m, v711)
															mBase = m.M
															if v714 != 0 {
																v737 = v713
															} else {
																v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
																if v715 == int32(0) {
																	v737 = v713
																} else {
																	if v711 == int32(0) {
																		v737 = v713
																	} else {
																		v720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v715)), 4, 4)))
																		if v720 == int32(0) {
																			v737 = v713
																		} else {
																			v723 = F_sp_copy(m, v720, v711)
																			mBase = m.M
																			if v723 != 0 {
																				v737 = v713
																			} else {
																				v724 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4)))
																				if v724 == int32(0) {
																					v737 = v713
																				} else {
																					v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v724)), 4, 4)))
																					if v727 == int32(0) {
																						v737 = v713
																					} else {
																						v732 = F_sp_copy(m, v727, v711+int32(2060))
																						mBase = m.M
																						if v732 != 0 {
																							v737 = v713
																						} else {
																							v733 = int32(1)
																							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 24, 1))) = uint8(v733)
																							v737 = v733
																						}
																					}
																				}
																			}
																		}
																	}
																}
															}
															v741 = v737
														} else {
															v741 = int32(-1)
														}
													}
												}
												if v741 == int32(1) {
													v752 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 25, 1))) = uint8(v752)
													return v4
												} else {
													F_wolfSSL_DH_free(m, v4)
													mBase = m.M
													v747 = m.ExcPending
													if v747 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												}
											} else {
												v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v471)), 4, 4)))
												F_wolfSSL_Free(m, v471)
												mBase = m.M
												v696 = m.ExcPending
												if v696 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4))) = int32(0)
													F_wolfSSL_DH_free(m, v4)
													mBase = m.M
													v747 = m.ExcPending
													if v747 != 0 {
														return int32(0)
													} else {
														return int32(0)
													}
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 8, 4))) = int32(0)
											F_wolfSSL_DH_free(m, v4)
											mBase = m.M
											v747 = m.ExcPending
											if v747 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										}
									}
								} else {
									v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 4, 4)))
									F_wolfSSL_Free(m, v240)
									mBase = m.M
									v465 = m.ExcPending
									if v465 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = int32(0)
										F_wolfSSL_DH_free(m, v4)
										mBase = m.M
										v747 = m.ExcPending
										if v747 != 0 {
											return int32(0)
										} else {
											return int32(0)
										}
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 4, 4))) = int32(0)
								F_wolfSSL_DH_free(m, v4)
								mBase = m.M
								v747 = m.ExcPending
								if v747 != 0 {
									return int32(0)
								} else {
									return int32(0)
								}
							}
						}
					} else {
						v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
						F_wolfSSL_Free(m, v9)
						mBase = m.M
						v234 = m.ExcPending
						if v234 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(0)
							F_wolfSSL_DH_free(m, v4)
							mBase = m.M
							v747 = m.ExcPending
							if v747 != 0 {
								return int32(0)
							} else {
								return int32(0)
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4))) = int32(0)
					F_wolfSSL_DH_free(m, v4)
					mBase = m.M
					v747 = m.ExcPending
					if v747 != 0 {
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
