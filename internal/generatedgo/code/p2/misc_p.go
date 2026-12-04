package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_PopulateRSAEvpPkeyDer(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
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
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v135 int32
	_ = v135
	var v137 int32
	_ = v137
	var v145 int32
	_ = v145
	var v153 int32
	_ = v153
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v170 int32
	_ = v170
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v231 int32
	_ = v231
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v259 int32
	_ = v259
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v269 int32
	_ = v269
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v314 int32
	_ = v314
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v342 int32
	_ = v342
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v402 int32
	_ = v402
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v415 int32
	_ = v415
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v425 int32
	_ = v425
	var v427 int32
	_ = v427
	var v428 int32
	_ = v428
	var v433 int32
	_ = v433
	var v435 int32
	_ = v435
	var v441 int32
	_ = v441
	var v443 int32
	_ = v443
	var v451 int32
	_ = v451
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v476 int32
	_ = v476
	var v498 int32
	_ = v498
	var v502 int32
	_ = v502
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v544 int32
	_ = v544
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v555 int32
	_ = v555
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v573 int32
	_ = v573
	var v587 int32
	_ = v587
	var v588 int32
	_ = v588
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v603 int32
	_ = v603
	var v607 int32
	_ = v607
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v619 int32
	_ = v619
	var v622 int32
	_ = v622
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v2
	if l0 == v2 {
		v622 = v2
		m.G0 = v10 + int32(16)
		return v622
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
		if v16 == int32(0) {
			v622 = v2
			m.G0 = v10 + int32(16)
			return v622
		} else {
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
			if v19 == int32(0) {
				v622 = v2
				m.G0 = v10 + int32(16)
				return v622
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16488, 4)))
				if v22 == int32(1) {
					v25 = int32(0)
					v30 = m.G0
					v32 = v30 - int32(224)
					m.G0 = v32
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4))) = v25
					v36 = int32(-173)
					if v19 == v25 {
						v100 = v36
						v101 = v25
					} else {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16488, 4)))
						if v41 != int32(1) {
							v100 = v36
							v101 = int32(0)
						} else {
							v45 = v32 + int32(16)
							base.MemoryFill(m, v45, int32(0), int32(200))
							v49 = int32(8)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 72, 1))) = uint8(v49)
							v51 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 52, 1))) = uint8(v51)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 92, 1))) = uint8(v49)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 112, 1))) = uint8(v49)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 132, 1))) = uint8(v49)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 152, 1))) = uint8(v49)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 172, 1))) = uint8(v49)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 192, 1))) = uint8(v49)
							v65 = int32(18536608)
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 64, 4))) = v19 + v66
							v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 84, 4))) = v19 + v69
							v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 104, 4))) = v19 + v72
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 12, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 124, 4))) = v19 + v75
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 16, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 144, 4))) = v19 + v78
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 20, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 164, 4))) = v19 + v81
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 212, 1))) = uint8(v49)
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 24, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 184, 4))) = v19 + v86
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 204, 4))) = v19 + v89
							v98 = F_SizeASN_Items(m, int32(15942032), v45, int32(10), v32+int32(12))
							mBase = m.M
							v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 12, 4)))
							v100 = v98
							v101 = v99
						}
					}
					m.G0 = v32 + int32(224)
					if v100 != 0 {
						v118 = v100
					} else {
						v118 = v101
					}
					if v118 <= int32(0) {
						v622 = v2
						m.G0 = v10 + int32(16)
						return v622
					} else {
						v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 2))))
						if v121 == int32(0) {
							v309 = v118
							v310 = v118
						} else {
							v124 = int32(0)
							v126 = v10 + int32(12)
							v135 = m.G0
							v137 = v135 - int32(176)
							m.G0 = v137
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 12, 4))) = v124
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 8, 4))) = v124
							if v126 != 0 {
								v145 = v124
							} else {
								v145 = int32(1)
							}
							if v145 != 0 {
								v153 = int32(-173)
							} else {
								v153 = v124
							}
							v158 = int32(0)
							v159 = F_ToTraditionalInline_ex2(m, v124, v137+int32(8), v118, v137+int32(4), v158)
							mBase = m.M
							if v158 <= v159 {
								v162 = int32(-140)
							} else {
								v162 = v153
							}
							if v162 != 0 {
								v231 = v162
							} else {
								v165 = int32(0)
								base.MemoryFill(m, v137+int32(16), v165, int32(160))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 88, 4))) = v165
								v170 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 52, 1))) = uint8(v170)
								switch int32(0) {
								case 0:
									v192 = int32(15940108)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 88, 4))) = int32(9)
									v196 = v192
								case 1, 2, 3, 4:
									v196 = v124
								case 5:
									v192 = int32(15940117)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 88, 4))) = int32(9)
									v196 = v192
								default:
									v196 = v124
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 84, 4))) = v196
								v204 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 113, 1))) = uint8(v204)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 168, 4))) = v118
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 164, 4))) = v124
								v208 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 153, 1))) = uint8(v208)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 133, 1))) = uint8(int32(0))
								v219 = F_SizeASN_Items(m, int32(15940496), v137+int32(16), int32(8), v137+int32(12))
								mBase = m.M
								if v219 != 0 {
									v231 = v219
								} else {
									v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 4))) = v220
									v231 = int32(-202)
								}
							}
							m.G0 = v137 + int32(176)
							if v231 != int32(-202) {
								v240 = v231
							} else {
								v240 = int32(0)
							}
							v309 = v118
							v310 = v240
						}
						if v309 == int32(0) {
							v622 = int32(0)
							m.G0 = v10 + int32(16)
							return v622
						} else {
							v314 = int32(0)
							if v310 < v314 {
								v622 = v314
								m.G0 = v10 + int32(16)
								return v622
							} else {
								v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								v318 = F_wolfSSL_Realloc(m, v317, v309)
								mBase = m.M
								v321 = m.ExcPending
								if v321 != 0 {
									return int32(0)
								} else {
									if v318 == int32(0) {
										v622 = v314
										m.G0 = v10 + int32(16)
										return v622
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v318
										v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16488, 4)))
										if v325 == int32(1) {
											v328 = int32(0)
											v331 = m.G0
											v333 = v331 - int32(224)
											m.G0 = v333
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 12, 4))) = v328
											v337 = int32(-173)
											if v19 == v328 {
												v401 = v337
												v402 = v328
											} else {
												v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16488, 4)))
												if v342 != int32(1) {
													v401 = v337
													v402 = int32(0)
												} else {
													v346 = v333 + int32(16)
													base.MemoryFill(m, v346, int32(0), int32(200))
													v350 = int32(8)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 72, 1))) = uint8(v350)
													v352 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 52, 1))) = uint8(v352)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 92, 1))) = uint8(v350)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 112, 1))) = uint8(v350)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 132, 1))) = uint8(v350)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 152, 1))) = uint8(v350)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 172, 1))) = uint8(v350)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 192, 1))) = uint8(v350)
													v366 = int32(18536608)
													v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 64, 4))) = v19 + v367
													v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 4, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 84, 4))) = v19 + v370
													v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 8, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 104, 4))) = v19 + v373
													v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 12, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 124, 4))) = v19 + v376
													v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 16, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 144, 4))) = v19 + v379
													v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 20, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 164, 4))) = v19 + v382
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 212, 1))) = uint8(v350)
													v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 24, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 184, 4))) = v19 + v387
													v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 28, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 204, 4))) = v19 + v390
													v399 = F_SizeASN_Items(m, int32(15942032), v346, int32(10), v333+int32(12))
													mBase = m.M
													v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 12, 4)))
													v401 = v399
													v402 = v400
												}
											}
											if base.Ui32(v309) < base.Ui32(v402) {
												v406 = int32(-173)
											} else {
												v406 = int32(0)
											}
											if v401 != 0 {
												v407 = v401
											} else {
												v407 = v406
											}
											if v318 != 0 {
												v408 = v407
											} else {
												v408 = v401
											}
											if v318 == int32(0) {
											} else {
												if v408 != 0 {
												} else {
													v415 = F_SetASN_Items(m, int32(15942032), v333+int32(16), int32(10), v318)
													mBase = m.M
												}
											}
											m.G0 = v333 + int32(224)
											if v408 != 0 {
												v419 = v408
											} else {
												v419 = v402
											}
											if v419 <= int32(0) {
												v612 = v419
												v613 = v309
												v614 = int32(0)
												if v612 < v614 {
													v622 = v614
												} else {
													v619 = v613
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v619
													v622 = int32(1)
												}
												m.G0 = v10 + int32(16)
												return v622
											} else {
												v422 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 2))))
												if v422 == int32(0) {
													v619 = v419
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v619
													v622 = int32(1)
													m.G0 = v10 + int32(16)
													return v622
												} else {
													v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v425
													v427 = F_wolfSSL_Malloc(m, v425)
													mBase = m.M
													v428 = m.ExcPending
													if v428 != 0 {
														return int32(0)
													} else {
														if v427 == int32(0) {
															v612 = int32(-125)
															v613 = v425
															v614 = int32(0)
															if v612 < v614 {
																v622 = v614
															} else {
																v619 = v613
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v619
																v622 = int32(1)
															}
															m.G0 = v10 + int32(16)
															return v622
														} else {
															v433 = v10 + int32(8)
															v435 = int32(0)
															v441 = m.G0
															v443 = v441 - int32(176)
															m.G0 = v443
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 12, 4))) = v435
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 8, 4))) = v435
															if v433 != 0 {
																v451 = v427
															} else {
																v451 = int32(1)
															}
															if v451 != 0 {
																if v318 != 0 {
																	v454 = int32(0)
																} else {
																	v454 = int32(-173)
																}
																if v433 != 0 {
																	v456 = v454
																} else {
																	v456 = int32(-173)
																}
																if v427 != 0 {
																	v458 = v456
																} else {
																	v458 = int32(-173)
																}
																v459 = v458
															} else {
																v459 = v435
															}
															v464 = int32(0)
															v465 = F_ToTraditionalInline_ex2(m, v318, v443+int32(8), v419, v443+int32(4), v464)
															mBase = m.M
															if v464 <= v465 {
																v468 = int32(-140)
															} else {
																v468 = v459
															}
															if v468 != 0 {
																v537 = v468
															} else {
																v471 = int32(0)
																base.MemoryFill(m, v443+int32(16), v471, int32(160))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 88, 4))) = v471
																v476 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 52, 1))) = uint8(v476)
																switch int32(0) {
																case 0:
																	v498 = int32(15940108)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 88, 4))) = int32(9)
																	v502 = v498
																case 1, 2, 3, 4:
																	v502 = v435
																case 5:
																	v498 = int32(15940117)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 88, 4))) = int32(9)
																	v502 = v498
																default:
																	v502 = v435
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 84, 4))) = v502
																v510 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 113, 1))) = uint8(v510)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 168, 4))) = v419
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 164, 4))) = v318
																v514 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 153, 1))) = uint8(v514)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 133, 1))) = uint8(int32(0))
																v525 = F_SizeASN_Items(m, int32(15940496), v443+int32(16), int32(8), v443+int32(12))
																mBase = m.M
																if v525 != 0 {
																	v537 = v525
																} else {
																	v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 12, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4))) = v526
																	if v427 == int32(0) {
																		v537 = int32(-202)
																	} else {
																		v535 = F_SetASN_Items(m, int32(15940496), v443+int32(16), int32(8), v427)
																		mBase = m.M
																		v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 12, 4)))
																		v537 = v536
																	}
																}
															}
															m.G0 = v443 + int32(176)
															F_wolfSSL_Free(m, v318)
															mBase = m.M
															v544 = m.ExcPending
															if v544 != 0 {
																return int32(0)
															} else {
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v427
																v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
																v612 = v537
																v613 = v546
																v614 = int32(0)
																if v612 < v614 {
																	v622 = v614
																} else {
																	v619 = v613
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v619
																	v622 = int32(1)
																}
																m.G0 = v10 + int32(16)
																return v622
															}
														}
													}
												}
											}
										} else {
											v547 = int32(0)
											v549 = m.G0
											v551 = v549 - int32(208)
											m.G0 = v551
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 12, 4))) = v547
											v555 = int32(-173)
											if v19 == v547 {
												v589 = v555
												v590 = v547
											} else {
												if v318 != 0 {
													if v309 < int32(6) {
														v589 = v555
														v590 = int32(0)
													} else {
														v563 = v551 + int32(16)
														base.MemoryFill(m, v563, int32(0), int32(180))
														v567 = int32(8)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 172, 1))) = uint8(v567)
														v569 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 113, 1))) = uint8(v569)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 64, 4))) = int32(15940108)
														v573 = int32(9)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 68, 4))) = v573
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 192, 1))) = uint8(v567)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 164, 4))) = v19
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 184, 4))) = v19 + int32(2060)
														v587 = F_SizeASN_Items(m, int32(15940656), v563, v573, v551+int32(12))
														mBase = m.M
														v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 12, 4)))
														v589 = v587
														v590 = v588
													}
												} else {
													v563 = v551 + int32(16)
													base.MemoryFill(m, v563, int32(0), int32(180))
													v567 = int32(8)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 172, 1))) = uint8(v567)
													v569 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 113, 1))) = uint8(v569)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 64, 4))) = int32(15940108)
													v573 = int32(9)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 68, 4))) = v573
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 192, 1))) = uint8(v567)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 164, 4))) = v19
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 184, 4))) = v19 + int32(2060)
													v587 = F_SizeASN_Items(m, int32(15940656), v563, v573, v551+int32(12))
													mBase = m.M
													v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 12, 4)))
													v589 = v587
													v590 = v588
												}
											}
											if base.Ui32(v309) < base.Ui32(v590) {
												v594 = int32(-132)
											} else {
												v594 = int32(0)
											}
											if v589 != 0 {
												v595 = v589
											} else {
												v595 = v594
											}
											if v318 != 0 {
												v596 = v595
											} else {
												v596 = v589
											}
											if v318 == int32(0) {
											} else {
												if v596 != 0 {
												} else {
													v603 = F_SetASN_Items(m, int32(15940656), v551+int32(16), int32(9), v318)
													mBase = m.M
												}
											}
											m.G0 = v551 + int32(208)
											if v596 != 0 {
												v607 = v596
											} else {
												v607 = v590
											}
											if int32(0) < v607 {
												v610 = v607
											} else {
												v610 = v309
											}
											v612 = v607
											v613 = v610
											v614 = int32(0)
											if v612 < v614 {
												v622 = v614
											} else {
												v619 = v613
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v619
												v622 = int32(1)
											}
											m.G0 = v10 + int32(16)
											return v622
										}
									}
								}
							}
						}
					}
				} else {
					v241 = int32(0)
					v245 = m.G0
					v247 = v245 - int32(208)
					m.G0 = v247
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 12, 4))) = v241
					if v19 == v241 {
						v285 = int32(-173)
						v286 = v241
					} else {
						v259 = v247 + int32(16)
						base.MemoryFill(m, v259, int32(0), int32(180))
						v263 = int32(8)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 172, 1))) = uint8(v263)
						v265 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 113, 1))) = uint8(v265)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 64, 4))) = int32(15940108)
						v269 = int32(9)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 68, 4))) = v269
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 192, 1))) = uint8(v263)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 164, 4))) = v19
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 184, 4))) = v19 + int32(2060)
						v283 = F_SizeASN_Items(m, int32(15940656), v259, v269, v247+int32(12))
						mBase = m.M
						v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 12, 4)))
						v285 = v283
						v286 = v284
					}
					m.G0 = v247 + int32(208)
					if v285 != 0 {
						v303 = v285
					} else {
						v303 = v286
					}
					v304 = int32(0)
					if v304 < v303 {
						v307 = v303
					} else {
						v307 = v304
					}
					v309 = v307
					v310 = v303
					if v309 == int32(0) {
						v622 = int32(0)
						m.G0 = v10 + int32(16)
						return v622
					} else {
						v314 = int32(0)
						if v310 < v314 {
							v622 = v314
							m.G0 = v10 + int32(16)
							return v622
						} else {
							v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v318 = F_wolfSSL_Realloc(m, v317, v309)
							mBase = m.M
							v321 = m.ExcPending
							if v321 != 0 {
								return int32(0)
							} else {
								if v318 == int32(0) {
									v622 = v314
									m.G0 = v10 + int32(16)
									return v622
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v318
									v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16488, 4)))
									if v325 == int32(1) {
										v328 = int32(0)
										v331 = m.G0
										v333 = v331 - int32(224)
										m.G0 = v333
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 12, 4))) = v328
										v337 = int32(-173)
										if v19 == v328 {
											v401 = v337
											v402 = v328
										} else {
											v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16488, 4)))
											if v342 != int32(1) {
												v401 = v337
												v402 = int32(0)
											} else {
												v346 = v333 + int32(16)
												base.MemoryFill(m, v346, int32(0), int32(200))
												v350 = int32(8)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 72, 1))) = uint8(v350)
												v352 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 52, 1))) = uint8(v352)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 92, 1))) = uint8(v350)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 112, 1))) = uint8(v350)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 132, 1))) = uint8(v350)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 152, 1))) = uint8(v350)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 172, 1))) = uint8(v350)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 192, 1))) = uint8(v350)
												v366 = int32(18536608)
												v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 0, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 64, 4))) = v19 + v367
												v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 84, 4))) = v19 + v370
												v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 104, 4))) = v19 + v373
												v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 124, 4))) = v19 + v376
												v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 16, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 144, 4))) = v19 + v379
												v382 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 20, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 164, 4))) = v19 + v382
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 212, 1))) = uint8(v350)
												v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 24, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 184, 4))) = v19 + v387
												v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18536608, 28, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 204, 4))) = v19 + v390
												v399 = F_SizeASN_Items(m, int32(15942032), v346, int32(10), v333+int32(12))
												mBase = m.M
												v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 12, 4)))
												v401 = v399
												v402 = v400
											}
										}
										if base.Ui32(v309) < base.Ui32(v402) {
											v406 = int32(-173)
										} else {
											v406 = int32(0)
										}
										if v401 != 0 {
											v407 = v401
										} else {
											v407 = v406
										}
										if v318 != 0 {
											v408 = v407
										} else {
											v408 = v401
										}
										if v318 == int32(0) {
										} else {
											if v408 != 0 {
											} else {
												v415 = F_SetASN_Items(m, int32(15942032), v333+int32(16), int32(10), v318)
												mBase = m.M
											}
										}
										m.G0 = v333 + int32(224)
										if v408 != 0 {
											v419 = v408
										} else {
											v419 = v402
										}
										if v419 <= int32(0) {
											v612 = v419
											v613 = v309
											v614 = int32(0)
											if v612 < v614 {
												v622 = v614
											} else {
												v619 = v613
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v619
												v622 = int32(1)
											}
											m.G0 = v10 + int32(16)
											return v622
										} else {
											v422 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 48, 2))))
											if v422 == int32(0) {
												v619 = v419
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v619
												v622 = int32(1)
												m.G0 = v10 + int32(16)
												return v622
											} else {
												v425 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = v425
												v427 = F_wolfSSL_Malloc(m, v425)
												mBase = m.M
												v428 = m.ExcPending
												if v428 != 0 {
													return int32(0)
												} else {
													if v427 == int32(0) {
														v612 = int32(-125)
														v613 = v425
														v614 = int32(0)
														if v612 < v614 {
															v622 = v614
														} else {
															v619 = v613
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v619
															v622 = int32(1)
														}
														m.G0 = v10 + int32(16)
														return v622
													} else {
														v433 = v10 + int32(8)
														v435 = int32(0)
														v441 = m.G0
														v443 = v441 - int32(176)
														m.G0 = v443
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 12, 4))) = v435
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 8, 4))) = v435
														if v433 != 0 {
															v451 = v427
														} else {
															v451 = int32(1)
														}
														if v451 != 0 {
															if v318 != 0 {
																v454 = int32(0)
															} else {
																v454 = int32(-173)
															}
															if v433 != 0 {
																v456 = v454
															} else {
																v456 = int32(-173)
															}
															if v427 != 0 {
																v458 = v456
															} else {
																v458 = int32(-173)
															}
															v459 = v458
														} else {
															v459 = v435
														}
														v464 = int32(0)
														v465 = F_ToTraditionalInline_ex2(m, v318, v443+int32(8), v419, v443+int32(4), v464)
														mBase = m.M
														if v464 <= v465 {
															v468 = int32(-140)
														} else {
															v468 = v459
														}
														if v468 != 0 {
															v537 = v468
														} else {
															v471 = int32(0)
															base.MemoryFill(m, v443+int32(16), v471, int32(160))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 88, 4))) = v471
															v476 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 52, 1))) = uint8(v476)
															switch int32(0) {
															case 0:
																v498 = int32(15940108)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 88, 4))) = int32(9)
																v502 = v498
															case 1, 2, 3, 4:
																v502 = v435
															case 5:
																v498 = int32(15940117)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 88, 4))) = int32(9)
																v502 = v498
															default:
																v502 = v435
															}
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 84, 4))) = v502
															v510 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 113, 1))) = uint8(v510)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 168, 4))) = v419
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 164, 4))) = v318
															v514 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 153, 1))) = uint8(v514)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 133, 1))) = uint8(int32(0))
															v525 = F_SizeASN_Items(m, int32(15940496), v443+int32(16), int32(8), v443+int32(12))
															mBase = m.M
															if v525 != 0 {
																v537 = v525
															} else {
																v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 12, 4)))
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v433)), 0, 4))) = v526
																if v427 == int32(0) {
																	v537 = int32(-202)
																} else {
																	v535 = F_SetASN_Items(m, int32(15940496), v443+int32(16), int32(8), v427)
																	mBase = m.M
																	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v443)), 12, 4)))
																	v537 = v536
																}
															}
														}
														m.G0 = v443 + int32(176)
														F_wolfSSL_Free(m, v318)
														mBase = m.M
														v544 = m.ExcPending
														if v544 != 0 {
															return int32(0)
														} else {
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v427
															v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
															v612 = v537
															v613 = v546
															v614 = int32(0)
															if v612 < v614 {
																v622 = v614
															} else {
																v619 = v613
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v619
																v622 = int32(1)
															}
															m.G0 = v10 + int32(16)
															return v622
														}
													}
												}
											}
										}
									} else {
										v547 = int32(0)
										v549 = m.G0
										v551 = v549 - int32(208)
										m.G0 = v551
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 12, 4))) = v547
										v555 = int32(-173)
										if v19 == v547 {
											v589 = v555
											v590 = v547
										} else {
											if v318 != 0 {
												if v309 < int32(6) {
													v589 = v555
													v590 = int32(0)
												} else {
													v563 = v551 + int32(16)
													base.MemoryFill(m, v563, int32(0), int32(180))
													v567 = int32(8)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 172, 1))) = uint8(v567)
													v569 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 113, 1))) = uint8(v569)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 64, 4))) = int32(15940108)
													v573 = int32(9)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 68, 4))) = v573
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 192, 1))) = uint8(v567)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 164, 4))) = v19
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 184, 4))) = v19 + int32(2060)
													v587 = F_SizeASN_Items(m, int32(15940656), v563, v573, v551+int32(12))
													mBase = m.M
													v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 12, 4)))
													v589 = v587
													v590 = v588
												}
											} else {
												v563 = v551 + int32(16)
												base.MemoryFill(m, v563, int32(0), int32(180))
												v567 = int32(8)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 172, 1))) = uint8(v567)
												v569 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 113, 1))) = uint8(v569)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 64, 4))) = int32(15940108)
												v573 = int32(9)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 68, 4))) = v573
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 192, 1))) = uint8(v567)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 164, 4))) = v19
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 184, 4))) = v19 + int32(2060)
												v587 = F_SizeASN_Items(m, int32(15940656), v563, v573, v551+int32(12))
												mBase = m.M
												v588 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v551)), 12, 4)))
												v589 = v587
												v590 = v588
											}
										}
										if base.Ui32(v309) < base.Ui32(v590) {
											v594 = int32(-132)
										} else {
											v594 = int32(0)
										}
										if v589 != 0 {
											v595 = v589
										} else {
											v595 = v594
										}
										if v318 != 0 {
											v596 = v595
										} else {
											v596 = v589
										}
										if v318 == int32(0) {
										} else {
											if v596 != 0 {
											} else {
												v603 = F_SetASN_Items(m, int32(15940656), v551+int32(16), int32(9), v318)
												mBase = m.M
											}
										}
										m.G0 = v551 + int32(208)
										if v596 != 0 {
											v607 = v596
										} else {
											v607 = v590
										}
										if int32(0) < v607 {
											v610 = v607
										} else {
											v610 = v309
										}
										v612 = v607
										v613 = v610
										v614 = int32(0)
										if v612 < v614 {
											v622 = v614
										} else {
											v619 = v613
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v619
											v622 = int32(1)
										}
										m.G0 = v10 + int32(16)
										return v622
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
func F_ProcessPeerCertsChainCRLCheck(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v84 int64
	_ = v84
	var v85 int64
	_ = v85
	var v88 int64
	_ = v88
	var v89 int64
	_ = v89
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v124 int32
	_ = v124
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
	if v6 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1248, 4)))
	if v18 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	v17 = v6 + int32(4)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 328, 4)))
	if v10 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v17 = v10 + int32(4)
	goto L1
