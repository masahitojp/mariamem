package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_RNG_GenerateBlock(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h uint64
	_, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int32
	_ = v52
	var v55, v55__h uint64
	_, _ = v55, v55__h
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int64
	_ = v67
	var v68 int64
	_ = v68
	var v76 int32
	_ = v76
	var v81, v81__h uint64
	_, _ = v81, v81__h
	var v83 int32
	_ = v83
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v136 int64
	_ = v136
	var v139 int64
	_ = v139
	var v141 int64
	_ = v141
	var v144 int64
	_ = v144
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int64
	_ = v183
	var v184 int64
	_ = v184
	var v186 int32
	_ = v186
	var v191 int32
	_ = v191
	var v195 int32
	_ = v195
	var v196 int64
	_ = v196
	var v200 int64
	_ = v200
	var v204 int64
	_ = v204
	var v209 int64
	_ = v209
	var v215 int32
	_ = v215
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v258 int32
	_ = v258
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v324 int32
	_ = v324
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v364 int32
	_ = v364
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v397 int32
	_ = v397
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v420 int32
	_ = v420
	var v422 int32
	_ = v422
	var v427 int32
	_ = v427
	var v443 int32
	_ = v443
	var v448, v448__h uint64
	_, _ = v448, v448__h
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v455, v455__h uint64
	_, _ = v455, v455__h
	var v456, v456__h uint64
	_, _ = v456, v456__h
	var v459, v459__h uint64
	_, _ = v459, v459__h
	var v465, v465__h uint64
	_, _ = v465, v465__h
	var v473, v473__h uint64
	_, _ = v473, v473__h
	var v481, v481__h uint64
	_, _ = v481, v481__h
	var v485, v485__h uint64
	_, _ = v485, v485__h
	var v487 int32
	_ = v487
	var v492, v492__h uint64
	_, _ = v492, v492__h
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v520 int32
	_ = v520
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v534 int32
	_ = v534
	var v536 int32
	_ = v536
	var v541 int32
	_ = v541
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v569 int32
	_ = v569
	var v574, v574__h uint64
	_, _ = v574, v574__h
	var v579 int32
	_ = v579
	var v585 int32
	_ = v585
	var v590 int32
	_ = v590
	var v591 int64
	_ = v591
	var v594, v594__h uint64
	_, _ = v594, v594__h
	var v598, v598__h uint64
	_, _ = v598, v598__h
	var v602, v602__h uint64
	_, _ = v602, v602__h
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v612 int32
	_ = v612
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v622 int32
	_ = v622
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v630 int32
	_ = v630
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v642, v642__h uint64
	_, _ = v642, v642__h
	var v647 int32
	_ = v647
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v674 int32
	_ = v674
	v11 = m.G0
	v13 = v11 - int32(256)
	m.G0 = v13
	v15 = int32(-173)
	if l0 == int32(0) {
		v674 = v15
		m.G0 = v13 + int32(256)
		return v674
	} else {
		if l1 == int32(0) {
			v674 = v15
			m.G0 = v13 + int32(256)
			return v674
		} else {
			if l2 == int32(0) {
				v674 = int32(0)
				m.G0 = v13 + int32(256)
				return v674
			} else {
				if base.Ui32(int32(65536)) < base.Ui32(l2) {
					v674 = v15
					m.G0 = v13 + int32(256)
					return v674
				} else {
					v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
					if v26 != int32(1) {
						v674 = int32(-199)
						m.G0 = v13 + int32(256)
						return v674
					} else {
						v29 = int32(2)
						v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
						v31 = F_Hash_DRBG_Generate(m, v30, l1, l2)
						mBase = m.M
						if v31 == v29 {
							v34 = int32(0)
							v42 = int32(128)
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v46 = F_wc_RNG_HealthTest_ex_internal(m, v13, int32(1), v34, v34, int32(15986512), int32(48), int32(15986560), int32(32), v13+v42, v42, v45)
							mBase = m.M
							if v46 == v34 {
								v52 = v34
								v55, v55__h = 0x0, 0x0
								for {
									v59 = int32(128)
									v61 = v13 + v59 + v52
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+int32(4))), 0, 4)))
									v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(15986592))), 0, 8)))
									v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8)))
									v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52+int32(15986596))), 0, 4)))
									__sv1, __sv1__h = base.Simd_p_i64x2_splat(v67 ^ v68)
									v81, v81__h = base.Simd_p_fx382(m, v64^v76, v55, v55__h, __sv1, __sv1__h)
									v83 = v52 + int32(8)
									if v83 != v59 {
										v52 = v83
										v55, v55__h = v81, v81__h
										continue
									} else {
										break
									}
									break
								}
								if base.Simd_p_v128_any_true(v81, v81__h) == int32(0) {
									v104 = F___wrap_open(m, int32(8571362), int32(67108864), int32(0))
									mBase = m.M
									v107 = m.ExcPending
									if v107 != 0 {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v104
										if v104 == int32(-1) {
											v114 = F___wrap_open(m, int32(8571375), int32(67108864), int32(0))
											mBase = m.M
											v115 = m.ExcPending
											if v115 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v114
												if v114 == int32(-1) {
													v639 = base.AtomicFence(m)
													v640 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v640
													v642, v642__h = 0x0, 0x0
													base.Simd_p_v128_store(m, v13, int32(16), v642, v642__h)
													base.Simd_p_v128_store(m, v13, v640, v642, v642__h)
													v647 = base.AtomicFence(m)
													v666 = v29
													v669 = int32(-199)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v666)
													v674 = v669
												} else {
													v119 = v114
													v127 = m.G0
													v129 = v127 - int32(16)
													m.G0 = v129
													v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v132 != 0 {
														v134 = F___clock_gettime(m, int32(1), v129)
														mBase = m.M
														v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 8)))
														v139 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))))
														if v134 != 0 {
															v141 = int64(0)
														} else {
															v141 = v136*int64(-1000000000) - v139
														}
														v144 = v141
													} else {
														v144 = int64(0)
													}
													v145 = m.G0
													v147 = v145 - int32(16)
													m.G0 = v147
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 12, 4))) = int32(36)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4))) = v13
													v156 = F___wasi_fd_read(m, v119, v147+int32(8), int32(1), v147+int32(4))
													mBase = m.M
													if v156 != 0 {
														v157 = m.G1
														if v156 == int32(76) {
															v161 = int32(8)
														} else {
															v161 = v156
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = v161
														v165 = int32(-1)
													} else {
														v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4)))
														v165 = v164
													}
													m.G0 = v147 + int32(16)
													v169 = m.G1
													if v165 < int32(0) {
													} else {
														v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v173 == int32(0) {
														} else {
															v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+int32(344))), 0, 4)))
															if v178 != 0 {
															} else {
																v179 = m.G1
																v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
																v182 = F___clock_gettime(m, int32(1), v129)
																mBase = m.M
																v183 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))))
																v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 8)))
																v186 = F___pthread_mutex_lock(m, int32(18771932))
																mBase = m.M
																if base.Ui32(int32(4095)) < base.Ui32(v119) {
																} else {
																	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(int32(2))%32))), 18871616, 4)))
																	if v191 < int32(0) {
																	} else {
																		v195 = v191 * int32(440)
																		v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 18829760, 8)))
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 18829760, 8))) = v196 + base.I64_extend_i32_u(v165)
																		v200 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 18829776, 8)))
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 18829776, 8))) = v200 + int64(1)
																		v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 18829792, 8)))
																		if v182 != 0 {
																			v209 = int64(0)
																		} else {
																			v209 = v184*int64(1000000000) + v183
																		}
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 18829792, 8))) = v204 + (v209 + v144)
																	}
																}
																v215 = F___pthread_mutex_unlock(m, int32(18771932))
																mBase = m.M
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = v180
															}
														}
													}
													m.G0 = v129 + int32(16)
													v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													v227 = F___wrap_close(m, v226)
													mBase = m.M
													if v165 != int32(36) {
														v639 = base.AtomicFence(m)
														v640 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v640
														v642, v642__h = 0x0, 0x0
														base.Simd_p_v128_store(m, v13, int32(16), v642, v642__h)
														base.Simd_p_v128_store(m, v13, v640, v642, v642__h)
														v647 = base.AtomicFence(m)
														v666 = v29
														v669 = int32(-199)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v666)
														v674 = v669
													} else {
														v230 = int32(36)
														v231 = int32(0)
														v241 = m.G0
														v243 = v241 - int32(512)
														m.G0 = v243
														if v13 == v231 {
															v556 = int32(-173)
														} else {
															v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
															v262 = v258
															v263 = v13 + int32(2)
															v265 = int32(1)
															v266 = int32(34)
															v270 = v231
															for {
																v272 = int32(1)
																v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263-v272)), 0, 1))))
																if v277 != v262&int32(255) {
																	v281 = v272
																} else {
																	v281 = v265 + v272
																}
																v285 = int32(1)
																v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
																if v288 != v277 {
																	v290 = v285
																} else {
																	v290 = v281 + v285
																}
																v293 = v270 | base.B2i32(int32(30) < v281) | base.B2i32(int32(30) < v290)
																v294 = int32(2)
																v295 = v263 + v294
																v297 = v266 - v294
																if v297 != 0 {
																	v262 = v288
																	v263 = v295
																	v265 = v290
																	v266 = v297
																	v270 = v293
																	continue
																} else {
																	break
																}
																break
															}
															v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295-int32(1))), 0, 1))))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = base.I32_wrap_i64(int64(base.Ui64(base.I64_extend_i32_u(v230)-int64(512))>>(uint(int64(63))%64))) - int32(1)
															v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
															v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
															v318 = int32(0)
															v320 = int32(512)
															base.MemoryFill(m, v243, v318, v320)
															v324 = v230 & (v316 ^ int32(-1))
															v327 = v324 | v317&v320
															if v327 == v318 {
															} else {
																v331 = v324 & int32(3)
																if base.Ui32(int32(4)) <= base.Ui32(v327) {
																	v341 = v318
																	for {
																		v347 = v13 + v341
																		v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 1))))
																		v349 = int32(1)
																		v351 = v243 + v348<<(uint(v349)%32)
																		v352 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 2))))
																		v354 = v352 + v349
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 2))) = uint16(v354)
																		v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347+v349)), 0, 1))))
																		v361 = v243 + v358<<(uint(v349)%32)
																		v362 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 2))))
																		v364 = v362 + v349
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 2))) = uint16(v364)
																		v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347+int32(2))), 0, 1))))
																		v371 = v243 + v368<<(uint(v349)%32)
																		v372 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 2))))
																		v374 = v372 + v349
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 2))) = uint16(v374)
																		v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347+int32(3))), 0, 1))))
																		v381 = v243 + v378<<(uint(v349)%32)
																		v382 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 2))))
																		v384 = v382 + v349
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 2))) = uint16(v384)
																		v387 = v341 + int32(4)
																		if v327-v331 != v387 {
																			v341 = v387
																			continue
																		} else {
																			break
																		}
																		break
																	}
																	if v331 == int32(0) {
																	} else {
																		v397 = v387
																		v406 = v331
																		v407 = v13 + v397
																		for {
																			v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))))
																			v417 = int32(1)
																			v419 = v243 + v416<<(uint(v417)%32)
																			v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 2))))
																			v422 = v420 + v417
																			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 2))) = uint16(v422)
																			v427 = v406 - v417
																			if v427 != 0 {
																				v406 = v427
																				v407 = v407 + v417
																				continue
																			} else {
																				break
																			}
																			break
																		}
																	}
																} else {
																	v397 = v318
																	v406 = v331
																	v407 = v13 + v397
																	for {
																		v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))))
																		v417 = int32(1)
																		v419 = v243 + v416<<(uint(v417)%32)
																		v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 2))))
																		v422 = v420 + v417
																		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 2))) = uint16(v422)
																		v427 = v406 - v417
																		if v427 != 0 {
																			v406 = v427
																			v407 = v407 + v417
																			continue
																		} else {
																			break
																		}
																		break
																	}
																}
															}
															v443 = int32(0)
															v448, v448__h = 0x0, 0x0
															for {
																v453 = v443 + v243
																v454 = int32(0)
																v455, v455__h = base.Simd_p_v128_load(m, v453, v454)
																v456, v456__h = 0x144014401440144, 0x144014401440144
																v459, v459__h = 0x100000001, 0x100000001
																v465, v465__h = base.Simd_p_v128_load64_zero(m, v453+int32(8), v454)
																v473, v473__h = base.Simd_p_v128_load(m, v453+int32(16), v454)
																v481, v481__h = base.Simd_p_v128_load64_zero(m, v453+int32(24), v454)
																v485, v485__h = base.Simd_p_fx242(m, v448, v448__h, v455, v455__h, v456, v456__h, v459, v459__h, v465, v465__h, v473, v473__h, v481, v481__h)
																v487 = v443 + int32(32)
																if v487 != int32(512) {
																	v443 = v487
																	v448, v448__h = v485, v485__h
																	continue
																} else {
																	break
																}
																break
															}
															v492, v492__h = base.Simd_p_fx221(m, v485, v485__h, v456, v456__h)
															__sv2, __sv2__h = base.Simd_p_fx222(m, v492, v492__h)
															v497 = base.Simd_p_i32x4_extract_lane(__sv2, __sv2__h, int32(0))
															if base.Ui32(v327) < base.Ui32(v230) {
																v499 = v13
																v500 = v230
																v502 = v497
																for {
																	v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 1))))
																	v512 = int32(1)
																	v514 = v243 + v511<<(uint(v512)%32)
																	v515 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 2))))
																	v517 = v515 - v512
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 2))) = uint16(v517)
																	v520 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499+v327)), 0, 1))))
																	v523 = v243 + v520<<(uint(v512)%32)
																	v524 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 2))))
																	v526 = v524 + v512
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 2))) = uint16(v526)
																	v534 = v502 | base.B2i32(base.Ui32(int32(324)) < base.Ui32(v526&int32(65535)))
																	v536 = v500 - v512
																	if v327 != v536 {
																		v499 = v499 + v512
																		v500 = v536
																		v502 = v534
																		continue
																	} else {
																		break
																	}
																	break
																}
																v541 = v534
															} else {
																v541 = v497
															}
															if v293|base.B2i32(v300 == v288)&base.B2i32(int32(29) < v290) != 0 {
																v556 = int32(-294)
															} else {
																if v541 != 0 {
																	v553 = int32(-295)
																} else {
																	v553 = int32(0)
																}
																v556 = v553
															}
														}
														m.G0 = v243 + int32(512)
														if v556 != 0 {
															v639 = base.AtomicFence(m)
															v640 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v640
															v642, v642__h = 0x0, 0x0
															base.Simd_p_v128_store(m, v13, int32(16), v642, v642__h)
															base.Simd_p_v128_store(m, v13, v640, v642, v642__h)
															v647 = base.AtomicFence(m)
															v666 = v29
															v669 = int32(-199)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v666)
															v674 = v669
														} else {
															v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
															if v569 == int32(0) {
																v639 = base.AtomicFence(m)
																v640 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v640
																v642, v642__h = 0x0, 0x0
																base.Simd_p_v128_store(m, v13, int32(16), v642, v642__h)
																base.Simd_p_v128_store(m, v13, v640, v642, v642__h)
																v647 = base.AtomicFence(m)
																v666 = v29
																v669 = int32(-199)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v666)
																v674 = v669
															} else {
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 175, 8))) = int64(0)
																v574, v574__h = 0x0, 0x0
																base.Simd_p_v128_store(m, v13, int32(160), v574, v574__h)
																base.Simd_p_v128_store(m, v13, int32(144), v574, v574__h)
																v579 = int32(128)
																base.Simd_p_v128_store(m, v13, v579, v574, v574__h)
																v585 = v569 + int32(8)
																v590 = F_Hash_df(m, v569, v13+v579, int32(1), v585, int32(55), v13|int32(4), int32(32))
																mBase = m.M
																if v590 != 0 {
																	v639 = base.AtomicFence(m)
																	v640 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v640
																	v642, v642__h = 0x0, 0x0
																	base.Simd_p_v128_store(m, v13, int32(16), v642, v642__h)
																	base.Simd_p_v128_store(m, v13, v640, v642, v642__h)
																	v647 = base.AtomicFence(m)
																	v666 = v29
																	v669 = int32(-199)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v666)
																	v674 = v669
																} else {
																	v591 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 175, 8)))
																	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 47, 8))) = v591
																	v603 = int32(0)
																	v594, v594__h, v598, v598__h, v602, v602__h = base.Simd_p_fx383(m, v13, v585, v603)
																	v605 = base.AtomicFence(m)
																	v612 = F_Hash_df(m, v569, v569+int32(63), v603, v585, int32(55), v603, v603)
																	mBase = m.M
																	if v612 != 0 {
																		v639 = base.AtomicFence(m)
																		v640 = int32(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v640
																		v642, v642__h = 0x0, 0x0
																		base.Simd_p_v128_store(m, v13, int32(16), v642, v642__h)
																		base.Simd_p_v128_store(m, v13, v640, v642, v642__h)
																		v647 = base.AtomicFence(m)
																		v666 = v29
																		v669 = int32(-199)
																		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v666)
																		v674 = v669
																	} else {
																		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 8))) = int64(1)
																		v615 = base.AtomicFence(m)
																		v616 = int32(0)
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v616
																		base.Simd_p_v128_store(m, v13, int32(16), v574, v574__h)
																		base.Simd_p_v128_store(m, v13, v616, v574, v574__h)
																		v622 = base.AtomicFence(m)
																		v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
																		v624 = F_Hash_DRBG_Generate(m, v623, l1, l2)
																		mBase = m.M
																		v630 = v624
																		if v630 != 0 {
																			v666 = v29
																			v669 = int32(-199)
																			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v666)
																			v674 = v669
																		} else {
																			v674 = int32(0)
																		}
																	}
																}
															}
														}
													}
												}
												m.G0 = v13 + int32(256)
												return v674
											}
										} else {
											v119 = v104
											v127 = m.G0
											v129 = v127 - int32(16)
											m.G0 = v129
											v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v132 != 0 {
												v134 = F___clock_gettime(m, int32(1), v129)
												mBase = m.M
												v136 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 8)))
												v139 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))))
												if v134 != 0 {
													v141 = int64(0)
												} else {
													v141 = v136*int64(-1000000000) - v139
												}
												v144 = v141
											} else {
												v144 = int64(0)
											}
											v145 = m.G0
											v147 = v145 - int32(16)
											m.G0 = v147
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 12, 4))) = int32(36)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 8, 4))) = v13
											v156 = F___wasi_fd_read(m, v119, v147+int32(8), int32(1), v147+int32(4))
											mBase = m.M
											if v156 != 0 {
												v157 = m.G1
												if v156 == int32(76) {
													v161 = int32(8)
												} else {
													v161 = v156
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 4))) = v161
												v165 = int32(-1)
											} else {
												v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 4, 4)))
												v165 = v164
											}
											m.G0 = v147 + int32(16)
											v169 = m.G1
											if v165 < int32(0) {
											} else {
												v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v173 == int32(0) {
												} else {
													v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+int32(344))), 0, 4)))
													if v178 != 0 {
													} else {
														v179 = m.G1
														v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4)))
														v182 = F___clock_gettime(m, int32(1), v129)
														mBase = m.M
														v183 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 8, 4))))
														v184 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 0, 8)))
														v186 = F___pthread_mutex_lock(m, int32(18771932))
														mBase = m.M
														if base.Ui32(int32(4095)) < base.Ui32(v119) {
														} else {
															v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119<<(uint(int32(2))%32))), 18871616, 4)))
															if v191 < int32(0) {
															} else {
																v195 = v191 * int32(440)
																v196 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 18829760, 8)))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 18829760, 8))) = v196 + base.I64_extend_i32_u(v165)
																v200 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 18829776, 8)))
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 18829776, 8))) = v200 + int64(1)
																v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 18829792, 8)))
																if v182 != 0 {
																	v209 = int64(0)
																} else {
																	v209 = v184*int64(1000000000) + v183
																}
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 18829792, 8))) = v204 + (v209 + v144)
															}
														}
														v215 = F___pthread_mutex_unlock(m, int32(18771932))
														mBase = m.M
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = v180
													}
												}
											}
											m.G0 = v129 + int32(16)
											v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
											v227 = F___wrap_close(m, v226)
											mBase = m.M
											if v165 != int32(36) {
												v639 = base.AtomicFence(m)
												v640 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v640
												v642, v642__h = 0x0, 0x0
												base.Simd_p_v128_store(m, v13, int32(16), v642, v642__h)
												base.Simd_p_v128_store(m, v13, v640, v642, v642__h)
												v647 = base.AtomicFence(m)
												v666 = v29
												v669 = int32(-199)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v666)
												v674 = v669
											} else {
												v230 = int32(36)
												v231 = int32(0)
												v241 = m.G0
												v243 = v241 - int32(512)
												m.G0 = v243
												if v13 == v231 {
													v556 = int32(-173)
												} else {
													v258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
													v262 = v258
													v263 = v13 + int32(2)
													v265 = int32(1)
													v266 = int32(34)
													v270 = v231
													for {
														v272 = int32(1)
														v277 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263-v272)), 0, 1))))
														if v277 != v262&int32(255) {
															v281 = v272
														} else {
															v281 = v265 + v272
														}
														v285 = int32(1)
														v288 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v263)), 0, 1))))
														if v288 != v277 {
															v290 = v285
														} else {
															v290 = v281 + v285
														}
														v293 = v270 | base.B2i32(int32(30) < v281) | base.B2i32(int32(30) < v290)
														v294 = int32(2)
														v295 = v263 + v294
														v297 = v266 - v294
														if v297 != 0 {
															v262 = v288
															v263 = v295
															v265 = v290
															v266 = v297
															v270 = v293
															continue
														} else {
															break
														}
														break
													}
													v300 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295-int32(1))), 0, 1))))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4))) = base.I32_wrap_i64(int64(base.Ui64(base.I64_extend_i32_u(v230)-int64(512))>>(uint(int64(63))%64))) - int32(1)
													v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
													v317 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v243)), 0, 4)))
													v318 = int32(0)
													v320 = int32(512)
													base.MemoryFill(m, v243, v318, v320)
													v324 = v230 & (v316 ^ int32(-1))
													v327 = v324 | v317&v320
													if v327 == v318 {
													} else {
														v331 = v324 & int32(3)
														if base.Ui32(int32(4)) <= base.Ui32(v327) {
															v341 = v318
															for {
																v347 = v13 + v341
																v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 0, 1))))
																v349 = int32(1)
																v351 = v243 + v348<<(uint(v349)%32)
																v352 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 2))))
																v354 = v352 + v349
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351)), 0, 2))) = uint16(v354)
																v358 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347+v349)), 0, 1))))
																v361 = v243 + v358<<(uint(v349)%32)
																v362 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 2))))
																v364 = v362 + v349
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 2))) = uint16(v364)
																v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347+int32(2))), 0, 1))))
																v371 = v243 + v368<<(uint(v349)%32)
																v372 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 2))))
																v374 = v372 + v349
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v371)), 0, 2))) = uint16(v374)
																v378 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347+int32(3))), 0, 1))))
																v381 = v243 + v378<<(uint(v349)%32)
																v382 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 2))))
																v384 = v382 + v349
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v381)), 0, 2))) = uint16(v384)
																v387 = v341 + int32(4)
																if v327-v331 != v387 {
																	v341 = v387
																	continue
																} else {
																	break
																}
																break
															}
															if v331 == int32(0) {
															} else {
																v397 = v387
																v406 = v331
																v407 = v13 + v397
																for {
																	v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))))
																	v417 = int32(1)
																	v419 = v243 + v416<<(uint(v417)%32)
																	v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 2))))
																	v422 = v420 + v417
																	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 2))) = uint16(v422)
																	v427 = v406 - v417
																	if v427 != 0 {
																		v406 = v427
																		v407 = v407 + v417
																		continue
																	} else {
																		break
																	}
																	break
																}
															}
														} else {
															v397 = v318
															v406 = v331
															v407 = v13 + v397
															for {
																v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v407)), 0, 1))))
																v417 = int32(1)
																v419 = v243 + v416<<(uint(v417)%32)
																v420 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 2))))
																v422 = v420 + v417
																*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 2))) = uint16(v422)
																v427 = v406 - v417
																if v427 != 0 {
																	v406 = v427
																	v407 = v407 + v417
																	continue
																} else {
																	break
																}
																break
															}
														}
													}
													v443 = int32(0)
													v448, v448__h = 0x0, 0x0
													for {
														v453 = v443 + v243
														v454 = int32(0)
														v455, v455__h = base.Simd_p_v128_load(m, v453, v454)
														v456, v456__h = 0x144014401440144, 0x144014401440144
														v459, v459__h = 0x100000001, 0x100000001
														v465, v465__h = base.Simd_p_v128_load64_zero(m, v453+int32(8), v454)
														v473, v473__h = base.Simd_p_v128_load(m, v453+int32(16), v454)
														v481, v481__h = base.Simd_p_v128_load64_zero(m, v453+int32(24), v454)
														v485, v485__h = base.Simd_p_fx242(m, v448, v448__h, v455, v455__h, v456, v456__h, v459, v459__h, v465, v465__h, v473, v473__h, v481, v481__h)
														v487 = v443 + int32(32)
														if v487 != int32(512) {
															v443 = v487
															v448, v448__h = v485, v485__h
															continue
														} else {
															break
														}
														break
													}
													v492, v492__h = base.Simd_p_fx221(m, v485, v485__h, v456, v456__h)
													__sv3, __sv3__h = base.Simd_p_fx222(m, v492, v492__h)
													v497 = base.Simd_p_i32x4_extract_lane(__sv3, __sv3__h, int32(0))
													if base.Ui32(v327) < base.Ui32(v230) {
														v499 = v13
														v500 = v230
														v502 = v497
														for {
															v511 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 0, 1))))
															v512 = int32(1)
															v514 = v243 + v511<<(uint(v512)%32)
															v515 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 2))))
															v517 = v515 - v512
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 0, 2))) = uint16(v517)
															v520 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499+v327)), 0, 1))))
															v523 = v243 + v520<<(uint(v512)%32)
															v524 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 2))))
															v526 = v524 + v512
															*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v523)), 0, 2))) = uint16(v526)
															v534 = v502 | base.B2i32(base.Ui32(int32(324)) < base.Ui32(v526&int32(65535)))
															v536 = v500 - v512
															if v327 != v536 {
																v499 = v499 + v512
																v500 = v536
																v502 = v534
																continue
															} else {
																break
															}
															break
														}
														v541 = v534
													} else {
														v541 = v497
													}
													if v293|base.B2i32(v300 == v288)&base.B2i32(int32(29) < v290) != 0 {
														v556 = int32(-294)
													} else {
														if v541 != 0 {
															v553 = int32(-295)
														} else {
															v553 = int32(0)
														}
														v556 = v553
													}
												}
												m.G0 = v243 + int32(512)
												if v556 != 0 {
													v639 = base.AtomicFence(m)
													v640 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v640
													v642, v642__h = 0x0, 0x0
													base.Simd_p_v128_store(m, v13, int32(16), v642, v642__h)
													base.Simd_p_v128_store(m, v13, v640, v642, v642__h)
													v647 = base.AtomicFence(m)
													v666 = v29
													v669 = int32(-199)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v666)
													v674 = v669
												} else {
													v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
													if v569 == int32(0) {
														v639 = base.AtomicFence(m)
														v640 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v640
														v642, v642__h = 0x0, 0x0
														base.Simd_p_v128_store(m, v13, int32(16), v642, v642__h)
														base.Simd_p_v128_store(m, v13, v640, v642, v642__h)
														v647 = base.AtomicFence(m)
														v666 = v29
														v669 = int32(-199)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v666)
														v674 = v669
													} else {
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 175, 8))) = int64(0)
														v574, v574__h = 0x0, 0x0
														base.Simd_p_v128_store(m, v13, int32(160), v574, v574__h)
														base.Simd_p_v128_store(m, v13, int32(144), v574, v574__h)
														v579 = int32(128)
														base.Simd_p_v128_store(m, v13, v579, v574, v574__h)
														v585 = v569 + int32(8)
														v590 = F_Hash_df(m, v569, v13+v579, int32(1), v585, int32(55), v13|int32(4), int32(32))
														mBase = m.M
														if v590 != 0 {
															v639 = base.AtomicFence(m)
															v640 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v640
															v642, v642__h = 0x0, 0x0
															base.Simd_p_v128_store(m, v13, int32(16), v642, v642__h)
															base.Simd_p_v128_store(m, v13, v640, v642, v642__h)
															v647 = base.AtomicFence(m)
															v666 = v29
															v669 = int32(-199)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v666)
															v674 = v669
														} else {
															v591 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 175, 8)))
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v585)), 47, 8))) = v591
															v603 = int32(0)
															v594, v594__h, v598, v598__h, v602, v602__h = base.Simd_p_fx383(m, v13, v585, v603)
															v605 = base.AtomicFence(m)
															v612 = F_Hash_df(m, v569, v569+int32(63), v603, v585, int32(55), v603, v603)
															mBase = m.M
															if v612 != 0 {
																v639 = base.AtomicFence(m)
																v640 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v640
																v642, v642__h = 0x0, 0x0
																base.Simd_p_v128_store(m, v13, int32(16), v642, v642__h)
																base.Simd_p_v128_store(m, v13, v640, v642, v642__h)
																v647 = base.AtomicFence(m)
																v666 = v29
																v669 = int32(-199)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v666)
																v674 = v669
															} else {
																*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 0, 8))) = int64(1)
																v615 = base.AtomicFence(m)
																v616 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = v616
																base.Simd_p_v128_store(m, v13, int32(16), v574, v574__h)
																base.Simd_p_v128_store(m, v13, v616, v574, v574__h)
																v622 = base.AtomicFence(m)
																v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
																v624 = F_Hash_DRBG_Generate(m, v623, l1, l2)
																mBase = m.M
																v630 = v624
																if v630 != 0 {
																	v666 = v29
																	v669 = int32(-199)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v666)
																	v674 = v669
																} else {
																	v674 = int32(0)
																}
															}
														}
													}
												}
											}
											m.G0 = v13 + int32(256)
											return v674
										}
									}
								} else {
									v666 = int32(3)
									v669 = int32(-209)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v666)
									v674 = v669
									m.G0 = v13 + int32(256)
									return v674
								}
							} else {
								v666 = int32(3)
								v669 = int32(-209)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v666)
								v674 = v669
								m.G0 = v13 + int32(256)
								return v674
							}
						} else {
							v630 = v31
							if v630 != 0 {
								v666 = v29
								v669 = int32(-199)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))) = uint8(v666)
								v674 = v669
							} else {
								v674 = int32(0)
							}
							m.G0 = v13 + int32(256)
							return v674
						}
					}
				}
			}
		}
	}
}
func F_wc_RNG_GenerateByte(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F_wc_RNG_GenerateBlock(m, l0, l1, int32(1))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