L6:
	;
	goto L7
L7:
	;
	v17 = v9 + int32(104)
	goto L1
L8:
	;
	return int32(0)
L9:
	;
	goto L10
L10:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v24 = v18
	goto L11
L11:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4)))
	v31 = v24 + int32(56)
	v32 = int32(0)
	v39 = F_CheckCertCRL_ex(m, v29, v31, v32, v32, v24+int32(96), v32, v32, v32)
	mBase = m.M
	v42 = m.ExcPending
	if v42 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	return v124
L13:
	;
	goto L12
L14:
	;
	return int32(0)
L15:
	;
	if v39 != 0 {
		v124 = v39
		goto L13
	} else {
		goto L16
	}
L16:
	;
	v43 = int32(0)
	if v23 == v43 {
		v115 = v43
		goto L18
	} else {
		goto L19
	}
L17:
	;
	if v115 == int32(0) {
		v124 = v43
		goto L13
	} else {
		goto L36
	}
L18:
	;
	goto L17
L19:
	;
	v52 = v23 + int32(92)
	v53 = F_wc_LockMutex(m, v52)
	mBase = m.M
	if v53 != 0 {
		v115 = v43
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v60 = v43
	goto L21
L21:
	;
	v63 = int32(0)
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23+v60<<(uint(int32(2))%32))), 0, 4)))
	if v67 == v63 {
		v99 = v63
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v111 = F_wc_UnLockMutex(m, v52)
	mBase = m.M
	v115 = v99
	goto L18
L23:
	;
	if v99 == int32(0) {
		goto L32
	} else {
		goto L33
	}
L24:
	;
	v72 = v67
	goto L25
L25:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24+int32(72))), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(52))), 0, 4)))
	v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 8)))
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 36, 8)))
	v88 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 8, 8)))
	v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 44, 8)))
	if base.I64_extend_i32_u(v78^v81)|(v84^v85)|(v88^v89) == int64(0) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v99 = v94
	goto L23
L27:
	;
	v94 = v72
	goto L29
L28:
	;
	v94 = int32(0)
	goto L29
L29:
	;
	if v94 != 0 {
		v99 = v94
		goto L23
	} else {
		goto L30
	}
L30:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 120, 4)))
	if v95 != 0 {
		v72 = v95
		goto L25
	} else {
		goto L31
	}
L31:
	;
	goto L26
L32:
	;
	if base.Ui32(v60) < base.Ui32(int32(10)) {
		v60 = v60 + int32(1)
		goto L21
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	goto L22
L35:
	;
	goto L34
L36:
	;
	if v24 != v115 {
		v24 = v115
		goto L11
	} else {
		goto L37
	}
L37:
	;
	v124 = v43
	goto L13
}
func F___private_cond_signal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v67 int32
	_ = v67
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v193 int32
	_ = v193
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v199 int32
	_ = v199
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v246 int32
	_ = v246
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	v3 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v3
	v14 = int32(32)
	v15 = l0 + v14
	v19 = base.AtomicRmwCmpxchg32(m, l0, v14, v3, int32(1))
	if v19 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = base.AtomicRmwCmpxchg32(m, v15, int32(0), int32(1), int32(2))
	goto L4
L2:
	;
	goto L3
L3:
	;
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v107 = int32(0)
	v108 = base.B2i32(v106 != v107)
	if l1 == v107 {
		v143 = v106
		v146 = v3
		v147 = v108
		goto L38
	} else {
		goto L39
	}
L4:
	;
	v32 = int32(2)
	v38 = int32(-100)
	goto L10
L5:
	;
	goto L3
L6:
	;
	v95 = int32(0)
	v98 = base.AtomicRmwCmpxchg32(m, v15, v95, v95, int32(2))
	if v98 != 0 {
		goto L4
	} else {
		goto L37
	}
L7:
	;
	goto L6
L8:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v32 == v67 {
		goto L27
	} else {
		goto L28
	}
L10:
	;
	goto L13
L11:
	;
	goto L23
L13:
	;
	goto L14
L14:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v40 != v32 {
		goto L7
	} else {
		goto L16
	}
L16:
	;
	v42 = base.AtomicFence(m)
	goto L18
L18:
	;
	goto L19
L19:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v44 != v32 {
		goto L7
	} else {
		goto L21
	}
L21:
	;
	v46 = base.AtomicFence(m)
	v48 = v38 + int32(2)
	if v48 != 0 {
		v38 = v48
		goto L10
	} else {
		goto L22
	}
L22:
	;
	goto L11
L23:
	;
	goto L8
L27:
	;
	goto L30
L28:
	;
	goto L29
L29:
	;
	goto L7
L30:
	;
	v74 = F___wasilibc_futex_wait_wasix(m, v15, v32, int64(-1))
	mBase = m.M
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	if v75 == v32 {
		goto L30
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	goto L31
L37:
	;
	goto L5
L38:
	;
	if v147 != 0 {
		goto L53
	} else {
		goto L54
	}
L39:
	;
	if v106 == int32(0) {
		v143 = v106
		v146 = v3
		v147 = v108
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v114 = l1
	v115 = v106
	v118 = v3
	goto L41
L41:
	;
	v123 = base.AtomicRmwCmpxchg32(m, v115, int32(8), int32(0), int32(1))
	if v123 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v143 = v136
	v146 = v135
	v147 = v138
	goto L38
L43:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 0, 4)))
	v137 = int32(0)
	v138 = base.B2i32(v136 != v137)
	if v134 == v137 {
		v143 = v136
		v146 = v135
		v147 = v138
		goto L38
	} else {
		goto L50
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v115)), 16, 4))) = v10 + int32(12)
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v127 + int32(1)
	v134 = v114
	v135 = v118
	goto L43
L45:
	;
	goto L46
L46:
	;
	if v118 != 0 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	v131 = v118
	goto L49
L48:
	;
	v131 = v115
	goto L49
L49:
	;
	v134 = v114 - int32(1)
	v135 = v131
	goto L43
L50:
	;
	if v136 != 0 {
		v114 = v134
		v115 = v136
		v118 = v135
		goto L41
	} else {
		goto L51
	}
L51:
	;
	goto L42
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v143
	goto L59
L53:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4)))
	if v148 != 0 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	goto L55
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
	goto L52
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v148)), 0, 4))) = int32(0)
	goto L58
L57:
	;
	goto L58
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 4, 4))) = int32(0)
	goto L52
L59:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v165 = int32(0)
	v167 = base.AtomicRmwCmpxchg32(m, v15, v165, v164, v165)
	if v164 != v167 {
		goto L59
	} else {
		goto L61
	}
L60:
	;
	if v164 == int32(2) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	goto L60
L62:
	;
	F___wasilibc_futex_wake_wasix(m, v15, int32(1))
	mBase = m.M
	goto L64
L63:
	;
	goto L64
L64:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if v173 != 0 {
		goto L65
	} else {
		goto L66
	}
L65:
	;
	v177 = v173
	goto L68
L66:
	;
	goto L67
L67:
	;
	if v146 == int32(0) {
		goto L102
	} else {
		goto L103
	}
L68:
	;
	v182 = v10 + int32(12)
	v189 = int32(-100)
	goto L74
L69:
	;
	goto L67
L70:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
	if v246 != 0 {
		v177 = v246
		goto L68
	} else {
		goto L101
	}
L71:
	;
	goto L70
L72:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	if v177 == v218 {
		goto L91
	} else {
		goto L92
	}
L74:
	;
	goto L77
L75:
	;
	goto L87
L77:
	;
	goto L78
L78:
	;
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	if v191 != v177 {
		goto L71
	} else {
		goto L80
	}
L80:
	;
	v193 = base.AtomicFence(m)
	goto L82
L82:
	;
	goto L83
L83:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	if v195 != v177 {
		goto L71
	} else {
		goto L85
	}
L85:
	;
	v197 = base.AtomicFence(m)
	v199 = v189 + int32(2)
	if v199 != 0 {
		v189 = v199
		goto L74
	} else {
		goto L86
	}
L86:
	;
	goto L75
L87:
	;
	goto L72
L91:
	;
	goto L94
L92:
	;
	goto L93
L93:
	;
	goto L71
L94:
	;
	v225 = F___wasilibc_futex_wait_wasix(m, v182, v177, int64(-1))
	mBase = m.M
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	if v226 == v177 {
		goto L94
	} else {
		goto L96
	}
L95:
	;
	goto L93
L96:
	;
	goto L95
L101:
	;
	goto L69
L102:
	;
	m.G0 = v10 + int32(16)
	return int32(0)
L103:
	;
	v257 = v146 + int32(12)
	goto L104
L104:
	;
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v257)), 0, 4)))
	v266 = int32(0)
	v268 = base.AtomicRmwCmpxchg32(m, v257, v266, v265, v266)
	if v265 != v268 {
		goto L104
	} else {
		goto L106
	}
L105:
	;
	if v265 != int32(2) {
		goto L102
	} else {
		goto L107
	}
L106:
	;
	goto L105
L107:
	;
	F___wasilibc_futex_wake_wasix(m, v257, int32(1))
	mBase = m.M
	goto L102
}
func F_pad(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	v6 = m.G0
	v8 = v6 - int32(256)
	m.G0 = v8
	if l1 <= l2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v8 + int32(256)
	return
L2:
	;
	v11 = l1 - l2
	v12 = int32(256)
	v14 = base.B2i32(base.Ui32(v11) < base.Ui32(v12))
	if base.Ui32(v11) < base.Ui32(v12) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v15 = v11
	goto L5
L4:
	;
	v15 = v12
	goto L5
L5:
	;
	if v15 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	base.MemoryFill(m, v8, int32(48), v15)
	goto L8
L7:
	;
	goto L8
L8:
	;
	if v14 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v22 = v11
	goto L12
L10:
	;
	v39 = v11
	goto L11
L11:
	;
	v42 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v42&int32(32) != 0 {
		goto L1
	} else {
		goto L20
	}
L12:
	;
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v25&int32(32) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	v39 = v34
	goto L11
L14:
	;
	v31 = F___fwritex(m, v8, int32(256), l0)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v34 = v22 - int32(256)
	if base.Ui32(int32(255)) < base.Ui32(v34) {
		v22 = v34
		goto L12
	} else {
		goto L19
	}
L17:
	;
	return
L18:
	;
	goto L16
L19:
	;
	goto L13
L20:
	;
	v45 = F___fwritex(m, v8, v39, l0)
	mBase = m.M
	v46 = m.ExcPending
	if v46 != 0 {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	goto L1
}
func F_passwd_from_file(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = F_fopen(m, l2, int32(8537406))
	mBase = m.M
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if v11 == int32(0) {
			v17 = m.G1
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4)))
			if v22 == int32(0) {
				v26 = int32(18772168)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18772192, 0, 4))) = v26
				v29 = v26
			} else {
				v29 = v22
			}
			v31 = v18 >> (uint(int32(31)) % 32)
			v33 = v18 ^ v31 - v31
			if base.Ui32(v33) <= base.Ui32(int32(79)) {
				v37 = v33
			} else {
				v37 = int32(0)
			}
			v40 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37<<(uint(int32(1))%32))), 8390192, 2))))
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 20, 4)))
			v44 = F___lctrans_impl(m, v40+int32(8388608), v43)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4))) = l2
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4))) = v44
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v47
			v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
			v53 = F_fprintf(m, v51, int32(8930984), v8)
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				return int32(0)
			} else {
				v65 = int32(0)
				m.G0 = v8 + int32(16)
				return v65
			}
		} else {
			v55 = F_fgets(m, l0, l1, v11)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				return int32(0)
			} else {
				v57 = F_fclose(m, v11)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return int32(0)
				} else {
					if v55 == int32(0) {
						v65 = int32(0)
					} else {
						v62 = F_strlen(m, v55)
						mBase = m.M
						v65 = v62
					}
					m.G0 = v8 + int32(16)
					return v65
				}
			}
		}
	}
}
func F_passwd_from_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	if l1 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	v29 = v25 - l0
	v31 = l1 - int32(1)
	if v29 < v31 {
		goto L10
	} else {
		goto L11
	}
L2:
	;
	goto L1
L3:
	;
	v5 = l0
	v6 = l2
	v7 = l1
	goto L6
L4:
	;
	v19 = l0
	goto L5
L5:
	;
	v23 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 1))) = uint8(v23)
	v25 = v19
	goto L2
L6:
	;
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))) = uint8(v9)
	if v9 == int32(0) {
		v25 = v5
		goto L2
	} else {
		goto L8
	}
L7:
	;
	v19 = v14
	goto L5
L8:
	;
	v13 = int32(1)
	v14 = v5 + v13
	v18 = v7 - v13
	if v18 != 0 {
		v5 = v14
		v6 = v6 + v13
		v7 = v18
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	v33 = v29
	goto L12
L11:
	;
	v33 = v31
	goto L12
L12:
	;
	return v33
}
func F_pem_read_bio_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v92 int32
	_ = v92
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	v7 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(160)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v7
	v24 = F_wolfssl_read_bio(m, l0, v12+int32(12), v12+int32(8), v12+int32(4))
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return int32(0)
	} else {
		if v24 != 0 {
			v100 = v24
			m.G0 = v12 + int32(160)
			return v100
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
			v32 = int32(0)
			base.MemoryFill(m, v12+int32(16), v32, int32(140))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = l2
			if l2 != 0 {
				v38 = int32(724)
			} else {
				v38 = v32
			}
			if l1 != 0 {
				v39 = l1
			} else {
				v39 = v38
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 4))) = v39
			v44 = F_PemToDer(m, v29, v28, l3, l5, int32(0), v12+int32(16), l4)
			mBase = m.M
			v45 = m.ExcPending
			if v45 != 0 {
				return int32(0)
			} else {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
				if v44 < int32(0) {
					v49 = v44
				} else {
					v49 = v46
				}
				if v49 <= int32(0) {
					v88 = v49
					v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
					if v89 == int32(0) {
						v100 = v88
						m.G0 = v12 + int32(160)
						return v100
					} else {
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
						if v92 == int32(0) {
							v100 = v88
							m.G0 = v12 + int32(160)
							return v100
						} else {
							F_wolfSSL_Free(m, v92)
							mBase = m.M
							v96 = m.ExcPending
							if v96 != 0 {
								return int32(0)
							} else {
								v100 = v88
								m.G0 = v12 + int32(160)
								return v100
							}
						}
					}
				} else {
					v52 = v28 - v49
					if v52 <= int32(0) {
						v88 = v49
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
						if v89 == int32(0) {
							v100 = v88
							m.G0 = v12 + int32(160)
							return v100
						} else {
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							if v92 == int32(0) {
								v100 = v88
								m.G0 = v12 + int32(160)
								return v100
							} else {
								F_wolfSSL_Free(m, v92)
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									v100 = v88
									m.G0 = v12 + int32(160)
									return v100
								}
							}
						}
					} else {
						v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 1))))
						if v55 == int32(6) {
							v88 = v49
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
							if v89 == int32(0) {
								v100 = v88
								m.G0 = v12 + int32(160)
								return v100
							} else {
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								if v92 == int32(0) {
									v100 = v88
									m.G0 = v12 + int32(160)
									return v100
								} else {
									F_wolfSSL_Free(m, v92)
									mBase = m.M
									v96 = m.ExcPending
									if v96 != 0 {
										return int32(0)
									} else {
										v100 = v88
										m.G0 = v12 + int32(160)
										return v100
									}
								}
							}
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
							if v58 == int32(0) {
								v61 = F_wolfSSL_Malloc(m, v52)
								mBase = m.M
								v62 = m.ExcPending
								if v62 != 0 {
									return int32(0)
								} else {
									if v61 == int32(0) {
										v78 = int32(-125)
										if v78 == v52 {
											v88 = v49
										} else {
											if int32(0) <= v78 {
												v84 = int32(-125)
											} else {
												v84 = v78
											}
											v88 = v84
										}
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
										if v89 == int32(0) {
											v100 = v88
											m.G0 = v12 + int32(160)
											return v100
										} else {
											v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
											if v92 == int32(0) {
												v100 = v88
												m.G0 = v12 + int32(160)
												return v100
											} else {
												F_wolfSSL_Free(m, v92)
												mBase = m.M
												v96 = m.ExcPending
												if v96 != 0 {
													return int32(0)
												} else {
													v100 = v88
													m.G0 = v12 + int32(160)
													return v100
												}
											}
										}
									} else {
										if v52 != 0 {
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
											base.MemoryCopy(m, v61, v66+v49, v52)
										} else {
										}
										v69 = F_wolfSSL_BIO_write(m, l0, v61, v52)
										mBase = m.M
										v70 = m.ExcPending
										if v70 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v61
											v78 = v69
											if v78 == v52 {
												v88 = v49
											} else {
												if int32(0) <= v78 {
													v84 = int32(-125)
												} else {
													v84 = v78
												}
												v88 = v84
											}
											v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
											if v89 == int32(0) {
												v100 = v88
												m.G0 = v12 + int32(160)
												return v100
											} else {
												v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
												if v92 == int32(0) {
													v100 = v88
													m.G0 = v12 + int32(160)
													return v100
												} else {
													F_wolfSSL_Free(m, v92)
													mBase = m.M
													v96 = m.ExcPending
													if v96 != 0 {
														return int32(0)
													} else {
														v100 = v88
														m.G0 = v12 + int32(160)
														return v100
													}
												}
											}
										}
									}
								}
							} else {
								v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
								v76 = F_wolfSSL_BIO_write(m, l0, v74+v49, v52)
								mBase = m.M
								v77 = m.ExcPending
								if v77 != 0 {
									return int32(0)
								} else {
									v78 = v76
									if v78 == v52 {
										v88 = v49
									} else {
										if int32(0) <= v78 {
											v84 = int32(-125)
										} else {
											v84 = v78
										}
										v88 = v84
									}
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4)))
									if v89 == int32(0) {
										v100 = v88
										m.G0 = v12 + int32(160)
										return v100
									} else {
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
										if v92 == int32(0) {
											v100 = v88
											m.G0 = v12 + int32(160)
											return v100
										} else {
											F_wolfSSL_Free(m, v92)
											mBase = m.M
											v96 = m.ExcPending
											if v96 != 0 {
												return int32(0)
											} else {
												v100 = v88
												m.G0 = v12 + int32(160)
												return v100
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
}
func F_pop_arg(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v21 int64
	_ = v21
	var v23 int32
	_ = v23
	var v27 int64
	_ = v27
	var v29 int32
	_ = v29
	var v33 int64
	_ = v33
	var v35 int32
	_ = v35
	var v39 int64
	_ = v39
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v49 int64
	_ = v49
	var v51 int32
	_ = v51
	var v55 int64
	_ = v55
	var v57 int32
	_ = v57
	var v61 int64
	_ = v61
	var v63 int32
	_ = v63
	var v67 int64
	_ = v67
	var v69 int32
	_ = v69
	var v73 int64
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v83 int64
	_ = v83
	var v85 int32
	_ = v85
	var v89 int64
	_ = v89
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v99 int64
	_ = v99
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v109 int64
	_ = v109
	var v111 int32
	_ = v111
	var v115 int64
	_ = v115
	var v117 int32
	_ = v117
	var v121 int64
	_ = v121
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v131 float64
	_ = v131
	var v132 int64
	_ = v132
	var v138 int32
	_ = v138
	var v140 int32
	_ = v140
	var v142 int64
	_ = v142
	var v144 int64
	_ = v144
	var v148 int64
	_ = v148
	var v166 int64
	_ = v166
	var v170 int32
	_ = v170
	var v174 int64
	_ = v174
	var v180 int64
	_ = v180
	var v181 int64
	_ = v181
	var v182 int64
	_ = v182
	var v184 int64
	_ = v184
	var v196 int64
	_ = v196
	var v198 int64
	_ = v198
	var v200 int32
	_ = v200
	var v204 int32
	_ = v204
	var v208 int64
	_ = v208
	var v210 int64
	_ = v210
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	switch l1 - int32(9) {
	case 0:
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v11 + int32(4)
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v15
	case 1:
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v17 + int32(4)
		v21 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v21
	case 2:
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v23 + int32(4)
		v27 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v27
	case 3:
		v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v45 = (v41 + int32(7)) & int32(-8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v45 + int32(8)
		v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v49
	case 4:
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v29 + int32(4)
		v33 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v33
	case 5:
		v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v35 + int32(4)
		v39 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v39
	case 6:
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v51 + int32(4)
		v55 = int64(*(*int16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 2))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v55
	case 7:
		v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v57 + int32(4)
		v61 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 2))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v61
	case 8:
		v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v63 + int32(4)
		v67 = int64(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v67
	case 9:
		v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v69 + int32(4)
		v73 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v73
	case 10:
		v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v79 = (v75 + int32(7)) & int32(-8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v79 + int32(8)
		v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v83
	case 11:
		v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v85 + int32(4)
		v89 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v89
	case 12:
		v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v95 = (v91 + int32(7)) & int32(-8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v95 + int32(8)
		v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v99
	case 13:
		v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v105 = (v101 + int32(7)) & int32(-8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v105 + int32(8)
		v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v109
	case 14:
		v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v111 + int32(4)
		v115 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 4))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v115
	case 15:
		v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v117 + int32(4)
		v121 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v121
	case 16:
		v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v127 = (v123 + int32(7)) & int32(-8)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v127 + int32(8)
		v131 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v127)), 0, 8)))
		v132 = int64(0)
		v138 = m.G0
		v140 = v138 - int32(16)
		m.G0 = v140
		v142 = base.I64_reinterpret_f64(v131)
		v144 = v142 & int64(4503599627370495)
		v148 = int64(base.Ui64(v142)>>(uint(int64(52))%64)) & int64(2047)
		if v148 != v132 {
			if v148 != int64(2047) {
				v181 = v148 + int64(15360)
				v182 = int64(base.Ui64(v144) >> (uint(int64(4)) % 64))
				v184 = v144 << (uint(int64(60)) % 64)
			} else {
				v181 = int64(32767)
				v182 = int64(base.Ui64(v144) >> (uint(int64(4)) % 64))
				v184 = v144 << (uint(int64(60)) % 64)
			}
		} else {
			if v144 == int64(0) {
				v166 = int64(0)
				v181 = v166
				v182 = v132
				v184 = v166
			} else {
				v170 = base.I32_wrap_i64(base.I64_clz(v144))
				F___ashlti3(m, v140, v144, int64(0), v170+int32(49))
				mBase = m.M
				v174 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 8, 8)))
				v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 8)))
				v181 = base.I64_extend_i32_u(int32(15372) - v170)
				v182 = v174 ^ int64(281474976710656)
				v184 = v180
			}
		}
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8))) = v184
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8))) = v142&int64(-9223372036854775807-1) | v181<<(uint(int64(48))%64) | v182
		m.G0 = v140 + int32(16)
		v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v196
		v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v198
	case 17:
		v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v204 = (v200 + int32(15)) & int32(-16)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v204 + int32(16)
		v208 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v208
		v210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v210
	default:
	}
	m.G0 = v7 + int32(16)
	return
}
func F_printf(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v4 = m.G0
	v6 = v4 - int32(16)
	m.G0 = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4))) = l1
	v10 = F_vfprintf(m, int32(18128888), l0, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return
	} else {
		m.G0 = v6 + int32(16)
		return
	}
}
func F_putchar(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128960, 0, 4)))
	if int32(0) <= v3 {
		if v3 == int32(0) {
			v36 = int32(0)
			v40 = base.AtomicRmwCmpxchg32(m, v36, int32(18128960), v36, int32(1073741823))
			if v40 != 0 {
				v46 = m.G1
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(4))), 0, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4)))
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128888, 72, 4)))
				if v50 == v51&int32(-1073741825) {
				} else {
					v58 = int32(18128960)
					v59 = int32(0)
					v61 = base.AtomicRmwCmpxchg32(m, v58, v59, v59, v50)
					if v61 == v59 {
					} else {
						v64 = int32(0)
						v66 = v50 | int32(1073741824)
						v68 = base.AtomicRmwCmpxchg32(m, v58, v64, v64, v66)
						if v68 == v64 {
						} else {
							v71 = v68
							for {
								if v71&int32(1073741824) != 0 {
									v83 = v71
									F___wait(m, v58, int32(0), v83)
									mBase = m.M
								} else {
									v79 = v71 | int32(1073741824)
									v81 = base.AtomicRmwCmpxchg32(m, v58, int32(0), v71, v79)
									if v81 != v71 {
									} else {
										v83 = v79
										F___wait(m, v58, int32(0), v83)
										mBase = m.M
									}
								}
								v87 = int32(0)
								v89 = base.AtomicRmwCmpxchg32(m, v58, v87, v87, v66)
								if v89 != 0 {
									v71 = v89
									continue
								} else {
									break
								}
								break
							}
						}
					}
				}
			} else {
			}
			v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128964, 0, 4)))
			if v102 == int32(10) {
				v119 = F___overflow(m, int32(18128888), int32(10))
				mBase = m.M
				v120 = m.ExcPending
				if v120 != 0 {
					return
				} else {
					for {
						v123 = int32(18128960)
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128960, 0, 4)))
						v125 = int32(0)
						v128 = base.AtomicRmwCmpxchg32(m, v125, v123, v124, v125)
						if v124 != v128 {
							continue
						} else {
							break
						}
						break
					}
					if v124&int32(1073741824) != 0 {
						F___wasilibc_futex_wake_wasix(m, int32(18128960), int32(1))
						mBase = m.M
					} else {
					}
					return
				}
			} else {
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128908, 0, 4)))
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128904, 0, 4)))
				if v106 == v108 {
					v119 = F___overflow(m, int32(18128888), int32(10))
					mBase = m.M
					v120 = m.ExcPending
					if v120 != 0 {
						return
					} else {
						for {
							v123 = int32(18128960)
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128960, 0, 4)))
							v125 = int32(0)
							v128 = base.AtomicRmwCmpxchg32(m, v125, v123, v124, v125)
							if v124 != v128 {
								continue
							} else {
								break
							}
							break
						}
						if v124&int32(1073741824) != 0 {
							F___wasilibc_futex_wake_wasix(m, int32(18128960), int32(1))
							mBase = m.M
						} else {
						}
						return
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128908, 0, 4))) = v106 + int32(1)
					v114 = int32(10)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v114)
					for {
						v123 = int32(18128960)
						v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128960, 0, 4)))
						v125 = int32(0)
						v128 = base.AtomicRmwCmpxchg32(m, v125, v123, v124, v125)
						if v124 != v128 {
							continue
						} else {
							break
						}
						break
					}
					if v124&int32(1073741824) != 0 {
						F___wasilibc_futex_wake_wasix(m, int32(18128960), int32(1))
						mBase = m.M
					} else {
					}
					return
				}
			}
		} else {
			v8 = m.G1
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(4))), 0, 4)))
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4)))
			if v12 != v3&int32(1073741823) {
				v36 = int32(0)
				v40 = base.AtomicRmwCmpxchg32(m, v36, int32(18128960), v36, int32(1073741823))
				if v40 != 0 {
					v46 = m.G1
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46+int32(4))), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 20, 4)))
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128888, 72, 4)))
					if v50 == v51&int32(-1073741825) {
					} else {
						v58 = int32(18128960)
						v59 = int32(0)
						v61 = base.AtomicRmwCmpxchg32(m, v58, v59, v59, v50)
						if v61 == v59 {
						} else {
							v64 = int32(0)
							v66 = v50 | int32(1073741824)
							v68 = base.AtomicRmwCmpxchg32(m, v58, v64, v64, v66)
							if v68 == v64 {
							} else {
								v71 = v68
								for {
									if v71&int32(1073741824) != 0 {
										v83 = v71
										F___wait(m, v58, int32(0), v83)
										mBase = m.M
									} else {
										v79 = v71 | int32(1073741824)
										v81 = base.AtomicRmwCmpxchg32(m, v58, int32(0), v71, v79)
										if v81 != v71 {
										} else {
											v83 = v79
											F___wait(m, v58, int32(0), v83)
											mBase = m.M
										}
									}
									v87 = int32(0)
									v89 = base.AtomicRmwCmpxchg32(m, v58, v87, v87, v66)
									if v89 != 0 {
										v71 = v89
										continue
									} else {
										break
									}
									break
								}
							}
						}
					}
				} else {
				}
				v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128964, 0, 4)))
				if v102 == int32(10) {
					v119 = F___overflow(m, int32(18128888), int32(10))
					mBase = m.M
					v120 = m.ExcPending
					if v120 != 0 {
						return
					} else {
						for {
							v123 = int32(18128960)
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128960, 0, 4)))
							v125 = int32(0)
							v128 = base.AtomicRmwCmpxchg32(m, v125, v123, v124, v125)
							if v124 != v128 {
								continue
							} else {
								break
							}
							break
						}
						if v124&int32(1073741824) != 0 {
							F___wasilibc_futex_wake_wasix(m, int32(18128960), int32(1))
							mBase = m.M
						} else {
						}
						return
					}
				} else {
					v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128908, 0, 4)))
					v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128904, 0, 4)))
					if v106 == v108 {
						v119 = F___overflow(m, int32(18128888), int32(10))
						mBase = m.M
						v120 = m.ExcPending
						if v120 != 0 {
							return
						} else {
							for {
								v123 = int32(18128960)
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128960, 0, 4)))
								v125 = int32(0)
								v128 = base.AtomicRmwCmpxchg32(m, v125, v123, v124, v125)
								if v124 != v128 {
									continue
								} else {
									break
								}
								break
							}
							if v124&int32(1073741824) != 0 {
								F___wasilibc_futex_wake_wasix(m, int32(18128960), int32(1))
								mBase = m.M
							} else {
							}
							return
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128908, 0, 4))) = v106 + int32(1)
						v114 = int32(10)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 0, 1))) = uint8(v114)
						for {
							v123 = int32(18128960)
							v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128960, 0, 4)))
							v125 = int32(0)
							v128 = base.AtomicRmwCmpxchg32(m, v125, v123, v124, v125)
							if v124 != v128 {
								continue
							} else {
								break
							}
							break
						}
						if v124&int32(1073741824) != 0 {
							F___wasilibc_futex_wake_wasix(m, int32(18128960), int32(1))
							mBase = m.M
						} else {
						}
						return
					}
				}
			} else {
				v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128964, 0, 4)))
				if v17 == int32(10) {
					v34 = F___overflow(m, int32(18128888), int32(10))
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return
					} else {
						return
					}
				} else {
					v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128908, 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128904, 0, 4)))
					if v21 == v23 {
						v34 = F___overflow(m, int32(18128888), int32(10))
						mBase = m.M
						v35 = m.ExcPending
						if v35 != 0 {
							return
						} else {
							return
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128908, 0, 4))) = v21 + int32(1)
						v29 = int32(10)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v29)
						return
					}
				}
			}
		}
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128964, 0, 4)))
		if v17 == int32(10) {
			v34 = F___overflow(m, int32(18128888), int32(10))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return
			} else {
				return
			}
		} else {
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128908, 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128904, 0, 4)))
			if v21 == v23 {
				v34 = F___overflow(m, int32(18128888), int32(10))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return
				} else {
					return
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18128908, 0, 4))) = v21 + int32(1)
				v29 = int32(10)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))) = uint8(v29)
				return
			}
		}
	}
}
